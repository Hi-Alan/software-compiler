package v2

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// writeFixtureTarget materializes a minimal v2 target directory (manifest,
// overlay registry, one template per slot, an empty skeleton) and returns its
// path. Individual tests override entries through patches to provoke the
// load-time failures.
func writeFixtureTarget(t *testing.T, manifest, registry string, templates map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "overlays"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "skeleton"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, manifestName), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "overlays", "registry.yaml"), []byte(registry), 0o644); err != nil {
		t.Fatal(err)
	}
	for name, body := range templates {
		path := filepath.Join(dir, "overlays", name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

const fixtureManifest = `name: fixture
kind: backend
driver: generic
root: backend
skeleton: skeleton
overlays: overlays
language:
  types:
    id: int
    string: string
    enum: string
    reference: int
    integer: int
    boolean: bool
    principal: string
    timestamp: datetime
storage:
  column_types:
    id: bigint
    string: varchar
    enum: varchar
    reference: bigint
    integer: int
    boolean: tinyint
    principal: varchar
    timestamp: timestamp
naming:
  controller_suffix: Controller
  service_contract_suffix: Contract
  stats_fetch: "fetch{{ .Entity }}Stats"
  breakdown_fetch: "fetch{{ .Entity }}Breakdown{{ .Name }}"
  related_fetch: "fetch{{ .Entity }}Related{{ .Name }}"
pagination:
  size_key: per_page
paths:
  model: "app/Models/{{ .Model.Name }}.php"
  routes: "routes/api.php"
`

const fixtureRegistry = `overlays:
  - {name: model, template: model.php.jet, scope: entity, slot: model}
  - {name: routes, template: routes.php.jet, scope: app, slot: routes}
columns:
  id: columns.php.jet
  string: columns.php.jet
  enum: columns.php.jet
  reference: columns.php.jet
  integer: columns.php.jet
  boolean: columns.php.jet
  principal: columns.php.jet
  timestamp: columns.php.jet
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

var fixtureTemplates = map[string]string{
	"model.php.jet":   "model {{ .Model.Name }} {{ .ColumnsBody }}",
	"routes.php.jet":  "routes {{ .App.Name }}",
	"columns.php.jet": "column {{ .Name }}",
	"rule.php.jet":    "'rule'",
	"method.php.jet":  "method",
}

// fixtureBackend is a minimal backend IR with one entity/endpoint pair.
func fixtureBackend() *tir.Backend {
	return &tir.Backend{
		App: tir.App{Name: "fixture", Title: "Fixture"},
		Entities: []tir.Entity{{
			Name:  "Customer",
			Table: "customers",
			Fields: []tir.Field{
				{Name: "id", Column: "id", Type: "id", System: true},
				{Name: "name", Column: "name", Type: "string", Required: true},
				{Name: "level", Column: "level", Type: "enum", Enum: []string{"a", "b"}},
			},
		}},
		Endpoints: []tir.Endpoint{{
			Resource:  "Customer",
			Style:     "rest_resource",
			Path:      "customers",
			Parameter: "customer",
			Actions:   []string{"list", "create", "get", "update", "delete"},
			Pagination: &tir.Pagination{
				Mode:        "page",
				DefaultSize: 20,
				MaxSize:     100,
			},
		}},
	}
}

// namingTarget is the minimal target a view builder needs when a test
// constructs a context without loading a manifest. Only the naming facts the
// builder consumes are declared.
func namingTarget() *Target {
	return &Target{
		Name: "naming-fixture",
		Naming: NamingDesc{
			ControllerSuffix:      "Controller",
			ServiceContractSuffix: "Contract",
		},
	}
}

func loadFixture(t *testing.T, dir string) *Renderer {
	t.Helper()
	target, err := LoadTarget(dir)
	if err != nil {
		t.Fatalf("load target: %v", err)
	}
	r, err := New(target)
	if err != nil {
		t.Fatalf("new renderer: %v", err)
	}
	return r
}

// TestRenderFixtureSmoke walks the whole fixture once, asserting the two
// overlays render to their declared slots.
func TestRenderFixtureSmoke(t *testing.T) {
	dir := writeFixtureTarget(t, fixtureManifest, fixtureRegistry, fixtureTemplates)
	r := loadFixture(t, dir)
	out := NewWriter(t.TempDir())
	res, err := r.RenderBackend(fixtureBackend(), out)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if res.Rendered != 2 {
		t.Fatalf("expected 2 rendered files, got %d", res.Rendered)
	}
	body, err := os.ReadFile(filepath.Join(out.root, "backend/app/Models/Customer.php"))
	if err != nil {
		t.Fatalf("model output missing: %v", err)
	}
	// The enum cast is spelled from language.types.
	if !strings.Contains(string(body), "column name") || !strings.Contains(string(body), "model Customer") {
		t.Fatalf("unexpected model output: %q", string(body))
	}
}

// --- load-time validation: the three negatives ------------------------------

// Validation 1: an overlay naming a template that does not exist fails the
// load, before any output exists.
func TestLoadRegistryRejectsMissingTemplate(t *testing.T) {
	registry := strings.Replace(fixtureRegistry, "{name: model, template: model.php.jet,",
		"{name: model, template: nope.php.jet,", 1)
	dir := writeFixtureTarget(t, fixtureManifest, registry, fixtureTemplates)
	_, err := loadTargetAndRegistry(dir)
	if err == nil || !strings.Contains(err.Error(), "does not exist") {
		t.Fatalf("missing template must fail the load, got %v", err)
	}
}

// Validation 2: an overlay naming a slot the target does not declare fails
// the load.
func TestLoadRegistryRejectsUndeclaredSlot(t *testing.T) {
	registry := strings.Replace(fixtureRegistry, "slot: model}", "slot: unknown_slot}", 1)
	dir := writeFixtureTarget(t, fixtureManifest, registry, fixtureTemplates)
	_, err := loadTargetAndRegistry(dir)
	if err == nil || !strings.Contains(err.Error(), "does not declare") {
		t.Fatalf("undeclared slot must fail the load, got %v", err)
	}
}

// Validation 3: a field type missing from language.types (or
// storage.column_types) fails the render — the vocabulary is the coverage
// contract, and an entry spelled as empty string is no better than a missing
// one.
func TestRenderRejectsTypeMissingFromVocabulary(t *testing.T) {
	for _, tc := range []struct{ drop, table string }{
		{"    enum: string\n", "language.types"},
		{"    enum: varchar\n", "storage.column_types"},
	} {
		manifest := strings.Replace(fixtureManifest, tc.drop, "", 1)
		if manifest == fixtureManifest {
			t.Fatalf("fixture patch for %s did not apply", tc.table)
		}
		dir := writeFixtureTarget(t, manifest, fixtureRegistry, fixtureTemplates)
		r := loadFixture(t, dir)
		_, err := r.RenderBackend(fixtureBackend(), NewWriter(t.TempDir()))
		if err == nil || !strings.Contains(err.Error(), `"enum"`) || !strings.Contains(err.Error(), "declares no") {
			t.Fatalf("type missing from %s must fail the render, got %v", tc.table, err)
		}
	}
}

func loadTargetAndRegistry(dir string) (*OverlayRegistry, error) {
	target, err := LoadTarget(dir)
	if err != nil {
		return nil, err
	}
	return LoadRegistry(target)
}

// --- closed-set spellers: a new value without handling fails the build ------

// A declared column type the target's registry does not handle fails the
// build, so adding an IR type cannot silently render a schema without the
// column. (The type is present in both vocabulary tables — vocabulary
// coverage is a separate failure with its own test above.)
func TestRenderRejectsUnhandledColumnType(t *testing.T) {
	manifest := strings.Replace(fixtureManifest, "    enum: string\n",
		"    enum: string\n    money: string\n", 1)
	manifest = strings.Replace(manifest, "    enum: varchar\n",
		"    enum: varchar\n    money: decimal\n", 1)
	dir := writeFixtureTarget(t, manifest, fixtureRegistry, fixtureTemplates)
	r := loadFixture(t, dir)
	be := fixtureBackend()
	be.Entities[0].Fields = append(be.Entities[0].Fields, tir.Field{Name: "score", Column: "score", Type: "money"})
	_, err := r.RenderBackend(be, NewWriter(t.TempDir()))
	if err == nil || !strings.Contains(err.Error(), "columns.money") {
		t.Fatalf("unhandled column type must fail the render, got %v", err)
	}
}

// A constraint kind the target's registry does not handle fails the build.
func TestBuildFieldRulesRejectsUnhandledConstraintKind(t *testing.T) {
	dir := writeFixtureTarget(t, fixtureManifest, fixtureRegistry, fixtureTemplates)
	r := loadFixture(t, dir)
	_, err := buildFieldRules(r, []tir.FieldConstraints{{
		Field:       "name",
		Constraints: []tir.Constraint{{Kind: "prohibited"}},
	}})
	if err == nil || !strings.Contains(err.Error(), "constraints.prohibited") {
		t.Fatalf("unhandled constraint kind must fail, got %v", err)
	}
}

// An action the target's registry does not handle fails the build — the
// controller would otherwise ship without its method.
func TestBuildMethodsBodyRejectsUnhandledAction(t *testing.T) {
	dir := writeFixtureTarget(t, fixtureManifest, fixtureRegistry, fixtureTemplates)
	r := loadFixture(t, dir)
	ctx := &EntityContext{
		Endpoint:    &tir.Endpoint{Actions: []string{"derive"}},
		ActionVerbs: []string{"derive"},
	}
	if _, err := buildMethodsBody(r, ctx); err == nil || !strings.Contains(err.Error(), "actions.derive") {
		t.Fatalf("unhandled action must fail, got %v", err)
	}
}

// An on_delete value outside the closed set fails the build instead of
// silently losing the constraint. `reparent` is inside the set (its no-clause
// projection is tested separately); the fifth value is not.
func TestCheckOnDeleteRejectsUnknownValue(t *testing.T) {
	for _, known := range []string{"", "restrict", "set_null", "cascade", "reparent"} {
		if err := checkOnDelete(known); err != nil {
			t.Fatalf("%q is a known value: %v", known, err)
		}
	}
	err := checkOnDelete("orphan")
	if err == nil || !strings.Contains(err.Error(), "orphan") {
		t.Fatalf("unknown on_delete must fail, got %v", err)
	}
	if !strings.Contains(err.Error(), "reparent") {
		t.Fatalf("the error text must name the full set, got %q", err)
	}
}

// A `reparent` reference renders its foreign key and no delete clause: the
// value is known (the kernel admits it on a self-reference), but no foreign
// key can express "re-attach the children to the grandparent", so the
// projection is the key alone. Every other value keeps its clause — the
// positive control that the branch was not simply deleted.
func TestColumnFragmentOmitsDeleteClauseForReparent(t *testing.T) {
	selfRef := tir.Field{
		Name:   "parent",
		Column: "parent_id",
		Type:   "reference",
		Ref:    &tir.Ref{Entity: "Category", Table: "categories", Column: "id", Strength: "lookup", OnDelete: "reparent"},
	}
	for _, target := range []string{"laravel", "gin"} {
		t.Run(target, func(t *testing.T) {
			tg, err := LoadTarget(filepath.Join(repoTemplatesRoot(t), target))
			if err != nil {
				t.Fatal(err)
			}
			r, err := New(tg)
			if err != nil {
				t.Fatal(err)
			}
			rel, err := r.Registry.resolveFragment("columns", storageKind(selfRef), "overlays/registry.yaml")
			if err != nil {
				t.Fatal(err)
			}
			render := func(f tir.Field) string {
				t.Helper()
				frag, err := r.execFragment(rel, newColumnContext(f))
				if err != nil {
					t.Fatalf("render %s column: %v", f.Ref.OnDelete, err)
				}
				return frag
			}
			frag := render(selfRef)
			if !strings.Contains(frag, "categories") {
				t.Fatalf("the foreign key must survive reparent, got %q", frag)
			}
			for _, clause := range []string{"ON DELETE", "OnDelete"} {
				if strings.Contains(frag, clause) {
					t.Fatalf("reparent must render no delete clause, got %q", frag)
				}
			}
			cascade := selfRef
			ref := *selfRef.Ref
			ref.OnDelete = "cascade"
			cascade.Ref = &ref
			if got := render(cascade); !strings.Contains(got, "DELETE CASCADE") && !strings.Contains(got, "cascadeOnDelete") {
				t.Fatalf("cascade must still render its clause, got %q", got)
			}
		})
	}
}

// The PHP string escaper is the package's language module; its contract is
// that a quote or backslash in an author-written expression cannot break out
// of the single-quoted literal it is placed in.
func TestPhpStrEscapesSpecials(t *testing.T) {
	cases := map[string]string{
		`qty > 0`:    `qty > 0`,
		`it's`:       `it\'s`,
		`back\slash`: `back\\slash`,
		`'quoted'`:   `\'quoted\'`,
		`a'b\c`:      `a\'b\\c`,
		``:           ``,
	}
	for in, want := range cases {
		if got := phpStr(in); got != want {
			t.Errorf("phpStr(%q) = %q, want %q", in, got, want)
		}
	}
}

