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
			{
				Kind:   "form",
				Entity: "Customer",
				Label:  "客户",
				Fields: []tir.PageField{{Name: "name"}, {Name: "level"}, {Name: "phone"}},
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

func TestProjectUnknownFieldErrorDoesNotMutate(t *testing.T) {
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
	if len(frontend.Pages[0].Columns) != 3 {
		t.Fatalf("invalid compose column was projected")
	}
}

func TestProjectFormGroups(t *testing.T) {
	frontend := sampleFrontend()
	spec := &Spec{App: "crm", Views: []View{{
		ID: "customer.form.default", Entity: "Customer", Kind: "form",
		Groups: []FieldGroup{
			{ID: "basic", Title: "基本信息", Fields: []string{"name", "phone"}},
			{ID: "extra", Title: "其它", Fields: []string{"level"}},
		},
	}}}
	if diags := Project(frontend, spec); len(diags) != 0 {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	page := frontend.Pages[1]
	if len(page.Fields) != 3 || page.Fields[0].Name != "name" || page.Fields[2].Name != "level" {
		t.Fatalf("unexpected field order: %+v", page.Fields)
	}
	if len(page.Blocks) != 2 || page.Blocks[0].Type != "field-group" || page.Blocks[1].Title != "其它" {
		t.Fatalf("unexpected blocks: %+v", page.Blocks)
	}
}

func TestValidateStructureRejectsDuplicateGroupField(t *testing.T) {
	spec := &Spec{Version: "0.1", App: "crm", Views: []View{{
		ID: "customer.form", Entity: "Customer", Kind: "form",
		Groups: []FieldGroup{{ID: "a", Fields: []string{"name", "phone"}}, {ID: "b", Fields: []string{"phone"}}},
	}}}
	diags := validateStructure(spec, "presentation.yaml")
	if len(diags) == 0 {
		t.Fatal("expected duplicate group field diagnostic")
	}
}

func TestValidateStructureRejectsFieldsGroupsMismatch(t *testing.T) {
	spec := &Spec{Version: "0.1", App: "crm", Views: []View{{
		ID: "customer.form", Entity: "Customer", Kind: "form",
		Fields: []string{"name"},
		Groups: []FieldGroup{{ID: "a", Fields: []string{"name", "phone"}}},
	}}}
	diags := validateStructure(spec, "presentation.yaml")
	if len(diags) == 0 {
		t.Fatal("expected fields/groups mismatch diagnostic")
	}
}

func TestProjectFormFieldOrder(t *testing.T) {
	frontend := sampleFrontend()
	spec := &Spec{App: "crm", Views: []View{{ID: "customer.form.default", Entity: "Customer", Kind: "form", Fields: []string{"phone", "name"}}}}
	if diags := Project(frontend, spec); len(diags) != 0 {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	fields := frontend.Pages[1].Fields
	if len(fields) != 2 || fields[0].Name != "phone" || fields[1].Name != "name" {
		t.Fatalf("unexpected form field order: %+v", fields)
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

func TestLoadFromDirRejectsUnknownFieldAndInvalidShape(t *testing.T) {
	dir := t.TempDir()
	body := "version: \"0.1\"\napp: crm\nunknown: true\nviews: []\n"
	if err := os.WriteFile(filepath.Join(dir, "presentation.yaml"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	_, found, diags, err := LoadFromDir(dir)
	if err != nil || !found || len(diags) == 0 || diags[0].Severity != "error" {
		t.Fatalf("expected strict parse error, found=%v err=%v diags=%v", found, err, diags)
	}
}

func TestValidateStructureRejectsDuplicateViewAndFormatMismatch(t *testing.T) {
	spec := &Spec{Version: "0.1", App: "crm", Views: []View{
		{ID: "customer.list", Entity: "Customer", Kind: "list", Columns: []ColSpec{{Name: "identity", Kind: "compose", Parts: []string{"name"}, Format: "{phone}"}}},
		{ID: "customer.list", Entity: "Customer", Kind: "list"},
	}}
	if diags := validateStructure(spec, "presentation.yaml"); len(diags) < 2 {
		t.Fatalf("expected duplicate and format diagnostics, got %v", diags)
	}
}

func TestValidateStructureRejectsInvalidEmphasis(t *testing.T) {
	spec := &Spec{Version: "0.1", App: "crm", Views: []View{{
		ID: "customer.list", Entity: "Customer", Kind: "list",
		Columns: []ColSpec{{Name: "name", Emphasis: "loud"}},
	}}}
	if diags := validateStructure(spec, "presentation.yaml"); len(diags) != 1 || diags[0].Code != "PRES-001" {
		t.Fatalf("expected invalid emphasis diagnostic, got %v", diags)
	}
}

func TestProjectRejectsWrongAppEntityAndField(t *testing.T) {
	for _, tc := range []struct {
		name string
		spec *Spec
		code string
	}{
		{name: "app", spec: &Spec{App: "other"}, code: "PRES-003"},
		{
			name: "entity",
			spec: &Spec{App: "crm", Views: []View{
				{ID: "missing.list", Entity: "Missing", Kind: "list"},
			}},
			code: "PRES-002",
		},
		{
			name: "field",
			spec: &Spec{App: "crm", Views: []View{
				{ID: "customer.form", Entity: "Customer", Kind: "form", Fields: []string{"missing"}},
			}},
			code: "PRES-002",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			diags := Project(sampleFrontend(), tc.spec)
			if len(diags) == 0 || diags[0].Code != tc.code || diags[0].Severity != "error" {
				t.Fatalf("expected %s error, got %v", tc.code, diags)
			}
		})
	}
}
