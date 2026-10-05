package tir

import "github.com/Alan/SoftwareCompiler/internal/trace"

// BackendIR is the portable backend target IR (framework-agnostic).
type BackendIR struct {
	Version   string     `yaml:"version"`
	Target    string     `yaml:"target"` // selected renderer name
	App       AppMeta    `yaml:"app"`
	Schema    Schema     `yaml:"schema"`
	Resources []Resource `yaml:"resources"`
	Endpoints []Endpoint `yaml:"endpoints"`
}

// FrontendIR is the portable frontend target IR (framework-agnostic).
type FrontendIR struct {
	Version string  `yaml:"version"`
	Target  string  `yaml:"target"` // selected renderer name
	App     AppMeta `yaml:"app"`
	Menus   []Menu  `yaml:"menus"`
	Pages   []Page  `yaml:"pages"`
	Apis    []API   `yaml:"apis"`
}

// AppMeta is shared app metadata on target IR.
type AppMeta struct {
	Name  string `yaml:"name"`
	Title string `yaml:"title"`
}

// Schema holds portable database schema semantics.
type Schema struct {
	Tables []Table `yaml:"tables"`
}

// Table describes a DB table with semantic column types.
type Table struct {
	Name    string           `yaml:"name"`
	Columns []Column         `yaml:"columns"`
	Indexes []Index          `yaml:"indexes,omitempty"`
	Source  *trace.SourceRef `yaml:"source,omitempty"` // provenance: originating Entity
}

// Column types: id | string | enum | reference | timestamp
// plus decimal (BIR 0.3 field type system, RFC-0015).
type Column struct {
	Name       string   `yaml:"name"`
	Type       string   `yaml:"type"`
	Nullable   bool     `yaml:"nullable"`
	EnumValues []string `yaml:"enum_values,omitempty"`
	// Scale is the fractional-digit count for decimal columns (default 2).
	Scale int `yaml:"scale,omitempty"`
	// Max bounds varchar-style string columns (satellite columns of the
	// BIR 0.3 field type system); zero means the target default width.
	Max       int              `yaml:"max,omitempty"`
	RefTable  string           `yaml:"ref_table,omitempty"`
	RefColumn string           `yaml:"ref_column,omitempty"`
	Field     string           `yaml:"field,omitempty"`     // logical field name (for reference columns)
	OnDelete  string           `yaml:"on_delete,omitempty"` // restrict | set_null | cascade (RFC-0005)
	Source    *trace.SourceRef `yaml:"source,omitempty"`    // provenance: originating Entity.Field
}

// Index describes a table index.
type Index struct {
	Columns []string `yaml:"columns"`
	Unique  bool     `yaml:"unique,omitempty"`
	Name    string   `yaml:"name,omitempty"`
}

// Resource is an API-facing entity resource (not a framework JsonResource).
//
// FieldAuthorizations carries the fields that stay in Fields but must be
// filtered per subject before a response is built, each with the roles
// permitted to read it. It is data, not behavior: a target decides how to
// enforce it, and nothing here names a framework, a serializer, or a runtime.
// A field absent from Fields cannot appear in it — a cropped field is in no
// response, so there is nothing to filter.
type Resource struct {
	Name                string                       `yaml:"name"`
	Table               string                       `yaml:"table"`
	Fields              []ResourceField              `yaml:"fields"`
	Relations           []ResourceRelation           `yaml:"relations,omitempty"`
	FieldAuthorizations []ResourceFieldAuthorization `yaml:"field_authorizations,omitempty"`
	Source              *trace.SourceRef             `yaml:"source,omitempty"` // provenance: originating Entity
}

// ResourceFieldAuthorization records one field's read grant: the roles that may
// see it. It is the role dimension of field-security, carried to the target so
// the generated serializer can drop the field for subjects without one of them.
//
// Source points at the declaration the grant was derived from — the
// Entity.Field whose readable_by produced it — not at the resource. The
// resource is the shape the grant filters; the field is what was declared, and
// only the latter answers "who wrote this rule".
type ResourceFieldAuthorization struct {
	Field      string           `yaml:"field"`
	ReadableBy []string         `yaml:"readable_by"`
	Source     *trace.SourceRef `yaml:"source,omitempty"`
}

// ResourceField maps logical API names to physical columns.
type ResourceField struct {
	Name       string `yaml:"name"`
	Column     string `yaml:"column"`
	Type       string `yaml:"type"` // string | enum | reference | id | timestamp
	Computed   bool   `yaml:"computed,omitempty"`
	Expression string `yaml:"expression,omitempty"`
	// ConstValue marks a system-managed satellite column (money currency /
	// quantity unit, RFC-0015): the target must default it on create and
	// keep it out of client write rules.
	ConstValue string           `yaml:"const_value,omitempty"`
	PHP        string           `yaml:"php,omitempty"`
	Source     *trace.SourceRef `yaml:"source,omitempty"` // provenance: originating Entity.Field
}

