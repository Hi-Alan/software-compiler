package wire_test

import (
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/projection"
	"github.com/Alan/SoftwareCompiler/internal/projection/wire"
	"github.com/Alan/SoftwareCompiler/internal/tir2"
)

// reportingFixture extends the wire package's shape with a backend reporting
// face on Ticket: two ranges, three metrics (one with a unit), one closed-set
// breakdown and one bucket breakdown.
func reportingFixture() (*projection.Projection, *tir2.Backend, *tir2.Frontend) {
	dp, backend, frontend := fixture()
	backend.Reporting = []tir2.EntityReporting{{
		Entity: "Ticket",
		Table:  "tickets",
		Stats:  tir2.StatsEndpoint{Method: "GET", Path: "tickets/stats"},
		Ranges: []tir2.Range{
			{Name: "this_month", Label: "本月", Period: "month"},
			{Name: "recent7", Label: "近7天", Kind: "rolling", WindowDays: 7},
		},
		Metrics: []tir2.Metric{
			{Name: "ticket_count", Label: "工单数", Agg: "count", DateColumn: "created_at"},
			{Name: "open_count", Label: "待处理", Agg: "count", DateColumn: "created_at",
				Filter: []tir2.MetricFilter{{Column: "state", Type: "enum", Op: "equals", Values: []string{"open"}}}},
			{Name: "sum_amount", Label: "金额", Agg: "sum", Column: "amount", DateColumn: "created_at", Unit: "usd"},
		},
		Breakdowns: []tir2.Breakdown{
			{
				Name: "by_category", Label: "按类别", Path: "tickets/breakdowns/by_category",
				Metric:  tir2.Metric{Name: "ticket_count", Agg: "count", DateColumn: "created_at"},
				GroupBy: "by_category", GroupLabel: "类别",
				GroupColumn: "category_id", GroupType: "reference", RuntimeSet: true,
			},
			{
				Name: "by_state", Label: "按状态", Path: "tickets/breakdowns/by_state",
				Metric:  tir2.Metric{Name: "ticket_count", Agg: "count", DateColumn: "created_at"},
				GroupBy: "by_state", GroupLabel: "状态",
				GroupColumn: "state", GroupType: "enum",
				Keys: []string{"open", "closed"},
			},
		},
	}}
	return dp, backend, frontend
}

func TestWireAttachesStatsShape(t *testing.T) {
	dp, backend, frontend := reportingFixture()
	contract, diags, err := wire.Wire(dp, backend, frontend)
	if err != nil {
		t.Fatal(err)
	}
	if len(diags) != 0 {
		t.Fatalf("clean fixture must raise no diagnostics: %+v", diags)
	}
	var list *wire.ViewShape
	for i := range contract.Views {
		if contract.Views[i].Kind == "list" && contract.Views[i].Entity == "Ticket" {
			list = &contract.Views[i]
		}
	}
	if list == nil || list.Stats == nil {
		t.Fatalf("the reporting host's list view must carry a stats shape: %+v", list)
	}
	s := list.Stats
	if s.BlockID != "Ticket-stats" || s.Kind != "stat-bar" {
		t.Fatalf("block id/kind = %s/%s", s.BlockID, s.Kind)
	}
	if s.Endpoint != "/api/tickets/stats" {
		t.Fatalf("stats endpoint = %q", s.Endpoint)
	}
	// The cells are the flattened render order: one per (range, metric)
	// pair, with the JSON path the client reads — never re-derived.
	if len(s.Cells) != 2*3 {
		t.Fatalf("cells = %d, want 6", len(s.Cells))
	}
	if c := s.Cells[0]; c.Range != "this_month" || c.Metric != "ticket_count" ||
		c.JSONPath != ".this_month.ticket_count" {
		t.Fatalf("first cell = %+v", c)
	}
	if len(s.ResponseKeys) != 6 || s.ResponseKeys[1] != "this_month.open_count" {
		t.Fatalf("response keys = %v", s.ResponseKeys)
	}
	if s.Metrics[2].Unit != "usd" {
		t.Fatalf("metric unit lost: %+v", s.Metrics[2])
	}
	// The stats read is a source the client fetches; the cross-check must
	// verify it against the backend's reporting route.
	if !hasSource(list.Sources, "stats", "/api/tickets/stats") {
		t.Fatalf("stats source missing: %+v", list.Sources)
	}
}

func TestWireAttachesBreakdownShapes(t *testing.T) {
	dp, backend, frontend := reportingFixture()
	contract, diags, err := wire.Wire(dp, backend, frontend)
	if err != nil {
		t.Fatal(err)
	}
	if len(diags) != 0 {
		t.Fatalf("clean fixture must raise no diagnostics: %+v", diags)
	}
	var list *wire.ViewShape
	for i := range contract.Views {
		if contract.Views[i].Kind == "list" && contract.Views[i].Entity == "Ticket" {
			list = &contract.Views[i]
		}
	}
	if list == nil || len(list.Breakdowns) != 2 {
		t.Fatalf("breakdowns = %+v", list)
	}

	closed := list.Breakdowns[1]
	if closed.RuntimeSet {
		t.Fatalf("enum breakdown must be a closed set: %+v", closed)
	}
	if len(closed.Rows) != 2 || closed.Rows[0].Key != "open" || closed.Rows[0].Label != "open" {
		t.Fatalf("rows = %+v", closed.Rows)
	}
	// Response keys document one address per row × range: range-major order
	// (sc-mini's convention — the ranges loop outside, the rows inside).
	if len(closed.ResponseKeys) != 4 || closed.ResponseKeys[0] != "open.this_month" ||
		closed.ResponseKeys[1] != "closed.this_month" || closed.ResponseKeys[2] != "open.recent7" {
		t.Fatalf("response keys = %v", closed.ResponseKeys)
	}

	runtime := list.Breakdowns[0]
	if !runtime.RuntimeSet || runtime.Rows != nil {
		t.Fatalf("reference breakdown must be a runtime set: %+v", runtime)
	}
	if runtime.Endpoint != "/api/tickets/breakdowns/by_category" {
		t.Fatalf("breakdown endpoint = %q", runtime.Endpoint)
	}
}

func hasSource(sources []wire.Source, name, path string) bool {
	for _, s := range sources {
		if s.Name == name && s.Path == path {
			return true
		}
	}
	return false
}
