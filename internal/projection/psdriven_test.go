package projection

import (
	"reflect"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	presentation "github.com/Alan/SoftwareCompiler/internal/prespec"
)

// psDrivenFixture is a three-entity input chosen so the narrow derivation has
// something to be narrow about:
//
//   - Customer: a list view over two fields and a form over two others, while
//     the input contract declares four more. internal_note is the discriminator:
//     it is in the contract's form fields (so the WIDE baseline carries it) and
//     no view declares it (so the narrow set must drop it). audit_token is the
//     visibility-tier case: sensitive, trimmed before any key is derived.
//   - Contact: consumed only through a form, and its form consumes a reference
//     to Customer, so Customer's list endpoint must keep the catalogue lookup
//     keys (Customer has a display + sentinel field).
//   - Vendor: no view at all — the no-consumer fallback case.
func psDrivenFixture() *capir.Document {
	return &capir.Document{
		InputContract: &capir.InputContract{Entities: []capir.EntityInput{
			{Entity: "Customer", FormFields: []string{"name", "phone", "tier", "internal_note"}, Fields: []capir.InputField{
				{Name: "name", Type: "string"},
				{Name: "phone", Type: "string"},
				{Name: "tier", Type: "enum", Values: []string{"gold", "silver"}},
				{Name: "internal_note", Type: "string"},
				{Name: "audit_token", Type: "string", Sensitive: true},
			}},
			{Entity: "Contact", FormFields: []string{"name", "customer"}, Fields: []capir.InputField{
				{Name: "name", Type: "string"},
				{Name: "email", Type: "string"},
				{Name: "customer", Type: "reference", Reference: &capir.InputRef{Target: "Customer"}},
			}},
			{Entity: "Vendor", FormFields: []string{"title"}, Fields: []capir.InputField{
				{Name: "title", Type: "string"},
				{Name: "region", Type: "string"},
			}},
		}},
		Entities: []capir.EntityCapabilities{
			{Entity: "Customer", EmitSchema: true, CatalogRole: "lookup_catalog",
				DisplayField: "name", SentinelField: "is_sentinel"},
			{Entity: "Contact", EmitSchema: true},
			{Entity: "Vendor", EmitSchema: true},
		},
	}
}

func psDrivenSpec() *presentation.Spec {
	return &presentation.Spec{Views: []presentation.View{
		{ID: "customer.list", Entity: "Customer", Kind: "list", Columns: []presentation.ColSpec{
			{Name: "name"}, {Name: "tier"},
		}},
		{ID: "customer.form", Entity: "Customer", Kind: "form", Fields: []string{"name", "phone"}},
		{ID: "contact.form", Entity: "Contact", Kind: "form", Fields: []string{"name", "customer"}},
	}}
}

