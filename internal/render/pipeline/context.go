package pipeline

import (
	"github.com/CloudyKit/jet/v6"

	"github.com/Alan/SoftwareCompiler/internal/render"
)

// ExecContext holds runtime state for declarative pipeline steps.
type ExecContext struct {
	OutDir   string
	Tmpls    *jet.Set
	Registry *render.OverlayRegistry
	Vars     map[string]any
}
