package v2

// action_vocab_test.go — the target-vocabulary contract for the action gate's
// runtime registry (S7c follow-up, the sixth architecture violation).
//
// The gate view (ActionGateView) carries two facts that are *this target's*
// spelling, not the compiler's: the model class the gate resolves a row from,
// and the language scalar each declared field type coerces a CEL variable to.
// Both used to be Go constants — "App\\Models\\" + entity, and a hardcoded
// integer/boolean/string table — which made the gin target's gate view carry a
// PHP class name it can never resolve. These tests pin the replacement: the
// spelling is read from the target manifest, and a target that declares no
// usable spelling fails the build instead of silently borrowing PHP's.
//
// Falsification: each assertion below is paired with a negative in
// conformance (actions.x6 `action_gate_vocab_*`), which tampers a *copy* of the
// templates tree and demands the build go red.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const templatesRoot = "../../../templates"

// TestModelClassComesFromTheTarget pins the first half: the gate's row
// resolution names the class each target's own manifest declares. laravel
// spells a PHP namespace; gin spells a bare Go struct name. Neither spelling
// is in Go — a compiler that hardcoded either would fail this test for the
// other target.
func TestModelClassComesFromTheTarget(t *testing.T) {
	for _, tc := range []struct {
		target string
		want   string
	}{
		{"laravel", `App\Models\Order`},
		{"laravel-cap", `App\Models\Order`},
		{"gin", "Order"},
	} {
		target, err := LoadTarget(filepath.Join(templatesRoot, tc.target+".v2"))
		if err != nil {
			t.Fatalf("%s.v2: %v", tc.target, err)
		}
		got, err := target.ActionModelClass("Order")
		if err != nil {
			t.Errorf("%s.v2 action.model_class: %v", tc.target, err)
			continue
		}
		if got != tc.want {
			t.Errorf("%s.v2 action.model_class = %q, want %q (the class name is the target's declaration, not the compiler's)",
				tc.target, got, tc.want)
		}
	}
}

// TestModelClassRejectsUndeclaredOrPlaceholderlessSpelling is the fail-closed
// half: a target whose model_class is absent, or spells no {entity}
// placeholder, fails the build. The second case is the subtle one — a template
// without the placeholder renders the *same* class for every entity, which is
// a wrong artifact that nothing else would catch.
func TestModelClassRejectsUndeclaredOrPlaceholderlessSpelling(t *testing.T) {
	base := realTargetManifest(t, "laravel")
	// Strip the whole `action:` section, keeping the rest of the manifest
	// loadable so the failure under test is the absent gate vocabulary and
	// not some unrelated parse error.
	noAction := stripActionSection(t, base)
	for _, tc := range []struct {
		name     string
		manifest string
		wantErr  string
	}{
		{
			name:     "no action section",
			manifest: noAction,
			wantErr:  "action.model_class",
		},
		{
			name: "placeholderless template",
			manifest: strings.Replace(base,
				`  model_class: "App\\Models\\{entity}"`,
				`  model_class: "App\\Models\\Order"`, 1),
			wantErr: "{entity}",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			target, err := LoadTarget(writeManifestOnly(t, tc.manifest))
			if err != nil {
				// A shape violation is caught at load time (before any
				// output exists to be silently wrong); an absent section is
				// caught at use. Both are build failures.
				if !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("load-time failure named %q, want %q: %v", tc.wantErr, err.Error(), err)
				}
				return
			}
			if _, err := target.ActionModelClass("Order"); err == nil {
				t.Fatalf("target loaded and resolved a model class; %q must fail the build", tc.wantErr)
			} else if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("use-time failure named %q, want %q: %v", err.Error(), tc.wantErr, err)
			}
		})
	}
}

// TestCelTypesRejectACoercionNoFieldCanReach is the load-time half of the
// closed-set registration: a cel_types key the language table does not spell
// is a value that changes no product, and it fails the load.
//
// The *other* half — a declared type with no coercion — is deliberately NOT a
// load-time failure. It would make every target that renders no action gate
// (every frontend target) declare backend vocabulary it can never consume,
// which is the dead-value shape the closed-set discipline exists to prevent.
// That direction is a use-time failure instead, the same place TypeOf and
// KeyCastExpr enforce their coverage, and it is what CelScalar pins below.
func TestCelTypesRejectACoercionNoFieldCanReach(t *testing.T) {
	base := realTargetManifest(t, "laravel")
	extra := strings.Replace(base,
		"  cel_types:\n    id: int\n",
		"  cel_types:\n    id: int\n    ghost_type: string\n", 1)
	if extra == base {
		t.Fatal("the cel_types table in the laravel manifest no longer has the shape this test tampers with")
	}
	_, err := LoadTarget(writeManifestOnly(t, extra))
	if err == nil {
		t.Error("a cel_types key outside language.types loaded; a value nothing reaches must fail the build")
		return
	}
	if !strings.Contains(err.Error(), "cel_types") || !strings.Contains(err.Error(), "ghost_type") {
		t.Errorf("the orphan coercion failed for another reason: %v", err)
	}
}

