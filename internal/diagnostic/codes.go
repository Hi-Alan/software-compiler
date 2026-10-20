package diagnostic

// Namespace is the diagnostic-code namespace a code belongs to. The set is
// fixed by spec/06 §5.3 (KERN / PAT / EXPR / CAP / ACT / PROC) plus the WIRE
// segment approved by ADR-0001 §15.1 and the PRES segment used by the
// presentation and projection passes.
type Namespace string

const (
	NamespaceKernel       Namespace = "KERN"
	NamespacePattern      Namespace = "PAT"
	NamespaceExpression   Namespace = "EXPR"
	NamespaceCapability   Namespace = "CAP"
	NamespaceAction       Namespace = "ACT"
	NamespaceProcessing   Namespace = "PROC"
	NamespacePresentation Namespace = "PRES"
	NamespaceWire         Namespace = "WIRE"
	// NamespaceI18N is the internationalization segment (RFC-0007 §11.9,
	// S6b-B). The numbers were pre-registered in
	// docs/planning/integrate-sc-mini/code-mapping.md §3.2 and the RFC fixed
	// which ones are live this batch — I18N-001 / I18N-007 stay reserved.
	NamespaceI18N Namespace = "I18N"
)

// Status distinguishes codes the compiler can raise today from codes that are
// registered ahead of the implementation that will raise them.
type Status string

const (
	// StatusActive marks a code that call sites may raise today.
	StatusActive Status = "active"
	// StatusReserved marks a code whose number is claimed and whose meaning is
	// fixed, but which no call site raises yet. Reserved codes exist so that a
	// later task can land the check without renumbering.
	StatusReserved Status = "reserved"
)

// CodeDef is the single source of truth for one diagnostic code.
type CodeDef struct {
	Code      string    `json:"code"`
	Severity  Severity  `json:"severity"`
	Namespace Namespace `json:"namespace"`
	Meaning   string    `json:"meaning"`
	Status    Status    `json:"status"`
}