// --- once -------------------------------------------------------------------

// The once contract (S2b): the first render seeds the file; after a
// developer edit, every later render leaves the developer's bytes in place
// and reports the file as preserved.
func TestOnceOverlaySeedsAndPreserves(t *testing.T) {
	registry := strings.Replace(fixtureRegistry, "{name: routes, template: routes.php.jet, scope: app, slot: routes}",
		"{name: routes, template: routes.php.jet, scope: app, slot: routes, once: true}", 1)
	dir := writeFixtureTarget(t, fixtureManifest, registry, fixtureTemplates)
	r := loadFixture(t, dir)
	be := fixtureBackend()

	// Once outputs are enumerable before the render runs, so the compile
	// pipeline can preserve the developer's bytes first.
	once, err := r.OnceOutputs(be)
	if err != nil {
		t.Fatalf("once outputs: %v", err)
	}
	if len(once) != 1 || once[0] != "backend/routes/api.php" {
		t.Fatalf("unexpected once outputs: %v", once)
	}

	outDir := t.TempDir()
	out := NewWriter(outDir)
	res, err := r.RenderBackend(be, out)
	if err != nil {
		t.Fatalf("first render: %v", err)
	}
	if len(res.Seeded) != 1 || res.Seeded[0] != "backend/routes/api.php" {
		t.Fatalf("first render must seed, got %v", res.Seeded)
	}

	// The developer edits the seeded file.
	seededPath := filepath.Join(outDir, "backend/routes/api.php")
	if err := os.WriteFile(seededPath, []byte("developer bytes"), 0o644); err != nil {
		t.Fatal(err)
	}

	out2 := NewWriter(outDir)
	res2, err := r.RenderBackend(be, out2)
	if err != nil {
		t.Fatalf("second render: %v", err)
	}
	if len(res2.Preserved) != 1 || res2.Preserved[0] != "backend/routes/api.php" {
		t.Fatalf("second render must preserve, got %v", res2.Preserved)
	}
	body, err := os.ReadFile(seededPath)
	if err != nil || string(body) != "developer bytes" {
		t.Fatalf("developer bytes must survive, got %q (%v)", string(body), err)
	}
}

