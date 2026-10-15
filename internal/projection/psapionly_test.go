package projection

import (
	"reflect"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	presentation "github.com/Alan/SoftwareCompiler/internal/prespec"
)

// This file is the R14 batch's reverse proof: an API-only declaration (PS
// `kind: api`) contributes its granted field set to L2, so an entity whose
// ONLY declaration is such a surface still gets a NARROW read contract rather
// than the no-consumer wide baseline.
//
// The owner's ruling being tested, in its three parts:
//
//  1. An API reserved for a third party is declared in the PS as a field grant
//     with no page.
//  2. Such a declaration is still RETAINED when nobody calls it — it is not
//     retired for lack of a consumer.
//  3. The field list lives in the PS, so the L2 the API returns is exactly that
//     list and not the input contract's whole field table.
//
// There is deliberately no audience marker anywhere on the declaration.
// "Internal vs external" is deployment configuration, not an artifact fact, so
// an api surface serves whoever authenticates against it through the same
// AuthorizationFromCapIR bridge every other declaration uses. A test that
// asserted an audience/visibility field would be asserting the opposite of the
// ruling.

// apiOnlyFixture is deliberately minimal and shaped to make the reverse proof
// falsifiable. Ledger is declared by ONE api view granting two of its four
// fields. audit_token is the discriminator: it is a plain declared field (NOT
// sensitive, NOT cropped), so the WIDE baseline carries it and the narrow
// answer must drop it. If the api declaration stopped counting, the key set
// would silently become the baseline and this file's central assertion would
// fail rather than quietly pass.
func apiOnlyFixture() *capir.Document {
	return &capir.Document{
		InputContract: &capir.InputContract{Entities: []capir.EntityInput{
			{Entity: "Ledger", FormFields: []string{"code", "owner", "amount", "note"}, Fields: []capir.InputField{
				{Name: "code", Type: "string"},
				{Name: "owner", Type: "string"},
				{Name: "amount", Type: "money"},
				{Name: "note", Type: "string"},
			}},
		}},
		Entities: []capir.EntityCapabilities{{Entity: "Ledger", EmitSchema: true}},
	}
}

func apiOnlySpec() *presentation.Spec {
	return &presentation.Spec{Views: []presentation.View{
		{ID: "ledger.api.thirdparty", Entity: "Ledger", Kind: "api", Columns: []presentation.ColSpec{
			{Name: "code"}, {Name: "owner"},
		}},
	}}
}

// TestAPIOnlyDeclarationNarrowsL2 is the core reverse proof, and it is written
// so the WIDE baseline answer FAILS it.
//
// The exact-set assertion is the load-bearing part. A membership-only
// assertion ("code is present") would be satisfied by the wide baseline too,
// which carries every field — so it could not tell narrow from wide at all.
// The exact set can.
func TestAPIOnlyDeclarationNarrowsL2(t *testing.T) {
	cap, ps := apiOnlyFixture(), apiOnlySpec()
	dp, diags := DeriveV2FromPS(cap, ps)
	if len(diags) != 0 {
		t.Fatal(diags)
	}
	led := dp.entity("Ledger")
	if led == nil {
		t.Fatal("Ledger missing from L2")
	}

	// Both read contracts are the declared grant plus the system carry (id +
	// the two audit timestamps, which every read carries regardless of what a
	// declaration names). `amount` is NOT here: the declaration did not grant
	// it, and money also carries its satellite currency key, so its absence
	// must take amount_currency with it.
	wantList := []string{"id", "code", "owner", "created_at", "updated_at"}
	if !reflect.DeepEqual(led.ListKeys, wantList) {
		t.Fatalf("Ledger ListKeys = %v, want the api declaration's grant %v", led.ListKeys, wantList)
	}
	wantGet := []string{"id", "code", "owner", "created_at", "updated_at"}
	if !reflect.DeepEqual(led.GetKeys, wantGet) {
		t.Fatalf("Ledger GetKeys = %v, want the api declaration's grant %v", led.GetKeys, wantGet)
	}

	// The un-granted fields must be absent from both. This is the assertion
	// that goes red if the declaration stops counting, and it is stated
	// per-field so the failure names the leaked field instead of printing two
	// key sets and leaving the reader to diff them.
	for _, banned := range []string{"amount", "amount_currency", "note"} {
		if containsKey(led.ListKeys, banned) {
			t.Fatalf("ListKeys carries un-granted field %q: %v", banned, led.ListKeys)
		}
		if containsKey(led.GetKeys, banned) {
			t.Fatalf("GetKeys carries un-granted field %q: %v", banned, led.GetKeys)
		}
	}

	// The falsifiability guard, in the same spirit as the one in
	// TestDeriveV2FromPSIsNarrow: the WIDE baseline on this very fixture
	// carries note and amount. If that ever stops being true, this file is no
	// longer able to distinguish narrow from wide and the tests above would be
	// passing for the wrong reason.
	wide, _ := DeriveV2(cap)
	for _, banned := range []string{"note", "amount"} {
		if !containsKey(wide.entity("Ledger").ListKeys, banned) {
			t.Fatalf("DeriveV2 no longer carries %q: the narrow/wide contrast this file rests on is gone", banned)
		}
	}
}

