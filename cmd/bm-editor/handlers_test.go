package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/compile"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller")
	}
	return filepath.Join(filepath.Dir(file), "..", "..")
}

func testWorkspaces(t *testing.T) (string, string) {
	t.Helper()
	root := repoRoot(t)
	work := t.TempDir()
	first := filepath.Join(work, "project-a")
	second := filepath.Join(work, "project-b")
	for _, dir := range []string{first, second} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		body, err := os.ReadFile(filepath.Join(root, "examples", "lookup-demo", "business.ir.yaml"))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, birFilename), body, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return first, second
}

func newTestServer(t *testing.T, first, second string) (*server, *httptest.Server) {
	t.Helper()
	root := repoRoot(t)
	s := newServer(serverConfig{
		Token: "test-token-fixed", CSRF: "test-csrf-fixed",
		DefaultDir: first, RegistryDir: filepath.Join(root, "patterns", "registry"),
		TemplatesDir: filepath.Join(root, "templates"),
		AllowedDirs:  []string{filepath.Dir(first)},
		TemplateDir:  filepath.Join(root, "examples", "bm-editor-ui"),
		RepoRoot:     root, PreviewRoot: filepath.Join(t.TempDir(), "previews"),
	})
	return s, httptest.NewServer(newMux(s))
}

func apiRequest(t *testing.T, srv *httptest.Server, method, path, token, csrf string, body any) *http.Response {
	t.Helper()
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(encoded)
	}
	req, err := http.NewRequest(method, srv.URL+path, reader)
	if err != nil {
		t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set(tokenHeader, token)
	}
	if csrf != "" {
		req.Header.Set(csrfHeader, csrf)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func decodeResponse(t *testing.T, resp *http.Response) map[string]any {
	t.Helper()
	defer resp.Body.Close()
	var out map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode response (%d): %v", resp.StatusCode, err)
	}
	return out
}

func TestAuthOriginCSRFAndMethod(t *testing.T) {
	first, second := testWorkspaces(t)
	_, srv := newTestServer(t, first, second)
	defer srv.Close()

	// No token, query-token fallback, bad Origin and missing CSRF are all refused.
	badToken := apiRequest(t, srv, http.MethodGet, "/api/bootstrap?token=test-token-fixed", "", "", nil)
	if badToken.StatusCode != http.StatusUnauthorized {
		t.Fatalf("query token / no header status = %d, want 401", badToken.StatusCode)
	}
	badToken.Body.Close()

	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/bootstrap", nil)
	req.Header.Set(tokenHeader, "test-token-fixed")
	req.Header.Set("Origin", "https://evil.example")
	crossSite, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	crossSite.Body.Close()
	if crossSite.StatusCode != http.StatusUnauthorized {
		t.Fatalf("cross-site Origin status = %d, want 401", crossSite.StatusCode)
	}

	noCSRF := apiRequest(t, srv, http.MethodPost, "/api/apply", "test-token-fixed", "", map[string]any{
		"dir": first, "patches": []any{},
	})
	noCSRF.Body.Close()
	if noCSRF.StatusCode != http.StatusUnauthorized {
		t.Fatalf("POST without CSRF status = %d, want 401", noCSRF.StatusCode)
	}
	wrongMethod := apiRequest(t, srv, http.MethodPost, "/api/bootstrap", "test-token-fixed", "test-csrf-fixed", map[string]any{})
	wrongMethod.Body.Close()
	if wrongMethod.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("wrong method status = %d, want 405", wrongMethod.StatusCode)
	}
	ok := apiRequest(t, srv, http.MethodGet, "/api/bootstrap", "test-token-fixed", "", nil)
	defer ok.Body.Close()
	if ok.StatusCode != http.StatusOK {
		t.Fatalf("bootstrap status = %d, want 200", ok.StatusCode)
	}
	if got := ok.Header.Get("Content-Security-Policy"); !strings.Contains(got, "script-src 'self'") {
		t.Fatalf("CSP missing: %q", got)
	}
	body := decodeResponse(t, ok)
	if _, exists := body["metamodel"]; !exists {
		t.Fatal("bootstrap missing metamodel")
	}
	if _, exists := body["capabilities"]; !exists {
		t.Fatal("bootstrap missing capabilities")
	}
	csrfBody, csrfOK := body["csrf"].(map[string]any)
	if !csrfOK || csrfBody["header"] != csrfHeader || csrfBody["token"] != "test-csrf-fixed" {
		t.Fatalf("bootstrap csrf = %#v", body["csrf"])
	}
}

