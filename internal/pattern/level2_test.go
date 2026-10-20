package pattern_test

import (
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/pattern"
)

func TestLevel2PatternsCompose(t *testing.T) {
	host := pattern.HostEntity{
		Name: "Quote",
		Fields: []pattern.HostField{
			{Name: "owner", Type: "principal"},
			{Name: "state", Type: "enum", Values: []string{"draft", "sent"}},
		},
	}
	refs := []pattern.PatternRef{
		{Name: "crud"},
		{Name: "lifecycle", Params: map[string]any{
			"field": "state", "states": []any{"draft", "sent"}, "initial": "draft",
			"transitions": []any{map[string]any{
				"from": "draft", "to": "sent", "action": "submit",
			}},
		}},
		{Name: "ownership", Params: map[string]any{
			"field": "owner", "actions": []any{"read", "update", "delete", "submit"},
		}},
		{Name: "rbac", Params: map[string]any{
			"roles": []any{map[string]any{
				"role": "manager",
				"actions": map[string]any{
					"read": "all_within_tenant", "create": "standard",
					"update": "all_within_tenant", "delete": "all_within_tenant",
					"submit": "all_within_tenant",
				},
			}},
		}},
	}
	got, _, err := pattern.DefaultRegistry().ExpandEntity(host, refs)
	if err != nil {
		t.Fatal(err)
	}
	if got.Lifecycle == nil || got.Lifecycle.Initial != "draft" {
		t.Fatalf("lifecycle = %#v", got.Lifecycle)
	}
	if got.Permissions == nil || got.Permissions.OwnershipField != "owner" {
		t.Fatalf("permissions = %#v", got.Permissions)
	}
	if len(got.Permissions.Roles) != 1 {
		t.Fatalf("roles = %#v", got.Permissions.Roles)
	}
}

func TestRBACRejectsDeny(t *testing.T) {
	host := pattern.HostEntity{Name: "Quote", Fields: []pattern.HostField{{Name: "name", Type: "string"}}}
	_, _, err := pattern.DefaultRegistry().ExpandEntity(host, []pattern.PatternRef{
		{Name: "crud"},
		{Name: "rbac", Params: map[string]any{
			"deny_roles": []any{"blocked"},
			"roles": []any{map[string]any{
				"role": "sales", "actions": map[string]any{"read": "standard"},
			}},
		}},
	})
	if err == nil {
		t.Fatal("deny-shaped rbac params passed")
	}
}
