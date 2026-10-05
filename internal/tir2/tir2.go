// Package tir2 is the v2 Target IR: the portable technical shape the S3a
// lowering (internal/lower) produces and the S3b target vocabulary renders.
//
// It is the sc-mini TIR design re-grounded on the parent project's contracts
// (S3-0 report §3): where CapIR says what the application can do, tir2 says
// how the chosen target will do it — storage columns, endpoints, routes,
// pages. The old internal/tir stays untouched until the S3d cutover; the two
// packages coexist behind the --pipeline switch.
//
// One rule holds across the whole package (task S3a architecture constraints
// 2 and 6): tir2 states structural facts — a declared type, a column, a rule —
// and never the spelling a particular language, framework, or storage engine
// gives them. No Type field carries a per-language or per-dialect spelling
// (the tokens the acceptance grep bans — internal/tir2/spelling_test.go
// enforces this durably): Type fields carry the declared BIR type name, and
// the target vocabulary (S3b) owns every spelling decision. A tir2 carrying a
// spelling would be an IR only one target could read.
//
// Provenance (S3-0-decisions D4): tir2 nodes do not embed SourceRefs. CapIR
// keeps the full trace (including the input contract's field-level Source),
// and the v2 TIR may gain an optional side-car trace file at lowering time if
// PROC-TRACE-001 coverage requires it — that decision lands with the first
// lowering batch, not in these type definitions.
//
// Physical names: column and table names derived by the lowering from the
// cross-target naming conventions (internal/naming) are structural facts like
// sc-mini's, not language spellings. CapIR never carries them (hard input
// contract constraint); tir2 is the first layer where they exist.
//
// STATUS (S3a-0): type skeleton only. Nothing populates or consumes these
// types yet; the first lowering batch (S3a-1: crud / lookup / lifecycle)
// fills and locks the v2 IR goldens, and per-batch capability carriers land
// with their batches (see the per-type batch annotations).
package tir2

// Backend is the server-shaped v2 target IR.
//
// Field sources: App/Entities/Endpoints/Relations from CapIR (the input
// contract plus the capability sections); authorization shapes from DP L1–L3
// (S3a-3); nothing here reads the BIR (S3-0 §7.4.2: lower ↛ bir).
type Backend struct {
	App      App      `yaml:"app"`
	Entities []Entity `yaml:"entities"`
	// Endpoints are the resource access points with their structured
	// validation, carried from CapIR EndpointCap plus DP L1 write projections.
	Endpoints []Endpoint `yaml:"endpoints"`
	// Relations are the resolved edges: both the BIR-declared edges (input
	// contract) and the pattern-projected ones (CapIR EntityRelations).
	Relations []Relation `yaml:"relations"`
	// Transitions are the state machines the server enforces (S3a-2:
	// independent transition routes — the v1 shape confirmed by S3-0 §10.4 /
	// V6 must be reproduced, not reinvented).
	Transitions []Transition `yaml:"transitions,omitempty"`
	// Guards will carry structured closed-set predicates for rules that must
	// compile to more than one runtime (S3-0-decisions D1). Landed with the
	// batch that first lowers them; deliberately absent now so the closed-set
	// values arrive together with the products they change.
	Guards []Guard `yaml:"guards,omitempty"`
}

// App carries the shell metadata shared by both v2 IRs. Source: CapIR AppMeta.
type App struct {
	Name  string `yaml:"name"`
	Title string `yaml:"title"`
}

// Entity is one storage entity. Sources: input contract (field table,
// resolved ListColumns/FormFields), CapIR capability sections (catalog
// metadata, tree, pagination).
type Entity struct {
	// Name is the entity's own name; each target spells identifiers by its
	// own convention, so the IR records the name, not the spelling.
	Name  string `yaml:"name"`
	Label string `yaml:"label"`
	// Table is the physical table name derived by the lowering from the
	// cross-target naming convention (naming.TableName). It is a structural
	// fact, not a storage-engine spelling.
	Table string `yaml:"table"`
	// Catalog marks a lookup catalog entity; the lookup metadata (display,
	// sentinel, sort fields) comes from CapIR CatalogRole/DisplayField/
	// SentinelField/SortField and lands with S3a-1.
	Catalog bool    `yaml:"catalog,omitempty"`
	Fields  []Field `yaml:"fields"`
	// Searchable names the field a keyword search filters on (CapIR
	// PageCap.Search/SearchFields). Empty when the entity has no search.
	Searchable string `yaml:"searchable,omitempty"`
}

