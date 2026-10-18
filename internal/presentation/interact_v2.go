package presentation

import (
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// ProjectRelations writes the validated cross-slot relations onto the pages
// they belong to, as Frontend IR carriers.
//
// It is separate from ProjectV2 for two reasons that are not tidiness. First,
// ProjectV2 runs AFTER Lower (it rewrites the IR the lowering produced), while
// this runs on the relation set the Interaction Expand pass already resolved —
// so the two have different inputs and different positions in the pipeline.
// Second, a relation's slots were checked against the PS view, not against the
// lowered page: a page that exists for the view's (entity, kind) gets the
// view's relations wholesale, and a page with no view gets none.
//
// A relation whose target the lowered page does not carry is reported as
// PRES-002 and skipped. That case is reachable — the authorization crop removes
// a statically restricted field from page.Fields after the expand pass resolved
// the relation against the un-cropped view — and it is exactly the case where
// emitting the relation anyway would splice a guard onto a control the page does
// not render.
func ProjectRelations(frontend *tir.Frontend, spec *Spec, relations []Relation) []diagnostic.Diagnostic {
	if frontend == nil || spec == nil || len(relations) == 0 {
		return nil
	}
	byView := map[string][]Relation{}
	for _, rel := range relations {
		byView[rel.ViewID] = append(byView[rel.ViewID], rel)
	}
	var diags []diagnostic.Diagnostic
	for i := range frontend.Pages {
		page := &frontend.Pages[i]
		view := viewForPage(spec, page.Entity, page.Kind, page.Path)
		if view == nil {
			continue
		}
		rels, ok := byView[view.ID]
		if !ok || len(rels) == 0 {
			continue
		}
		present := pageSlots(page)
		for _, rel := range rels {
			if rel.Target != submitTarget && !present[rel.Target] {
				diags = append(diags, diagnostic.Diagnostic{
					Code:     "PRES-002",
					Severity: diagnostic.SeverityError,
					Message: "interaction targets field " + rel.Target +
						", which the projected page does not carry (a statically cropped field leaves no control to attach the relation to)",
					Location: rel.ViewID,
					Source:   presentationViewSource(rel.ViewID),
				})
				continue
			}
			page.Relations = append(page.Relations, pageRelation(rel))
		}
	}
	return diags
}

// pageRelation converts one resolved relation to its IR carrier. The predicate
// the frontend evaluates is `When` for the pure-presentation and advisory
// classes, and the bound constraint's own closed-set predicate for the
// rule-bound class — a single assignment of "where the condition came from",
// because the two classes must not be able to disagree about it.
func pageRelation(rel Relation) tir.PageRelation {
	out := tir.PageRelation{
		Kind:       rel.Kind,
		Class:      rel.Class,
		Source:     rel.Source,
		Target:     rel.Target,
		Effect:     rel.Effect,
		Binding:    rel.Binding,
		Advisory:   rel.Advisory,
		ServerOnly: rel.ServerOnly,
	}
	if rel.When != nil {
		out.When = &tir.RelationPredicate{
			Field:  rel.When.Field,
			Op:     rel.When.Op,
			Values: append([]string(nil), rel.When.Values...),
		}
	} else if rel.Predicate != nil {
		out.When = &tir.RelationPredicate{
			Field:  rel.Predicate.Field,
			Op:     rel.Predicate.Op,
			Values: append([]string(nil), rel.Predicate.Values...),
		}
	}
	return out
}

// pageSlots is the set of field and column names the lowered page actually
// carries — the universe a relation's target must land in.
func pageSlots(page *tir.Page) map[string]bool {
	slots := map[string]bool{}
	for _, f := range page.Fields {
		slots[f.Name] = true
	}
	for _, c := range page.Columns {
		slots[c.Name] = true
	}
	for _, b := range page.Blocks {
		for _, f := range b.Fields {
			slots[f] = true
		}
	}
	return slots
}
