package pattern

import (
	"fmt"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/trace"
)

// ApprovalPattern declares conditional human review on top of lifecycle: an
// entry predicate (when), a flat approver role, and an optional submit freeze.
// It declares NO capability of its own. When freeze_on_submit is true it
// contributes a non-monotonic interaction rule applied after merge (see
// interaction.go). The guarded field name and the pending state are derived
// from the host's lifecycle params — nothing is hardcoded.
type ApprovalPattern struct{}

func (ApprovalPattern) Name() string { return "approval" }

// ---------------------------------------------------------------------------
// Config structs — aligned with registry/approval.yaml params block
// ---------------------------------------------------------------------------

// ApproverRef encodes a discriminated union approver from the registry:
//   kind="role"     → role is the global role name (flat L2 routing)
//   kind="user_field" → field is a record-level user path (e.g. "owner.manager_id")
type ApproverRef struct {
	Kind  string `json:"kind"`        // "role" | "user_field"
	Role  string `json:"role,omitempty"`
	Field string `json:"field,omitempty"`
}

// BypassToConfig specifies the target state and lifecycle action when the
// approval's when predicate evaluates to false.
type BypassToConfig struct {
	State  string `json:"state"`
	Action string `json:"action"`
}

// StepConfig describes one step in a sequential multi-step approval chain.
type StepConfig struct {
	StepNumber int          `json:"step_number"`
	Approver   *ApproverRef `json:"approver,omitempty"`
	SkipWhen   string       `json:"skip_when,omitempty"` // CEL expression for per-step skip condition
}

// approvalParams mirrors the full registry params block (approval.yaml §params).
type approvalParams struct {
	When             string           `json:"when"`
	Approver         *ApproverRef     `json:"approver,omitempty"`
	EntryAction      string           `json:"entry_action,omitempty"`
	BypassTo         *BypassToConfig  `json:"bypass_to,omitempty"`
	FreezeOnSubmit   *bool            `json:"freeze_on_submit"`
	ExcludeInitiator bool             `json:"exclude_initiator,omitempty"`
	OnApprove        string           `json:"on_approve,omitempty"`
	OnReject         string           `json:"on_reject,omitempty"`
	OnRecall         string           `json:"on_recall,omitempty"`
	PendingState     string           `json:"pending_state,omitempty"`
	Steps            []StepConfig     `json:"steps,omitempty"`
}

// lifecycleView is the resolved view of the host's lifecycle params that
// approval needs: the state field name, the state set, and the declared
// transition actions.
type lifecycleView struct {
	field   string
	states  map[string]bool
	actions map[string]bool
}

func resolveLifecycleView(ctx ExpandContext) (lifecycleView, error) {
	for _, ref := range ctx.Patterns {
		if ref.Name != "lifecycle" {
			continue
		}
		var cfg lifecycleConfig
		if err := decodeParams("lifecycle", ref.Params, &cfg); err != nil {
			return lifecycleView{}, approvalDiagnostic(ctx.Entity.Name, "PAT-003",
				fmt.Sprintf("approval cannot resolve host lifecycle params: %v", err))
		}
		view := lifecycleView{field: cfg.Field, states: map[string]bool{}, actions: map[string]bool{}}
		for _, state := range cfg.States {
			view.states[state] = true
		}
		for _, tr := range cfg.Transitions {
			view.actions[tr.Action] = true
		}
		if view.field == "" || len(view.states) == 0 {
			return lifecycleView{}, approvalDiagnostic(ctx.Entity.Name, "PAT-003",
				"approval requires host lifecycle to declare field and states")
		}
		return view, nil
	}
	return lifecycleView{}, approvalDiagnostic(ctx.Entity.Name, "PAT-003",
		"approval requires a host lifecycle")
}

// siblingFieldRules looks up the resolved field_rules from the host's lifecycle
// sibling pattern. Returns (rules, true) when found, or (nil, false) otherwise.
func siblingFieldRules(ctx ExpandContext) (map[string]capir.LifecycleStateFieldRules, bool) {
	for _, ref := range ctx.Patterns {
		if ref.Name != "lifecycle" {
			continue
		}
		var cfg lifecycleConfig
		if err := decodeParams("lifecycle", ref.Params, &cfg); err != nil {
			continue
		}
		if len(cfg.FieldRules) > 0 {
			return cfg.FieldRules, true
		}
	}
	return nil, false
}

