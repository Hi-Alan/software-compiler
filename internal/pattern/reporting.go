package pattern

import (
	"fmt"
	"regexp"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/expression"
)

// ReportingPattern declares the read-model reporting capability on a host
// entity (RFC-0018): metrics (aggregations over a closed agg set), named
// time ranges, grouping dimensions, and breakdowns that reference one metric
// and one dimension by name. It does NOT grant visibility — only permission
// patterns control that. The free-DSL `expression` metric form of the draft
// registry is gone; the expression form is CEL (owner ruling 2026-10-05) and
// errors out until the CEL→SQL projector lands (S7a).
type ReportingPattern struct{}

func (ReportingPattern) Name() string    { return "reporting" }
func (ReportingPattern) Slots() []string { return []string{"metrics", "dimensions", "filters"} }

// Requires returns empty — reporting can compose with any entity; CRUD
// dependency is a convention reported by PAT-RPT-WARN-001, not enforced at
// the Pattern interface level.
func (ReportingPattern) Requires() []string { return nil }

// reportConfig mirrors reporting.yaml's param schema. Both tag vocabularies
// are declared because decodeParams re-marshals through JSON while the
// registry merge path reads YAML.
type reportConfig struct {
	Metrics     []metricParam    `yaml:"metrics" json:"metrics"`
	Ranges      []rangeParam     `yaml:"ranges" json:"ranges"`
	Dimensions  []dimensionParam `yaml:"dimensions" json:"dimensions"`
	Breakdowns  []breakdownParam `yaml:"breakdowns" json:"breakdowns"`
	Filters     []filterParam    `yaml:"filters" json:"filters"`
	MaxPageSize *int64           `yaml:"max_page_size" json:"max_page_size"`
	SortFields  []string         `yaml:"sort_fields" json:"sort_fields"`
}

type metricParam struct {
	Name       string              `yaml:"name" json:"name"`
	Label      string              `yaml:"label,omitempty" json:"label,omitempty"`
	Agg        string              `yaml:"agg,omitempty" json:"agg,omitempty"`
	Field      string              `yaml:"field,omitempty" json:"field,omitempty"`
	DateField  string              `yaml:"date_field,omitempty" json:"date_field,omitempty"`
	Unit       string              `yaml:"unit,omitempty" json:"unit,omitempty"`
	Filter     []metricFilterParam `yaml:"filter,omitempty" json:"filter,omitempty"`
	Expression string              `yaml:"expression,omitempty" json:"expression,omitempty"`
}

type metricFilterParam struct {
	Field  string   `yaml:"field" json:"field"`
	Op     string   `yaml:"op" json:"op"`
	Values []string `yaml:"values,omitempty" json:"values,omitempty"`
}

type rangeParam struct {
	Name       string `yaml:"name" json:"name"`
	Label      string `yaml:"label,omitempty" json:"label,omitempty"`
	Kind       string `yaml:"kind,omitempty" json:"kind,omitempty"`
	Period     string `yaml:"period" json:"period"`
	WindowDays *int64 `yaml:"window_days,omitempty" json:"window_days,omitempty"`
	Offset     *int   `yaml:"offset,omitempty" json:"offset,omitempty"`
}

type dimensionParam struct {
	Name   string `yaml:"name" json:"name"`
	Label  string `yaml:"label,omitempty" json:"label,omitempty"`
	Field  string `yaml:"field" json:"field"`
	Via    string `yaml:"via,omitempty" json:"via,omitempty"`
	Bucket string `yaml:"bucket,omitempty" json:"bucket,omitempty"`
}

type breakdownParam struct {
	Name    string `yaml:"name" json:"name"`
	Label   string `yaml:"label,omitempty" json:"label,omitempty"`
	Metric  string `yaml:"metric" json:"metric"`
	GroupBy string `yaml:"group_by" json:"group_by"`
}

type filterParam struct {
	Field    string `yaml:"field" json:"field"`
	Operator string `yaml:"operator" json:"operator"`
}

// namePattern is the identifier shape every metric / range / dimension /
// breakdown name must match (S2a mapping: MET-003/008/020).
var namePattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// The agg closed set (RFC-0018 §4.2).
var reportAggs = map[string]bool{
	"count": true, "count_distinct": true, "sum": true,
	"avg": true, "median": true, "min": true, "max": true,
}

