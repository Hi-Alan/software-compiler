package lower

import (
	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/projection"
	"github.com/Alan/SoftwareCompiler/internal/tir2"
	"gopkg.in/yaml.v3"
	"reflect"
	"strings"
	"testing"
)

// Round-trip the Kernel snapshot first: no BIR or in-memory unit table can
// rescue a missing conversion parameter once lowering consumes serialized IR.
func TestCompositeSnapshotRoundTrip(t *testing.T) {
	scale := 2
	in := capir.InputField{Name: "price", Type: "money", Required: true, Currency: "CNY", Scale: &scale, StorageType: "bigint", Numeric: &capir.NumericSpec{ToBase: 100, UnitScale: 2}}
	body, _ := yaml.Marshal(in)
	var f capir.InputField
	if err := yaml.Unmarshal(body, &f); err != nil {
		t.Fatal(err)
	}
	l := &lowering{}
	auth := &entityAuthz{}
	fields := l.storageFields(&f, auth)
	if len(fields) != 2 || fields[0].StorageType != "bigint" || fields[0].Numeric.ToBase != 100 || fields[1].ConstValue != "CNY" || !fields[1].System {
		t.Fatalf("storage: %+v", fields)
	}
	keys := responseKeys(&f)
	if len(keys) != 2 || keys[0].Type != "bigint" || keys[1].ConstValue != "CNY" {
		t.Fatalf("keys: %+v", keys)
	}
	rules := compositeConstraints(&f)
	if len(rules) != 2 || rules[0].Constraints[1].Kind != "numeric" || rules[0].Numeric.ToBase != 100 || rules[1].ConstValue != "CNY" {
		t.Fatalf("rules: %+v", rules)
	}
	// 0.3 has no unit table: exactly the old decimal contract, no narrowing.
	f.StorageType = "decimal"
	f.Numeric = nil
	if responseKeys(&f)[0].Type != "decimal" || compositeConstraints(&f)[0].Numeric != nil {
		t.Fatal("legacy decimal was integerized")
	}
	// Removing/replacing a declaration changes both storage and response.
	f.Currency = "JPY"
	if reflect.DeepEqual(keys, responseKeys(&f)) {
		t.Fatal("currency mutation invisible")
	}
}

func TestAddressExpansionAndAuthorization(t *testing.T) {
	f := capir.InputField{Name: "address", Type: "address", Required: true, SubFields: []capir.InputSubField{{Name: "line1", Required: true}, {Name: "line2"}, {Name: "city"}, {Name: "region"}, {Name: "postal_code"}, {Name: "country"}}}
	l := &lowering{}
	fields := l.storageFields(&f, &entityAuthz{})
	keys := responseKeys(&f)
	rules := compositeConstraints(&f)
	if len(fields) != 6 || len(keys) != 6 || len(rules) != 6 {
		t.Fatal("address shape incomplete")
	}
	for i := range fields {
		if fields[i].Name != keys[i].Name || fields[i].Name != rules[i].Field || fields[i].Origin != "address" || fields[i].Required != (i == 0) {
			t.Fatalf("subfield %d: %+v", i, fields[i])
		}
	}
	cap := &capir.Document{}
	ec := &capir.EntityCapabilities{Entity: "Place"}
	in := &capir.EntityInput{Fields: []capir.InputField{f}, FormFields: []string{"address"}}
	l.cap = cap
	// The DP entry mirrors the trim the test applies: the address key set is
	// cropped, so the DP's key list carries only the frame keys.
	dp := &projection.EntityProjection{
		ListKeys:    []string{"id", "created_at", "updated_at"},
		GetKeys:     []string{"id", "created_at", "updated_at"},
		AuthTrimmed: []string{"address"},
	}
	shape, err := l.readShape(ec, in, map[string]bool{"address": true}, &entityAuthz{}, dp)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range shape.ListKeys {
		if strings.HasPrefix(k.Name, "address_") {
			t.Fatal("authorization-cropped address leaked")
		}
	}
	f.WriteOnly = true
	fields = l.storageFields(&f, &entityAuthz{})
	for _, sf := range fields {
		if !sf.WriteOnly {
			t.Fatal("visibility lost in decomposition")
		}
	}
}