// TestCelScalarFailsForAnUndeclaredType pins the use-time half: a declared type
// the target does not spell a coercion for fails the build, never coercing to
// a blank.
func TestCelScalarFailsForAnUndeclaredType(t *testing.T) {
	target, err := LoadTarget(filepath.Join(templatesRoot, "laravel.v2"))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := target.CelScalar("integer"); err != nil || got != "int" {
		t.Errorf("CelScalar(integer) = %q, %v; want \"int\", nil", got, err)
	}
	if got, err := target.CelScalar("boolean"); err != nil || got != "bool" {
		t.Errorf("CelScalar(boolean) = %q, %v; want \"bool\", nil", got, err)
	}
	if _, err := target.CelScalar("ghost_type"); err == nil {
		t.Error("CelScalar(ghost_type) succeeded; a type outside the table must fail the build")
	} else if !strings.Contains(err.Error(), "ghost_type") {
		t.Errorf("the failure did not name the type: %v", err)
	}
}

// TestCelScalarsAreNotTheModelCastTable records *why* cel_types is a second
// table rather than a reuse of language.types: the two disagree, and reusing
// the cast table would hand the CEL runtime a value it cannot coerce with.
// laravel casts a reference to int and a timestamp to datetime, while the CEL
// coercion set is exactly int|bool|string — a datetime cast would fall
// through the runtime's match to its no-coercion default arm, turning a typed
// comparison into a string one.
func TestCelScalarsAreNotTheModelCastTable(t *testing.T) {
	target, err := LoadTarget(filepath.Join(templatesRoot, "laravel.v2"))
	if err != nil {
		t.Fatal(err)
	}
	for _, ty := range []string{"reference", "timestamp"} {
		cast := target.Language.Types[ty]
		cel := target.Action.CelTypes[ty]
		if cast == cel {
			t.Errorf("%s: language.types and action.cel_types both spell %q — the two vocabularies are supposed to differ here; if they converged, this table should be reconsidered", ty, cast)
		}
		if cel != "string" {
			t.Errorf("%s: action.cel_types = %q, want \"string\" (the only non-numeric coercion the CEL runtime applies)", ty, cel)
		}
	}
}

