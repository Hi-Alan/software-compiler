package v2

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/projection/wire"
	"github.com/Alan/SoftwareCompiler/internal/tir2"
)

// This file is the S4-B render smoke: a reporting host pushed through the
// *real* laravel.v2 and vue-tdesign targets, asserting the generated PHP
// serves the declared regions and the generated client reads the wire
// contract's declared paths and json paths. The unit tests pin the context
// derivations; this one proves the target data (vocabulary, fragments,
// templates) composes with them.

func reportingBackendFixture() *tir2.Backend {
	be := fixtureBackend()
	be.Entities = []tir2.Entity{{
		Name:  "Ticket",
		Table: "tickets",
		Fields: []tir2.Field{
			{Name: "id", Column: "id", Type: "id", System: true},
			{Name: "status", Column: "status", Type: "enum", Required: true, Enum: []string{"open", "resolved", "closed"}},
			{Name: "amount", Column: "amount", Type: "integer", Required: true},
			{Name: "created_at", Column: "created_at", Type: "timestamp", System: true},
		},
	}}
	be.Endpoints = []tir2.Endpoint{{
		Resource:  "Ticket",
		Style:     "rest_resource",
		Path:      "tickets",
		Parameter: "ticket",
		Actions:   []string{"list", "create", "get"},
		Pagination: &tir2.Pagination{
			Mode: "page",
		},
	}}
	be.Reporting = []tir2.EntityReporting{{
		Entity: "Ticket",
		Table:  "tickets",
		Stats:  tir2.StatsEndpoint{Method: "GET", Path: "tickets/stats"},
		Ranges: []tir2.Range{
			{Name: "this_month", Label: "本月", Kind: "calendar", Period: "month",
				From: tir2.Bound{Anchor: "month"}, To: tir2.Bound{Anchor: "month", Months: 1}},
			{Name: "last_week", Label: "上周", Kind: "calendar", Period: "week",
				From: tir2.Bound{Anchor: "week", Days: -7}, To: tir2.Bound{Anchor: "week"}},
			{Name: "all_time", Label: "全部", Kind: "calendar", Period: "all"},
		},
		Metrics: []tir2.Metric{
			{Name: "ticket_count", Label: "工单数", Agg: "count", DateColumn: "created_at"},
			{Name: "resolved_total", Label: "解决金额", Agg: "sum", Column: "amount", DateColumn: "created_at",
				Filter: []tir2.MetricFilter{{Column: "status", Type: "enum", Op: "one_of", Values: []string{"resolved", "closed"}}}},
			{Name: "amount_median", Label: "金额中位", Agg: "median", Column: "amount", DateColumn: "created_at"},
		},
		Breakdowns: []tir2.Breakdown{
			{Name: "by_status", Label: "按状态", Path: "tickets/breakdowns/by_status",
				Metric:  tir2.Metric{Name: "ticket_count", Agg: "count", DateColumn: "created_at"},
				GroupBy: "status", GroupLabel: "状态", GroupColumn: "status", GroupType: "enum",
				Keys: []string{"open", "resolved", "closed"}},
			{Name: "by_month", Label: "按月", Path: "tickets/breakdowns/by_month",
				Metric:  tir2.Metric{Name: "ticket_count", Agg: "count", DateColumn: "created_at"},
				GroupBy: "created_at", GroupLabel: "月份", GroupColumn: "created_at", GroupType: "timestamp",
				Bucket: "month", RuntimeSet: true},
		},
	}}
	return be
}

func loadRealBackendTarget(t *testing.T, name string) *Renderer {
	t.Helper()
	backs, err := DiscoverBackends("../../../templates")
	if err != nil {
		t.Fatal(err)
	}
	tg, ok := backs[name]
	if !ok {
		t.Fatalf("backend target %q not discovered", name)
	}
	r, err := New(tg)
	if err != nil {
		t.Fatalf("load %s: %v", name, err)
	}
	return r
}

