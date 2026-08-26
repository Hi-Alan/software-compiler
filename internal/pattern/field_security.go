package pattern

import (
	"fmt"
	"regexp"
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

	// Computed-field reference ban (schema-prep B8, WD-32): a computed /
	// expression / formula field MUST NOT reference an FLS-constrained field
	// unless the result field is itself declared with readable_by ⊆ every
	// referenced constrained field's readable_by (explicit constraint
	// inheritance). Referenced identifiers are extracted from the CEL
	// expression and matched against host field names — an approximation
	// that may over-match non-field symbols but never misses field names.
	if err := validateFieldSecurityComputedBan(ctx, grants); err != nil {
		return capir.EntityCapabilities{}, err
	}

	return capir.EntityCapabilities{
		Entity:      ctx.Entity.Name,
		Patterns:    []string{"field-security"},
		FieldGrants: grants,
	}, nil
}

var fieldSecurityIdentPattern = regexp.MustCompile(`[A-Za-z_][A-Za-z0-9_]*`)

func validateFieldSecurityComputedBan(ctx ExpandContext, grants []capir.FieldGrant) error {
	constrainedReadable := make(map[string]map[string]bool, len(grants))
	for _, g := range grants {
		m := map[string]bool{}
		for _, r := range g.ReadableBy {
			m[r] = true
		}
		constrainedReadable[g.Field] = m
	}

	for _, hf := range ctx.Entity.Fields {
		if hf.Computed == "" {
			continue
		}
		var refs []string
		seenRef := map[string]bool{}
		for _, ident := range fieldSecurityIdentPattern.FindAllString(hf.Computed, -1) {
			if ident == hf.Name || seenRef[ident] {
				continue
			}
			if _, isConstrained := constrainedReadable[ident]; !isConstrained {
				continue
			}
			if !hasHostField(ctx.Entity.Fields, ident) {
				continue
			}
			seenRef[ident] = true
			refs = append(refs, ident)
		}
		if len(refs) == 0 {
			continue
		}
		resultRoles, declared := constrainedReadable[hf.Name]
		violated := !declared
		if declared {
			// Inheritance: result readable_by MUST be a subset of every
			// referenced constrained field's readable_by.
			for r := range resultRoles {
				for _, ref := range refs {
					if !constrainedReadable[ref][r] {
						violated = true
					}
				}
			}
		}
		if violated {
			return fmt.Errorf(
				"entity %s: field-security computed field %q references constrained field(s) %v without inheriting their constraints (PAT-003)",
				ctx.Entity.Name, hf.Name, refs)
		}
	}
	return nil
}