// The metric.filter operator subset (RFC-0018 §4.1). ref_is_sentinel is
// deliberately excluded: it drives form reveal behavior, and a measure
// silently skipping sentinel rows would be a second definition of "what
// counts".
var reportFilterOps = map[string]bool{
	"equals": true, "not_equals": true, "one_of": true,
	"is_empty": true, "is_not_empty": true,
	"is_true": true, "is_false": true,
	"greater_than": true, "less_than": true,
}

// numericFieldTypes are the field types sum/avg/median may aggregate.
var numericFieldTypes = map[string]bool{
	"integer": true, "bigint": true, "decimal": true,
	"money": true, "quantity": true,
}

// temporalFieldTypes are the types a window anchor or a bucket may sit on.
var temporalFieldTypes = map[string]bool{"date": true, "datetime": true}

// reportPeriods / reportRangeKinds / reportBuckets are the range and bucket
// closed sets (RFC-0018 §5.1 / §6.3).
var reportPeriods = map[string]bool{"day": true, "week": true, "month": true, "year": true, "all": true}
var reportRangeKinds = map[string]bool{"": true, "calendar": true, "rolling": true}
var reportBuckets = map[string]bool{"day": true, "week": true, "month": true, "quarter": true, "year": true}

// systemDateFields are the managed timestamps the lowering injects on every
// table; either is a valid implicit window anchor.
var systemDateFields = map[string]bool{"created_at": true, "updated_at": true}

// maxViaDepth is the via chain depth ceiling (RFC-0018 §6.2, shared with
// S6c's ViaChain ruling). Only many-to-one hops are expressible: every hop
// must be a reference field. Enforced by the lowering, which sees every
// entity and can resolve the whole chain.
const maxViaDepth = 4

// validRequestOp keeps the request-side filter operator set for the
// filters/sort_fields request surface, which is carried verbatim until DP L3
// grows a reporting consumer (00-decisions §4).
func validRequestOp(op string) bool {
	switch op {
	case "eq", "neq", "gt", "lt", "gte", "lte", "in":
		return true
	default:
		return false
	}
}

// hostField is the field view validation needs: declared type plus the
// reference target, read from the expansion context's host entity.
type hostField struct {
	Type   string
	Target string
	Enum   []string
}

func p_hostFields(ctx ExpandContext) map[string]hostField {
	out := make(map[string]hostField, len(ctx.Entity.Fields))
	for _, f := range ctx.Entity.Fields {
		out[f.Name] = hostField{Type: f.Type, Target: f.Target, Enum: f.Values}
	}
	return out
}

