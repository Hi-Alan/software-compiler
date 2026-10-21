package pattern

import (
	"sort"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

// RenderTouches is the Pattern → Target overlay contract after Expand + Lower.
//
// Targets MUST cover these IR semantic keys in overlays/registry.yaml (or the
// corresponding frontend recipe), organized by key — NOT by Pattern name
// directories such as templates/*/crud/.
//
// Relationship:
//
//	Pattern Expand → CapIR/TIR semantic keys → registry kinds / recipe support
type RenderTouches struct {
	// Actions are endpoint action names (TIR endpoints[].actions).
	// Backend Targets MUST register them under registry.yaml `actions`.
	Actions []string

	// PageKinds are CapIR/TIR pages[].kind values.
	// Frontend Targets MUST support them in their frontend recipe (MVP: frontend_crud).
	// They are not registry.yaml keys in the current overlay model.
	PageKinds []string
}

// HasRenderTouches is implemented by Patterns that declare a Render contract.
type HasRenderTouches interface {
	RenderTouches() RenderTouches
}

// RenderTouches returns the crud → Target overlay contract.
func (CrudPattern) RenderTouches() RenderTouches {
	return RenderTouches{
		Actions:   append([]string{}, crudActions...),
		PageKinds: append([]string{}, crudPageKinds...),
	}
}

// UnionRenderTouches merges RenderTouches for the given pattern names.
// Patterns without HasRenderTouches contribute nothing (MVP: only crud declares).
func (r *Registry) UnionRenderTouches(names []string) (RenderTouches, error) {
	var out RenderTouches
	seenAct := map[string]bool{}
	seenPage := map[string]bool{}

	for _, name := range names {
		p, ok := r.byName[name]
		if !ok {
			return RenderTouches{}, diagnostic.Failf("PAT-001", "unknown pattern %q", name)
		}
		ht, ok := p.(HasRenderTouches)
		if !ok {
			continue
		}
		t := ht.RenderTouches()
		for _, a := range t.Actions {
			if a == "" || seenAct[a] {
				continue
			}
			seenAct[a] = true
			out.Actions = append(out.Actions, a)
		}
		for _, k := range t.PageKinds {
			if k == "" || seenPage[k] {
				continue
			}
			seenPage[k] = true
			out.PageKinds = append(out.PageKinds, k)
		}
	}
	sort.Strings(out.Actions)
	sort.Strings(out.PageKinds)
	return out, nil
}