// ResourceRelation kinds: reference | collection
type ResourceRelation struct {
	Name     string           `yaml:"name"`
	Kind     string           `yaml:"kind"`
	Target   string           `yaml:"target"`
	FK       string           `yaml:"fk"`
	Strength string           `yaml:"strength,omitempty"`  // lookup | master_detail (RFC-0005)
	OnDelete string           `yaml:"on_delete,omitempty"` // restrict | set_null | cascade
	Source   *trace.SourceRef `yaml:"source,omitempty"`    // provenance: originating Entity.Field/Relation
}

// Endpoint describes a REST resource endpoint with structured validation.
type Endpoint struct {
	Resource     string             `yaml:"resource"`
	Style        string             `yaml:"style"` // rest_resource
	Path         string             `yaml:"path"`
	Parameter    string             `yaml:"parameter"`
	Actions      []string           `yaml:"actions"` // list, create, get, update, delete
	Search       string             `yaml:"search,omitempty"`
	SearchFields []string           `yaml:"search_fields,omitempty"`
	Validation   EndpointValidation `yaml:"validation"`
	Computed     []ExpressionRule   `yaml:"computed,omitempty"`
	Constraints  []ExpressionRule   `yaml:"constraints,omitempty"`
	Lifecycle    *Lifecycle         `yaml:"lifecycle,omitempty"`
	Permissions  *PermissionPolicy  `yaml:"permissions,omitempty"`
	// MultiCompany projects data-partition scope (multi-company pattern).
	MultiCompany *MultiCompanyPolicy `yaml:"multi_company,omitempty"`
	// Sentinel row protection (lookup catalogs): rows whose SentinelColumn is
	// truthy cannot be deleted, and their ProtectedColumn (display name)
	// cannot be renamed via the maintenance endpoints.
	SentinelColumn  string `yaml:"sentinel_column,omitempty"`
	ProtectedColumn string `yaml:"protected_column,omitempty"`
	// DeleteSemantics carries the crud-behaviors soft/hard delete policy
	// ("" = unset (hard by default), "soft_delete"). DeletedAtColumn names the
	// migration column the renderer must emit when soft_delete.
	DeleteSemantics string           `yaml:"delete_semantics,omitempty"`
	DeletedAtColumn string           `yaml:"deleted_at_column,omitempty"`
	Derives         []DeriveAction   `yaml:"derives,omitempty"`
	TransitionHooks []TransitionHook `yaml:"transition_hooks,omitempty"`
	Source          *trace.SourceRef `yaml:"source,omitempty"` // provenance: originating Entity
}

type ScalarCopy struct {
	Field        string `yaml:"field"`
	SourceColumn string `yaml:"source_column"`
	TargetColumn string `yaml:"target_column"`
}

type LineFieldCopy struct {
	SourceColumn string `yaml:"source_column"`
	TargetColumn string `yaml:"target_column"`
}

// DeriveAction projects document-flow onto the source entity endpoint.
type DeriveAction struct {
	Action            string            `yaml:"action"`
	TargetEntity      string            `yaml:"target_entity"`
	TargetModel       string            `yaml:"target_model"`
	TargetParameter   string            `yaml:"target_parameter"`
	TraceField        string            `yaml:"trace_field"`
	TraceColumn       string            `yaml:"trace_column"`
	CopyRefs          []string          `yaml:"copy_refs"`
	AllowRederive     string            `yaml:"allow_rederive,omitempty"`
	SourceGateField   string            `yaml:"source_gate_field,omitempty"`
	SourceGateState   string            `yaml:"source_gate_state,omitempty"`
	SourceLineEntity  string            `yaml:"source_line_entity,omitempty"`
	TargetLineEntity  string            `yaml:"target_line_entity,omitempty"`
	LineParentFK      string            `yaml:"line_parent_fk,omitempty"`
	SourceLineFKColumn string           `yaml:"source_line_fk_column,omitempty"`
	LineFieldMap      map[string]string `yaml:"line_field_map,omitempty"`
	LineFieldColumns  []LineFieldCopy   `yaml:"line_field_columns,omitempty"`
	CopyScalarColumns []ScalarCopy      `yaml:"copy_scalar_columns,omitempty"`
	TargetInitialState string           `yaml:"target_initial_state,omitempty"`
	TargetOwnerField  string            `yaml:"target_owner_field,omitempty"`
	Source            *trace.SourceRef  `yaml:"source,omitempty"`
}