// Expand validates the reporting declaration against the host entity and
// projects it into CapIR. Every diagnostic below is a compile error: the
// pattern layer is where a metric that counts nothing should die, not in a
// rendered endpoint that silently returns the wrong number.
func (ReportingPattern) Expand(ctx ExpandContext) (capir.EntityCapabilities, error) {
	cfg := reportConfig{}
	if err := decodeParams("reporting", ctx.Params, &cfg); err != nil {
		return capir.EntityCapabilities{}, diagnostic.Wrapf("PAT-002", err, "entity %s: pattern reporting", ctx.Entity.Name)
	}
	fields := p_hostFields(ctx)
	entity := ctx.Entity.Name

	// Metrics without ranges and ranges without metrics are both broken
	// declarations (MET-001/002 → PAT-RPT-022/023): a metric is only
	// meaningful against a window, and a window with nothing to measure is
	// dead vocabulary.
	if len(cfg.Metrics) > 0 && len(cfg.Ranges) == 0 {
		return capir.EntityCapabilities{}, diagnostic.Failf("PAT-RPT-022",
			"entity %s: %d metrics are declared but no time ranges are; a metric is only meaningful against a window",
			entity, len(cfg.Metrics))
	}
	if len(cfg.Ranges) > 0 && len(cfg.Metrics) == 0 {
		return capir.EntityCapabilities{}, diagnostic.Failf("PAT-RPT-023",
			"entity %s: %d time ranges are declared but no metrics are",
			entity, len(cfg.Ranges))
	}

	ranges, err := p_ranges(entity, cfg)
	if err != nil {
		return capir.EntityCapabilities{}, err
	}
	metrics, err := p_metrics(entity, cfg, fields)
	if err != nil {
		return capir.EntityCapabilities{}, err
	}
	dimensions, err := p_dimensions(entity, cfg, fields)
	if err != nil {
		return capir.EntityCapabilities{}, err
	}
	breakdowns, err := p_breakdowns(entity, cfg, metrics, dimensions)
	if err != nil {
		return capir.EntityCapabilities{}, err
	}

	caps := capir.EntityCapabilities{
		Entity:    entity,
		Reporting: &capir.ReportCapabilities{},
	}
	patternNames := make([]string, len(ctx.Patterns))
	for i, pr := range ctx.Patterns {
		patternNames[i] = pr.Name
	}
	caps.Patterns = append(caps.Patterns, patternNames...)
	caps.Reporting.Metrics = metrics
	caps.Reporting.Ranges = ranges
	caps.Reporting.Dimensions = dimensions
	caps.Reporting.Breakdowns = breakdowns

	for i, f := range cfg.Filters {
		if f.Field == "" {
			return capir.EntityCapabilities{}, diagnostic.Failf("PAT-RPT-011",
				"entity %s: reporting.filters[%d] has empty field", entity, i)
		}
		if !validRequestOp(f.Operator) {
			return capir.EntityCapabilities{}, diagnostic.Failf("PAT-RPT-011",
				"entity %s: reporting.filters[%d].operator %q is not one of [eq, neq, gt, lt, gte, lte, in]",
				entity, i, f.Operator)
		}
		caps.Reporting.Filters = append(caps.Reporting.Filters, capir.FilterCap{Field: f.Field, Operator: f.Operator})
	}
	if cfg.MaxPageSize != nil {
		caps.Reporting.MaxPageSize = *cfg.MaxPageSize
	}
	if len(cfg.SortFields) > 0 {
		caps.Reporting.SortFields = append([]string(nil), cfg.SortFields...)
	}
	var warn error
	if !hasCrudPattern(ctx.Patterns) {
		warn = patternWarning("reporting", entity, "PAT-RPT-WARN-001",
			"reporting is declared on a host without crud, so query results degrade")
	}
	return caps, warn
}

// p_ranges validates and projects the range declarations. window_days is
// rolling-only and must be positive (MET-007 → PAT-RPT-026); offset on
// period all and on rolling ranges are rejected (MET-017/018 →
// PAT-RPT-018/019) — the lowering must never improvise a meaning for them.
func p_ranges(entity string, cfg reportConfig) ([]capir.RangeCap, error) {
	seen := map[string]bool{}
	out := make([]capir.RangeCap, 0, len(cfg.Ranges))
	for i, r := range cfg.Ranges {
		path := fmt.Sprintf("entity %s: reporting.ranges[%d] (%s)", entity, i, r.Name)
		if !namePattern.MatchString(r.Name) {
			return nil, diagnostic.Failf("PAT-RPT-020", "%s: name %q must match ^[a-z][a-z0-9_]*$", path, r.Name)
		}
		if seen[r.Name] {
			return nil, diagnostic.Failf("PAT-RPT-021", "%s: duplicate range name %q", path, r.Name)
		}
		seen[r.Name] = true
		if !reportPeriods[r.Period] {
			return nil, diagnostic.Failf("PAT-RPT-024", "%s: period %q is outside the closed set day|week|month|year|all", path, r.Period)
		}
		if !reportRangeKinds[r.Kind] {
			return nil, diagnostic.Failf("PAT-RPT-025", "%s: kind %q must be one of calendar|rolling", path, r.Kind)
		}
		kind := r.Kind
		if kind == "" {
			kind = "calendar"
		}
		if kind == "rolling" {
			if r.WindowDays == nil || *r.WindowDays <= 0 {
				return nil, diagnostic.Failf("PAT-RPT-026", "%s: rolling range must declare a positive window_days", path)
			}
			if r.Offset != nil && *r.Offset != 0 {
				return nil, diagnostic.Failf("PAT-RPT-019", "%s: combines kind rolling with offset %d; a rolling window is anchored to today and has no period edge to shift",
					path, *r.Offset)
			}
		}
		if r.Offset != nil && *r.Offset != 0 && r.Period == "all" {
			return nil, diagnostic.Failf("PAT-RPT-018", "%s: declares offset on period all; an unbounded window has no edge to shift", path)
		}
		out = append(out, capir.RangeCap{
			Name:       r.Name,
			Label:      r.Label,
			Kind:       kind,
			Period:     r.Period,
			WindowDays: int64OrZero(r.WindowDays),
			Offset:     intOrZero(r.Offset),
		})
	}
	return out, nil
}

