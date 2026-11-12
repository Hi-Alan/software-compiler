package main

import (
	"encoding/json"
	"testing"

	"gopkg.in/yaml.v3"
)

func mustPatch(t *testing.T, root *yaml.Node, patch documentPatch) {
	t.Helper()
	if err := applyPatches(root, []documentPatch{patch}); err != nil {
		t.Fatalf("%s %s: %v", patch.Op, patch.Path, err)
	}
}

func TestApplyPatchContainerOperations(t *testing.T) {
	root, err := loadTree([]byte(`app:
  name: demo
entities:
  - name: A
    fields:
      - {name: f1, type: string}
      - {name: f2, type: string}
`))
	if err != nil {
		t.Fatal(err)
	}
	index := 2
	mustPatch(t, root, documentPatch{Doc: "bir", Op: "add", Path: "/entities/0/fields", Index: &index, Value: json.RawMessage(`{"name":"f3","type":"string"}`)})
	zero := 0
	mustPatch(t, root, documentPatch{Doc: "bir", Op: "move", Path: "/entities/0/fields", Index: &zero, Value: json.RawMessage(`1`)})
	mustPatch(t, root, documentPatch{Doc: "bir", Op: "remove", Path: "/entities/0/fields", Index: &zero})
	mustPatch(t, root, documentPatch{Doc: "bir", Op: "rename_key", Path: "/app", Value: json.RawMessage(`{"from":"name","to":"title"}`)})
	mustPatch(t, root, documentPatch{Doc: "bir", Op: "set", Path: "/entities/0/fields/0/label", Value: json.RawMessage(`"first"`)})

	got := yamlNodeToJSON(rootNode(root)).(map[string]any)
	app := got["app"].(map[string]any)
	if app["title"] != "demo" || app["name"] != nil {
		t.Fatalf("app rename = %#v", app)
	}
	entities := got["entities"].([]any)
	fields := entities[0].(map[string]any)["fields"].([]any)
	if len(fields) != 2 {
		t.Fatalf("fields = %#v", fields)
	}
	// move f1 after f2, then remove index 0 -> f1 remains with the label.
	first := fields[0].(map[string]any)
	if first["name"] != "f1" || first["label"] != "first" {
		t.Fatalf("first field = %#v", first)
	}
}

func TestApplyPatchAddMapEntry(t *testing.T) {
	root, err := loadTree([]byte("app:\n  name: demo\n"))
	if err != nil {
		t.Fatal(err)
	}
	mustPatch(t, root, documentPatch{Doc: "bir", Op: "add", Path: "/app", Value: json.RawMessage(`{"key":"title","value":"Demo"}`)})
	got := yamlNodeToJSON(rootNode(root)).(map[string]any)
	app := got["app"].(map[string]any)
	if app["title"] != "Demo" {
		t.Fatalf("app = %#v", app)
	}
}
