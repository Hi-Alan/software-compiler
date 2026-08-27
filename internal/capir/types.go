package capir

import "github.com/Alan/SoftwareCompiler/internal/trace"

// Document is the root Capability IR document produced by Pattern Expand.
// It holds portable semantic capabilities before Lower projects them to Target IR.
type Document struct {
	Version  string               `yaml:"version"`
	App      AppMeta              `yaml:"app"`
	Entities []EntityCapabilities `yaml:"entities"`
}

// AppMeta holds application metadata shared with other IR layers.
type AppMeta struct {
	Name  string `yaml:"name"`
	Title string `yaml:"title"`
}

// EntityCapabilities describes expanded capabilities for one host entity.
type EntityCapabilities struct {
	Entity      string            `yaml:"entity"`
	Patterns    []string          `yaml:"patterns"`
	EmitSchema  bool              `yaml:"emit_schema"`
	Endpoints   []EndpointCap     `yaml:"endpoints,omitempty"`
	APIs        []APICap          `yaml:"apis,omitempty"`
	Menus       []MenuCap         `yaml:"menus,omitempty"`
	Pages       []PageCap         `yaml:"pages,omitempty"`
	Relations   []EntityRelation  `yaml:"relations,omitempty"`
	Computed    []ExpressionRule  `yaml:"computed,omitempty"`
	Constraints []ExpressionRule  `yaml:"constraints,omitempty"`
	Lifecycle   *Lifecycle        `yaml:"lifecycle,omitempty"`
	Permissions *PermissionPolicy `yaml:"permissions,omitempty"`
	FieldGrants []FieldGrant      `yaml:"field_grants,omitempty"`

	// Lookup catalog metadata (Pattern lookup). Projected by Lower so the
	// reference selector can order options by SortField, protect sentinel rows
	// in the maintenance UI, and trigger a dependent reveal field.
	CatalogRole   string `yaml:"catalog_role,omitempty"`   // lookup_catalog
	DisplayField  string `yaml:"display_field,omitempty"`  // field used as selector label
	SentinelField string `yaml:"sentinel_field,omitempty"` // default is_sentinel
	SortField     string `yaml:"sort_field,omitempty"`     // default sort_order
	AllowInactive bool   `yaml:"allow_inactive,omitempty"` // may reference inactive rows

	// Tree pattern (SelfRefHost) metadata. A host that carries the self-tree
	// hierarchy declares RootMode (forest|single_root), a self-referential set
	// of self_tree child collections (children), an on_delete_children policy
	// for intermediate nodes (restrict|cascade|reparent), and the modeler's
	// max_depth choice (nil = run-time enforced / unbounded). Order is free.
	HasTree          bool   `yaml:"hierarchy_role,omitempty"`              // "tree"
	RootMode         string `yaml:"root_mode,omitempty"`                   // forest|single_root
	ChildrenRelation string `yaml:"children_relation,omitempty"`           // single self-tree child collection name
	OnDeleteChildren string `yaml:"on_delete_children,omitempty"`          // restrict|cascade|reparent
	MaxDepth         *int64 `yaml:"max_depth,omitempty"`                   // nil = unbounded / run-time enforced
	SiblingOrderField string `yaml:"sibling_order_field,omitempty"`        // required to reorder siblings
	// QueryIntents are the per-host tree traversal intents the Target MUST
	// implement (list_roots / list_children / subtree). ValidationKinds are the
	// runtime data checks this host's edges must reject (acyclic / not_self_parent
	// / not_descendant_parent / root_mode); compile-time only projects intent.
	QueryIntents      []string `yaml:"query_intents,omitempty"`
	ValidationKinds   []string `yaml:"validations,omitempty"`

	// Structural-family behavior surface (Pattern crud-behaviors). These settle
	// cross-cutting concerns that every structural pattern (crud/lookup/tree)
	// shares, so no Target may drift:
	//   - DeleteSemantics picks hard vs soft delete for the host ("" = unset,
	//     which the family discipline treats as compile-time unresolved).
	//   - OptimisticLock gates update; when set it names the version field the
	//     backend MUST compare on update (enforced by adding a guard in the
	//     interaction phase).
	//   - SystemFields records where created_at/updated_at/created_by/updated_by
	//     come from so source attribution is single-sourced.
		DeleteSemantics    string `yaml:"delete_semantics,omitempty"`         // hard_delete | soft_delete
		OptimisticLock     bool   `yaml:"optimistic_lock,omitempty"`          // gate update with version compare
		OptimisticLockField string `yaml:"optimistic_lock_field,omitempty"`  // version field name backend compares on update
		SystemFields       []string `yaml:"system_fields,omitempty"`          // created_at|updated_at|created_by|updated_by

	// Notification capabilities: subscription slots, event vocabulary, auto-subscribe, and rules.
	// Watching/receiving does NOT grant visibility (collaboration/audit axis).
	Notification *NotificationCapabilities `yaml:"notification,omitempty"`
	AuditLog     *AuditLogCapabilities   `yaml:"audit_log,omitempty"`
	ImportExport *ImportExportCapabilities `yaml:"import_export,omitempty"`

	// Pagination capabilities for list endpoints. Emits Paginated=true on the host.
	Paginated            bool              `yaml:"paginated,omitempty"`
	CursorSupport        bool              `yaml:"cursor_support,omitempty"`       // true when mode=cursor
	StableSortColumn     string            `yaml:"stable_sort_column,omitempty"`  // required for cursor mode
	DefaultPageSize      int64             `yaml:"default_page_size,omitempty"`   // defaults to 100
	MaxPageSize          int64             `yaml:"max_page_size,omitempty"`       // upper bound on pageSize
	PerContextPageSizeOverrides map[string]string `yaml:"per_context_page_size_overrides,omitempty"`

	// Validatable gate: host declares data-validation rules via the validation pattern.
	Validatable bool `yaml:"validatable,omitempty"`

	// Webhook capabilities. Each entry describes one webhook endpoint on the host.
	WebhookEndpoints []WebhookCap `yaml:"webhook_endpoints,omitempty"`
	// AllowedWebhookEvents lists the permitted event types for this entity's webhooks.
	AllowedWebhookEvents []string `yaml:"allowed_webhook_events,omitempty"`

	// Reporting capabilities for read-model aggregation (reporting/analytics pattern).
	Reporting *ReportCapabilities `yaml:"reporting_capabilities,omitempty"`
}
type ReportCapabilities struct {
	HasReportingQueries bool             `yaml:"reporting_queries,omitempty"` // true when metrics[] is non-empty
	Metrics             []MetricCap      `yaml:"metrics,omitempty"`           // queryable aggregation metrics
	Dimensions          []DimensionCap   `yaml:"dimensions,omitempty"`        // grouping axes
	Filters             []FilterCap      `yaml:"filters,omitempty"`           // WHERE/HAVING predicates
	MaxPageSize         int64            `yaml:"max_page_size,omitempty"`     // safety ceiling for results
	SortFields          []string         `yaml:"sort_fields,omitempty"`       // fields allowed in ORDER BY
}

