package capir

import (
	"fmt"

	"github.com/Alan/SoftwareCompiler/internal/routepath"
	"github.com/Alan/SoftwareCompiler/internal/trace"
)

// Document is the root Capability IR document produced by Pattern Expand.
// It holds portable semantic capabilities before Lower projects them to Target IR.
type Document struct {
	Version  string               `yaml:"version"`
	App      AppMeta              `yaml:"app"`
	Entities []EntityCapabilities `yaml:"entities"`
	// Services is the application-level Declared Service registry (RFC-0019
	// §3, S5): the portable contracts of every `capabilities: kind: service`
	// entry the BIR declared. Main storage is here, not on the entities —
	// this round has no Action, so no host exists; the entity-side derived
	// reference view is S5b's ruling (see service.go).
	Services []ServiceCap `yaml:"services,omitempty"`
	// InputContract is the S3a field/relation input contract (S3-0 report
	// §7.1.2; see input_contract.go). The v1 pipeline leaves it nil so the
	// shipped capability.ir.yaml stays byte-identical; the v2 pipeline
	// populates it before lowering.
	InputContract *InputContract `yaml:"input_contract,omitempty"`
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

	// ActionContracts is the derived canonical action view (RFC-0020 §4.1,
	// S5b-B). The pattern declarations remain the authoring main view; this
	// slice is what Normalize derives — sorted by (subject, name), one
	// contract per (subject, name) pair. omitempty keeps the v1 golden
	// byte-identical for hosts that expand no actions.
	ActionContracts []ActionContract `yaml:"action_contracts,omitempty"`

	// Lookup catalog metadata (Pattern lookup). Projected by Lower so the
	// reference selector can order options by SortField, protect sentinel rows
	// in the maintenance UI, and trigger a dependent reveal field.
	CatalogRole   string `yaml:"catalog_role,omitempty"`   // lookup_catalog
	DisplayField  string `yaml:"display_field,omitempty"`  // field used as selector label
	SentinelField string `yaml:"sentinel_field,omitempty"` // default is_sentinel
	SortField     string `yaml:"sort_field,omitempty"`     // default sort_order
	AllowInactive bool   `yaml:"allow_inactive,omitempty"` // may reference inactive rows
	// NEW: lookup param extras (registry L65-92).
	Filter      string `yaml:"filter,omitempty"`       // tier-1 candidate set expression | null
	DisplayI18n bool   `yaml:"display_i18n,omitempty"` // display_field is localized_string type
	CodeField   string `yaml:"code_field,omitempty"`   // stable Kernel key field | null
	// Tree pattern (SelfRefHost) metadata. A host that carries the self-tree
	// hierarchy declares RootMode (forest|single_root), a self-referential set
	// of self_tree child collections (children), an on_delete_children policy
	// for intermediate nodes (restrict|cascade|reparent), and the modeler's
	// max_depth choice (nil = run-time enforced / unbounded). Order is free.
	HasTree           bool   `yaml:"hierarchy_role,omitempty"`      // "tree"
	RootMode          string `yaml:"root_mode,omitempty"`           // forest|single_root
	ChildrenRelation  string `yaml:"children_relation,omitempty"`   // single self-tree child collection name
	OnDeleteChildren  string `yaml:"on_delete_children,omitempty"`  // restrict|cascade|reparent
	MaxDepth          *int64 `yaml:"max_depth,omitempty"`           // nil = unbounded / run-time enforced
	SiblingOrderField string `yaml:"sibling_order_field,omitempty"` // required to reorder siblings
	// QueryIntents are the per-host tree traversal intents the Target MUST
	// implement (list_roots / list_children / subtree). ValidationKinds are the
	// runtime data checks this host's edges must reject (acyclic / not_self_parent
	// / not_descendant_parent / root_mode); compile-time only projects intent.
	// Both are projected by the tree pattern and carried on the TIR tree
	// carrier (tir.Tree); enforcement is the target's.
	QueryIntents    []string `yaml:"query_intents,omitempty"`
	ValidationKinds []string `yaml:"validations,omitempty"`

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
	DeleteSemantics     string   `yaml:"delete_semantics,omitempty"`      // hard_delete | soft_delete
	OptimisticLock      bool     `yaml:"optimistic_lock,omitempty"`       // gate update with version compare
	OptimisticLockField string   `yaml:"optimistic_lock_field,omitempty"` // version field name backend compares on update
	SystemFields        []string `yaml:"system_fields,omitempty"`         // created_at|updated_at|created_by|updated_by

	// Notification capabilities: subscription slots, event vocabulary, auto-subscribe, and rules.
	// Watching/receiving does NOT grant visibility (collaboration/audit axis).
	Notification *NotificationCapabilities `yaml:"notification,omitempty"`
	AuditLog     *AuditLogCapabilities     `yaml:"audit_log,omitempty"`
	Approval     *ApprovalCapabilities     `yaml:"approval,omitempty"` // approval pattern extended params (bypass_to, steps, exclude_initiator)
	ImportExport *ImportExportCapabilities `yaml:"import_export,omitempty"`

	// Sequence capabilities for numbering configuration on the host entity.
	Sequence *SequenceCapabilities `yaml:"sequence,omitempty"`

	// Pagination capabilities for list endpoints. Emits Paginated=true on the host.
	// No pattern projects these caps yet (S3-0 §8 F7: merge carries them, no
	// Expand sets them), so they are zero on every capability IR today and the
	// target vocabulary's declared defaults apply — the crud pattern's declared
	// baseline is default 20 / max 100 (patterns/registry/search.yaml pagination
	// note), which is what every target declares. A future pattern that projects
	// a declared cap overrides the target default (S3c: DP L3 records the
	// effective value).
	Paginated                   bool              `yaml:"paginated,omitempty"`
	CursorSupport               bool              `yaml:"cursor_support,omitempty"`     // true when mode=cursor
	StableSortColumn            string            `yaml:"stable_sort_column,omitempty"` // required for cursor mode
	DefaultPageSize             int64             `yaml:"default_page_size,omitempty"`  // zero = target default (crud baseline 20)
	MaxPageSize                 int64             `yaml:"max_page_size,omitempty"`      // zero = target default (crud baseline 100)
	PerContextPageSizeOverrides map[string]string `yaml:"per_context_page_size_overrides,omitempty"`

	// Validatable gate: host declares data-validation rules via the validation pattern.
	Validatable bool `yaml:"validatable,omitempty"`

	// Webhook capabilities. Each entry describes one webhook endpoint on the host.
	WebhookEndpoints []WebhookCap `yaml:"webhook_endpoints,omitempty"`
	// AllowedWebhookEvents lists the permitted event types for this entity's webhooks.
	AllowedWebhookEvents []string `yaml:"allowed_webhook_events,omitempty"`

	// Reporting capabilities for read-model aggregation (reporting/analytics pattern).
	Reporting *ReportCapabilities `yaml:"reporting_capabilities,omitempty"`

	// SoDConstraints encodes Separation of Duties mutually exclusive role pairs
	// produced by the rbac pattern's conflicts_with param.
	SoDConstraints *SoDConstraints `yaml:"sod_constraints,omitempty"`

	// Stakeholder is the stakeholder pattern projection (role dictionary + grants).
	Stakeholder *StakeholderCapabilities `yaml:"stakeholder,omitempty"`

	// Assignment is the assignment pattern projection (assign/reassign work slots).
	Assignment *AssignmentCapabilities `yaml:"assignment,omitempty"`

	// Ledger is the ledger pattern projection (balance key, bucket vocabulary,
	// posting semantics, event matrix). Journal lines and live balances are
	// runtime; the CapIR carries the static configuration only.
	Ledger *LedgerCapabilities `yaml:"ledger,omitempty"`

	// DocumentFlow is the document-flow pattern projection: the host is derived
	// from SourceEntity via DeriveAction, copying CopyRefs and tracing back
	// through TraceRefField. To must equal the host entity.
	DocumentFlow *DocumentFlowCapabilities `yaml:"document_flow,omitempty"`

	// Snapshot is the snapshot pattern projection (freeze-on-state field
	// captures and artifacts). Values and artifact bodies after freeze are runtime.
	Snapshot *SnapshotCapabilities `yaml:"snapshot,omitempty"`

	// MultiCompany is the multi-company pattern projection (partition
	// dimensions, shared definitions, cross-partition read semantics).
	MultiCompany *MultiCompanyCapabilities `yaml:"multi_company,omitempty"`

	// Attachment is the attachment pattern's storage-side configuration
	// (S3a-5 closing batch): storage backend, size and MIME limits, and the
	// auxiliary processing switches. Before this carrier existed the params
	// were validated by the pattern and then silently dropped — the IR could
	// not even express what had been declared. The endpoints and query
	// intents below keep their existing fields; what this section adds is the
	// declared configuration the (still unimplemented) file behavior would
	// have to honor, so the v2 pipeline can report it as declared-but-
	// unexecuted instead of discarding it.
	Attachment *AttachmentCapabilities `yaml:"attachment,omitempty"`
}

