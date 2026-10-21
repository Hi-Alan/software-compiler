package v2

import (
	"fmt"

	"github.com/Alan/SoftwareCompiler/internal/projection/wire"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// This file is the renderer's module for the pure-presentation class on list
// pages (spec/11 §2.3): the four fixed effects a list view declares as client
// behaviour. The wire carries them as validated data; this file compiles each
// relation's closed-set condition into the JavaScript arrow function the page
// evaluates, using the SAME predicate compiler a form relation uses
// (frontPredicateExpr) — one operator set, one spelling per operator.
//
// The split into four lists is what the template ranges over, and it is a
// build-time split for the reason splitRelations is: Jet can range a field but
// not a method, and a single list the template switched on would carry four
// dead branches on every page.
//
// SelectionMode is the one fact here that joins two sources: a batch collection
// action needs a MULTIPLE selection column, while master-selection alone wants
// a single one. The page has one column, so the batch need wins; the detail
// strip then reads the first selected row (the template says so).

// ListInteractionView is one pure-presentation relation as the list template
// consumes it.
type ListInteractionView struct {
	Kind   string
	Source string
	Target string
	// Label is the target column's label — the badge's anchor text or the
	// detail strip's field name. The compiler resolves it from the page's own
	// column, so the template never reads a label off a bare key.
	Label string
	// When is the condition as an arrow-function EXPRESSION over the value the
	// Kind reads: `(v: Record<string, unknown>) => <expr>` for filter-linkage
	// (the bar's current values) and `(row: ...) => <expr>` for the three
	// row-level Kinds. It is an expression rather than a bare predicate so the
	// page passes one callable to the shared helper; the operators inside were
	// compiled here, never parsed in the browser.
	When string
}

// applyInteractions splits the wire's pure-presentation shapes into the
// template-facing lists and settles the selection column's mode.
//
// It runs after the page's columns are built — the target labels come from
// them — and after the collection actions are mounted, because whether a
// multiple selection is needed is a fact about those entries.
func (c *FrontendPageContext) applyInteractions(shapes []wire.PureInteractionShape) error {
	for _, s := range shapes {
		read := "row['" + s.When.Field + "']"
		param := "row"
		if s.Kind == "filter-linkage" {
			// The linkage evaluates its condition over the bar's current
			// values, not over a row: that is the class's fixed effect.
			read = "v['" + s.When.Field + "']"
			param = "v"
		}
		expr, err := frontPredicateExpr(c.Entity, s.Kind, &tir.RelationPredicate{
			Field:  s.When.Field,
			Op:     s.When.Op,
			Values: s.When.Values,
		}, read)
		if err != nil {
			return fmt.Errorf("page %s: %w", c.Path, err)
		}
		view := ListInteractionView{
			Kind:   s.Kind,
			Source: s.Source,
			Target: s.Target,
			Label:  c.columnLabel(s.Target),
			When:   "(" + param + ": Record<string, unknown>) => " + expr,
		}
		switch s.Kind {
		case "filter-linkage":
			c.FilterLinkages = append(c.FilterLinkages, view)
		case "badge-count":
			c.BadgeCounts = append(c.BadgeCounts, view)
		case "master-selection":
			c.MasterSelections = append(c.MasterSelections, view)
		case "selection-action":
			c.SelectionActions = append(c.SelectionActions, view)
			if c.SelectionLabelField == "" {
				c.SelectionLabelField = s.Target
			}
		default:
			return fmt.Errorf("page %s: pure-presentation kind %q has no list rendering in this target", c.Path, s.Kind)
		}
	}

	// One column, two needs: a selection-bound entry reads a row SET, so it
	// forces multiple — the collection loop already recorded that — while
	// master-selection alone reads one row (spec/11 §2.3's table says
	// "single-select column"). The batch need wins because a multi-row command
	// over a single-select column could never fill its selection binding.
	if len(c.MasterSelections) > 0 && c.SelectionMode == "" {
		c.SelectionMode = "single"
		c.HasSelection = true
	}
	batch := c.SelectionMode == "multiple"
	if batch && len(c.SelectionActions) > 0 {
		// Every selection-bound entry is gated by the conjunction: the Kind's
		// effect is "enable the batch entries", and the PS has no field
		// binding a relation to one action, so the gate covers them all.
		//
		// The gate is emitted only when a batch entry is mounted. With none,
		// there is no entry to enable and no selection ref on the page; the
		// relation's effect is vacuous here, which is the same outcome as a
		// target that mounts no collection entry at all.
		c.SelectionGate = true
		for i := range c.CollectionActions {
			if c.CollectionActions[i].SelectionParam != "" {
				c.CollectionActions[i].SelectionGuard = true
			}
		}
	}
	c.UsesSelectedRows = len(c.MasterSelections) > 0 || c.SelectionGate
	c.HasListInteractions = len(c.FilterLinkages)+len(c.BadgeCounts)+len(c.MasterSelections) > 0 || c.SelectionGate
	return nil
}

// columnLabel resolves a column's declared label, falling back to its name.
func (c *FrontendPageContext) columnLabel(name string) string {
	for _, col := range c.Columns {
		if col.Name == name {
			if col.Label != "" {
				return col.Label
			}
			return name
		}
	}
	return name
}
