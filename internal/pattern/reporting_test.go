package pattern_test

import (
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/pattern"
)

// reportingHost is a Visit-shaped host carrying every field type the
// reporting checks discriminate on: numeric (amount), enum (state), boolean
// (is_priority), reference (customer), temporal (visited_on), plain text
// (title). created_at is deliberately NOT declared: it is a system date
// field the lowering injects.
func reportingHost() pattern.HostEntity {
	return pattern.HostEntityFrom(
		"Visit",
		"拜访",
		[]pattern.HostField{
			{Name: "title", Type: "string"},
			{Name: "amount", Type: "decimal"},
			{Name: "state", Type: "enum", Values: []string{"planned", "done", "missed"}},
			{Name: "is_priority", Type: "boolean"},
			{Name: "customer", Type: "reference", Target: "Customer"},
			{Name: "visited_on", Type: "datetime"},
		},
		[]string{"title"},
		[]string{"title"},
	)
}

func reportingExpand(t *testing.T, params map[string]any) (capir.EntityCapabilities, error) {
	t.Helper()
	return pattern.ReportingPattern{}.Expand(pattern.ExpandContext{
		Entity:   reportingHost(),
		Params:   params,
		Patterns: []pattern.PatternRef{{Name: "crud"}, {Name: "reporting"}},
	})
}

func errContains(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error containing %q, got nil", want)
	}
	if !strings.Contains(err.Error(), want) {
		t.Fatalf("error %q does not contain %q", err.Error(), want)
	}
}

func TestReportingExpandProjectsCapIR(t *testing.T) {
	caps, err := reportingExpand(t, map[string]any{
		"metrics": []map[string]any{
			{"name": "visit_count", "agg": "count"},
			{"name": "sum_amount", "agg": "sum", "field": "amount", "unit": "usd",
				"filter": []map[string]any{{"field": "state", "op": "equals", "values": []string{"done"}}}},
			{"name": "median_amount", "agg": "median", "field": "amount", "date_field": "visited_on"},
			{"name": "distinct_customers", "agg": "count_distinct", "field": "customer"},
		},
		"ranges": []map[string]any{
			{"name": "this_month", "period": "month", "offset": 0},
			{"name": "recent7", "kind": "rolling", "period": "day", "window_days": 7},
		},
		"dimensions": []map[string]any{
			{"name": "state", "field": "state"},
			{"name": "priority", "field": "is_priority"},
			{"name": "visit_week", "field": "visited_on", "bucket": "week"},
			{"name": "customer_source", "via": "customer", "field": "source"},
		},
		"breakdowns": []map[string]any{
			{"name": "state_breakdown", "metric": "visit_count", "group_by": "state"},
		},
		"filters":       []map[string]any{{"field": "state", "operator": "eq"}},
		"max_page_size": 500,
		"sort_fields":   []string{"visited_on"},
	})
	if err != nil {
		t.Fatal(err)
	}
	r := caps.Reporting
	if r == nil {
		t.Fatal("Reporting capabilities are nil")
	}
	if len(r.Metrics) != 4 {
		t.Fatalf("metrics = %d, want 4", len(r.Metrics))
	}
	if m := r.Metrics[0]; m.Agg != "count" || m.Field != "" || m.DateField != "created_at" {
		t.Fatalf("count metric = %+v: field must be empty and date_field must default to created_at", m)
	}
	if m := r.Metrics[1]; m.Field != "amount" || m.Unit != "usd" || len(m.Filter) != 1 || m.Filter[0].Op != "equals" {
		t.Fatalf("sum metric = %+v", m)
	}
	if m := r.Metrics[2]; m.DateField != "visited_on" {
		t.Fatalf("explicit date_field lost: %+v", m)
	}
	if m := r.Metrics[3]; m.Agg != "count_distinct" {
		t.Fatalf("count_distinct metric = %+v", m)
	}
	if len(r.Ranges) != 2 {
		t.Fatalf("ranges = %d, want 2", len(r.Ranges))
	}
	if rg := r.Ranges[0]; rg.Kind != "calendar" || rg.Period != "month" {
		t.Fatalf("calendar range = %+v: empty kind must default to calendar", rg)
	}
	if rg := r.Ranges[1]; rg.Kind != "rolling" || rg.WindowDays != 7 {
		t.Fatalf("rolling range = %+v", rg)
	}
	if len(r.Dimensions) != 4 {
		t.Fatalf("dimensions = %d, want 4", len(r.Dimensions))
	}
	if d := r.Dimensions[3]; d.Via != "customer" || d.Field != "source" {
		t.Fatalf("via dimension = %+v: via mode must keep the target-side field verbatim", d)
	}
	if len(r.Breakdowns) != 1 || r.Breakdowns[0].Metric != "visit_count" || r.Breakdowns[0].GroupBy != "state" {
		t.Fatalf("breakdowns = %+v", r.Breakdowns)
	}
	if len(r.Filters) != 1 || r.Filters[0].Field != "state" || r.Filters[0].Operator != "eq" {
		t.Fatalf("filters = %+v", r.Filters)
	}
	if r.MaxPageSize != 500 {
		t.Fatalf("MaxPageSize = %d, want 500", r.MaxPageSize)
	}
	if len(r.SortFields) != 1 || r.SortFields[0] != "visited_on" {
		t.Fatalf("SortFields = %v", r.SortFields)
	}
}

