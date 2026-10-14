package tir2

// Frontend is the client-shaped v2 target IR. Sources: CapIR pages/menus/APIs
// + DP L1/L4 (key sets are DP's; the frontend types are fixed in Lower from L2
// and the interface contracts — Wire never rewrites them).
type Frontend struct {
	App   App    `yaml:"app"`
	Pages []Page `yaml:"pages"`
	Menus []Menu `yaml:"menus,omitempty"`
	APIs  []API  `yaml:"apis,omitempty"`
	// Pending mirrors Backend.Pending (plus the PS overlay stages, which the
	// v2 pipeline does not consume yet).
	Pending []string `yaml:"pending,omitempty"`
}

// Page is one frontend page. The Kind closed set expands per §8 to
// list | form | detail | dashboard; this batch's live set is list | form —
// the crud pattern's only emissions. detail/dashboard have no producer
// until DP L1 detail views exist (constraint 4), so they are neither
// declared nor registered yet; the registration comes with the batch that
// makes them live.
type Page struct {
	Derives []DeriveAction `yaml:"derives,omitempty"`
	// Kind is the view kind; this batch's live set is list | form.
	Kind string `yaml:"kind"`
	// Mode is create | edit, only on form pages, carried from CapIR
	// PageCap.Mode — the pattern states which of the two form routes this
	// page is, so consumers need not re-derive it from Path.
	Mode   string `yaml:"mode,omitempty"`
	Entity string `yaml:"entity"`
	Label  string `yaml:"label"`
	Path   string `yaml:"path"`
	// API names the API client entry the page consumes.
	API string `yaml:"api"`
	// Search / SearchFields are the list page's keyword-search surface
	// (CapIR PageCap, v1 fallback chain unchanged).
	Search       string   `yaml:"search,omitempty"`
	SearchFields []string `yaml:"search_fields,omitempty"`
	// Columns are the list-page columns; Fields the form fields. Both are
	// logical names resolved against the entity's read shape / input
	// contract.
	Columns []PageCol   `yaml:"columns,omitempty"`
	Fields  []PageField `yaml:"fields,omitempty"`
	// Lifecycle carries the state-machine facts the client needs: the state
	// field and the legal edges, from which transition buttons narrow
	// (v1 form.vue behavior, unchanged).
	Lifecycle *PageLifecycle `yaml:"lifecycle,omitempty"`
	// Blocks are the form page's field-group sections, projected from the
	// Presentation Spec's view groups/blocks (presentation.ProjectV2,
	// MaterializeBlocks — the same source v1's projectForm used). Empty on
	// list pages and on form pages whose PS declares no groups.
	Blocks []PageBlock `yaml:"blocks,omitempty"`
}

// PageBlock is one portable form-page section: a named group of the page's
// fields, in render order. Source: the Presentation Spec view's groups/blocks
// via presentation.MaterializeBlocks; Type is always "field-group" in v0.
// This is the v2 carrier for the fact v1's tir.PageBlock carried — the shape
// (id/type/title/fields, same yaml tags) is copied verbatim so the v1 and v2
// frontend IRs state the same block fact the same way.
type PageBlock struct {
	ID     string   `yaml:"id"`
	Type   string   `yaml:"type"` // field-group
	Title  string   `yaml:"title,omitempty"`
	Fields []string `yaml:"fields"`
}

// PageLifecycle is the client-side slice of an entity's state machine.
// Sources: CapIR Lifecycle (field, transitions, field rules). FieldRules is
// the per-state form-narrowing slice (S3a-2): the target disables fields
// outside the state's editable set and marks its required fields.
type PageLifecycle struct {
	Field       string                              `yaml:"field"`
	Transitions []TransitionRule                    `yaml:"transitions"`
	FieldRules  map[string]LifecycleStateFieldRules `yaml:"field_rules,omitempty"`
}

