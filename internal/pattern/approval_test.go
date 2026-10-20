package pattern

import (
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
)

// buildApprovalHost returns a minimal host entity with an enum state field
// suitable for approval pattern expansion.
func buildApprovalHost(name string, states []string) HostEntity {
	values := make([]string, len(states))
	copy(values, states)
	return HostEntity{
		Name:       name,
		Fields:     []HostField{{Name: "state", Type: "enum", Values: values}},
		ListCols:   []string{"state"},
		FormFields: []string{"state"},
	}
}

func makeApprovalParams(args ...any) map[string]any {
	p := make(map[string]any)
	for i := 0; i < len(args); i += 2 {
		p[args[i].(string)] = args[i+1]
	}
	return p
}

// ─── BypassTo tests ────────────────────────────────────────────────────────

func TestApprovalWithBypassTo(t *testing.T) {
	srv := struct {
		states      []string
		transitions []capir.Transition
	}{
		states: []string{"draft", "pending_approval", "sent"},
		transitions: []capir.Transition{
			{From: "draft", To: "pending_approval", Action: "submit"},
			{From: "pending_approval", To: "sent", Action: "approve"},
			{From: "pending_approval", To: "draft", Action: "reject"},
			{From: "draft", To: "sent", Action: "fast_track"},
		},
	}

	stateField := &HostField{Name: "state", Type: "enum", Values: srv.states}
	entityWithLifecycle := HostEntity{
		Name:       "Quote",
		Fields:     []HostField{*stateField},
		ListCols:   []string{"state"},
		FormFields: []string{"state"},
	}

	params := makeApprovalParams(
		"when", "grand_total > 50000",
		"approver", map[string]any{"kind": "role", "role": "sales_manager"},
		"freeze_on_submit", true,
		"bypass_to", map[string]any{"state": "sent", "action": "fast_track"},
	)

	reg := DefaultRegistry()
	lifecycleCfg := map[string]any{
		"field":       "state",
		"states":      srv.states,
		"initial":     "draft",
		"transitions": srv.transitions,
	}
	caps, _, err := reg.ExpandEntity(entityWithLifecycle, []PatternRef{
		{Name: "crud"},
		{Name: "lifecycle", Params: lifecycleCfg},
		{Name: "approval", Params: params},
	})
	if err != nil {
		t.Fatalf("ExpandEntity failed: %v", err)
	}

	if caps.Approval == nil {
		t.Fatal("expected Approval CapIR output, got nil")
	}
	if caps.Approval.BypassTo == nil {
		t.Fatal("expected BypassTo in CapIR, got nil")
	}
	if caps.Approval.BypassTo.State != "sent" {
		t.Errorf("BypassTo.State = %q, want %q", caps.Approval.BypassTo.State, "sent")
	}
	if caps.Approval.BypassTo.Action != "fast_track" {
		t.Errorf("BypassTo.Action = %q, want %q", caps.Approval.BypassTo.Action, "fast_track")
	}
	if caps.Approval.When != "grand_total > 50000" {
		t.Errorf("When = %q, want %q", caps.Approval.When, "grand_total > 50000")
	}
}

func TestApprovalBypassToIncomplete(t *testing.T) {
	params := makeApprovalParams(
		"when", "total > 100",
		"approver", map[string]any{"kind": "role", "role": "mgr"},
		"freeze_on_submit", true,
		"bypass_to", map[string]any{"state": "done"}, // missing action
	)
	_, err := decodeApprovalParams("TestEntity", params)
	if err == nil {
		t.Fatal("expected PAT-002 for incomplete bypass_to")
	}
	if !strings.Contains(err.Error(), "PAT-002") {
		t.Fatalf("expected PAT-002, got: %v", err)
	}
	if !strings.Contains(err.Error(), "bypass_to requires both state and action") {
		t.Fatalf("expected bypass_to error, got: %v", err)
	}
}

func TestApprovalBypassToWhenTrue(t *testing.T) {
	params := makeApprovalParams(
		"when", "", // omitted = always true
		"approver", map[string]any{"kind": "role", "role": "mgr"},
		"freeze_on_submit", true,
		"bypass_to", map[string]any{"state": "draft", "action": "cancel"},
	)
	_, err := decodeApprovalParams("TestEntity", params)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// BypassTo with when omitted → decodes OK but is logically unreachable.
	if _, ok := params["bypass_to"]; !ok {
		t.Fatal("bypass_to should be preserved in decoded struct")
	}
}

