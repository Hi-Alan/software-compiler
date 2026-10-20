package bir_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

func TestValidateRejectsEmptyEntities(t *testing.T) {
	_, err := bir.Parse([]byte(`
version: "0.2"
app:
  name: x
  title: X
entities: []
`))
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestValidateRejectsUnknownFieldType(t *testing.T) {
	_, err := bir.Parse([]byte(`
version: "0.2"
app: { name: x, title: X }
entities:
  - name: Foo
    label: Foo
    patterns: [crud]
    fields:
      - { name: a, type: float }
`))
	if err == nil {
		t.Fatal("expected error for unsupported type")
	}
}

func TestLoadCRMExample(t *testing.T) {
	doc, err := bir.LoadFromDir("../../examples/crm")
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Entities) != 3 {
		t.Fatalf("want 3 entities, got %d", len(doc.Entities))
	}
}

func TestParseRejectsUnknownYAMLField(t *testing.T) {
	_, err := bir.Parse([]byte(`
version: "0.2"
app: { name: x, title: X }
unexpected: true
entities:
  - name: Foo
    label: Foo
    patterns: [crud]
    fields:
      - { name: name, type: string }
`))
	if err == nil {
		t.Fatal("expected strict parsing error")
	}
	var diagnosticsError *diagnostic.Error
	if !errors.As(err, &diagnosticsError) {
		t.Fatalf("expected diagnostic.Error, got %T", err)
	}
	if len(diagnosticsError.Diagnostics) != 1 || diagnosticsError.Diagnostics[0].Code != "PROC-004" {
		t.Fatalf("unexpected diagnostics: %#v", diagnosticsError.Diagnostics)
	}
}

func TestValidateAggregatesErrorsAndWarnings(t *testing.T) {
	_, diagnostics, err := bir.ParseWithDiagnostics([]byte(`
version: "9.9"
app: { name: Invalid-App, title: "" }
entities:
  - name: not_pascal
    label: Foo
    patterns: [missing]
    fields:
      - { name: BadField, type: enum, values: [x, x] }
    list_columns: [missing]
`))
	if err == nil {
		t.Fatal("expected validation error")
	}

	codes := map[string]int{}
	for _, item := range diagnostics {
		codes[item.Code]++
	}
	for _, code := range []string{"PROC-001", "KERN-006", "KERN-007", "PAT-001", "KERN-004", "KERN-005"} {
		if codes[code] == 0 {
			t.Errorf("missing diagnostic %s in %#v", code, diagnostics)
		}
	}
}

func TestValidateLookup(t *testing.T) {
	cases := []struct {
		name string
		yaml string
		want string // expected diagnostic code, "" means valid
	}{
		{
			name: "valid lookup with reveal_field",
			yaml: `
version: "0.2"
app: { name: x, title: X }
entities:
  - name: Category
    label: 类别
    patterns: [crud, lookup]
    fields:
      - { name: name, type: string, required: true }
      - { name: sort_order, type: integer, required: true }
      - { name: is_sentinel, type: boolean }
    relations:
      - { name: tickets, type: collection, target: Ticket }
  - name: Ticket
    label: 工单
    patterns: [crud]
    fields:
      - { name: title, type: string, required: true }
      - { name: category, type: reference, target: Category, required: true, reveal_field: category_other }
      - { name: category_other, type: string }
`,
			want: "",
		},
		{
			name: "sentinel_field does not exist",
			yaml: `
version: "0.2"
app: { name: x, title: X }
entities:
  - name: Category
    label: 类别
    patterns: [crud, { name: lookup, params: { sentinel_field: nope } }]
    fields:
      - { name: name, type: string, required: true }
`,
			want: "KERN-009",
		},
		{
			name: "reveal_field names missing sibling",
			yaml: `
version: "0.1"
app: { name: x, title: X }
entities:
  - name: Category
    label: 类别
    patterns: [crud, lookup]
    fields:
      - { name: name, type: string, required: true }
    relations:
      - { name: tickets, type: collection, target: Ticket }
  - name: Ticket
    label: 工单
    patterns: [crud]
    fields:
      - { name: title, type: string, required: true }
      - { name: category, type: reference, target: Category, required: true, reveal_field: missing }
`,
			want: "KERN-009",
		},
		{
			name: "reveal_field sibling is not string",
			yaml: `
version: "0.1"
app: { name: x, title: X }
entities:
  - name: Category
    label: 类别
    patterns: [crud, lookup]
    fields:
      - { name: name, type: string, required: true }
    relations:
      - { name: tickets, type: collection, target: Ticket }
  - name: Ticket
    label: 工单
    patterns: [crud]
    fields:
      - { name: title, type: string, required: true }
      - { name: category, type: reference, target: Category, required: true, reveal_field: amount }
      - { name: amount, type: integer }
`,
			want: "KERN-009",
		},
		{
			name: "reveal_field target lacks lookup pattern",
			yaml: `
version: "0.1"
app: { name: x, title: X }
entities:
  - name: Category
    label: 类别
    patterns: [crud]
    fields:
      - { name: name, type: string, required: true }
    relations:
      - { name: tickets, type: collection, target: Ticket }
  - name: Ticket
    label: 工单
    patterns: [crud]
    fields:
      - { name: title, type: string, required: true }
      - { name: category, type: reference, target: Category, required: true, reveal_field: category_other }
      - { name: category_other, type: string }
`,
			want: "KERN-009",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, diagnostics, err := bir.ParseWithDiagnostics([]byte(tc.yaml))
			if tc.want == "" {
				if err != nil {
					t.Fatalf("expected valid, got %v (diagnostics %#v)", err, diagnostics)
				}
				return
			}
			if err == nil {
				t.Fatalf("expected diagnostic %s, got none", tc.want)
			}
			found := false
			for _, d := range diagnostics {
				if d.Code == tc.want {
					found = true
				}
			}
			if !found {
				t.Fatalf("missing diagnostic %s in %#v", tc.want, diagnostics)
			}
		})
	}
}

