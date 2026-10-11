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

// accumulateOps is the accumulate operator closed set (RFC-0021 §3/§10):
// add only this round. sub (reversal) and set (overwrite) are ADR D5
// business decisions deliberately left out (RFC-0021 §9 拒绝方案 G/§13 Q3),
// so declaring one is a CAP-019 shape violation.
var accumulateOps = map[string]bool{"add": true}

// accumulateNumericTypes is the closed set of field types the accumulate
// operator accepts on either side (RFC-0021 §6): money is stored as an
// integer and the check exists to refuse a non-numeric pairing, not to
// round. Rounding is the target's business (owner ruling, RFC-0017), so the
// compiler states nothing about it.
var accumulateNumericTypes = map[string]bool{
	"integer": true, "decimal": true, "money": true, "quantity": true,
}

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
	byName := map[string]*Entity{}
	for i := range doc.Entities {
		entities[doc.Entities[i].Name] = true
		byName[doc.Entities[i].Name] = &doc.Entities[i]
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
			loc := fmt.Sprintf("%s.effects[%d]", ap, j)
			hasService := e.Service != ""
			hasAccumulate := e.Accumulate != nil
			switch {
			case hasService && hasAccumulate:
				// Discriminated union: exactly one variant per element.
				add("CAP-019", diagnostic.SeverityError, loc,
					fmt.Sprintf("action %q effect entry carries both `service` and `accumulate`; an effect is exactly one variant", a.Name))
			case !hasService && !hasAccumulate:
				// RFC-0021 §7 row 5's CAP-005 semantic revision: an effect
				// entry with no recognizable variant is the effect-face face
				// of "a command's effects declare no service reference". The
				// old check keyed on `Service == ""`, which an accumulate
				// entry would have tripped; it now keys on "no variant", so a
				// legal accumulate declaration is not misjudged.
				add("CAP-005", diagnostic.SeverityError, loc,
					fmt.Sprintf("action %q declares an effect entry with no recognizable variant (`service` or `accumulate`)", a.Name))
			case hasService:
				if e.Mode != "" && !effectModes[e.Mode] {
					add("CAP-019", diagnostic.SeverityError, loc+".mode",
						fmt.Sprintf("action effect mode %q is outside the closed set (sync)", e.Mode))
				}
			default:
				validateAccumulate(byName, a, e, loc, add)
				// RFC-0021 §13 Q1 (owner ruling, brief Q1=A): this round an
				// accumulate effect may ride only a lifecycle transition,
				// because a transition's state machine is what protects
				// against a replay double-counting (RFC-0020 §11). A command
				// has no such gate (RFC-0021 §5.2), so declaring one there is
				// the CAP-006 mount violation — a compile error with teeth,
				// not a note in a RFC.
				if a.Kind == "command" {
					add("CAP-006", diagnostic.SeverityError, loc+".accumulate",
						fmt.Sprintf("action %q is a command; an accumulate effect may ride only a lifecycle transition this round (a command has no case_allowed ring, so a replayed request would double-count — RFC-0021 §5.2/§13 Q1)", a.Name))
				}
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

// validateAccumulate judges one accumulate effect's shape and reference
// resolution (RFC-0021 §6/§7). Two code families, kept apart on purpose:
//
//   - CAP-019 is the *shape* domain — an operator outside the {add} closed
//     set, or a numeric pairing whose declared field type is not numeric
//     (the shape-domain precedent set by the effect mode and the binding
//     source, extended per RFC-0021 §7).
//   - CAP-024 is *declaration reference resolution* — the target entity or
//     field, the via reference, or the value field does not resolve. This
//     is a new number (CAP-024, checked free against code-mapping.md §4.7;
//     CAP-008/009/010 are reserved and cannot be reused) because it is not
//     the service-reference chain CAP-018 owns, and collapsing it into
//     CAP-019 would make a negative unable to say which end failed
//     (RFC-0021 §7 rejects that single-code alternative).
func validateAccumulate(
	byName map[string]*Entity,
	a *ActionDecl,
	e *ActionEffect,
	loc string,
	add func(code string, severity diagnostic.Severity, location, message string),
) {
	acc := e.Accumulate
	if acc == nil {
		return
	}
	if !accumulateOps[acc.Op] {
		add("CAP-019", diagnostic.SeverityError, loc+".accumulate.op",
			fmt.Sprintf("accumulate op %q is outside the closed set (add)", acc.Op))
	}
	host := byName[a.Entity]

	// target.entity must be declared and target.field a numeric field on it.
	var target *Entity
	if acc.Target.Entity == "" {
		add("CAP-024", diagnostic.SeverityError, loc+".accumulate.target.entity",
			"accumulate target names no entity")
	} else if target = byName[acc.Target.Entity]; target == nil {
		add("CAP-024", diagnostic.SeverityError, loc+".accumulate.target.entity",
			fmt.Sprintf("accumulate target entity %q is not declared", acc.Target.Entity))
	} else {
		switch tf := fieldByName(target, acc.Target.Field); {
		case acc.Target.Field == "":
			add("CAP-024", diagnostic.SeverityError, loc+".accumulate.target.field",
				fmt.Sprintf("accumulate target entity %q names no field", target.Name))
		case tf == nil:
			add("CAP-024", diagnostic.SeverityError, loc+".accumulate.target.field",
				fmt.Sprintf("accumulate target field %q is not declared on entity %q", acc.Target.Field, target.Name))
		case !accumulateNumericTypes[tf.Type]:
			add("CAP-019", diagnostic.SeverityError, loc+".accumulate.target.field",
				fmt.Sprintf("accumulate target field %q on entity %q has type %q, which the add operator cannot accumulate (numeric field required)", acc.Target.Field, target.Name, tf.Type))
		}
	}

	// via must be a reference field on the host that points at target.entity
	// (RFC-0021 §3): it is what addresses the target *record*, and the whole
	// capability is a cross-record write.
	if host == nil {
		// The host entity itself is undeclared: CAP-004 already fired.
		return
	}
	via := fieldByName(host, acc.Via)
	switch {
	case acc.Via == "":
		add("CAP-024", diagnostic.SeverityError, loc+".accumulate.via",
			fmt.Sprintf("action %q accumulate names no `via` reference", a.Name))
	case via == nil:
		add("CAP-024", diagnostic.SeverityError, loc+".accumulate.via",
			fmt.Sprintf("accumulate via field %q is not declared on host entity %q", acc.Via, host.Name))
	case via.Type != "reference":
		add("CAP-024", diagnostic.SeverityError, loc+".accumulate.via",
			fmt.Sprintf("accumulate via field %q on entity %q is type %q, not a reference", acc.Via, host.Name, via.Type))
	case acc.Target.Entity != "" && via.Target != acc.Target.Entity:
		add("CAP-024", diagnostic.SeverityError, loc+".accumulate.via",
			fmt.Sprintf("accumulate via field %q on entity %q references %q, not the target entity %q", acc.Via, host.Name, via.Target, acc.Target.Entity))
	}

	// value.field must resolve to a numeric field on the host.
	switch vf := fieldByName(host, acc.Value.Field); {
	case acc.Value.Field == "":
		add("CAP-024", diagnostic.SeverityError, loc+".accumulate.value.field",
			fmt.Sprintf("action %q accumulate names no `value.field` source", a.Name))
	case vf == nil:
		add("CAP-024", diagnostic.SeverityError, loc+".accumulate.value.field",
			fmt.Sprintf("accumulate value field %q is not declared on host entity %q", acc.Value.Field, host.Name))
	case !accumulateNumericTypes[vf.Type]:
		add("CAP-019", diagnostic.SeverityError, loc+".accumulate.value.field",
			fmt.Sprintf("accumulate value field %q on entity %q has type %q, which the add operator cannot take as an increment (numeric field required)", acc.Value.Field, host.Name, vf.Type))
	}
}

// fieldByName returns the entity field with this logical name, or nil.
func fieldByName(e *Entity, name string) *Field {
	if e == nil || name == "" {
		return nil
	}
	for i := range e.Fields {
		if e.Fields[i].Name == name {
			return &e.Fields[i]
		}
	}
	return nil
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