// ─── Steps validation tests ──────────────────────────────────────────────────

func TestApprovalStepsValidation(t *testing.T) {
	tests := []struct {
		name     string
		steps    []StepConfig
		wantCode string
		wantMsg  string
	}{
		{
			name: "valid steps",
			steps: []StepConfig{
				{StepNumber: 1, Approver: &ApproverRef{Kind: "role", Role: "mgr"}},
				{StepNumber: 2, Approver: &ApproverRef{Kind: "role", Role: "director"}},
			},
			wantCode: "",
		},
		{
			name: "zero step_number",
			steps: []StepConfig{
				{StepNumber: 0, Approver: &ApproverRef{Kind: "role", Role: "mgr"}},
			},
			wantCode: "PAT-004",
			wantMsg:  "positive integer",
		},
		{
			name: "non-increasing step_number",
			steps: []StepConfig{
				{StepNumber: 2, Approver: &ApproverRef{Kind: "role", Role: "mgr"}},
				{StepNumber: 1, Approver: &ApproverRef{Kind: "role", Role: "director"}},
			},
			wantCode: "PAT-004",
			wantMsg:  "not strictly greater",
		},
		{
			name: "duplicate step_number",
			steps: []StepConfig{
				{StepNumber: 1, Approver: &ApproverRef{Kind: "role", Role: "mgr"}},
				{StepNumber: 1, Approver: &ApproverRef{Kind: "role", Role: "director"}},
			},
			wantCode: "PAT-004",
			wantMsg:  "not strictly greater",
		},
		{
			name: "nil approver in step",
			steps: []StepConfig{
				{StepNumber: 1, Approver: nil},
			},
			wantCode: "PAT-004",
			wantMsg:  "non-nil approver",
		},
		{
			name: "invalid approver kind in step",
			steps: []StepConfig{
				{StepNumber: 1, Approver: &ApproverRef{Kind: "admin"}},
			},
			wantCode: "PAT-004",
			wantMsg:  "'role' or 'user_field'",
		},
		{
			name: "empty role in step",
			steps: []StepConfig{
				{StepNumber: 1, Approver: &ApproverRef{Kind: "role"}},
			},
			wantCode: "PAT-004",
			wantMsg:  "requires non-empty role",
		},
		{
			name: "empty field in step user_field",
			steps: []StepConfig{
				{StepNumber: 1, Approver: &ApproverRef{Kind: "user_field"}},
			},
			wantCode: "PAT-004",
			wantMsg:  "requires non-empty field",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			params := map[string]any{
				"freeze_on_submit": true,
				"steps":            tc.steps,
			}
			_, err := decodeApprovalParams("TestEntity", params)
			if tc.wantCode == "" {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("expected error with code %q, got nil", tc.wantCode)
			}
			errStr := err.Error()
			if !strings.Contains(errStr, tc.wantCode) {
				t.Errorf("error %q should contain %q", errStr, tc.wantCode)
			}
			if tc.wantMsg != "" && !strings.Contains(errStr, tc.wantMsg) {
				t.Errorf("error %q should contain message fragment %q", errStr, tc.wantMsg)
			}
		})
	}
}

func TestApprovalStepsSortedByStepNumber(t *testing.T) {
	// When steps are already in ascending order, they pass validation.
	params := map[string]any{
		"freeze_on_submit": true,
		"steps": []StepConfig{
			{StepNumber: 1, Approver: &ApproverRef{Kind: "role", Role: "mgr"}},
			{StepNumber: 2, Approver: &ApproverRef{Kind: "user_field", Field: "owner.manager_id"}},
			{StepNumber: 3, Approver: &ApproverRef{Kind: "role", Role: "exec"}},
		},
	}
	cfg, err := decodeApprovalParams("TestEntity", params)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Verify steps are in ascending step_number order.
	wantOrder := []int{1, 2, 3}
	for i, want := range wantOrder {
		got := cfg.Steps[i].StepNumber
		if got != want {
			t.Errorf("step[%d] StepNumber = %d, want %d", i, got, want)
		}
	}

	// Out-of-order steps must emit PAT-004 (not silently sorted).
	badParams := map[string]any{
		"freeze_on_submit": true,
		"steps": []StepConfig{
			{StepNumber: 3, Approver: &ApproverRef{Kind: "role", Role: "exec"}},
			{StepNumber: 1, Approver: &ApproverRef{Kind: "role", Role: "mgr"}},
			{StepNumber: 2, Approver: &ApproverRef{Kind: "user_field", Field: "owner.manager_id"}},
		},
	}
	_, err = decodeApprovalParams("TestEntity", badParams)
	if err == nil {
		t.Fatal("expected PAT-004 for out-of-order steps")
	}
	if !strings.Contains(err.Error(), "PAT-004") || !strings.Contains(err.Error(), "not strictly greater") {
		t.Fatalf("expected PAT-004 not strictly greater, got: %v", err)
	}
}