func TestBootstrapExposesFullDocumentSchemas(t *testing.T) {
	first, second := testWorkspaces(t)
	_, srv := newTestServer(t, first, second)
	defer srv.Close()
	resp := apiRequest(t, srv, http.MethodGet, "/api/bootstrap", "test-token-fixed", "", nil)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("bootstrap status %d", resp.StatusCode)
	}
	body := decodeResponse(t, resp)
	meta, ok := body["metamodel"].(map[string]any)
	if !ok {
		t.Fatalf("metamodel = %#v", body["metamodel"])
	}
	docs, ok := meta["documents"].([]any)
	if !ok || len(docs) != 2 {
		t.Fatalf("documents = %#v", meta["documents"])
	}
	ids := map[string]bool{}
	for _, raw := range docs {
		doc, _ := raw.(map[string]any)
		id, _ := doc["id"].(string)
		ids[id] = true
		schema, _ := doc["schema"].(map[string]any)
		properties, _ := schema["properties"].(map[string]any)
		if id == "bir" {
			if _, ok := properties["entities"]; !ok {
				t.Fatalf("BIR schema missing entities: %#v", properties)
			}
			if _, ok := properties["capabilities"]; !ok {
				t.Fatalf("BIR schema missing capabilities: %#v", properties)
			}
		}
		if id == "ps" {
			if _, ok := properties["views"]; !ok {
				t.Fatalf("PS schema missing views: %#v", properties)
			}
		}
	}
	if !ids["bir"] || !ids["ps"] {
		t.Fatalf("document ids = %#v", ids)
	}
	layoutAssets, _ := meta["layout_assets"].([]any)
	interactAssets, _ := meta["interact_assets"].([]any)
	if len(layoutAssets) == 0 || len(interactAssets) == 0 {
		t.Fatalf("asset catalogs missing: layout=%T interact=%T", meta["layout_assets"], meta["interact_assets"])
	}
}

func TestLoginAndStaticNoLegacyFallback(t *testing.T) {
	first, second := testWorkspaces(t)
	_, srv := newTestServer(t, first, second)
	defer srv.Close()
	login := apiRequest(t, srv, http.MethodGet, "/login?token=test-token-fixed", "", "", nil)
	defer login.Body.Close()
	if login.StatusCode != http.StatusOK {
		t.Fatalf("login status %d", login.StatusCode)
	}
	html, _ := io.ReadAll(login.Body)
	if bytes.Contains(html, []byte("test-token-fixed")) {
		t.Fatal("login page leaked the token into HTML")
	}
	if login.Header.Get("X-CSRF-Token") != "test-csrf-fixed" {
		t.Fatal("login did not expose CSRF header")
	}
	script := apiRequest(t, srv, http.MethodGet, loginScriptPath, "", "", nil)
	defer script.Body.Close()
	if script.StatusCode != http.StatusOK || !strings.Contains(script.Header.Get("Content-Type"), "javascript") {
		t.Fatalf("login.js status %d type %q", script.StatusCode, script.Header.Get("Content-Type"))
	}
	legacy := apiRequest(t, srv, http.MethodGet, "/app.js", "", "", nil)
	defer legacy.Body.Close()
	if legacy.StatusCode != http.StatusGone {
		t.Fatalf("legacy app.js status = %d, want 410", legacy.StatusCode)
	}
}

