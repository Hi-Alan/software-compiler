package v2

// context_actions.go — the gate-facing view of the derived action contracts
// (RFC-0020 §11, S5b-B batch B-6).
//
// B-4 emitted the unified ActionController with the canonical six-ring gate
// table and left rings 1–5 as integration hooks. The wire's action face
// (wire.ActionShape) was never meant to carry the predicates' own inputs: it
// carries the route and the call-site facts. What the rings read lives on the
// CapIR contract — the granted roles, the input contract, the transition
// cases with their edge guards, the preconditions, the conjoined guards.
//
// This file joins the two into one view the v2 target's templates render as
// the gate's runtime registry: the wire shape supplies method/path/bindings/
// effects, the contract supplies the predicate facts, and the lowered TIR
// supplies the physical names the generated code must spell (the route
// parameter, the lifecycle state field, the ownership column). The two names
// that are a *language's* rather than the IR's — the model class and each
// field's CEL coercion scalar — come from the target manifest, so a target
// spells them its own way and a target that declares neither fails the build.
//
// The join degrades on purpose: a renderer without the CapIR document (a bare
// render test, or a future caller that only sets the wire) still produces
// entries, with the rings that need contract-only facts (preconditions, CEL
// guards, edge guards) declared empty. A gate that declares no predicate
// passes that ring — which is the honest reading of "nothing was declared to
// deny it" and is what keeps the ring's absence from masquerading as a grant.

