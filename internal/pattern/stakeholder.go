package pattern

import (
	"sort"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

type StakeholderPattern struct{}

func (StakeholderPattern) Name() string { return "stakeholder" }

// OrgEdgeMatrixEntry represents a per-role/org edge with optional actions.
type OrgEdgeMatrixEntry struct {
	Rel     string   `yaml:"rel" json:"rel"`                             // role code with org subject
	L1Role  string   `yaml:"l1_role,omitempty" json:"l1_role,omitempty"` // single value
	Actions []string `yaml:"actions" json:"actions"`                     // default [read]
}

// DerivedRule represents L2-D virtual roles derived from l1_roles + predicate.
type DerivedRule struct {
	Role      string   `yaml:"role" json:"role"`
	L1Roles   []string `yaml:"l1_roles,omitempty" json:"l1_roles,omitempty"`
	Predicate string   `yaml:"predicate,omitempty" json:"predicate,omitempty"`
}

type stakeholderConfig struct {
	Roles []struct {
		Code        string `yaml:"code" json:"code"`
		Cardinality string `yaml:"cardinality,omitempty" json:"cardinality,omitempty"`
		Label       string `yaml:"label,omitempty" json:"label,omitempty"`
	} `yaml:"roles" json:"roles"`
	SubjectTypes []string `yaml:"subject_types" json:"subject_types"`
	Actions      []string `yaml:"actions" json:"actions"`
	GrantActions []string `yaml:"grant_actions" json:"grant_actions"` // uniform channel
	EdgeOverride *bool    `yaml:"edge_override" json:"edge_override,omitempty"`
	// NEW: Dual-channel monotone_OR channels (registry L183-192)
	OrgEdgeMatrix []OrgEdgeMatrixEntry `yaml:"org_edge_matrix" json:"org_edge_matrix"`
	Derived       []DerivedRule        `yaml:"derived" json:"derived"`
}

var validSubjectTypes = map[string]bool{"user": true, "org": true, "group": true}
var validCardinalities = map[string]bool{"one": true, "many": true}

func (StakeholderPattern) Expand(ctx ExpandContext) (capir.EntityCapabilities, error) {
	var cfg stakeholderConfig
	if err := decodeParams("stakeholder", ctx.Params, &cfg); err != nil {
		return capir.EntityCapabilities{}, err
	}

	var diags []error
	hasValidRole := false
	for i, role := range cfg.Roles {
		if role.Code == "" {
			diags = append(diags, diagnostic.Failf("PAT-002",
				"entity %s: roles[%d].code must be non-empty", ctx.Entity.Name, i))
			continue
		}
		if role.Cardinality != "" && !validCardinalities[role.Cardinality] {
			diags = append(diags, diagnostic.Failf("PAT-002",
				"entity %s: roles[%d].cardinality %q must be \"one\" or \"many\"",
				ctx.Entity.Name, i, role.Cardinality))
		}
		hasValidRole = true
	}

	subjectTypes := cfg.SubjectTypes
	if len(subjectTypes) == 0 {
		subjectTypes = []string{"user"}
	}
	for _, st := range subjectTypes {
		if !validSubjectTypes[st] {
			diags = append(diags, diagnostic.Failf("PAT-002",
				"entity %s: subject_types item %q not in [user, org, group]",
				ctx.Entity.Name, st))
		}
	}

	actions := cfg.Actions
	if len(actions) == 0 {
		actions = []string{"appoint", "remove"}
	}

	if !hasValidRole {
		diags = append(diags, diagnostic.Failf("PAT-002",
			"entity %s: roles must have at least one entry with non-empty code",
			ctx.Entity.Name))
	}
	if len(diags) > 0 {
		return capir.EntityCapabilities{}, diags[0]
	}

	roleCodes := make([]capir.StakeholderRoles, len(cfg.Roles))
	for i, r := range cfg.Roles {
		roleCodes[i] = capir.StakeholderRoles{
			Code:        r.Code,
			Cardinality: r.Cardinality,
			Label:       r.Label,
		}
	}

	// ── NEW: Dual-channel monotone_OR grant injection (registry L183-192) ──
	var allGrantActions []string

	// Channel 1: top-level grant_actions (uniform for all roles).
	if len(cfg.GrantActions) > 0 {
		allGrantActions = append(allGrantActions, cfg.GrantActions...)
	}

	// Channel 2: org_edge_matrix[*].actions (per-entry actions list).
	for _, e := range cfg.OrgEdgeMatrix {
		if len(e.Actions) == 0 {
			e.Actions = []string{"read"} // registry default L86
		}
		allGrantActions = append(allGrantActions, e.Actions...)
	}

	// Deduplicate + sort for determinism.
	allGrantActions = appendUnique(nil, allGrantActions...)
	sort.Strings(allGrantActions)

	return capir.EntityCapabilities{
		Entity:   ctx.Entity.Name,
		Patterns: []string{"stakeholder"},
		Stakeholder: &capir.StakeholderCapabilities{
			Roles:            roleCodes,
			SubjectTypes:     subjectTypes,
			ActionVocabulary: actions,
			GrantActions:     allGrantActions, // ← union from both channels
		},
	}, nil
}
