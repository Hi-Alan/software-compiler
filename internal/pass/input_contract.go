package pass

import (
	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/trace"
)

// BuildInputContract derives the S3a CapIR input contract (S3-0 report
// §7.1.2) from a validated, normalized Business IR document: the full field
// table with normalized type parameters, the resolved presentation-hint
// defaults, and the full declared relation table.
//
// This is Kernel-side (乙) normalization: it reads the BIR so the v2 lowering
// never has to. The returned contract carries only declared logical names —
// no physical table/column names (the hard constraint of S3-0 §7.1.2); the
// physical mapping stays with Enrichment and the cross-target naming
// conventions at lower time.
//
// The v1 pipeline must not call this: it keeps Document.InputContract nil so
// capability.ir.yaml stays byte-identical. The v2 pipeline (S3a-1) calls it
// between Expand and lower; tables must be the unit/currency index
// ValidateUnitTables produced for doc.
func BuildInputContract(doc *bir.Document, tables bir.UnitTable) *capir.InputContract {
	out := &capir.InputContract{Entities: make([]capir.EntityInput, 0, len(doc.Entities))}
	for i := range doc.Entities {
		e := &doc.Entities[i]
		in := capir.EntityInput{
			Entity:      e.Name,
			ListColumns: resolvedListColumns(e),
			FormFields:  resolvedFormFields(e),
			Fields:      make([]capir.InputField, 0, len(e.Fields)),
		}
		for _, f := range e.Fields {
			in.Fields = append(in.Fields, inputField(e.Name, f, tables))
		}
		for _, r := range e.Relations {
			in.Relations = append(in.Relations, capir.InputRelation{
				Name:     r.Name,
				Kind:     r.Type,
				Target:   r.Target,
				Strength: effectiveStrength(r.Strength),
				OnDelete: r.OnDelete,
			})
		}
		// Reference fields are relations too (the lower reads both). Reuse the
		// field list so the two never disagree.
		for _, f := range e.Fields {
			if f.Type != "reference" {
				continue
			}
			in.Relations = append(in.Relations, capir.InputRelation{
				Name:     f.Name,
				Kind:     "reference",
				Target:   f.Target,
				Strength: effectiveStrength(f.Strength),
				OnDelete: f.OnDelete,
			})
		}
		out.Entities = append(out.Entities, in)
	}
	out.DeriveMappings = documentFlowMappings(doc)
	return out
}

// inputField normalizes one BIR field into a contract field. entityName
// stamps the field-level provenance SourceRef.
func inputField(entityName string, f bir.Field, tables bir.UnitTable) capir.InputField {
	src := trace.FieldElement(entityName, f.Name)
	out := capir.InputField{
		Name:      f.Name,
		Label:     f.Label,
		Type:      f.Type,
		Required:  f.Required,
		Unique:    f.Unique,
		Values:    f.Values,
		Computed:  f.Computed,
		Editable:  f.Editable,
		WriteOnly: f.WriteOnly,
		Sensitive: f.Sensitive,
		Source:    src,
		Locales:   append([]string(nil), f.Locales...),
		Fallback:  f.Fallback,
	}
	switch f.Type {
	case "decimal", "money", "quantity":
		scale := bir.FieldScaleTables(tables, f)
		out.Scale = &scale
		out.Currency = f.Currency
		out.Unit = f.Unit
		out.StorageType = "decimal"
		if integerStored(f, tables) {
			out.StorageType = "bigint"
			if f.Type == "money" {
				s, _ := tables.CurrencyScale(f.Currency)
				factor := 1
				for i := 0; i < s; i++ {
					factor *= 10
				}
				out.Numeric = &capir.NumericSpec{ToBase: factor, UnitScale: s}
			} else {
				m, _ := tables.Member(f.Unit)
				out.Numeric = &capir.NumericSpec{ToBase: m.ToBase, UnitScale: m.Scale}
			}
		}
	case "address":
		for _, sub := range bir.AddressSubFields {
			// Required propagates to line1 only (RFC-0015).
			out.SubFields = append(out.SubFields, capir.InputSubField{
				Name:     sub,
				Required: sub == "line1" && f.Required,
			})
		}
	case "reference":
		out.Reference = &capir.InputRef{
			Target:      f.Target,
			Strength:    effectiveStrength(f.Strength),
			OnDelete:    f.OnDelete,
			RevealField: f.RevealField,
		}
	}
	return out
}

// effectiveStrength normalizes the RFC-0005 strength default: lookup.
func effectiveStrength(s string) string {
	if s == "" {
		return "lookup"
	}
	return s
}

// resolvedListColumns mirrors pass.NormalizePass: declared hint, else every
// field name in declaration order.
func resolvedListColumns(e *bir.Entity) []string {
	if len(e.ListCols) != 0 {
		return e.ListCols
	}
	out := make([]string, 0, len(e.Fields))
	for _, f := range e.Fields {
		out = append(out, f.Name)
	}
	return out
}

// resolvedFormFields mirrors pass.NormalizePass: declared hint, else every
// non-computed non-principal field name in declaration order.
func resolvedFormFields(e *bir.Entity) []string {
	if len(e.FormFields) != 0 {
		return e.FormFields
	}
	out := make([]string, 0, len(e.Fields))
	for _, f := range e.Fields {
		if f.Computed == "" && f.Type != "principal" {
			out = append(out, f.Name)
		}
	}
	return out
}