func loadRealFrontendTarget(t *testing.T, name string) *Renderer {
	t.Helper()
	fronts, err := DiscoverFrontends("../../../templates")
	if err != nil {
		t.Fatal(err)
	}
	tg, ok := fronts[name]
	if !ok {
		t.Fatalf("frontend target %q not discovered", name)
	}
	r, err := New(tg)
	if err != nil {
		t.Fatalf("load %s: %v", name, err)
	}
	return r
}

// TestRenderReportingThroughLaravelV2 renders the reporting host through the
// shipped laravel.v2 target and asserts the endpoint surface: the stats
// method with the cell queries, the breakdown methods (closed set and
// bucket), and the routes.
func TestRenderReportingThroughLaravelV2(t *testing.T) {
	r := loadRealBackendTarget(t, "laravel")
	out := NewWriter(t.TempDir())
	if _, err := r.RenderBackend(reportingBackendFixture(), out); err != nil {
		t.Fatalf("render: %v", err)
	}
	root := filepath.Join(out.root, "backend")

	controller, err := os.ReadFile(filepath.Join(root, "app/Http/Controllers/Api/TicketController.php"))
	if err != nil {
		t.Fatalf("controller missing: %v", err)
	}
	body := string(controller)
	for _, want := range []string{
		"public function stats(): \\Illuminate\\Http\\JsonResponse",
		"public function breakdownByStatus(): \\Illuminate\\Http\\JsonResponse",
		"public function breakdownByMonth(): \\Illuminate\\Http\\JsonResponse",
		// The agg vocabulary is the only SQL source: the count cell, the
		// coerced sum, and the median's window-function whole-query form.
		// Every column carries the relation that owns it — the composer's own
		// invariant, which only bites when a dimension contributes a join
		// but is stated everywhere so the same helper serves both shapes.
		"SELECT COUNT(*) AS _v FROM tickets WHERE tickets.created_at >= ? AND tickets.created_at < ?",
		"SELECT COALESCE(SUM(tickets.amount), 0) AS _v FROM tickets",
		"ROW_NUMBER() OVER (ORDER BY tickets.amount)",
		"tickets.status IN (?, ?)",
		// The closed set zero-fills exactly the declared keys; the bucket
		// region carries the driver switch.
		"$declaredKeys === []",
		"$driver === 'mysql'",
		"use Illuminate\\Support\\Facades\\DB;",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("controller missing %q", want)
		}
	}
	if strings.Count(body, "public function breakdown") != 2 {
		t.Errorf("expected one method per breakdown region, got %d", strings.Count(body, "public function breakdown"))
	}

	routes, err := os.ReadFile(filepath.Join(root, "routes/scc_api.php"))
	if err != nil {
		t.Fatalf("routes missing: %v", err)
	}
	rb := string(routes)
	for _, want := range []string{
		"Route::get('tickets/stats', [TicketController::class, 'stats']);",
		"Route::get('tickets/breakdowns/by_status', [TicketController::class, 'breakdownByStatus']);",
		"Route::get('tickets/breakdowns/by_month', [TicketController::class, 'breakdownByMonth']);",
	} {
		if !strings.Contains(rb, want) {
			t.Errorf("routes missing %q", want)
		}
	}
}

