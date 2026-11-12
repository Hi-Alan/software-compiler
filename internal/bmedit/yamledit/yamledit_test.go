package yamledit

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

func TestIdentityPatchExamples(t *testing.T) {
	root := repoRoot(t)
	matches, _ := filepath.Glob(filepath.Join(root, "examples", "*", "business.ir.yaml"))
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
			// first entity first field type — identity set must preserve bytes
			loc := "entities[0].fields[0].type"
			if err := IdentityUnchanged(raw, loc); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestSetScalarOnFieldType(t *testing.T) {
	raw := []byte(`version: "0.2"
app: { name: crm, title: CRM }
entities:
  - name: Customer
    fields:
      - { name: x, type: string }
`)
	var node yaml.Node
	if err := yaml.Unmarshal(raw, &node); err != nil {
		t.Fatal(err)
	}
	steps, err := ParseLocation("entities[0].fields[0].type")
	if err != nil {
		t.Fatal(err)
	}
	n, err := ResolveNode(&node, steps)
	if err != nil {
		t.Fatal(err)
	}
	SetScalar(n, "integer")
	steps2, _ := ParseLocation("entities[0].fields[0].type")
	n2, err := ResolveNode(&node, steps2)
	if err != nil || n2.Value != "integer" {
		t.Fatalf("got %q", n2.Value)
	}
}
