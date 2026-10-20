package v2

import (
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// The target manifest schema is informative, but "informative" means it must
// not drift from the loader or from the official templates: a schema that
// legislates a shape `LoadTarget` rejects (the v1 `globals`/`steps` episode,
// STALE-CAP-TARGET-VOCAB-1) is worse than no schema at all, because it is read
// as the authoring contract. These tests make the drift red.

// repoSchemaPath locates the schema from the templates root, which is itself
// located from this package's source file (see repoTemplatesRoot).
func repoSchemaPath(t *testing.T) string {
	t.Helper()
	return filepath.Join(filepath.Dir(repoTemplatesRoot(t)), "schemas", "target.manifest.schema.yaml")
}

func loadTargetSchema(t *testing.T) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(repoSchemaPath(t))
	if err != nil {
		t.Fatalf("read schema: %v", err)
	}
	var doc map[string]any
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("parse schema: %v", err)
	}
	return doc
}

// schemaProps returns a node's declared properties, or nil when the node is
// open (declares no `properties`).
func schemaProps(node map[string]any) map[string]any {
	props, _ := node["properties"].(map[string]any)
	return props
}

func resolveSchemaRef(root, node map[string]any) map[string]any {
	ref, _ := node["$ref"].(string)
	const prefix = "#/$defs/"
	if !strings.HasPrefix(ref, prefix) {
		return node
	}
	defs, _ := root["$defs"].(map[string]any)
	target, _ := defs[strings.TrimPrefix(ref, prefix)].(map[string]any)
	if target == nil {
		return node
	}
	return target
}

