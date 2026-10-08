package tir2

// Reporting carriers (S4-B, RFC-0018): one host entity's reporting capability
// as the target will serve it — named time ranges with their resolved window
// arithmetic, metrics resolved to columns, and breakdowns resolved to a
// grouping column (or a JOIN chain plus one), with the closed key set when
// the grouping axis is declarable.
//
// The sc-mini discipline carries over unchanged: structural facts only, no
// storage-dialect spelling. A metric's Agg is the semantic closed-set value
// (count/count_distinct/sum/avg/median/min/max) the target vocabulary spells
// (storage.aggregates); a dimension's Bucket is the semantic granularity the
// target vocabulary spells (storage.buckets); a window bound is calendar
// arithmetic — which anchor, how far — never a formatted date. GroupColumn /
// DateColumn are physical columns derived by the lowering (structural facts
// like Entity.Table), and Type fields carry declared BIR type names.

// The calendar anchors a window bound may be measured from. Both the
// lowering and the pipeline switch on these values, so they are named once
// here rather than spelled twice.
const (
	AnchorDay   = "day"
	AnchorWeek  = "week"
	AnchorMonth = "month"
	AnchorYear  = "year"
)

// EntityReporting is one host entity's lowered reporting capability
// (CapIR ReportCapabilities). Present on Backend.Reporting only when the
// entity declares metrics (and therefore ranges — the pattern rejects one
// without the other).
type EntityReporting struct {
	// Entity / Table are the host entity and its physical table (the metric
	// source; every metric aggregates rows of this table).
	Entity string `yaml:"entity"`
	Table  string `yaml:"table"`
	// Stats is the summary endpoint serving the range × metric matrix.
	Stats StatsEndpoint `yaml:"stats"`
	// Ranges are the named windows every metric aggregates over, in
	// declaration order.
	Ranges []Range `yaml:"ranges"`
	// Metrics are the resolved measures, in declaration order.
	Metrics []Metric `yaml:"metrics"`
	// Breakdowns are the resolved grouping regions, in declaration order.
	Breakdowns []Breakdown `yaml:"breakdowns,omitempty"`
}

// StatsEndpoint is the summary endpoint's route face. The path follows the
// resource's conventional base (naming.ResourcePath) plus the stats segment;
// the /api prefix is transport lexicon the frontend bases carry.
type StatsEndpoint struct {
	// Method is the HTTP verb (transport-standard, not a target spelling).
	Method string `yaml:"method"`
	Path   string `yaml:"path"`
}

// Range is a time window as the target will evaluate it.
type Range struct {
	Name       string `yaml:"name"`
	Label      string `yaml:"label,omitempty"`
	Kind       string `yaml:"kind"`
	Period     string `yaml:"period"`
	WindowDays int64  `yaml:"window_days,omitempty"`
	// From and To are the window's half-open bounds [from, to), each
	// expressed as an offset from a named calendar anchor. The IR records
	// the arithmetic — which anchor, how far from it — and the target spells
	// the result in its own language, which is why no bound here is a source
	// fragment.
	//
	// The window is half-open on purpose: a record timestamped exactly at a
	// boundary belongs to one range and not to its neighbour, which is the
	// property that makes a week and the following week add up.
	From Bound `yaml:"from"`
	To   Bound `yaml:"to"`
}

// Bound is one side of a time window.
//
// An empty Anchor means that side is unbounded. Years, Months and Days are
// kept apart rather than summed into days because a month is not thirty days
// and a year is not 365: the offsets are handed to the target as calendar
// arithmetic, which is the only arithmetic that keeps a month-long window a
// month long.
type Bound struct {
	// Anchor names the calendar instant the offsets are measured from: one
	// of day, week, month or year. The identifier a target gives it is the
	// target's business.
	Anchor string `yaml:"anchor,omitempty"`
	Years  int    `yaml:"years,omitempty"`
	Months int    `yaml:"months,omitempty"`
	Days   int    `yaml:"days,omitempty"`
}

// Metric is one derived measure as the target will aggregate it.
type Metric struct {
	Name  string `yaml:"name"`
	Label string `yaml:"label,omitempty"`
	// Agg is the semantic closed-set value; the target vocabulary
	// (storage.aggregates) owns its spelling.
	Agg string `yaml:"agg"`
	// Column is the physical column the aggregate reads. count counts rows
	// and reads no column (empty); count_distinct on a reference reads the
	// foreign key column.
	Column string `yaml:"column,omitempty"`
	// DateColumn is the physical column the range window applies to (the
	// declared date_field, defaulting to created_at).
	DateColumn string `yaml:"date_column"`
	Unit       string `yaml:"unit,omitempty"`
	// Filter is the measure's scope, resolved to columns. Entries AND
	// together with each other and with the time window.
	Filter []MetricFilter `yaml:"filter,omitempty"`
}

// MetricFilter is one scope predicate on a metric, resolved to its column.
// Type keeps the field's declared BIR type so the render layer can spell both
// the comparison and the emptiness test the way the column is stored.
type MetricFilter struct {
	Column string   `yaml:"column"`
	Type   string   `yaml:"type"`
	Op     string   `yaml:"op"`
	Values []string `yaml:"values,omitempty"`
}

// Breakdown is one grouping region, target-shaped: one metric and the column
// it is split by. GroupColumn and GroupType are structural facts — which
// column, what declared type — never the SQL that reads them; the render
// layer spells the comparison and the bucketing, exactly as it does for a
// metric's filter.
type Breakdown struct {
	Name    string `yaml:"name"`
	Label   string `yaml:"label,omitempty"`
	Path    string `yaml:"path"`
	Metric  Metric `yaml:"metric"`
	GroupBy string `yaml:"group_by"`
	// GroupLabel is the dimension's label — the heading of the region.
	GroupLabel string `yaml:"group_label"`
	// GroupColumn is the storage column the GROUP BY reads: on the metric
	// table (plain and bucket modes) or on the final join alias (via mode).
	// Empty on a non-groupable dimension never reaches here — the pattern
	// and the lowering reject it.
	GroupColumn string `yaml:"group_column"`
	// GroupType is the declared BIR type of the grouping field.
	GroupType string `yaml:"group_type"`
	// Bucket names a time-bucket granularity when the dimension buckets a
	// temporal field (semantic closed set; spelled by storage.buckets).
	Bucket string `yaml:"bucket,omitempty"`
	// Joins are the LEFT JOIN legs a via chain contributes, in hop order.
	// Empty in plain and bucket modes.
	Joins []ReportingJoin `yaml:"joins,omitempty"`
	// RuntimeSet means the row keys come from the query, not a declared
	// closed set — bucket and via-to-reference dimensions.
	RuntimeSet bool `yaml:"runtime_set,omitempty"`
	// Keys is the declared closed set for enum/boolean dimensions (and for
	// via chains landing on one). Empty when RuntimeSet is true.
	Keys []string `yaml:"keys,omitempty"`
}

// ReportingJoin is one LEFT JOIN leg of a via chain: hop to Table under
// Alias, matching the parent side's foreign key column against the joined
// table's primary key. Alias is field-derived by the lowering so a
// self-referencing chain cannot collide with its own base table.
type ReportingJoin struct {
	Table string `yaml:"table"`
	Alias string `yaml:"alias"`
	On    string `yaml:"on"`
}
