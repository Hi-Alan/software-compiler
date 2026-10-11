package capir

import "github.com/Alan/SoftwareCompiler/internal/trace"

// ActionContract is the derived, read-only canonical view of one action
// (RFC-0020 §4.1, S5b-B). The Pattern declarations (crud params, lifecycle
// transitions, import-export, the application-level actions block) are the
// authoring main view; this contract is what Normalize derives from them —
// never written directly. Field set per RFC-0020 §4.1's table; idempotency,
// returns, and status are deliberately absent (postponed halves have no
// consumer, so no field).
//
// Derivation order and determinism (RFC-0020 §4.4): contracts are sorted by
// (subject, name); two declarations of the same semantics in different
// orders must produce byte-identical output.
type ActionContract struct {
	ID      string `yaml:"id"`      // <app>.<entity>.<name>, lowercase entity (no random UUIDs)
	Name    string `yaml:"name"`    // bare symbol ^[a-z][a-z0-9_]*$
	Subject string `yaml:"subject"` // host entity (PascalCase as declared)
	// Kind is the 8-value closed set {list, get, create, update, delete,
	// command, export, transition} (RFC-0020 §4.1).
	Kind string `yaml:"kind"`
	// Bindings is the call-site parameter binding list; From is the closed
	// set {path, body, subject, selection}. Row-addressed verbs default to
	// {param: id, from: path}; create/update ride the L1 write projection
	// (from: body, B-3); declared commands carry their declared bindings.
	Bindings []ActionBindingCap `yaml:"bindings,omitempty"`
	// WriteProjection is the action's body face (RFC-0020 §7: the input
	// contract is the DP L1 write projection). create/update carry the full
	// writable field set — a field absent from this list is "not editable
	// through this action": a request body that carries it fails the
	// parameters_valid ring (422), it is not a guard. Transitions narrow
	// per case through the lifecycle field rules (see
	// ActionTransitionCase.Editable).
	WriteProjection []string `yaml:"write_projection,omitempty"`
	// Preconditions are the kernel Constraint kind: precondition entries
	// whose on: names this action (RFC-0020 §6). The two forms are
	// mutually exclusive per constraint.
	Preconditions []ActionPrecondition `yaml:"preconditions,omitempty"`
	// Authorization is a derived reference (never a copy of the matrices):
	// the rbac roles whose grants name this action, whether the ownership
	// axis covers it, and whether field-security trims the write face.
	// The single source of truth stays the rbac pattern (RFC-0020 §4.1).
	Authorization *ActionAuthorizationRef `yaml:"authorization,omitempty"`
	// Transition carries the normalized cases when Kind == transition
	// (RFC-0020 §4.1: the lifecycle guard is normalized into the cases).
	Transition *ActionTransition `yaml:"transition,omitempty"`
	// Guards is the conjoined guard set for the action_guards ring: the
	// CEL guards (the pattern layer's ActionGuard, now consumed here) plus
	// the two structured families (terminal_state_deny, ownership_deny)
	// derived from Lifecycle / Permissions.
	Guards []ActionGuardClause `yaml:"guards,omitempty"`
	// Transaction is fixed to sync this round: effects commit in the same
	// local transaction as the primary change (RFC-0020 §11; async is a
	// postponed half).
	Transaction string            `yaml:"transaction"`
	Effects     []ActionEffectCap `yaml:"effects,omitempty"`
	// Errors are the service error codes of the referenced services,
	// passed through for the contract view and the T2 failure paths.
	Errors []ServiceErrorCap `yaml:"errors,omitempty"`
	Source *trace.SourceRef  `yaml:"source,omitempty"`
}

// ActionBindingCap is one call-site parameter binding (RFC-0020 §4.1).
type ActionBindingCap struct {
	Param string `yaml:"param"`
	From  string `yaml:"from"` // {path, body, subject, selection}
	Field string `yaml:"field,omitempty"`
}

// ActionPrecondition is one precondition attached to an action via the
// kernel Constraint's on: qualifier (RFC-0020 §6). Form is "predicate" (the
// projectable closed-set form) or "expression" (CEL, server-side only).
type ActionPrecondition struct {
	Name   string   `yaml:"name,omitempty"`
	Form   string   `yaml:"form"` // predicate | expression
	Field  string   `yaml:"field,omitempty"`
	Op     string   `yaml:"op,omitempty"`
	Values []string `yaml:"values,omitempty"`
	// Expression is set when Form == expression (CEL, executes server-side
	// only; EXPR-PROJ-002 announced the degraded projection at the BIR
	// layer already).
	Expression string `yaml:"expression,omitempty"`
	Message    string `yaml:"message"`
}

