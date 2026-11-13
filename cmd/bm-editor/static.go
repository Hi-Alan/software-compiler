package main

import (
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

func (s *server) handleStatic(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed"})
		return
	}
	clean := path.Clean("/" + r.URL.Path)
	if strings.Contains(clean, "..") {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	// Unknown API routes are a real 404. Without this, the SPA fallback below
	// answered mistyped API calls with 200 text/html, which hides client bugs.
	if strings.HasPrefix(clean, "/api/") || clean == "/api" {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "not_found", "message": "no such API endpoint: " + clean})
		return
	}
	rel := strings.TrimPrefix(clean, "/")
	if rel == "" {
		rel = "index.html"
	}
	if rel == "app.js" || rel == "widget-map.json" {
		// Explicit refusal: the legacy UI is not a runtime fallback.
		http.Error(w, "legacy UI disabled; run scc compile-editor-ui", http.StatusGone)
		return
	}
	root, rootErr := fs.Sub(editorEmbed, "editor/dist")
	if rootErr == nil {
		if body, ok, err := readEmbedded(root, rel); err == nil && ok {
			serveStaticBytes(w, r, rel, body)
			return
		}
		// A dist built by Vite uses hashed asset paths. Unknown non-asset paths
		// resolve to the SPA index; missing assets are a real 404, never legacy UI.
		if rel != "index.html" && !strings.HasPrefix(rel, "assets/") {
			if body, ok, err := readEmbedded(root, "index.html"); err == nil && ok {
				// The bundle is built with base "./" so it also runs under
				// /preview/<id>/. At the server root that makes a deep link such
				// as /projects/crm resolve ./assets/... against /projects/, which
				// returns the shell instead of the bundle. Pin the base to "/".
				serveStaticBytes(w, r, "index.html", withBaseHref(body))
				return
			}
		}
	}
	fallback, err := fs.Sub(editorEmbed, "editor")
	if err == nil {
		if body, ok, err := readEmbedded(fallback, rel); err == nil && ok {
			serveStaticBytes(w, r, rel, body)
			return
		}
	}
	http.Error(w, "UI bundle missing; run scc compile-editor-ui", http.StatusNotFound)
}

func readEmbedded(root fs.FS, name string) ([]byte, bool, error) {
	f, err := root.Open(name)
	if err != nil {
		return nil, false, nil
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || info.IsDir() {
		return nil, false, err
	}
	body, err := io.ReadAll(f)
	if err != nil {
		return nil, false, err
	}
	return body, true, nil
}

// withBaseHref pins relative asset URLs to the server root. It is a no-op for a
// document that already declares a base or has no head.
func withBaseHref(body []byte) []byte {
	const base = "<base href=\"/\" />"
	lower := strings.ToLower(string(body))
	if strings.Contains(lower, "<base ") {
		return body
	}
	at := strings.Index(lower, "<head>")
	if at < 0 {
		return body
	}
	cut := at + len("<head>")
	out := make([]byte, 0, len(body)+len(base))
	out = append(out, body[:cut]...)
	out = append(out, base...)
	out = append(out, body[cut:]...)
	return out
}

func serveStaticBytes(w http.ResponseWriter, r *http.Request, name string, body []byte) {
	w.Header().Set("Content-Type", contentType(name))
	w.Header().Set("Content-Length", fmt.Sprint(len(body)))
	// No CSRF header here on purpose: the shell is served before authentication,
	// so it must not carry a token. The SPA reads one from /api/bootstrap.
	_, _ = w.Write(body)
}

// contentType maps the extensions the editor bundle, the generated preview
// bundle and the artifact browser actually serve. Anything else falls back to
// octet-stream on purpose.
func contentType(name string) string {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".html":
		return "text/html; charset=utf-8"
	case ".js", ".mjs", ".cjs":
		return "application/javascript; charset=utf-8"
	case ".css":
		return "text/css; charset=utf-8"
	case ".json", ".map", ".webmanifest":
		return "application/json; charset=utf-8"
	case ".svg":
		return "image/svg+xml"
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	case ".ico":
		return "image/x-icon"
	case ".woff2":
		return "font/woff2"
	case ".woff":
		return "font/woff"
	case ".ttf":
		return "font/ttf"
	case ".txt", ".md", ".yaml", ".yml":
		return "text/plain; charset=utf-8"
	case ".ts", ".tsx", ".mts", ".vue":
		// Source files are shown, never executed as modules: a .ts body is not
		// valid JavaScript, so it must not be served as application/javascript.
		return "text/plain; charset=utf-8"
	default:
		return "application/octet-stream"
	}
}

