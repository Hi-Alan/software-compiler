package projection_test

import (
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/projection"
)

// reportingDoc builds one schema entity whose reporting consumes a numeric
// field (amount) and a text field (secret). The mutate hook receives the
// whole document so a case can mark fields pruned (write_only / sensitive)
// or reshape the reporting declaration.
func reportingDoc(mutate func(*capir.Document)) *capir.Document {
	doc := &capir.Document{
		App: capir.AppMeta{Name: "demo", Title: "Demo"},
		InputContract: &capir.InputContract{
			Entities: []capir.EntityInput{{
				Entity: "Visit",
				Fields: []capir.InputField{
					{Name: "amount", Type: "decimal"},
					{Name: "secret", Type: "string"},
					{Name: "state", Type: "enum", Values: []string{"planned", "done"}},
					{Name: "visited_on", Type: "datetime"},
				},
			}},
		},
		Entities: []capir.EntityCapabilities{{
			Entity:     "Visit",
			EmitSchema: true,
			Patterns:   []string{"crud", "reporting"},
			Reporting: &capir.ReportCapabilities{
				Ranges: []capir.RangeCap{{Name: "this_month", Period: "month"}},
				Metrics: []capir.MetricCap{
					{Name: "visit_count", Agg: "count"},
					{Name: "sum_secret", Agg: "sum", Field: "secret"},
				},
				Dimensions: []capir.DimensionCap{
					{Name: "by_state", Field: "state"},
				},
			},
		}},
	}
	if mutate != nil {
		mutate(doc)
	}
	return doc
}

func pruneSecret(doc *capir.Document) {
	fields := doc.InputContract.Entities[0].Fields
	for i := range fields {
		if fields[i].Name == "secret" {
			fields[i].WriteOnly = true
		}
	}
}

func findCode(diags []diagnostic.Diagnostic, code string) *diagnostic.Diagnostic {
	for i := range diags {
		if diags[i].Code == code {
			return &diags[i]
		}
	}
	return nil
}

func TestReportingL1Clean(t *testing.T) {
	_, diags := projection.DeriveV2(reportingDoc(nil))
	if findCode(diags, "PAT-RPT-028") != nil {
		t.Fatalf("clean document must not raise PAT-RPT-028: %+v", diags)
	}
}

func TestReportingL1PruneWriteOnly(t *testing.T) {
	_, diags := projection.DeriveV2(reportingDoc(pruneSecret))
	d := findCode(diags, "PAT-RPT-028")
	if d == nil {
		t.Fatalf("write_only metric field must raise PAT-RPT-028, got %+v", diags)
	}
	if d.Severity != diagnostic.SeverityError {
		t.Fatalf("PAT-RPT-028 must be an error, got %q", d.Severity)
	}
}

func TestReportingL1PruneSensitive(t *testing.T) {
	_, diags := projection.DeriveV2(reportingDoc(func(doc *capir.Document) {
		pruneSecret(doc)
		fields := doc.InputContract.Entities[0].Fields
		for i := range fields {
			if fields[i].Name == "secret" {
				fields[i].Sensitive = true
			}
		}
	}))
	if findCode(diags, "PAT-RPT-028") == nil {
		t.Fatalf("sensitive metric field must raise PAT-RPT-028, got %+v", diags)
	}
}

func TestReportingL1PruneGroupingField(t *testing.T) {
	_, diags := projection.DeriveV2(reportingDoc(func(doc *capir.Document) {
		pruneSecret(doc)
		ec := &doc.Entities[0]
		ec.Reporting.Metrics = []capir.MetricCap{{Name: "visit_count", Agg: "count"}}
		ec.Reporting.Dimensions = []capir.DimensionCap{{Name: "by_secret", Field: "secret"}}
	}))
	if findCode(diags, "PAT-RPT-028") == nil {
		t.Fatalf("pruned grouping field must raise PAT-RPT-028, got %+v", diags)
	}
}

func TestReportingL1PruneScopeFilter(t *testing.T) {
	_, diags := projection.DeriveV2(reportingDoc(func(doc *capir.Document) {
		pruneSecret(doc)
		ec := &doc.Entities[0]
		ec.Reporting.Metrics = []capir.MetricCap{{
			Name: "c", Agg: "count",
			Filter: []capir.MetricFilterCap{{Field: "secret", Op: "equals", Values: []string{"x"}}},
		}}
	}))
	if findCode(diags, "PAT-RPT-028") == nil {
		t.Fatalf("pruned scope-filter field must raise PAT-RPT-028, got %+v", diags)
	}
}

func TestReportingL1PruneDateField(t *testing.T) {
	_, diags := projection.DeriveV2(reportingDoc(func(doc *capir.Document) {
		fields := doc.InputContract.Entities[0].Fields
		for i := range fields {
			if fields[i].Name == "visited_on" {
				fields[i].WriteOnly = true
			}
		}
		ec := &doc.Entities[0]
		ec.Reporting.Metrics = []capir.MetricCap{{Name: "c", Agg: "count", DateField: "visited_on"}}
	}))
	if findCode(diags, "PAT-RPT-028") == nil {
		t.Fatalf("pruned date_field must raise PAT-RPT-028, got %+v", diags)
	}
}

func TestReportingL1PruneExpressionIdentifier(t *testing.T) {
	// An expression metric referencing only readable fields passes L1 (the
	// projection gate itself still rejects the declaration at Expand with
	// EXPR-PROJ-001 — this layer only judges authorization).
	_, diags := projection.DeriveV2(reportingDoc(func(doc *capir.Document) {
		doc.Entities[0].Reporting.Metrics = []capir.MetricCap{{Name: "expr", Expression: "amount + 1"}}
	}))
	if findCode(diags, "PAT-RPT-028") != nil {
		t.Fatalf("expression over readable fields must not raise PAT-RPT-028: %+v", diags)
	}

	// A pruned identifier is the authorization prune, reported at this layer.
	_, diags = projection.DeriveV2(reportingDoc(func(doc *capir.Document) {
		pruneSecret(doc)
		doc.Entities[0].Reporting.Metrics = []capir.MetricCap{{Name: "expr", Expression: `secret == "x"`}}
	}))
	if findCode(diags, "PAT-RPT-028") == nil {
		t.Fatalf("expression referencing a pruned field must raise PAT-RPT-028, got %+v", diags)
	}
}
