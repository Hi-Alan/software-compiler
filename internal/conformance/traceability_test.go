package conformance_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/compile"
	"github.com/Alan/SoftwareCompiler/internal/tir"
	"github.com/Alan/SoftwareCompiler/internal/trace"
)

// TestTraceabilityMandatory enforces the MDA traceability requirement
// (theory/mda/02-traceability.md): every artifact-level IR node derived from
// the Business IR MUST carry a non-nil SourceRef pointing back to the
// originating Entity/Field/Relation. This is the model -> IR leg of
// end-to-end traceability and is mandatory, not advisory.
//
// The positive conformance fixtures (CRM, quote-to-cash at L1/L2, the
// quote-to-cash example) are exercised here so that any regression which drops
// a SourceRef fails loudly.
//
// field-authz is in the list for a reason that is easy to get wrong: it is the
// only fixture in the repository whose entities declare both an rbac role table
// and a readable_by field, so it is the only one that puts entries in
// Resource.FieldAuthorizations. Without it the authorization branch of
// checkBackendTrace is never reached, and "every node carries a SourceRef"
// holds vacuously over an empty set — the assertion would be satisfied by an
// implementation that emits no authorization metadata at all, or by one that
// emits it with no provenance.
func TestTraceabilityMandatory(t *testing.T) {
	cases := []struct {
		name string
		dir  string
	}{
		{"crm", "../../examples/crm"},
		{"quote-to-cash-l1", "../../conformance/level-1/quote-to-cash/input"},
		{"quote-to-cash-l2", "../../conformance/level-2/quote-to-cash/input"},
		{"quote-to-cash-example", "../../examples/quote-to-cash"},
		{"field-authz", "../../scripts/fixtures/field-authz"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			backend, frontend, err := compile.LowerOnly(tc.dir)
			if err != nil {
				t.Fatalf("lower failed: %v", err)
			}
			if errs := checkBackendTrace(backend); len(errs) > 0 {
				for _, e := range errs {
					t.Errorf("backend: %s", e)
				}
			}
			if errs := checkFrontendTrace(frontend); len(errs) > 0 {
				for _, e := range errs {
					t.Errorf("frontend: %s", e)
				}
			}
		})
	}
}

// TestFieldAuthorizationSourceRefIsNotVacuous guards the guard. The five
// fixtures above do not all produce authorization entries, so a reader cannot
// tell from TestTraceabilityMandatory passing alone whether the authorization
// branch ran at all. This asserts it ran, and that the SourceRef it carries
// names the field whose declaration produced the grant.
func TestFieldAuthorizationSourceRefIsNotVacuous(t *testing.T) {
	backend, _, err := compile.LowerOnly("../../scripts/fixtures/field-authz")
	if err != nil {
		t.Fatalf("lower failed: %v", err)
	}
	found := 0
	for _, res := range backend.Resources {
		for _, fa := range res.FieldAuthorizations {
			found++
			want := "Entity." + res.Name + ".Field." + fa.Field
			if fa.Source == nil {
				t.Errorf("resource %q field %q carries no SourceRef", res.Name, fa.Field)
				continue
			}
			if fa.Source.Element != want {
				t.Errorf("resource %q field %q SourceRef element = %q, want %q",
					res.Name, fa.Field, fa.Source.Element, want)
			}
		}
	}
	if found == 0 {
		t.Fatal("no field authorization entries were produced, so the SourceRef check proved nothing")
	}
}

func TestLocatableDiagnosticsHaveSourceRef(t *testing.T) {
	for _, root := range []string{"../../conformance/level-1/negative", "../../conformance/level-2/negative"} {
		entries, err := os.ReadDir(root)
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			name := filepath.Base(root) + "/" + entry.Name()
			t.Run(name, func(t *testing.T) {
				result, _ := compile.Check(filepath.Join(root, entry.Name(), "input"))
				if result == nil {
					t.Fatal("check returned no result")
				}
				for _, diag := range result.Diagnostics {
					if diag.Location != "" && (diag.Source == nil || (diag.Source.Element == "" && diag.Source.Document == "")) {
						t.Errorf("%s at %s has no SourceRef", diag.Code, diag.Location)
					}
				}
			})
		}
	}
}