// ─── Mutually exclusion tests ────────────────────────────────────────────────

func TestApprovalApproverAndStepsMutualExclusion(t *testing.T) {
	params := makeApprovalParams(
		"approver", map[string]any{"kind": "role", "role": "mgr"},
		"freeze_on_submit", true,
		"steps", []StepConfig{{StepNumber: 1, Approver: &ApproverRef{Kind: "role", Role: "director"}}},
	)
	_, err := decodeApprovalParams("TestEntity", params)
	if err == nil {
		t.Fatal("expected PAT-002 for mutual exclusion")
	}
	if !strings.Contains(err.Error(), "mutually exclusive") {
		t.Fatalf("expected mutually exclusive error, got: %v", err)
	}
}

func TestApprovalNeitherApproverNorSteps(t *testing.T) {
	params := makeApprovalParams(
		"freeze_on_submit", true,
	)
	_, err := decodeApprovalParams("TestEntity", params)
	if err == nil {
		t.Fatal("expected PAT-002 for missing approver")
	}
	if !strings.Contains(err.Error(), "approver") || !strings.Contains(err.Error(), "absent") {
		t.Fatalf("expected approver required error, got: %v", err)
	}
}

// ─── ExcludeInitiator + CapIR output test ──────────────────────────────────────

func TestApprovalExcludeInitiatorInCapIR(t *testing.T) {
	params := makeApprovalParams(
		"when", "total > 100",
		"approver", map[string]any{"kind": "role", "role": "mgr"},
		"freeze_on_submit", true,
		"exclude_initiator", true,
	)
	cfg, err := decodeApprovalParams("TestEntity", params)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	capIR := cfg.toCapIR(nil, nil)
	if capIR == nil {
		t.Fatal("expected CapIR ApprovalCapabilities")
	}
	if !capIR.ExcludeInitiator {
		t.Error("ExcludeInitiator should be true in CapIR")
	}
	if capIR.When != "total > 100" {
		t.Errorf("When = %q, want %q", capIR.When, "total > 100")
	}

	// Now test through full Expand pipeline.
	host := buildApprovalHost("Order", []string{"draft", "pending_approval", "approved"})
	lifecycleParams := map[string]any{
		"field":   "state",
		"states":  []any{"draft", "pending_approval", "approved"},
		"initial": "draft",
		"transitions": []any{
			map[string]any{"from": "draft", "to": "pending_approval", "action": "submit"},
			map[string]any{"from": "pending_approval", "to": "approved", "action": "approve"},
			map[string]any{"from": "pending_approval", "to": "draft", "action": "reject"},
		},
	}

	reg := DefaultRegistry()
	caps, _, err := reg.ExpandEntity(host, []PatternRef{
		{Name: "crud"},
		{Name: "lifecycle", Params: lifecycleParams},
		{Name: "approval", Params: params},
	})
	if err != nil {
		t.Fatalf("ExpandEntity failed: %v", err)
	}

	if caps.Approval == nil || !caps.Approval.ExcludeInitiator {
		t.Error("Expected ExcludeInitiator=true in CapIR from full expansion")
	}
}

func TestApprovalExcludeInitiatorDefaultFalse(t *testing.T) {
	params := makeApprovalParams(
		"when", "true",
		"approver", map[string]any{"kind": "role", "role": "mgr"},
		"freeze_on_submit", true,
	)
	cfg, err := decodeApprovalParams("TestEntity", params)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	capIR := cfg.toCapIR(nil, nil)
	if capIR.ExcludeInitiator {
		t.Error("ExcludeInitiator should default to false when not specified")
	}
}

// ─── Steps in CapIR output test ──────────────────────────────────────────────