func TestParseReturnsNonFatalPresentationWarnings(t *testing.T) {
	doc, diagnostics, err := bir.ParseWithDiagnostics([]byte(`
version: "0.1"
app: { name: x, title: X }
entities:
  - name: Foo
    label: Foo
    patterns: [crud]
    fields:
      - { name: name, type: string }
    form_fields: [missing]
`))
	if err != nil {
		t.Fatal(err)
	}
	if doc == nil {
		t.Fatal("expected parsed document")
	}
	if len(diagnostics) != 1 || diagnostics[0].Code != "KERN-005" ||
		diagnostics[0].Severity != diagnostic.SeverityWarning {
		t.Fatalf("unexpected diagnostics: %#v", diagnostics)
	}
}

// TestValidateRejectsSystemColumnFieldNames covers spec/02-kernel.md §3.1:
// an author field whose name collides with a column the lowering injects
// unconditionally (id/created_at/updated_at) is KERN-002.
func TestValidateRejectsSystemColumnFieldNames(t *testing.T) {
	for _, name := range []string{"id", "created_at", "updated_at"} {
		t.Run(name, func(t *testing.T) {
			src := fmt.Sprintf(`
version: "0.2"
app: { name: x, title: X }
entities:
  - name: Foo
    label: Foo
    patterns: [crud]
    fields:
      - { name: %s, type: string }
      - { name: title, type: string }
`, name)
			_, diagnostics, err := bir.ParseWithDiagnostics([]byte(src))
			if err == nil {
				t.Fatalf("expected KERN-002 for reserved field name %q", name)
			}
			for _, d := range diagnostics {
				if d.Code == "KERN-002" && d.Location == "entities[0].fields[0].name" {
					return
				}
			}
			t.Fatalf("missing KERN-002 at entities[0].fields[0].name in %#v", diagnostics)
		})
	}
}

func TestLevel2ExpressionsAndVersionBoundary(t *testing.T) {
	valid := `
version: "0.2"
app: { name: line_app, title: Lines }
entities:
  - name: Line
    label: Line
    fields:
      - { name: qty, type: integer }
      - { name: price, type: integer }
      - { name: total, type: integer, computed: "qty * price", editable: false }
    patterns: [crud]
    constraints:
      - { kind: validation, target: qty, expression: "qty > 0", message: positive }
`
	if _, _, err := bir.ParseWithDiagnostics([]byte(valid)); err != nil {
		t.Fatal(err)
	}
	invalidV1 := strings.Replace(valid, `version: "0.2"`, `version: "0.1"`, 1)
	_, diagnostics, err := bir.ParseWithDiagnostics([]byte(invalidV1))
	if err == nil {
		t.Fatal("Level 2 fields passed with BIR 0.1")
	}
	found := false
	for _, item := range diagnostics {
		if item.Code == "PROC-001" {
			found = true
		}
	}
	if !found {
		t.Fatalf("missing PROC-001: %#v", diagnostics)
	}
}