// AttachmentCapabilities carries the attachment pattern's storage-side
// declaration. Every field is what the pattern validated (defaults applied
// where the declaration omitted a value); none of it has a v2 execution —
// the projection exists so the declaration is inspectable and a future
// implementation has a contract to read.
type AttachmentCapabilities struct {
	StorageBackend      string   `yaml:"storage_backend" json:"storage_backend"`           // local | s3 | oss
	MaxFileSizeBytes    int64    `yaml:"max_file_size_bytes" json:"max_file_size_bytes"`   // >= 1024
	FileTypes           []string `yaml:"file_types" json:"file_types"`                     // MIME allowlist
	AccessInheritance   bool     `yaml:"access_inheritance" json:"access_inheritance"`     // inherit host record access
	ThumbnailGeneration bool     `yaml:"thumbnail_generation" json:"thumbnail_generation"` // thumbnails enabled
	VirusScan           bool     `yaml:"virus_scan" json:"virus_scan"`                     // virus scanning enabled
}

// LifecyclePinCap is an RFC-0013 §6.2 lifecycle pin projected by patterns that
// anchor on a lifecycle state or transition (snapshot on_state, document-flow
// source_gate). Kind is the pin kind ("state" | "transition"), Name the
// lifecycle state or transition name.
type LifecyclePinCap struct {
	Kind string `yaml:"kind,omitempty"`
	Name string `yaml:"name"`
}

