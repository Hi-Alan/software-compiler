package pattern

import (
	"sort"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/trace"
)

type RBACPattern struct{}

func (RBACPattern) Name() string { return "rbac" }

type rbacConfig struct {
	Roles []struct {
		Role    string            `yaml:"role" json:"role"`
		Label   string            `yaml:"label" json:"label"`
		Actions map[string]string `yaml:"actions" json:"actions"`
	} `yaml:"roles" json:"roles"`
	ConflictsWith []struct {
		RoleA string `json:"role_a,omitempty" yaml:"role_a,omitempty"`
		RoleB string `json:"role_b,omitempty" yaml:"role_b,omitempty"`
	} `yaml:"conflicts_with" json:"conflicts_with"`
}

func (RBACPattern) Expand(ctx ExpandContext) (capir.EntityCapabilities, error) {
	for key := range ctx.Params {
		lower := strings.ToLower(key)
		if strings.Contains(lower, "deny") || strings.Contains(lower, "revoke") || strings.Contains(lower, "except") {
			return capir.EntityCapabilities{}, diagnostic.Failf("PAT-PERM-001",
				"entity %s: rbac cannot contain deny, revoke, or except",
				ctx.Entity.Name,
			)
		}
	}
	var cfg rbacConfig
	if err := decodeParams("rbac", ctx.Params, &cfg); err != nil {
		return capir.EntityCapabilities{}, err
	}
	if len(cfg.Roles) == 0 {
		return capir.EntityCapabilities{}, diagnostic.Failf("PAT-002",
			"entity %s: rbac requires non-empty roles", ctx.Entity.Name)
	}
	policy := &capir.PermissionPolicy{Source: trace.EntityElement(ctx.Entity.Name)}
	seenRoles := map[string]bool{}
	for _, role := range cfg.Roles {
		if role.Role == "" || len(role.Actions) == 0 || seenRoles[role.Role] {
			return capir.EntityCapabilities{}, diagnostic.Failf("PAT-002",
				"entity %s: rbac roles and actions must be non-empty and unique",
				ctx.Entity.Name,
			)
		}
		seenRoles[role.Role] = true
		var names []string
		for action := range role.Actions {
			names = append(names, action)
		}
		sort.Strings(names)
		grant := capir.RoleGrant{Role: role.Role}
		for _, action := range names {
			scope := role.Actions[action]
			if scope != "standard" && scope != "all_within_tenant" {
				return capir.EntityCapabilities{}, diagnostic.Failf("PAT-003",
					"entity %s: rbac action %q has invalid scope %q",
					ctx.Entity.Name, action, scope,
				)
			}
			grant.Actions = append(grant.Actions, capir.ActionGrant{Action: action, Scope: scope})
		}
		policy.Roles = append(policy.Roles, grant)
	}

	// Validate conflicts_with and build SoD constraints.
	var sodConstraints *capir.SoDConstraints
	conflictPairs := make([]capir.RoleSoDPair, 0, len(cfg.ConflictsWith))
	for _, pair := range cfg.ConflictsWith {
		if pair.RoleA == "" || pair.RoleB == "" {
			return capir.EntityCapabilities{}, patternDiagnostic(
				"rbac", ctx.Entity.Name, "PAT-004",
				"conflicts_with entries require non-empty role_a and role_b",
			)
		}
		conflictPairs = append(conflictPairs, capir.RoleSoDPair{
			RoleA: pair.RoleA,
			RoleB: pair.RoleB,
		})
	}
	if len(conflictPairs) > 0 {
		sodConstraints = &capir.SoDConstraints{ConflictsWith: conflictPairs}
	}

	return capir.EntityCapabilities{
		Entity: ctx.Entity.Name, Patterns: []string{"rbac"},
		Permissions: policy, SoDConstraints: sodConstraints,
	}, nil
}
