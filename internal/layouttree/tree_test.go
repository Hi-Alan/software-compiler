package layouttree

import (
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/prespec"
)

// finding collects the codes ValidateDeclaration emits, in order.
type finding struct {
	Code string
	Path string
	Msg  string
}

func validate(d *prespec.LayoutDecl) []finding {
	var got []finding
	tree := Parse(d)
	ValidateDeclaration(d, tree, "layout", func(code, path, msg string) {
		got = append(got, finding{code, path, msg})
	})
	return got
}

func codes(fs []finding) []string {
	out := make([]string, 0, len(fs))
	for _, f := range fs {
		out = append(out, f.Code)
	}
	return out
}

func mainOnly() prespec.LayoutSlot { return prespec.LayoutSlot{IsMain: true} }

func blockSlot(b ...prespec.LayoutBlock) prespec.LayoutSlot {
	return prespec.LayoutSlot{Blocks: b}
}

func statBar() prespec.LayoutBlock { return prespec.LayoutBlock{Kind: "stat-bar"} }

func filterBar() prespec.LayoutBlock { return prespec.LayoutBlock{Kind: "filter-bar"} }

// --- the five modes, one golden tree each ---------------------------------

// TestEachModeParsesToItsDeclaredSlots walks the five modes and asserts the
// tree the parser produced against the mode's own declared slot list. It is the
// T0 half of "5 modes are migrated": a mode whose slots silently vanished would
// otherwise only show up as a page missing a region.
func TestEachModeParsesToItsDeclaredSlots(t *testing.T) {
	cases := []struct {
		mode  string
		slots map[string]prespec.LayoutSlot
	}{
		{"side-main", map[string]prespec.LayoutSlot{"side": blockSlot(statBar())}},
		{"dbl-side", map[string]prespec.LayoutSlot{"start": blockSlot(filterBar()), "end": blockSlot(statBar())}},
		{"stack-2", map[string]prespec.LayoutSlot{"top": blockSlot(statBar()), "bottom": mainOnly()}},
		{"stack-3", map[string]prespec.LayoutSlot{
			"top": blockSlot(statBar()), "middle": mainOnly(), "bottom": blockSlot(filterBar()),
		}},
		{"nsew", map[string]prespec.LayoutSlot{
			"north": blockSlot(statBar()), "south": blockSlot(filterBar()), "center": mainOnly(),
		}},
	}
	for _, tc := range cases {
		t.Run(tc.mode, func(t *testing.T) {
			got := validate(&prespec.LayoutDecl{Mode: tc.mode, Slots: tc.slots})
			if len(got) != 0 {
				t.Fatalf("mode %q must be legal, got %v (%s)", tc.mode, codes(got), got[0].Msg)
			}
			tree := Parse(&prespec.LayoutDecl{Mode: tc.mode, Slots: tc.slots})
			if tree.Type != NodeTemplate || tree.Mode != tc.mode {
				t.Fatalf("root node = %s/%s, want template/%s", tree.Type, tree.Mode, tc.mode)
			}
			// Every slot the author filled is present, and the slots that are
			// present appear in the mode's declared order — a prefix-in-order
			// check, not an equality check, because an unfilled slot is simply
			// absent from the tree.
			want := Modes[tc.mode].Slots
			if len(tree.Slots) == 0 {
				t.Fatalf("mode %q parsed to a tree with no slots", tc.mode)
			}
			cursor := 0
			for _, s := range tree.Slots {
				for cursor < len(want) && want[cursor] != s.Name {
					cursor++
				}
				if cursor == len(want) {
					t.Fatalf("slot %q is out of the mode's declared order %v", s.Name, want)
				}
				cursor++
			}
			if CountMain(tree) != 1 {
				t.Fatalf("mode %q tree has %d $main markers, want exactly 1", tc.mode, CountMain(tree))
			}
		})
	}
}

