package pass_test

import (
	"reflect"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/pass"
)

func TestNormalizeDefaultsAndIdempotence(t *testing.T) {
	doc, err := bir.Parse([]byte(`
version: "0.1"
app: { name: normalize, title: Normalize }
entities:
  - name: Customer
    label: Customer
    patterns: [crud]
    fields:
      - { name: name, type: string }
      - { name: status, type: enum, values: [active, inactive] }
`))
	if err != nil {
		t.Fatal(err)
	}

	if err := pass.NormalizePass(doc); err != nil {
		t.Fatal(err)
	}
	want := []string{"name", "status"}
	if !reflect.DeepEqual(doc.Entities[0].ListCols, want) {
		t.Fatalf("list columns: want %#v, got %#v", want, doc.Entities[0].ListCols)
	}
	if !reflect.DeepEqual(doc.Entities[0].FormFields, want) {
		t.Fatalf("form fields: want %#v, got %#v", want, doc.Entities[0].FormFields)
	}

	afterFirst := *doc
	afterFirst.Entities = append([]bir.Entity(nil), doc.Entities...)
	afterFirst.Entities[0].ListCols = append([]string(nil), doc.Entities[0].ListCols...)
	afterFirst.Entities[0].FormFields = append([]string(nil), doc.Entities[0].FormFields...)
	if err := pass.NormalizePass(doc); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(&afterFirst, doc) {
		t.Fatal("NormalizePass is not idempotent")
	}
}
