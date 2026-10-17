package v2

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// This file is the frontend renderer's module for the page-region tree (S6a
// batch 2, INTERACTION.md §9.5).
//
// It does NOT re-derive the tree. The IR carries the normalized tree — including
// the legacy synthesis — and this file's only job is to hand it to the template
// as data and to check the one thing the IR cannot check for itself: that every
// region the page declares is a region the target can actually draw.
//
// That check is load-bearing. A layout naming a region kind no fragment covers
// would otherwise compile to a page with a hole in it: the tree is walked, the
// block is looked up, nothing matches, and the page renders one region fewer than
// it declares — with no diagnostic anywhere. That is the "error that does not
// error" this repo refuses, and it is why an unknown region kind fails the BUILD
// here rather than degrading.

// LayoutBlockKindNames are the region kinds this target's PageFrame can render,
// keyed by the kind the IR carries.
//
// A target with no layout support (one whose pages declare no regions) is
// charged nothing: it mounts no Layout and no kind is looked up. A target that
// DOES mount regions owes this table an entry per kind — the same closed-set
// discipline the field-type tables apply, applied to regions. The batch that adds
// a kind to the layout pass's own table is not required to add an entry here,
// which is why the lookup below fails the build rather than rendering a hole.
var LayoutBlockKindNames = map[string]bool{
	"stat-bar":        true,
	"breakdown-table": true,
	"filter-bar":      true,
	"related-list":    true,
}

// LayoutView is the page-region tree as the list template consumes it.
//
// Node is the tree SERIALIZED, not a Go structure the template ranges over.
// Two reasons, both about what a template can be trusted to do:
//
//   - the template emits `JSON.parse('<literal>')` once and passes the object
//     down through slots, which is what makes the recursion a real component
//     rather than a compile-time unroll — and an unroll would need a compile-time
//     branch per depth level, i.e. a compiler that silently stops at depth 3;
//   - a Go-typed tree would put Go's map ordering into the emitted source, and
//     the emitted source is what a golden compares byte for byte.
//
// Literal is the same tree already JSON-encoded for the template to splice into
// a `JSON.parse('…')` call. It is computed once here rather than in the template
// because a template cannot JSON-encode.
type LayoutView struct {
	// Node is the tree as a JSON string literal.
	Node string
	// RegionJSON is the page's region table as a JS object literal keyed by
	// region id: {id: {kind, title}}. The template parses it once and hands it
	// down, so a region's kind is stated in exactly one place in the emitted
	// page.
	RegionJSON string	// BlockIDs are the page's region ids in tree order. The list template does
	// not range over them (PageFrame reads them off the tree), so they exist for
	// the renderer's own checks and for a test that wants to name a region
	// without parsing the tree.
	BlockIDs []string
}

// buildLayoutView converts a page's IR carrier into the template's view.
//
// A page whose layout declares a region kind with no fragment here fails the
// build: the tree would walk to that block, find nothing to mount, and render a
// page silently missing a region. That is reachable rather than theoretical
// because the layout pass's closed set (internal/presentation) and this target's
// fragments are two independent tables — and the batch that adds a region kind to
// the first is not required to add a fragment here.
func buildLayoutView(entity string, layout *tir.PageLayout) (*LayoutView, error) {
	if layout == nil {
		return nil, nil
	}
	body, err := json.Marshal(layoutNodeForTarget(layout))
	if err != nil {
		return nil, fmt.Errorf("page %s: layout tree cannot be encoded for the frontend: %w", entity, err)
	}
	view := &LayoutView{Node: string(body)}
	regions := map[string]any{}
	for _, block := range layout.Blocks {
		if _, ok := LayoutBlockKindNames[block.Kind]; !ok {
			return nil, fmt.Errorf(
				"page %s: layout region %q has kind %q, which this target has no fragment for (known: %s). A region with no fragment renders as a hole in the page, so this fails the build rather than emitting one.",
				entity, block.ID, block.Kind, knownLayoutKinds())
		}
		region := map[string]any{"kind": block.Kind}
		if block.Title != "" {
			region["title"] = block.Title
		}
		regions[block.ID] = region
		view.BlockIDs = append(view.BlockIDs, block.ID)
	}
	// The region table is marshalled from a map on purpose: encoding/json emits
	// object keys in sorted order, so the literal is byte-stable across runs and
	// the emitted source — which a golden compares byte for byte — does not
	// depend on Go's map iteration order.
	literal, err := json.Marshal(regions)
	if err != nil {
		return nil, fmt.Errorf("page %s: layout region table cannot be encoded: %w", entity, err)
	}
	view.RegionJSON = string(literal)
	return view, nil
}

// layoutNodeForTarget strips the carrier down to what the component reads.
//
// The carrier's Blocks list is dropped from the TREE (it lives on the root, once)
// and Legacy is kept: PageFrame uses neither, but the emitted page's reader does,
// and a component that cannot see `legacy` gives the artifact no way to answer
// why a nesting exists that the declaration never wrote.
func layoutNodeForTarget(n *tir.PageLayout) map[string]any {
	out := map[string]any{"type": n.Type}
	if n.Mode != "" {
		out["mode"] = n.Mode
	}
	if n.Side != "" {
		out["side"] = n.Side
	}
	if n.Arrange != "" {
		out["arrange"] = n.Arrange
	}
	if n.Columns != 0 {
		out["columns"] = n.Columns
	}
	if n.Legacy {
		out["legacy"] = true
	}
	if len(n.Blocks) > 0 {
		ids := make([]string, 0, len(n.Blocks))
		for _, b := range n.Blocks {
			ids = append(ids, b.ID)
		}
		out["block_ids"] = ids
	}
	if len(n.Slots) > 0 {
		slots := map[string]any{}
		for _, slot := range n.Slots {
			slots[slot.Name] = layoutNodeForTarget(&slot.Node)
		}
		out["slots"] = slots
	}
	return out
}

// sortedRegionLiteral converts the region table to a shape json.Marshal emits in
// a stable order. encoding/json sorts map keys, so a map is already stable; the
// helper exists to say so in one place rather than leave it as an assumption.
func sortedRegionLiteral(regions map[string]any) map[string]any { return regions }

func knownLayoutKinds() string {
	kinds := make([]string, 0, len(LayoutBlockKindNames))
	for k := range LayoutBlockKindNames {
		kinds = append(kinds, k)
	}
	sort.Strings(kinds)
	return strings.Join(kinds, " | ")
}
