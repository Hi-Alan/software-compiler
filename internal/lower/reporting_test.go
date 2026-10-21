package lower

import (
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// reportingFixture builds a Visit-shaped host with its via targets: the
// chain Visit.customer → Customer.owner → User carries a site reference and
// the chain ends on Customer.level (enum) for the closed-set cases.
func reportingFixture() (*lowering, *capir.EntityCapabilities, *capir.EntityInput) {
	l := &lowering{
		cap: &capir.Document{InputContract: &capir.InputContract{}},
		byName: map[string]*capir.EntityInput{
			"Visit": {Entity: "Visit", Fields: []capir.InputField{
				{Name: "title", Type: "string"},
				{Name: "amount", Type: "decimal"},
				{Name: "state", Type: "enum", Values: []string{"planned", "done", "missed"}},
				{Name: "is_priority", Type: "boolean"},
				{Name: "customer", Type: "reference", Reference: &capir.InputRef{Target: "Customer"}},
				{Name: "visited_on", Type: "datetime"},
			}},
			"Customer": {Entity: "Customer", Fields: []capir.InputField{
				{Name: "level", Type: "enum", Values: []string{"vip", "normal"}},
				{Name: "owner", Type: "reference", Reference: &capir.InputRef{Target: "User"}},
			}},
			"User": {Entity: "User", Fields: []capir.InputField{
				{Name: "department", Type: "reference", Reference: &capir.InputRef{Target: "Department"}},
			}},
			"Department": {Entity: "Department", Fields: []capir.InputField{
				{Name: "region", Type: "enum", Values: []string{"north", "south"}},
			}},
		},
	}
	ec := &capir.EntityCapabilities{
		Entity:     "Visit",
		EmitSchema: true,
		Reporting: &capir.ReportCapabilities{
			Ranges: []capir.RangeCap{
				{Name: "this_month", Period: "month"},
				{Name: "last_month", Period: "month", Offset: -1},
				{Name: "recent7", Kind: "rolling", Period: "day", WindowDays: 7},
				{Name: "everything", Period: "all"},
			},
			Metrics: []capir.MetricCap{
				{Name: "visit_count", Agg: "count"},
				{Name: "sum_amount", Agg: "sum", Field: "amount", Unit: "usd",
					Filter: []capir.MetricFilterCap{{Field: "state", Op: "equals", Values: []string{"done"}}}},
				{Name: "distinct_customers", Agg: "count_distinct", Field: "customer"},
			},
			Dimensions: []capir.DimensionCap{
				{Name: "state", Field: "state"},
				{Name: "priority", Field: "is_priority"},
				{Name: "visit_week", Field: "visited_on", Bucket: "week"},
				{Name: "customer_level", Via: "customer", Field: "level"},
				{Name: "owner_department", Via: "customer.owner.department", Field: "region"},
			},
			Breakdowns: []capir.BreakdownCap{
				{Name: "by_state", Metric: "visit_count", GroupBy: "state"},
				{Name: "by_level", Metric: "sum_amount", GroupBy: "customer_level"},
				{Name: "by_week", Metric: "visit_count", GroupBy: "visit_week"},
			},
		},
	}
	in := l.byName["Visit"]
	ec.Endpoints = []capir.EndpointCap{{
		Resource: "Visit", Style: "rest_resource", Path: "visits",
		Actions: []string{"list", "get", "create", "update", "delete"},
	}}
	return l, ec, in
}

func TestReportingWindowBounds(t *testing.T) {
	cases := []struct {
		name  string
		r     capir.RangeCap
		from  tir.Bound
		to    tir.Bound
		unbnd bool
	}{
		{"calendar month", capir.RangeCap{Period: "month"},
			tir.Bound{Anchor: tir.AnchorMonth}, tir.Bound{Anchor: tir.AnchorMonth, Months: 1}, false},
		{"offset shifts the whole window", capir.RangeCap{Period: "month", Offset: -1},
			tir.Bound{Anchor: tir.AnchorMonth, Months: -1}, tir.Bound{Anchor: tir.AnchorMonth, Months: 0}, false},
		{"week offset shifts by whole weeks", capir.RangeCap{Period: "week", Offset: -2},
			tir.Bound{Anchor: tir.AnchorWeek, Days: -14}, tir.Bound{Anchor: tir.AnchorWeek, Days: -7}, false},
		{"rolling window", capir.RangeCap{Kind: "rolling", WindowDays: 7},
			tir.Bound{Anchor: tir.AnchorDay, Days: -6}, tir.Bound{Anchor: tir.AnchorDay, Days: 1}, false},
		{"unbounded period all", capir.RangeCap{Period: "all"},
			tir.Bound{}, tir.Bound{}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			from, to, err := reportingWindowBounds(tc.r)
			if err != nil {
				t.Fatal(err)
			}
			if from != tc.from || to != tc.to {
				t.Fatalf("bounds = %+v .. %+v, want %+v .. %+v", from, to, tc.from, tc.to)
			}
			if tc.unbnd && (from.Anchor != "" || to.Anchor != "") {
				t.Fatalf("period all must be unbounded, got %+v..%+v", from, to)
			}
		})
	}
}