// TestSideMainDefaultsToEndAndHonoursStart: `side` defaults to end and an
// explicit `start` survives. The default matters because the emitted CSS class
// differs between the two, and a default that silently read as `start` would put
// every unstated side-main's region on the wrong side.
func TestSideMainDefaultsToEndAndHonoursStart(t *testing.T) {
	end := Parse(&prespec.LayoutDecl{Mode: "side-main", Slots: map[string]prespec.LayoutSlot{"side": blockSlot(statBar())}})
	if end.Side != DefaultSideEnd {
		t.Errorf("side-main with no `side` = %q, want %q", end.Side, DefaultSideEnd)
	}
	start := Parse(&prespec.LayoutDecl{Mode: "side-main", Side: "start", Slots: map[string]prespec.LayoutSlot{"side": blockSlot(statBar())}})
	if start.Side != DefaultSideStart {
		t.Errorf("side-main side: start = %q", start.Side)
	}
	// A mode other than side-main carries no side at all: the field would render
	// a class the mode's own template does not have.
	stack := Parse(&prespec.LayoutDecl{Mode: "stack-2", Side: "start", Slots: map[string]prespec.LayoutSlot{"top": blockSlot(statBar()), "bottom": mainOnly()}})
	if stack.Side != "" {
		t.Errorf("stack-2 with `side: start` parsed to side %q — the field is side-main's alone", stack.Side)
	}
}

// --- arrange ---------------------------------------------------------------

// TestArrangeKindsAndGridColumnsDefault: the three arrange kinds parse, and a
// grid with no column count gets two. The default is asserted because a grid
// with no column count has no geometry at all — `repeat(0, ...)` is not a
// layout, it is an empty page.
func TestArrangeKindsAndGridColumnsDefault(t *testing.T) {
	for _, kind := range Arranges {
		// The group carries $main itself, so the mode's other slot must not
		// carry a second one — exactly one is the contract.
		slot := prespec.LayoutSlot{Arrange: &prespec.LayoutArrange{
			Arrange: kind,
			Items:   []prespec.LayoutArrangeItem{{Block: &prespec.LayoutBlock{Kind: "stat-bar"}}, {IsMain: true}},
		}}
		d := &prespec.LayoutDecl{Mode: "stack-2", Slots: map[string]prespec.LayoutSlot{"top": slot, "bottom": blockSlot(filterBar())}}
		got := validate(d)
		if len(got) != 0 {
			t.Fatalf("arrange %q must be legal, got %v", kind, codes(got))
		}
		tree := Parse(d)
		arr := findArrange(tree)
		if arr == nil {
			t.Fatalf("arrange %q did not survive parsing", kind)
		}
		if arr.Arrange != kind {
			t.Errorf("arrange = %q, want %q", arr.Arrange, kind)
		}
		if kind == "grid" && arr.Columns != 2 {
			t.Errorf("a grid with no columns parsed to %d, want the 2-column default", arr.Columns)
		}
	}
	stated := prespec.LayoutSlot{Arrange: &prespec.LayoutArrange{
		Arrange: "grid", Columns: 4,
		Items: []prespec.LayoutArrangeItem{{Block: &prespec.LayoutBlock{Kind: "stat-bar"}}, {IsMain: true}},
	}}
	tree := Parse(&prespec.LayoutDecl{Mode: "stack-2", Slots: map[string]prespec.LayoutSlot{"top": stated, "bottom": blockSlot(filterBar())}})
	if arr := findArrange(tree); arr == nil || arr.Columns != 4 {
		t.Errorf("an explicit grid column count must survive parsing")
	}
}

