package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/bmedit/delta"
	"gopkg.in/yaml.v3"
)

type applyBody struct {
	Project string          `json:"project"`
	Dir     string          `json:"dir"`
	Patches json.RawMessage `json:"patches"`
	// Legacy clients send one BIR-only patch in the request root.
	legacyPatch
}

type legacyPatch struct {
	Op             string          `json:"op"`
	Location       string          `json:"location"`
	Value          string          `json:"value"`
	EntityIndex    int             `json:"entity_index"`
	PatternIndex   int             `json:"pattern_index"`
	PatternName    string          `json:"pattern_name"`
	ParamKey       string          `json:"param_key"`
	ParamJSON      json.RawMessage `json:"param_json"`
	FieldIndex     int             `json:"field_index"`
	FieldName      string          `json:"field_name"`
	FieldType      string          `json:"field_type"`
	RelationIndex  int             `json:"relation_index"`
	RelationName   string          `json:"relation_name"`
	RelationType   string          `json:"relation_type"`
	RelationTarget string          `json:"relation_target"`
	AttrKey        string          `json:"attr_key"`
	AttrBool       bool            `json:"attr_bool"`
	EntityName     string          `json:"entity_name"`
	EntityLabel    string          `json:"entity_label"`
	YAML           string          `json:"yaml"`
}

func (s *server) handleApply(w http.ResponseWriter, r *http.Request) {
	body, err := readAllLimited(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_body", "message": err.Error()})
		return
	}
	var req applyBody
	if err := json.Unmarshal(body, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_json", "message": err.Error()})
		return
	}
	dir, err := s.resolveProjectDir(projectSelector{Project: req.Project, Dir: req.Dir})
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_dir", "message": err.Error()})
		return
	}
	patches, err := decodePatches(req)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_patches", "message": err.Error()})
		return
	}
	if len(patches) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "no_patches", "message": "patches is required"})
		return
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	staged, cleanup, err := s.stageProject(dir)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "staging", "message": err.Error()})
		return
	}
	defer cleanup()
	if err := applyPatchesToDir(staged, patches); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "patch_failed", "message": err.Error()})
		return
	}
	// One validation function decides whether BOTH documents may be published.
	result := validateStaged(staged)
	if !result.Compilable {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"ok": false, "error": "validation_failed", "message": result.message(),
			"diagnostics": result.Diagnostics, "compile_state": result.compileState(),
		})
		return
	}
	if err := publishDocumentPair(staged, dir); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "publish_failed", "message": err.Error()})
		return
	}
	s.setCurrent(dir)
	resp := s.modelResponse(dir)
	resp["ok"] = true
	writeJSON(w, http.StatusOK, resp)
}

func decodePatches(req applyBody) ([]documentPatch, error) {
	var patches []documentPatch
	if len(req.Patches) > 0 && string(req.Patches) != "null" {
		var raws []map[string]json.RawMessage
		if err := json.Unmarshal(req.Patches, &raws); err != nil {
			return nil, err
		}
		for _, raw := range raws {
			p, legacy, err := decodePatch(raw)
			if err != nil {
				return nil, err
			}
			if legacy != nil {
				return nil, fmt.Errorf("legacy patch must be the only patch and use delta compatibility call")
			}
			doc, err := canonicalDoc(p.Doc)
			if err != nil {
				return nil, err
			}
			p.Doc = doc
			patches = append(patches, p)
		}
		return patches, nil
	}
	// Legacy delta.Patch compatibility. It is BIR-only by definition.
	if req.Op == "" && req.Location == "" && req.YAML == "" {
		return nil, nil
	}
	if req.YAML != "" && req.Op == "" {
		return []documentPatch{{Doc: docBIR, Op: "set", Path: "/", Value: json.RawMessage(mustJSON(req.YAML))}}, nil
	}
	if isGenericOp(req.Op) {
		field := "path"
		if req.Location != "" {
			field = "location"
		}
		raw := map[string]json.RawMessage{
			"op":    json.RawMessage(mustJSON(req.Op)),
			field:   json.RawMessage(mustJSON(req.Location)),
			"value": json.RawMessage(mustJSON(req.Value)),
		}
		p, _, err := decodePatch(raw)
		if err != nil {
			return nil, err
		}
		p.Doc = docBIR
		return []documentPatch{p}, nil
	}
	legacy := delta.Patch{
		Op: req.Op, Location: req.Location, Value: req.Value,
		EntityIndex: req.EntityIndex, PatternIndex: req.PatternIndex,
		PatternName: req.PatternName, ParamKey: req.ParamKey, ParamJSON: req.ParamJSON,
		FieldIndex: req.FieldIndex, FieldName: req.FieldName, FieldType: req.FieldType,
		RelationIndex: req.RelationIndex, RelationName: req.RelationName,
		RelationType: req.RelationType, RelationTarget: req.RelationTarget,
		AttrKey: req.AttrKey, AttrBool: req.AttrBool,
		EntityName: req.EntityName, EntityLabel: req.EntityLabel,
	}
	return []documentPatch{{Doc: docBIR, Op: "legacy_delta", Value: json.RawMessage(mustJSON(legacy))}}, nil
}