// TestAPIOnlyDeclarationBeatsTheNoConsumerFallback pins ruling 2's operational
// consequence. An entity whose only declaration is an api surface has a
// consumer, so it must NOT take the no-consumer wide-baseline fallback. If the
// api case were wired as "counts for list but not get" — or as "declares no
// page, therefore no consumer" — one of the two sets below would come back as
// the baseline and this fails.
func TestAPIOnlyDeclarationBeatsTheNoConsumerFallback(t *testing.T) {
	cap := apiOnlyFixture()
	dp, _ := DeriveV2FromPS(cap, apiOnlySpec())
	led := dp.entity("Ledger")
	base, _ := DeriveV2(cap)
	baseList := base.entity("Ledger").ListKeys

	if reflect.DeepEqual(led.ListKeys, baseList) {
		t.Fatalf("Ledger ListKeys = the wide baseline %v: the api declaration did not count", led.ListKeys)
	}
	if len(baseList) <= len(led.ListKeys) {
		t.Fatalf("baseline %v is not wider than the granted set %v — the contrast this test rests on is gone",
			baseList, led.ListKeys)
	}
}

// TestAPIOnlyDeclarationUnionsWithPages: an api grant ADDS to what the screens
// asked for and never subtracts from it. An entity with both a list view and an
// api declaration carries the union of the two, so adding an api surface can
// only widen the declared contract — it can never silently drop a field a page
// still needs. This is the property that lets api declarations be added to a
// working input without breaking its pages.
func TestAPIOnlyDeclarationUnionsWithPages(t *testing.T) {
	cap := apiOnlyFixture()
	ps := &presentation.Spec{Views: []presentation.View{
		{ID: "ledger.list", Entity: "Ledger", Kind: "list", Columns: []presentation.ColSpec{
			{Name: "code"},
		}},
		{ID: "ledger.api.thirdparty", Entity: "Ledger", Kind: "api", Columns: []presentation.ColSpec{
			{Name: "code"}, {Name: "owner"},
		}},
	}}
	dp, diags := DeriveV2FromPS(cap, ps)
	if len(diags) != 0 {
		t.Fatal(diags)
	}
	led := dp.entity("Ledger")
	// code from the list view, owner from the api declaration, note from
	// neither. If the api branch overwrote the list branch instead of unioning
	// with it, `code` would still be here by luck — so the discriminating
	// field is `note`, which must be absent in BOTH directions of the bug: it
	// is absent when only a union happens, and it is present if someone made
	// the api surface fall back to the baseline for want of a page.
	wantList := []string{"id", "code", "owner", "created_at", "updated_at"}
	if !reflect.DeepEqual(led.ListKeys, wantList) {
		t.Fatalf("Ledger ListKeys = %v, want the union of list view + api grant %v", led.ListKeys, wantList)
	}
	// GetKeys has no form view here, but the api declaration grants into both
	// read contracts precisely so that neither falls back to baseline. That is
	// the assertion: no form page exists, yet GetKeys is still narrow.
	if containsKey(led.GetKeys, "note") {
		t.Fatalf("GetKeys fell back to the baseline for want of a form view: %v", led.GetKeys)
	}
}

