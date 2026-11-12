package main

// Local adapter for internal/bmedit/project. The HTTP layer uses only
// projectInfo, listProjects, inspectProject, createProject, cloneProject and
// resolveProjectDir; the concurrent package's List/Create/Open/Clone/Resolve
// can replace them without changing any JSON shape.
// INTEGRATION: replace this file's implementation with project.Workspace{
// Roots:s.allowedDirs, TemplateDir:s.templateDir} methods when available.

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/Alan/SoftwareCompiler/internal/bmedit/pathguard"
	"gopkg.in/yaml.v3"
)

type projectInfo struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Title           string `json:"title,omitempty"`
	Dir             string `json:"dir"`
	Path            string `json:"path"`
	HasBIR          bool   `json:"has_bir"`
	HasPresentation bool   `json:"has_presentation"`
	UpdatedAt       string `json:"updated_at,omitempty"`
	Status          string `json:"status,omitempty"`
}

type projectSelector struct {
	ID      string
	Dir     string
	Project string
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func projectSelectorFromAny(body map[string]any, query map[string][]string) projectSelector {
	first := func(values []string) string {
		if len(values) > 0 {
			return values[0]
		}
		return ""
	}
	asString := func(v any) string {
		s, _ := v.(string)
		return s
	}
	return projectSelector{
		ID:      first(query["id"]),
		Dir:     first(query["dir"]),
		Project: firstNonEmpty(first(query["project"]), asString(body["project"])),
	}
}

func (s *server) resolveProjectDir(sel projectSelector) (string, error) {
	raw := strings.TrimSpace(sel.Dir)
	// A dir outside the roots is rejected even if a project id is supplied.
	if raw == "" && sel.Project != "" {
		if candidate, err := s.projectByID(sel.Project); err == nil {
			raw = candidate.Dir
		}
	}
	if raw == "" && sel.ID != "" {
		if candidate, err := s.projectByID(sel.ID); err == nil {
			raw = candidate.Dir
		}
	}
	if raw == "" {
		raw = s.defaultDir
	}
	// pathguard resolves symlinks for both the requested dir and every root.
	dir, err := pathguard.ValidateModelDir(raw, s.allowedDirs)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		return "", fmt.Errorf("project directory is not accessible")
	}
	return dir, nil
}

func (s *server) projectByID(id string) (projectInfo, error) {
	projects, err := s.listProjects()
	if err != nil {
		return projectInfo{}, err
	}
	for _, p := range projects {
		if p.ID == id || p.Name == id || p.Dir == id || p.Path == id {
			return p, nil
		}
	}
	return projectInfo{}, fmt.Errorf("project %q not found", id)
}

func (s *server) listProjects() ([]projectInfo, error) {
	seen := map[string]bool{}
	var out []projectInfo
	for _, root := range s.allowedDirs {
		if root == "" {
			continue
		}
		resolved, err := pathguard.ValidateModelDir(root, nil)
		if err != nil {
			continue
		}
		entries, err := os.ReadDir(resolved)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
				continue
			}
			candidate := filepath.Join(resolved, entry.Name())
			if _, err := pathguard.ValidateModelDir(candidate, s.allowedDirs); err != nil {
				continue
			}
			info, err := inspectProject(candidate)
			if err != nil || seen[info.Dir] {
				continue
			}
			seen[info.Dir] = true
			out = append(out, info)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func inspectProject(dir string) (projectInfo, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return projectInfo{}, err
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return projectInfo{}, err
	}
	stat, err := os.Stat(resolved)
	if err != nil || !stat.IsDir() {
		return projectInfo{}, fmt.Errorf("not a directory")
	}
	birPath := filepath.Join(resolved, birFilename)
	psPath := filepath.Join(resolved, psFilename)
	_, birErr := os.Stat(birPath)
	_, psErr := os.Stat(psPath)
	title := ""
	name := filepath.Base(resolved)
	if raw, err := os.ReadFile(birPath); err == nil {
		tree, err := loadTree(raw)
		if err == nil {
			root := rootNode(tree)
			if app, ok := lookupMapValue(root, "app"); ok {
				if value, ok := lookupMapValue(app, "name"); ok {
					title = yamlScalarString(value)
				}
				if value, ok := lookupMapValue(app, "title"); ok {
					title = yamlScalarString(value)
				}
			}
		}
	}
	if title == "" {
		title = name
	}
	sum := sha256.Sum256([]byte(resolved))
	return projectInfo{
		ID: hex.EncodeToString(sum[:8]), Name: name, Title: title,
		Dir: resolved, Path: resolved,
		HasBIR: birErr == nil, HasPresentation: psErr == nil,
		UpdatedAt: stat.ModTime().UTC().Format(time.RFC3339),
		Status:    map[bool]string{true: "ready", false: "draft"}[birErr == nil],
	}, nil
}

