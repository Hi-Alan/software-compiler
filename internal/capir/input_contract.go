package capir

import "github.com/Alan/SoftwareCompiler/internal/trace"

// InputContract is the S3a CapIR input contract (S3-0 report §7.1.2): the
// minimal complete snapshot the v2 lowering (internal/lower) reads instead of
// the Business IR. Where CapIR's capability sections say what the application
// can do, the contract carries the portable *field and relation facts* the old
// lower read straight off the BIR: the full field table with normalized type
// parameters, the resolved presentation-hint defaults, and the full declared
// relation table.
//
// Hard constraint (S3-0 §7.1.2): the contract contains no physical table or
// column names and no framework lexicon — only declared logical names. The
// physical mapping (Enrichment: entity table, field column, collection FK)
// stays a lower/target-side derivation from the cross-target naming
// conventions (internal/naming); it must never be copied into CapIR.
//
// Provenance (S3-0-decisions D4): CapIR keeps the full trace; the contract
// therefore stamps every field with the SourceRef of its declaring BIR field.
//
// Emission: the v1 pipeline leaves Document.InputContract nil, so the shipped
// capability.ir.yaml goldens stay byte-identical (S3a-0). The v2 pipeline
// populates it via pass.BuildInputContract, and its serialization is locked by
// the input-contract golden snapshots (internal/pass/testdata/inputcontract).
type InputContract struct {
	Entities       []EntityInput   `yaml:"entities"`
	DeriveMappings []DeriveMapping `yaml:"derive_mappings,omitempty"`
}

// EntityInput is the contract snapshot for one host entity.
type EntityInput struct {
	Entity string `yaml:"entity"`
	// ListColumns / FormFields are the resolved presentation-hint defaults
	// (pass.NormalizePass semantics, S3-0 §7.1.3): ListColumns is the declared
	// list_columns when present, else every field name in declaration order;
	// FormFields is the declared form_fields when present, else every
	// non-computed non-principal field name. Resolving them here means the v2
	// lower never re-derives the defaults and can never disagree with the v1
	// second-pass resource shape (lower.go buildResource).
	ListColumns []string        `yaml:"list_columns"`
	FormFields  []string        `yaml:"form_fields"`
	Fields      []InputField    `yaml:"fields"`
	Relations   []InputRelation `yaml:"relations,omitempty"`
}

// InputField is one normalized portable field fact (S3-0 §7.1.2 实体字段全表).
// Type is the declared BIR type name only — the spelling a storage engine or
// language gives it is the target vocabulary's business (S3b), never the IR's.
type InputField struct {
	Name  string `yaml:"name"`
	Label string `yaml:"label,omitempty"`
	// Type is the declared BIR type name (string | enum | reference | integer
	// | boolean | principal | decimal | money | quantity | address).
	Type string `yaml:"type"`
	// Required and Unique are the declared field flags. Unique is Level-2
	// capped at one per entity; the storage constraint it projects is derived
	// by the target from the field name, not carried here (no physical column
	// names in CapIR).
	Required bool `yaml:"required,omitempty"`
	Unique   bool `yaml:"unique,omitempty"`
	// Values is the enum closed set; empty for non-enum types.
	Values []string `yaml:"values,omitempty"`
	// Computed is the Level 2 scalar CEL expression, verbatim (D1: CEL and
	// structured predicates coexist; this carries the CEL form).
	Computed string `yaml:"computed,omitempty"`
	// Editable is nil except on computed fields, which must explicitly be
	// false.
	Editable *bool `yaml:"editable,omitempty"`
	// WriteOnly / Sensitive are the field-visibility tiers (S3-0-decisions
	// §3.3). They are type-level facts, not authorization: a type-invisible
	// field never enters the DP authorization computation.
	WriteOnly bool `yaml:"write_only,omitempty"`
	Sensitive bool `yaml:"sensitive,omitempty"`
	// Source points at the declaring BIR field (field-level provenance, D4).
	Source *trace.SourceRef `yaml:"source,omitempty"`
	// Default is reserved (S3-0 §7.1.2 默认值 row): BIR 0.4 declares no field
	// defaults yet, so the builder always leaves it nil. The field exists so
	// the contract shape is complete before the first batch that introduces
	// defaults has to re-touch every consumer.
	Default any `yaml:"default,omitempty"`

	// Scale is the effective fractional-digit count for decimal/money/
	// quantity: the declared override when present, else the BIR 0.4 table
	// value (currency minor-unit scale for money, unit member scale for
	// quantity), else the constant default 2 (bir.FieldScaleTables rule).
	// Normalized here so the v2 lower reads one number, not three rules.
	Scale *int `yaml:"scale,omitempty"`
	// Currency is the money-only ISO 4217 code (validated 3-letter uppercase).
	Currency string `yaml:"currency,omitempty"`
	// Unit is the quantity-only unit-of-measure code.
	Unit string `yaml:"unit,omitempty"`
	// StorageType is the normalized numeric storage category, not SQL spelling.
	StorageType string       `yaml:"storage_type,omitempty"`
	Numeric     *NumericSpec `yaml:"numeric,omitempty"`
	// SubFields is the address-only normalized decomposition: the six fixed
	// string subfields (bir.AddressSubFields), with the declared Required
	// flag propagated to line1 only (RFC-0015 rule).
	SubFields []InputSubField `yaml:"sub_fields,omitempty"`
	// Reference carries the reference-only relation facts when Type is
	// "reference".
	Reference *InputRef `yaml:"reference,omitempty"`
	// Locales / Fallback carry the localized_string type parameters
	// (RFC-0007 §11.5 C1). They are semantic facts; the storage shape they
	// imply is the selected target's storage.i18n vocabulary, never this
	// contract's.
	Locales  []string `yaml:"locales,omitempty"`
	Fallback string   `yaml:"fallback,omitempty"`
}

