package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/Alan/SoftwareCompiler/internal/bmedit/completeness"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/metamodel"
	"gopkg.in/yaml.v3"
)

// marshalMetamodel is the single compiler-truth export. INTEGRATION: the
// upgraded internal/metamodel keeps this exact signature.
func marshalMetamodel(registryDir string) ([]byte, error) {
	return metamodel.MarshalJSON(registryDir)
}

func decodeJSONBody(r *http.Request) (map[string]any, error) {
	out := map[string]any{}
	dec := json.NewDecoder(r.Body)
	dec.UseNumber()
	if err := dec.Decode(&out); err != nil {
		return nil, err
	}
	var extra any
	if err := dec.Decode(&extra); err == nil {
		return nil, fmt.Errorf("request body must contain exactly one JSON object")
	}
	return out, nil
}

func decodeTypedBody[T any](r *http.Request) (T, map[string]any, error) {
	var typed T
	var raw map[string]any
	body, err := readAllLimited(r)
	if err != nil {
		return typed, raw, err
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return typed, raw, err
	}
	if err := json.Unmarshal(body, &typed); err != nil {
		return typed, raw, err
	}
	return typed, raw, nil
}

func readAllLimited(r *http.Request) ([]byte, error) {
	var buf bytes.Buffer
	if _, err := buf.ReadFrom(r.Body); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-CSRF-Token", "")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *server) handleProjectsDispatch(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		s.handleProjectsCreate(w, r)
		return
	}
	s.handleProjectsList(w, r)
}

func (s *server) handleProjectsList(w http.ResponseWriter, r *http.Request) {
	projects, err := s.listProjects()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "projects", "message": err.Error()})
		return
	}
	current := s.currentProject()
	if dir := r.URL.Query().Get("dir"); dir != "" {
		if resolved, err := s.resolveProjectDir(projectSelector{Dir: dir}); err == nil {
			if info, err := inspectProject(resolved); err == nil {
				s.setCurrent(info.Dir)
				current = info
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"projects": projects, "project": current, "current_project": current})
}

func (s *server) handleProjectsCreate(w http.ResponseWriter, r *http.Request) {
	var req projectAction
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_json", "message": err.Error()})
		return
	}
	info, err := s.createProject(req)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "project_create_failed", "message": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"project": info, "ok": true})
}

func (s *server) handleModel(w http.ResponseWriter, r *http.Request) {
	dir, err := s.resolveProjectDir(projectSelectorFromAny(nil, r.URL.Query()))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_dir", "message": err.Error()})
		return
	}
	s.setCurrent(dir)
	writeJSON(w, http.StatusOK, s.modelResponse(dir))
}

func (s *server) modelResponse(dir string) map[string]any {
	result := s.validationForDir(dir)
	birRaw := readOptional(filepath.Join(dir, birFilename))
	psRaw := readOptional(filepath.Join(dir, psFilename))
	birTree := yamlToJSON(birRaw)
	psTree := yamlToJSON(psRaw)
	findings := []completeness.Finding{}
	if result.business != nil {
		findings = completeness.Analyze(result.business)
		if findings == nil {
			findings = []completeness.Finding{}
		}
	}
	diags := result.Diagnostics
	if diags == nil {
		diags = []diagnostic.Diagnostic{}
	}
	info, _ := inspectProject(dir)
	return map[string]any{
		"project":           info,
		"documents":         map[string]any{"bir": birTree, "ps": psTree},
		"yaml":              map[string]string{"bir": string(birRaw), "ps": string(psRaw)},
		"document":          birTree, // legacy clients
		"diagnostics":       diags,
		"check_diagnostics": diags,
		"completeness":      findings,
		"findings":          findings,
		"compile_state":     result.compileState(),
		"compilable":        result.Compilable,
		"validation":        result,
		"revision":          revisionFor(birRaw, psRaw),
	}
}

func readOptional(path string) []byte {
	body, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	return body
}

func yamlToJSON(raw []byte) any {
	if len(bytes.TrimSpace(raw)) == 0 {
		return map[string]any{}
	}
	var node yaml.Node
	if err := yaml.Unmarshal(raw, &node); err != nil {
		return map[string]any{}
	}
	return yamlNodeToJSON(&node)
}

func revisionFor(parts ...[]byte) string {
	h := sha256.New()
	for _, part := range parts {
		_, _ = h.Write([]byte{0})
		_, _ = h.Write(part)
	}
	return hex.EncodeToString(h.Sum(nil)[:12])
}

func (s *server) handleDiagnostics(w http.ResponseWriter, r *http.Request) {
	dir, err := s.resolveProjectDir(projectSelectorFromAny(nil, r.URL.Query()))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_dir", "message": err.Error()})
		return
	}
	result := s.validationForDir(dir)
	diags := nonNilDiagnostics(result.Diagnostics)
	writeJSON(w, http.StatusOK, map[string]any{
		"diagnostics": diags, "errors": result.Errors,
		"warnings": result.Warnings, "compile_state": result.compileState(),
		"compilable": result.Compilable,
	})
}

func (s *server) handleCompleteness(w http.ResponseWriter, r *http.Request) {
	dir, err := s.resolveProjectDir(projectSelectorFromAny(nil, r.URL.Query()))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_dir", "message": err.Error()})
		return
	}
	result := s.validationForDir(dir)
	findings := []completeness.Finding{}
	if result.business != nil {
		findings = completeness.Analyze(result.business)
		if findings == nil {
			findings = []completeness.Finding{}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"completeness": findings, "findings": findings,
		"diagnostics": nonNilDiagnostics(result.Diagnostics), "compile_state": result.compileState(),
	})
}

func (s *server) handleCompileState(w http.ResponseWriter, r *http.Request) {
	dir, err := s.resolveProjectDir(projectSelectorFromAny(nil, r.URL.Query()))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_dir", "message": err.Error()})
		return
	}
	result := s.validationForDir(dir)
	writeJSON(w, http.StatusOK, map[string]any{
		"compile_state": result.compileState(), "compilable": result.Compilable,
		"diagnostics": nonNilDiagnostics(result.Diagnostics), "errors": result.Errors, "warnings": result.Warnings,
	})
}

// nonNilDiagnostics keeps the JSON contract stable for clients: an empty
// result is [] and never null. The Vue client treats both the same, but a
// stable array shape makes the API easier to reason about and to test.
func nonNilDiagnostics(items []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	if items == nil {
		return []diagnostic.Diagnostic{}
	}
	return items
}
