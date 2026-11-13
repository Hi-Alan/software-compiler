package main

import (
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/Alan/SoftwareCompiler/internal/compile"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

type compileBody struct {
	Project string `json:"project"`
	Dir     string `json:"dir"`
	Preview bool   `json:"preview"`
}

func (s *server) handleCompile(w http.ResponseWriter, r *http.Request) {
	req, raw, err := decodeTypedBody[compileBody](r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_json", "message": err.Error()})
		return
	}
	dir, err := s.resolveProjectDir(projectSelector{Project: req.Project, Dir: req.Dir})
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_dir", "message": err.Error()})
		return
	}
	if value, ok := raw["preview"].(bool); ok {
		req.Preview = value
	} else {
		req.Preview = true
	}
	validation := s.validationForDir(dir)
	if !validation.Compilable {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"ok": false, "error": "validation_failed", "diagnostics": validation.Diagnostics,
			"compile_state": validation.compileState(), "message": validation.message(),
		})
		return
	}
	buildID := "build-" + revisionFor([]byte(dir),
		readOptional(filepath.Join(dir, birFilename)),
		readOptional(filepath.Join(dir, psFilename)))
	outDir := filepath.Join(s.previewRoot, buildID)
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "staging", "message": err.Error()})
		return
	}
	// A copy prevents compile.Run's staging/publish step from replacing the
	// input project directory or any template tree.
	input, cleanupInput, err := s.stageProject(dir)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "staging", "message": err.Error()})
		return
	}
	defer cleanupInput()
	result, compileErr := compile.Run(compile.Options{
		InputDir: input, OutputDir: outDir, TemplatesDir: s.templatesDir,
		BackendTarget: "gin", FrontendTarget: "vue-bm-editor", Pipeline: compile.PipelineV2,
	})
	// Every build keeps its own node_modules, so the preview root grows by tens
	// of megabytes per content change. Bound it here, where builds are created.
	prunePreviewRoot(s.previewRoot, outDir, previewKeep, time.Now())
	diags := validation.Diagnostics
	if result != nil {
		diags = append(diags, result.Diagnostics...)
	}
	state := "compilable"
	if compileErr != nil || diagnostic.HasErrors(diags) {
		state = "draft"
	}
	artifacts, manifest := compileArtifacts(outDir)
	response := map[string]any{
		"ok":            compileErr == nil,
		"artifacts":     artifacts,
		"files":         artifacts,
		"diagnostics":   diags,
		"compile_state": state,
		"output_dir":    outDir,
		"output":        outDir,
		"manifest":      manifest,
		"manifest_path": filepath.Join(outDir, compileManifestRel),
		"build_id":      buildID,
		"preview": map[string]any{
			"url":         previewPathPrefix + buildID + "/",
			"build_id":    buildID,
			"frontend":    "vue-bm-editor",
			"backend":     "gin",
			"output_dir":  outDir,
			"manifest":    manifest,
			"asset_count": len(artifacts),
			// A preview is bundled on first use, not here: npm ci + vite would
			// add seconds to every compile click, including the ones where the
			// user never opens the preview.
			"built":     previewBundleReady(outDir),
			"build_url": previewPathPrefix + buildID + "/",
		},
	}
	if compileErr != nil {
		response["error"] = "compile_failed"
		response["message"] = compileErr.Error()
		writeJSON(w, http.StatusBadRequest, response)
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func compileArtifacts(root string) ([]map[string]any, string) {
	manifest := filepath.Join(root, compileManifestRel)
	var out []map[string]any
	_ = filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() || entry.Name() == compileManifestRel {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		item := map[string]any{
			"path": rel, "name": rel, "title": rel, "mime": contentType(rel),
			"language": languageFor(rel),
		}
		if body, err := os.ReadFile(path); err == nil && isTextArtifact(rel) && len(body) < 512*1024 {
			item["content"] = string(body)
			item["text"] = string(body)
		}
		out = append(out, item)
		return nil
	})
	sort.Slice(out, func(i, j int) bool { return out[i]["path"].(string) < out[j]["path"].(string) })
	return out, manifest
}

func languageFor(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".go":
		return "go"
	case ".ts", ".tsx":
		return "typescript"
	case ".js", ".mjs":
		return "javascript"
	case ".vue":
		return "vue"
	case ".json":
		return "json"
	case ".yaml", ".yml":
		return "yaml"
	case ".html":
		return "html"
	case ".css":
		return "css"
	case ".sql":
		return "sql"
	default:
		return "text"
	}
}

func isTextArtifact(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".woff", ".woff2", ".ttf", ".eot", ".pdf":
		return false
	default:
		return true
	}
}
