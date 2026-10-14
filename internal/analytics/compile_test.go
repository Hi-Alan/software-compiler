package analytics_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/analytics"
	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/capir"
)

// compileFor decodes a spec against the shared authorization fixture and
// compiles it for one subject.
func compileFor(t *testing.T, spec, subject string) *analytics.CompileResult {
	t.Helper()
	doc, diags := analytics.Decode([]byte(spec), "analysis.yaml")
	if len(diags) != 0 {
		t.Fatalf("spec did not decode: %v", diags)
	}
	return analytics.Compile(doc, authzSnapshot(t), subject)
}

func rejectionFor(res *analytics.CompileResult, field string) (analytics.Rejection, bool) {
	for _, r := range res.Rejected {
		if r.Field == field {
			return r, true
		}
	}
	return analytics.Rejection{}, false
}

// TestSensitiveFieldInFilterIsRefused is the negative half of the visibility
// story at the query level. The field does not appear in a measure's aggregate
// or a dimension — it only appears inside a scope filter, which is exactly the
// shape a leak takes: the returned count looks innocuous while having counted
// rows selected by a secret nobody may see.
func TestSensitiveFieldInFilterIsRefused(t *testing.T) {
	spec := `version: "0.1"
app: crm
queries:
  - id: leak_remark
    entity: Visit
    measures:
      - name: n
        agg: count
        filter: [{field: remark, op: is_not_empty}]
`
	for _, subject := range []string{"finance", "sales"} {
		res := compileFor(t, spec, subject)
		r, ok := rejectionFor(res, "remark")
		if !ok {
			t.Fatalf("subject %q: Visit.remark must be refused; rejected=%v", subject, res.Rejected)
		}
		if r.Reason != analytics.HiddenSensitive {
			t.Errorf("subject %q: reason = %v, want sensitive", subject, r.Reason)
		}
		if !res.Failed() {
			t.Errorf("subject %q: a refusal must fail the compile", subject)
		}
	}
}

// TestWriteOnlyFieldInFilterIsRefused covers the write_only tier at query level.
func TestWriteOnlyFieldInFilterIsRefused(t *testing.T) {
	spec := `version: "0.1"
app: crm
queries:
  - id: leak_token
    entity: Visit
    measures:
      - name: n
        agg: count
        filter: [{field: secret, op: is_not_empty}]
`
	res := compileFor(t, spec, "finance")
	r, ok := rejectionFor(res, "secret")
	if !ok {
		t.Fatalf("Visit.secret must be refused; rejected=%v", res.Rejected)
	}
	if r.Reason != analytics.HiddenWriteOnly {
		t.Errorf("reason = %v, want write_only", r.Reason)
	}
}

// TestUnauthorizedRoleFieldIsRefusedPerSubject is the finance/sales divergence
// at query level: the same spec is legal for finance and refused for sales.
func TestUnauthorizedRoleFieldIsRefusedPerSubject(t *testing.T) {
	spec := `version: "0.1"
app: crm
queries:
  - id: total_amount
    entity: Visit
    measures:
      - {name: total, agg: sum, field: amount}
`
	finance := compileFor(t, spec, "finance")
	if finance.Failed() {
		t.Errorf("finance must be allowed to sum Visit.amount; rejected=%v", finance.Rejected)
	}
	sales := compileFor(t, spec, "sales")
	r, ok := rejectionFor(sales, "amount")
	if !ok {
		t.Fatalf("sales must be refused Visit.amount; rejected=%v", sales.Rejected)
	}
	if r.Reason != analytics.HiddenNoRole {
		t.Errorf("reason = %v, want unauthorized_role", r.Reason)
	}
	if !sales.Failed() {
		t.Error("a refusal must fail the compile")
	}
}

// TestAuthorizedFieldWithNoPSConsumptionCompiles is the positive half of the
// dependency-direction property: a field no view consumes still lowers.
func TestAuthorizedFieldWithNoPSConsumptionCompiles(t *testing.T) {
	spec := `version: "0.1"
app: crm
queries:
  - id: unused
    entity: Visit
    measures:
      - {name: total, agg: sum, field: unused_by_ui}
`
	for _, subject := range []string{"finance", "sales"} {
		res := compileFor(t, spec, subject)
		if res.Failed() {
			t.Errorf("subject %q: an authorized field must lower even with no PS consumer; rejected=%v",
				subject, res.Rejected)
		}
		if len(res.IR.Queries) != 1 {
			t.Fatalf("subject %q: want 1 compiled query, got %d", subject, len(res.IR.Queries))
		}
		if len(res.IR.Queries[0].Measure) != 1 {
			t.Errorf("subject %q: the measure must survive compilation", subject)
		}
	}
}

