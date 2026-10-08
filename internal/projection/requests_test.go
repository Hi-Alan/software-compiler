package projection

import (
	"github.com/Alan/SoftwareCompiler/internal/capir"
	"reflect"
	"testing"
)

func requestFixture() *capir.Document {
	return &capir.Document{InputContract: &capir.InputContract{Entities: []capir.EntityInput{{Entity: "Customer", FormFields: []string{"name", "secret"}, Fields: []capir.InputField{{Name: "name", Type: "string"}, {Name: "secret", Type: "string", WriteOnly: true}, {Name: "unused", Type: "string"}}}}}, Entities: []capir.EntityCapabilities{{Entity: "Customer", Endpoints: []capir.EndpointCap{{Actions: []string{"list"}}}, Pages: []capir.PageCap{{Kind: "list", Search: "name"}}}}}
}

func TestRequestsDoNotFallBackToFullSchema(t *testing.T) {
	cap := requestFixture()
	dp := NewProjection(Authorization{})
	if d := DeriveRequests(cap, dp); len(d) != 0 {
		t.Fatal(d)
	}
	req := dp.Requests[0]
	if !reflect.DeepEqual(req.FilterKeys, []string{"created_at", "name", "updated_at"}) {
		t.Fatal(req.FilterKeys)
	}
	if req.Pagination.DefaultSize != 20 || req.Pagination.MaxSize != 100 {
		t.Fatal(req.Pagination)
	}
	cap.Entities[0].QueryIntents = []string{"filterable", "sortable"}
	if d := DeriveRequests(cap, dp); len(d) != 0 {
		t.Fatal(d)
	}
	if !reflect.DeepEqual(dp.Requests[0].Sortable, []string{"name"}) {
		t.Fatal(dp.Requests[0].Sortable)
	}
}

func TestRequestsNegativePatches(t *testing.T) {
	cases := []struct {
		name  string
		patch func(*capir.Document)
	}{
		{"unknown_search", func(c *capir.Document) { c.Entities[0].Pages[0].Search = "missing" }},
		{"cursor_missing_stable", func(c *capir.Document) { c.Entities[0].CursorSupport = true }},
		{"cursor_hidden_stable", func(c *capir.Document) { c.Entities[0].CursorSupport = true; c.Entities[0].StableSortColumn = "secret" }},
		{"invalid_page_caps", func(c *capir.Document) { c.Entities[0].MaxPageSize = 10; c.Entities[0].DefaultPageSize = 20 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := requestFixture()
			tc.patch(c)
			d := DeriveRequests(c, NewProjection(Authorization{}))
			if len(d) == 0 || d[0].Code != "WIRE-007" {
				t.Fatal(d)
			}
		})
	}
}