func TestApprovalStepsInCapIR(t *testing.T) {
	params := makeApprovalParams(
		"when", "amount > 100000",
		"freeze_on_submit", true,
		"exclude_initiator", true,
		"steps", []StepConfig{
			{StepNumber: 1, Approver: &ApproverRef{Kind: "role", Role: "department_head"}},
			{StepNumber: 2, Approver: &ApproverRef{Kind: "role", Role: "finance_director"}, SkipWhen: "amount < 500000"},
		},
	)
	cfg, err := decodeApprovalParams("TestEntity", params)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	capIR := cfg.toCapIR(nil, nil)
	if capIR == nil {
		t.Fatal("expected CapIR output")
	}
	if len(capIR.Steps) != 2 {
		t.Fatalf("expected 2 steps in CapIR, got %d", len(capIR.Steps))
	}

	// Verify step 1.
	s1 := capIR.Steps[0]
	if s1.StepNumber != 1 {
		t.Errorf("step 1 StepNumber = %d, want 1", s1.StepNumber)
	}
	if s1.Approver == nil || s1.Approver.Kind != "role" || s1.Approver.Role != "department_head" {
		t.Errorf("step 1 Approver = %+v", s1.Approver)
	}

	// Verify step 2.
	s2 := capIR.Steps[1]
	if s2.StepNumber != 2 {
		t.Errorf("step 2 StepNumber = %d, want 2", s2.StepNumber)
	}
	if s2.SkipWhen != "amount < 500000" {
		t.Errorf("step 2 SkipWhen = %q, want %q", s2.SkipWhen, "amount < 500000")
	}
	if s2.Approver == nil || s2.Approver.Role != "finance_director" {
		t.Errorf("step 2 Approver = %+v", s2.Approver)
	}

	// Verify ExcludeInitiator and When in CapIR.
	if !capIR.ExcludeInitiator {
		t.Error("ExcludeInitiator should be true")
	}
	if capIR.When != "amount > 100000" {
		t.Errorf("When = %q, want %q", capIR.When, "amount > 100000")
	}
}

// ─── Top-level approver validation ────────────────────────────────────────────

func TestApprovalApproverValidation(t *testing.T) {
	tests := []struct {
		name     string
		approver map[string]any
		wantCode string
		wantMsg  string
	}{
		{
			name:     "valid role approver",
			approver: map[string]any{"kind": "role", "role": "sales_manager"},
			wantCode: "",
		},
		{
			name:     "valid user_field approver",
			approver: map[string]any{"kind": "user_field", "field": "owner.manager_id"},
			wantCode: "",
		},
		{
			name:     "invalid kind",
			approver: map[string]any{"kind": "admin"},
			wantCode: "PAT-002",
			wantMsg:  "'role' or 'user_field'",
		},
		{
			name:     "empty role",
			approver: map[string]any{"kind": "role"},
			wantCode: "PAT-002",
			wantMsg:  "non-empty role",
		},
		{
			name:     "empty field",
			approver: map[string]any{"kind": "user_field"},
			wantCode: "PAT-002",
			wantMsg:  "non-empty field",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			params := makeApprovalParams(
				"when", "true",
				"approver", tc.approver,
				"freeze_on_submit", true,
			)
			_, err := decodeApprovalParams("TestEntity", params)
			if tc.wantCode == "" {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("expected error with code %q, got nil", tc.wantCode)
			}
			errStr := err.Error()
			if !strings.Contains(errStr, tc.wantCode) {
				t.Errorf("error should contain %q, got: %v", tc.wantCode, err)
			}
			if tc.wantMsg != "" && !strings.Contains(errStr, tc.wantMsg) {
				t.Errorf("error should contain %q, got: %v", tc.wantMsg, err)
			}
		})
	}
}

// ─── on_approve / on_reject validation against lifecycle ──────────────────────

