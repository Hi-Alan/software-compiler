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
	ID     string `yaml:"id"`
	Entity string `yaml:"entity"`
	Kind   string `yaml:"kind"` // list | form | api
	// Mode is a form's create|edit intent (see EffectiveMode). Empty on list
	// and api declarations, which the schema forbids from carrying it.
	Mode     string         `yaml:"mode,omitempty"`
	Columns  []ColSpec      `yaml:"columns,omitempty"`
	Fields   []string       `yaml:"fields,omitempty"`
	Groups   []FieldGroup   `yaml:"groups,omitempty"`
	Blocks   []BlockSpec    `yaml:"blocks,omitempty"`
	Includes []IncludeEntry `yaml:"includes,omitempty"`
}

// Form modes. A form either creates a record or edits one, and the distinction
// is what makes it a consumer of the entity read: an edit form PREFILLS from
// the entity GET, a create form writes without reading. sc-mini states this as
// its ModeCreate / ModeEdit pair (internal/capir/types.go).
const (
	ModeCreate = "create"
	ModeEdit   = "edit"
)

// EffectiveMode returns the view's form mode, resolving the ABSENT case.
//
// ⚠️ Absent means `edit`, which is the OPPOSITE of sc-mini's implicit rule
// (its wire_readshape.go skips every mode that is not `edit`, so a mode-less
// view there would be skipped — except that its presentation validator makes a
// form's mode MANDATORY, PRES006, so the case cannot arise). The divergence is
// a compatibility choice: both PS fixtures already in the tree declare form
// views with no mode, so reading absent as `create` would silently drop their
// forms out of the L2 GetKeys aggregate and change artifacts nobody re-declared.
// Reading it as `edit` keeps every pre-existing declaration meaning exactly
// what it meant, so the only thing this field can change is a PS that states
// `mode: create` out loud. The cost is real and is recorded rather than
// hidden: a form view that means create and omits the field still counts as an
// edit consumer, so the over-wide GetKeys survives until the declaration says
// otherwise. See docs/planning/integrate-sc-mini/reports/R15-form-mode.md.
func (v View) EffectiveMode() string {
	if v.Mode == "" {
		return ModeEdit
	}
	return v.Mode
}

// PrefillsEntity reports whether this form view consumes the entity read — the
// one predicate the L2 GetKeys aggregate asks. A non-form view never prefills
// (a list view reads the list endpoint, an api declaration is its own surface),
// so the predicate is only meaningful for kind=form and says so rather than
// letting a list view pass it by default.
func (v View) PrefillsEntity() bool {
	return v.Kind == "form" && v.EffectiveMode() == ModeEdit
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
