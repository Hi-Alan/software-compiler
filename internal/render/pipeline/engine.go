package pipeline

import (
	"fmt"

	"github.com/CloudyKit/jet/v6"

	"github.com/Alan/SoftwareCompiler/internal/render"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// RunBackend executes a backend target manifest against Backend IR.
func RunBackend(m *Manifest, backend *tir.BackendIR, outDir string) error {
	tmpls, reg, err := loadOverlays(m)
	if err != nil {
		return err
	}

	if len(m.Steps) > 0 {
		return RunSteps(&ExecContext{
			Manifest: m,
			OutDir:   outDir,
			Tmpls:    tmpls,
			Registry: reg,
			Backend:  backend,
		}, m.Steps)
	}

	// Legacy named drivers are no longer supported; require steps.
	return fmt.Errorf("target %q: unsupported backend driver %q (use driver: generic with steps)", m.Name, m.Driver)
}

// RunFrontend executes a frontend target manifest against Frontend IR.
func RunFrontend(m *Manifest, frontend *tir.FrontendIR, outDir string) error {
	tmpls, reg, err := loadOverlays(m)
	if err != nil {
		return err
	}

	if len(m.Steps) > 0 {
		return RunSteps(&ExecContext{
			Manifest: m,
			OutDir:   outDir,
			Tmpls:    tmpls,
			Registry: reg,
			Frontend: frontend,
		}, m.Steps)
	}

	return fmt.Errorf("target %q: unsupported frontend driver %q (use driver: generic with steps)", m.Name, m.Driver)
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