// TestArrangeCarryingMainKeepsTheTableInItsFlow: a group holding $main renders
// the record table inside the group's own flow rather than hoisting it out. If it
// were hoisted, a page declaring "filter bar and table side by side" would get a
// table above the row instead — a layout that compiles and reads wrong.
func TestArrangeCarryingMainKeepsTheTableInItsFlow(t *testing.T) {
	slot := prespec.LayoutSlot{Arrange: &prespec.LayoutArrange{
		Arrange: "row",
		Items:   []prespec.LayoutArrangeItem{{Block: &prespec.LayoutBlock{Kind: "filter-bar"}}, {IsMain: true}},
	}}
	d := &prespec.LayoutDecl{Mode: "stack-2", Slots: map[string]prespec.LayoutSlot{"bottom": slot}}
	if got := validate(d); len(got) != 0 {
		t.Fatalf("an arrange group carrying $main must be legal, got %v", codes(got))
	}
	tree := Parse(d)
	arr := findArrange(tree)
	if arr == nil {
		t.Fatal("arrange group did not survive parsing")
	}
	if CountMain(*arr) != 1 {
		t.Fatalf("the $main inside the arrange group was lost: group main count = %d", CountMain(*arr))
	}
	if len(arr.Blocks) != 1 || arr.Blocks[0].Kind != "filter-bar" {
		t.Fatalf("the group's block list = %v, want one filter-bar", arr.Blocks)
	}
}

// TestArrangeKeepsItemsAfterMain: an arrange group is a flow, so the marker's
// position among its items is the author's statement of where the table sits.
// Stopping at the marker dropped every later item with no finding, and the page
// rendered a group that was missing a region its declaration names.
func TestArrangeKeepsItemsAfterMain(t *testing.T) {
	slot := prespec.LayoutSlot{Arrange: &prespec.LayoutArrange{
		Arrange: "stack",
		Items:   []prespec.LayoutArrangeItem{{IsMain: true}, {Block: &prespec.LayoutBlock{Kind: "stat-bar"}}},
	}}
	d := &prespec.LayoutDecl{Mode: "stack-2", Slots: map[string]prespec.LayoutSlot{"bottom": slot}}
	if got := validate(d); len(got) != 0 {
		t.Fatalf("[$main, block] is a legal group, got %v", codes(got))
	}
	arr := findArrange(Parse(d))
	if arr == nil {
		t.Fatal("arrange group did not survive parsing")
	}
	if len(arr.Blocks) != 1 || arr.Blocks[0].Kind != "stat-bar" {
		t.Fatalf("the item after $main was dropped: group blocks = %v, want one stat-bar", arr.Blocks)
	}
	if CountMain(*arr) != 1 {
		t.Fatalf("the $main inside the group was lost: main count = %d", CountMain(*arr))
	}
}

// TestArrangeWithTwoMainsIsPres053: with the walk stopping at the first marker,
// a second one was unreachable and the page rendered one table while its
// declaration stated two. Both survive parsing now, so the count check fires.
func TestArrangeWithTwoMainsIsPres053(t *testing.T) {
	slot := prespec.LayoutSlot{Arrange: &prespec.LayoutArrange{
		Arrange: "stack",
		Items:   []prespec.LayoutArrangeItem{{IsMain: true}, {IsMain: true}},
	}}
	got := validate(&prespec.LayoutDecl{Mode: "stack-2", Slots: map[string]prespec.LayoutSlot{"bottom": slot}})
	if !hasCode(got, "PRES-053") {
		t.Fatalf("two $main markers in one group must be PRES-053, got %v", codes(got))
	}
}

// TestNestedMainIsNotCountedTwice: stack-3's `middle` defaults to $main when the
// declaration states no marker. A nested template that DOES state one is the
// page's table, so the default must not inject a second one above it — that
// produced PRES-053 against a declaration that named the marker exactly once.
func TestNestedMainIsNotCountedTwice(t *testing.T) {
	nested := prespec.LayoutSlot{Nested: &prespec.LayoutDecl{Mode: "side-main", Slots: map[string]prespec.LayoutSlot{
		"main": mainOnly(),
		"side": blockSlot(statBar()),
	}}}
	d := &prespec.LayoutDecl{Mode: "stack-3", Slots: map[string]prespec.LayoutSlot{
		"top":    nested,
		"bottom": blockSlot(filterBar()),
	}}
	got := validate(d)
	if hasCode(got, "PRES-053") {
		t.Fatalf("the nested $main must satisfy the default, got %v", codes(got))
	}
	if n := CountMain(Parse(d)); n != 1 {
		t.Fatalf("the parsed tree carries %d $main markers, want 1", n)
	}
}

