package pattern

// registry_placeholder_test.go — B5 metadata gate.
//
// Every structured route field in patterns/registry/*.yaml uses the neutral
// `{name}` placeholder syntax. Target punctuation (gin `:name`, Laravel
// `{name}`, Vue `:name`) belongs to the target templates; a route segment
// beginning with ':' in a registry file is a second, target-specific truth.
//
// The registry YAML files have no runtime loader: only tests read them
// (registry_yaml_params_test.go is the other reader). This file is therefore
// a declaration-consistency check, not an executor test — it cannot prove
// that a declaration is consumed; it proves the declarations do not carry a
// second route spelling.

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// placeholderName is the neutral placeholder grammar: `{name}` where name is
// a single identifier. Target-specific forms such as `{id:uuid}` are not
// neutral and are rejected here.
var placeholderName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// checkRoutePlaceholders validates one structured route string. It returns one
// message per violation. Values carrying an explicit URL scheme are not route
// fields and are skipped (the rule targets router syntax, not prose).
func checkRoutePlaceholders(value string) []string {
	if strings.HasPrefix(value, "http://") || strings.HasPrefix(value, "https://") {
		return nil
	}

	var problems []string
	for i := 0; i < len(value); i++ {
		switch value[i] {
		case '{':
			end := strings.IndexByte(value[i+1:], '}')
			if end < 0 {
				problems = append(problems, fmt.Sprintf("unclosed placeholder at byte %d", i))
				return problems
			}
			name := value[i+1 : i+1+end]
			if !placeholderName.MatchString(name) {
				problems = append(problems, fmt.Sprintf("placeholder %q is not neutral {name}", "{"+name+"}"))
			}
			i += end + 1
		case '}':
			problems = append(problems, fmt.Sprintf("unmatched '}' at byte %d", i))
		}
	}

	for _, segment := range strings.Split(value, "/") {
		if strings.HasPrefix(segment, ":") {
			problems = append(problems, fmt.Sprintf("route segment %q starts with ':'; target path syntax belongs to the template", segment))
		}
	}
	return problems
}

// TestRoutePlaceholderSyntax feeds the validator in-memory strings so the
// rule itself is falsifiable independently of the registry files.
func TestRoutePlaceholderSyntax(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want bool // true = at least one problem
	}{
		{"neutral resource path", "/{resource_path}", false},
		{"neutral row segment", "/{resource_path}/{id}/edit", false},
		{"neutral placeholder embedded in id", "search.{resource_path}", false},
		{"colon segment", "/customers/:id/edit", true},
		{"colon terminal segment", "/{resource_path}/:id", true},
		{"unclosed placeholder", "/{resource_path}/{id/edit", true},
		{"stray closing brace", "/{resource_path}/id}/edit", true},
		{"empty placeholder", "/{}/edit", true},
		{"spaces in placeholder", "/{resource path}/edit", true},
		{"typed placeholder is not neutral", "/{id:uuid}/edit", true},
		{"url is not a route field", "https://example.com/:id", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			problems := checkRoutePlaceholders(tc.in)
			if got := len(problems) > 0; got != tc.want {
				t.Fatalf("checkRoutePlaceholders(%q) = %v, want problems=%v", tc.in, problems, tc.want)
			}
		})
	}
}

// routeField is one structured route value extracted from a registry document.
type routeField struct {
	key   string
	value string
}

// TestRegistryRouteFieldsUseNeutralPlaceholders is the file gate: every
// structured route value in every registry YAML must pass the neutral
// placeholder grammar. The extractor is deliberately key-driven (not a
// whole-document grep), so prose fields cannot mask a bad route.
func TestRegistryRouteFieldsUseNeutralPlaceholders(t *testing.T) {
	dir := registryYAMLDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read %s: %v", dir, err)
	}

	checkedFiles := 0
	checkedFields := 0
	// The two files this gate is load-bearing for. A silent extractor drift
	// would otherwise turn the test green with nothing checked in them.
	mustCover := map[string]bool{"crud.yaml": false, "search.yaml": false}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".yaml") {
			continue
		}
		body, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			t.Fatalf("read %s: %v", entry.Name(), err)
		}
		var doc map[string]any
		if err := yaml.Unmarshal(body, &doc); err != nil {
			t.Fatalf("%s: parse yaml: %v", entry.Name(), err)
		}

		fields := registryRouteFields(doc)
		if len(fields) == 0 {
			// Proposal-only registries may declare no routes at all.
			continue
		}
		if _, required := mustCover[entry.Name()]; required {
			for _, field := range fields {
				// The expansion block is where B5's defect lived; examples
				// alone must not satisfy the coverage guard.
				if strings.HasPrefix(field.key, "expansion.") {
					mustCover[entry.Name()] = true
				}
			}
		}
		checkedFiles++
		for _, field := range fields {
			checkedFields++
			for _, problem := range checkRoutePlaceholders(field.value) {
				t.Errorf("%s: %s = %q: %s", entry.Name(), field.key, field.value, problem)
			}
		}
	}
	for name, covered := range mustCover {
		if !covered {
			t.Errorf("%s: no structured route field extracted; the placeholder gate did not check the file", name)
		}
	}
	if checkedFiles == 0 || checkedFields == 0 {
		t.Fatalf("no registry route fields checked (files=%d fields=%d)", checkedFiles, checkedFields)
	}
	t.Logf("checked %d route fields in %d registry files", checkedFields, checkedFiles)
}

