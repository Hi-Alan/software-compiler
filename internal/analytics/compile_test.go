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

// TestEmptyQueryIDIsPres033: an id-less query cannot be referenced by a compare
// twin or by any consumer, and the empty id used to be accepted silently — the
// code only adjusted the diagnostic path. One code covers the id's validity
// (N4: empty and duplicate, distinguished by the message and location).
func TestEmptyQueryIDIsPres033(t *testing.T) {
	spec := `version: "0.1"
app: crm
queries:
  - id: ""
    entity: Visit
    measures: [{name: n, agg: count}]
`
	res := compileFor(t, spec, "finance")
	if !res.Failed() {
		t.Fatal("an empty query id must fail the compile")
	}
	found := false
	for _, d := range res.Diagnostics {
		if d.Code != "PRES-033" {
			continue
		}
		found = true
		if d.Location != "queries[0].id" {
			t.Errorf("location = %q, want queries[0].id", d.Location)
		}
		if !strings.Contains(d.Message, "non-empty") {
			t.Errorf("message must state the condition, got %q", d.Message)
		}
	}
	if !found {
		t.Fatalf("empty query id must be PRES-033, got %v", res.Diagnostics)
	}
}

// TestAppMismatchIsPres001: the CLI used to check the app itself and exit with
// a bare fatal, so the same mistake produced a structured diagnostic through the
// session/API path and a message-only fatal through the build path. The check
// belongs to Validate, which both paths run.
func TestAppMismatchIsPres001(t *testing.T) {
	spec := `version: "0.1"
app: other
queries:
  - {id: q, entity: Visit, measures: [{name: n, agg: count}]}
`
	res := compileFor(t, spec, "finance")
	if !res.Failed() {
		t.Fatal("a spec for another app must fail the compile")
	}
	for _, d := range res.Diagnostics {
		if d.Code == "PRES-001" {
			if d.Location != "app" {
				t.Errorf("location = %q, want app", d.Location)
			}
			if !strings.Contains(d.Message, "other") || !strings.Contains(d.Message, "crm") {
				t.Errorf("message must name both apps, got %q", d.Message)
			}
			return
		}
	}
	t.Fatalf("app mismatch must be PRES-001, got %v", res.Diagnostics)
}

// TestSensitiveFieldInFilterNowCompiles is the Model O (D-25) positive case at
// the query level. A filter field is a WHERE predicate: it GATES rows, but its
// value never reaches the result set, so under "仅输出才算" it is not an
// authorization-relevant read. This REPLACES the pre-D-25
// TestSensitiveFieldInFilterIsRefused, which refused exactly this query — that
// refusal was a capability denial of a query whose subject never observes the
// field, not a protection. The sensitive field is still refused the moment it
// is OBSERVED (see TestMeasureFieldOnForbiddenReferenceIsRefused and the
// dimension case); keeping both directions is what separates "the output face
// is protected" from "everything that reads is refused".
//
// The replaced test's argument is preserved here VERBATIM rather than left in
// git history, because it names the leak shape this test now permits
// (introduced 922a4ce, "feat(analytics): S7a-1 分析轨骨架 —— CapIR 语义快照 +
// 授权分拣"):
//
//	"…it only appears inside a scope filter, which is exactly the shape a leak
//	 takes: the returned count looks innocuous while having counted rows selected
//	 by a secret nobody may see."
//
// D-25 answered it with a finding NARROWER than that sentence: the predicate's
// value is declared at compile time and shipped inside the artifact
// (`analysis.yaml` -> {"name":"p0","kind":"text","value":"done"}), and the
// executor only BINDS it, so the terminal user cannot assemble a predicate and
// probe the secret. That finding holds exactly while the artifact's author is
// not the compiled subject. Who authors `analysis.yaml` is not observable in
// this repository (compiles are per-subject: compileFor(spec, subject)), so the
// leak shape above is un-refuted rather than refuted — see D-25 reopening
// condition 2 (authoring actor == subject ⇒ this test must be restored).
func TestSensitiveFieldInFilterNowCompiles(t *testing.T) {
	spec := `version: "0.1"
app: crm
queries:
  - id: gate_remark
    entity: Visit
    measures:
      - name: n
        agg: count
        filter: [{field: remark, op: is_not_empty}]
`
	for _, subject := range []string{"finance", "sales"} {
		res := compileFor(t, spec, subject)
		if res.Failed() {
			t.Fatalf("subject %q: a filter gating on Visit.remark is not an output read and must "+
				"compile; rejected=%v", subject, res.Rejected)
		}
		if len(res.IR.Queries) != 1 || len(res.IR.Queries[0].Measure) != 1 {
			t.Fatalf("subject %q: the counting measure must survive compilation", subject)
		}
		// The gating field carries no grant: the subject never observes its
		// value, so the auditable list must not name it.
		for _, g := range res.IR.Queries[0].Fields {
			if g.Field == "remark" {
				t.Errorf("subject %q: a gating filter field must not appear on the grant list; got %+v",
					subject, res.IR.Queries[0].Fields)
			}
		}
	}
}