func TestLowerReportingFixture(t *testing.T) {
	l, ec, in := reportingFixture()
	rep, err := l.lowerReporting(ec, in, "visits")
	if err != nil {
		t.Fatal(err)
	}
	if rep.Entity != "Visit" || rep.Table != "visits" {
		t.Fatalf("host = %s/%s", rep.Entity, rep.Table)
	}
	// Route faces: the declared resource base plus the stats/breakdown
	// segments.
	if rep.Stats.Method != "GET" || rep.Stats.Path != "visits/stats" {
		t.Fatalf("stats endpoint = %+v", rep.Stats)
	}

	if len(rep.Ranges) != 4 {
		t.Fatalf("ranges = %d, want 4", len(rep.Ranges))
	}

	// Metrics: count reads no column; sum reads the declared field's column;
	// count_distinct on a reference reads the FK column; the window anchor
	// defaults to the system timestamp; the scope filter resolves to a
	// column with its declared type.
	byName := map[string]tir.Metric{}
	for _, m := range rep.Metrics {
		byName[m.Name] = m
	}
	if m := byName["visit_count"]; m.Column != "" || m.DateColumn != "created_at" {
		t.Fatalf("count metric = %+v", m)
	}
	if m := byName["sum_amount"]; m.Column != "amount" || m.Unit != "usd" ||
		len(m.Filter) != 1 || m.Filter[0].Column != "state" || m.Filter[0].Type != "enum" || m.Filter[0].Op != "equals" {
		t.Fatalf("sum metric = %+v", m)
	}
	if m := byName["distinct_customers"]; m.Column != "customer_id" {
		t.Fatalf("count_distinct metric = %+v: distinct counting reads the FK column", m)
	}

	// Breakdowns: closed key sets for enum/boolean dimensions (declaration
	// order preserved for zero-fill), runtime sets for buckets and via
	// chains landing on references.
	byBName := map[string]tir.Breakdown{}
	for _, b := range rep.Breakdowns {
		byBName[b.Name] = b
	}
	if b := byBName["by_state"]; b.GroupColumn != "state" || b.GroupType != "enum" ||
		b.RuntimeSet || len(b.Keys) != 3 || b.Keys[0] != "planned" {
		t.Fatalf("enum breakdown = %+v", b)
	}
	if b := byBName["by_week"]; b.Bucket != "week" || !b.RuntimeSet || b.Keys != nil {
		t.Fatalf("bucket breakdown = %+v", b)
	}
	// Via (one hop): join leg from the host table, grouping column qualified
	// by the join alias, closed key set from the target enum.
	if b := byBName["by_level"]; len(b.Joins) != 1 || b.Joins[0].Table != "customers" ||
		b.Joins[0].Alias != "customer" || b.Joins[0].On != "visits.customer_id = customer.id" ||
		b.GroupColumn != "customer.level" || b.GroupType != "enum" || len(b.Keys) != 2 {
		t.Fatalf("via breakdown = %+v", b)
	}
	if !containsPath(rep, "visits/breakdowns/by_state") {
		t.Fatalf("breakdown path missing: %+v", rep.Breakdowns)
	}
}

func containsPath(rep *tir.EntityReporting, path string) bool {
	for _, b := range rep.Breakdowns {
		if b.Path == path {
			return true
		}
	}
	return false
}

