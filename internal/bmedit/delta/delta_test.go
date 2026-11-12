package delta

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"gopkg.in/yaml.v3"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller")
	}
	return filepath.Join(filepath.Dir(file), "..", "..", "..")
}

func TestApplyAllEmptyPatchesPreservesBytes(t *testing.T) {
	root := repoRoot(t)
	matches, _ := filepath.Glob(filepath.Join(root, "examples", "*", "business.ir.yaml"))
	if len(matches) == 0 {
		t.Fatal("no examples")
	}
	for _, path := range matches {
		t.Run(filepath.Base(filepath.Dir(path)), func(t *testing.T) {
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var node yaml.Node
			if err := yaml.Unmarshal(raw, &node); err != nil {
				t.Fatal(err)
			}
			out, err := ApplyAll(&node, raw, nil)
			if err != nil {
				t.Fatal(err)
			}
			if string(out) != string(raw) {
				t.Fatalf("empty delta changed bytes (%d -> %d)", len(raw), len(out))
			}
		})
	}
}

func TestPatchScalarLabel(t *testing.T) {
	raw := []byte(`version: "0.2"
entities:
  - name: Customer
    label: Old
    fields: []
`)
	var node yaml.Node
	if err := yaml.Unmarshal(raw, &node); err != nil {
		t.Fatal(err)
	}
	out, err := ApplyAll(&node, raw, []Patch{{
		Op:       "set_entity_attr",
		EntityIndex: 0,
		AttrKey:  "label",
		Value:    "New",
	}})
	if err != nil {
		t.Fatal(err)
	}
	if !containsAll(string(out), "New", "Customer") {
		t.Fatalf("output: %s", out)
	}
}

func containsAll(s string, parts ...string) bool {
	for _, p := range parts {
		if !contains(s, p) {
			return false
		}
	}
	return true
}

func contains(s, sub string) bool {
	return len(sub) == 0 || (len(s) >= len(sub) && (s == sub || len(s) > 0 && findSub(s, sub)))
}

func findSub(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
