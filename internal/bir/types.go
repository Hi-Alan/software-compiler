package bir

import (
	"github.com/Alan/SoftwareCompiler/internal/patternref"
	"gopkg.in/yaml.v3"
)

// Document is the root Business IR document.
type Document struct {
	Version string `yaml:"version"`
	App     App    `yaml:"app"`
	// Locales is the application-level language list (BIR 0.6, RFC-0007
	// §11.3). Optional: an application that does not use i18n MUST omit it
	// and MUST NOT declare an empty table. The FIRST entry is the source
	// language and the single fallback target. The spelling (zh_CN vs
	// zh-CN) is the target's choice, not the compiler's; the list is carried
	// verbatim. Without this field the strict decoder (load.go
	// KnownFields(true)) would reject every document declaring `locales:`
	// with PROC-004.
	Locales []string `yaml:"locales,omitempty"`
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
	// Actions is the application-level actions block (RFC-0020 §4.2, S5b-B).
	// It sits beside `capabilities` and carries only command declarations
	// (kind: command, new non-pattern actions whose effects reference the
	// capability registry) and enrichment entries (no kind, attaching
	// cross-case facts to a pattern-derived contract such as a lifecycle
	// transition). Structural verbs — list/get/create/update/delete/
	// transition/export — are pattern-derived and MUST NOT be declared here
	// (CAP-003); preconditions do not live here either (kernel Constraint
	// kind: precondition + on:, RFC-0020 §6). Structural validation lives in
	// actions.go; the derived-contract cross-checks (CAP-006/007) run at the
	// pass layer where the expanded vocabulary exists.
	Actions  []ActionDecl `yaml:"actions,omitempty"`
	Entities []Entity     `yaml:"entities"`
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
// (BIR 0.1/0.2) plus decimal | money | quantity | address (BIR 0.3, RFC-0015)
// plus date | datetime (BIR 0.5, RFC-0023).
type Field struct {
	Name     string   `yaml:"name"`
	Type     string   `yaml:"type"`
	Required bool     `yaml:"required,omitempty"`
	Label    string   `yaml:"label,omitempty"`
	Values   []string `yaml:"values,omitempty"`
	Target   string   `yaml:"target,omitempty"`   // for reference
	Strength string   `yaml:"strength,omitempty"` // lookup | master_detail (RFC-0005); default lookup
	// OnDelete is the edge's delete behavior (spec/02-kernel.md §2.5.1, the
	// normative text). The closed set is restrict | set_null | cascade |
	// reparent, but a value is legal only inside the space of the edge's
	// strength: lookup → restrict | set_null; master_detail → restrict |
	// cascade; reparent → self-referential edges only (target == the entity
	// declaring the field). Out-of-space → KERN-REL-001; a value outside the
	// four-value set → KERN-REL-006.
	OnDelete string `yaml:"on_delete,omitempty"`
	Computed string `yaml:"computed,omitempty"` // Level 2 scalar CEL
	Editable *bool  `yaml:"editable,omitempty"` // computed fields MUST explicitly be false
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
	// Locales / Fallback are the `localized_string` type parameters
	// (RFC-0007 §11.5 C1, BIR 0.6). Locales MUST be a subset of the
	// application-level `locales:` (I18N-008); an omitted list means the
	// application list. Fallback MUST be one of the field's locales and
	// defaults to the application source language (I18N-009). Neither field
	// names a column, a JSON shape or a strategy: storage belongs to the
	// target's `storage.i18n` vocabulary (§11.6).
	Locales  []string `yaml:"locales,omitempty"`
	Fallback string   `yaml:"fallback,omitempty"`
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

// ActionDecl is one entry of the application-level actions block
// (RFC-0020 §4.2). Two shapes share the entry:
//
//   - command declarations: Kind == "command". A new, non-pattern action.
//     Its Effects must reference the capability registry (CAP-005 when a
//     service reference is missing); Bindings map the call site onto the
//     service inputs (from: path|body|subject|selection).
//   - enrichment entries: Kind == "". The name must hit a pattern-derived
//     contract on the named entity (a lifecycle transition, the export
//     projection, or a crud verb); declaring effects on a derived action
//     that is neither transition nor command is CAP-006 and missing the
//     contract entirely is CAP-007 — both judged at the pass layer, where
//     the derived vocabulary exists.
//
// Label, position, dialog, overlay, method, and path deliberately do not
// appear here: presentation and target vocabulary stay out of the BIR
// (00-decisions §7; RFC-0020 §4.2).
type ActionDecl struct {
	Name     string          `yaml:"name"`
	Entity   string          `yaml:"entity"`
	Kind     string          `yaml:"kind,omitempty"` // closed set {command}; empty = enrichment
	Effects  []ActionEffect  `yaml:"effects,omitempty"`
	Bindings []ActionBinding `yaml:"bindings,omitempty"`
}

// ActionEffect is one effect claim of a declared action. The element is a
// discriminated union carrying exactly one variant: the service variant
// (RFC-0020 §4.1: Service references the capability registry by name —
// CAP-018 there — and Mode is the closed set {sync}, CAP-019 otherwise) or
// the accumulate variant (RFC-0021 §3). An entry with both or neither is a
// CAP-019 shape violation; variant shape and reference resolution are
// judged in actions.go.
type ActionEffect struct {
	Service    string            `yaml:"service,omitempty"`
	Mode       string            `yaml:"mode,omitempty"` // "" = sync
	Accumulate *ActionAccumulate `yaml:"accumulate,omitempty"`
}

// ActionAccumulate is the accumulate variant of an effect (RFC-0021 §3):
// "add Value to Target's field through the Via reference from the host".
// It is a cross-record write: the target row is a *different* record from
// the subject the action changed, addressed by the host's reference field.
// This round the operator closed set is {add} and the value is a host field
// reference (no general expression, RFC-0021 §9/§10); rounding is the
// target's business, so nothing here states it (RFC-0021 §6).
type ActionAccumulate struct {
	Target AccumulateTarget `yaml:"target"`
	Via    string           `yaml:"via"`
	Op     string           `yaml:"op"`
	Value  AccumulateValue  `yaml:"value"`
}

// AccumulateTarget names the record and field the increment lands on.
// Entity must be declared (CAP-024) and Field must be a numeric field on it
// (CAP-024 when absent, CAP-019 when the type is not numeric).
type AccumulateTarget struct {
	Entity string `yaml:"entity"`
	Field  string `yaml:"field"`
}

// AccumulateValue is the increment source: a numeric field on the host
// entity (the record the action changed). This round only a field reference
// is expressible (RFC-0021 §10).
type AccumulateValue struct {
	Field string `yaml:"field"`
}

// ActionBinding maps one call-site parameter onto a service input
// (RFC-0019 §3: from/field provenance lives on the caller's binding, not
// the service). From is the closed set {path, body, subject, selection};
// Field names the source field when From is path (e.g. field: id).
type ActionBinding struct {
	Param string `yaml:"param"`
	From  string `yaml:"from"`
	Field string `yaml:"field,omitempty"`
}

// Constraint is a Level 2 scalar CEL validation, entity invariant, or —
// since RFC-0020 §6 — an action precondition in one of two mutually
// exclusive forms: the closed-set predicate form (Require; projectable to
// the client as a disabled button) or the CEL form (Expression;
// server-side only, announced by the info-grade EXPR-PROJ-002). On limits
// the constraint to the named actions; it is legal on precondition and
// validation kinds only (PAT-VAL-021 otherwise).
type Constraint struct {
	Name       string               `yaml:"name,omitempty"` // consumed by the S5b-B contract view
	Kind       string               `yaml:"kind"`           // validation | invariant | precondition
	Target     string               `yaml:"target,omitempty"`
	Expression string               `yaml:"expression,omitempty"`
	Message    string               `yaml:"message"`
	On         []string             `yaml:"on,omitempty"`
	Require    *ConstraintPredicate `yaml:"require,omitempty"`
}

// ConstraintPredicate is the closed-set predicate form of a precondition
// (RFC-0020 §6 form one). The op set is the shared interaction closed set
// (sc-mini's ten operators): is_empty / is_not_empty / equals /
// not_equals / is_true / is_false / one_of / ref_is_sentinel /
// greater_than / less_than.
type ConstraintPredicate struct {
	Field  string   `yaml:"field"`
	Op     string   `yaml:"op"`
	Values []string `yaml:"values,omitempty"`
}

// Relation is an explicit relation on an entity.
// Types: collection | reference (technology-agnostic).
type Relation struct {
	Name     string `yaml:"name"`
	Type     string `yaml:"type"`
	Target   string `yaml:"target"`
	Strength string `yaml:"strength,omitempty"` // lookup | master_detail (RFC-0005); default lookup
	// OnDelete is the edge's delete behavior (spec/02-kernel.md §2.5.1, the
	// normative text). The closed set is restrict | set_null | cascade |
	// reparent, but a value is legal only inside the space of the edge's
	// strength: lookup → restrict | set_null; master_detail → restrict |
	// cascade; reparent → self-referential edges only (target == the entity
	// declaring the relation). Out-of-space → KERN-REL-001; a value outside
	// the four-value set → KERN-REL-006.
	OnDelete string `yaml:"on_delete,omitempty"`
}
