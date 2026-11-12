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
				serveStaticBytes(w, r, "index.html", body)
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

func serveStaticBytes(w http.ResponseWriter, r *http.Request, name string, body []byte) {
	w.Header().Set("Content-Type", contentType(name))
	w.Header().Set("Content-Length", fmt.Sprint(len(body)))
	w.Header().Set("X-CSRF-Token", "")
	_, _ = w.Write(body)
}

func contentType(name string) string {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".html":
		return "text/html; charset=utf-8"
	case ".js", ".mjs":
		return "application/javascript; charset=utf-8"
	case ".css":
		return "text/css; charset=utf-8"
	case ".json":
		return "application/json; charset=utf-8"
	case ".svg":
		return "image/svg+xml"
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".woff2":
		return "font/woff2"
	default:
		return "application/octet-stream"
	}
}

func (s *server) handlePreview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed"})
		return
	}
	rel := strings.TrimPrefix(r.URL.Path, previewPathPrefix)
	if rel == "" || !safeRelativePath(rel) {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	parts := strings.SplitN(rel, "/", 2)
	buildID := parts[0]
	if !safeName(buildID) {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	base := filepath.Join(s.previewRoot, buildID, "frontend")
	target := base
	if len(parts) == 2 {
		target = filepath.Join(base, filepath.FromSlash(parts[1]))
	}
	resolved, err := filepath.EvalSymlinks(target)
	if err != nil {
		http.Error(w, "preview not found", http.StatusNotFound)
		return
	}
	baseResolved, err := filepath.EvalSymlinks(base)
	if err != nil || !withinRoot(resolved, baseResolved) {
		http.Error(w, "preview not found", http.StatusNotFound)
		return
	}
	info, err := os.Stat(resolved)
	if err != nil {
		http.Error(w, "preview not found", http.StatusNotFound)
		return
	}
	if info.IsDir() {
		resolved = filepath.Join(resolved, "index.html")
		if _, err := os.Stat(resolved); err != nil {
			http.Error(w, "preview not found", http.StatusNotFound)
			return
		}
	}
	http.ServeFile(w, r, resolved)
}
