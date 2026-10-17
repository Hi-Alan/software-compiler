package presentation

import (
	"fmt"
	"sort"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/layouttree"
	"github.com/Alan/SoftwareCompiler/internal/prespec"
)

// This file is the layout half of S6a (00-decisions §8, INTERACTION.md §9.5): the
// `layout` pattern's registry contract and its Expand.
//
// `layout` decides ARRANGEMENT and never content. What a region counts, over
// which field, anchored to which date is settled in the Business IR; a layout
// chooses which declared regions to show and where. That boundary is why this
// file validates the tree's GEOMETRY (mode, arrange, slots, $main, depth) and
// deliberately does not read a block's parameters — the batch that wires a
// region's data owns those, and a rule stated here about them would be a second
// source for a fact the wire contract holds.
//
// The diagnostic codes are PRES-051..055 plus PRES-018/019, all allocated in
// docs/planning/integrate-sc-mini/code-mapping.md §4.12 with the disposition
// "呈现层检查，S6a 落地". This batch registers them in internal/diagnostic
// (the allocation already existed; no number is opened here).

// layoutBlockKinds is the region-kind closed set. It is the set the v2 vue
// target's render fragments cover, and it is stated HERE rather than read from a
// template: the compiler must refuse a region kind no target can render before
// any target is chosen, otherwise a bad kind survives to the frontend as a page
// region nothing draws.
//
// The four kinds and what they need are S6a batch 3's subject: stat-bar and
// breakdown-table read names the reporting pattern declares, filter-bar reads
// the L3 filter set, related-list reads one of the host's collection edges.
var layoutBlockKinds = map[string]bool{
	"stat-bar": true, "breakdown-table": true, "filter-bar": true, "related-list": true,
}

// legacyPositions is the legacy form's placement closed set (PRES-018). Any
// other value is refused rather than defaulted to `top`: the legacy form's whole
// vocabulary is these three words, and a fourth one means the author expected a
// placement this form cannot express.
//
// It is an ORDERED slice rather than a set because the diagnostic quotes it, and
// the quote is the author's reference for what the three words are. A sorted
// quote ("bottom | sidebar | top") reads as three unrelated words; the declared
// order reads as the page's own top-to-bottom reading.
var legacyPositions = []string{"top", "bottom", "sidebar"}

// Layout is one validated view's page-region tree. It is this pass's output and
// the frontend projection's input.
type Layout struct {
	// ViewID is the declaring view.
	ViewID string
	// Entity is the host entity, carried so the frontend carrier needs no second
	// lookup and so a diagnostic can name the page.
	Entity string
	// Tree is the normalized region tree. Its shape is identical whichever
	// authoring form produced it, so nothing downstream reads the form.
	Tree layouttree.Node
	// Blocks is every region in tree order, each with its resolved ID — the flat
	// list the frontend mounts regions from.
	Blocks []ResolvedBlock
	// Legacy records that this layout was written in the blocks form. The
	// frontend keeps it because the legacy synthesis is a COMPILATION of the
	// declaration, not a rewrite of it: a reader of the emitted page who wrote
	// three positions should be able to see that the nesting was derived.
	Legacy bool
}

// ResolvedBlock is one region with its identifier resolved.
type ResolvedBlock struct {
	ID     string
	Kind   string
	Title  string
	Params map[string]any
	// Filter is the filter-bar's declared field selection, read out of
	// `params.fields` in declaration order. Nil means the bar selects the whole
	// L3 closed set — see the field's doc on PageLayoutBlock.Filter.
	Filter []string
	// Related is the related-list's declared relation name, read out of
	// `params.relation`. Empty on every other kind.
	Related string
	// DeclPath is where the declaration wrote this block, for diagnostics.
	DeclPath string
}

// blockParamFields / blockParamRelation are the two `params` keys batch 3 reads.
//
// They are named constants rather than inline literals because the READ side and
// the WRITE side (the schema description, the error messages) must agree on the
// spelling: a bar that declares `fields` under one key and is read under another
// compiles to a bar over the whole closed set with no diagnostic, which is the
// "silently ignores what you wrote" shape this file exists to prevent.
const (
	blockParamFields   = "fields"
	blockParamRelation = "relation"
)

