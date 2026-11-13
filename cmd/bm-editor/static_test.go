package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func newPreviewServer(t *testing.T) (*server, *httptest.Server) {
	t.Helper()
	root := repoRoot(t)
	s := newServer(serverConfig{
		Token: "test-token-fixed", CSRF: "test-csrf-fixed",
		DefaultDir:   filepath.Join(root, "examples", "lookup-demo"),
		RegistryDir:  filepath.Join(root, "patterns", "registry"),
		TemplatesDir: filepath.Join(root, "templates"),
		AllowedDirs:  []string{filepath.Join(root, "examples")},
		TemplateDir:  filepath.Join(root, "examples", "bm-editor-ui"),
		RepoRoot:     root,
		PreviewRoot:  t.TempDir(),
	})
	return s, httptest.NewServer(newMux(s))
}

func stagePreviewBuild(t *testing.T, root, buildID string, withDist bool) string {
	t.Helper()
	frontend := filepath.Join(root, buildID, "frontend")
	if err := os.MkdirAll(filepath.Join(frontend, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	shell := "<!doctype html><script type=module src=/src/main.ts></script>"
	if err := os.WriteFile(filepath.Join(frontend, "index.html"), []byte(shell), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(frontend, "src", "main.ts"), []byte("import { createApp } from vue;"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !withDist {
		return frontend
	}
	dist := filepath.Join(frontend, "dist")
	if err := os.MkdirAll(filepath.Join(dist, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	built := "<!doctype html><div id=app></div><script type=module src=./assets/index-abc.js></script>"
	if err := os.WriteFile(filepath.Join(dist, "index.html"), []byte(built), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dist, "assets", "index-abc.js"), []byte("console.log(1)"), 0o644); err != nil {
		t.Fatal(err)
	}
	return frontend
}

func get(t *testing.T, srv *httptest.Server, path string, headers map[string]string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, srv.URL+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

// The trailing-slash form is the URL the compile response hands to the client.
func TestPreviewServesTrailingSlashForm(t *testing.T) {
	s, srv := newPreviewServer(t)
	defer srv.Close()
	stagePreviewBuild(t, s.previewRoot, "build-hash-1", true)

	for _, path := range []string{"/preview/build-hash-1/", "/preview/build-hash-1"} {
		resp := get(t, srv, path, nil)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("%s status = %d, want 200", path, resp.StatusCode)
		}
		if got := resp.Header.Get("Content-Type"); !strings.HasPrefix(got, "text/html") {
			t.Fatalf("%s content-type = %q", path, got)
		}
		resp.Body.Close()
	}
}

// A built bundle must win over the dev-shaped sources sitting next to it.
func TestPreviewPrefersBuiltDist(t *testing.T) {
	s, srv := newPreviewServer(t)
	defer srv.Close()
	stagePreviewBuild(t, s.previewRoot, "build-hash-2", true)

	body := doGet(t, srv, "/preview/build-hash-2/")
	if !strings.Contains(body, "id=app") {
		t.Fatalf("served the dev shell, not the built bundle: %q", body)
	}
}

func doGet(t *testing.T, srv *httptest.Server, path string) string {
	t.Helper()
	resp := get(t, srv, path, nil)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("%s status = %d, want 200", path, resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

func TestPreviewServesAssetsAndSPARoutes(t *testing.T) {
	s, srv := newPreviewServer(t)
	defer srv.Close()
	stagePreviewBuild(t, s.previewRoot, "build-hash-3", true)

	asset := get(t, srv, "/preview/build-hash-3/assets/index-abc.js", nil)
	if asset.StatusCode != http.StatusOK {
		t.Fatalf("asset status = %d", asset.StatusCode)
	}
	if got := asset.Header.Get("Content-Type"); !strings.HasPrefix(got, "application/javascript") {
		t.Fatalf("asset content-type = %q", got)
	}
	asset.Body.Close()

	// A client-side route must resolve to the SPA shell, not to a 404.
	route := get(t, srv, "/preview/build-hash-3/projects", nil)
	if route.StatusCode != http.StatusOK {
		t.Fatalf("route status = %d", route.StatusCode)
	}
	route.Body.Close()

	// A missing hashed asset is a real 404: serving index.html would make the
	// browser parse HTML as JavaScript.
	missing := get(t, srv, "/preview/build-hash-3/assets/index-nope.js", nil)
	if missing.StatusCode != http.StatusNotFound {
		t.Fatalf("missing asset status = %d, want 404", missing.StatusCode)
	}
	missing.Body.Close()
}

func TestPreviewRejectsTraversalAndUnknownBuilds(t *testing.T) {
	s, srv := newPreviewServer(t)
	defer srv.Close()
	stagePreviewBuild(t, s.previewRoot, "build-hash-4", true)
	if err := os.WriteFile(filepath.Join(s.previewRoot, "secret.txt"), []byte("top secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{
		"/preview/build-hash-4/../secret.txt",
		"/preview/",
		"/preview",
		"/preview/build-missing/",
	} {
		resp := get(t, srv, path, nil)
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("%s status = %d, want 404", path, resp.StatusCode)
		}
		resp.Body.Close()
	}
}

// An unbuilt build is bundled on first preview request; the served page is the
// bundle, never the dev shell that references /src/main.ts.
func TestPreviewBuildsBundleOnFirstRequest(t *testing.T) {
	s, srv := newPreviewServer(t)
	defer srv.Close()
	frontend := stagePreviewBuild(t, s.previewRoot, "build-hash-5", false)

	built := 0
	gotDir := ""
	s.previewBuild = func(dir string) error {
		built++
		gotDir = dir
		dist := filepath.Join(dir, "dist", "assets")
		if err := os.MkdirAll(dist, 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, "dist", "index.html"), []byte("<div id=app>built</div>"), 0o644); err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dist, "index.js"), []byte("console.log(1)"), 0o644)
	}

	if body := doGet(t, srv, "/preview/build-hash-5/"); !strings.Contains(body, "built") {
		t.Fatalf("served the dev shell, not the bundle: %q", body)
	}
	if built != 1 {
		t.Fatalf("builder ran %d times, want 1", built)
	}
	// previewRoot is symlink-resolved (macOS /var -> /private/var).
	if want, _ := filepath.EvalSymlinks(frontend); gotDir != want {
		t.Fatalf("builder received %q, want %q", gotDir, want)
	}
	// The second request must reuse the bundle instead of rebuilding it.
	_ = doGet(t, srv, "/preview/build-hash-5/")
	if built != 1 {
		t.Fatalf("builder ran %d times after reuse, want 1", built)
	}
}

// A build failure must be explained, not turned into a blank page.
func TestPreviewExplainsBuildFailure(t *testing.T) {
	s, srv := newPreviewServer(t)
	defer srv.Close()
	stagePreviewBuild(t, s.previewRoot, "build-hash-6", false)
	s.previewBuild = func(string) error { return errors.New("npm ci failed") }

	resp := get(t, srv, "/preview/build-hash-6/", nil)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "npm ci failed") {
		t.Fatalf("failure reason missing: %q", string(body))
	}
}

// Compile must stay fast: it reports whether a bundle exists, it does not build.
func TestCompileDoesNotBuildPreview(t *testing.T) {
	first, second := testWorkspaces(t)
	s, srv := newTestServer(t, first, second)
	defer srv.Close()
	s.previewBuild = func(string) error {
		t.Fatal("compile must not build the preview bundle")
		return nil
	}

	resp := apiRequest(t, srv, http.MethodPost, "/api/compile", "test-token-fixed", "test-csrf-fixed", map[string]any{
		"dir": first, "preview": true,
	})
	defer resp.Body.Close()
	body := decodeResponse(t, resp)
	preview, _ := body["preview"].(map[string]any)
	if preview["built"] != false {
		t.Fatalf("preview.built = %#v, want false for a fresh build", preview["built"])
	}
	if url, _ := preview["build_url"].(string); !strings.HasPrefix(url, "/preview/") {
		t.Fatalf("preview.build_url = %q", url)
	}
}

func TestContentTypeSeparatesSourcesFromModules(t *testing.T) {
	cases := map[string]string{
		"index.html":       "text/html",
		"index-abc.js":     "application/javascript",
		"index-abc.mjs":    "application/javascript",
		"index-abc.css":    "text/css",
		"main.ts":          "text/plain",
		"App.vue":          "text/plain",
		"index.js.map":     "application/json",
		"favicon.ico":      "image/x-icon",
		"font.woff2":       "font/woff2",
		"business.ir.yaml": "text/plain",
		"unknown.bin":      "application/octet-stream",
	}
	for name, want := range cases {
		if got := contentType(name); !strings.HasPrefix(got, want) {
			t.Fatalf("contentType(%q) = %q, want prefix %q", name, got, want)
		}
	}
}

// The SPA fallback must not swallow a mistyped API call.
func TestUnknownAPIRouteIsNotTheSPA(t *testing.T) {
	_, srv := newPreviewServer(t)
	defer srv.Close()
	resp := get(t, srv, "/api/nope", nil)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", resp.StatusCode)
	}
	if got := resp.Header.Get("Content-Type"); !strings.HasPrefix(got, "application/json") {
		t.Fatalf("content-type = %q", got)
	}
	var payload map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("body is not JSON: %v", err)
	}
}

// A deep link must still boot: base "./" would resolve ./assets against the
// deep directory, so the SPA shell is served with the base pinned to "/".
func TestDeepLinkServesPinnedBase(t *testing.T) {
	_, srv := newPreviewServer(t)
	defer srv.Close()
	resp := get(t, srv, "/projects/crm", nil)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), `<base href="/" />`) {
		t.Fatalf("deep link is missing the pinned base: %q", string(body))
	}
}