import (
	"fmt"
	"sort"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/projection/wire"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// ActionGateView is one action's registry entry for the generated gate.
type ActionGateView struct {
	// Key is the registry key: "<Entity>.<name>" (the entity as declared).
	Key    string
	ID     string
	Entity string
	Name   string
	Kind   string
	Method string
	Path   string
	// RoutePath is Path without the transport prefix the wire carries. The
	// wire's paths are absolute (they are what the frontend client calls),
	// while the target's routes file is already mounted under the app's api
	// prefix — registering "/api/orders/commands/x" there would serve
	// "/api/api/orders/commands/x". Derived from the endpoint's own path so
	// the two can never disagree.
	RoutePath string
	// Model is the class the gate resolves the target row from, spelled the
	// way *this* target's framework spells a model class (the entity's name
	// substituted into the target's own declaration). Resolve names the
	// route/input parameter carrying its id — for the row-addressed verbs
	// that is the endpoint's own route parameter (the contract's default row
	// binding names it generically "id"; the binding vocabulary is
	// `from: path`, not a literal parameter name).
	Model    string
	Resolve  string
	Bindings []ActionGateBinding
	// Effects are the action's effect entries resolved to the physical names
	// this target renders (RFC-0020 §4.1 service variant; RFC-0021 §3
	// accumulate variant). The wire carries logical names; this view spells
	// the model class and the columns, so the generated gate never resolves
	// a name itself.
	Effects []ActionGateEffect

	// StateField is the lifecycle column (transitions).
	StateField string
	// Cases are the normalized transition cases: the from-set the
	// case_allowed ring matches, the edge guard, and the case's narrowed
	// body face (the input contract of that case).
	Cases []ActionGateCase
	// Input is the action's input contract: the body keys the
	// parameters_valid ring accepts. create/update carry the L1 write
	// projection, a transition carries the union of its cases' editable
	// faces (ring 2 precedes ring 3, so the case is not yet chosen), a
	// command carries its client-supplied binding params.
	Input []string
	// Roles / WideRoles are the rbac ring-1 facts: the roles whose grants
	// name this action, and the subset holding an all_within_tenant grant
	// (which the ownership guard honors, as the policy product does).
	Roles     []string
	WideRoles []string
	// Ownership marks the action as ownership-scoped; OwnershipField is the
	// column the ownership axis tests.
	Ownership      bool
	OwnershipField string
	// Preconditions are the attached kernel preconditions (both forms).
	Preconditions []ActionGatePrecondition
	// Guards are the conjoined action_guards clauses.
	Guards []ActionGateGuard
	// CelTypes is the entity's field → language scalar map the gate coerces
	// CEL variables with (a request string must reach the expression as the
	// integer or boolean it declares). The spellings are the target's.
	CelTypes []ParamView

	// terminal is the lifecycle's terminal state set, resolved while the
	// view is built and consumed by the contract's terminal_state_deny
	// guard (the guard clause carries no state set of its own).
	terminal []string
}

// ActionGateRingView is one row of the generated six-ring gate table. The
// rows are a projection of SixRingSpec (actiongate.go), so the controller's
// GATE constant cannot drift from the evaluator's order, codes or statuses.
type ActionGateRingView struct {
	Ring string
	Code string
	HTTP int
	// RingPad / CodePad are the inter-column spaces that keep the generated
	// PHP table aligned. They are layout only: the literal values above stay
	// unpadded, because the runtime matches $step['ring'] against them.
	RingPad string
	CodePad string
}

// ActionGateBinding is one call-site binding, with the row-addressed default
// bound to the endpoint's real route parameter.
type ActionGateBinding struct {
	Param string
	From  string
	Field string
}

// ActionGateEffect is one effect the generated gate registry carries, with
// the physical names the target spells. Kind is "service" (RFC-0020 §4.1) or
// "accumulate" (RFC-0021 §3); the fields of the unused variant stay empty.
type ActionGateEffect struct {
	Kind string
	// Service variant.
	Service string
	Mode    string
	// Accumulate variant: the target model class, the target and host
	// physical columns, and the partition columns. PartitionColumn is the
	// target entity's primary partition column (empty when not partitioned);
	// HostPartitionColumn is the host entity's, the anchor the generated code
	// falls back to when the host has no subject tenant axis (RFC-0021 §13 Q8).
	Model               string
	TargetField         string
	ViaColumn           string
	ValueColumn         string
	PartitionColumn     string
	HostPartitionColumn string
}

// ActionGateCase is one transition case: the edge plus its body face.
type ActionGateCase struct {
	From     string
	To       string
	Guard    string
	Editable []string
}

// ActionGatePrecondition is one attached precondition (RFC-0020 §6).
type ActionGatePrecondition struct {
	Name       string
	Form       string // predicate | expression
	Field      string
	Op         string
	Values     []string
	Expression string
	Message    string
}

// ActionGateGuard is one conjunct of the action_guards ring.
type ActionGateGuard struct {
	Kind       string // cel | terminal_state_deny | ownership_deny
	Expression string
	// StateField / States carry the terminal_state_deny family; Field
	// carries the ownership_deny family's column.
	StateField string
	States     []string
	Field      string
}

// buildActionGateRings projects the Canonical six-ring spec (actiongate.go)
// into the rows the action controller templates render, padded so the
// generated PHP table stays column-aligned. It is unconditional: the gate
// table belongs to the endpoint contract, not to whether this application
// declares any action.
func buildActionGateRings() []ActionGateRingView {
	rings := mapRings(SixRingSpec, func(row SixRingSpecRow) ActionGateRingView {
		return ActionGateRingView{Ring: ringName[row.Ring], Code: row.Code, HTTP: row.HTTP}
	})
	ringWidth, codeWidth := 0, 0
	for _, ring := range rings {
		ringWidth = max(ringWidth, len(ring.Ring))
		codeWidth = max(codeWidth, len(ring.Code))
	}
	for i := range rings {
		rings[i].RingPad = strings.Repeat(" ", ringWidth-len(rings[i].Ring)+1)
		rings[i].CodePad = strings.Repeat(" ", codeWidth-len(rings[i].Code)+1)
	}
	return rings
}

// mapRings is generic over the spec row type so the render view can only be
// derived from SixRingSpec, never restated as a second table.
func mapRings[T any](spec []T, project func(T) ActionGateRingView) []ActionGateRingView {
	out := make([]ActionGateRingView, 0, len(spec))
	for _, row := range spec {
		out = append(out, project(row))
	}
	return out
}

// buildActionGates derives the gate registry from the wire's action face, the
// CapIR contracts and the lowered backend TIR. Order follows the wire (which
// is entity-sorted then name-sorted), so the emitted registry is byte-stable.
//
// The two names the gate spells in the target's own language — the model class
// it resolves a row through, and each field's CEL coercion scalar — are read
// from the target manifest. A target that declares neither fails the build
// here rather than inheriting another language's spelling.
func buildActionGates(r *Renderer, be *tir.Backend) ([]ActionGateView, error) {
	if r.Wire == nil || len(r.Wire.Actions) == 0 {
		return nil, nil
	}
	endpoints := map[string]*tir.Endpoint{}
	for i := range be.Endpoints {
		endpoints[be.Endpoints[i].Resource] = &be.Endpoints[i]
	}
	entities := map[string]*tir.Entity{}
	for i := range be.Entities {
		entities[be.Entities[i].Name] = &be.Entities[i]
	}
	transitions := map[string]*tir.Transition{}
	for i := range be.Transitions {
		transitions[be.Transitions[i].Entity] = &be.Transitions[i]
	}

	out := make([]ActionGateView, 0, len(r.Wire.Actions))
	for i := range r.Wire.Actions {
		shape := &r.Wire.Actions[i]
		model, err := r.Target.ActionModelClass(shape.Entity)
		if err != nil {
			return nil, fmt.Errorf("action %s.%s: %w", shape.Entity, shape.Name, err)
		}
		g := ActionGateView{
			Key:      shape.Entity + "." + shape.Name,
			Entity:   shape.Entity,
			Name:     shape.Name,
			Kind:     shape.Kind,
			Method:   shape.Method,
			Path:     shape.Path,
			Model:    model,
			Bindings: make([]ActionGateBinding, 0, len(shape.Bindings)),
		}
		if err := g.attachEffects(shape, r, be); err != nil {
			return nil, err
		}
		var ep *tir.Endpoint
		if found := endpoints[shape.Entity]; found != nil {
			ep = found
		}
		routeParam := ""
		if ep != nil {
			routeParam = ep.Parameter
		}
		for _, b := range shape.Bindings {
			param := b.Param
			if b.From == "path" && param == "id" && routeParam != "" {
				param = routeParam
			}
			g.Bindings = append(g.Bindings, ActionGateBinding{Param: param, From: b.From, Field: b.Field})
		}
		switch shape.Kind {
		case "get", "update", "delete", "transition":
			g.Resolve = routeParam
		default:
			// A collection-level command addresses its row through a
			// declared binding, not through the resource route.
			for _, b := range g.Bindings {
				if b.From == "path" {
					g.Resolve = b.Param
					break
				}
			}
		}
		g.RoutePath = routePathOf(shape.Path, ep)
		if tr := transitions[shape.Entity]; tr != nil {
			g.StateField = tr.Field
			g.terminal = append([]string(nil), tr.Terminal...)
		}
		if ep != nil {
			g.attachPermissions(ep, shape.Name)
		}
		if ent := entities[shape.Entity]; ent != nil {
			for _, f := range ent.Fields {
				scalar, err := r.Target.CelScalar(f.Type)
				if err != nil {
					return nil, fmt.Errorf("action %s.%s field %s: %w", shape.Entity, shape.Name, f.Name, err)
				}
				g.CelTypes = append(g.CelTypes, ParamView{Key: f.Name, Value: scalar})
			}
		}
		g.attachCases(shape)
		if c := findActionContract(r.Contracts, shape.Entity, shape.Name); c != nil {
			g.ID = c.ID
			g.attachContractFacts(c)
		} else if ep != nil {
			// No contract view (a wire-only render): the structured guard
			// families the lowering itself derived still gate the action.
			g.attachTIRGuards(ep, shape.Name)
		}
		g.attachInput(shape, ep)
		out = append(out, g)
	}
	return out, nil
}

// attachEffects resolves the wire's effect entries into the physical names
// this target renders. The service variant passes through (service name +
// mode); the accumulate variant (RFC-0021 §3) is resolved to the target
// model class and the physical columns, because a cross-record increment must
// address the target row and, when the target is partitioned, scope the write
// to the subject's partition (RFC-0021 §13 Q8: the owner's MUST — without it
// a receipt pointing at another tenant's order would rewrite that tenant's
// amount, a cross-tenant write).
//
// A name that does not resolve here is a pipeline bug: the BIR layer already
// judged the declaration's references (CAP-024), so failing loudly beats
// emitting a gate that would silently no-op.
func (g *ActionGateView) attachEffects(shape *wire.ActionShape, r *Renderer, be *tir.Backend) error {
	for _, e := range shape.Effects {
		if e.Accumulate == nil {
			g.Effects = append(g.Effects, ActionGateEffect{Kind: "service", Service: e.Service, Mode: e.Mode})
			continue
		}
		acc := e.Accumulate
		model, err := r.Target.ActionModelClass(acc.TargetEntity)
		if err != nil {
			return fmt.Errorf("action %s.%s accumulate target %s: %w", shape.Entity, shape.Name, acc.TargetEntity, err)
		}
		host := findEntity(be, shape.Entity)
		target := findEntity(be, acc.TargetEntity)
		if host == nil || target == nil {
			return fmt.Errorf("action %s.%s accumulate: host or target entity is missing from the lowered IR", shape.Entity, shape.Name)
		}
		via, value, tfield := fieldByLogicalName(host, acc.Via), fieldByLogicalName(host, acc.ValueField), fieldByLogicalName(target, acc.TargetField)
		if via == nil || value == nil || tfield == nil {
			return fmt.Errorf("action %s.%s accumulate: a referenced field did not lower (via %q, value %q, target %q.%q)",
				shape.Entity, shape.Name, acc.Via, acc.ValueField, acc.TargetEntity, acc.TargetField)
		}
		partition := ""
		if ep := endpointFor(be, acc.TargetEntity); ep != nil && partitioned(ep) {
			partition = ep.Partition.PrimaryPartitionColumn
		}
		hostPartition := ""
		if ep := endpointFor(be, shape.Entity); ep != nil && partitioned(ep) {
			hostPartition = ep.Partition.PrimaryPartitionColumn
		}
		g.Effects = append(g.Effects, ActionGateEffect{
			Kind:                "accumulate",
			Model:               model,
			TargetField:         tfield.Column,
			ViaColumn:           via.Column,
			ValueColumn:         value.Column,
			PartitionColumn:     partition,
			HostPartitionColumn: hostPartition,
		})
	}
	return nil
}

// findEntity returns the lowered entity by name, or nil.
func findEntity(be *tir.Backend, name string) *tir.Entity {
	for i := range be.Entities {
		if be.Entities[i].Name == name {
			return &be.Entities[i]
		}
	}
	return nil
}

// fieldByLogicalName returns the lowered field by its logical name, or nil.
func fieldByLogicalName(e *tir.Entity, name string) *tir.Field {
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

// attachPermissions fills the ring-1 rbac/ownership facts from the endpoint's
// permission policy — the same matrix the policy product renders, read here
// as a reference (never a copy: the rbac pattern stays the source).
func (g *ActionGateView) attachPermissions(ep *tir.Endpoint, name string) {
	if ep.Permissions == nil {
		return
	}
	for _, role := range ep.Permissions.Roles {
		for _, grant := range role.Actions {
			if grant.Action != name {
				continue
			}
			g.Roles = append(g.Roles, role.Role)
			if grant.Scope == "all_within_tenant" {
				g.WideRoles = append(g.WideRoles, role.Role)
			}
			break
		}
	}
	sort.Strings(g.Roles)
	sort.Strings(g.WideRoles)
	g.OwnershipField = ep.Permissions.OwnershipField
	for _, action := range ep.Permissions.OwnershipActions {
		if action == name {
			g.Ownership = true
			return
		}
	}
}

// attachCases fills the transition cases: the topology and edge guards come
// from the contract, the per-case body face from the wire (B-3 derived it as
// the L1 write projection ∩ the case's lifecycle field rules).
func (g *ActionGateView) attachCases(shape *wire.ActionShape) {
	editableOf := func(from, to string) []string {
		for _, sc := range shape.Cases {
			if sc.From == from && sc.To == to {
				return append([]string(nil), sc.Editable...)
			}
		}
		return nil
	}
	// Cases built here carry the topology and no edge guard: the guard is a
	// contract-only fact, and attachContractFacts rebuilds the list from the
	// contract (keeping each case's editable face) when one is available.
	for _, sc := range shape.Cases {
		g.Cases = append(g.Cases, ActionGateCase{From: sc.From, To: sc.To, Editable: editableOf(sc.From, sc.To)})
	}
}

// attachContractFacts fills the predicate facts only the contract carries:
// the edge guards, the preconditions and the CEL guards. The case list is
// rebuilt from the contract so an edge guard can never be dropped.
func (g *ActionGateView) attachContractFacts(c *capir.ActionContract) {
	if c.Transition != nil {
		g.StateField = c.Transition.Field
		cases := make([]ActionGateCase, 0, len(c.Transition.Cases))
		for _, cs := range c.Transition.Cases {
			entry := ActionGateCase{From: cs.From, To: cs.To, Guard: cs.Guard}
			for _, existing := range g.Cases {
				if existing.From == cs.From && existing.To == cs.To {
					entry.Editable = existing.Editable
					break
				}
			}
			cases = append(cases, entry)
		}
		g.Cases = cases
	}
	for _, p := range c.Preconditions {
		g.Preconditions = append(g.Preconditions, ActionGatePrecondition{
			Name: p.Name, Form: p.Form, Field: p.Field, Op: p.Op,
			Values:     append([]string(nil), p.Values...),
			Expression: p.Expression, Message: p.Message,
		})
	}
	for _, gd := range c.Guards {
		entry := ActionGateGuard{Kind: gd.Kind, Expression: gd.Expression}
		switch gd.Kind {
		case "terminal_state_deny":
			entry.StateField = g.StateField
			entry.States = append([]string(nil), g.terminal...)
		case "ownership_deny":
			entry.Field = g.OwnershipField
		}
		g.Guards = append(g.Guards, entry)
	}
}

// attachTIRGuards conjoins the structured guard families the lowering derived
// for the endpoint (terminal_state_deny / ownership_deny) when no contract
// view is available.
func (g *ActionGateView) attachTIRGuards(ep *tir.Endpoint, name string) {
	for _, gd := range ep.Guards {
		for _, action := range gd.Actions {
			if action != name {
				continue
			}
			entry := ActionGateGuard{Kind: gd.Kind}
			switch gd.Kind {
			case "terminal_state_deny":
				entry.StateField = gd.StateField
				if entry.StateField == "" {
					entry.StateField = g.StateField
				}
				entry.States = append([]string(nil), gd.States...)
			case "ownership_deny":
				entry.Field = g.OwnershipField
			}
			g.Guards = append(g.Guards, entry)
			break
		}
	}
}

// attachRequiredInputs widens ring 2's face with the fields the endpoint's
// validation contract marks `required`, keeping declaration order and
// de-duplicating. See attachInput for why the two faces must agree.
func (g *ActionGateView) attachRequiredInputs(ep *tir.Endpoint) {
	if ep == nil {
		return
	}
	rules := ep.Validation.Create
	if g.Kind == "update" {
		rules = ep.Validation.Update
	}
	seen := make(map[string]bool, len(g.Input))
	for _, k := range g.Input {
		seen[k] = true
	}
	for _, fc := range rules {
		if fc.Field == "" || seen[fc.Field] {
			continue
		}
		required := false
		for _, c := range fc.Constraints {
			if c.Kind == "required" {
				required = true
				break
			}
		}
		if !required {
			continue
		}
		g.Input = append(g.Input, fc.Field)
		seen[fc.Field] = true
	}
}

// attachInput resolves the parameters_valid ring's accepted body keys.
//
// The accepted face must be a SUPERSET of what the Form Request validates.
// A body key that the Form Request requires but ring 2 rejects makes the
// action unsatisfiable for every subject: the request can only pass validation
// by carrying the key, and can only pass ring 2 by omitting it. That is not a
// hypothetical — `led-erp-full`'s Quotation declares `tenant` as
// `required: true` while its `form_fields` omit it, so `RB-02` (an ownership
// 403) was answered with a 422 from this ring, and ring 5 — the ring that owns
// the ownership verdict — never ran.
//
// So the required fields of the endpoint's own validation contract join the
// write projection here. Only the gate's face widens: the product's form
// surface (the vue `input_fields`) still comes from `form_fields` alone.
func (g *ActionGateView) attachInput(shape *wire.ActionShape, ep *tir.Endpoint) {
	switch g.Kind {
	case "create", "update":
		g.Input = append([]string(nil), shape.WriteProjection...)
		g.attachRequiredInputs(ep)
		return
	case "command":
		for _, b := range g.Bindings {
			if b.From == "path" {
				continue
			}
			g.Input = append(g.Input, b.Param)
		}
		return
	}
	// A transition: ring 2 runs before the case is chosen (ring 3), so the
	// accepted face is the union of every case's editable slice. An action
	// whose cases declare no narrowing falls back to the write projection.
	seen := map[string]bool{}
	for _, c := range g.Cases {
		for _, f := range c.Editable {
			if seen[f] {
				continue
			}
			seen[f] = true
			g.Input = append(g.Input, f)
		}
	}
	if len(g.Input) == 0 {
		g.Input = append([]string(nil), shape.WriteProjection...)
	}
}

// routePathOf strips the wire's transport prefix from an action path. The
// endpoint's own path is the anchor (it is the same string the resource
// routes register), so an action can never be routed under a doubled prefix.
func routePathOf(path string, ep *tir.Endpoint) string {
	if ep == nil || ep.Path == "" {
		return path
	}
	if idx := strings.Index(path, ep.Path+"/"); idx >= 0 {
		return path[idx:]
	}
	return path
}

// findActionContract locates one derived contract by host and action name.
func findActionContract(doc *capir.Document, entity, name string) *capir.ActionContract {
	if doc == nil {
		return nil
	}
	for i := range doc.Entities {
		if doc.Entities[i].Entity != entity {
			continue
		}
		for j := range doc.Entities[i].ActionContracts {
			if doc.Entities[i].ActionContracts[j].Name == name {
				return &doc.Entities[i].ActionContracts[j]
			}
		}
	}
	return nil
}
