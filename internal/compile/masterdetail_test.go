package compile_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/compile"
	"github.com/Alan/SoftwareCompiler/internal/pattern"
	"gopkg.in/yaml.v3"
)

const l2Input = "../../conformance/level-2/quote-to-cash/input"
const l2Expected = "../../conformance/level-2/quote-to-cash/expected"
const exampleInput = "../../examples/quote-to-cash"
const exampleExpected = "../../examples/quote-to-cash/ir"

func writeGolden(t *testing.T, path string, v any) {
	t.Helper()
	data, err := yaml.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestMasterDetailLevel2Golden(t *testing.T) {
	normalized, err := compile.Normalize(l2Input)
	if err != nil {
		t.Fatal(err)
	}
	capability, err := compile.ExpandOnly(l2Input)
	if err != nil {
		t.Fatal(err)
	}
	backend, frontend, err := compile.LowerOnly(l2Input)
	if err != nil {
		t.Fatal(err)
	}

	if os.Getenv("UPDATE_GOLDEN") == "1" {
		writeGolden(t, filepath.Join(l2Expected, "business.ir.normalized.yaml"), normalized.Business)
		writeGolden(t, filepath.Join(l2Expected, "capability.ir.yaml"), capability)
		writeGolden(t, filepath.Join(l2Expected, "backend.ir.yaml"), backend)
		writeGolden(t, filepath.Join(l2Expected, "frontend.ir.yaml"), frontend)
	}

	assertYAMLFile(t, filepath.Join(l2Expected, "business.ir.normalized.yaml"), normalized.Business)
	assertYAMLFile(t, filepath.Join(l2Expected, "capability.ir.yaml"), capability)
	assertYAMLFile(t, filepath.Join(l2Expected, "backend.ir.yaml"), backend)
	assertYAMLFile(t, filepath.Join(l2Expected, "frontend.ir.yaml"), frontend)
}

func TestMasterDetailExamplesGolden(t *testing.T) {
	normalized, err := compile.Normalize(exampleInput)
	if err != nil {
		t.Fatal(err)
	}
	capability, err := compile.ExpandOnly(exampleInput)
	if err != nil {
		t.Fatal(err)
	}
	backend, frontend, err := compile.LowerOnly(exampleInput)
	if err != nil {
		t.Fatal(err)
	}

	if os.Getenv("UPDATE_GOLDEN") == "1" {
		writeGolden(t, filepath.Join(exampleExpected, "business.ir.normalized.yaml"), normalized.Business)
		writeGolden(t, filepath.Join(exampleExpected, "capability.ir.yaml"), capability)
		writeGolden(t, filepath.Join(exampleExpected, "backend.ir.yaml"), backend)
		writeGolden(t, filepath.Join(exampleExpected, "frontend.ir.yaml"), frontend)
	}

	assertYAMLFile(t, filepath.Join(exampleExpected, "business.ir.normalized.yaml"), normalized.Business)
	assertYAMLFile(t, filepath.Join(exampleExpected, "capability.ir.yaml"), capability)
	assertYAMLFile(t, filepath.Join(exampleExpected, "backend.ir.yaml"), backend)
	assertYAMLFile(t, filepath.Join(exampleExpected, "frontend.ir.yaml"), frontend)
}

// TestMasterDetailCascade verifies RFC-0005 at the generated code level:
// master_detail FKs cascade; weak (lookup) references do not.
func TestMasterDetailCascade(t *testing.T) {
	out := t.TempDir()
	if _, err := compile.Run(compile.Options{
		InputDir:       l2Input,
		OutputDir:      out,
		TemplatesDir:   "../../templates",
		BackendTarget:  "laravel",
		FrontendTarget: "vue-tdesign",
	}); err != nil {
		t.Fatal(err)
	}

	migDir := filepath.Join(out, "backend/database/migrations")
	entries, err := os.ReadDir(migDir)
	if err != nil {
		t.Fatal(err)
	}
	var quoteLines, orderLines, contacts string
	for _, e := range entries {
		name := e.Name()
		body, err := os.ReadFile(filepath.Join(migDir, name))
		if err != nil {
			t.Fatal(err)
		}
		switch {
		case strings.Contains(name, "create_quote_lines_table"):
			quoteLines = string(body)
		case strings.Contains(name, "create_order_lines_table"):
			orderLines = string(body)
		case strings.Contains(name, "create_contacts_table"):
			contacts = string(body)
		}
	}

	if !strings.Contains(quoteLines, "->cascadeOnDelete()") {
		t.Fatal("quote_lines (master_detail) FK must cascade")
	}
	if !strings.Contains(orderLines, "->cascadeOnDelete()") {
		t.Fatal("order_lines (master_detail) FK must cascade")
	}
	if strings.Contains(contacts, "->cascadeOnDelete()") {
		t.Fatal("contacts (lookup) FK must NOT cascade")
	}
}

func TestMasterDetailNegativeDiagnostics(t *testing.T) {
	lookupCascade := &bir.Document{Entities: []bir.Entity{
		{Name: "Customer", Fields: []bir.Field{{Name: "name", Type: "string"}}},
		{Name: "Contact", Fields: []bir.Field{
			{Name: "customer", Type: "reference", Target: "Customer", OnDelete: "cascade"},
		}},
	}}
	bareMasterDetail := &bir.Document{Entities: []bir.Entity{
		{Name: "Quote", Relations: []bir.Relation{
			{Name: "lines", Type: "collection", Target: "QuoteLine", Strength: "master_detail"},
		}},
		{Name: "QuoteLine", Fields: []bir.Field{
			{Name: "quote", Type: "reference", Target: "Quote", Required: true, Strength: "master_detail"},
		}},
	}}
	pairingConflict := &bir.Document{Entities: []bir.Entity{
		{Name: "Quote", Patterns: []pattern.PatternRef{{Name: "master-detail"}}, Relations: []bir.Relation{
			{Name: "lines", Type: "collection", Target: "QuoteLine", Strength: "master_detail"},
		}},
		{Name: "QuoteLine", Patterns: []pattern.PatternRef{{Name: "master-detail"}}, Fields: []bir.Field{
			{Name: "quote", Type: "reference", Target: "Quote", Required: true, Strength: "lookup"},
		}},
	}}

	cases := []struct {
		name     string
		doc      *bir.Document
		wantCode string
	}{
		{"lookup-cascade-KERN-REL-001", lookupCascade, "KERN-REL-001"},
		{"bare-master-detail-PAT-003", bareMasterDetail, "PAT-003"},
		{"pairing-conflict-PAT-CONFLICT-001", pairingConflict, "PAT-CONFLICT-001"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			diags := bir.ValidateDiagnostics(tc.doc)
			for _, d := range diags {
				if d.Code == tc.wantCode {
					return
				}
			}
			t.Fatalf("expected diagnostic %s, got %v", tc.wantCode, diags)
		})
	}
}
