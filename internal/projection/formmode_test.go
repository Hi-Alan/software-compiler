package projection

import (
	"reflect"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	presentation "github.com/Alan/SoftwareCompiler/internal/prespec"
)

// This file is the R15 batch's reverse proof: a PS form view's `mode`
// (create|edit) decides whether the form is a consumer of the entity READ, so
// only `mode: edit` contributes to the L2 GetKeys aggregate.
//
// The owner's ruling being tested, in its two parts:
//
//  1. A create form and an edit form are different products, not one form with
//     two labels. An edit form PREFILLS from the entity GET; a create form
//     writes and reads nothing.
//  2. Therefore a create form's fields must not widen what the API returns.
//     "PS 决定 API 应该返回什么" — if no screen reads a field, the response
//     should not carry it.
//
// The rule is sc-mini's (internal/pass/wire_readshape.go: the `case
// capir.ViewForm:` branch skips every mode that is not `edit`, on the reading
// its own comment states — "Edit mode is what makes a form a consumer of the
// entity read (prefill)").
//
// ── Why the fixture is shaped the way it is ──────────────────────────────────
//
// The whole test is decided by ONE field: `note`. It is a plain declared field
// (not write_only, not sensitive, not cropped, not computed/enum/reference), so
// DeriveV2's WIDE baseline carries it. That is what makes the test falsifiable:
// if the mode gate stopped working, `note` would re-enter GetKeys through the
// form that declares it, and every exact-set assertion below would fail rather
// than quietly pass.
//
// The entity's FORM FIELDS deliberately do NOT include `note`. That matters
// twice over. It keeps the baseline wide (so a regression shows up as an extra
// key, not a missing one), and it means `note` in GetKeys can only have come
// from the PS form view that names it — which is precisely the claim under
// test. Naming it in a form is the only way it can arrive.
func modeFixture() *capir.Document {
	return &capir.Document{
		InputContract: &capir.InputContract{Entities: []capir.EntityInput{
			{
				Entity:     "Ledger",
				FormFields: []string{"code", "amount"},
				Fields: []capir.InputField{
					{Name: "code", Type: "string"},
					{Name: "amount", Type: "money"},
					{Name: "owner", Type: "string"},
					{Name: "note", Type: "string"},
				},
			},
		}},
		Entities: []capir.EntityCapabilities{{Entity: "Ledger", EmitSchema: true}},
	}
}

// ledgerKeys returns one entity's L2 key set, failing the test if absent.
func ledgerKeys(t *testing.T, dp *Projection, field string) []string {
	t.Helper()
	ep := dp.entity("Ledger")
	if ep == nil {
		t.Fatal("Ledger missing from L2")
	}
	switch field {
	case "list":
		return ep.ListKeys
	case "get":
		return ep.GetKeys
	}
	t.Fatalf("unknown key set %q", field)
	return nil
}

// assertKeys compares an exact key set.
//
// The EXACT set is the load-bearing part, for the reason stated in
// TestCreateFormExcludedFromGetKeys: a membership assertion cannot tell the
// narrow answer from the wide baseline, because the baseline is a superset of
// both. Only an exact comparison can.
func assertKeys(t *testing.T, label string, got, want []string) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%s\n got: %v\nwant: %v", label, got, want)
	}
}

// ── The two halves of the contrast ───────────────────────────────────────────

// ledgerEditSpec declares a form that PREFILLS: it names `note`, so the edit
// form reads it back.
func ledgerEditSpec() *presentation.Spec {
	return &presentation.Spec{Views: []presentation.View{
		{ID: "ledger.form.edit", Entity: "Ledger", Kind: "form", Mode: presentation.ModeEdit, Fields: []string{"note"}},
	}}
}

// ledgerCreateSpec is the SAME declaration with the one word changed. Keeping
// the grant identical is what makes this a controlled comparison: the only
// variable between the two runs is the mode, so any difference in GetKeys is
// attributable to the mode and to nothing else.
func ledgerCreateSpec() *presentation.Spec {
	return &presentation.Spec{Views: []presentation.View{
		{ID: "ledger.form.create", Entity: "Ledger", Kind: "form", Mode: presentation.ModeCreate, Fields: []string{"note"}},
	}}
}

// ledgerModeLessSpec is the edit form with `mode` omitted entirely — the shape
// of every form view already in the tree (examples/crm, the presentation.x6
// conformance input). It is the compatibility fixture: absent means edit, so
// this must produce byte-identical L2 to ledgerEditSpec.
func ledgerModeLessSpec() *presentation.Spec {
	return &presentation.Spec{Views: []presentation.View{
		{ID: "ledger.form.default", Entity: "Ledger", Kind: "form", Fields: []string{"note"}},
	}}
}

// ── The reverse proof ────────────────────────────────────────────────────────

