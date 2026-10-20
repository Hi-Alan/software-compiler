package v2

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// This file pins the one defect S7c's bootstrap profiling found in the
// reporting query composer: a breakdown whose dimension traverses a via
// chain composes its GROUP BY query over a multi-relation FROM clause, and
// the composer wrote every one of its column references BARE. With two
// relations in scope every table carries created_at/updated_at, so the
// first such query answered "ambiguous column name" — a 500 at request
// time, produced by a compile that reported nothing.
//
// These are the negative cases that precede the fix (README §4.4): each one
// was written first and confirmed red against the unfixed composer.

// reportingJoinBackendFixture is a reporting host whose breakdown dimension
// lands on another table: an Order grouped by its customer's level. The
// joins are what the lowering contributes for a via chain (lower/reporting.go
// lowerViaChain), including the alias-qualified terminal group column.
func reportingJoinBackendFixture() *tir.Backend {
	be := fixtureBackend()
	be.Entities = []tir.Entity{{
		Name:  "Order",
		Table: "orders",
		Fields: []tir.Field{
			{Name: "id", Column: "id", Type: "id", System: true},
			{Name: "customer", Column: "customer_id", Type: "reference", Required: true},
			{Name: "status", Column: "status", Type: "enum", Required: true, Enum: []string{"open", "paid"}},
			{Name: "amount", Column: "amount", Type: "integer", Required: true},
			{Name: "created_at", Column: "created_at", Type: "timestamp", System: true},
		},
	}}
	be.Endpoints = []tir.Endpoint{{
		Resource:  "Order",
		Style:     "rest_resource",
		Path:      "orders",
		Parameter: "order",
		Actions:   []string{"list", "get"},
		Pagination: &tir.Pagination{
			Mode:        "page",
			DefaultSize: 20,
			MaxSize:     100,
		},
	}}
	be.Reporting = []tir.EntityReporting{{
		Entity: "Order",
		Table:  "orders",
		Stats:  tir.StatsEndpoint{Method: "GET", Path: "orders/stats"},
		Ranges: []tir.Range{
			{Name: "this_month", Label: "本月", Kind: "calendar", Period: "month",
				From: tir.Bound{Anchor: "month"}, To: tir.Bound{Anchor: "month", Months: 1}},
			{Name: "all_time", Label: "全部", Kind: "calendar", Period: "all"},
		},
		Metrics: []tir.Metric{
			{Name: "order_count", Label: "订单数", Agg: "count", DateColumn: "created_at"},
			{Name: "paid_total", Label: "已付金额", Agg: "sum", Column: "amount", DateColumn: "created_at",
				Filter: []tir.MetricFilter{
					{Column: "status", Type: "enum", Op: "one_of", Values: []string{"paid"}},
					{Column: "amount", Type: "integer", Op: "greater_than", Values: []string{"0"}},
				}},
		},
		Breakdowns: []tir.Breakdown{
			{Name: "by_customer_level", Label: "按客户等级", Path: "orders/breakdowns/by_customer_level",
				Metric: tir.Metric{
					Name: "paid_total", Label: "已付金额", Agg: "sum", Column: "amount",
					DateColumn: "created_at",
					Filter: []tir.MetricFilter{
						{Column: "status", Type: "enum", Op: "one_of", Values: []string{"paid"}},
					},
				},
				GroupBy: "by_customer_level", GroupLabel: "客户等级",
				GroupColumn: "customer.level", GroupType: "enum",
				Keys: []string{"normal", "vip"},
				Joins: []tir.ReportingJoin{{
					Table: "customers",
					Alias: "customer",
					On:    "orders.customer_id = customer.id",
				}}},
		},
	}}
	return be
}

// renderReportingController renders the reporting fixture through one real
// backend target and returns the generated controller's text.
func renderReportingController(t *testing.T, target string, be *tir.Backend) string {
	t.Helper()
	r := loadRealBackendTarget(t, target)
	out := NewWriter(t.TempDir())
	if _, err := r.RenderBackend(be, out); err != nil {
		t.Fatalf("render %s: %v", target, err)
	}
	name := filepath.Join("app", "Http", "Controllers", "Api", "OrderController.php")
	if target == "gin" {
		name = "gen_handler_Order.go"
	}
	body, err := os.ReadFile(filepath.Join(out.root, "backend", name))
	if err != nil {
		t.Fatalf("%s controller missing: %v", target, err)
	}
	return string(body)
}

// methodBody returns one method's text, split on its declaration. Splitting
// keeps an assertion about the via breakdown from being satisfied by a
// string that happens to appear in the stats method beside it.
func methodBody(source, decl, next string) string {
	start := strings.Index(source, decl)
	if start < 0 {
		return ""
	}
	rest := source[start+len(decl):]
	if next == "" {
		return rest
	}
	if end := strings.Index(rest, next); end >= 0 {
		return rest[:end]
	}
	return rest
}

