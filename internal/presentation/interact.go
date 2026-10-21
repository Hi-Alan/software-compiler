package presentation

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/prespec"
)

// The three classes of theory/INTERACTION.md §2.3.1. A relation's class is a
// property of its Kind alone — the author never states it — so these three sets
// are the single source the validator, the frontend lowering and the tests all
// read. TestInteractKindPartitionIsTotal asserts they partition §9.1's twelve
// entries, so a Kind added to one without the others cannot compile.
const (
	// ClassRuleBound relations carry no condition: `binding` names the BIR
	// constraint holding the rule, and the shell renders it.
	ClassRuleBound = "rule-bound"
	// ClassPurePresentation relations carry a closed-set `when` over
	// view-declared slots and bind no BIR constraint.
	ClassPurePresentation = "pure-presentation"
	// ClassBusinessLayer relations are not declarable in a PS at all; their
	// semantics belong to CEL computed / the lookup filter / BIR defaults.
	ClassBusinessLayer = "business-layer"
)

var ruleBoundKinds = map[string]bool{
	"conditional-reveal":   true,
	"enable-disable":       true,
	"read-only":            true,
	"conditional-required": true,
	"range-gating":         true,
}

var purePresentationKinds = map[string]bool{
	"filter-linkage":   true,
	"master-selection": true,
	"selection-action": true,
	"badge-count":      true,
}

var businessLayerKinds = map[string]bool{
	"derived":          true,
	"cascading-select": true,
	"default-value":    true,
}

// businessLayerCorrection names, per business-layer Kind, the construct that
// actually carries its semantics. Without it the rejection is a dead end: the
// author is told the Kind is not allowed here and nothing about where it goes.
var businessLayerCorrection = map[string]string{
	"derived":          "a CEL computed field (RFC-0005): the aggregate is a business-layer calculation, not a view relation",
	"cascading-select": "the lookup pattern's filter parameter: the narrowing is a data-source property, not a view relation",
	"default-value":    "the BIR field's `default`: an initial value belongs to the model, not to the page",
}

// ruleBoundEffects is the closed effect set for the rule-bound class
// (ADR-0001 §9 D-pres-2). None of the five can weaken the server-side check:
// each is applied on top of a guard that rejects the request regardless.
var ruleBoundEffects = map[string]bool{
	"disable": true, "reveal": true, "hide": true, "require": true, "confirm": true,
}

// advisoryEffects is the tighten-only subset (§2.3.3 restriction 1). `reveal`
// and `hide` are absent on purpose: they change what the page shows, which is
// not a tightening of anything.
var advisoryEffects = map[string]bool{
	"require": true, "readonly": true, "disable": true, "confirm": true,
}

// closedPredicateOps is the shared closed operator set (RFC-0020 §6's ten
// operators — the same set a BIR constraint's `require` form and a frontend
// action precondition use). It is the ONLY condition language the presentation
// side accepts: no CEL, no JavaScript, nothing that would need a second
// evaluator in the browser.
var closedPredicateOps = map[string]bool{
	"is_empty": true, "is_not_empty": true, "equals": true, "not_equals": true,
	"is_true": true, "is_false": true, "one_of": true, "ref_is_sentinel": true,
	"greater_than": true, "less_than": true,
}

// closedPredicateNeedsValues lists the operators whose right-hand operand
// travels in Values. The unary forms carry none, and a value-carrying operator
// with no value is a comparison against undefined — the same refusal
// internal/bir/validate.go makes for a constraint's `require` form.
var closedPredicateNeedsValues = map[string]bool{
	"equals": true, "not_equals": true, "one_of": true,
	"greater_than": true, "less_than": true,
}

// submitTarget is the reserved target naming the form's submit control. It is
// not a field, so it bypasses the view-slot check and is gated on the advisory
// + confirm combination instead.
const submitTarget = "submit"

// effectForConfirm is the effect a submit-target relation must carry.
const effectForConfirm = "confirm"