func TestReportingMetricsRangesCoexistence(t *testing.T) {
	_, err := reportingExpand(t, map[string]any{
		"metrics": []map[string]any{{"name": "c", "agg": "count"}},
	})
	errContains(t, err, "PAT-RPT-022")

	_, err = reportingExpand(t, map[string]any{
		"ranges": []map[string]any{{"name": "r", "period": "month"}},
	})
	errContains(t, err, "PAT-RPT-023")
}

func TestReportingRangeErrors(t *testing.T) {
	base := func(over map[string]any) map[string]any {
		r := map[string]any{"name": "r1", "period": "month"}
		for k, v := range over {
			r[k] = v
		}
		return map[string]any{
			"metrics": []map[string]any{{"name": "c", "agg": "count"}},
			"ranges":  []map[string]any{r},
		}
	}
	cases := []struct {
		name   string
		params map[string]any
		want   string
	}{
		{"name invalid", base(map[string]any{"name": "R1"}), "PAT-RPT-020"},
		{"period outside closed set", base(map[string]any{"period": "fortnight"}), "PAT-RPT-024"},
		{"kind outside closed set", base(map[string]any{"kind": "sliding"}), "PAT-RPT-025"},
		{"rolling without window_days", base(map[string]any{"kind": "rolling"}), "PAT-RPT-026"},
		{"rolling non-positive window_days", base(map[string]any{"kind": "rolling", "window_days": 0}), "PAT-RPT-026"},
		{"rolling with offset", base(map[string]any{"kind": "rolling", "window_days": 7, "offset": -1}), "PAT-RPT-019"},
		{"offset on period all", base(map[string]any{"period": "all", "offset": -1}), "PAT-RPT-018"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := reportingExpand(t, tc.params)
			errContains(t, err, tc.want)
		})
	}

	dup := map[string]any{
		"metrics": []map[string]any{{"name": "c", "agg": "count"}},
		"ranges": []map[string]any{
			{"name": "r1", "period": "month"},
			{"name": "r1", "period": "week"},
		},
	}
	_, err := reportingExpand(t, dup)
	errContains(t, err, "PAT-RPT-021")
}

