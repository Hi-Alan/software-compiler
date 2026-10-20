package pattern_test

import (
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/pattern"
)

// hostPO is a purchase-order host shared by the freeze+FLS conjoin tests.
// Fields: state (lifecycle), title / unit_cost (FLS grants), grand_total (approval predicate).
func hostPO() pattern.HostEntity {
	return pattern.HostEntity{
		Name: "PurchaseOrder",
		Fields: []pattern.HostField{
			{Name: "state", Type: "enum", Values: []string{"draft", "pending_approval", "approved"}},
			{Name: "title", Type: "string"},
			{Name: "unit_cost", Type: "number"},
			{Name: "grand_total", Type: "number"},
		},
	}
}

func poLifecycleParams() map[string]any {
	return map[string]any{
		"field":   "state",
		"states":  []any{"draft", "pending_approval", "approved"},
		"initial": "draft",
		"transitions": []any{
			map[string]any{"from": "draft", "to": "pending_approval", "action": "submit"},
			map[string]any{"from": "pending_approval", "to": "approved", "action": "approve"},
		},
	}
}

func poApprovalParams(freeze bool) map[string]any {
	return map[string]any{
		"when":             "grand_total > 10000",
		"approver":         map[string]any{"kind": "role", "role": "procurement_manager"},
		"freeze_on_submit": freeze,
	}
}

func poFieldSecurityParams() map[string]any {
	return map[string]any{
		"fields": []any{
			map[string]any{"field": "unit_cost", "writable_by": []any{"buyer", "admin"}},
			map[string]any{"field": "title", "writable_by": []any{"buyer"}},
		},
	}
}

func findGrant(t *testing.T, caps *capir.EntityCapabilities, field string) *capir.FieldGrant {
	t.Helper()
	for i := range caps.FieldGrants {
		if caps.FieldGrants[i].Field == field {
			return &caps.FieldGrants[i]
		}
	}
	t.Fatalf("no FieldGrant for field %q in %v", field, caps.FieldGrants)
	return nil
}

// TestFreezeFLSConjoinFullyFrozenState: a fully-frozen lifecycle state
// (empty editable list) plus freeze_on_submit=true restricts every FLS
// grant on the entity: writable_by keeps only freeze-exempt roles
// (admin/system/root); a grant whose writers are all non-exempt loses
// write entirely (writable_by nil) while the grant itself survives.
func TestFreezeFLSConjoinFullyFrozenState(t *testing.T) {
	caps, _, err := pattern.DefaultRegistry().ExpandEntity(hostPO(), []pattern.PatternRef{
		{Name: "crud"},
		{Name: "lifecycle", Params: map[string]any{
			"field":   "state",
			"states":  []any{"draft", "pending_approval", "approved"},
			"initial": "draft",
			"transitions": []any{
				map[string]any{"from": "draft", "to": "pending_approval", "action": "submit"},
				map[string]any{"from": "pending_approval", "to": "approved", "action": "approve"},
			},
			"field_rules": map[string]any{
				"pending_approval": map[string]any{"editable": []any{}},
			},
		}},
		{Name: "approval", Params: poApprovalParams(true)},
		{Name: "field-security", Params: poFieldSecurityParams()},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// 1) Approval projects freeze rules for the fully-frozen state.
	if caps.Approval == nil || len(caps.Approval.FreezeRules["pending_approval"]) == 0 {
		t.Fatalf("expected FreezeRules[pending_approval] with frozen fields, got %+v", caps.Approval)
	}

	// 2) Grant with an exempt writer: restricted to exempt roles only.
	unitCost := findGrant(t, caps, "unit_cost")
	if len(unitCost.WritableBy) != 1 || unitCost.WritableBy[0] != "admin" {
		t.Fatalf("unit_cost WritableBy = %v, want [admin]", unitCost.WritableBy)
	}

	// 3) Grant with only non-exempt writers: write fully locked, grant survives.
	title := findGrant(t, caps, "title")
	if len(title.WritableBy) != 0 {
		t.Fatalf("title WritableBy = %v, want empty (fully locked)", title.WritableBy)
	}
}

// TestFreezeFLSConjoinDisabled: freeze_on_submit=false must leave FLS
// grants untouched — the conjoin only fires on an active freeze.
func TestFreezeFLSConjoinDisabled(t *testing.T) {
	caps, _, err := pattern.DefaultRegistry().ExpandEntity(hostPO(), []pattern.PatternRef{
		{Name: "crud"},
		{Name: "lifecycle", Params: map[string]any{
			"field":   "state",
			"states":  []any{"draft", "pending_approval", "approved"},
			"initial": "draft",
			"transitions": []any{
				map[string]any{"from": "draft", "to": "pending_approval", "action": "submit"},
				map[string]any{"from": "pending_approval", "to": "approved", "action": "approve"},
			},
			"field_rules": map[string]any{
				"pending_approval": map[string]any{"editable": []any{}},
			},
		}},
		{Name: "approval", Params: poApprovalParams(false)},
		{Name: "field-security", Params: poFieldSecurityParams()},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if caps.Approval != nil && len(caps.Approval.FreezeRules) > 0 {
		t.Fatalf("freeze disabled but FreezeRules = %v", caps.Approval.FreezeRules)
	}
	unitCost := findGrant(t, caps, "unit_cost")
	if len(unitCost.WritableBy) != 2 {
		t.Fatalf("unit_cost WritableBy = %v, want both [admin buyer] preserved", unitCost.WritableBy)
	}
}

// TestFreezeFLSConjoinPartiallyEditableState: a state with a non-empty
// editable list is not fully frozen, so it contributes no frozen fields
// and the conjoin must not restrict grants.
func TestFreezeFLSConjoinPartiallyEditableState(t *testing.T) {
	caps, _, err := pattern.DefaultRegistry().ExpandEntity(hostPO(), []pattern.PatternRef{
		{Name: "crud"},
		{Name: "lifecycle", Params: map[string]any{
			"field":   "state",
			"states":  []any{"draft", "pending_approval", "approved"},
			"initial": "draft",
			"transitions": []any{
				map[string]any{"from": "draft", "to": "pending_approval", "action": "submit"},
				map[string]any{"from": "pending_approval", "to": "approved", "action": "approve"},
			},
			"field_rules": map[string]any{
				"pending_approval": map[string]any{"editable": []any{"title"}},
			},
		}},
		{Name: "approval", Params: poApprovalParams(true)},
		{Name: "field-security", Params: poFieldSecurityParams()},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	unitCost := findGrant(t, caps, "unit_cost")
	if len(unitCost.WritableBy) != 2 {
		t.Fatalf("unit_cost WritableBy = %v, want both preserved (no fully-frozen state)", unitCost.WritableBy)
	}
}
