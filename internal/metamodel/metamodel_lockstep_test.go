package metamodel

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/bir"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller")
	}
	return filepath.Join(filepath.Dir(file), "..", "..")
}

func TestFieldTypesLockstepWithBIR(t *testing.T) {
	root := repoRoot(t)
	doc, err := Build(filepath.Join(root, "patterns", "registry"))
	if err != nil {
		t.Fatal(err)
	}
	specs := bir.FieldTypeSpecs()
	if len(doc.FieldTypes) != len(specs) {
		t.Fatalf("count %d vs %d", len(doc.FieldTypes), len(specs))
	}
	byName := map[string]bool{}
	for _, ft := range doc.FieldTypes {
		byName[ft.Name] = true
	}
	for _, ft := range specs {
		if !byName[ft.Name] {
			t.Fatalf("missing field type %q in metamodel", ft.Name)
		}
	}
}

func TestKernelSchemaCoversEditableAttrs(t *testing.T) {
	k := KernelSchemaBIR()
	keys := func(specs []AttrSpec) map[string]bool {
		m := map[string]bool{}
		for _, s := range specs {
			m[s.Key] = true
		}
		return m
	}
	ent := keys(k.EntityAttrs)
	for _, k := range []string{"name", "label", "list_columns", "form_fields"} {
		if !ent[k] {
			t.Fatalf("entity attr %q", k)
		}
	}
	field := keys(k.FieldAttrs)
	for _, k := range []string{"name", "type", "label", "required", "unique", "target"} {
		if !field[k] {
			t.Fatalf("field attr %q", k)
		}
	}
	rel := keys(k.RelationAttrs)
	for _, k := range []string{"name", "type", "target"} {
		if !rel[k] {
			t.Fatalf("relation attr %q", k)
		}
	}
}

func TestRelationVocabulariesExported(t *testing.T) {
	root := repoRoot(t)
	doc, err := Build(filepath.Join(root, "patterns", "registry"))
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.RelationTypes) == 0 || len(doc.Strengths) == 0 || len(doc.OnDelete) == 0 {
		t.Fatal("relation vocabularies empty")
	}
}