func int64OrZero(p *int64) int64 {
	if p == nil {
		return 0
	}
	return *p
}

func intOrZero(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}

// p_metrics validates and projects the metric declarations. Combination
// legality mirrors sc-mini's CheckAggField (agg_rule.go): count must not
// name a field, every other agg requires one, count_distinct is only
// meaningful on reference|enum, sum/avg/median require numeric fields, and
// min/max carry no type gate.
func p_metrics(entity string, cfg reportConfig, fields map[string]hostField) ([]capir.MetricCap, error) {
	seen := map[string]bool{}
	out := make([]capir.MetricCap, 0, len(cfg.Metrics))
	for i, m := range cfg.Metrics {
		path := fmt.Sprintf("entity %s: reporting.metrics[%d] (%s)", entity, i, m.Name)
		if !namePattern.MatchString(m.Name) {
			return nil, diagnostic.Failf("PAT-RPT-004", "%s: name %q must match ^[a-z][a-z0-9_]*$", path, m.Name)
		}
		if seen[m.Name] {
			return nil, diagnostic.Failf("PAT-RPT-005", "%s: duplicate metric name %q", path, m.Name)
		}
		seen[m.Name] = true

		if m.Expression != "" {
			// The CEL form is mutually exclusive with agg/field (owner ruling
			// 2026-10-05). Syntax/type is checked first so the author gets a
			// precise CEL error; then the projection gate fires: CEL→SQL is
			// explicitly pending (S7a), so declaring an expression metric
			// today is a compile error — never a silent fallback, never a
			// dead declaration that lowers to nothing.
			if m.Agg != "" || m.Field != "" {
				return nil, diagnostic.Failf("PAT-RPT-003", "%s: expression and agg/field are mutually exclusive; pick one metric form", path)
			}
			for fi, f := range m.Filter {
				if _, err := p_metricFilter(entity, m.Name, fi, f, fields); err != nil {
					return nil, err
				}
			}
			if err := expression.Check(m.Expression, p_celFieldTypes(fields), expression.TypeInt); err != nil {
				return nil, fmt.Errorf("%s: %w", path, err)
			}
			return nil, diagnostic.Failf("EXPR-PROJ-001", "%s: CEL metric expressions cannot be projected to SQL yet; the CEL→SQL compiler is pending (S7a), so an expression metric cannot lower — declare an agg/field metric instead", path)
		}

		if !reportAggs[m.Agg] {
			return nil, diagnostic.Failf("PAT-RPT-003", "%s: agg %q is outside the closed set count|count_distinct|sum|avg|median|min|max", path, m.Agg)
		}
		if m.Agg == "count" {
			if m.Field != "" {
				return nil, diagnostic.Failf("PAT-RPT-007", "%s: agg count counts rows and must not name a field (got %q); use count_distinct to count a field's values", path, m.Field)
			}
		} else {
			if m.Field == "" {
				return nil, diagnostic.Failf("PAT-RPT-007", "%s: agg %s requires a field", path, m.Agg)
			}
			f, ok := fields[m.Field]
			if !ok {
				return nil, diagnostic.Failf("PAT-RPT-001", "%s: field %s.%s is not declared", path, entity, m.Field)
			}
			switch {
			case m.Agg == "count_distinct" && f.Type != "reference" && f.Type != "enum":
				return nil, diagnostic.Failf("PAT-RPT-009", "%s: count_distinct on %s.%s (type %s) is not meaningful; distinct counting applies to reference or enum fields",
					path, entity, m.Field, f.Type)
			case (m.Agg == "sum" || m.Agg == "avg" || m.Agg == "median") && !numericFieldTypes[f.Type]:
				return nil, diagnostic.Failf("PAT-RPT-010", "%s: agg %s requires a numeric field, but %s.%s has type %s",
					path, m.Agg, entity, m.Field, f.Type)
			}
		}

		anchor := m.DateField
		if anchor == "" {
			anchor = "created_at"
		}
		if af, ok := fields[anchor]; ok {
			if !temporalFieldTypes[af.Type] {
				return nil, diagnostic.Failf("PAT-RPT-008", "%s: date_field %s.%s has type %s; a time window needs a date or datetime field",
					path, entity, anchor, af.Type)
			}
		} else if !systemDateFields[anchor] {
			return nil, diagnostic.Failf("PAT-RPT-008", "%s: date_field %s.%s is not declared", path, entity, anchor)
		}

		cap := capir.MetricCap{
			Name: m.Name, Label: m.Label, Agg: m.Agg, Field: m.Field,
			DateField: anchor, Unit: m.Unit,
		}
		for fi, f := range m.Filter {
			mf, err := p_metricFilter(entity, m.Name, fi, f, fields)
			if err != nil {
				return nil, err
			}
			cap.Filter = append(cap.Filter, mf)
		}
		out = append(out, cap)
	}
	return out, nil
}

