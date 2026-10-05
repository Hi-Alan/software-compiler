package pipeline

import (
	"fmt"

	"github.com/CloudyKit/jet/v6"

	"github.com/Alan/SoftwareCompiler/internal/render"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// ExecContext holds runtime state for declarative pipeline steps.
type ExecContext struct {
	Manifest *Manifest
	OutDir   string
	Tmpls    *jet.Set
	Registry *render.OverlayRegistry
	Backend  *tir.BackendIR
	Frontend *tir.FrontendIR
}

// Step is one declarative pipeline operation.
type Step struct {
	Op    string            `yaml:"op"`
	ID    string            `yaml:"id,omitempty"`
	Paths map[string]any    `yaml:"paths,omitempty"`
	Icons map[string]string `yaml:"icons,omitempty"`
}

func stepLabel(i int, s Step) string {
	if s.ID != "" {
		return fmt.Sprintf("steps[%d].id=%s op=%s", i, s.ID, s.Op)
	}
	return fmt.Sprintf("steps[%d].op=%s", i, s.Op)
}

// RunSteps executes declarative steps for a target manifest.
func RunSteps(ctx *ExecContext, steps []Step) error {
	for i, s := range steps {
		if err := runOneStep(ctx, s); err != nil {
			return fmt.Errorf("target.yaml: %s: %w", stepLabel(i, s), err)
		}
	}
	return nil
}

func runOneStep(ctx *ExecContext, s Step) error {
	switch s.Op {
	case "copy_skeleton":
		return render.CopyDir(ctx.Manifest.skeletonPath(), ctx.OutDir)
	case "backend_crud":
		if ctx.Backend == nil {
			return fmt.Errorf("backend_crud requires Backend IR")
		}
		paths := backendPathsFromStep(s)
		return renderBackendCRUD(ctx.Backend, ctx.OutDir, ctx.Tmpls, ctx.Registry, paths, ctx.Manifest.Numeric)
	case "frontend_crud":
		if ctx.Frontend == nil {
			return fmt.Errorf("frontend_crud requires Frontend IR")
		}
		paths := frontendPathsFromStep(s)
		return renderFrontendCRUD(ctx.Frontend, ctx.OutDir, ctx.Tmpls, ctx.Registry, paths)
	default:
		return fmt.Errorf("unknown op %q (allowed: copy_skeleton, backend_crud, frontend_crud)", s.Op)
	}
}

func backendPathsFromStep(s Step) BackendCRUDPaths {
	p := defaultBackendCRUDPaths()
	if s.Paths == nil {
		return p
	}
	if v, ok := s.Paths["migration"].(string); ok && v != "" {
		p.Migration = v
	}
	if v, ok := s.Paths["model"].(string); ok && v != "" {
		p.Model = v
	}
	if v, ok := s.Paths["form_request"].(string); ok && v != "" {
		p.FormRequest = v
	}
	if v, ok := s.Paths["api_resource"].(string); ok && v != "" {
		p.APIResource = v
	}
	if v, ok := s.Paths["controller"].(string); ok && v != "" {
		p.Controller = v
	}
	if v, ok := s.Paths["routes"].(string); ok && v != "" {
		p.Routes = v
	}
	if v, ok := s.Paths["policy"].(string); ok && v != "" {
		p.Policy = v
	}
	return p
}

func frontendPathsFromStep(s Step) FrontendCRUDPaths {
	p := defaultFrontendCRUDPaths()
	if s.Paths != nil {
		if v, ok := s.Paths["list"].(string); ok && v != "" {
			p.List = v
		}
		if v, ok := s.Paths["form"].(string); ok && v != "" {
			p.Form = v
		}
		if v, ok := s.Paths["api"].(string); ok && v != "" {
			p.API = v
		}
		if v, ok := s.Paths["routes"].(string); ok && v != "" {
			p.Routes = v
		}
		if v, ok := s.Paths["menu"].(string); ok && v != "" {
			p.Menu = v
		}
	}
	if len(s.Icons) > 0 {
		p.Icons = s.Icons
	}
	return p
}