// ClassifyKind returns the §2.3.1 class of a relation Kind. ok is false for a
// Kind outside the enumeration; the caller reports it against the closed set.
func ClassifyKind(kind string) (class string, ok bool) {
	switch {
	case ruleBoundKinds[kind]:
		return ClassRuleBound, true
	case purePresentationKinds[kind]:
		return ClassPurePresentation, true
	case businessLayerKinds[kind]:
		return ClassBusinessLayer, true
	}
	return "", false
}

// Relation is one validated cross-slot relation, resolved against the BIR and
// against its own view. It is this pass's output and the frontend lowering's
// input.
type Relation struct {
	// ViewID is the declaring view. A relation never crosses views: both its
	// slots resolve within this one.
	ViewID string
	Kind   string
	Class  string
	Source string
	Target string
	// Binding is the rule-bound class's resolved constraint name. Empty for
	// every other class — a pure-presentation or advisory relation that
	// carries one is rejected, not silently stripped.
	Binding string
	Effect  string
	// When is the pure-presentation condition or the advisory channel's. Nil
	// for the rule-bound class, whose condition lives in the bound constraint.
	When *prespec.ClosedPredicate
	// Advisory marks the scene-dependent channel (§2.3.3).
	Advisory bool
	// Predicate is the rule-bound class's client-side spelling, read off the
	// bound constraint's own closed-set `require` form so the shell and the
	// server guard state the rule once. Nil when the bound constraint has no
	// closed-set form, which ServerOnly then records.
	Predicate *prespec.ClosedPredicate
	// ServerOnly marks a rule-bound relation whose bound constraint has no
	// closed-set predicate form, so nothing about its condition can be
	// evaluated in the browser.
	//
	// This is reachable in the parent project, and it is the COMMON case rather
	// than an edge: RFC-0020 §6 gives the closed-set `require` form to
	// `precondition` only, so a `kind: validation` constraint — the only kind
	// §2.3.2 rule 1 lets a binding name — is always CEL. That is not an error:
	// the relation still names a real server-enforced rule, and the shell still
	// renders its kind and effect. What cannot happen is a dynamic guard, so the
	// degradation is announced by the same info-grade code the action-
	// precondition path uses for the identical condition (EXPR-PROJ-002) instead
	// of being rejected. Rejecting would make the rule-bound class unusable
	// against the only constraint kind it is allowed to bind.
	ServerOnly bool
	// RequiredTarget records that the BIR marks the target required. It is a
	// validation fact (advisory restriction 2 reads it); kept on the relation
	// so no later pass re-derives it from the document.
	RequiredTarget bool
}