// An optional overlay that renders nothing is skipped; a required one is a
// build error.
func TestOptionalEmptyOverlaySkipsAndRequiredFails(t *testing.T) {
	emptyTemplates := map[string]string{
		"model.php.jet":   "model",
		"routes.php.jet":  "",
		"columns.php.jet": "column",
		"rule.php.jet":    "'rule'",
		"method.php.jet":  "method",
	}
	registry := strings.Replace(fixtureRegistry, "slot: routes}", "slot: routes, optional: true}", 1)
	dir := writeFixtureTarget(t, fixtureManifest, registry, emptyTemplates)
	r := loadFixture(t, dir)
	out := NewWriter(t.TempDir())
	res, err := r.RenderBackend(fixtureBackend(), out)
	if err != nil {
		t.Fatalf("optional empty overlay must be skipped: %v", err)
	}
	if res.Rendered != 1 {
		t.Fatalf("expected only the entity overlay, got %d", res.Rendered)
	}

	registry = fixtureRegistry
	dir = writeFixtureTarget(t, fixtureManifest, registry, emptyTemplates)
	r = loadFixture(t, dir)
	_, err = r.RenderBackend(fixtureBackend(), NewWriter(t.TempDir()))
	if err == nil || !strings.Contains(err.Error(), "rendered empty") {
		t.Fatalf("required empty overlay must fail, got %v", err)
	}
}

