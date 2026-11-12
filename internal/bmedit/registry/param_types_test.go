package registry

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestRegistryParamTypesCanonicalizeToCoreSet(t *testing.T) {
	root := registryDir(t)
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".yaml") {
			continue
		}
		body, err := os.ReadFile(filepath.Join(root, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		var doc yaml.Node
		if err := yaml.Unmarshal(body, &doc); err != nil {
			t.Fatalf("%s: %v", e.Name(), err)
		}
		params := findTopKey(&doc, "params")
		if params != nil {
			walkParamTypes(t, e.Name(), params)
		}
	}
}

func findTopKey(doc *yaml.Node, key string) *yaml.Node {
	if doc.Kind == yaml.DocumentNode && len(doc.Content) > 0 {
		doc = doc.Content[0]
	}
	if doc.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(doc.Content); i += 2 {
		if doc.Content[i].Value == key {
			return doc.Content[i+1]
		}
	}
	return nil
}

func walkParamTypes(t *testing.T, file string, n *yaml.Node) {
	t.Helper()
	if n == nil {
		return
	}
	if n.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(n.Content); i += 2 {
			k := n.Content[i].Value
			v := n.Content[i+1]
			if k == "type" && v.Kind == yaml.ScalarNode {
				c := CanonicalParamType(v.Value)
				if !AllowedParamCoreTypes[c] {
					t.Errorf("%s: param type %q canonicalizes to %q (not in core set)", file, v.Value, c)
				}
			}
			walkParamTypes(t, file, v)
		}
		return
	}
	for _, c := range n.Content {
		walkParamTypes(t, file, c)
	}
}

func registryDir(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller")
	}
	return filepath.Join(filepath.Dir(file), "..", "..", "..", "patterns", "registry")
}
