package compile

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/pass"
	"github.com/Alan/SoftwareCompiler/internal/render"
	_ "github.com/Alan/SoftwareCompiler/internal/render/laravel" // register laravel
	_ "github.com/Alan/SoftwareCompiler/internal/render/vue"     // register vue-tdesign
	"github.com/Alan/SoftwareCompiler/internal/tir"
	"gopkg.in/yaml.v3"
)

// Options controls a compile run.
type Options struct {
	InputDir       string
	OutputDir      string
	TemplatesDir   string // defaults to "templates"
	BackendTarget  string // defaults to "laravel"
	FrontendTarget string // defaults to "vue-tdesign"
}

// Result holds compile artifacts.
type Result struct {
	Business *bir.Document
	Backend  *tir.BackendIR
	Frontend *tir.FrontendIR
}

// Run loads Business IR, runs passes, writes Target IR, and renders code.
func Run(opts Options) (*Result, error) {
	if opts.TemplatesDir == "" {
		opts.TemplatesDir = "templates"
	}
	if opts.BackendTarget == "" {
		opts.BackendTarget = "laravel"
	}
	if opts.FrontendTarget == "" {
		opts.FrontendTarget = "vue-tdesign"
	}

	backendRenderer, err := render.LookupBackend(opts.BackendTarget)
	if err != nil {
		return nil, err
	}
	frontendRenderer, err := render.LookupFrontend(opts.FrontendTarget)
	if err != nil {
		return nil, err
	}

	doc, err := bir.LoadFromDir(opts.InputDir)
	if err != nil {
		return nil, err
	}

	if err := pass.NormalizePass(doc); err != nil {
		return nil, fmt.Errorf("normalize: %w", err)
	}
	enr, err := pass.RelationPass(doc)
	if err != nil {
		return nil, fmt.Errorf("relation: %w", err)
	}
	backend, frontend, err := pass.LowerToTargetPass(doc, enr, pass.LowerOptions{
		BackendTarget:  opts.BackendTarget,
		FrontendTarget: opts.FrontendTarget,
	})
	if err != nil {
		return nil, fmt.Errorf("lower: %w", err)
	}

	// Fresh output each run so migrations / views don't accumulate.
	if err := os.RemoveAll(opts.OutputDir); err != nil {
		return nil, fmt.Errorf("clean output: %w", err)
	}

	irDir := filepath.Join(opts.OutputDir, "ir")
	if err := os.MkdirAll(irDir, 0o755); err != nil {
		return nil, err
	}
	if err := writeYAML(filepath.Join(irDir, "backend.ir.yaml"), backend); err != nil {
		return nil, err
	}
	if err := writeYAML(filepath.Join(irDir, "frontend.ir.yaml"), frontend); err != nil {
		return nil, err
	}

	backendOut := filepath.Join(opts.OutputDir, "backend")
	frontendOut := filepath.Join(opts.OutputDir, "frontend")

	if err := backendRenderer.Render(backend, backendOut, opts.TemplatesDir); err != nil {
		return nil, fmt.Errorf("%s render: %w", opts.BackendTarget, err)
	}
	if err := frontendRenderer.Render(frontend, frontendOut, opts.TemplatesDir); err != nil {
		return nil, fmt.Errorf("%s render: %w", opts.FrontendTarget, err)
	}

	return &Result{Business: doc, Backend: backend, Frontend: frontend}, nil
}

// LowerOnly runs passes and returns Target IR without rendering (for tests).
func LowerOnly(inputDir string) (*tir.BackendIR, *tir.FrontendIR, error) {
	return LowerOnlyWithTargets(inputDir, "laravel", "vue-tdesign")
}

// LowerOnlyWithTargets runs passes with explicit target names.
func LowerOnlyWithTargets(inputDir, backendTarget, frontendTarget string) (*tir.BackendIR, *tir.FrontendIR, error) {
	doc, err := bir.LoadFromDir(inputDir)
	if err != nil {
		return nil, nil, err
	}
	if err := pass.NormalizePass(doc); err != nil {
		return nil, nil, err
	}
	enr, err := pass.RelationPass(doc)
	if err != nil {
		return nil, nil, err
	}
	return pass.LowerToTargetPass(doc, enr, pass.LowerOptions{
		BackendTarget:  backendTarget,
		FrontendTarget: frontendTarget,
	})
}

func writeYAML(path string, v any) error {
	data, err := yaml.Marshal(v)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
