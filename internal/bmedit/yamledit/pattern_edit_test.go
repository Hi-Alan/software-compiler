package yamledit

import (
	"encoding/json"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestAppendPatternAndSetParam(t *testing.T) {
	raw := []byte(`version: "0.2"
entities:
  - name: E
    fields:
      - { name: x, type: string }
    patterns: [crud]
`)
	var root yaml.Node
	if err := yaml.Unmarshal(raw, &root); err != nil {
		t.Fatal(err)
	}
	out, err := AppendPattern(&root, 0, "search")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "search") {
		t.Fatalf("missing search:\n%s", out)
	}
	if err := yaml.Unmarshal(out, &root); err != nil {
		t.Fatal(err)
	}
	out2, err := SetPatternParam(&root, 0, 1, "mode", "tiered")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out2), "mode") {
		t.Fatalf("missing mode:\n%s", out2)
	}
}

func TestSetPatternParamJSONList(t *testing.T) {
	raw := []byte(`version: "0.2"
entities:
  - name: E
    fields:
      - { name: x, type: string }
    patterns:
      - name: crud
        params: {}
`)
	var root yaml.Node
	if err := yaml.Unmarshal(raw, &root); err != nil {
		t.Fatal(err)
	}
	j, _ := json.Marshal([]string{"x", "y"})
	out, err := SetPatternParamJSON(&root, 0, 0, "fields", j)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "x") {
		t.Fatalf("%s", out)
	}
}
