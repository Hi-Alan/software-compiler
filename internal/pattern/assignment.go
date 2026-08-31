package pattern

import (
	"fmt"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/capir"
)

// AssignmentPattern declares work assignment slots on the host entity.
// It does NOT define record-level grant algebra — that is ownership's and peers' roles.
type AssignmentPattern struct{}

func (AssignmentPattern) Name() string { return "assignment" }

type assignMode string

const (
	ReassignOwnerMode assignMode = "reassign_owner"
	AssigneeFieldMode assignMode = "assignee_field"
)

type autoAssignConfig struct {
	Trigger  string `yaml:"trigger" json:"trigger"` // required: create|update|manual_only
	Strategy string `yaml:"strategy,omitempty" json:"strategy,omitempty"` // manual|round_robin|least_loaded
}

type assignmentConfig struct {
	Mode                   assignMode          `yaml:"mode" json:"mode"`                  // required
	Field                  string              `yaml:"field" json:"field"`                // required
	GroupField             string              `yaml:"group_field,omitempty" json:"group_field,omitempty"`
	AllowGroup             bool                `yaml:"allow_group,omitempty" json:"allow_group,omitempty"`
	Multiplicity           string              `yaml:"multiplicity,omitempty" json:"multiplicity,omitempty"` // single|multi
	Actions                []string            `yaml:"actions,omitempty" json:"actions,omitempty"`
	ClaimOwnCreated        string              `yaml:"claim_own_created,omitempty" json:"claim_own_created,omitempty"`
	AutoAssign             *autoAssignConfig   `yaml:"auto_assign,omitempty" json:"auto_assign,omitempty"`
	RequiresAssignedBefore []string            `yaml:"requires_assigned_before,omitempty" json:"requires_assigned_before,omitempty"`
}

func (AssignmentPattern) Expand(ctx ExpandContext) (capir.EntityCapabilities, error) {
	var cfg assignmentConfig
	if err := decodeParams("assignment", ctx.Params, &cfg); err != nil {
		return capir.EntityCapabilities{}, err
	}

	e := ctx.Entity.Name

	// PAT-002: mode must be non-empty and valid enum.
	if strings.TrimSpace(string(cfg.Mode)) == "" {
		return capir.EntityCapabilities{}, fmt.Errorf(
			"entity %s: assignment requires non-empty mode (PAT-002)", e)
	}
	validModes := map[assignMode]bool{ReassignOwnerMode: true, AssigneeFieldMode: true}
	if !validModes[cfg.Mode] {
		return capir.EntityCapabilities{}, fmt.Errorf(
			"entity %s: assignment mode %q not in [reassign_owner, assignee_field] (PAT-002)",
			e, cfg.Mode)
	}

	// PAT-002: field must be non-empty.
	if strings.TrimSpace(cfg.Field) == "" {
		return capir.EntityCapabilities{}, fmt.Errorf(
			"entity %s: assignment requires non-empty field (PAT-002)", e)
	}

	// PAT-003: field must exist on host entity.
	if !hasHostField(ctx.Entity.Fields, cfg.Field) {
		return capir.EntityCapabilities{}, fmt.Errorf(
			"entity %s: assignment field %q does not exist on the host (PAT-003)",
			e, cfg.Field)
	}

	// PAT-002: actions default + validation.
	actions := cfg.Actions
	if len(actions) == 0 {
		actions = []string{"assign", "reassign"}
	}
	validActions := map[string]bool{"assign": true, "reassign": true, "claim": true}
	for _, a := range actions {
		if !validActions[a] {
			return capir.EntityCapabilities{}, fmt.Errorf(
				"entity %s: assignment action %q not in [assign, reassign, claim] (PAT-002)",
				e, a)
		}
	}

	// PAT-002: if "claim" in actions → claim_own_created must be valid.
	hasClaim := false
	for _, a := range actions {
		if a == "claim" {
			hasClaim = true
			break
		}
	}
	if hasClaim {
		coc := cfg.ClaimOwnCreated
		if coc == "" {
			coc = "deny" // default
		}
		validCOC := map[string]bool{"deny": true, "allow": true, "tenant": true}
		if !validCOC[coc] {
			return capir.EntityCapabilities{}, fmt.Errorf(
				"entity %s: claim_own_created %q must be [deny, allow, tenant] (PAT-002)",
				e, coc)
		}
	}

	// PAT-003: group_field only when allow_group=true, must exist on host.
	if cfg.AllowGroup && cfg.GroupField != "" {
		if !hasHostField(ctx.Entity.Fields, cfg.GroupField) {
			return capir.EntityCapabilities{}, fmt.Errorf(
				"entity %s: assignment group_field %q does not exist on the host (PAT-003)",
				e, cfg.GroupField)
		}
	}

	// PAT-002: multiplicity must be valid.
	multiplicity := cfg.Multiplicity
	if multiplicity == "" {
		multiplicity = "single"
	}
	validMultiplicity := map[string]bool{"single": true, "multi": true}
	if !validMultiplicity[multiplicity] {
		return capir.EntityCapabilities{}, fmt.Errorf(
			"entity %s: assignment multiplicity %q not in [single, multi] (PAT-002)",
			e, multiplicity)
	}

	return capir.EntityCapabilities{
		Entity:   e,
		Patterns: []string{"assignment"},
		Assignment: &capir.AssignmentCapabilities{
			Mode:            string(cfg.Mode),
			Field:           cfg.Field,
			GroupField:      cfg.GroupField,
			AllowGroup:      cfg.AllowGroup,
			Multiplicity:    multiplicity,
			Actions:         actions,
			ClaimOwnCreated: cfg.ClaimOwnCreated,
		},
	}, nil
}
