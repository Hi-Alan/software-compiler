package pipeline

import (
	"fmt"

	"github.com/CloudyKit/jet/v6"

	"github.com/Alan/SoftwareCompiler/internal/render"
	"github.com/Alan/SoftwareCompiler/internal/render/pipeline/drivers"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// RunBackend executes a backend target manifest against Backend IR.
func RunBackend(m *Manifest, backend *tir.BackendIR, outDir string) error {
	if len(m.Steps) > 0 {
		tmpls, reg, err := loadOverlays(m)
		if err != nil {
			return err
		}
		return runStepsBackend(m, backend, outDir, tmpls, reg)
	}

	tmpls, reg, err := loadOverlays(m)
	if err != nil {
		return err
	}

	switch m.Driver {
	case "laravel":
		return drivers.RenderLaravel(backend, outDir, m.skeletonPath(), m.overlaysPath(), tmpls, reg)
	default:
		return fmt.Errorf("target %q: unsupported backend driver %q", m.Name, m.Driver)
	}
}

// RunFrontend executes a frontend target manifest against Frontend IR.
func RunFrontend(m *Manifest, frontend *tir.FrontendIR, outDir string) error {
	if len(m.Steps) > 0 {
		tmpls, reg, err := loadOverlays(m)
		if err != nil {
			return err
		}
		return runStepsFrontend(m, frontend, outDir, tmpls, reg)
	}

	tmpls, reg, err := loadOverlays(m)
	if err != nil {
		return err
	}

	switch m.Driver {
	case "vue-tdesign":
		return drivers.RenderVue(frontend, outDir, m.skeletonPath(), m.overlaysPath(), tmpls, reg)
	default:
		return fmt.Errorf("target %q: unsupported frontend driver %q", m.Name, m.Driver)
	}
}

func loadOverlays(m *Manifest) (*jet.Set, *render.OverlayRegistry, error) {
	tmpls, err := render.ParseOverlays(m.overlaysPath(), JetGlobals(m.Globals))
	if err != nil {
		return nil, nil, fmt.Errorf("parse overlays: %w", err)
	}
	reg, err := render.LoadOverlayRegistry(m.overlaysPath())
	if err != nil {
		return nil, nil, err
	}
	return tmpls, reg, nil
}

func runStepsBackend(m *Manifest, backend *tir.BackendIR, outDir string, tmpls *jet.Set, reg *render.OverlayRegistry) error {
	return fmt.Errorf("target %q: declarative backend steps are not implemented yet", m.Name)
}

func runStepsFrontend(m *Manifest, frontend *tir.FrontendIR, outDir string, tmpls *jet.Set, reg *render.OverlayRegistry) error {
	return fmt.Errorf("target %q: declarative frontend steps are not implemented yet", m.Name)
}
