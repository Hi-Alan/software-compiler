package presentation_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/layouttree"
	"github.com/Alan/SoftwareCompiler/internal/presentation"
	"github.com/Alan/SoftwareCompiler/internal/prespec"
	"gopkg.in/yaml.v3"
)

func listView(id string, layout *prespec.LayoutDecl) prespec.View {
	return prespec.View{ID: id, Entity: "Invoice", Kind: "list", Layout: layout}
}

func diagCodes(ds []diagnostic.Diagnostic) []string {
	out := make([]string, 0, len(ds))
	for _, d := range ds {
		out = append(out, d.Code)
	}
	return out
}

func hasDiag(ds []diagnostic.Diagnostic, code string) bool {
	for _, d := range ds {
		if d.Code == code {
			return true
		}
	}
	return false
}

func diagMessage(ds []diagnostic.Diagnostic, code string) string {
	for _, d := range ds {
		if d.Code == code {
			return d.Message
		}
	}
	return ""
}

func mainSlot() prespec.LayoutSlot { return prespec.LayoutSlot{IsMain: true} }

func statBarSlot() prespec.LayoutSlot {
	return prespec.LayoutSlot{Blocks: []prespec.LayoutBlock{{Kind: "stat-bar"}}}
}

// --- the additive case ------------------------------------------------------

// TestExpandLayoutsIgnoresViewsWithoutOne: a view that declares no layout yields
// no Layout and no diagnostic. That is the additive case (00-decisions §8) —
// every page in the tree before this batch renders exactly as it did, and a
// missing field must not become a new failure.
func TestExpandLayoutsIgnoresViewsWithoutOne(t *testing.T) {
	spec := &prespec.Spec{Version: "0.1", App: "app", Views: []prespec.View{
		{ID: "invoice.list", Entity: "Invoice", Kind: "list"},
	}}
	layouts, diags := presentation.ExpandLayouts(spec)
	if len(diags) != 0 {
		t.Fatalf("a spec with no layout must produce no diagnostics, got %v", diagCodes(diags))
	}
	if len(layouts) != 0 {
		t.Fatalf("a spec with no layout must produce no layouts, got %d", len(layouts))
	}
	// A nil spec is the no-PS shape and must not panic.
	if l, d := presentation.ExpandLayouts(nil); len(l) != 0 || len(d) != 0 {
		t.Fatalf("a nil spec must expand to nothing, got %d layouts / %d diagnostics", len(l), len(d))
	}
}

// --- the five modes, end to end through the Expand --------------------------

// TestExpandLayoutsAcceptsEachOfTheFiveModes walks all five modes through the
// Expand itself (not the tree package alone) and asserts each is accepted and
// keeps its identity on the returned Layout.
//
// It is the Expand-level half of "5 modes migrated": the tree tests prove the
// parser, this proves the pass that runs in the pipeline accepts them and carries
// the mode's name onto the carrier the frontend reads.
func TestExpandLayoutsAcceptsEachOfTheFiveModes(t *testing.T) {
	cases := []struct {
		mode  string
		slots map[string]prespec.LayoutSlot
	}{
		{"side-main", map[string]prespec.LayoutSlot{"side": statBarSlot()}},
		{"dbl-side", map[string]prespec.LayoutSlot{"start": statBarSlot(), "end": statBarSlot()}},
		{"stack-2", map[string]prespec.LayoutSlot{"top": statBarSlot(), "bottom": mainSlot()}},
		{"stack-3", map[string]prespec.LayoutSlot{"top": statBarSlot(), "middle": mainSlot(), "bottom": statBarSlot()}},
		{"nsew", map[string]prespec.LayoutSlot{"north": statBarSlot(), "south": statBarSlot(), "center": mainSlot()}},
	}
	if len(cases) != 5 {
		t.Fatalf("this test enumerates the five migrated modes; it holds %d", len(cases))
	}
	for _, tc := range cases {
		t.Run(tc.mode, func(t *testing.T) {
			spec := &prespec.Spec{Version: "0.1", App: "app", Views: []prespec.View{
				listView("invoice.list", &prespec.LayoutDecl{Mode: tc.mode, Slots: tc.slots}),
			}}
			layouts, diags := presentation.ExpandLayouts(spec)
			if len(diags) != 0 {
				t.Fatalf("mode %q must be accepted by the Expand, got %v (%s)", tc.mode, diagCodes(diags), diags[0].Message)
			}
			if len(layouts) != 1 {
				t.Fatalf("mode %q produced %d layouts, want 1", tc.mode, len(layouts))
			}
			got := layouts[0]
			if got.Tree.Mode != tc.mode {
				t.Errorf("mode %q reached the carrier as %q", tc.mode, got.Tree.Mode)
			}
			if got.ViewID != "invoice.list" || got.Entity != "Invoice" {
				t.Errorf("the carrier lost its identity: %+v", got)
			}
			if got.Legacy {
				t.Errorf("a mode+slots declaration must not be marked legacy")
			}
		})
	}
}

