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
	Name        string               `yaml:"name"`
	Label       string               `yaml:"label"`
	Fields      []Field              `yaml:"fields"`
	Relations   []Relation           `yaml:"relations,omitempty"`
	Patterns    []pattern.PatternRef `yaml:"patterns"`
	Constraints []Constraint         `yaml:"constraints,omitempty"`
	ListCols    []string             `yaml:"list_columns,omitempty"`
	FormFields  []string             `yaml:"form_fields,omitempty"`
}

// Field is an entity field.
// Types: string | enum | reference | integer | boolean | principal
// (BIR 0.1/0.2) plus decimal | money | quantity | address (BIR 0.3, RFC-0015).
type Field struct {
	Name     string   `yaml:"name"`
	Type     string   `yaml:"type"`
	Required bool     `yaml:"required,omitempty"`
	Label    string   `yaml:"label,omitempty"`
	Values   []string `yaml:"values,omitempty"`
	Target   string   `yaml:"target,omitempty"`    // for reference
	Strength string   `yaml:"strength,omitempty"`  // lookup | master_detail (RFC-0005); default lookup
	OnDelete string   `yaml:"on_delete,omitempty"` // restrict | set_null | cascade
	Computed string   `yaml:"computed,omitempty"`  // Level 2 scalar CEL
	Editable *bool    `yaml:"editable,omitempty"`  // computed fields MUST explicitly be false
	// Type-specific parameters (BIR 0.3, RFC-0015):
	// Currency is money-only: ISO 4217 code (e.g. CNY).
	Currency string `yaml:"currency,omitempty"`
	// Unit is quantity-only: unit-of-measure code (e.g. kg, m2, ea).
	Unit string `yaml:"unit,omitempty"`
	// Scale is decimal/money/quantity-only: fractional digits, 0-8,
	// default 2 (materialized at Lower, never written back into BIR).
	Scale *int `yaml:"scale,omitempty"`
	// RevealField is reference-only. It names a sibling string field on the
	// same entity that is conditionally revealed/required when the chosen
	// catalog row is a sentinel (is_sentinel=true). Consumed by the lookup
	// pattern and projected into PageField.RevealField by Lower.
	RevealField string `yaml:"reveal_field,omitempty"`
	// Unique declares that this field's value must be unique across all
	// rows of the entity at the database level. At Level 2 only one unique
	// per entity is permitted (entity-level invariant). Projected by Lower
	// into Target IR validation rules.
	Unique bool `yaml:"unique,omitempty"`
}

// Constraint is a Level 2 scalar CEL validation or entity invariant.
type Constraint struct {
	Kind       string `yaml:"kind"` // validation | invariant
	Target     string `yaml:"target,omitempty"`
	Expression string `yaml:"expression"`
	Message    string `yaml:"message"`
}

// Relation is an explicit relation on an entity.
// Types: collection | reference (technology-agnostic).
type Relation struct {
	Name     string `yaml:"name"`
	Type     string `yaml:"type"`
	Target   string `yaml:"target"`
	Strength string `yaml:"strength,omitempty"`  // lookup | master_detail (RFC-0005); default lookup
	OnDelete string `yaml:"on_delete,omitempty"` // restrict | set_null | cascade
}
