package pattern

import (
	"fmt"
	"sort"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/trace"
)

type RBACPattern struct{}

func (RBACPattern) Name() string { return "rbac" }

type rbacConfig struct {
	Roles []struct {
		Role    string            `yaml:"role" json:"role"`
		Actions map[string]string `yaml:"actions" json:"actions"`
	} `yaml:"roles" json:"roles"`
}

func (RBACPattern) Expand(ctx ExpandContext) (capir.EntityCapabilities, error) {
	for key := range ctx.Params {
		lower := strings.ToLower(key)
		if strings.Contains(lower, "deny") || strings.Contains(lower, "revoke") || strings.Contains(lower, "except") {
			return capir.EntityCapabilities{}, fmt.Errorf(
				"entity %s: rbac cannot contain deny, revoke, or except (PAT-PERM-001)",
				ctx.Entity.Name,
			)
		}
	}
	var cfg rbacConfig
	if err := decodeParams("rbac", ctx.Params, &cfg); err != nil {
		return capir.EntityCapabilities{}, err
	}
	if len(cfg.Roles) == 0 {
		return capir.EntityCapabilities{}, fmt.Errorf(
			"entity %s: rbac requires non-empty roles (PAT-002)", ctx.Entity.Name)
	}
	policy := &capir.PermissionPolicy{Source: trace.EntityElement(ctx.Entity.Name)}
	seenRoles := map[string]bool{}
	for _, role := range cfg.Roles {
		if role.Role == "" || len(role.Actions) == 0 || seenRoles[role.Role] {
			return capir.EntityCapabilities{}, fmt.Errorf(
				"entity %s: rbac roles and actions must be non-empty and unique (PAT-002)",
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
				return capir.EntityCapabilities{}, fmt.Errorf(
					"entity %s: rbac action %q has invalid scope %q (PAT-003)",
					ctx.Entity.Name, action, scope,
				)
			}
			grant.Actions = append(grant.Actions, capir.ActionGrant{Action: action, Scope: scope})
		}
		policy.Roles = append(policy.Roles, grant)
	}
	return capir.EntityCapabilities{
		Entity: ctx.Entity.Name, Patterns: []string{"rbac"}, Permissions: policy,
	}, nil
}
