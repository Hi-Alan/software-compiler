package v2

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// This file is the frontend renderer's module for the cross-slot relations
// (S6a, theory/INTERACTION.md §2.3). It spells a relation into the JavaScript
// a form page evaluates, using the SAME closed predicate set every other
// frontend condition uses (frontPredicateOps, RFC-0020 §6) — one operator set,
// one spelling per operator, so a reader who knows what `equals` compiles to on
// an action button knows what it compiles to here.
//
// The one thing this file must never do is emit an uncompiled operator. A
// relation whose op falls outside the closed set would otherwise compile to an
// expression that admits every value, which is the "error that does not error"
// this repo forbids: the shell would look like it gates something while gating
// nothing. Every op below either compiles or returns an error.

// relationPredicateOps is the closed set a relation's predicate is drawn from.
// It is deliberately the same ten operators as frontPredicateOps; the two are
// separate constants so a future change to one cannot silently widen the other,
// and TestRelationPredicateOpsMatchActionOps pins that they are equal today.
var relationPredicateOps = map[string]bool{
	"is_empty": true, "is_not_empty": true, "equals": true, "not_equals": true,
	"is_true": true, "is_false": true, "one_of": true, "ref_is_sentinel": true,
	"greater_than": true, "less_than": true,
}

// FormRelationView is one relation as the form template consumes it: the
// guard expression to evaluate plus the effect to apply when it holds.
type FormRelationView struct {
	Kind    string
	Class   string
	Source  string
	Target  string
	Effect  string
	Binding string
	// Guard is the JavaScript expression that is TRUE WHEN THE RELATION'S
	// CONDITION HOLDS — the positive form, because a relation decides what to DO
	// when its condition is met (reveal, require, confirm), not what to suppress.
	// That is the opposite polarity from an action's Disabled expression, which
	// gates an entry the other way round; reusing the disabled spelling here
	// would invert every relation on the page.
	Guard string
	// Advisory marks the frontend-only channel. The template uses it to label
	// the behaviour in the generated source, so a reader of the emitted file can
	// see that the rule is not server-enforced without cross-referencing the IR.
	Advisory bool
	// IsConfirm marks a relation whose effect is `confirm`: the one relation
	// that changes a handler rather than a control's state, and so the one the
	// template cannot fold into a control-state map.
	IsConfirm bool
	// Message is the text a `confirm` relation asks with. It is the relation's
	// own wording, not a generated string: an author who wrote the rule is the
	// one who knows what the user should be asked.
	Message string
	// Effects are the control-state flags this relation sets when its condition
	// holds. A relation may set more than one (a `conditional-reveal` with
	// `effect: reveal` on a field that is also required sets hidden=false and
	// required=true), so the flags are a list rather than a single enum.
	Effects []RelationEffect
}

// RelationEffect is one control-state flag a relation applies.
type RelationEffect struct {
	// Name is hidden | readonly | required | disabled — the flags a control
	// carries. It is emitted into the generated source verbatim, so it is a
	// closed set maintained here rather than passed through from the IR.
	Name string
}

// controlRelationEffects maps each effect onto the control-state flags it sets.
//
//	hide     → hidden    (the control leaves the form entirely)
//	reveal   → required  (showing a control is what makes its value part of the
//	                       submission; the flag name that matches "this control
//	                       now counts" is `required`)
//	disable  → disabled  (visible and inert — it teaches the rule, which `hide`
//	                       does not)
//	readonly → readonly  (visible, not editable)
//	require  → required
//
// `hide` and `reveal` are the two rule-bound effects that are not a tightening
// of a field's editability, and mapping them here rather than rejecting them is
// what sc-mini's interact.yaml already promises: `disable` "leaves the control
// visible and inert, which teaches the rule; `hide` removes it, which does not".
// The distinction the mapping preserves is hidden-vs-inert, and it is the
// reason `reveal` lands on `required` and not on `hidden`.
var controlRelationEffects = map[string][]string{
	"hide":     {"hidden"},
	"reveal":   {"required"},
	"disable":  {"readonly", "disabled"},
	"readonly": {"readonly", "disabled"},
	"require":  {"required"},
}