// --- PRES-019: list only ----------------------------------------------------

// TestExpandLayoutsRefusesLayoutOnANonListView: PRES-019. The refusal must come
// BEFORE any tree finding, because a form view's "missing" slots are not what
// went wrong — the view kind is — and a diagnostic that led with a slot complaint
// would send the author looking in the wrong place.
func TestExpandLayoutsRefusesLayoutOnANonListView(t *testing.T) {
	for _, kind := range []string{"form", "api"} {
		t.Run(kind, func(t *testing.T) {
			spec := &prespec.Spec{Version: "0.1", App: "app", Views: []prespec.View{
				{ID: "invoice." + kind, Entity: "Invoice", Kind: kind, Mode: "edit",
					Fields: []string{"title"},
					Layout: &prespec.LayoutDecl{Mode: "stack-2", Slots: map[string]prespec.LayoutSlot{
						"top": statBarSlot(), "bottom": mainSlot(),
					}}},
			}}
			layouts, diags := presentation.ExpandLayouts(spec)
			if !hasDiag(diags, "PRES-019") {
				t.Fatalf("a layout on a %s view must be PRES-019, got %v", kind, diagCodes(diags))
			}
			if len(diags) != 1 {
				t.Fatalf("PRES-019 must be the only finding: the view kind is the whole problem, got %v", diagCodes(diags))
			}
			if len(layouts) != 0 {
				t.Errorf("a refused layout must not reach the carrier")
			}
			if msg := diagMessage(diags, "PRES-019"); !strings.Contains(msg, "groups/blocks") {
				t.Errorf("the PRES-019 message does not say where a form's regions live: %s", msg)
			}
		})
	}
}

// --- PRES-018: legacy positions ---------------------------------------------

// TestExpandLayoutsLegacyPositionOutsideClosedSet: PRES-018, checked on the
// DECLARATION. This is the test that has to live here and not in layouttree: by
// the time a tree exists the block has been routed into a slot and the bad
// spelling is gone, so a tree-level check would find nothing at all.
func TestExpandLayoutsLegacyPositionOutsideClosedSet(t *testing.T) {
	spec := &prespec.Spec{Version: "0.1", App: "app", Views: []prespec.View{
		listView("invoice.list", &prespec.LayoutDecl{Blocks: []prespec.LayoutBlock{
			{Kind: "stat-bar", Position: "floating"},
		}}),
	}}
	_, diags := presentation.ExpandLayouts(spec)
	if !hasDiag(diags, "PRES-018") {
		t.Fatalf("an unknown legacy position must be PRES-018, got %v", diagCodes(diags))
	}
	if msg := diagMessage(diags, "PRES-018"); !strings.Contains(msg, "top | bottom | sidebar") {
		t.Errorf("the PRES-018 message does not quote the closed set: %s", msg)
	}
}

// TestExpandLayoutsAcceptsEveryLegacyPosition: the other side of PRES-018 — all
// three words are legal, and each lands somewhere specific. A table that refused
// `sidebar` would pass the refusal test above while making the legacy form
// unusable.
func TestExpandLayoutsAcceptsEveryLegacyPosition(t *testing.T) {
	for _, pos := range []string{"top", "bottom", "sidebar"} {
		t.Run(pos, func(t *testing.T) {
			spec := &prespec.Spec{Version: "0.1", App: "app", Views: []prespec.View{
				listView("invoice.list", &prespec.LayoutDecl{Blocks: []prespec.LayoutBlock{
					{Kind: "stat-bar", Position: pos},
					{Kind: "filter-bar", Position: "top"},
				}}),
			}}
			layouts, diags := presentation.ExpandLayouts(spec)
			if len(diags) != 0 {
				t.Fatalf("position %q must be legal, got %v (%s)", pos, diagCodes(diags), diags[0].Message)
			}
			if len(layouts) != 1 || !layouts[0].Legacy {
				t.Fatalf("position %q produced %+v, want one legacy layout", pos, layouts)
			}
			if len(layouts[0].Blocks) != 2 {
				t.Errorf("position %q lost a block: %+v", pos, layouts[0].Blocks)
			}
		})
	}
}

