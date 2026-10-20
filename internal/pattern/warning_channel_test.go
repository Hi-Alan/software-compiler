package pattern_test

import (
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/pattern"
)

func TestSearchExpandEmitsSavedViewsCursorWarning(t *testing.T) {
	host := pattern.HostEntityFrom("Item", "Item", []pattern.HostField{
		{Name: "name", Type: "string"},
	}, []string{"name"}, nil)
	caps, err := pattern.SearchPattern{}.Expand(pattern.ExpandContext{
		Entity: host,
		Params: map[string]any{
			"filter_operators": []string{"eq"},
			"pagination_mode":  "cursor",
			"enabled":          true,
		},
		Patterns: []pattern.PatternRef{{Name: "crud"}, {Name: "search"}},
	})
	if err == nil {
		t.Fatal("expected warning error from Expand")
	}
	diags := diagnostic.FromError(err)
	if len(diags) != 1 || diags[0].Code != "PAT-SRCH-WARN-001" {
		t.Fatalf("diagnostics = %#v, want PAT-SRCH-WARN-001", diags)
	}
	if caps.Entity != "Item" {
		t.Fatalf("caps entity = %q, want Item despite warning", caps.Entity)
	}

	_, warns, err := pattern.DefaultRegistry().ExpandEntity(host, []pattern.PatternRef{
		{Name: "crud"},
		{Name: "search", Params: map[string]any{
			"filter_operators": []string{"eq"},
			"pagination_mode":  "cursor",
			"enabled":          true,
		}},
	})
	if err != nil {
		t.Fatalf("ExpandEntity failed: %v", err)
	}
	if !containsCode(warns, "PAT-SRCH-WARN-001") {
		t.Fatalf("ExpandEntity warnings = %#v", warns)
	}
}

func TestReportingExpandEmitsMissingCrudWarning(t *testing.T) {
	host := pattern.HostEntityFrom("Stat", "Stat", []pattern.HostField{
		{Name: "amount", Type: "decimal"},
	}, nil, nil)
	_, warns, err := pattern.DefaultRegistry().ExpandEntity(host, []pattern.PatternRef{
		{Name: "reporting", Params: map[string]any{
			"metrics": []map[string]any{{"name": "total", "agg": "sum", "field": "amount"}},
			"ranges":  []map[string]any{{"name": "all_time", "period": "all"}},
		}},
	})
	if err != nil {
		t.Fatalf("ExpandEntity failed: %v", err)
	}
	if !containsCode(warns, "PAT-RPT-WARN-001") {
		t.Fatalf("warnings = %#v, want PAT-RPT-WARN-001", warns)
	}
}

func TestCrudBehaviorsSoftDeleteMissingDeletedAtWarning(t *testing.T) {
	ctx := pattern.ExpandContext{
		Entity: pattern.HostEntityFrom("Log", "Log", []pattern.HostField{{Name: "msg", Type: "string"}}, nil, nil),
		Params: map[string]any{"delete_semantics": "soft_delete"},
	}
	_, err := pattern.CrudBehaviorsPattern{}.Expand(ctx)
	if err == nil {
		t.Fatal("expected PAT-020 warning")
	}
	diags := diagnostic.FromError(err)
	if !containsCode(diags, "PAT-020") {
		t.Fatalf("diagnostics = %#v", diags)
	}
}

func TestSearchExpandEmitsImplicitColumnsWarning(t *testing.T) {
	host := pattern.HostEntityFrom("Item", "Item", []pattern.HostField{{Name: "name", Type: "string"}}, nil, nil)
	_, warns, err := pattern.DefaultRegistry().ExpandEntity(host, []pattern.PatternRef{
		{Name: "crud"},
		{Name: "search", Params: map[string]any{"filter_operators": []string{"eq"}}},
	})
	if err != nil {
		t.Fatalf("ExpandEntity failed: %v", err)
	}
	if !containsCode(warns, "PAT-SRCH-WARN-002") {
		t.Fatalf("warnings = %#v", warns)
	}
}

func containsCode(diags []diagnostic.Diagnostic, code string) bool {
	for _, d := range diags {
		if d.Code == code {
			return true
		}
	}
	return false
}