// TransitionHook is a narrow lifecycle side-effect (example: receipt complete
// increments sales_order.received_cents).
type TransitionHook struct {
	Action       string           `yaml:"action"`
	Kind         string           `yaml:"kind"`
	RefField     string           `yaml:"ref_field"`
	RefColumn    string           `yaml:"ref_column"`
	TargetEntity string           `yaml:"target_entity"`
	TargetField  string           `yaml:"target_field"`
	AmountField  string           `yaml:"amount_field"`
	AmountColumn string           `yaml:"amount_column"`
	Source       *trace.SourceRef `yaml:"source,omitempty"`
}

// ExpressionRule is a checked expression projected for the selected target. It
// stays target-agnostic: the CEL source is preserved for the target's runtime to
// evaluate, with Type and Params for input coercion.
type ExpressionRule struct {
	Kind       string            `yaml:"kind"`
	Field      string            `yaml:"field,omitempty"`
	Expression string            `yaml:"expression"`
	Type       string            `yaml:"type,omitempty"`
	Params     map[string]string `yaml:"params,omitempty"`
	Message    string            `yaml:"message,omitempty"`
	Source     *trace.SourceRef  `yaml:"source,omitempty"`
}

type Lifecycle struct {
	Field       string           `yaml:"field"`
	Initial     string           `yaml:"initial"`
	States      []string         `yaml:"states"`
	Transitions []Transition     `yaml:"transitions"`
	Source      *trace.SourceRef `yaml:"source,omitempty"`
}

type Transition struct {
	From   string `yaml:"from"`
	To     string `yaml:"to"`
	Action string `yaml:"action"`
}

type PermissionPolicy struct {
	OwnershipField   string           `yaml:"ownership_field,omitempty"`
	OwnershipActions []string         `yaml:"ownership_actions,omitempty"`
	Roles            []RoleGrant      `yaml:"roles,omitempty"`
	Source           *trace.SourceRef `yaml:"source,omitempty"`
}

// MultiCompanyPolicy carries partition metadata for list/create scope enforcement.
type MultiCompanyPolicy struct {
	Partitioned            bool     `yaml:"partitioned,omitempty"`
	SharedDefinition       bool     `yaml:"shared_definition,omitempty"`
	PartitionFields        []string `yaml:"partition_fields,omitempty"`
	PartitionColumns       []string `yaml:"partition_columns,omitempty"`
	PrimaryPartitionColumn string   `yaml:"primary_partition_column,omitempty"`
	InjectOnCreate         bool     `yaml:"inject_on_create,omitempty"`
}

type RoleGrant struct {
	Role    string        `yaml:"role"`
	Actions []ActionGrant `yaml:"actions"`
}

type ActionGrant struct {
	Action string `yaml:"action"`
	Scope  string `yaml:"scope"`
}

// EndpointValidation holds create/update field constraints.
type EndpointValidation struct {
	Create []FieldConstraints `yaml:"create"`
	Update []FieldConstraints `yaml:"update"`
}

// FieldConstraints is a field plus structured constraints.
type FieldConstraints struct {
	Field       string       `yaml:"field"`
	Constraints []Constraint `yaml:"constraints"`
	// ConstValue mirrors ResourceField.ConstValue: constant satellite
	// entries are projected but never become client validation rules.
	ConstValue string `yaml:"const_value,omitempty"`
	// Numeric marks a money/quantity field whose value is narrowed from the
	// request's decimal form to an integer count of the unit/currency's base
	// scale (BIR 0.4, RFC-0017). Nil for every other field, decimal included:
	// decimal's precision is fixed by its column definition and MUST NOT be
	// affected by numeric.rounding (spec/02-kernel.md §2.4.2).
	Numeric *NumericNarrowing `yaml:"numeric,omitempty"`
	Source  *trace.SourceRef  `yaml:"source,omitempty"` // provenance: originating Entity.Field
}

// NumericNarrowing describes the runtime narrowing cast for one integer-stored
// money/quantity field: the scale of the base unit the stored integer counts,
// plus the satellite code identifying which table row it came from.
type NumericNarrowing struct {
	// Scale is the effective scale — the currency table's minor-unit scale for
	// money, the unit member's scale for quantity — after any field-level
	// override (RFC-0017 §4.2).
	Scale int `yaml:"scale"`
	// Currency is the ISO 4217 code for money fields, empty for quantity.
	Currency string `yaml:"currency,omitempty"`
	// Unit is the unit code for quantity fields, empty for money.
	Unit string `yaml:"unit,omitempty"`
}