func isGenericOp(op string) bool {
	switch strings.ToLower(op) {
	case "set", "replace", "update", "add", "append", "insert", "remove", "delete", "move", "rename_key", "rename", "patch_scalar":
		return true
	default:
		return false
	}
}

func decodePatch(raw map[string]json.RawMessage) (documentPatch, *delta.Patch, error) {
	var p documentPatch
	if v, ok := raw["doc"]; ok {
		_ = json.Unmarshal(v, &p.Doc)
	}
	if v, ok := raw["op"]; ok {
		_ = json.Unmarshal(v, &p.Op)
	}
	if v, ok := raw["path"]; ok {
		_ = json.Unmarshal(v, &p.Path)
	} else if v, ok := raw["location"]; ok {
		_ = json.Unmarshal(v, &p.Path)
	}
	if v, ok := raw["value"]; ok {
		p.Value = v
	}
	if v, ok := raw["index"]; ok {
		var index int
		if err := json.Unmarshal(v, &index); err == nil {
			p.Index = &index
		}
	}
	if v, ok := raw["key"]; ok {
		_ = json.Unmarshal(v, &p.Key)
	}
	if !isGenericOp(p.Op) && p.Op != "" {
		legacy := legacyDeltaFromRaw(raw)
		return p, &legacy, nil
	}
	return p, nil, nil
}

func legacyDeltaFromRaw(raw map[string]json.RawMessage) delta.Patch {
	var p delta.Patch
	body, _ := json.Marshal(raw)
	_ = json.Unmarshal(body, &p)
	return p
}

func mustJSON(v any) string {
	body, _ := json.Marshal(v)
	return string(body)
}

// stageProject copies only the two editable documents into a fresh staging
// directory. No template or input file is ever modified during validation.
func (s *server) stageProject(dir string) (string, func(), error) {
	tmp, err := os.MkdirTemp("", "bm-edit-transaction-")
	if err != nil {
		return "", nil, err
	}
	cleanup := func() { _ = os.RemoveAll(tmp) }
	for _, name := range []string{birFilename, psFilename} {
		body, err := os.ReadFile(filepath.Join(dir, name))
		if os.IsNotExist(err) {
			// A missing presentation.yaml is a legal BIR-only project. Writing
			// an empty file here would turn it into an invalid PS document and
			// make every legacy/apply request fail PRES-001.
			continue
		}
		if err != nil {
			cleanup()
			return "", nil, err
		}
		if err := os.WriteFile(filepath.Join(tmp, name), body, 0o644); err != nil {
			cleanup()
			return "", nil, err
		}
	}
	return tmp, cleanup, nil
}

func stagedDocumentDir() (string, func(), error) {
	tmp, err := os.MkdirTemp("", "bm-edit-document-")
	if err != nil {
		return "", nil, err
	}
	return tmp, func() { _ = os.RemoveAll(tmp) }, nil
}