// InputSubField is one address subfield fact.
type InputSubField struct {
	Name     string `yaml:"name"`
	Required bool   `yaml:"required,omitempty"`
}

// InputRef carries the reference-field relation facts (S3-0 §7.1.2 关系基数/
// 强度/on_delete rows).
type InputRef struct {
	// Target is the referenced entity name.
	Target string `yaml:"target"`
	// Strength is the RFC-0005 ownership strength, normalized to its default:
	// "lookup" when the BIR omitted it.
	Strength string `yaml:"strength"`
	// OnDelete is the declared restrict | set_null | cascade value, empty when
	// undeclared. EffectiveOnDelete applies the lowering default rule.
	OnDelete string `yaml:"on_delete,omitempty"`
	// RevealField names the sibling string field conditionally revealed when
	// the chosen catalog row is a sentinel (lookup pattern).
	RevealField string `yaml:"reveal_field,omitempty"`
}

// EffectiveOnDelete applies the v1 lowering default rule (pass/lower.go
// edgeOnDelete): the explicit declaration wins; master_detail defaults to
// cascade; lookup defaults to empty (the database's own RESTRICT).
func (r InputRef) EffectiveOnDelete() string {
	if r.OnDelete != "" {
		return r.OnDelete
	}
	if r.Strength == "master_detail" {
		return "cascade"
	}
	return ""
}

// InputRelation is one declared relation edge from the BIR relation table
// (collection relations plus the reference fields, S3-0 §7.1.2 关系 rows).
// Pattern-projected edges (master-detail parent_field / line_order_field)
// stay in EntityCapabilities.Relations; this table is the declared BIR half.
type InputRelation struct {
	Name string `yaml:"name"`
	// Kind is collection | reference.
	Kind   string `yaml:"kind"`
	Target string `yaml:"target"`
	// Strength is normalized to its default: "lookup" when undeclared.
	Strength string `yaml:"strength"`
	// OnDelete is the declared value, empty when undeclared (see
	// EffectiveOnDelete).
	OnDelete string `yaml:"on_delete,omitempty"`
}

// EffectiveOnDelete applies the same default rule as InputRef.
func (r InputRelation) EffectiveOnDelete() string {
	if r.OnDelete != "" {
		return r.OnDelete
	}
	if r.Strength == "master_detail" {
		return "cascade"
	}
	return ""
}

// NumericSpec preserves RFC-0017 unit conversion facts without a BIR dependency.
// ToBase counts standard ticks per input unit; UnitScale is the table scale
// before a field override. Rounding is supplied by the target, never here.
type NumericSpec struct {
	ToBase    int `yaml:"to_base"`
	UnitScale int `yaml:"unit_scale"`
}