// TestDeriveV2FromPSIsNarrow is the batch's core assertion: a view set that
// declares a subset yields a key set that IS that subset.
//
// It is written so the wide-baseline answer fails it. DeriveV2 on this fixture
// gives Customer [audit-free full form baseline]: internal_note rides the
// managed-field pass and every FormFields entry is carried. If this test ever
// passes against a baseline-derived projection, it is no longer measuring
// narrowness.
func TestDeriveV2FromPSIsNarrow(t *testing.T) {
	cap, ps := psDrivenFixture(), psDrivenSpec()
	dp, diags := DeriveV2FromPS(cap, ps)
	if len(diags) != 0 {
		t.Fatal(diags)
	}
	cust := dp.entity("Customer")
	if cust == nil {
		t.Fatal("Customer missing from L2")
	}
	// sc-mini's rule, read off the source: a LIST view's RowFields join
	// ListKeys and a FORM view's InputFields join GetKeys. The two sets are
	// built from different views — a same-entity form contributes to GetKeys
	// only (wire_readshape.go:94-113). So Customer's list endpoint carries the
	// list view's name+tier, NOT the form's phone.
	want := []string{"id", "name", "tier", "created_at", "updated_at"}
	if !reflect.DeepEqual(cust.ListKeys, want) {
		t.Fatalf("Customer ListKeys = %v, want %v", cust.ListKeys, want)
	}
	wantGet := []string{"id", "name", "phone", "created_at", "updated_at"}
	if !reflect.DeepEqual(cust.GetKeys, wantGet) {
		t.Fatalf("Customer GetKeys = %v, want %v", cust.GetKeys, wantGet)
	}
	// The whole point: two declared-but-unviewed fields stay out.
	for _, banned := range []string{"internal_note", "audit_token"} {
		if containsKey(cust.ListKeys, banned) {
			t.Fatalf("ListKeys carries undeclared field %q: %v", banned, cust.ListKeys)
		}
	}
	if !reflect.DeepEqual(cust.AuthTrimmed, []string{"audit_token"}) {
		t.Fatalf("AuthTrimmed = %v, want [audit_token]", cust.AuthTrimmed)
	}

	// The negative control that makes this test falsifiable: the WIDE baseline
	// on the same fixture does carry internal_note. If a future change made the
	// baseline narrow too, this guard would start failing and would need
	// re-examining — it exists so "the test passes" cannot be satisfied by
	// narrowing DeriveV2 instead.
	wide, _ := DeriveV2(cap)
	if !containsKey(wide.entity("Customer").ListKeys, "internal_note") {
		t.Fatal("DeriveV2 no longer carries internal_note: the narrow/wide contrast this test " +
			"rests on is gone, so TestDeriveV2FromPSIsNarrow can no longer distinguish them")
	}
}

// TestDeriveV2FromPSSplitsListAndGet asserts the two endpoints get two
// different key sets — the rule S1's GetKeys ≡ ListKeys invariant was holding
// open for. Contact is the case: its form declares name+customer, so GetKeys
// is those, while ListKeys has no consumer and falls back to the baseline.
func TestDeriveV2FromPSSplitsListAndGet(t *testing.T) {
	dp, _ := DeriveV2FromPS(psDrivenFixture(), psDrivenSpec())
	c := dp.entity("Contact")
	if c == nil {
		t.Fatal("Contact missing from L2")
	}
	wantGet := []string{"id", "customer", "name", "created_at", "updated_at"}
	if !reflect.DeepEqual(c.GetKeys, wantGet) {
		t.Fatalf("Contact GetKeys = %v, want %v", c.GetKeys, wantGet)
	}
	// No list view consumes Contact ⇒ the list endpoint keeps the baseline
	// shape rather than collapsing. That is the one place the two sets are
	// allowed to differ for a reason other than view declarations.
	if containsKey(c.GetKeys, "email") {
		t.Fatalf("Contact GetKeys carries undeclared email: %v", c.GetKeys)
	}
	base, _ := DeriveV2(psDrivenFixture())
	wantList := base.entity("Contact").ListKeys
	if !reflect.DeepEqual(c.ListKeys, wantList) {
		t.Fatalf("Contact ListKeys = %v, want the no-consumer fallback %v", c.ListKeys, wantList)
	}
}

// TestDeriveV2FromPSLookupKeysJoinList pins the cross-entity rule: contact.form
// consumes a reference to Customer, so Customer's list endpoint must carry the
// keys that select control reads — id, display (name), sentinel.
func TestDeriveV2FromPSLookupKeysJoinList(t *testing.T) {
	cap := psDrivenFixture()
	// Drop Customer's own list view: without it, only the lookup contributes.
	ps := psDrivenSpec()
	ps.Views = ps.Views[1:]
	dp, _ := DeriveV2FromPS(cap, ps)
	cust := dp.entity("Customer")
	if cust == nil {
		t.Fatal("Customer missing from L2")
	}
	// The lookup contributes EXACTLY the catalogue's lookup keys — id, the
	// display field, the sentinel — plus the system carry. Asserting the exact
	// set rather than membership is deliberate: this is the assertion that goes
	// red when the cross-entity rule is removed, and a membership-only
	// assertion would go red on the fallback baseline instead, which reports
	// "phone leaked" and reads as a narrowness bug rather than a missing rule.
	want := []string{"id", "name", "created_at", "updated_at"}
	if !reflect.DeepEqual(cust.ListKeys, want) {
		t.Fatalf("Customer ListKeys = %v, want the lookup key set %v (contact.form's reference is the only consumer)",
			cust.ListKeys, want)
	}
}