// p_metricFilter validates one scope predicate: op in the closed subset,
// field resolvable on the host, comparison ops typed and valued. All the
// ways to write an unusable scope predicate share PAT-RPT-011 (MET-019).
func p_metricFilter(entity, metric string, index int, f metricFilterParam, fields map[string]hostField) (capir.MetricFilterCap, error) {
	path := fmt.Sprintf("entity %s: metric %s filter[%d] (%s)", entity, metric, index, f.Field)
	if !reportFilterOps[f.Op] {
		return capir.MetricFilterCap{}, diagnostic.Failf("PAT-RPT-011", "%s: op %q is outside the allowed subset equals|not_equals|one_of|is_empty|is_not_empty|is_true|is_false|greater_than|less_than (ref_is_sentinel is excluded: a measure counts rows, it does not drive form behaviour)",
			path, f.Op)
	}
	fl, ok := fields[f.Field]
	if !ok {
		return capir.MetricFilterCap{}, diagnostic.Failf("PAT-RPT-011", "%s: field %s.%s is not declared", path, entity, f.Field)
	}
	if f.Op == "greater_than" || f.Op == "less_than" {
		if !numericFieldTypes[fl.Type] && !temporalFieldTypes[fl.Type] {
			return capir.MetricFilterCap{}, diagnostic.Failf("PAT-RPT-011", "%s: op %s applies to numeric or temporal fields, but %s.%s has type %s",
				path, f.Op, entity, f.Field, fl.Type)
		}
	}
	switch f.Op {
	case "equals", "not_equals", "one_of", "greater_than", "less_than":
		if len(f.Values) == 0 {
			return capir.MetricFilterCap{}, diagnostic.Failf("PAT-RPT-011", "%s: op %s requires values", path, f.Op)
		}
	}
	return capir.MetricFilterCap{Field: f.Field, Op: f.Op, Values: append([]string(nil), f.Values...)}, nil
}

// p_celFieldTypes maps the host's declared field types onto the CEL scalar
// type vocabulary. Numeric composites (decimal/money/quantity) map to int:
// the metric expression form's arithmetic is integral until S7a defines the
// projection contract; the mapping is validation best-effort only, since a
// declared expression metric cannot compile past EXPR-PROJ-001 today.
func p_celFieldTypes(fields map[string]hostField) map[string]expression.Type {
	out := make(map[string]expression.Type, len(fields)+2)
	for name, f := range fields {
		switch f.Type {
		case "integer", "bigint", "decimal", "money", "quantity", "reference":
			out[name] = expression.TypeInt
		case "boolean":
			out[name] = expression.TypeBool
		default:
			out[name] = expression.TypeString
		}
	}
	out["created_at"] = expression.TypeString
	out["updated_at"] = expression.TypeString
	return out
}

