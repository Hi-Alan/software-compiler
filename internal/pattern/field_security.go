package pattern

import (
	"regexp"
	"sort"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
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
	Fields []fieldSecurityItem `yaml:"fields" json:"fields"`
}

// fieldSecurityItem represents one FLS constraint item from registry YAML.
type fieldSecurityItem struct {
	Field string `yaml:"field" json:"field"`

	ReadableBy []string `yaml:"readable_by" json:"readable_by"`
	WritableBy []string `yaml:"writable_by,omitempty" json:"writable_by,omitempty"`
	Floor      []string `yaml:"floor,omitempty" json:"floor,omitempty"`
	Ceiling    []string `yaml:"ceiling,omitempty" json:"ceiling,omitempty"`
	Admin      string   `yaml:"admin,omitempty" json:"admin,omitempty"` // overlay|off

	Mask       *capir.MaskConfig       `yaml:"mask,omitempty" json:"mask,omitempty"`             // P0: degraded presentation
	Exportable string                  `yaml:"exportable,omitempty" json:"exportable,omitempty"` // P0: "inherit_readable" | "false" | role[] serialized
	Searchable *capir.SearchableConfig `yaml:"searchable,omitempty" json:"searchable,omitempty"` // P1: search/filter permission controls
	Storage    *capir.StorageConfig    `yaml:"storage,omitempty" json:"storage,omitempty"`       // P1: encrypt_at_rest, key_ref, classification
	When       []capir.WhenOverride    `yaml:"when,omitempty" json:"when,omitempty"`             // P3: state-driven visibility overrides

	Profile string `yaml:"profile,omitempty" json:"profile,omitempty"` // P2: profile name reference
}

func (FieldSecurityPattern) Expand(ctx ExpandContext) (capir.EntityCapabilities, error) {
	var cfg fieldSecurityConfig
	if err := decodeParams("field-security", ctx.Params, &cfg); err != nil {
		return capir.EntityCapabilities{}, err
	}
	if len(cfg.Fields) == 0 {
		return capir.EntityCapabilities{}, diagnostic.Failf("PAT-002",
			"entity %s: field-security requires a non-empty fields list", ctx.Entity.Name)
	}

	grants := make([]capir.FieldGrant, 0, len(cfg.Fields))
	seen := map[string]bool{}
	for _, item := range cfg.Fields {
		if item.Field == "" {
			return capir.EntityCapabilities{}, diagnostic.Failf("PAT-002",
				"entity %s: field-security field name must not be empty", ctx.Entity.Name)
		}
		if seen[item.Field] {
			return capir.EntityCapabilities{}, diagnostic.Failf("PAT-002",
				"entity %s: field-security field %q is duplicated", ctx.Entity.Name, item.Field)
		}

		// If profile is specified, resolve it later (near-wins override).
		profileName := item.Profile

		// At least one dimension must be declared.
		hasDimension := len(item.ReadableBy) > 0 || len(item.WritableBy) > 0 ||
			item.Mask != nil || item.Exportable != "" || item.Searchable != nil ||
			item.Storage != nil || len(item.When) > 0

		if !hasDimension && profileName == "" {
			return capir.EntityCapabilities{}, diagnostic.Failf("PAT-002",
				"entity %s: field-security field %q requires at least one dimension or a profile",
				ctx.Entity.Name, item.Field)
		}

		if len(item.ReadableBy) > 0 {
			readableRoles := append([]string(nil), item.ReadableBy...)
			sort.Strings(readableRoles)
			grants = append(grants, capir.FieldGrant{
				Field:         item.Field,
				ReadableBy:    readableRoles,
				WritableBy:    normalizeRoleSlice(item.WritableBy),
				Mask:          item.Mask,
				Exportable:    resolveExportable(item.Exportable, readableRoles),
				Searchable:    item.Searchable,
				Storage:       item.Storage,
				WhenOverrides: item.When,
				ProfileName:   profileName,
			})
		} else {
			// writable_by only (no readable_by) — still valid but writable implies reader.
			writableRoles := append([]string(nil), item.WritableBy...)
			sort.Strings(writableRoles)
			grants = append(grants, capir.FieldGrant{
				Field:         item.Field,
				WritableBy:    writableRoles,
				Mask:          item.Mask,
				Exportable:    resolveExportable(item.Exportable, nil),
				Searchable:    item.Searchable,
				Storage:       item.Storage,
				WhenOverrides: item.When,
				ProfileName:   profileName,
			})
		}

		if !hasHostField(ctx.Entity.Fields, item.Field) {
			return capir.EntityCapabilities{}, diagnostic.Failf("PAT-003",
				"entity %s: field-security field %q does not exist on the host",
				ctx.Entity.Name, item.Field)
		}
		seen[item.Field] = true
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

// resolveExportable returns the resolved exportable value.
// "inherit_readable" → empty string (default); "false" → literal; explicit role[] as-is.
func resolveExportable(exp string, readableBy []string) string {
	if exp == "" || exp == "inherit_readable" {
		return "" // default — no projection needed; export follows readable_by semantics.
	}
	return exp // "false" or explicit role[] serialized (target handles parsing).
}

// normalizeRoleSlice returns a sorted, deduplicated role slice.
func normalizeRoleSlice(roles []string) []string {
	if len(roles) == 0 {
		return nil
	}
	sorted := append([]string(nil), roles...)
	sort.Strings(sorted)
	return sorted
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
			return diagnostic.Failf("PAT-003",
				"entity %s: field-security computed field %q references constrained field(s) %v without inheriting their constraints",
				ctx.Entity.Name, hf.Name, refs)
		}
	}
	return nil
}