// LedgerCapabilities projects the ledger pattern's static configuration onto
// the host. BalanceKey and the resolved bucket vocabulary are always present;
// the remaining fields appear only when declared.
type LedgerCapabilities struct {
	BalanceKey          []string                  `yaml:"balance_key"`
	Buckets             []string                  `yaml:"buckets,omitempty"`
	SoftEventsInJournal bool                      `yaml:"soft_events_in_journal,omitempty"`
	AllowNegativeOnHand bool                      `yaml:"allow_negative_on_hand,omitempty"`
	PostingOrder        string                    `yaml:"posting_order,omitempty"`
	AdjustSemantics     string                    `yaml:"adjust_semantics,omitempty"`
	EventMatrix         map[string]map[string]any `yaml:"event_matrix,omitempty"`
	OnTransition        *LedgerTransitionCap      `yaml:"on_transition,omitempty"`
}

// LedgerTransitionCap is the ledger on_transition pin: an RFC-0013 §6.2
// transition pin plus the events payload journaled when the host reaches it.
type LedgerTransitionCap struct {
	Kind   string   `yaml:"kind,omitempty"`
	Name   string   `yaml:"name"`
	Events []string `yaml:"events"`
}

// DocumentFlowCapabilities projects one document-flow instance onto the host
// (the derived document). CopyRefs lists the references preserved from the
// source document; TraceRefField is the host field tracing back to it.
type DocumentFlowCapabilities struct {
	SourceEntity  string           `yaml:"source_entity"`
	To            string           `yaml:"to"`
	DeriveAction  string           `yaml:"derive_action"`
	CopyRefs      []string         `yaml:"copy_refs"`
	TraceRefField string           `yaml:"trace_ref_field"`
	AllowRederive string           `yaml:"allow_rederive,omitempty"` // once (default) | many
	SourceGate    *LifecyclePinCap `yaml:"source_gate,omitempty"`    // state pin on SourceEntity
}

// SnapshotCapabilities projects one snapshot instance onto the host. At least
// one of Fields / Captures / Artifacts is present; Scope, when set, is a
// master-detail child whose lines are frozen on OnState.
type SnapshotCapabilities struct {
	OnState   LifecyclePinCap       `yaml:"on_state"`
	Fields    []string              `yaml:"fields,omitempty"`
	Captures  []SnapshotCaptureCap  `yaml:"captures,omitempty"`
	Artifacts []SnapshotArtifactCap `yaml:"artifacts,omitempty"`
	Scope     string                `yaml:"scope,omitempty"`
	LineSet   string                `yaml:"line_set,omitempty"` // frozen (default) | open
}

// SnapshotCaptureCap copies a value from a source expression into a host field
// when the snapshot freezes.
type SnapshotCaptureCap struct {
	TargetField string `yaml:"target_field"`
	From        string `yaml:"from"`
}

// SnapshotArtifactCap captures an artifact body reference into a host field
// when the snapshot freezes.
type SnapshotArtifactCap struct {
	TargetField string `yaml:"target_field"`
	Capture     string `yaml:"capture"`
}

// MultiCompanyCapabilities projects the multi-company partition configuration
// onto the host. PartitionDimensions names the required reference fields that
// partition records; SharedDefinition marks the entity as a shared definition;
// CrossPartition is none (default) | read_all | declared_pairs.
type MultiCompanyCapabilities struct {
	PartitionDimensions []string `yaml:"partition_dimensions"`
	SharedDefinition    bool     `yaml:"shared_definition,omitempty"`
	CrossPartition      string   `yaml:"cross_partition,omitempty"`
}

// BypassCap describes the bypass target: where the host record goes when
// the approval's `when` predicate is false (audit-report §二 "bypass_to").
type BypassCap struct {
	State  string `yaml:"state" json:"state"`
	Action string `yaml:"action" json:"action"`
}

// ApproverRefCap encodes a single approver reference from registry YAML:
// kind="role" → role name, or kind="user_field" → record field path.
type ApproverRefCap struct {
	Kind  string `yaml:"kind" json:"kind"` // "role" | "user_field"
	Role  string `yaml:"role,omitempty" json:"role,omitempty"`
	Field string `yaml:"field,omitempty" json:"field,omitempty"`
}

// StepCap mirrors an approval.steps[] entry from the registry: a numbered step
// with exactly one approver and an optional per-step skip pre-condition.
type StepCap struct {
	StepNumber int             `yaml:"step_number" json:"step_number"`
	Approver   *ApproverRefCap `yaml:"approver" json:"approver"`
	SkipWhen   string          `yaml:"skip_when,omitempty" json:"skip_when,omitempty"`
}

