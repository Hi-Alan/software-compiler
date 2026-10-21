// Package layouttree parses and validates the presentation layout region tree.
//
// A layout instance uses either the legacy blocks+position form or mode+slots.
// Both normalize to the same Node shape for lowering and rendering.
//
// Ported from sc-mini's internal/layouttree (the S6a batch-2 migration). Three
// changes from the source, each forced by a fact about THIS repo rather than
// chosen for tidiness:
//
//  1. The block payloads are typed (`prespec.LayoutBlock`), not `map[string]any`.
//     sc-mini's tree carried raw maps because its layout pattern params were
//     decoded straight into `any`; here the PS has a typed declaration surface,
//     so carrying `any` would put the whole block grammar back into the tree
//     package as untyped assertions.
//  2. Slot contents are an ordered `[]Slot` rather than a map keyed by name.
//     The IR this feeds is serialized to a golden, and a map's iteration order
//     is not a fact a golden may depend on. Order is the mode's declared slot
//     order, fixed once at parse time — so the renderer and the golden read the
//     same order without either of them sorting.
//  3. Diagnostics are returned as `Finding`s for the caller to convert. The
//     package emits no diagnostic values itself, so it carries no dependency on
//     internal/diagnostic and the codes stay in one place (the caller).
package layouttree

import (
	"fmt"
	"sort"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/prespec"
)

// Modes are the five named layout templates and their slot names — the single
// fact source for validation and for the frontend PageFrame rendering.
//
// The closed set is fixed by 00-decisions §8 ("5 种 mode 全部迁移"), so a
// template is not added here without a decision; the registry YAML
// (patterns/registry/layout.yaml) carries the same table and
// TestLayoutModesMatchRegistryYAML keeps the two from drifting.
var Modes = map[string]ModeSpec{
	"side-main": {Slots: []string{"side", "main"}, MainSlot: "main", Nestable: true, DefaultSide: DefaultSideEnd},
	"dbl-side":  {Slots: []string{"start", "main", "end"}, MainSlot: "main", Nestable: false},
	"stack-2":   {Slots: []string{"top", "bottom"}, Nestable: true},
	"stack-3":   {Slots: []string{"top", "middle", "bottom"}, MainSlot: "middle", Nestable: true},
	"nsew":      {Slots: []string{"north", "south", "west", "east", "center"}, MainSlot: "center", Nestable: false},
}

// NestableModes are the modes a nested template may use. The other two
// (dbl-side, nsew) declare their whole geometry at the top level: a nested
// dbl-side inside a side slot would ask the page for a three-column row inside a
// column that is already narrow, which is a layout the target cannot render at
// any width. Refusing it (PRES-054) is why Nestable is data rather than a rule
// computed from the mode list.
var NestableModes = map[string]bool{"side-main": true, "stack-2": true, "stack-3": true}

// Arranges is how several blocks share one slot. The set is closed (00-decisions
// §8: "arrange 支持 stack/row/grid").
var Arranges = []string{"stack", "row", "grid"}

// MaxDepth is the nesting ceiling, root counting as 1 (00-decisions §8:
// "最大深度 3").
//
// ⚠️ It governs the AUTHOR-WRITTEN nesting of the mode form, and that wording
// is load-bearing. The legacy blocks form SYNTHESIZES a depth-4 tree from a
// three-position declaration (see LegacyBlocksToTree), so applying the ceiling to
// the synthesized tree would make every three-position legacy declaration
// unbuildable — the migration path would close itself. ValidateDeclaration
// therefore checks the ceiling only for the mode form, and the legacy form's
// synthesized depth is pinned by a test so a change to the synthesis is visible
// rather than silent.
const MaxDepth = 3

// The two sides a side-main template may put its side slot on.
const (
	DefaultSideEnd   = "end"
	DefaultSideStart = "start"
)

// MainMarker is the spelling of the $main marker in the tree form. It names the
// slot the page's own content (the record table) occupies: every layout must
// place the table exactly once, or the page either loses it or renders it twice
// (PRES-053).
const MainMarker = "$main"

// ModeSpec describes one named layout template.
type ModeSpec struct {
	// Slots is the template's slot list IN RENDER ORDER. A template node walks
	// its children in this order, which is what makes the emitted IR — and its
	// golden — stable.
	Slots []string
	// MainSlot is the slot that defaults to $main when omitted. Empty means the
	// mode has no default and $main must be stated.
	MainSlot string
	// Nestable reports whether this mode may appear below the root.
	Nestable bool
	// DefaultSide is side-main's default side placement.
	DefaultSide string
}

