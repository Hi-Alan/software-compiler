package pattern

import (
	"reflect"
	"testing"
)

func TestAuditLogMergedEventsOnApproval(t *testing.T) {
	p := AuditLogPattern{}
	ctx := ExpandContext{
		Entity: HostEntity{Name: "Order"},
		Params: map[string]any{"merge_approval_events": true},
		Patterns: []PatternRef{
			{Name: "lifecycle", Params: map[string]any{"field": "state", "states": []string{"draft"}}},
			{Name: "approval", Params: map[string]any{}},
		},
	}
	caps, err := p.Expand(ctx)
	if err != nil {
		t.Fatalf("Expand() unexpected error: %v", err)
	}
	if caps.AuditLog == nil {
		t.Fatal("AuditLogCapabilities is nil")
	}
	expected := []string{"submit", "approve", "reject"}
	if !reflect.DeepEqual(caps.AuditLog.MergedEvents, expected) {
		t.Fatalf("MergedEvents = %v, want %v", caps.AuditLog.MergedEvents, expected)
	}
}

func TestAuditLogMergedEventsNoApprovalWhenDisabled(t *testing.T) {
	p := AuditLogPattern{}
	ctx := ExpandContext{
		Entity: HostEntity{Name: "Order"},
		Params: map[string]any{"merge_approval_events": false},
		Patterns: []PatternRef{
			{Name: "lifecycle", Params: map[string]any{"field": "state", "states": []string{"draft"}}},
			{Name: "approval", Params: map[string]any{}},
		},
	}
	caps, err := p.Expand(ctx)
	if err != nil {
		t.Fatalf("Expand() unexpected error: %v", err)
	}
	if caps.AuditLog == nil {
		t.Fatal("AuditLogCapabilities is nil")
	}
	if len(caps.AuditLog.MergedEvents) > 0 {
		t.Errorf("MergedEvents = %v, want empty (MergeApprovalEvents=false)", caps.AuditLog.MergedEvents)
	}
	if caps.AuditLog.MergeApprovalEvents != false {
		t.Errorf("MergeApprovalEvents = %v, want false", caps.AuditLog.MergeApprovalEvents)
	}
}

func TestAuditLogMergedEventsNoApprovalPattern(t *testing.T) {
	p := AuditLogPattern{}
	ctx := ExpandContext{
		Entity: HostEntity{Name: "Order"},
		Params: map[string]any{},
		Patterns: []PatternRef{
			{Name: "lifecycle", Params: map[string]any{"field": "state", "states": []string{"draft"}}},
		},
	}
	caps, err := p.Expand(ctx)
	if err != nil {
		t.Fatalf("Expand() unexpected error: %v", err)
	}
	if caps.AuditLog == nil {
		t.Fatal("AuditLogCapabilities is nil")
	}
	if len(caps.AuditLog.MergedEvents) > 0 {
		t.Errorf("MergedEvents = %v, want empty when no approval pattern", caps.AuditLog.MergedEvents)
	}
}

func TestAuditLogMergedEventsBothApprovalAndAssignment(t *testing.T) {
	p := AuditLogPattern{}
	ctx := ExpandContext{
		Entity: HostEntity{Name: "Invoice"},
		Params: map[string]any{"merge_approval_events": true},
		Patterns: []PatternRef{
			{Name: "lifecycle", Params: map[string]any{"field": "state", "states": []string{"draft"}}},
			{Name: "approval", Params: map[string]any{}},
			{Name: "assignment", Params: map[string]any{}},
		},
	}
	caps, err := p.Expand(ctx)
	if err != nil {
		t.Fatalf("Expand() unexpected error: %v", err)
	}
	if caps.AuditLog == nil {
		t.Fatal("AuditLogCapabilities is nil")
	}
	expected := []string{"submit", "approve", "reject", "assign", "reassign", "claim"}
	if !reflect.DeepEqual(caps.AuditLog.MergedEvents, expected) {
		t.Fatalf("MergedEvents = %v, want %v", caps.AuditLog.MergedEvents, expected)
	}
}

func TestAuditLogMergedEventsNilMergeApprovalEventsPointer(t *testing.T) {
	p := AuditLogPattern{}
	ctx := ExpandContext{
		Entity: HostEntity{Name: "Order"},
		Params: map[string]any{}, // no merge_approval_events param -> nil pointer
		Patterns: []PatternRef{
			{Name: "lifecycle", Params: map[string]any{"field": "state", "states": []string{"draft"}}},
			{Name: "approval", Params: map[string]any{}},
		},
	}
	caps, err := p.Expand(ctx)
	if err != nil {
		t.Fatalf("Expand() unexpected error: %v", err)
	}
	if caps.AuditLog == nil {
		t.Fatal("AuditLogCapabilities is nil")
	}
	if len(caps.AuditLog.MergedEvents) > 0 {
		t.Errorf("MergedEvents = %v, want empty (nil pointer means false)", caps.AuditLog.MergedEvents)
	}
}

func TestAuditLogBasicValidation(t *testing.T) {
	p := AuditLogPattern{}
	ctx := ExpandContext{
		Entity: HostEntity{Name: "Order"},
		Params: map[string]any{
			"events": []string{"create", "update"},
		},
		Patterns: []PatternRef{},
	}
	caps, err := p.Expand(ctx)
	if err != nil {
		t.Fatalf("Expand() unexpected error: %v", err)
	}
	if !reflect.DeepEqual(caps.Patterns, []string{"audit-log"}) {
		t.Errorf("Patterns = %v, want [audit-log]", caps.Patterns)
	}
	if caps.AuditLog == nil {
		t.Fatal("AuditLogCapabilities is nil")
	}
}

func TestAuditLogInvalidEvent(t *testing.T) {
	p := AuditLogPattern{}
	ctx := ExpandContext{
		Entity: HostEntity{Name: "Order"},
		Params: map[string]any{
			"events": []string{"create", "invalid_event"},
		},
		Patterns: []PatternRef{},
	}
	_, err := p.Expand(ctx)
	if err == nil {
		t.Fatal("Expand() expected error for invalid event, got nil")
	}
}

func TestAuditLogStateChangeWithoutLifecycle(t *testing.T) {
	p := AuditLogPattern{}
	ctx := ExpandContext{
		Entity: HostEntity{Name: "Order"},
		Params: map[string]any{
			"events": []string{"state_change"},
		},
		Patterns: []PatternRef{}, // no lifecycle!
	}
	_, err := p.Expand(ctx)
	if err == nil {
		t.Fatal("Expand() expected error when state_change without lifecycle, got nil")
	}
}