// ExpandInteractions validates every view's `interact` declarations and returns
// the accepted relations, in declaration order.
//
// Errors are diagnostics, not a returned error: one bad declaration must not
// hide the rest, and the caller joins them onto the pipeline's.
//
// A relation that binds a constraint with no closed-set form is accepted and
// reported at info severity (EXPR-PROJ-002), the same treatment the
// action-precondition path gives the identical condition: the declaration is
// legal, it simply cannot project to the client, and the degradation is
// announced rather than left silent.
//
// Every ACCEPTED advisory also emits one info notice (PRES-070), because
// §2.3.3 restriction 4 requires that the channel not take effect silently. It
// is the mirror image of EXPR-PROJ-002 — there the rule is server-only and
// cannot reach the client, here the rule is client-only and the server
// enforces nothing — so the two never appear on the same relation.
//
// doc is the BIR document, needed because the rule-bound class's whole claim is
// that its rule lives in BIR, and advisory restriction 2 is a statement about a
// BIR field's `required`. A nil doc (the no-BIR unit-test shape) skips both
// rather than reporting a resolution failure for constraints never in scope.
func ExpandInteractions(spec *Spec, doc *bir.Document) ([]Relation, []diagnostic.Diagnostic) {
	if spec == nil {
		return nil, nil
	}
	var diags []diagnostic.Diagnostic
	var out []Relation
	for _, view := range spec.Views {
		if len(view.Interact) == 0 {
			continue
		}
		entity := birEntity(doc, view.Entity)
		slots := viewSlots(view)
		for i, entry := range view.Interact {
			loc := fmt.Sprintf("presentation.yaml.views[%s].interact[%d]", view.ID, i)
			rel, ok := validateRelation(view, entity, slots, entry, loc, func(code, message, where string) {
				diags = append(diags, diagnostic.Diagnostic{
					Code:     code,
					Severity: diagnostic.SeverityError,
					Message:  message,
					Location: where,
					Source:   presentationViewSource(view.ID),
				})
			})
			if !ok {
				continue
			}
			if rel.ServerOnly {
				diags = append(diags, diagnostic.Diagnostic{
					Code:     "EXPR-PROJ-002",
					Severity: diagnostic.SeverityInfo,
					Message: fmt.Sprintf(
						"interaction %q binds constraint %q, which is a CEL rule: it executes server-side only and cannot project to the client, so the shell renders its kind and effect with no dynamic guard. The closed-set predicate form (`require: field/op/values`) is the projectable one.",
						rel.Kind, rel.Binding),
					Location: loc + ".binding",
					Source:   presentationViewSource(view.ID),
				})
			}
			if rel.Advisory {
				// §2.3.3 restriction 4: an advisory is accepted, but it must not
				// take effect silently. One notice per advisory relation (not per
				// view), so two advisories on one form are announced twice.
				diags = append(diags, diagnostic.Diagnostic{
					Code:     "PRES-070",
					Severity: diagnostic.SeverityInfo,
					Message: fmt.Sprintf(
						"interaction %q is advisory: it takes effect on the client only. The server enforces no corresponding rule, so a caller that bypasses this page is not refused (§2.3.3).",
						rel.Kind),
					Location: loc,
					Source:   presentationViewSource(view.ID),
				})
			}
			out = append(out, rel)
		}
	}
	return out, diags
}

// validateRelation checks one declaration against its class's rules and returns
// the resolved relation. ok is false when any rule rejected it — the relation is
// then dropped whole, never carried with a half-checked field.
func validateRelation(view View, entity *bir.Entity, slots map[string]bool, entry prespec.InteractionEntry, loc string, add func(code, message, where string)) (Relation, bool) {
	rel := Relation{
		ViewID: view.ID, Kind: entry.Kind,
		Source: entry.Source, Target: entry.Target,
		Binding: entry.Binding, Effect: entry.Effect,
		When: entry.When, Advisory: entry.Advisory,
	}
	class, known := ClassifyKind(entry.Kind)
	if !known {
		add("PRES-001", fmt.Sprintf("interaction kind %q is outside the closed set (%s)",
			entry.Kind, strings.Join(AllInteractKinds(), " | ")), loc+".kind")
		return rel, false
	}
	rel.Class = class

	if class == ClassBusinessLayer {
		// PRES-023 (code-mapping.md §4.12, sc-mini PRES-023 → PRES-023): a
		// business-layer construct cannot be applied to a presentation view. The
		// message must name where the semantics actually live — a refusal that
		// only says "not allowed here" leaves the author with nowhere to put the
		// rule they were expressing.
		add("PRES-023", fmt.Sprintf(
			"interaction kind %q belongs to the business layer and MUST NOT be declared on a view; use %s",
			entry.Kind, businessLayerCorrection[entry.Kind]), loc+".kind")
		return rel, false
	}
	// The advisory channel (§2.3.3) is orthogonal to the three classes, not a
	// fourth one: it reuses a rule-bound Kind — `conditional-required` and
	// `read-only` are the shapes an author reaches for — but states the rule in
	// the PS with a `when` and binds nothing, precisely because there is no BIR
	// constraint for it. That is the whole reason it exists: a rule with no
	// server-side enforcement has nothing to bind to.
	//
	// So an advisory relation is routed by its `advisory` flag, not by its
	// Kind's class, and the class it records is what it was: a rule-bound KIND
	// carrying an advisory condition. Routing it by Kind would reject every
	// advisory declaration for carrying the `when` the channel requires.
	if entry.Advisory {
		return validateAdvisoryRelation(view, entity, slots, entry, rel, loc, add)
	}
	if class == ClassRuleBound {
		return validateRuleBound(view, entity, slots, entry, rel, loc, add)
	}
	return validatePurePresentation(view, entity, slots, entry, rel, loc, add)
}

