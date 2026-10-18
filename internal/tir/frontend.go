package tir

// Frontend is the client-shaped v2 target IR. Sources: CapIR pages/menus/APIs
// + DP L1/L4 (key sets are DP's; the frontend types are fixed in Lower from L2
// and the interface contracts — Wire never rewrites them).
type Frontend struct {
	App   App    `yaml:"app"`
	Pages []Page `yaml:"pages"`
	Menus []Menu `yaml:"menus,omitempty"`
	APIs  []API  `yaml:"apis,omitempty"`
	// I18N is the i18n structure (S6b-B). Nil when the application declares
	// no `locales:` — the section is optional and an absent one must not
	// change the IR of an application that does not use i18n.
	I18N *I18N `yaml:"i18n,omitempty"`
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
	// Relations are the page's cross-slot relations (S6a,
	// theory/INTERACTION.md §2.3), projected from the validated declarations
	// by presentation.ProjectRelations. Empty until a PS declares some, which
	// is every page in the tree today.
	Relations []PageRelation `yaml:"relations,omitempty"`
	// Layout is the page's region tree (S6a batch 2, INTERACTION.md §9.5),
	// projected from the validated declaration by presentation.ProjectLayouts.
	//
	// A PageLayout pointer rather than a value because an ABSENT layout and an
	// EMPTY one are different facts: absent means the page arranges itself the
	// way it always has, while an empty tree would be a declaration that
	// arranges nothing — which the validator refuses (PRES-053: the record table
	// must be placed exactly once). Nil is the additive case.
	Layout *PageLayout `yaml:"layout,omitempty"`
	// AdditionalPage marks a page the presentation layer APPENDED as an
	// author-declared page of its own (a view that states `path`, materialized
	// by presentation.projectPagesV2). It is a statement about where the page
	// came from — the author declared another page, rather than the pattern
	// generating the screen the entity always has — and NOT a statement about
	// what the page renders or what its file is called.
	//
	// It decides one thing: whether the page may be folded into a sibling's
	// component file when the two happen to render the same content (see
	// render/v2 pageStems). An author who declares a page asked for a page; two
	// pages that are equal by accident are still two pages.
	//
	// Every page the pattern emits keeps the zero value, which is why the flag
	// cannot change the artifact of an application that declares none. It is
	// `yaml:"-"` because it is not a fact of the emitted IR: a page read back
	// from ir/frontend.ir.yaml is a page set, and which of those pages a
	// declaration added is a fact of the declaration, not of the artifact.
	AdditionalPage bool `yaml:"-"`
}

// PageLayout is the frontend IR carrier for one page's region tree. Its shape
// is the NORMALIZED tree: whichever authoring form the author used, the frontend
// reads this one, so the legacy synthesis is a compiler fact rather than
// something every target re-derives (and re-derives differently).
type PageLayout struct {
	// Type is template | arrange | blocks | main — the four node shapes. It
	// decides which fields below are meaningful.
	Type string `yaml:"type"`
	// Mode / Side are set on template nodes. Side additionally on side-main, and
	// empty on every other mode (a side on a stack is a field no template has a
	// rule for).
	Mode string `yaml:"mode,omitempty"`
	Side string `yaml:"side,omitempty"`
	// Arrange / Columns are set on arrange nodes. Columns is defaulted for a
	// grid, because a grid with no column count has no geometry.
	Arrange string `yaml:"arrange,omitempty"`
	Columns int    `yaml:"columns,omitempty"`
	// Slots is the children IN ORDER. It is a list of named edges rather than a
	// map because this document is compared byte for byte against a golden, and
	// a map's iteration order is not a fact a golden may depend on. The order is
	// the mode's declared slot order, fixed once at parse time.
	Slots []PageLayoutSlot `yaml:"slots,omitempty"`
	// Blocks are the page's regions in tree order, each with its resolved id.
	Blocks []PageLayoutBlock `yaml:"blocks,omitempty"`
	// Legacy marks a tree the compiler SYNTHESIZED from a legacy blocks
	// declaration. It is carried so a reader of the emitted page can tell a
	// derived nesting from an authored one — the artifact otherwise cannot
	// answer "why is there a sidebar inside the bottom slot".
	Legacy bool `yaml:"legacy,omitempty"`
}