// TestSearchRegistryDeclaresNoSavedViewsRoute pins B5's single-truth ruling:
// the saved-view sub-routes are derived by the wire projection from the search
// base (internal/projection/wire/actions.go:searchActionBase -> actionRoute),
// so the registry must not carry a second copy. Re-adding the key turns this
// red even if the value later happens to look plausible.
func TestSearchRegistryDeclaresNoSavedViewsRoute(t *testing.T) {
	body, err := os.ReadFile(filepath.Join(registryYAMLDir(), "search.yaml"))
	if err != nil {
		t.Fatalf("read search.yaml: %v", err)
	}
	var doc map[string]any
	if err := yaml.Unmarshal(body, &doc); err != nil {
		t.Fatalf("parse search.yaml: %v", err)
	}
	exp, ok := doc["expansion"].(map[string]any)
	if !ok {
		t.Fatal("search.yaml: expansion block missing")
	}
	naming, ok := exp["naming"].(map[string]any)
	if !ok {
		t.Fatal("search.yaml: expansion.naming block missing")
	}
	if value, exists := naming["saved_views_route"]; exists {
		t.Fatalf("search.yaml: expansion.naming.saved_views_route = %v; saved-view sub-routes are wire-derived and must not be declared here", value)
	}
}

// registryRouteFields extracts the structured route values this gate owns:
//   - expansion.naming string values (naming recipes and route fragments);
//   - expansion.operations[].path / .base / .route_prefix;
//   - examples.* path/base values (recursive; descriptions are never keys).
func registryRouteFields(doc map[string]any) []routeField {
	var out []routeField

	if expansion, ok := doc["expansion"].(map[string]any); ok {
		if naming, ok := expansion["naming"].(map[string]any); ok {
			keys := make([]string, 0, len(naming))
			for key := range naming {
				keys = append(keys, key)
			}
			sort.Strings(keys)
			for _, key := range keys {
				if value, ok := naming[key].(string); ok {
					out = append(out, routeField{key: "expansion.naming." + key, value: value})
				}
			}
		}
		if operations, ok := expansion["operations"].([]any); ok {
			for i, raw := range operations {
				operation, ok := raw.(map[string]any)
				if !ok {
					continue
				}
				for _, key := range []string{"path", "base", "route_prefix"} {
					if value, ok := operation[key].(string); ok {
						out = append(out, routeField{
							key:   fmt.Sprintf("expansion.operations[%d].%s", i, key),
							value: value,
						})
					}
				}
			}
		}
	}

	if examples, ok := doc["examples"].([]any); ok {
		for i, raw := range examples {
			out = append(out, exampleRouteFields(fmt.Sprintf("examples[%d]", i), raw)...)
		}
	}
	return out
}

// exampleRouteFields walks one example subtree for path/base values. It is
// key-driven so prose (descriptions, diagnostics) cannot be picked up.
func exampleRouteFields(prefix string, node any) []routeField {
	switch value := node.(type) {
	case map[string]any:
		var out []routeField
		keys := make([]string, 0, len(value))
		for key := range value {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			child := value[key]
			if key == "path" || key == "base" {
				if text, ok := child.(string); ok {
					out = append(out, routeField{key: prefix + "." + key, value: text})
					continue
				}
			}
			out = append(out, exampleRouteFields(prefix+"."+key, child)...)
		}
		return out
	case []any:
		var out []routeField
		for i, child := range value {
			out = append(out, exampleRouteFields(fmt.Sprintf("%s[%d]", prefix, i), child)...)
		}
		return out
	default:
		return nil
	}
}