// validateRuleBound applies §2.3.2's `binding` disciplines, in declaration
// order so the message names the first thing wrong. It is reached only for a
// NON-advisory relation: an advisory reuses a rule-bound Kind but states its
// own condition, and is routed to validateAdvisoryRelation instead.
func validateRuleBound(view View, entity *bir.Entity, slots map[string]bool, entry prespec.InteractionEntry, rel Relation, loc string, add func(code, message, where string)) (Relation, bool) {
	// §2.3.2 rule 2: the PS does not restate the condition. A `when` here would
	// be a second place for the rule to be wrong.
	if entry.When != nil {
		add("PRES-001", fmt.Sprintf(
			"rule-bound interaction %q MUST NOT declare a condition: the rule's truth is the BIR constraint named by `binding` (§2.3.2 rule 2). To state a condition here instead, mark the relation `advisory: true` — that is the channel for a rule the server does not enforce.",
			entry.Kind), loc+".when")
		return rel, false
	}
	if entry.Effect == "" {
		add("PRES-001", fmt.Sprintf("rule-bound interaction %q requires an `effect` (%s)",
			entry.Kind, strings.Join(sortedKeys(ruleBoundEffects), " | ")), loc+".effect")
		return rel, false
	}
	if !ruleBoundEffects[entry.Effect] {
		add("PRES-001", fmt.Sprintf("interaction effect %q is outside the closed set (%s)",
			entry.Effect, strings.Join(sortedKeys(ruleBoundEffects), " | ")), loc+".effect")
		return rel, false
	}
	// Rule 1: `binding` must resolve to a constraint on the HOST entity.
	if entry.Binding == "" {
		add("PRES-001", fmt.Sprintf(
			"rule-bound interaction %q requires `binding: <BIR constraint>`; a rule-bound relation states no condition of its own", entry.Kind), loc+".binding")
		return rel, false
	}
	if entry.Target == "" {
		add("PRES-001", "interaction requires a `target` slot", loc+".target")
		return rel, false
	}
	if !slots[entry.Target] {
		add("PRES-002", fmt.Sprintf(
			"interaction targets field %q, which view %q does not declare; a relation may only reference slots its own view declares (§2.3 discipline 2)",
			entry.Target, view.ID), loc+".target")
		return rel, false
	}
	if entry.Source != "" && !slots[entry.Source] {
		add("PRES-002", fmt.Sprintf("interaction source field %q, which view %q does not declare", entry.Source, view.ID), loc+".source")
		return rel, false
	}
	if view.Kind != "form" {
		add("PRES-015", fmt.Sprintf(
			"rule-bound interaction %q MUST be declared on a form view; view %q is kind %q",
			entry.Kind, view.ID, view.Kind), loc)
		return rel, false
	}

	// Binding resolution needs the BIR. A nil entity means the view names no
	// declared entity, which compile's R18 gate already reports as PRES-002;
	// repeating it here as an unresolvable binding would be one condition told
	// twice under two codes.
	if entity == nil {
		return rel, true
	}
	con, found := birConstraint(entity, entry.Binding)
	if !found {
		add("PRES-013", fmt.Sprintf("interaction binding %q is not a constraint declared on entity %q",
			entry.Binding, entity.Name), loc+".binding")
		return rel, false
	}
	// An invariant has no per-row projection: there is no single control whose
	// state could show it.
	if con.Kind != "validation" {
		add("PRES-024", fmt.Sprintf(
			"interaction binding %q is a %s constraint; only a `validation` constraint has a per-control projection",
			entry.Binding, con.Kind), loc+".binding")
		return rel, false
	}
	// PRES-048: a field-vs-field ordering has no control-state presentation.
	if ordersTwoFields(con) {
		add("PRES-048", fmt.Sprintf(
			"interaction binding %q orders one field against another (%s); a shell sets a control's state, not a relation between two values, so the rule stays server-enforced and unbound",
			entry.Binding, con.Expression), loc+".binding")
		return rel, false
	}
	// The frontend spelling comes from the constraint's own closed-set predicate
	// when it has one, so shell and guard state the rule once. A CEL constraint
	// has no closed-set form: nothing about its condition can be evaluated in a
	// browser, so the relation is server-only and the degradation is announced
	// (EXPR-PROJ-002) rather than refused. See Relation.ServerOnly for why this
	// is the common case in the parent project rather than an edge.
	if con.Require == nil {
		rel.ServerOnly = true
	} else {
		rel.Predicate = &prespec.ClosedPredicate{
			Field:  con.Require.Field,
			Op:     con.Require.Op,
			Values: append([]string(nil), con.Require.Values...),
		}
	}
	rel.RequiredTarget = birFieldRequired(entity, entry.Target)
	return rel, true
}