// PageLayoutSlot is one named child edge of a template or arrange node.
type PageLayoutSlot struct {
	Name string     `yaml:"name"`
	Node PageLayout `yaml:"node"`
}

// PageLayoutBlock is one region: its resolved identity and kind. The region's
// DATA is not here — it comes from the L4 wire contract's stats/breakdown /
// filter-bar / related-list shapes (internal/projection/wire), and a layout that
// carried its own copy of what a region measures would be a second source for
// the reporting pattern's fact.
//
// What IS here is the region's SELECTION: which of the layer-supplied facts it
// shows. That is the split D-pres-6 draws — stat-bar and breakdown-table name
// no metric (the reporting pattern owns that), filter-bar names the fields it
// filters on out of L3's closed set, related-list names the relation it lists.
// A name here is a request the layers below answer or refuse; it is never the
// answer itself, which is why Filter carries field NAMES and not field types,
// and Related carries a relation NAME and not a row set.
type PageLayoutBlock struct {
	ID    string `yaml:"id"`
	Kind  string `yaml:"kind"`
	Title string `yaml:"title,omitempty"`
	// Filter names the fields a filter-bar filters on, in declaration order.
	// Empty means the whole L3 closed set for the host entity — a bar that
	// names nothing is not a bar over nothing, it is a bar over everything the
	// list action accepts, which is the same set the list request may send.
	Filter []string `yaml:"filter,omitempty"`
	// Related names the relation a related-list lists, read off the host
	// entity's own collection edges. Empty on every kind but related-list.
	Related string `yaml:"related,omitempty"`
}

// PageRelation is the frontend IR carrier for one validated cross-slot
// relation. It carries the class because the class decides two different
// things downstream, and collapsing them would make the frontend indistinguishable
// from a business rule:
//
//   - a rule-bound relation's Predicate is the closed-set form read off the
//     bound BIR constraint, so the shell and the server guard state one rule;
//   - an advisory relation's Predicate is frontend-only by construction — the
//     same shape, but nothing in the backend IR corresponds to it, which is
//     exactly what "not a business error when the API is called directly" means.
type PageRelation struct {
	Kind   string `yaml:"kind"`
	Class  string `yaml:"class"`
	Source string `yaml:"source,omitempty"`
	Target string `yaml:"target,omitempty"`
	Effect string `yaml:"effect,omitempty"`
	// Binding is the BIR constraint a rule-bound relation renders. Carried so
	// the emitted code names the rule it is showing rather than only its
	// condition — the author reads the binding and knows which BIR rule moved.
	Binding string `yaml:"binding,omitempty"`
	// When is the closed-set predicate driving the relation. Never CEL, never a
	// script: the frontend has exactly one evaluator and it understands the
	// ten operators of the shared closed set.
	When *RelationPredicate `yaml:"when,omitempty"`
	// ServerOnly marks a relation whose condition has no closed-set form, so
	// the client renders the relation's kind and effect with no dynamic guard.
	// The rule is still enforced — server-side — which is why this is carried
	// rather than inferred from an absent When.
	ServerOnly bool `yaml:"server_only,omitempty"`
	// Advisory marks the frontend-only channel. The backend IR carries no
	// corresponding check, and the T0 assertion pins that absence.
	Advisory bool `yaml:"advisory,omitempty"`
}

// RelationPredicate is the closed-set condition of a PageRelation. It is a
// distinct type from the BIR-side predicate on purpose: the two are the same
// ten operators, but one states a rule the server enforces and the other states
// a condition the browser evaluates, and a shared struct would let a later
// change to one silently widen the other.
type RelationPredicate struct {
	Field  string   `yaml:"field"`
	Op     string   `yaml:"op"`
	Values []string `yaml:"values,omitempty"`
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
// "tir 载体照搬 v1 (含 CellExpr)", so both frontend IRs state a composed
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