// MetricCap declares one queryable aggregation metric on a host entity.
type MetricCap struct {
	Name        string `yaml:"name"`               // unique metric identifier (e.g. "sum_revenue")
	EntityField string `yaml:"entity_field,omitempty"` // shortcut field name if using single-field SUM
	Expression  string `yaml:"expression"`         // DSL expression (e.g. "SUM(line_item.quantity * line_unit_price)")
}

// DimensionCap declares one queryable grouping axis on a host entity.
type DimensionCap struct {
	Name        string `yaml:"name"`               // dimension identifier (e.g. "region", "order_month")
	EntityField string `yaml:"entity_field"`       // BIR-declared field on which this dimension is based
	DataType    string `yaml:"data_type"`          // date|enum|text|numeric (render-time hint)
}

// FilterCap declares one queryable filter predicate on a host entity.
type FilterCap struct {
	Field      string `yaml:"field"`            // BIR-declared or dimension entity_field to filter on
	Operator   string `yaml:"operator"`         // eq|neq|gt|lt|gte|lte|in
	Expression string `yaml:"expression,omitempty"` // DSL expression for HAVING-style filters
}

// WebhookCap describes a single webhook endpoint configuration on an entity.
type WebhookCap struct {
	Path              string               `yaml:"path"`                    // e.g. /entities/webhooks
	DeliveryMethod    string               `yaml:"delivery_method"`         // POST
	EventVersion      string               `yaml:"event_version"`           // e.g. v1.0.0
	HMACAlgorithm     string               `yaml:"hmac_algorithm"`          // e.g. HMAC-SHA256
	URLMaxLength      int64                `yaml:"url_max_length"`          // max endpoint URL length
	DeliveryStrategy  DeliveryStrategyCap   `yaml:"delivery_strategy"`       // retry/backoff config
	DeadLetterQueue   *WebhookDeadLetterQueue `yaml:"dead_letter_queue,omitempty"` // nil = disabled
}

