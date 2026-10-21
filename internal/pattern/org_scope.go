package pattern

import (
	"fmt"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

// OrgScopePattern gives the host entity an organization dimension slot and a
// record-level grant predicate based on user-managed orgs. It composes with
// ownership/sharing via monotone OR (RFC-0001). Default actions are read-oriented.
type OrgScopePattern struct{}

func (OrgScopePattern) Name() string { return "org-scope" }

type orgScopeConfig struct {
	Via            string    `yaml:"via" json:"via"`
	Scope          string    `yaml:"scope" json:"scope"`
	IncludeSubtree bool      `yaml:"include_subtree" json:"include_subtree"`
	Roles          []orgRole `yaml:"roles" json:"roles"`
	Actions        []string  `yaml:"actions" json:"actions"`
}

type orgRole struct {
	Role      string   `yaml:"role" json:"role"`
	Predicate string   `yaml:"predicate" json:"predicate"`
	Actions   []string `yaml:"actions" json:"actions"`
}

func (OrgScopePattern) Requires() []string {
	return nil // org-scope has no strict prerequisite patterns
}

// Valid scope enum values aligned with domestic 5-tier standard.
var validScopes = map[string]bool{
	"self":                 true,
	"own_department":       true,
	"department_and_below": true,
	"specified":            true,
	"all":                  true,
}

func (p OrgScopePattern) Expand(ctx ExpandContext) (capir.EntityCapabilities, error) {
	cfg := orgScopeConfig{}
	if err := decodeParams("org-scope", ctx.Params, &cfg); err != nil {
		return capir.EntityCapabilities{}, err
	}

	hasRoles := len(cfg.Roles) > 0

	// Scope must be specified (default to department_and_below for short form)
	scope := cfg.Scope
	if scope == "" {
		scope = "department_and_below"
	}
	if !validScopes[scope] {
		return capir.EntityCapabilities{}, diagnostic.Failf("PAT-002",
			"org-scope: scope %q invalid (allowed: self, own_department, department_and_below, specified, all)",
			scope)
	}

	// Short form requires via OR long form requires roles.
	// Scope=all is a special case that requires neither (tenant-wide grant).
	isAllScope := scope == "all"
	hasVia := cfg.Via != "" && len(ctx.Params) > 0

	if !hasVia && !hasRoles && !isAllScope {
		return capir.EntityCapabilities{}, diagnostic.Failf("PAT-002",
			"org-scope: requires via or roles")
	}

	// If via is provided, check it exists as a field on the host
	if hasVia {
		hasField := false
		for _, field := range ctx.Entity.Fields {
			if field.Name == cfg.Via {
				hasField = true
				break
			}
		}
		if !hasField {
			return capir.EntityCapabilities{}, diagnostic.Failf("PAT-003",
				"org-scope: via %q must be a field on host",
				cfg.Via)
		}
	}

	// per-spec default is TRUE (subtree closure). Defaults apply when scope needs tree logic.
	includeSubtree := cfg.IncludeSubtree || scope == "department_and_below" || scope == "specified"

	// Default actions for short form
	actions := cfg.Actions
	if len(actions) == 0 {
		actions = []string{"read"}
	}

	caps := capir.EntityCapabilities{
		Entity:      ctx.Entity.Name,
		Patterns:    []string{"org-scope"},
		FieldGrants: []capir.FieldGrant{},
	}

	if len(cfg.Roles) > 0 {
		// Long form: inject grants per role
		for _, role := range cfg.Roles {
			roleActions := role.Actions
			if len(roleActions) == 0 {
				roleActions = []string{"read"}
			}
			predicate := fmt.Sprintf("user_has_role(%s) && (%s)", role.Role, role.Predicate)
			caps.FieldGrants = append(caps.FieldGrants, capir.FieldGrant{
				Name:      "org-scope:" + role.Role,
				Predicate: predicate,
				Actions:   roleActions,
				Compose:   "monotone_or",
			})
		}
	} else {
		// Short form (or all scope without via): generate predicate from scope enum
		predicate := generateOrgScopePredicate(cfg.Via, scope, includeSubtree)
		// Empty predicate means defer to other patterns (e.g. ownership); skip FieldGrant injection.
		if predicate != "" {
			caps.FieldGrants = append(caps.FieldGrants, capir.FieldGrant{
				Name:      "org-scope",
				Predicate: predicate,
				Actions:   actions,
				Compose:   "monotone_or",
			})
		}
	}

	return caps, nil
}

// generateOrgScopePredicate produces the record-level grant predicate based on scope enum.
func generateOrgScopePredicate(viaField, scope string, includeSubtree bool) string {
	switch scope {
	case "self":
		// No org-scope grant — defer to ownership
		return ""
	case "own_department":
		if viaField == "" {
			viaField = "org"
		}
		return fmt.Sprintf("%s in current_user.orgs", viaField)
	case "department_and_below":
		if viaField == "" {
			viaField = "org"
		}
		if includeSubtree {
			// Closure table join (materialized path / nested set) – NOT runtime recursion
			return fmt.Sprintf("%s in current_user.managed_orgs", viaField)
		}
		return fmt.Sprintf("%s in current_user.orgs", viaField)
	case "specified":
		if viaField == "" {
			viaField = "org"
		}
		return fmt.Sprintf("%s in (explicit_list)", viaField)
	case "all":
		// Tenant-wide — always granted
		return "true"
	default:
		return ""
	}
}
