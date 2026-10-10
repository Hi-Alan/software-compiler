package analytics_test

import (
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/analytics"
	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/capir"
)

// authzSnapshot builds a three-entity snapshot carrying every visibility rule
// the analysis track has to honour:
//
//   - Visit.remark    sensitive        → no subject may read it
//   - Visit.secret    write_only       → writable, never read back
//   - Visit.amount    readable_by finance → the per-subject case
//   - Visit.state     unrestricted     → everyone reads it
//   - Visit.unused_by_ui                  → authorized but no PS view consumes it
//
// The last one is the case that makes this test worth writing: it is the
// difference between the analysis track and a projection crop, and an
// implementation that reused the PS consumption set would silently drop it.
func authzSnapshot(t *testing.T) *analytics.Snapshot {
	t.Helper()

	biz := &bir.Document{
		Version: "0.2",
		App:     bir.App{Name: "crm", Title: "CRM"},
		Entities: []bir.Entity{
			{
				Name:  "Visit",
				Label: "拜访",
				Fields: []bir.Field{
					{Name: "status", Type: "enum", Values: []string{"planned", "done"}},
					{Name: "amount", Type: "integer"},
					{Name: "remark", Type: "string", Sensitive: true},
					{Name: "secret", Type: "string", WriteOnly: true},
					{Name: "unused_by_ui", Type: "integer"},
					{Name: "customer", Type: "reference", Target: "Customer"},
					{Name: "visited_on", Type: "date"},
				},
			},
		},
	}

	capDoc := &capir.Document{
		Version: "0.2",
		App:     capir.AppMeta{Name: "crm", Title: "CRM"},
		Entities: []capir.EntityCapabilities{
			{
				Entity: "Visit",
				Permissions: &capir.PermissionPolicy{
					Roles: []capir.RoleGrant{
						{Role: "finance", Actions: []capir.ActionGrant{{Action: "read", Scope: "standard"}}},
						{Role: "sales", Actions: []capir.ActionGrant{{Action: "read", Scope: "standard"}}},
					},
				},
				FieldGrants: []capir.FieldGrant{
					{Field: "amount", ReadableBy: []string{"finance"}},
				},
			},
		},
		InputContract: &capir.InputContract{
			Entities: []capir.EntityInput{
				{
					Entity:      "Visit",
					ListColumns: []string{"status"},
					FormFields:  []string{"status"},
					Fields:      inputFields(),
				},
			},
		},
	}
	return analytics.NewSnapshot(biz, capDoc)
}

func inputFields() []capir.InputField {
	return []capir.InputField{
		{Name: "status", Type: "enum", Values: []string{"planned", "done"}},
		{Name: "amount", Type: "integer"},
		{Name: "remark", Type: "string", Sensitive: true},
		{Name: "secret", Type: "string", WriteOnly: true},
		{Name: "unused_by_ui", Type: "integer"},
		{Name: "customer", Type: "reference", Reference: &capir.InputRef{Target: "Customer"}},
		{Name: "visited_on", Type: "date"},
	}
}

// TestSensitiveAndWriteOnlyRejectedForEverySubject is the core safety property:
// the two visibility tiers are type-level facts, so no role grant can re-open
// them. The table walks every subject in the role table to make that explicit.
func TestSensitiveAndWriteOnlyRejectedForEverySubject(t *testing.T) {
	snap := authzSnapshot(t)
	for _, subject := range []string{"finance", "sales", "admin", ""} {
		_, rejections := snap.QueryableFields("Visit", subject)
		reasons := map[string]analytics.FieldVisibility{}
		for _, r := range rejections {
			reasons[r.Field] = r.Reason
		}
		if got := reasons["remark"]; got != analytics.HiddenSensitive {
			t.Errorf("subject %q: Visit.remark reason = %v, want sensitive", subject, got)
		}
		if got := reasons["secret"]; got != analytics.HiddenWriteOnly {
			t.Errorf("subject %q: Visit.secret reason = %v, want write_only", subject, got)
		}
	}
}

// TestRoleScopedFieldProducesDifferentResultsPerSubject is the "same query, two
// subjects, different authorization" acceptance property. It asserts on both
// directions, because a filter that rejected everyone would pass a
// presence-only check.
func TestRoleScopedFieldProducesDifferentResultsPerSubject(t *testing.T) {
	snap := authzSnapshot(t)

	finance, financeRej := snap.QueryableFields("Visit", "finance")
	if _, ok := finance["amount"]; !ok {
		t.Errorf("finance must read Visit.amount (it is the granted role); rejections=%v", names(financeRej))
	}

	sales, salesRej := snap.QueryableFields("Visit", "sales")
	if _, ok := sales["amount"]; ok {
		t.Error("sales must NOT read Visit.amount: readable_by is [finance]")
	}
	var found bool
	for _, r := range salesRej {
		if r.Field == "amount" && r.Reason == analytics.HiddenNoRole {
			found = true
		}
	}
	if !found {
		t.Errorf("sales rejection for amount missing or mislabelled: %v", names(salesRej))
	}
}

// TestAuthorizedFieldWithNoPSConsumptionStaysQueryable is the property that
// keeps the analysis track independent of the presentation surface. Nothing in
// the fixture's input contract lists `unused_by_ui` as a list column or form
// field, so an implementation that cropped to PS consumption would drop it.
func TestAuthorizedFieldWithNoPSConsumptionStaysQueryable(t *testing.T) {
	snap := authzSnapshot(t)
	for _, subject := range []string{"finance", "sales"} {
		allowed, rejections := snap.QueryableFields("Visit", subject)
		if _, ok := allowed["unused_by_ui"]; !ok {
			t.Errorf("subject %q: Visit.unused_by_ui must stay queryable — authorization is the only "+
				"criterion, PS consumption is not (rejections: %v)", subject, names(rejections))
		}
	}
}