// DeliveryStrategyCap holds retry and backoff parameters for webhook deliveries.
type DeliveryStrategyCap struct {
	MaxRetries        int32  `yaml:"max_retries"`              // max delivery attempts (0..100)
	BackoffStrategy   string `yaml:"backoff_strategy"`         // exponential|fixed|none
	BaseIntervalSeconds int32 `yaml:"base_interval_seconds"`   // seconds, defaults to 1
	MaxIntervalSeconds  int32 `yaml:"max_interval_seconds"`    // seconds, defaults to 60
	TimeoutSeconds    int32  `yaml:"timeout_seconds"`          // request timeout, defaults to 5
}

// WebhookDeadLetterQueue describes the DLQ for failed webhook deliveries.
type WebhookDeadLetterQueue struct {
	Enabled         bool  `yaml:"enabled"`
	RetentionDays   int64 `yaml:"retention_days"`            // days to retain dead-letter entries
	MaxEntriesPerHost int64 `yaml:"max_entries_per_host"`     // per-host cap
}


// HasSemanticContent reports whether expansion produced a capability beyond
// entity/pattern provenance. Provenance alone does not create a CapIR entity,
// while relation-only and lookup-only expansions are semantically meaningful.
func (e EntityCapabilities) HasSemanticContent() bool {
	return e.EmitSchema ||
		len(e.Endpoints) != 0 ||
		len(e.APIs) != 0 ||
		len(e.Menus) != 0 ||
		len(e.Pages) != 0 ||
		len(e.Relations) != 0 ||
		len(e.Computed) != 0 ||
		len(e.Constraints) != 0 ||
		e.Lifecycle != nil ||
		e.Permissions != nil ||
		len(e.FieldGrants) != 0 ||
		e.CatalogRole != "" ||
		e.DisplayField != "" ||
		e.SentinelField != "" ||
		e.SortField != "" ||
		e.AllowInactive ||
		e.HasTree ||
		e.DeleteSemantics != "" ||
		e.OptimisticLock ||
		e.OptimisticLockField != "" ||
		len(e.SystemFields) != 0
}

// ExpressionRule is a checked, portable Level 2 scalar CEL rule. The expression
// is stored verbatim and evaluated at runtime by the target's CEL runtime; Type
// is its result type and Params maps each referenced field to its scalar type.
type ExpressionRule struct {
	Kind       string            `yaml:"kind"` // computed | validation | invariant
	Field      string            `yaml:"field,omitempty"`
	Expression string            `yaml:"expression"`
	Type       string            `yaml:"type,omitempty"`
	Params     map[string]string `yaml:"params,omitempty"`
	Message    string            `yaml:"message,omitempty"`
	Source     *trace.SourceRef  `yaml:"source,omitempty"`
}

// Lifecycle is a single-field state machine.
type Lifecycle struct {
	Field       string           `yaml:"field"`
	States      []string         `yaml:"states"`
	Initial     string           `yaml:"initial"`
	Transitions []Transition     `yaml:"transitions"`
	Source      *trace.SourceRef `yaml:"source,omitempty"`
}