func reportingWireFixture() *wire.Contract {
	return &wire.Contract{
		App: "fixture",
		// The crud subset this host declares (list, create, get — no update,
		// no delete): the list page's row entries are derived from these
		// contracts, so the fixture has to state them like any other input.
		Actions: []wire.ActionShape{
			{Entity: "Ticket", Name: "create", Kind: "create", Method: "POST", Path: "/api/tickets"},
			{Entity: "Ticket", Name: "get", Kind: "get", Method: "GET", Path: "/api/tickets/:id"},
			{Entity: "Ticket", Name: "list", Kind: "list", Method: "GET", Path: "/api/tickets"},
		},
		Views: []wire.ViewShape{{
			ViewID: "tickets",
			Kind:   "list",
			Entity: "Ticket",
			Sources: []wire.Source{
				{Name: "list", Method: "GET", Path: "/api/tickets", Response: "TicketListResponse"},
				{Name: "stats", Method: "GET", Path: "/api/tickets/stats", Response: "MetricsSummary"},
				{Name: "breakdown_by_status", Method: "GET", Path: "/api/tickets/breakdowns/by_status", Response: "BreakdownRows"},
			},
			Stats: &wire.StatsShape{
				BlockID:  "Ticket-stats",
				Kind:     "stat-bar",
				Endpoint: "/api/tickets/stats",
				Ranges:   []wire.RangeView{{Name: "this_month", Label: "本月"}, {Name: "last_week", Label: "上周"}},
				Metrics:  []wire.MetricView{{Name: "ticket_count", Label: "工单数"}},
				Cells: []wire.Cell{
					{Range: "this_month", Metric: "ticket_count", JSONPath: ".this_month.ticket_count", Label: "工单数"},
					{Range: "last_week", Metric: "ticket_count", JSONPath: ".last_week.ticket_count", Label: "工单数"},
				},
				ResponseKeys: []string{"this_month.ticket_count", "last_week.ticket_count"},
			},
			Breakdowns: []*wire.BreakdownShape{{
				BlockID:    "Ticket-breakdown-by_status",
				Kind:       "breakdown-table",
				Name:       "by_status",
				Label:      "按状态",
				Endpoint:   "/api/tickets/breakdowns/by_status",
				Metric:     wire.MetricView{Name: "ticket_count", Label: "工单数"},
				GroupBy:    "status",
				GroupLabel: "状态",
				Rows:       []wire.BreakdownRow{{Key: "open", Label: "open"}, {Key: "resolved", Label: "resolved"}, {Key: "closed", Label: "closed"}},
				ResponseKeys: []string{
					"open.this_month", "open.last_week",
					"resolved.this_month", "resolved.last_week",
					"closed.this_month", "closed.last_week",
				},
			}},
		}},
	}
}

func reportingFrontendFixture() *tir2.Frontend {
	return &tir2.Frontend{
		App: tir2.App{Name: "fixture", Title: "Fixture"},
		APIs: []tir2.API{{
			Name:   "tickets",
			Entity: "Ticket",
			Base:   "/api/tickets",
		}},
		Pages: []tir2.Page{{
			Kind:    "list",
			Entity:  "Ticket",
			Label:   "工单",
			Path:    "tickets",
			API:     "tickets",
			Columns: []tir2.PageCol{{Name: "id", Type: "string"}, {Name: "status", Label: "状态", Type: "enum"}},
		}},
	}
}

// TestRenderReportingThroughVueV2 renders the reporting host's list page
// through the shipped vue-tdesign target with the wire contract set, and
// asserts the client reads the wire's paths and json paths — the contract
// that makes "the card cannot silently empty" a construction fact.
func TestRenderReportingThroughVueV2(t *testing.T) {
	r := loadRealFrontendTarget(t, "vue-tdesign")
	r.SetWire(reportingWireFixture())
	fe := reportingFrontendFixture()
	be := reportingBackendFixture()

	out := NewWriter(t.TempDir())
	if _, err := r.RenderFrontend(fe, be, out); err != nil {
		t.Fatalf("render frontend: %v", err)
	}
	root := filepath.Join(out.root, "frontend")

	api, err := os.ReadFile(filepath.Join(root, "src/api/tickets.ts"))
	if err != nil {
		t.Fatalf("api client missing: %v", err)
	}
	ab := string(api)
	for _, want := range []string{
		"export function fetchTicketStats()",
		"http.get('/api/tickets/stats')",
		"export function fetchTicketBreakdownByStatus()",
		"http.get('/api/tickets/breakdowns/by_status')",
	} {
		if !strings.Contains(ab, want) {
			t.Errorf("api client missing %q", want)
		}
	}

	page, err := os.ReadFile(filepath.Join(root, "src/views/TicketList.vue"))
	if err != nil {
		t.Fatalf("list page missing: %v", err)
	}
	pb := string(page)
	for _, want := range []string{
		"jsonPath: '.this_month.ticket_count'",
		"jsonPath: '.last_week.ticket_count'",
		"function cellValue",
		"bd_by_status_rows",
		"bd_by_status_declaredRows",
		"loadStats()",
		"loadBreakdowns()",
	} {
		if !strings.Contains(pb, want) {
			t.Errorf("list page missing %q", want)
		}
	}
}