// TestWriteOnlyFieldInFilterNowCompiles is the write_only tier of the same
// Model O (D-25) property. It REPLACES the pre-D-25
// TestWriteOnlyFieldInFilterIsRefused. A write_only field gated by a predicate
// is still never read BACK to the subject — the predicate value is a design-time
// property of the artifact — so the query compiles; the tier is still enforced
// the instant the field is observed.
func TestWriteOnlyFieldInFilterNowCompiles(t *testing.T) {
	spec := `version: "0.1"
app: crm
queries:
  - id: gate_secret
    entity: Visit
    measures:
      - name: n
        agg: count
        filter: [{field: secret, op: is_not_empty}]
`
	res := compileFor(t, spec, "finance")
	if res.Failed() {
		t.Fatalf("a filter gating on the write_only Visit.secret must compile; rejected=%v", res.Rejected)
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
//
// The refusal is driven through an OUTPUT field (Visit.amount, granted to
// finance only, so `sales` is refused by role). It used to be driven by a
// sensitive field inside a filter; under Model O (D-25) a filter read is not a
// refusal, so the trigger moved to the output face — which is the only face
// that can still refuse.
func TestFailedIsNotMerelyDiagnosticDriven(t *testing.T) {
	spec := `version: "0.1"
app: crm
queries:
  - id: denied
    entity: Visit
    measures:
      - {name: total, agg: sum, field: amount}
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
	// query declaration order. `sales` cannot read Visit.amount (granted to
	// finance), so query `a` provides the rejection; query `b`'s filter on the
	// write_only `secret` no longer refuses under Model O — it only gates.
	res := compileFor(t, spec, "sales")
	if len(res.Rejected) == 0 {
		t.Fatal("want the role-refused output field (amount) rejected for sales")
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

// perAuthzSnapshot is the controlled-contrast snapshot the output-face
// authorization cases share. Every forbidden field differs from an allowed twin
// ONLY by its visibility (Sensitive: true) and by nothing about its
// resolution, so a refusal can be attributed to visibility and never to a
// resolution failure:
//
//   - amount        integer,    unrestricted   (the measure output field)
//   - customer      reference→Customer, readable by everyone
//   - secret_owner  reference→Customer, sensitive  (the reference twin)
//   - state         enum,       unrestricted   (the dimension output field)
//   - secret_state  enum,       sensitive          (the enum twin)
//
// The reference pair (customer / secret_owner) exercises m.Field (count_distinct
// reads a reference) and `per`; the enum pair (state / secret_state) exercises
// d.Field (a grouping key must be groupable). Before D-25 the sensitive members
// were refused wherever they were READ; under Model O they are refused only when
// OBSERVED (projected), which is exactly what the tests below pin.
func perAuthzSnapshot(t *testing.T) *analytics.Snapshot {
	t.Helper()

	fields := []bir.Field{
		{Name: "amount", Type: "integer"},
		{Name: "customer", Type: "reference", Target: "Customer"},
		{Name: "secret_owner", Type: "reference", Target: "Customer", Sensitive: true},
		{Name: "state", Type: "enum", Values: []string{"open", "closed"}},
		{Name: "secret_state", Type: "enum", Values: []string{"open", "closed"}, Sensitive: true},
	}
	inputFields := []capir.InputField{
		{Name: "amount", Type: "integer"},
		{Name: "customer", Type: "reference", Reference: &capir.InputRef{Target: "Customer"}},
		{Name: "secret_owner", Type: "reference", Sensitive: true, Reference: &capir.InputRef{Target: "Customer"}},
		{Name: "state", Type: "enum", Values: []string{"open", "closed"}},
		{Name: "secret_state", Type: "enum", Values: []string{"open", "closed"}, Sensitive: true},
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

// TestPerOnForbiddenReferenceNowCompiles is the Model O (D-25) positive case
// for `per`, replacing the pre-D-25 TestPerOnForbiddenReferenceIsRefused. A
// per-reference average reads its `per` field as the inner GROUP BY key — it
// GATES the grouping but is never projected — so under "仅输出才算" the value
// never reaches the result set and needs no grant. The very field the old test
// refused (Visit.secret_owner, the sensitive half of the customer /
// secret_owner contrast) must now lower. The contrast itself is preserved and
// reused by the measure-output tests below.
func TestPerOnForbiddenReferenceNowCompiles(t *testing.T) {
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
		if res.Failed() {
			t.Fatalf("subject %q: per: secret_owner only gates the grouping and must compile; rejected=%v",
				subject, res.Rejected)
		}
		for _, g := range res.IR.Queries[0].Fields {
			if g.Field == "secret_owner" {
				t.Errorf("subject %q: a gating `per` field must not appear on the grant list; got %+v",
					subject, res.IR.Queries[0].Fields)
			}
		}
	}
}

// TestMeasureFieldOnForbiddenReferenceIsRefused is Model O's guard rail (D-25
// clause 3): a measure's OWN field is aggregated and projected, so its value IS
// the output — a forbidden field used as the aggregate source must still be
// refused. It reuses the controlled pair from perAuthzSnapshot (`customer` and
// `secret_owner` are both references to Customer, differing ONLY by Sensitive),
// so the refusal is attributable to visibility, never to a resolution failure.
// count_distinct is the reporting agg that reads a reference field.
func TestMeasureFieldOnForbiddenReferenceIsRefused(t *testing.T) {
	spec := `version: "0.1"
app: crm
queries:
  - id: distinct_secret_owners
    entity: Visit
    measures:
      - {name: n, agg: count_distinct, field: secret_owner}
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
			t.Fatalf("subject %q: an observed Visit.secret_owner must be refused; rejected=%v",
				subject, res.Rejected)
		}
		if r.Reason != analytics.HiddenSensitive {
			t.Errorf("subject %q: reason = %v, want sensitive", subject, r.Reason)
		}
		if !res.Failed() {
			t.Errorf("subject %q: a refused output field must fail the compile", subject)
		}
	}
}