// readFilterSelection reads a filter-bar's declared field list out of its
// `params`.
//
// The three outcomes are deliberately distinct. A `params` that declares no
// `fields` key is NOT an error and NOT an empty selection — it is the bar over
// the whole L3 closed set, which is the useful default (a bar that names
// nothing has not asked for nothing). A `fields` whose entries are not strings
// is a declaration the compiler cannot read, and PRES-030 says so rather than
// falling back to the default and rendering a bar the author did not ask for.
func readFilterSelection(params map[string]any, where string, add func(code, message, path string)) ([]string, bool) {
	raw, ok := params[blockParamFields]
	if !ok {
		return nil, true
	}
	list, ok := raw.([]any)
	if !ok {
		add("PRES-030", fmt.Sprintf(
			"a filter-bar's `params.%s` must be a list of field names; got %T — the bar's field set is L3's closed set, and a value this pass cannot read as a list of names has no reading",
				blockParamFields, raw), where)
		return nil, false
	}
	out := make([]string, 0, len(list))
	for i, item := range list {
		name, ok := item.(string)
		if !ok {
			add("PRES-030", fmt.Sprintf(
				"a filter-bar's `params.%s[%d]` must be a field name (a string); got %T",
				blockParamFields, i, item), fmt.Sprintf("%s.%s[%d]", where, blockParamFields, i))
			return nil, false
		}
		out = append(out, name)
	}
	return out, true
}

// readRelatedRelation reads a related-list's declared relation name.
//
// Unlike the filter-bar's field list this one is REQUIRED: a related-list that
// names no relation has no row set to address, and defaulting it to one would
// invent a declaration. PRES-030 carries that, because it is the same class of
// fact — a block whose parameters do not match its registered kind spec.
func readRelatedRelation(params map[string]any, where string, add func(code, message, path string)) (string, bool) {
	raw, ok := params[blockParamRelation]
	if !ok {
		add("PRES-030", fmt.Sprintf(
			"a related-list requires `params.%s`: it declares which of the host entity's collection edges it lists, and with no relation named there is no row set to address",
				blockParamRelation), where)
		return "", false
	}
	name, ok := raw.(string)
	if !ok {
		add("PRES-030", fmt.Sprintf(
			"a related-list's `params.%s` must be a relation name (a string); got %T",
			blockParamRelation, raw), where+"."+blockParamRelation)
		return "", false
	}
	if name == "" {
		add("PRES-030", fmt.Sprintf(
			"a related-list's `params.%s` is empty; it must name one of the host entity's declared collection edges",
			blockParamRelation), where+"."+blockParamRelation)
		return "", false
	}
	return name, true
}

// ExpandLayouts validates every view's `layout` declaration and returns the
// accepted trees in declaration order.
//
// Errors are diagnostics, not a returned error, for the reason interact.go
// states: one bad declaration must not hide the rest.
//
// A view that declares no layout yields no Layout and no diagnostic. That is the
// additive case (00-decisions §8): layout arrived after the pages that have none,
// and a page with no declared regions renders exactly as it did before.
func ExpandLayouts(spec *Spec) ([]Layout, []diagnostic.Diagnostic) {
	if spec == nil {
		return nil, nil
	}
	var diags []diagnostic.Diagnostic
	var out []Layout
	for _, view := range spec.Views {
		if view.Layout == nil {
			continue
		}
		loc := fmt.Sprintf("presentation.yaml.views[%s].layout", view.ID)
		add := func(code, message, where string) {
			diags = append(diags, diagnostic.Diagnostic{
				Code:     code,
				Severity: diagnostic.SeverityError,
				Message:  message,
				Location: where,
				Source:   presentationViewSource(view.ID),
			})
		}
		layout, ok := expandOneLayout(view, loc, add)
		if !ok {
			continue
		}
		out = append(out, layout)
	}
	return out, diags
}