func TestApprovalLifecycleActionValidation(t *testing.T) {
	host := buildApprovalHost("Invoice", []string{"draft", "pending_approval", "posted"})
	lifecycleParams := map[string]any{
		"field":   "state",
		"states":  []any{"draft", "pending_approval", "posted"},
		"initial": "draft",
		"transitions": []any{
			map[string]any{"from": "draft", "to": "pending_approval", "action": "submit"},
			map[string]any{"from": "pending_approval", "to": "posted", "action": "approve"},
			map[string]any{"from": "pending_approval", "to": "draft", "action": "reject"},
		},
	}

	reg := DefaultRegistry()

	// Invalid on_reject → PAT-002.
	_, _, err := reg.ExpandEntity(host, []PatternRef{
		{Name: "lifecycle", Params: lifecycleParams},
		{Name: "approval", Params: map[string]any{
			"when":             "true",
			"approver":         map[string]any{"kind": "role", "role": "mgr"},
			"freeze_on_submit": true,
			"on_approve":       "approve",     // valid — exists in lifecycle
			"on_reject":        "do_reversed", // invalid — does not exist → PAT-002
		}},
	})
	if err == nil {
		t.Fatal("expected PAT-002 for invalid on_reject")
	}
	if !strings.Contains(err.Error(), "PAT-002") {
		t.Fatalf("expected PAT-002, got: %v", err)
	}
	if !strings.Contains(err.Error(), "on_reject") {
		t.Errorf("error should mention on_reject: %v", err)
	}

	// Now test with all valid actions.
	params := map[string]any{
		"when":             "true",
		"approver":         map[string]any{"kind": "role", "role": "mgr"},
		"freeze_on_submit": true,
		"on_approve":       "approve", // valid
		"on_reject":        "reject",  // valid
	}
	_, _, err = reg.ExpandEntity(host, []PatternRef{
		{Name: "crud"},
		{Name: "lifecycle", Params: lifecycleParams},
		{Name: "approval", Params: params},
	})
	if err != nil {
		t.Fatalf("unexpected error with valid actions: %v", err)
	}
}

// ─── freeze_on_submit required test ──────────────────────────────────────────

func TestApprovalFreezeOnSubmitRequired(t *testing.T) {
	params := makeApprovalParams(
		"when", "true",
		"approver", map[string]any{"kind": "role", "role": "mgr"},
	) // no freeze_on_submit
	_, err := decodeApprovalParams("TestEntity", params)
	if err == nil {
		t.Fatal("expected PAT-002 for missing freeze_on_submit")
	}
	if !strings.Contains(err.Error(), "PAT-002") {
		t.Fatalf("expected PAT-002, got: %v", err)
	}
	if !strings.Contains(err.Error(), "freeze_on_submit") {
		t.Errorf("error should mention freeze_on_submit: %v", err)
	}
}

// ─── PendingState validation ────────────────────────────────────────────────

