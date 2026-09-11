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

func TestCrudPageKinds(t *testing.T) {
	// PageKinds are the CapIR/TIR page.kind values emitted by crud RenderTouches.
	expectedKinds := []string{"list", "form"}
	rt := pattern.CrudPattern{}.RenderTouches()
	if len(rt.PageKinds) != len(expectedKinds) {
		t.Fatalf("PageKinds count = %d, want %d", len(rt.PageKinds), len(expectedKinds))
	}
	for i, k := range expectedKinds {
		if rt.PageKinds[i] != k {
			t.Fatalf("PageKinds[%d] = %q, want %q", i, rt.PageKinds[i], k)
		}
	}
}

func TestCrudName(t *testing.T) {
	name := pattern.CrudPattern{}.Name()
	if name != "crud" {
		t.Fatalf("CrudPattern.Name() = %q, want %q", name, "crud")
	}
}

func TestCrudSearchFieldsWithListColsPrecedence(t *testing.T) {
	// When list_cols is provided and contains valid searchable fields,
	// crudSearchFields returns list_cols fields (filtered for internal fields).
	ctx := pattern.ExpandContext{
		Entity: pattern.HostEntityFrom(
			"Product",
			"产品",
			[]pattern.HostField{
				{Name: "id", Type: "integer"},
				{Name: "name", Type: "string"},
				{Name: "category", Type: "enum"},
				{Name: "description", Type: "string"},
			},
			[]string{"name", "category"}, // list_cols: name, category
			[]string{"name", "description"},
		),
	}
	// Directly test via expand (crudSearchFields is unexported)
	got, err := pattern.CrudPattern{}.Expand(ctx)
	if err != nil {
		t.Fatal(err)
	}
	// list_cols has "name" and "category" which are string/enum
	if len(got.Pages) < 1 {
		t.Fatal("expected pages")
	}
	if len(got.Pages[0].SearchFields) != 2 {
		t.Fatalf("SearchFields count = %d, want 2", len(got.Pages[0].SearchFields))
	}
	if got.Pages[0].SearchFields[0] != "name" {
		t.Fatalf("SearchFields[0] = %q, want name", got.Pages[0].SearchFields[0])
	}
	if got.Pages[0].SearchFields[1] != "category" {
		t.Fatalf("SearchFields[1] = %q, want category", got.Pages[0].SearchFields[1])
	}
}

func TestCrudSearchFieldsFallsBackToAllStringFields(t *testing.T) {
	// When list_cols is empty or contains only non-searchable fields,
	// falls back to collecting all string/enum fields.
	ctx := pattern.ExpandContext{
		Entity: pattern.HostEntityFrom(
			"Article",
			"文章",
			[]pattern.HostField{
				{Name: "title", Type: "string"},
				{Name: "body", Type: "string"},
				{Name: "status", Type: "enum"},
				{Name: "author_id", Type: "integer"},
			},
			nil, // no list_cols
			[]string{"title"},
		),
	}
	got, err := pattern.CrudPattern{}.Expand(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Pages[0].SearchFields) != 3 {
		t.Fatalf("SearchFields count = %d, want 3 (title, body, status)", len(got.Pages[0].SearchFields))
	}
}

func TestCrudSearchFieldsSkipInternalFields(t *testing.T) {
	// When list_cols contains internal field names (id, created_at, etc.),
	// crudSearchFields skips them.
	ctx := pattern.ExpandContext{
		Entity: pattern.HostEntityFrom(
			"Invoice",
			"发票",
			[]pattern.HostField{
				{Name: "id", Type: "integer"},
				{Name: "number", Type: "string"},
				{Name: "amount", Type: "number"},
			},
			[]string{"id", "number"}, // id is internal, should be skipped
			[]string{"number"},
		),
	}
	got, err := pattern.CrudPattern{}.Expand(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Pages[0].SearchFields) != 1 {
		t.Fatalf("SearchFields count = %d, want 1 (number only, id filtered)", len(got.Pages[0].SearchFields))
	}
	if got.Pages[0].SearchFields[0] != "number" {
		t.Fatalf("SearchFields[0] = %q, want number", got.Pages[0].SearchFields[0])
	}
}

func TestCrudSearchFieldsWithNonSearchableListCols(t *testing.T) {
	// When list_cols contains only non-searchable types (integer, number),
	// falls back to all string/enum fields.
	ctx := pattern.ExpandContext{
		Entity: pattern.HostEntityFrom(
			"OrderLine",
			"订单行",
			[]pattern.HostField{
				{Name: "id", Type: "integer"},
				{Name: "qty", Type: "integer"},
				{Name: "price", Type: "number"},
				{Name: "note", Type: "string"},
			},
			[]string{"qty", "price"}, // non-searchable
			[]string{"note"},
		),
	}
	got, err := pattern.CrudPattern{}.Expand(ctx)
	if err != nil {
		t.Fatal(err)
	}
	// Falls back to all string/enum: just "note"
	if len(got.Pages[0].SearchFields) != 1 {
		t.Fatalf("SearchFields count = %d, want 1", len(got.Pages[0].SearchFields))
	}
	if got.Pages[0].SearchFields[0] != "note" {
		t.Fatalf("SearchFields[0] = %q, want note", got.Pages[0].SearchFields[0])
	}
}

