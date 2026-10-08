package wire_test

import (
	"reflect"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/projection"
	"github.com/Alan/SoftwareCompiler/internal/projection/wire"
	"github.com/Alan/SoftwareCompiler/internal/tir2"
)

// fixture builds a minimal DP + lowered IRs: one schema entity with a
// reference column's catalog, one list and two form pages.
func fixture() (*projection.Projection, *tir2.Backend, *tir2.Frontend) {
	dp := &projection.Projection{
		Version: projection.Version,
		Entities: []projection.EntityProjection{
			{
				Entity:      "Ticket",
				ListKeys:    []string{"id", "title", "category", "created_at", "updated_at"},
				GetKeys:     []string{"id", "title", "category", "created_at", "updated_at"},
				FilterKeys:  []string{"created_at", "title", "updated_at"},
				QueryKeys:   []string{"filter", "page", "page_size", "search", "sort", "sort_dir"},
				Sortable:    []string{"created_at", "title", "updated_at"},
				SearchKeys:  []string{"title"},
				Pagination:  &projection.RequestPagination{Mode: "page", DefaultSize: 20, MaxSize: 100},
				AuthTrimmed: []string{"secret"},
			},
			{
				Entity:     "Category",
				ListKeys:   []string{"id", "name", "is_sentinel", "created_at", "updated_at"},
				GetKeys:    []string{"id", "name", "is_sentinel", "created_at", "updated_at"},
				Pagination: &projection.RequestPagination{Mode: "page", DefaultSize: 20, MaxSize: 100},
			},
		},
	}
	backend := &tir2.Backend{
		App: tir2.App{Name: "demo", Title: "Demo"},
		Entities: []tir2.Entity{
			{Name: "Ticket", Fields: []tir2.Field{
				{Name: "id", Column: "id", Type: "id", System: true},
				{Name: "title", Column: "title", Type: "string"},
				{Name: "category", Column: "category_id", Type: "reference"},
				{Name: "created_at", Column: "created_at", Type: "timestamp", System: true},
				{Name: "updated_at", Column: "updated_at", Type: "timestamp", System: true},
			}},
			{Name: "Category", Fields: []tir2.Field{
				{Name: "id", Column: "id", Type: "id", System: true},
				{Name: "name", Column: "name", Type: "string"},
				{Name: "is_sentinel", Column: "is_sentinel", Type: "boolean"},
				{Name: "created_at", Column: "created_at", Type: "timestamp", System: true},
				{Name: "updated_at", Column: "updated_at", Type: "timestamp", System: true},
			}},
		},
		Endpoints: []tir2.Endpoint{
			{Resource: "Ticket", Path: "tickets", Actions: []string{"list", "create", "get", "update", "delete"}},
			{Resource: "Category", Path: "categories", Actions: []string{"list", "create", "get", "update", "delete"}},
		},
	}
	frontend := &tir2.Frontend{
		App: tir2.App{Name: "demo", Title: "Demo"},
		Pages: []tir2.Page{
			{Kind: "list", Entity: "Ticket", Path: "/tickets", API: "tickets", Columns: []tir2.PageCol{
				{Name: "title", Type: "string"},
				{Name: "category", Type: "reference"},
			}},
			{Kind: "form", Entity: "Ticket", Path: "/tickets/create", API: "tickets", Fields: []tir2.PageField{
				{Name: "title", Type: "string"},
				{Name: "category", Type: "reference", Selector: &tir2.Selector{
					Entity: "Category", Path: "categories", Display: "name", DisplayColumn: "name", SentinelField: "is_sentinel",
				}},
			}},
			{Kind: "form", Entity: "Ticket", Path: "/tickets/:id/edit", API: "tickets", Fields: []tir2.PageField{
				{Name: "title", Type: "string"},
			}},
		},
		APIs: []tir2.API{
			{Name: "tickets", Entity: "Ticket", Base: "/api/tickets"},
			{Name: "categories", Entity: "Category", Base: "/api/categories"},
		},
	}
	return dp, backend, frontend
}

// TestWireIsReadOnly proves the one-way rule structurally: a Wire call must
// leave both target IRs byte-identical (deep-equal) to their pre-call state.
// The contract reads the IRs; nothing it derives may flow back into them —
// the frontend types were fixed in Lower from L2, and no wire decision
// rewrites a TIR fact.
func TestWireIsReadOnly(t *testing.T) {
	dp, backend, frontend := fixture()
	backendBefore, frontendBefore := *backend, *frontend
	dpBefore := *dp
	dp.Entities[0].ListKeys = append([]string(nil), dp.Entities[0].ListKeys...)

	if _, err := wire.Wire(dp, backend, frontend); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(backendBefore, *backend) {
		t.Fatal("wire mutated the backend TIR — the one-way rule is broken")
	}
	if !reflect.DeepEqual(frontendBefore, *frontend) {
		t.Fatal("wire mutated the frontend TIR — the one-way rule is broken")
	}
	if !reflect.DeepEqual(dpBefore.Entities, dp.Entities) {
		t.Fatal("wire mutated the DP entities — the one-way rule is broken")
	}
}