// TestGrantListRecordsTheAuthorizationBasis is the audit property: the compiled
// query must state *why* each field was allowed, not merely that it was.
func TestGrantListRecordsTheAuthorizationBasis(t *testing.T) {
	spec := `version: "0.1"
app: crm
queries:
  - id: by_state
    entity: Visit
    dimensions: [{field: status}]
    measures:
      - {name: total, agg: sum, field: amount}
`
	res := compileFor(t, spec, "finance")
	basis := map[string]string{}
	for _, g := range res.IR.Queries[0].Fields {
		basis[g.Field] = g.Basis
	}
	if got := basis["amount"]; got != "role:finance" {
		t.Errorf("amount basis = %q, want role:finance (it is granted by readable_by)", got)
	}
	if got := basis["status"]; got != "unrestricted" {
		t.Errorf("status basis = %q, want unrestricted", got)
	}
	// A field the query never consumes must not appear in the grant list —
	// otherwise the list is a table dump and proves nothing about the query.
	if _, ok := basis["remark"]; ok {
		t.Error("grant list must only carry fields the query consumes")
	}
}

// TestFailedIsNotMerelyDiagnosticDriven guards the gate that keeps this honest:
// with no analytics diagnostic code registered, `Failed` must still be true on a
// refusal. An implementation that only reported through Diagnostics would be
// green on exactly the inputs authorization exists to catch.
func TestFailedIsNotMerelyDiagnosticDriven(t *testing.T) {
	spec := `version: "0.1"
app: crm
queries:
  - id: leak
    entity: Visit
    measures:
      - {name: n, agg: count, filter: [{field: remark, op: is_not_empty}]}
`
	res := compileFor(t, spec, "sales")
	if len(res.Diagnostics) != 0 {
		t.Errorf("no registered analytics code exists yet, so Diagnostics should be empty; got %v",
			res.Diagnostics)
	}
	if !res.Failed() {
		t.Error("Failed() must be true from the rejection list alone")
	}
}

// TestCompileIsByteDeterministic is the determinism acceptance property at the
// output level: the same spec and subject must serialize identically twice.
func TestCompileIsByteDeterministic(t *testing.T) {
	spec := `version: "0.1"
app: crm
queries:
  - id: b
    entity: Visit
    measures: [{name: m2, agg: count, filter: [{field: secret, op: is_not_empty}]}]
  - id: a
    entity: Visit
    measures: [{name: m1, agg: count, field: amount}]
`
	first, _ := json.Marshal(compileFor(t, spec, "sales").IR)
	second, _ := json.Marshal(compileFor(t, spec, "sales").IR)
	if string(first) != string(second) {
		t.Errorf("two compiles differ:\n%s\n%s", first, second)
	}
	// And the rejection list is sorted, so the message order does not depend on
	// query declaration order.
	res := compileFor(t, spec, "sales")
	if len(res.Rejected) == 0 {
		t.Fatal("want the secret filter refused for sales")
	}
	for i := 1; i < len(res.Rejected); i++ {
		if res.Rejected[i-1].Field > res.Rejected[i].Field {
			t.Errorf("rejections are not sorted: %v", res.Rejected)
		}
	}
}

// TestUnknownEntityIsRefusedNotSilentlyDropped keeps an unresolvable query from
// disappearing: a compile that quietly omitted it would emit a catalog missing
// a query the author declared.
func TestUnknownEntityIsRefusedNotSilentlyDropped(t *testing.T) {
	spec := `version: "0.1"
app: crm
queries:
  - {id: q, entity: NoSuch, measures: [{name: n, agg: count}]}
`
	res := compileFor(t, spec, "finance")
	if len(res.Rejected) == 0 {
		t.Fatal("an undeclared entity must produce a rejection")
	}
	if !strings.Contains(res.Rejected[0].Detail, "NoSuch") {
		t.Errorf("rejection detail must name the entity, got %q", res.Rejected[0].Detail)
	}
	if !res.Failed() {
		t.Error("an undeclared entity must fail the compile")
	}
}

// TestWindowKindDefaultIsNormalizedOnce keeps the "empty kind means calendar"
// default from being re-derived by every consumer.
func TestWindowKindDefaultIsNormalizedOnce(t *testing.T) {
	spec := `version: "0.1"
app: crm
queries:
  - {id: q, entity: Visit, window: {period: month}, measures: [{name: n, agg: count}]}
`
	res := compileFor(t, spec, "finance")
	w := res.IR.Queries[0].Window
	if w == nil || w.Kind != "calendar" {
		t.Fatalf("window = %+v, want kind normalized to calendar", w)
	}
}