func applyPatchesToDir(dir string, patches []documentPatch) error {
	trees := map[string]*yaml.Node{}
	raws := map[string][]byte{}
	present := map[string]bool{}
	originals := map[string]*scalarSnapshot{}
	for _, doc := range []string{docBIR, docPS} {
		raw, err := os.ReadFile(filepath.Join(dir, filenameForDoc(doc)))
		if err == nil {
			present[doc] = true
		} else if !os.IsNotExist(err) {
			return err
		}
		tree, err := loadTree(raw)
		if err != nil {
			return fmt.Errorf("%s: %w", filenameForDoc(doc), err)
		}
		trees[doc], raws[doc] = tree, raw
		if present[doc] {
			// Reference copy of every scalar, keyed by its position in the file
			// text. spliceScalars uses it to find the exact source span of a
			// scalar that a patch changed.
			originals[doc] = snapshotScalars(tree)
		}
	}
	// touch records the documents a patch actually hit: a document the request
	// never names must keep its exact bytes on disk.
	touch := map[string]bool{}
	noSplice := map[string]bool{}
	for _, p := range patches {
		doc, err := canonicalDoc(p.Doc)
		if err != nil {
			return err
		}
		touch[doc] = true
		if p.Op == "legacy_delta" {
			// The delta path re-serializes the document itself, so its output is
			// no longer the text the snapshot positions refer to.
			noSplice[doc] = true
			var legacy delta.Patch
			if err := json.Unmarshal(p.Value, &legacy); err != nil {
				return err
			}
			out, err := delta.ApplyAll(trees[doc], raws[doc], []delta.Patch{legacy})
			if err != nil {
				return err
			}
			raws[doc] = out
			reloaded, err := loadTree(out)
			if err != nil {
				return err
			}
			trees[doc] = reloaded
			continue
		}
		if err := applyPatch(trees[doc], p); err != nil {
			return fmt.Errorf("%s: %w", filenameForDoc(doc), err)
		}
	}
	for _, doc := range []string{docBIR, docPS} {
		if !touch[doc] {
			continue
		}
		out, err := marshalTree(trees[doc])
		if err != nil {
			return fmt.Errorf("%s: %w", filenameForDoc(doc), err)
		}
		if present[doc] && !noSplice[doc] {
			// Preferred path: when the only changes are scalar values that
			// already existed, patch the original text in place so the file
			// keeps its flow spacing, blank lines and comments.
			if inPlace, ok := spliceScalars(raws[doc], trees[doc], originals[doc]); ok {
				out = inPlace
			}
		}
		if present[doc] && bytes.Equal(out, raws[doc]) {
			continue
		}
		if err := os.WriteFile(filepath.Join(dir, filenameForDoc(doc)), out, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// publishDocumentPair writes BIR and PS through same-directory temp files,
// with backup/rollback. A validation failure never reaches this function.
func publishDocumentPair(staged, target string) error {
	var names []string
	for _, name := range []string{birFilename, psFilename} {
		if _, err := os.Stat(filepath.Join(staged, name)); err == nil {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		return fmt.Errorf("staged transaction contains no documents")
	}
	backups := map[string]string{}
	temp := map[string]string{}
	cleanup := func() {
		for _, name := range names {
			if temp[name] != "" {
				_ = os.Remove(temp[name])
			}
		}
	}
	for _, name := range names {
		body, err := os.ReadFile(filepath.Join(staged, name))
		if err != nil {
			cleanup()
			return err
		}
		f, err := os.CreateTemp(target, "."+name+".publish-*")
		if err != nil {
			cleanup()
			return err
		}
		tmp := f.Name()
		temp[name] = tmp
		if _, err := f.Write(body); err != nil {
			f.Close()
			cleanup()
			return err
		}
		if err := f.Close(); err != nil {
			cleanup()
			return err
		}
	}
	rollback := func() {
		for _, name := range names {
			if backups[name] != "" {
				_ = os.Rename(backups[name], filepath.Join(target, name))
			}
		}
	}
	for i, name := range names {
		dst := filepath.Join(target, name)
		if _, err := os.Lstat(dst); err == nil {
			backup := filepath.Join(target, fmt.Sprintf(".%s.backup-%d", name, i))
			_ = os.Remove(backup)
			if err := os.Rename(dst, backup); err != nil {
				cleanup()
				rollback()
				return err
			}
			backups[name] = backup
		}
		if err := os.Rename(temp[name], dst); err != nil {
			cleanup()
			rollback()
			return err
		}
		temp[name] = ""
	}
	for _, backup := range backups {
		if backup != "" {
			_ = os.Remove(backup)
		}
	}
	return nil
}
