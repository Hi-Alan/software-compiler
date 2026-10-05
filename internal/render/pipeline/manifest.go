package pipeline

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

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
	Name     string      `yaml:"name"`
	Kind     Kind        `yaml:"kind"`
	Skeleton string      `yaml:"skeleton"`
	Overlays string      `yaml:"overlays"`
	Driver   string      `yaml:"driver,omitempty"`
	Globals  []string    `yaml:"globals,omitempty"`
	Numeric  NumericSpec `yaml:"numeric"`
	Steps    []Step      `yaml:"steps,omitempty"`
	Dir      string      `yaml:"-"` // absolute templates/<target> root
}

// NumericSpec is the target's numeric conversion convention (RFC-0017,
// spec/02-kernel.md §2.4.2). Rounding is a target convention, never a
// compiler built-in: the compiler MUST NOT pick a mode on its own, so
// Rounding has no default and a manifest that omits it is a configuration
// error rather than a silent half_up.
type NumericSpec struct {
	Rounding  string `yaml:"rounding"`
	ScaleMode string `yaml:"scale_mode,omitempty"`
}

// RoundingModes is the legal value space of numeric.rounding. The values name
// semantics only — no language function — so each target maps them to its own
// facilities (spec/02-kernel.md §2.4.2).
var RoundingModes = []string{
	"half_up", "half_even", "half_down",
	"toward_zero", "away_from_zero", "floor", "ceiling",
}

// IsRoundingMode reports whether v is in the legal rounding space.
func IsRoundingMode(v string) bool {
	for _, m := range RoundingModes {
		if v == m {
			return true
		}
	}
	return false
}

// LoadManifest reads templates/<targetDir>/target.yaml.
func LoadManifest(targetDir string) (*Manifest, error) {
	path := filepath.Join(targetDir, "target.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read target manifest %s: %w", path, err)
	}
	var m Manifest
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err := decoder.Decode(&m); err != nil {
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
	// RFC-0017 §4.3.1: numeric.rounding is required with no default. This is the
	// runtime half of the schema's `required: [numeric]`; without it a target
	// could omit the key and the renderer would have to invent a mode.
	if m.Numeric.Rounding == "" {
		return nil, fmt.Errorf("target manifest %s: numeric.rounding is required (allowed: %s)",
			path, strings.Join(RoundingModes, ", "))
	}
	if !IsRoundingMode(m.Numeric.Rounding) {
		return nil, fmt.Errorf("target manifest %s: numeric.rounding %q is not a legal mode (allowed: %s)",
			path, m.Numeric.Rounding, strings.Join(RoundingModes, ", "))
	}
	if m.Numeric.ScaleMode != "" && m.Numeric.ScaleMode != "from_unit_table" && m.Numeric.ScaleMode != "from_field" {
		return nil, fmt.Errorf("target manifest %s: numeric.scale_mode %q is not legal (allowed: from_unit_table, from_field)",
			path, m.Numeric.ScaleMode)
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