func TestLowerReportingTwoHopChain(t *testing.T) {
	l, ec, in := reportingFixture()
	ec.Reporting.Breakdowns = []capir.BreakdownCap{
		{Name: "by_dept", Metric: "visit_count", GroupBy: "owner_department"},
	}
	rep, err := l.lowerReporting(ec, in, "visits")
	if err != nil {
		t.Fatal(err)
	}
	b := rep.Breakdowns[0]
	if len(b.Joins) != 3 {
		t.Fatalf("joins = %d, want 3", len(b.Joins))
	}
	if b.Joins[0].On != "visits.customer_id = customer.id" {
		t.Fatalf("hop 1 on = %q", b.Joins[0].On)
	}
	// The FK column is named after the target entity by the module-wide
	// convention, not after the declaring field: owner → User reads
	// customers.user_id.
	if b.Joins[1].Table != "users" || b.Joins[1].Alias != "owner" || b.Joins[1].On != "customer.user_id = owner.id" {
		t.Fatalf("hop 2 = %+v", b.Joins[1])
	}
	if b.Joins[2].Table != "departments" || b.Joins[2].Alias != "department" || b.Joins[2].On != "owner.department_id = department.id" {
		t.Fatalf("hop 3 = %+v", b.Joins[2])
	}
	if b.GroupColumn != "department.region" || b.RuntimeSet || len(b.Keys) != 2 {
		t.Fatalf("terminal = column %q runtime_set %v keys %v", b.GroupColumn, b.RuntimeSet, b.Keys)
	}
}

func TestLowerReportingErrors(t *testing.T) {
	cases := []struct {
		name   string
		change func(*capir.EntityCapabilities)
		want   string
	}{
		{
			name: "expression metric reaches lowering",
			change: func(ec *capir.EntityCapabilities) {
				ec.Reporting.Metrics = append(ec.Reporting.Metrics, capir.MetricCap{Name: "bad", Expression: "amount + 1"})
			},
			// The pattern raises EXPR-PROJ-001 for a declared expression
			// metric; one reaching the lowering means the pipeline skipped
			// that gate, which is KERN-012's meaning, not a second
			// EXPR-PROJ-001 site.
			want: "KERN-012",
		},
		{
			name: "via depth beyond ceiling",
			change: func(ec *capir.EntityCapabilities) {
				ec.Reporting.Dimensions = []capir.DimensionCap{
					{Name: "deep", Field: "name", Via: "customer.owner.department.region.office"},
				}
				ec.Reporting.Breakdowns = []capir.BreakdownCap{{Name: "b", Metric: "visit_count", GroupBy: "deep"}}
			},
			want: "PAT-RPT-002",
		},
		{
			name: "via hop not a reference",
			change: func(ec *capir.EntityCapabilities) {
				ec.Reporting.Dimensions = []capir.DimensionCap{
					{Name: "bad_hop", Field: "level", Via: "customer.level"},
				}
				ec.Reporting.Breakdowns = []capir.BreakdownCap{{Name: "b", Metric: "visit_count", GroupBy: "bad_hop"}}
			},
			want: "PAT-RPT-002",
		},
		{
			name: "via terminal not groupable",
			change: func(ec *capir.EntityCapabilities) {
				ec.Reporting.Dimensions = []capir.DimensionCap{
					{Name: "bad_terminal", Field: "name", Via: "customer"},
				}
				ec.Reporting.Breakdowns = []capir.BreakdownCap{{Name: "b", Metric: "visit_count", GroupBy: "bad_terminal"}}
			},
			want: "PAT-RPT-002",
		},
		{
			name: "breakdown references unknown metric",
			change: func(ec *capir.EntityCapabilities) {
				ec.Reporting.Breakdowns = []capir.BreakdownCap{{Name: "b", Metric: "nope", GroupBy: "state"}}
			},
			want: "KERN-012",
		},
		{
			name: "breakdown references unknown dimension",
			change: func(ec *capir.EntityCapabilities) {
				ec.Reporting.Breakdowns = []capir.BreakdownCap{{Name: "b", Metric: "visit_count", GroupBy: "nope"}}
			},
			want: "KERN-012",
		},
		{
			name: "metric field missing from contract",
			change: func(ec *capir.EntityCapabilities) {
				ec.Reporting.Metrics = append(ec.Reporting.Metrics, capir.MetricCap{Name: "m", Agg: "sum", Field: "nope"})
			},
			want: "KERN-012",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			l, ec, in := reportingFixture()
			tc.change(ec)
			_, err := l.lowerReporting(ec, in, "visits")
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.want)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error %q does not contain %q", err.Error(), tc.want)
			}
		})
	}
}