func TestWithBaseHrefLeavesExistingBaseAlone(t *testing.T) {
	in := []byte(`<html><head><base href="/x/" /></head></html>`)
	if got := withBaseHref(in); string(got) != string(in) {
		t.Fatalf("withBaseHref rewrote a declared base: %q", string(got))
	}
	if got := withBaseHref([]byte("plain")); string(got) != "plain" {
		t.Fatalf("withBaseHref changed a non-HTML body: %q", string(got))
	}
}

func TestLogoutExpiresServerSession(t *testing.T) {
	first, second := testWorkspaces(t)
	_, srv := newTestServer(t, first, second)
	defer srv.Close()

	resp := apiRequest(t, srv, http.MethodPost, "/api/logout", "test-token-fixed", "test-csrf-fixed", nil)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	cleared := map[string]bool{}
	for _, cookie := range resp.Cookies() {
		if cookie.Name == sessionCookie || cookie.Name == csrfCookie {
			if cookie.MaxAge < 0 || cookie.Value == "" {
				cleared[cookie.Name] = true
			}
		}
	}
	if !cleared[sessionCookie] || !cleared[csrfCookie] {
		t.Fatalf("cookies not cleared: %#v", resp.Cookies())
	}
	// Logout requires the same gate as every other mutating endpoint.
	unauthorized := apiRequest(t, srv, http.MethodPost, "/api/logout", "", "", nil)
	defer unauthorized.Body.Close()
	if unauthorized.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauthenticated logout status = %d", unauthorized.StatusCode)
	}
}