// Transition is a deterministic (from, action) state transition.
type Transition struct {
	From   string `yaml:"from" json:"from"`
	To     string `yaml:"to" json:"to"`
	Action string `yaml:"action" json:"action"`
	Guard  string `yaml:"guard,omitempty" json:"guard,omitempty"` // optional CEL guard expression (PAT-CONFLICT)
}

// PermissionPolicy contains the Level 2 object and record grant axes.
type PermissionPolicy struct {
	OwnershipField   string           `yaml:"ownership_field,omitempty"`
	OwnershipActions []string         `yaml:"ownership_actions,omitempty"`
	Roles            []RoleGrant      `yaml:"roles,omitempty"`
	Source           *trace.SourceRef `yaml:"source,omitempty"`
}

// RoleGrant maps one role to action scopes.
type RoleGrant struct {
	Role    string        `yaml:"role"`
	Actions []ActionGrant `yaml:"actions"`
}

// ActionGrant scope is standard or all_within_tenant.
type ActionGrant struct {
	Action string `yaml:"action"`
	Scope  string `yaml:"scope"`
}

// FieldGrant is a single field-level security grant projected by the
// field-security Pattern. It is the field axis, orthogonal to RoleGrant's
// object/action axis (SF-24). Only the readable_by subset is implemented in
// the current compiler; mask/exportable/searchable/storage/when/profiles are
// declared in the pattern spec but not yet projected.
//
// For org-scope grants, Name is used instead of Field, and Predicate/Actions/Compose
// define record-level access control with monotone OR composition (RFC-0001).
type FieldGrant struct {
	Name       string   `yaml:"name,omitempty"`        // org-scope grant name; ignored for field-security
	Field      string   `yaml:"field,omitempty"`       // field-security grant field
	Predicate  string   `yaml:"predicate,omitempty"`   // org-scope CEL-like predicate
	Actions    []string `yaml:"actions,omitempty"`     // allowed actions (default: read)
	Compose    string   `yaml:"compose,omitempty"`     // "monotone_or" for org-scope
	ReadableBy []string `yaml:"readable_by,omitempty"` // field-security grant fields
}

// NotificationCapabilities declares subscription slots and event-notification rules.
// Watching or receiving grants no visibility — orthogonal to access control.
type NotificationCapabilities struct {
	Watch         bool              `yaml:"watch,omitempty"`
	Events        []string          `yaml:"events,omitempty"`
	AutoSubscribe []string          `yaml:"auto_subscribe,omitempty"`
	Rules         []NotificationRule `yaml:"rules,omitempty"`

	// BroadcastMode controls visibility semantics when role: recipients are used.
	// "scoped" (default): only records the recipient can see trigger notifications.
	// "full": all matching roles receive regardless of data visibility (warning).
	BroadcastMode string `yaml:"broadcast_mode,omitempty"`

	// DedupMode controls how duplicate notifications are resolved when a user matches
	// multiple recipient sources (role:, auto_subscribe, watchers).
	// Values: "none" | "user_id" | "event+user". Default: "event+user".
	DedupMode string `yaml:"dedup,omitempty"`
}

// NotificationRule declares an event + optional predicate + recipient sources.
type NotificationRule struct {
	Event      string   `yaml:"event"`
	When       string   `yaml:"when,omitempty"`
	Recipients []string `yaml:"recipients"`
}

// AuditLogCapabilities declares that this entity produces audit log entries.
// No capability projection was done in earlier waves; this is the first real
// projection replacing validationOnlyCaps().
type AuditLogCapabilities struct {
	// Events is the subset of {create, update, delete, state_change, view,
	// restore} that will be logged.
	Events []string `yaml:"events"`

	// FieldLevel=true means individual field changes are tracked as diffs.
	FieldLevel bool `yaml:"field_level,omitempty"`

	// RetentionDays is the minimum retention period (0 = backend default).
	RetentionDays int64 `yaml:"retention_days,omitempty"`

	// MergeApprovalEvents merges approval decision events into this log
	// (vs maintaining a separate ApprovalRun table trail).
	MergeApprovalEvents bool `yaml:"merge_approval_events,omitempty"`

	// IncludeActions are additional action names beyond standard CRUD to log.
	IncludeActions []string `yaml:"include_actions,omitempty"`
}

