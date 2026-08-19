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

type approvalParams struct {
	When             string `yaml:"when" json:"when"`
	ApproverRole     string `yaml:"approver_role" json:"approver_role"`
	FreezeOnSubmit   *bool  `yaml:"freeze_on_submit" json:"freeze_on_submit"`
	ExcludeInitiator bool   `yaml:"exclude_initiator" json:"exclude_initiator"`
	OnApprove        string `yaml:"on_approve" json:"on_approve"`
	OnReject         string `yaml:"on_reject" json:"on_reject"`
	PendingState     string `yaml:"pending_state" json:"pending_state"`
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

func approvalDiagnostic(entity, code, message string) error {
	return &diagnostic.Error{Diagnostics: []diagnostic.Diagnostic{{
		Code:     code,
		Severity: diagnostic.SeverityError,
		Message:  fmt.Sprintf("entity %s: %s", entity, message),
		Source:   &trace.SourceRef{Pattern: "approval"},
	}}}
}

// decodeApprovalParams decodes the instance params and enforces the three
// required params of the Level 2 core contract (docs/patterns/approval.md
// §参数决议): when, approver_role, freeze_on_submit. Omission -> PAT-002.
func decodeApprovalParams(entity string, params map[string]any) (approvalParams, error) {
	var cfg approvalParams
	if err := decodeParams("approval", params, &cfg); err != nil {
		return approvalParams{}, err
	}
	if cfg.When == "" || cfg.ApproverRole == "" || cfg.FreezeOnSubmit == nil {
		return approvalParams{}, approvalDiagnostic(entity, "PAT-002",
			"approval requires when, approver_role, and freeze_on_submit")
	}
	return cfg, nil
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
	// Explicit on_approve / on_reject MUST correspond to an existing lifecycle
	// transition action; explicit pending_state MUST be a lifecycle state.
	if cfg.OnApprove != "" && !view.actions[cfg.OnApprove] {
		return capir.EntityCapabilities{}, approvalDiagnostic(ctx.Entity.Name, "PAT-002",
			fmt.Sprintf("on_approve %q is not a lifecycle transition action", cfg.OnApprove))
	}
	if cfg.OnReject != "" && !view.actions[cfg.OnReject] {
		return capir.EntityCapabilities{}, approvalDiagnostic(ctx.Entity.Name, "PAT-002",
			fmt.Sprintf("on_reject %q is not a lifecycle transition action", cfg.OnReject))
	}
	if cfg.PendingState != "" && !view.states[cfg.PendingState] {
		return capir.EntityCapabilities{}, approvalDiagnostic(ctx.Entity.Name, "PAT-002",
			fmt.Sprintf("pending_state %q is not a lifecycle state", cfg.PendingState))
	}
	// No capability fragment: approval only adds an interaction, never a capability.
	return capir.EntityCapabilities{Entity: ctx.Entity.Name}, nil
}

func (ApprovalPattern) Requires() []string { return []string{"lifecycle"} }

// Interactions declares the submit freeze: only when freeze_on_submit is true.
// The guard denies bare update while the record sits in the pending state;
// approve/reject remain unguarded. Field name and pending state are derived
// from the host lifecycle (pending_state defaults to pending_approval when it
// is a declared state).
func (ApprovalPattern) Interactions(ctx ExpandContext) ([]InteractionRule, error) {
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
	return []InteractionRule{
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
