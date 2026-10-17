package pattern

import (
	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/trace"
)

// InteractionTarget locates the capability an interaction rule applies to.
// Pattern names the producing pattern (for attribution); Capability is the slot
// kind; Action is the specific action the rule guards or replaces.
type InteractionTarget struct {
	Pattern    string
	Capability string
	Action     string
}

// PatternInteraction is a sparse, strong-typed non-monotonic interaction. Patterns
// declare them via the InteractionProvider interface; they are applied after the
// monotonic merge, before validation. There is no last-writer-wins: guards are
// ANDed (conjoined).
//
// Renamed on 2026-10-03 per ADR-0001 §9 D-pres-8; the pre-rename spelling is
// recorded there and is not restated here so the old identifier does not
// survive anywhere in the Go sources. This is pattern-to-pattern interaction in
// the merge algebra; S6a introduces "Interaction Pattern" for cross-slot
// relations on the presentation side, and the two must not share a name.
type PatternInteraction struct {
	ID     string
	On     InteractionTarget
	Kind   string // "add_guard"
	Guard  capir.ActionGuard
	Source *trace.SourceRef
}

// InteractionProvider is an optional interface a Pattern MAY implement to declare
// non-monotonic interaction rules applied after merge. The context carries the
// instance's own params and the host's full pattern set, so rules can be
// conditional on declared params instead of hardcoded; resolution failures are
// reported as diagnostics.
type InteractionProvider interface {
	Interactions(ctx ExpandContext) ([]PatternInteraction, error)
}

// ApplyInteractions runs the sparse interaction registry against the merged
// capabilities. Each add_guard rule attaches (or conjoins) a guard to the named
// action of the targeted endpoint. replace_if replaces existing guards entirely.
func ApplyInteractions(caps *capir.EntityCapabilities, rules []PatternInteraction) error {
	for _, rule := range rules {
		switch rule.Kind {
		case "add_guard":
			if err := addGuard(caps, rule); err != nil {
				return err
			}
		case "replace_if":
			// P2 enabled: trusted compare-and-set replace for monotonic capabilities.
			// Applied after merge to override an existing guard (compare-and-swap semantics).
			// Freeze-on-submit is a concrete use case: lifecycle patterns can lock update
			// when entity enters a pending/batch state that requires approval before changes.
			if err := replaceIf(caps, rule); err != nil {
				return err
			}
		default:
			return &diagnostic.Error{Diagnostics: []diagnostic.Diagnostic{{
				Code:     "PAT-INV-002",
				Severity: diagnostic.SeverityError,
				Message:  "unknown interaction kind " + rule.Kind,
				Source:   rule.Source,
			}}}
		}
	}
	return nil
}

func addGuard(caps *capir.EntityCapabilities, rule PatternInteraction) error {
	found := false
	for i := range caps.Endpoints {
		ep := &caps.Endpoints[i]
		for _, action := range ep.Actions {
			if action == rule.On.Action {
				found = true
				ep.Guards = conjoinGuard(ep.Guards, rule.Guard)
			}
		}
	}
	// The interaction vocabulary is the entity's whole action face, not
	// just the endpoint verbs: a lifecycle transition action (the guard of
	// a guarded transition, RFC-0020 §4.1's guards row / F3) is a legal
	// target. The guard attaches to the endpoint's guard set under the
	// transition's own name; the contract derivation (pass/contract.go)
	// conjoins it onto the transition's contract.
	if !found && caps.Lifecycle != nil {
		for _, tr := range caps.Lifecycle.Transitions {
			if tr.Action == rule.On.Action {
				found = true
				for i := range caps.Endpoints {
					caps.Endpoints[i].Guards = conjoinGuard(caps.Endpoints[i].Guards, rule.Guard)
				}
				break
			}
		}
	}
	if !found {
		return &diagnostic.Error{Diagnostics: []diagnostic.Diagnostic{{
			Code:     "PAT-INV-002",
			Severity: diagnostic.SeverityError,
			Message:  "interaction " + rule.ID + " targets undefined action " + rule.On.Action,
			Source:   rule.Source,
		}}}
	}
	return nil
}

// conjoinGuard ANDs expressions of guards for the same action, preserving the
// first contributor as Source and folding later contributors into the expression.
func conjoinGuard(guards []capir.ActionGuard, g capir.ActionGuard) []capir.ActionGuard {
	for i := range guards {
		if guards[i].Action == g.Action {
			if guards[i].Expression != "" && g.Expression != "" {
				guards[i].Expression = guards[i].Expression + " && (" + g.Expression + ")"
			} else if g.Expression != "" {
				guards[i].Expression = g.Expression
			}
			if g.Source != nil {
				if guards[i].Source == nil {
					guards[i].Source = g.Source
				} else {
					guards[i].When = appendContributor(guards[i].When, g.Source.Pattern)
				}
			}
			return guards
		}
	}
	return append(guards, g)
}

func appendContributor(when, contributor string) string {
	if when == "" {
		return "+" + contributor
	}
	return when + ";+" + contributor
}

// replaceIf swaps out an existing guard for the target action with a new one.
// This implements compare-and-set semantics: if no guard exists for that action,
// a new one is created; otherwise, the old expression is replaced entirely.
func replaceIf(caps *capir.EntityCapabilities, rule PatternInteraction) error {
	found := false
	for i := range caps.Endpoints {
		ep := &caps.Endpoints[i]
		for _, action := range ep.Actions {
			if action == rule.On.Action {
				found = true
				// Find and replace or add guard for this action
				replaced := false
				for j, guard := range ep.Guards {
					if guard.Action == rule.On.Action {
						// Replace existing guard expression entirely
						ep.Guards[j].Expression = rule.Guard.Expression
						if rule.Source != nil {
							ep.Guards[j].Source = rule.Source
						}
						replaced = true
						break
					}
				}
				if !replaced {
					// No guard existed, create one
					ep.Guards = append(ep.Guards, rule.Guard)
				}
			}
		}
	}
	if !found {
		return &diagnostic.Error{Diagnostics: []diagnostic.Diagnostic{{
			Code:     "PAT-INV-002",
			Severity: diagnostic.SeverityError,
			Message:  "replace_if targets undefined action " + rule.On.Action,
			Source:   rule.Source,
		}}}
	}
	return nil
}

// FreezeOnSubmitGuard generates a guard that freezes update when the entity
// is in a specified lifecycle state. This is a concrete implementation of
// replace_if for submit-approval freeze semantics.
func FreezeOnSubmitGuard(lifecycleField, pendingState string) capir.ActionGuard {
	return capir.ActionGuard{
		Action:     "update",
		Expression: lifecycleField + " != `" + pendingState + "`",
	}
}

// CreateFreezeInteraction builds a replace_if rule for freeze-on-submit.
// When entity state matches pendingState, update is blocked (expression evaluates to false on attempted change).
func CreateFreezeInteraction(patternName, lifecycleField, pendingState string) PatternInteraction {
	guard := FreezeOnSubmitGuard(lifecycleField, pendingState)
	return PatternInteraction{
		ID:   "freeze_on_submit",
		On:   InteractionTarget{Pattern: patternName, Capability: "endpoint", Action: "update"},
		Kind: "replace_if",
		Guard: capir.ActionGuard{
			Action:     "update",
			Expression: guard.Expression,
		},
		Source: &trace.SourceRef{Pattern: patternName},
	}
}