// TestGateViewCarriesNoForeignModelClass is the cross-target assertion the
// architecture rule is really about: the gate view gin builds must not name a
// PHP class. Before the fix this was literally "App\\Models\\Order" for gin.
func TestGateViewCarriesNoForeignModelClass(t *testing.T) {
	r := loadRealBackendTarget(t, "gin")
	be := actionBackendFixture()
	r.SetWire(actionWireFixture())

	ctx, err := buildAppContext(r, be)
	if err != nil {
		t.Fatalf("build app context: %v", err)
	}
	if len(ctx.ActionGates) == 0 {
		t.Fatal("the fixture derives no action gates; the assertion would hold for an empty view")
	}
	for _, g := range ctx.ActionGates {
		if strings.Contains(g.Model, `\`) {
			t.Errorf("gin gate %s resolves rows through %q: a namespaced class name is not this target's spelling", g.Key, g.Model)
		}
		if !strings.HasPrefix(g.Model, g.Entity) {
			t.Errorf("gin gate %s resolves rows through %q, want the entity's own struct name", g.Key, g.Model)
		}
	}
}

// TestCelScalarDiffersPerTargetWhereTheTargetsDisagree is what makes the
// coercion table a real assertion rather than a restatement of the old
// hardcoded function.
//
// The obvious check — "laravel coerces integer to int" — has no teeth: the
// Go constant it replaced said exactly that, so the assertion would hold
// against the very code this batch removed. The falsifiable form is the
// cross-target differential: the two backends disagree (PHP's int against Go's
// int64), so a view built from either target's declaration cannot be produced
// by a single hardcoded table. Restoring the old function turns this red.
func TestCelScalarDiffersPerTargetWhereTheTargetsDisagree(t *testing.T) {
	laravel, err := LoadTarget(filepath.Join(templatesRoot, "laravel.v2"))
	if err != nil {
		t.Fatal(err)
	}
	gin, err := LoadTarget(filepath.Join(templatesRoot, "gin.v2"))
	if err != nil {
		t.Fatal(err)
	}
	php, err := laravel.CelScalar("integer")
	if err != nil {
		t.Fatalf("laravel.v2 declares no coercion for integer: %v", err)
	}
	goSpelling, err := gin.CelScalar("integer")
	if err != nil {
		t.Fatalf("gin.v2 declares no coercion for integer: %v", err)
	}
	if goSpelling == php {
		t.Errorf("both targets coerce integer to %q; the two declarations must be able to differ, or the table is not consulted", goSpelling)
	}
	// The boolean coercion is one both targets happen to spell alike, which
	// is exactly why the differential above is the assertion and this is only
	// the invariant it shares.
	if php, err := laravel.CelScalar("boolean"); err != nil || php != "bool" {
		t.Errorf("laravel.v2 boolean coercion = %q, %v; want \"bool\"", php, err)
	}
	if goSpelling, err := gin.CelScalar("boolean"); err != nil || goSpelling != "bool" {
		t.Errorf("gin.v2 boolean coercion = %q, %v; want \"bool\"", goSpelling, err)
	}
}

// TestGateViewCelTypesFollowTheTargetManifest closes the loop on the artifact
// rather than the table: the gate view gin actually builds must carry gin's
// coercion spelling. This is the end-to-end form of the differential above —
// it fails if anything between the manifest and the view substitutes a
// constant.
func TestGateViewCelTypesFollowTheTargetManifest(t *testing.T) {
	r := loadRealBackendTarget(t, "gin")
	be := actionBackendFixture()
	r.SetWire(actionWireFixture())

	ctx, err := buildAppContext(r, be)
	if err != nil {
		t.Fatalf("build app context: %v", err)
	}
	if len(ctx.ActionGates) == 0 {
		t.Fatal("the fixture derives no action gates; the assertion would hold for an empty view")
	}
	// The fixture's entity carries an `id` (type id) and a `note` (string).
	// gin declares id as int64; a hardcoded PHP table would say int.
	want := map[string]string{"id": "int64", "note": "string"}
	for _, g := range ctx.ActionGates {
		if len(g.CelTypes) == 0 {
			t.Fatalf("gin gate %s carries no CEL coercions; the assertion would hold for an empty map", g.Key)
		}
		for _, p := range g.CelTypes {
			if expected, ok := want[p.Key]; ok && p.Value != expected {
				t.Errorf("gin gate %s coerces %s as %q, want %q (the view must carry this target's declaration)",
					g.Key, p.Key, p.Value, expected)
			}
		}
	}
}

// realTargetManifest reads a shipped target's manifest verbatim.
func realTargetManifest(t *testing.T, name string) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(templatesRoot, name+".v2", manifestName))
	if err != nil {
		t.Fatalf("read %s.v2 manifest: %v", name, err)
	}
	return string(body)
}

// stripActionSection removes the top-level `action:` block — its comment
// header, its key and everything indented under it — from a manifest. A strip
// that finds nothing is an error: the negative would silently degrade into a
// second positive.
func stripActionSection(t *testing.T, manifest string) string {
	t.Helper()
	lines := strings.Split(manifest, "\n")
	key := -1
	for i, line := range lines {
		if line == "action:" {
			key = i
			break
		}
	}
	if key < 0 {
		t.Fatal("the manifest declares no top-level action: section; the negative would compile the untampered target")
	}
	// The section runs from its comment header down to the last indented or
	// blank line before the next top-level key.
	start := key
	for start > 0 && strings.HasPrefix(lines[start-1], "#") {
		start--
	}
	end := key
	for end+1 < len(lines) && (lines[end+1] == "" || strings.HasPrefix(lines[end+1], " ")) {
		end++
	}
	kept := make([]string, 0, len(lines))
	kept = append(kept, lines[:start]...)
	kept = append(kept, lines[end+1:]...)
	return strings.Join(kept, "\n")
}

// writeManifestOnly materializes a target directory carrying nothing but the
// given manifest, so a load-time contract can be exercised without reproducing
// the whole target tree. The registry is not read by LoadTarget.
func writeManifestOnly(t *testing.T, manifest string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, manifestName), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}
