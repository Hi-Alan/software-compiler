package bir

import (
	"github.com/Alan/SoftwareCompiler/internal/patternref"
	"gopkg.in/yaml.v3"
)

// Document is the root Business IR document.
type Document struct {
	Version string `yaml:"version"`
	App     App    `yaml:"app"`
	// Units is the application-level unit table (BIR 0.4, RFC-0017). Optional:
	// a document with no quantity field omits it. Keyed by dimension name.
	// Without this field the strict decoder (load.go KnownFields(true)) would
	// reject every document declaring `units:` with PROC-004.
	Units UnitsTable `yaml:"units,omitempty"`
	// Currencies is the application-level currency table (BIR 0.4, RFC-0017).
	// Optional; carries each currency's minor-unit scale only. It has no
	// conversion field by design — exchange rates are point-in-time data and
	// must not be expressible in the compiler (RFC-0017 §4.1.6).
	Currencies []Currency `yaml:"currencies,omitempty"`
	// Capabilities is the application-level capability registry (RFC-0019
	// §3, S5). It sits beside `entities` (never inside one): a service is a
	// system-level capability, not an entity-owned thing — the attachment
	// point is the S5b Action effect reference, not an entity field. The
	// only live entry kind this round is `service`; validation lives in
	// capabilities.go.
	Capabilities []Capability `yaml:"capabilities,omitempty"`
	Entities     []Entity     `yaml:"entities"`
}

// Capability is one application-level capability-registry entry (RFC-0019
// §3). Kind is a closed set whose only live value this round is "service"
// (CAP-013 otherwise); Name is ^[a-z][a-z0-9_]*$ (CAP-011). UsableIn is the
// closed set {action_effect} — a value outside it is a compile error
// (CAP-021), never a warning: declaring unusable would promise a behavior
// that does not exist. Implementation is a deliberate trap field: the key
// is accepted by the decoder so validateCapabilities can reject it with the
// dedicated CAP-017 (implementation binding belongs to the Target, BCT
// §2.4) instead of the generic PROC-004 unknown-field error; its value is
// never read. A zero Kind means the key was absent (yaml.Node decodes any
// scalar shape a hand might write).
type Capability struct {
	Kind           string         `yaml:"kind"`
	Name           string         `yaml:"name"`
	Title          string         `yaml:"title"`
	Description    string         `yaml:"description,omitempty"`
	UsableIn       []string       `yaml:"usable_in"`
	Inputs         []ServiceParam `yaml:"inputs,omitempty"`
	Outputs        []ServiceParam `yaml:"outputs,omitempty"`
	Errors         []ServiceError `yaml:"errors,omitempty"`
	Implementation yaml.Node      `yaml:"implementation,omitempty"`
}

// ServiceParam is one declared service input or output. Type must be a BIR
// field-type closed-set member (CAP-019); a reference MUST carry Target and
// it must name a declared entity (CAP-014). There is no `from`/`field`
// provenance here — parameter sources are the caller's binding, which is the
// S5b Action Contract's surface (RFC-0019 §3).
type ServiceParam struct {
	Name     string `yaml:"name"`
	Type     string `yaml:"type"`
	Target   string `yaml:"target,omitempty"`
	Required bool   `yaml:"required,omitempty"`
}

// ServiceError is one declared service error code with its retry semantics.
type ServiceError struct {
	Code      string `yaml:"code"`
	Retryable bool   `yaml:"retryable,omitempty"`
}

// UnitsTable maps a dimension name to its unit dimension.
type UnitsTable map[string]UnitDimension

// UnitDimension is one measurement dimension: exactly one standard unit plus
// its members. Conversion between members goes through the standard scale
// (`u -> v` is `u -> base -> v`; the compiler never multiplies two independent
// ratios, RFC-0017 §4.1.5).
type UnitDimension struct {
	Standard string       `yaml:"standard"`
	Members  []UnitMember `yaml:"members"`
}

// UnitMember is one unit within a dimension. ToBase is the integer factor to
// the dimension's standard scale (>= 1); Scale is the member's fractional-digit
// count and is the default for quantity fields carrying this unit.
type UnitMember struct {
	Unit   string `yaml:"unit"`
	ToBase int    `yaml:"to_base"`
	Scale  int    `yaml:"scale"`
}

// Currency is one currency table entry: an ISO 4217 code and its minor-unit
// scale. Deliberately no ToBase — see Document.Currencies.
type Currency struct {
	Code  string `yaml:"code"`
	Scale int    `yaml:"scale"`
}

// App holds application metadata.
type App struct {
	Name  string `yaml:"name"`
	Title string `yaml:"title"`
}

// Entity is a business entity definition.
// ListCols / FormFields are presentation hints (convention), not a UI target.
type Entity struct {
	Name        string                  `yaml:"name"`
	Label       string                  `yaml:"label"`
	Fields      []Field                 `yaml:"fields"`
	Relations   []Relation              `yaml:"relations,omitempty"`
	Patterns    []patternref.PatternRef `yaml:"patterns"`
	Constraints []Constraint            `yaml:"constraints,omitempty"`
	ListCols    []string                `yaml:"list_columns,omitempty"`
	FormFields  []string                `yaml:"form_fields,omitempty"`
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
	// WriteOnly / Sensitive are the two field-visibility tiers (S3-0
	// decisions §3.3, adopting sc-mini's 2b-2 model). A write_only field is
	// writable but never read back (passwords, tokens); a sensitive field is
	// invisible to the whole API surface — forms, responses, client types —
	// and is maintained by the server or by hand. Both trim the field out of
	// read closures; neither touches the storage schema. They are a type-level
	// fact, orthogonal to role-based authorization (readable_by): a
	// type-invisible field never enters the authorization computation.
	WriteOnly bool `yaml:"write_only,omitempty"`
	Sensitive bool `yaml:"sensitive,omitempty"`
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