func TestCrudSearchFieldsEmptyFields(t *testing.T) {
	// Entity with no fields should produce nil SearchFields.
	ctx := pattern.ExpandContext{
		Entity: pattern.HostEntityFrom("Empty", "空", nil, nil, nil),
	}
	_, err := pattern.CrudPattern{}.Expand(ctx)
	if err == nil {
		t.Fatal("expected error for entity without fields")
	}
}

func TestCrudEndpointsResourceAndParams(t *testing.T) {
	ctx := pattern.ExpandContext{
		Entity: pattern.HostEntityFrom(
			"UserProfile",
			"用户资料",
			[]pattern.HostField{{Name: "username", Type: "string"}},
			[]string{"username"},
			[]string{"username"},
		),
	}
	got, err := pattern.CrudPattern{}.Expand(ctx)
	if err != nil {
		t.Fatal(err)
	}
	// Resource and parameter naming follows Go conventions (snake_case)
	if got.Endpoints[0].Resource != "UserProfile" {
		t.Fatalf("Resource = %q, want UserProfile", got.Endpoints[0].Resource)
	}
	if got.Endpoints[0].Path != "user_profiles" {
		t.Fatalf("Path = %q, want user_profiles", got.Endpoints[0].Path)
	}
	if got.Endpoints[0].Parameter != "user_profile" {
		t.Fatalf("Parameter = %q, want user_profile", got.Endpoints[0].Parameter)
	}
}

func TestCrudAPIs(t *testing.T) {
	ctx := pattern.ExpandContext{
		Entity: pattern.HostEntityFrom(
			"Customer",
			"客户",
			[]pattern.HostField{{Name: "name", Type: "string"}},
			[]string{"name"},
			[]string{"name"},
		),
	}
	got, err := pattern.CrudPattern{}.Expand(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.APIs) != 1 {
		t.Fatalf("APIs = %d, want 1", len(got.APIs))
	}
	if got.APIs[0].Name != "customers" {
		t.Fatalf("APIs[0].Name = %q, want customers", got.APIs[0].Name)
	}
	if got.APIs[0].Base != "/api/customers" {
		t.Fatalf("APIs[0].Base = %q, want /api/customers", got.APIs[0].Base)
	}
}

func TestCrudMenus(t *testing.T) {
	ctx := pattern.ExpandContext{
		Entity: pattern.HostEntityFrom(
			"Customer",
			"客户",
			[]pattern.HostField{{Name: "name", Type: "string"}},
			[]string{"name"},
			[]string{"name"},
		),
	}
	got, err := pattern.CrudPattern{}.Expand(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Menus) != 1 {
		t.Fatalf("Menus = %d, want 1", len(got.Menus))
	}
	if got.Menus[0].Title != "客户" {
		t.Fatalf("Menus[0].Title = %q, want 客户", got.Menus[0].Title)
	}
	if got.Menus[0].Path != "/customers" {
		t.Fatalf("Menus[0].Path = %q, want /customers", got.Menus[0].Path)
	}
	if got.Menus[0].Icon != "entity" {
		t.Fatalf("Menus[0].Icon = %q, want entity", got.Menus[0].Icon)
	}
}

func TestCrudPagesContainsListAndForms(t *testing.T) {
	ctx := pattern.ExpandContext{
		Entity: pattern.HostEntityFrom(
			"Task",
			"任务",
			[]pattern.HostField{{Name: "title", Type: "string"}},
			[]string{"title"},
			[]string{"title"},
		),
	}
	got, err := pattern.CrudPattern{}.Expand(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Pages) != 3 {
		t.Fatalf("Pages = %d, want 3 (list + create + edit)", len(got.Pages))
	}
	// Verify page kinds: list, form, form
	if got.Pages[0].Kind != "list" {
		t.Fatalf("Pages[0].Kind = %q, want list", got.Pages[0].Kind)
	}
	if got.Pages[1].Kind != "form" {
		t.Fatalf("Pages[1].Kind = %q, want form", got.Pages[1].Kind)
	}
	if got.Pages[2].Kind != "form" {
		t.Fatalf("Pages[2].Kind = %q, want form", got.Pages[2].Kind)
	}
	// Verify paths
	if got.Pages[0].Path != "/tasks" {
		t.Fatalf("Pages[0].Path = %q, want /tasks", got.Pages[0].Path)
	}
	if got.Pages[1].Path != "/tasks/create" {
		t.Fatalf("Pages[1].Path = %q, want /tasks/create", got.Pages[1].Path)
	}
	if got.Pages[2].Path != "/tasks/:id/edit" {
		t.Fatalf("Pages[2].Path = %q, want /tasks/:id/edit", got.Pages[2].Path)
	}
}

func TestCrudEmitSchema(t *testing.T) {
	ctx := pattern.ExpandContext{
		Entity: pattern.HostEntityFrom(
			"Customer",
			"客户",
			[]pattern.HostField{{Name: "name", Type: "string"}},
			[]string{"name"},
			[]string{"name"},
		),
	}
	got, err := pattern.CrudPattern{}.Expand(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !got.EmitSchema {
		t.Fatal("expected EmitSchema = true")
	}
}

func TestCrudPatternsArray(t *testing.T) {
	ctx := pattern.ExpandContext{
		Entity: pattern.HostEntityFrom(
			"Customer",
			"客户",
			[]pattern.HostField{{Name: "name", Type: "string"}},
			[]string{"name"},
			[]string{"name"},
		),
	}
	got, err := pattern.CrudPattern{}.Expand(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got.Patterns[0] != "crud" {
		t.Fatalf("Patterns[0] = %q, want crud", got.Patterns[0])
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
