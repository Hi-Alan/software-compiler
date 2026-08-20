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
		e.AllowInactive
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
type FieldGrant struct {
	Field      string   `yaml:"field"`
	ReadableBy []string `yaml:"readable_by,omitempty"`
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