func yamlKeys(v any) []string {
	m, ok := v.(map[string]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// TestTargetSchemaTopLevelMatchesLoader pins the closed top-level key set to
// the `Target` struct's yaml tags. Adding a key to one without the other is
// the exact drift this file exists to catch.
func TestTargetSchemaTopLevelMatchesLoader(t *testing.T) {
	doc := loadTargetSchema(t)
	if ap, ok := doc["additionalProperties"]; !ok || ap != false {
		t.Fatalf("schema must declare additionalProperties: false at top level (mirrors KnownFields(true)), got %v", ap)
	}
	want := structYAMLKeys(reflect.TypeOf(Target{}))
	var got []string
	for k := range schemaProps(doc) {
		got = append(got, k)
	}
	sort.Strings(got)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("schema top-level keys drift from Target struct\n schema: %v\n struct: %v", got, want)
	}
	for _, gone := range []string{"globals", "steps"} {
		if _, declared := schemaProps(doc)[gone]; declared {
			t.Fatalf("schema declares the removed v1 key %q; LoadTarget rejects it", gone)
		}
	}
}

func structYAMLKeys(t reflect.Type) []string {
	var out []string
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if f.PkgPath != "" { // unexported
			continue
		}
		tag := f.Tag.Get("yaml")
		name := strings.Split(tag, ",")[0]
		if name == "" || name == "-" {
			continue
		}
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// TestTargetManifestsConformToSchema checks every official template against
// the schema, including the closed nested objects. A template key the schema
// does not declare is a manifest an author would copy while the schema tells
// them it is invalid.
func TestTargetManifestsConformToSchema(t *testing.T) {
	doc := loadTargetSchema(t)
	files, err := filepath.Glob(filepath.Join(repoTemplatesRoot(t), "*", manifestName))
	if err != nil {
		t.Fatalf("glob templates: %v", err)
	}
	if len(files) == 0 {
		t.Fatalf("no %s found; the assertion would pass vacuously", manifestName)
	}
	for _, file := range files {
		t.Run(filepath.Base(filepath.Dir(file)), func(t *testing.T) {
			raw, err := os.ReadFile(file)
			if err != nil {
				t.Fatalf("read: %v", err)
			}
			var manifest map[string]any
			if err := yaml.Unmarshal(raw, &manifest); err != nil {
				t.Fatalf("parse: %v", err)
			}
			if required, _ := doc["required"].([]any); len(required) > 0 {
				for _, r := range required {
					name, _ := r.(string)
					if _, ok := manifest[name]; !ok {
						t.Errorf("missing required key %q (schema required set)", name)
					}
				}
			}
			conformToSchema(t, doc, doc, manifest, "")
		})
	}
}

// conformToSchema walks a parsed manifest against a schema node, reporting
// undeclared keys inside closed objects and recursing into declared ones.
func conformToSchema(t *testing.T, root, node map[string]any, value any, path string) {
	t.Helper()
	node = resolveSchemaRef(root, node)
	switch v := value.(type) {
	case map[string]any:
		props := schemaProps(node)
		if props == nil {
			// A dictionary table: every value shares the schema under
			// `additionalProperties` (storage.aggregates / buckets / link).
			if ap, ok := node["additionalProperties"].(map[string]any); ok {
				for key, child := range v {
					conformToSchema(t, root, ap, child, path+key+".")
				}
			}
			return
		}
		if ap, closed := node["additionalProperties"]; closed && ap == false {
			for _, key := range yamlKeys(v) {
				if _, ok := props[key]; !ok {
					t.Errorf("%s%s is not declared in the schema (closed object)", path, key)
				}
			}
		}
		for key, child := range v {
			sub, ok := props[key].(map[string]any)
			if !ok {
				continue
			}
			conformToSchema(t, root, sub, child, path+key+".")
		}
	case []any:
		items, ok := node["items"].(map[string]any)
		if !ok {
			return
		}
		for _, child := range v {
			conformToSchema(t, root, items, child, path+"[].")
		}
	}
}

// TestTargetSchemaPaginationMatchesLoader pins the nested pagination key set
// to PaginationDesc. The target vocabulary no longer carries list caps: those
// are DP L3 facts. Re-adding default_size/max_size to either side turns this
// red before a manifest can be authored against a stale shape.
func TestTargetSchemaPaginationMatchesLoader(t *testing.T) {
	doc := loadTargetSchema(t)
	node, ok := schemaProps(doc)["pagination"].(map[string]any)
	if !ok {
		t.Fatal("schema declares no pagination object")
	}
	if ap, closed := node["additionalProperties"]; !closed || ap != false {
		t.Fatalf("schema pagination must be closed (mirrors KnownFields(true)), got %v", ap)
	}
	want := structYAMLKeys(reflect.TypeOf(PaginationDesc{}))
	got := yamlKeys(schemaProps(node))
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("schema pagination keys drift from PaginationDesc\n schema: %v\n struct: %v", got, want)
	}
	for _, gone := range []string{"default_size", "max_size"} {
		if _, declared := schemaProps(node)[gone]; declared {
			t.Fatalf("schema pagination declares the removed target cap %q; list caps are DP L3 facts", gone)
		}
	}
	if _, declared := schemaProps(node)["options_size"]; !declared {
		t.Fatal("schema pagination does not declare options_size")
	}
}

// TestLoadTargetRejectsTargetPageSizeKeys is the behavioural half: a target
// manifest carrying default_size/max_size is a second truth for list caps and
// must fail to load rather than be silently ignored.
func TestLoadTargetRejectsTargetPageSizeKeys(t *testing.T) {
	const base = `name: probe
kind: backend
driver: generic
root: backend
skeleton: skeleton
overlays: overlays
language: {types: {string: string}}
transport: {api_prefix: /api}
paths: {model: "model"}
`
	for _, tc := range []struct {
		name       string
		key        string
		pagination string
	}{
		{"default_size", "default_size", "pagination: {size_key: page_size, default_size: 20}\n"},
		{"max_size", "max_size", "pagination: {size_key: page_size, max_size: 100}\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, manifestName), []byte(base+tc.pagination), 0o644); err != nil {
				t.Fatalf("write manifest: %v", err)
			}
			if _, err := LoadTarget(dir); err == nil {
				t.Fatalf("LoadTarget accepted the removed target page-size key %q", tc.key)
			} else if !strings.Contains(err.Error(), tc.key) {
				t.Fatalf("LoadTarget rejected the manifest but did not name %q: %v", tc.key, err)
			}
		})
	}
	// The baseline without a page size must load: the failures above are
	// attributable to the added key, not to the fixture.
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, manifestName), []byte(base+"pagination: {size_key: page_size}\n"), 0o644); err != nil {
		t.Fatalf("write manifest: %v", err)
	}
	if _, err := LoadTarget(dir); err != nil {
		t.Fatalf("baseline manifest does not load: %v", err)
	}
}

// TestLoadTargetRejectsV1Shape is the behavioural half: the schema says the
// v1 keys are gone, and the loader proves it. A manifest carrying either key
// must fail to load rather than half-parse.
func TestLoadTargetRejectsV1Shape(t *testing.T) {
	const base = `name: probe
kind: backend
driver: generic
root: backend
skeleton: skeleton
overlays: overlays
language: {types: {string: string}}
pagination: {size_key: page_size}
transport: {api_prefix: /api}
paths: {model: "model"}
`
	for _, tc := range []struct {
		name string
		key  string
		body string
	}{
		{"globals", "globals", "globals: [php]\n"},
		{"steps", "steps", "steps: [{op: copy_skeleton}]\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, manifestName), []byte(base+tc.body), 0o644); err != nil {
				t.Fatalf("write manifest: %v", err)
			}
			if _, err := LoadTarget(dir); err == nil {
				t.Fatalf("LoadTarget accepted the removed v1 key %q", tc.key)
			} else if !strings.Contains(err.Error(), tc.key) {
				t.Fatalf("LoadTarget rejected the manifest but did not name %q: %v", tc.key, err)
			}
		})
	}
	// The baseline must load, so the two failures above are attributable to
	// the added key rather than to the fixture.
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, manifestName), []byte(base), 0o644); err != nil {
		t.Fatalf("write manifest: %v", err)
	}
	if _, err := LoadTarget(dir); err != nil {
		t.Fatalf("baseline manifest does not load: %v", err)
	}
}