// TestAPIOnlyDeclarationStillCountsWhenUncalled is ruling 2 stated as a test:
// an API declaration nobody consumes is retained. The "no caller" is expressed
// the only way a compiler can honestly express it — nothing references the
// view id, and no page exists — and the assertion is that the grant survives
// anyway. A design that retired unreferenced API declarations would return the
// wide baseline here.
func TestAPIOnlyDeclarationStillCountsWhenUncalled(t *testing.T) {
	cap := apiOnlyFixture()
	ps := apiOnlySpec()
	dp, _ := DeriveV2FromPS(cap, ps)
	led := dp.entity("Ledger")
	if len(led.ListKeys) == 0 {
		t.Fatal("ListKeys is empty: the declaration was retired rather than retained")
	}
	if !containsKey(led.ListKeys, "code") || !containsKey(led.ListKeys, "owner") {
		t.Fatalf("the granted fields did not survive: %v", led.ListKeys)
	}
	// And the retention is NARROW retention, not "kept but widened".
	if containsKey(led.ListKeys, "note") {
		t.Fatalf("retaining the declaration also widened it: %v", led.ListKeys)
	}
}

// TestAPIOnlyDeclarationOverUnknownColumn: an api column naming a field the
// input contract does not declare must not be invented into a key. The api
// declaration goes through the same phantom-key guard as a list view — being a
// different kind of declaration must not make it a more forgiving one, or the
// new form becomes a hole in the rule the narrow derivation exists to enforce.
func TestAPIOnlyDeclarationOverUnknownColumn(t *testing.T) {
	ps := apiOnlySpec()
	ps.Views[0].Columns = append(ps.Views[0].Columns, presentation.ColSpec{Name: "phantom"})
	dp, _ := DeriveV2FromPS(apiOnlyFixture(), ps)
	led := dp.entity("Ledger")
	if containsKey(led.ListKeys, "phantom") {
		t.Fatalf("ListKeys invented a key for an undeclared api column: %v", led.ListKeys)
	}
	if containsKey(led.GetKeys, "phantom") {
		t.Fatalf("GetKeys invented a key for an undeclared api column: %v", led.GetKeys)
	}
}

// TestAPIOnlyDeclarationOverCroppedField: an api column naming a field the
// authorization crop refuses contributes nothing. The api surface goes through
// AuthorizationFromCapIR like every other declaration — the owner's ruling 4 is
// explicit that authorization is CapIR-driven, and this is where a new
// declaration form could most easily have become a way around it.
//
// `note` is readable by a role nobody's table declares, so no subject may read
// it and D2 crops it: the field must not reach the api surface's key set, and
// the trim must be recorded.
func TestAPIOnlyDeclarationOverCroppedField(t *testing.T) {
	cap := apiOnlyFixture()
	cap.Entities[0].FieldGrants = []capir.FieldGrant{{
		Field:      "note",
		Actions:    []string{"read"},
		ReadableBy: []string{"finance"},
	}}
	cap.Entities[0].Permissions = &capir.PermissionPolicy{Roles: []capir.RoleGrant{
		{Role: "sales", Actions: []capir.ActionGrant{{Action: "read"}}},
	}}
	ps := apiOnlySpec()
	ps.Views[0].Columns = append(ps.Views[0].Columns, presentation.ColSpec{Name: "note"})
	dp, _ := DeriveV2FromPS(cap, ps)
	led := dp.entity("Ledger")
	if containsKey(led.ListKeys, "note") || containsKey(led.GetKeys, "note") {
		t.Fatalf("a cropped field entered the api surface's key set: %v / %v", led.ListKeys, led.GetKeys)
	}
	if !containsKey(led.AuthTrimmed, "note") {
		t.Fatalf("AuthTrimmed = %v, want note trimmed", led.AuthTrimmed)
	}
	// The grant that WAS declared still made it: the crop removed one field,
	// not the declaration.
	if !containsKey(led.ListKeys, "code") {
		t.Fatalf("the api grant was dropped wholesale: %v", led.ListKeys)
	}
}