type projectAction struct {
	Action   string `json:"action"`
	Name     string `json:"name"`
	Path     string `json:"path,omitempty"`
	Dir      string `json:"dir,omitempty"`
	Template string `json:"template,omitempty"`
	Source   string `json:"source,omitempty"`
	Project  string `json:"project,omitempty"`
}

// createProject stages both files in a temporary sibling directory, validates
// the pair, then publishes the directory with one atomic rename. A duplicate
// or a traversal name never reaches the filesystem.
func (s *server) createProject(req projectAction) (projectInfo, error) {
	if req.Action == "clone" {
		return s.cloneProject(req)
	}
	if req.Action != "" && req.Action != "create" {
		return projectInfo{}, fmt.Errorf("unsupported action %q", req.Action)
	}
	name := strings.TrimSpace(req.Name)
	if !safeName(name) {
		return projectInfo{}, fmt.Errorf("invalid project name %q", name)
	}
	parent := strings.TrimSpace(req.Path)
	if parent == "" {
		parent = strings.TrimSpace(req.Dir)
	}
	if parent == "" {
		if len(s.allowedDirs) > 0 {
			parent = s.allowedDirs[0]
		} else {
			parent = "."
		}
	}
	parentAbs, err := pathguard.ValidateModelDir(parent, s.allowedDirs)
	if err != nil {
		return projectInfo{}, fmt.Errorf("project parent outside allowed roots: %w", err)
	}
	target := filepath.Join(parentAbs, name)
	if _, err := os.Lstat(target); err == nil {
		return projectInfo{}, fmt.Errorf("project %q already exists", name)
	} else if !os.IsNotExist(err) {
		return projectInfo{}, err
	}
	bir, ps, err := s.projectTemplate(req.Template)
	if err != nil {
		return projectInfo{}, err
	}
	bir = injectAppName(bir, name)
	if len(ps) != 0 {
		ps = injectPSApp(ps, name)
	}
	staging, err := os.MkdirTemp(parentAbs, "."+name+".staging-")
	if err != nil {
		return projectInfo{}, err
	}
	defer os.RemoveAll(staging)
	if err := os.WriteFile(filepath.Join(staging, birFilename), bir, 0o644); err != nil {
		return projectInfo{}, err
	}
	if err := os.WriteFile(filepath.Join(staging, psFilename), ps, 0o644); err != nil {
		return projectInfo{}, err
	}
	if result := validateStaged(staging); !result.Compilable {
		return projectInfo{}, fmt.Errorf("template failed validation: %s", result.message())
	}
	if err := os.Rename(staging, target); err != nil {
		return projectInfo{}, err
	}
	info, err := inspectProject(target)
	if err != nil {
		return projectInfo{}, err
	}
	s.setCurrent(info.Dir)
	return info, nil
}

func (s *server) cloneProject(req projectAction) (projectInfo, error) {
	source, err := s.projectByID(strings.TrimSpace(req.Source))
	if err != nil {
		return projectInfo{}, fmt.Errorf("clone source: %w", err)
	}
	if _, err := pathguard.ValidateModelDir(source.Dir, s.allowedDirs); err != nil {
		return projectInfo{}, err
	}
	name := strings.TrimSpace(req.Name)
	if !safeName(name) {
		return projectInfo{}, fmt.Errorf("invalid project name %q", name)
	}
	parent := strings.TrimSpace(req.Path)
	if parent == "" {
		parent = strings.TrimSpace(req.Dir)
	}
	if parent == "" {
		parent = filepath.Dir(source.Dir)
	}
	parentAbs, err := pathguard.ValidateModelDir(parent, s.allowedDirs)
	if err != nil {
		return projectInfo{}, err
	}
	target := filepath.Join(parentAbs, name)
	if _, err := os.Lstat(target); err == nil {
		return projectInfo{}, fmt.Errorf("project %q already exists", name)
	} else if !os.IsNotExist(err) {
		return projectInfo{}, err
	}
	staging, err := os.MkdirTemp(parentAbs, "."+name+".staging-")
	if err != nil {
		return projectInfo{}, err
	}
	defer os.RemoveAll(staging)
	for _, name := range []string{birFilename, psFilename} {
		body, err := os.ReadFile(filepath.Join(source.Dir, name))
		if os.IsNotExist(err) {
			body = []byte{}
		} else if err != nil {
			return projectInfo{}, err
		}
		if err := os.WriteFile(filepath.Join(staging, name), body, 0o644); err != nil {
			return projectInfo{}, err
		}
	}
	if result := validateStaged(staging); !result.Compilable {
		return projectInfo{}, fmt.Errorf("clone failed validation: %s", result.message())
	}
	if err := os.Rename(staging, target); err != nil {
		return projectInfo{}, err
	}
	info, err := inspectProject(target)
	if err != nil {
		return projectInfo{}, err
	}
	s.setCurrent(info.Dir)
	return info, nil
}

