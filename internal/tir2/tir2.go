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
// STATUS (S3a-2): the crud / lookup / lifecycle / crud-behaviors(soft_delete)
// batch populates the storage, endpoint, transition, page and menu carriers and
// locks the first v2 IR goldens (backend.ir.v2.yaml / frontend.ir.v2.yaml);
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
package tir2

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
	// Indexes are the secondary indexes the lowering derives (currently the
	// keyword-search column, mirroring the v1 table builder).
	Indexes []Index `yaml:"indexes,omitempty"`
	// SoftDelete / DeletedAtColumn carry the crud-behaviors soft-delete
	// policy (CapIR DeleteSemantics == "soft_delete"): the target emits the
	// deleted_at column and the model trait when set. Hard delete is the
	// default and needs no marker.
	SoftDelete      bool   `yaml:"soft_delete,omitempty"`
	DeletedAtColumn string `yaml:"deleted_at_column,omitempty"`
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
	Name   string `yaml:"name"`
	Column string `yaml:"column"`
	// Type is the declared BIR type name (spelling-free).
	Type       string `yaml:"type"`
	Computed   bool   `yaml:"computed,omitempty"`
	Expression string `yaml:"expression,omitempty"`
}

// Index is a secondary index over physical columns.
type Index struct {
	Columns []string `yaml:"columns"`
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
	// Search / SearchFields are the keyword-search surface of the list action
	// (CapIR PageCap.Search/SearchFields of the list page): Search names one
	// field, SearchFields names the whitelist; the target uses the first
	// non-empty one (v1 fallback chain, unchanged).
	Search       string   `yaml:"search,omitempty"`
	SearchFields []string `yaml:"search_fields,omitempty"`
	// Validation is the structured create/update constraint set (the
	// form_request carrier). This is D1's structured-predicate side for
	// everything frontend-visible: the same closed-set kinds feed the server
	// 422 rules and (in targets that project them) the client's required /
	// disabled state. CEL is not used here.
	Validation EndpointValidation `yaml:"validation"`
	// Computed carries the declared CEL computed rules (server evaluates
	// them, the response carries the result; the write path rejects client
	// input for computed fields). Source: CapIR Computed.
	Computed []ExpressionRule `yaml:"computed,omitempty"`
	// Constraints carries the declared CEL validation rules (backend 422
	// only, single runtime — D1: CEL stays where nothing else evaluates).
	// Source: CapIR Constraints.
	Constraints []ExpressionRule `yaml:"constraints,omitempty"`
	// Permissions is the object/action × role policy the target renders as
	// its authorization artifact (policy product) and the marker from which
	// the current-subject contract derives (presence of Permissions).
	Permissions *PermissionPolicy `yaml:"permissions,omitempty"`
	// SentinelColumn / ProtectedColumn are the lookup-catalog protections:
	// rows whose sentinel column is truthy cannot be deleted, and their
	// display column cannot be renamed. Physical names derived by the
	// lowering from CapIR SentinelField/DisplayField.
	SentinelColumn  string `yaml:"sentinel_column,omitempty"`
	ProtectedColumn string `yaml:"protected_column,omitempty"`
	// Pagination is the list-request envelope shape the server produces.
	// Mode is a closed set whose only live value this batch is "page" (v1
	// equivalence: the list handler always paginates); "cursor" lands with
	// the batch that wires CapIR CursorSupport (no producer exists yet, so
	// declaring it now would be a dead enum value). DefaultSize/MaxSize come
	// from CapIR's declared caps when present; the wire key names (page /
	// per_page / data in the v1 target) are HTTP lexicon and stay
	// target-declared (S3b), never carried here.
	Pagination *Pagination `yaml:"pagination,omitempty"`
	// Transitions marks the lifecycle transition routes this endpoint carries
	// (v1 shape: an independent POST …/transitions/{action}); the machine
	// itself is the Backend.Transitions entry of the endpoint's resource.
	Transitions bool `yaml:"transitions,omitempty"`
	// Guards are the structured closed-set predicates gating this endpoint's
	// actions (S3a-2). They are D1's multi-runtime side: one declaration the
	// target compiles into every runtime that must enforce it (server guard;
	// client disabled state). CEL rules stay in Constraints — a Guard is
	// exactly the rule that must never degrade to a string. S3a-3 adds the
	// second family: ownership_deny (the record must belong to the subject
	// for the guarded actions).
	Guards []Guard `yaml:"guards,omitempty"`
	// StateRules narrow the update contract per lifecycle state (S3a-2, CapIR
	// Lifecycle.FieldRules): in State, the write set is Editable when the
	// state declares one, and Required must be non-empty. Sorted by state for
	// determinism. The machine-side declaration remains on
	// Backend.Transitions.FieldRules; this is the enforcement slice the
	// form-request carrier renders, derived from the same CapIR map in the
	// same pass (single source, no drift).
	StateRules []StateRule `yaml:"state_rules,omitempty"`
	// SoD lists the separation-of-duties role pairs (rbac conflicts_with,
	// S3a-3): a subject must not hold both roles of a pair. The pairs are a
	// compile-time/administration fact the policy product renders; they gate
	// role assignment, not endpoint actions. Source: CapIR SoDConstraints.
	SoD []SoDPair `yaml:"sod,omitempty"`
	// Partition is the multi-company partition policy (S3a-3): the reference
	// dimensions every record belongs to. The target injects the partition
	// values on create and scopes the list/set reads by them. Source: CapIR
	// MultiCompany + naming (the partition columns).
	Partition *PartitionPolicy `yaml:"partition,omitempty"`
	// RowGrants are the record-level row filters (org-scope / sharing,
	// S3a-3): one grant narrows the rows the endpoint serves. They are D-expr
	// structural predicates — the same filter compiles into the SQL WHERE
	// clause and the serving guard — so the scope kinds are a closed set, not
	// a CEL string. Source: CapIR FieldGrants with an empty Field
	// (record-level grants).
	RowGrants []RowGrant `yaml:"row_grants,omitempty"`
}