// TestSlotsWithoutModeIsPres001: §3 defines two authoring forms, mode+slots and
// blocks+position. A slot map with no mode belongs to neither — it cannot be
// read against a mode's slot list and must not be reinterpreted as the legacy
// three-region page, which is a geometry the author never wrote.
func TestSlotsWithoutModeIsPres001(t *testing.T) {
	d := &prespec.LayoutDecl{Slots: map[string]prespec.LayoutSlot{"top": blockSlot(statBar())}}
	got := validate(d)
	if len(got) != 1 || got[0].Code != "PRES-001" {
		t.Fatalf("slots without mode must be exactly one PRES-001, got %v", codes(got))
	}
	if blocks := Blocks(Parse(d)); len(blocks) != 0 {
		t.Fatalf("the slots were reinterpreted as a legacy page: %v", blocks)
	}
}

// TestArrangeOutsideClosedSetIsRefused: `arrange: masonry` is PRES-051, and the
// message quotes the closed set — a refusal that only says "invalid" leaves the
// author with three legal words to find on their own.
func TestArrangeOutsideClosedSetIsRefused(t *testing.T) {
	slot := prespec.LayoutSlot{Arrange: &prespec.LayoutArrange{
		Arrange: "masonry", Items: []prespec.LayoutArrangeItem{{IsMain: true}},
	}}
	got := validate(&prespec.LayoutDecl{Mode: "stack-2", Slots: map[string]prespec.LayoutSlot{"top": slot, "bottom": mainOnly()}})
	if !hasCode(got, "PRES-051") {
		t.Fatalf("an arrange outside the closed set must be PRES-051, got %v", codes(got))
	}
	for _, f := range got {
		if f.Code == "PRES-051" && !strings.Contains(f.Msg, "stack | row | grid") {
			t.Errorf("the PRES-051 message does not quote the closed set: %s", f.Msg)
		}
	}
}

// --- the depth ceiling ------------------------------------------------------

// TestDepthThreeIsLegalAndDepthFourIsRefused is the gate the task names: the
// ceiling is 3, so a tree reaching depth 4 must be refused with PRES-054.
//
// The legal side matters as much as the refused side. A ceiling check that fired
// one level early would also make this test pass on the refusal branch while
// making every legal nesting unbuildable — so the two halves are one test, and
// the legal half asserts the parsed depth rather than merely the absence of a
// finding.
func TestDepthThreeIsLegalAndDepthFourIsRefused(t *testing.T) {
	legal := &prespec.LayoutDecl{Mode: "stack-2", Slots: map[string]prespec.LayoutSlot{
		"top": blockSlot(statBar()),
		"bottom": {Nested: &prespec.LayoutDecl{Mode: "stack-2", Slots: map[string]prespec.LayoutSlot{
			"top":    blockSlot(filterBar()),
			"bottom": mainOnly(),
		}}},
	}}
	if got := Depth(Parse(legal)); got != MaxDepth {
		t.Fatalf("the sample nests one template inside another and parses to depth %d, want exactly the ceiling %d — the legal half of the gate is what keeps the refused half honest",
			got, MaxDepth)
	}
	if got := validate(legal); len(got) != 0 {
		t.Fatalf("a depth-%d tree must be legal, got %v (%s)", MaxDepth, codes(got), got[0].Msg)
	}

	tooDeep := &prespec.LayoutDecl{Mode: "stack-2", Slots: map[string]prespec.LayoutSlot{
		"top": blockSlot(statBar()),
		"bottom": {Nested: &prespec.LayoutDecl{Mode: "stack-2", Slots: map[string]prespec.LayoutSlot{
			"top": blockSlot(filterBar()),
			"bottom": {Nested: &prespec.LayoutDecl{Mode: "stack-2", Slots: map[string]prespec.LayoutSlot{
				"top": mainOnly(), "bottom": blockSlot(statBar()),
			}}},
		}}},
	}}
	if got := Depth(Parse(tooDeep)); got != MaxDepth+1 {
		t.Fatalf("the over-deep sample parses to depth %d, want %d — without this the refusal below would be passing for the wrong reason (a different tree, or no tree at all)",
			got, MaxDepth+1)
	}
	got := validate(tooDeep)
	if !hasCode(got, "PRES-054") {
		t.Fatalf("a depth-%d tree must be PRES-054, got %v", MaxDepth+1, codes(got))
	}
	// The whole tree reports the ceiling ONCE, at the declaration. A depth-N node
	// that also reported it would make one authoring mistake look like several.
	depthFindings := 0
	for _, f := range got {
		if f.Code == "PRES-054" && strings.Contains(f.Msg, "ceiling of 3") {
			depthFindings++
		}
	}
	if depthFindings != 1 {
		t.Fatalf("the ceiling must be reported once for the declaration, got %d times: %v", depthFindings, codes(got))
	}
	for _, f := range got {
		if f.Code == "PRES-054" && !strings.Contains(f.Msg, "ceiling of 3") {
			t.Errorf("the PRES-054 message does not state the ceiling: %s", f.Msg)
		}
	}
}

