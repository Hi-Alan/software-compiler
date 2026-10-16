package analytics_test

// This file is the unit protocol for S7b's join refusal (D3).
//
// A dimension that walks a via chain makes the statement scan a SECOND
// physical relation (the chain's landing table) through a LEFT JOIN. That
// relation's row visibility can only be expressed on the join's ON condition —
// a predicate moved into WHERE would demote the LEFT JOIN to an INNER one and
// silently drop the rows the join exists to keep — and the generator's hole
// mechanism covers a relation's WHERE only. So such a query is refused at
// compile time rather than lowered with an unguarded join.
//
// The refusal's code is PRES-047, the code the via-chain family already owns
// (the depth cap). It is REUSED rather than given a new number, on the owner's
// ruling, so the two arms must be told apart by their location and their
// message — which is why the location is asserted EXACTLY here and not merely
// as non-empty.

import (
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/analytics"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

// viaSpec is one hop: Visit → customer → level, a grouping key on the landed
// entity. It is the declaration the corpus used to carry as its positive via
// case, and it is the shape every resolvable chain has.
const viaSpec = `version: "0.1"
app: crm
queries:
  - id: by_level
    entity: Visit
    date_field: visited_on
    window: {period: month}
    dimensions: [{via: [customer], field: level}]
    measures: [{name: n, agg: count}]
`

// compileSpec compiles one spec against the shared fixture snapshot.
func compileSpec(t *testing.T, spec, subject string) *analytics.CompileResult {
	t.Helper()
	doc, diags := analytics.Decode([]byte(spec), "analysis.yaml")
	if len(diags) != 0 {
		t.Fatalf("spec did not decode: %v", diags)
	}
	return analytics.Compile(doc, artifactSnapshot(t), subject)
}

// diagAt returns every diagnostic with the given code.
func diagAt(res *analytics.CompileResult, code string) []diagnostic.Diagnostic {
	var out []diagnostic.Diagnostic
	for _, d := range res.Diagnostics {
		if d.Code == code {
			out = append(out, d)
		}
	}
	return out
}

// TestViaJoinHopIsRefusedWithAPreciseLocation is the refusal's core assertion.
//
// Code AND location, both exact. A refusal a caller can only recognise by
// parsing its prose is unassertable; one whose location is empty or points at
// the wrong leaf is unlocatable — and this refusal shares its code with the
// depth cap, so the location is the only thing that says WHICH arm fired.
func TestViaJoinHopIsRefusedWithAPreciseLocation(t *testing.T) {
	res := compileSpec(t, viaSpec, "finance")
	if !res.Failed() {
		t.Fatal("a resolvable via hop compiled; it must be refused rather than lowered with an unguarded join")
	}
	got := diagAt(res, "PRES-047")
	if len(got) != 1 {
		t.Fatalf("want exactly one PRES-047, got %d: %+v", len(got), res.Diagnostics)
	}
	if got[0].Location != "queries[by_level].dimensions[0]" {
		t.Errorf("PRES-047 location = %q, want %q (the DIMENSION, not one hop — the refusal is about the relation the chain adds)",
			got[0].Location, "queries[by_level].dimensions[0]")
	}
	if got[0].Severity != diagnostic.SeverityError {
		t.Errorf("PRES-047 severity = %v, want error: a refusal that did not fail the compile would be advisory",
			got[0].Severity)
	}
	// The message has to say WHY, because the code alone is shared with the
	// depth arm and would send the reader to the wrong rule.
	for _, want := range []string{"LEFT JOIN", "ON condition"} {
		if !strings.Contains(got[0].Message, want) {
			t.Errorf("PRES-047 message must explain the join-visibility reason (missing %q): %s", want, got[0].Message)
		}
	}
}

// TestViaJoinRefusalIsNotReachedByABrokenChain is the "one declaration, one
// diagnosis" rule.
//
// A chain that cannot lower at all — a hop that is not a reference, a hop the
// entity does not declare, a landed field that cannot group — already has its
// own code (PRES-042 / PRES-043). Those must remain the ONLY thing reported:
// adding the join refusal on top would report two problems for one mistake and
// would move the corpus's chain cases onto the wrong code.
func TestViaJoinRefusalIsNotReachedByABrokenChain(t *testing.T) {
	cases := []struct {
		name string
		spec string
		code string
	}{
		{
			name: "hop is not a reference",
			spec: strings.Replace(viaSpec, "via: [customer]", "via: [status]", 1),
			code: "PRES-042",
		},
		{
			name: "hop is not declared",
			spec: strings.Replace(viaSpec, "via: [customer]", "via: [bogus]", 1),
			code: "PRES-042",
		},
		{
			name: "landed field is not declared",
			spec: strings.Replace(viaSpec, "field: level", "field: no_such_field", 1),
			code: "PRES-043",
		},
		{
			name: "landed field is not groupable",
			spec: strings.Replace(viaSpec, "field: level", "field: amount", 1),
			code: "PRES-043",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := compileSpec(t, tc.spec, "finance")
			if !res.Failed() {
				t.Fatalf("the declaration compiled; it must be refused")
			}
			if n := len(diagAt(res, tc.code)); n != 1 {
				t.Errorf("want exactly one %s, got %d: %+v", tc.code, n, res.Diagnostics)
			}
			if n := len(diagAt(res, "PRES-047")); n != 0 {
				t.Errorf("the chain did not lower, so the join refusal must not also fire; got %d PRES-047: %+v",
					n, res.Diagnostics)
			}
		})
	}
}