func TestWireDerivesViewsAndReadShapes(t *testing.T) {
	dp, backend, frontend := fixture()
	contract, err := wire.Wire(dp, backend, frontend)
	if err != nil {
		t.Fatal(err)
	}
	if contract.App != "demo" {
		t.Fatal(contract.App)
	}
	// The read shapes are the DP L2 aggregates verbatim — never re-derived.
	if !reflect.DeepEqual(contract.ReadShapes[0].ListKeys, dp.Entities[0].ListKeys) {
		t.Fatal(contract.ReadShapes[0].ListKeys)
	}
	if !reflect.DeepEqual(contract.ReadShapes[0].AuthTrimmed, []string{"secret"}) {
		t.Fatal(contract.ReadShapes[0].AuthTrimmed)
	}

	var list, create, edit *wire.ViewShape
	for i := range contract.Views {
		switch contract.Views[i].ViewID {
		case "/tickets":
			list = &contract.Views[i]
		case "/tickets/create":
			create = &contract.Views[i]
		case "/tickets/:id/edit":
			edit = &contract.Views[i]
		}
	}
	if list == nil || create == nil || edit == nil {
		t.Fatal(contract.Views)
	}
	// The list read: DP L3 mode and whitelists, the frontend's base, the
	// narrowed query intents.
	var listSrc *wire.Source
	for i := range list.Sources {
		if list.Sources[i].Name == "list" {
			listSrc = &list.Sources[i]
		}
	}
	if listSrc == nil || listSrc.Method != "GET" || listSrc.Path != "/api/tickets" {
		t.Fatal(list.Sources)
	}
	if listSrc.Response != "TicketListResponse" || listSrc.Pagination == nil || listSrc.Pagination.Mode != "page" {
		t.Fatal(listSrc)
	}
	if !reflect.DeepEqual(listSrc.FilterKeys, []string{"created_at", "title", "updated_at"}) {
		t.Fatal(listSrc.FilterKeys)
	}
	if !reflect.DeepEqual(listSrc.QueryKeys, []string{"page", "page_size", "search", "filter", "sort", "sort_dir"}) {
		t.Fatal(listSrc.QueryKeys)
	}
	// The row contract: the presentation columns' keys, from the L2 set.
	if !reflect.DeepEqual(list.RowFields, []string{"id", "title", "category"}) {
		t.Fatal(list.RowFields)
	}
	// The create form submits POST and reads the catalog for its reference.
	var submit, lookup *wire.Source
	for i := range create.Sources {
		switch create.Sources[i].Name {
		case "submit":
			submit = &create.Sources[i]
		case "lookup_category":
			lookup = &create.Sources[i]
		}
	}
	if submit == nil || submit.Method != "POST" || submit.Path != "/api/tickets" || submit.Response != wire.CreatedIDResponse {
		t.Fatal(create.Sources)
	}
	if lookup == nil || lookup.Path != "/api/categories" {
		t.Fatal(create.Sources)
	}
	if !reflect.DeepEqual(lookup.LookupKeys, []string{"id", "name", "is_sentinel"}) {
		t.Fatal(lookup.LookupKeys)
	}
	// The edit form prefills from the entity read and submits PUT.
	var detail, editSubmit *wire.Source
	for i := range edit.Sources {
		switch edit.Sources[i].Name {
		case "detail":
			detail = &edit.Sources[i]
		case "submit":
			editSubmit = &edit.Sources[i]
		}
	}
	if detail == nil || detail.Path != "/api/tickets/:id" {
		t.Fatal(edit.Sources)
	}
	if editSubmit == nil || editSubmit.Method != "PUT" || editSubmit.Response != "Ticket" {
		t.Fatal(edit.Sources)
	}
}

// TestWireRejectsUndeliverableKeys pins the construction guarantees: a page
// that consumes a key the L2 row does not carry, and a lookup whose keys the
// catalog row does not carry, are compile-time errors — never runtime gaps.
func TestWireRejectsUndeliverableKeys(t *testing.T) {
	t.Run("row_key_not_in_l2", func(t *testing.T) {
		dp, backend, frontend := fixture()
		frontend.Pages[0].Columns = append(frontend.Pages[0].Columns, tir2.PageCol{Name: "ghost"})
		if _, err := wire.Wire(dp, backend, frontend); err == nil {
			t.Fatal("a column whose key the L2 list row does not carry must be rejected")
		}
	})
	t.Run("lookup_key_not_in_catalog_row", func(t *testing.T) {
		dp, backend, frontend := fixture()
		frontend.Pages[1].Fields[1].Selector.DisplayColumn = "ghost"
		if _, err := wire.Wire(dp, backend, frontend); err == nil {
			t.Fatal("a lookup key the catalog list row does not carry must be rejected")
		}
	})
	t.Run("page_entity_not_projected", func(t *testing.T) {
		dp, backend, frontend := fixture()
		frontend.Pages[0].Entity = "Stranger"
		if _, err := wire.Wire(dp, backend, frontend); err == nil {
			t.Fatal("a page over an entity the DP did not project must be rejected")
		}
	})
	t.Run("api_entry_missing", func(t *testing.T) {
		dp, backend, frontend := fixture()
		frontend.Pages[0].API = "nowhere"
		if _, err := wire.Wire(dp, backend, frontend); err == nil {
			t.Fatal("a page naming an undeclared API client must be rejected")
		}
	})
}