// validatePurePresentation applies the pure-presentation class's rules: no
// binding, no free effect, a closed-set `when` over the view's own slots, a
// list host, and row-valued slots that are plain columns.
func validatePurePresentation(view View, entity *bir.Entity, slots map[string]bool, entry prespec.InteractionEntry, rel Relation, loc string, add func(code, message, where string)) (Relation, bool) {
	if entry.Binding != "" {
		add("PRES-001", fmt.Sprintf(
			"interaction kind %q belongs to the %s class and MUST NOT carry `binding`; a binding names a server-enforced BIR constraint, which is the rule-bound class's job",
			entry.Kind, rel.Class), loc+".binding")
		return rel, false
	}
	// §2.3.1: the effect is fixed by the Kind, so a declared one is a second
	// source of a fact the Kind already determines.
	if entry.Effect != "" {
		add("PRES-001", fmt.Sprintf(
			"interaction kind %q belongs to the pure-presentation class, whose effect is fixed by the kind; remove `effect` — a value here would be a second source for a fact the kind already determines",
			entry.Kind), loc+".effect")
		return rel, false
	}
	if entry.When == nil {
		add("PAT-VAL-020", fmt.Sprintf(
			"pure-presentation interaction %q requires a `when` closed-set predicate", entry.Kind), loc+".when")
		return rel, false
	}
	rel, ok := checkSlotsAndCondition(view, entity, slots, entry, rel, loc, add, whenCodes{shape: "PAT-VAL-020", field: "PRES-002"})
	if !ok {
		return rel, false
	}
	// The host rule (spec/11 §2.3 item 7). The class's four fixed effects read
	// the list's rows and filter bar: a filter link merges into the list read,
	// a badge counts loaded rows, and the selection effects read the row set.
	// A form owns none of those, so the declaration is refused rather than
	// accepted as a shell with nothing to drive.
	if view.Kind != "list" {
		add("PRES-015", fmt.Sprintf(
			"pure-presentation interaction %q MUST be declared on a list view: its effect reads the list's rows and filter bar, which a %q view does not own (view %q)",
			entry.Kind, view.Kind, view.ID), loc)
		return rel, false
	}
	// The plain-column rule (spec/11 §2.3 item 8). Each of these slots is read
	// as one row value (or one filter-bar value that mirrors a column). A
	// composed column has no value of its own, and its parts are row keys the
	// composed cell consumes — rendering either as the relation's subject would
	// read `undefined`, which is the silent shell this rule refuses.
	plain := plainListColumns(view)
	for _, slot := range []struct{ name, field string }{
		{"source", entry.Source},
		{"target", entry.Target},
		{"when.field", entry.When.Field},
	} {
		if slot.field == "" {
			continue
		}
		if !plain[slot.field] {
			add("PRES-002", fmt.Sprintf(
				"interaction %s %q is not a plain list column: a pure-presentation effect reads one row value, and a composed column (or one of its parts) has no single value to read; declare the field as its own column",
				entry.Kind, slot.field), loc+"."+slot.name)
			return rel, false
		}
	}
	rel.RequiredTarget = entity != nil && birFieldRequired(entity, entry.Target)
	return rel, true
}