// TestMeasureFieldOnAllowedReferenceKeepsCompiling is the fail-closed twin the
// refusal above needs: an implementation that refused every measure field would
// satisfy it. The same reference that is forbidden there (`customer`, readable
// by everyone) must still lower.
func TestMeasureFieldOnAllowedReferenceKeepsCompiling(t *testing.T) {
	spec := `version: "0.1"
app: crm
queries:
  - id: distinct_customers
    entity: Visit
    measures:
      - {name: n, agg: count_distinct, field: customer}
`
	doc, diags := analytics.Decode([]byte(spec), "analysis.yaml")
	if len(diags) != 0 {
		t.Fatalf("spec did not decode: %v", diags)
	}
	res := analytics.Compile(doc, perAuthzSnapshot(t), "finance")
	if res.Failed() {
		t.Fatalf("count_distinct on customer (readable by every subject) must lower; rejected=%v",
			res.Rejected)
	}
}

// TestDimensionOnForbiddenFieldIsRefused is the d.Field arm of D-25 clause 3:
// a grouping key is projected into the result set, so its value is observed and
// a forbidden groupable field must still be refused. It uses the enum contrast
// from perAuthzSnapshot (`state` unrestricted vs `secret_state` sensitive), the
// shape a plain dimension requires.
func TestDimensionOnForbiddenFieldIsRefused(t *testing.T) {
	spec := `version: "0.1"
app: crm
queries:
  - id: by_secret_state
    entity: Visit
    dimensions: [{field: secret_state}]
    measures: [{name: n, agg: count}]
`
	doc, diags := analytics.Decode([]byte(spec), "analysis.yaml")
	if len(diags) != 0 {
		t.Fatalf("spec did not decode: %v", diags)
	}
	snap := perAuthzSnapshot(t)
	for _, subject := range []string{"finance", "sales"} {
		res := analytics.Compile(doc, snap, subject)
		r, ok := rejectionFor(res, "secret_state")
		if !ok {
			t.Fatalf("subject %q: an observed Visit.secret_state dimension must be refused; rejected=%v",
				subject, res.Rejected)
		}
		if r.Reason != analytics.HiddenSensitive {
			t.Errorf("subject %q: reason = %v, want sensitive", subject, r.Reason)
		}
		if !res.Failed() {
			t.Errorf("subject %q: a refused output dimension must fail the compile", subject)
		}
	}
}

