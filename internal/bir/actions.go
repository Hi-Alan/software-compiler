package bir

import (
	"fmt"
	"regexp"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

// Actions-block validation (RFC-0020 §4.2/§10, S5b-B). The codes are the
// code-mapping.md §4.7 landing segment: sc-mini ACT-001..007 → CAP-001..007
// (active here), ACT-008/009/010 → CAP-008/009/010 (reserved — constructed
// away by this declaration surface, notes in codes.go).
//
// This layer judges only what the declaration itself can contradict: the
// name form, the kind closed set, the entity reference, per-host
// duplicates, the command-effects presence, and the effect mode shape.
// The two codes that need the pattern-derived vocabulary — CAP-006
// (effects claimed on a non-command/non-transition action) and CAP-007
// (orphan entry) — run in the pass layer (internal/pass/actions.go), where
// the expanded capabilities exist.
//
// Negative-first discipline: each active code's negative lives in
// internal/bir/actions_test.go here and in conformance/extensions/actions.x6
// (S5b-B batch 6); the case must fail the compile with exactly that code.

// actionNamePattern is the shared identifier form (RFC-0020 §4.1: the bare
// symbol, ^[a-z][a-z0-9_]*$, mirrored from the capability registry).
var actionNamePattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// declaredActionKinds is the kind closed set for the actions block
// (RFC-0020 §4.2): this round the only declarable kind is "command".
// The structural verbs (list/get/create/update/delete/transition/export)
// are pattern-derived surfaces; declaring one is CAP-003.
var declaredActionKinds = map[string]bool{"command": true}

// effectModes is the effect mode closed set (RFC-0020 §4.2): sync only this
// round — async rides the postponed event half (RFC §15). An illegal mode is
// a CAP-019 shape violation (the code's shape domain was extended from the
// export/service params to the action effects per RFC-0020 §4.2).
var effectModes = map[string]bool{"sync": true}

// actionBindingSources is the binding provenance closed set (RFC-0020
// §4.1): {path, body, subject, selection}. An illegal source is a CAP-019
// shape violation (same shape-domain family as the effect mode).
var actionBindingSources = map[string]bool{
	"path": true, "body": true, "subject": true, "selection": true,
}

// validateActions checks the application-level actions block. It runs
// inside ValidateDiagnostics beside validateCapabilities, sharing its
// location/source conventions.
func validateActions(doc *Document, add func(code string, severity diagnostic.Severity, location, message string)) {
	entities := map[string]bool{}
	for _, e := range doc.Entities {
		entities[e.Name] = true
	}
	for i := range doc.Actions {
		a := &doc.Actions[i]
		ap := fmt.Sprintf("actions[%d]", i)
		if !actionNamePattern.MatchString(a.Name) {
			add("CAP-001", diagnostic.SeverityError, ap+".name",
				fmt.Sprintf("action name %q does not match ^[a-z][a-z0-9_]*$", a.Name))
		}
		if a.Entity == "" {
			add("CAP-004", diagnostic.SeverityError, ap+".entity",
				"action entry is missing its entity")
		} else if !entities[a.Entity] {
			add("CAP-004", diagnostic.SeverityError, ap+".entity",
				fmt.Sprintf("action %q references entity %q, which is not declared", a.Name, a.Entity))
		}
		if a.Kind != "" && !declaredActionKinds[a.Kind] {
			add("CAP-003", diagnostic.SeverityError, ap+".kind",
				fmt.Sprintf("action kind %q is not declarable (this round accepts only command; the structural verbs are pattern-derived)", a.Kind))
		}
		for j := range a.Effects {
			e := &a.Effects[j]
			if e.Service == "" {
				add("CAP-005", diagnostic.SeverityError, fmt.Sprintf("%s.effects[%d].service", ap, j),
					fmt.Sprintf("action %q declares an effect with no service reference", a.Name))
			}
			if e.Mode != "" && !effectModes[e.Mode] {
				add("CAP-019", diagnostic.SeverityError, fmt.Sprintf("%s.effects[%d].mode", ap, j),
					fmt.Sprintf("action effect mode %q is outside the closed set (sync)", e.Mode))
			}
		}
		// CAP-005's primary face: a command declaration with no effects at
		// all has no service backing and no runtime semantics.
		if a.Kind == "command" && len(a.Effects) == 0 {
			add("CAP-005", diagnostic.SeverityError, ap+".effects",
				fmt.Sprintf("command action %q declares no effects; a command requires at least one service effect", a.Name))
		}
		for j := range a.Bindings {
			b := &a.Bindings[j]
			if b.Param == "" {
				add("KERN-007", diagnostic.SeverityError, fmt.Sprintf("%s.bindings[%d].param", ap, j),
					fmt.Sprintf("action %q declares a binding with no param name", a.Name))
			}
			if !actionBindingSources[b.From] {
				add("CAP-019", diagnostic.SeverityError, fmt.Sprintf("%s.bindings[%d].from", ap, j),
					fmt.Sprintf("action binding source %q is outside the closed set {path, body, subject, selection}", b.From))
			}
			// CAP-023: cardinality, not shape. A `selection` binding carries
			// a row set; a declared service input carries one value. There is
			// no declared shape that means "a set of them", so the only two
			// available answers are "reject the declaration" and "narrow the
			// set at run time and drop every row but one" — and the second
			// turns a modelling mistake into a silent data error, which is
			// exactly the failure this project exists to prevent.
			//
			// The binding stays legal when it feeds no service input: the
			// binding_complete ring needs the selection (a batch command with
			// nothing selected is incomplete), and the gate is a consumer
			// distinct from the call.
			if b.From == "selection" && b.Param != "" {
				for k := range a.Effects {
					if a.Effects[k].Service == "" {
						continue
					}
					if !serviceInputNames(doc, a.Effects[k].Service)[b.Param] {
						continue
					}
					add("CAP-023", diagnostic.SeverityError, fmt.Sprintf("%s.bindings[%d].from", ap, j),
						fmt.Sprintf("action binding %q is sourced from `selection`, so it carries a row set, but service %q declares %q as a single-value input; a selection cannot be delivered to a service input — bind the row from body/path, or let the selection feed the gate only",
							b.Param, a.Effects[k].Service, b.Param))
				}
			}
		}
	}
	// CAP-002: duplicate (entity, name). The first occurrence keeps its own
	// diagnostics; later ones are flagged here.
	seen := map[string]int{}
	for i := range doc.Actions {
		key := doc.Actions[i].Entity + "." + doc.Actions[i].Name
		if prev, dup := seen[key]; dup {
			add("CAP-002", diagnostic.SeverityError, fmt.Sprintf("actions[%d].name", i),
				fmt.Sprintf("action %q on entity %q is already declared at actions[%d]", doc.Actions[i].Name, doc.Actions[i].Entity, prev))
		}
		seen[key] = i
	}
}

// serviceInputNames returns the declared input names of one capability entry.
// An undeclared service yields the empty set: CAP-018 owns that complaint, and
// stacking a cardinality complaint on top of a missing-service one would bury
// the one the author can act on.
func serviceInputNames(doc *Document, name string) map[string]bool {
	out := map[string]bool{}
	for i := range doc.Capabilities {
		if doc.Capabilities[i].Name != name {
			continue
		}
		for _, p := range doc.Capabilities[i].Inputs {
			out[p.Name] = true
		}
	}
	return out
}
