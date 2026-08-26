package bir_test

import (
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/pattern"
)

// Cross-entity static-assertion wave (2026-08): document-flow source-side
// checks, permission-propagation graph acyclicity, and multi-company
// check_company consistency — all document-level, running in
// ValidateDiagnostics after per-entity validation.

func crossEntityDoc(entities ...bir.Entity) *bir.Document {
	return &bir.Document{Version: "0.2", App: bir.App{Name: "app"}, Entities: entities}
}

func diagText(doc *bir.Document) string {
	var sb strings.Builder
	for _, d := range bir.ValidateDiagnostics(doc) {
		sb.WriteString(d.Code)
		sb.WriteString(": ")
		sb.WriteString(d.Message)
		sb.WriteString("\n")
	}
	return sb.String()
}

func TestDocumentFlowCrossEntity(t *testing.T) {
	doc := crossEntityDoc(
		bir.Entity{
			Name:  "Quote",
			Label: "报价",
			Fields: []bir.Field{
				{Name: "customer", Type: "reference", Target: "Customer"},
			},
			Patterns: []pattern.PatternRef{{Name: "crud"}},
		},
		bir.Entity{
			Name:  "SalesOrder",
			Label: "销售订单",
			Fields: []bir.Field{
				{Name: "customer", Type: "reference", Target: "Customer"},
				{Name: "source_quote", Type: "reference", Target: "Quote"},
			},
			Patterns: []pattern.PatternRef{
				{Name: "crud"},
				{Name: "document-flow", Params: map[string]any{
					"from": "Quote", "action": "convert", "preserve": []any{"customer"},
				}},
			},
		},
	)
	if got := diagText(doc); strings.Contains(got, "PAT-002") || strings.Contains(got, "PAT-003") {
		t.Fatalf("valid document-flow rejected:\n%s", got)
	}

	// preserve name does not resolve on the source.
	bad := crossEntityDoc(
		bir.Entity{
			Name: "Quote", Label: "报价",
			Fields:   []bir.Field{{Name: "customer", Type: "reference", Target: "Customer"}},
			Patterns: []pattern.PatternRef{{Name: "crud"}},
		},
		bir.Entity{
			Name: "SalesOrder", Label: "销售订单",
			Fields: []bir.Field{
				{Name: "warehouse", Type: "reference", Target: "Warehouse"},
				{Name: "source_quote", Type: "reference", Target: "Quote"},
			},
			Patterns: []pattern.PatternRef{
				{Name: "crud"},
				{Name: "document-flow", Params: map[string]any{
					"from": "Quote", "action": "convert", "preserve": []any{"customer"},
				}},
			},
		},
	)
	if got := diagText(bad); !strings.Contains(got, "same-name field") {
		t.Fatalf("missing same-name acceptance diagnostic:\n%s", got)
	}

	// source_gate resolves in the from entity's lifecycle.
	gated := crossEntityDoc(
		bir.Entity{
			Name: "Quote", Label: "报价",
			Fields: []bir.Field{{Name: "customer", Type: "reference", Target: "Customer"}},
			Patterns: []pattern.PatternRef{
				{Name: "crud"},
				{Name: "lifecycle", Params: map[string]any{
					"field":   "state",
					"states":  []any{"draft", "won"},
					"initial": "draft",
					"transitions": []any{
						map[string]any{"from": "draft", "to": "won", "action": "mark_won"},
					},
				}},
			},
		},
		bir.Entity{
			Name: "SalesOrder", Label: "销售订单",
			Fields: []bir.Field{
				{Name: "customer", Type: "reference", Target: "Customer"},
				{Name: "source_quote", Type: "reference", Target: "Quote"},
			},
			Patterns: []pattern.PatternRef{
				{Name: "crud"},
				{Name: "document-flow", Params: map[string]any{
					"from": "Quote", "action": "convert", "preserve": []any{"customer"},
					"source_gate": map[string]any{"kind": "state", "name": "lost"},
				}},
			},
		},
	)
	if got := diagText(gated); !strings.Contains(got, "source_gate state") {
		t.Fatalf("missing source_gate diagnostic:\n%s", got)
	}
}

func TestPropagationGraphAcyclicity(t *testing.T) {
	prop := func(from string) pattern.PatternRef {
		return pattern.PatternRef{Name: "permission-propagation", Params: map[string]any{
			"sources": []any{map[string]any{"from": from, "via": "parent"}},
		}}
	}
	entity := func(name, parentTarget string, refs ...pattern.PatternRef) bir.Entity {
		return bir.Entity{
			Name:  name,
			Label: name,
			Fields: []bir.Field{
				{Name: "parent", Type: "reference", Target: parentTarget},
			},
			Patterns: append([]pattern.PatternRef{{Name: "crud"}}, refs...),
		}
	}

	cyclic := crossEntityDoc(
		entity("Task", "Project", prop("Project")),
		entity("Project", "Task", prop("Task")),
	)
	if got := diagText(cyclic); !strings.Contains(got, "cycle") {
		t.Fatalf("missing cycle diagnostic:\n%s", got)
	}

	acyclic := crossEntityDoc(
		entity("Task", "Project", prop("Project")),
		entity("Project", "Customer", prop("Customer")),
	)
	if got := diagText(acyclic); strings.Contains(got, "cycle") {
		t.Fatalf("acyclic graph flagged:\n%s", got)
	}
}

func TestMultiCompanyCheckCompany(t *testing.T) {
	doc := crossEntityDoc(
		bir.Entity{
			Name: "Company", Label: "公司",
			Fields:   []bir.Field{{Name: "name", Type: "string", Required: true}},
			Patterns: []pattern.PatternRef{{Name: "crud"}},
		},
		bir.Entity{
			Name: "Site", Label: "站点",
			Fields: []bir.Field{
				{Name: "name", Type: "string", Required: true},
				{Name: "company", Type: "reference", Target: "Company", Required: true},
			},
			Patterns: []pattern.PatternRef{
				{Name: "crud"},
				{Name: "multi-company", Params: map[string]any{"dimensions": []any{"company"}}},
			},
		},
		// References the partitioned Site without carrying the company
		// partition dimension → check_company violation.
		bir.Entity{
			Name: "Warehouse", Label: "仓库",
			Fields: []bir.Field{
				{Name: "name", Type: "string", Required: true},
				{Name: "site", Type: "reference", Target: "Site"},
			},
			Patterns: []pattern.PatternRef{{Name: "crud"}},
		},
		// Carries the company dimension → consistent.
		bir.Entity{
			Name: "SalesOrder", Label: "销售订单",
			Fields: []bir.Field{
				{Name: "name", Type: "string", Required: true},
				{Name: "company", Type: "reference", Target: "Company", Required: true},
				{Name: "site", Type: "reference", Target: "Site"},
			},
			Patterns: []pattern.PatternRef{
				{Name: "crud"},
				{Name: "multi-company", Params: map[string]any{"dimensions": []any{"company"}}},
			},
		},
	)
	got := diagText(doc)
	if !strings.Contains(got, "check_company") {
		t.Fatalf("missing check_company diagnostic:\n%s", got)
	}
	if strings.Contains(got, "SalesOrder") {
		t.Fatalf("consistent entity flagged:\n%s", got)
	}
}