// computeFreezeRules derives frozen fields from lifecycle.field_rules for states whose
// editable list is empty — those states are fully frozen. When freeze_on_submit=false or
// no field_rules exist, returns nil.
func computeFreezeRules(freezeOnSubmit *bool, entityFields []HostField, rules map[string]capir.LifecycleStateFieldRules) map[string][]string {
	if freezeOnSubmit == nil || !*freezeOnSubmit {
		return nil
	}
	if len(rules) == 0 || len(entityFields) == 0 {
		return nil
	}
	freezeRules := make(map[string][]string)
	for state, fieldRules := range rules {
		if len(fieldRules.Editable) != 0 {
			continue // this state has editable fields → not frozen
		}
		// Empty editable means ALL fields are frozen in this state.
		frozenFields := make([]string, len(entityFields))
		for i, f := range entityFields {
			frozenFields[i] = f.Name
		}
		freezeRules[state] = frozenFields
	}
	if len(freezeRules) == 0 {
		return nil
	}
	return freezeRules
}

func approvalDiagnostic(entity, code, message string) error {
	return &diagnostic.Error{Diagnostics: []diagnostic.Diagnostic{{
		Code:     code,
		Severity: diagnostic.SeverityError,
		Message:  fmt.Sprintf("entity %s: %s", entity, message),
		Source:   &trace.SourceRef{Pattern: "approval"},
	}}}
}

// decodeApprovalParams decodes the instance params and validates against the
// registry/approval.yaml param requirements:
//
// Required: freeze_on_submit (non-nil), approver OR steps (mutual exclusion).
// Steps validation emits PAT-004 for step_number / approver violations.
// BypassTo validation emits PAT-002 when present but incomplete.
func decodeApprovalParams(entity string, params map[string]any) (approvalParams, error) {
	var cfg approvalParams
	if err := decodeParams("approval", params, &cfg); err != nil {
		return approvalParams{}, err
	}

	// ── freeze_on_submit: mandatory ──────────────────────────────────────────
	if cfg.FreezeOnSubmit == nil {
		return approvalParams{}, approvalDiagnostic(entity, "PAT-002",
			"approval requires freeze_on_submit")
	}

	// ── approver vs steps: mutual exclusion ──────────────────────────────────
	hasSteps := len(cfg.Steps) > 0
	hasApprover := cfg.Approver != nil

	if hasSteps && hasApprover {
		return approvalParams{}, approvalDiagnostic(entity, "PAT-002",
			"approval: 'approver' and 'steps' are mutually exclusive (use one or the other)")
	}
	if !hasSteps && !hasApprover {
		return approvalParams{}, approvalDiagnostic(entity, "PAT-002",
			"approval requires approver (when steps is absent)")
	}

	// ── step validation (PAT-004) ────────────────────────────────────────────
	if hasSteps {
		prevNum := 0
		for i, s := range cfg.Steps {
			if s.StepNumber <= 0 {
				return approvalParams{}, approvalDiagnostic(entity, "PAT-004",
					fmt.Sprintf("step[%d].step_number must be a positive integer (got %d)", i, s.StepNumber))
			}
			if s.StepNumber <= prevNum {
				return approvalParams{}, approvalDiagnostic(entity, "PAT-004",
					fmt.Sprintf("step[%d].step_number %d is not strictly greater than previous step number %d",
						i, s.StepNumber, prevNum))
			}
			prevNum = s.StepNumber

			if s.Approver == nil {
				return approvalParams{}, approvalDiagnostic(entity, "PAT-004",
					fmt.Sprintf("step[%d] requires a non-nil approver", i))
			}
			switch s.Approver.Kind {
			case "role":
				if s.Approver.Role == "" {
					return approvalParams{}, approvalDiagnostic(entity, "PAT-004",
						fmt.Sprintf("step[%d].kind=role requires non-empty role", i))
				}
			case "user_field":
				if s.Approver.Field == "" {
					return approvalParams{}, approvalDiagnostic(entity, "PAT-004",
						fmt.Sprintf("step[%d].kind=user_field requires non-empty field", i))
				}
			default:
				return approvalParams{}, approvalDiagnostic(entity, "PAT-004",
					fmt.Sprintf("step[%d].approver.kind must be 'role' or 'user_field', got %q", i, s.Approver.Kind))
			}
		}
	}

	// ── top-level approver validation (PAT-002) ─────────────────────────────
	if hasApprover {
		switch cfg.Approver.Kind {
		case "role":
			if cfg.Approver.Role == "" {
				return approvalParams{}, approvalDiagnostic(entity, "PAT-002",
					"approver.kind=role requires non-empty role")
			}
		case "user_field":
			if cfg.Approver.Field == "" {
				return approvalParams{}, approvalDiagnostic(entity, "PAT-002",
					"approver.kind=user_field requires non-empty field")
			}
		default:
			return approvalParams{}, approvalDiagnostic(entity, "PAT-002",
				fmt.Sprintf("approver.kind must be 'role' or 'user_field', got %q", cfg.Approver.Kind))
		}
	}

	// ── bypass_to validation (PAT-002) ───────────────────────────────────────
	if cfg.BypassTo != nil {
		if cfg.BypassTo.State == "" || cfg.BypassTo.Action == "" {
			return approvalParams{}, approvalDiagnostic(entity, "PAT-002",
				"bypass_to requires both state and action")
		}
	}

	return cfg, nil
}

