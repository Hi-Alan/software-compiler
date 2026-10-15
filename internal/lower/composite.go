package lower

import (
	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/tir"
	"sort"
)

func numericSpec(f *capir.InputField) *tir.NumericSpec {
	if f.Numeric == nil {
		return nil
	}
	return &tir.NumericSpec{ToBase: f.Numeric.ToBase, UnitScale: f.Numeric.UnitScale}
}

// storageFields preserves the logical type for target widget selection while
// expanding only the physical storage face. Satellite constants are server
// managed; address requiredness applies to line1 only (RFC-0015).
func (l *lowering) storageFields(f *capir.InputField, authz *entityAuthz) []tir.Field {
	main := l.lowerField(f, authz)
	main.StorageType, main.Numeric = f.StorageType, numericSpec(f)
	if f.Type == "address" {
		fields := make([]tir.Field, 0, len(f.SubFields))
		for _, sub := range f.SubFields {
			sf := main
			sf.Name, sf.Column, sf.Type, sf.Origin = f.Name+"_"+sub.Name, f.Name+"_"+sub.Name, "string", f.Name
			sf.Required = sub.Required
			fields = append(fields, sf)
		}
		return fields
	}
	fields := []tir.Field{main}
	suffix, value := satellite(f)
	if suffix != "" {
		sat := main
		sat.Name, sat.Column, sat.Type, sat.Origin = f.Name+suffix, f.Name+suffix, "string", f.Name
		sat.ConstValue, sat.System = value, true
		sat.StorageType, sat.Numeric, sat.Scale, sat.Currency, sat.Unit = "", nil, nil, "", ""
		sat.Required, sat.Unique = false, false
		fields = append(fields, sat)
	}
	return fields
}

func satellite(f *capir.InputField) (string, string) {
	switch f.Type {
	case "money":
		return "_currency", f.Currency
	case "quantity":
		return "_unit", f.Unit
	}
	return "", ""
}

func responseKeys(f *capir.InputField) []tir.ReadKey {
	if f.Type == "address" {
		out := make([]tir.ReadKey, 0, len(f.SubFields))
		for _, sub := range f.SubFields {
			name := f.Name + "_" + sub.Name
			out = append(out, tir.ReadKey{Name: name, Column: name, Type: "string"})
		}
		return out
	}
	typ := f.Type
	if f.StorageType != "" {
		typ = f.StorageType
	}
	out := []tir.ReadKey{{Name: f.Name, Column: columnFor(f), Type: typ, Computed: f.Computed != "", Expression: f.Computed}}
	if suffix, value := satellite(f); suffix != "" {
		out = append(out, tir.ReadKey{Name: f.Name + suffix, Column: f.Name + suffix, Type: "string", ConstValue: value})
	}
	return out
}

// compositeConstraints describe wire inputs, not database spelling. BIR0.4
// inputs remain numeric; target narrowing converts to integer base ticks.
// BIR0.3 remains decimal. Satellite keys are server-managed, as in v1.
func compositeConstraints(f *capir.InputField) []tir.FieldConstraints {
	if f.Type == "address" {
		var out []tir.FieldConstraints
		for _, sub := range f.SubFields {
			cs := []tir.Constraint{}
			if sub.Required {
				cs = append(cs, tir.Constraint{Kind: "required"})
			}
			cs = append(cs, tir.Constraint{Kind: "string", Max: 255})
			out = append(out, tir.FieldConstraints{Field: f.Name + "_" + sub.Name, Constraints: cs})
		}
		return out
	}
	cs := []tir.Constraint{}
	if f.Required {
		cs = append(cs, tir.Constraint{Kind: "required"})
	}
	cs = append(cs, tir.Constraint{Kind: "numeric"})
	out := []tir.FieldConstraints{{Field: f.Name, Constraints: cs, Numeric: numericSpec(f)}}
	if f.Numeric != nil {
		out[0].Scale = f.Scale
	}
	if suffix, value := satellite(f); suffix != "" {
		out = append(out, tir.FieldConstraints{Field: f.Name + suffix, ConstValue: value})
	}
	return out
}

// expandedAuthorizations binds grants to every emitted wire key; filtering the
// logical address alone would leak its flattened components and satellites.
func expandedAuthorizations(in *capir.EntityInput, grants []tir.FieldAuthorization) []tir.FieldAuthorization {
	var out []tir.FieldAuthorization
	for _, g := range grants {
		found := false
		for i := range in.Fields {
			f := &in.Fields[i]
			if f.Name != g.Field {
				continue
			}
			found = true
			for _, k := range responseKeys(f) {
				out = append(out, tir.FieldAuthorization{Field: k.Name, ReadableBy: append([]string(nil), g.ReadableBy...)})
			}
			break
		}
		if !found {
			out = append(out, g)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Field < out[j].Field })
	return out
}
