package pattern

import (
	"fmt"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/capir"
)

// ReportingPattern declares declarative query capabilities on a host entity:
// metrics (aggregations), dimensions (grouping axes), filters (WHERE/HAVING),
// and sort fields. It does NOT grant visibility — only permission patterns control that.
type ReportingPattern struct{}

func (ReportingPattern) Name() string             { return "reporting" }
// Requires returns empty — reporting can compose with any entity; CRUD dependency
// is a convention, not enforced at Pattern interface level (same as notification).
func (ReportingPattern) Requires() []string       { return nil }
func (ReportingPattern) Slots() []string          { return []string{"metrics", "dimensions", "filters"} }

// reportConfig mirrors reporting.yaml param schema.
type reportConfig struct {
	Host        string        `yaml:"host"`
	Metrics     []metricDef   `yaml:"metrics"`
	Dimensions  []dimensionDef `yaml:"dimensions"`
	Filters     []filterDef    `yaml:"filters"`
	MaxPageSize *int64         `yaml:"max_page_size"`
	SortFields  []string       `yaml:"sort_fields"`
}

type metricDef struct {
	Name        string `json:"name"`
	EntityField string `json:"entity_field,omitempty"`
	Expression  string `json:"expression,omitempty"`
}

type dimensionDef struct {
	Name        string `json:"name"`
	EntityField string `json:"entity_field"`
	DataType    string `json:"data_type,omitempty"`
}

type filterDef struct {
	Field      string `json:"field"`
	Operator   string `json:"operator"`
	Expression string `json:"expression,omitempty"`
}

// Valid aggregation functions per RFC-0XXX §4.2 (readOnly rule).
var validAggFuncs = map[string]bool{
	"SUM": true, "COUNT": true, "AVG": true, "MIN": true, "MAX": true,
}

func validOp(op string) bool {
	switch op {
	case "eq", "neq", "gt", "lt", "gte", "lte", "in":
		return true
	default:
		return false
	}
}

// resolveMetricExpression replaces entity_field shortcut in expression if provided.
func resolveMetricExpression(m metricDef) string {
	if m.Expression != "" {
		return m.Expression
	}
	if m.EntityField != "" {
		return "SUM(" + m.EntityField + ")"
	}
	return ""
}

// extractAggFunc parses the first aggregation function from a DSL expression.
func extractAggFunc(expr string) string {
	for fn := range validAggFuncs {
		if idx := strings.Index(strings.ToUpper(expr), fn+"("); idx >= 0 {
			return fn
		}
	}
	return ""
}

// Validate is a validation-only method — not part of the Pattern interface,
// used by reporting_test.go for contract checks. Returns error list on failure.
func (p ReportingPattern) Validate(params map[string]any) []error {
	cfg := reportConfig{}
	if err := decodeParams("reporting", params, &cfg); err != nil {
		return nil // skip further validation if decode fails
	}

	var errs []error

	// Validate metrics: each must have a valid name and expression.
	for i, m := range cfg.Metrics {
		if m.Name == "" {
			errs = append(errs, fmt.Errorf("PAT-RPT-001: metrics[%d] has empty name", i))
		}
		exprExpr := resolveMetricExpression(m)
		if strings.Contains(exprExpr, "{") {
			// Unresolved template — might reference undefined field.
			errs = append(errs, fmt.Errorf("PAT-RPT-001: metrics[%d] expression '%s' contains unresolved BIR symbols", i, m.Expression))
		}
		aggFunc := extractAggFunc(exprExpr)
		if aggFunc != "" && !validAggFuncs[aggFunc] {
			errs = append(errs, fmt.Errorf("PAT-RPT-003: metrics[%d] uses unsupported aggregation '%s'; only SUM/COUNT/AVG/MIN/MAX allowed", i, aggFunc))
		}
	}

	// Validate dimensions.
	for i, d := range cfg.Dimensions {
		if d.Name == "" {
			errs = append(errs, fmt.Errorf("PAT-RPT-002: dimensions[%d] has empty name", i))
		}
		if d.EntityField == "" {
			errs = append(errs, fmt.Errorf("PAT-RPT-002: dimensions[%d].entity_field is required", i))
		}
	}

	// Validate filters.
	for i, f := range cfg.Filters {
		if f.Field == "" {
			errs = append(errs, fmt.Errorf("filters[%d] has empty field", i))
		}
		if !validOp(f.Operator) {
			errs = append(errs, fmt.Errorf("PAT-RPT-003: filters[%d].operator %q is not one of [eq, neq, gt, lt, gte, lte, in]", i, f.Operator))
		}
		if f.Expression != "" {
			// HAVING-style — validate it contains aggregate keywords.
			expr := strings.ToUpper(f.Expression)
			hasAgg := false
			for fn := range validAggFuncs {
				if strings.Contains(expr, fn+"(") {
					hasAgg = true
					break
				}
			}
			if !hasAgg && !strings.Contains(expr, "HAVING") {
				errs = append(errs, fmt.Errorf("PAT-RPT-003: filters[%d].expression is a HAVING-style filter but contains no aggregate keyword", i))
			}
		}
	}

	return errs
}

// Expand produces CapIR EntityCapabilities with reporting query capability projection.
func (ReportingPattern) Expand(ctx ExpandContext) (capir.EntityCapabilities, error) {
	cfg := reportConfig{}
	if err := decodeParams("reporting", ctx.Params, &cfg); err != nil {
		return capir.EntityCapabilities{}, err
	}

	caps := capir.EntityCapabilities{
		Entity:    cfg.Host,
		Reporting: &capir.ReportCapabilities{},
	}

	// Extract pattern names from context.
	patternNames := make([]string, len(ctx.Patterns))
	for i, pr := range ctx.Patterns {
		patternNames[i] = pr.Name
	}
	caps.Patterns = append(caps.Patterns, patternNames...)

	// Build metrics.
	for _, m := range cfg.Metrics {
		expr := resolveMetricExpression(m)
		caps.Reporting.Metrics = append(caps.Reporting.Metrics, capir.MetricCap{
			Name:        m.Name,
			EntityField: m.EntityField,
			Expression:  expr,
		})
	}
	caps.Reporting.HasReportingQueries = len(cfg.Metrics) > 0 || len(cfg.Dimensions) > 0

	// Build dimensions.
	for _, d := range cfg.Dimensions {
		if d.DataType == "" {
			d.DataType = "text" // default dimension data type
		}
		caps.Reporting.Dimensions = append(caps.Reporting.Dimensions, capir.DimensionCap{
			Name:        d.Name,
			EntityField: d.EntityField,
			DataType:    d.DataType,
		})
	}

	// Build filters.
	for _, f := range cfg.Filters {
		caps.Reporting.Filters = append(caps.Reporting.Filters, capir.FilterCap{
			Field:      f.Field,
			Operator:   f.Operator,
			Expression: f.Expression,
		})
	}

	// Set pagination ceiling.
	if cfg.MaxPageSize != nil {
		caps.Reporting.MaxPageSize = *cfg.MaxPageSize
	} else {
		caps.Reporting.MaxPageSize = 1000 // default per RFC-0XXX
	}

	// Sort fields.
	if len(cfg.SortFields) > 0 {
		caps.Reporting.SortFields = append([]string(nil), cfg.SortFields...)
	} else if len(cfg.Dimensions) > 0 {
		// Fallback: use dimension entity_fields as sort fields.
		for _, d := range cfg.Dimensions {
			caps.Reporting.SortFields = append(caps.Reporting.SortFields, d.EntityField)
		}
	}

	return caps, nil
}
