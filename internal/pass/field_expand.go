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

// integerStored reports whether a money/quantity field lowers to a bigint
// column counted in its base scale. RFC-0017's integerization is gated on the
// unit table being in force: a field whose unit/currency resolves against a
// BIR 0.4 table is integer-stored, while BIR 0.3 (no table) keeps decimal.
// An unresolvable reference is not integer-stored — validation has already
// reported it as KERN-009, and guessing a storage type there would only
// obscure the diagnostic.
func integerStored(f bir.Field, tables bir.UnitTable) bool {
	switch f.Type {
	case "money":
		_, ok := tables.CurrencyScale(f.Currency)
		return ok
	case "quantity":
		_, ok := tables.Member(f.Unit)
		return ok
	}
	return false
}

// compositeColumns returns the physical columns a BIR 0.3 field lowers into,
// in stable order: the main column plus satellites. baseCol is the physical
// name of the main column; src is the originating BIR field for provenance.
//
// money and quantity lower to bigint under BIR 0.4 (RFC-0017): the stored
// integer counts the currency's minor unit or the dimension's standard scale,
// so the decimal scale moves out of the column definition and into the
// runtime narrowing cast. BIR 0.3 keeps the decimal(19, scale) column, since
// RFC-0017's revision is gated on 0.4 (spec/02-kernel.md §2.4).
func compositeColumns(f bir.Field, baseCol string, src *trace.SourceRef, tables bir.UnitTable) []tir.Column {
	nullable := !f.Required
	switch f.Type {
	case "decimal":
		return []tir.Column{{
			Name: baseCol, Type: "decimal", Nullable: nullable,
			Scale: bir.FieldScale(f), Field: f.Name, Source: src,
		}}
	case "money":
		if integerStored(f, tables) {
			return []tir.Column{
				{
					Name: baseCol, Type: "bigint", Nullable: nullable,
					Field: f.Name, Source: src,
				},
				{
					Name: baseCol + currencySuffix, Type: "string", Max: currencyWidth,
					Field: f.Name + currencySuffix, Source: src,
				},
			}
		}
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
		if integerStored(f, tables) {
			return []tir.Column{
				{
					Name: baseCol, Type: "bigint", Nullable: nullable,
					Field: f.Name, Source: src,
				},
				{
					Name: baseCol + unitSuffix, Type: "string", Max: unitWidth,
					Field: f.Name + unitSuffix, Source: src,
				},
			}
		}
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
func compositeResourceFields(f bir.Field, baseCol string, src *trace.SourceRef, tables bir.UnitTable) []tir.ResourceField {
	mainType := "decimal"
	if integerStored(f, tables) {
		mainType = "bigint"
	}
	switch f.Type {
	case "decimal":
		return []tir.ResourceField{{Name: f.Name, Column: baseCol, Type: "decimal", Source: src}}
	case "money":
		return []tir.ResourceField{
			{Name: f.Name, Column: baseCol, Type: mainType, Source: src},
			{
				Name: f.Name + currencySuffix, Column: baseCol + currencySuffix,
				Type: "string", ConstValue: f.Currency, Source: src,
			},
		}
	case "quantity":
		return []tir.ResourceField{
			{Name: f.Name, Column: baseCol, Type: mainType, Source: src},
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
//
// For integer-stored money/quantity the main part also carries a Numeric
// narrowing descriptor: the renderer needs the base scale to emit the cast
// that applies the target's declared rounding mode.
func compositeFieldConstraints(f bir.Field, baseCol string, src *trace.SourceRef, tables bir.UnitTable) []tir.FieldConstraints {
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
		entry := tir.FieldConstraints{Field: f.Name, Constraints: cs, Source: src}
		if integerStored(f, tables) {
			n := &tir.NumericNarrowing{Scale: bir.FieldScaleTables(tables, f)}
			if f.Type == "money" {
				n.Currency = f.Currency
			} else {
				n.Unit = f.Unit
			}
			entry.Numeric = n
		}
		out := []tir.FieldConstraints{entry}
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
func projectCompositePageField(pf *tir.PageField, f bir.Field, tables bir.UnitTable) {
	switch f.Type {
	case "decimal":
		scale := bir.FieldScale(f)
		pf.Scale = &scale
	case "money", "quantity":
		// Under BIR 0.4 the stored value is an integer count of the base scale,
		// so the frontend must be told that scale (0 for integer units like ea)
		// rather than the field-level default of 2.
		scale := bir.FieldScaleTables(tables, f)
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
