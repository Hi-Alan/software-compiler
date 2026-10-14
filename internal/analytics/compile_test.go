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

// --- requires / window-anchor authorization (T-F5) -------------------------
//
// A require consumes two real fields — its `correlate` (a reference read on the
// QUERY entity's table, via the EXISTS ON condition) and its own `date_field`
// (the anchor of the require entity's window) — and the query consumes its own
// `date_field` window anchor. Before T-F5 all three were read but never checked
// against the authorization snapshot, and the require's two fields were not
// registered on the grant list either.

// requireAuthzSnapshot is the fixture for the requires/anchor cases. It declares
// three entities so a require can name an entity OTHER than the query's own —
// which is what makes the host-entity resolution observable rather than a
// coincidence of both sides being the same table.
//
//   - Visit.customer     reference→Customer, unrestricted
//   - Visit.visited_on   date,        unrestricted   (Visit's own anchor)
//   - Visit.secret_owner reference→Customer, sensitive
//   - Visit.secret_day   date,        sensitive
//   - Deal.customer      reference→Customer, unrestricted
//   - Deal.closed_on     date,        unrestricted   (Deal's own anchor)
//   - Customer           a declared reference target
//
// Each forbidden field differs from an allowed twin ONLY by `sensitive` and by
// nothing else about its resolution: secret_owner is the controlled twin of
// customer, secret_day the twin of visited_on. So a refusal can only be
// attributed to visibility, never to a resolution failure.
func requireAuthzSnapshot(t *testing.T) *analytics.Snapshot {
	t.Helper()
	biz := &bir.Document{
		Version: "0.5",
		App:     bir.App{Name: "crm", Title: "CRM"},
		Entities: []bir.Entity{
			{Name: "Customer", Fields: []bir.Field{{Name: "name", Type: "string"}}},
			{Name: "Visit", Fields: []bir.Field{
				{Name: "customer", Type: "reference", Target: "Customer"},
				{Name: "visited_on", Type: "date"},
				{Name: "secret_owner", Type: "reference", Target: "Customer", Sensitive: true},
				{Name: "secret_day", Type: "date", Sensitive: true},
			}},
			{Name: "Deal", Fields: []bir.Field{
				{Name: "customer", Type: "reference", Target: "Customer"},
				{Name: "closed_on", Type: "date"},
			}},
		},
	}
	in := func(entity string, fields []bir.Field) capir.EntityInput {
		el := make([]capir.InputField, 0, len(fields))
		for _, f := range fields {
			rf := &capir.InputRef{}
			if f.Type == "reference" {
				rf.Target = f.Target
			}
			el = append(el, capir.InputField{Name: f.Name, Type: f.Type, Values: f.Values,
				Sensitive: f.Sensitive, WriteOnly: f.WriteOnly, Reference: rf})
		}
		return capir.EntityInput{Entity: entity, Fields: el}
	}
	capDoc := &capir.Document{
		Version: "0.5",
		App:     capir.AppMeta{Name: "crm", Title: "CRM"},
		InputContract: &capir.InputContract{Entities: []capir.EntityInput{
			in("Customer", biz.Entities[0].Fields),
			in("Visit", biz.Entities[1].Fields),
			in("Deal", biz.Entities[2].Fields),
		}},
	}
	return analytics.NewSnapshot(biz, capDoc)
}

func compileWith(t *testing.T, snap *analytics.Snapshot, spec, subject string) *analytics.CompileResult {
	t.Helper()
	doc, diags := analytics.Decode([]byte(spec), "analysis.yaml")
	if len(diags) != 0 {
		t.Fatalf("spec did not decode: %v", diags)
	}
	return analytics.Compile(doc, snap, subject)
}

// TestRequireCorrelateOnForbiddenReferenceIsRefused is E1's correlate arm: a
// require's correlate is a reference the correlated EXISTS reads, so a
// correlate naming a field the subject may not read must refuse the compile —
// exactly as a measure's own field does. Validate has already proved the pair
// resolves; the only thing that can refuse it here is visibility.
func TestRequireCorrelateOnForbiddenReferenceIsRefused(t *testing.T) {
	spec := `version: "0.1"
app: crm
queries:
  - id: req_secret_owner
    entity: Visit
    window: {period: month}
    requires:
      - {entity: Visit, correlate: secret_owner, date_field: visited_on, window: {period: month}}
    measures: [{name: n, agg: count}]
`
	for _, subject := range []string{"finance", "sales"} {
		res := compileWith(t, requireAuthzSnapshot(t), spec, subject)
		r, ok := rejectionFor(res, "secret_owner")
		if !ok {
			t.Fatalf("subject %q: requires correlate Visit.secret_owner must be refused; rejected=%v",
				subject, res.Rejected)
		}
		if r.Reason != analytics.HiddenSensitive {
			t.Errorf("subject %q: reason = %v, want sensitive", subject, r.Reason)
		}
		if !res.Failed() {
			t.Errorf("subject %q: a refused correlate must fail the compile", subject)
		}
	}
}