// TestNonNestableModeIsRefusedBelowTheRoot: dbl-side and nsew may not nest, at
// any depth including a shallow one. This is a different refusal from the depth
// ceiling — a two-deep tree carrying a dbl-side is well within the ceiling and
// still unrenderable — so it must be PRES-054 for a reason the message states.
func TestNonNestableModeIsRefusedBelowTheRoot(t *testing.T) {
	for _, mode := range []string{"dbl-side", "nsew"} {
		t.Run(mode, func(t *testing.T) {
			d := &prespec.LayoutDecl{Mode: "stack-2", Slots: map[string]prespec.LayoutSlot{
				"top":    blockSlot(statBar()),
				"bottom": {Nested: &prespec.LayoutDecl{Mode: mode, Slots: map[string]prespec.LayoutSlot{"main": mainOnly()}}},
			}}
			got := validate(d)
			if !hasCode(got, "PRES-054") {
				t.Fatalf("nesting %s must be PRES-054, got %v", mode, codes(got))
			}
			found := false
			for _, f := range got {
				if f.Code == "PRES-054" && strings.Contains(f.Msg, "may not be nested") {
					found = true
					if !strings.Contains(f.Msg, "side-main") {
						t.Errorf("the refusal does not name a nestable alternative: %s", f.Msg)
					}
				}
			}
			if !found {
				t.Errorf("no PRES-054 finding explained the refusal: %v", got)
			}
		})
	}
}

// TestNestableModesAreAcceptedOneLevelDown is the mirror of the refusal: the
// three nestable modes must actually nest, or the ceiling gate would be the only
// thing standing between an author and any nesting at all.
func TestNestableModesAreAcceptedOneLevelDown(t *testing.T) {
	for _, mode := range nestableNames() {
		t.Run(mode, func(t *testing.T) {
			d := &prespec.LayoutDecl{Mode: "stack-2", Slots: map[string]prespec.LayoutSlot{
				"top": blockSlot(statBar()),
				"bottom": {Nested: &prespec.LayoutDecl{Mode: mode, Slots: map[string]prespec.LayoutSlot{
					"main": mainOnly(), "side": blockSlot(filterBar()),
				}}},
			}}
			if got := validate(d); hasCode(got, "PRES-054") {
				t.Fatalf("%s is declared nestable and must nest: %v", mode, codes(got))
			}
		})
	}
}

// --- the legacy form --------------------------------------------------------