// Node types. A node is one of exactly four shapes, and the type is what
// decides which fields are meaningful — a `template` node's Arrange is not read,
// an `arrange` node's Mode is not.
const (
	NodeTemplate = "template"
	NodeArrange  = "arrange"
	NodeMain     = "main"
	NodeBlocks   = "blocks"
)

// Node is one node in a normalized layout tree.
type Node struct {
	Type string `json:"type"` // template|arrange|main|blocks
	// Mode is set on template nodes only; Side additionally on side-main.
	Mode string `json:"mode,omitempty"`
	Side string `json:"side,omitempty"`
	// Arrange / Columns are set on arrange nodes only. Columns defaults to 2 for
	// a grid that does not state it, because a grid with no column count has no
	// renderable geometry at all.
	Arrange string `json:"arrange,omitempty"`
	Columns int    `json:"columns,omitempty"`
	// Slots is the children IN ORDER (template and arrange nodes).
	Slots []Slot `json:"slots,omitempty"`
	// Blocks is the leaf payload (blocks nodes only).
	Blocks []prespec.LayoutBlock `json:"blocks,omitempty"`
}

// Slot is one named child of a template or arrange node. The name is carried on
// the edge rather than as a map key so the order survives serialization.
type Slot struct {
	Name string `json:"name"`
	Node Node   `json:"node"`
}

// UsesTree reports whether a layout declaration uses mode+slots rather than the
// legacy blocks form.
//
// Slots alone count: a declaration that writes `slots` and forgets `mode` is an
// ATTEMPT at the tree form, not a legacy one. Reading it as legacy silently
// discarded the slots and rendered a three-region page the author never asked
// for; reading it as tree lets ValidateDeclaration refuse it (PRES-001) as a
// form §3 does not define.
func UsesTree(d *prespec.LayoutDecl) bool {
	return d != nil && (strings.TrimSpace(d.Mode) != "" || len(d.Slots) > 0)
}

// Parse normalizes a layout declaration into a tree. It never fails: a
// declaration it cannot understand still yields a node, because the refusals
// belong to Validate and a parser that silently dropped a subtree would make
// Validate's findings incomplete (a mode typo would hide every violation inside
// the slots it never read).
func Parse(d *prespec.LayoutDecl) Node {
	if d == nil {
		return Node{Type: NodeBlocks}
	}
	if UsesTree(d) {
		return parseTemplate(d.Mode, d.Side, d.Slots)
	}
	return LegacyBlocksToTree(d.Blocks)
}

// LegacyBlocksToTree synthesizes the tree that matches the pre-tree geometry
// (top above, sidebar beside, filter bar below), so a declaration written in
// the legacy form renders exactly what it rendered before the tree existed.
//
// The synthesis is not an identity mapping: the legacy form has three positions
// and the tree has to express "sidebar beside the bottom half" as a nested
// side-main. That nesting is why the synthesized tree reaches depth 3 for a
// declaration whose author wrote no nesting at all — see LegacyDepth for the
// reading, and TestLegacySynthesisDepthForcesTheCeiling.
func LegacyBlocksToTree(blocks []prespec.LayoutBlock) Node {
	var top, bottom, sidebar []prespec.LayoutBlock
	for _, b := range blocks {
		switch strings.TrimSpace(b.Position) {
		case "bottom":
			bottom = append(bottom, b)
		case "sidebar":
			sidebar = append(sidebar, b)
		default:
			top = append(top, b)
		}
	}
	return Node{
		Type: NodeTemplate,
		Mode: "stack-2",
		Slots: []Slot{
			{Name: "top", Node: blocksNode(top)},
			{Name: "bottom", Node: Node{
				Type: NodeTemplate,
				Mode: "side-main",
				Side: DefaultSideEnd,
				Slots: []Slot{
					{Name: "main", Node: Node{
						Type: NodeTemplate,
						Mode: "stack-2",
						Slots: []Slot{
							{Name: "top", Node: Node{Type: NodeMain}},
							{Name: "bottom", Node: blocksNode(bottom)},
						},
					}},
					{Name: "side", Node: blocksNode(sidebar)},
				},
			}},
		},
	}
}

