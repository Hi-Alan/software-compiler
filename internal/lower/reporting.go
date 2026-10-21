package lower

import (
	"fmt"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/naming"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// maxViaDepth is the via chain depth ceiling the pattern validated the first
// hop against (RFC-0018 §6.2, shared with S6c's ViaChain ruling). The
// lowering resolves the full chain — it sees every entity — and re-derives
// the same ceiling here.
const maxViaDepth = 4

// systemDateColumns are the managed timestamps every table carries; either
// is a valid implicit window anchor. They are not declared BIR fields, so
// they never resolve through the contract's field table — the column is the
// convention name itself.
var systemDateColumns = map[string]bool{"created_at": true, "updated_at": true}

// lowerReporting lowers one entity's reporting capability (CapIR
// ReportCapabilities) into the backend's reporting carrier. The pattern
// already validated the declaration against the host (closed sets, field
// resolution, breakdown references, first via hop); what remains here is
// resolution work only the whole document can do: the full via chains, the
// physical columns, and the window arithmetic.
//
// Every failure below is a pipeline-consistency error (KERN-012 family), not
// a declarable input state: the pattern's Expand accepted a declaration this
// lowering cannot resolve, which means the two halves disagree and the
// pipeline must stop.
func (l *lowering) lowerReporting(ec *capir.EntityCapabilities, in *capir.EntityInput, table string) (*tir.EntityReporting, error) {
	rep := ec.Reporting
	out := &tir.EntityReporting{
		Entity: ec.Entity,
		Table:  table,
		Stats: tir.StatsEndpoint{
			Method: "GET",
			Path:   reportingStatsPath(ec),
		},
	}

	for _, r := range rep.Ranges {
		from, to, err := reportingWindowBounds(r)
		if err != nil {
			return nil, fmt.Errorf("lower: entity %q range %q: %w", ec.Entity, r.Name, err)
		}
		out.Ranges = append(out.Ranges, tir.Range{
			Name: r.Name, Label: r.Label, Kind: r.Kind, Period: r.Period,
			WindowDays: r.WindowDays, From: from, To: to,
		})
	}

	metrics := map[string]tir.Metric{}
	for _, m := range rep.Metrics {
		lm, err := l.lowerMetric(ec.Entity, m, in)
		if err != nil {
			return nil, err
		}
		metrics[m.Name] = lm
		out.Metrics = append(out.Metrics, lm)
	}

	dimensions := map[string]capir.DimensionCap{}
	for _, d := range rep.Dimensions {
		dimensions[d.Name] = d
	}
	for _, b := range rep.Breakdowns {
		lb, err := l.lowerBreakdown(ec, in, b, table, metrics, dimensions)
		if err != nil {
			return nil, err
		}
		out.Breakdowns = append(out.Breakdowns, lb)
	}

	return out, nil
}

// reportingStatsPath derives the summary route: the entity's declared
// resource base when a crud endpoint carries a list action, else the
// conventional resource path (a reporting host without crud has no declared
// base — PAT-RPT-WARN-001 told the author the surface degrades). The path
// follows the resource-path convention: no leading slash (the /api prefix is
// transport lexicon the frontend bases carry).
func reportingStatsPath(ec *capir.EntityCapabilities) string {
	for _, ep := range ec.Endpoints {
		for _, a := range ep.Actions {
			if a == "list" {
				return ep.Path + "/stats"
			}
		}
	}
	return naming.ResourcePath(ec.Entity) + "/stats"
}

// reportingWindowBounds turns a named range into the two bounds of its
// window, expressed as offsets from a calendar anchor the generated handler
// computes once per request.
//
//	day   today at 00:00
//	week  Monday of the current week at 00:00
//	month the first of the current month at 00:00
//	year  the first of January at 00:00
//
// Which timezone the anchor evaluates in — and how the stored UTC timestamps
// meet the boundary — is the serving target's contract (the S3b/T2 UTC
// ruling); the IR records only the arithmetic.
//
// The offsets stay in years, months and days rather than being summed into a
// day count, because a month is not thirty days: turning `monthStart + 1
// month` into `monthStart + 30 days` would put the end of February in March.
func reportingWindowBounds(r capir.RangeCap) (from, to tir.Bound, err error) {
	if r.Kind == "rolling" {
		n := r.WindowDays
		if n <= 0 {
			n = 1
		}
		return tir.Bound{Anchor: tir.AnchorDay, Days: -int(n - 1)},
			tir.Bound{Anchor: tir.AnchorDay, Days: 1}, nil
	}
	switch r.Period {
	case "day":
		from, to = tir.Bound{Anchor: tir.AnchorDay}, tir.Bound{Anchor: tir.AnchorDay, Days: 1}
	case "week":
		from, to = tir.Bound{Anchor: tir.AnchorWeek}, tir.Bound{Anchor: tir.AnchorWeek, Days: 7}
	case "month":
		from, to = tir.Bound{Anchor: tir.AnchorMonth}, tir.Bound{Anchor: tir.AnchorMonth, Months: 1}
	case "year":
		from, to = tir.Bound{Anchor: tir.AnchorYear}, tir.Bound{Anchor: tir.AnchorYear, Years: 1}
	case "all":
		return tir.Bound{}, tir.Bound{}, nil
	default:
		return tir.Bound{}, tir.Bound{}, diagnostic.Failf("KERN-012", "period %q is outside the closed set (pipeline inconsistency; the pattern validates it)", r.Period)
	}

	// The offset shifts the whole window, From and To alike: shifting only
	// From would widen the window into "the last two periods" instead of
	// moving it, which is the head error an offset can produce and the one
	// the unit tests pin down.
	if r.Offset != 0 {
		from = shiftBound(from, r.Period, r.Offset)
		to = shiftBound(to, r.Period, r.Offset)
	}
	return from, to, nil
}

// shiftBound moves one side of a window by whole periods. Both sides move by
// the same step. Rolling and unbounded ranges never reach here with an
// offset (the pattern rejects the declaration), so the default is a
// deliberate no-op rather than a silent correction.
func shiftBound(b tir.Bound, period string, offset int) tir.Bound {
	switch period {
	case "day":
		b.Days += offset
	case "week":
		b.Days += 7 * offset
	case "month":
		b.Months += offset
	case "year":
		b.Years += offset
	}
	return b
}

// lowerMetric resolves one metric to its column face: the aggregate's
// subject column (count reads rows, not a column), the window anchor
// column, and the scope predicates resolved to columns.
func (l *lowering) lowerMetric(entity string, m capir.MetricCap, in *capir.EntityInput) (tir.Metric, error) {
	if m.Expression != "" {
		// The pattern rejects expression metrics with EXPR-PROJ-001 while
		// CEL→SQL is pending (S7a); one reaching the lowering is a pipeline
		// inconsistency, not a declarable state.
		return tir.Metric{}, diagnostic.Failf("KERN-012", "lower: entity %q metric %q carries an expression metric; the pattern must have rejected it", entity, m.Name)
	}
	out := tir.Metric{
		Name: m.Name, Label: m.Label, Agg: m.Agg, Unit: m.Unit,
	}
	if m.Agg != "count" {
		f := l.field(in, m.Field)
		if f == nil {
			return tir.Metric{}, diagnostic.Failf("KERN-012", "lower: entity %q metric %q reads field %q which the input contract does not carry", entity, m.Name, m.Field)
		}
		out.Column = columnFor(f)
	}
	dateColumn, err := l.dateColumn(entity, m.Name, in, m.DateField)
	if err != nil {
		return tir.Metric{}, err
	}
	out.DateColumn = dateColumn
	for i, f := range m.Filter {
		fl := l.field(in, f.Field)
		if fl == nil {
			return tir.Metric{}, diagnostic.Failf("KERN-012", "lower: entity %q metric %q filter[%d] reads field %q which the input contract does not carry", entity, m.Name, i, f.Field)
		}
		out.Filter = append(out.Filter, tir.MetricFilter{
			Column: columnFor(fl), Type: fl.Type, Op: f.Op,
			Values: append([]string(nil), f.Values...),
		})
	}
	return out, nil
}

// dateColumn resolves the window anchor: a declared date/datetime field's
// column, or a system timestamp's convention name.
func (l *lowering) dateColumn(entity, metric string, in *capir.EntityInput, dateField string) (string, error) {
	if dateField == "" {
		dateField = "created_at"
	}
	if systemDateColumns[dateField] {
		return dateField, nil
	}
	f := l.field(in, dateField)
	if f == nil {
		return "", diagnostic.Failf("KERN-012", "lower: entity %q metric %q anchors on %q which the input contract does not carry", entity, metric, dateField)
	}
	return columnFor(f), nil
}

// lowerBreakdown resolves one declared grouping against the whole document:
// the metric it references, the dimension it groups by, and — through the
// via chain when one is declared — the JOIN legs, the grouping column and
// the closed key set the handler will zero-fill over.
func (l *lowering) lowerBreakdown(ec *capir.EntityCapabilities, in *capir.EntityInput, b capir.BreakdownCap, table string, metrics map[string]tir.Metric, dimensions map[string]capir.DimensionCap) (tir.Breakdown, error) {
	metric, ok := metrics[b.Metric]
	if !ok {
		return tir.Breakdown{}, diagnostic.Failf("KERN-012", "lower: entity %q breakdown %q references metric %q which the same host's metrics do not declare", ec.Entity, b.Name, b.Metric)
	}
	d, ok := dimensions[b.GroupBy]
	if !ok {
		return tir.Breakdown{}, diagnostic.Failf("KERN-012", "lower: entity %q breakdown %q groups by %q which the same host's dimensions do not declare", ec.Entity, b.Name, b.GroupBy)
	}
	out := tir.Breakdown{
		Name: b.Name, Label: b.Label,
		Path:    reportingBreakdownPath(ec, b.Name),
		Metric:  metric,
		GroupBy: d.Name, GroupLabel: d.Label,
	}

	switch {
	case d.Via != "":
		if err := l.lowerViaChain(ec, in, d, table, &out); err != nil {
			return tir.Breakdown{}, err
		}
	case d.Bucket != "":
		f := l.field(in, d.Field)
		if f == nil {
			return tir.Breakdown{}, diagnostic.Failf("KERN-012", "lower: entity %q dimension %q buckets %q which the input contract does not carry", ec.Entity, d.Name, d.Field)
		}
		out.GroupColumn = columnFor(f)
		out.GroupType = f.Type
		out.Bucket = d.Bucket
		out.RuntimeSet = true
	default:
		f := l.field(in, d.Field)
		if f == nil {
			return tir.Breakdown{}, diagnostic.Failf("KERN-012", "lower: entity %q dimension %q groups %q which the input contract does not carry", ec.Entity, d.Name, d.Field)
		}
		out.GroupColumn = columnFor(f)
		out.GroupType = f.Type
		switch f.Type {
		case "boolean":
			out.Keys = []string{"true", "false"}
		case "enum":
			out.Keys = append([]string(nil), f.Values...)
		default:
			return tir.Breakdown{}, diagnostic.Failf("KERN-012", "lower: entity %q dimension %q groups a %s field; only enum and boolean are groupable without via or bucket", ec.Entity, d.Name, f.Type)
		}
	}
	return out, nil
}

// lowerViaChain resolves the dimension's dotted via path onto LEFT JOIN legs
// and the terminal grouping column. Every hop must be a reference field on
// the entity the previous hop landed on (many-to-one, grain-preserving:
// the metric keeps counting host rows); the chain may land on an enum or
// boolean field (closed key set) or a reference (runtime set). The pattern
// validated the first hop against the host; the lowering resolves the rest
// and re-derives the same depth ceiling.
func (l *lowering) lowerViaChain(ec *capir.EntityCapabilities, in *capir.EntityInput, d capir.DimensionCap, table string, out *tir.Breakdown) error {
	hops := strings.Split(d.Via, ".")
	if len(hops) > maxViaDepth {
		return diagnostic.Failf("PAT-RPT-002", "lower: entity %q dimension %q via chain has %d hops; the ceiling is %d", ec.Entity, d.Name, len(hops), maxViaDepth)
	}
	curEntity := ec.Entity
	curEntityInput := in
	parentRef := table
	used := map[string]bool{}
	for i, hop := range hops {
		f := l.field(curEntityInput, hop)
		if f == nil || f.Reference == nil {
			return diagnostic.Failf("PAT-RPT-002", "lower: entity %q dimension %q via hop %d (%q) does not resolve to a reference field on %q", ec.Entity, d.Name, i+1, hop, curEntity)
		}
		alias := naming.ToSnake(hop)
		for used[alias] {
			alias += "_j"
		}
		used[alias] = true
		target := f.Reference.Target
		out.Joins = append(out.Joins, tir.ReportingJoin{
			Table: naming.TableName(target),
			Alias: alias,
			On:    fmt.Sprintf("%s.%s = %s.id", parentRef, naming.FKName(target), alias),
		})
		parentRef = alias
		curEntity = target
		curEntityInput = l.byName[target]
		if curEntityInput == nil {
			return diagnostic.Failf("KERN-012", "lower: entity %q dimension %q via hop %d targets %q which the input contract does not carry", ec.Entity, d.Name, i+1, target)
		}
	}
	g := l.field(curEntityInput, d.Field)
	if g == nil {
		return diagnostic.Failf("PAT-RPT-002", "lower: entity %q dimension %q groups %q which the via target %q does not declare", ec.Entity, d.Name, d.Field, curEntity)
	}
	out.GroupColumn = parentRef + "." + columnFor(g)
	out.GroupType = g.Type
	switch g.Type {
	case "boolean":
		out.Keys = []string{"true", "false"}
	case "enum":
		out.Keys = append([]string(nil), g.Values...)
	case "reference":
		out.RuntimeSet = true
	default:
		return diagnostic.Failf("PAT-RPT-002", "lower: entity %q dimension %q lands on a %s field via %q; a via chain may only land on an enum, boolean, or reference field", ec.Entity, d.Name, g.Type, d.Via)
	}
	return nil
}

// reportingBreakdownPath derives one breakdown's route: the entity's
// declared resource base plus the breakdown segment (no leading slash, same
// convention as the resource paths).
func reportingBreakdownPath(ec *capir.EntityCapabilities, name string) string {
	for _, ep := range ec.Endpoints {
		for _, a := range ep.Actions {
			if a == "list" {
				return ep.Path + "/breakdowns/" + name
			}
		}
	}
	return naming.ResourcePath(ec.Entity) + "/breakdowns/" + name
}