// ApprovalCapabilities is the CapIR projection for the approval pattern's
// extended params: bypass_to, steps[], exclude_initiator, and when expression.
// FreezeRules (Phase 4-P3) records state → frozen-field sets from the cross-
// pattern conjoin of freeze_on_submit=true with lifecycle.field_rules.
type ApprovalCapabilities struct {
	BypassTo           *BypassCap          `yaml:"bypass_to,omitempty" json:"bypass_to,omitempty"`
	Steps              []StepCap           `yaml:"steps,omitempty" json:"steps,omitempty"`
	ExcludeInitiator   bool                `yaml:"exclude_initiator,omitempty" json:"exclude_initiator,omitempty"`
	When               string              `yaml:"when,omitempty" json:"when,omitempty"`                       // CEL expression
	FreezeRules        map[string][]string `yaml:"freeze_rules,omitempty" json:"freeze_rules,omitempty"`       // state → frozen field names (P4-3: freeze_on_submit & lifecycle.field_rules conjoin)
	CandidateRoleNames []string            `yaml:"candidate_roles,omitempty" json:"candidate_roles,omitempty"` // NEW — resolved approver→candidates from approval.Expand (may_approve first operand)

	// NEW — lifecycle binding actions (registry L470-479 schema_extensions)
	EntryAction  string `yaml:"entry_action,omitempty" json:"entry_action,omitempty"`
	OnApprove    string `yaml:"on_approve,omitempty" json:"on_approve,omitempty"`
	OnReject     string `yaml:"on_reject,omitempty" json:"on_reject,omitempty"`
	OnRecall     string `yaml:"on_recall,omitempty" json:"on_recall,omitempty"`
	PendingState string `yaml:"pending_state,omitempty" json:"pending_state,omitempty"`
}

// ReportCapabilities is the reporting pattern's projection onto a host
// entity (RFC-0018): metrics (aggregations over closed-set aggs), the named
// time ranges every metric is evaluated against, the grouping dimensions and
// the breakdowns that reference one metric and one dimension by name. The
// request-side surface (filters / sort_fields / max_page_size) is carried
// verbatim until DP L3 grows a reporting consumer (00-decisions §4).
type ReportCapabilities struct {
	Metrics    []MetricCap    `yaml:"metrics,omitempty"`    // aggregations
	Ranges     []RangeCap     `yaml:"ranges,omitempty"`     // named time windows
	Dimensions []DimensionCap `yaml:"dimensions,omitempty"` // grouping axes
	Breakdowns []BreakdownCap `yaml:"breakdowns,omitempty"` // metric × dimension references

	Filters     []FilterCap `yaml:"filters,omitempty"`       // request-side predicates (L3, pending)
	SortFields  []string    `yaml:"sort_fields,omitempty"`   // request-side ORDER BY whitelist (L3, pending)
	MaxPageSize int64       `yaml:"max_page_size,omitempty"` // request-side ceiling (L3, pending)
}

// MetricCap declares one aggregation on the host entity (RFC-0018 §4). Agg
// is the closed set count|count_distinct|sum|avg|median|min|max; count must
// not name a field, every other agg requires one. Expression is the CEL
// form, mutually exclusive with agg/field — pending the CEL→SQL projector
// (S7a) a declared expression is a compile-time error (EXPR-PROJ-001), never
// a silent fallback.
type MetricCap struct {
	Name      string `yaml:"name"`                 // ^[a-z][a-z0-9_]*$, unique per host
	Label     string `yaml:"label,omitempty"`      // presentation label, carried to L4 Cell.Label
	Agg       string `yaml:"agg,omitempty"`        // closed-set aggregation
	Field     string `yaml:"field,omitempty"`      // subject field; count leaves it empty
	DateField string `yaml:"date_field,omitempty"` // window anchor; empty = created_at
	Unit      string `yaml:"unit,omitempty"`       // opaque result label, no conversion semantics
	// Filter is the measure's scope (WHERE-level, rides the metric), a
	// conjunction of closed-set predicates. Not the L3 request filter.
	Filter []MetricFilterCap `yaml:"filter,omitempty"`
	// Expression is the CEL metric form; empty unless declared.
	Expression string `yaml:"expression,omitempty"`
}

// MetricFilterCap is one scope predicate of a metric's filter conjunction.
type MetricFilterCap struct {
	Field  string   `yaml:"field"`
	Op     string   `yaml:"op"` // closed subset, ref_is_sentinel excluded
	Values []string `yaml:"values,omitempty"`
}

// RangeCap declares one named time window (RFC-0018 §5). Kind is
// calendar|rolling (calendar when empty); Period the closed set
// day|week|month|year|all; WindowDays is rolling-only and must be positive;
// Offset shifts the whole window by whole periods, calendar only. Cross-host
// same-name ranges must be field-identical (PAT-RPT-027).
type RangeCap struct {
	Name       string `yaml:"name"`
	Label      string `yaml:"label,omitempty"`
	Kind       string `yaml:"kind,omitempty"`        // "" = calendar
	Period     string `yaml:"period"`                // day|week|month|year|all
	WindowDays int64  `yaml:"window_days,omitempty"` // rolling only, > 0
	Offset     int    `yaml:"offset,omitempty"`      // calendar + period != all only
}