// handlePreview serves one compile output. The build directory holds generated
// sources; a runnable app only exists once Vite produced frontend/dist, so that
// directory wins whenever it is present.
func (s *server) handlePreview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed"})
		return
	}
	rel := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, previewPathPrefix), "/")
	if rel == "" || !safeRelativePath(rel) {
		http.Error(w, "preview not found", http.StatusNotFound)
		return
	}
	parts := strings.SplitN(rel, "/", 2)
	buildID := parts[0]
	if !safeName(buildID) {
		http.Error(w, "preview not found", http.StatusNotFound)
		return
	}
	rest := ""
	if len(parts) == 2 {
		rest = parts[1]
	}
	buildDir, ok := s.previewBuildDir(buildID)
	if !ok {
		http.Error(w, "preview not found", http.StatusNotFound)
		return
	}
	frontend := filepath.Join(buildDir, "frontend")
	if info, err := os.Stat(frontend); err != nil || !info.IsDir() {
		http.Error(w, "preview not found", http.StatusNotFound)
		return
	}
	root := filepath.Join(frontend, "dist")
	if !previewBundleReady(buildDir) {
		// The generated shell references /src/main.ts and is only usable behind
		// a Vite dev server. Build the bundle on first preview request so the
		// compile click itself stays fast, and explain a failure instead of
		// serving a page that renders blank.
		if err := s.buildPreview(frontend); err != nil {
			writePreviewNotBuilt(w, buildID, err.Error())
			return
		}
	}
	if rest == "" {
		// Mark the build as in use: the preview root is pruned by access time, so
		// opening a preview must be visible even when nothing was recompiled.
		now := time.Now()
		_ = os.Chtimes(buildDir, now, now)
	}
	served, ok := resolvePreviewFile(root, rest)
	if !ok {
		http.Error(w, "preview not found", http.StatusNotFound)
		return
	}
	body, err := os.ReadFile(served)
	if err != nil {
		http.Error(w, "preview not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", contentType(served))
	w.Header().Set("Content-Length", fmt.Sprint(len(body)))
	_, _ = w.Write(body)
}

// previewBuildDir resolves one build id inside previewRoot and rejects anything
// that escapes it after symlink resolution.
func (s *server) previewBuildDir(buildID string) (string, bool) {
	buildDir, err := filepath.EvalSymlinks(filepath.Join(s.previewRoot, buildID))
	if err != nil {
		return "", false
	}
	rootAbs, err := filepath.EvalSymlinks(s.previewRoot)
	if err != nil || !withinRoot(buildDir, rootAbs) {
		return "", false
	}
	if info, err := os.Stat(buildDir); err != nil || !info.IsDir() {
		return "", false
	}
	return buildDir, true
}

// resolvePreviewFile maps one request path to a file. Directory requests and
// client-side routes fall back to index.html; a missing asset stays a 404.
func resolvePreviewFile(root, rest string) (string, bool) {
	if rest != "" {
		resolved, err := filepath.EvalSymlinks(filepath.Join(root, filepath.FromSlash(rest)))
		if err == nil && withinRoot(resolved, root) {
			if info, statErr := os.Stat(resolved); statErr == nil && !info.IsDir() {
				return resolved, true
			}
		}
		if strings.HasPrefix(rest, "assets/") {
			// A hashed asset that is gone must not degrade into HTML: the
			// browser would try to parse the shell as JavaScript.
			return "", false
		}
	}
	index, err := filepath.EvalSymlinks(filepath.Join(root, "index.html"))
	if err != nil || !withinRoot(index, root) {
		return "", false
	}
	if info, err := os.Stat(index); err != nil || info.IsDir() {
		return "", false
	}
	return index, true
}
