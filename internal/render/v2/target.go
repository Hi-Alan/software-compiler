// Package v2 is the S3b v2 rendering pipeline: it turns the v2 Target IR
// (internal/tir2) into files, driven by a target description (target.v2.yaml)
// plus an overlay registry (overlays/registry.yaml).
//
// The split is the sc-mini design re-grounded on the parent project (D-target,
// D-engine): a *target* is data — vocabulary tables, output paths, templates —
// and the pipeline that walks the IR is Go. The target decides where files go
// and which templates render them; it cannot change what the IR means. The
// generic driver (everything but php.go) names no target and no language: a
// reader asking "where does PHP come from" ends up in
// templates/laravel.v2/, which is the only thing that can answer it.
//
// Two spellings live in Go, and only two:
//
//   - the vocabulary lookups in this file, which resolve a declared type
//     against a target's table — the table is data, the lookup is the same
//     for every target;
//   - the literal escapers php.go and js.go, the language modules, registered
//     in the report as the package's lexical boundary: a lexical helper that
//     escapes an IR-carried string for safe embedding inside a string
//     literal of the language it names.
//
// Everything this package loads is validated at load time: an overlay whose
// template is missing, a slot that is not declared, or a declared type that is
// missing from a vocabulary table fails the build rather than silently
// emitting nothing.
package v2

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"gopkg.in/yaml.v3"
)

type NumericDesc struct {
	Rounding string `yaml:"rounding"`
}

// Target kinds.
const (
	KindBackend  = "backend"
	KindFrontend = "frontend"
)

// manifestName is the target manifest file name inside a *.v2 directory.
//
// It deliberately differs from the v1 "target.yaml": the v1 target discovery
// (internal/render/pipeline) scans every templates/<dir>/target.yaml and
// parses it strictly, so a v2-shaped manifest under the v1 name would fail
// every v1 build. Naming it target.v2.yaml keeps the two discoveries separate
// (task S3b: v1/v2 分开发现与注册) without touching the frozen v1 code. The
// S3d cutover renames the directory and the manifest together.
const manifestName = "target.v2.yaml"

// Target is a loaded v2 target manifest.
type Target struct {
	// Name is the target ID. It comes from the manifest, never from the
	// directory name, so a target directory can be renamed without changing
	// what callers ask for.
	Name string `yaml:"name"`
	Kind string `yaml:"kind"`
	// Driver marks the render recipe. "generic" is the only live value; the
	// driver itself takes no target names.
	Driver string `yaml:"driver"`
	// Root is the output subtree this target owns (backend/ or frontend/), so
	// a backend and a frontend target can share one output tree.
	Root     string `yaml:"root"`
	Skeleton string `yaml:"skeleton"`
	Overlays string `yaml:"overlays"`

	// Language and Storage are the target's own vocabulary: how its language
	// and storage engine spell a declared type. The IR carries the declared
	// type and never the spelling. A type missing from either table is a
	// build failure, not a silent empty string.
	Language LanguageDesc `yaml:"language"`
	Storage  StorageDesc  `yaml:"storage"`
	Numeric  NumericDesc  `yaml:"numeric,omitempty"`

	// Pagination is the request-envelope vocabulary of the list action: the
	// query keys the target reads and the caps it applies when the IR does
	// not declare its own. Declared here because the wire key names are HTTP
	// lexicon (tir2.Endpoint.Pagination carries only the caps).
	Pagination PaginationDesc `yaml:"pagination"`

	// Paths maps an output slot to a path template, rendered against the
	// render context.
	Paths map[string]string `yaml:"paths"`

	dir string
}

// LanguageDesc is the vocabulary of a target's language.
type LanguageDesc struct {
	// Types maps a declared IR type to the type literal the language spells
	// it with. The consumed use is the model cast spelling; declaring every
	// stored type here is the coverage contract, checked at render time.
	Types map[string]string `yaml:"types"`
}

// StorageDesc is the vocabulary of the storage engine behind a target.
type StorageDesc struct {
	// ColumnTypes maps a declared IR type to the engine's column type. The
	// table is the closed set of types this target can store; a field whose
	// type is absent fails the build (the migration fragments that spell the
	// fluent DDL live in the overlay registry, where the column shape —
	// enum values, foreign keys — is decided).
	ColumnTypes map[string]string `yaml:"column_types"`
}

