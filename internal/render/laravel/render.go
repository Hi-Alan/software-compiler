package laravel

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/Alan/SoftwareCompiler/internal/render"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

func init() {
	render.RegisterBackend(&Renderer{})
}

// Renderer implements render.BackendRenderer for Laravel.
type Renderer struct{}

func (Renderer) Name() string { return "laravel" }

// Render copies the Laravel skeleton and overlays generated files from portable Backend IR.
func (Renderer) Render(backend *tir.BackendIR, outDir, templatesRoot string) error {
	return Render(backend, outDir, templatesRoot)
}

// Render copies the Laravel skeleton and overlays generated files from Backend IR.
// Framework DSL (Eloquent, Validation strings, apiResource) is derived here only.
func Render(backend *tir.BackendIR, outDir, templatesRoot string) error {
	skeleton, overlays := render.TargetPaths(templatesRoot, "laravel")
	if err := render.CopyDir(skeleton, outDir); err != nil {
		return fmt.Errorf("copy laravel skeleton: %w", err)
	}

	tmpls, err := render.ParseOverlays(overlays, map[string]any{
		"join": strings.Join,
		"quoteList": func(items []string) string {
			quoted := make([]string, len(items))
			for i, s := range items {
				quoted[i] = "'" + s + "'"
			}
			return strings.Join(quoted, ", ")
		},
		"phpBool": func(b bool) string {
			if b {
				return "true"
			}
			return "false"
		},
	})
	if err != nil {
		return fmt.Errorf("parse laravel overlays: %w", err)
	}

	vm := buildViewModel(backend)

	ts := time.Now().UTC().Format("20060102150405")
	for i, table := range vm.Tables {
		migName := fmt.Sprintf("%s_%02d_create_%s_table.php", ts, i+1, table.Name)
		path := filepath.Join(outDir, "database/migrations", migName)
		if err := render.ExecuteTemplate(tmpls, "migration.php.jet", path, table); err != nil {
			return err
		}
	}

	for _, model := range vm.Models {
		path := filepath.Join(outDir, "app/Models", model.Name+".php")
		if err := render.ExecuteTemplate(tmpls, "model.php.jet", path, model); err != nil {
			return err
		}
	}

	for _, req := range vm.Requests {
		path := filepath.Join(outDir, "app/Http/Requests", req.Entity, req.Name+".php")
		if err := render.ExecuteTemplate(tmpls, "form_request.php.jet", path, req); err != nil {
			return err
		}
	}

	for _, res := range vm.APIResources {
		path := filepath.Join(outDir, "app/Http/Resources", res.Name+".php")
		if err := render.ExecuteTemplate(tmpls, "resource.php.jet", path, res); err != nil {
			return err
		}
	}

	for _, ctrl := range vm.Controllers {
		model := findModelVM(vm, ctrl.Model)
		if model == nil {
			return fmt.Errorf("model %q not found for controller %s", ctrl.Model, ctrl.Name)
		}
		data := map[string]any{
			"Controller": ctrl,
			"Model":      model,
		}
		path := filepath.Join(outDir, "app/Http/Controllers/Api", ctrl.Name+".php")
		if err := render.ExecuteTemplate(tmpls, "controller.php.jet", path, data); err != nil {
			return err
		}
	}

	if err := render.ExecuteTemplate(tmpls, "scc_api.php.jet", filepath.Join(outDir, "routes/scc_api.php"), vm); err != nil {
		return err
	}

	return nil
}

func findModelVM(vm *viewModel, name string) *modelVM {
	for i := range vm.Models {
		if vm.Models[i].Name == name {
			return &vm.Models[i]
		}
	}
	return nil
}
