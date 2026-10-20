// Package tir is the v2 Target IR: the portable technical shape the S3a
// lowering (internal/lower) produces and the S3b target vocabulary renders.
//
// It is the sc-mini TIR design re-grounded on the parent project's contracts
// (S3-0 report §3): where CapIR says what the application can do, tir says
// how the chosen target will do it — storage columns, endpoints, routes,
// pages. ⚠️ This paragraph once read "the old internal/tir stays untouched
// until the S3d cutover; the two packages coexist behind the --pipeline
// switch" — it no longer holds: the v1 pipeline and its internal/tir were
// removed in the S3d batch B cutover (commit 5a6c19b), and this package was
// renamed tir2 → tir in the C1 rename (commit a589e9d). It is now the only
// tir package.
//
// One rule holds across the whole package (task S3a architecture constraints
// 2 and 6): tir states structural facts — a declared type, a column, a rule —
// and never the spelling a particular language, framework, or storage engine
// gives them. No Type field carries a per-language or per-dialect spelling
// (the tokens the acceptance grep bans — internal/tir/spelling_test.go
// enforces this durably): Type fields carry the declared BIR type name, and
// the target vocabulary (S3b) owns every spelling decision. A tir carrying a
// spelling would be an IR only one target could read.
//
// Provenance (S3-0-decisions D4): tir nodes do not embed SourceRefs. CapIR
// keeps the full trace (including the input contract's field-level Source),
// and the v2 TIR may gain an optional side-car trace file at lowering time if
// PROC-TRACE-001 coverage requires it — that decision lands with the first
// lowering batch, not in these type definitions.
//
// Physical names: column and table names derived by the lowering from the
// cross-target naming conventions (internal/naming) are structural facts like
// sc-mini's, not language spellings. CapIR never carries them (hard input
// contract constraint); tir is the first layer where they exist.
//
// STATUS (S3a-2): the crud / lookup / lifecycle / crud-behaviors(soft_delete)
// batch populates the storage, endpoint, transition, page and menu carriers and
// locks the first v2 IR goldens (backend.ir.yaml / frontend.ir.yaml);
// S3a-2 adds the relation completions (master-detail projections, tree
// hierarchy), the terminal-state deny guard (Endpoint.Guards) and the
// lifecycle field-rule enforcement (Endpoint.StateRules,
// PageLifecycle.FieldRules — GAP-006 closed on the v2 side).
// S3a-3 adds the authorization face: the policy product's remaining axes
// (RequiredOwner/OwnershipTarget, SoD), the second Guard family
// (ownership_deny), the multi-company partition policy, the record-level row
// grants (org-scope's closed-set scope predicates, sharing's structured
// skeleton), and the field-level authorization dimensions (field-security:
// readable/writable role sets, mask, exportable, searchable, when overrides)
// with the D1/D2 classification applied to the read shapes, pages, search and
// validation surfaces.
// Still unpopulated by design: CEL transition guards (single-runtime rules
// stay in their CEL carriers per D1), detail/dashboard page kinds and form
// mode (constraint 4: their producer — DP L1 detail views — does not exist
// yet), and the capability carriers of later batches (each lands with its
// batch, README §4 discipline 5).
package tir