func TestProjectsCreateAndNoCrossProjectWrite(t *testing.T) {
	first, second := testWorkspaces(t)
	_, srv := newTestServer(t, first, second)
	defer srv.Close()
	root := filepath.Dir(first)

	created := apiRequest(t, srv, http.MethodPost, "/api/projects", "test-token-fixed", "test-csrf-fixed", map[string]any{
		"action": "create", "name": "fresh-project", "path": root,
	})
	defer created.Body.Close()
	if created.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(created.Body)
		t.Fatalf("create status %d: %s", created.StatusCode, body)
	}
	response := decodeResponse(t, created)
	project, _ := response["project"].(map[string]any)
	createdPath, _ := project["path"].(string)
	if createdPath == "" {
		t.Fatalf("create response lacks project.path: %#v", response)
	}
	for _, name := range []string{birFilename, psFilename} {
		if _, err := os.Stat(filepath.Join(createdPath, name)); err != nil {
			t.Fatalf("created project missing %s: %v", name, err)
		}
	}

	duplicate := apiRequest(t, srv, http.MethodPost, "/api/projects", "test-token-fixed", "test-csrf-fixed", map[string]any{
		"action": "create", "name": "fresh-project", "path": root,
	})
	defer duplicate.Body.Close()
	if duplicate.StatusCode == http.StatusCreated {
		t.Fatal("duplicate project was accepted")
	}
	traversal := apiRequest(t, srv, http.MethodPost, "/api/projects", "test-token-fixed", "test-csrf-fixed", map[string]any{
		"action": "create", "name": "../escape", "path": root,
	})
	defer traversal.Body.Close()
	if traversal.StatusCode == http.StatusCreated {
		t.Fatal("traversal project name was accepted")
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(root), "escape")); err == nil {
		t.Fatal("traversal created a directory outside allowed root")
	}

	// A rejected patch transaction must not change either file in ANY project.
	beforeBIR, _ := os.ReadFile(filepath.Join(first, birFilename))
	beforePS, _ := os.ReadFile(filepath.Join(first, psFilename))
	badPatch := apiRequest(t, srv, http.MethodPost, "/api/apply", "test-token-fixed", "test-csrf-fixed", map[string]any{
		"dir": first,
		"patches": []map[string]any{{
			"doc": "bir", "op": "set", "path": "/version", "value": "9.9",
		}},
	})
	defer badPatch.Body.Close()
	if badPatch.StatusCode != http.StatusBadRequest {
		body, _ := io.ReadAll(badPatch.Body)
		t.Fatalf("invalid patch was accepted: %d %s", badPatch.StatusCode, body)
	}
	afterBIR, _ := os.ReadFile(filepath.Join(first, birFilename))
	afterPS, _ := os.ReadFile(filepath.Join(first, psFilename))
	if !bytes.Equal(beforeBIR, afterBIR) || !bytes.Equal(beforePS, afterPS) {
		t.Fatal("failed transaction modified a project file")
	}
	secondBefore, _ := os.ReadFile(filepath.Join(second, birFilename))
	if !bytes.Equal(secondBefore, beforeBIR) {
		t.Fatal("unrelated project was modified")
	}

	outside := apiRequest(t, srv, http.MethodGet, "/api/model?dir="+filepath.Dir(root), "test-token-fixed", "", nil)
	defer outside.Body.Close()
	if outside.StatusCode != http.StatusBadRequest {
		t.Fatalf("outside-root dir status = %d, want 400", outside.StatusCode)
	}
}

func TestApplyBIRAndPSTransaction(t *testing.T) {
	first, second := testWorkspaces(t)
	_, srv := newTestServer(t, first, second)
	defer srv.Close()
	if err := os.WriteFile(filepath.Join(first, psFilename), []byte(`version: "0.1"
app: complaint
views:
  - id: customer.list.default
    entity: Customer
    kind: list
    columns:
      - { name: name, label: Name }
`), 0o644); err != nil {
		t.Fatal(err)
	}
	label := "HTTP Transaction Label"
	patches := []map[string]any{
		{"doc": "bir", "op": "set", "path": "/entities/0/label", "value": label},
		{"doc": "ps", "op": "set", "path": "/views/0/columns/0/label", "value": "Customer name"},
	}
	apply := apiRequest(t, srv, http.MethodPost, "/api/apply", "test-token-fixed", "test-csrf-fixed", map[string]any{
		"dir": first, "patches": patches,
	})
	defer apply.Body.Close()
	if apply.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(apply.Body)
		t.Fatalf("apply status %d: %s", apply.StatusCode, body)
	}
	response := decodeResponse(t, apply)
	if response["ok"] != true {
		t.Fatalf("apply response = %#v", response)
	}
	birBody, _ := os.ReadFile(filepath.Join(first, birFilename))
	psBody, _ := os.ReadFile(filepath.Join(first, psFilename))
	if !strings.Contains(string(birBody), label) {
		t.Fatalf("BIR was not published: %s", birBody)
	}
	if !strings.Contains(string(psBody), "Customer name") {
		t.Fatalf("PS was not published: %s", psBody)
	}
	secondBody, _ := os.ReadFile(filepath.Join(second, birFilename))
	if strings.Contains(string(secondBody), label) {
		t.Fatal("patch crossed into another project")
	}
	model := apiRequest(t, srv, http.MethodGet, "/api/model?dir="+first, "test-token-fixed", "", nil)
	defer model.Body.Close()
	if model.StatusCode != http.StatusOK {
		t.Fatalf("model status %d", model.StatusCode)
	}
	modelResponse := decodeResponse(t, model)
	docs, _ := modelResponse["documents"].(map[string]any)
	if _, ok := docs["bir"]; !ok {
		t.Fatal("model missing documents.bir")
	}
	if _, ok := docs["ps"]; !ok {
		t.Fatal("model missing documents.ps")
	}
}

