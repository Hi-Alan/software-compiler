package wire

import (
	"fmt"
	"sort"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// This file is the wire face of the pure-presentation class (spec/11 §2.3):
// the four relations a list view renders as client behaviour rather than as a
// server-enforced rule. The presentation pass validated them against the PS
// view; this composition is the one place that can check them against the
// QUERY FACE the page will actually send — the filter-bar's controls and the
// list source's L3 filter keys — because only the wire knows what those two
// composed to.
//
// The check is load-bearing for the same reason attachFilters' closed-set
// check is: a linkage whose target the list request cannot filter compiles to a
// page that merges a parameter nothing reads, and the failure is a filter that
// silently does nothing. The wire refuses that at build time.
//
// A page with no filter bar or no layout is deliberately NOT skipped wholesale:
// badge-count, master-selection and selection-action need no region, so only
// filter-linkage depends on the bar — and a linkage without one is refused
// here rather than dropped by a layout guard.

// PureInteractionShape is one pure-presentation relation as the renderers
// consume it. The effect is fixed by Kind (spec/11 §2.3's table), so the shape
// carries no `effect`: the template mounts the one behaviour the Kind names.
//
// When is a closed-set predicate over the list's own values — the filter-bar's
// current values for filter-linkage, the row for the three row-level kinds —
// which is why it is carried as data and compiled by the frontend renderer
// against one evaluator.
type PureInteractionShape struct {
	Kind   string         `yaml:"kind"`
	Source string         `yaml:"source,omitempty"`
	Target string         `yaml:"target"`
	When   PredicateShape `yaml:"when"`
}

// PredicateShape is the closed-set condition serialized for the renderers. It
// is the wire's copy of the IR predicate: field, operator, and the operator's
// operands. The operator set is the shared ten-operator closed set; the wire
// does not re-validate it (the presentation pass did) and the renderer's
// compiler is total over it.
type PredicateShape struct {
	Field  string   `yaml:"field"`
	Op     string   `yaml:"op"`
	Values []string `yaml:"values,omitempty"`
}

// attachInteractions composes a list view's pure-presentation relations onto
// its wire shape, cross-checking filter-linkage against the query face.
//
// Relations of the other classes are not touched here: a rule-bound relation is
// rendered against the form's controls and an advisory against its own channel,
// and neither reads the list's query parameters.
func attachInteractions(view *ViewShape, relations []tir.PageRelation, diags *[]diagnostic.Diagnostic) {
	if view == nil || view.Kind != "list" || len(relations) == 0 {
		return
	}
	for _, rel := range relations {
		if rel.Class != "pure-presentation" {
			continue
		}
		if rel.When == nil {
			// Unreachable through ExpandInteractions (PAT-VAL-020 refuses an
			// absent `when`) and refused here anyway: a relation with no
			// condition that reaches the contract would render a guard the
			// template cannot compile, and dropping it silently is the hole
			// this composition exists to close.
			*diags = append(*diags, interactionDiag(view.ViewID,
				fmt.Sprintf("pure-presentation %q has no `when` closed-set predicate; its effect has no condition to evaluate, so it cannot be rendered", rel.Kind)))
			continue
		}
		if rel.Kind == "filter-linkage" && !checkFilterLinkage(view, rel, diags) {
			continue
		}
		view.Interactions = append(view.Interactions, PureInteractionShape{
			Kind:   rel.Kind,
			Source: rel.Source,
			Target: rel.Target,
			When: PredicateShape{
				Field:  rel.When.Field,
				Op:     rel.When.Op,
				Values: append([]string(nil), rel.When.Values...),
			},
		})
	}
}

// checkFilterLinkage applies the query-face rule spec/11 §2.3 states for the
// linkage: the source and the `when` field MUST be controls the page's
// filter-bar provides (the linkage evaluates against the bar's current values),
// and the target MUST be a filter key the list source actually sends. Anything
// else compiles to a request parameter nothing reads.
func checkFilterLinkage(view *ViewShape, rel tir.PageRelation, diags *[]diagnostic.Diagnostic) bool {
	barFields := filterBarFields(view)
	if len(barFields) == 0 {
		*diags = append(*diags, interactionDiag(view.ViewID, fmt.Sprintf(
			"filter-linkage %q requires a filter-bar on page %s: its `when` is evaluated against the bar's current values, and this page declares no bar to read",
			rel.Kind, view.ViewID)))
		return false
	}
	if rel.Source == "" {
		*diags = append(*diags, interactionDiag(view.ViewID, fmt.Sprintf(
			"filter-linkage %q declares no `source`; its source is the filter-bar control whose value is copied into the list request, so it MUST name one of the bar's fields (%s)",
			rel.Kind, joinOrNone(barFieldNames(barFields)))))
		return false
	}
	if !barFields[rel.Source] {
		*diags = append(*diags, interactionDiag(view.ViewID, fmt.Sprintf(
			"filter-linkage %q reads source %q, which the page's filter-bar does not provide (the bar's fields are: %s); a linkage may only read a control the bar renders",
			rel.Kind, rel.Source, joinOrNone(barFieldNames(barFields)))))
		return false
	}
	if !barFields[rel.When.Field] {
		*diags = append(*diags, interactionDiag(view.ViewID, fmt.Sprintf(
			"filter-linkage %q evaluates its `when` over %q, which the page's filter-bar does not provide (the bar's fields are: %s); the condition reads the bar's current values, so it may only name one of them",
			rel.Kind, rel.When.Field, joinOrNone(barFieldNames(barFields)))))
		return false
	}
	list := filterSource(view, "list")
	if list == nil {
		*diags = append(*diags, interactionDiag(view.ViewID, fmt.Sprintf(
			"filter-linkage %q is declared on page %s, whose wire view composes no list source; the linkage merges into the list read, so with no list read there is nothing to narrow",
			rel.Kind, view.ViewID)))
		return false
	}
	for _, key := range list.FilterKeys {
		if key == rel.Target {
			return true
		}
	}
	*diags = append(*diags, interactionDiag(view.ViewID, fmt.Sprintf(
		"filter-linkage %q targets %q, which the list source does not declare as a filter key (the L3 closed set is: %s); a linkage may only send a parameter the endpoint accepts",
		rel.Kind, rel.Target, joinOrNone(list.FilterKeys))))
	return false
}

// filterBarFields is the union of the controls every filter-bar on the page
// provides. A page declares at most one bar in practice, but the interaction
// does not name a block, so the union is the honest reading of "the page's
// filter-bar provides this field".
func filterBarFields(view *ViewShape) map[string]bool {
	out := map[string]bool{}
	for _, bar := range view.Filters {
		if bar == nil {
			continue
		}
		for _, f := range bar.Fields {
			out[f.Name] = true
		}
	}
	return out
}

// barFieldNames returns the bar's field set in a stable spelling for messages.
func barFieldNames(fields map[string]bool) []string {
	out := make([]string, 0, len(fields))
	for name := range fields {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// interactionDiag builds the PRES-032 diagnostic for a pure-presentation
// relation the query face cannot serve. It is the same code attachFilters
// raises for a bar field outside L3: both are one refusal — "the page may only
// send what the query face declares" — stated against the declaration that
// broke it.
func interactionDiag(viewID, message string) diagnostic.Diagnostic {
	return diagnostic.Diagnostic{
		Code:     "PRES-032",
		Severity: diagnostic.SeverityError,
		Message:  message,
		Location: "wire.views[" + viewID + "].interactions",
	}
}
