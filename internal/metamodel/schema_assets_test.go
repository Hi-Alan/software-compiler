package metamodel

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/patternref"
	"github.com/Alan/SoftwareCompiler/internal/prespec"
	"gopkg.in/yaml.v3"
)

func TestDocumentSchemasCoverRuntimeShape(t *testing.T) {
	birSchema := BIRSchema()
	assertStructCovered(t, reflect.TypeOf(bir.Document{}), birSchema, "bir")
	entity := itemSchema(birSchema["properties"].(map[string]any)["entities"])
	patterns := entity["properties"].(map[string]any)["patterns"].(map[string]any)
	item, _ := patterns["items"].(map[string]any)
	if item["type"] != "pattern_ref" {
		t.Fatalf("patterns items type = %#v, want pattern_ref", item["type"])
	}
	psSchema := PSSchema()
	assertStructCovered(t, reflect.TypeOf(prespec.Spec{}), psSchema, "ps")
}

func assertStructCovered(t *testing.T, typ reflect.Type, schema map[string]any, path string) {
	t.Helper()
	for typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}
	if typ.Kind() != reflect.Struct || specialSchemaType(typ) {
		return
	}
	properties, _ := schema["properties"].(map[string]any)
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		if field.PkgPath != "" {
			continue
		}
		name, _, skip := yamlFieldName(field)
		if skip || name == "" {
			continue
		}
		child, ok := properties[name]
		if !ok {
			t.Fatalf("%s.%s missing from schema properties", path, name)
		}
		childSchema, _ := child.(map[string]any)
		assertValueCovered(t, field.Type, childSchema, path+"."+name)
	}
}

func assertValueCovered(t *testing.T, typ reflect.Type, schema map[string]any, path string) {
	t.Helper()
	for typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}
	if specialSchemaType(typ) {
		return
	}
	switch typ.Kind() {
	case reflect.Slice, reflect.Array:
		items, _ := schema["items"].(map[string]any)
		assertValueCovered(t, typ.Elem(), items, path+"[]")
	case reflect.Map:
		value, _ := schema["additionalProperties"].(map[string]any)
		assertValueCovered(t, typ.Elem(), value, path+"{}")
	case reflect.Struct:
		assertStructCovered(t, typ, schema, path)
	}
}

func specialSchemaType(typ reflect.Type) bool {
	return typ == reflect.TypeOf(patternref.PatternRef{}) ||
		typ == reflect.TypeOf(prespec.LayoutSlot{}) ||
		typ == reflect.TypeOf(prespec.LayoutArrangeItem{}) ||
		typ == reflect.TypeOf(yaml.Node{})
}

func TestBuildFromDiscoversAssetsAndMergesDeclarations(t *testing.T) {
	root := t.TempDir()
	registry := filepath.Join(root, "registry")
	presentation := filepath.Join(root, "presentation")
	interaction := filepath.Join(root, "interaction")
	for _, dir := range []string{registry, presentation, interaction} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	crud, err := os.ReadFile(filepath.Join("..", "..", "patterns", "registry", "crud.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(registry, "crud.yaml"), crud, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(presentation, "layout.yaml"), []byte(`
layout_modes: [single-column, two-column]
arranges: [stack, row]
max_depth: 3
block_kinds: [stat-bar]
legacy_positions: [top, bottom]
`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(interaction, "interact.yaml"), []byte(`
rule_bound_kinds: [conditional-reveal]
rule_bound_effects: [disable]
pure_presentation_kinds: [filter-linkage]
business_layer_kinds: [derived]
`), 0o644); err != nil {
		t.Fatal(err)
	}
	sources := Sources{RegistryDir: registry, PresentationDir: presentation, InteractionDir: interaction}
	doc, err := BuildFrom(sources)
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Patterns) == 0 || len(doc.LayoutAssets) != 1 || len(doc.InteractAssets) != 1 {
		t.Fatalf("assets not discovered: patterns=%d layout=%d interact=%d", len(doc.Patterns), len(doc.LayoutAssets), len(doc.InteractAssets))
	}
	if doc.Layout["max_depth"] != 3 {
		t.Fatalf("layout merge: %#v", doc.Layout)
	}
	if doc.InteractionRelations == nil || len(doc.InteractionRelations.RuleBoundKinds) != 1 {
		t.Fatalf("interaction merge: %#v", doc.InteractionRelations)
	}
	// A new declarative asset must appear without a Go edit.
	if err := os.WriteFile(filepath.Join(presentation, "dashboard.yaml"), []byte(`
layout_modes: [dashboard]
block_kinds: [breakdown-table]
`), 0o644); err != nil {
		t.Fatal(err)
	}
	next, err := BuildFrom(sources)
	if err != nil {
		t.Fatal(err)
	}
	if len(next.LayoutAssets) != 2 {
		t.Fatalf("new layout asset missing: %d", len(next.LayoutAssets))
	}
	found := false
	for _, asset := range next.LayoutAssets {
		if asset.Name == "dashboard" {
			found = true
		}
	}
	if !found {
		t.Fatalf("dashboard asset not named: %#v", next.LayoutAssets)
	}
	if next.SchemaVersion != "2.1.0" || len(next.Documents) != 2 {
		t.Fatalf("schema version/documents: %s %d", next.SchemaVersion, len(next.Documents))
	}
	psRoot := next.Documents[1].Schema
	view := itemSchema(psRoot["properties"].(map[string]any)["views"])
	layout := view["properties"].(map[string]any)["layout"].(map[string]any)
	mode := layout["properties"].(map[string]any)["mode"].(map[string]any)
	values := fmt.Sprint(mode["enum"])
	if !strings.Contains(values, "dashboard") {
		t.Fatalf("dynamic layout mode missing from PS schema: %s", values)
	}
}
