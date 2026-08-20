package pattern

import (
	"fmt"
	"sort"

	"github.com/Alan/SoftwareCompiler/internal/capir"
)

// FieldSecurityPattern declares field-level read visibility on the host entity
// (the readable_by subset). See docs/patterns/field-security.md and
// patterns/registry/field-security.yaml for the full multi-dimensional spec;
// only the readable_by dimension is projected in the current compiler. The
// field axis is orthogonal to rbac's object/action axis and to ownership/
// org-scope/sharing (SF-24).
type FieldSecurityPattern struct{}

func (FieldSecurityPattern) Name() string { return "field-security" }

type fieldSecurityConfig struct {
	Fields []struct {
		Field      string   `yaml:"field" json:"field"`
		ReadableBy []string `yaml:"readable_by" json:"readable_by"`
	} `yaml:"fields" json:"fields"`
}

func (FieldSecurityPattern) Expand(ctx ExpandContext) (capir.EntityCapabilities, error) {
	var cfg fieldSecurityConfig
	if err := decodeParams("field-security", ctx.Params, &cfg); err != nil {
		return capir.EntityCapabilities{}, err
	}
	if len(cfg.Fields) == 0 {
		return capir.EntityCapabilities{}, fmt.Errorf(
			"entity %s: field-security requires a non-empty fields list (PAT-002)", ctx.Entity.Name)
	}

	grants := make([]capir.FieldGrant, 0, len(cfg.Fields))
	seen := map[string]bool{}
	for _, item := range cfg.Fields {
		if item.Field == "" {
			return capir.EntityCapabilities{}, fmt.Errorf(
				"entity %s: field-security field name must not be empty (PAT-002)", ctx.Entity.Name)
		}
		if seen[item.Field] {
			return capir.EntityCapabilities{}, fmt.Errorf(
				"entity %s: field-security field %q is duplicated (PAT-002)", ctx.Entity.Name, item.Field)
		}
		if len(item.ReadableBy) == 0 {
			return capir.EntityCapabilities{}, fmt.Errorf(
				"entity %s: field-security field %q requires a non-empty readable_by (PAT-002)",
				ctx.Entity.Name, item.Field)
		}
		if !hasHostField(ctx.Entity.Fields, item.Field) {
			return capir.EntityCapabilities{}, fmt.Errorf(
				"entity %s: field-security field %q does not exist on the host (PAT-003)",
				ctx.Entity.Name, item.Field)
		}
		seen[item.Field] = true

		roles := append([]string(nil), item.ReadableBy...)
		sort.Strings(roles)
		grants = append(grants, capir.FieldGrant{Field: item.Field, ReadableBy: roles})
	}

	return capir.EntityCapabilities{
		Entity:      ctx.Entity.Name,
		Patterns:    []string{"field-security"},
		FieldGrants: grants,
	}, nil
}
