package conformance

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	render2 "github.com/Alan/SoftwareCompiler/internal/render/v2"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// The once-ABI mechanism's fixture tests (task T12a acceptance: prove the
// mechanism on a minimal overlay/TIR fixture, without waiting for S5's real
// Service). The three properties the plan demands:
//
//  1. a hand edit to the once file survives a recompile AND the ABI
//     extraction stays stable across it;
//  2. a TIR change inside the declared subset makes the golden go red;
//  3. the declaration itself is validated against a closed set at load time.

// writeOnceAbiFixtureTarget materializes a fixture target whose routes
// overlay is once-declared with an abi.read_shape on Customer.
func writeOnceAbiFixtureTarget(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "overlays"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "skeleton"), 0o755); err != nil {
		t.Fatal(err)
	}
	manifest := `name: fixture
kind: backend
driver: generic
root: backend
skeleton: skeleton
overlays: overlays
language:
  types:
    id: int
    string: string
storage:
  column_types:
    id: bigint
    string: varchar
pagination:
  size_key: per_page
naming:
  controller_suffix: Controller
  service_contract_suffix: Contract
  stats_fetch: "fetch{{ .Entity }}Stats"
  breakdown_fetch: "fetch{{ .Entity }}Breakdown{{ .Name }}"
  related_fetch: "fetch{{ .Entity }}Related{{ .Name }}"
paths:
  model: "app/Models/{{ .Model.Name }}.php"
  routes: "routes/api.php"
`
	registry := `overlays:
  - {name: model, template: model.php.jet, scope: entity, slot: model}
  - {name: routes, template: routes.php.jet, scope: app, slot: routes, once: true, abi: {read_shape: Customer}}
columns:
  id: columns.php.jet
  string: columns.php.jet
constraints:
  required: rule.php.jet
  string: rule.php.jet
actions:
  list: method.php.jet
  create: method.php.jet
  get: method.php.jet
  update: method.php.jet
  delete: method.php.jet
action_methods:
  list: index
  create: store
  get: show
  update: update
  delete: destroy
`
	templates := map[string]string{
		"model.php.jet":   "model {{ .Model.Name }} {{ .ColumnsBody }}",
		"routes.php.jet":  "routes {{ .App.Name }}",
		"columns.php.jet": "column {{ .Name }}",
		"rule.php.jet":    "'rule'",
		"method.php.jet":  "method",
	}
	if err := os.WriteFile(filepath.Join(dir, "target.yaml"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "overlays", "registry.yaml"), []byte(registry), 0o644); err != nil {
		t.Fatal(err)
	}
	for name, body := range templates {
		if err := os.WriteFile(filepath.Join(dir, "overlays", name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// fixtureBackendWithReadShape is the minimal backend TIR whose Customer
// entity carries a read shape the once file's ABI can declare.
func fixtureBackendWithReadShape() *tir.Backend {
	be := &tir.Backend{
		App: tir.App{Name: "fixture", Title: "Fixture"},
		Entities: []tir.Entity{{
			Name:  "Customer",
			Table: "customers",
			Fields: []tir.Field{
				{Name: "id", Column: "id", Type: "id", System: true},
				{Name: "name", Column: "name", Type: "string", Required: true},
			},
			ReadShape: tir.ReadShape{
				ListKeys: []tir.ReadKey{
					{Name: "id", Column: "id", Type: "id"},
					{Name: "name", Column: "name", Type: "string"},
				},
				GetKeys: []tir.ReadKey{
					{Name: "id", Column: "id", Type: "id"},
					{Name: "name", Column: "name", Type: "string"},
				},
			},
		}},
		Endpoints: []tir.Endpoint{{
			Resource:  "Customer",
			Style:     "rest_resource",
			Path:      "customers",
			Parameter: "customer",
			Actions:   []string{"list", "create", "get", "update", "delete"},
		}},
	}
	return be
}

// TestOnceAbiExtractionStableAcrossHandEdit proves property 1: the once file
// is seeded, hand-edited, re-rendered (preserved), and the ABI extraction is
// byte-identical before and after — the hand-written file and the ABI lock
// coexist.
func TestOnceAbiExtractionStableAcrossHandEdit(t *testing.T) {
	dir := writeOnceAbiFixtureTarget(t)
	target, err := render2.LoadTarget(dir)
	if err != nil {
		t.Fatal(err)
	}
	renderer, err := render2.New(target)
	if err != nil {
		t.Fatal(err)
	}
	reg, err := render2.LoadRegistry(target)
	if err != nil {
		t.Fatal(err)
	}
	be := fixtureBackendWithReadShape()

	before, err := render2.ExtractOnceAbi(be, reg)
	if err != nil {
		t.Fatal(err)
	}
	if len(before) != 1 || before[0].Entity != "Customer" {
		t.Fatalf("unexpected extraction: %+v", before)
	}

	outDir := t.TempDir()
	if _, err := renderer.RenderBackend(be, render2.NewWriter(outDir)); err != nil {
		t.Fatal(err)
	}
	// The developer edits the seeded file, and the re-render must preserve it.
	seeded := filepath.Join(outDir, "backend/routes/api.php")
	if err := os.WriteFile(seeded, []byte("developer bytes"), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := renderer.RenderBackend(be, render2.NewWriter(outDir))
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Preserved) != 1 {
		t.Fatalf("hand edit must survive the recompile, got %v", res.Preserved)
	}
	body, err := os.ReadFile(seeded)
	if err != nil || string(body) != "developer bytes" {
		t.Fatalf("hand-written bytes lost: %q (%v)", string(body), err)
	}

	after, err := render2.ExtractOnceAbi(be, reg)
	if err != nil {
		t.Fatal(err)
	}
	gotBefore, err := normalizeOnceAbi(before)
	if err != nil {
		t.Fatal(err)
	}
	gotAfter, err := normalizeOnceAbi(after)
	if err != nil {
		t.Fatal(err)
	}
	if string(gotBefore) != string(gotAfter) {
		t.Fatalf("ABI extraction drifted across a preserved hand edit:\n%s\nvs\n%s", gotBefore, gotAfter)
	}
}

// TestOnceAbiGoldenDetectsTIRChange is the falsification the task requires:
// change the TIR inside the declared subset, and the golden comparison must
// go red — a column appearing in the read shape is exactly the ABI break the
// lock exists to surface.
func TestOnceAbiGoldenDetectsTIRChange(t *testing.T) {
	dir := writeOnceAbiFixtureTarget(t)
	target, err := render2.LoadTarget(dir)
	if err != nil {
		t.Fatal(err)
	}
	reg, err := render2.LoadRegistry(target)
	if err != nil {
		t.Fatal(err)
	}
	be := fixtureBackendWithReadShape()

	before, err := render2.ExtractOnceAbi(be, reg)
	if err != nil {
		t.Fatal(err)
	}
	goldenDir := t.TempDir()
	goldenPath := filepath.Join(goldenDir, "fixture.once-abi.json")
	want, err := normalizeOnceAbi(before)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(goldenPath, want, 0o644); err != nil {
		t.Fatal(err)
	}

	// The ABI break: the read shape gains a key the once file never knew.
	be.Entities[0].ReadShape.ListKeys = append(be.Entities[0].ReadShape.ListKeys,
		tir.ReadKey{Name: "level", Column: "level", Type: "string"})
	after, err := render2.ExtractOnceAbi(be, reg)
	if err != nil {
		t.Fatal(err)
	}
	if err := compareOnceAbiGolden(goldenPath, after); err == nil {
		t.Fatal("a TIR change inside the declared subset must turn the golden red")
	} else if !strings.Contains(err.Error(), "once ABI drift") {
		t.Fatalf("failure should name the drift: %v", err)
	}

	// And the negative's negative: an unchanged TIR passes the same compare.
	if err := compareOnceAbiGolden(goldenPath, before); err != nil {
		t.Fatalf("unchanged TIR must pass: %v", err)
	}
}

// TestOnceAbiGoldenRejectsMissingGolden: a declaration with no recorded
// baseline is an unfinished registration — an error, never a pass.
func TestOnceAbiGoldenRejectsMissingGolden(t *testing.T) {
	dir := writeOnceAbiFixtureTarget(t)
	target, err := render2.LoadTarget(dir)
	if err != nil {
		t.Fatal(err)
	}
	reg, err := render2.LoadRegistry(target)
	if err != nil {
		t.Fatal(err)
	}
	entries, err := render2.ExtractOnceAbi(fixtureBackendWithReadShape(), reg)
	if err != nil {
		t.Fatal(err)
	}
	if err := compareOnceAbiGolden(filepath.Join(t.TempDir(), "absent.json"), entries); err == nil {
		t.Fatal("a missing golden must be an error")
	}
}

// TestLoadRegistryRejectsBadAbiDeclarations pins the declaration validation:
// abi on a non-once overlay, an unknown abi kind, and an empty read_shape
// value are all load-time errors.
func TestLoadRegistryRejectsBadAbiDeclarations(t *testing.T) {
	base := "{name: routes, template: routes.php.jet, scope: app, slot: routes, once: true, abi: {read_shape: Customer}}"
	for _, tc := range []struct {
		name     string
		entry    string
		contains string
	}{
		{"abi on non-once overlay", "{name: routes, template: routes.php.jet, scope: app, slot: routes, abi: {read_shape: Customer}}", "not once"},
		{"unknown abi kind", "{name: routes, template: routes.php.jet, scope: app, slot: routes, once: true, abi: {signature: X}}", "outside the known set"},
		{"empty read_shape", "{name: routes, template: routes.php.jet, scope: app, slot: routes, once: true, abi: {read_shape: \"\"}}", "must name an entity"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.MkdirAll(filepath.Join(dir, "overlays"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(filepath.Join(dir, "skeleton"), 0o755); err != nil {
				t.Fatal(err)
			}
			manifest := `name: fixture
kind: backend
driver: generic
root: backend
paths:
  model: "app/Models/{{ .Model.Name }}.php"
  routes: "routes/api.php"
`
			registry := "overlays:\n  - {name: model, template: model.php.jet, scope: entity, slot: model}\n  - " + tc.entry + "\n"
			if err := os.WriteFile(filepath.Join(dir, "target.yaml"), []byte(manifest), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "overlays", "registry.yaml"), []byte(registry), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "overlays", "model.php.jet"), []byte("m"), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "overlays", "routes.php.jet"), []byte("r"), 0o644); err != nil {
				t.Fatal(err)
			}
			_ = base
			target, err := render2.LoadTarget(dir)
			if err != nil {
				t.Fatal(err)
			}
			_, err = render2.LoadRegistry(target)
			if err == nil {
				t.Fatal("declaration must be rejected")
			}
			if !strings.Contains(err.Error(), tc.contains) {
				t.Fatalf("error should name the rule: %v", err)
			}
		})
	}
}