// PageCol is one list column. Source: CapIR ListColumns + DP L1 read keys,
// plus the emphasis overlay: Emphasis is NOT a BIR fact, it comes from the
// Presentation Spec (presentation.ProjectV2), not the lowering.
//
// Format/Parts/CellExpr are the composed-column carrier (ps:compose). They are
// the same three fields with the same yaml tags as v1's tir.PageCol
// (internal/tir/types.go:343-346), copied verbatim — the owner's ruling is
// "tir2 载体照搬 v1 (含 CellExpr)", so both frontend IRs state a composed
// column the same way and the target's render function is the pre-baked
// expression v1 renders, never re-derived by the target.
type PageCol struct {
	Name  string `yaml:"name"`
	Label string `yaml:"label,omitempty"`
	// Type is the declared BIR type name (spelling-free); "compose" for a
	// composed column (the PS column kind, not a BIR scalar type).
	Type string `yaml:"type,omitempty"`
	// Emphasis is the column's visual emphasis (primary|secondary|muted|
	// status), projected from the PS view's ColSpec.Emphasis. Empty means
	// the column keeps its default styling.
	Emphasis string `yaml:"emphasis,omitempty"`
	// Presentation-spec projections (X6), verbatim from v1's tir.PageCol:
	Format   string   `yaml:"format,omitempty"`    // semantic template e.g. "{name} · {level}"
	Parts    []string `yaml:"parts,omitempty"`     // BIR field names for a composed column
	CellExpr string   `yaml:"cell_expr,omitempty"` // generated JS expression for composed columns
}

// PageField is one form field. Source: CapIR FormFields + input contract
// InputField + DP L1 write keys. The type/enum/ref facts are what the target's
// widget registry (the nine type-keyed controls) selects and fills from.
type PageField struct {
	Scale    *int         `yaml:"scale,omitempty"`
	Currency string       `yaml:"currency,omitempty"`
	Unit     string       `yaml:"unit,omitempty"`
	Numeric  *NumericSpec `yaml:"numeric,omitempty"`
	Name     string       `yaml:"name"`
	Label    string       `yaml:"label,omitempty"`
	// Type is the declared BIR type name.
	Type string `yaml:"type,omitempty"`
	// Required mirrors the field contract; RequiredInMode can narrow it per
	// form mode (batch that lands form pages decides).
	Required bool `yaml:"required,omitempty"`
	// Readonly marks a control the user must not edit directly: computed
	// fields and the lifecycle state field (v1 behavior).
	Readonly bool     `yaml:"readonly,omitempty"`
	Values   []string `yaml:"values,omitempty"`
	// Selector is the catalog binding a reference select populates itself
	// from (target entity, option source path, display column, sentinel /
	// sort fields, and the reveal sibling when the catalog declares one).
	Selector *Selector `yaml:"selector,omitempty"`
}

// Selector is the lookup-catalog binding of a reference form control.
// Sources: CapIR target entity (CatalogMeta facts) + input contract (reveal)
// + naming (option source path, display column).
type Selector struct {
	// Entity is the referenced catalog entity; Label its human label.
	Entity string `yaml:"entity"`
	Label  string `yaml:"label,omitempty"`
	// Path is the catalog's resource path segment (naming.ResourcePath) the
	// option loader fetches.
	Path string `yaml:"path"`
	// Display is the display field (logical); DisplayColumn its physical
	// column on the catalog table.
	Display       string `yaml:"display"`
	DisplayColumn string `yaml:"display_column"`
	// SentinelField / SortField are the catalog's sentinel flag and option
	// order fields (logical names).
	SentinelField string `yaml:"sentinel_field,omitempty"`
	SortField     string `yaml:"sort_field,omitempty"`
	// RevealField / RevealLabel name the sibling field revealed when the
	// chosen option is a sentinel row, and its label.
	RevealField string `yaml:"reveal_field,omitempty"`
	RevealLabel string `yaml:"reveal_label,omitempty"`
}

// Menu is one sidebar navigation entry. Source: CapIR MenuCap.
type Menu struct {
	Title string `yaml:"title"`
	Path  string `yaml:"path"`
	// Icon is an abstract key; the target vocabulary spells it.
	Icon string `yaml:"icon,omitempty"`
}

// API is one frontend API client entry. Source: CapIR APICap. Transitions
// marks that the entity carries transition routes, so the client gains the
// transition call (v1 api.ts behavior).
type API struct {
	DeriveActions []string `yaml:"derive_actions,omitempty"`
	Name          string   `yaml:"name"`
	Entity        string   `yaml:"entity"`
	Base          string   `yaml:"base"`
	Transitions   bool     `yaml:"transitions,omitempty"`
}
