package pipeline

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Kind identifies backend vs frontend targets.
type Kind string

const (
	KindBackend  Kind = "backend"
	KindFrontend Kind = "frontend"
)

// Manifest describes a templates/<target>/ bundle.
type Manifest struct {
	Name     string   `yaml:"name"`
	Kind     Kind     `yaml:"kind"`
	Skeleton string   `yaml:"skeleton"`
	Overlays string   `yaml:"overlays"`
	Driver   string   `yaml:"driver,omitempty"`
	Globals  []string `yaml:"globals,omitempty"`
	Steps    []Step   `yaml:"steps,omitempty"`
	Dir      string   `yaml:"-"` // absolute templates/<target> root
}

// LoadManifest reads templates/<targetDir>/target.yaml.
func LoadManifest(targetDir string) (*Manifest, error) {
	path := filepath.Join(targetDir, "target.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read target manifest %s: %w", path, err)
	}
	var m Manifest
	if err := yaml.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("parse target manifest %s: %w", path, err)
	}
	if m.Name == "" {
		return nil, fmt.Errorf("target manifest %s: name is required", path)
	}
	if m.Kind != KindBackend && m.Kind != KindFrontend {
		return nil, fmt.Errorf("target manifest %s: kind must be backend or frontend", path)
	}
	if m.Skeleton == "" || m.Overlays == "" {
		return nil, fmt.Errorf("target manifest %s: skeleton and overlays are required", path)
	}
	if m.Driver == "" && len(m.Steps) == 0 {
		return nil, fmt.Errorf("target manifest %s: driver or steps is required", path)
	}
	// generic driver without steps: inject default CRUD recipe
	if len(m.Steps) == 0 && (m.Driver == "generic" || m.Driver == "") {
		return nil, fmt.Errorf("target manifest %s: steps are required for driver generic", path)
	}
	m.Dir = targetDir
	return &m, nil
}

func (m *Manifest) skeletonPath() string {
	return filepath.Join(m.Dir, m.Skeleton)
}

func (m *Manifest) overlaysPath() string {
	return filepath.Join(m.Dir, m.Overlays)
}
