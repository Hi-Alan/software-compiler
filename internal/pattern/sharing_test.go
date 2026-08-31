package pattern

import (
	"strings"
	"testing"
)

func TestSharingPatternName(t *testing.T) {
	var p SharingPattern
	if got := p.Name(); got != "sharing" {
		t.Errorf("SharingPattern.Name() = %q, want %q", got, "sharing")
	}
}

func TestSharingValidateOk(t *testing.T) {
	var p SharingPattern
	ctx := ExpandContext{
		Entity: HostEntity{Name: "Quote"},
		Params: map[string]any{
			"via":       "RecordShare",
			"predicate": "current_user.id in shared_with",
		},
	}
	_, err := p.Expand(ctx)
	if err != nil {
		t.Errorf("Expand() unexpected error: %v", err)
	}
}

func TestSharingValidateEmptyPredicate(t *testing.T) {
	var p SharingPattern
	ctx := ExpandContext{
		Entity:    HostEntity{Name: "Quote"},
		Params:    map[string]any{"via": "RecordShare", "predicate": ""},
	}
	_, err := p.Expand(ctx)
	if err == nil {
		t.Error("Expand() expected error for empty predicate, got nil")
		return
	}
	errStr := err.Error()
	if !strings.Contains(errStr, "PAT-002") {
		t.Errorf("Expand() error = %v, want PAT-002", err)
	}
}

func TestSharingExpandInjectFieldGrant(t *testing.T) {
	var p SharingPattern
	ctx := ExpandContext{
		Entity:    HostEntity{Name: "Quote"},
		Params: map[string]any{
			"via":          "RecordShare",
			"predicate":    "current_user.id in shared_with",
			"record_types": []any{"Quote"},
			"actions":      []any{"read", "update"},
		},
	}
	caps, err := p.Expand(ctx)
	if err != nil {
		t.Fatalf("Expand() unexpected error: %v", err)
	}
	if len(caps.Patterns) != 1 || caps.Patterns[0] != "sharing" {
		t.Errorf("Patterns = %v, want [sharing]", caps.Patterns)
	}
	if len(caps.FieldGrants) != 1 {
		t.Fatalf("FieldGrants count = %d, want 1", len(caps.FieldGrants))
	}
	fg := caps.FieldGrants[0]
	if fg.Compose != "monotone_or" {
		t.Errorf("FieldGrant.Compose = %q, want %q", fg.Compose, "monotone_or")
	}
	if len(fg.Actions) != 2 {
		t.Errorf("FieldGrant.Actions = %v, want [read update]", fg.Actions)
	}
	if fg.Predicate == "" {
		t.Error("FieldGrant.Predicate is empty, expected non-empty predicate string")
	}
	if !strings.Contains(fg.Predicate, "exists RecordShare") {
		t.Errorf("FieldGrant.Predicate = %q, expected to contain 'exists RecordShare'", fg.Predicate)
	}
	if !strings.Contains(fg.Predicate, "host.id") {
		t.Errorf("FieldGrant.Predicate = %q, expected to contain 'host.id'", fg.Predicate)
	}
	if !strings.Contains(fg.Predicate, "current_user.id in shared_with") {
		t.Errorf("FieldGrant.Predicate = %q, expected to contain user predicate", fg.Predicate)
	}
}