// p_dimensions validates and projects the grouping axes. The three modes are
// mutually exclusive (via + bucket → PAT-RPT-002, MET-021's conflict arm).
func p_dimensions(entity string, cfg reportConfig, fields map[string]hostField) ([]capir.DimensionCap, error) {
	seen := map[string]bool{}
	out := make([]capir.DimensionCap, 0, len(cfg.Dimensions))
	for i, d := range cfg.Dimensions {
		path := fmt.Sprintf("entity %s: reporting.dimensions[%d] (%s)", entity, i, d.Name)
		if !namePattern.MatchString(d.Name) {
			return nil, diagnostic.Failf("PAT-RPT-012", "%s: name %q must match ^[a-z][a-z0-9_]*$", path, d.Name)
		}
		if seen[d.Name] {
			return nil, diagnostic.Failf("PAT-RPT-012", "%s: duplicate dimension name %q", path, d.Name)
		}
		seen[d.Name] = true

		if d.Via != "" && d.Bucket != "" {
			return nil, diagnostic.Failf("PAT-RPT-002", "%s: declares both via and bucket; pick one grouping mode", path)
		}
		switch {
		case d.Via != "":
			// Via mode: `via` names a reference field on the host (the first
			// hop); `field` lives on the via target entity and resolves at the
			// lowering, which sees every entity (via chain depth ≤ 4,
			// many-to-one only — PAT-RPT-002 names depth violations there).
			vf, ok := fields[d.Via]
			if !ok {
				return nil, diagnostic.Failf("PAT-RPT-002", "%s: via %s.%s is not declared", path, entity, d.Via)
			}
			if vf.Type != "reference" {
				return nil, diagnostic.Failf("PAT-RPT-002", "%s: via %s.%s must be a reference field (got %s)",
					path, entity, d.Via, vf.Type)
			}
		case d.Bucket != "":
			f, ok := fields[d.Field]
			if !ok {
				return nil, diagnostic.Failf("PAT-RPT-002", "%s: field %s.%s is not declared", path, entity, d.Field)
			}
			if !reportBuckets[d.Bucket] {
				return nil, diagnostic.Failf("PAT-RPT-013", "%s: bucket %q is outside the closed set day|week|month|quarter|year", path, d.Bucket)
			}
			if !temporalFieldTypes[f.Type] {
				return nil, diagnostic.Failf("PAT-RPT-013", "%s: buckets %s.%s (type %s); bucket applies only to date or datetime fields",
					path, entity, d.Field, f.Type)
			}
		default:
			f, ok := fields[d.Field]
			if !ok {
				return nil, diagnostic.Failf("PAT-RPT-002", "%s: field %s.%s is not declared", path, entity, d.Field)
			}
			if f.Type != "enum" && f.Type != "boolean" {
				return nil, diagnostic.Failf("PAT-RPT-017", "%s: groups %s.%s (type %s); without via or bucket only enum and boolean fields are supported",
					path, entity, d.Field, f.Type)
			}
		}
		out = append(out, capir.DimensionCap{
			Name: d.Name, Label: d.Label, Field: d.Field, Via: d.Via, Bucket: d.Bucket,
		})
	}
	return out, nil
}

// p_breakdowns validates the grouping half's references: both the metric and
// the dimension must exist on this host (PAT-RPT-014/015). Cross-entity
// breakdowns — sc-mini's MET-025 — cannot be declared on this model: host,
// metric and dimension share one declaration site, so the condition the code
// guarded is construction-guaranteed away.
func p_breakdowns(entity string, cfg reportConfig, metrics []capir.MetricCap, dimensions []capir.DimensionCap) ([]capir.BreakdownCap, error) {
	metricNames := map[string]bool{}
	for _, m := range metrics {
		metricNames[m.Name] = true
	}
	dimNames := map[string]bool{}
	for _, d := range dimensions {
		dimNames[d.Name] = true
	}
	seen := map[string]bool{}
	out := make([]capir.BreakdownCap, 0, len(cfg.Breakdowns))
	for i, b := range cfg.Breakdowns {
		path := fmt.Sprintf("entity %s: reporting.breakdowns[%d] (%s)", entity, i, b.Name)
		if !namePattern.MatchString(b.Name) {
			return nil, diagnostic.Failf("PAT-RPT-012", "%s: name %q must match ^[a-z][a-z0-9_]*$", path, b.Name)
		}
		if seen[b.Name] {
			return nil, diagnostic.Failf("PAT-RPT-012", "%s: duplicate breakdown name %q", path, b.Name)
		}
		seen[b.Name] = true
		if !metricNames[b.Metric] {
			return nil, diagnostic.Failf("PAT-RPT-014", "%s: references metric %q, which is not declared in reporting.metrics", path, b.Metric)
		}
		if !dimNames[b.GroupBy] {
			return nil, diagnostic.Failf("PAT-RPT-015", "%s: groups by %q, which is not declared in reporting.dimensions", path, b.GroupBy)
		}
		out = append(out, capir.BreakdownCap{
			Name: b.Name, Label: b.Label, Metric: b.Metric, GroupBy: b.GroupBy,
		})
	}
	return out, nil
}