// ── pre/post validation hooks called from Expand() after lifecycle resolution ─

// validatePreLifecycle checks params that don't depend on the host lifecycle.
func (cfg approvalParams) validatePreLifecycle(entity string) error {
	// No extra work needed — decodeApprovalParams already covered above.
	return nil
}

// validatePostLifecycle checks params against resolved lifecycle action/state sets.
func (cfg approvalParams) validatePostLifecycle(entity string, view lifecycleView) error {
	if cfg.EntryAction != "" && !view.actions[cfg.EntryAction] {
		return approvalDiagnostic(entity, "PAT-002",
			fmt.Sprintf("entry_action %q is not a lifecycle transition action", cfg.EntryAction))
	}
	if cfg.OnApprove != "" && !view.actions[cfg.OnApprove] {
		return approvalDiagnostic(entity, "PAT-002",
			fmt.Sprintf("on_approve %q is not a lifecycle transition action", cfg.OnApprove))
	}
	if cfg.OnReject != "" && !view.actions[cfg.OnReject] {
		return approvalDiagnostic(entity, "PAT-002",
			fmt.Sprintf("on_reject %q is not a lifecycle transition action", cfg.OnReject))
	}
	if cfg.OnRecall != "" && !view.actions[cfg.OnRecall] {
		return approvalDiagnostic(entity, "PAT-002",
			fmt.Sprintf("on_recall %q is not a lifecycle transition action", cfg.OnRecall))
	}
	if cfg.PendingState != "" && !view.states[cfg.PendingState] {
		return approvalDiagnostic(entity, "PAT-002",
			fmt.Sprintf("pending_state %q is not a lifecycle state", cfg.PendingState))
	}
	return nil
}

