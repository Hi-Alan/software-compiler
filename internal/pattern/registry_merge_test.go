package pattern

import (
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
)

type staticPattern struct {
	name string
	caps capir.EntityCapabilities
}

func (p staticPattern) Name() string { return p.name }

func (p staticPattern) Expand(ExpandContext) (capir.EntityCapabilities, error) {
	return p.caps, nil
}

func TestRegistryMergesCrudAndLookupInEitherOrder(t *testing.T) {
	host := HostEntityFrom(
		"ComplaintCategory",
		"投诉类别",
		[]HostField{
			{Name: "name", Type: "string"},
			{Name: "sort_order", Type: "integer"},
			{Name: "is_sentinel", Type: "boolean"},
		},
		[]string{"name"},
		[]string{"name"},
	)
	lookup := PatternRef{Name: "lookup", Params: map[string]any{
		"display_field":  "name",
		"sort_field":     "sort_order",
		"sentinel_field": "is_sentinel",
		"allow_inactive": true,
	}}

	for _, refs := range [][]PatternRef{
		{{Name: "crud"}, lookup},
		{lookup, {Name: "crud"}},
	} {
		got, err := DefaultRegistry().ExpandEntity(host, refs)
		if err != nil {
			t.Fatal(err)
		}
		if !got.EmitSchema || len(got.Endpoints) != 1 {
			t.Fatalf("crud capability was lost: %+v", got)
		}
		if got.CatalogRole != "lookup_catalog" ||
			got.DisplayField != "name" ||
			got.SentinelField != "is_sentinel" ||
			got.SortField != "sort_order" ||
			!got.AllowInactive {
			t.Fatalf("lookup metadata was lost: %+v", got)
		}
	}
}

func TestRegistryRejectsDuplicatePatternWithoutBIRValidation(t *testing.T) {
	host := HostEntityFrom("Customer", "客户", []HostField{{Name: "name", Type: "string"}}, nil, nil)
	_, err := DefaultRegistry().ExpandEntity(host, []PatternRef{{Name: "crud"}, {Name: "crud"}})
	if err == nil || !strings.Contains(err.Error(), "PAT-002") {
		t.Fatalf("expected PAT-002, got %v", err)
	}
}

func TestCapabilityMergeAllowsMonotoneEndpointActions(t *testing.T) {
	registry := &Registry{}
	registry.Register(staticPattern{name: "base", caps: capir.EntityCapabilities{
		Entity: "Quote",
		Endpoints: []capir.EndpointCap{{
			Resource: "Quote", Style: "rest_resource", Path: "quotes", Parameter: "quote",
			Actions: []string{"get", "update"},
		}},
	}})
	registry.Register(staticPattern{name: "approval", caps: capir.EntityCapabilities{
		Entity: "Quote",
		Endpoints: []capir.EndpointCap{{
			Resource: "Quote", Style: "rest_resource", Path: "quotes", Parameter: "quote",
			Actions: []string{"update", "approve", "reject"},
		}},
	}})

	got, err := registry.ExpandEntity(HostEntity{Name: "Quote"}, []PatternRef{{Name: "base"}, {Name: "approval"}})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"get", "update", "approve", "reject"}
	if len(got.Endpoints) != 1 || !equalStrings(got.Endpoints[0].Actions, want) {
		t.Fatalf("actions = %v, want %v", got.Endpoints[0].Actions, want)
	}
}

func TestCapabilityMergeNormalizesDuplicatesWithinOneFragment(t *testing.T) {
	registry := &Registry{}
	registry.Register(staticPattern{name: "duplicated", caps: capir.EntityCapabilities{
		Entity: "Quote",
		Endpoints: []capir.EndpointCap{{
			Resource: "Quote", Style: "rest_resource", Path: "quotes", Parameter: "quote",
			Actions: []string{"get", "get", "update"},
		}},
		Pages: []capir.PageCap{{
			Kind: "form", Entity: "Quote", Label: "报价", Path: "/quotes/edit", API: "quotes",
			FormFields: []string{"number", "number", "customer"},
		}},
	}})

	got, err := registry.ExpandEntity(HostEntity{Name: "Quote"}, []PatternRef{{Name: "duplicated"}})
	if err != nil {
		t.Fatal(err)
	}
	if !equalStrings(got.Endpoints[0].Actions, []string{"get", "update"}) {
		t.Fatalf("actions were not normalized: %v", got.Endpoints[0].Actions)
	}
	if !equalStrings(got.Pages[0].FormFields, []string{"number", "customer"}) {
		t.Fatalf("form fields were not normalized: %v", got.Pages[0].FormFields)
	}
}