// plainListColumns is the set of the view's columns that carry a single value:
// a plain column. A composed column (`kind: compose`) has no value of its own —
// its Parts are the row keys its cell function reads — so neither it nor its
// Parts belongs here.
func plainListColumns(view View) map[string]bool {
	out := map[string]bool{}
	for _, c := range view.Columns {
		if c.Kind == "" && len(c.Parts) == 0 {
			out[c.Name] = true
		}
	}
	return out
}

// validateAdvisoryRelation applies §2.3.3's four restrictions. Restrictions 1
// and 2 reject with PRES-071 / PRES-072; restriction 3 (the closed-set `when`
// over the view's own fields) is checked by checkSlotsAndCondition with PRES-073
// for both of its halves; restriction 4 (the info diagnostic, PRES-070) is a
// notice about an ACCEPTED relation and is emitted by ExpandInteractions, which
// is the only place that knows the accepted set.
//
// The four codes were assigned by D-44. They are deliberately NOT the codes the
// pure-presentation class uses (PAT-VAL-020 / PRES-002) and NOT the malformed-
// spec family (PRES-001), because each restriction is a distinct refusal an
// author fixes a different way.
func validateAdvisoryRelation(view View, entity *bir.Entity, slots map[string]bool, entry prespec.InteractionEntry, rel Relation, loc string, add func(code, message, where string)) (Relation, bool) {
	// An advisory binds nothing by construction — there is no server-side rule
	// to bind. A binding here would mean the author thinks the server enforces
	// it, which is the exact belief this channel exists to correct.
	if entry.Binding != "" {
		add("PRES-001", fmt.Sprintf(
			"interaction %q is advisory and MUST NOT carry `binding`: an advisory is by definition a rule the server does NOT enforce, so there is no BIR constraint to name",
			entry.Kind), loc+".binding")
		return rel, false
	}
	// Restriction 1: tighten only.
	if entry.Effect == "" {
		add("PRES-001", fmt.Sprintf("an advisory relation requires an `effect` (%s)",
			strings.Join(sortedKeys(advisoryEffects), " | ")), loc+".effect")
		return rel, false
	}
	if !advisoryEffects[entry.Effect] {
		// PRES-071 (D-44): an advisory may only tighten. An effect outside the
		// tighten-only set would loosen or release a BIR constraint through the
		// channel whose whole purpose is to tighten it.
		add("PRES-071", fmt.Sprintf(
			"advisory effect %q is outside the tighten-only set (%s); an advisory may only tighten, never loosen or release a BIR constraint (§2.3.3 restriction 1)",
			entry.Effect, strings.Join(sortedKeys(advisoryEffects), " | ")), loc+".effect")
		return rel, false
	}
	if entry.When == nil {
		// PRES-073 (D-44) covers restriction 3 in full for the advisory channel:
		// absent, not a closed-set predicate, or reading a field outside the view.
		add("PRES-073", "an advisory relation requires a `when` closed-set predicate (§2.3.3 restriction 3)", loc+".when")
		return rel, false
	}
	rel, ok := checkSlotsAndCondition(view, entity, slots, entry, rel, loc, add, whenCodes{shape: "PRES-073", field: "PRES-073"})
	if !ok {
		return rel, false
	}
	// Restriction 2: an advisory may not make a BIR-required field unfillable.
	// `hide` is already outside the tighten-only set, so the reachable form is a
	// required field the advisory renders read-only or disabled: the user could
	// not satisfy the BIR requirement through this page at all.
	if entity != nil && (entry.Effect == "readonly" || entry.Effect == "disable") && birFieldRequired(entity, entry.Target) {
		add("PRES-072", fmt.Sprintf(
			"advisory effect %q would make field %q unfillable, but the BIR marks it required; an advisory must not remove a required field from the interface (§2.3.3 restriction 2)",
			entry.Effect, entry.Target), loc+".effect")
		return rel, false
	}
	rel.RequiredTarget = entity != nil && birFieldRequired(entity, entry.Target)
	return rel, true
}