func TestLoginRejectsBadTokenWithLocalizedPage(t *testing.T) {
	_, srv := newPreviewServer(t)
	defer srv.Close()

	page := get(t, srv, "/login?token=wrong", map[string]string{"Accept": "text/html"})
	defer page.Body.Close()
	if page.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d", page.StatusCode)
	}
	if got := page.Header.Get("Content-Type"); !strings.HasPrefix(got, "text/html") {
		t.Fatalf("content-type = %q", got)
	}

	api := get(t, srv, "/login?token=wrong", map[string]string{"Accept": "application/json"})
	defer api.Body.Close()
	if api.StatusCode != http.StatusUnauthorized {
		t.Fatalf("api status = %d", api.StatusCode)
	}
	if got := api.Header.Get("Content-Type"); !strings.HasPrefix(got, "application/json") {
		t.Fatalf("api content-type = %q", got)
	}
}

func TestLoginGrantsSessionAndCSRFCookie(t *testing.T) {
	_, srv := newPreviewServer(t)
	defer srv.Close()
	resp := get(t, srv, "/login?token=test-token-fixed", nil)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	names := map[string]bool{}
	for _, cookie := range resp.Cookies() {
		names[cookie.Name] = true
	}
	if !names[sessionCookie] || !names[csrfCookie] {
		t.Fatalf("missing session cookies: %#v", resp.Cookies())
	}
}
