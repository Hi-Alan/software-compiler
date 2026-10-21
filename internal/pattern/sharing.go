package pattern

import (
	"fmt"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

// SharingPattern grants record-level flat exception access via a share table.
// It composes with ownership/org-scope via monotone OR (RFC-0001, G10).
type SharingPattern struct{}

func (SharingPattern) Name() string { return "sharing" }

type sharingConfig struct {
	Via              string   `yaml:"via" json:"via"`
	Predicate        string   `yaml:"predicate" json:"predicate"`
	RecordTypes      []string `yaml:"record_types" json:"record_types"`
	Actions          []string `yaml:"actions" json:"actions"`
	RecordIDField    string   `yaml:"record_id_field" json:"record_id_field"`
	RecordTypeField  string   `yaml:"record_type_field" json:"record_type_field"`
	Subject          string   `yaml:"subject" json:"subject"`
	AccessLevelField string   `yaml:"access_level_field" json:"access_level_field"`
}

func (SharingPattern) Expand(ctx ExpandContext) (capir.EntityCapabilities, error) {
	var cfg sharingConfig
	if err := decodeParams("sharing", ctx.Params, &cfg); err != nil {
		return capir.EntityCapabilities{}, err
	}

	// PAT-002: predicate is the core grant expression — must be non-empty.
	predicate := cfg.Predicate
	if strings.TrimSpace(predicate) == "" {
		return capir.EntityCapabilities{}, diagnostic.Failf("PAT-002",
			"entity %s: sharing requires non-empty predicate",
			ctx.Entity.Name)
	}

	// PAT-003: via entity name must be non-empty.
	if strings.TrimSpace(cfg.Via) == "" {
		return capir.EntityCapabilities{}, diagnostic.Failf("PAT-003",
			"entity %s: sharing requires via (share entity name)",
			ctx.Entity.Name)
	}

	// Defaults per registry YAML.
	recordTypes := cfg.RecordTypes
	if len(recordTypes) == 0 {
		recordTypes = []string{ctx.Entity.Name}
	}
	actions := cfg.Actions
	if len(actions) == 0 {
		actions = []string{"read"}
	}
	recordIDField := cfg.RecordIDField
	if recordIDField == "" {
		recordIDField = "record_id"
	}
	recordTypeField := cfg.RecordTypeField
	if recordTypeField == "" {
		recordTypeField = "record_type"
	}

	return capir.EntityCapabilities{
		Entity:   ctx.Entity.Name,
		Patterns: []string{"sharing"},
		FieldGrants: []capir.FieldGrant{{
			Name: fmt.Sprintf("sharing:%s", cfg.Via),
			Predicate: fmt.Sprintf(
				"exists %s where %s = host.id AND %s IN (%s) AND %s",
				cfg.Via, recordIDField, recordTypeField, toQuotedList(recordTypes), predicate),
			Actions: actions,
			Compose: "monotone_or",
		}},
	}, nil
}

// toQuotedList produces a comma-separated quoted list for CEL-like predicates.
func toQuotedList(items []string) string {
	quoted := make([]string, len(items))
	for i, it := range items {
		quoted[i] = fmt.Sprintf("%q", it)
	}
	return strings.Join(quoted, ",")
}