// whenCodes names the diagnostics a class reports when its `when` is malformed.
// The two condition-carrying classes do not share one code: the
// pure-presentation class keeps the pair the repository already had —
// PAT-VAL-020 for the predicate's shape, PRES-002 for a field outside the view —
// while the advisory channel reports the whole of §2.3.3 restriction 3 under
// PRES-073, because "the `when` must be a closed-set predicate over the view's
// own fields" is one rule an author fixes in one place.
type whenCodes struct {
	// shape is raised for an operator outside the closed set, a value-carrying
	// operator with no value, or (for the advisory channel) an absent `when`.
	shape string
	// field is raised for a `when` reading a field the view does not declare.
	field string
}

// checkSlotsAndCondition applies the two rules both condition-carrying classes
// share: the `when` must be a closed-set predicate over the view's own fields
// (§2.3.3 restriction 3 / §2.3 discipline 2), and the source and target must be
// slots this view declares.
//
// The predicate shape is checked before the slot checks so a `when` naming an
// undeclared field is reported as what it is.
func checkSlotsAndCondition(view View, entity *bir.Entity, slots map[string]bool, entry prespec.InteractionEntry, rel Relation, loc string, add func(code, message, where string), codes whenCodes) (Relation, bool) {
	if entry.When != nil {
		if !closedPredicateOps[entry.When.Op] {
			add(codes.shape, fmt.Sprintf("interaction predicate op %q is outside the closed set (%s)",
				entry.When.Op, strings.Join(sortedKeys(closedPredicateOps), " | ")), loc+".when.op")
			return rel, false
		}
		if closedPredicateNeedsValues[entry.When.Op] && len(entry.When.Values) == 0 {
			add(codes.shape, fmt.Sprintf("interaction predicate op %q declares no values", entry.When.Op), loc+".when.values")
			return rel, false
		}
		if !slots[entry.When.Field] {
			add(codes.field, fmt.Sprintf(
				"interaction predicate reads field %q, which view %q does not declare; a `when` may only reference the view's own fields (§2.3.3 restriction 3)",
				entry.When.Field, view.ID), loc+".when.field")
			return rel, false
		}
	}
	if entry.Target == "" {
		add("PRES-001", "interaction requires a `target` slot", loc+".target")
		return rel, false
	}
	// `submit` is the reserved submit-control target: not a field, so it skips
	// the slot check and is gated on the advisory + confirm combination alone.
	if entry.Target == submitTarget {
		if !entry.Advisory || entry.Effect != effectForConfirm {
			add("PRES-001", fmt.Sprintf(
				"target %q names the form's submit control and is legal only on an advisory relation carrying `effect: %s`", submitTarget, effectForConfirm), loc+".target")
			return rel, false
		}
	} else if !slots[entry.Target] {
		add("PRES-002", fmt.Sprintf("interaction targets field %q, which view %q does not declare", entry.Target, view.ID), loc+".target")
		return rel, false
	}
	if entry.Source != "" && !slots[entry.Source] {
		add("PRES-002", fmt.Sprintf("interaction source field %q, which view %q does not declare", entry.Source, view.ID), loc+".source")
		return rel, false
	}
	return rel, true
}

// viewSlots is the set of field names the view itself declares: a form's
// fields, groups and blocks; a list's columns and a compose column's parts. It
// is the universe a relation's source / target / `when` must live in.
func viewSlots(view View) map[string]bool {
	slots := map[string]bool{}
	for _, f := range view.Fields {
		slots[f] = true
	}
	for _, g := range view.Groups {
		for _, f := range g.Fields {
			slots[f] = true
		}
	}
	for _, b := range view.Blocks {
		for _, f := range b.Fields {
			slots[f] = true
		}
	}
	for _, c := range view.Columns {
		slots[c.Name] = true
		for _, p := range c.Parts {
			slots[p] = true
		}
	}
	return slots
}

