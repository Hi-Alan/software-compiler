package pattern

import (
	"strings"
	"testing"
)

func newRbacCtx(entityName string, params map[string]any) ExpandContext {
	return ExpandContext{
		Entity: HostEntity{Name: entityName},
		Params: params,
	}
}

func TestRbacBasicExpand(t *testing.T) {
	ctx := newRbacCtx("Invoice", map[string]any{
		"roles": []any{
			map[string]any{
				"role": "creator",
				"actions": map[string]any{
					"create": "standard",
					"read":   "standard",
					"update": "standard",
					"delete": "standard",
				},
			},
			map[string]any{
				"role": "approver",
				"actions": map[string]any{
					"read":    "all_within_tenant",
					"approve": "standard",
				},
			},
		},
	})

	caps, err := RBACPattern{}.Expand(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if caps.Entity != "Invoice" {
		t.Errorf("expected entity Invoice, got %s", caps.Entity)
	}
	if len(caps.Patterns) != 1 || caps.Patterns[0] != "rbac" {
		t.Errorf("expected patterns [rbac], got %v", caps.Patterns)
	}
	if caps.Permissions == nil {
		t.Fatal("expected non-nil Permissions")
	}
	if len(caps.Permissions.Roles) != 2 {
		t.Fatalf("expected 2 roles, got %d", len(caps.Permissions.Roles))
	}

	roleNames := map[string]bool{}
	for _, r := range caps.Permissions.Roles {
		roleNames[r.Role] = true
		if r.Role == "creator" && len(r.Actions) != 4 {
			t.Errorf("creator should have 4 actions, got %d", len(r.Actions))
		}
		if r.Role == "approver" {
			for _, a := range r.Actions {
				if a.Scope != "all_within_tenant" && a.Action == "read" {
					t.Errorf("approver.read should be all_within_tenant, got %s", a.Scope)
				}
			}
		}
	}
	if !roleNames["creator"] || !roleNames["approver"] {
		t.Errorf("expected both creator and approver roles, got %v", roleNames)
	}
}

func TestRbacEmptyRoles(t *testing.T) {
	ctx := newRbacCtx("Invoice", map[string]any{
		"roles": []any{},
	})
	_, err := RBACPattern{}.Expand(ctx)
	if err == nil {
		t.Fatal("expected error for empty roles")
	}
	if !strings.Contains(err.Error(), "PAT-002") {
		t.Errorf("expected PAT-002, got %v", err)
	}
}

func TestRbacEmptyRoleParam(t *testing.T) {
	ctx := newRbacCtx("Invoice", map[string]any{
		"roles": []any{
			map[string]any{
				"role":    "",
				"actions": map[string]any{},
			},
		},
	})
	_, err := RBACPattern{}.Expand(ctx)
	if err == nil {
		t.Fatal("expected error for empty role")
	}
	if !strings.Contains(err.Error(), "PAT-002") {
		t.Errorf("expected PAT-002, got %v", err)
	}
}

func TestRbacInvalidScope(t *testing.T) {
	ctx := newRbacCtx("Invoice", map[string]any{
		"roles": []any{
			map[string]any{
				"role": "creator",
				"actions": map[string]any{
					"create": "all_within_company", // invalid scope
				},
			},
		},
	})
	_, err := RBACPattern{}.Expand(ctx)
	if err == nil {
		t.Fatal("expected error for invalid scope")
	}
	if !strings.Contains(err.Error(), "PAT-003") {
		t.Errorf("expected PAT-003, got %v", err)
	}
}

func TestRbacDenyParam(t *testing.T) {
	ctx := newRbacCtx("Invoice", map[string]any{
		"roles": []any{
			map[string]any{
				"role": "creator",
				"actions": map[string]any{
					"create": "standard",
				},
			},
		},
		"deny_list": []any{}, // top-level key with deny -> PAT-PERM-001
	})
	_, err := RBACPattern{}.Expand(ctx)
	if err == nil {
		t.Fatal("expected error for deny param")
	}
	if !strings.Contains(err.Error(), "PAT-PERM-001") {
		t.Errorf("expected PAT-PERM-001, got %v", err)
	}
}

func TestRbacSoDConflictsWithPairs(t *testing.T) {
	ctx := newRbacCtx("PurchaseOrder", map[string]any{
		"roles": []any{
			map[string]any{
				"role": "initiator",
				"actions": map[string]any{
					"create": "standard",
					"read":   "standard",
				},
			},
			map[string]any{
				"role": "approver",
				"actions": map[string]any{
					"approve": "standard",
					"read":    "all_within_tenant",
				},
			},
			map[string]any{
				"role": "paymaster",
				"actions": map[string]any{
					"pay": "standard",
				},
			},
		},
		"conflicts_with": []any{
			map[string]any{"role_a": "initiator", "role_b": "approver"},
			map[string]any{"role_a": "approver", "role_b": "paymaster"},
		},
	})

	caps, err := RBACPattern{}.Expand(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if caps.SoDConstraints == nil {
		t.Fatal("expected non-nil SoDConstraints")
	}
	pairs := caps.SoDConstraints.ConflictsWith
	if len(pairs) != 2 {
		t.Fatalf("expected 2 conflict pairs, got %d", len(pairs))
	}

	expectedPairs := []struct{ A, B string }{
		{"initiator", "approver"},
		{"approver", "paymaster"},
	}
	for i, exp := range expectedPairs {
		if pairs[i].RoleA != exp.A || pairs[i].RoleB != exp.B {
			t.Errorf("pair[%d]: expected (%s, %s), got (%s, %s)",
				i, exp.A, exp.B, pairs[i].RoleA, pairs[i].RoleB)
		}
	}

	if caps.Permissions == nil || len(caps.Permissions.Roles) != 3 {
		t.Errorf("expected 3 permission roles")
	}
}

func TestRbacSoDEmptyRoleEmitPAT004(t *testing.T) {
	ctx := newRbacCtx("PurchaseOrder", map[string]any{
		"roles": []any{
			map[string]any{
				"role": "initiator",
				"actions": map[string]any{
					"create": "standard",
				},
			},
		},
		"conflicts_with": []any{
			map[string]any{"role_a": "", "role_b": "approver"}, // empty role_a
		},
	})

	_, err := RBACPattern{}.Expand(ctx)
	if err == nil {
		t.Fatal("expected error for empty role in conflicts_with")
	}
	if !strings.Contains(err.Error(), "PAT-004") {
		t.Errorf("expected PAT-004, got %v", err)
	}
}

func TestRbacConflictEmptyRoleB(t *testing.T) {
	ctx := newRbacCtx("PurchaseOrder", map[string]any{
		"roles": []any{
			map[string]any{
				"role":    "creator",
				"actions": map[string]any{"read": "standard"},
			},
			map[string]any{
				"role":    "approver",
				"actions": map[string]any{"write": "standard"},
			},
		},
		"conflicts_with": []any{
			map[string]any{"role_a": "admin", "role_b": ""}, // one side empty
		},
	})

	_, err := RBACPattern{}.Expand(ctx)
	if err == nil {
		t.Fatal("expected error for empty role_b in conflicts_with")
	}
	if !strings.Contains(err.Error(), "PAT-004") {
		t.Errorf("expected PAT-004, got %v", err)
	}
}

// TestRbacSoDEmptyConflictsOnNoPairsValidated verifies that rbac expand correctly
// handles the case when no conflicts_with are defined — SoDConstraints should be nil.
// This confirms rbac expand() doesn't break with empty config (P4-P4: SoD data flow).
func TestRbacSoDEmptyConflictsOnNoPairsValidated(t *testing.T) {
	ctx := newRbacCtx("Invoice", map[string]any{
		"roles": []any{
			map[string]any{
				"role": "creator",
				"actions": map[string]any{
					"create": "standard",
					"read":   "standard",
				},
			},
		},
	})

	caps, err := RBACPattern{}.Expand(ctx)
	if err != nil {
		t.Fatalf("unexpected error with no conflicts_with: %v", err)
	}
	// SoDConstraints should be nil when no conflicts defined.
	if caps.SoDConstraints != nil {
		t.Errorf("expected nil SoDConstraints, got %+v", caps.SoDConstraints)
	}
	// Permissions should still work normally.
	if caps.Permissions == nil || len(caps.Permissions.Roles) != 1 {
		t.Errorf("expected valid Permissions with 1 role")
	}
}