// expandOneLayout validates a single view's declaration and returns its tree.
// ok is false when any rule rejected it — the layout is then dropped whole, never
// carried with a half-checked tree, because a tree with an unreadable slot is a
// page whose geometry nobody can reason about.
func expandOneLayout(view View, loc string, add func(code, message, where string)) (Layout, bool) {
	layout := Layout{ViewID: view.ID, Entity: view.Entity}
	fail := false

	// PRES-019: layout arranges a LIST page's regions. A form's regions are its
	// field groups (view.groups / view.blocks), which the form template already
	// renders; letting a form also declare a layout tree would give one page two
	// statements of where its sections go. An api declaration has no page at all.
	//
	// This is checked before the tree so a layout on a form view is reported as
	// what it is rather than as whatever its slots happen to be missing.
	if view.Kind != "list" {
		add("PRES-019", fmt.Sprintf(
			"layout may only be declared on a list view; view %q is kind %q — a form's regions are its groups/blocks and an api declaration has no page to arrange",
			view.ID, view.Kind), loc)
		return layout, false
	}

	tree := layouttree.Parse(view.Layout)
	layout.Tree = tree
	layout.Legacy = !layouttree.UsesTree(view.Layout)

	// The authoring-form and whole-tree rules first, so the messages below read
	// as findings about a tree the author actually wrote.
	layouttree.ValidateDeclaration(view.Layout, tree, loc, func(code, path, message string) {
		add(code, message, path)
		fail = true
	})

	// The legacy form's positions. Checked on the DECLARATION, not the tree: the
	// synthesized tree has already routed every block into a slot by the time it
	// exists, so a bad position is only visible on what the author wrote.
	if layout.Legacy {
		for i, b := range view.Layout.Blocks {
			if !containsLayoutStr(legacyPositions, strings.TrimSpace(b.Position)) {
				add("PRES-018", fmt.Sprintf(
					"legacy layout block position %q is not one of %s; the legacy form has three placements, and a mode+slots declaration is how a page asks for anything else",
					b.Position, strings.Join(legacyPositions, " | ")),
					fmt.Sprintf("%s.blocks[%d].position", loc, i))
				fail = true
			}
		}
	}

	// Region kinds, over the TREE rather than the declaration: the mode form puts
	// blocks in slots and the legacy form in a list, and one walk covers both. It
	// also means a block nested inside an arrange group three levels down is
	// checked, which a declaration-level walk of `blocks` would miss entirely.
	blocks := layouttree.Blocks(tree)
	seenID := map[string]bool{}
	resolved := make([]ResolvedBlock, 0, len(blocks))
	for i, b := range blocks {
		path := fmt.Sprintf("%s.blocks[%d]", loc, i)
		kind := strings.TrimSpace(b.Kind)
		if kind == "" {
			add("PRES-001", "layout block requires a `kind` (stat-bar | breakdown-table | filter-bar | related-list)", path+".kind")
			fail = true
			continue
		}
		if !layoutBlockKinds[kind] {
			add("PRES-009", fmt.Sprintf(
				"layout block kind %q is not registered; the region kinds are %s",
				kind, strings.Join(sortedLayoutKeys(layoutBlockKinds), " | ")), path+".kind")
			fail = true
			continue
		}
		id := resolveBlockID(blocks, i, b)
		if seenID[id] {
			add("PRES-001", fmt.Sprintf(
				"layout block id %q is used twice in view %q; a region id addresses one region on the page, so a duplicate would render the same content twice",
				id, view.ID), path+".id")
			fail = true
			continue
		}
		seenID[id] = true
		block := ResolvedBlock{ID: id, Kind: kind, Title: b.Title, Params: b.Params, DeclPath: path}
		// Batch 3 reads two kinds' parameters. Every other kind's parameters
		// stay unread here, and that asymmetry is the point: the layout pass
		// decides GEOMETRY, so a rule it stated about a region's data would be
		// a second source for a fact the wire contract holds. What it reads
		// here is the region's SELECTION — which of the layer-supplied facts it
		// shows — which is a presentation-side declaration in the PS's own
		// vocabulary and cannot be derived from the layers below.
		ok := true
		switch kind {
		case "filter-bar":
			block.Filter, ok = readFilterSelection(b.Params, path, add)
		case "related-list":
			block.Related, ok = readRelatedRelation(b.Params, path, add)
		}
		if !ok {
			fail = true
			continue
		}
		resolved = append(resolved, block)
	}
	layout.Blocks = resolved
	return layout, !fail
}

// resolveBlockID returns the region's identifier, deriving one when the
// declaration omits it.
//
// The derivation is `<kind>-<ordinal>` with the ordinal counted per kind, so two
// stat-bars in one view get different ids and a region added at the END of a
// slot does not renumber the ones before it. That last property is why this is
// not a positional index over the whole tree: an ordinal that shifted whenever a
// region moved would make every golden and every frontend diff noisy for a
// declaration change that moved nothing.
func resolveBlockID(blocks []prespec.LayoutBlock, index int, b prespec.LayoutBlock) string {
	if b.ID != "" {
		return b.ID
	}
	ordinal := 0
	for i := index; i >= 0; i-- {
		if blocks[i].Kind == b.Kind {
			ordinal++
		}
	}
	if ordinal == 1 {
		return b.Kind
	}
	return fmt.Sprintf("%s-%d", b.Kind, ordinal)
}

func sortedLayoutKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func containsLayoutStr(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// LayoutByView indexes the expanded layouts by declaring view id.
func LayoutByView(layouts []Layout) map[string]Layout {
	out := make(map[string]Layout, len(layouts))
	for _, l := range layouts {
		out[l.ViewID] = l
	}
	return out
}