// TestUnrestrictedFieldIsQueryable guards the fail-closed direction: an
// implementation that rejected everything would satisfy every rejection
// assertion above.
func TestUnrestrictedFieldIsQueryable(t *testing.T) {
	snap := authzSnapshot(t)
	for _, subject := range []string{"finance", "sales"} {
		allowed, _ := snap.QueryableFields("Visit", subject)
		if _, ok := allowed["status"]; !ok {
			t.Errorf("subject %q: unrestricted Visit.status must be queryable", subject)
		}
		if _, ok := allowed["customer"]; !ok {
			t.Errorf("subject %q: unrestricted Visit.customer must be queryable", subject)
		}
	}
}

// TestFieldVisibilityOfAgreesWithQueryableFields pins the single-field accessor
// to the bulk one. Two implementations of the same rule is exactly the drift
// this package is trying to avoid, so the test asserts they cannot diverge.
func TestFieldVisibilityOfAgreesWithQueryableFields(t *testing.T) {
	snap := authzSnapshot(t)
	for _, subject := range []string{"finance", "sales"} {
		allowed, rejections := snap.QueryableFields("Visit", subject)
		reasons := map[string]analytics.FieldVisibility{}
		for _, r := range rejections {
			reasons[r.Field] = r.Reason
		}
		for _, name := range []string{"status", "amount", "remark", "secret", "unused_by_ui", "no_such"} {
			vis, detail := snap.FieldVisibilityOf("Visit", name, subject)
			_, inAllowed := allowed[name]
			if inAllowed && vis != analytics.Visible {
				t.Errorf("%s.%s/%s: field is in the allowed set but visibility says %v",
					"Visit", name, subject, vis)
			}
			if !inAllowed && vis == analytics.Visible {
				t.Errorf("%s.%s/%s: field is rejected but visibility says Visible",
					"Visit", name, subject)
			}
			if !inAllowed && detail == "" {
				t.Errorf("%s.%s/%s: a rejected field must carry a reason", "Visit", name, subject)
			}
			if want, ok := reasons[name]; ok && want != vis {
				t.Errorf("%s.%s/%s: bulk reason %v != single-field reason %v",
					"Visit", name, subject, want, vis)
			}
		}
	}
}

// TestRejectionDetailNamesTheSubject guards the diagnostic payload: a rejection
// that does not say which subject was refused produces a message the author
// cannot act on.
func TestRejectionDetailNamesTheSubject(t *testing.T) {
	snap := authzSnapshot(t)
	_, rejections := snap.QueryableFields("Visit", "sales")
	for _, r := range rejections {
		if r.Field == "amount" && !strings.Contains(r.Detail, "sales") {
			t.Errorf("rejection detail must name the refused subject, got %q", r.Detail)
		}
	}
}

// TestVisibilityTokensAreDistinct keeps the stable token mapping total and
// injective, so a catalog and a diagnostic can never quote the same token for
// two different rules.
func TestVisibilityTokensAreDistinct(t *testing.T) {
	tokens := map[string]analytics.FieldVisibility{}
	for _, v := range []analytics.FieldVisibility{
		analytics.Visible,
		analytics.HiddenSensitive,
		analytics.HiddenWriteOnly,
		analytics.HiddenNoRole,
		analytics.HiddenUnknownField,
	} {
		tok := v.String()
		if prev, dup := tokens[tok]; dup {
			t.Errorf("token %q maps to both %v and %v", tok, prev, v)
		}
		tokens[tok] = v
	}
}

// TestFieldTypeJudgements pins the three type predicates the lowering uses to
// gate aggs, dimensions, and buckets. They are table-driven because each is a
// closed-set judgment whose failure mode is a wrong query rather than a crash.
func TestFieldTypeJudgements(t *testing.T) {
	cases := []struct {
		field     analytics.FieldView
		temporal  bool
		groupable bool
		numeric   bool
		viaOK     bool
	}{
		{analytics.FieldView{Type: "date"}, true, false, false, true},
		{analytics.FieldView{Type: "datetime"}, true, false, false, true},
		{analytics.FieldView{Type: "enum"}, false, true, false, true},
		{analytics.FieldView{Type: "boolean"}, false, true, false, true},
		{analytics.FieldView{Type: "integer"}, false, false, true, false},
		{analytics.FieldView{Type: "decimal"}, false, false, true, false},
		{analytics.FieldView{Type: "money"}, false, false, true, false},
		{analytics.FieldView{Type: "quantity"}, false, false, true, false},
		{analytics.FieldView{Type: "string"}, false, false, false, true},
		{analytics.FieldView{Type: "reference"}, false, false, false, true},
	}
	for _, c := range cases {
		if got := c.field.IsTemporal(); got != c.temporal {
			t.Errorf("%s: IsTemporal = %v, want %v", c.field.Type, got, c.temporal)
		}
		if got := c.field.IsGroupable(); got != c.groupable {
			t.Errorf("%s: IsGroupable = %v, want %v", c.field.Type, got, c.groupable)
		}
		if got := c.field.IsNumeric(); got != c.numeric {
			t.Errorf("%s: IsNumeric = %v, want %v", c.field.Type, got, c.numeric)
		}
		if got := c.field.IsViaGroupable(); got != c.viaOK {
			t.Errorf("%s: IsViaGroupable = %v, want %v", c.field.Type, got, c.viaOK)
		}
	}
}

func names(rs []analytics.Rejection) []string {
	out := make([]string, 0, len(rs))
	for _, r := range rs {
		out = append(out, r.Field+":"+r.Reason.String())
	}
	return out
}
