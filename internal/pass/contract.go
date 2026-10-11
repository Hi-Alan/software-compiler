package pass

import (
	"fmt"
	"sort"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/trace"
)

// contract.go — the Canonical Action Contract derivation (RFC-0020 §4,
// S5b-B batch 2). The Pattern declarations are the authoring main view;
// this pass derives the read-only contract view from them:
//
//   - crud endpoint verbs   → list/get/create/update/delete contracts
//   - lifecycle transitions → one transition contract per action name,
//     with the (from, to, guard) topology normalized into Cases
//   - import-export export  → the export contract
//   - actions-block commands → new command contracts (an id collision with
//     a derived contract is ACT-001, judged in checkActionReferences)
//   - actions-block enrichments merge monotonically into the derived
//     contract (effects; extra bindings). Rebinding a derived default
//     binding is the non-monotonic claim ACT-002 rejects.
//
// Guards conjoin into the contract (RFC-0020 §4.1 guards field): the CEL
// ActionGuards the pattern layer attaches to the endpoint — zero consumers
// before this pass — plus the two structured families (terminal_state_deny,
// ownership_deny) the lowering derives for its own endpoint face.
// Preconditions attach through the kernel Constraint's on: qualifier
// (a qualifier-less precondition gates every action of the host).
//
// Determinism (RFC-0020 §4.4): contracts are sorted by name per entity;
// case order follows the lifecycle declaration order (the topology's own
// determinism); authorization roles are sorted.

// contractActionID builds the fully qualified, human-readable contract id
// (RFC-0020 §4.1: <app>.<entity>.<name>, no random UUIDs).
func contractActionID(app, entity, name string) string {
	return app + "." + strings.ToLower(entity) + "." + name
}

// defaultRowBinding is the default binding of every row-addressed verb
// (get/update/delete) and of transitions: the route parameter (RFC-0020
// §4.1 bindings row). create's body projection and the command's declared
// bindings ride their own faces.
func defaultRowBinding() capir.ActionBindingCap {
	return capir.ActionBindingCap{Param: "id", From: "path"}
}

// writeKind reports whether an action touches the write face (the
// field-security authorization reference only tags write actions).
func writeKind(kind string) bool {
	switch kind {
	case "create", "update", "delete", "transition", "command":
		return true
	}
	return false
}

// DeriveActionContracts derives every entity's ActionContracts in place
// and returns the merge-conflict diagnostics (ACT-002; ACT-001 is judged
// in checkActionReferences, which runs first and stops the compile on the
// harder error — one bad id is enough to make the merge order undefined).
func DeriveActionContracts(doc *bir.Document, cap *capir.Document) []diagnostic.Diagnostic {
	var diags []diagnostic.Diagnostic
	services := map[string]*capir.ServiceCap{}
	for i := range cap.Services {
		services[cap.Services[i].Name] = &cap.Services[i]
	}
	for i := range cap.Entities {
		ec := &cap.Entities[i]
		contracts := deriveEntityContracts(doc, cap.App.Name, ec, services, &diags)
		attachPreconditions(doc, ec, contracts)
		attachAuthorization(ec, contracts)
		ec.ActionContracts = contracts
	}
	return diags
}

