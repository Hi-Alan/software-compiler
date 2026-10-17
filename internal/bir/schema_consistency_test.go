package bir

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/pattern"
	"gopkg.in/yaml.v3"
)

// TestSchemaContractMatchesRuntimeEnforcer asserts the YAML schema never
// permits a version / pattern / field type that the runtime validator
// (validate.go) rejects. The schema is a human-readable DESIGN CONTRACT;
// validate.go is authoritative at compile time. This one-directional check
// (schema ⊆ runtime) prevents the schema from making false promises about
// what actually compiles.
func TestSchemaContractMatchesRuntimeEnforcer(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "schemas", "business.ir.schema.yaml"))
	if err != nil {
		t.Fatalf("read schema: %v", err)
	}
	var schema map[string]any
	if err := yaml.Unmarshal(data, &schema); err != nil {
		t.Fatalf("parse schema: %v", err)
	}

	runtimeVersions := supportedVersions
	supportedList := keys(runtimeVersions)
	sort.Strings(supportedList)
	for _, v := range enumStrings(t, nav(t, schema, "properties", "version"), "version") {
		if !runtimeVersions[v] {
			t.Errorf("schema version enum contains %q unsupported by validate.go (%s)", v, strings.Join(supportedList, ", "))
		}
	}

	runtimePatterns := toSet(pattern.DefaultRegistry().KnownNames())
	for _, v := range collectOneOfEnums(nav(t, schema, "properties", "entities", "items", "properties", "patterns", "items")) {
		if !runtimePatterns[v] {
			t.Errorf("schema pattern enum contains %q not registered in pattern.DefaultRegistry", v)
		}
	}

	runtimeFieldTypes := toSet(keys(allowedFieldTypes))
	for _, v := range enumStrings(t, nav(t, schema, "properties", "entities", "items", "properties", "fields", "items", "properties", "type"), "type") {
		if !runtimeFieldTypes[v] {
			t.Errorf("schema field type enum contains %q unsupported by validate.go", v)
		}
	}

	// The version / pattern / field-type checks above only cover enums, so a
	// new top-level schema section with no Go counterpart would pass unnoticed
	// (the GAP-006 shape: declared in the contract, absent from the runtime).
	// load.go decodes with KnownFields(true), so such a section is not merely
	// unimplemented — every document using it is rejected with PROC-004.
	// Assert the two directions for RFC-0017's `units` / `currencies` and
	// RFC-0007's `locales` (S6b-B).
	runtimeDocFields := birTopLevelYAMLKeys(Document{})
	for _, section := range []string{"units", "currencies", "locales"} {
		if _, ok := runtimeDocFields[section]; !ok {
			t.Errorf("schema declares top-level %q but Document has no such yaml field; "+
				"documents using it are rejected by the strict decoder with PROC-004", section)
		}
		if _, ok := schema["properties"].(map[string]any)[section]; !ok {
			t.Errorf("schema is missing the top-level %q section its version enum advertises", section)
		}
	}
}

// birTopLevelYAMLKeys returns the yaml keys of a struct via reflection.
func birTopLevelYAMLKeys(v any) map[string]bool {
	rv := reflect.Indirect(reflect.ValueOf(v))
	rt := rv.Type()
	out := map[string]bool{}
	for i := 0; i < rt.NumField(); i++ {
		tag := rt.Field(i).Tag.Get("yaml")
		name := strings.Split(tag, ",")[0]
		if name == "" || name == "-" {
			continue
		}
		out[name] = true
	}
	return out
}

// TestPositiveSamplesValidate ensures every shipped Business IR sample — the
// examples and the positive conformance inputs — passes the runtime validator.
// Negative conformance fixtures are intentionally skipped: they MUST fail.
func TestPositiveSamplesValidate(t *testing.T) {
	root := filepath.Join("..", "..")
	var inputs []string
	for _, base := range []string{filepath.Join(root, "examples"), filepath.Join(root, "conformance")} {
		err := filepath.WalkDir(base, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if d.Name() == "negative" {
					return fs.SkipDir
				}
				return nil
			}
			if d.Name() == "business.ir.yaml" {
				inputs = append(inputs, filepath.Dir(path))
			}
			return nil
		})
		if err != nil {
			t.Fatalf("walk %s: %v", base, err)
		}
	}
	sort.Strings(inputs)
	if len(inputs) == 0 {
		t.Fatal("no business.ir.yaml samples found to validate")
	}
	for _, dir := range inputs {
		dir := dir
		t.Run(filepath.Base(dir), func(t *testing.T) {
			_, diags, err := LoadFromDirWithDiagnostics(dir)
			if err != nil {
				t.Errorf("validation failed: %v\n%s", err, formatDiagnostics(diags))
			}
		})
	}
}

func nav(t *testing.T, root map[string]any, keys ...string) map[string]any {
	t.Helper()
	node := any(root)
	for _, k := range keys {
		m, ok := node.(map[string]any)
		if !ok {
			t.Fatalf("schema path %v: expected object, got %T", keys, node)
		}
		node = m[k]
	}
	m, ok := node.(map[string]any)
	if !ok {
		t.Fatalf("schema path %v: expected object, got %T", keys, node)
	}
	return m
}

func enumStrings(t *testing.T, node map[string]any, label string) []string {
	t.Helper()
	raw, ok := node["enum"].([]any)
	if !ok {
		t.Fatalf("schema %s: missing enum array", label)
	}
	out := make([]string, 0, len(raw))
	for _, v := range raw {
		s, ok := v.(string)
		if !ok {
			t.Fatalf("schema %s: enum entry is not a string", label)
		}
		out = append(out, s)
	}
	return out
}

func collectOneOfEnums(node map[string]any) []string {
	var out []string
	if e, ok := node["enum"].([]any); ok {
		for _, v := range e {
			if s, ok := v.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	raw, ok := node["oneOf"].([]any)
	if !ok {
		return out
	}
	for _, it := range raw {
		m, ok := it.(map[string]any)
		if !ok {
			continue
		}
		if e, ok := m["enum"].([]any); ok {
			for _, v := range e {
				if s, ok := v.(string); ok {
					out = append(out, s)
				}
			}
		}
		if props, ok := m["properties"].(map[string]any); ok {
			if name, ok := props["name"].(map[string]any); ok {
				if e, ok := name["enum"].([]any); ok {
					for _, v := range e {
						if s, ok := v.(string); ok {
							out = append(out, s)
						}
					}
				}
			}
		}
	}
	return out
}

func toSet(items []string) map[string]bool {
	s := make(map[string]bool, len(items))
	for _, it := range items {
		s[it] = true
	}
	return s
}

func keys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

func formatDiagnostics(diags []diagnostic.Diagnostic) string {
	var b strings.Builder
	for _, d := range diags {
		fmt.Fprintf(&b, "  - %s %s: %s (%s)\n", d.Severity, d.Code, d.Message, d.Location)
	}
	return b.String()
}