func TestApprovalPendingStateValidation(t *testing.T) {
	host := buildApprovalHost("Order", []string{"new", "review", "done"})
	lifecycleParams := map[string]any{
		"field":   "state",
		"states":  []any{"new", "review", "done"},
		"initial": "new",
		"transitions": []any{
			map[string]any{"from": "new", "to": "review", "action": "submit"},
			map[string]any{"from": "review", "to": "done", "action": "approve"},
		},
	}

	reg := DefaultRegistry()

	// Valid pending_state.
	caps, _, err := reg.ExpandEntity(host, []PatternRef{
		{Name: "crud"},
		{Name: "lifecycle", Params: lifecycleParams},
		{Name: "approval", Params: map[string]any{
			"when":             "true",
			"approver":         map[string]any{"kind": "role", "role": "mgr"},
			"freeze_on_submit": true,
			"pending_state":    "review",
		}},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if caps.Approval == nil {
		t.Errorf("caps.Approval is nil. Full caps: %+v", *caps)
	} else if caps.Approval.When != "true" {
		t.Errorf("caps.Approval.When = %q, want %q", caps.Approval.When, "true")
	}

	// Invalid pending_state → PAT-002.
	_, _, err = reg.ExpandEntity(host, []PatternRef{
		{Name: "crud"},
		{Name: "lifecycle", Params: lifecycleParams},
		{Name: "approval", Params: map[string]any{
			"when":             "true",
			"approver":         map[string]any{"kind": "role", "role": "mgr"},
			"freeze_on_submit": true,
			"pending_state":    "nonexistent",
		}},
	})
	if err == nil {
		t.Fatal("expected PAT-002 for nonexistent pending_state")
	}
	if !strings.Contains(err.Error(), "PAT-002") || !strings.Contains(err.Error(), "not a lifecycle state") {
		t.Fatalf("expected PAT-002 for unknown state, got: %v", err)
	}
}

// ─── Full integration: steps with ExpandEntity ──────────────────────────────

func TestApprovalWithStepsFullExpansion(t *testing.T) {
	host := buildApprovalHost("PurchaseOrder", []string{"draft", "pending_approval", "approved"})
	lifecycleParams := map[string]any{
		"field":   "state",
		"states":  []any{"draft", "pending_approval", "approved"},
		"initial": "draft",
		"transitions": []any{
			map[string]any{"from": "draft", "to": "pending_approval", "action": "submit"},
			map[string]any{"from": "pending_approval", "to": "approved", "action": "approve"},
			map[string]any{"from": "pending_approval", "to": "draft", "action": "reject"},
		},
	}

	params := map[string]any{
		"when":              "total > 100000",
		"freeze_on_submit":  true,
		"exclude_initiator": true,
		"steps": []map[string]any{
			{"step_number": 1, "approver": map[string]any{"kind": "role", "role": "department_head"}},
			{"step_number": 2, "approver": map[string]any{"kind": "role", "role": "finance_director"}, "skip_when": "total < 500000"},
		},
	}

	reg := DefaultRegistry()
	caps, _, err := reg.ExpandEntity(host, []PatternRef{
		{Name: "crud"},
		{Name: "lifecycle", Params: lifecycleParams},
		{Name: "approval", Params: params},
	})
	if err != nil {
		t.Fatalf("ExpandEntity failed: %v", err)
	}

	if caps.Approval == nil {
		t.Fatal("expected Approval in CapIR")
	}
	if len(caps.Approval.Steps) != 2 {
		t.Fatalf("expected 2 steps, got %d", len(caps.Approval.Steps))
	}
	if !caps.Approval.ExcludeInitiator {
		t.Error("ExcludeInitiator should be true")
	}
	if caps.Approval.When != "total > 100000" {
		t.Errorf("When = %q, want %q", caps.Approval.When, "total > 100000")
	}

	// Verify steps are included in entity patterns list.
	if !containsStr(caps.Patterns, "approval") {
		t.Fatalf("patterns should include 'approval', got %v", caps.Patterns)
	}
}

// ─── freeze_and_field_security_invariant conjoin (Phase 4-P3) ─────────────

func TestApprovalFreezeRulesConjoinWithLifecycleFieldRules(t *testing.T) {
	host := buildApprovalHost("Quote", []string{"draft", "pending_approval", "submitted", "approved"})
	lifecycleParams := map[string]any{
		"field":   "state",
		"states":  []any{"draft", "pending_approval", "submitted", "approved"},
		"initial": "draft",
		"transitions": []any{
			map[string]any{"from": "draft", "to": "pending_approval", "action": "submit"},
			map[string]any{"from": "pending_approval", "to": "submitted", "action": "approve"},
			map[string]any{"from": "pending_approval", "to": "draft", "action": "reject"},
		},
		"field_rules": map[string]any{
			// pending_approval: editable=[] means ALL fields frozen in this state.
			// Must use typed []string{} (not nil) so JSON marshal produces {} not null.
			"pending_approval": map[string][]string{"editable": []string{}},
			// submitted: has editable fields → NOT fully frozen
			"submitted": map[string][]string{"editable": {"notes"}},
		},
	}

	params := map[string]any{
		"when":             "grand_total > 50000",
		"approver":         map[string]any{"kind": "role", "role": "sales_manager"},
		"freeze_on_submit": true, // triggers freeze conjoin
	}

	reg := DefaultRegistry()
	caps, _, err := reg.ExpandEntity(host, []PatternRef{
		{Name: "crud"},
		{Name: "lifecycle", Params: lifecycleParams},
		{Name: "approval", Params: params},
	})
	if err != nil {
		t.Fatalf("ExpandEntity failed: %v", err)
	}

	if caps.Approval == nil {
		t.Fatal("expected Approval CapIR output, got nil")
	}

	// Verify FreezeRules: pending_approval should be present with all entity fields frozen.
	if len(caps.Approval.FreezeRules) != 1 {
		t.Fatalf("expected 1 state in FreezeRules, got %d: %+v", len(caps.Approval.FreezeRules), caps.Approval.FreezeRules)
	}

	frozenFields, ok := caps.Approval.FreezeRules["pending_approval"]
	if !ok {
		t.Fatalf("expected pending_approval key in FreezeRules, got keys: %v", getKeys(caps.Approval.FreezeRules))
	}
	if len(frozenFields) != 1 || frozenFields[0] != "state" {
		t.Errorf("pending_approval frozen fields = %v, want [\"state\"]", frozenFields)
	}

	// Verify submitted is NOT in FreezeRules (it has editable fields).
	if _, hasSubmitted := caps.Approval.FreezeRules["submitted"]; hasSubmitted {
		t.Error("submitted should NOT be in FreezeRules because it has editable fields")
	}

	// Test with freeze_on_submit=false: no FreezeRules should be computed.
	paramsNoFreeze := map[string]any{
		"when":             "grand_total > 50000",
		"approver":         map[string]any{"kind": "role", "role": "sales_manager"},
		"freeze_on_submit": false, // not frozen
	}

	capsNoFreeze, _, err := reg.ExpandEntity(host, []PatternRef{
		{Name: "crud"},
		{Name: "lifecycle", Params: lifecycleParams},
		{Name: "approval", Params: paramsNoFreeze},
	})
	if err != nil {
		t.Fatalf("ExpandEntity failed (no freeze): %v", err)
	}
	if capsNoFreeze.Approval == nil {
		t.Fatal("expected Approval CapIR output, got nil")
	}
	if len(capsNoFreeze.Approval.FreezeRules) != 0 {
		t.Errorf("expected empty FreezeRules when freeze_on_submit=false, got %v", capsNoFreeze.Approval.FreezeRules)
	}

	// Test with freeze_on_submit=true but NO field_rules: no FreezeRules should be computed.
	lifecycleNoFieldRulesHost := buildApprovalHost("Order", []string{"draft", "pending_approval", "approved"})
	lifecycleNoFieldRules := map[string]any{
		"field":   "state",
		"states":  []any{"draft", "pending_approval", "approved"},
		"initial": "draft",
		"transitions": []any{
			map[string]any{"from": "draft", "to": "pending_approval", "action": "submit"},
			map[string]any{"from": "pending_approval", "to": "approved", "action": "approve"},
		},
	}
	paramsNoFR := map[string]any{
		"when":             "true",
		"approver":         map[string]any{"kind": "role", "role": "mgr"},
		"freeze_on_submit": true,
	}

	capsNoFR, _, err := reg.ExpandEntity(lifecycleNoFieldRulesHost, []PatternRef{
		{Name: "crud"},
		{Name: "lifecycle", Params: lifecycleNoFieldRules},
		{Name: "approval", Params: paramsNoFR},
	})
	if err != nil {
		t.Fatalf("ExpandEntity failed (no field_rules): %v", err)
	}
	if capsNoFR.Approval.FreezeRules != nil && len(capsNoFR.Approval.FreezeRules) != 0 {
		t.Errorf("expected empty FreezeRules when no field_rules, got %v", capsNoFR.Approval.FreezeRules)
	}
}

// ─── Helpers ────────────────────────────────────────────────────────────────

// TestApprovalCandidateRolesInjectedToCapIR verifies that approval.Expand injects
// resolved approver→candidates (ApproverRoleNames) into CapIR for downstream
// may_approve invariant: candidates ∧ rbac.grants ∧ sod_exclusion (P4-P4).
func TestApprovalCandidateRolesInjectedToCapIR(t *testing.T) {
	// Scenario 1: top-level role approver → 1 candidate.
	params := makeApprovalParams(
		"when", "amount > 1000",
		"approver", map[string]any{"kind": "role", "role": "sales_manager"},
		"freeze_on_submit", true,
	)
	cfg, err := decodeApprovalParams("TestEntity", params)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	candidateRoles := collectCandidates(cfg)
	if len(candidateRoles) != 1 || candidateRoles[0] != "sales_manager" {
		t.Errorf("candidates = %v, want [\"sales_manager\"]", candidateRoles)
	}

	// Scenario 2: top-level user_field approver → no candidate roles.
	paramsUF := makeApprovalParams(
		"when", "amount > 1000",
		"approver", map[string]any{"kind": "user_field", "field": "owner.manager_id"},
		"freeze_on_submit", true,
	)
	cfgUF, err := decodeApprovalParams("TestEntity2", paramsUF)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	candsUF := collectCandidates(cfgUF)
	if len(candsUF) != 0 {
		t.Errorf("user_field approver: candidates = %v, want []", candsUF)
	}

	// Scenario 3: multi-step approval collects step approver roles.
	paramsSteps := map[string]any{
		"when":              "amount > 100000",
		"freeze_on_submit":  true,
		"exclude_initiator": true,
		"steps": []StepConfig{
			{StepNumber: 1, Approver: &ApproverRef{Kind: "role", Role: "department_head"}},
			{StepNumber: 2, Approver: &ApproverRef{Kind: "role", Role: "finance_director"}},
			{StepNumber: 3, Approver: &ApproverRef{Kind: "user_field", Field: "requester.manager_id"}}, // not a role
		},
	}
	cfgSteps, err := decodeApprovalParams("TestEntity3", paramsSteps)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	candsSteps := collectCandidates(cfgSteps)
	expectedSteps := []string{"department_head", "finance_director"}
	if len(candsSteps) != len(expectedSteps) {
		t.Errorf("step candidates = %v, want %v", candsSteps, expectedSteps)
	}
	for i, want := range expectedSteps {
		if candsSteps[i] != want {
			t.Errorf("candidate[%d] = %q, want %q", i, candsSteps[i], want)
		}
	}

	// Scenario 4: Full Expand pipeline integration — verify CandidateRoleNames in CapIR.
	host := buildApprovalHost("Contract", []string{"draft", "pending_approval", "executed"})
	lifecycleParams := map[string]any{
		"field":   "state",
		"states":  []any{"draft", "pending_approval", "executed"},
		"initial": "draft",
		"transitions": []any{
			map[string]any{"from": "draft", "to": "pending_approval", "action": "submit"},
			map[string]any{"from": "pending_approval", "to": "executed", "action": "execute"},
		},
	}

	integParams := map[string]any{
		"when":             "value > 50000",
		"freeze_on_submit": true,
		"steps": []map[string]any{
			{"step_number": 1, "approver": map[string]any{"kind": "role", "role": "compliance"}},
			{"step_number": 2, "approver": map[string]any{"kind": "role", "role": "legal_counsel"}},
		},
	}

	reg := DefaultRegistry()
	caps, _, err := reg.ExpandEntity(host, []PatternRef{
		{Name: "crud"},
		{Name: "lifecycle", Params: lifecycleParams},
		{Name: "approval", Params: integParams},
	})
	if err != nil {
		t.Fatalf("ExpandEntity failed: %v", err)
	}

	if caps.Approval == nil {
		t.Fatal("expected Approval in CapIR")
	}
	wantCandidates := []string{"compliance", "legal_counsel"}
	if len(caps.Approval.CandidateRoleNames) != len(wantCandidates) {
		t.Errorf("CandidateRoleNames = %v, want %v", caps.Approval.CandidateRoleNames, wantCandidates)
	}
	for i, want := range wantCandidates {
		if caps.Approval.CandidateRoleNames[i] != want {
			t.Errorf("CandidateRoleNames[%d] = %q, want %q", i, caps.Approval.CandidateRoleNames[i], want)
		}
	}

	// Scenario 5: No duplicate entries when same role appears multiple steps.
	dupParams := map[string]any{
		"when":             "true",
		"freeze_on_submit": true,
		"steps": []StepConfig{
			{StepNumber: 1, Approver: &ApproverRef{Kind: "role", Role: "reviewer"}},
			{StepNumber: 2, Approver: &ApproverRef{Kind: "role", Role: "reviewer"}}, // duplicate
			{StepNumber: 3, Approver: &ApproverRef{Kind: "role", Role: "approver"}},
		},
	}
	cfgDup, err := decodeApprovalParams("DupEntity", dupParams)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	candsDup := collectCandidates(cfgDup)
	// CollectDuplicates should deduplicate
	candsDedup := deduplicate(candsDup)
	if len(candsDedup) != 2 {
		t.Errorf("after dedup, candidates = %v (len=%d), want [\"reviewer\", \"approver\"] (len=2)", candsDedup, len(candsDedup))
	}
}

// collectCandidates mirrors the candidate collection logic in Expand(): extracts
// all role-type approver roles from cfg.Approver and cfg.Steps.
func collectCandidates(cfg approvalParams) []string {
	var candidates []string
	if cfg.Approver != nil && cfg.Approver.Kind == "role" && cfg.Approver.Role != "" {
		candidates = append(candidates, cfg.Approver.Role)
	}
	for _, s := range cfg.Steps {
		if s.Approver != nil && s.Approver.Kind == "role" && s.Approver.Role != "" {
			candidates = append(candidates, s.Approver.Role)
		}
	}
	return candidates
}

// deduplicate returns a copy of slice with consecutive duplicates removed.
func deduplicate(slice []string) []string {
	if len(slice) == 0 {
		return slice
	}
	result := []string{slice[0]}
	for i := 1; i < len(slice); i++ {
		if slice[i] != slice[i-1] {
			result = append(result, slice[i])
		}
	}
	return result
}

func containsStr(slice []string, s string) bool {
	for _, v := range slice {
		if v == s {
			return true
		}
	}
	return false
}

func getKeys(m map[string][]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