// buildFormRelations compiles a form page's relations. read is the accessor the
// page evaluates a field through (the form page's reactive `form`).
func buildFormRelations(page *tir.Page, read func(field string) string) ([]FormRelationView, error) {
	if len(page.Relations) == 0 {
		return nil, nil
	}
	out := make([]FormRelationView, 0, len(page.Relations))
	for _, rel := range page.Relations {
		view := FormRelationView{
			Kind:     rel.Kind,
			Class:    rel.Class,
			Source:   rel.Source,
			Target:   rel.Target,
			Effect:   rel.Effect,
			Binding:  rel.Binding,
			Advisory: rel.Advisory,
			// IsConfirm is set from the EFFECT, not from whether a guard exists:
			// a server-only rule-bound relation has no guard to evaluate but is
			// still a relation, and one that happened to carry `confirm` would
			// otherwise silently lose its handler.
			IsConfirm: rel.Effect == "confirm",
		}
		if rel.When != nil {
			guard, err := frontRelationGuard(page.Entity, rel, read(rel.When.Field))
			if err != nil {
				return nil, err
			}
			view.Guard = guard
		}
		if rel.Effect == "confirm" {
			view.Message = relationConfirmMessage(rel)
		}
		for _, name := range controlRelationEffects[rel.Effect] {
			view.Effects = append(view.Effects, RelationEffect{Name: name})
		}
		out = append(out, view)
	}
	return out, nil
}

// frontRelationGuard spells one relation's predicate as the expression that is
// true when the relation's condition HOLDS.
func frontRelationGuard(entity string, rel tir.PageRelation, read string) (string, error) {
	return frontPredicateExpr(entity, rel.Kind, rel.When, read)
}

// frontPredicateExpr compiles one closed-set predicate into the JavaScript
// expression that is true when it holds, reading the subject through read.
//
// It is the one compiler both classes use: a form relation reads `form.<field>`
// and a list's pure-presentation relation reads `row['<field>']` or
// `v['<field>']`, but the ten operators, their spellings and their refusals must
// not be able to diverge between the two surfaces — the same author who writes
// `equals` on a form writes it on a list.
func frontPredicateExpr(entity, kind string, p *tir.RelationPredicate, read string) (string, error) {
	if p == nil {
		return "", nil
	}
	if !relationPredicateOps[p.Op] {
		return "", fmt.Errorf("entity %s: relation %s carries the predicate op %q, which is outside the closed set the frontend compiles (an uncompiled op would admit every value, leaving a shell that looks like it gates something while gating nothing)",
			entity, kind, p.Op)
	}
	switch p.Op {
	case "is_empty":
		return "String(" + read + " ?? '') === ''", nil
	case "is_not_empty":
		return "String(" + read + " ?? '') !== ''", nil
	case "equals":
		v, err := frontRelationValue(entity, kind, p)
		if err != nil {
			return "", err
		}
		return "String(" + read + " ?? '') === '" + jsStr(v) + "'", nil
	case "not_equals":
		v, err := frontRelationValue(entity, kind, p)
		if err != nil {
			return "", err
		}
		return "String(" + read + " ?? '') !== '" + jsStr(v) + "'", nil
	case "is_true":
		return "!!" + read, nil
	case "is_false":
		return "!" + read, nil
	case "one_of":
		if len(p.Values) == 0 {
			return "", fmt.Errorf("entity %s: relation %s declares a one_of condition with no values", entity, kind)
		}
		quoted := make([]string, 0, len(p.Values))
		for _, v := range p.Values {
			quoted = append(quoted, "'"+jsStr(v)+"'")
		}
		return "[" + strings.Join(quoted, ", ") + "].includes(String(" + read + " ?? ''))", nil
	case "ref_is_sentinel":
		return "Number(" + read + " ?? 0) === 0", nil
	case "greater_than", "less_than":
		v, err := frontRelationValue(entity, kind, p)
		if err != nil {
			return "", err
		}
		bound, perr := strconv.ParseFloat(v, 64)
		if perr != nil {
			return "", fmt.Errorf("entity %s: relation %s declares a %s condition whose bound %q is not a number: %w", entity, kind, p.Op, v, perr)
		}
		sign := ">"
		if p.Op == "less_than" {
			sign = "<"
		}
		return "Number(" + read + " ?? 0) " + sign + " " + strconv.FormatFloat(bound, 'f', -1, 64), nil
	}
	// Unreachable: relationPredicateOps gates the switch.
	return "", fmt.Errorf("entity %s: relation %s carries the predicate op %q, which the frontend compiles to nothing", entity, kind, p.Op)
}

// frontRelationValue is the single declared value of a value-carrying
// predicate. A predicate naming no value has nothing to compare against, and the
// alternative is an expression comparing against undefined.
func frontRelationValue(entity, kind string, p *tir.RelationPredicate) (string, error) {
	if len(p.Values) == 0 {
		return "", fmt.Errorf("entity %s: relation %s declares a %s condition with no value", entity, kind, p.Op)
	}
	return p.Values[0], nil
}

// relationConfirmMessage is the text a `confirm` relation asks with. It names
// the rule rather than saying "confirm?": a dialog that does not say what it is
// asking about is one the user learns to dismiss.
func relationConfirmMessage(rel tir.PageRelation) string {
	if rel.Binding != "" {
		return "Confirm (" + rel.Binding + ")?"
	}
	return "Please confirm"
}