// TestRequireWindowAnchorIsCheckedAgainstTheRequireEntity is E1's date_field arm
// AND the host-entity property (Q2): the require's anchor resolves on the
// require's OWN entity, so it is checked against THAT entity's allowed set. The
// query is on Deal; the require is on Visit, whose secret_day is sensitive.
//
// The assertion pins the ENTITY as well as the reason: an implementation that
// checked the query entity (Deal) would report Deal (where secret_day is not
// declared, → HiddenUnknownField) instead of Visit/HiddenSensitive. Both refuse,
// so only asserting the entity separates the correct host from the wrong one.
func TestRequireWindowAnchorIsCheckedAgainstTheRequireEntity(t *testing.T) {
	spec := `version: "0.1"
app: crm
queries:
  - id: req_secret_day
    entity: Deal
    date_field: closed_on
    window: {period: month}
    requires:
      - {entity: Visit, correlate: customer, date_field: secret_day, window: {period: month}}
    measures: [{name: n, agg: count}]
`
	res := compileWith(t, requireAuthzSnapshot(t), spec, "finance")
	r, ok := rejectionFor(res, "secret_day")
	if !ok {
		t.Fatalf("requires date_field Visit.secret_day must be refused; rejected=%v", res.Rejected)
	}
	if r.Entity != "Visit" {
		t.Errorf("rejection entity = %q, want Visit (the require's own entity, not the query's %q)",
			r.Entity, "Deal")
	}
	if r.Reason != analytics.HiddenSensitive {
		t.Errorf("reason = %v, want sensitive", r.Reason)
	}
	if !res.Failed() {
		t.Error("a refused require anchor must fail the compile")
	}
}

// TestQueryWindowAnchorOnForbiddenFieldIsRefused is the q.DateField gap: the
// query's own window anchor is read by the statement, so an anchor naming a
// field the subject may not read must refuse the compile.
func TestQueryWindowAnchorOnForbiddenFieldIsRefused(t *testing.T) {
	spec := `version: "0.1"
app: crm
queries:
  - id: q_secret_day
    entity: Visit
    date_field: secret_day
    window: {period: month}
    measures: [{name: n, agg: count}]
`
	res := compileWith(t, requireAuthzSnapshot(t), spec, "finance")
	r, ok := rejectionFor(res, "secret_day")
	if !ok {
		t.Fatalf("query date_field Visit.secret_day must be refused; rejected=%v", res.Rejected)
	}
	if r.Reason != analytics.HiddenSensitive {
		t.Errorf("reason = %v, want sensitive", r.Reason)
	}
	if !res.Failed() {
		t.Error("a refused window anchor must fail the compile")
	}
}

// TestRequiresAndAnchorOnAllowedFieldsKeepCompiling is the fail-closed guard the
// three refusal assertions above need: an implementation that refused every
// require (or every anchor) would satisfy all of them. It is also the
// host-correctness discriminator — the require is on Visit and anchors on
// Visit.visited_on, which Deal does NOT declare. A wrong implementation that
// resolved the anchor against the query entity (Deal) would refuse it as
// unknown, and this test would go red where the refusal tests stay green.
func TestRequiresAndAnchorOnAllowedFieldsKeepCompiling(t *testing.T) {
	spec := `version: "0.1"
app: crm
queries:
  - id: req_customer
    entity: Deal
    date_field: closed_on
    window: {period: month}
    requires:
      - {entity: Visit, correlate: customer, date_field: visited_on, window: {period: month}}
    measures: [{name: n, agg: count}]
`
	res := compileWith(t, requireAuthzSnapshot(t), spec, "finance")
	if res.Failed() {
		t.Fatalf("an authorized require and anchor must lower; rejected=%v", res.Rejected)
	}
	q := res.IR.Queries[0]
	if len(q.Requires) != 1 {
		t.Fatalf("the require must survive compilation; got %d", len(q.Requires))
	}
	if q.DateField != "closed_on" {
		t.Errorf("query anchor = %q, want closed_on", q.DateField)
	}
}

// TestGrantListRecordsRequiresFields is E3: the grant list is the auditable
// record of every field a query reads, so a require's correlate and its own
// anchor must appear on it. The query consumes nothing else — no measure field,
// no dimension, no date_field of its own — so `customer` and `visited_on` can
// only come from the require, which makes the assertion falsifiable. There is no
// artifact golden reading QueryIR.Fields (analytics.x6 compares sql/**,
// analytics.json and catalog.json only), so an assertion on the IR is the
// falsifiable criterion.
func TestGrantListRecordsRequiresFields(t *testing.T) {
	spec := `version: "0.1"
app: crm
queries:
  - id: req_customer
    entity: Visit
    window: {period: month}
    requires:
      - {entity: Visit, correlate: customer, date_field: visited_on, window: {period: month}}
    measures: [{name: n, agg: count}]
`
	res := compileWith(t, requireAuthzSnapshot(t), spec, "finance")
	if res.Failed() {
		t.Fatalf("the require must compile for finance; rejected=%v", res.Rejected)
	}
	basis := map[string]string{}
	for _, g := range res.IR.Queries[0].Fields {
		basis[g.Field] = g.Basis
	}
	if _, ok := basis["customer"]; !ok {
		t.Errorf("the require's correlate must appear in the grant list; got %+v", res.IR.Queries[0].Fields)
	}
	if _, ok := basis["visited_on"]; !ok {
		t.Errorf("the require's anchor must appear in the grant list; got %+v", res.IR.Queries[0].Fields)
	}
	// A field nobody consumes must still not appear: the list is a grant list
	// for one query, not a table dump.
	if _, ok := basis["secret_owner"]; ok {
		t.Error("the grant list must only carry fields the query consumes")
	}
}