// parseTemplate normalizes one mode+slots declaration into a template node.
//
// It reads the author's slots FIRST and decides the default $main afterwards,
// which is the only order that gets both halves right. Deciding the default as
// the walk passed the main slot (the shape sc-mini has) put the table in `middle`
// for a stack-3 whose author stated the table in `bottom`, and the tree then had
// two $main markers for a declaration that plainly states one.
//
// The emitted children are then ordered by the MODE's declared slot list — not by
// the author's key order and not by insertion — because that order is the render
// order and the IR golden's order. An omitted slot simply contributes nothing, so
// an omitted middle does not shift the ones after it.
func parseTemplate(mode, side string, slots map[string]prespec.LayoutSlot) Node {
	spec, known := Modes[mode]
	if mode != "side-main" {
		// `side` is side-main's alone. Carrying it onto another mode's node would
		// hand the frontend a side class that mode's own template has no rule
		// for — a declaration field that reads as a statement and does nothing,
		// which is the shape this repo refuses everywhere else.
		side = ""
	}
	if side == "" && mode == "side-main" {
		side = Modes["side-main"].DefaultSide
	}
	n := Node{Type: NodeTemplate, Mode: mode, Side: side}
	if !known {
		// An unknown mode still yields a node carrying the name, so Validate can
		// report the mode against the right path and the IR never sees a tree
		// whose mode was quietly dropped.
		return n
	}

	children := map[string]Node{}
	mainSeen := false
	for name, raw := range slots {
		child, _ := parseSlotContent(raw)
		// CountMain, not parseSlotContent's isMain: a $main inside a NESTED
		// template is still the page's one table. Reading only the direct shape
		// injected a second default $main above it, and PRES-053 then refused a
		// declaration that stated the marker exactly once.
		if CountMain(child) > 0 {
			mainSeen = true
		}
		children[name] = child
	}
	// The default $main: a mode WITH a default main slot and no $main anywhere in
	// what the author wrote puts the table there. An omission means "the table
	// goes in the usual place", not "this page has no table" — and a mode WITHOUT
	// a default (stack-2) states it outright, which is what makes PRES-053's
	// "exactly one" reachable from the other direction too.
	if !mainSeen && spec.MainSlot != "" {
		if _, authored := children[spec.MainSlot]; !authored {
			children[spec.MainSlot] = Node{Type: NodeMain}
		}
	}

	for _, name := range spec.Slots {
		if child, ok := children[name]; ok {
			n.Slots = append(n.Slots, Slot{Name: name, Node: child})
		}
	}
	// A slot the mode does not declare is still carried into the tree, so
	// Validate can report it (PRES-052). Dropping it here would make that
	// refusal unreachable: the parser walks the MODE's slot list, so a key only
	// the AUTHOR wrote would never reach the validator and would silently
	// disappear from the page. That is the "a misspelled slot name renders as if
	// the page were correct" defect, so the key survives parsing on purpose.
	//
	// They are appended in sorted order so the tree (and its golden) does not
	// depend on map iteration order.
	for _, name := range sortedSlotKeys(slots) {
		if !containsStr(spec.Slots, name) {
			n.Slots = append(n.Slots, Slot{Name: name, Node: children[name]})
		}
	}
	return n
}

