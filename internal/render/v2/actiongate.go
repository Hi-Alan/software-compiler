package v2

// actiongate.go — the Canonical six-ring authorization gate evaluator
// (RFC-0020 §11, S5b-B batch B-4). This is the single source of truth for
// the gate's *semantics* in the v2 pipeline: the fixed evaluation order,
// the stable runtime codes, and the HTTP statuses. The laravel endpoint
// templates (overlays/action_controller.php.jet) render their GATE table
// from SixRingSpec through AppContext.ActionGateRings, so the Go spec is the
// only place the ring order and vocabulary are declared.
//
// The six rings are evaluated in fixed order and short-circuit on the FIRST
// failing ring — the gate never reports a later ring's code when an earlier
// one already denied. The acceptance test (a request that violates BOTH
// authorization (ring 1) AND preconditions (ring 4) MUST return
// authorization_denied / 403) is a direct consequence of this ordering.

import (
	"errors"

	"github.com/Alan/SoftwareCompiler/internal/capir"
)

// GateRing identifies one of the six authorization rings (RFC-0020 §11).
type GateRing int

const (
	// RingAuthorization is the rbac RoleGrant ∩ ownership ∩ field-security
	// write face. It is first, so an authorization failure always wins over
	// a later predicate failure. It carries BOTH halves of the ownership
	// conjunct: the presence half (the record carries an owner) and the
	// identity half (the record belongs to the current subject, unless a
	// wide all_within_tenant grant overrides it).
	RingAuthorization GateRing = iota
	// RingParametersValid is the request-body contract (L1 write projection
	// / service inputs): type, closed-set, required shape.
	RingParametersValid
	// RingCaseAllowed is the lifecycle transition case (from matches the
	// current state and the guard holds, or cases empty).
	RingCaseAllowed
	// RingPreconditions is the closed-set predicates AND CEL (Constraint
	// message passthrough).
	RingPreconditions
	// RingActionGuards is the CEL guards (ActionGuard conjoined) plus the
	// structured terminal_state_deny guard. The ownership_deny clause is
	// carried by the contract but is a no-op here: ownership is evaluated
	// in full by ring 1 (RFC-0020 §11 ring-1 row, 403 authorization_denied).
	RingActionGuards
	// RingBindingComplete is the binding completeness (selection non-empty
	// array, path params present, subject authenticated/injected).
	RingBindingComplete
)

// ringName is the human label for diagnostics only.
var ringName = map[GateRing]string{
	RingAuthorization:   "authorization",
	RingParametersValid: "parameters_valid",
	RingCaseAllowed:     "case_allowed",
	RingPreconditions:   "preconditions",
	RingActionGuards:    "action_guards",
	RingBindingComplete: "binding_complete",
}

// SixRingSpecRow is one canonical gate row: the ring, its stable runtime
// code, and the HTTP status a denial from that ring carries.
type SixRingSpecRow struct {
	Ring GateRing
	Code string
	HTTP int
}

// SixRingSpec is the canonical, fixed evaluation sequence (RFC-0020 §11).
// The runtime codes and HTTP statuses are the contract's stable vocabulary:
// ring 1 is the only 403; the rest are 422. Callers MUST NOT reorder or
// re-map these — the gate's correctness (and the double-violation test)
// depends on this being the single authority.
var SixRingSpec = []SixRingSpecRow{
	{RingAuthorization, "authorization_denied", 403},
	{RingParametersValid, "parameters_invalid", 422},
	{RingCaseAllowed, "case_not_allowed", 422},
	{RingPreconditions, "precondition_failed", 422},
	{RingActionGuards, "guard_failed", 422},
	{RingBindingComplete, "binding_incomplete", 422},
}

// RingOutcome is what one ring reports: pass, or fail with a runtime code and
// a human message.
type RingOutcome struct {
	Pass    bool
	Code    string // the runtime code (from SixRingSpec) on failure
	Message string
}

// RingFunc evaluates one ring given the contract and the runtime request.
// The first ring to return Pass=false short-circuits the gate; a ring func
// must be pure with respect to the (contract, request) it is handed and must
// not mutate shared state.
type RingFunc func(contract *ActionGateContract, req *ActionRequest) RingOutcome

// ActionGateContract is the gate-facing view of one derived action contract.
// It carries only the facts the six rings read; the CapIR contract is the
// single source and NewActionGateContract adapts it (RFC-0020 §4.1).
type ActionGateContract struct {
	ID      string
	Name    string
	Kind    string
	Effects []ActionEffectCap
	// Authorization carries the derived reference view: the granting roles,
	// whether ownership covers the action, and whether field-security trims
	// the write face.
	Authorization *ActionAuthorizationRef
	// Transition is non-nil for kind == transition; the gate's case_allowed
	// ring reads its current from state and guard.
	Transition *ActionTransitionGate
	// Preconditions are the closed-set predicate / CEL forms attached via
	// the kernel Constraint's on: qualifier.
	Preconditions []ActionPreconditionGate
	// Guards are the conjoined CEL + structured guards. The only structured
	// family the action_guards ring evaluates is terminal_state_deny;
	// ownership_deny is carried for the reference view but evaluated by
	// ring 1.
	Guards []ActionGuardClauseGate
}

