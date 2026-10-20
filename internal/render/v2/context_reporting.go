package v2

import (
	"fmt"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// This file builds the reporting render views (S4-B): one host entity's
// reporting capability resolved against the target's storage vocabulary into
// the facts the reporting method fragments spell. Like every context builder
// it is generic — it names no target and no dialect. The SQL composition
// lives here, in Go, not in the templates (the sc-mini ruling that the
// range × metric matrix is the intersection of two independent choices and
// only Go holds both at once); the templates spell the language around the
// queries — the PHP date arithmetic, the response shapes, the driver switch.
//
// Every query binds, never inlines: the window bounds arrive from the
// runtime's own clock, and the declared filter values ride as bound values
// in the same order their predicates were composed. A cell's placeholder
// order is therefore date predicates first (the range's from/to), filter
// predicates second (the metric's declared scope) — the one ordering rule
// the fragments and this file must agree on, stated on both sides.

// ReportingView is one host entity's reporting capability, prepared for the
// reporting method fragments.
type ReportingView struct {
	// Table is the metric source: every metric aggregates rows of this
	// table (the host entity's physical table).
	Table string
	// StatsPath is the summary endpoint's path (no leading slash — the
	// resource-path convention).
	StatsPath string

	Ranges  []ReportingRangeView
	Metrics []ReportingMetricView
	// Cells is the flattened query list, range-major (the wire contract's
	// render order). One query per (range, metric) — the sc-mini cell rule.
	Cells      []ReportingStatsCellView
	Breakdowns []ReportingBreakdownView
}

// ReportingRangeView is one named window with its bound arithmetic. The
// template spells the PHP instant each bound evaluates to; the IR's anchor
// closed set (day|week|month|year, empty = unbounded side) is the template's
// switch.
type ReportingRangeView struct {
	Name  string
	Label string
	From  ReportingBoundView
	To    ReportingBoundView
}

// ReportingBoundView is one side of a window.
type ReportingBoundView struct {
	// Unbounded marks a side with no anchor: the range is open here and the
	// fragment emits no predicate or binding for it.
	Unbounded bool
	// Anchor is the calendar instant the offsets measure from: day | week |
	// month | year.
	Anchor string
	Years  int
	Months int
	Days   int
	// Offsets are the nonzero calendar offsets with explicit signs, in
	// years→months→days order — the order that keeps a month-long window a
	// month long.
	Offsets []ReportingOffsetView
}

// ReportingOffsetView is one modify() directive for the template.
type ReportingOffsetView struct {
	// Amount carries its explicit sign ("+3" / "-7").
	Amount string
	// Unit is the calendar unit: years | months | days.
	Unit string
}

// ReportingMetricView is one measure prepared for the cells.
type ReportingMetricView struct {
	Name  string
	Label string
	Unit  string
	// Bindings are the metric's declared scope values in filter order —
	// bound after the range's window values.
	Bindings []string
}

// ReportingStatsCellView is one (range, metric) scalar query.
type ReportingStatsCellView struct {
	Range  string
	Metric string
	// SQL is the full scalar query; its value aliases to _v and its ?
	// placeholders order window-then-scope.
	SQL string
}

// ReportingBreakdownView is one grouping region prepared for its method
// fragment.
type ReportingBreakdownView struct {
	Name  string
	Label string
	// Path is the region's route (no leading slash).
	Path string
	// MethodName is the controller method that serves the region.
	MethodName string

	GroupLabel string
	// Metric facts head the response the client renders.
	MetricName  string
	MetricLabel string
	MetricUnit  string

	// RuntimeSet marks a grouping axis whose rows come from the query
	// (bucket and via-to-reference dimensions).
	RuntimeSet bool
	// Keys is the declared closed set in declaration order (enum and
	// boolean dimensions); the response zero-fills exactly these keys.
	Keys []ReportingKeyView

	// Queries is one GROUP BY query per range, in range order.
	Queries []ReportingBreakdownQueryView
	// Bindings are the region metric's declared scope values, in filter
	// order — bound after the range's window values.
	Bindings []string
}

// ReportingBreakdownQueryView is one (range) GROUP BY query of a breakdown.
type ReportingBreakdownQueryView struct {
	Range string
	// SQL is the query for a single-dialect region.
	SQL string
	// SQLSQLite / SQLMySQL carry the two dialect spellings when the region
	// buckets a temporal column (DialectSplit); the fragment spells the
	// driver switch, the vocabulary stays the only source of both arms.
	DialectSplit bool
	SQLSQLite    string
	SQLMySQL     string
}

// ReportingKeyView is one closed-set row of a breakdown.
type ReportingKeyView struct {
	Key   string
	Label string
}

// buildReportingView resolves one host entity's reporting capability against
// the target's storage vocabulary. A fact the vocabulary cannot spell (an
// unknown aggregate, a missing bucket or dialect arm) fails the build —
// never renders as a silently empty region.
func buildReportingView(r *Renderer, rep *tir.EntityReporting) (*ReportingView, error) {
	v := &ReportingView{Table: rep.Table, StatsPath: rep.Stats.Path}

	for _, rng := range rep.Ranges {
		v.Ranges = append(v.Ranges, ReportingRangeView{
			Name:  rng.Name,
			Label: rng.Label,
			From:  reportingBoundView(rng.From),
			To:    reportingBoundView(rng.To),
		})
	}

	// The metric scope values are dialect-neutral (bound values, never
	// inlined), so one pass resolves them for the stats cells and the
	// breakdown regions alike.
	metricBindings := map[string][]string{}
	for _, m := range rep.Metrics {
		bindings, err := reportingFilterBindings(m.Filter)
		if err != nil {
			return nil, fmt.Errorf("metric %s: %w", m.Name, err)
		}
		metricBindings[m.Name] = bindings
		v.Metrics = append(v.Metrics, ReportingMetricView{
			Name: m.Name, Label: m.Label, Unit: m.Unit, Bindings: bindings,
		})
	}

	// The cells, range-major — the wire contract's render order, so the
	// generated queries and the response keys walk the same matrix.
	for _, rng := range rep.Ranges {
		for _, m := range rep.Metrics {
			where := reportingWhereParts(rep.Table, m.DateColumn, rng, m.Filter)
			sql, err := reportingStatsSQL(r.Target, rep.Table, m, where)
			if err != nil {
				return nil, fmt.Errorf("metric %s range %s: %w", m.Name, rng.Name, err)
			}
			v.Cells = append(v.Cells, ReportingStatsCellView{Range: rng.Name, Metric: m.Name, SQL: sql})
		}
	}

	for _, bd := range rep.Breakdowns {
		bv, err := reportingBreakdownView(r, rep, bd, metricBindings[bd.Metric.Name])
		if err != nil {
			return nil, fmt.Errorf("breakdown %s: %w", bd.Name, err)
		}
		v.Breakdowns = append(v.Breakdowns, *bv)
	}
	return v, nil
}

// reportingBoundView copies one IR bound into the view, precomputing the
// signed modify() directives (years→months→days — the calendar-safe order).
func reportingBoundView(b tir.Bound) ReportingBoundView {
	out := ReportingBoundView{Unbounded: b.Anchor == "", Anchor: b.Anchor, Years: b.Years, Months: b.Months, Days: b.Days}
	for _, off := range []struct {
		amount int
		unit   string
	}{{b.Years, "years"}, {b.Months, "months"}, {b.Days, "days"}} {
		if off.amount == 0 {
			continue
		}
		sign := "+"
		if off.amount < 0 {
			sign = "-"
		}
		out.Offsets = append(out.Offsets, ReportingOffsetView{
			Amount: fmt.Sprintf("%s%d", sign, abs(off.amount)),
			Unit:   off.unit,
		})
	}
	return out
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// reportingColumn writes one column reference the way a multi-relation FROM
// clause demands: prefixed with the relation that owns it.
//
// This is the whole reason the composition lives here rather than in the
// template. A bare name is unambiguous only while the FROM clause has exactly
// one relation, and whether it does is decided by the *dimension*: the
// moment a via chain contributes a LEFT JOIN, every table in scope carries
// the managed timestamps (created_at/updated_at) and any shared column name,
// so `WHERE created_at >= ?` names two columns and the engine rejects the
// query at request time — a 500 from a compile that reported nothing. The
// composer knows every relation it put in its own FROM clause, so it writes
// the owner on every reference and no caller has to remember which shape it
// asked for.
func reportingColumn(relation, column string) string {
	return relation + "." + column
}

// reportingWhereParts composes one cell's predicate list: the half-open
// window (the unbounded side contributes none), then the measure's declared
// scope. The ORDER is the placeholder contract: window values bind first.
//
// relation is the table the window column and every scope column belong to
// — always the metric's own host table.
func reportingWhereParts(relation string, dateColumn string, rng tir.Range, filters []tir.MetricFilter) []string {
	var parts []string
	if rng.From.Anchor != "" {
		parts = append(parts, reportingColumn(relation, dateColumn)+" >= ?")
	}
	if rng.To.Anchor != "" {
		parts = append(parts, reportingColumn(relation, dateColumn)+" < ?")
	}
	for _, f := range filters {
		parts = append(parts, reportingFilterSQL(f, relation))
	}
	return parts
}

// reportingFilterSQL spells one scope predicate. The column and type were
// resolved at lowering time; what remains is the op→SQL skeleton, bound —
// never inlined (the sc-mini filter_sql rule, minus its inline binder, which
// no v2 consumer needs). The column carries the relation that owns it
// (reportingColumn) because the composed query may join.
func reportingFilterSQL(f tir.MetricFilter, relation string) string {
	col := reportingColumn(relation, f.Column)
	switch f.Op {
	case "equals":
		return col + " = ?"
	case "not_equals":
		return col + " != ?"
	case "one_of":
		marks := make([]string, len(f.Values))
		for i := range f.Values {
			marks[i] = "?"
		}
		return col + " IN (" + strings.Join(marks, ", ") + ")"
	case "is_empty":
		return reportingIsEmptySQL(col, f.Type)
	case "is_not_empty":
		return "NOT " + reportingIsEmptySQL(col, f.Type)
	case "is_true":
		return col + " = ?"
	case "is_false":
		return col + " = ?"
	case "greater_than":
		return col + " > ?"
	case "less_than":
		return col + " < ?"
	default:
		// Unreachable: the pattern validated the op against the closed set
		// and the lowering carried it verbatim.
		return "(" + col + " = ?)"
	}
}

// reportingIsEmptySQL is the emptiness test the column's storage implies:
// numeric storage empties to zero, text storage to the empty string or NULL.
func reportingIsEmptySQL(col, typ string) string {
	switch typ {
	case "integer", "decimal", "reference", "boolean":
		return "(" + col + " = 0)"
	default:
		return "(" + col + " = '' OR " + col + " IS NULL)"
	}
}

// reportingFilterBindings converts one metric's declared filter values into
// bound values, in filter order. Booleans bind as their integer storage; the
// rest bind as their declared strings (both engines compare them correctly
// against the column's own affinity).
func reportingFilterBindings(filters []tir.MetricFilter) ([]string, error) {
	var out []string
	bind := func(typ, v string) string {
		if typ == "boolean" {
			if v == "true" {
				return "1"
			}
			return "0"
		}
		return v
	}
	for _, f := range filters {
		switch f.Op {
		case "equals", "not_equals", "greater_than", "less_than":
			if len(f.Values) < 1 {
				return nil, fmt.Errorf("filter op %q needs a value", f.Op)
			}
			out = append(out, bind(f.Type, f.Values[0]))
		case "one_of":
			for _, v := range f.Values {
				out = append(out, bind(f.Type, v))
			}
		case "is_true":
			out = append(out, "1")
		case "is_false":
			out = append(out, "0")
		case "is_empty", "is_not_empty":
			// No values.
		default:
			return nil, fmt.Errorf("filter op %q is outside the allowed subset", f.Op)
		}
	}
	return out, nil
}

// reportingStatsSQL composes one (range, metric) scalar query: an expression
// aggregate over the table, or the aggregate's own whole-query form (median)
// with the where fragment substituted in. The expression path aliases its
// value _v; the query path declares _v itself.
func reportingStatsSQL(t *Target, table string, m tir.Metric, where []string) (string, error) {
	whereClause := ""
	if len(where) > 0 {
		whereClause = " WHERE " + strings.Join(where, " AND ")
	}
	if expr, err := t.AggregateExpr(m.Agg); err == nil {
		expr = strings.ReplaceAll(expr, "{column}", reportingColumn(table, m.Column))
		return "SELECT " + expr + " AS _v FROM " + table + whereClause, nil
	}
	q, err := t.AggregateQuery(m.Agg)
	if err != nil {
		return "", err
	}
	// The query form embeds its own WHERE; an unbounded, unfiltered window
	// contributes no predicates, and the spelling needs a always-true stub.
	whereJoined := strings.Join(where, " AND ")
	if whereJoined == "" {
		whereJoined = "1=1"
	}
	q = strings.ReplaceAll(q, "{column}", reportingColumn(table, m.Column))
	q = strings.ReplaceAll(q, "{table}", table)
	q = strings.ReplaceAll(q, "{where}", whereJoined)
	return q, nil
}

// reportingBreakdownView resolves one grouping region: the grouping
// expression (bucket vocabulary, boolean CASE, or the plain column), the
// join legs a via chain contributes, and one GROUP BY query per range.
func reportingBreakdownView(r *Renderer, rep *tir.EntityReporting, bd tir.Breakdown, bindings []string) (*ReportingBreakdownView, error) {
	v := &ReportingBreakdownView{
		Name:        bd.Name,
		Label:       bd.Label,
		Path:        bd.Path,
		MethodName:  "breakdown" + pascalIdentifier(bd.Name),
		GroupLabel:  bd.GroupLabel,
		MetricName:  bd.Metric.Name,
		MetricLabel: bd.Metric.Label,
		MetricUnit:  bd.Metric.Unit,
		RuntimeSet:  bd.RuntimeSet,
		Bindings:    bindings,
	}
	for _, k := range bd.Keys {
		v.Keys = append(v.Keys, ReportingKeyView{Key: k, Label: k})
	}

	agg, err := r.Target.AggregateExpr(bd.Metric.Agg)
	if err != nil {
		return nil, fmt.Errorf("aggregate %q cannot serve a breakdown: %w", bd.Metric.Agg, err)
	}
	// The measure reads the host table, never the joined ones: a via hop is
	// grain-preserving, so every row it matches still counts one host row.
	agg = strings.ReplaceAll(agg, "{column}", reportingColumn(rep.Table, bd.Metric.Column))

	from := rep.Table
	for _, j := range bd.Joins {
		from += " LEFT JOIN " + j.Table + " AS " + j.Alias + " ON " + j.On
	}

	// The grouping expression's owner: a via chain lowers its terminal
	// column already qualified with the last join's alias (tir's contract,
	// see lowerViaChain), and it is the only shape that reaches here with
	// joins; a plain or bucketed dimension groups a column of the metric's
	// own table. Either way the composed query names one owner per column.
	groupColumn := reportingColumn(rep.Table, bd.GroupColumn)
	if len(bd.Joins) > 0 {
		groupColumn = bd.GroupColumn
	}

	// The grouping expression: a bucketed temporal column spells per driver
	// (the fragment emits the switch); a boolean column spells its declared
	// key labels; everything else is the column itself.
	gexprSQLite, gexprMySQL := "", ""
	switch {
	case bd.Bucket != "":
		if gexprSQLite, err = r.Target.BucketExpr(bd.Bucket, "sqlite"); err != nil {
			return nil, err
		}
		if gexprMySQL, err = r.Target.BucketExpr(bd.Bucket, "mysql"); err != nil {
			return nil, err
		}
		gexprSQLite = strings.ReplaceAll(gexprSQLite, "{col}", groupColumn)
		gexprMySQL = strings.ReplaceAll(gexprMySQL, "{col}", groupColumn)
	case bd.GroupType == "boolean":
		gexprSQLite = "CASE WHEN " + groupColumn + " THEN 'true' ELSE 'false' END"
		gexprMySQL = gexprSQLite
	default:
		gexprSQLite = groupColumn
		gexprMySQL = gexprSQLite
	}

	// The key is read back as text — the sc-mini zero-fill contract: a NULL
	// group lands on the deterministic key "". How that cast is spelled is
	// the engine's own answer (SQLite's TEXT affinity, MySQL's CHAR), so the
	// target declares it per dialect and its absence fails the build rather
	// than defaulting to one driver's word for it.
	keySQLite, err := r.Target.KeyCastExpr("sqlite")
	if err != nil {
		return nil, err
	}
	keyMySQL, err := r.Target.KeyCastExpr("mysql")
	if err != nil {
		return nil, err
	}
	kexprSQLite := strings.ReplaceAll(keySQLite, "{expr}", gexprSQLite)
	kexprMySQL := strings.ReplaceAll(keyMySQL, "{expr}", gexprMySQL)
	split := kexprSQLite != kexprMySQL

	for _, rng := range rep.Ranges {
		where := reportingWhereParts(rep.Table, bd.Metric.DateColumn, rng, bd.Metric.Filter)
		// The placeholder order rule: window values bind before scope values.
		build := func(kexpr string) string {
			sql := "SELECT " + kexpr + " AS _k, " + agg + " AS _v FROM " + from
			if len(where) > 0 {
				sql += " WHERE " + strings.Join(where, " AND ")
			}
			sql += " GROUP BY _k"
			if bd.RuntimeSet {
				sql += " ORDER BY _k"
			}
			return sql
		}
		q := ReportingBreakdownQueryView{Range: rng.Name}
		if split {
			q.DialectSplit = true
			q.SQLSQLite = build(kexprSQLite)
			q.SQLMySQL = build(kexprMySQL)
		} else {
			q.SQL = build(kexprSQLite)
		}
		v.Queries = append(v.Queries, q)
	}
	return v, nil
}

// pascalIdentifier spells a snake_case declared name as a PascalCase method
// suffix (by_status → ByStatus). Declared names are pattern-validated
// identifiers, so the mapping is mechanical.
func pascalIdentifier(name string) string {
	parts := strings.Split(name, "_")
	for i, p := range parts {
		if p == "" {
			continue
		}
		parts[i] = strings.ToUpper(p[:1]) + p[1:]
	}
	return strings.Join(parts, "")
}

// reportingRoutes collects the app-scope reporting routes: one stats route
// and one route per breakdown region, per reporting host, in backend
// reporting order.
func reportingRoutes(t *Target, be *tir.Backend) ([]ReportingRouteView, error) {
	var out []ReportingRouteView
	for i := range be.Reporting {
		rep := &be.Reporting[i]
		controller, err := t.ControllerName(rep.Entity)
		if err != nil {
			return nil, fmt.Errorf("reporting host %s: %w", rep.Entity, err)
		}
		rv := ReportingRouteView{
			Path:       rep.Stats.Path,
			Controller: controller,
			Method:     "stats",
		}
		for _, bd := range rep.Breakdowns {
			rv.Breakdowns = append(rv.Breakdowns, ReportingRoutePair{
				Path:   bd.Path,
				Method: "breakdown" + pascalIdentifier(bd.Name),
			})
		}
		out = append(out, rv)
	}
	return out, nil
}

// ReportingRouteView is one reporting host's route group for the routes
// overlay: the summary endpoint plus its breakdown regions.
type ReportingRouteView struct {
	Path       string
	Controller string
	Method     string
	Breakdowns []ReportingRoutePair
}

// ReportingRoutePair is one breakdown region's route.
type ReportingRoutePair struct {
	Path   string
	Method string
}