// DimensionCap declares one grouping axis on the host entity (RFC-0018 §6).
// The three modes are mutually exclusive: an own field (enum, plus boolean)
// with a declaration-time closed set, a bucket over a temporal field, or a
// via chain of many-to-one reference hops (depth ≤ 4) ending in an
// enum/boolean/reference field. data_type is deliberately absent — the
// grouping behavior derives from the field type.
type DimensionCap struct {
	Name   string `yaml:"name"`
	Label  string `yaml:"label,omitempty"`
	Field  string `yaml:"field"`
	Via    string `yaml:"via,omitempty"`    // one hop or a dotted chain (ViaChain semantics)
	Bucket string `yaml:"bucket,omitempty"` // day|week|month|quarter|year
}

// BreakdownCap references one metric and one dimension, both declared on the
// same host (RFC-0018 §7). It restates no aggregation and no grouping —
// that single-sourcing is what makes "card number ≠ table number" a
// compile-time error class.
type BreakdownCap struct {
	Name    string `yaml:"name"`
	Label   string `yaml:"label,omitempty"`
	Metric  string `yaml:"metric"`
	GroupBy string `yaml:"group_by"`
}

// FilterCap declares one request-side filter predicate on a host entity.
// HAVING-style aggregated filters are deliberately absent: filtering on an
// aggregate result belongs to the analysis track (S7a) or a Declared Service,
// not to this pattern (RFC-0018 §8 item 2).
type FilterCap struct {
	Field    string `yaml:"field"`    // BIR-declared field on the host
	Operator string `yaml:"operator"` // eq|neq|gt|lt|gte|lte|in
}

// WebhookCap describes a single webhook endpoint configuration on an entity.
type WebhookCap struct {
	Path             string                  `yaml:"path"`                        // e.g. /entities/webhooks
	DeliveryMethod   string                  `yaml:"delivery_method"`             // POST
	EventVersion     string                  `yaml:"event_version"`               // e.g. v1.0.0
	HMACAlgorithm    string                  `yaml:"hmac_algorithm"`              // e.g. HMAC-SHA256
	URLMaxLength     int64                   `yaml:"url_max_length"`              // max endpoint URL length
	DeliveryStrategy DeliveryStrategyCap     `yaml:"delivery_strategy"`           // retry/backoff config
	DeadLetterQueue  *WebhookDeadLetterQueue `yaml:"dead_letter_queue,omitempty"` // nil = disabled
}

// DeliveryStrategyCap holds retry and backoff parameters for webhook deliveries.
type DeliveryStrategyCap struct {
	MaxRetries          int32  `yaml:"max_retries"`           // max delivery attempts (0..100)
	BackoffStrategy     string `yaml:"backoff_strategy"`      // exponential|fixed|none
	BaseIntervalSeconds int32  `yaml:"base_interval_seconds"` // seconds, defaults to 1
	MaxIntervalSeconds  int32  `yaml:"max_interval_seconds"`  // seconds, defaults to 60
	TimeoutSeconds      int32  `yaml:"timeout_seconds"`       // request timeout, defaults to 5
}

// WebhookDeadLetterQueue describes the DLQ for failed webhook deliveries.
type WebhookDeadLetterQueue struct {
	Enabled           bool  `yaml:"enabled"`
	RetentionDays     int64 `yaml:"retention_days"`       // days to retain dead-letter entries
	MaxEntriesPerHost int64 `yaml:"max_entries_per_host"` // per-host cap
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
		len(e.ValidationKinds) != 0 ||
		e.DeleteSemantics != "" ||
		e.OptimisticLock ||
		e.OptimisticLockField != "" ||
		len(e.SystemFields) != 0 ||
		e.Stakeholder != nil ||
		e.SoDConstraints != nil ||
		e.Assignment != nil ||
		e.Ledger != nil ||
		e.DocumentFlow != nil ||
		e.Snapshot != nil ||
		e.MultiCompany != nil
}

// ExpressionRule is a checked, portable Level 2 scalar CEL rule. The expression
// is stored verbatim and evaluated at runtime by the target's CEL runtime; Type
// is its result type and Params maps each referenced field to its scalar type.
type ExpressionRule struct {
	Kind string `yaml:"kind"` // computed | validation | invariant
	// Name is the BIR constraint's declared name, carried through unchanged.
	// It is semantically inert on its own — the message is what a runtime
	// shows — but it is the only stable coordinate an i18n message key can be
	// built from (RFC-0007 §11.1 #5), and dropping it here would leave the
	// derived key with no consumer.
	Name       string            `yaml:"name,omitempty"`
	Field      string            `yaml:"field,omitempty"`
	Expression string            `yaml:"expression"`
	Type       string            `yaml:"type,omitempty"`
	Params     map[string]string `yaml:"params,omitempty"`
	Message    string            `yaml:"message,omitempty"`
	Source     *trace.SourceRef  `yaml:"source,omitempty"`
}

