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
	Entity     string        `yaml:"entity"`
	Patterns   []string      `yaml:"patterns"`
	EmitSchema bool          `yaml:"emit_schema"`
	Endpoints  []EndpointCap `yaml:"endpoints,omitempty"`
	APIs       []APICap      `yaml:"apis,omitempty"`
	Menus      []MenuCap     `yaml:"menus,omitempty"`
	Pages      []PageCap     `yaml:"pages,omitempty"`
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