// ActionEffectCap is one effect (RFC-0020 §4.1 service variant, RFC-0021 §3
// accumulate variant).
type ActionEffectCap struct {
	Service string
	Mode    string // "" = sync
	// Accumulate is set on the accumulate variant (RFC-0021 §3). It is a
	// cross-record write with no service: ExecuteCommandEffects ignores it,
	// and this round it may ride only a transition (CAP-006), so it never
	// reaches a command's executor at all.
	Accumulate *ActionAccumulateCap
}

// ActionAccumulateCap is the gate-facing accumulate variant (RFC-0021 §3).
type ActionAccumulateCap struct {
	TargetEntity string
	TargetField  string
	Via          string
	Op           string
	ValueField   string
}

// ActionAuthorizationRef is the derived authorization reference (RFC-0020
// §4.1).
type ActionAuthorizationRef struct {
	Roles         []string
	Ownership     bool
	FieldSecurity bool
}

// ActionTransitionGate is the transition topology the case_allowed ring
// reads.
type ActionTransitionGate struct {
	Field string
	Cases []ActionCaseGate
}

// ActionCaseGate is one normalized (from, to) edge.
type ActionCaseGate struct {
	From  string
	To    string
	Guard string
}

// ActionPreconditionGate is one precondition the preconditions ring reads.
type ActionPreconditionGate struct {
	Name       string
	Form       string // predicate | expression
	Field      string
	Op         string
	Values     []string
	Expression string
	Message    string
}

// ActionGuardClauseGate is one conjunct of the action_guards ring.
type ActionGuardClauseGate struct {
	// Kind is cel | terminal_state_deny | ownership_deny. ownership_deny is
	// evaluated by ring 1, not by the action_guards ring (it is a no-op
	// there); the clause is retained so the contract's guard list is intact.
	Kind       string
	Expression string
}

// ActionRequest is the runtime request the gate evaluates against. It is the
// server-side projection of the inbound HTTP request plus the resolved
// subject and record; the ring funcs interpret it. The laravel endpoint
// fills this from the request before calling the gate.
type ActionRequest struct {
	// SubjectRoles are the rbac roles granted to the authenticated subject.
	SubjectRoles []string
	// IsOwner reports the ownership-axis match (the record belongs to the
	// subject's partition).
	IsOwner bool
	// SubjectAuthenticated reports whether a principal was injected (the
	// binding_complete ring requires it for subject-scoped actions).
	SubjectAuthenticated bool
	// Fields is the decoded request body (create/update write projection,
	// command service inputs).
	Fields map[string]any
	// Selection is the selection binding value (binding_complete requires a
	// non-empty array).
	Selection []string
	// PathParams carries the route parameters (e.g. id).
	PathParams map[string]string
	// LifecycleState is the current lifecycle state of the target record
	// (case_allowed ring).
	LifecycleState string
}

// GateResult is the short-circuit outcome of running the six rings.
type GateResult struct {
	Passed     bool
	FailedRing GateRing
	RingName   string
	Code       string
	HTTPStatus int
	Message    string
}

// EvaluateActionGate runs the six rings in fixed order (SixRingSpec) and
// returns the first failure. rings must supply exactly one func per ring, in
// SixRingSpec order; a nil func is treated as an unconditional pass (so a
// contract that has no concerns for a ring — e.g. a read action has no
// guards — passes it). The returned result is the gate's single, stable
// verdict.
func EvaluateActionGate(contract *ActionGateContract, req *ActionRequest, rings [6]RingFunc) GateResult {
	for i, spec := range SixRingSpec {
		fn := rings[i]
		if fn == nil {
			continue
		}
		out := fn(contract, req)
		if out.Pass {
			continue
		}
		return GateResult{
			Passed:     false,
			FailedRing: spec.Ring,
			RingName:   ringName[spec.Ring],
			Code:       spec.Code,
			HTTPStatus: spec.HTTP,
			Message:    out.Message,
		}
	}
	return GateResult{Passed: true, Code: "", HTTPStatus: 200}
}

// Transaction is the local DB transaction the sync effects participate in.
// The laravel endpoint injects the framework's DB::transaction handle; the
// tests inject an in-memory fake.
type Transaction interface {
	Commit() error
	Rollback() error
}

// ServiceError is the failure a Declared Service returns. Its Code is the
// stable service error code (e.g. ERP_UNAVAILABLE) passed through to the
// caller (RFC-0020 §13 case 2); HTTP is the status the response carries.
type ServiceError struct {
	Code string
	HTTP int
}

func (e *ServiceError) Error() string { return "service error: " + e.Code }

// ServiceExecutor runs one effect's service within the transaction. It must
// return a *ServiceError carrying the stable code on failure; a nil return
// means the effect committed.
type ServiceExecutor func(service string, req *ActionRequest) error

