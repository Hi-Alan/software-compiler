package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// flowDocument mixes the two things the YAML emitter cannot preserve: padding
// inside a flow mapping and a blank line between blocks.
const flowDocument = `version: "0.2"
app:
  name: demo
  title: Demo

entities:
  - name: Project
    label: 项目
    fields:
      - { name: name, type: string, required: true, label: 名称 }
      - { name: title, type: string, label: 标题 }
    patterns: [crud]

  - name: Task
    label: 任务
    fields:
      - { name: name, type: string, label: 名称 }
`

func writeSpliceProject(t *testing.T, bir, ps string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, birFilename), []byte(bir), 0o644); err != nil {
		t.Fatal(err)
	}
	if ps != "" {
		if err := os.WriteFile(filepath.Join(dir, psFilename), []byte(ps), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// TestApplyPatchesKeepsUntouchedDocument asserts the first half of the fix: a
// document that no patch names keeps its exact bytes, even when its formatting
// is something the emitter would rewrite.
func TestApplyPatchesKeepsUntouchedDocument(t *testing.T) {
	ps := "version: \"0.1\"\napp: demo\n\nviews:\n  - id: v1\n    kind: list\n    columns:\n      - { name: name, label: 名称 }\n"
	dir := writeSpliceProject(t, flowDocument, ps)
	original, err := os.ReadFile(filepath.Join(dir, psFilename))
	if err != nil {
		t.Fatal(err)
	}
	if err := applyPatchesToDir(dir, []documentPatch{{
		Doc: docBIR, Op: "set", Path: "/entities/0/label", Value: []byte(`"项目Z"`),
	}}); err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(filepath.Join(dir, psFilename))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(original, after) {
		t.Fatalf("presentation.yaml was rewritten without a patch:\n%s", after)
	}
}

// TestApplyPatchesSplicesScalar verifies the second half: a pure scalar edit
// changes one line and no other byte.
func TestApplyPatchesSplicesScalar(t *testing.T) {
	dir := writeSpliceProject(t, flowDocument, "")
	before, err := os.ReadFile(filepath.Join(dir, birFilename))
	if err != nil {
		t.Fatal(err)
	}
	if err := applyPatchesToDir(dir, []documentPatch{{
		Doc: docBIR, Op: "set", Path: "/entities/0/label", Value: []byte(`"项目Z"`),
	}}); err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(filepath.Join(dir, birFilename))
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(string(before), "    label: 项目\n", "    label: 项目Z\n", 1)
	if string(after) != want {
		t.Fatalf("splice changed more than the scalar:\n--- got ---\n%s\n--- want ---\n%s", after, want)
	}
	if !strings.Contains(string(after), "- { name: name, type: string, required: true, label: 名称 }") {
		t.Fatal("flow mapping spacing was lost")
	}
	if !strings.Contains(string(after), "\n\nentities:") {
		t.Fatal("blank separator line was lost")
	}
}

// TestApplyPatchesSplicesQuotingNeededScalar checks that a value needing quotes
// is emitted with the quoting the parser would need to read it back.
func TestApplyPatchesSplicesQuotingNeededScalar(t *testing.T) {
	dir := writeSpliceProject(t, flowDocument, "")
	if err := applyPatchesToDir(dir, []documentPatch{{
		Doc: docBIR, Op: "set", Path: "/entities/0/label", Value: []byte(`"a: b # c"`),
	}}); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(filepath.Join(dir, birFilename))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "label: 'a: b # c'") {
		t.Fatalf("value was not quoted twice:\n%s", body)
	}
	reloaded, err := loadTree(body)
	if err != nil {
		t.Fatalf("patched document no longer parses: %v", err)
	}
	root := rootNode(reloaded)
	node, ok := lookupMapValue(root, "entities")
	if !ok || len(node.Content) == 0 {
		t.Fatal("entities missing")
	}
	label, ok := lookupMapValue(node.Content[0], "label")
	if !ok || label.Value != "a: b # c" {
		t.Fatalf("label after reload = %#v", label)
	}
}

// TestApplyPatchesFallsBackOnStructuralChange covers the conditions that must
// abandon splicing and re-serialize: adding and removing a field.
func TestApplyPatchesFallsBackOnStructuralChange(t *testing.T) {
	t.Run("add", func(t *testing.T) {
		dir := writeSpliceProject(t, flowDocument, "")
		if err := applyPatchesToDir(dir, []documentPatch{{
			Doc: docBIR, Op: "add", Path: "/entities/0/fields",
			Value: []byte(`{"name":"extra","type":"string"}`),
		}}); err != nil {
			t.Fatal(err)
		}
		assertValidDocument(t, dir, "extra")
	})
	t.Run("remove", func(t *testing.T) {
		dir := writeSpliceProject(t, flowDocument, "")
		if err := applyPatchesToDir(dir, []documentPatch{{
			Doc: docBIR, Op: "remove", Path: "/entities/0/fields/1",
		}}); err != nil {
			t.Fatal(err)
		}
		body, err := os.ReadFile(filepath.Join(dir, birFilename))
		if err != nil {
			t.Fatal(err)
		}
		tree, err := loadTree(body)
		if err != nil {
			t.Fatalf("patched document no longer parses: %v", err)
		}
		entities, ok := lookupMapValue(rootNode(tree), "entities")
		if !ok || len(entities.Content) == 0 {
			t.Fatal("entities missing")
		}
		fields, ok := lookupMapValue(entities.Content[0], "fields")
		if !ok {
			t.Fatal("fields missing")
		}
		if len(fields.Content) != 1 {
			t.Fatalf("fields after remove = %d, want 1:\n%s", len(fields.Content), body)
		}
		name, _ := lookupMapValue(fields.Content[0], "name")
		if name == nil || name.Value != "name" {
			t.Fatalf("surviving field = %#v, want the first field", name)
		}
		// A removal cannot be spliced, so the document is re-serialized: the
		// padded flow mapping is gone. This proves the fallback ran.
		if strings.Contains(string(body), "{ name: ") {
			t.Fatalf("expected a full re-serialization after a removal:\n%s", body)
		}
	})
	t.Run("set and add together", func(t *testing.T) {
		dir := writeSpliceProject(t, flowDocument, "")
		if err := applyPatchesToDir(dir, []documentPatch{
			{Doc: docBIR, Op: "set", Path: "/entities/0/label", Value: []byte(`"项目Z"`)},
			{Doc: docBIR, Op: "add", Path: "/entities/0/fields", Value: []byte(`{"name":"extra","type":"string"}`)},
		}); err != nil {
			t.Fatal(err)
		}
		assertValidDocument(t, dir, "项目Z")
	})
}

func assertValidDocument(t *testing.T, dir string, mustContain string) {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(dir, birFilename))
	if err != nil {
		t.Fatal(err)
	}
	if mustContain != "" && !strings.Contains(string(body), mustContain) {
		t.Fatalf("patched document missing %q:\n%s", mustContain, body)
	}
	if _, err := loadTree(body); err != nil {
		t.Fatalf("patched document no longer parses: %v", err)
	}
}

// TestSpliceScalarsRejectsMissingSnapshot documents the guard for the illegal
// states the splicer must refuse rather than guess at.
func TestSpliceScalarsRejectsMissingSnapshot(t *testing.T) {
	tree, err := loadTree([]byte(flowDocument))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := spliceScalars([]byte(flowDocument), tree, nil); ok {
		t.Fatal("splice accepted a nil snapshot")
	}
	empty, err := loadTree(nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := spliceScalars(nil, empty, snapshotScalars(empty)); ok {
		t.Fatal("splice accepted an empty document")
	}
}