// TestLegacyLayoutIsMarkedLegacy: the flag is what tells the frontend the nesting
// it is rendering was DERIVED rather than written. Without it a reader of the
// emitted page could not tell a synthesized side-main from an authored one, and
// the "why is there a sidebar inside a bottom slot" question has no answer in the
// artifact.
func TestLegacyLayoutIsMarkedLegacy(t *testing.T) {
	modeForm := &prespec.Spec{Version: "0.1", App: "app", Views: []prespec.View{
		listView("invoice.list", &prespec.LayoutDecl{Mode: "stack-2", Slots: map[string]prespec.LayoutSlot{
			"top": statBarSlot(), "bottom": mainSlot(),
		}}),
	}}
	legacyForm := &prespec.Spec{Version: "0.1", App: "app", Views: []prespec.View{
		listView("invoice.list", &prespec.LayoutDecl{Blocks: []prespec.LayoutBlock{{Kind: "stat-bar", Position: "top"}}}),
	}}
	modeLayouts, _ := presentation.ExpandLayouts(modeForm)
	legacyLayouts, _ := presentation.ExpandLayouts(legacyForm)
	if modeLayouts[0].Legacy {
		t.Error("a mode+slots declaration must not be marked legacy")
	}
	if !legacyLayouts[0].Legacy {
		t.Error("a blocks declaration must be marked legacy — its nesting was synthesized")
	}
	// Both must still produce a tree the frontend can walk; the flag is metadata,
	// not a different shape.
	if modeLayouts[0].Tree.Type != layouttree.NodeTemplate || legacyLayouts[0].Tree.Type != layouttree.NodeTemplate {
		t.Error("both authoring forms must normalize to the same tree shape")
	}
}

// --- PRES-009: the region-kind closed set -----------------------------------

// TestExpandLayoutsRefusesUnregisteredBlockKind covers PRES-009.
//
// `related-list` was this test's third case until S6a batch 3 registered it. It
// stays in the list — as a POSITIVE control rather than a negative one, asserted
// separately below — because a closed-set test that only ever names kinds the
// compiler rejects cannot tell "the set is enforced" from "the set is empty",
// and swapping it for another unregistered name would quietly give that up.
func TestExpandLayoutsRefusesUnregisteredBlockKind(t *testing.T) {
	for _, kind := range []string{"pie-chart", "Stat-Bar", "annotate", ""} {
		spec := &prespec.Spec{Version: "0.1", App: "app", Views: []prespec.View{
			listView("invoice.list", &prespec.LayoutDecl{Mode: "stack-2", Slots: map[string]prespec.LayoutSlot{
				"top": {Blocks: []prespec.LayoutBlock{{Kind: kind}}}, "bottom": mainSlot(),
			}}),
		}}
		_, diags := presentation.ExpandLayouts(spec)
		if len(diags) == 0 {
			t.Fatalf("block kind %q must be refused", kind)
		}
		if kind == "" {
			if !hasDiag(diags, "PRES-001") {
				t.Errorf("a block with no kind must be PRES-001, got %v", diagCodes(diags))
			}
			continue
		}
		if !hasDiag(diags, "PRES-009") {
			t.Fatalf("block kind %q must be PRES-009, got %v", kind, diagCodes(diags))
		}
		if msg := diagMessage(diags, "PRES-009"); !strings.Contains(msg, "breakdown-table") {
			t.Errorf("the PRES-009 message does not quote the closed set: %s", msg)
		}
	}
}

