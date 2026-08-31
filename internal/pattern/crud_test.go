package pattern_test

import (
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/pattern"
)

func TestCrudExpand(t *testing.T) {
	ctx := pattern.ExpandContext{
		Entity: pattern.HostEntityFrom(
			"Customer",
			"客户",
			[]pattern.HostField{
				{Name: "name", Type: "string"},
				{Name: "phone", Type: "string"},
			},
			[]string{"name", "phone"},
			[]string{"name", "phone"},
		),
	}

	got, err := pattern.CrudPattern{}.Expand(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if got.Entity != "Customer" {
		t.Fatalf("entity = %q, want Customer", got.Entity)
	}
	if !got.EmitSchema {
		t.Fatal("expected emit_schema true")
	}
	if len(got.Endpoints) != 1 {
		t.Fatalf("endpoints = %d, want 1", len(got.Endpoints))
	}
	ep := got.Endpoints[0]
	if ep.Path != "customers" || ep.Parameter != "customer" {
		t.Fatalf("endpoint path/param = %q/%q", ep.Path, ep.Parameter)
	}
	wantActions := []string{"list", "create", "get", "update", "delete"}
	if len(ep.Actions) != len(wantActions) {
		t.Fatalf("actions = %v", ep.Actions)
	}
	for i, a := range wantActions {
		if ep.Actions[i] != a {
			t.Fatalf("actions[%d] = %q, want %q", i, ep.Actions[i], a)
		}
	}
	if len(got.Pages) != 3 {
		t.Fatalf("pages = %d, want 3", len(got.Pages))
	}
	if got.Pages[0].Search != "name" {
		t.Fatalf("search = %q, want name", got.Pages[0].Search)
	}
}

func TestCrudExpandUsesFirstSearchableScalarField(t *testing.T) {
	ctx := pattern.ExpandContext{
		Entity: pattern.HostEntityFrom(
			"QuoteLine",
			"报价明细",
			[]pattern.HostField{
				{Name: "quote", Type: "reference"},
				{Name: "qty", Type: "string"},
			},
			[]string{"quote", "qty"},
			[]string{"quote", "qty"},
		),
	}

	got, err := pattern.CrudPattern{}.Expand(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got.Pages[0].Search != "qty" {
		t.Fatalf("search = %q, want qty", got.Pages[0].Search)
	}
}

func TestCrudExpandRequiresField(t *testing.T) {
	ctx := pattern.ExpandContext{
		Entity: pattern.HostEntityFrom("Empty", "空", nil, nil, nil),
	}
	_, err := pattern.CrudPattern{}.Expand(ctx)
	if err == nil {
		t.Fatal("expected PAT-003 error for entity without fields")
	}
}

func TestRegistryKnownNames(t *testing.T) {
	names := pattern.DefaultRegistry().KnownNames()
	want := []string{
		"approval", "assignment", "attachment", "audit-log", "crud", "crud-behaviors", "document-flow", "field-security",
		"import-export", "ledger", "lifecycle", "lookup", "master-detail",
		"multi-company", "notification", "org-scope", "ownership", "permission-propagation", "rbac",
		"reporting", "search", "sequence", "sharing", "snapshot", "stakeholder", "tree", "validation", "webhook",
	}
	if len(names) != len(want) {
		t.Fatalf("KnownNames() count = %d, want %d", len(names), len(want))
	}
	for i := range names {
		if names[i] != want[i] {
			t.Fatalf("KnownNames()[%d] = %q, want %q", i, names[i], want[i])
		}
	}
}

func TestRegistryExpandEntity(t *testing.T) {
	host := pattern.HostEntityFrom(
		"Contact",
		"联系人",
		[]pattern.HostField{{Name: "name"}},
		[]string{"name"},
		[]string{"name"},
	)
	got, err := pattern.DefaultRegistry().ExpandEntity(host, []pattern.PatternRef{{Name: "crud"}})
	if err != nil {
		t.Fatal(err)
	}
	if got == nil {
		t.Fatal("expected capabilities")
	}
	if got.Entity != "Contact" {
		t.Fatalf("entity = %q", got.Entity)
	}
	_ = capir.EntityCapabilities{} // ensure capir types link
}