// Transition is a deterministic (from, action) state transition.
type Transition struct {
	From   string `yaml:"from" json:"from"`
	To     string `yaml:"to" json:"to"`
	Action string `yaml:"action" json:"action"`
	Guard  string `yaml:"guard,omitempty" json:"guard,omitempty"` // optional CEL guard expression (PAT-CONFLICT)
}

// LifecycleStateFieldRules holds field-level constraints for a single lifecycle state.
type LifecycleStateFieldRules struct {
	Editable []string `yaml:"editable,omitempty"`
	Required []string `yaml:"required,omitempty"`
}

// Lifecycle is a single-field state machine.
type Lifecycle struct {
	Field          string                              `yaml:"field"`
	States         []string                            `yaml:"states"`
	Initial        string                              `yaml:"initial"`
	Transitions    []Transition                        `yaml:"transitions"`
	TerminalState  bool                                `yaml:"terminal_state,omitempty"`  // true when any terminal states declared (G2-9 terminal CRUD deny)
	TerminalStates []string                            `yaml:"terminal_states,omitempty"` // terminal state names from params.terminal
	FieldRules     map[string]LifecycleStateFieldRules `yaml:"field_rules,omitempty"`     // state → {editable, required}
	Source         *trace.SourceRef                    `yaml:"source,omitempty"`
}

// PermissionPolicy contains the Level 2 object and record grant axes.
type PermissionPolicy struct {
	OwnershipField   string           `yaml:"ownership_field,omitempty" json:"ownership_field,omitempty"`
	OwnershipActions []string         `yaml:"ownership_actions,omitempty" json:"ownership_actions,omitempty"`
	Roles            []RoleGrant      `yaml:"roles,omitempty" json:"roles,omitempty"`
	Source           *trace.SourceRef `yaml:"source,omitempty" json:"source,omitempty"`

	// NEW: ownership param extras (registry L28-44).
	RequiredOwner   bool   `yaml:"required_owner,omitempty" json:"required_owner,omitempty"`     // default true (SF-06 axiom)
	OwnershipTarget string `yaml:"ownership_target,omitempty" json:"ownership_target,omitempty"` // "User" | "Group", default "User"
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

// MaskConfig defines degraded presentation for unauthorized readers.
type MaskConfig struct {
	Default string     `yaml:"default" json:"default"` // omit | null_mask | error
	Rules   []MaskRule `yaml:"rules,omitempty" json:"rules,omitempty"`
}

// MaskRule maps a role set to a masking strategy.
type MaskRule struct {
	Roles    []string      `yaml:"roles" json:"roles"`
	Strategy string        `yaml:"strategy" json:"strategy"` // partial | full_placeholder
	Reveal   *RevealConfig `yaml:"reveal,omitempty" json:"reveal,omitempty"`
}

// RevealConfig controls partial reveal behavior for partial strategy.
type RevealConfig struct {
	Mode  string `yaml:"mode" json:"mode"` // last_n | first_n | fixed_length
	Count int    `yaml:"count" json:"count"`
}

// SearchableConfig controls search/filter permissions on a field.
type SearchableConfig struct {
	Exact string `yaml:"exact,omitempty" json:"exact,omitempty"` // "false" | "inherit_readable" | role[] serialized
	Fuzzy string `yaml:"fuzzy,omitempty" json:"fuzzy,omitempty"` // same as exact
}

// StorageConfig declares physical storage intent (DDL codegen only).
type StorageConfig struct {
	EncryptAtRest  bool   `yaml:"encrypt_at_rest" json:"encrypt_at_rest"`
	KeyRef         string `yaml:"key_ref,omitempty" json:"key_ref,omitempty"`
	Classification string `yaml:"classification,omitempty" json:"classification,omitempty"`
}

// WhenOverride is a state-driven visibility override for field-level permissions.
type WhenOverride struct {
	States     []string `yaml:"states" json:"states"` // lifecycle state names
	ReadableBy []string `yaml:"readable_by,omitempty" json:"readable_by,omitempty"`
	WritableBy []string `yaml:"writable_by,omitempty" json:"writable_by,omitempty"`
}

// FieldGrant is a single field-level security grant projected by the
// field-security Pattern. It is the field axis, orthogonal to RoleGrant's
// object/action axis (SF-24). Both readable_by and writable_by dimensions are
// implemented; additional multi-dimensional fields (mask/exportable/searchable/ storage/when/profiles) project per registry YAML params.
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
	WritableBy []string `yaml:"writable_by,omitempty"` // field-security writable permissions (P0: G1-4a)

	// NEW: multi-dimensional security dimensions (field-security.yaml L107+)
	Mask          *MaskConfig       `yaml:"mask,omitempty"`       // P0: degraded presentation for unauthorized readers
	Exportable    string            `yaml:"exportable,omitempty"` // P0: "inherit_readable" | "false" | role[] serialized
	Searchable    *SearchableConfig `yaml:"searchable,omitempty"` // P1: search/filter permission controls
	Storage       *StorageConfig    `yaml:"storage,omitempty"`    // P1: encrypt_at_rest, key_ref, classification
	WhenOverrides []WhenOverride    `yaml:"when,omitempty"`       // P3: state-driven visibility overrides
	ProfileName   string            `yaml:"profile,omitempty"`    // P2: resolved profile name reference
}

