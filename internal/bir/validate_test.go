package bir_test

import (
	"errors"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

func TestValidateRejectsEmptyEntities(t *testing.T) {
	_, err := bir.Parse([]byte(`
version: "0.1"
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
version: "0.1"
app: { name: x, title: X }
entities:
  - name: Foo
    label: Foo
    patterns: [crud]
    fields:
      - { name: a, type: integer }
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
	if len(doc.Entities) != 2 {
		t.Fatalf("want 2 entities, got %d", len(doc.Entities))
	}
}

func TestParseRejectsUnknownYAMLField(t *testing.T) {
	_, err := bir.Parse([]byte(`
version: "0.1"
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