func TestReportingMetricErrors(t *testing.T) {
	ranges := []map[string]any{{"name": "r1", "period": "month"}}
	metric := func(over map[string]any) map[string]any {
		m := map[string]any{"name": "m1", "agg": "sum", "field": "amount"}
		for k, v := range over {
			m[k] = v
		}
		return map[string]any{"metrics": []map[string]any{m}, "ranges": ranges}
	}
	cases := []struct {
		name   string
		params map[string]any
		want   string
	}{
		{"name invalid", metric(map[string]any{"name": "M1"}), "PAT-RPT-004"},
		{"agg outside closed set", metric(map[string]any{"agg": "stdev"}), "PAT-RPT-003"},
		{"count names a field", metric(map[string]any{"agg": "count", "field": "amount"}), "PAT-RPT-007"},
		{"aggregating metric without field", metric(map[string]any{"field": ""}), "PAT-RPT-007"},
		{"field not declared", metric(map[string]any{"field": "nope"}), "PAT-RPT-001"},
		{"count_distinct on text", metric(map[string]any{"agg": "count_distinct", "field": "title"}), "PAT-RPT-009"},
		{"sum on text", metric(map[string]any{"field": "title"}), "PAT-RPT-010"},
		{"date_field not declared", metric(map[string]any{"date_field": "nope"}), "PAT-RPT-008"},
		{"date_field not temporal", metric(map[string]any{"date_field": "state"}), "PAT-RPT-008"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := reportingExpand(t, tc.params)
			errContains(t, err, tc.want)
		})
	}

	dup := map[string]any{
		"metrics": []map[string]any{
			{"name": "m1", "agg": "count"},
			{"name": "m1", "agg": "sum", "field": "amount"},
		},
		"ranges": ranges,
	}
	_, err := reportingExpand(t, dup)
	errContains(t, err, "PAT-RPT-005")
}

func TestReportingMetricFilterErrors(t *testing.T) {
	ranges := []map[string]any{{"name": "r1", "period": "month"}}
	filter := func(f map[string]any) map[string]any {
		return map[string]any{
			"metrics": []map[string]any{
				{"name": "m1", "agg": "count", "filter": []map[string]any{f}},
			},
			"ranges": ranges,
		}
	}
	cases := []struct {
		name   string
		filter map[string]any
		want   string
	}{
		{"op outside subset", map[string]any{"field": "state", "op": "ref_is_sentinel"}, "PAT-RPT-011"},
		{"op unknown", map[string]any{"field": "state", "op": "contains"}, "PAT-RPT-011"},
		{"field not declared", map[string]any{"field": "nope", "op": "equals", "values": []string{"x"}}, "PAT-RPT-011"},
		{"values missing", map[string]any{"field": "state", "op": "equals"}, "PAT-RPT-011"},
		{"comparison on non-scalar", map[string]any{"field": "state", "op": "greater_than", "values": []string{"x"}}, "PAT-RPT-011"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := reportingExpand(t, filter(tc.filter))
			errContains(t, err, tc.want)
		})
	}
}

func TestReportingExpressionMetric(t *testing.T) {
	ranges := []map[string]any{{"name": "r1", "period": "month"}}
	// Well-formed CEL: passes the shared checker, then hits the projection
	// gate — CEL→SQL is pending (S7a), so the declaration is a compile error
	// with EXPR-PROJ-001. Never a silent fallback, never a dead declaration.
	_, err := reportingExpand(t, map[string]any{
		"metrics": []map[string]any{{"name": "m1", "expression": "amount + 1"}},
		"ranges":  ranges,
	})
	errContains(t, err, "EXPR-PROJ-001")

	// Undeclared symbol: the CEL checker fires first with the precise error.
	_, err = reportingExpand(t, map[string]any{
		"metrics": []map[string]any{{"name": "m1", "expression": "nope + 1"}},
		"ranges":  ranges,
	})
	errContains(t, err, "EXPR-REF-001")

	// Result type mismatch: a metric aggregates numbers.
	_, err = reportingExpand(t, map[string]any{
		"metrics": []map[string]any{{"name": "m1", "expression": "is_priority"}},
		"ranges":  ranges,
	})
	errContains(t, err, "EXPR-TYPE-001")

	// Both forms at once: mutually exclusive.
	_, err = reportingExpand(t, map[string]any{
		"metrics": []map[string]any{{"name": "m1", "agg": "sum", "field": "amount", "expression": "amount + 1"}},
		"ranges":  ranges,
	})
	errContains(t, err, "PAT-RPT-003")
}