// TestSlotRejectsPathsOutsideOutputRoot pins the boundary check on the path a
// slot expands to (GAP-009).
//
// v2 carries no literal output-path field the way v1's `once` list does, but
// that is not the same as having no path input: `paths` is a template expanded
// against the IR, so a target declares a path *expression*, and the expansion
// is what lands on disk. Without a check the expansion is trusted — a
// `../` entry writes outside the output tree, which is the same reach-out the
// v1 registry rejects at load. So the v2 format is not exempt from the rule,
// only differently shaped.
//
// The expansion is the chokepoint, not the literal: a slot template that
// renders a legal relative path stays legal, and the check fires on what the
// render actually produced.
func TestSlotRejectsPathsOutsideOutputRoot(t *testing.T) {
	cases := []struct {
		name    string
		path    string
		wantErr string
	}{
		{name: "parent escape rejected", path: "../../escaped.php", wantErr: "escapes the output directory"},
		{name: "nested escape rejected", path: "a/../../outside.php", wantErr: "escapes the output directory"},
		{name: "absolute rejected", path: "/etc/passwd", wantErr: "must be relative to the output directory"},
		{name: "inner dot-dot still normalizes", path: "a/../routes/api.php"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			manifest := strings.Replace(fixtureManifest,
				"  routes: \"routes/api.php\"\n",
				"  routes: \""+tc.path+"\"\n", 1)
			if manifest == fixtureManifest {
				t.Fatalf("fixture patch for %q did not apply", tc.path)
			}
			// once: true — the escape matters most on the path the manifest
			// then trusts to be developer-owned and never cleared.
			registry := strings.Replace(fixtureRegistry,
				"{name: routes, template: routes.php.jet, scope: app, slot: routes}",
				"{name: routes, template: routes.php.jet, scope: app, slot: routes, once: true}", 1)
			dir := writeFixtureTarget(t, manifest, registry, fixtureTemplates)
			r := loadFixture(t, dir)
			outDir := t.TempDir()
			_, err := r.RenderBackend(fixtureBackend(), NewWriter(outDir))

			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("a legal relative path must render, got %v", err)
				}
				if _, statErr := os.Stat(filepath.Join(outDir, "backend/routes/api.php")); statErr != nil {
					t.Fatalf("normalized path must land under the target root: %v", statErr)
				}
				return
			}
			if err == nil {
				t.Fatalf("expected %q to be rejected", tc.path)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("error %q does not mention %q", err, tc.wantErr)
			}
			// The rejection must leave nothing behind outside the tree, not
			// merely report the failure after the write.
			parent := filepath.Dir(outDir)
			entries, readErr := os.ReadDir(parent)
			if readErr != nil {
				t.Fatal(readErr)
			}
			for _, e := range entries {
				if strings.HasPrefix(e.Name(), "escaped") || strings.HasPrefix(e.Name(), "outside") {
					t.Fatalf("rejected path %q still wrote outside the output root: %s", tc.path, e.Name())
				}
			}
		})
	}
}
