package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// copyEditorFixture stages the editor's own BIR/PS pair in a temp project so a
// test can exercise the exact multi-document patch shapes the scenario UI
// sends. The repository example itself is never written.
func copyEditorFixture(t *testing.T, dir string) {
	t.Helper()
	root := repoRoot(t)
	for _, name := range []string{birFilename, psFilename} {
		body, err := os.ReadFile(filepath.Join(root, "examples", "bm-editor-ui", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), body, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func postPatches(t *testing.T, srvURL, dir string, patches []map[string]any) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, srvURL+"/api/apply", nil)
	if err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(map[string]any{"dir": dir, "patches": patches})
	if err != nil {
		t.Fatal(err)
	}
	req.Body = io.NopCloser(bytes.NewReader(body))
	req.ContentLength = int64(len(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(tokenHeader, "test-token-fixed")
	req.Header.Set(csrfHeader, "test-csrf-fixed")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func TestScenarioUIPatchSequences(t *testing.T) {
	first, second := testWorkspaces(t)
	_, srv := newTestServer(t, first, second)
	defer srv.Close()
	dir := first
	for _, name := range []string{birFilename, psFilename} {
		_ = os.Remove(filepath.Join(dir, name))
	}
	copyEditorFixture(t, dir)

	// 1. Add an entity and its list view in one transaction: the defaults the
	// scenario UI writes must pass the same validation as any other document.
	addEntity := map[string]any{
		"doc": "bir", "op": "add", "path": "/entities", "index": 7,
		"value": map[string]any{
			"name": "ScenarioProbe", "label": "场景探针",
			"fields": []any{
				map[string]any{"name": "name", "type": "string", "required": true, "label": "名称"},
				map[string]any{"name": "title", "type": "string", "label": "标题"},
			},
			"patterns": []any{"crud"},
		},
	}
	addView := map[string]any{
		"doc": "ps", "op": "add", "path": "/views", "index": 6,
		"value": map[string]any{
			"id": "scenario_probe.list.default", "entity": "ScenarioProbe", "kind": "list",
			"columns": []any{map[string]any{"name": "name", "label": "名称"}},
		},
	}
	resp := postPatches(t, srv.URL, dir, []map[string]any{addEntity, addView})
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("add entity/view status %d: %s", resp.StatusCode, body)
	}
	resp.Body.Close()

	// 2. Rename a field and the PS column that reads it in the same request.
	resp = postPatches(t, srv.URL, dir, []map[string]any{
		{"doc": "bir", "op": "set", "path": "/entities/7/fields/0/name", "value": "code"},
		{"doc": "ps", "op": "set", "path": "/views/6/columns/0/name", "value": "code"},
	})
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("rename status %d: %s", resp.StatusCode, body)
	}
	resp.Body.Close()

	// 3. Remove the field and repoint/remove its presentation reference in the
	// same transaction: the pair stays valid at every published state.
	resp = postPatches(t, srv.URL, dir, []map[string]any{
		{"doc": "ps", "op": "set", "path": "/views/6/columns/0/name", "value": "title"},
		{"doc": "bir", "op": "remove", "path": "/entities/7/fields/0"},
	})
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("remove status %d: %s", resp.StatusCode, body)
	}
	resp.Body.Close()

	// 4. An invalid save is rejected and leaves both files untouched.
	before, _ := os.ReadFile(filepath.Join(dir, birFilename))
	bad := postPatches(t, srv.URL, dir, []map[string]any{
		{"doc": "bir", "op": "set", "path": "/entities/0/fields/0/type", "value": "enum"},
	})
	if bad.StatusCode != http.StatusBadRequest {
		body, _ := io.ReadAll(bad.Body)
		t.Fatalf("invalid enum type status %d (want 400): %s", bad.StatusCode, body)
	}
	bad.Body.Close()
	after, _ := os.ReadFile(filepath.Join(dir, birFilename))
	if string(before) != string(after) {
		t.Fatal("rejected save changed the BIR")
	}

	// 5. The model response always carries arrays, never null.
	model := apiRequest(t, srv, http.MethodGet, "/api/model?dir="+dir, "test-token-fixed", "", nil)
	defer model.Body.Close()
	if model.StatusCode != http.StatusOK {
		t.Fatalf("model status %d", model.StatusCode)
	}
	var payload map[string]any
	if err := json.NewDecoder(model.Body).Decode(&payload); err != nil {
		t.Fatal(err)
	}
	if _, ok := payload["diagnostics"].([]any); !ok {
		t.Fatalf("diagnostics is not an array: %T", payload["diagnostics"])
	}
	if _, ok := payload["completeness"].([]any); !ok {
		t.Fatalf("completeness is not an array: %T", payload["completeness"])
	}
}

// TestNumericPatchKeepsYAMLScalarTypes pins the fix for a JSON number becoming
// a quoted YAML string: a UI edit that adds depth/limit/scale must reload as the
// numeric type the compiler decodes. Without materializeJSONNumbers the staged
// document fails with "cannot unmarshal !!str `1` into int".
func TestNumericPatchKeepsYAMLScalarTypes(t *testing.T) {
	first, second := testWorkspaces(t)
	_, srv := newTestServer(t, first, second)
	defer srv.Close()
	dir := first
	for _, name := range []string{birFilename, psFilename} {
		_ = os.Remove(filepath.Join(dir, name))
	}
	copyEditorFixture(t, dir)

	resp := postPatches(t, srv.URL, dir, []map[string]any{
		{"doc": "ps", "op": "set", "path": "/views/0/includes", "value": []any{
			map[string]any{"relation": "entities", "fields": []any{"name"}, "depth": 1, "limit": 5},
		}},
	})
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("numeric include status %d: %s", resp.StatusCode, body)
	}
	resp.Body.Close()

	psBody, err := os.ReadFile(filepath.Join(dir, psFilename))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(psBody), "depth: \"1\"") || strings.Contains(string(psBody), "limit: \"5\"") {
		t.Fatalf("numeric patch was written as a quoted string:\n%s", psBody)
	}
	if !strings.Contains(string(psBody), "depth: 1") {
		t.Fatalf("depth was not written as a number:\n%s", psBody)
	}

	model := apiRequest(t, srv, http.MethodGet, "/api/model?dir="+dir, "test-token-fixed", "", nil)
	defer model.Body.Close()
	if model.StatusCode != http.StatusOK {
		t.Fatalf("model status after numeric patch = %d", model.StatusCode)
	}
}