// ordersTwoFields reports whether a constraint orders one field against
// another. The parent project expresses an ordering as a CEL comparison between
// two of the entity's fields — there is no must_be_before/after primitive,
// RFC-0022 §5.3 / F32 puts the ordering itself in CEL — so the test is whether
// the expression compares two field references directly.
//
// It is deliberately NOT "the expression mentions two or more fields". That
// weaker test misfires on the ordinary conditional rule every codebase writes:
// `enterprise_type != 'enterprise' || credit_code != ”` names two fields and
// orders nothing. Only an ordering puts a relational operator (< <= > >=)
// between two bare field references, so only that shape is unprojectable.
func ordersTwoFields(con bir.Constraint) bool {
	if con.Expression == "" || con.Require != nil {
		return false
	}
	// celComparisons matches only bare identifiers on both sides, so every
	// comparison it returns already IS the ordering shape.
	return len(celComparisons(con.Expression)) > 0
}

// celComparison is one relational comparison found in a CEL expression, with
// each side already stripped of its surrounding whitespace.
type celComparison struct{ left, right string }

// celComparisons returns the relational comparisons of a CEL expression whose
// two sides are both bare field references — the shape an ordering takes.
//
// It strips string literals before matching rather than tracking operand state
// through the scan. Two things that approach gets wrong without the strip: a
// quoted `'a <= b'` would read as an ordering that orders nothing, and tracking
// "the right operand has not been read yet" through a hand-rolled scanner is
// where the bugs live — a missing flush at end of input loses every comparison
// in the expression, which is the failure this rewrite exists to remove.
//
// An expression that does not parse was already rejected by
// internal/bir/validate.go long before here, so a lexical reading of the valid
// subset is sound for the one question being asked.
func celComparisons(expr string) []celComparison {
	var out []celComparison
	for _, m := range celOrdering.FindAllStringSubmatch(stripCELStrings(expr), -1) {
		out = append(out, celComparison{left: m[1], right: m[3]})
	}
	return out
}

// celOrdering matches one relational comparison between two bare identifiers.
// The identifier pattern is anchored by word boundaries so `amount2 <= total`
// does not match with `2` left dangling, and the operator alternation is
// longest-first so `>=` is not read as `>` followed by `=`.
var celOrdering = regexp.MustCompile(`\b([A-Za-z_][A-Za-z0-9_]*)\s*(<=|>=|==|!=|<|>)\s*([A-Za-z_][A-Za-z0-9_]*)\b`)

// stripCELStrings blanks the contents of every single- or double-quoted literal,
// preserving length so positions stay meaningful. The quotes themselves survive,
// so an expression that was `a != 'x <= y'` becomes `a != '         '` — the
// comparison is gone and the identifiers around it are untouched.
func stripCELStrings(expr string) string {
	out := []byte(expr)
	for i := 0; i < len(out); i++ {
		if out[i] != '\'' && out[i] != '"' {
			continue
		}
		quote := out[i]
		for j := i + 1; j < len(out); j++ {
			if out[j] == '\\' {
				j++
				continue
			}
			if out[j] == quote {
				break
			}
			out[j] = ' '
		}
	}
	return string(out)
}

func birEntity(doc *bir.Document, name string) *bir.Entity {
	if doc == nil {
		return nil
	}
	for i := range doc.Entities {
		if doc.Entities[i].Name == name {
			return &doc.Entities[i]
		}
	}
	return nil
}

func birConstraint(entity *bir.Entity, name string) (bir.Constraint, bool) {
	for _, c := range entity.Constraints {
		if c.Name == name {
			return c, true
		}
	}
	return bir.Constraint{}, false
}

func birFieldRequired(entity *bir.Entity, name string) bool {
	for _, f := range entity.Fields {
		if f.Name == name {
			return f.Required
		}
	}
	return false
}

// AllInteractKinds returns every Kind in the closed enumeration, sorted.
// Diagnostics quote it, so the closed set has exactly one spelling.
func AllInteractKinds() []string {
	all := make([]string, 0, len(ruleBoundKinds)+len(purePresentationKinds)+len(businessLayerKinds))
	for k := range ruleBoundKinds {
		all = append(all, k)
	}
	for k := range purePresentationKinds {
		all = append(all, k)
	}
	for k := range businessLayerKinds {
		all = append(all, k)
	}
	sort.Strings(all)
	return all
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