func checkBackendTrace(ir *tir.BackendIR) []string {
	var errs []string
	for ti := range ir.Schema.Tables {
		tbl := &ir.Schema.Tables[ti]
		if !hasSource(tbl.Source, "table", tbl.Name) {
			errs = append(errs, missing("table", tbl.Name))
		}
		for ci := range tbl.Columns {
			col := &tbl.Columns[ci]
			if !hasSource(col.Source, "column", col.Name) {
				errs = append(errs, missing("column", col.Name))
			}
		}
	}
	for ri := range ir.Resources {
		res := &ir.Resources[ri]
		if !hasSource(res.Source, "resource", res.Name) {
			errs = append(errs, missing("resource", res.Name))
		}
		for fi := range res.Fields {
			f := &res.Fields[fi]
			if !hasSource(f.Source, "resource-field", f.Name) {
				errs = append(errs, missing("resource-field", f.Name))
			}
		}
		for ri2 := range res.Relations {
			r := &res.Relations[ri2]
			if !hasSource(r.Source, "resource-relation", r.Name) {
				errs = append(errs, missing("resource-relation", r.Name))
			}
		}
		for ai := range res.FieldAuthorizations {
			a := &res.FieldAuthorizations[ai]
			if !hasSource(a.Source, "resource-field-authorization", a.Field) {
				errs = append(errs, missing("resource-field-authorization", a.Field))
			}
		}
	}
	for ei := range ir.Endpoints {
		ep := &ir.Endpoints[ei]
		if !hasSource(ep.Source, "endpoint", ep.Resource) {
			errs = append(errs, missing("endpoint", ep.Resource))
		}
		for _, fc := range ep.Validation.Create {
			if !hasSource(fc.Source, "field-constraint(create)", fc.Field) {
				errs = append(errs, missing("field-constraint(create)", fc.Field))
			}
		}
		for _, fc := range ep.Validation.Update {
			if !hasSource(fc.Source, "field-constraint(update)", fc.Field) {
				errs = append(errs, missing("field-constraint(update)", fc.Field))
			}
		}
		for _, rule := range ep.Computed {
			if !hasSource(rule.Source, "computed", rule.Field) {
				errs = append(errs, missing("computed", rule.Field))
			}
		}
		for _, rule := range ep.Constraints {
			if !hasSource(rule.Source, "constraint", rule.Field) {
				errs = append(errs, missing("constraint", rule.Field))
			}
		}
		if ep.Lifecycle != nil && !hasSource(ep.Lifecycle.Source, "lifecycle", ep.Resource) {
			errs = append(errs, missing("lifecycle", ep.Resource))
		}
		if ep.Permissions != nil && !hasSource(ep.Permissions.Source, "permissions", ep.Resource) {
			errs = append(errs, missing("permissions", ep.Resource))
		}
	}
	return errs
}

func checkFrontendTrace(ir *tir.FrontendIR) []string {
	var errs []string
	for pi := range ir.Pages {
		pg := &ir.Pages[pi]
		if !hasSource(pg.Source, "page", pg.Entity) {
			errs = append(errs, missing("page", pg.Entity))
		}
		for ci := range pg.Columns {
			c := &pg.Columns[ci]
			if !hasSource(c.Source, "page-column", c.Name) {
				errs = append(errs, missing("page-column", c.Name))
			}
		}
		for fi := range pg.Fields {
			f := &pg.Fields[fi]
			if !hasSource(f.Source, "page-field", f.Name) {
				errs = append(errs, missing("page-field", f.Name))
			}
		}
		if pg.Lifecycle != nil && !hasSource(pg.Lifecycle.Source, "page-lifecycle", pg.Entity) {
			errs = append(errs, missing("page-lifecycle", pg.Entity))
		}
	}
	for ai := range ir.Apis {
		api := &ir.Apis[ai]
		if !hasSource(api.Source, "api", api.Name) {
			errs = append(errs, missing("api", api.Name))
		}
	}
	for mi := range ir.Menus {
		m := &ir.Menus[mi]
		if !hasSource(m.Source, "menu", m.Title) {
			errs = append(errs, missing("menu", m.Title))
		}
	}
	return errs
}

func hasSource(s *trace.SourceRef, _ string, _ string) bool {
	return s != nil && s.Element != ""
}

func missing(kind, name string) string {
	return fmt.Sprintf("%s %q is missing a SourceRef", kind, name)
}