// TestLegacyBlocksSynthesizeTheDocumentedGeometry: the legacy three-position
// form normalizes to top-above / sidebar-beside-the-bottom-half / filter-below.
// The assertion reads the tree, not a comment: the whole point of the synthesis
// is that a declaration which writes no nesting still produces a specific one.
func TestLegacyBlocksSynthesizeTheDocumentedGeometry(t *testing.T) {
	d := &prespec.LayoutDecl{Blocks: []prespec.LayoutBlock{
		{Kind: "stat-bar", Position: "top"},
		{Kind: "breakdown-table", Position: "sidebar"},
		{Kind: "filter-bar", Position: "bottom"},
	}}
	tree := Parse(d)
	if tree.Mode != "stack-2" || len(tree.Slots) != 2 {
		t.Fatalf("legacy root = %s/%s with %d slots, want stack-2 with 2", tree.Type, tree.Mode, len(tree.Slots))
	}
	bottom := slotNamed(tree, "bottom")
	if bottom == nil || bottom.Mode != "side-main" || bottom.Side != DefaultSideEnd {
		t.Fatalf("legacy bottom slot must be a side-main with the side at %s, got %+v", DefaultSideEnd, bottom)
	}
	inner := slotNamed(*bottom, "main")
	if inner == nil || inner.Mode != "stack-2" {
		t.Fatalf("the side-main's main slot must itself be a stack-2, got %+v", inner)
	}
	if top := slotNamed(*inner, "top"); top == nil || top.Type != NodeMain {
		t.Fatalf("the record table must sit above the legacy bottom block, got %+v", top)
	}
	side := slotNamed(*bottom, "side")
	if side == nil || len(side.Blocks) != 1 || side.Blocks[0].Kind != "breakdown-table" {
		t.Fatalf("the legacy sidebar block must land in the side slot, got %+v", side)
	}
	if CountMain(tree) != 1 {
		t.Fatalf("the synthesized tree has %d $main markers, want 1", CountMain(tree))
	}
}

// TestLegacySynthesisExceedsTheCeilingAndIsExempt records a fact about the port
// that a reader of the ceiling would otherwise get wrong, and that the port's own
// source got wrong in the other direction.
//
// The legacy three-position form synthesizes a depth-4 tree: root stack-2, a
// nested side-main for the sidebar, and a nested stack-2 inside that for the
// bottom block. sc-mini's depth check returns early for the legacy form, so it
// never measured this. Here the number is measured and asserted, and the legacy
// form is explicitly EXEMPT from the ceiling (see MaxDepth) — because the
// alternative, applying it, would make every three-position legacy declaration
// unbuildable and close the migration path the legacy form exists to serve.
//
// So the ceiling's honest scope is "nesting the AUTHOR wrote", not "depth of the
// tree the renderer walks". A reader who takes it as the latter would be wrong
// about one form and only that form, which is why the exemption is stated on
// MaxDepth and asserted here rather than left to be discovered.
func TestLegacySynthesisExceedsTheCeilingAndIsExempt(t *testing.T) {
	d := &prespec.LayoutDecl{Blocks: []prespec.LayoutBlock{
		{Kind: "stat-bar", Position: "top"},
		{Kind: "breakdown-table", Position: "sidebar"},
		{Kind: "filter-bar", Position: "bottom"},
	}}
	if got := Depth(Parse(d)); got <= MaxDepth {
		t.Fatalf("the legacy synthesis reaches depth %d, expected it to EXCEED the ceiling %d — this test exists to pin the exemption's premise, and if the synthesis ever got shallower the exemption would need re-deciding",
			got, MaxDepth)
	}
	if got := validate(d); len(got) != 0 {
		t.Fatalf("a legal three-position legacy declaration must compile despite the synthesized depth, got %v (%s)", codes(got), got[0].Msg)
	}
}