// deriveEntityContracts builds one entity's contracts from the derived
// capability surface and merges the actions-block entries.
func deriveEntityContracts(
	doc *bir.Document,
	app string,
	ec *capir.EntityCapabilities,
	services map[string]*capir.ServiceCap,
	diags *[]diagnostic.Diagnostic,
) []capir.ActionContract {
	byName := map[string]*capir.ActionContract{}
	var order []string

	add := func(name, kind string) *capir.ActionContract {
		if c, ok := byName[name]; ok {
			return c // first source wins; the collision diagnostics fire elsewhere
		}
		c := &capir.ActionContract{
			ID:          contractActionID(app, ec.Entity, name),
			Name:        name,
			Subject:     ec.Entity,
			Kind:        kind,
			Transaction: "sync",
			Source:      trace.EntityElement(ec.Entity),
		}
		// Row-addressed verbs carry the default route binding.
		switch kind {
		case "get", "update", "delete", "transition":
			c.Bindings = []capir.ActionBindingCap{defaultRowBinding()}
		}
		byName[name] = c
		order = append(order, name)
		return c
	}

	// Structural verbs from the expanded endpoints (crud actions param face).
	for _, ep := range ec.Endpoints {
		for _, verb := range ep.Actions {
			add(verb, verb)
		}
		// The CEL guards the pattern layer attached to the endpoint conjoin
		// onto their action's contract (RFC-0020 §4.1 guards: the F2
		// zero-consumer surface gets its consumer here).
		for _, g := range ep.Guards {
			c := byName[g.Action]
			if c == nil {
				continue
			}
			c.Guards = append(c.Guards, capir.ActionGuardClause{
				Kind: "cel", Expression: g.Expression, Source: g.Source,
			})
		}
	}

	// Lifecycle transitions: one contract per action name, cases normalized.
	if lc := ec.Lifecycle; lc != nil {
		for _, tr := range lc.Transitions {
			c := add(tr.Action, "transition")
			if c.Transition == nil {
				c.Transition = &capir.ActionTransition{Field: lc.Field}
			}
			c.Transition.Cases = append(c.Transition.Cases, capir.ActionTransitionCase{
				From: tr.From, To: tr.To, Guard: tr.Guard,
			})
		}
		// The structured terminal guard family: terminal states deny the
		// update/delete verbs (the lowering's own Guard face, mirrored).
		if lc.TerminalState {
			for _, verb := range []string{"update", "delete"} {
				if c := byName[verb]; c != nil {
					c.Guards = append(c.Guards, capir.ActionGuardClause{Kind: "terminal_state_deny"})
				}
			}
		}
	}

	// Export projection (import-export pattern, S5-B).
	if ec.ImportExport != nil && ec.ImportExport.Export != nil {
		add("export", "export")
	}

	// The ownership guard family: guarded actions require record ownership.
	if perm := ec.Permissions; perm != nil && perm.OwnershipField != "" {
		for _, action := range perm.OwnershipActions {
			if c := byName[action]; c != nil {
				c.Guards = append(c.Guards, capir.ActionGuardClause{Kind: "ownership_deny"})
			}
		}
	}

	// The application-level actions block: commands are new contracts,
	// enrichments merge into the derived ones (monotone merge only).
	birEntity := birEntityByName(doc, ec.Entity)
	for i := range doc.Actions {
		decl := &doc.Actions[i]
		if decl.Entity != ec.Entity {
			continue
		}
		if decl.Kind == "command" {
			// ACT-001 (id collision with a derived contract) is judged in
			// checkActionReferences before this pass runs; reaching here
			// means the name is free.
			c := add(decl.Name, "command")
			for _, b := range decl.Bindings {
				c.Bindings = append(c.Bindings, capir.ActionBindingCap{Param: b.Param, From: b.From, Field: b.Field})
			}
			c.Source = trace.DocumentElement("business.ir.yaml")
		} else if c := byName[decl.Name]; c != nil {
			// Enrichment: monotone merge of effects and extra bindings.
			// Rebinding a derived default binding is non-monotone (ACT-002).
			for _, b := range decl.Bindings {
				if b.Param == "id" && (b.From != "path" || b.Field != "") {
					*diags = append(*diags, diagnostic.Diagnostic{
						Code: "ACT-002", Severity: diagnostic.SeverityError,
						Location: fmt.Sprintf("actions[%d].bindings", i),
						Message:  fmt.Sprintf("enrichment for %s.%s rebinds the derived default binding %q (param id, from path): derived bindings are append-only, not overridable", decl.Entity, decl.Name, b.Param),
						Source:   trace.EntityElement(decl.Entity),
					})
					continue
				}
				c.Bindings = append(c.Bindings, capir.ActionBindingCap{Param: b.Param, From: b.From, Field: b.Field})
			}
		}
		// Effects (both faces) reference declared services; the error codes
		// pass through to the contract for the view and the T2 paths. An
		// effect whose service is not declared in the capability registry
		// raises CAP-018 (sc-mini SVC-008; RFC-0020 B-4) — the effect
		// reference chain cannot resolve against a missing service. The
		// "declared but usable_in lacks action_effect" companion is judged
		// by the existing CAP-002 / CAP-PROJ-001 chain (RFC-0019 §8) and is
		// intentionally not re-implemented here.
		if c := byName[decl.Name]; c != nil {
			for _, eff := range decl.Effects {
				// The accumulate variant (RFC-0021 §3) references no service:
				// its references (target entity/field, via, value) were
				// resolved at the BIR layer (CAP-024). Projecting it into the
				// contract carries the logical names to the wire/render.
				if eff.Accumulate != nil {
					c.Effects = append(c.Effects, capir.ActionEffectCap{
						Accumulate: &capir.ActionAccumulateCap{
							TargetEntity: eff.Accumulate.Target.Entity,
							TargetField:  eff.Accumulate.Target.Field,
							Via:          eff.Accumulate.Via,
							Op:           eff.Accumulate.Op,
							ValueField:   eff.Accumulate.Value.Field,
						},
					})
					continue
				}
				if _, ok := services[eff.Service]; !ok {
					*diags = append(*diags, diagnostic.Diagnostic{
						Code:     "CAP-018",
						Severity: diagnostic.SeverityError,
						Location: fmt.Sprintf("actions[%d].effects", i),
						Message: fmt.Sprintf("action %s.%s references an undeclared service %q (no matching capability registry entry)",
							decl.Entity, decl.Name, eff.Service),
						Source: trace.EntityElement(decl.Entity),
					})
					continue
				}
				c.Effects = append(c.Effects, capir.ActionEffectCap{Service: eff.Service, Mode: eff.Mode})
				if svc := services[eff.Service]; svc != nil {
					c.Errors = append(c.Errors, svc.Errors...)
				}
			}
		}
	}

	// The body face of the input contract (B-3, RFC-0020 §7): create/update
	// carry the full L1 write projection — the resolved form fields — and
	// each transition case narrows it through the lifecycle field_rules of
	// its from state. The BIR entity is the declaration's single source for
	// the field table; the input contract resolves the same face later in
	// the v2 pipeline, so the two can never disagree.
	var fieldRules map[string]capir.LifecycleStateFieldRules
	if lc := ec.Lifecycle; lc != nil {
		fieldRules = lc.FieldRules
	}
	if birEntity != nil {
		writeFace := resolvedFormFields(birEntity)
		for _, name := range order {
			c := byName[name]
			switch c.Kind {
			case "create", "update":
				c.WriteProjection = append([]string(nil), writeFace...)
			case "transition":
				if c.Transition == nil {
					continue
				}
				for j := range c.Transition.Cases {
					c.Transition.Cases[j].Editable = caseEditable(writeFace, fieldRules, c.Transition.Cases[j].From)
				}
			}
		}
	}

	out := make([]capir.ActionContract, 0, len(order))
	sorted := append([]string(nil), order...)
	sort.Strings(sorted)
	for _, name := range sorted {
		out = append(out, *byName[name])
	}
	return out
}