// Guard is one structured closed-set predicate over endpoint actions
// (S3a-2). Kind is a closed set with two live values:
//
//   - terminal_state_deny: the lifecycle's terminal states deny the guarded
//     actions by default (patterns/registry/lifecycle.yaml
//     terminal_states_deny_update_delete_by_default — GAP-006's v2 closure).
//   - ownership_deny (S3a-3): the guarded actions require the record to
//     belong to the current subject, through the declared ownership field.
//
// Registered as the v2 closed set "v2.guard_kind" (internal/conformance
// closed-set coverage) since S3a-3 gave it its second member.
type Guard struct {
	// Kind selects the structural guard family.
	Kind string `yaml:"kind"`
	// Actions are the endpoint actions the guard gates (e.g. update, delete).
	Actions []string `yaml:"actions"`
	// StateField / States name the lifecycle state field and the state set
	// the guard tests membership in (terminal_state_deny).
	StateField string   `yaml:"state_field,omitempty"`
	States     []string `yaml:"states,omitempty"`
	// Field is the ownership field the guard tests the subject against
	// (ownership_deny).
	Field string `yaml:"field,omitempty"`
}

// StateRule is one lifecycle state's write-path narrowing of the update
// contract (S3a-2). Editable lists the fields accepted in the state when it
// declares an editable set (absent = no narrowing); Required must be
// non-empty in the state.
type StateRule struct {
	State    string   `yaml:"state"`
	Editable []string `yaml:"editable,omitempty"`
	Required []string `yaml:"required,omitempty"`
}

// EndpointValidation holds the create/update constraint sets.
type EndpointValidation struct {
	Create []FieldConstraints `yaml:"create"`
	Update []FieldConstraints `yaml:"update"`
}

// FieldConstraints is one field's structured constraint list.
type FieldConstraints struct {
	Field       string       `yaml:"field"`
	Constraints []Constraint `yaml:"constraints"`
}