// Constraint kinds: required | string | enum | integer | exists |
// conditional_required
type Constraint struct {
	Kind   string   `yaml:"kind"`
	Max    int      `yaml:"max,omitempty"`
	Values []string `yaml:"values,omitempty"`
	Table  string   `yaml:"table,omitempty"`
	Column string   `yaml:"column,omitempty"`
	// conditional_required: the field is required when DependsOn (a sibling
	// reference to a lookup catalog) selects a sentinel row. When == "sentinel".
	DependsOn string `yaml:"depends_on,omitempty"`
	When      string `yaml:"when,omitempty"`
}

// Menu describes a sidebar menu entry. Icon is an abstract key (e.g. entity).
type Menu struct {
	Title  string           `yaml:"title"`
	Path   string           `yaml:"path"`
	Icon   string           `yaml:"icon"`
	Source *trace.SourceRef `yaml:"source,omitempty"` // provenance: originating Entity
}

// Page describes a frontend page.
type Page struct {
	Kind         string           `yaml:"kind"`
	Entity       string           `yaml:"entity"`
	Label        string           `yaml:"label"`
	Path         string           `yaml:"path"`
	API          string           `yaml:"api"`
	Columns      []PageCol        `yaml:"columns,omitempty"`
	Fields       []PageField      `yaml:"fields,omitempty"`
	Blocks       []PageBlock      `yaml:"blocks,omitempty"`
	Search       string           `yaml:"search,omitempty"`
	SearchFields []string         `yaml:"search_fields,omitempty"`
	Lifecycle    *Lifecycle       `yaml:"lifecycle,omitempty"`
	Derives      []DeriveAction   `yaml:"derives,omitempty"`
	Source       *trace.SourceRef `yaml:"source,omitempty"` // provenance: originating Entity
}

// PageCol is a list column.
type PageCol struct {
	Name   string           `yaml:"name"`
	Label  string           `yaml:"label"`
	Type   string           `yaml:"type"`
	Source *trace.SourceRef `yaml:"source,omitempty"` // provenance: originating Entity.Field
	// Presentation-spec projections (X6):
	Format   string   `yaml:"format,omitempty"`    // semantic template e.g. "{name} · {level}"
	Parts    []string `yaml:"parts,omitempty"`     // BIR field names for a composed column
	Emphasis string   `yaml:"emphasis,omitempty"`  // primary|secondary|muted|status
	CellExpr string   `yaml:"cell_expr,omitempty"` // generated JS expression for composed columns
}

// PageBlock is a portable page section (presentation.x6 v0: field-group only).
type PageBlock struct {
	ID     string   `yaml:"id"`
	Type   string   `yaml:"type"` // field-group
	Title  string   `yaml:"title,omitempty"`
	Fields []string `yaml:"fields"`
}

// PageField is a form field. Types: string | enum | reference
type PageField struct {
	Name          string   `yaml:"name"`
	Label         string   `yaml:"label"`
	Type          string   `yaml:"type"`
	Required      bool     `yaml:"required"`
	Readonly      bool     `yaml:"readonly,omitempty"`
	Values        []string `yaml:"values,omitempty"`
	TargetAPI     string   `yaml:"target_api,omitempty"`
	TargetLabel   string   `yaml:"target_label,omitempty"`
	TargetDisplay string   `yaml:"target_display,omitempty"`
	// Type-specific projections of the BIR 0.3 field type system
	// (RFC-0015). Currency/Unit are the fixed constants for money and
	// quantity; Scale is the materialized fractional-digit count for
	// decimal/money/quantity (default 2). Keys lists the flat form keys a
	// composite field occupies in the payload (main part + satellites).
	Currency string   `yaml:"currency,omitempty"`
	Unit     string   `yaml:"unit,omitempty"`
	Scale    *int     `yaml:"scale,omitempty"`
	Keys     []string `yaml:"keys,omitempty"`
	// Lookup-dependent reveal (only meaningful for reference fields whose
	// target is a lookup catalog). RevealField names a sibling string field
	// shown/required when the chosen catalog row is a sentinel. SortField and
	// SentinelField carry the catalog's ordering/sentinel column names so the
	// selector can sort options and detect the sentinel client-side.
	RevealField   string           `yaml:"reveal_field,omitempty"`
	RevealLabel   string           `yaml:"reveal_label,omitempty"`
	SortField     string           `yaml:"sort_field,omitempty"`
	SentinelField string           `yaml:"sentinel_field,omitempty"`
	Source        *trace.SourceRef `yaml:"source,omitempty"` // provenance: originating Entity.Field
}

// API describes a frontend API client.
type API struct {
	Name        string           `yaml:"name"`
	Entity      string           `yaml:"entity"`
	Base        string           `yaml:"base"`
	HasDerive   bool             `yaml:"has_derive,omitempty"`
	DeriveActions []string       `yaml:"derive_actions,omitempty"`
	Source      *trace.SourceRef `yaml:"source,omitempty"` // provenance: originating Entity
}
