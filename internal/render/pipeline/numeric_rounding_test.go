package pipeline_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/render/pipeline"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// narrowingBackendIR builds a BackendIR whose resource carries one field per
// narrowing shape RFC-0017 can produce: money in a 2-digit currency (needs
// ×100), money in a 0-digit currency (no scaling), quantity in an integer
// unit (no scaling), and a decimal field that must NOT be narrowed.
func narrowingBackendIR() *tir.BackendIR {
	main := []tir.ResourceField{
		{Name: "price", Column: "price", Type: "bigint"},
		{Name: "price_currency", Column: "price_currency", Type: "string", ConstValue: "CNY"},
		{Name: "yen_price", Column: "yen_price", Type: "bigint"},
		{Name: "yen_price_currency", Column: "yen_price_currency", Type: "string", ConstValue: "JPY"},
		{Name: "stock", Column: "stock", Type: "bigint"},
		{Name: "stock_unit", Column: "stock_unit", Type: "string", ConstValue: "kg"},
		{Name: "ratio", Column: "ratio", Type: "decimal"},
	}
	mainConstraints := []tir.FieldConstraints{
		{Field: "price", Constraints: []tir.Constraint{{Kind: "required"}, {Kind: "numeric"}},
			Numeric: &tir.NumericNarrowing{Scale: 2, Currency: "CNY"}},
		{Field: "price_currency", ConstValue: "CNY"},
		{Field: "yen_price", Constraints: []tir.Constraint{{Kind: "numeric"}},
			Numeric: &tir.NumericNarrowing{Scale: 0, Currency: "JPY"}},
		{Field: "yen_price_currency", ConstValue: "JPY"},
		{Field: "stock", Constraints: []tir.Constraint{{Kind: "numeric"}},
			Numeric: &tir.NumericNarrowing{Scale: 0, Unit: "kg"}},
		{Field: "stock_unit", ConstValue: "kg"},
		// decimal has no Numeric descriptor: its precision is fixed by the
		// column definition and MUST NOT be affected by numeric.rounding.
		{Field: "ratio", Constraints: []tir.Constraint{{Kind: "numeric"}}},
	}
	return &tir.BackendIR{
		Version: "0.4",
		Target:  "laravel",
		App:     tir.AppMeta{Name: "procurement", Title: "Procurement"},
		Schema: tir.Schema{Tables: []tir.Table{{
			Name: "products",
			Columns: []tir.Column{
				{Name: "id", Type: "id"},
				{Name: "price", Type: "bigint"},
				{Name: "price_currency", Type: "string", Max: 3},
				{Name: "yen_price", Type: "bigint", Nullable: true},
				{Name: "yen_price_currency", Type: "string", Max: 3},
				{Name: "stock", Type: "bigint"},
				{Name: "stock_unit", Type: "string", Max: 16},
				{Name: "ratio", Type: "decimal", Scale: 2, Nullable: true},
			},
		}}},
		Resources: []tir.Resource{{
			Name:   "Product",
			Table:  "products",
			Fields: main,
		}},
		Endpoints: []tir.Endpoint{{
			Resource:  "Product",
			Style:     "rest_resource",
			Path:      "/products",
			Parameter: "product",
			Actions:   []string{"list", "create", "get", "update", "delete"},
			Validation: tir.EndpointValidation{
				Create: mainConstraints,
				Update: mainConstraints,
			},
		}},
	}
}

const storeRequestRel = "app/Http/Requests/Product/StoreProductRequest.php"

// renderStoreRequest renders a backend target with an overridden rounding mode
// and returns the emitted StoreProductRequest.
func renderStoreRequest(t *testing.T, dir, rounding string) string {
	t.Helper()
	m, err := pipeline.LoadManifest(dir)
	if err != nil {
		t.Fatalf("%s: %v", dir, err)
	}
	if rounding != "" {
		m.Numeric.Rounding = rounding
	}
	out := t.TempDir()
	if err := pipeline.RunBackend(m, narrowingBackendIR(), out); err != nil {
		t.Fatalf("RunBackend(%s): %v", m.Name, err)
	}
	got, err := os.ReadFile(filepath.Join(out, storeRequestRel))
	if err != nil {
		t.Fatalf("%s did not emit %s: %v", m.Name, storeRequestRel, err)
	}
	return string(got)
}

