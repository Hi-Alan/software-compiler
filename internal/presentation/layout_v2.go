package presentation

import (
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/layouttree"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// ProjectLayouts writes the validated page-region trees onto the pages they
// belong to, as Frontend IR carriers.
//
// Like ProjectRelations it runs AFTER Lower: it rewrites the frontend IR the
// lowering produced, and it must see the page as the authorization crop left it.
// It also runs on the layout set the Expand already validated, so the page lookup
// goes through the same (entity, kind) view finder ProjectRelations uses — the
// two carriers land on a page by ONE rule, not two that could disagree.
//
// It carries the normalized tree, never the declaration. A target that
// re-derived the tree from the raw declaration would have to re-implement the
// legacy synthesis, and two targets would then disagree about what a
// three-position declaration means — the same fact stated twice.
func ProjectLayouts(frontend *tir.Frontend, spec *Spec, layouts []Layout) []diagnostic.Diagnostic {
	if frontend == nil || spec == nil || len(layouts) == 0 {
		return nil
	}
	byView := LayoutByView(layouts)
	for i := range frontend.Pages {
		page := &frontend.Pages[i]
		if page.Kind != "list" {
			continue
		}
		view := viewForPage(spec, page.Entity, page.Kind, page.Path)
		if view == nil {
			continue
		}
		layout, ok := byView[view.ID]
		if !ok {
			continue
		}
		page.Layout = pageLayout(layout)
	}
	return nil
}

// pageLayout converts one validated layout to its IR carrier.
//
// The flat region list lives once on the root, not on each blocks node: a region
// that appeared both in its node and on the root would give the frontend two
// places to read one region's identity from, and they could disagree.
func pageLayout(l Layout) *tir.PageLayout {
	out := &tir.PageLayout{Legacy: l.Legacy}
	projectLayoutNode(&l.Tree, out)
	out.Blocks = regionCarriers(l.Blocks)
	return out
}

func projectLayoutNode(n *layouttree.Node, out *tir.PageLayout) {
	out.Type = n.Type
	out.Mode = n.Mode
	out.Side = n.Side
	out.Arrange = n.Arrange
	out.Columns = n.Columns
	for _, slot := range n.Slots {
		child := tir.PageLayout{}
		projectLayoutNode(&slot.Node, &child)
		out.Slots = append(out.Slots, tir.PageLayoutSlot{Name: slot.Name, Node: child})
	}
}

func regionCarriers(blocks []ResolvedBlock) []tir.PageLayoutBlock {
	if len(blocks) == 0 {
		return nil
	}
	out := make([]tir.PageLayoutBlock, 0, len(blocks))
	for _, b := range blocks {
		out = append(out, tir.PageLayoutBlock{
			ID: b.ID, Kind: b.Kind, Title: b.Title,
			Filter: b.Filter, Related: b.Related,
		})
	}
	return out
}