// The legacy POSITION vocabulary is not checked here and that is deliberate: the
// positions are an author-written fact the Expand reads off the DECLARATION
// (PRES-018, internal/presentation/layout.go), because by the time a tree exists
// the block has already been routed into a slot and the bad spelling is gone.
// Asserted there instead — TestExpandLayoutsLegacyPositionOutsideClosedSet.

// --- the $main contract -----------------------------------------------------

func TestMainMarkerCountIsExactlyOne(t *testing.T) {
	cases := []struct {
		name string
		d    *prespec.LayoutDecl
		code string
	}{
		{"no $main anywhere", &prespec.LayoutDecl{Mode: "stack-2", Slots: map[string]prespec.LayoutSlot{
			"top": blockSlot(statBar()), "bottom": blockSlot(filterBar()),
		}}, "PRES-053"},
		{"two $main markers", &prespec.LayoutDecl{Mode: "stack-3", Slots: map[string]prespec.LayoutSlot{
			"top": blockSlot(statBar()), "middle": mainOnly(), "bottom": mainOnly(),
		}}, "PRES-053"},
		{"a mode whose main slot defaults", &prespec.LayoutDecl{Mode: "side-main", Slots: map[string]prespec.LayoutSlot{
			"side": blockSlot(statBar()),
		}}, ""},
		{"stack-2 states the marker where the table goes", &prespec.LayoutDecl{Mode: "stack-2", Slots: map[string]prespec.LayoutSlot{
			"top": mainOnly(), "bottom": blockSlot(statBar()),
		}}, ""},
		{"a $main nested two levels down still counts once", &prespec.LayoutDecl{Mode: "stack-2", Slots: map[string]prespec.LayoutSlot{
			"top": blockSlot(statBar()),
			"bottom": {Nested: &prespec.LayoutDecl{Mode: "stack-2", Slots: map[string]prespec.LayoutSlot{
				"top": mainOnly(), "bottom": blockSlot(filterBar()),
			}}},
		}}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := validate(tc.d)
			if tc.code == "" {
				if hasCode(got, "PRES-053") {
					t.Fatalf("must be legal, got %v", codes(got))
				}
				return
			}
			if !hasCode(got, tc.code) {
				t.Fatalf("want %s, got %v", tc.code, codes(got))
			}
		})
	}
}

// --- mode and slot closed sets ----------------------------------------------

func TestModeAndSlotOutsideClosedSetAreRefused(t *testing.T) {
	badMode := validate(&prespec.LayoutDecl{Mode: "split-two", Slots: map[string]prespec.LayoutSlot{"top": mainOnly(), "bottom": blockSlot(statBar())}})
	if !hasCode(badMode, "PRES-051") {
		t.Fatalf("an unknown mode must be PRES-051, got %v", codes(badMode))
	}

	badSlot := validate(&prespec.LayoutDecl{Mode: "stack-2", Slots: map[string]prespec.LayoutSlot{
		"top": mainOnly(), "bottom": blockSlot(statBar()), "sidebar": blockSlot(filterBar()),
	}})
	if !hasCode(badSlot, "PRES-052") {
		t.Fatalf("a slot the mode does not declare must be PRES-052, got %v", codes(badSlot))
	}
	for _, f := range badSlot {
		if f.Code == "PRES-052" && !strings.Contains(f.Msg, "top | bottom") {
			t.Errorf("the PRES-052 message does not quote the mode's slots: %s", f.Msg)
		}
	}

	badSide := validate(&prespec.LayoutDecl{Mode: "side-main", Side: "left", Slots: map[string]prespec.LayoutSlot{"main": mainOnly()}})
	if !hasCode(badSide, "PRES-052") {
		t.Fatalf("an invalid side placement must be PRES-052, got %v", codes(badSide))
	}
}