// Constraint is one structured validation constraint. Kind is a closed set
// (the v1 form-request rule families): required | string | enum | integer |
// exists | unique | conditional_required. These are the rules D1 routes to
// the structured side: they must be able to reach more than one runtime
// (server 422 now; client required/disabled state via the page field's
// Required/Values/Readonly facts). The set is registered as the v2 closed
// set "v2.validation_constraint_kind" (internal/conformance closed-set
// coverage), so a kind that stops reaching the artifacts fails there. Note
// the boolean field type emits no kind of its own, so it is not a member.
type Constraint struct {
	Kind   string   `yaml:"kind"`
	Max    int      `yaml:"max,omitempty"`
	Values []string `yaml:"values,omitempty"`
	// Table / Column are the physical derivations for exists / unique /
	// conditional_required (structural facts, naming conventions).
	Table  string `yaml:"table,omitempty"`
	Column string `yaml:"column,omitempty"`
	// conditional_required: the field is required when DependsOn (a sibling
	// reference to a lookup catalog) selects a sentinel row. When == "sentinel".
	DependsOn string `yaml:"depends_on,omitempty"`
	When      string `yaml:"when,omitempty"`
}

// ExpressionRule carries a CEL rule verbatim: single-runtime evaluation only
// (D1/D-expr). No Source: tir2 nodes do not embed provenance (D4 side-car).
type ExpressionRule struct {
	Kind       string            `yaml:"kind"` // computed | validation | invariant
	Field      string            `yaml:"field,omitempty"`
	Expression string            `yaml:"expression"`
	Type       string            `yaml:"type,omitempty"`
	Params     map[string]string `yaml:"params,omitempty"`
	Message    string            `yaml:"message,omitempty"`
}

// PermissionPolicy is the object/action × role policy. Sources: CapIR
// PermissionPolicy (OwnershipField/OwnershipActions/Roles/
// RequiredOwner/OwnershipTarget), minus provenance (D4). Presence of the
// policy on an endpoint is the marker from which the current-subject contract
// derives (S3a-1); the target renders it as the policy product and the
// current-subject carrier.
type PermissionPolicy struct {
	OwnershipField   string      `yaml:"ownership_field,omitempty"`
	OwnershipActions []string    `yaml:"ownership_actions,omitempty"`
	Roles            []RoleGrant `yaml:"roles,omitempty"`
	// RequiredOwner states whether a record must have an owner at all. A
	// pointer because absence is meaningful: a policy from rbac alone
	// declares no ownership decision (nil, omitted), while an ownership
	// policy always carries one (the pattern's default is true). Source:
	// CapIR PermissionPolicy.RequiredOwner.
	RequiredOwner *bool `yaml:"required_owner,omitempty"`
	// OwnershipTarget is the subject kind the ownership field references
	// (User | Group, the pattern's closed set; empty when the policy carries
	// no ownership declaration). Source: CapIR
	// PermissionPolicy.OwnershipTarget.
	OwnershipTarget string `yaml:"ownership_target,omitempty"`
}

// SoDPair is one separation-of-duties conflict (rbac conflicts_with, S3a-3):
// a subject must not be granted both roles of the pair.
type SoDPair struct {
	RoleA string `yaml:"role_a"`
	RoleB string `yaml:"role_b"`
}

// PartitionPolicy is the multi-company partition policy of an endpoint
// (S3a-3). SharedDefinition marks an entity defined once and shared across
// partitions (no per-record partition enforcement); otherwise PartitionFields
// name the required reference dimensions every record belongs to, and the
// target injects their values on create (InjectOnCreate) and scopes reads by
// them. The cross_partition axis (none | read_all | declared_pairs) is a
// CapIR declaration whose non-default values are pended until their semantics
// are specified — this carrier only lowers the default (none).
type PartitionPolicy struct {
	SharedDefinition bool `yaml:"shared_definition,omitempty"`
	// PartitionFields are the logical dimension field names;
	// PartitionColumns their physical columns (naming derivations).
	PartitionFields  []string `yaml:"partition_fields,omitempty"`
	PartitionColumns []string `yaml:"partition_columns,omitempty"`
	// PrimaryPartitionColumn is the first dimension's column, the scope
	// anchor (v1 MultiCompanyPolicy.PrimaryPartitionColumn, unchanged).
	PrimaryPartitionColumn string `yaml:"primary_partition_column,omitempty"`
	// InjectOnCreate marks that create requests get the partition values
	// injected from the current subject rather than accepted from the client.
	InjectOnCreate bool `yaml:"inject_on_create,omitempty"`
}

