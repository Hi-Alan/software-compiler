package analytics_test

import (
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/analytics"
)

// TestDecodeRejectsUnknownKey is the strict-decoding contract (PROC-004). The
// misspelling in the fixture is the one an LLM actually makes, and it is the
// dangerous one: a lenient decoder drops the queries block entirely and the
// author gets an empty catalog, which reads as "no data" rather than "typo".
func TestDecodeRejectsUnknownKey(t *testing.T) {
	raw := []byte(`version: "0.1"
app: crm
queries:
  - id: visits_by_state
    entity: Visit
    metirc:
      - {name: visit_count, agg: count}
`)
	_, diags := analytics.Decode(raw, "analysis.yaml")
	if len(diags) != 1 {
		t.Fatalf("want exactly 1 diagnostic, got %d: %v", len(diags), diags)
	}
	if diags[0].Code != "PROC-004" {
		t.Errorf("code = %s, want PROC-004", diags[0].Code)
	}
	if !strings.Contains(diags[0].Message, "metirc") {
		t.Errorf("message must name the offending key, got %q", diags[0].Message)
	}
}

// TestDecodeRejectsUnsupportedVersion covers PROC-001.
func TestDecodeRejectsUnsupportedVersion(t *testing.T) {
	raw := []byte(`version: "9.9"
app: crm
queries:
  - {id: q, entity: Visit}
`)
	_, diags := analytics.Decode(raw, "analysis.yaml")
	if len(diags) != 1 {
		t.Fatalf("want exactly 1 diagnostic, got %d: %v", len(diags), diags)
	}
	if diags[0].Code != "PROC-001" {
		t.Errorf("code = %s, want PROC-001", diags[0].Code)
	}
	if !strings.Contains(diags[0].Location, "version") {
		t.Errorf("location must point at the version key, got %q", diags[0].Location)
	}
}

func TestDecodeAcceptsMinimalSpec(t *testing.T) {
	raw := []byte(`version: "0.1"
app: crm
queries:
  - id: visits_by_state
    entity: Visit
    dimensions:
      - {field: state}
    measures:
      - {name: visit_count, agg: count}
    window: {period: month}
`)
	doc, diags := analytics.Decode(raw, "analysis.yaml")
	if len(diags) != 0 {
		t.Fatalf("want no diagnostics, got %v", diags)
	}
	if doc.App != "crm" || len(doc.Queries) != 1 {
		t.Fatalf("decoded doc = %+v, want app crm with 1 query", doc)
	}
	q := doc.Queries[0]
	if q.Window == nil || q.Window.Period != "month" {
		t.Errorf("window = %+v, want period month", q.Window)
	}
	if q.Dimensions[0].ResultName() != "state" {
		t.Errorf("dimension result name = %q, want state", q.Dimensions[0].ResultName())
	}
}

// TestRequireWindowAcceptsBothShapes pins the XOR decode: the scalar `inherit`
// and an independent window object are both legal on the same key.
func TestRequireWindowAcceptsBothShapes(t *testing.T) {
	raw := []byte(`version: "0.1"
app: crm
queries:
  - id: q
    entity: Deal
    requires:
      - {entity: Visit, correlate: customer, date_field: visited_on, window: inherit}
      - {entity: Contact, correlate: customer, date_field: created_at, window: {period: month}}
`)
	doc, diags := analytics.Decode(raw, "analysis.yaml")
	if len(diags) != 0 {
		t.Fatalf("want no diagnostics, got %v", diags)
	}
	reqs := doc.Queries[0].Requires
	if len(reqs) != 2 {
		t.Fatalf("want 2 requires, got %d", len(reqs))
	}
	if !reqs[0].RequireInherit() {
		t.Error("require[0] declared window: inherit but RequireInherit() = false")
	}
	if reqs[0].IndependentWindow() != nil {
		t.Errorf("require[0] must have no independent window, got %+v", reqs[0].IndependentWindow())
	}
	spec := reqs[1].IndependentWindow()
	if spec == nil || spec.Period != "month" {
		t.Errorf("require[1] independent window = %+v, want period month", spec)
	}
	if reqs[1].RequireInherit() {
		t.Error("require[1] declared its own window, so RequireInherit() must be false")
	}
}

// TestRequireWindowRejectsOtherScalars closes the third state: a scalar that is
// not `inherit` cannot decode, so there is no "inherit-ish" value for the
// validator to have to reject later.
func TestRequireWindowRejectsOtherScalars(t *testing.T) {
	raw := []byte(`version: "0.1"
app: crm
queries:
  - id: q
    entity: Deal
    requires:
      - {entity: Visit, correlate: customer, date_field: visited_on, window: shared}
`)
	_, diags := analytics.Decode(raw, "analysis.yaml")
	if len(diags) == 0 {
		t.Fatal("want a diagnostic for a non-inherit scalar window, got none")
	}
	if diags[0].Code != "PROC-004" {
		t.Errorf("code = %s, want PROC-004", diags[0].Code)
	}
}

// TestRequireWindowRejectsUnknownKey: the window object is decoded through a
// custom unmarshaller, so KnownFields(true) never sees inside it. Without an
// explicit key whitelist a typo (`windo_days`) was silently dropped, and the
// require then inherited a window the author did not ask for.
func TestRequireWindowRejectsUnknownKey(t *testing.T) {
	raw := []byte(`version: "0.1"
app: crm
queries:
  - id: q
    entity: Deal
    requires:
      - {entity: Visit, correlate: customer, date_field: visited_on, window: {period: month, windo_days: 30}}
`)
	_, diags := analytics.Decode(raw, "analysis.yaml")
	if len(diags) != 1 {
		t.Fatalf("want exactly 1 diagnostic, got %d: %v", len(diags), diags)
	}
	if diags[0].Code != "PROC-004" {
		t.Errorf("code = %s, want PROC-004", diags[0].Code)
	}
	if !strings.Contains(diags[0].Message, "windo_days") {
		t.Errorf("message must name the unknown key, got %q", diags[0].Message)
	}
}

// TestDecodeIsDeterministic guards the byte-determinism acceptance property at
// the decode layer: the same bytes must yield the same document every time.
func TestDecodeIsDeterministic(t *testing.T) {
	raw := []byte(`version: "0.1"
app: crm
queries:
  - {id: b, entity: Visit, measures: [{name: m2, agg: count}]}
  - {id: a, entity: Visit, measures: [{name: m1, agg: count}]}
`)
	first, _ := analytics.Decode(raw, "analysis.yaml")
	second, _ := analytics.Decode(raw, "analysis.yaml")
	if len(first.Queries) != len(second.Queries) {
		t.Fatalf("query count differs between decodes: %d vs %d", len(first.Queries), len(second.Queries))
	}
	for i := range first.Queries {
		if first.Queries[i].ID != second.Queries[i].ID {
			t.Errorf("query[%d] id differs: %q vs %q", i, first.Queries[i].ID, second.Queries[i].ID)
		}
	}
}