func TestCompositeRuntimeAuthorization(t *testing.T) {
	in := &capir.EntityInput{Fields: []capir.InputField{{Name: "price", Type: "money", Currency: "CNY"}, {Name: "address", Type: "address", SubFields: []capir.InputSubField{{Name: "line1"}, {Name: "country"}}}}}
	grants := []tir2.FieldAuthorization{{Field: "price", ReadableBy: []string{"finance"}}, {Field: "address", ReadableBy: []string{"finance"}}}
	expanded := expandedAuthorizations(in, grants)
	want := []string{"address_country", "address_line1", "price", "price_currency"}
	if len(expanded) != len(want) {
		t.Fatalf("grants: %+v", expanded)
	}
	for i, g := range expanded {
		if g.Field != want[i] || !reflect.DeepEqual(g.ReadableBy, []string{"finance"}) {
			t.Fatalf("grant lost: %+v", g)
		}
	}
}

func TestCompositeOptionalAndScaleZero(t *testing.T) {
	zero := 0
	f := capir.InputField{Name: "count", Type: "quantity", Unit: "ea", Scale: &zero, StorageType: "bigint", Numeric: &capir.NumericSpec{ToBase: 1, UnitScale: 0}}
	rules := compositeConstraints(&f)
	if len(rules[0].Constraints) != 1 || rules[0].Constraints[0].Kind != "numeric" || rules[0].Scale == nil || *rules[0].Scale != 0 {
		t.Fatal("scale zero or optional fact lost")
	}
	f.Type = "decimal"
	f.Numeric = nil
	f.StorageType = "decimal"
	if rules = compositeConstraints(&f); rules[0].Numeric != nil || rules[0].Scale != nil {
		t.Fatal("decimal must not narrow")
	}
	f = capir.InputField{Name: "a", Type: "address", SubFields: []capir.InputSubField{{Name: "line1"}, {Name: "city"}}}
	for _, r := range compositeConstraints(&f) {
		if len(r.Constraints) != 1 || r.Constraints[0].Kind != "string" || r.Constraints[0].Max != 255 {
			t.Fatal("optional address diverged from RFC0015")
		}
	}
}

func TestCompositeHiddenNeverLeaksExpandedKeys(t *testing.T) {
	for _, tier := range []string{"write_only", "sensitive", "cropped"} {
		t.Run(tier, func(t *testing.T) {
			f := capir.InputField{Name: "price", Type: "money", Currency: "CNY", StorageType: "decimal"}
			if tier == "write_only" {
				f.WriteOnly = true
			}
			if tier == "sensitive" {
				f.Sensitive = true
			}
			auth := &entityAuthz{Cropped: map[string]bool{}}
			if tier == "cropped" {
				auth.Cropped["price"] = true
			}
			l := &lowering{
				cap: &capir.Document{},
				dp: map[string]*projection.EntityProjection{
					"Item": {
						ListKeys:    []string{"id", "created_at", "updated_at"},
						GetKeys:     []string{"id", "created_at", "updated_at"},
						AuthTrimmed: []string{"price"},
					},
				},
			}
			entity, err := l.lowerEntity(&capir.EntityCapabilities{Entity: "Item"}, &capir.EntityInput{Fields: []capir.InputField{f}, FormFields: []string{"price"}}, auth)
			if err != nil {
				t.Fatal(err)
			}
			for _, set := range [][]tir2.ReadKey{entity.ReadShape.ListKeys, entity.ReadShape.GetKeys} {
				for _, k := range set {
					if strings.HasPrefix(k.Name, "price") {
						t.Fatalf("%s leaked %s", tier, k.Name)
					}
				}
			}
			if len(entity.Fields) != 5 {
				t.Fatal("hidden field must remain stored with satellite")
			}
		})
	}
}