// ExecuteCommandEffects runs every sync effect in declaration order against
// the same transaction. The first service error aborts and is returned; the
// caller rolls the transaction back. Effects whose mode is not sync are out
// of scope this round (CAP-019 shape domain) and are skipped — the gate
// already rejected a non-sync mode at the declaration layer, so reaching a
// non-sync effect here is a compiler bug and is treated as a no-op, not a
// silent pass.
func ExecuteCommandEffects(effects []ActionEffectCap, req *ActionRequest, exec ServiceExecutor) error {
	for _, eff := range effects {
		if eff.Accumulate != nil {
			// The accumulate variant has no service to invoke and never rides
			// a command (CAP-006, RFC-0021 §13 Q1); the transition path is
			// what lowers it, not this executor.
			continue
		}
		if eff.Mode != "" && eff.Mode != "sync" {
			// Out of scope this round; the declaration layer rejected it.
			continue
		}
		if err := exec(eff.Service, req); err != nil {
			return err
		}
	}
	return nil
}

// ActionOutcome is the unified endpoint's full verdict for one action: the
// ring result, whether the transaction committed, and — on an effect
// failure — the passthrough service code.
type ActionOutcome struct {
	Gate        GateResult
	Committed   bool
	ServiceCode string
	ServiceHTTP int
}

// RunAction orchestrates the full unified endpoint semantics for one action
// inside one local transaction (RFC-0020 §11 + §13):
//
//  1. evaluate the six rings in fixed order (short-circuit); on any ring
//     failure the transaction (if any) is rolled back and the failure is
//     returned — the gate never reaches the effects.
//  2. if the action carries sync effects, run them inside the transaction;
//     a service error rolls the transaction back and returns the service
//     code (passthrough).
//  3. otherwise commit.
//
// tx may be nil for actions with no effects (read/create/update/delete whose
// primary change the framework persists outside this gate); in that case
// Commit/Rollback are skipped and Committed reports whether the gate passed.
func RunAction(contract *ActionGateContract, req *ActionRequest, tx Transaction, exec ServiceExecutor, rings [6]RingFunc) ActionOutcome {
	res := EvaluateActionGate(contract, req, rings)
	if !res.Passed {
		if tx != nil {
			_ = tx.Rollback()
		}
		return ActionOutcome{Gate: res, Committed: false}
	}
	if len(contract.Effects) == 0 {
		if tx != nil {
			if err := tx.Commit(); err != nil {
				return ActionOutcome{Gate: res, Committed: false}
			}
		}
		return ActionOutcome{Gate: res, Committed: true}
	}
	if err := ExecuteCommandEffects(contract.Effects, req, exec); err != nil {
		if tx != nil {
			_ = tx.Rollback()
		}
		var se *ServiceError
		if errors.As(err, &se) {
			return ActionOutcome{Gate: res, Committed: false, ServiceCode: se.Code, ServiceHTTP: se.HTTP}
		}
		return ActionOutcome{Gate: res, Committed: false, ServiceCode: "service_error", ServiceHTTP: 422}
	}
	if tx != nil {
		if err := tx.Commit(); err != nil {
			return ActionOutcome{Gate: res, Committed: false}
		}
	}
	return ActionOutcome{Gate: res, Committed: true}
}

// NewActionGateContract adapts a CapIR action contract into the gate-facing
// view (RFC-0020 §4.1). The CapIR contract is the single source; this is a
// read-only projection of the facts the six rings consume.
func NewActionGateContract(c *capir.ActionContract) *ActionGateContract {
	g := &ActionGateContract{
		ID:      c.ID,
		Name:    c.Name,
		Kind:    c.Kind,
		Effects: make([]ActionEffectCap, 0, len(c.Effects)),
	}
	for _, e := range c.Effects {
		cap := ActionEffectCap{Service: e.Service, Mode: e.Mode}
		if e.Accumulate != nil {
			cap.Accumulate = &ActionAccumulateCap{
				TargetEntity: e.Accumulate.TargetEntity,
				TargetField:  e.Accumulate.TargetField,
				Via:          e.Accumulate.Via,
				Op:           e.Accumulate.Op,
				ValueField:   e.Accumulate.ValueField,
			}
		}
		g.Effects = append(g.Effects, cap)
	}
	if a := c.Authorization; a != nil {
		g.Authorization = &ActionAuthorizationRef{
			Roles:         append([]string(nil), a.Roles...),
			Ownership:     a.Ownership,
			FieldSecurity: a.FieldSecurity,
		}
	}
	if t := c.Transition; t != nil {
		tg := &ActionTransitionGate{Field: t.Field}
		for _, cs := range t.Cases {
			tg.Cases = append(tg.Cases, ActionCaseGate{From: cs.From, To: cs.To, Guard: cs.Guard})
		}
		g.Transition = tg
	}
	for _, p := range c.Preconditions {
		g.Preconditions = append(g.Preconditions, ActionPreconditionGate{
			Name: p.Name, Form: p.Form, Field: p.Field, Op: p.Op,
			Values:     append([]string(nil), p.Values...),
			Expression: p.Expression, Message: p.Message,
		})
	}
	for _, gd := range c.Guards {
		g.Guards = append(g.Guards, ActionGuardClauseGate{Kind: gd.Kind, Expression: gd.Expression})
	}
	return g
}
