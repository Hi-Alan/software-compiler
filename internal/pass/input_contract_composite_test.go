package pass_test

import (
	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/pass"
	"testing"
)

func TestInputContractNumericVersionGate(t *testing.T) {
	for _, version := range []string{"0.3", "0.4"} {
		t.Run(version, func(t *testing.T) {
			doc := &bir.Document{Version: version, Entities: []bir.Entity{{Name: "Item", Fields: []bir.Field{{Name: "price", Type: "money", Currency: "CNY"}, {Name: "count", Type: "quantity", Unit: "cs"}, {Name: "ratio", Type: "decimal"}}}}}
			if version == "0.4" {
				doc.Currencies = []bir.Currency{{Code: "CNY", Scale: 2}}
				doc.Units = bir.UnitsTable{"count": {Standard: "ea", Members: []bir.UnitMember{{Unit: "ea", ToBase: 1, Scale: 0}, {Unit: "cs", ToBase: 12, Scale: 0}}}}
			}
			tables := bir.ValidateUnitTables(doc, func(code string, _ diagnostic.Severity, msg, loc string) { t.Fatalf("%s: %s %s", code, msg, loc) })
			fields := pass.BuildInputContract(doc, tables).Entities[0].Fields
			for i, f := range fields {
				want := "decimal"
				if version == "0.4" && i < 2 {
					want = "bigint"
				}
				if f.StorageType != want {
					t.Fatalf("%s storage=%s", f.Name, f.StorageType)
				}
				if want == "bigint" {
					factor := 100
					if i == 1 {
						factor = 12
					}
					if f.Numeric == nil || f.Numeric.ToBase != factor {
						t.Fatalf("%s factor lost: %+v", f.Name, f.Numeric)
					}
				} else if f.Numeric != nil {
					t.Fatalf("legacy/decimal narrowing: %s", f.Name)
				}
			}
		})
	}
}