// TestDeriveV2FromPSPreservesDeriveV2 is the "did this file change anything
// else" guard: the no-PS baseline must be byte-identical before and after this
// batch, because DeriveV2FromPS is an ADDITION and DeriveV2 is still the
// fallback the no-PS pipeline calls.
func TestDeriveV2FromPSPreservesDeriveV2(t *testing.T) {
	cap := psDrivenFixture()
	base, _ := DeriveV2(cap)
	// An empty spec declares no view ⇒ every endpoint falls back, so the PS
	// path must reproduce the baseline exactly.
	dp, diags := DeriveV2FromPS(cap, &presentation.Spec{})
	if len(diags) != 0 {
		t.Fatal(diags)
	}
	if len(dp.Entities) != len(base.Entities) {
		t.Fatalf("entities = %d, want %d", len(dp.Entities), len(base.Entities))
	}
	for i := range base.Entities {
		want, got := base.Entities[i], dp.Entities[i]
		if want.Entity != got.Entity {
			t.Fatalf("entity[%d] = %q, want %q", i, got.Entity, want.Entity)
		}
		if !reflect.DeepEqual(want.ListKeys, got.ListKeys) {
			t.Fatalf("%s ListKeys = %v, want baseline %v", got.Entity, got.ListKeys, want.ListKeys)
		}
		if !reflect.DeepEqual(want.GetKeys, got.GetKeys) {
			t.Fatalf("%s GetKeys = %v, want baseline %v", got.Entity, got.GetKeys, want.GetKeys)
		}
		if !reflect.DeepEqual(want.AuthTrimmed, got.AuthTrimmed) {
			t.Fatalf("%s AuthTrimmed = %v, want baseline %v", got.Entity, got.AuthTrimmed, want.AuthTrimmed)
		}
	}
}

// TestDeriveV2FromPSNilSpecFallsBack: a nil spec is the no-PS input, and must
// not panic into an empty key set.
func TestDeriveV2FromPSNilSpecFallsBack(t *testing.T) {
	cap := psDrivenFixture()
	base, _ := DeriveV2(cap)
	dp, diags := DeriveV2FromPS(cap, nil)
	if len(diags) != 0 {
		t.Fatal(diags)
	}
	for i := range base.Entities {
		if !reflect.DeepEqual(base.Entities[i].ListKeys, dp.Entities[i].ListKeys) {
			t.Fatalf("%s ListKeys = %v, want baseline %v",
				dp.Entities[i].Entity, dp.Entities[i].ListKeys, base.Entities[i].ListKeys)
		}
	}
}

// TestDeriveV2FromPSOmitsUndeclaredColumn: a view column naming a field the
// input contract does not declare must not be invented into a key.
func TestDeriveV2FromPSOmitsUndeclaredColumn(t *testing.T) {
	ps := psDrivenSpec()
	ps.Views[0].Columns = append(ps.Views[0].Columns, presentation.ColSpec{Name: "phantom"})
	dp, _ := DeriveV2FromPS(psDrivenFixture(), ps)
	if containsKey(dp.entity("Customer").ListKeys, "phantom") {
		t.Fatalf("ListKeys invented a key for an undeclared column: %v", dp.entity("Customer").ListKeys)
	}
}

func containsKey(keys []string, name string) bool {
	for _, k := range keys {
		if k == name {
			return true
		}
	}
	return false
}
