package pattern

import (
	"strings"
	"testing"
)

func TestReportingPatternName(t *testing.T) {
	p := ReportingPattern{}
	if p.Name() != "reporting" {
		t.Fatalf("Name() = %q, want 'reporting'", p.Name())
	}
}

func TestReportingValidateOk(t *testing.T) {
	params := map[string]any{
		"host": "Order",
		"metrics": []map[string]any{
			{"name": "sum_total", "entity_field": "total_amount"},
			{"name": "avg_value", "expression": "AVG(order_items.value)"},
		},
		"dimensions": []map[string]any{
			{"name": "order_month", "entity_field": "created_at", "data_type": "date"},
		},
		"filters": []map[string]any{
			{"field": "status", "operator": "eq"},
		},
	}

	errs := ReportingPattern{}.Validate(params)
	if len(errs) != 0 {
		t.Fatalf("expected no validation errors, got %v", errs)
	}
}

func TestReportingValidateEmptyMetricName(t *testing.T) {
	params := map[string]any{
		"host": "Order",
		"metrics": []map[string]any{
			{"name": "", "expression": "SUM(total)"},
		},
	}

	errs := ReportingPattern{}.Validate(params)
	if len(errs) != 1 {
		t.Fatalf("expected 1 error for empty metric name, got %d: %v", len(errs), errs)
	}
}

func TestReportingValidateEmptyFilterField(t *testing.T) {
	params := map[string]any{
		"host":     "Order",
		"metrics":  []map[string]any{},
		"filters": []map[string]any{
			{"field": "", "operator": "eq"},
		},
	}

	errs := ReportingPattern{}.Validate(params)
	if len(errs) < 1 {
		t.Fatalf("expected validation error for empty filter field, got %d: %v", len(errs), errs)
	}
}

func TestReportingExpandBasic(t *testing.T) {
	params := map[string]any{
		"host": "Invoice",
		"metrics": []map[string]any{
			{"name": "sum_revenue", "entity_field": "amount"},
		},
		"dimensions": []map[string]any{
			{"name": "invoice_date", "entity_field": "date_created"},
		},
	}

	ctx := ExpandContext{
		Entity:   HostEntity{Name: "Invoice"},
		Params:   params,
		Patterns: []PatternRef{{Name: "crud"}},
	}

	caps, err := ReportingPattern{}.Expand(ctx)
	if err != nil {
		t.Fatalf("unexpected Expand error: %v", err)
	}
	if caps.Entity != "Invoice" {
		t.Fatalf("caps.Entity = %q, want 'Invoice'", caps.Entity)
	}
	if caps.Reporting == nil {
		t.Fatal("Expand should produce non-nil CapIR Reporting capabilities")
	}
	if len(caps.Reporting.Metrics) != 1 || caps.Reporting.Metrics[0].Name != "sum_revenue" {
		t.Fatalf("unexpected metrics: %v", caps.Reporting.Metrics)
	}
	if len(caps.Reporting.Dimensions) != 1 || caps.Reporting.Dimensions[0].Name != "invoice_date" {
		t.Fatalf("unexpected dimensions: %v", caps.Reporting.Dimensions)
	}
	if !caps.Reporting.HasReportingQueries {
		t.Error("HasReportingQueries should be true when metrics/dimensions present")
	}
}

func TestReportingExpandEmpty(t *testing.T) {
	ctx := ExpandContext{
		Entity:   HostEntity{Name: "Item"},
		Params:   map[string]any{"host": "Item"},
		Patterns: []PatternRef{{Name: "crud"}},
	}

	caps, err := ReportingPattern{}.Expand(ctx)
	if err != nil {
		t.Fatalf("unexpected Expand error with empty params: %v", err)
	}
	if caps.Reporting == nil {
		t.Fatal("Expand should always produce a non-nil CapIR ReportCapabilities")
	}
}

func TestExtractAggFunc(t *testing.T) {
	tests := []struct {
		expr string
		want   string
	}{
		{"SUM(line.quantity)", "SUM"},
		{"COUNT(*)", "COUNT"},
		{"AVG(price)", "AVG"},
	}
	for _, tt := range tests {
		got := extractAggFunc(tt.expr)
		if got != tt.want {
			t.Errorf("extractAggFunc(%q) = %q, want %q", tt.expr, got, tt.want)
		}
	}

	// No agg func.
	if extractAggFunc("name + description") != "" {
		t.Errorf(`extractAggFunc("name + description") should be empty`)
	}
}

func TestResolveMetricExpression(t *testing.T) {
	tests := []struct {
		m        metricDef
		expected string
	}{
		{metricDef{Name: "total", EntityField: "amount"}, "SUM(amount)"},
		{metricDef{Name: "avg_price", Expression: "AVG(price)"}, "AVG(price)"},
		{metricDef{Name: "empty"}, ""}, // empty → ""
	}

	for _, tt := range tests {
		got := resolveMetricExpression(tt.m)
		if got != tt.expected {
			t.Errorf("resolveMetricExpression(%+v) = %q, want %q", tt.m, got, tt.expected)
		}
	}
}

func TestValidOp(t *testing.T) {
	valid := []string{"eq", "neq", "gt", "lt", "gte", "lte", "in"}
	for _, op := range valid {
		if !validOp(op) {
			t.Errorf("validOp(%q) = false, want true", op)
		}
	}

	invalid := []string{"contains", "like", "regex", ""}
	for _, op := range invalid {
		if validOp(op) {
			t.Errorf("validOp(%q) = true, want false", op)
		}
	}
}

func TestReportingExpandSortFieldsFallback(t *testing.T) {
	ctx := ExpandContext{
		Entity: HostEntity{Name: "X"},
		Params: map[string]any{"host": "X", "dimensions": []map[string]any{
			{"name": "d1", "entity_field": "f1"},
			{"name": "d2", "entity_field": "f2"},
		}},
		Patterns: []PatternRef{{Name: "crud"}},
	}

	caps, err := ReportingPattern{}.Expand(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should fall back to dimension entity_fields as sort fields.
	if len(caps.Reporting.SortFields) != 2 || caps.Reporting.SortFields[0] != "f1" || caps.Reporting.SortFields[1] != "f2" {
		t.Errorf("SortFields = %v, want [f1 f2]", caps.Reporting.SortFields)
	}
}

func TestReportingExpandDefaultMaxPageSize(t *testing.T) {
	ctx := ExpandContext{
		Entity: HostEntity{Name: "X"},
		Params: map[string]any{"host": "X"},
		Patterns: []PatternRef{{Name: "crud"}},
	}

	caps, err := ReportingPattern{}.Expand(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if caps.Reporting.MaxPageSize != 1000 {
		t.Errorf("MaxPageSize = %d, want default 1000", caps.Reporting.MaxPageSize)
	}
}

func TestReportingValidateFilterExpressionNoAgg(t *testing.T) {
	params := map[string]any{
		"host": "Order",
		"metrics": []map[string]any{},
		"filters": []map[string]any{
			{"field": "status", "operator": "eq", "expression": "total > 100"}, // no HAVING or AGG
		},
	}

	errs := ReportingPattern{}.Validate(params)
	hasErr := false
	for _, e := range errs {
		if e != nil && strings.Contains(e.Error(), "PAT-RPT-003") {
			hasErr = true
			break
		}
	}
	if !hasErr {
		t.Fatalf("expected PAT-RPT-003 for missing agg in HAVING-style filter, got %v", errs)
	}
}