// perAuthzSnapshot is a minimal snapshot for the `per` authorization cases. It
// declares one numeric measure field and two reference fields: `customer`
// (readable by everyone) and `secret_owner` (sensitive — a reference NO subject
// may read).
//
// The second is the only shape that can expose a missing authorization check on
// `per`: validateMeasurePer (validate.go) proves Per names a declared field of
// type reference, but it asks nothing about visibility, so a `per` naming a
// sensitive reference passes validation and must be refused by the compile's
// own authorization pass.
func perAuthzSnapshot(t *testing.T) *analytics.Snapshot {
	t.Helper()

	fields := []bir.Field{
		{Name: "amount", Type: "integer"},
		{Name: "customer", Type: "reference", Target: "Customer"},
		{Name: "secret_owner", Type: "reference", Target: "Customer", Sensitive: true},
	}
	inputFields := []capir.InputField{
		{Name: "amount", Type: "integer"},
		{Name: "customer", Type: "reference", Reference: &capir.InputRef{Target: "Customer"}},
		{Name: "secret_owner", Type: "reference", Sensitive: true, Reference: &capir.InputRef{Target: "Customer"}},
	}

	biz := &bir.Document{
		Version:  "0.2",
		App:      bir.App{Name: "crm", Title: "CRM"},
		Entities: []bir.Entity{{Name: "Visit", Label: "拜访", Fields: fields}},
	}
	capDoc := &capir.Document{
		Version: "0.2",
		App:     capir.AppMeta{Name: "crm", Title: "CRM"},
		Entities: []capir.EntityCapabilities{{
			Entity: "Visit",
			Permissions: &capir.PermissionPolicy{
				Roles: []capir.RoleGrant{
					{Role: "finance", Actions: []capir.ActionGrant{{Action: "read", Scope: "standard"}}},
					{Role: "sales", Actions: []capir.ActionGrant{{Action: "read", Scope: "standard"}}},
				},
			},
		}},
		InputContract: &capir.InputContract{
			Entities: []capir.EntityInput{{Entity: "Visit", Fields: inputFields}},
		},
	}
	return analytics.NewSnapshot(biz, capDoc)
}

// TestPerOnForbiddenReferenceIsRefused is the authorization property `per`
// needs: a per-reference average READS its `per` field (it is the inner GROUP
// BY key), so a `per` naming a field the subject may not read must refuse the
// compile — exactly as the aggregated field beside it does. Before this
// assertion the per field was read but never checked, so it slipped past the
// only pass that exists to catch a forbidden read.
func TestPerOnForbiddenReferenceIsRefused(t *testing.T) {
	spec := `version: "0.1"
app: crm
queries:
  - id: per_secret_owner
    entity: Visit
    measures:
      - {name: avg_amount, agg: avg, field: amount, per: secret_owner}
`
	doc, diags := analytics.Decode([]byte(spec), "analysis.yaml")
	if len(diags) != 0 {
		t.Fatalf("spec did not decode: %v", diags)
	}
	snap := perAuthzSnapshot(t)
	for _, subject := range []string{"finance", "sales"} {
		res := analytics.Compile(doc, snap, subject)
		r, ok := rejectionFor(res, "secret_owner")
		if !ok {
			t.Fatalf("subject %q: per field Visit.secret_owner must be refused; rejected=%v",
				subject, res.Rejected)
		}
		if r.Reason != analytics.HiddenSensitive {
			t.Errorf("subject %q: reason = %v, want sensitive", subject, r.Reason)
		}
		if !res.Failed() {
			t.Errorf("subject %q: a refused per field must fail the compile", subject)
		}
	}
}

// TestPerOnAllowedReferenceKeepsCompiling is the fail-closed guard: an
// implementation that refused every `per` would satisfy the refusal assertion
// above. The same reference that is forbidden in the test above (`customer`,
// readable by everyone) must still lower.
func TestPerOnAllowedReferenceKeepsCompiling(t *testing.T) {
	spec := `version: "0.1"
app: crm
queries:
  - id: per_customer
    entity: Visit
    measures:
      - {name: avg_amount, agg: avg, field: amount, per: customer}
`
	doc, diags := analytics.Decode([]byte(spec), "analysis.yaml")
	if len(diags) != 0 {
		t.Fatalf("spec did not decode: %v", diags)
	}
	res := analytics.Compile(doc, perAuthzSnapshot(t), "finance")
	if res.Failed() {
		t.Fatalf("per: customer (readable by every subject) must lower; rejected=%v", res.Rejected)
	}
}

// TestGrantListRecordsThePerField is the audit property for `per`: the grant
// list is the auditable record of every field a query reads, so a per-reference
// average must name its `per` field there. There is no artifact golden reading
// QueryIR.Fields (analytics.x6 compares sql/**, analytics.json and catalog.json
// only), so this assertion on the IR is what makes "the per field is registered"
// falsifiable rather than merely claimed.
func TestGrantListRecordsThePerField(t *testing.T) {
	spec := `version: "0.1"
app: crm
queries:
  - id: per_customer
    entity: Visit
    measures:
      - {name: avg_amount, agg: avg, field: amount, per: customer}
`
	res := compileFor(t, spec, "finance")
	if res.Failed() {
		t.Fatalf("per: customer must compile for finance; rejected=%v", res.Rejected)
	}
	var found bool
	for _, g := range res.IR.Queries[0].Fields {
		if g.Field == "customer" {
			found = true
		}
	}
	if !found {
		t.Errorf("the per field must appear in the grant list; got %+v", res.IR.Queries[0].Fields)
	}
}
