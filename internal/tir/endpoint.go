package tir

import "github.com/Alan/SoftwareCompiler/internal/routepath"

// Endpoint is a backend access point. Sources: CapIR EndpointCap (resource,
// style, path, parameter, actions, guards) + DP L1 (write contracts, S3a-1+).
type Endpoint struct {
	Derives []DeriveAction `yaml:"derives,omitempty"`
	// Resource is the entity the endpoint serves.
	Resource string `yaml:"resource"`
	// Style is the endpoint family (e.g. rest); the closed set is owned by
	// the CapIR expansion and lands with the lowering batch.
	Style string `yaml:"style"`
	// Path is the API path derived from the naming conventions.
	Path string `yaml:"path"`
	// Route is the semantic shape of Path: collection base, member position,
	// logical slot, literal suffix. It carries no route punctuation — the
	// target's templates spell that (A1). Path is the single serialized
	// spelling; the carrier rides the in-memory IR the renderers consume.
	Route routepath.RoutePath `yaml:"-" json:"-"`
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
	// Requests is the L3 request surface DP derived for this endpoint's list
	// action (S3c): the filter / sort / search key whitelists and the portable
	// query keys. The whitelists are DP's ruling — the target narrows its
	// transport to them and must never widen them; the envelope spelling
	// (which query parameter means what) stays Renderer-side. Source: DP L3
	// via the lowering (the projection document's entities section carries
	// the same facts).
	Requests *RequestSurface `yaml:"requests,omitempty"`
	// Pagination is the list-request envelope shape the server produces.
	// Mode is a closed set whose live values are "page" and "cursor"; the
	// caps and the cursor's stable sort key ride from DP L3 (a declared
	// CapIR cap wins, an undeclared one falls back to the crud baseline
	// 20/100). The wire key names (page / per_page / data in the v1 target)
	// are HTTP lexicon and stay target-declared (S3b), never carried here.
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
	// Export is the read-only export projection this endpoint carries
	// (S5-B, RFC-0019 §6): the format, the L1-pruned column set (already
	// intersected with the DP read projection and the field authorizations
	// by the lowering — the artifact never re-derives the crop), the L3
	// filter keys, and the declared time window. Nil when the entity
	// declares no export.
	Export *ExportEndpoint `yaml:"export,omitempty"`
}

// ExportEndpoint is the lowered export projection (RFC-0019 §6). Path is the
// collection-level route ({list path}/export) the target registers BEFORE
// the apiResource so the resource's parameterized routes cannot shadow it
// (the S4-B reporting-routes lesson). Columns are the final export columns
// in declaration order: each carries the physical column and the declared
// type; a column restricted by field authorizations carries its readable-by
// role set, and the target filters those cells by the requesting subject
// exactly like its resource projection does.
type ExportEndpoint struct {
	Path    string          `yaml:"path"`
	Format  string          `yaml:"format"`
	Columns []ExportColumn  `yaml:"columns"`
	Filters []string        `yaml:"filters,omitempty"`
	Range   *ExportRangeKey `yaml:"range,omitempty"`
}

// ExportColumn is one column of the export file.
type ExportColumn struct {
	// Field is the declared field name (the header name); Column is the
	// physical storage column; Type is the declared BIR type name (the
	// target spells the value formatting from its own vocabulary).
	Field  string `yaml:"field"`
	Column string `yaml:"column"`
	Type   string `yaml:"type"`
	// ReadableBy is non-empty for the field-authorization-restricted
	// columns: the cells are dropped unless the requesting subject holds one
	// of these roles (the resource projection's runtime rule, same source).
	ReadableBy []string `yaml:"readable_by,omitempty"`
}

// ExportRangeKey is the lowered time window: the anchor column, the default
// named window the request may override, and whether the request must carry
// one (422 when required and absent). The window semantics are the
// reporting projection's own Range shapes — the export method reuses the
// shared calendar spelling, one authority for window arithmetic.
type ExportRangeKey struct {
	Column   string  `yaml:"column"`
	Default  string  `yaml:"default,omitempty"`
	Required bool    `yaml:"required,omitempty"`
	Ranges   []Range `yaml:"ranges,omitempty"`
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
	Numeric     *NumericSpec `yaml:"numeric,omitempty"`
	Scale       *int         `yaml:"scale,omitempty"`
	ConstValue  string       `yaml:"const_value,omitempty"`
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
// (D1/D-expr). No Source: tir nodes do not embed provenance (D4 side-car).
type ExpressionRule struct {
	Kind string `yaml:"kind"` // computed | validation | invariant
	// Name is the BIR constraint's declared name (RFC-0007 §11.1 #5). It is
	// the coordinate the i18n message key `<Entity>.constraints.<name>.message`
	// is built from, so the target can resolve the author's message through
	// the translator instead of freezing one language into the artifact. Empty
	// for computed rules, and for constraints declared without a name.
	Name       string            `yaml:"name,omitempty"`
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

// RequestSurface is the L3 request contract riding one endpoint's list
// action (S3c): the closed key whitelists the DP derived from the entity's
// query intents and its capability input contract. QueryKeys name the
// portable query intents; the target's transport spelling stays
// Renderer-side. The sets are DP's ruling — the target narrows to them.
type RequestSurface struct {
	FilterKeys []string `yaml:"filter_keys,omitempty"`
	QueryKeys  []string `yaml:"query_keys,omitempty"`
	Sortable   []string `yaml:"sortable,omitempty"`
	SearchKeys []string `yaml:"search_keys,omitempty"`
}

// Pagination is the list envelope shape (S3-0 §7.3 分页 envelope row). The
// mode closed set's live values, producers and registration state are covered
// in the type comment on Endpoint.Pagination.
type Pagination struct {
	Mode string `yaml:"mode"`
	// DefaultSize / MaxSize are the effective caps from DP L3: a declared
	// CapIR cap wins, an undeclared one falls back to the crud baseline
	// (20/100) the DP applies.
	DefaultSize int64 `yaml:"default_size,omitempty"`
	MaxSize     int64 `yaml:"max_size,omitempty"`
	// StableSortKey names the stable sort key cursor mode requires (DP L3;
	// empty in page mode).
	StableSortKey string `yaml:"stable_sort_key,omitempty"`
}