// PaginationDesc is the list-request envelope vocabulary.
type PaginationDesc struct {
	SizeKey     string `yaml:"size_key"`
	DefaultSize int64  `yaml:"default_size"`
	MaxSize     int64  `yaml:"max_size"`
	// PageKey is the page-number query key the target's client sends when
	// its list requests carry an explicit page number (the server side reads
	// its framework's own page parameter). Declared only by targets whose
	// list requests send one; empty = the target sends none.
	PageKey string `yaml:"page_key,omitempty"`
}

// LoadTarget reads the v2 target manifest from a target directory.
func LoadTarget(dir string) (*Target, error) {
	path := filepath.Join(dir, manifestName)
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	var t Target
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(&t); err != nil {
		return nil, fmt.Errorf("decode %s: %w", path, err)
	}
	if t.Name == "" {
		return nil, fmt.Errorf("%s: name is required (the target ID comes from the manifest, not the directory)", path)
	}
	if t.Kind != KindBackend && t.Kind != KindFrontend {
		return nil, fmt.Errorf("%s: kind %q is not one of backend|frontend", path, t.Kind)
	}
	if t.Root == "" {
		return nil, fmt.Errorf("%s: root is required (backend/ or frontend/ subtree)", path)
	}
	if t.Skeleton == "" {
		t.Skeleton = "skeleton"
	}
	if t.Overlays == "" {
		t.Overlays = "overlays"
	}
	t.dir = dir
	return &t, nil
}

// Dir returns the directory the target was loaded from.
func (t *Target) Dir() string { return t.dir }

// SkeletonDir returns the resolved skeleton path.
func (t *Target) SkeletonDir() string { return filepath.Join(t.dir, t.Skeleton) }

// OverlaysDir returns the resolved overlays path.
func (t *Target) OverlaysDir() string { return filepath.Join(t.dir, t.Overlays) }

// HasSlot reports whether a slot is declared.
func (t *Target) HasSlot(name string) bool {
	_, ok := t.Paths[name]
	return ok
}

// Slot renders a declared output slot path against ctx, prefixed with the
// target's output root.
func (t *Target) Slot(name string, ctx any) (string, error) {
	raw, ok := t.Paths[name]
	if !ok {
		return "", fmt.Errorf("target %s declares no path for slot %q (declared: %s)",
			t.Name, name, strings.Join(t.slotNames(), ", "))
	}
	tpl, err := template.New("slot:" + name).Option("missingkey=error").Parse(raw)
	if err != nil {
		return "", fmt.Errorf("target %s slot %q: %w", t.Name, name, err)
	}
	var buf bytes.Buffer
	if err := tpl.Execute(&buf, ctx); err != nil {
		return "", fmt.Errorf("target %s slot %q: %w", t.Name, name, err)
	}
	out := buf.String()
	if t.Root != "" {
		out = filepath.Join(t.Root, out)
	}
	return filepath.ToSlash(out), nil
}

func (t *Target) slotNames() []string {
	out := make([]string, 0, len(t.Paths))
	for k := range t.Paths {
		out = append(out, k)
	}
	return out
}

// TypeOf renders a declared type the way the target language spells it.
// A missing entry is a build failure, never an empty string.
func (t *Target) TypeOf(declaredType string) (string, error) {
	return t.lookup("language.types", t.Language.Types, declaredType)
}

// ColumnType renders a declared type the way the storage engine spells it.
func (t *Target) ColumnType(declaredType string) (string, error) {
	return t.lookup("storage.column_types", t.Storage.ColumnTypes, declaredType)
}

// lookup resolves one entry of a target's declared vocabulary. A missing entry
// means the target cannot express something the specification asked for: a
// silently absent column type produces an artifact that is wrong in a way
// nothing checks, so it fails here instead.
func (t *Target) lookup(what string, table map[string]string, key string) (string, error) {
	v, ok := table[key]
	if !ok || v == "" {
		return "", fmt.Errorf("target %s declares no %s entry for %q", t.Name, what, key)
	}
	return v, nil
}
