package pipeline

import (
	"fmt"
	"path"
	"path/filepath"
	"sort"

	"github.com/Alan/SoftwareCompiler/internal/render"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// backendRenderer renders via a loaded target manifest.
type backendRenderer struct {
	name          string
	templatesRoot string
}

func (r backendRenderer) Name() string { return r.name }

func (r backendRenderer) Render(ir *tir.BackendIR, outDir, templatesRoot string) error {
	root := templatesRoot
	if root == "" {
		root = r.templatesRoot
	}
	m, err := loadManifestByName(root, KindBackend, r.name)
	if err != nil {
		return err
	}
	return RunBackend(m, ir, outDir)
}

// frontendRenderer renders via a loaded target manifest.
type frontendRenderer struct {
	name          string
	templatesRoot string
}

func (r frontendRenderer) Name() string { return r.name }

func (r frontendRenderer) Render(ir *tir.FrontendIR, outDir, templatesRoot string) error {
	root := templatesRoot
	if root == "" {
		root = r.templatesRoot
	}
	m, err := loadManifestByName(root, KindFrontend, r.name)
	if err != nil {
		return err
	}
	return RunFrontend(m, ir, outDir)
}

func loadManifestByName(templatesRoot string, kind Kind, name string) (*Manifest, error) {
	entries, err := discoverManifests(templatesRoot)
	if err != nil {
		return nil, err
	}
	for _, m := range entries {
		if m.Name == name && m.Kind == kind {
			return m, nil
		}
	}
	return nil, fmt.Errorf("target manifest not found: %s (%s)", name, kind)
}

// RegisterManifest registers renderers for one target manifest.
func RegisterManifest(m *Manifest, templatesRoot string) {
	switch m.Kind {
	case KindBackend:
		render.RegisterBackend(backendRenderer{name: m.Name, templatesRoot: templatesRoot})
	case KindFrontend:
		render.RegisterFrontend(frontendRenderer{name: m.Name, templatesRoot: templatesRoot})
	}
}

// OnceOutputsForTarget returns the developer-owned output paths a target
// declares in its overlay registry, prefixed with the subdirectory the target
// renders into ("backend" or "frontend").
//
// The prefix is what lets the output manifest speak one language: the records
// are keyed by paths under the output root, while a target's registry declares
// them relative to that target's own output directory.
//
// A target whose registry declares nothing yields an empty set, which is the
// case for every target today — the declarations arrive with the features that
// need them (S5's Laravel service implementation being the first).
func OnceOutputsForTarget(templatesRoot, name string, kind Kind) ([]string, error) {
	m, err := loadManifestByName(templatesRoot, kind, name)
	if err != nil {
		return nil, err
	}
	reg, err := render.LoadOverlayRegistry(m.overlaysPath())
	if err != nil {
		return nil, err
	}
	prefix := string(kind)
	out := make([]string, 0, len(reg.Once))
	for _, relative := range reg.Once {
		out = append(out, path.Join(prefix, relative))
	}
	sort.Strings(out)
	return out, nil
}

// ManifestDirForTarget finds templates/<dir> for a registered target name.
func ManifestDirForTarget(templatesRoot, name string, kind Kind) (string, error) {
	entries, err := discoverManifests(templatesRoot)
	if err != nil {
		return "", err
	}
	for _, m := range entries {
		if m.Name == name && m.Kind == kind {
			return m.Dir, nil
		}
	}
	return "", fmt.Errorf("target %q (%s) not found under %s", name, kind, templatesRoot)
}

// TargetPaths returns skeleton and overlays dirs for a discovered target name.
func TargetPaths(templatesRoot, targetName string, kind Kind) (skeleton, overlays string, err error) {
	dir, err := ManifestDirForTarget(templatesRoot, targetName, kind)
	if err != nil {
		return "", "", err
	}
	m, err := LoadManifest(dir)
	if err != nil {
		return "", "", err
	}
	return m.skeletonPath(), m.overlaysPath(), nil
}

// DefaultTemplatesRoot resolves templates directory relative to repo layout.
func DefaultTemplatesRoot() string {
	return filepath.Join("templates")
}
