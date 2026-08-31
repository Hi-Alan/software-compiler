package pattern_test

import (
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/pattern"
)

func lookupHost() pattern.HostEntity {
	return pattern.HostEntityFrom(
		"ComplaintCategory",
		"投诉类别",
		[]pattern.HostField{
			{Name: "name", Type: "string", Required: true},
			{Name: "sort_order", Type: "integer", Required: true},
			{Name: "is_sentinel", Type: "boolean"},
		},
		[]string{"name", "sort_order"},
		[]string{"name", "sort_order", "is_sentinel"},
	)
}

func TestLookupExpandDefaults(t *testing.T) {
	got, err := pattern.LookupPattern{}.Expand(pattern.ExpandContext{Entity: lookupHost()})
	if err != nil {
		t.Fatal(err)
	}
	if got.Entity != "ComplaintCategory" {
		t.Fatalf("entity = %q", got.Entity)
	}
	if got.CatalogRole != "lookup_catalog" {
		t.Fatalf("catalog_role = %q, want lookup_catalog", got.CatalogRole)
	}
	if got.DisplayField != "name" {
		t.Fatalf("display_field = %q, want name", got.DisplayField)
	}
	if got.SentinelField != "is_sentinel" || got.SortField != "sort_order" {
		t.Fatalf("sentinel/sort = %q/%q, want is_sentinel/sort_order", got.SentinelField, got.SortField)
	}
	if got.AllowInactive {
		t.Fatal("allow_inactive should default to false")
	}
	// lookup must not emit schema/endpoints itself; the companion crud does.
	if got.EmitSchema {
		t.Fatal("lookup must not emit schema")
	}
	if len(got.Endpoints) != 0 || len(got.Pages) != 0 {
		t.Fatalf("lookup must not emit endpoints/pages, got %d/%d", len(got.Endpoints), len(got.Pages))
	}
}

func TestLookupExpandCustomParams(t *testing.T) {
	host := pattern.HostEntityFrom(
		"Region",
		"地区",
		[]pattern.HostField{
			{Name: "title", Type: "string", Required: true},
			{Name: "special", Type: "boolean"},
			{Name: "rank", Type: "integer"},
			{Name: "is_active", Type: "boolean"},
		},
		[]string{"title"},
		[]string{"title"},
	)
	got, err := pattern.LookupPattern{}.Expand(pattern.ExpandContext{
		Entity: host,
		Params: map[string]any{
			"display_field":  "title",
			"sentinel_field": "special",
			"sort_field":     "rank",
			"on_delete":      "set_null",
			"allow_inactive": true,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.DisplayField != "title" || got.SentinelField != "special" || got.SortField != "rank" {
		t.Fatalf("display/sentinel/sort = %q/%q/%q", got.DisplayField, got.SentinelField, got.SortField)
	}
	if !got.AllowInactive {
		t.Fatal("allow_inactive = false, want true")
	}
}

func TestLookupExpandErrors(t *testing.T) {
	cases := []struct {
		name   string
		fields []pattern.HostField
		params map[string]any
		want   string
	}{
		{
			name:   "no resolvable display field",
			fields: []pattern.HostField{{Name: "code", Type: "string"}},
			want:   "display_field",
		},
		{
			name:   "custom sentinel_field missing",
			fields: []pattern.HostField{{Name: "name", Type: "string"}},
			params: map[string]any{"sentinel_field": "nope"},
			want:   "sentinel_field",
		},
		{
			name:   "custom sort_field missing",
			fields: []pattern.HostField{{Name: "name", Type: "string"}},
			params: map[string]any{"sort_field": "nope"},
			want:   "sort_field",
		},
		{
			name:   "invalid on_delete",
			fields: []pattern.HostField{{Name: "name", Type: "string"}},
			params: map[string]any{"on_delete": "cascade"},
			want:   "on_delete",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			host := pattern.HostEntityFrom("X", "X", tc.fields, nil, nil)
			_, err := pattern.LookupPattern{}.Expand(pattern.ExpandContext{Entity: host, Params: tc.params})
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.want)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error %q does not mention %q", err.Error(), tc.want)
			}
		})
	}
}
