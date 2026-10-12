package render

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// OverlayRegistry maps semantic keys (actions, field types, constraints, …)
// to fragment overlay paths relative to an overlays directory.
// Extension = add a .jet file and a registry.yaml entry; Go stays stable.
type OverlayRegistry struct {
	Dir string

	// kinds holds named lookup tables from registry.yaml (actions, columns, …).
	kinds map[string]map[string]string

	// ActionMethods maps IR actions to target-dialect method names (e.g. create→store).
	ActionMethods map[string]string

	// Once lists the output paths this target seeds and then never rewrites,
	// relative to the target's output directory. They are declared here so the
	// output manifest can mark ownership without the Go render path having to
	// know which files a developer is allowed to edit.
	Once []string
}

type overlayRegistryFile struct {
	Version       int               `yaml:"version"`
	Actions       map[string]string `yaml:"actions"`
	ActionMethods map[string]string `yaml:"action_methods"`
	Columns       map[string]string `yaml:"columns"`
	Constraints   map[string]string `yaml:"constraints"`
	Widgets       map[string]string `yaml:"widgets"`
	FieldInit     map[string]string `yaml:"field_init"`
	FieldSetup    map[string]string `yaml:"field_setup"`
	FieldMount    map[string]string `yaml:"field_mount"`
	Once          []string          `yaml:"once"`
}

// LoadOverlayRegistry reads overlaysDir/registry.yaml.
func LoadOverlayRegistry(overlaysDir string) (*OverlayRegistry, error) {
	path := filepath.Join(overlaysDir, "registry.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("scc overlay: read %s: %w", path, err)
	}
	var file overlayRegistryFile
	if err := yaml.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("scc overlay: parse %s: %w", path, err)
	}

	kinds := map[string]map[string]string{}
	add := func(kind string, m map[string]string) {
		if len(m) == 0 {
			return
		}
		cp := make(map[string]string, len(m))
		for k, v := range m {
			cp[k] = v
		}
		kinds[kind] = cp
	}
	add("actions", file.Actions)
	add("columns", file.Columns)
	add("constraints", file.Constraints)
	add("widgets", file.Widgets)
	add("field_init", file.FieldInit)
	add("field_setup", file.FieldSetup)
	add("field_mount", file.FieldMount)

	once, err := normalizeOncePaths(file.Once, path)
	if err != nil {
		return nil, err
	}

	return &OverlayRegistry{
		Dir:           overlaysDir,
		kinds:         kinds,
		ActionMethods: file.ActionMethods,
		Once:          once,
	}, nil
}

// NormalizeOutputPath validates one declared output path and returns it
// cleaned. A path that escapes the output directory, or that is absolute,
// would let a target's declaration reach outside the tree the manifest
// describes — and the manifest is what the publish step trusts, so an
// out-of-tree path would be carried over and never cleared.
//
// It is the single implementation of that rule: the v1 registry's `once`
// entries normalize through NormalizeOncePaths below, and the v2 target's
// expanded slot paths (internal/render/v2 Target.Slot) call this directly.
// Both pipelines reject the same inputs, so the v2 format cannot become a
// way around a guard v1 already has.
//
// source names where the declaration was written; it appears in the error so
// a failure points at the file to edit.
func NormalizeOutputPath(raw, source string) (string, error) {
	p := strings.TrimSpace(filepath.ToSlash(raw))
	if p == "" {
		return "", fmt.Errorf("scc overlay: %s: output path is empty", source)
	}
	if strings.HasPrefix(p, "/") {
		return "", fmt.Errorf("scc overlay: %s: output path %q must be relative to the output directory",
			source, raw)
	}
	clean := path.Clean(p)
	if clean == ".." || strings.HasPrefix(clean, "../") {
		return "", fmt.Errorf("scc overlay: %s: output path %q escapes the output directory",
			source, raw)
	}
	return clean, nil
}

func normalizeOncePaths(paths []string, registryPath string) ([]string, error) {
	if len(paths) == 0 {
		return nil, nil
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(paths))
	for _, raw := range paths {
		clean, err := NormalizeOutputPath(raw, registryPath)
		if err != nil {
			return nil, err
		}
		if seen[clean] {
			continue
		}
		seen[clean] = true
		out = append(out, clean)
	}
	sort.Strings(out)
	return out, nil
}

// KnownKeys returns sorted keys registered under kind.
func (r *OverlayRegistry) KnownKeys(kind string) []string {
	m := r.kinds[kind]
	if len(m) == 0 {
		return nil
	}
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// Resolve looks up kind.key in the registry and verifies the fragment file exists.
// Returns the template name relative to overlays root (slash-separated).
func (r *OverlayRegistry) Resolve(kind, key string) (string, error) {
	table, ok := r.kinds[kind]
	if !ok || len(table) == 0 {
		return "", fmt.Errorf(
			"scc overlay: %s.%s: kind %q is not defined in %s",
			kind, key, kind, r.registryPath(),
		)
	}
	rel, ok := table[key]
	if !ok {
		known := r.KnownKeys(kind)
		return "", fmt.Errorf(
			"scc overlay: %s.%s: not registered in %s; add a %s.%s entry or use: %s",
			kind, key, r.registryPath(), kind, key, strings.Join(known, ", "),
		)
	}
	abs := filepath.Join(r.Dir, filepath.FromSlash(rel))
	if _, err := os.Stat(abs); err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf(
				"scc overlay: %s.%s: registered as %q but file missing under %s",
				kind, key, rel, r.Dir,
			)
		}
		return "", fmt.Errorf("scc overlay: %s.%s: stat %s: %w", kind, key, abs, err)
	}
	return filepath.ToSlash(rel), nil
}

// Preflight validates that every key under kind resolves to an existing fragment.
// Errors are joined so callers can fix multiple problems in one pass.
func (r *OverlayRegistry) Preflight(kind string, keys []string) error {
	var errs []string
	seen := map[string]bool{}
	for _, key := range keys {
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		if _, err := r.Resolve(kind, key); err != nil {
			errs = append(errs, err.Error())
		}
	}
	if len(errs) == 0 {
		return nil
	}
	return fmt.Errorf("%s", strings.Join(errs, "\n"))
}

// MapActionMethods maps IR actions to target method names via action_methods.
// Missing alias falls back to the IR action name itself (after ensuring the action is registered).
func (r *OverlayRegistry) MapActionMethods(actions []string) ([]string, error) {
	if err := r.Preflight("actions", actions); err != nil {
		return nil, err
	}
	out := make([]string, 0, len(actions))
	for _, a := range actions {
		if m, ok := r.ActionMethods[a]; ok && m != "" {
			out = append(out, m)
		} else {
			out = append(out, a)
		}
	}
	return out, nil
}

func (r *OverlayRegistry) registryPath() string {
	return filepath.Join(r.Dir, "registry.yaml")
}