// TestMixingBothAuthoringFormsIsPres055AndStopsTheWalk: a declaration with both
// `mode` and `blocks` is refused, and nothing further is reported about it. The
// two forms mean different trees, so every finding after this point would be
// about a tree the author never wrote.
func TestMixingBothAuthoringFormsIsPres055AndStopsTheWalk(t *testing.T) {
	got := validate(&prespec.LayoutDecl{
		Mode:   "stack-2",
		Slots:  map[string]prespec.LayoutSlot{"top": mainOnly(), "middle": blockSlot(statBar())},
		Blocks: []prespec.LayoutBlock{{Kind: "stat-bar", Position: "nowhere"}},
	})
	if !hasCode(got, "PRES-055") {
		t.Fatalf("mixing both forms must be PRES-055, got %v", codes(got))
	}
	if len(got) != 1 {
		t.Fatalf("a mixed declaration must report exactly the mixing, got %v — the rest would be findings about a tree the author never wrote", codes(got))
	}
}

// TestUnknownModeStillYieldsATreeCarryingTheName: a typo'd mode produces a node
// that keeps the name. A parser that returned an empty node would make Validate's
// findings incomplete and would put a mode-less tree into the IR.
func TestUnknownModeStillYieldsATreeCarryingTheName(t *testing.T) {
	tree := Parse(&prespec.LayoutDecl{Mode: "side-mian", Slots: map[string]prespec.LayoutSlot{"side": blockSlot(statBar())}})
	if tree.Type != NodeTemplate || tree.Mode != "side-mian" {
		t.Fatalf("an unknown mode must survive parsing with its name attached, got %s/%s", tree.Type, tree.Mode)
	}
	if len(tree.Slots) != 0 {
		t.Errorf("an unknown mode has no declared slots, so none may be invented; got %d", len(tree.Slots))
	}
}

// TestNilDeclarationIsAnEmptyPage: an absent layout parses to a blocks node with
// no regions. That is the additive case (00-decisions §8) — a view that declares
// no layout renders as it did before this field existed.
func TestNilDeclarationIsAnEmptyPage(t *testing.T) {
	tree := Parse(nil)
	if tree.Type != NodeBlocks || len(tree.Blocks) != 0 {
		t.Fatalf("a nil layout = %+v, want an empty blocks node", tree)
	}
	if UsesTree(nil) {
		t.Error("a nil layout must not read as the tree form")
	}
}

func TestBlocksWalksTheWholeTreeInOrder(t *testing.T) {
	d := &prespec.LayoutDecl{Mode: "stack-2", Slots: map[string]prespec.LayoutSlot{
		"top": blockSlot(prespec.LayoutBlock{Kind: "stat-bar"}),
		"bottom": {Arrange: &prespec.LayoutArrange{Arrange: "row", Items: []prespec.LayoutArrangeItem{
			{Block: &prespec.LayoutBlock{Kind: "filter-bar"}},
			{Block: &prespec.LayoutBlock{Kind: "breakdown-table"}},
			{IsMain: true},
		}}},
	}}
	got := Blocks(Parse(d))
	var kinds []string
	for _, b := range got {
		kinds = append(kinds, b.Kind)
	}
	want := []string{"stat-bar", "filter-bar", "breakdown-table"}
	if len(kinds) != len(want) {
		t.Fatalf("Blocks() = %v, want %v", kinds, want)
	}
	for i := range want {
		if kinds[i] != want[i] {
			t.Fatalf("Blocks() = %v, want %v — the flat list is what the frontend mounts regions from, so its order is the page's order", kinds, want)
		}
	}
}

// --- helpers ---------------------------------------------------------------

func hasCode(fs []finding, code string) bool {
	for _, f := range fs {
		if f.Code == code {
			return true
		}
	}
	return false
}

func slotNamed(n Node, name string) *Node {
	for _, s := range n.Slots {
		if s.Name == name {
			child := s.Node
			return &child
		}
	}
	return nil
}

func findArrange(n Node) *Node {
	if n.Type == NodeArrange {
		copied := n
		return &copied
	}
	for _, s := range n.Slots {
		if found := findArrange(s.Node); found != nil {
			return found
		}
	}
	return nil
}
