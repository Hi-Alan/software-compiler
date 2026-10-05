package projection

import (
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/presentation"
)

func spec(views ...presentation.View) *presentation.Spec {
	return &presentation.Spec{Version: "0.1", App: "app", Views: views}
}

func TestDeriveConsumptionAndGranted(t *testing.T) {
	ps := spec(
		presentation.View{ID: "cust-list", Entity: "Customer", Kind: "list", Columns: []presentation.ColSpec{
			{Name: "name"}, {Name: "level"},
		}},
		presentation.View{ID: "cust-form", Entity: "Customer", Kind: "form", Fields: []string{"name", "email"}},
	)
	grants := Grants{"Customer": {"ssn": {ReadableBy: []string{"finance"}}}}
	known := KnownFields{"Customer": {"name": true, "email": true, "level": true, "ssn": true}}

	proj, diags := Derive(ps, Authorization{Grants: grants}, known)
	if diagnostic.HasErrors(diags) {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if len(proj.Views) != 2 {
		t.Fatalf("views = %d, want 2", len(proj.Views))
	}
	list := proj.Views[0]
	if len(list.Cropped) != 0 || len(list.Granted) != 2 {
		t.Fatalf("list cropped/granted = %v/%v, want none/2", list.Cropped, list.Granted)
	}
	form := proj.Views[1]
	if len(form.Granted) != 2 {
		t.Fatalf("form granted = %v, want 2 fields", form.Granted)
	}
}

func TestDerivePresProj001RestrictedField(t *testing.T) {
	ps := spec(
		presentation.View{ID: "cust-form", Entity: "Customer", Kind: "form", Fields: []string{"name", "ssn"}},
	)
	grants := Grants{"Customer": {"ssn": {ReadableBy: []string{"finance"}}}}
	known := KnownFields{"Customer": {"name": true, "ssn": true}}

	proj, diags := Derive(ps, Authorization{Grants: grants}, known)
	if !hasCode(diags, "PRES-PROJ-001") {
		t.Fatalf("expected PRES-PROJ-001, got %v", diags)
	}
	if len(proj.Views[0].Cropped) != 1 || proj.Views[0].Cropped[0].Field != "ssn" {
		t.Fatalf("cropped = %v, want ssn cropped", proj.Views[0].Cropped)
	}
	if len(proj.Views[0].Granted) != 1 || proj.Views[0].Granted[0] != "name" {
		t.Fatalf("granted = %v, want [name]", proj.Views[0].Granted)
	}
}

func TestDerivePresProj002EmphasisOnDeclaredColumn(t *testing.T) {
	ps := spec(
		presentation.View{ID: "cust-list", Entity: "Customer", Kind: "list", Columns: []presentation.ColSpec{
			{Name: "identity", Kind: "compose", Parts: []string{"name", "level"}, Format: "{name} · {level}", Emphasis: "primary"},
			{Name: "phone"},
		}},
	)
	_, diags := Derive(ps, Authorization{}, KnownFields{"Customer": {"name": true, "level": true, "phone": true}})
	// Emphasis on a composed column is valid; its name is declared. No
	// PRES-PROJ-002 should fire.
	if hasCode(diags, "PRES-PROJ-002") {
		t.Fatalf("unexpected PRES-PROJ-002: %v", diags)
	}
}

func TestDerivePresProj002UnknownField(t *testing.T) {
	ps := spec(
		presentation.View{ID: "cust-form", Entity: "Customer", Kind: "form", Fields: []string{"nope"}},
	)
	known := KnownFields{"Customer": {"name": true}}
	_, diags := Derive(ps, Authorization{}, known)
	if !hasCode(diags, "PRES-PROJ-002") {
		t.Fatalf("expected PRES-PROJ-002 for unknown field, got %v", diags)
	}
}

func TestDeriveNilSpec(t *testing.T) {
	proj, diags := Derive(nil, Authorization{}, nil)
	if proj == nil || proj.Version != Version {
		t.Fatalf("nil spec should yield empty projection, got %#v", proj)
	}
	if len(diags) != 0 {
		t.Fatalf("nil spec should yield no diagnostics, got %v", diags)
	}
}

func TestDeriveComposePartsInConsumption(t *testing.T) {
	ps := spec(
		presentation.View{ID: "cust-list", Entity: "Customer", Kind: "list", Columns: []presentation.ColSpec{
			{Name: "full", Kind: "compose", Parts: []string{"first_name", "last_name"}, Format: "{first_name} {last_name}"},
		}},
	)
	known := KnownFields{"Customer": {"first_name": true, "last_name": true}}
	proj, diags := Derive(ps, Authorization{}, known)
	if diagnostic.HasErrors(diags) {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	got := proj.Views[0].Fields
	if len(got) != 2 || got[0] != "first_name" || got[1] != "last_name" {
		t.Fatalf("compose consumption = %v, want [first_name last_name]", got)
	}
}

func hasCode(diags []diagnostic.Diagnostic, code string) bool {
	for _, d := range diags {
		if d.Code == code {
			return true
		}
	}
	return false
}