// TestExpandLayoutsAcceptsEveryRegisteredBlockKind is the positive control for
// the sibling above: every kind the registry declares must be ACCEPTED.
//
// Without it the two together still leave a hole — a closed set that rejected
// everything would pass the refusal test on its own. This walks the registry's
// own list rather than a literal here, so a kind added to the registry without a
// rule behind it fails THIS test (as PRES-030, from the parameters read) rather
// than passing silently and rendering as a region nothing draws.
func TestExpandLayoutsAcceptsEveryRegisteredBlockKind(t *testing.T) {
	// The registry's own list, read rather than re-listed here: a kind added to
	// the registry without a rule behind it then fails THIS test (as PRES-030,
	// from the parameters read) rather than passing silently and rendering as a
	// region nothing draws.
	body, err := os.ReadFile(filepath.Join("..", "..", "patterns", "presentation", "layout.yaml"))
	if err != nil {
		t.Fatalf("layout registry contract is unreadable: %v", err)
	}
	var entry struct {
		BlockKinds []string `yaml:"block_kinds"`
	}
	if err := yaml.Unmarshal(body, &entry); err != nil {
		t.Fatal(err)
	}
	for _, kind := range entry.BlockKinds {
		block := prespec.LayoutBlock{Kind: kind}
		if kind == "related-list" {
			// The one kind whose parameters are required; the missing-relation
			// half is TestExpandLayoutsRefusesRelatedListWithoutRelation.
			block.Params = map[string]any{"relation": "children"}
		}
		spec := &prespec.Spec{Version: "0.1", App: "app", Views: []prespec.View{
			listView("invoice.list", &prespec.LayoutDecl{Mode: "stack-2", Slots: map[string]prespec.LayoutSlot{
				"top": {Blocks: []prespec.LayoutBlock{block}}, "bottom": mainSlot(),
			}}),
		}}
		if _, diags := presentation.ExpandLayouts(spec); len(diags) != 0 {
			t.Errorf("registered block kind %q must be accepted, got %v", kind, diagCodes(diags))
		}
	}
}

// TestBlockKindCheckedAllTheWayDownTheTree: a block nested three levels inside an
// arrange group is still checked. The kind check walks the TREE rather than the
// declaration's own `blocks` list, so a kind that only appears inside a nested
// template cannot slip past — the whole reason the check reads the tree.
func TestBlockKindCheckedAllTheWayDownTheTree(t *testing.T) {
	spec := &prespec.Spec{Version: "0.1", App: "app", Views: []prespec.View{
		listView("invoice.list", &prespec.LayoutDecl{Mode: "stack-2", Slots: map[string]prespec.LayoutSlot{
			"top": statBarSlot(),
			"bottom": {Nested: &prespec.LayoutDecl{Mode: "stack-2", Slots: map[string]prespec.LayoutSlot{
				"top": {Arrange: &prespec.LayoutArrange{Arrange: "row", Items: []prespec.LayoutArrangeItem{
					{Block: &prespec.LayoutBlock{Kind: "sparkline"}},
				}}},
				"bottom": mainSlot(),
			}}},
		}}),
	}}
	_, diags := presentation.ExpandLayouts(spec)
	if !hasDiag(diags, "PRES-009") {
		t.Fatalf("an unregistered kind three levels down must still be PRES-009, got %v", diagCodes(diags))
	}
}

// --- block identity ---------------------------------------------------------

// TestBlockIDsAreDerivedAndStable: an unstated id is derived as `<kind>` or
// `<kind>-N`, counted per kind. The per-kind counting is the property that
// matters: appending a second stat-bar must not renumber the first, so a
// declaration change that adds a region leaves every existing id — and therefore
// every golden and every frontend diff — untouched.
func TestBlockIDsAreDerivedAndStable(t *testing.T) {
	spec := &prespec.Spec{Version: "0.1", App: "app", Views: []prespec.View{
		listView("invoice.list", &prespec.LayoutDecl{Mode: "stack-2", Slots: map[string]prespec.LayoutSlot{
			"top": {Blocks: []prespec.LayoutBlock{
				{Kind: "stat-bar"}, {Kind: "breakdown-table"}, {Kind: "stat-bar"},
			}},
			"bottom": mainSlot(),
		}}),
	}}
	layouts, diags := presentation.ExpandLayouts(spec)
	if len(diags) != 0 {
		t.Fatalf("three blocks of two kinds must be legal, got %v (%s)", diagCodes(diags), diags[0].Message)
	}
	seen := map[string]bool{}
	for _, b := range layouts[0].Blocks {
		if seen[b.ID] {
			t.Errorf("derived id %q is used twice", b.ID)
		}
		seen[b.ID] = true
	}
	for i, want := range []string{"stat-bar", "breakdown-table", "stat-bar-2"} {
		if got := layouts[0].Blocks[i].ID; got != want {
			t.Errorf("block[%d] id = %q, want %q (all: %+v)", i, got, want, layouts[0].Blocks)
		}
	}
}