// TestCreateFormExcludedFromGetKeys is the core case, and it is written so the
// PRE-FIX behavior (every form counts) FAILS it.
//
// The exact-set assertion is what carries the proof. Asserting only "note is
// present" would be satisfied by the wide baseline, which carries every
// declared field — so it could not distinguish "the create form's grant went
// in" from "nothing was granted and the fallback answered". The exact set can:
// the create run must be the baseline (id + the form fields + timestamps, with
// `note` absent), and the edit run must be the narrow grant (note present).
func TestCreateFormExcludedFromGetKeys(t *testing.T) {
	capDoc := modeFixture()

	// A create form contributes nothing to the entity read, so this entity has
	// NO GetKeys consumer and the no-consumer fallback answers — the same
	// fallback sc-mini states as "an endpoint no view consumes falls back to
	// the full model key set". That baseline is DeriveV2's own: id, the input
	// contract's form fields (code, amount + amount_currency), then the two
	// audit timestamps. `note` and `owner` are absent precisely because
	// nothing declared a screen that reads them.
	create, diags := DeriveV2FromPS(capDoc, ledgerCreateSpec())
	if len(diags) != 0 {
		t.Fatal(diags)
	}
	assertKeys(t, "create form must not widen the entity read (GetKeys falls back to the baseline, `note` absent)",
		ledgerKeys(t, create, "get"),
		[]string{"id", "code", "amount", "amount_currency", "created_at", "updated_at"})

	// The same declaration as an edit form DOES consume the read, so GetKeys is
	// the narrow grant: `note` plus the system carry, and NOT the baseline's
	// form fields — the edit form asked for one field and got that field.
	edit, diags := DeriveV2FromPS(capDoc, ledgerEditSpec())
	if len(diags) != 0 {
		t.Fatal(diags)
	}
	assertKeys(t, "edit form must consume the entity read (GetKeys is its own grant, `note` present)",
		ledgerKeys(t, edit, "get"),
		[]string{"id", "note", "created_at", "updated_at"})
}

// TestCreateAndEditFormsContrast is the same proof stated as a direct A/B on
// one field, so the attribution cannot be argued: the two specs differ in one
// token (`mode: edit` vs `mode: create`) and in the view id, and the same
// fixture carries the same grant. If `note` is in one GetKeys and not the
// other, the mode is the only thing that can have decided it.
func TestCreateAndEditFormsContrast(t *testing.T) {
	capDoc := modeFixture()

	create, diags := DeriveV2FromPS(capDoc, ledgerCreateSpec())
	if len(diags) != 0 {
		t.Fatal(diags)
	}
	edit, diags := DeriveV2FromPS(capDoc, ledgerEditSpec())
	if len(diags) != 0 {
		t.Fatal(diags)
	}

	inCreate := contains(ledgerKeys(t, create, "get"), "note")
	inEdit := contains(ledgerKeys(t, edit, "get"), "note")
	if inCreate {
		t.Error("create form's field reached GetKeys: a create form writes, it does not prefill")
	}
	if !inEdit {
		t.Error("edit form's field missing from GetKeys: an edit form prefills from the entity read")
	}
	if inCreate == inEdit {
		t.Errorf("mode had no effect on GetKeys (note in create=%v, in edit=%v): the gate is not wired", inCreate, inEdit)
	}
}

// TestModeLessFormBehavesAsEdit pins the compatibility half: a form view with
// no `mode` — the shape of every form view already in the tree — must produce
// EXACTLY the L2 an explicit `mode: edit` produces.
//
// This is the assertion that makes the absent-means-edit default a decision
// rather than a drift. It is here because the alternative (absent = create) is
// not a cosmetic choice: it would drop both in-tree PS fixtures out of GetKeys
// and change artifacts their authors never re-declared. It is asserted as
// DeepEqual on BOTH read contracts, not just GetKeys, so a future change that
// let the default leak into ListKeys would also be caught.
func TestModeLessFormBehavesAsEdit(t *testing.T) {
	capDoc := modeFixture()

	explicit, diags := DeriveV2FromPS(capDoc, ledgerEditSpec())
	if len(diags) != 0 {
		t.Fatal(diags)
	}
	modeLess, diags := DeriveV2FromPS(capDoc, ledgerModeLessSpec())
	if len(diags) != 0 {
		t.Fatal(diags)
	}

	assertKeys(t, "a mode-less form must produce exactly the `mode: edit` GetKeys",
		ledgerKeys(t, modeLess, "get"), ledgerKeys(t, explicit, "get"))
	assertKeys(t, "a mode-less form must produce exactly the `mode: edit` ListKeys",
		ledgerKeys(t, modeLess, "list"), ledgerKeys(t, explicit, "list"))
}