// AssignmentCapabilities declares work assignment slots on the host entity.
type AssignmentCapabilities struct {
	Mode            string   `yaml:"mode" json:"mode"`   // reassign_owner | assignee_field
	Field           string   `yaml:"field" json:"field"` // assignee/owner field name
	GroupField      string   `yaml:"group_field,omitempty" json:"group_field,omitempty"`
	AllowGroup      bool     `yaml:"allow_group,omitempty" json:"allow_group,omitempty"`
	Multiplicity    string   `yaml:"multiplicity" json:"multiplicity"`                               // single | multi
	Actions         []string `yaml:"actions,omitempty" json:"actions,omitempty"`                     // [assign, reassign, claim]
	ClaimOwnCreated string   `yaml:"claim_own_created,omitempty" json:"claim_own_created,omitempty"` // deny|allow|tenant
}

// NotificationCapabilities declares subscription slots and event-notification rules.
// Watching or receiving grants no visibility — orthogonal to access control.
type NotificationCapabilities struct {
	Watch         bool               `yaml:"watch,omitempty"`
	Events        []string           `yaml:"events,omitempty"`
	AutoSubscribe []string           `yaml:"auto_subscribe,omitempty"`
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

	// MergedEvents is the union of canonical audit events plus cross-pattern
	// actions pulled in by composition rules (e.g. approval submit/approve/reject,
	// assignment assign/reassign/claim). Populated by AuditLogPattern.Expand when
	// MergeApprovalEvents=true and the corresponding sibling pattern is present.
	MergedEvents []string `yaml:"merged_events,omitempty"`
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

	// Export is the export projection declaration (RFC-0019 §6, S5-B): the
	// read-only half of the pattern. Nil when the directions do not include
	// export or no export block was declared.
	Export *ExportDeclaration `yaml:"export,omitempty"`
}

// ExportDeclaration declares one export projection for the host entity
// (RFC-0019 §6). The final column set is the declared columns intersected
// with the DP L1 read projection and the field authorizations — the
// intersection is applied by the lowering, which holds the DP; this
// declaration carries the author's intent verbatim.
type ExportDeclaration struct {
	// Format is the single closed-set value {csv, xlsx} (one endpoint, one
	// format; the family is the ceiling's concept, not the endpoint's).
	Format string `yaml:"format"`
	// Columns are the requested export columns; each must resolve to a host
	// field (CAP-015). Empty means the pattern's exchange field set.
	Columns []string `yaml:"columns,omitempty"`
	// Filters name the host fields the consumer may filter by; the operator
	// and value shapes belong to the L3 request surface the list endpoint
	// shares (CAP-016 for a non-resolving name).
	Filters []string `yaml:"filters,omitempty"`
	// Scope carries the closed-set row selection: the named time window.
	Scope *ExportScope `yaml:"scope,omitempty"`
}

// ExportScope is the closed-set scope block. The named-slice reference
// (scope.set) is deliberately absent this round — its landing spot belongs
// to the S5b RFC.
type ExportScope struct {
	Range *ExportRange `yaml:"range,omitempty"`
}

// ExportRange is the declared time window: the anchor field, the named
// range it resolves to (CAP-022 when the name is undeclared), and whether
// the request must carry the window (422 when required and absent).
type ExportRange struct {
	Field    string `yaml:"field"`
	From     string `yaml:"from,omitempty"`
	Required bool   `yaml:"required,omitempty"`
}

// SoDConstraints encodes Separation of Duties (SoD) mutually exclusive role pairs.
// Compliant with SAP GRC mutual exclusion and WD-24 "Exclude Initiator" requirements.
type SoDConstraints struct {
	// ConflictsWith lists mutually exclusive role pairs: a subject MUST NOT be
	// granted both roles in a pair simultaneously (PAT-PERM monotonicity preserved).
	ConflictsWith []RoleSoDPair `yaml:"conflicts_with,omitempty"`
}

// RoleSoDPair declares one SoD conflict pair. Both roles must exist in the
// host's role declarations; validity is checked at compile-time by the rbac expander.
type RoleSoDPair struct {
	RoleA string `yaml:"role_a"`
	RoleB string `yaml:"role_b"`
}

// StakeholderRoles defines one entry in the stakeholder role dictionary.
type StakeholderRoles struct {
	Code        string `yaml:"code" json:"code"`
	Cardinality string `yaml:"cardinality,omitempty" json:"cardinality,omitempty"`
	Label       string `yaml:"label,omitempty" json:"label,omitempty"`
}