// ActionAuthorizationRef is the derived authorization reference view
// (RFC-0020 §4.1: "derived reference", not a copy of the grant matrices).
type ActionAuthorizationRef struct {
	// Roles lists the rbac roles whose ActionGrant names this action
	// (sorted; empty means no role grants it — the runtime authorization
	// ring denies everyone).
	Roles []string `yaml:"roles,omitempty"`
	// Ownership is true when the action name appears in the ownership
	// pattern's ownership_actions list.
	Ownership bool `yaml:"ownership,omitempty"`
	// FieldSecurity is true when the host declares writable_by trims that
	// intersect this action's write face (field-security pattern).
	FieldSecurity bool `yaml:"field_security,omitempty"`
}

// ActionTransition carries the normalized transition topology for a
// kind == transition contract (RFC-0020 §4.1).
type ActionTransition struct {
	Field string                 `yaml:"field"`
	Cases []ActionTransitionCase `yaml:"cases"`
}

// ActionTransitionCase is one normalized (from, to) edge with its optional
// CEL edge guard (the lifecycle transition guard, normalized in place).
// Editable is the case's body face (B-3, RFC-0020 §7): the L1 write
// projection intersected with the lifecycle field_rules of the case's
// from state. Nil means nothing is writable through this case (a pure
// state change); an undeclared from state narrows nothing and yields the
// full L1 face, so nil is never ambiguous with "un-narrowed".
type ActionTransitionCase struct {
	From     string   `yaml:"from"`
	To       string   `yaml:"to"`
	Guard    string   `yaml:"guard,omitempty"`
	Editable []string `yaml:"editable,omitempty"`
}

// ActionGuardClause is one conjunct of the action_guards ring (RFC-0020
// §11 ring 5). Kind is "cel" (a pattern-layer ActionGuard expression),
// "terminal_state_deny" (the lifecycle terminal CRUD denial), or
// "ownership_deny" (the ownership-field write denial).
type ActionGuardClause struct {
	Kind       string           `yaml:"kind"` // cel | terminal_state_deny | ownership_deny
	Expression string           `yaml:"expression,omitempty"`
	Source     *trace.SourceRef `yaml:"source,omitempty"`
}

// ActionEffectCap is one effect claim of an action. The element is a
// discriminated union (RFC-0021 §3): the service variant (RFC-0020 §4.1;
// Mode is the closed set {sync}) or the accumulate variant (RFC-0021: a
// cross-record increment in the same transaction).
type ActionEffectCap struct {
	Service string `yaml:"service,omitempty"`
	Mode    string `yaml:"mode,omitempty"` // "" = sync
	// Accumulate is set on the accumulate variant (RFC-0021 §3). The names
	// here are logical (the declaration names); the target spells physical
	// columns at render, from the Target IR.
	Accumulate *ActionAccumulateCap `yaml:"accumulate,omitempty"`
}

// ActionAccumulateCap is the accumulate variant of an action effect
// (RFC-0021 §3). TargetEntity/TargetField name the record and field the
// increment lands on; Via is the host reference that addresses the target
// record; Op is the operator ({add} this round); ValueField is the host
// field the increment comes from.
type ActionAccumulateCap struct {
	TargetEntity string `yaml:"target_entity"`
	TargetField  string `yaml:"target_field"`
	Via          string `yaml:"via"`
	Op           string `yaml:"op"`
	ValueField   string `yaml:"value_field"`
}

// ActionContractKinds is the 8-value kind closed set (RFC-0020 §4.1). Each
// value changes the derived product (endpoint face, wire shape, or both),
// which is what the closed-set coverage discipline requires.
var ActionContractKinds = map[string]bool{
	"list": true, "get": true, "create": true, "update": true, "delete": true,
	"command": true, "export": true, "transition": true,
}

// ActionBindingSources is the closed set of binding provenance
// (RFC-0020 §4.1: sc-mini's from: input|row|selection superset — row split
// into path and body, subject added as the principal injection point).
var ActionBindingSources = map[string]bool{
	"path": true, "body": true, "subject": true, "selection": true,
}