func TestCompileAndStateEndpoints(t *testing.T) {
	first, second := testWorkspaces(t)
	s, srv := newTestServer(t, first, second)
	defer srv.Close()
	// Force the compile output into a temporary directory, never into input.
	s.previewRoot = filepath.Join(t.TempDir(), "previews")

	diagnostics := apiRequest(t, srv, http.MethodGet, "/api/diagnostics?dir="+first, "test-token-fixed", "", nil)
	diagnostics.Body.Close()
	if diagnostics.StatusCode != http.StatusOK {
		t.Fatalf("diagnostics status %d", diagnostics.StatusCode)
	}
	completeness := apiRequest(t, srv, http.MethodGet, "/api/completeness?dir="+first, "test-token-fixed", "", nil)
	completeness.Body.Close()
	if completeness.StatusCode != http.StatusOK {
		t.Fatalf("completeness status %d", completeness.StatusCode)
	}
	state := apiRequest(t, srv, http.MethodGet, "/api/compile-state?dir="+first, "test-token-fixed", "", nil)
	defer state.Body.Close()
	stateBody := decodeResponse(t, state)
	if stateBody["compile_state"] != "compilable" {
		t.Fatalf("compile state = %#v", stateBody)
	}

	compileResp := apiRequest(t, srv, http.MethodPost, "/api/compile", "test-token-fixed", "test-csrf-fixed", map[string]any{
		"dir": first, "preview": true,
	})
	defer compileResp.Body.Close()
	compiled := decodeResponse(t, compileResp)
	if compileResp.StatusCode != http.StatusOK {
		t.Fatalf("compile status %d: %#v", compileResp.StatusCode, compiled["message"])
	}
	if _, ok := compiled["artifacts"]; !ok {
		t.Fatal("compile response missing artifacts")
	}
	if _, ok := compiled["manifest_path"]; !ok {
		t.Fatal("compile response missing manifest_path")
	}
	outDir, _ := compiled["output_dir"].(string)
	if outDir == "" || strings.HasPrefix(outDir, first) || strings.HasPrefix(outDir, s.templatesDir) {
		t.Fatalf("unsafe output dir: %q", outDir)
	}
	if _, err := os.Stat(filepath.Join(outDir, compileManifestRel)); err != nil {
		t.Fatalf("compile manifest missing: %v", err)
	}
	// compile.Run's output staging must not delete the input project.
	if _, err := os.Stat(filepath.Join(first, birFilename)); err != nil {
		t.Fatalf("compile modified input: %v", err)
	}
	_ = compile.PipelineV2 // keep the compiler import tied to the endpoint contract
}

func TestBodyLimitAndJSONPointerAliases(t *testing.T) {
	first, second := testWorkspaces(t)
	_, srv := newTestServer(t, first, second)
	defer srv.Close()
	huge := strings.Repeat("x", maxJSONBodyBytes+1)
	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/apply", strings.NewReader(`{"dir":"`+first+`","yaml":"`+huge+`"}`))
	req.Header.Set(tokenHeader, "test-token-fixed")
	req.Header.Set(csrfHeader, "test-csrf-fixed")
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		t.Fatal("oversized JSON body was accepted")
	}

	// Legacy dotted/bracket path and delta.Patch compatibility.
	apply := apiRequest(t, srv, http.MethodPost, "/api/apply", "test-token-fixed", "test-csrf-fixed", map[string]any{
		"dir": first, "patches": []map[string]any{{
			"op": "set", "path": "entities[0].label", "value": "Pointer Alias",
		}},
	})
	defer apply.Body.Close()
	if apply.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(apply.Body)
		t.Fatalf("dotted path status %d: %s", apply.StatusCode, body)
	}
}