// Backend is the server-shaped v2 target IR.
//
// Field sources: App/Entities/Endpoints/Relations from CapIR (the input
// contract plus the capability sections); DP L1–L3 shapes (write projections,
// authorization key sets) land with their batches and never read the BIR
// (S3-0 §7.4.2: lower ↛ bir).
type Backend struct {
	App      App      `yaml:"app"`
	Entities []Entity `yaml:"entities"`
	// Endpoints are the resource access points with their structured
	// validation, carried from CapIR EndpointCap plus the input contract's
	// field table (DP L1 write projections land with their batch).
	Endpoints []Endpoint `yaml:"endpoints"`
	// Relations are the resolved edges: both the BIR-declared edges (input
	// contract) and the pattern-projected ones (CapIR EntityRelations).
	Relations []Relation `yaml:"relations"`
	// Transitions are the state machines the server enforces. S3a-1 filled
	// them for plain chains (v1-equivalent: independent transition routes +
	// the direct-state-update rejection — S3-0 §10.4 / V6); S3a-2 completes
	// the enforcement side: terminal states deny update/delete through the
	// serving endpoint's Guards, and the field rules narrow the update
	// contract through the endpoint's StateRules (GAP-006 closed on the v2
	// side).
	Transitions []Transition `yaml:"transitions,omitempty"`
	// Reporting carries the per-entity reporting capabilities (S4-B,
	// RFC-0018): the lowered metrics / ranges / dimensions / breakdowns of
	// every host that declares the pattern, in document order. See
	// reporting.go.
	Reporting []EntityReporting `yaml:"reporting,omitempty"`
	// Services is the application-level Declared Service registry (S5-B,
	// RFC-0019): the contract facts the target spells into its language. No
	// route, endpoint, or caller is generated for a service this round —
	// the only consumer is the S5b Action effect reference. See service.go.
	Services []Service `yaml:"services,omitempty"`
	// I18N is the i18n structure (S6b-B). Nil when the application declares
	// no `locales:`. See i18n.go.
	I18N *I18N `yaml:"i18n,omitempty"`
	// Pending lists, deterministically sorted and deduplicated, the
	// capabilities an input declared that this batch's lowering did not lower
	// (e.g. "pattern:tree"), plus the pipeline stages not wired into v2 yet
	// (e.g. "dp:l2", "ps:overlay"). Explicit pending, never silent absence:
	// the v2 goldens lock this list so an unimplemented capability cannot
	// masquerade as a lowered one.
	Pending []string `yaml:"pending,omitempty"`
}

// App carries the shell metadata shared by both v2 IRs. Source: CapIR AppMeta.
type App struct {
	Name  string `yaml:"name"`
	Title string `yaml:"title"`
}

// Entity is one storage entity. Sources: input contract (field table,
// resolved ListColumns/FormFields), CapIR capability sections (catalog
// metadata, search, delete semantics, pagination caps).
type Entity struct {
	// Name is the entity's own name; each target spells identifiers by its
	// own convention, so the IR records the name, not the spelling.
	Name  string `yaml:"name"`
	Label string `yaml:"label"`
	// Table is the physical table name derived by the lowering from the
	// cross-target naming convention (naming.TableName). It is a structural
	// fact, not a storage-engine spelling.
	Table string `yaml:"table"`
	// Catalog marks a lookup catalog entity (CapIR CatalogRole); the resolved
	// display/sentinel/sort facts ride along.
	Catalog *CatalogMeta `yaml:"catalog,omitempty"`
	Fields  []Field      `yaml:"fields"`
	// ReadShape is the response shape the api resource serializes. S3a-1
	// derives it from the input contract's resolved FormFields plus the
	// managed/system fields (the v1 buildResource shape); the DP L2 ReadShape
	// becomes its source when DP lands (S1 keeps GetKeys ≡ ListKeys until
	// detail views exist, S3-0 §11).
	ReadShape ReadShape `yaml:"read_shape"`
	// Indexes are the secondary indexes the lowering derives: the physical
	// unique constraints a declared `unique` field requires (BIR §3.1 /
	// L2-FTS-008) and the keyword-search column, mirroring the v1 table
	// builder.
	Indexes []Index `yaml:"indexes,omitempty"`
	// SoftDelete / DeletedAtColumn carry the crud-behaviors soft-delete
	// policy (CapIR DeleteSemantics == "soft_delete"): the target emits the
	// deleted_at column and the model trait when set. Hard delete is the
	// default and needs no marker.
	SoftDelete      bool   `yaml:"soft_delete,omitempty"`
	DeletedAtColumn string `yaml:"deleted_at_column,omitempty"`
	// OptimisticLock / OptimisticLockField carry the crud-behaviors update
	// gate (CapIR OptimisticLock + OptimisticLockField): when set, the target
	// MUST compare the named version field on update. The pattern layer
	// already conjoins the CEL guard onto the update endpoint, but a guard
	// expression alone does not name the field in the target IR, so a target
	// that reads the IR (rather than the guard string) could not tell which
	// column the compare is on. Zero on every IR today — no shipped input
	// declares optimistic_lock (the crud-behaviors slot is exercised only by
	// pattern-level tests) — so this is a carrier, not a behavior change.
	OptimisticLock      bool   `yaml:"optimistic_lock,omitempty"`
	OptimisticLockField string `yaml:"optimistic_lock_field,omitempty"`
	// Tree is the self-referential hierarchy (CapIR tree pattern, S3a-2).
	// Nil when the entity is not a tree host.
	Tree *Tree `yaml:"tree,omitempty"`
}