// TestDimensionOnAllowedFieldKeepsCompiling is the fail-closed twin for the
// dimension arm: the unrestricted twin `state` must still lower.
func TestDimensionOnAllowedFieldKeepsCompiling(t *testing.T) {
	spec := `version: "0.1"
app: crm
queries:
  - id: by_state
    entity: Visit
    dimensions: [{field: state}]
    measures: [{name: n, agg: count}]
`
	res := compileWith(t, perAuthzSnapshot(t), spec, "finance")
	if res.Failed() {
		t.Fatalf("a dimension on the unrestricted Visit.state must lower; rejected=%v", res.Rejected)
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

// TestGrantListExcludesThePerField is the audit property for `per` under Model O
// (D-25), replacing the pre-D-25 TestGrantListRecordsThePerField. The grant list
// records the fields the query OBSERVES (its output values), so a `per` field —
// an inner GROUP BY key that is never projected — must NOT appear, while the
// measure's own field (the aggregate source, projected) must. There is no
// artifact golden reading QueryIR.Fields (analytics.x6 compares sql/**,
// analytics.json and catalog.json only), so this assertion on the IR is what
// makes "only observed fields are granted" falsifiable rather than merely
// claimed.
func TestGrantListExcludesThePerField(t *testing.T) {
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
	granted := map[string]bool{}
	for _, g := range res.IR.Queries[0].Fields {
		granted[g.Field] = true
	}
	if !granted["amount"] {
		t.Errorf("the measure's observed field `amount` must appear in the grant list; got %+v",
			res.IR.Queries[0].Fields)
	}
	if granted["customer"] {
		t.Errorf("the gating `per` field must NOT appear in the grant list; got %+v",
			res.IR.Queries[0].Fields)
	}
}

// --- requires / window-anchor authorization (D-25) -------------------------
//
// A require reads two fields — its `correlate` (the EXISTS ON key on the QUERY
// entity's table) and its own `date_field` (the anchor of the require entity's
// window) — and the query reads its own `date_field` window anchor. Under Model
// O (D-25: "仅输出才算") ALL THREE only GATE (a join key and window predicates);
// none of their values reaches the result set, so none is authorized. These
// tests replace the pre-D-25 T-F5 refusal assertions, which refused exactly
// those queries; that refusal was a capability denial of a subject who never
// observes the gating field.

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

// TestRequireCorrelateOnForbiddenReferenceCompiles is the Model O (D-25)
// positive case for a require's correlate, replacing the pre-D-25
// TestRequireCorrelateOnForbiddenReferenceIsRefused. The correlate is the
// correlated EXISTS's ON key — a JOIN/GATING key — so its value never reaches
// the result set and needs no grant. The very field the old test refused
// (Visit.secret_owner) must now lower. Validate has already proved the pair
// resolves; only visibility ever entered here.
func TestRequireCorrelateOnForbiddenReferenceCompiles(t *testing.T) {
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
		if res.Failed() {
			t.Fatalf("subject %q: a require's correlate only gates the EXISTS and must compile; rejected=%v",
				subject, res.Rejected)
		}
		if len(res.IR.Queries[0].Requires) != 1 {
			t.Errorf("subject %q: the require must survive compilation", subject)
		}
	}
}

// TestRequireWindowAnchorNowCompiles replaces the pre-D-25
// TestRequireWindowAnchorIsCheckedAgainstTheRequireEntity. That test pinned the
// host-entity resolution (the anchor checked against the require's OWN entity,
// not the query's). Model O removes the check entirely, so the whole
// host-correctness question disappears: the query is on Deal and the require on
// Visit anchors on Visit.secret_day (sensitive), and it must now compile for
// every subject — the anchor bounds the require's predicate, nothing more.
func TestRequireWindowAnchorNowCompiles(t *testing.T) {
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
	if res.Failed() {
		t.Fatalf("a require's window anchor only gates its predicate and must compile; rejected=%v",
			res.Rejected)
	}
}

// TestQueryWindowAnchorNowCompiles replaces the pre-D-25
// TestQueryWindowAnchorOnForbiddenFieldIsRefused: the query's own window anchor
// bounds the window predicate, so a sensitive anchor (Visit.secret_day) no
// longer refuses the compile.
func TestQueryWindowAnchorNowCompiles(t *testing.T) {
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
	if res.Failed() {
		t.Fatalf("a query's window anchor only gates the window and must compile; rejected=%v",
			res.Rejected)
	}
}

// TestRequiresAndAnchorOnAllowedFieldsKeepCompiling is the fail-closed guard the
// positive cases above need: an implementation that refused every require (or
// every anchor) would still satisfy a "must compile" test for a bad reason if
// it refused nothing at all, so the authorized shape must be exercised
// explicitly. The require is on Visit and anchors on Visit.visited_on, while the
// query is on Deal — the shape that would break if the anchor were resolved
// against the wrong entity.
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

// TestGrantListExcludesRequiresFields is the audit property for a require under
// Model O (D-25), replacing the pre-D-25 TestGrantListRecordsRequiresFields. The
// grant list records OBSERVED fields (projected output values); a require's
// correlate (the EXISTS ON key) and its window anchor only GATE, so neither may
// appear. This spec's only measure is a row count and it declares no dimension
// or anchor of its own, so the query observes NOTHING and the grant list must be
// empty — the sharpest form of "the list is not a dump of everything read".
// There is no artifact golden reading QueryIR.Fields (analytics.x6 compares
// sql/**, analytics.json and catalog.json only), so an assertion on the IR is
// the falsifiable criterion.
func TestGrantListExcludesRequiresFields(t *testing.T) {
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
	if got := res.IR.Queries[0].Fields; len(got) != 0 {
		t.Errorf("a query that observes nothing (count only, gating require) must have an empty "+
			"grant list; got %+v", got)
	}
}