func (s *server) projectTemplate(name string) ([]byte, []byte, error) {
	dir := strings.TrimSpace(name)
	switch dir {
	case "", "default", "starter":
		dir = s.templateDir
	case "blank":
		return defaultProjectBIR(), defaultProjectPS(), nil
	}
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(s.repoRoot, dir)
	}
	// A named template is resolved inside the configured template directory;
	// an absolute path is only accepted when it is still under a project root
	// or the configured template directory.
	if _, err := pathguard.ValidateModelDir(dir, append([]string{s.templateDir}, s.allowedDirs...)); err != nil {
		return nil, nil, fmt.Errorf("template outside allowed roots: %w", err)
	}
	bir, err := os.ReadFile(filepath.Join(dir, birFilename))
	if err == nil {
		ps, psErr := os.ReadFile(filepath.Join(dir, psFilename))
		if psErr != nil && !os.IsNotExist(psErr) {
			return nil, nil, psErr
		}
		return bir, ps, nil
	}
	if !os.IsNotExist(err) {
		return nil, nil, err
	}
	return defaultProjectBIR(), defaultProjectPS(), nil
}

func defaultProjectBIR() []byte {
	return []byte(`version: "0.2"
app:
  name: new-project
  title: New Project
entities:
  - name: Item
    label: Item
    fields:
      - { name: name, type: string, required: true, label: Name }
    patterns: [crud]
`)
}

func defaultProjectPS() []byte {
	return []byte(`version: "0.1"
app: new-project
views:
  - id: item.list.default
    entity: Item
    kind: list
    columns:
      - { name: name, label: Name }
  - id: item.form.default
    entity: Item
    kind: form
    mode: edit
    fields: [name]
`)
}

func injectAppName(raw []byte, name string) []byte {
	tree, err := loadTree(raw)
	if err != nil {
		return raw
	}
	root := rootNode(tree)
	var app *yaml.Node
	if value, ok := lookupMapValue(root, "app"); ok && value.Kind == yaml.MappingNode {
		app = value
	} else {
		app = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		_ = setMapValue(root, "app", app)
	}
	_ = setMapValue(app, "name", scalarNode(appIdentifier(name)))
	_ = setMapValue(app, "title", scalarNode(name))
	out, err := marshalTree(tree)
	if err != nil {
		return raw
	}
	return out
}

func injectPSApp(raw []byte, name string) []byte {
	tree, err := loadTree(raw)
	if err != nil {
		return raw
	}
	_ = setMapValue(rootNode(tree), "app", scalarNode(appIdentifier(name)))
	out, err := marshalTree(tree)
	if err != nil {
		return raw
	}
	return out
}

// appIdentifier converts a human project name to the BIR app.name grammar:
// lowercase snake_case starting with a letter. A dashed project name remains a
// directory name; the application identifier is a separate, valid spelling.
func appIdentifier(name string) string {
	var b strings.Builder
	lastUnderscore := false
	for _, r := range strings.ToLower(name) {
		switch {
		case r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
			b.WriteRune(r)
			lastUnderscore = false
		case !lastUnderscore:
			b.WriteByte('_')
			lastUnderscore = true
		}
	}
	out := strings.Trim(b.String(), "_")
	if out == "" {
		return "project"
	}
	if out[0] >= '0' && out[0] <= '9' {
		return "p_" + out
	}
	return out
}

func safeName(name string) bool {
	if name == "" || name == "." || name == ".." || len(name) > 80 {
		return false
	}
	if filepath.IsAbs(name) || strings.ContainsAny(name, `/\`) || strings.Contains(name, "..") {
		return false
	}
	for _, r := range name {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' {
			continue
		}
		return false
	}
	return true
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.CreateTemp(filepath.Dir(dst), ".bm-copy-*")
	if err != nil {
		return err
	}
	name := out.Name()
	defer os.Remove(name)
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	return os.Rename(name, dst)
}
