package main

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"

	"github.com/Alan/SoftwareCompiler/internal/metamodel"
)

func (s *server) handleBootstrap(w http.ResponseWriter, r *http.Request) {
	meta, err := metamodelForBootstrap(s.registryDir)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "metamodel", "message": err.Error()})
		return
	}
	projects, err := s.listProjects()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "projects", "message": err.Error()})
		return
	}
	current := s.currentProject()
	state := s.validationForDir(current.Dir).compileState()
	writeJSON(w, http.StatusOK, map[string]any{
		"metamodel":       meta,
		"projects":        projects,
		"project":         current,
		"current_project": current,
		"compile_state":   state,
		"validation":      state,
		"capabilities":    s.capabilities,
		"csrf":            map[string]string{"header": csrfHeader, "token": s.csrfToken, "cookie": csrfCookie},
		"csrf_header":     csrfHeader,
		"csrf_token":      s.csrfToken,
		"token_header":    tokenHeader,
	})
}

// metamodelForBootstrap is the single conversion point between the compiler's
// stable JSON export and the frontend's document-schema shape. INTEGRATION:
// internal/bmedit/metavalidate / internal/metamodel's richer schema export can
// replace this adapter without changing the HTTP response shape.
func metamodelForBootstrap(registryDir string) (map[string]any, error) {
	body, err := marshalMetamodel(registryDir)
	if err != nil {
		return nil, err
	}
	var raw map[string]any
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, err
	}
	var documents []map[string]any
	schemas := map[string]any{}
	for _, descriptor := range metamodel.DocumentSchemas() {
		documents = append(documents, map[string]any{
			"id": descriptor.ID, "label": descriptor.Label, "schema": descriptor.Schema,
		})
		schemas[descriptor.ID] = descriptor.Schema
	}
	vocabularies := map[string]any{}
	for _, key := range []string{"field_types", "relation_types", "strengths", "on_delete", "bir_versions", "pattern_names", "patterns", "codes", "interact_kinds", "interaction_relations", "layout", "layout_assets", "interact_assets", "pattern_categories", "poea_family_map", "kernel"} {
		if value, ok := raw[key]; ok {
			vocabularies[key] = value
		}
	}
	out := map[string]any{
		"schema_version": firstString(raw["schema_version"]),
		"documents":      documents,
		"schemas":        schemas,
		"vocabularies":   vocabularies,
	}
	// Preserve the compiler's own fields too: the UI can consume either the
	// normalized document schemas or the raw metamodel export.
	for k, v := range raw {
		if _, exists := out[k]; !exists {
			out[k] = v
		}
	}
	return out, nil
}

func firstString(v any) string {
	s, _ := v.(string)
	return s
}

func (s *server) handleLegacyMetamodel(w http.ResponseWriter, r *http.Request) {
	body, err := marshalMetamodel(s.registryDir)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "metamodel", "message": err.Error()})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(body)
}

func (s *server) handleLegacyCheck(w http.ResponseWriter, r *http.Request) {
	body, err := decodeJSONBody(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_json", "message": err.Error()})
		return
	}
	dir, err := s.resolveProjectDir(projectSelectorFromAny(body, r.URL.Query()))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_dir", "message": err.Error()})
		return
	}
	if yaml, ok := body["yaml"].(string); ok && yaml != "" {
		tmp, cleanup, err := stagedDocumentDir()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "staging", "message": err.Error()})
			return
		}
		defer cleanup()
		if err := os.WriteFile(filepath.Join(tmp, birFilename), []byte(yaml), 0o644); err == nil {
			result := validateStaged(tmp)
			writeJSON(w, http.StatusOK, map[string]any{"diagnostics": result.Diagnostics, "error": result.message()})
			return
		}
	}
	result := validateDir(dir)
	writeJSON(w, http.StatusOK, map[string]any{"diagnostics": result.Diagnostics, "error": result.message()})
}
