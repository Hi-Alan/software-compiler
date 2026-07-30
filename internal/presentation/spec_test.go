package presentation

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/tir"
)

func sampleFrontend() *tir.FrontendIR {
	return &tir.FrontendIR{
		App: tir.AppMeta{Name: "crm"},
		Pages: []tir.Page{
			{
				Kind:   "list",
				Entity: "Customer",
				Label:  "客户",
				Columns: []tir.PageCol{
					{Name: "name", Label: "名称", Type: "string"},
					{Name: "level", Label: "等级", Type: "enum"},
					{Name: "phone", Label: "电话", Type: "string"},
				},
			},
		},
	}
}

func TestLoadFromDirAbsent(t *testing.T) {
	dir := t.TempDir()
	spec, found, diags, err := LoadFromDir(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if found {
		t.Fatalf("expected found=false for absent presentation.yaml")
	}
	if spec != nil || diags != nil {
		t.Fatalf("expected nil spec/diags when absent")
	}
}

func TestProjectComposeColumn(t *testing.T) {
	frontend := sampleFrontend()
	spec := &Spec{
		App: "crm",
		Views: []View{
			{
				ID:     "customer.list.default",
				Entity: "Customer",
				Kind:   "list",
				Columns: []ColSpec{
					{
						Name:     "identity",
						Label:    "客户",
						Kind:     "compose",
						Parts:    []string{"name", "level"},
						Format:   "{name} · {level}",
						Emphasis: "primary",
					},
					{Name: "phone", Label: "联系电话", Emphasis: "muted"},
				},
			},
		},
	}

	diags := Project(frontend, spec)
	if len(diags) != 0 {
		t.Fatalf("expected no diagnostics, got %v", diags)
	}

	cols := frontend.Pages[0].Columns
	if len(cols) != 4 {
		t.Fatalf("expected 4 columns (3 original + 1 composed), got %d", len(cols))
	}
	compose := cols[3]
	if compose.Name != "identity" || compose.Type != "compose" {
		t.Fatalf("unexpected composed column: %+v", compose)
	}
	if compose.CellExpr != "row.name + ' · ' + row.level" {
		t.Fatalf("unexpected CellExpr: %q", compose.CellExpr)
	}
	if compose.Emphasis != "primary" {
		t.Fatalf("expected composed column emphasis primary, got %q", compose.Emphasis)
	}
	// plain column override
	if cols[2].Label != "联系电话" || cols[2].Emphasis != "muted" {
		t.Fatalf("expected phone column override, got %+v", cols[2])
	}
}

func TestProjectUnknownFieldWarning(t *testing.T) {
	frontend := sampleFrontend()
	spec := &Spec{
		App: "crm",
		Views: []View{{
			ID:     "customer.list.default",
			Entity: "Customer",
			Kind:   "list",
			Columns: []ColSpec{
				{Name: "identity", Kind: "compose", Parts: []string{"name", "missing"}, Format: "{name} {missing}"},
			},
		}},
	}
	diags := Project(frontend, spec)
	if len(diags) == 0 {
		t.Fatalf("expected a warning for unknown compose part")
	}
	if diags[0].Code != "PRES-002" {
		t.Fatalf("expected PRES-002, got %s", diags[0].Code)
	}
}

func TestLoadFromDirFound(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "presentation.yaml")
	if err := os.WriteFile(path, []byte("version: \"0.1\"\napp: crm\nviews:\n  - id: customer.list.default\n    entity: Customer\n    kind: list\n    columns:\n      - { name: identity, kind: compose, parts: [name], format: \"{name}\" }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	spec, found, diags, err := LoadFromDir(dir)
	if err != nil || !found {
		t.Fatalf("expected found spec, err=%v found=%v diags=%v", err, found, diags)
	}
	if len(spec.Views) != 1 || spec.Views[0].Columns[0].Kind != "compose" {
		t.Fatalf("unexpected parsed spec: %+v", spec)
	}
}