func sortedSlotKeys(slots map[string]prespec.LayoutSlot) []string {
	out := make([]string, 0, len(slots))
	for name := range slots {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// parseSlotContent normalizes one slot's declared content. A slot holds exactly
// one of: the $main marker, a block list, a nested template, or an arrange
// group. isMain reports whether the slot turned out to be the $main marker,
// including the arrange case that CONTAINS a $main among its items.
func parseSlotContent(raw prespec.LayoutSlot) (Node, bool) {
	if raw.IsMain {
		return Node{Type: NodeMain}, true
	}
	if raw.Nested != nil {
		return parseTemplate(raw.Nested.Mode, raw.Nested.Side, raw.Nested.Slots), false
	}
	if raw.Arrange != nil {
		n := parseArrange(raw.Arrange)
		return n, n.Type == NodeArrange && hasMainItem(raw.Arrange.Items)
	}
	return blocksNode(raw.Blocks), false
}

func parseArrange(a *prespec.LayoutArrange) Node {
	n := Node{Type: NodeArrange, Arrange: a.Arrange, Columns: a.Columns}
	if n.Columns <= 0 && a.Arrange == "grid" {
		n.Columns = 2
	}
	for _, item := range a.Items {
		if item.IsMain {
			// An arrange group carrying $main renders the table in the group's
			// flow. Recorded as a slot so CountMain finds it and the frontend
			// renders it where the group stands, rather than hoisting it out of
			// the group.
			//
			// The loop does NOT stop here: returning at the first marker
			// silently discarded every item after it, so an author who wrote
			// `[$main, block]` got a group with the block missing and no
			// finding. Later markers are appended too, which is what lets
			// CountMain report two $main markers as PRES-053 instead of
			// swallowing the second.
			n.Slots = append(n.Slots, Slot{Name: MainMarker, Node: Node{Type: NodeMain}})
			continue
		}
		if item.Block != nil {
			n.Blocks = append(n.Blocks, *item.Block)
		}
	}
	return n
}

// hasMainItem reports whether an arrange group's items carry the $main marker,
// including the `{main: true}` object spelling.
func hasMainItem(items []prespec.LayoutArrangeItem) bool {
	for _, item := range items {
		if item.IsMain {
			return true
		}
	}
	return false
}

func blocksNode(blocks []prespec.LayoutBlock) Node {
	return Node{Type: NodeBlocks, Blocks: blocks}
}

// CountMain returns how many $main markers the tree contains. The contract is
// exactly one (PRES-053): zero leaves the page with no record table, two
// renders it twice.
func CountMain(n Node) int {
	if n.Type == NodeMain {
		return 1
	}
	c := 0
	for _, slot := range n.Slots {
		c += CountMain(slot.Node)
	}
	return c
}

// Depth returns the maximum nesting depth (root = 1).
func Depth(n Node) int {
	if len(n.Slots) == 0 {
		return 1
	}
	max := 0
	for _, slot := range n.Slots {
		if d := Depth(slot.Node); d > max {
			max = d
		}
	}
	return 1 + max
}

// Blocks returns every block in the tree, in tree order. The frontend uses it to
// know which regions a page declares without walking the tree itself.
func Blocks(n Node) []prespec.LayoutBlock {
	var out []prespec.LayoutBlock
	if len(n.Blocks) > 0 {
		out = append(out, n.Blocks...)
	}
	for _, slot := range n.Slots {
		out = append(out, Blocks(slot.Node)...)
	}
	return out
}

// SlotPath joins path segments for diagnostics.
func SlotPath(parts ...string) string {
	return strings.Join(parts, ".")
}

// Finding is one layout refusal, reported rather than returned as an error: a
// bad declaration must not hide the rest of the page's layout, and the caller
// joins the findings onto the pipeline's diagnostics.
type Finding struct {
	// Code is the diagnostic code without severity (PRES-051 etc.).
	Code string
	// Path locates the offending element inside the declaration.
	Path string
	// Message states the refusal and what the author may write instead.
	Message string
}

// Validate checks the structural rules of a parsed tree. Codes PRES-051..054.
//
// depth is the depth at which n sits (root = 1) and path locates it.
//
// The depth ceiling is NOT reported here. It is reported once, by
// ValidateDeclaration, against the declaration: a tree at depth N has several
// nodes past the ceiling and reporting at each would turn one authoring mistake
// into as many diagnostics as there are deep nodes — the same refusal counted
// four times, which is what a per-node check produced when this was first
// written. Past the ceiling Validate simply stops descending, because the
// declaration has already been refused and the shape below the cut is a tree the
// author will rewrite anyway.
func Validate(n Node, depth int, path string, add func(code, path, message string)) {
	if depth > MaxDepth {
		return
	}
	switch n.Type {
	case NodeMain, NodeBlocks:
		return
	case NodeArrange:
		if !containsStr(Arranges, n.Arrange) {
			add("PRES-051", SlotPath(path, "arrange"),
				fmt.Sprintf("layout arrange %q is outside the closed set (%s)", n.Arrange, strings.Join(Arranges, " | ")))
		}
		for _, slot := range n.Slots {
			Validate(slot.Node, depth+1, SlotPath(path, slot.Name), add)
		}
	case NodeTemplate:
		spec, ok := Modes[n.Mode]
		if !ok {
			add("PRES-051", path,
				fmt.Sprintf("layout mode %q is outside the closed set (%s)", n.Mode, ModeNames()))
			return
		}
		if n.Mode == "side-main" && n.Side != "" && n.Side != DefaultSideStart && n.Side != DefaultSideEnd {
			add("PRES-052", SlotPath(path, "side"),
				fmt.Sprintf("layout side-main side must be %s or %s, got %q", DefaultSideStart, DefaultSideEnd, n.Side))
		}
		if depth > 1 && !NestableModes[n.Mode] {
			add("PRES-054", path,
				fmt.Sprintf("layout mode %q may not be nested: %s", n.Mode, nestabilityReason(n.Mode)))
		}
		allowed := map[string]bool{}
		for _, s := range spec.Slots {
			allowed[s] = true
		}
		for _, slot := range n.Slots {
			if !allowed[slot.Name] {
				add("PRES-052", SlotPath(path, "slots", slot.Name),
					fmt.Sprintf("layout slot %q is not valid for mode %q (allowed: %s)", slot.Name, n.Mode, strings.Join(spec.Slots, " | ")))
			}
			Validate(slot.Node, depth+1, SlotPath(path, "slots", slot.Name), add)
		}
	}
}

// ValidateDeclaration applies the checks that read the DECLARATION rather than
// the normalized tree: the two authoring forms are mutually exclusive, and the
// $main count and depth ceiling are stated once on the whole tree so the message
// names the declaration rather than one arbitrary node inside it.
//
// A declaration that mixes the forms is refused and NOT walked further: the two
// forms mean different trees, so every finding after this point would be about a
// tree the author never wrote. Slots without a mode is refused for the same
// reason — it is a third shape §3 does not define.
//
// The legacy form returns after the mixing check and is not walked at all. Its
// tree is SYNTHESIZED by this package, not written by the author: every node in
// it comes from LegacyBlocksToTree, so validating it would be the compiler
// grading its own output — and its depth is one above the ceiling by
// construction (see MaxDepth). Its only author-written facts are the three
// positions, which the Expand checks (PRES-018).
func ValidateDeclaration(d *prespec.LayoutDecl, n Node, path string, add func(code, path, message string)) {
	hasMode := strings.TrimSpace(d.Mode) != ""
	hasSlots := len(d.Slots) > 0
	hasBlocks := len(d.Blocks) > 0
	if hasMode && hasBlocks {
		add("PRES-055", path, "layout cannot mix mode+slots with blocks — use one authoring form: mode+slots for a named template, blocks+position for the legacy three-region page")
		return
	}
	// Slots without a mode is neither authoring form: the slot map has no
	// meaning until a mode's slot list names its keys, so there is no tree to
	// validate and no default worth inventing (assuming side-main would render
	// a page the author never wrote). It is refused once, here.
	if hasSlots && !hasMode {
		add("PRES-001", path, "layout declares `slots` without a `mode`: the tree form is `mode`+`slots`, where the mode's slot list is what gives the map its keys — add `mode`, or write the legacy blocks+position form")
		return
	}
	if !hasMode {
		return
	}
	// A mode outside the closed set means there IS no tree to say anything
	// about: Parse could not read the declaration's slots (parseTemplate returns
	// a bare node for an unknown mode), so every check below runs against a tree
	// the author never wrote. It is reported once and NOT walked further, for the
	// same reason the mixed-forms refusal above returns.
	//
	// ⚠️ Returning here is what keeps this refusal from arriving three times
	// over, and the extra findings were not merely noise — they were FALSE. The
	// $main count reads CountMain over that bare node, finds zero, and reports
	// "the page's record table occupies it, so zero leaves the page without a
	// table" about a declaration that DID state the marker; the marker is in the
	// slots Parse skipped. The author was told to add a $main they had already
	// written. Only the mode is knowable, so only the mode is reported.
	if _, ok := Modes[strings.TrimSpace(d.Mode)]; !ok {
		add("PRES-051", SlotPath(path, "mode"),
			fmt.Sprintf("layout mode %q is outside the closed set (%s)", d.Mode, ModeNames()))
		return
	}
	if got := CountMain(n); got != 1 {
		add("PRES-053", path,
			fmt.Sprintf("layout must declare exactly one %s marker, found %d: the page's record table occupies it, so zero leaves the page without a table and more than one renders it twice", MainMarker, got))
	}
	if got := Depth(n); got > MaxDepth {
		add("PRES-054", path,
			fmt.Sprintf("layout nesting reaches depth %d, above the ceiling of %d: flatten the tree rather than deepening it, or use a mode with fewer levels", got, MaxDepth))
		return
	}
	Validate(n, 1, path, add)
}

// nestabilityReason names WHY a mode may not nest, in the author's terms. A
// refusal that only says "not nestable" leaves the reader to guess which of the
// five modes they may use instead.
func nestabilityReason(mode string) string {
	spec := Modes[mode]
	if len(spec.Slots) < 3 {
		return "it declares a single region, so nesting it would add a wrapper around nothing"
	}
	return fmt.Sprintf("its %d fixed regions only make sense across the full page width (%s), so use it at the top level and nest %s inside it instead",
		len(spec.Slots), strings.Join(spec.Slots, " | "), strings.Join(nestableNames(), " | "))
}

func nestableNames() []string {
	var out []string
	for _, name := range ModeNameList() {
		if NestableModes[name] {
			out = append(out, name)
		}
	}
	return out
}

// ModeNameList returns the closed set of mode names, sorted.
func ModeNameList() []string {
	names := make([]string, 0, len(Modes))
	for k := range Modes {
		names = append(names, k)
	}
	sort.Strings(names)
	return names
}

// ModeNames returns the closed set of mode names as one string, for diagnostics.
func ModeNames() string {
	return strings.Join(ModeNameList(), " | ")
}

func containsStr(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