// TestNumericRoundingReachesArtifact is the GAP-006 guard for RFC-0017: the
// target's declared rounding mode must appear in the emitted artifact. If the
// renderer ignored numeric.rounding, every file would still build and every
// other test would stay green — the exact shape of the lifecycle.terminal gap.
func TestNumericRoundingReachesArtifact(t *testing.T) {
	root := repoTemplatesRoot(t)
	targets, err := filepath.Glob(filepath.Join(root, "*", "target.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if len(targets) == 0 {
		t.Fatalf("no target manifests under %s", root)
	}

	// Each mode's expected PHP fragment. These bindings were measured on PHP
	// 8.4; see the batch 2 report for the per-mode probe output.
	wantFragment := map[string]string{
		"half_up":        "PHP_ROUND_HALF_UP",
		"half_even":      "PHP_ROUND_HALF_EVEN",
		"half_down":      "PHP_ROUND_HALF_DOWN",
		"toward_zero":    "(int) ((float) $this->input('yen_price'))",
		"away_from_zero": "floor(",
		"floor":          "(int) floor(",
		"ceiling":        "(int) ceil(",
	}

	for _, manifestPath := range targets {
		dir := filepath.Dir(manifestPath)
		m, err := pipeline.LoadManifest(dir)
		if err != nil {
			t.Fatalf("%s: %v", manifestPath, err)
		}
		if m.Kind != pipeline.KindBackend {
			continue
		}
		t.Run(m.Name, func(t *testing.T) {
			body := renderStoreRequest(t, dir, "")
			if !strings.Contains(body, "prepareForValidation") {
				t.Fatalf("%s: %s has no narrowing cast — integer-stored money/quantity "+
					"would be truncated by the database instead of rounded:\n%s", m.Name, storeRequestRel, body)
			}
			// The declared mode must be named in the file so the artifact is
			// traceable to the manifest that chose it.
			if !strings.Contains(body, m.Numeric.Rounding) {
				t.Errorf("%s: %s does not mention the declared rounding %q:\n%s",
					m.Name, storeRequestRel, m.Numeric.Rounding, body)
			}
			// The CNY field scales by 100; the JPY/kg fields (scale 0) must not
			// be multiplied at all.
			if !strings.Contains(body, "* 100)") {
				t.Errorf("%s: CNY field (scale 2) is not scaled by 100:\n%s", m.Name, body)
			}
			// decimal must never be narrowed.
			if strings.Contains(body, "input('ratio')") {
				t.Errorf("%s: decimal field was narrowed — numeric.rounding MUST NOT affect decimal:\n%s",
					m.Name, body)
			}
			if strings.Contains(body, "input('price_currency')") || strings.Contains(body, "input('stock_unit')") {
				t.Errorf("%s: a satellite constant column was narrowed:\n%s", m.Name, body)
			}

			// Mutating the declared mode must change the emitted bytes. This is
			// the assertion that would fail if rounding were a dead declaration.
			other := "half_even"
			if m.Numeric.Rounding == other {
				other = "half_up"
			}
			mutated := renderStoreRequest(t, dir, other)
			if mutated == body {
				t.Errorf("%s: changing numeric.rounding to %q left %s byte-identical — "+
					"the declaration has no consumer", m.Name, other, storeRequestRel)
			}
			fragment, ok := wantFragment[other]
			if !ok {
				t.Fatalf("no expected fragment for mode %q", other)
			}
			if !strings.Contains(mutated, fragment) {
				t.Errorf("%s: rounding %q should emit %q:\n%s", m.Name, other, fragment, mutated)
			}
		})
	}
}

// TestAllRoundingModesRender pins every one of the seven legal modes to a
// distinct PHP expression, so a mode can never silently degrade into another
// (e.g. away_from_zero falling back to a truncating cast).
func TestAllRoundingModesRender(t *testing.T) {
	dir := filepath.Join(repoTemplatesRoot(t), "laravel")
	want := map[string]string{
		"half_up":        "PHP_ROUND_HALF_UP",
		"half_even":      "PHP_ROUND_HALF_EVEN",
		"half_down":      "PHP_ROUND_HALF_DOWN",
		"toward_zero":    "(int) ((float) $this->input('yen_price'))",
		"away_from_zero": "(int) (((float) $this->input('yen_price')) < 0 ? floor(",
		"floor":          "(int) floor(((float) $this->input('yen_price')))",
		"ceiling":        "(int) ceil(((float) $this->input('yen_price')))",
	}
	seen := map[string]string{}
	for mode, fragment := range want {
		body := renderStoreRequest(t, dir, mode)
		if !strings.Contains(body, fragment) {
			t.Errorf("mode %q: expected %q in output:\n%s", mode, fragment, body)
			continue
		}
		// The mode must not appear as any other mode's fragment either, which
		// would mean two modes render identically.
		for other, otherFragment := range want {
			if other == mode {
				continue
			}
			if otherFragment != fragment && strings.Contains(body, otherFragment) {
				t.Errorf("mode %q output also contains %q (the %s fragment) — modes are not distinct",
					mode, otherFragment, other)
			}
		}
		seen[mode] = body
	}
	if len(seen) != len(want) {
		t.Fatalf("rendered %d of %d modes", len(seen), len(want))
	}
}

// TestManifestRequiresRounding: RFC-0017 makes numeric.rounding mandatory with
// no default (spec/02-kernel.md §2.4.2). A target that omits it must fail to
// load rather than silently inherit a mode.
func TestManifestRequiresRounding(t *testing.T) {
	dir := t.TempDir()
	write := func(body string) {
		if err := os.WriteFile(filepath.Join(dir, "target.yaml"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	base := "name: t\nkind: backend\nskeleton: skeleton\noverlays: overlays\ndriver: generic\nsteps:\n  - op: copy_skeleton\n"

	write(base)
	_, err := pipeline.LoadManifest(dir)
	if err == nil {
		t.Fatal("expected an error when numeric.rounding is absent")
	}
	if !strings.Contains(err.Error(), "numeric.rounding is required") {
		t.Errorf("error should name the missing key, got: %v", err)
	}

	write(base + "numeric:\n  rounding: sideways\n")
	_, err = pipeline.LoadManifest(dir)
	if err == nil {
		t.Fatal("expected an error for an illegal rounding mode")
	}
	if !strings.Contains(err.Error(), "is not a legal mode") {
		t.Errorf("error should reject the mode, got: %v", err)
	}

	write(base + "numeric:\n  rounding: half_up\n  scale_mode: nonsense\n")
	_, err = pipeline.LoadManifest(dir)
	if err == nil {
		t.Fatal("expected an error for an illegal scale_mode")
	}

	write(base + "numeric:\n  rounding: half_up\n")
	if _, err := pipeline.LoadManifest(dir); err != nil {
		t.Fatalf("a legal manifest must load: %v", err)
	}
}

// TestManifestRejectsUnknownKeys keeps a typo like `rouding:` from loading as
// "no rounding declared" — the enum check alone would not catch it.
func TestManifestRejectsUnknownKeys(t *testing.T) {
	dir := t.TempDir()
	body := "name: t\nkind: backend\nskeleton: skeleton\noverlays: overlays\ndriver: generic\nsteps:\n  - op: copy_skeleton\nnumeric:\n  rouding: half_up\n"
	if err := os.WriteFile(filepath.Join(dir, "target.yaml"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := pipeline.LoadManifest(dir); err == nil {
		t.Fatal("expected an error for the misspelled key `rouding`")
	}
}

// TestOfficialTargetsDeclareRounding pins the schema's `required: [numeric]`
// to reality: every shipped target must declare a legal mode, otherwise the
// requirement is a no-op waiting for the first target that forgets it.
func TestOfficialTargetsDeclareRounding(t *testing.T) {
	root := repoTemplatesRoot(t)
	targets, err := filepath.Glob(filepath.Join(root, "*", "target.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if len(targets) == 0 {
		t.Fatalf("no target manifests under %s", root)
	}
	for _, manifestPath := range targets {
		dir := filepath.Dir(manifestPath)
		m, err := pipeline.LoadManifest(dir)
		if err != nil {
			t.Errorf("%s: %v", manifestPath, err)
			continue
		}
		if !pipeline.IsRoundingMode(m.Numeric.Rounding) {
			t.Errorf("%s: numeric.rounding = %q, want one of %v",
				manifestPath, m.Numeric.Rounding, pipeline.RoundingModes)
		}
	}
}

// TestRoundingModeSpaceMatchesSchema keeps the Go enum and the schema enum in
// step; a mode added to one and not the other would be a silent trap.
func TestRoundingModeSpaceMatchesSchema(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(repoTemplatesRoot(t), "..", "schemas", "target.manifest.schema.yaml"))
	if err != nil {
		t.Skipf("schema not readable: %v", err)
	}
	text := string(data)
	for _, mode := range pipeline.RoundingModes {
		if !strings.Contains(text, mode) {
			t.Errorf("mode %q is legal in Go but absent from target.manifest.schema.yaml", mode)
		}
	}
}
