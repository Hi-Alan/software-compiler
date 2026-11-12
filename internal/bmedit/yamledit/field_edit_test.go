package yamledit

import (
	"encoding/json"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestAppendFieldSetAttrRemove(t *testing.T) {
	raw := []byte(`version: "0.2"
app: { name: x, title: X }
entities:
  - name: E
    label: Ent
    fields:
      - { name: a, type: string }
`)
	var root yaml.Node
	if err := yaml.Unmarshal(raw, &root); err != nil {
		t.Fatal(err)
	}
	out, err := AppendField(&root, 0, "b", "integer")
	if err != nil {
		t.Fatal(err)
	}
	out2, err := SetFieldAttr(&root, 0, 1, "required", "true", true)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out2), "required: true") {
		t.Fatalf("%s", out2)
	}
	out3, err := SetEntityAttr(&root, 0, "label", "New")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out3), "New") {
		t.Fatal(out3)
	}
	j, _ := json.Marshal([]string{"a", "b"})
	if _, err := SetEntityAttrJSON(&root, 0, "list_columns", j); err != nil {
		t.Fatal(err)
	}
	out4, err := RemoveField(&root, 0, 1)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out4), "name: b") {
		t.Fatalf("field b still present: %s", out4)
	}
	_ = out
}