// Field is one storage field with every structural fact a target template
// needs. Sources: input contract InputField (required/unique/enum/scale/
// currency/unit/visibility tiers), Enrichment (physical column).
type Field struct {
	// Name is the logical wire name (snake_case business name).
	Name string `yaml:"name"`
	// Column is the physical column name derived by the lowering (structural
	// fact; the spelling rules it uses live in internal/naming).
	Column string `yaml:"column"`
	// Type is the declared BIR type name only. No language or SQL spelling
	// ever appears here.
	Type     string `yaml:"type"`
	Label    string `yaml:"label,omitempty"`
	Required bool   `yaml:"required,omitempty"`
	Unique   bool   `yaml:"unique,omitempty"`
	// Enum is the closed value set; empty for non-enum types.
	Enum []string `yaml:"enum,omitempty"`
	// Scale is the effective fractional-digit count for decimal/money/
	// quantity (normalized in the input contract).
	Scale *int `yaml:"scale,omitempty"`
	// Currency / Unit are the money / quantity satellite facts (S3-0-decisions
	// V7: the satellite keys are part of the type and appear unconditionally).
	Currency string `yaml:"currency,omitempty"`
	Unit     string `yaml:"unit,omitempty"`
	// WriteOnly / Sensitive are the visibility tiers (S3-0-decisions §3.3).
	// They trim read closures and silence the field's JSON key; they never
	// touch the storage schema. Landed here in the skeleton because they are
	// type-level facts the input contract already carries; the products that
	// must change when they are declared are locked in their lowering batch.
	WriteOnly bool `yaml:"write_only,omitempty"`
	Sensitive bool `yaml:"sensitive,omitempty"`
	// NoList / NoForm are the per-surface trim flags (sc-mini additions,
	// S3-0 §3.3). Sources: PS/DP surface decisions.
	NoList bool `yaml:"no_list,omitempty"`
	NoForm bool `yaml:"no_form,omitempty"`
	// Ref is set on reference fields.
	Ref *Ref `yaml:"ref,omitempty"`
	// Display is set on reference fields whose target is a catalog: the label
	// column the backend exposes so no client resolves a foreign key itself
	// (S3-0-decisions V2). Source: CapIR DisplayField.
	Display *Display `yaml:"display,omitempty"`
}

// Ref describes a reference field's target facts. Sources: input contract
// InputRef (target, strength, on_delete) + naming (foreign key column).
type Ref struct {
	// Entity is the referenced entity name.
	Entity string `yaml:"entity"`
	// Table / Column are the physical derivations (structural facts).
	Table  string `yaml:"table"`
	Column string `yaml:"column"`
	// Strength is the RFC-0005 ownership strength (lookup | master_detail).
	Strength string `yaml:"strength"`
	// OnDelete is the effective delete behavior (input contract
	// EffectiveOnDelete: explicit value, else master_detail → cascade, else
	// empty = the database's own RESTRICT).
	OnDelete string `yaml:"on_delete,omitempty"`
	// RevealField names the conditionally revealed sibling field (lookup
	// sentinel semantics).
	RevealField string `yaml:"reveal_field,omitempty"`
}

// Display describes the joined display value of a reference.
type Display struct {
	// Column is the projected label column on this table (e.g. a joined
	// alias derived by the lowering).
	Column string `yaml:"column"`
	// Source is the display column on the referenced table (CapIR
	// DisplayField; a logical name).
	Source string `yaml:"source"`
	// SentinelColumn is set when the catalog declares a sentinel flag, so
	// reveal rules can be evaluated.
	SentinelColumn string `yaml:"sentinel_column,omitempty"`
}

// Endpoint is a backend access point. Sources: CapIR EndpointCap (resource,
// style, path, parameter, actions, guards) + DP L1 (write contracts, S3a-1+).
type Endpoint struct {
	// Resource is the entity the endpoint serves.
	Resource string `yaml:"resource"`
	// Style is the endpoint family (e.g. rest); the closed set is owned by
	// the CapIR expansion and lands with the lowering batch.
	Style string `yaml:"style"`
	// Path is the API path derived from the naming conventions.
	Path string `yaml:"path"`
	// Parameter is the path parameter name for item routes, empty on
	// collection-only endpoints.
	Parameter string `yaml:"parameter,omitempty"`
	// Actions is the exposed action vocabulary (the CRUD closed set plus
	// lifecycle verbs with their batch).
	Actions []string `yaml:"actions"`
	// Transitions marks the lifecycle transition routes this endpoint carries
	// (S3a-2; the v1 shape is an independent POST …/transitions/{action}).
	Transitions bool `yaml:"transitions,omitempty"`
}

// Relation is one resolved edge between two entities. Sources: input
// contract InputRelation / InputRef + CapIR EntityRelations (pattern-
// projected parent_field / line_order_field).
type Relation struct {
	Name string `yaml:"name"`
	From string `yaml:"from"`
	To   string `yaml:"to"`
	// Column is the FK column on the child table (physical derivation).
	Column string `yaml:"column"`
	// Kind is collection | reference.
	Kind string `yaml:"kind"`
	// Strength is lookup | master_detail.
	Strength string `yaml:"strength"`
	// OnDelete is the effective delete behavior (same rule as Ref).
	OnDelete string `yaml:"on_delete,omitempty"`
	// ParentField / LineOrderField are the master-detail pattern projections.
	ParentField    string `yaml:"parent_field,omitempty"`
	LineOrderField string `yaml:"line_order_field,omitempty"`
}