// columnReference finds every bare mention of one physical column: an
// occurrence whose preceding character is not the '.' of a qualified
// reference. Returns the offending occurrences.
func bareColumnReferences(sql, column string) []string {
	re := regexp.MustCompile(`\b` + regexp.QuoteMeta(column) + `\b`)
	var out []string
	for _, loc := range re.FindAllStringIndex(sql, -1) {
		if loc[0] == 0 || sql[loc[0]-1] != '.' {
			out = append(out, column)
		}
	}
	return out
}

// assertNoBareColumns fails on every column the composed SQL names without
// the relation that owns it.
//
// This is the whole defect. A single-relation FROM clause lets a bare name
// slip through the compile and every golden; adding one LEFT JOIN turns the
// same name into an ambiguous reference the engine rejects at request time.
func assertNoBareColumns(t *testing.T, label, sql string, columns ...string) {
	t.Helper()
	for _, column := range columns {
		for range bareColumnReferences(sql, column) {
			t.Errorf("%s names %q without the relation that owns it:\n\t%s", label, column, sql)
		}
	}
}

// TestBreakdownQueryOverJoinQualifiesItsColumns is the S7c §6.1 negative
// case: a via breakdown composes a query over orders LEFT JOIN customers and
// must qualify every base-table column it references. Before the fix the
// window predicate read `WHERE created_at >= ?` — ambiguous on both tables,
// and a 500 on the first request that asked for the region.
func TestBreakdownQueryOverJoinQualifiesItsColumns(t *testing.T) {
	body := renderReportingController(t, "laravel", reportingJoinBackendFixture())
	method := methodBody(body, "public function breakdownByCustomerLevel(", "public function ")
	if method == "" {
		t.Fatalf("via breakdown method missing from the generated controller")
	}
	if !strings.Contains(method, "FROM orders LEFT JOIN customers AS customer ON orders.customer_id = customer.id") {
		t.Errorf("via breakdown composes no LEFT JOIN leg:\n\t%s", method)
	}
	// The grouping column arrives from the lowering already qualified with
	// its own join alias; everything the composer writes itself must carry
	// the base table.
	if !strings.Contains(method, "customer.level") {
		t.Errorf("via breakdown lost its alias-qualified grouping column:\n\t%s", method)
	}
	assertNoBareColumns(t, "via breakdown", method, "created_at", "status", "amount")
}

// TestStatsQueryQualifiesItsColumns is the same invariant one layer out:
// the stats cells compose their window and scope predicates through the same
// helper, and the helper must not know whether a caller joined anything.
func TestStatsQueryQualifiesItsColumns(t *testing.T) {
	body := renderReportingController(t, "laravel", reportingJoinBackendFixture())
	method := methodBody(body, "public function stats(", "public function ")
	if method == "" {
		t.Fatalf("stats method missing from the generated controller")
	}
	assertNoBareColumns(t, "stats cell", method, "created_at", "status", "amount")
}

// TestComposerSpellsNoSQLTypeName is the ownership line the fix must not
// cross: the key cast moved into each target's storage vocabulary, so this
// package carries no SQL type name and no CAST to hang one on. What it keeps
// are the structural keywords of the query it composes (SELECT/FROM/JOIN/
// GROUP BY/ORDER BY are SQL, not this target's spelling of it) — the
// dialect's own words live in target.yaml.
func TestComposerSpellsNoSQLTypeName(t *testing.T) {
	body, err := os.ReadFile("context_reporting.go")
	if err != nil {
		t.Fatalf("read composer source: %v", err)
	}
	for _, spelling := range []string{" AS CHAR", " AS TEXT", "CAST("} {
		if strings.Contains(string(body), spelling) {
			t.Errorf("context_reporting.go still spells the SQL type name %q — that belongs to the target's storage vocabulary", spelling)
		}
	}
}

// TestEveryReportingTargetDeclaresTheKeyCast keeps the vocabulary honest in
// both directions: a target that can spell aggregates but not the key cast
// would have no way to read a grouping key back as text, and a target with
// one dialect arm missing would silently reuse the other's spelling.
func TestEveryReportingTargetDeclaresTheKeyCast(t *testing.T) {
	backs, err := DiscoverBackends("../../../templates")
	if err != nil {
		t.Fatal(err)
	}
	declared := 0
	for name, tg := range backs {
		if len(tg.Storage.Aggregates) == 0 {
			continue
		}
		declared++
		if tg.Storage.KeyCast.SQLite == "" || tg.Storage.KeyCast.MySQL == "" {
			t.Errorf("target %s declares aggregates but not both arms of storage.key_cast (sqlite %q, mysql %q)",
				name, tg.Storage.KeyCast.SQLite, tg.Storage.KeyCast.MySQL)
		}
	}
	if declared == 0 {
		t.Fatalf("no backend target declared aggregates — the fixture that found them is gone")
	}
}