// ImportExportCapabilities declares import/export operations for the host entity.
type ImportExportCapabilities struct {
	// Directions: subset of {import, export}. If missing defaults to both.
	Directions []string `yaml:"directions"`

	// MatchOn: field names used as upsert keys for import mode.
	MatchOn []string `yaml:"match_on,omitempty"`

	// Fields: the exchange field set (subset of host fields).
	Fields []string `yaml:"fields"`

	// FormatsCeiling: allowed export formats (interchange = structured like XML/JSON,
	// document = human-readable like Excel/CSV/PDF).
	FormatsCeiling []string `yaml:"formats_ceiling,omitempty"`

	// WriteModesCeiling: allowed import strategies (create/update/upsert/sync).
	WriteModesCeiling []string `yaml:"write_modes_ceiling,omitempty"`

	// StreamExport=true means the backend MUST support server-side streaming
	// for exports (not load-all-into-memory). Recommended as default.
	StreamExport bool `yaml:"stream_export,omitempty"`
}

// EntityRelation is a portable relation edge projected by a Pattern (e.g.
// master-detail). It carries the RFC-0005 ownership strength so Expression
// aggregation gating and L3-C permission gating can statically read it.
type EntityRelation struct {
	Name           string `yaml:"name"`
	Kind           string `yaml:"kind"` // collection | reference
	Target         string `yaml:"target"`
	Strength       string `yaml:"strength,omitempty"` // lookup | master_detail
	ParentField    string `yaml:"parent_field,omitempty"`
	LineOrderField string `yaml:"line_order_field,omitempty"`
	OnDelete       string `yaml:"on_delete,omitempty"` // restrict | set_null | cascade
	// DeleteBehavior carries the pattern's on_delete_children policy (restrict |
	// cascade | reparent) on the child collection edge; SelfTree marks a
	// self-referential host→host collection edge projecting a tree hierarchy.
	DeleteBehavior string `yaml:"delete_behavior,omitempty"`
	SelfTree       bool   `yaml:"self_tree,omitempty"`
}

// EndpointCap is a portable backend access surface (no physical table/column names).
type EndpointCap struct {
	Resource  string        `yaml:"resource"`
	Style     string        `yaml:"style"`
	Path      string        `yaml:"path"`
	Parameter string        `yaml:"parameter"`
	Actions   []string      `yaml:"actions"`
	Guards    []ActionGuard `yaml:"guards,omitempty"`
}

// ActionGuard is a runtime predicate conjoined with an action: the action stays in
// the vocabulary (monotonic), but is only permitted when the CEL expression holds.
// Guards are attached by non-monotonic interaction rules (e.g. approval freezing
// update while a record is pending approval), never by plain merge.
type ActionGuard struct {
	Action     string           `yaml:"action"`
	Expression string           `yaml:"expression"`
	When       string           `yaml:"when,omitempty"`
	Source     *trace.SourceRef `yaml:"source,omitempty"`
}

// APICap is a frontend API client intent.
type APICap struct {
	Name   string `yaml:"name"`
	Entity string `yaml:"entity"`
	Base   string `yaml:"base"`
}

// MenuCap is a sidebar navigation entry intent.
type MenuCap struct {
	Title string `yaml:"title"`
	Path  string `yaml:"path"`
	Icon  string `yaml:"icon"`
}

// PageCap is a frontend page shell intent. Column/field names are logical BIR names.
type PageCap struct {
	Kind        string   `yaml:"kind"`
	Entity      string   `yaml:"entity"`
	Label       string   `yaml:"label"`
	Path        string   `yaml:"path"`
	API         string   `yaml:"api"`
	Search      string   `yaml:"search,omitempty"`
	ListColumns []string `yaml:"list_columns,omitempty"`
	FormFields  []string `yaml:"form_fields,omitempty"`
}
