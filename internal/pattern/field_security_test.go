package pattern_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/pattern"
)

func fieldSecurityHost() pattern.HostEntity {
	return pattern.HostEntityFrom(
		"Customer",
		"客户",
		[]pattern.HostField{
			{Name: "name", Type: "string", Required: true},
			{Name: "ssn", Type: "string"},
			{Name: "cost_price", Type: "money"},
		},
		[]string{"name"},
		[]string{"name", "ssn", "cost_price"},
	)
}

func TestFieldSecurityExpandReadableBy(t *testing.T) {
	got, err := pattern.FieldSecurityPattern{}.Expand(pattern.ExpandContext{
		Entity: fieldSecurityHost(),
		Params: map[string]any{
			"fields": []any{
				map[string]any{"field": "cost_price", "readable_by": []any{"general_manager", "finance"}},
				map[string]any{"field": "ssn", "readable_by": []any{"finance"}},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Entity != "Customer" {
		t.Fatalf("entity = %q", got.Entity)
	}
	want := []capir.FieldGrant{
		{Field: "cost_price", ReadableBy: []string{"finance", "general_manager"}},
		{Field: "ssn", ReadableBy: []string{"finance"}},
	}
	if !reflect.DeepEqual(got.FieldGrants, want) {
		t.Fatalf("field_grants = %#v, want %#v", got.FieldGrants, want)
	}
}

// TestWritableByProjection (P0 fix G1-4a) verifies that the writable_by param
// is decoded from the registry and projected to CapIR alongside readable_by.
func TestWritableByProjection(t *testing.T) {
	got, err := pattern.FieldSecurityPattern{}.Expand(pattern.ExpandContext{
		Entity: fieldSecurityHost(),
		Params: map[string]any{
			"fields": []any{
				map[string]any{
					"field":       "cost_price",
					"readable_by": []any{"finance", "general_manager"},
					"writable_by": []any{"admin", "finance"},
				},
				map[string]any{"field": "ssn", "readable_by": []any{"finance"}},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	// Expect 2 grants: (1) cost_price with readable_by+writable_by, (2) ssn with readable_by only.
	if len(got.FieldGrants) != 2 {
		t.Fatalf("expected 2 FieldGrants, got %d: %+v", len(got.FieldGrants), got.FieldGrants)
	}

	costPriceGR := got.FieldGrants[0] // cost_price with both R+W
	if len(costPriceGR.ReadableBy) != 2 {
		t.Errorf("cost_price readable_by length = %d, want 2", len(costPriceGR.ReadableBy))
	}
	wantReadable := []string{"finance", "general_manager"} // sorted
	if !reflect.DeepEqual(costPriceGR.ReadableBy, wantReadable) {
		t.Errorf("cost_price readable_by = %v, want %v", costPriceGR.ReadableBy, wantReadable)
	}
	wantWritable := []string{"admin", "finance"}
	if !reflect.DeepEqual(costPriceGR.WritableBy, wantWritable) {
		t.Errorf("cost_price writable_by = %v, want %v", costPriceGR.WritableBy, wantWritable)
	}

	ssnGR := got.FieldGrants[1] // ssn readable only
	if len(ssnGR.ReadableBy) != 1 || ssnGR.ReadableBy[0] != "finance" {
		t.Errorf("ssn readable_by = %v, want [finance]", ssnGR.ReadableBy)
	}
}

func TestFieldSecurityExpandErrors(t *testing.T) {
	cases := []struct {
		name   string
		params map[string]any
		want   string
	}{
		{
			name:   "empty fields",
			params: map[string]any{"fields": []any{}},
			want:   "non-empty fields",
		},
		{
			name: "missing readable_by",
			params: map[string]any{
				"fields": []any{map[string]any{"field": "ssn"}},
			},
			want: "at least one dimension or a profile",
		},
		{
			name: "unknown field",
			params: map[string]any{
				"fields": []any{map[string]any{"field": "nope", "readable_by": []any{"finance"}}},
			},
			want: "does not exist",
		},
		{
			name: "duplicate field",
			params: map[string]any{
				"fields": []any{
					map[string]any{"field": "ssn", "readable_by": []any{"finance"}},
					map[string]any{"field": "ssn", "readable_by": []any{"support"}},
				},
			},
			want: "duplicated",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := pattern.FieldSecurityPattern{}.Expand(pattern.ExpandContext{
				Entity: fieldSecurityHost(), Params: tc.params,
			})
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.want)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error %q does not mention %q", err.Error(), tc.want)
			}
		})
	}
}

func TestFieldSecurityExpandRegistered(t *testing.T) {
	reg := pattern.DefaultRegistry()
	if !reg.IsKnown("field-security") {
		t.Fatal("field-security not registered")
	}
	caps, _, err := reg.ExpandEntity(fieldSecurityHost(), []pattern.PatternRef{
		{Name: "field-security", Params: map[string]any{
			"fields": []any{
				map[string]any{"field": "cost_price", "readable_by": []any{"finance"}},
			},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(caps.FieldGrants) != 1 || caps.FieldGrants[0].Field != "cost_price" {
		t.Fatalf("field_grants = %#v", caps.FieldGrants)
	}
	if !caps.HasSemanticContent() {
		t.Fatal("field-security-only expansion should have semantic content")
	}
}

func TestFieldSecurityMergeConflict(t *testing.T) {
	reg := pattern.DefaultRegistry()
	host := fieldSecurityHost()
	_, _, err := reg.ExpandEntity(host, []pattern.PatternRef{
		{Name: "field-security", Params: map[string]any{
			"fields": []any{
				map[string]any{"field": "cost_price", "readable_by": []any{"finance"}},
			},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	// A second, conflicting field-security on the same entity is rejected as a
	// duplicated pattern (PAT-002) before reaching field_grants merge.
	_, _, err = reg.ExpandEntity(host, []pattern.PatternRef{
		{Name: "field-security", Params: map[string]any{
			"fields": []any{
				map[string]any{"field": "cost_price", "readable_by": []any{"finance"}},
			},
		}},
		{Name: "field-security", Params: map[string]any{
			"fields": []any{
				map[string]any{"field": "cost_price", "readable_by": []any{"support"}},
			},
		}},
	})
	if err == nil {
		t.Fatal("expected duplicate pattern error")
	}
}