// Tree is one entity's self-referential hierarchy (S3a-2). Sources: CapIR
// HasTree/RootMode/OnDeleteChildren/MaxDepth/QueryIntents plus the self
// collection edge's ParentField. The parent self-reference FK and the
// children collection edge on Backend.Relations carry the physical side
// (self_tree marker, mapped on_delete).
type Tree struct {
	// RootMode is forest | single_root (the closed set is owned by the tree
	// pattern's param validation; both values are pattern-projected, not
	// input-injected, so they are golden-locked rather than registered —
	// same blind-spot family as Page.Kind, S3a-1 report §6.2).
	RootMode string `yaml:"root_mode"`
	// ParentField names the self reference the hierarchy hangs from.
	ParentField string `yaml:"parent_field"`
	// OnDeleteChildren is the declared intermediate-node delete policy:
	// restrict | cascade | reparent (verbatim; the FK-mapped clause lives on
	// the relation edges).
	OnDeleteChildren string `yaml:"on_delete_children"`
	// MaxDepth is the declared depth bound; nil = unbounded.
	MaxDepth *int64 `yaml:"max_depth,omitempty"`
	// QueryIntents are the traversal intents the target must implement
	// (list_roots / list_children / subtree / path_to_root / ancestors),
	// derived by the tree pattern from the root mode.
	QueryIntents []string `yaml:"query_intents"`
	// ValidationKinds are the runtime data checks the target must reject on
	// this host's tree edges (acyclic / not_self_parent /
	// not_descendant_parent / root_mode), projected by the tree pattern.
	// They are the declared sibling of QueryIntents: like the traversal
	// intents they are compile-time intent only and the target owns
	// enforcement, but a declared check that never leaves the CapIR is a
	// capability the IR cannot express at all, so they ride beside it.
	ValidationKinds []string `yaml:"validation_kinds,omitempty"`
}

// CatalogMeta is the resolved lookup-catalog metadata of an entity. Sources:
// CapIR CatalogRole/DisplayField/SentinelField/SortField/AllowInactive (the
// lookup pattern normalizes the defaults) + naming (the display column).
type CatalogMeta struct {
	// Role is the catalog role closed set; "lookup_catalog" is its only live
	// value in this batch.
	Role string `yaml:"role"`
	// DisplayField is the selector-label field (logical name); DisplayColumn
	// is its physical column on this table.
	DisplayField  string `yaml:"display_field"`
	DisplayColumn string `yaml:"display_column"`
	// SentinelField is the boolean flag marking protected sentinel rows;
	// SortField orders selector options.
	SentinelField string `yaml:"sentinel_field,omitempty"`
	SortField     string `yaml:"sort_field,omitempty"`
	// AllowInactive permits referencing rows an inactive discriminator marks
	// inactive (CapIR lookup param; needs the discriminator to expand).
	AllowInactive bool `yaml:"allow_inactive,omitempty"`
	// CodeField is the stable Kernel key field the catalog is addressed by
	// (CapIR CodeField; empty = not declared). It is the sibling of
	// DisplayField on a different axis — DisplayField is the human label,
	// CodeField the stable identity a saved reference pins — so it rides as
	// its own field rather than being folded into the display pair.
	CodeField string `yaml:"code_field,omitempty"`
}

