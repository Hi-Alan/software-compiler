// Package prespec contains portable Presentation Spec data without any IR or rendering dependencies.
package prespec

// Spec mirrors schemas/presentation.spec.schema.yaml (X6).
type Spec struct {
	Version string `yaml:"version"`
	App     string `yaml:"app"`
	Views   []View `yaml:"views"`
}

// View is one declaration in the Presentation Spec. It is either a screen
// (kind list|form, which carries a page) or an API surface with no page at all
// (kind api, which declares a granted field set and nothing else).
//
// The kind is what the declaration is FOR, not what it renders: pages are
// derived from CapIR/Pattern, never from this spec, so `api` costs no page.
// There is no audience marker — internal-vs-external is deployment
// configuration, not an artifact fact.
type View struct {
	ID       string         `yaml:"id"`
	Entity   string         `yaml:"entity"`
	Kind     string         `yaml:"kind"` // list | form | api
	Columns  []ColSpec      `yaml:"columns,omitempty"`
	Fields   []string       `yaml:"fields,omitempty"`
	Groups   []FieldGroup   `yaml:"groups,omitempty"`
	Blocks   []BlockSpec    `yaml:"blocks,omitempty"`
	Includes []IncludeEntry `yaml:"includes,omitempty"`
}

// FieldGroup is a form field section (syntax sugar for a field-group block).
type FieldGroup struct {
	ID     string   `yaml:"id"`
	Title  string   `yaml:"title,omitempty"`
	Fields []string `yaml:"fields"`
}

// BlockSpec is a portable page block (v0: field-group only).
type BlockSpec struct {
	ID     string   `yaml:"id"`
	Type   string   `yaml:"type"`
	Title  string   `yaml:"title,omitempty"`
	Fields []string `yaml:"fields"`
}

// IncludeEntry declares a projection slice of a related entity.
type IncludeEntry struct {
	Relation string   `yaml:"relation"` // MUST ∈ host BIR declared relations (validated at DP Pass)
	Fields   []string `yaml:"fields"`   // ⊆ target entity fields; ∩ authorized_set
	Limit    *int     `yaml:"limit,omitempty"`
	OrderBy  []string `yaml:"order_by,omitempty"`
	Depth    int      `yaml:"depth,omitempty"` // default 1; max 5 (hard ceiling)
}

// DefaultDepth returns the effective depth (default 1, hard-ceiling 5).
func (ie *IncludeEntry) DefaultDepth() int {
	if ie.Depth <= 0 {
		return 1
	}
	if ie.Depth > 5 {
		return -1 // sentinel: exceeds ceiling, DP Pass must emit PRES-PROJ-004
	}
	return ie.Depth
}

// ColSpec is one column within a list view.
type ColSpec struct {
	Name     string   `yaml:"name"`
	Label    string   `yaml:"label"`
	Kind     string   `yaml:"kind,omitempty"` // compose
	Parts    []string `yaml:"parts,omitempty"`
	Format   string   `yaml:"format,omitempty"`
	Emphasis string   `yaml:"emphasis,omitempty"` // primary|secondary|muted|status
}