// TestDepthCapStillOwnsItsOwnPRES047Arm pins the OTHER use of the shared code.
//
// The two arms share a number on purpose, so a regression that made the join
// refusal swallow an over-deep chain (or vice versa) must be visible. The depth
// cap runs first and points at the `.via` leaf; the join refusal points at the
// dimension.
func TestDepthCapStillOwnsItsOwnPRES047Arm(t *testing.T) {
	deep := strings.Replace(viaSpec,
		"via: [customer]",
		"via: [customer, customer, customer, customer, customer]", 1)
	res := compileSpec(t, deep, "finance")
	got := diagAt(res, "PRES-047")
	if len(got) != 1 {
		t.Fatalf("want exactly one PRES-047 for an over-deep chain, got %d: %+v", len(got), res.Diagnostics)
	}
	if got[0].Location != "queries[by_level].dimensions[0].via" {
		t.Errorf("the depth arm's location = %q, want the .via leaf (the join arm owns the dimension)",
			got[0].Location)
	}
}

// TestDurationInternalJoinIsNotRefused is the REFUSAL'S EDGE, and it is the
// assertion that keeps the refusal from being over-broad.
//
// A duration measure lowers to `INNER JOIN (SELECT … GROUP BY …)`. That is a
// JOIN in the emitted SQL, and it scans a second physical table — but it is
// built from the IR's own resolved columns, it is the compiler's own derived
// relation, and the query entity's rows are the only rows it keeps. No
// host-visible relation is joined and no ON slot is owed, so the query must
// keep compiling. A refusal keyed on "the statement contains a JOIN" would
// break it.
func TestDurationInternalJoinIsNotRefused(t *testing.T) {
	spec := `version: "0.1"
app: crm
queries:
  - id: decision_days
    entity: Deal
    date_field: closed_on
    window: {period: month}
    measures:
      - name: decision_days
        agg: avg
        duration:
          from: {entity: Visit, correlate: customer, date_field: visited_on, pick: min, window: all}
          to_field: closed_on
    limit: 1
  - id: by_stage
    entity: Deal
    date_field: closed_on
    window: {period: month}
    dimensions: [{field: closed_on, bucket: month}]
    measures:
      - name: decision_days
        agg: avg
        duration:
          from: {entity: Visit, correlate: customer, date_field: visited_on, pick: min, window: all}
          to_field: closed_on
`
	res := compileSpec(t, spec, "finance")
	if res.Failed() {
		t.Fatalf("a duration measure was refused: %+v / %+v", res.Diagnostics, res.Rejected)
	}
	files, _, slots, err := analytics.GenerateArtifacts(res, artifactTarget(t))
	if err != nil {
		t.Fatalf("generate artifacts: %v", err)
	}
	for _, id := range []string{"decision_days", "by_stage"} {
		sql := sqlFor(files, id, analytics.DialectSQLite)
		if !strings.Contains(sql, "INNER JOIN (") {
			t.Errorf("%s: the duration lowering lost its INNER JOIN:\n%s", id, sql)
		}
		// The derived join takes no hole and adds no scanned relation to the
		// query's own: the query entity is the only relation the host guards.
		got := slotsFor(t, slots, id)
		if len(got.Slots) != 1 || got.Slots[0].Entity != "Deal" {
			t.Errorf("%s: slots = %+v, want exactly one hole on the query entity", id, got.Slots)
		}
	}
}

// TestViaDimensionClosureSurvivesTheRefusal re-homes an assertion S7b would
// otherwise have deleted.
//
// The artifactSpec used to carry a via dimension, and the manifest test
// asserted that its landed enum's value set travels as the group's zero-fill
// closure. That query no longer compiles, so the assertion cannot run against
// a manifest — but the property is still one the compile computes, and the
// refusal must not quietly empty it: the refusal is about the JOIN, not about
// whether the author's declared closure exists. A future lowering that adds
// the ON slot will need exactly this value.
func TestViaDimensionClosureSurvivesTheRefusal(t *testing.T) {
	res := compileSpec(t, viaSpec, "finance")
	if !res.Failed() {
		t.Fatal("a resolvable via hop compiled; this test pins what the refusal leaves behind")
	}
	var found bool
	for _, q := range res.IR.Queries {
		if q.ID != "by_level" {
			continue
		}
		found = true
		if len(q.Dims) != 1 {
			t.Fatalf("by_level: %d dimension(s) in the IR, want 1", len(q.Dims))
		}
		got := strings.Join(q.Dims[0].Keys, ",")
		if got != "normal,vip" {
			t.Errorf("by_level: the landed enum's closure = %q, want %q (the LANDED entity's values, not the query entity's)",
				got, "normal,vip")
		}
	}
	if !found {
		t.Fatal("by_level is missing from the IR; the refusal must not drop the query's record")
	}
}