// ReadShape is one entity's response key set (the api_resource carrier).
type ReadShape struct {
	// ListKeys are the keys a collection response carries; GetKeys the keys
	// an item response carries. S1 keeps the two identical (S3-0 §11); the
	// split arrives with detail views (constraint 4).
	ListKeys []ReadKey `yaml:"list_keys"`
	GetKeys  []ReadKey `yaml:"get_keys"`
	// AuthTrimmed names the fields trimmed from both key sets because their
	// visibility tier (write_only/sensitive) excludes them from every read
	// closure (S3-0-decisions §3.3), or because the field-level authorization
	// classified them as cropped (S3a-3: restricted and no declared role may
	// read them — D1/D2; the trim is reversible at runtime only through the
	// FieldAuthorizations below). It is the normalized trace of the trim, so
	// "this key is missing on purpose" is checkable.
	AuthTrimmed []string `yaml:"auth_trimmed,omitempty"`
	// FieldAuthorizations names the restricted fields that stay in both key
	// sets because a declared role may read them (D2's reachable verdict),
	// with the roles that may read each. The target's serializer filters per
	// subject at runtime; without this record a kept restricted field would
	// be returned to every subject. Sorted by field name. Source: CapIR
	// FieldGrants (field-security) classified against the entity's rbac role
	// table.
	FieldAuthorizations []FieldAuthorization `yaml:"field_authorizations,omitempty"`
}

// FieldAuthorization is one restricted field kept in the read shape subject to
// per-subject runtime filtering, with the roles that may read it. Mirrors the
// DP-side projection.FieldAuthorization (S1); the lowering derives it from
// CapIR FieldGrants until DP L1–L3 join the v2 pipeline (S3c), at which point
// the classification reads the DP result and this derivation retires.
type FieldAuthorization struct {
	Field      string   `yaml:"field"`
	ReadableBy []string `yaml:"readable_by"`
}

// ReadKey is one response key. Sources: input contract InputField + naming
// (column); Computed/Expression from the declared CEL computed (server
// evaluates, response carries the result).
type ReadKey struct {
	ConstValue string `yaml:"const_value,omitempty"`
	Name       string `yaml:"name"`
	Column     string `yaml:"column"`
	// Type is the declared BIR type name (spelling-free).
	Type       string `yaml:"type"`
	Computed   bool   `yaml:"computed,omitempty"`
	Expression string `yaml:"expression,omitempty"`
}

// Index is a secondary index over physical columns.
type Index struct {
	Columns []string `yaml:"columns"`
	// Unique marks the index as a physical uniqueness constraint rather than
	// a plain lookup index. Source: a scalar field's declared `unique`
	// (BIR §3.1, L2-FTS-008); the flag is the structural fact, and the
	// constraint's spelling belongs to the target template.
	Unique bool `yaml:"unique,omitempty"`
}

