package projection

import (
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/presentation"
)

func TestDeriveIncludeBasic(t *testing.T) {
	ps := spec(
		presentation.View{
			ID:     "cust-detail",
			Entity: "Customer",
			Kind:   "form",
			Fields: []string{"name", "email"},
			Includes: []presentation.IncludeEntry{
				{
					Relation: "orders",
					Fields:   []string{"id", "amount", "status"},
					Depth:    1,
				},
			},
		},
	)
	relations := EntityRelations{
		"Customer": {"orders", "contacts"},
	}
	grants := Grants{} // no restrictions
	known := KnownFields{
		"Customer": {"name": true, "email": true},
		"orders":   {"id": true, "amount": true, "status": true},
		"contacts": {"name": true},
	}

	proj, diags := DeriveWithContext(ps, Authorization{Grants: grants}, known, relations)
	if diagnostic.HasErrors(diags) {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if len(proj.Views) != 1 {
		t.Fatalf("expected 1 view, got %d", len(proj.Views))
	}
	view := proj.Views[0]
	if len(view.Includes) != 1 {
		t.Fatalf("expected 1 include, got %d includes", len(view.Includes))
	}
	inc := view.Includes[0]
	if inc.Relation == "" {
		t.Error("include relation should be 'orders'")
	}
	if len(inc.Granted) != 3 {
		t.Fatalf("include granted = %v, want [amount id status] (sorted)", inc.Granted)
	}
}

func TestDeriveIncludeDepthExceeds(t *testing.T) {
	ps := spec(
		presentation.View{
			ID: "deep-frm", Entity: "Item", Kind: "form", Fields: []string{"name"},
			Includes: []presentation.IncludeEntry{
				{Relation: "tags", Fields: []string{"id"}, Depth: 6},
			},
		},
	)
	relations := EntityRelations{"Item": {"tags"}}
	known := KnownFields{"Item": {"name": true, "tags": true}}

	_, diags := DeriveWithContext(ps, Authorization{}, known, relations)
	if !hasCode(diags, "PRES-PROJ-004") {
		t.Fatalf("expected PRES-PROJ-004 for depth 6, got %v", diags)
	}
}

func TestDeriveIncludeUnknownRelation(t *testing.T) {
	ps := spec(
		presentation.View{
			ID: "unknown-rel", Entity: "Item", Kind: "form", Fields: []string{"name"},
			Includes: []presentation.IncludeEntry{
				{Relation: "nonexistent_rel", Fields: []string{"id"}},
			},
		},
	)
	relations := EntityRelations{"Item": {"other_rel"}}
	known := KnownFields{"Item": {"name": true}}

	_, diags := DeriveWithContext(ps, Authorization{}, known, relations)
	hasErr := false
	for _, d := range diags {
		if d.Code == "PRES-PROJ-002" && d.Severity == diagnostic.SeverityError {
			hasErr = true
			break
		}
	}
	if !hasErr {
		t.Fatalf("expected PRES-PROJ-002 for unknown relation, got %v", diags)
	}
}

func TestDeriveIncludeRestrictedFields(t *testing.T) {
	ps := spec(
		presentation.View{
			ID: "restricted-include", Entity: "Item", Kind: "form", Fields: []string{"name"},
			Includes: []presentation.IncludeEntry{
				{Relation: "tags", Fields: []string{"id", "secret_code"}},
			},
		},
	)
	relations := EntityRelations{"Item": {"tags"}}
	grants := Grants{"tags": {"secret_code": {ReadableBy: []string{"finance"}}}}
	known := KnownFields{
		"Item":  {"name": true},
		"tags":  {"id": true, "secret_code": true},
	}

	proj, diags := DeriveWithContext(ps, Authorization{Grants: grants}, known, relations)
	if diagnostic.HasErrors(diags) {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if len(proj.Views) != 1 || len(proj.Views[0].Includes) != 1 {
		t.Fatalf("expected 1 view with 1 include; got views=%d includes=%d", len(proj.Views), len(proj.Views[0].Includes))
	}
	inc := proj.Views[0].Includes[0]
	if len(inc.Cropped) != 1 || inc.Cropped[0].Field != "secret_code" {
		t.Fatalf("include cropped = %v, want [secret_code]", inc.Cropped)
	}
	if len(inc.Granted) != 1 || inc.Granted[0] != "id" {
		t.Fatalf("include granted = %v, want [id]", inc.Granted)
	}
}

func TestDeriveIncludeNoRelationsNilSafe(t *testing.T) {
	ps := spec(
		presentation.View{ID: "simple", Entity: "A", Kind: "form", Fields: []string{"x"}},
	)
	_, diags := DeriveWithContext(ps, Authorization{}, KnownFields{"A": {"x": true}}, nil)
	if diagnostic.HasErrors(diags) {
		t.Fatalf("unexpected diagnostics with nil relations and no includes: %v", diags)
	}
}

func TestDeriveIncludeWithLimit(t *testing.T) {
	ps := spec(
		presentation.View{
			ID: "with-limit", Entity: "Item", Kind: "form", Fields: []string{"name"},
			Includes: []presentation.IncludeEntry{
				{Relation: "tags", Fields: []string{"id"}, Limit: intPtr(10)},
			},
		},
	)
	relations := EntityRelations{"Item": {"tags"}}
	known := KnownFields{"Item": {"name": true}, "tags": {"id": true}}

	proj, diags := DeriveWithContext(ps, Authorization{}, known, relations)
	if diagnostic.HasErrors(diags) {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	inc := proj.Views[0].Includes[0]
	if inc.Limit == nil || *inc.Limit != 10 {
		t.Fatalf("include limit = %v, want 10", inc.Limit)
	}
}

func intPtr(i int) *int { return &i }