// codeTable is the registry. Every code literal used anywhere in the repository
// must appear here; TestCodeLiteralsAreRegistered enforces that in both
// directions. Severity and meaning are transcribed from the authoritative
// source noted in each entry's group comment.
var codeTable = []CodeDef{
	// ---- Kernel: Business IR document, entities, fields, relations -------
	// Source: internal/bir/validate.go, internal/bir/field_types.go,
	// internal/pass/relation.go, internal/pass/lower.go.
	{Code: "KERN-001", Severity: SeverityError, Namespace: NamespaceKernel, Meaning: "entity name is duplicated", Status: StatusActive},
	{Code: "KERN-002", Severity: SeverityError, Namespace: NamespaceKernel, Meaning: "field name is duplicated within an entity or conflicts with an injected system column", Status: StatusActive},
	{Code: "KERN-003", Severity: SeverityError, Namespace: NamespaceKernel, Meaning: "reference target is missing or relation target is required", Status: StatusActive},
	{Code: "KERN-004", Severity: SeverityError, Namespace: NamespaceKernel, Meaning: "field attribute combination is invalid (e.g. enum with no values)", Status: StatusActive},
	{Code: "KERN-005", Severity: SeverityWarning, Namespace: NamespaceKernel, Meaning: "presentation hint references an unknown field", Status: StatusActive},
	{Code: "KERN-006", Severity: SeverityError, Namespace: NamespaceKernel, Meaning: "name does not match the required identifier form", Status: StatusActive},
	{Code: "KERN-007", Severity: SeverityError, Namespace: NamespaceKernel, Meaning: "required document, entity, or field member is missing or empty", Status: StatusActive},
	{Code: "KERN-008", Severity: SeverityError, Namespace: NamespaceKernel, Meaning: "relation is malformed (bad name, unsupported type, or conflicting member)", Status: StatusActive},
	{Code: "KERN-009", Severity: SeverityError, Namespace: NamespaceKernel, Meaning: "field type is outside the closed type set, or target is set on a non-reference", Status: StatusActive},
	{Code: "KERN-010", Severity: SeverityError, Namespace: NamespaceKernel, Meaning: "Level 1 cardinality: only one reference/collection per target", Status: StatusActive},
	{Code: "KERN-011", Severity: SeverityError, Namespace: NamespaceKernel, Meaning: "relation pass rejected the relation set", Status: StatusActive},
	{Code: "KERN-012", Severity: SeverityError, Namespace: NamespaceKernel, Meaning: "lowering input is missing or inconsistent (enrichment, capability IR, entity lookup)", Status: StatusActive},

	// ---- Kernel: relation-declaration segment (KERN-REL-*) ----------------
	// Source: internal/bir/validate.go (validateEdgeVocabulary, the relation
	// loop) and docs/planning/integrate-sc-mini/code-mapping.md §4.3.
	// KERN-REL-003/004/007/008 are Reserved: their conditions are written
	// against `relation.via` / `relation.inverse`, author surfaces BIR 0.2
	// does not have (schemas/business.ir.schema.yaml has no `via`/`inverse`
	// key). KERN-REL-007's condition is decidable in the derived-anchor form
	// but KERN-010 already raises on it and a golden pins that code.
	{Code: "KERN-REL-001", Severity: SeverityError, Namespace: NamespaceKernel, Meaning: "relation strength and on_delete are incompatible", Status: StatusActive},
	{Code: "KERN-REL-002", Severity: SeverityError, Namespace: NamespaceKernel, Meaning: "relation name is duplicated within an entity", Status: StatusActive},
	{Code: "KERN-REL-003", Severity: SeverityError, Namespace: NamespaceKernel, Meaning: "relation via does not resolve to <Entity>.<field> (no via surface in BIR)", Status: StatusReserved},
	{Code: "KERN-REL-004", Severity: SeverityError, Namespace: NamespaceKernel, Meaning: "relation via points at a field that is not of type reference (no via surface in BIR)", Status: StatusReserved},
	{Code: "KERN-REL-005", Severity: SeverityError, Namespace: NamespaceKernel, Meaning: "relation strength is outside the closed set (lookup|master_detail)", Status: StatusActive},
	{Code: "KERN-REL-006", Severity: SeverityError, Namespace: NamespaceKernel, Meaning: "relation on_delete is outside the closed set (restrict|set_null|cascade|reparent)", Status: StatusActive},
	{Code: "KERN-REL-007", Severity: SeverityError, Namespace: NamespaceKernel, Meaning: "two relations anchor the same reference field (KERN-010 raises on the decidable form)", Status: StatusReserved},
	{Code: "KERN-REL-008", Severity: SeverityError, Namespace: NamespaceKernel, Meaning: "relation inverse name collides with another relation (no inverse surface in BIR)", Status: StatusReserved},
	{Code: "KERN-REL-009", Severity: SeverityError, Namespace: NamespaceKernel, Meaning: "on_delete set_null requires an optional (non-required) field", Status: StatusActive},

	// ---- Expressions -----------------------------------------------------
	// Source: internal/expression/expression.go, internal/bir/validate.go.
	{Code: "EXPR-TYPE-001", Severity: SeverityError, Namespace: NamespaceExpression, Meaning: "CEL environment or result type does not match the declared type", Status: StatusActive},
	{Code: "EXPR-REF-001", Severity: SeverityError, Namespace: NamespaceExpression, Meaning: "expression references an undeclared symbol", Status: StatusActive},
	// EXPR-PROJ-002 is the info-grade sibling RFC-0020 §6 adds: a CEL-form
	// precondition is a legal declaration that simply cannot project to the
	// client (only the closed-set predicate form compiles to a frontend
	// disable), so the degradation is announced, never rejected. Contrast
	// EXPR-PROJ-001, which RFC-0018 narrowed to outright rejection.
	{Code: "EXPR-PROJ-002", Severity: SeverityInfo, Namespace: NamespaceExpression, Meaning: "a CEL-form precondition executes server-side only and cannot project to the client; the closed-set predicate form is the projectable one (new info code, RFC-0020 §6)", Status: StatusActive},

	// EXPR-PROJ-001 is raised when a CEL expression cannot be projected through
	// every layer (here: metric expression → SQL), so the construct is rejected
	// outright. RFC-0018 owner ruling: the CEL expression surface is the sole
	// expressive outlet, and pending CEL→SQL (S7a) a declaration must fail
	// loudly instead of degrading silently. Severity is error, overriding the
	// spec's informative note for this scenario; see reports/S4-B.md.
	{Code: "EXPR-PROJ-001", Severity: SeverityError, Namespace: NamespaceExpression, Meaning: "expression cannot be projected through all layers: the construct is rejected rather than degraded (CEL→SQL compiler pending, S7a)", Status: StatusActive},

	// ---- Patterns --------------------------------------------------------
	// Source: patterns/registry/*.yaml `diagnostics:` blocks, which are the
	// authority for these meanings and severities.
	{Code: "PAT-001", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "pattern name is not registered", Status: StatusActive},
	{Code: "PAT-002", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "pattern params are not well formed", Status: StatusActive},
	{Code: "PAT-003", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "host requirements are not satisfied (field, enum, or prerequisite missing)", Status: StatusActive},
	{Code: "PAT-004", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "a pattern's declared Requires() prerequisite is absent from the host", Status: StatusActive},
	// PAT-005 is raised by internal/pattern/notification.go for a repeated
	// (event, when, recipients) tuple.
	{Code: "PAT-005", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "duplicate declaration within the pattern (e.g. repeated notification rule tuple)", Status: StatusActive},
	// PAT-020 is a warning (soft-delete auto-injects deleted_at), and pattern
	// Expand has no warning channel; reserved until that channel exists.
	{Code: "PAT-020", Severity: SeverityWarning, Namespace: NamespacePattern, Meaning: "soft delete is declared but deleted_at is missing", Status: StatusActive},

	// crud actions subset param (RFC-0020 §5). The closed set is
	// {list, get, create, update, delete}; the default is all five verbs, so
	// every existing declaration keeps its current expansion and the goldens
	// stay untouched. The codes are the sc-mini structural ACT codes' landing
	// at the param face (code-mapping.md §4.7 note: ACT-003 → PAT-CRUD-001,
	// ACT-002 → PAT-CRUD-002, ACT-009 → PAT-CRUD-003; the sc-mini spellings
	// stay out of the Meaning text so the lockstep test does not read them
	// as live literals — the ACT namespace is reserved for the merge-conflict
	// family, RFC-0020 §10/Q4).
	{Code: "PAT-CRUD-001", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "crud actions param declares a value outside the closed set {list, get, create, update, delete}", Status: StatusActive},
	{Code: "PAT-CRUD-002", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "crud actions param declares a duplicate verb", Status: StatusActive},
	{Code: "PAT-CRUD-003", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "crud actions param is empty or omits list: a crud instance with no list action is dead", Status: StatusActive},

	// attachment Pattern.
	//
	// Drift: the Go call sites in internal/pattern/attachment.go emit the
	// `PAT-ATT-*` segment, while patterns/registry/attachment.yaml declares
	// `PAT-ATTC-*` for the same four conditions. The Go spelling is active
	// because that is what the compiler actually emits today. The registry
	// spelling is reserved (cap-audit batch 3b, CONF-INFRA-2): 001's condition
	// is already raised as PAT-ATT-001, 002/003 are runtime upload checks with
	// no compile-time author path, and 004 needs target-adapter knowledge that
	// Pattern Expand does not have. Reconciling the two spellings is RFC-0031's
	// call: renaming either side changes observable diagnostics.
	{Code: "PAT-ATT-001", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "attachment requires the host entity to have at least one field", Status: StatusActive},
	{Code: "PAT-ATT-002", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "attachment storage_backend is not one of the allowed providers", Status: StatusActive},
	{Code: "PAT-ATT-003", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "attachment max_file_size_bytes is below the 1KB floor", Status: StatusActive},
	{Code: "PAT-ATTC-001", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "registry spelling of PAT-ATT-001 (attachment requires host fields); the condition is raised as PAT-ATT-001 today", Status: StatusReserved},
	{Code: "PAT-ATTC-002", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "an uploaded file's MIME type is not in allowed_content_types (runtime upload check)", Status: StatusReserved},
	{Code: "PAT-ATTC-003", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "an uploaded file exceeds max_file_size_bytes (runtime upload check; the declared 1KB floor is PAT-ATT-003)", Status: StatusReserved},
	{Code: "PAT-ATTC-004", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "the storage provider has no compliant target adapter (target capability, not a declaration check)", Status: StatusReserved},
	{Code: "PAT-ATTC-WARN-001", Severity: SeverityWarning, Namespace: NamespacePattern, Meaning: "access inheritance has no parent entity relation defined", Status: StatusActive},

	{Code: "PAT-CONFLICT-001", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "conflicting pattern claims are unresolved", Status: StatusActive},
	// PAT-DEPTH-001 is a runtime data check (max_depth is projected as an
	// intent for the target), so the compiler has no author path for it.
	{Code: "PAT-DEPTH-001", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "maximum tree depth exceeded at runtime", Status: StatusReserved},
	// PAT-DG-001 is raised by internal/pattern/masterdetail.go when
	// delete_guard is declared without lifecycle on the host.
	{Code: "PAT-DG-001", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "delete_guard is declared but the host has no lifecycle pattern", Status: StatusActive},
	{Code: "PAT-INV-001", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "post-expansion capability invariant failed", Status: StatusActive},
	{Code: "PAT-INV-002", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "filter tier exceeds level 1", Status: StatusActive},
	{Code: "PAT-PERM-001", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "permission claim is not expressible (deny/revoke/except, or org-scope tightening)", Status: StatusActive},

	// reporting Pattern (RFC-0018). Landing segment for sc-mini's MET-* family;
	// the per-code mapping is docs/planning/integrate-sc-mini/code-mapping.md
	// §4.9 (updated by RFC-0018 §9: MET-001..007 → 020..026 as a family,
	// MET-017/018 → 018/019). The metric vocabulary is closed: aggs
	// (count/count_distinct/sum/avg/median/min/max) and filter ops; spelling
	// lives on the target's storage vocabulary, not the pattern.
	{Code: "PAT-RPT-001", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "metric.field does not resolve to a field on the host entity (sc-mini MET-013)", Status: StatusActive},
	{Code: "PAT-RPT-002", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "dimension grouping cannot be resolved: field absent from the host, via+bucket combined, via is not a host reference, via chain never lands, or via depth exceeds 4 (sc-mini MET-021)", Status: StatusActive},
	{Code: "PAT-RPT-003", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "metric agg is outside the closed aggregate set, or a metric declares both the agg/field and expression forms (sc-mini MET-011)", Status: StatusActive},
	{Code: "PAT-RPT-004", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "metric name does not match the identifier form (sc-mini MET-008)", Status: StatusActive},
	{Code: "PAT-RPT-005", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "metric name is duplicated (sc-mini MET-009)", Status: StatusActive},
	// PAT-RPT-006 (sc-mini MET-010, metric.entity not a declared entity) is
	// unreachable under RFC-0018: the per-metric entity param is deleted and
	// metrics declare on their host. Reserved so the mapped number is kept.
	{Code: "PAT-RPT-006", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "metric.entity is not a declared entity (unreachable: RFC-0018 removed the entity param; metrics declare on their host)", Status: StatusReserved},
	{Code: "PAT-RPT-007", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "aggregating metric declares no field, or count names a field (sc-mini MET-012)", Status: StatusActive},
	{Code: "PAT-RPT-008", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "metric date_field does not resolve to a date/datetime field (sc-mini MET-014)", Status: StatusActive},
	{Code: "PAT-RPT-009", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "count_distinct is only meaningful on reference or enum fields (sc-mini MET-015)", Status: StatusActive},
	{Code: "PAT-RPT-010", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "sum/avg/median require a numeric field (sc-mini MET-016)", Status: StatusActive},
	{Code: "PAT-RPT-011", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "filter declaration is invalid: metric.filter op outside the allowed subset (ref_is_sentinel excluded), field not resolvable, or values missing; same shape for the request-side reporting filters (sc-mini MET-019)", Status: StatusActive},
	{Code: "PAT-RPT-012", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "dimension or breakdown name does not match the identifier form or duplicates another (sc-mini MET-020)", Status: StatusActive},
	{Code: "PAT-RPT-013", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "dimension.bucket is outside the closed set day|week|month|quarter|year or used on a non-temporal field (sc-mini MET-022)", Status: StatusActive},
	{Code: "PAT-RPT-014", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "breakdown.metric is not declared in the host's metrics (sc-mini MET-023)", Status: StatusActive},
	{Code: "PAT-RPT-015", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "breakdown.group_by is not declared in the host's dimensions (sc-mini MET-024)", Status: StatusActive},
	// PAT-RPT-016 (sc-mini MET-025, breakdown across entities) is unreachable
	// under RFC-0018: metric, dimension, and breakdown share one declaration
	// site, so the condition is constructed away. Reserved, number not reused.
	{Code: "PAT-RPT-016", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "a breakdown's dimension and metric are declared on different entities (unreachable: RFC-0018 shares one declaration site per host)", Status: StatusReserved},
	{Code: "PAT-RPT-017", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "dimension groups a field whose type is neither enum nor boolean and declares no via or bucket (sc-mini MET-026)", Status: StatusActive},
	{Code: "PAT-RPT-018", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "range.offset is declared on period all, which has no edge to shift (sc-mini MET-017, re-judged mappable by RFC-0018)", Status: StatusActive},
	{Code: "PAT-RPT-019", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "kind rolling is combined with range.offset; a rolling window is anchored to today (sc-mini MET-018, re-judged mappable by RFC-0018)", Status: StatusActive},
	{Code: "PAT-RPT-020", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "range.name does not match the identifier form (sc-mini MET-003)", Status: StatusActive},
	{Code: "PAT-RPT-021", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "range name is duplicated (sc-mini MET-004)", Status: StatusActive},
	{Code: "PAT-RPT-022", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "metrics are declared but ranges are empty (sc-mini MET-001)", Status: StatusActive},
	{Code: "PAT-RPT-023", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "ranges are declared but metrics are empty (sc-mini MET-002)", Status: StatusActive},
	{Code: "PAT-RPT-024", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "range.period is outside the closed set day|week|month|year|all (sc-mini MET-005)", Status: StatusActive},
	{Code: "PAT-RPT-025", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "range.kind is not one of calendar|rolling (sc-mini MET-006)", Status: StatusActive},
	{Code: "PAT-RPT-026", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "rolling range declares a missing or non-positive window_days (sc-mini MET-007)", Status: StatusActive},
	{Code: "PAT-RPT-027", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "ranges sharing a name across hosts disagree on kind, period, window_days, or offset (new check, RFC-0018 §5.2)", Status: StatusActive},
	{Code: "PAT-RPT-028", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "L1 authorization pruning: a reporting aggregate or grouping field is not readable at DP layer 1, so the metric cannot be projected (new check, RFC-0018 §10)", Status: StatusActive},
	{Code: "PAT-RPT-WARN-001", Severity: SeverityWarning, Namespace: NamespacePattern, Meaning: "reporting is declared on a host without crud, so results degrade", Status: StatusActive},

	// search Pattern.
	{Code: "PAT-SRCH-001", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "no searchable fields are available on the host", Status: StatusActive},
	// PAT-SRCH-002 is unreachable today: search.Requires() returns ["crud"], and
	// ExpandEntity checks Requires() before calling any Expand (registry.go,
	// requires pre-check), so a host without crud fails with PAT-004 first. The
	// hasCrudPattern branch in search.go is therefore dead. This code is reserved
	// rather than deleted; it activates if the crud precondition is ever relaxed.
	{Code: "PAT-SRCH-002", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "search requires crud on the same host (unreachable: PAT-004 fires first because search.Requires()[\"crud\"])", Status: StatusReserved},
	{Code: "PAT-SRCH-003", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "filter operator set or pagination mode is invalid", Status: StatusActive},
	{Code: "PAT-SRCH-WARN-001", Severity: SeverityWarning, Namespace: NamespacePattern, Meaning: "saved views are enabled together with cursor pagination", Status: StatusActive},
	{Code: "PAT-SRCH-WARN-002", Severity: SeverityWarning, Namespace: NamespacePattern, Meaning: "search declares no fields and the host has no list_columns, so the filterable surface relies on implicit columns", Status: StatusActive},

	// validation Pattern.
	//
	// PAT-VAL-002..004 are conditions patterns/registry/validation.yaml
	// declares, but none has an author path in the implemented param surface
	// (cap-audit batch 3b, CONF-INFRA-2), so they stay reserved:
	//   - 002 needs a graph of cross_field_dependency rules; the implementation
	//     decodes one object with fields + condition_expr, not a rule graph;
	//   - 003 needs the target's regex engine (the registry says PCRE or RE2);
	//     Expand has no target context, so a Go-side check would misjudge a
	//     PCRE-only pattern;
	//   - 004's duplicate rule name is PAT-VAL-006 per code-mapping.md §4.4;
	//     this number's condition has no declaration site on the param face.
	{Code: "PAT-VAL-001", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "validation constraint is malformed", Status: StatusActive},
	{Code: "PAT-VAL-002", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "cross-field dependency rules form a cycle, so no deterministic firing order exists", Status: StatusReserved},
	{Code: "PAT-VAL-003", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "a format_pattern regex does not compile in the target's regex engine", Status: StatusReserved},
	{Code: "PAT-VAL-004", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "two validation rules in the same host entity share one name", Status: StatusReserved},
	// RFC-0020 §6/§7: the kernel Constraint grows kind=precondition and the
	// on: [action] qualifier (legal on precondition and validation). These
	// three codes police that surface; they land with S5b-B (code-mapping.md
	// §4.4 keeps the CST-011/012 mapping).
	{Code: "PAT-VAL-015", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "constraint on references an action the host's derived action vocabulary does not contain (sc-mini CST-011, extended by RFC-0020 §7 to both precondition and validation kinds)", Status: StatusActive},
	{Code: "PAT-VAL-016", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "precondition require is invalid: require and expression are both or neither present, the predicate shape is bad (field does not resolve, op outside the closed set, or values missing), or a target is set on a precondition (sc-mini CST-012)", Status: StatusActive},
	{Code: "PAT-VAL-021", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "constraint on is declared on a kind that does not support action qualification (only precondition and validation do) (new issue number, RFC-0020 §7)", Status: StatusActive},
	// PAT-VAL-020 (S6a batch 1) polices a predicate on the PRESENTATION side:
	// the closed operator set a PS relation's `when` may use, and the presence
	// of the right-hand operand. code-mapping.md §4.17 allocates it to sc-mini's
	// IR-002 ("a predicate op has no server or client compilation") — the same
	// condition stated for the other consumer of the shared ten-operator set.
	// It is separate from PAT-VAL-016 because that one is about a constraint's
	// own `require` form: the same shape at a different declaration site is a
	// different fix for the author.
	{Code: "PAT-VAL-020", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "a predicate on a presentation relation is outside the closed operator set, is missing its right-hand operand, or is absent where the relation's class requires one", Status: StatusActive},
	// PAT-VAL-WARN-001/002 are compile-time checkable from the params and the
	// host, but pattern Expand has no warning channel: it returns error only,
	// and a warning must not fail the build. Reserved until that channel
	// exists (same blocker as the other warning codes in this batch).
	{Code: "PAT-VAL-WARN-001", Severity: SeverityWarning, Namespace: NamespacePattern, Meaning: "range_check bounds are valid but narrower than the field type's intrinsic range", Status: StatusActive},
	{Code: "PAT-VAL-WARN-002", Severity: SeverityWarning, Namespace: NamespacePattern, Meaning: "a unique constraint is declared on a field only admin users may write", Status: StatusActive},

	// webhook Pattern.
	//
	// PAT-WB-004/005 are registry-declared warnings with no raiser
	// (cap-audit batch 3b, CONF-INFRA-2): 004 is compile-time checkable but
	// pattern Expand has no warning channel, and 005's endpoint URL is runtime
	// configuration, not a declared param.
	{Code: "PAT-WB-000", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "webhook configuration is incomplete", Status: StatusActive},
	{Code: "PAT-WB-001", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "hmac_algorithm must be HMAC-SHA256", Status: StatusActive},
	{Code: "PAT-WB-002", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "endpoint_url exceeds the maximum length", Status: StatusActive},
	{Code: "PAT-WB-003", Severity: SeverityError, Namespace: NamespacePattern, Meaning: "webhook retry or delivery configuration is invalid", Status: StatusActive},
	{Code: "PAT-WB-004", Severity: SeverityWarning, Namespace: NamespacePattern, Meaning: "base_interval_seconds is 1..4, below the safe floor of 5", Status: StatusActive},
	{Code: "PAT-WB-005", Severity: SeverityWarning, Namespace: NamespacePattern, Meaning: "the delivery endpoint uses http:// in production mode", Status: StatusReserved},

	// ---- Field visibility (V1 decision: write_only / sensitive) ----------
	// Source: reports/S3-0-decisions.md §3.3, which adopts sc-mini's two-tier
	// visibility model. Numbers continue the KERN-* field-attribute segment.
	{Code: "KERN-013", Severity: SeverityError, Namespace: NamespaceKernel, Meaning: "field declares both write_only and sensitive, which are mutually exclusive", Status: StatusActive},
	{Code: "KERN-014", Severity: SeverityError, Namespace: NamespaceKernel, Meaning: "sensitive field is required, but the write path can never supply it", Status: StatusActive},

	// ---- Declared-but-unexecuted strong semantics (S3a-5 closing batch) --
	// Source: reports/S3a-5.md §4 item 3: a declaration whose parameters
	// spell a runtime behavior the compiler validates and carries but the v2
	// pipeline does not execute must surface as a numbered "not supported"
	// diagnostic — never as silent omission, and never as a pending-list
	// entry alone that a completion claim could gloss over. Warning: the
	// declaration is legal, the capability is simply not delivered yet.
	{Code: "KERN-017", Severity: SeverityWarning, Namespace: NamespaceKernel, Meaning: "a declared capability parameter names a runtime behavior the v2 pipeline does not execute (approval freeze rules, field-security storage encryption, attachment file limits)", Status: StatusActive},

	// ---- Processing ------------------------------------------------------
	// Source: spec/06 §5.3 plus internal/bir/load.go, internal/compile.
	{Code: "PROC-001", Severity: SeverityError, Namespace: NamespaceProcessing, Meaning: "input IR version is not supported", Status: StatusActive},
	{Code: "PROC-002", Severity: SeverityError, Namespace: NamespaceProcessing, Meaning: "pass pipeline configuration is invalid", Status: StatusActive},
	{Code: "PROC-003", Severity: SeverityWarning, Namespace: NamespaceProcessing, Meaning: "Normalize filled in a default value (informative)", Status: StatusReserved},
	{Code: "PROC-004", Severity: SeverityError, Namespace: NamespaceProcessing, Meaning: "input serialization is invalid, has unknown fields, or has multiple YAML documents", Status: StatusActive},
	// PROC-005: a required input file is missing or unreadable (S2a mapping of
	// sc-mini's SCM-003). Kept distinct from PROC-004 because an unreadable
	// file says nothing about the author's YAML — folding the two together
	// would blame the spec for an environment fault.
	{Code: "PROC-005", Severity: SeverityError, Namespace: NamespaceProcessing, Meaning: "a required input file is missing or cannot be read", Status: StatusActive},

	// ---- Presentation and projection -------------------------------------
	// Source: internal/presentation/spec.go, internal/projection/projection.go,
	// internal/conformance/runner.go.
	{Code: "PRES-001", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "presentation spec is malformed (unknown field, duplicate view/group, bad emphasis)", Status: StatusActive},
	{Code: "PRES-002", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "presentation references a wrong entity or a non-existent BIR field", Status: StatusActive},
	{Code: "PRES-003", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "presentation is bound to the wrong app or a slot ceiling is exceeded", Status: StatusActive},
	// The four cross-slot-relation codes (S6a batch 1,
	// theory/INTERACTION.md §2.3.2). All four were allocated by S2a in
	// code-mapping.md §4.12 with disposition 映射 and landing "S6a 批次 1";
	// registering them lands that allocation rather than opening a new number.
	// They are separate codes, not one folded into PRES-001, because each names
	// a DISTINCT refusal an author can fix a different way: PRES-013 is a
	// misspelled or cross-entity constraint name, PRES-024 a constraint kind
	// with no per-control projection (an invariant, or a CEL rule with no
	// closed-set form), PRES-048 a field-vs-field ordering that no control
	// state can present. One code for all three would leave the author unable
	// to tell "I typed the name wrong" from "this rule cannot be shown here".
	{Code: "PRES-013", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "an interaction binding names a constraint the host entity does not declare", Status: StatusActive},
	// code-mapping.md §4.12 / theory/INTERACTION.md §2.3.2: rule-bound relations
	// project onto form controls only.
	{Code: "PRES-015", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "interaction binding is not hosted by a form view", Status: StatusActive},
	{Code: "PRES-024", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "an interaction shell cannot project the bound constraint (an invariant has no per-row projection; a CEL rule has no closed-set predicate form)", Status: StatusActive},
	{Code: "PRES-048", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "an interaction shell binds a field-vs-field ordering rule, which no control state can present", Status: StatusActive},
	// The business-layer refusal and the advisory channel's four diagnostics
	// (S6a batch 1 supplement, D-44).
	//
	// PRES-023 is NOT a new number: code-mapping.md §4.12 already carries it for
	// "a business-layer pattern cannot be applied to a presentation view"
	// (sc-mini PRES-023 → parent PRES-023, disposition 映射), with no registry
	// row until now. Registering it lands that allocation, and it is the code a
	// PS declaring a business-layer Kind (derived / cascading-select /
	// default-value) is refused with.
	//
	// PRES-070..073 are the only four NEW numbers D-44 allowed. PRES-014/021/067
	// stay empty on purpose, and nothing in this batch renumbers anything.
	//
	// They are separate codes because each names a refusal an author fixes a
	// different way: PRES-071 an effect that loosens instead of tightening,
	// PRES-072 a BIR-required field the advisory would make unfillable,
	// PRES-073 a `when` that is not a closed-set predicate over the view's own
	// fields. PRES-070 is deliberately info grade and is the odd one out: the
	// advisory it describes is ACCEPTED — the notice exists so the channel does
	// not take effect silently (§2.3.3 restriction 4).
	{Code: "PRES-023", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "a business-layer pattern cannot be applied to a presentation view (a view declares a business-layer Kind: derived, cascading-select, or default-value)", Status: StatusActive},
	{Code: "PRES-070", Severity: SeverityInfo, Namespace: NamespacePresentation, Meaning: "an advisory relation takes effect on the client only; the server enforces no corresponding rule", Status: StatusActive},
	{Code: "PRES-071", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "an advisory effect is outside the tighten-only set (require|readonly|disable|confirm), so it would loosen or release a BIR constraint", Status: StatusActive},
	{Code: "PRES-072", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "an advisory effect would make a BIR-required field unfillable (it renders the field read-only or disabled)", Status: StatusActive},
	{Code: "PRES-073", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "an advisory `when` is absent, is not a closed-set predicate, or reads a field the view does not declare", Status: StatusActive},
	// The seven layout codes (S6a batch 2, INTERACTION.md §9.5). All seven were
	// allocated by S2a in code-mapping.md §4.12 with disposition 映射 and landing
	// "S6a 落地"; registering them lands that allocation rather than opening a new
	// number.
	//
	// They are separate codes because each is a DIFFERENT mistake with a
	// different fix, and folding them would leave the author unable to tell
	// which one they made: PRES-051 is a name outside the closed set, PRES-052 a
	// slot the chosen mode does not have, PRES-053 a missing or duplicated $main
	// marker, PRES-054 a tree deeper than the ceiling or a mode that may not
	// nest, PRES-055 both authoring forms at once, PRES-018 an unknown legacy
	// position, PRES-019 a layout on something other than a list view.
	{Code: "PRES-009", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "a layout block names a region kind that is not registered", Status: StatusActive},
	{Code: "PRES-018", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "a legacy layout block position is not one of top|bottom|sidebar", Status: StatusActive},
	{Code: "PRES-019", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "a layout is declared on a view that is not a list view", Status: StatusActive},
	{Code: "PRES-051", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "a layout mode or arrange is outside the closed set", Status: StatusActive},
	{Code: "PRES-052", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "a layout slot name or side placement is invalid for the chosen mode", Status: StatusActive},
	{Code: "PRES-053", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "a layout does not declare exactly one $main marker", Status: StatusActive},
	{Code: "PRES-054", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "a layout tree exceeds the maximum nesting depth or nests a mode that may not nest", Status: StatusActive},
	{Code: "PRES-055", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "a layout mixes the mode+slots and legacy blocks authoring forms", Status: StatusActive},
	// The three blocks-region codes (S6a batch 3, INTERACTION.md §9.5). All
	// three allocated by S2a in code-mapping.md §4.12 with disposition 映射;
	// registering them lands that allocation rather than opening a new number.
	//
	// They are the checks that make "the region's data comes from the layers
	// below" enforceable rather than aspirational. PRES-032 is the filter-bar
	// half — the bar's field closed set is L3's, so a bar naming a field the
	// entity's list action does not declare as a filter would send a parameter
	// no endpoint accepts. PRES-058 is the related-list half — the relation
	// must be an inverse declared on this entity, because a related-list that
	// reads a relation the host does not own has no row set to address. PRES-030
	// is the shape half: a block whose parameters do not match its registered
	// kind spec, which is what a filter-bar with a non-string field or a
	// related-list with no relation at all is.
	{Code: "PRES-030", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "a block does not match its registered kind spec (unknown key, missing required parameter, or wrongly typed value)", Status: StatusActive},
	{Code: "PRES-032", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "a filter-bar names a field the entity's list action does not declare as a filter", Status: StatusActive},
	{Code: "PRES-058", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "a related-list names a relation that is not an inverse declared on the host entity", Status: StatusActive},
	{Code: "PRES-PROJ-001", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "a restricted field is requested by the presentation", Status: StatusActive},
	{Code: "PRES-PROJ-002", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "a field consumed by the presentation does not exist on the target", Status: StatusActive},
	{Code: "PRES-PROJ-003", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "include relation cycle detected in the include graph", Status: StatusActive},
	{Code: "PRES-PROJ-004", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "include depth exceeds the permitted maximum", Status: StatusActive},

	// ---- Analysis track (S7a) ------------------------------------------
	// Source: internal/analytics/, docs/planning/integrate-sc-mini/
	// code-mapping.md §4.12. These numbers were pre-registered by S2a with the
	// disposition "映射" — the segment is kept and only the landing is done
	// here, so the mapping table and this registry must each name every one of
	// them exactly once (TestAnalysisCodesMatchMappingTable). PRES-067 is absent
	// from that allocation, so no number is claimed for it here.
	//
	// One block, one allocation. An earlier draft split these across two blocks
	// in this file; that is drift bait — a reader landing on either half cannot
	// tell the family is one family, and a code added to the "wrong" half looks
	// deliberate. Every number in §4.12's S7a set is here.
	//
	// Status follows the registry's own definition (codes.go header):
	// StatusActive = the code is raised somewhere; StatusReserved = the number
	// is allocated and its meaning is fixed, but nothing raises it yet. So a
	// code is Active exactly when a raising call site exists, and the pair
	// TestReservedAnalysisCodesHaveNoRaisingSite /
	// TestActiveAnalysisCodesHaveARaisingSite enforces both directions by
	// scanning the tree. Those tests are what keep this block honest: flipping a
	// Reserved code to Active with no raiser, or leaving a raised code
	// Reserved, is the Status-vs-consumer drift the S4-B report recorded for
	// PAT-RPT-028.
	{Code: "PRES-033", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "analysis query id, measure name, or dimension name is illegal or duplicated", Status: StatusActive},
	{Code: "PRES-034", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "analysis query.entity is not a declared entity", Status: StatusActive},
	{Code: "PRES-035", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "analysis dimension or measure field does not resolve on the query entity", Status: StatusActive},
	{Code: "PRES-036", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "analysis agg is outside the closed set or illegal for the field type", Status: StatusActive},
	{Code: "PRES-037", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "analysis measure filter op/predicate is invalid", Status: StatusActive},
	{Code: "PRES-038", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "analysis window combination is illegal (period all with offset, or rolling with offset)", Status: StatusActive},
	{Code: "PRES-039", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "analysis date_field does not resolve to a date/datetime field", Status: StatusActive},
	{Code: "PRES-040", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "analysis order key is not in the result columns, or limit < 1", Status: StatusReserved},
	{Code: "PRES-041", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "analysis spec declares no queries", Status: StatusActive},
	{Code: "PRES-042", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "analysis via is not a resolvable reference field on the query entity", Status: StatusActive},
	{Code: "PRES-043", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "analysis via target field does not resolve or is not groupable", Status: StatusActive},
	{Code: "PRES-044", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "analysis bucket is invalid or used on a non-temporal field", Status: StatusActive},
	{Code: "PRES-045", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "analysis bucket requires a bounded window", Status: StatusActive},
	{Code: "PRES-046", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "analysis compare or dimension combination is illegal", Status: StatusActive},
	{Code: "PRES-047", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "analysis via chain declares more hops than the depth cap allows", Status: StatusActive},
	{Code: "PRES-061", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "analysis requires correlate fields do not match", Status: StatusActive},
	{Code: "PRES-062", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "analysis requires date_field is not temporal", Status: StatusActive},
	{Code: "PRES-063", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "analysis requires window is illegal or needs a bounded query window", Status: StatusActive},
	{Code: "PRES-064", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "analysis measure per is illegal for this query shape", Status: StatusActive},
	{Code: "PRES-065", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "analysis requires link is illegal or conflicts with window inherit", Status: StatusActive},
	{Code: "PRES-066", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "analysis measure duration is illegal", Status: StatusActive},
	{Code: "PRES-068", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "analysis measure duration conflicts with per or filter", Status: StatusActive},
	{Code: "PRES-069", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "analytics publish query is missing, duplicate, generated, or not in contract", Status: StatusActive},
	// WIRE-014: an analysis query consumes a write_only / sensitive field, or a
	// field the current subject may not read. Registered under WIRE per the
	// S2a mapping of sc-mini's PRES-WIRE-001 row (that row's parent code is
	// this one), which puts the "consumes a hidden field" family in the wire
	// segment.
	//
	// Reserved, and that is a deliberate statement rather than an omission: the
	// S7a-1 authorization gate reports a refusal as structured data
	// (analytics.Rejection, surfaced by CompileResult.Failed) and not as a
	// diagnostic, so nothing raises this code yet. S7a-2 wires the refusal to
	// the catalog/run surfaces and flips it to Active. Keeping the reservation
	// already in the table is what lets that flip be one line instead of a
	// new number negotiation.
	{Code: "WIRE-014", Severity: SeverityError, Namespace: NamespaceWire, Meaning: "an analysis query consumes a write_only, sensitive, or subject-unreadable field (upstream sc-mini hidden-field consumption refusal)", Status: StatusReserved},

	// PRES-PROJ-005 and PRES-PROJ-006 are both already spoken for:
	// reporting claims 005 for "aggregate on an undeclared metric" and the
	// data-projection RFC claims 006 for a trend/time-series metric in a view
	// (ADR-0001 §11 D-code-1, docs/RFC-0XXX §"classification"). Both meanings
	// route the request to the reporting Pattern, so both are registered here
	// with their reserved meaning. The data-projection D2 warning may use
	// neither, and takes PRES-PROJ-007 instead.
	{Code: "PRES-PROJ-005", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "aggregation over an undeclared metric; route the request to the reporting Pattern", Status: StatusReserved},
	{Code: "PRES-PROJ-006", Severity: SeverityError, Namespace: NamespacePresentation, Meaning: "trend or time-series metric declared in a view; route the request to the reporting Pattern", Status: StatusReserved},
	{Code: "PRES-PROJ-007", Severity: SeverityWarning, Namespace: NamespacePresentation, Meaning: "a restricted field is readable by some but not all of the roles that request it", Status: StatusReserved},

	// PRES-PROJ-008 is the D2 role-intersection warning as implemented in S1-P2:
	// a readable_by field has at least one role in the document's rbac role
	// table, so it stays in the resource shape and the runtime SRA filters it
	// per subject. It is a warning because the compile is correct on its own —
	// what the warning protects is the runtime half of the contract.
	//
	// NOTE: its meaning overlaps the reserved PRES-PROJ-007 ("readable by some
	// but not all of the roles that request it"), which S2a reserved for its
	// own D2 warning. 008 is what S1-P2 was allocated, so 007 is left untouched
	// and the overlap is reported rather than resolved here — narrowing either
	// code's meaning is a code-table change, which is a human decision.
	{Code: "PRES-PROJ-008", Severity: SeverityWarning, Namespace: NamespacePresentation, Meaning: "a readable_by field is kept in the resource shape and filtered per subject at runtime", Status: StatusActive},

	// ---- Action Contract merge conflicts (S5b-B batch 2, RFC-0020 §10) ---
	// ACT-* is exclusively the merge-conflict family (D-code-3; the owner
	// ruling Q4 confirmed the redefinition of the historical spec-05 ACT
	// numbers, which belonged to the postponed ActionRule event half).
	// Structure codes live in the CAP family above; these two are the only
	// ACT codes and both fire in the contract derivation pass, where the
	// derived vocabulary exists.
	{Code: "ACT-001", Severity: SeverityError, Namespace: NamespaceAction, Meaning: "action id conflict: two sources declare the same (subject, name) contract (a command declaration colliding with a pattern-derived contract, or two explicit commands)", Status: StatusActive},
	{Code: "ACT-002", Severity: SeverityError, Namespace: NamespaceAction, Meaning: "non-monotonic merge claim: an explicit action tries to override derived transition topology or guards, restates a state condition, or rebinds a derived default binding", Status: StatusActive},

	// ---- Capability registry: Action declarations (S5b-B, RFC-0020) ------
	// Source: RFC-0020 §10 (owner rulings Q4/Q6, 2026-10-09); code-mapping.md
	// §4.7. This is the landing segment of sc-mini's ACT-001..010 (structure
	// codes → CAP-001..010; ACT-* stays reserved for Action Contract merge
	// conflicts). CAP-001..007 are active in S5b-B's declaration batch;
	// CAP-008/009/010 are reserved — constructed away by the new declaration
	// surface (the notes below are the construction-elimination record the
	// owner ruling requires, per the PAT-RPT-006 precedent). The per-code
	// sc-mini source spellings (ACT-001 → CAP-001, …, ACT-007 → CAP-007) are
	// recorded here in comments only: the lockstep test scans string literals,
	// and the ACT namespace is reserved for the merge-conflict family, so the
	// historical spellings must not appear in Meaning text.
	{Code: "CAP-001", Severity: SeverityError, Namespace: NamespaceCapability, Meaning: "declared action name does not match ^[a-z][a-z0-9_]*$", Status: StatusActive},
	{Code: "CAP-002", Severity: SeverityError, Namespace: NamespaceCapability, Meaning: "two declared actions share one (entity, name)", Status: StatusActive},
	{Code: "CAP-003", Severity: SeverityError, Namespace: NamespaceCapability, Meaning: "declared action kind is outside {command}: structural verbs are pattern-derived and cannot be declared (narrowed by RFC-0020 §4.2)", Status: StatusActive},
	{Code: "CAP-004", Severity: SeverityError, Namespace: NamespaceCapability, Meaning: "declared action names an entity that is not declared", Status: StatusActive},
	{Code: "CAP-005", Severity: SeverityError, Namespace: NamespaceCapability, Meaning: "a command action's effects are empty, or an effect entry carries no recognizable variant (neither `service` nor `accumulate`) — the effect-face revision of the old \"declares no service reference\" (re-judged by RFC-0020 Q6 and RFC-0021 §7 row 5, so a legal accumulate declaration is not misjudged)", Status: StatusActive},
	{Code: "CAP-006", Severity: SeverityError, Namespace: NamespaceCapability, Meaning: "effects are claimed for an action that is neither a declared command nor a derived transition; a command-mount or a structural-verb mounting of an effect (extended by RFC-0021 §7/§13 Q1: an accumulate effect may ride only a transition this round, never a command)", Status: StatusActive},
	{Code: "CAP-007", Severity: SeverityError, Namespace: NamespaceCapability, Meaning: "a declared action has no backing: no pattern-derived contract on the host and no service effect", Status: StatusActive},
	// CAP-008 is unreachable under RFC-0020: filters/sorts are search-L3
	// vocabulary (S3c) and the actions block has no such fields, so the
	// condition cannot be written. Reserved so the mapped number is kept.
	{Code: "CAP-008", Severity: SeverityError, Namespace: NamespaceCapability, Meaning: "a list action's filter/sort field does not resolve (unreachable: filters/sorts are search-L3 vocabulary; the actions block has no such fields — constructed away)", Status: StatusReserved},
	// CAP-009 is unreachable under RFC-0020: list exposure is decided solely
	// by the crud actions param, so a second list action has no declaration
	// site. Reserved so the mapped number is kept.
	{Code: "CAP-009", Severity: SeverityError, Namespace: NamespaceCapability, Meaning: "an entity declares a second list action (unreachable: list exposure is decided solely by the crud actions param — constructed away)", Status: StatusReserved},
	// CAP-010 is unreachable under RFC-0019+RFC-0020: the service kind split
	// did not migrate, so no declaration can carry a kind mismatch;
	// usable_in violations raise the spec's usable_in code instead.
	// Reserved so the mapped number is kept.
	{Code: "CAP-010", Severity: SeverityError, Namespace: NamespaceCapability, Meaning: "action service kind mismatch (unreachable: RFC-0019 removed the service kind split; usable_in violations are judged by the spec's usable_in code — constructed away)", Status: StatusReserved},

	// ---- Capability registry: Declared Service and export (S5-B) --------
	// Source: RFC-0019 §7; code-mapping.md §4.8. The landing segment of
	// sc-mini's SVC-001..010 → CAP-011..020, plus the two new-issue numbers
	// the owner ruling confirmed (CAP-021 usable_in; CAP-022 export range
	// reference, kept out of the PAT-RPT family because the check spans
	// declarations). The ACT-001..010 → CAP-001..010 half landed above with
	// S5b-B (RFC-0020 §10). Each code's negative lives in
	// conformance/extensions/service.x6 (and actions.x6 for the action face).
	{Code: "CAP-011", Severity: SeverityError, Namespace: NamespaceCapability, Meaning: "capability name does not match ^[a-z][a-z0-9_]*$ (sc-mini SVC-001)", Status: StatusActive},
	{Code: "CAP-012", Severity: SeverityError, Namespace: NamespaceCapability, Meaning: "capability name is duplicated in the registry (sc-mini SVC-002)", Status: StatusActive},
	{Code: "CAP-013", Severity: SeverityError, Namespace: NamespaceCapability, Meaning: "capability kind is not supported; this round accepts only service (sc-mini SVC-003)", Status: StatusActive},
	{Code: "CAP-014", Severity: SeverityError, Namespace: NamespaceCapability, Meaning: "a capability param's reference.target names an undeclared entity (sc-mini SVC-004, re-judged by RFC-0019 to the reference-target form)", Status: StatusActive},
	{Code: "CAP-015", Severity: SeverityError, Namespace: NamespaceCapability, Meaning: "an export column does not resolve to a host field (sc-mini SVC-005)", Status: StatusActive},
	{Code: "CAP-016", Severity: SeverityError, Namespace: NamespaceCapability, Meaning: "an export filter does not resolve to a host field (sc-mini SVC-006)", Status: StatusActive},
	{Code: "CAP-017", Severity: SeverityError, Namespace: NamespaceCapability, Meaning: "a BIR capability entry declares an implementation binding, which belongs to the Target (sc-mini SVC-007)", Status: StatusActive},
	// CAP-018 (sc-mini SVC-008, an action references an undeclared service)
	// is S5b-B's consumption (RFC-0020 B-4): an Action effect's service
	// reference must resolve against the capability registry. The companion
	// "declared but usable_in lacks action_effect" half is the existing
	// CAP-002 / CAP-PROJ-001 chain from RFC-0019 §8 — not re-implemented
	// here; this code fires only for the truly undeclared reference.
	{Code: "CAP-018", Severity: SeverityError, Namespace: NamespaceCapability, Meaning: "an action effect references a service not declared in the capability registry (sc-mini SVC-008; raised by S5b-B Action effects)", Status: StatusActive},
	{Code: "CAP-019", Severity: SeverityError, Namespace: NamespaceCapability, Meaning: "an export-only declaration or param shape is invalid: format outside csv|xlsx or the formats_ceiling family, scope.range.field not temporal, a param type outside the BIR field-type closed set, a reference param without target, an action effect mode outside {sync}, an action binding source outside {path, body, subject, selection}, or an accumulate effect shape outside its closed set (op outside {add}, both effect variants present, a numeric operand whose field type is not numeric) (sc-mini SVC-009; shape domain extended to action effects and binding sources by RFC-0020 §4.1/§4.2 and to accumulate by RFC-0021 §7)", Status: StatusActive},
	{Code: "CAP-020", Severity: SeverityError, Namespace: NamespaceCapability, Meaning: "duplicate param name within a service's inputs or outputs (sc-mini SVC-010)", Status: StatusActive},
	{Code: "CAP-021", Severity: SeverityError, Namespace: NamespaceCapability, Meaning: "usable_in declares a value outside the closed set (action_effect); the value is a compile error, never a warning (new issue number, RFC-0019 §7)", Status: StatusActive},
	{Code: "CAP-022", Severity: SeverityError, Namespace: NamespaceCapability, Meaning: "export scope.range.from references an undeclared reporting range name (new issue number, RFC-0019 §7; kept independent of the reporting code family per the owner ruling)", Status: StatusActive},
	{Code: "CAP-023", Severity: SeverityError, Namespace: NamespaceCapability, Meaning: "an action binding sourced from `selection` names an input of one of the action's effect services: a selection carries a row set while a declared service input carries a single value, so the call cannot be made (new issue number; a selection binding that feeds no service input stays legal and is judged by the binding_complete ring alone)", Status: StatusActive},
	// CAP-024 is RFC-0021 §7's new number: the accumulate effect's own
	// declaration reference resolution (target entity/field, via reference,
	// value field). Number slot checked free against code-mapping.md §4.7 —
	// CAP-008/009/010 are reserved and cannot be reused (MEMORY.md 「号位：
	// 先查映射表」). Kept apart from CAP-019 (shape) so a negative can name
	// which end failed, and apart from CAP-018 (the service-reference chain).
	{Code: "CAP-024", Severity: SeverityError, Namespace: NamespaceCapability, Meaning: "an accumulate effect's declaration reference does not resolve: the target entity or field is undeclared, `via` is not a reference on the host targeting the target entity, or the value field is undeclared on the host (new issue number, RFC-0021 §7)", Status: StatusActive},

	// ---- Wire: request projection (DP L3) -------------------------------
	// Source: internal/projection/requests.go. ADR-0001 §15.1 approved the
	// WIRE namespace; sc-mini's WIRE-001..013 are mapped in
	// docs/planning/integrate-sc-mini/code-mapping.md §4.11, but WIRE-007 is
	// the first live WIRE code in the parent compiler: DeriveRequests raises
	// it when the request projection cannot be derived from the capability
	// input contract. Number slot follows the sc-mini mapping.
	{Code: "WIRE-007", Severity: SeverityError, Namespace: NamespaceWire, Meaning: "request projection cannot be derived: entity has no capability input contract, or a declared search field, stable sort key, or pagination pair is invalid against it", Status: StatusActive},

	// ---- Wire: composition cross-check (DP L4, S3c) ----------------------
	// Source: internal/projection/wire. WIRE-001 is sc-mini's kept-independent
	// cross-check (code-mapping.md §4.11): the wire contract's sources are
	// composed from the frontend faces (API clients, pages, selectors) and
	// must agree with the backend route face — two declarations that can
	// diverge, verified at the composition, not assumed from a shared
	// derivation.
	{Code: "WIRE-001", Severity: SeverityError, Namespace: NamespaceWire, Meaning: "a wire contract source has no matching backend route: the composed frontend declaration and the backend endpoint face disagree", Status: StatusActive},

	// ---- i18n: static and dynamic tracks (S6b-B) ------------------------
	// Source: RFC-0007 §11.9 (accepted, D-35), code-mapping.md §3.2. The
	// numbers are pre-registered; this batch enables 002..006 and 008..012
	// and keeps 001 / 007 reserved. Nothing outside this range is added
	// (RFC-0007 §11.9 "不预留死号"). I18N-013 arrives later and from outside
	// that section: it is a parent-side number assigned by D-46, so the RFC's
	// §11.9 table still ends at I18N-012.
	//
	// I18N-001 was sc-mini's "locales declared twice (BIR + i18n/locales.yaml)".
	// §11.3 removed the second declaration site, so the condition is no
	// longer expressible. The number stays reserved and is not reused
	// (precedent: PAT-RPT-006).
	{Code: "I18N-001", Severity: SeverityError, Namespace: NamespaceI18N, Meaning: "locales are declared in both the BIR and i18n/locales.yaml (unreachable: RFC-0007 §11.3 removed the second declaration site — constructed away)", Status: StatusReserved},
	{Code: "I18N-002", Severity: SeverityWarning, Namespace: NamespaceI18N, Meaning: "a declared locale has no corpus file, or a corpus is missing a derived key", Status: StatusActive},
	{Code: "I18N-003", Severity: SeverityError, Namespace: NamespaceI18N, Meaning: "a corpus file's inline locale: contradicts its file name (the file name is authoritative, RFC-0007 §11.4)", Status: StatusActive},
	{Code: "I18N-004", Severity: SeverityError, Namespace: NamespaceI18N, Meaning: "a corpus file targets the source language (source text has exactly one authority: the BIR / PS label)", Status: StatusActive},
	{Code: "I18N-005", Severity: SeverityError, Namespace: NamespaceI18N, Meaning: "a corpus key is unknown while its parent coordinate exists in the IR", Status: StatusActive},
	{Code: "I18N-006", Severity: SeverityWarning, Namespace: NamespaceI18N, Meaning: "a corpus key's top-level coordinate does not exist in the IR", Status: StatusActive},
	// I18N-007 was sc-mini's "BIR source language disagrees with i18n/.source".
	// §11.2 moved the source lock to an explicit scaffold and forbids the
	// compile / validate path from writing or comparing it, so the condition
	// is unreachable. Reserved, not reused.
	{Code: "I18N-007", Severity: SeverityWarning, Namespace: NamespaceI18N, Meaning: "the BIR source language disagrees with the i18n/.source lock (unreachable: RFC-0007 §11.2 moved the lock to scc i18n scaffold — constructed away)", Status: StatusReserved},
	{Code: "I18N-008", Severity: SeverityError, Namespace: NamespaceI18N, Meaning: "a localized_string field's locales are not a subset of the application-level locales", Status: StatusActive},
	{Code: "I18N-009", Severity: SeverityError, Namespace: NamespaceI18N, Meaning: "a localized_string field's fallback is not one of that field's locales", Status: StatusActive},
	{Code: "I18N-010", Severity: SeverityError, Namespace: NamespaceI18N, Meaning: "a localized_string field is declared but the target declares no usable storage.i18n strategy (the coverage contract: a missing entry fails the build, never an empty string)", Status: StatusActive},
	{Code: "I18N-011", Severity: SeverityError, Namespace: NamespaceI18N, Meaning: "a localized_string field participates in locale-sensitive query, filter, sort or search, but the selected target strategy cannot support it (no silent fallback to source-language ordering)", Status: StatusActive},
	{Code: "I18N-012", Severity: SeverityError, Namespace: NamespaceI18N, Meaning: "the application-level locales declaration is invalid (empty table, duplicate entry, or malformed tag)", Status: StatusActive},
	// I18N-013 is a parent-side number with no sc-mini source (D-46, same
	// class as PRES-070..073): RFC-0007 §11.9 stops at I18N-012 and the RFC
	// is not amended for it. The condition is "locales declared, but the
	// target being rendered declares no paths.i18n_catalog", judged per
	// requested target — never a reuse of I18N-010, whose premise is a
	// declared localized_string field.
	{Code: "I18N-013", Severity: SeverityError, Namespace: NamespaceI18N, Meaning: "the application declares locales but the selected target declares no paths.i18n_catalog, so the catalogs cannot be written (per requested target: the build refuses rather than silently publish no translations)", Status: StatusActive},
}