func TestReportingDimensionErrors(t *testing.T) {
	ranges := []map[string]any{{"name": "r1", "period": "month"}}
	metrics := []map[string]any{{"name": "c", "agg": "count"}}
	dim := func(over map[string]any) map[string]any {
		d := map[string]any{"name": "d1", "field": "state"}
		for k, v := range over {
			d[k] = v
		}
		return map[string]any{"metrics": metrics, "ranges": ranges, "dimensions": []map[string]any{d}}
	}
	cases := []struct {
		name   string
		params map[string]any
		want   string
	}{
		{"name invalid", dim(map[string]any{"name": "D1"}), "PAT-RPT-012"},
		{"via and bucket together", dim(map[string]any{"field": "visited_on", "via": "customer", "bucket": "month"}), "PAT-RPT-002"},
		{"via not declared", dim(map[string]any{"via": "nope"}), "PAT-RPT-002"},
		{"via not a reference", dim(map[string]any{"via": "state"}), "PAT-RPT-002"},
		{"plain field not declared", dim(map[string]any{"field": "nope"}), "PAT-RPT-002"},
		{"bucket outside closed set", dim(map[string]any{"field": "visited_on", "bucket": "hour"}), "PAT-RPT-013"},
		{"bucket on non-temporal", dim(map[string]any{"field": "title", "bucket": "month"}), "PAT-RPT-013"},
		{"plain grouping on text", dim(map[string]any{"field": "title"}), "PAT-RPT-017"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := reportingExpand(t, tc.params)
			errContains(t, err, tc.want)
		})
	}

	dup := map[string]any{
		"metrics": metrics, "ranges": ranges,
		"dimensions": []map[string]any{
			{"name": "d1", "field": "state"},
			{"name": "d1", "field": "is_priority"},
		},
	}
	_, err := reportingExpand(t, dup)
	errContains(t, err, "PAT-RPT-012")
}

func TestReportingBreakdownErrors(t *testing.T) {
	ranges := []map[string]any{{"name": "r1", "period": "month"}}
	base := map[string]any{
		"metrics":    []map[string]any{{"name": "c", "agg": "count"}},
		"ranges":     ranges,
		"dimensions": []map[string]any{{"name": "d1", "field": "state"}},
	}

	b1 := map[string]any{"name": "b1", "metric": "nope", "group_by": "d1"}
	base["breakdowns"] = []map[string]any{b1}
	_, err := reportingExpand(t, base)
	errContains(t, err, "PAT-RPT-014")

	b2 := map[string]any{"name": "b1", "metric": "c", "group_by": "nope"}
	base["breakdowns"] = []map[string]any{b2}
	_, err = reportingExpand(t, base)
	errContains(t, err, "PAT-RPT-015")

	b3 := map[string]any{"name": "B1", "metric": "c", "group_by": "d1"}
	base["breakdowns"] = []map[string]any{b3}
	_, err = reportingExpand(t, base)
	errContains(t, err, "PAT-RPT-012")
}

func TestReportingRequestFilterErrors(t *testing.T) {
	_, err := reportingExpand(t, map[string]any{
		"metrics": []map[string]any{{"name": "c", "agg": "count"}},
		"ranges":  []map[string]any{{"name": "r1", "period": "month"}},
		"filters": []map[string]any{{"field": "state", "operator": "contains"}},
	})
	errContains(t, err, "PAT-RPT-011")

	_, err = reportingExpand(t, map[string]any{
		"metrics": []map[string]any{{"name": "c", "agg": "count"}},
		"ranges":  []map[string]any{{"name": "r1", "period": "month"}},
		"filters": []map[string]any{{"field": "", "operator": "eq"}},
	})
	errContains(t, err, "PAT-RPT-011")
}

func TestReportingUnknownParamRejected(t *testing.T) {
	// decodeParams runs with DisallowUnknownFields: a stale key like the
	// deleted per-metric entity or the draft's data_type must fail loudly.
	_, err := reportingExpand(t, map[string]any{
		"metrics": []map[string]any{{"name": "c", "agg": "count", "entity": "Visit"}},
		"ranges":  []map[string]any{{"name": "r1", "period": "month"}},
	})
	errContains(t, err, "PAT-002")
}

func TestReportingEmptyDeclaration(t *testing.T) {
	// No metrics and no ranges: nothing to report, which is legal — the
	// pattern may carry only filters/sort surface.
	caps, err := reportingExpand(t, map[string]any{})
	if err != nil {
		t.Fatal(err)
	}
	if caps.Reporting == nil {
		t.Fatal("Reporting capabilities must be non-nil")
	}
	if len(caps.Reporting.Metrics) != 0 || len(caps.Reporting.Ranges) != 0 {
		t.Fatalf("empty declaration must project no metrics/ranges: %+v", caps.Reporting)
	}
}
