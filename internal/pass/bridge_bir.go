package pass

import "github.com/Alan/SoftwareCompiler/internal/bir"

// This file holds the BIR traversal helpers that the v2 front half depends on.
//
// They are pure BIR walks — no tir, no projection, no pattern registry — but
// they physically lived in the v1 lowering files (lower.go, field_expand.go,
// documentflow_lower.go). Those files can only be deleted once these move out,
// otherwise v2 loses the symbols it calls:
//
//	input_contract.go:90        integerStored
//	documentflow_contract.go:50 lineFieldMap
//	documentflow_contract.go:57 findField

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

func lineFieldMap(sourceLine, targetLine bir.Entity) map[string]string {
	out := map[string]string{}
	targetByName := map[string]bool{}
	for _, f := range targetLine.Fields {
		if f.Computed != "" {
			continue
		}
		targetByName[f.Name] = true
	}
	for _, sf := range sourceLine.Fields {
		if sf.Computed != "" {
			continue
		}
		if targetByName[sf.Name] {
			out[sf.Name] = sf.Name
		}
	}
	if _, ok := out["qty"]; !ok {
		if targetByName["shipped_qty"] {
			out["qty"] = "shipped_qty"
		}
	}
	if len(out) == 0 {
		return map[string]string{"product": "product", "qty": "shipped_qty"}
	}
	return out
}

func findField(e bir.Entity, name string) *bir.Field {
	for i := range e.Fields {
		if e.Fields[i].Name == name {
			return &e.Fields[i]
		}
	}
	return nil
}