func TestCapabilityMergeUnionsPageFields(t *testing.T) {
	registry := &Registry{}
	registry.Register(staticPattern{name: "base", caps: capir.EntityCapabilities{
		Entity: "Quote",
		Pages: []capir.PageCap{{
			Kind: "form", Entity: "Quote", Label: "报价", Path: "/quotes/edit", API: "quotes",
			FormFields: []string{"number", "customer"},
		}},
	}})
	registry.Register(staticPattern{name: "extra", caps: capir.EntityCapabilities{
		Entity: "Quote",
		Pages: []capir.PageCap{{
			Kind: "form", Entity: "Quote", Label: "报价", Path: "/quotes/edit", API: "quotes",
			FormFields: []string{"customer", "note"},
		}},
	}})

	got, err := registry.ExpandEntity(HostEntity{Name: "Quote"}, []PatternRef{{Name: "base"}, {Name: "extra"}})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"number", "customer", "note"}
	if len(got.Pages) != 1 || !equalStrings(got.Pages[0].FormFields, want) {
		t.Fatalf("form fields = %v, want %v", got.Pages[0].FormFields, want)
	}
}

func TestCapabilityMergeDeduplicatesEqualClaims(t *testing.T) {
	api := capir.APICap{Name: "quotes", Entity: "Quote", Base: "/api/quotes"}
	menu := capir.MenuCap{Title: "报价", Path: "/quotes", Icon: "entity"}
	relation := capir.EntityRelation{Name: "lines", Kind: "collection", Target: "QuoteLine", Strength: "master_detail"}
	caps := capir.EntityCapabilities{
		Entity: "Quote", APIs: []capir.APICap{api}, Menus: []capir.MenuCap{menu},
		Relations: []capir.EntityRelation{relation},
	}
	registry := &Registry{}
	registry.Register(staticPattern{name: "one", caps: caps})
	registry.Register(staticPattern{name: "two", caps: caps})

	got, err := registry.ExpandEntity(HostEntity{Name: "Quote"}, []PatternRef{{Name: "one"}, {Name: "two"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.APIs) != 1 || len(got.Menus) != 1 || len(got.Relations) != 1 {
		t.Fatalf("equal claims were not deduplicated: %+v", got)
	}
}

func TestCapabilityMergeRejectsConflictingClaims(t *testing.T) {
	tests := []struct {
		name string
		a    capir.EntityCapabilities
		b    capir.EntityCapabilities
		key  string
	}{
		{
			name: "endpoint shape",
			a: capir.EntityCapabilities{Entity: "Quote", Endpoints: []capir.EndpointCap{{
				Resource: "Quote", Style: "rest_resource", Path: "quotes", Parameter: "quote",
			}}},
			b: capir.EntityCapabilities{Entity: "Quote", Endpoints: []capir.EndpointCap{{
				Resource: "Quote", Style: "rpc", Path: "quote", Parameter: "id",
			}}},
			key: "endpoints[Quote]",
		},
		{
			name: "API",
			a:    capir.EntityCapabilities{Entity: "Quote", APIs: []capir.APICap{{Name: "quotes", Entity: "Quote", Base: "/api/quotes"}}},
			b:    capir.EntityCapabilities{Entity: "Quote", APIs: []capir.APICap{{Name: "quotes", Entity: "Quote", Base: "/api/v2/quotes"}}},
			key:  "apis[quotes]",
		},
		{
			name: "menu",
			a:    capir.EntityCapabilities{Entity: "Quote", Menus: []capir.MenuCap{{Title: "报价", Path: "/quotes", Icon: "entity"}}},
			b:    capir.EntityCapabilities{Entity: "Quote", Menus: []capir.MenuCap{{Title: "报价单", Path: "/quotes", Icon: "file"}}},
			key:  "menus[/quotes]",
		},
		{
			name: "page shape",
			a:    capir.EntityCapabilities{Entity: "Quote", Pages: []capir.PageCap{{Kind: "list", Entity: "Quote", Label: "报价", Path: "/quotes", API: "quotes"}}},
			b:    capir.EntityCapabilities{Entity: "Quote", Pages: []capir.PageCap{{Kind: "form", Entity: "Quote", Label: "报价", Path: "/quotes", API: "quotes"}}},
			key:  "pages[/quotes]",
		},
		{
			name: "relation",
			a:    capir.EntityCapabilities{Entity: "Quote", Relations: []capir.EntityRelation{{Name: "lines", Kind: "collection", Target: "QuoteLine", Strength: "master_detail"}}},
			b:    capir.EntityCapabilities{Entity: "Quote", Relations: []capir.EntityRelation{{Name: "lines", Kind: "collection", Target: "DraftLine", Strength: "master_detail"}}},
			key:  "relations[lines|collection]",
		},
		{
			name: "lookup metadata",
			a:    capir.EntityCapabilities{Entity: "Quote", CatalogRole: "lookup_catalog", DisplayField: "name", SortField: "sort_order"},
			b:    capir.EntityCapabilities{Entity: "Quote", CatalogRole: "lookup_catalog", DisplayField: "title", SortField: "sort_order"},
			key:  "lookup_metadata",
		},
		{
			name: "lookup boolean zero value",
			a:    capir.EntityCapabilities{Entity: "Quote", CatalogRole: "lookup_catalog", DisplayField: "name", AllowInactive: false},
			b:    capir.EntityCapabilities{Entity: "Quote", CatalogRole: "lookup_catalog", DisplayField: "name", AllowInactive: true},
			key:  "lookup_metadata",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			registry := &Registry{}
			registry.Register(staticPattern{name: "one", caps: tc.a})
			registry.Register(staticPattern{name: "two", caps: tc.b})
			_, err := registry.ExpandEntity(HostEntity{Name: "Quote"}, []PatternRef{{Name: "one"}, {Name: "two"}})
			if err == nil || !strings.Contains(err.Error(), "PAT-CONFLICT-001") || !strings.Contains(err.Error(), tc.key) {
				t.Fatalf("expected conflict for %s, got %v", tc.key, err)
			}
			if !strings.Contains(err.Error(), `pattern "one"`) || !strings.Contains(err.Error(), `pattern "two"`) {
				t.Fatalf("conflict does not identify both origins: %v", err)
			}
		})
	}
}

func TestCapabilityMergeRejectsInvalidFragment(t *testing.T) {
	tests := []struct {
		name string
		caps capir.EntityCapabilities
		code string
	}{
		{
			name: "empty fragment entity",
			caps: capir.EntityCapabilities{},
			code: "PAT-INV-001",
		},
		{
			name: "wrong fragment entity",
			caps: capir.EntityCapabilities{Entity: "Customer"},
			code: "PAT-CONFLICT-001",
		},
		{
			name: "wrong nested entity",
			caps: capir.EntityCapabilities{
				Entity: "Quote",
				APIs:   []capir.APICap{{Name: "customers", Entity: "Customer", Base: "/api/customers"}},
			},
			code: "PAT-INV-001",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			registry := &Registry{}
			registry.Register(staticPattern{name: "bad", caps: tc.caps})
			_, err := registry.ExpandEntity(HostEntity{Name: "Quote"}, []PatternRef{{Name: "bad"}})
			if err == nil || !strings.Contains(err.Error(), tc.code) {
				t.Fatalf("expected %s, got %v", tc.code, err)
			}
		})
	}
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
