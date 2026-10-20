package pattern

import (
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
)

// ownershipHostEndpoint declares the action vocabulary the ownership and rbac
// grants are validated against (validateMergedCapabilities, merge.go's
// endpoint action vocabulary). Without it every grant below is PAT-003.
func ownershipHostEndpoint() []capir.EndpointCap {
	return []capir.EndpointCap{{
		Resource: "Doc", Style: "rest_resource", Path: "docs", Parameter: "doc",
		Actions: []string{"list", "create", "get", "update", "delete"},
	}}
}

// ownershipCaps builds an ownership-declaring fragment. The ownership field
// is held constant so the only possible disagreement is the decision itself.
func ownershipCaps(target string, required bool) capir.EntityCapabilities {
	return capir.EntityCapabilities{
		Entity:    "Doc",
		Endpoints: ownershipHostEndpoint(),
		Permissions: &capir.PermissionPolicy{
			OwnershipField:   "owner",
			OwnershipActions: []string{"update", "delete"},
			RequiredOwner:    required,
			OwnershipTarget:  target,
		},
	}
}

// TestCapabilityMergeCarriesOwnershipDecision locks the merge half of the
// ownership decision: two ownership patterns that agree must land as that
// agreed decision, not as the pattern defaults (User/true) and not as a zero
// value. The declared false is the interesting half — it is a legitimate
// author decision that a truthiness check would erase.
func TestCapabilityMergeCarriesOwnershipDecision(t *testing.T) {
	registry := &Registry{}
	registry.Register(staticPattern{name: "one", caps: ownershipCaps("Group", false)})
	registry.Register(staticPattern{name: "two", caps: ownershipCaps("Group", false)})

	got, _, err := registry.ExpandEntity(HostEntity{Name: "Doc"}, []PatternRef{{Name: "one"}, {Name: "two"}})
	if err != nil {
		t.Fatal(err)
	}
	if got.Permissions.OwnershipTarget != "Group" {
		t.Errorf("merged ownership_target = %q, want the declared Group", got.Permissions.OwnershipTarget)
	}
	if got.Permissions.RequiredOwner {
		t.Errorf("merged required_owner = true, want the declared false")
	}
}

// TestCapabilityMergeDoesNotBorrowOwnershipDecision locks the other half of
// the same rule: an rbac-only policy declares no ownership, so the merged
// policy must carry no decision. A borrowed default here would turn a
// deliberately absent decision into a fabricated one, which the lowering
// (internal/lower/endpoint.go permissionPolicy) would then ship as if the
// author had written it.
func TestCapabilityMergeDoesNotBorrowOwnershipDecision(t *testing.T) {
	registry := &Registry{}
	registry.Register(staticPattern{name: "rbac", caps: capir.EntityCapabilities{
		Entity:    "Doc",
		Endpoints: ownershipHostEndpoint(),
		Permissions: &capir.PermissionPolicy{
			Roles: []capir.RoleGrant{{Role: "sales", Actions: []capir.ActionGrant{{Action: "read", Scope: "own"}}}},
		},
	}})

	got, _, err := registry.ExpandEntity(HostEntity{Name: "Doc"}, []PatternRef{{Name: "rbac"}})
	if err != nil {
		t.Fatal(err)
	}
	if got.Permissions.OwnershipTarget != "" || got.Permissions.RequiredOwner {
		t.Errorf("an rbac-only policy must not acquire an ownership decision, got target=%q required=%v",
			got.Permissions.OwnershipTarget, got.Permissions.RequiredOwner)
	}
}

// TestCapabilityMergeRejectsConflictingOwnershipDecision locks fail-closed
// merge semantics for the decision: two ownership patterns that decide
// differently are a real authorial contradiction, so the merge must raise
// PAT-CONFLICT-001 naming the field and both values rather than silently
// resolving to whichever pattern happened to be expanded last.
//
// The current side is reported as the "ownership" capability family, the same
// label the pre-existing OwnershipField conflict uses; the incoming side is
// named by its pattern.
func TestCapabilityMergeRejectsConflictingOwnershipDecision(t *testing.T) {
	tests := []struct {
		name string
		a    capir.EntityCapabilities
		b    capir.EntityCapabilities
		key  string
	}{
		{
			name: "different target",
			a:    ownershipCaps("User", true),
			b:    ownershipCaps("Group", true),
			key:  "permissions.ownership_target",
		},
		{
			name: "different required_owner",
			a:    ownershipCaps("User", true),
			b:    ownershipCaps("User", false),
			key:  "permissions.required_owner",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			registry := &Registry{}
			registry.Register(staticPattern{name: "one", caps: tc.a})
			registry.Register(staticPattern{name: "two", caps: tc.b})
			_, _, err := registry.ExpandEntity(HostEntity{Name: "Doc"}, []PatternRef{{Name: "one"}, {Name: "two"}})
			if err == nil || !strings.Contains(err.Error(), "PAT-CONFLICT-001") || !strings.Contains(err.Error(), tc.key) {
				t.Fatalf("expected conflict for %s, got %v", tc.key, err)
			}
			if !strings.Contains(err.Error(), `"ownership"`) || !strings.Contains(err.Error(), `pattern "two"`) {
				t.Fatalf("conflict does not identify the capability family and the incoming pattern: %v", err)
			}
		})
	}
}
