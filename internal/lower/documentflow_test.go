package lower

import (
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
)

func TestDocumentFlowRejectsUnsafeCopies(t *testing.T) {
	base := capir.InputField{Name: "amount", Type: "money", Currency: "USD", StorageType: "bigint", Numeric: &capir.NumericSpec{ToBase: 100, UnitScale: 2}}
	for _, tc := range []struct {
		name   string
		change func(*capir.InputField)
	}{
		{"currency", func(f *capir.InputField) { f.Currency = "JPY" }},
		{"storage", func(f *capir.InputField) { f.StorageType = "decimal" }},
		{"scale", func(f *capir.InputField) { f.Numeric = &capir.NumericSpec{ToBase: 1000, UnitScale: 3} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			target := base
			tc.change(&target)
			if _, err := fieldCopies(&base, &target); err == nil {
				t.Fatal("unsafe implicit conversion accepted")
			}
		})
	}
	pairs, err := fieldCopies(&base, &base)
	if err != nil || len(pairs) != 1 || pairs[0].TargetColumn != "amount" {
		t.Fatalf("compatible money copy: %+v, %v", pairs, err)
	}
	quantity := capir.InputField{Name: "qty", Type: "quantity", Unit: "kg", StorageType: "bigint", Numeric: &capir.NumericSpec{ToBase: 1000, UnitScale: 3}}
	if pairs, err := fieldCopies(&quantity, &quantity); err != nil || len(pairs) != 1 {
		t.Fatalf("same base-unit quantity rejected: %v", err)
	}
	other := quantity
	other.Unit = "m"
	if _, err := fieldCopies(&quantity, &other); err == nil {
		t.Fatal("different dimension/unit accepted")
	}
	a := capir.InputField{Name: "owner", Type: "reference", Reference: &capir.InputRef{Target: "User"}}
	b := a
	b.Reference = &capir.InputRef{Target: "Company"}
	if _, err := fieldCopies(&a, &b); err == nil {
		t.Fatal("unrelated entity ids accepted")
	}
}

func TestDocumentFlowMissingMappingFails(t *testing.T) {
	l := &lowering{cap: &capir.Document{InputContract: &capir.InputContract{}}, byName: map[string]*capir.EntityInput{
		"SourceLine": {Entity: "SourceLine", Fields: []capir.InputField{{Name: "source", Type: "reference", Reference: &capir.InputRef{Target: "Source"}}}},
		"TargetLine": {Entity: "TargetLine", Fields: []capir.InputField{{Name: "target", Type: "reference", Reference: &capir.InputRef{Target: "Target"}}}},
	}}
	_, err := l.lineCopy(&capir.EntityInput{Entity: "Source"}, &capir.EntityInput{Entity: "Target"}, &capir.InputRelation{Name: "lines", Target: "SourceLine"}, &capir.InputRelation{Name: "lines", Target: "TargetLine"})
	if err == nil || !strings.Contains(err.Error(), "mapping") {
		t.Fatalf("missing mapping silently guessed: %v", err)
	}
}
