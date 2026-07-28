package capir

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
	Entity     string           `yaml:"entity"`
	Patterns   []string         `yaml:"patterns"`
	EmitSchema bool             `yaml:"emit_schema"`
	Endpoints  []EndpointCap    `yaml:"endpoints,omitempty"`
	APIs       []APICap         `yaml:"apis,omitempty"`
	Menus      []MenuCap        `yaml:"menus,omitempty"`
	Pages      []PageCap        `yaml:"pages,omitempty"`
	Relations  []EntityRelation `yaml:"relations,omitempty"`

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
		e.CatalogRole != "" ||
		e.DisplayField != "" ||
		e.SentinelField != "" ||
		e.SortField != "" ||
		e.AllowInactive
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
	Resource  string   `yaml:"resource"`
	Style     string   `yaml:"style"`
	Path      string   `yaml:"path"`
	Parameter string   `yaml:"parameter"`
	Actions   []string `yaml:"actions"`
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