// RowGrant is one record-level row filter on an endpoint (S3a-3): the grant
// narrows which rows the endpoint serves. It is the D-expr structural side of
// record-level authorization — the same filter compiles into the serving
// endpoint's SQL scope and its server guard — so the scope kinds are a closed
// set, never a CEL string. Source: CapIR FieldGrants with an empty Field.
type RowGrant struct {
	// Name is the grant name ("org-scope", "org-scope:<role>",
	// "sharing:<via>").
	Name string `yaml:"name"`
	// Actions are the actions the grant applies to (default read).
	Actions []string `yaml:"actions,omitempty"`
	// Compose is the cross-grant composition rule; "monotone_or" is the only
	// live value (RFC-0001: grants compose monotonically, no deny).
	Compose string `yaml:"compose,omitempty"`
	// Scope is the org-scope grant's closed-set scope predicate.
	Scope *ScopeGrant `yaml:"scope,omitempty"`
	// Share is the sharing grant's structured existence filter.
	Share *ShareGrant `yaml:"share,omitempty"`
}

// ScopeGrant is the org-scope record filter in closed-set form (S3a-3). Kind
// is the scope vocabulary the org-scope pattern owns (own_department |
// department_and_below | specified | all); Column is the physical column of
// the org dimension the scope compares against (ViaField is the logical
// name). The kind set is registered as the v2 closed set "v2.org_scope_kind".
type ScopeGrant struct {
	Kind     string `yaml:"kind"`
	ViaField string `yaml:"via_field"`
	Column   string `yaml:"column"`
}

// ShareGrant is the sharing record filter's structured existence skeleton
// (S3a-3): a row is visible when the share table ViaTable has a row whose
// RecordColumn points at the record and whose TypeColumn is in Types. The
// author's remaining predicate on the share row is a free-form CEL condition;
// it is not carried here (it stays a pending entry) because it cannot compile
// to more than one runtime.
type ShareGrant struct {
	// ViaTable is the physical share-table name (naming derivation from the
	// declared via entity).
	ViaTable string `yaml:"via_table"`
	// RecordColumn / TypeColumn are the share row's record-id and
	// record-type columns (the pattern's defaults or the declared ones).
	RecordColumn string   `yaml:"record_column"`
	TypeColumn   string   `yaml:"type_column"`
	Types        []string `yaml:"types"`
}

// RoleGrant maps one role to its action grants.
type RoleGrant struct {
	Role    string        `yaml:"role"`
	Actions []ActionGrant `yaml:"actions"`
}

// ActionGrant is one action with its scope (standard | all_within_tenant).
type ActionGrant struct {
	Action string `yaml:"action"`
	Scope  string `yaml:"scope"`
}

// Pagination is the list envelope shape (S3-0 §7.3 分页 envelope row). The
// mode closed set's live values, producers and registration state are covered
// in the type comment on Endpoint.Pagination.
type Pagination struct {
	Mode string `yaml:"mode"`
	// DefaultSize / MaxSize are the CapIR-declared caps, when declared.
	// Undeclared caps are the target vocabulary's defaults (v1 target: 20/100).
	DefaultSize int64 `yaml:"default_size,omitempty"`
	MaxSize     int64 `yaml:"max_size,omitempty"`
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
// list | form | detail | dashboard with Mode create|edit; this batch's live
// set is list | form — the crud pattern's only emissions. detail/dashboard
// and mode have no producer until DP L1 detail views exist (constraint 4),
// so they are neither declared nor registered yet; the registration comes
// with the batch that makes them live.
type Page struct {
	// Kind is the view kind; this batch's live set is list | form.
	Kind string `yaml:"kind"`
	// Mode is create | edit, only on form pages. Not emitted yet (see Kind).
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

// PageCol is one list column. Source: CapIR ListColumns + DP L1 read keys.
type PageCol struct {
	Name  string `yaml:"name"`
	Label string `yaml:"label,omitempty"`
	// Type is the declared BIR type name (spelling-free).
	Type string `yaml:"type,omitempty"`
}

// PageField is one form field. Source: CapIR FormFields + input contract
// InputField + DP L1 write keys. The type/enum/ref facts are what the target's
// widget registry (the nine type-keyed controls) selects and fills from.
type PageField struct {
	Name  string `yaml:"name"`
	Label string `yaml:"label,omitempty"`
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
	Name        string `yaml:"name"`
	Entity      string `yaml:"entity"`
	Base        string `yaml:"base"`
	Transitions bool   `yaml:"transitions,omitempty"`
}