// toCapIR translates the resolved config into the CapIR ApprovalCapabilities struct.
// freezeRules (optional) is populated from lifecycle.field_rules when freeze_on_submit=true:
// for each state whose editable list is empty, all entity fields are frozen in that state.
// candidateRoleNames collects role-type approvers (top-level + per-step) for downstream
// may_approve invariant composition (P4-P4: candidates ∧ rbac.grants ∧ sod_exclusion).
func (cfg approvalParams) toCapIR(freezeRules map[string][]string, candidateRoleNames []string) *capir.ApprovalCapabilities {
	out := &capir.ApprovalCapabilities{
		When:             cfg.When,
		ExcludeInitiator: cfg.ExcludeInitiator,
		FreezeRules:      freezeRules,
		CandidateRoleNames: candidateRoleNames,
		// NEW — lifecycle binding actions filled from resolved params.
		EntryAction:  cfg.EntryAction,
		OnApprove:    cfg.OnApprove,
		OnReject:     cfg.OnReject,
		OnRecall:     cfg.OnRecall,
		PendingState: cfg.PendingState,
	}

	if cfg.BypassTo != nil {
		out.BypassTo = &capir.BypassCap{
			State:  cfg.BypassTo.State,
			Action: cfg.BypassTo.Action,
		}
	}

	for _, s := range cfg.Steps {
		capStep := capir.StepCap{
			StepNumber: s.StepNumber,
			SkipWhen:   s.SkipWhen,
		}
		if s.Approver != nil {
			capStep.Approver = &capir.ApproverRefCap{
				Kind:  s.Approver.Kind,
				Role:  s.Approver.Role,
				Field: s.Approver.Field,
			}
		}
		out.Steps = append(out.Steps, capStep)
	}

	return out
}

func (ApprovalPattern) Expand(ctx ExpandContext) (capir.EntityCapabilities, error) {
	cfg, err := decodeApprovalParams(ctx.Entity.Name, ctx.Params)
	if err != nil {
		return capir.EntityCapabilities{}, err
	}

	view, err := resolveLifecycleView(ctx)
	if err != nil {
		return capir.EntityCapabilities{}, err
	}

	// Post-lifecycle validations (on_approve / on_reject / pending_state etc.)
	if err = cfg.validatePostLifecycle(ctx.Entity.Name, view); err != nil {
		return capir.EntityCapabilities{}, err
	}

	// P4-3: freeze_and_field_security_invariant conjoin
	var freezeRules map[string][]string
	if siblingFR, ok := siblingFieldRules(ctx); ok {
		freezeRules = computeFreezeRules(cfg.FreezeOnSubmit, ctx.Entity.Fields, siblingFR)
	}

	// P4-P4: collect candidate role names from approver (top-level + steps).
	var candidates []string
	if cfg.Approver != nil && cfg.Approver.Kind == "role" && cfg.Approver.Role != "" {
		candidates = append(candidates, cfg.Approver.Role)
	}
	for _, s := range cfg.Steps {
		if s.Approver != nil && s.Approver.Kind == "role" && s.Approver.Role != "" {
			candidates = append(candidates, s.Approver.Role)
		}
	}

	return capir.EntityCapabilities{
		Entity:    ctx.Entity.Name,
		Patterns:  []string{"approval"},
		Approval:  cfg.toCapIR(freezeRules, candidates),
	}, nil
}

func (ApprovalPattern) Requires() []string { return []string{"lifecycle"} }

// Interactions declares the submit freeze: only when freeze_on_submit is true.
// The guard denies bare update while the record sits in the pending state;
// approve/reject remain unguarded. Field name and pending state are derived
// from the host lifecycle (pending_state defaults to pending_approval when it
// is a declared state).
func (ApprovalPattern) Interactions(ctx ExpandContext) ([]PatternInteraction, error) {
	cfg, err := decodeApprovalParams(ctx.Entity.Name, ctx.Params)
	if err != nil {
		return nil, err
	}
	if !*cfg.FreezeOnSubmit {
		return nil, nil
	}
	view, err := resolveLifecycleView(ctx)
	if err != nil {
		return nil, err
	}
	pending := cfg.PendingState
	if pending == "" && view.states["pending_approval"] {
		pending = "pending_approval"
	}
	if pending == "" || !view.states[pending] {
		return nil, approvalDiagnostic(ctx.Entity.Name, "PAT-002",
			"approval freeze requires a resolvable pending state (default pending_approval, or explicit pending_state)")
	}
	return []PatternInteraction{
		{
			ID:     "approval.freeze-update",
			On:     InteractionTarget{Capability: "endpoint", Action: "update"},
			Kind:   "add_guard",
			Guard: capir.ActionGuard{
				Action:     "update",
				Expression: fmt.Sprintf("%s != '%s'", view.field, pending),
				Source:     &trace.SourceRef{Pattern: "approval"},
			},
			Source: &trace.SourceRef{Pattern: "approval"},
		},
	}, nil
}
