package bir_test

import (
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/bir"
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
