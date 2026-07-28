package bir

import (
	"github.com/Alan/SoftwareCompiler/internal/pattern"
)

// Document is the root Business IR document.
type Document struct {
	Version  string   `yaml:"version"`
	App      App      `yaml:"app"`
	Entities []Entity `yaml:"entities"`
}

// App holds application metadata.
type App struct {
	Name  string `yaml:"name"`
	Title string `yaml:"title"`
}

// Entity is a business entity definition.
// ListCols / FormFields are presentation hints (convention), not a UI target.
type Entity struct {
	Name       string     `yaml:"name"`
	Label      string     `yaml:"label"`
	Fields     []Field       `yaml:"fields"`
	Relations  []Relation     `yaml:"relations,omitempty"`
	Patterns   []pattern.PatternRef `yaml:"patterns"`
	ListCols   []string       `yaml:"list_columns,omitempty"`
	FormFields []string       `yaml:"form_fields,omitempty"`
}

// Field is an entity field.
// Types: string | enum | reference (technology-agnostic).
type Field struct {
	Name     string `yaml:"name"`
	Type     string `yaml:"type"`
	Required bool   `yaml:"required,omitempty"`
	Label    string `yaml:"label,omitempty"`
	Values   []string `yaml:"values,omitempty"`
	Target   string `yaml:"target,omitempty"`   // for reference
	Strength string `yaml:"strength,omitempty"` // lookup | master_detail (RFC-0005); default lookup
	OnDelete string `yaml:"on_delete,omitempty"` // restrict | set_null | cascade
}

// Relation is an explicit relation on an entity.
// Types: collection | reference (technology-agnostic).
type Relation struct {
	Name     string `yaml:"name"`
	Type     string `yaml:"type"`
	Target   string `yaml:"target"`
	Strength string `yaml:"strength,omitempty"` // lookup | master_detail (RFC-0005); default lookup
	OnDelete string `yaml:"on_delete,omitempty"` // restrict | set_null | cascade
}