// Transition is one state machine the target enforces. Sources: CapIR
// Lifecycle (field, states, initial, transitions, terminal states, field
// rules).
type Transition struct {
	Entity  string   `yaml:"entity"`
	Field   string   `yaml:"field"`
	Initial string   `yaml:"initial"`
	States  []string `yaml:"states"`
	// Terminal lists terminal states; moves out of them are rejected (the
	// v1-equivalent lifecycle semantics, S3a-2).
	Terminal []string         `yaml:"terminal,omitempty"`
	Rules    []TransitionRule `yaml:"rules"`
	// FieldRules are the per-state editable/required sets (CapIR
	// Lifecycle.FieldRules).
	FieldRules map[string]LifecycleStateFieldRules `yaml:"field_rules,omitempty"`
}

// TransitionRule is one legal edge. A move that is not listed is rejected.
type TransitionRule struct {
	From   string `yaml:"from"`
	To     string `yaml:"to"`
	Action string `yaml:"action"`
}

// LifecycleStateFieldRules mirrors capir.LifecycleStateFieldRules: the
// field-level constraints for one lifecycle state.
type LifecycleStateFieldRules struct {
	Editable []string `yaml:"editable,omitempty"`
	Required []string `yaml:"required,omitempty"`
}

// Guard is a placeholder for the structured closed-set predicate carrier
// (S3-0-decisions D1): one declaration, compiled into every runtime that must
// evaluate it (frontend disabled state, SQL, backend guard). Its concrete
// shape lands with the first lowering batch that projects it — defined now
// only as the mount point so the Backend/Guards field is not a dead end.
type Guard struct {
	// Name / Entity locate the rule; Kind selects the closed-set predicate
	// family; Message is the author-facing text.
	Name    string `yaml:"name"`
	Entity  string `yaml:"entity"`
	Kind    string `yaml:"kind"`
	Message string `yaml:"message,omitempty"`
}

// Frontend is the client-shaped v2 target IR. Sources: CapIR pages/menus/APIs
// + DP L1/L4 (key sets are DP's; the frontend types are fixed in Lower from L2
// and the interface contracts — Wire never rewrites them).
type Frontend struct {
	App   App    `yaml:"app"`
	Pages []Page `yaml:"pages"`
	Menus []Menu `yaml:"menus,omitempty"`
	APIs  []API  `yaml:"apis,omitempty"`
}

// Page is one frontend page. The Kind closed set expands per §8 to
// list | form | detail | dashboard with Mode create|edit (detail and mode
// land with their batches; the key-set split GetKeys ≠ ListKeys comes with
// them).
type Page struct {
	// Kind is the view kind: list | form | detail | dashboard (§8 closed
	// set; conformance closed-set coverage registers it with its batch).
	Kind string `yaml:"kind"`
	// Mode is create | edit, only on form pages.
	Mode   string `yaml:"mode,omitempty"`
	Entity string `yaml:"entity"`
	Label  string `yaml:"label"`
	Path   string `yaml:"path"`
	// API names the API client entry the page consumes.
	API string `yaml:"api"`
	// Columns are the list-page columns; Fields the form fields. Both are
	// logical names resolved against DP key sets.
	Columns []PageCol   `yaml:"columns,omitempty"`
	Fields  []PageField `yaml:"fields,omitempty"`
}

// PageCol is one list column. Source: CapIR ListColumns + DP L1 read keys.
type PageCol struct {
	Name  string `yaml:"name"`
	Label string `yaml:"label,omitempty"`
	// Type is the declared BIR type name (spelling-free).
	Type string `yaml:"type,omitempty"`
}

// PageField is one form field. Source: CapIR FormFields + DP L1 write keys.
type PageField struct {
	Name  string `yaml:"name"`
	Label string `yaml:"label,omitempty"`
	// Type is the declared BIR type name.
	Type string `yaml:"type,omitempty"`
	// Required mirrors the field contract; RequiredInMode can narrow it per
	// form mode (batch that lands form pages decides).
	Required bool `yaml:"required,omitempty"`
	// Ref is set on reference fields for the selector widget.
	Ref *Ref `yaml:"ref,omitempty"`
}

// Menu is one sidebar navigation entry. Source: CapIR MenuCap.
type Menu struct {
	Title string `yaml:"title"`
	Path  string `yaml:"path"`
	// Icon is an abstract key; the target vocabulary spells it.
	Icon string `yaml:"icon,omitempty"`
}

// API is one frontend API client entry. Source: CapIR APICap.
type API struct {
	Name   string `yaml:"name"`
	Entity string `yaml:"entity"`
	Base   string `yaml:"base"`
}