// TestCreateFormLeavesListKeysAlone guards the scope of the change. The gate
// is on the entity READ only: a form's fields never fed ListKeys through this
// path (only a list view or an api declaration does), so a create form must not
// move ListKeys either. If it ever does, the gate has leaked past GetKeys.
//
// The expected value is the baseline for both runs — no declaration here
// contributes any list key, so both fall back identically.
func TestCreateFormLeavesListKeysAlone(t *testing.T) {
	capDoc := modeFixture()
	want := []string{"id", "code", "amount", "amount_currency", "created_at", "updated_at"}

	create, diags := DeriveV2FromPS(capDoc, ledgerCreateSpec())
	if len(diags) != 0 {
		t.Fatal(diags)
	}
	assertKeys(t, "create form must leave ListKeys untouched", ledgerKeys(t, create, "list"), want)

	edit, diags := DeriveV2FromPS(capDoc, ledgerEditSpec())
	if len(diags) != 0 {
		t.Fatal(diags)
	}
	assertKeys(t, "edit form must leave ListKeys untouched", ledgerKeys(t, edit, "list"), want)
}

// TestApiDeclarationStillCountsWhenNoEditFormExists protects R14's ruling from
// this batch's change.
//
// R14 decided an api declaration grants into BOTH read contracts precisely so
// that an entity with no form consumer still gets a NARROW L2 rather than the
// wide baseline. This batch adds a second way for a form to stop counting
// (mode: create), and that new path must not reopen the hole R14 closed: an
// entity whose only read-side declaration is an api surface, alongside a
// create-only form, must stay narrow.
func TestApiDeclarationStillCountsWhenNoEditFormExists(t *testing.T) {
	capDoc := modeFixture()
	spec := &presentation.Spec{Views: []presentation.View{
		{ID: "ledger.form.create", Entity: "Ledger", Kind: "form", Mode: presentation.ModeCreate, Fields: []string{"note"}},
		{ID: "ledger.api.partner", Entity: "Ledger", Kind: "api", Columns: []presentation.ColSpec{{Name: "owner"}}},
	}}

	dp, diags := DeriveV2FromPS(capDoc, spec)
	if len(diags) != 0 {
		t.Fatal(diags)
	}
	// The api grant (owner) plus system carry. `note` is still absent: the
	// create form is not a read consumer, and the api declaration never named
	// it. A WIDE baseline here would mean the create form had widened the read
	// or the api grant had stopped counting — either way this exact set fails.
	assertKeys(t, "api grant must keep the read narrow with no edit form present",
		ledgerKeys(t, dp, "get"),
		[]string{"id", "owner", "created_at", "updated_at"})
}

// TestEditAndCreateFormsUnion pins that the gate filters CONTRIBUTIONS rather
// than replacing the aggregate. With both forms present, GetKeys is the union
// of what the edit form granted — the create form adds nothing, and the
// fallback does not apply because a consumer exists.
//
// This is the case that would break if the gate were implemented as "if any
// form is create, use the baseline" instead of "skip the create form's grant".
func TestEditAndCreateFormsUnion(t *testing.T) {
	capDoc := modeFixture()
	spec := &presentation.Spec{Views: []presentation.View{
		{ID: "ledger.form.create", Entity: "Ledger", Kind: "form", Mode: presentation.ModeCreate, Fields: []string{"owner"}},
		{ID: "ledger.form.edit", Entity: "Ledger", Kind: "form", Mode: presentation.ModeEdit, Fields: []string{"note"}},
	}}

	dp, diags := DeriveV2FromPS(capDoc, spec)
	if len(diags) != 0 {
		t.Fatal(diags)
	}
	// `owner` is named ONLY by the create form, so its absence is the direct
	// evidence that the create grant was skipped while the edit grant landed.
	assertKeys(t, "create form's grant must not join the edit form's union",
		ledgerKeys(t, dp, "get"),
		[]string{"id", "note", "created_at", "updated_at"})
}

// ── The mode predicate itself ────────────────────────────────────────────────

// TestPrefillsEntityPredicate pins the predicate both the L2 gate and any
// future reader share, including the two cases the aggregate never reaches but
// a caller might: a non-form view carrying a mode (schema-invalid, so it can
// only arrive from a hand-built spec) must still not prefill, because a list
// view reads the LIST endpoint and an api declaration is its own surface.
func TestPrefillsEntityPredicate(t *testing.T) {
	cases := []struct {
		name string
		view presentation.View
		want bool
	}{
		{"edit form prefills", presentation.View{Kind: "form", Mode: presentation.ModeEdit}, true},
		{"create form does not", presentation.View{Kind: "form", Mode: presentation.ModeCreate}, false},
		{"mode-less form defaults to edit", presentation.View{Kind: "form"}, true},
		{"list view never prefills", presentation.View{Kind: "list", Mode: presentation.ModeEdit}, false},
		{"api declaration never prefills", presentation.View{Kind: "api", Mode: presentation.ModeEdit}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.view.PrefillsEntity(); got != tc.want {
				t.Fatalf("PrefillsEntity() = %v, want %v", got, tc.want)
			}
		})
	}
}

func contains(keys []string, name string) bool {
	for _, k := range keys {
		if k == name {
			return true
		}
	}
	return false
}
