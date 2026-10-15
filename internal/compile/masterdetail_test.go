package compile_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/compile"
	"github.com/Alan/SoftwareCompiler/internal/pattern"
)

const l2Input = "../../conformance/level-2/quote-to-cash/input"
const l2Expected = "../../conformance/level-2/quote-to-cash/expected"
const exampleInput = "../../examples/quote-to-cash"
const exampleExpected = "../../examples/quote-to-cash/ir"

// TestMasterDetailLevel2Golden and TestMasterDetailExamplesGolden were removed
// in the S3d batch B (v1 pipeline deletion): they pinned the v1 LowerOnly
// output and the v1 backend.ir.yaml / frontend.ir.yaml golden files, which no
// longer exist. The v2 master-detail behaviour is exercised by the v2
// conformance golden suite and TestMasterDetailCascade below.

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
