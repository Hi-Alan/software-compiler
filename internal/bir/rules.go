package bir

import "sort"

// IdentifierRules is the machine-readable form of the identifier spellings the
// BIR validator enforces. The Web UI validates before it writes so a normal
// edit never reaches the server as a guaranteed rejection; exporting the
// regexes here keeps the two sides reading one source instead of a copied
// table. The validator and this export both reference the package-level
// patterns, so a change to either is a change to both.
type IdentifierRules struct {
	AppName        string   `json:"app_name"`
	EntityName     string   `json:"entity_name"`
	MemberName     string   `json:"member_name"`
	ActionName     string   `json:"action_name"`
	CapabilityName string   `json:"capability_name"`
	ReservedFields []string `json:"reserved_fields"`
}

// IdentifierRulesMeta returns the identifier contract for the Editor export.
func IdentifierRulesMeta() IdentifierRules {
	reserved := make([]string, 0, len(reservedSystemFieldNames))
	for name := range reservedSystemFieldNames {
		reserved = append(reserved, name)
	}
	sort.Strings(reserved)
	return IdentifierRules{
		AppName:        memberNamePattern.String(),
		EntityName:     entityNamePattern.String(),
		MemberName:     memberNamePattern.String(),
		ActionName:     actionNamePattern.String(),
		CapabilityName: capabilityNamePattern.String(),
		ReservedFields: reserved,
	}
}

// EdgeRules is the machine-readable form of the edge-attribute closed sets and
// the on_delete space each strength admits (spec/02-kernel.md §2.5.1). The
// validator's validateRelationStrength is the authority; this table names the
// same space for the editor's choice lists. `reparent` is deliberately not in
// the per-strength lists: it is legal only on a self-referential edge, which is
// a relation between two declarations rather than a value in one closed set.
type EdgeRules struct {
	Strengths                   []string            `json:"strengths"`
	OnDelete                    []string            `json:"on_delete"`
	StrengthOnDelete            map[string][]string `json:"strength_on_delete"`
	ReparentSelfReferentialOnly bool                `json:"reparent_self_referential_only"`
}

// EdgeRulesMeta returns the edge contract for the Editor export.
func EdgeRulesMeta() EdgeRules {
	strengths := sortedKeys(allowedStrengths)
	onDelete := sortedKeys(allowedOnDelete)
	return EdgeRules{
		Strengths: strengths,
		OnDelete:  onDelete,
		StrengthOnDelete: map[string][]string{
			"lookup":        {"restrict", "set_null"},
			"master_detail": {"restrict", "cascade"},
		},
		ReparentSelfReferentialOnly: true,
	}
}

func sortedKeys(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for key := range set {
		out = append(out, key)
	}
	sort.Strings(out)
	return out
}
