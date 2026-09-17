package compile

import (
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// TestX6PresentationProjection verifies that the Presentation Spec in
// examples/crm is projected onto the generated frontend list columns (X6).
// It guards against regressions that would silently drop presentation wiring.
func TestX6PresentationProjection(t *testing.T) {
	const inputDir = "../../examples/crm"
	_, frontend, err := LowerOnlyWithTargets(inputDir, "laravel", "vue-tdesign")
	if err != nil {
		t.Fatalf("compile examples/crm: %v", err)
	}

	var customer *tir.Page
	for i := range frontend.Pages {
		if frontend.Pages[i].Entity == "Customer" && frontend.Pages[i].Kind == "list" {
			customer = &frontend.Pages[i]
			break
		}
	}
	if customer == nil {
		t.Fatalf("Customer list page not found")
	}

	var identity *tir.PageCol
	for i := range customer.Columns {
		if customer.Columns[i].Name == "identity" {
			identity = &customer.Columns[i]
			break
		}
	}
	if identity == nil {
		t.Fatalf("expected composed column 'identity' from presentation.yaml")
	}
	if identity.Type != "compose" || identity.Emphasis != "primary" {
		t.Fatalf("unexpected composed column: %+v", identity)
	}
	if identity.CellExpr != "row.name + ' · ' + row.level" {
		t.Fatalf("unexpected CellExpr: %q", identity.CellExpr)
	}

	var customerForm *tir.Page
	for i := range frontend.Pages {
		if frontend.Pages[i].Entity == "Customer" && frontend.Pages[i].Kind == "form" {
			customerForm = &frontend.Pages[i]
			break
		}
	}
	if customerForm == nil {
		t.Fatalf("Customer form page not found")
	}
	if len(customerForm.Blocks) != 2 {
		t.Fatalf("expected 2 form blocks from groups, got %d: %+v", len(customerForm.Blocks), customerForm.Blocks)
	}
	if customerForm.Blocks[0].ID != "basic" || customerForm.Blocks[0].Type != "field-group" {
		t.Fatalf("unexpected first block: %+v", customerForm.Blocks[0])
	}
}