// StakeholderCapabilities is the CapIR projection for the stakeholder pattern.
type StakeholderCapabilities struct {
	Roles            []StakeholderRoles `yaml:"roles"`
	SubjectTypes     []string           `yaml:"subject_types,omitempty"`
	ActionVocabulary []string           `yaml:"actions,omitempty"` // [appoint, remove]
	GrantActions     []string           `yaml:"grant_actions,omitempty"`
}

// SequenceCapabilities declares sequence-numbering configuration for a host entity.
// Projects all parsed sequence parameters (field, mask, reset, allocate_on, gap
// tolerance, admin/floor/ceiling overlays) so downstream consumers (schema generator,
// render pipeline) can consume the full sequence definition metadata.
type SequenceCapabilities struct {
	// Field is the original sequence field name declared on the host.
	Field string `yaml:"field"`

	// Mask is the mask template containing date tokens (e.g. "{YYYY}-{MM}-{DD}-SEQ").
	Mask string `yaml:"mask"`

	// Reset defines the period after which the sequence resets: never|yearly|monthly|daily.
	Reset string `yaml:"reset"`

	// AllocateOn captures the lifecycle action pin that triggers sequence allocation.
	AllocateOn *AllocateOnCap `yaml:"allocate_on,omitempty"`

	// GapTolerance controls gap behaviour: gaps_allowed or strict_no_gap.
	GapTolerance string `yaml:"gap_tolerance,omitempty"`

	// Admin is the overlay mode: overlay|off|inherited (empty string = defaults).
	Admin string `yaml:"admin,omitempty"`

	// FloorPresent is true when a floor overlay was specified in config.
	FloorPresent bool `yaml:"floor_present,omitempty"`

	// CeilingPresent is true when a ceiling overlay was specified in config.
	CeilingPresent bool `yaml:"ceiling_present,omitempty"`
}

// AllocateOnCap describes the lifecycle action pin that triggers sequence allocation.
type AllocateOnCap struct {
	Kind string `yaml:"kind"`
	Name string `yaml:"name"`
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

	// Route is the semantic route carrier: Base + member position + logical
	// slot + literal suffix. It never carries route punctuation; a target's
	// templates spell that (A1, DECISION-2026-10-20). Path above remains the
	// single serialized spelling and is derived from this carrier; ValidateRoutes
	// pins the two together. The carrier is not serialized because Path is the
	// one spelling an artifact carries (the checked-in goldens keep it byte for
	// byte), and the in-memory IR is what Lower and the renderers consume.
	Route routepath.RoutePath `yaml:"-" json:"-"`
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

// Form modes. A page either creates a record or edits one; the distinction is
// what makes a form page a consumer of the entity read (an edit form prefills
// from the entity GET, a create form writes without reading). Named to mirror
// sc-mini's capir pair (its internal/capir/types.go), which states the same
// create|edit closed set at the same layer.
const (
	ModeCreate = "create"
	ModeEdit   = "edit"
)

// PageCap is a frontend page shell intent. Column/field names are logical BIR names.
type PageCap struct {
	Kind string `yaml:"kind"`
	// Mode is create|edit and is meaningful only on a `kind: form` page; the
	// pattern declares no mode on a list page and none is emitted there. It is
	// a STRUCTURAL fact, not a product decision: which of the two form pages a
	// pattern expands — the `/create` route or the `/:id/edit` route — is
	// fixed by the crud pattern (internal/pattern/crud.go), and the mode
	// records it so consumers need not re-derive it from the path. Consumers
	// include internal/projection/wire's isEditForm, which previously inferred
	// the same fact by searching the route for `:id`.
	Mode         string              `yaml:"mode,omitempty"`
	Entity       string              `yaml:"entity"`
	Label        string              `yaml:"label"`
	Path         string              `yaml:"path"`
	Route        routepath.RoutePath `yaml:"-" json:"-"`
	API          string              `yaml:"api"`
	Search       string              `yaml:"search,omitempty"`
	SearchFields []string            `yaml:"search_fields,omitempty"`
	ListColumns  []string            `yaml:"list_columns,omitempty"`
	FormFields   []string            `yaml:"form_fields,omitempty"`
}

// ValidateRoutes pins every endpoint and page to one route fact: the
// serialized Path must be exactly the semantic Route's portable spelling. A
// zero carrier is accepted only for an unpunctuated collection path (legacy
// in-memory fixtures); a member route must carry its RoutePath, so `:id` can
// never re-enter the IR as syntax without a producer stating what it means.
func (e EntityCapabilities) ValidateRoutes() error {
	for i := range e.Endpoints {
		ep := &e.Endpoints[i]
		if err := ep.Route.CheckSpelling(ep.Path); err != nil {
			return fmt.Errorf("entity %s endpoint %q: %w", e.Entity, ep.Path, err)
		}
	}
	for i := range e.Pages {
		page := &e.Pages[i]
		if err := page.Route.CheckSpelling(page.Path); err != nil {
			return fmt.Errorf("entity %s page %q: %w", e.Entity, page.Path, err)
		}
	}
	return nil
}
