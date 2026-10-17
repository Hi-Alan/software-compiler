package layouttree

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"gopkg.in/yaml.v3"
)

// registryYAML is the pattern's machine-checked contract. It is the parent
// project's registry discipline applied to a PRESENTATION-layer pattern: the
// YAML states the closed sets as data and the Go holds the executing truth, and
// this test is what keeps the two from drifting.
//
// A registry YAML nothing reads is documentation; a registry YAML nothing
// CHECKS is worse, because the day the Go table changes, the YAML keeps stating
// the old contract with the same confidence.
func registryYAML() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return ""
	}
	return filepath.Join(filepath.Dir(file), "..", "..", "patterns", "presentation", "layout.yaml")
}

// registryEntry is the subset of the YAML this lockstep reads. Reading only the
// closed sets is deliberate: the prose (intent, boundaries) is a human document
// and asserting on it would make an edit to a sentence a build failure.
type registryEntry struct {
	Layer            string `yaml:"layer"`
	Anchor           string `yaml:"anchor"`
	MaxDepth         int    `yaml:"max_depth"`
	Arranges         []string
	BlockKinds       []string `yaml:"block_kinds"`
	LegacyPositions  []string `yaml:"legacy_positions"`
	LayoutModes      map[string]struct {
		Slots       []string `yaml:"slots"`
		MainSlot    string   `yaml:"main_slot"`
		Nestable    bool     `yaml:"nestable"`
		DefaultSide string   `yaml:"default_side"`
	} `yaml:"layout_modes"`
}

func loadRegistry(t *testing.T) registryEntry {
	t.Helper()
	body, err := os.ReadFile(registryYAML())
	if err != nil {
		t.Fatalf("layout registry contract is unreadable: %v", err)
	}
	var entry registryEntry
	if err := yaml.Unmarshal(body, &entry); err != nil {
		t.Fatalf("parse layout registry contract: %v", err)
	}
	return entry
}

// TestRegistryModesMatchGoTables is the lockstep for the mode table: the same
// five modes, the same slots in the same order, the same main slot, the same
// nestability and the same default side.
//
// The slot ORDER is asserted rather than the slot SET because the order is what
// the frontend walk and the IR golden depend on: a set comparison would pass on a
// table whose slots were transposed, which is exactly the change that silently
// reorders every rendered page.
func TestRegistryModesMatchGoTables(t *testing.T) {
	entry := loadRegistry(t)
	if len(entry.LayoutModes) != len(Modes) {
		t.Fatalf("registry declares %d modes, Go holds %d (%v vs %v) — the two are one contract",
			len(entry.LayoutModes), len(Modes), ModeNameList(), ModeNameList())
	}
	for name, want := range entry.LayoutModes {
		got, ok := Modes[name]
		if !ok {
			t.Errorf("registry declares mode %q, Go has no such mode", name)
			continue
		}
		if !equalOrdered(want.Slots, got.Slots) {
			t.Errorf("mode %q slots: registry %v, Go %v — the ORDER is the render order, not a set", name, want.Slots, got.Slots)
		}
		if want.MainSlot != got.MainSlot {
			t.Errorf("mode %q main_slot: registry %q, Go %q", name, want.MainSlot, got.MainSlot)
		}
		if want.Nestable != got.Nestable {
			t.Errorf("mode %q nestable: registry %v, Go %v", name, want.Nestable, got.Nestable)
		}
		if want.DefaultSide != got.DefaultSide {
			t.Errorf("mode %q default_side: registry %q, Go %q", name, want.DefaultSide, got.DefaultSide)
		}
		if NestableModes[name] != got.Nestable {
			t.Errorf("mode %q: NestableModes says %v, ModeSpec.Nestable says %v — the two tables must not disagree",
				name, NestableModes[name], got.Nestable)
		}
	}
}

// TestRegistryClosedSetsMatchGo pins the remaining closed sets this package owns:
// the three arrange kinds and the depth ceiling. The registry's other two closed
// sets (block_kinds, legacy_positions) belong to the Expand's tables in
// internal/presentation, and are checked THERE against this package's registry
// file — so each table is checked once, where it lives.
func TestRegistryClosedSetsMatchGo(t *testing.T) {
	entry := loadRegistry(t)
	if !equalOrdered(entry.Arranges, Arranges) {
		t.Errorf("arranges: registry %v, Go %v", entry.Arranges, Arranges)
	}
	if entry.MaxDepth != MaxDepth {
		t.Errorf("max_depth: registry %d, Go %d", entry.MaxDepth, MaxDepth)
	}
	if entry.Layer != "presentation" || entry.Anchor != "view" {
		t.Errorf("layout is a %s/%s pattern; a view-anchored presentation pattern must say so, because patterns/registry/ is gated on an ENTITY registration",
			entry.Layer, entry.Anchor)
	}
}

// TestRegistryDeclaresEveryDiagnosticCode asserts that every code the layout
// pass can emit is named in the registry's `diagnostics` block. A code that fires
// with no registry entry is a code an author reading the contract cannot look up.
func TestRegistryDeclaresEveryDiagnosticCode(t *testing.T) {
	body, err := os.ReadFile(registryYAML())
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Diagnostics []struct {
			Code string `yaml:"code"`
		} `yaml:"diagnostics"`
	}
	if err := yaml.Unmarshal(body, &doc); err != nil {
		t.Fatal(err)
	}
	declared := map[string]bool{}
	for _, d := range doc.Diagnostics {
		declared[d.Code] = true
	}
	// Every code layouttree's validators can produce, plus the two the Expand
	// itself raises. This list is the test's own statement of what the pass emits:
	// a new code in the pass that is not added here fails, which is the point.
	for _, code := range []string{"PRES-009", "PRES-018", "PRES-019", "PRES-051", "PRES-052", "PRES-053", "PRES-054", "PRES-055"} {
		if !declared[code] {
			t.Errorf("layout can emit %s but the registry contract does not declare it", code)
		}
	}
	if len(doc.Diagnostics) != 8 {
		t.Errorf("registry declares %d layout diagnostics, Go can emit 8 — a declared code nothing emits is a contract promising a refusal that does not happen",
			len(doc.Diagnostics))
	}
}

// equalOrdered compares two string slices position by position. Deliberately not
// a set comparison: for the slot lists order IS the contract (it is the render
// order and the IR golden's order), and for arranges it is the diagnostic's
// quoted order, which an author reads as the set's spelling.
func equalOrdered(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
