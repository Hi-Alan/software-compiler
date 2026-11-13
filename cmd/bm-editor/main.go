package main

import (
	"crypto/rand"
	"embed"
	"encoding/hex"
	"flag"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Both embeds point at files this package owns. The dist directory carries a
// committed fallback/login shell, so `go build` never requires a generated
// Vue bundle to exist. A real build replaces editor/dist through
// `scc compile-editor-ui`; there is no silent fallback to the legacy app.js.
//
//go:embed editor
var editorEmbed embed.FS

const (
	tokenHeader        = "X-BM-Editor-Token"
	csrfHeader         = "X-CSRF-Token"
	legacyCSRFHeader   = "X-BM-Editor-CSRF"
	sessionCookie      = "bm_editor_session"
	csrfCookie         = "bm_editor_csrf"
	cspPolicy          = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self' data:; connect-src 'self'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'; object-src 'none'"
	maxJSONBodyBytes   = 4 << 20 // 4 MiB
	loginPath          = "/login"
	loginScriptPath    = "/login.js"
	previewPathPrefix  = "/preview/"
	compileOutputRoot  = ".bm-editor-builds"
	compileManifestRel = ".scc-manifest.json"
)

// server owns the HTTP state. The zero value is useful in tests; newServer
// fills in the secrets and the deterministic roots.
type server struct {
	token        string
	csrfToken    string
	defaultDir   string
	registryDir  string
	templatesDir string
	allowedDirs  []string
	templateDir  string
	repoRoot     string
	previewRoot  string
	capabilities map[string]any
	// previewBuild turns one generated frontend tree into a runnable bundle.
	// It runs on first preview request, not on compile, so a compile click
	// stays fast. Tests replace it with a stub.
	previewBuild func(frontendDir string) error

	mu      sync.Mutex
	current string
	// writeMu serializes the validate-then-publish transaction. current is
	// guarded by mu; writeMu guards the two-file on-disk state.
	writeMu sync.Mutex
}

func main() {
	addr := flag.String("addr", "127.0.0.1:8765", "listen address")
	dir := flag.String("dir", "examples/crm", "default Business IR directory")
	reg := flag.String("registry", "patterns/registry", "pattern registry directory")
	templates := flag.String("templates", "templates", "compiler target templates directory")
	allowed := flag.String("allowed-dirs", "examples", "semicolon-separated roots for project directories")
	projectTemplate := flag.String("template-dir", "examples/bm-editor-ui", "new-project template directory")
	flag.Parse()

	root, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "resolve working directory: %v\n", err)
		os.Exit(1)
	}
	s := newServer(serverConfig{
		Token:        mustToken(),
		DefaultDir:   *dir,
		RegistryDir:  *reg,
		TemplatesDir: *templates,
		AllowedDirs:  splitRoots(*allowed),
		TemplateDir:  *projectTemplate,
		RepoRoot:     root,
	})
	if err := s.normalizeRoots(); err != nil {
		fmt.Fprintf(os.Stderr, "server roots: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("bm-editor listening on http://%s  login: http://%s/login?token=%s\n", *addr, *addr, s.token)
	if err := http.ListenAndServe(*addr, newMux(s)); err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
}

type serverConfig struct {
	Token        string
	CSRF         string
	DefaultDir   string
	RegistryDir  string
	TemplatesDir string
	AllowedDirs  []string
	TemplateDir  string
	RepoRoot     string
	PreviewRoot  string
}

func newServer(cfg serverConfig) *server {
	csrf := cfg.CSRF
	if csrf == "" {
		csrf = mustToken()
	}
	preview := cfg.PreviewRoot
	if preview == "" {
		preview = filepath.Join(os.TempDir(), "bm-editor-previews")
	}
	if cfg.TemplatesDir == "" {
		cfg.TemplatesDir = "templates"
	}
	if cfg.RegistryDir == "" {
		cfg.RegistryDir = "patterns/registry"
	}
	if cfg.TemplateDir == "" {
		cfg.TemplateDir = "examples/bm-editor-ui"
	}
	return &server{
		token:        cfg.Token,
		csrfToken:    csrf,
		defaultDir:   cfg.DefaultDir,
		registryDir:  cfg.RegistryDir,
		templatesDir: cfg.TemplatesDir,
		allowedDirs:  cfg.AllowedDirs,
		templateDir:  cfg.TemplateDir,
		repoRoot:     cfg.RepoRoot,
		previewRoot:  preview,
		previewBuild: buildPreviewBundle,
		current:      cfg.DefaultDir,
		capabilities: map[string]any{
			"api_version":          "1",
			"bootstrap":            true,
			"projects":             true,
			"create_project":       true,
			"clone_project":        true,
			"multi_document_apply": true,
			"bir_and_ps":           true,
			"compile":              true,
			"compile_backend":      "gin",
			"compile_frontend":     "vue-bm-editor",
			"diagnostics":          true,
			"completeness":         true,
			"compile_state":        true,
			"preview":              true,
			"auth":                 "token-header+csrf-header",
			"logout":               true,
			"patch_path_syntax":    []string{"json-pointer", "dotted-bracket"},
			"patch_ops":            []string{"set", "add", "remove", "move", "rename_key", "append", "insert"},
			"atomic_publish":       true,
		},
	}
}

func splitRoots(raw string) []string {
	var out []string
	for _, part := range strings.Split(raw, ";") {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

// normalizeRoots makes relative test/runtime roots absolute. It does not
// weaken the white list: pathguard still resolves symlinks on every request.
func (s *server) normalizeRoots() error {
	abs := func(value string) (string, error) {
		if value == "" {
			return "", nil
		}
		if !filepath.IsAbs(value) {
			value = filepath.Join(s.repoRoot, value)
		}
		return filepath.Abs(value)
	}
	var err error
	if s.repoRoot == "" {
		s.repoRoot, err = os.Getwd()
		if err != nil {
			return err
		}
	}
	s.repoRoot, err = abs(s.repoRoot)
	if err != nil {
		return err
	}
	if s.defaultDir, err = abs(s.defaultDir); err != nil {
		return err
	}
	if s.registryDir, err = abs(s.registryDir); err != nil {
		return err
	}
	if s.templatesDir, err = abs(s.templatesDir); err != nil {
		return err
	}
	if s.templateDir, err = abs(s.templateDir); err != nil {
		return err
	}
	if s.previewRoot, err = abs(s.previewRoot); err != nil {
		return err
	}
	for i, root := range s.allowedDirs {
		if s.allowedDirs[i], err = abs(root); err != nil {
			return err
		}
	}
	if len(s.allowedDirs) == 0 && s.defaultDir != "" {
		s.allowedDirs = []string{filepath.Dir(s.defaultDir)}
	}
	s.current = s.defaultDir
	return nil
}

// newMux is the complete routing table. Tests use it directly rather than
// duplicating route registration.
func newMux(s *server) http.Handler {
	mux := http.NewServeMux()
	api := func(path string, method string, h http.HandlerFunc) {
		mux.HandleFunc(path, s.apiHandler(method, h))
	}
	api("/api/bootstrap", http.MethodGet, s.handleBootstrap)
	api("/api/projects", "", s.handleProjectsDispatch)
	api("/api/model", http.MethodGet, s.handleModel)
	api("/api/apply", http.MethodPost, s.handleApply)
	api("/api/compile", http.MethodPost, s.handleCompile)
	api("/api/diagnostics", http.MethodGet, s.handleDiagnostics)
	api("/api/completeness", http.MethodGet, s.handleCompleteness)
	api("/api/compile-state", http.MethodGet, s.handleCompileState)
	api("/api/logout", http.MethodPost, s.handleLogout)
	// Compatibility aliases for old clients. They use the same validation,
	// authentication and transaction gates as their canonical endpoints.
	api("/api/metamodel", http.MethodGet, s.handleLegacyMetamodel)
	api("/api/check", http.MethodPost, s.handleLegacyCheck)
	api("/api/save", http.MethodPost, s.handleApply)

	mux.HandleFunc(loginPath, s.handleLogin)
	mux.HandleFunc(loginScriptPath, s.handleLoginScript)
	mux.HandleFunc(previewPathPrefix, s.handlePreview)
	mux.HandleFunc("/healthz", s.handleHealth)
	mux.HandleFunc("/", s.handleStatic)
	return s.securityHeaders(mux)
}

func (s *server) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", cspPolicy)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

func (s *server) apiHandler(method string, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.authorized(r) {
			// One sentence the UI can show verbatim. It names the fix instead of
			// listing the three checks the server happened to run.
			writeJSON(w, http.StatusUnauthorized, map[string]any{
				"error":   "unauthorized",
				"message": "登录已失效或 token 不正确，请重新登录（/login）。Unauthorized: sign in again at /login.",
				"hint":    "send X-BM-Editor-Token, or open /login?token=<startup token>",
			})
			return
		}
		if method == "" {
			if r.Method != http.MethodGet && r.Method != http.MethodPost {
				w.Header().Set("Allow", "GET, POST")
				writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed", "message": r.Method + " not allowed"})
				return
			}
		} else if r.Method != method {
			w.Header().Set("Allow", method)
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed", "message": r.Method + " not allowed"})
			return
		}
		if r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodPatch || r.Method == http.MethodDelete {
			r.Body = http.MaxBytesReader(w, r.Body, maxJSONBodyBytes)
		}
		h(w, r)
	}
}

// authorized performs one gate: a constant-time token comparison, a loopback
// Origin/Referer check, and a CSRF check on unsafe methods. Query-string
// tokens are never accepted for API requests.
func (s *server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "service": "bm-editor"})
}

// /login?token=... is a one-time unauthenticated entry point. It never echoes
// the token into HTML. The external login.js stores it in sessionStorage and
// removes it from history; the CSP forbids inline scripts.
func mustToken() string {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b[:])
}

// writeFileAtomic writes one file through a same-directory temp file. The
// two-document transaction uses publishDocumentPair instead.
func writeFileAtomic(path string, body []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".bm-edit-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer func() {
		if tmpPath != "" {
			_ = tmp.Close()
			_ = os.Remove(tmpPath)
		}
	}()
	if err := tmp.Chmod(0o644); err != nil {
		return err
	}
	if _, err := tmp.Write(body); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return err
	}
	tmpPath = ""
	return nil
}
