package pass

import (
	"fmt"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/trace"
)

// Action-reference validation (RFC-0020 §4.2/§10, S5b-B). Two checks need
// the pattern-derived action vocabulary, which only exists after Expand:
//
//   - CAP-006: an actions-block entry claims effects for an action that is
//     neither a declared command nor a derived transition. Side effects
//     ride commands and transitions (a transition's effects commit in the
//     same local transaction as the state change, RFC-0020 §13 case 1);
//     claiming one on a structural verb or the export projection is the
//     sc-mini ACT-006 shape re-judged on the effects face.
//   - CAP-007: an enrichment entry (no kind) whose name hits no derived
//     contract on the named entity — an orphan with no backing.
//
// The same vocabulary judges the constraint on: references (PAT-VAL-015,
// RFC-0020 §6/§7): every on-name must be an action the host actually has —
// derived (crud verbs from the expanded endpoint, lifecycle transition
// names, export) or declared (a command in the actions block).
//
// The checks are cross-entity but purely declarative, so they run at the
// end of ExpandPass — after every entity expanded, before lowering.

// derivedActionKinds maps an entity's action names to the contract kind the
// derivation would give them (RFC-0020 §4.1). The crud verb names are their
// own kinds; transitions collapse to "transition"; the export projection
// contributes the single name "export". Declared commands are NOT in this
// vocabulary: it is the derived face, and a command is a new contract, not
// a derived one — the ACT-001 collision check must not be masked by the
// declaration it is judging.
func derivedActionKinds(doc *bir.Document, cap *capir.Document) map[string]map[string]string {
	vocab := map[string]map[string]string{}
	ensure := func(entity string) map[string]string {
		if vocab[entity] == nil {
			vocab[entity] = map[string]string{}
		}
		return vocab[entity]
	}
	for i := range cap.Entities {
		ec := &cap.Entities[i]
		actions := ensure(ec.Entity)
		for _, ep := range ec.Endpoints {
			for _, a := range ep.Actions {
				actions[a] = a // list/get/create/update/delete: name == kind
			}
		}
		if lc := ec.Lifecycle; lc != nil {
			for _, tr := range lc.Transitions {
				actions[tr.Action] = "transition"
			}
		}
		if ec.ImportExport != nil && ec.ImportExport.Export != nil {
			actions["export"] = "export"
		}
	}
	return vocab
}

// checkActionReferences validates the actions block and the constraint on:
// qualifiers against the derived vocabulary. Diagnostics are collected (not
// aborted on first) so one malformed document reports every divergence.
func checkActionReferences(doc *bir.Document, cap *capir.Document) []diagnostic.Diagnostic {
	var diags []diagnostic.Diagnostic
	add := func(code string, location, entity, message string) {
		source := trace.DocumentElement("business.ir.yaml")
		if entity != "" {
			source = trace.EntityElement(entity)
		}
		diags = append(diags, diagnostic.Diagnostic{
			Code: code, Severity: diagnostic.SeverityError,
			Location: location, Message: message, Source: source,
		})
	}
	vocab := derivedActionKinds(doc, cap)
	// Declared commands extend the on: reference vocabulary (RFC-0020 §7:
	// "derived or declared (a command in the actions block)"), but never
	// the derived vocabulary the ACT-001 collision check judges against.
	declaredCommands := map[string]map[string]bool{}
	for _, decl := range doc.Actions {
		if decl.Kind == "command" {
			if declaredCommands[decl.Entity] == nil {
				declaredCommands[decl.Entity] = map[string]bool{}
			}
			declaredCommands[decl.Entity][decl.Name] = true
		}
	}

	for i := range doc.Actions {
		a := &doc.Actions[i]
		location := fmt.Sprintf("actions[%d]", i)
		if a.Kind == "command" {
			// A command is a NEW contract (its own action id). A name that
			// hits a derived contract is the Action Contract id collision
			// (ACT-001, RFC-0020 §10): two sources claim one
			// (subject, name). (Two commands on one pair are CAP-002 at
			// the BIR layer.)
			if _, ok := vocab[a.Entity][a.Name]; ok {
				add("ACT-001", location, a.Entity,
					fmt.Sprintf("command %q collides with a pattern-derived contract on entity %q: the (subject, name) pair already has a source (structural verb, transition, or export)", a.Name, a.Entity))
			}
			continue
		}
		kind, ok := vocab[a.Entity][a.Name]
		if !ok {
			add("CAP-007", location, a.Entity,
				fmt.Sprintf("action %q on entity %q is an orphan: no pattern-derived contract and no declared command backs it", a.Name, a.Entity))
			continue
		}
		if len(a.Effects) != 0 && kind != "transition" && kind != "command" {
			add("CAP-006", location+".effects", a.Entity,
				fmt.Sprintf("action %q derives to kind %q, which does not accept effects; side effects ride commands and transitions only", a.Name, kind))
		}
	}

	for i := range doc.Entities {
		e := &doc.Entities[i]
		for j := range e.Constraints {
			c := &e.Constraints[j]
			if len(c.On) == 0 {
				continue
			}
			for k, name := range c.On {
				_, derived := vocab[e.Name][name]
				_, declared := declaredCommands[e.Name][name]
				if !derived && !declared {
					add("PAT-VAL-015", fmt.Sprintf("entities[%d].constraints[%d].on[%d]", i, j, k), e.Name,
						fmt.Sprintf("constraint %q on references action %q, which entity %s does not have (derived or declared)", c.Name, name, e.Name))
				}
			}
		}
	}
	return diags
}