// Field is one storage field with every structural fact a target template
// needs. Sources: input contract InputField (required/unique/enum/scale/
// currency/unit/visibility tiers), Enrichment (physical column).
type Field struct {
	StorageType string       `yaml:"storage_type,omitempty"`
	Origin      string       `yaml:"origin,omitempty"`
	ConstValue  string       `yaml:"const_value,omitempty"`
	Numeric     *NumericSpec `yaml:"numeric,omitempty"`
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
	// Locales / Fallback are the localized_string semantic parameters
	// (RFC-0007 §11.5 C1). They carry declaration facts only: the physical
	// column, its document shape and the storage strategy are the target's
	// storage.i18n vocabulary and never appear in the IR (§11.6).
	Locales  []string `yaml:"locales,omitempty"`
	Fallback string   `yaml:"fallback,omitempty"`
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
	// System marks a recipe-injected column that no BIR field declares:
	// the surrogate id and the timestamps (v1 lower.go injects them into
	// every table and resource shape).
	System bool `yaml:"system,omitempty"`
	// Ref is set on reference fields.
	Ref *Ref `yaml:"ref,omitempty"`
	// Display is set on reference fields whose target is a catalog: the label
	// column the backend exposes so no client resolves a foreign key itself
	// (S3-0-decisions V2). Source: CapIR DisplayField.
	Display *Display `yaml:"display,omitempty"`
	// WritableBy is the field-level write authorization (field-security,
	// S3a-3): the roles that may write the field. A write grant says nothing
	// about who may read, so it never trims a read closure on its own.
	// Source: CapIR FieldGrants[].WritableBy.
	WritableBy []string `yaml:"writable_by,omitempty"`
	// Mask is the degraded-presentation policy for unauthorized readers
	// (field-security, S3a-3). Declared structural fact; no v1 counterpart
	// exists — the masking runtime semantics are new capability and land with
	// their render batch (S3b) and T12a coverage. Source: CapIR
	// FieldGrants[].Mask.
	Mask *MaskPolicy `yaml:"mask,omitempty"`
	// Exportable is the export-axis grant (field-security, S3a-3):
	// "inherit_readable" | "false" | a serialized role list (the CapIR
	// declaration, verbatim). Source: CapIR FieldGrants[].Exportable.
	Exportable string `yaml:"exportable,omitempty"`
	// Searchable is the search/filter permission control (field-security,
	// S3a-3). Source: CapIR FieldGrants[].Searchable.
	Searchable *SearchablePolicy `yaml:"searchable,omitempty"`
	// WhenOverrides are the state-driven visibility overrides (field-security,
	// S3a-3): in one of States, the readable/writable role sets replace the
	// field's own. Source: CapIR FieldGrants[].WhenOverrides (D1: when rides
	// the structured side — the state membership is closed-set and the role
	// sets are plain names).
	WhenOverrides []WhenOverride `yaml:"when_overrides,omitempty"`
}

// MaskPolicy is the field's degraded-presentation configuration (field-security,
// S3a-3). Default is a closed set: omit | null_mask | error. Rules map role
// sets to masking strategies.
type MaskPolicy struct {
	Default string     `yaml:"default"`
	Rules   []MaskRule `yaml:"rules,omitempty"`
}

// MaskRule maps one role set to a masking strategy (partial | full_placeholder),
// with the partial-reveal configuration when the strategy is partial.
type MaskRule struct {
	Roles    []string `yaml:"roles"`
	Strategy string   `yaml:"strategy"`
	Reveal   *Reveal  `yaml:"reveal,omitempty"`
}

// Reveal is the partial-reveal configuration (last_n | first_n | fixed_length,
// with the visible-character count).
type Reveal struct {
	Mode  string `yaml:"mode"`
	Count int    `yaml:"count"`
}

// SearchablePolicy is the field's search/filter permission control
// (field-security, S3a-3). Exact/Fuzzy carry the CapIR declaration verbatim
// ("false" | "inherit_readable" | a serialized role list); the declaration
// surface is the field-security pattern's, which validates the vocabulary.
type SearchablePolicy struct {
	Exact string `yaml:"exact,omitempty"`
	Fuzzy string `yaml:"fuzzy,omitempty"`
}

// WhenOverride is one state-driven visibility override (field-security,
// S3a-3): within one of States, the field's readable/writable role sets are
// replaced by these.
type WhenOverride struct {
	States     []string `yaml:"states"`
	ReadableBy []string `yaml:"readable_by,omitempty"`
	WritableBy []string `yaml:"writable_by,omitempty"`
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
	// SelfTree marks the self-referential collection edge a tree host hangs
	// its hierarchy from (S3a-2; CapIR EntityRelation.SelfTree).
	SelfTree bool `yaml:"self_tree,omitempty"`
	// DeleteBehavior is the tree pattern's on_delete_children policy
	// (restrict | cascade | reparent) on the self collection edge, verbatim.
	// restrict and cascade also map onto the paired parent reference's
	// OnDelete; reparent is runtime-only and leaves the FK clause empty.
	DeleteBehavior string `yaml:"delete_behavior,omitempty"`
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