// TestExplicitBlockIDWinsAndDuplicatesAreRefused: a declared id is the author's
// and is used verbatim; a duplicate is PRES-001, because one id addresses one
// region and a duplicate would render the same content in two places.
func TestExplicitBlockIDWinsAndDuplicatesAreRefused(t *testing.T) {
	ok := &prespec.Spec{Version: "0.1", App: "app", Views: []prespec.View{
		listView("invoice.list", &prespec.LayoutDecl{Mode: "stack-2", Slots: map[string]prespec.LayoutSlot{
			"top":    {Blocks: []prespec.LayoutBlock{{ID: "headline", Kind: "stat-bar"}}},
			"bottom": mainSlot(),
		}}),
	}}
	layouts, diags := presentation.ExpandLayouts(ok)
	if len(diags) != 0 {
		t.Fatalf("a declared id must be accepted, got %v", diagCodes(diags))
	}
	if layouts[0].Blocks[0].ID != "headline" {
		t.Errorf("the declared id was not used: %q", layouts[0].Blocks[0].ID)
	}

	dup := &prespec.Spec{Version: "0.1", App: "app", Views: []prespec.View{
		listView("invoice.list", &prespec.LayoutDecl{Mode: "stack-2", Slots: map[string]prespec.LayoutSlot{
			"top":    {Blocks: []prespec.LayoutBlock{{ID: "same", Kind: "stat-bar"}}},
			"bottom": {Blocks: []prespec.LayoutBlock{{ID: "same", Kind: "filter-bar"}}},
		}}),
	}}
	_, dupDiags := presentation.ExpandLayouts(dup)
	if !hasDiag(dupDiags, "PRES-001") {
		t.Fatalf("two regions sharing an id must be PRES-001, got %v", diagCodes(dupDiags))
	}
}

// --- the batch's own diagnostics reach the pipeline -------------------------

// TestExpandLayoutsDiagnosticsCarryLocationAndSource: every finding locates
// itself in the document and names its source view. A layout diagnostic without a
// location is one an author cannot act on, and the traceability rule
// (TestLocatableDiagnosticsHaveSourceRef) applies to any diagnostic that claims
// a location at all.
func TestExpandLayoutsDiagnosticsCarryLocationAndSource(t *testing.T) {
	spec := &prespec.Spec{Version: "0.1", App: "app", Views: []prespec.View{
		listView("invoice.list", &prespec.LayoutDecl{Mode: "stack-2", Slots: map[string]prespec.LayoutSlot{
			"top":    {Blocks: []prespec.LayoutBlock{{Kind: "sparkline"}}},
			"bottom": mainSlot(), "sidebar": statBarSlot(),
		}}),
	}}
	_, diags := presentation.ExpandLayouts(spec)
	if len(diags) == 0 {
		t.Fatal("this declaration has two defects and must report them")
	}
	for _, d := range diags {
		if d.Location == "" {
			t.Errorf("%s has no Location", d.Code)
		}
		if d.Source == nil {
			t.Errorf("%s has no SourceRef", d.Code)
			continue
		}
		if !strings.Contains(d.Source.Element, "invoice.list") {
			t.Errorf("%s SourceRef %q does not name the declaring view", d.Code, d.Source.Element)
		}
		if d.Severity != diagnostic.SeverityError {
			t.Errorf("%s is a refusal and must be an error, got %v", d.Code, d.Severity)
		}
	}
	// Both defects must be reported: a bad kind in `top` must not hide the bad
	// slot name, or fixing one author mistake reveals the next only on a rebuild.
	if !hasDiag(diags, "PRES-009") || !hasDiag(diags, "PRES-052") {
		t.Errorf("both defects must be reported together, got %v", diagCodes(diags))
	}
}

// TestLayoutByViewIndexesTheExpandedSet: the index the projection reads. A view
// with no layout must be ABSENT from it, not present with an empty Layout — the
// difference between "this page arranges itself" and "this page's arrangement
// was dropped", which the frontend cannot otherwise tell apart.
func TestLayoutByViewIndexesTheExpandedSet(t *testing.T) {
	spec := &prespec.Spec{Version: "0.1", App: "app", Views: []prespec.View{
		listView("invoice.list", &prespec.LayoutDecl{Mode: "stack-2", Slots: map[string]prespec.LayoutSlot{
			"top": statBarSlot(), "bottom": mainSlot(),
		}}),
		{ID: "customer.list", Entity: "Customer", Kind: "list"},
	}}
	layouts, diags := presentation.ExpandLayouts(spec)
	if len(diags) != 0 {
		t.Fatalf("unexpected diagnostics: %v", diagCodes(diags))
	}
	index := presentation.LayoutByView(layouts)
	if _, ok := index["invoice.list"]; !ok {
		t.Error("the view that declared a layout is missing from the index")
	}
	if _, ok := index["customer.list"]; ok {
		t.Error("a view with no layout must be absent from the index, not present with an empty Layout")
	}
}