// attachPreconditions attaches the kernel precondition constraints to the
// entity's contracts through their on: qualifier (RFC-0020 §6/§7). A
// qualifier-less precondition gates every action of the host (the same
// default the validation kind takes on write paths).
func attachPreconditions(doc *bir.Document, ec *capir.EntityCapabilities, contracts []capir.ActionContract) {
	for i := range doc.Entities {
		e := &doc.Entities[i]
		if e.Name != ec.Entity {
			continue
		}
		for _, constraint := range e.Constraints {
			if constraint.Kind != "precondition" {
				continue
			}
			names := constraint.On
			if len(names) == 0 {
				for _, c := range contracts {
					names = append(names, c.Name)
				}
			}
			for _, name := range names {
				for j := range contracts {
					if contracts[j].Name != name {
						continue
					}
					contracts[j].Preconditions = append(contracts[j].Preconditions,
						preconditionOf(constraint))
				}
			}
		}
	}
}

// preconditionOf projects one BIR precondition constraint into the
// contract's precondition form (the two forms are mutually exclusive at
// the BIR layer already).
func preconditionOf(constraint bir.Constraint) capir.ActionPrecondition {
	p := capir.ActionPrecondition{Name: constraint.Name, Message: constraint.Message}
	if constraint.Require != nil {
		p.Form = "predicate"
		p.Field = constraint.Require.Field
		p.Op = constraint.Require.Op
		p.Values = append([]string(nil), constraint.Require.Values...)
		return p
	}
	p.Form = "expression"
	p.Expression = constraint.Expression
	return p
}

// attachAuthorization fills the derived authorization reference view
// (RFC-0020 §4.1: a reference, never a copy of the grant matrices — the
// rbac pattern stays the single source of truth).
func attachAuthorization(ec *capir.EntityCapabilities, contracts []capir.ActionContract) {
	perm := ec.Permissions
	if perm == nil && len(ec.FieldGrants) == 0 {
		return
	}
	fieldSecurity := false
	for _, fg := range ec.FieldGrants {
		if len(fg.WritableBy) != 0 {
			fieldSecurity = true
			break
		}
	}
	for i := range contracts {
		c := &contracts[i]
		ref := &capir.ActionAuthorizationRef{FieldSecurity: fieldSecurity && writeKind(c.Kind)}
		if perm != nil {
			for _, role := range perm.Roles {
				for _, grant := range role.Actions {
					if grant.Action == c.Name {
						ref.Roles = append(ref.Roles, role.Role)
						break
					}
				}
			}
			sort.Strings(ref.Roles)
			for _, action := range perm.OwnershipActions {
				if action == c.Name {
					ref.Ownership = true
					break
				}
			}
		}
		if len(ref.Roles) != 0 || ref.Ownership || ref.FieldSecurity {
			c.Authorization = ref
		}
	}
}

func birEntityByName(doc *bir.Document, name string) *bir.Entity {
	for i := range doc.Entities {
		if doc.Entities[i].Name == name {
			return &doc.Entities[i]
		}
	}
	return nil
}

// caseEditable resolves one transition case's body face (RFC-0020 §7):
// the L1 write projection narrowed by the lifecycle field_rules of the
// case's from state. A from state with no declared rules narrows nothing
// (the full face); a declared empty editable narrows to nothing; fields
// outside the L1 face never survive the intersection.
func caseEditable(writeFace []string, rules map[string]capir.LifecycleStateFieldRules, from string) []string {
	rule, ok := rules[from]
	if !ok {
		if len(writeFace) == 0 {
			return nil
		}
		return append([]string(nil), writeFace...)
	}
	editable := make(map[string]bool, len(rule.Editable))
	for _, f := range rule.Editable {
		editable[f] = true
	}
	var out []string
	for _, f := range writeFace {
		if editable[f] {
			out = append(out, f)
		}
	}
	return out
}
