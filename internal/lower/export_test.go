package lower

import (
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/projection"
	"github.com/Alan/SoftwareCompiler/internal/tir2"
)

// exportFixture builds a Visit-shaped host with its data-projection entry
// and one declared export projection. The L1 surface deliberately excludes
// the `amount` field (the authorization pruned it) and carries `state` as a
// filter key, so the two intersections the RFC names are observable.
func exportFixture(mut func(d *capir.ExportDeclaration)) (*lowering, *capir.EntityCapabilities, *capir.EntityInput, *projection.EntityProjection) {
	l := &lowering{
		cap: &capir.Document{InputContract: &capir.InputContract{}},
		byName: map[string]*capir.EntityInput{
			"Visit": {Entity: "Visit", Fields: []capir.InputField{
				{Name: "title", Type: "string"},
				{Name: "amount", Type: "decimal"},
				{Name: "state", Type: "enum", Values: []string{"planned", "done"}},
				{Name: "visited_on", Type: "datetime"},
			}},
		},
	}
	d := &capir.ExportDeclaration{
		Format:  "csv",
		Columns: []string{"title", "state", "amount"},
		Filters: []string{"state"},
		Scope: &capir.ExportScope{Range: &capir.ExportRange{
			Field: "visited_on",
			From:  "this_week",
		}},
	}
	if mut != nil {
		mut(d)
	}
	ec := &capir.EntityCapabilities{
		Entity:     "Visit",
		EmitSchema: true,
		ImportExport: &capir.ImportExportCapabilities{
			Directions: []string{"export"},
			Export:     d,
		},
		Reporting: &capir.ReportCapabilities{
			Ranges: []capir.RangeCap{{Name: "this_week", Period: "week"}},
		},
	}
	in := l.byName["Visit"]
	dp := &projection.EntityProjection{
		Entity:     "Visit",
		ListKeys:   []string{"title", "state", "visited_on"},
		FilterKeys: []string{"state"},
	}
	return l, ec, in, dp
}

// The column set is the declared columns ∩ the DP L1 read projection: the
// pruned `amount` never reaches the artifact (the RFC's T2 negative, lower
// half), and the surviving columns keep declaration order with their
// physical names.
func TestLowerExportPrunesColumnsByL1(t *testing.T) {
	l, ec, in, dp := exportFixture(nil)
	authz := &entityAuthz{Cropped: map[string]bool{}}
	out, err := l.lowerExport(ec, in, authz, dp, "visits")
	if err != nil {
		t.Fatal(err)
	}
	if out.Path != "visits/export" || out.Format != "csv" {
		t.Fatalf("endpoint shape = %+v", out)
	}
	var fields []string
	for _, c := range out.Columns {
		fields = append(fields, c.Field)
	}
	if strings.Join(fields, ",") != "title,state" {
		t.Fatalf("columns after the L1 prune = %v", fields)
	}
	if out.Filters == nil || len(out.Filters) != 1 || out.Filters[0] != "state" {
		t.Fatalf("filters = %v", out.Filters)
	}
	if out.Range == nil || out.Range.Column != "visited_on" || out.Range.Default != "this_week" {
		t.Fatalf("range = %+v", out.Range)
	}
	if len(out.Range.Ranges) != 1 || out.Range.Ranges[0].Name != "this_week" {
		t.Fatalf("declared ranges = %+v", out.Range.Ranges)
	}
}

func TestLowerExportDefaultsColumnsToExchangeSet(t *testing.T) {
	l, ec, in, dp := exportFixture(func(d *capir.ExportDeclaration) { d.Columns = nil })
	ec.ImportExport.Fields = []string{"state"}
	authz := &entityAuthz{Cropped: map[string]bool{}}
	out, err := l.lowerExport(ec, in, authz, dp, "visits")
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Columns) != 1 || out.Columns[0].Field != "state" {
		t.Fatalf("default columns = %+v", out.Columns)
	}
}

func TestLowerExportRejectsUndeclaredRange(t *testing.T) {
	l, ec, in, dp := exportFixture(func(d *capir.ExportDeclaration) {
		d.Scope.Range.From = "next_year"
	})
	authz := &entityAuthz{Cropped: map[string]bool{}}
	_, err := l.lowerExport(ec, in, authz, dp, "visits")
	if err == nil || !strings.Contains(err.Error(), "CAP-022") {
		t.Fatalf("undeclared range must fail with CAP-022, got %v", err)
	}
}

func TestLowerExportRejectsFilterOutsideRequestSurface(t *testing.T) {
	l, ec, in, dp := exportFixture(func(d *capir.ExportDeclaration) {
		d.Filters = []string{"title"}
	})
	authz := &entityAuthz{Cropped: map[string]bool{}}
	_, err := l.lowerExport(ec, in, authz, dp, "visits")
	if err == nil || !strings.Contains(err.Error(), "WIRE-007") {
		t.Fatalf("filter outside the L3 surface must fail, got %v", err)
	}
}

func TestLowerExportRejectsMissingReadSurface(t *testing.T) {
	l, ec, in, _ := exportFixture(nil)
	authz := &entityAuthz{Cropped: map[string]bool{}}
	_, err := l.lowerExport(ec, in, authz, nil, "visits")
	if err == nil || !strings.Contains(err.Error(), "no data-projection read surface") {
		t.Fatalf("missing DP surface must fail, got %v", err)
	}
}

// The restricted-field dimension rides the lowered column: the artifact can
// filter the cells by the requesting subject exactly like its resource
// projection.
func TestLowerExportCarriesReadableBy(t *testing.T) {
	l, ec, in, dp := exportFixture(func(d *capir.ExportDeclaration) {
		d.Columns = []string{"state"}
	})
	authz := &entityAuthz{
		Cropped:       map[string]bool{},
		RuntimeFields: []tir2.FieldAuthorization{{Field: "state", ReadableBy: []string{"manager"}}},
	}
	out, err := l.lowerExport(ec, in, authz, dp, "visits")
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Columns) != 1 || len(out.Columns[0].ReadableBy) != 1 || out.Columns[0].ReadableBy[0] != "manager" {
		t.Fatalf("readable-by not carried: %+v", out.Columns)
	}
}
