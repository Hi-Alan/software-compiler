package pass

import (
	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/tir"
	"github.com/Alan/SoftwareCompiler/internal/trace"
)

// Satellite column naming (RFC-0015, spec 0.3.0): composite fields expand
// the logical name into a main column plus system-managed satellites.
const (
	currencySuffix = "_currency"
	unitSuffix     = "_unit"
	currencyWidth  = 3
	unitWidth      = 16
)

// isComposite reports whether the BIR field type belongs to the 0.3 field
// type system (RFC-0015) and expands into physical columns beyond its
// logical name.
func isComposite(typ string) bool {
	switch typ {
	case "decimal", "money", "quantity", "address":
		return true
	}
	return false
}

// compositeColumns returns the physical columns a BIR 0.3 field lowers into,
// in stable order: the main column plus satellites. baseCol is the physical
// name of the main column; src is the originating BIR field for provenance.
func compositeColumns(f bir.Field, baseCol string, src *trace.SourceRef) []tir.Column {
	nullable := !f.Required
	switch f.Type {
	case "decimal":
		return []tir.Column{{
			Name: baseCol, Type: "decimal", Nullable: nullable,
			Scale: bir.FieldScale(f), Field: f.Name, Source: src,
		}}
	case "money":
		return []tir.Column{
			{
				Name: baseCol, Type: "decimal", Nullable: nullable,
				Scale: bir.FieldScale(f), Field: f.Name, Source: src,
			},
			{
				Name: baseCol + currencySuffix, Type: "string", Max: currencyWidth,
				Field: f.Name + currencySuffix, Source: src,
			},
		}
	case "quantity":
		return []tir.Column{
			{
				Name: baseCol, Type: "decimal", Nullable: nullable,
				Scale: bir.FieldScale(f), Field: f.Name, Source: src,
			},
			{
				Name: baseCol + unitSuffix, Type: "string", Max: unitWidth,
				Field: f.Name + unitSuffix, Source: src,
			},
		}
	case "address":
		cols := make([]tir.Column, 0, len(bir.AddressSubFields))
		for _, sub := range bir.AddressSubFields {
			colName := baseCol + "_" + sub
			cols = append(cols, tir.Column{
				Name: colName, Type: "string", Max: 255,
				// The required flag propagates to line1 only (RFC-0015).
				Nullable: sub != "line1" || !f.Required,
				Field:    colName, Source: src,
			})
		}
		return cols
	}
	return nil
}

// compositeResourceFields returns the flat API fields a BIR 0.3 field
// projects into. Money/quantity expose the main part under the business
// field name plus a system-managed satellite (const_value); address exposes
// its six standard subfields. The REST payload is flat.
func compositeResourceFields(f bir.Field, baseCol string, src *trace.SourceRef) []tir.ResourceField {
	switch f.Type {
	case "decimal":
		return []tir.ResourceField{{Name: f.Name, Column: baseCol, Type: "decimal", Source: src}}
	case "money":
		return []tir.ResourceField{
			{Name: f.Name, Column: baseCol, Type: "decimal", Source: src},
			{
				Name: f.Name + currencySuffix, Column: baseCol + currencySuffix,
				Type: "string", ConstValue: f.Currency, Source: src,
			},
		}
	case "quantity":
		return []tir.ResourceField{
			{Name: f.Name, Column: baseCol, Type: "decimal", Source: src},
			{
				Name: f.Name + unitSuffix, Column: baseCol + unitSuffix,
				Type: "string", ConstValue: f.Unit, Source: src,
			},
		}
	case "address":
		out := make([]tir.ResourceField, 0, len(bir.AddressSubFields))
		for _, sub := range bir.AddressSubFields {
			colName := baseCol + "_" + sub
			out = append(out, tir.ResourceField{
				Name: colName, Column: colName, Type: "string", Source: src,
			})
		}
		return out
	}
	return nil
}

// compositeKeys returns the flat form keys a BIR 0.3 field occupies in the
// frontend payload: the main key plus satellites (money/quantity) or the six
// address subkeys. Simple and legacy types have no extra keys.
func compositeKeys(f bir.Field) []string {
	switch f.Type {
	case "money":
		return []string{f.Name, f.Name + currencySuffix}
	case "quantity":
		return []string{f.Name, f.Name + unitSuffix}
	case "address":
		out := make([]string, 0, len(bir.AddressSubFields))
		for _, sub := range bir.AddressSubFields {
			out = append(out, f.Name+"_"+sub)
		}
		return out
	}
	return nil
}

// compositeFieldConstraints returns the per-column validation entries a BIR
// 0.3 field lowers into. The numeric main parts get a numeric rule (plus
// required); satellite entries carry const_value so the target keeps them
// out of client write rules; address subfields get string rules with the
// required flag on line1 only.
func compositeFieldConstraints(f bir.Field, baseCol string, src *trace.SourceRef) []tir.FieldConstraints {
	switch f.Type {
	case "decimal":
		var cs []tir.Constraint
		if f.Required {
			cs = append(cs, tir.Constraint{Kind: "required"})
		}
		cs = append(cs, tir.Constraint{Kind: "numeric"})
		return []tir.FieldConstraints{{Field: f.Name, Constraints: cs, Source: src}}
	case "money", "quantity":
		var cs []tir.Constraint
		if f.Required {
			cs = append(cs, tir.Constraint{Kind: "required"})
		}
		cs = append(cs, tir.Constraint{Kind: "numeric"})
		out := []tir.FieldConstraints{{Field: f.Name, Constraints: cs, Source: src}}
		if f.Type == "money" {
			out = append(out, tir.FieldConstraints{
				Field: f.Name + currencySuffix, ConstValue: f.Currency, Source: src,
			})
		} else {
			out = append(out, tir.FieldConstraints{
				Field: f.Name + unitSuffix, ConstValue: f.Unit, Source: src,
			})
		}
		return out
	case "address":
		out := make([]tir.FieldConstraints, 0, len(bir.AddressSubFields))
		for _, sub := range bir.AddressSubFields {
			colName := baseCol + "_" + sub
			cs := []tir.Constraint{
				{Kind: "string", Max: 255},
			}
			if f.Required && sub == "line1" {
				cs = append([]tir.Constraint{{Kind: "required"}}, cs...)
			}
			out = append(out, tir.FieldConstraints{Field: colName, Constraints: cs, Source: src})
		}
		return out
	}
	return nil
}

// projectCompositePageField projects BIR 0.3 composite types onto the
// frontend PageField: the logical type is preserved, money/quantity carry
// their fixed constants plus the materialized scale, and all composite types
// carry their flat payload keys (RFC-0015).
func projectCompositePageField(pf *tir.PageField, f bir.Field) {
	switch f.Type {
	case "decimal", "money", "quantity":
		scale := bir.FieldScale(f)
		pf.Scale = &scale
	}
	switch f.Type {
	case "money":
		pf.Currency = f.Currency
	case "quantity":
		pf.Unit = f.Unit
	}
	if keys := compositeKeys(f); keys != nil {
		pf.Keys = keys
	}
}
