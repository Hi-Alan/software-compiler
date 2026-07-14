package laravel

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/CloudyKit/jet/v6"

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

	reg, err := render.LoadOverlayRegistry(overlays)
	if err != nil {
		return err
	}

	vm := buildViewModel(backend)

	// Collect IR keys for preflight across all endpoints/tables.
	var allActions []string
	var allColTypes []string
	var allConstraintKinds []string
	for _, ep := range backend.Endpoints {
		allActions = append(allActions, ep.Actions...)
		allConstraintKinds = append(allConstraintKinds, constraintKinds(ep.Validation.Create)...)
		allConstraintKinds = append(allConstraintKinds, constraintKinds(ep.Validation.Update)...)
	}
	for _, t := range vm.Tables {
		allColTypes = append(allColTypes, columnTypes(t.Columns)...)
	}
	if err := reg.Preflight("actions", allActions); err != nil {
		return err
	}
	if err := reg.Preflight("columns", allColTypes); err != nil {
		return err
	}
	if err := reg.Preflight("constraints", allConstraintKinds); err != nil {
		return err
	}

	resByName := map[string]tir.Resource{}
	for _, r := range backend.Resources {
		resByName[r.Name] = r
	}

	// Fill route Only from registry action_methods; build requests from endpoints.
	vm.Routes = nil
	vm.Requests = nil
	vm.Controllers = nil
	for _, ep := range backend.Endpoints {
		res := resByName[ep.Resource]
		ctrl := toController(ep, res)
		only, err := reg.MapActionMethods(ep.Actions)
		if err != nil {
			return err
		}
		vm.Routes = append(vm.Routes, routeVM{
			Path:       ep.Path,
			Controller: ctrl.Name,
			Parameter:  ep.Parameter,
			Only:       only,
		})

		methodsBody, err := render.ComposeFragments(tmpls, reg, "actions", ep.Actions, func(string) any {
			return map[string]any{"Controller": ctrl, "Model": findModelVM(vm, ctrl.Model)}
		})
		if err != nil {
			return err
		}
		ctrl.MethodsBody = methodsBody
		vm.Controllers = append(vm.Controllers, ctrl)

		if hasAction(ep.Actions, "create") {
			req, err := buildFormRequest(tmpls, reg, ep, "store", ep.Validation.Create)
			if err != nil {
				return err
			}
			vm.Requests = append(vm.Requests, req)
		}
		if hasAction(ep.Actions, "update") {
			req, err := buildFormRequest(tmpls, reg, ep, "update", ep.Validation.Update)
			if err != nil {
				return err
			}
			vm.Requests = append(vm.Requests, req)
		}
	}

	// Compose columns per table with correct per-column data.
	for i := range vm.Tables {
		table := &vm.Tables[i]
		var parts []string
		keys := columnTypes(table.Columns)
		if err := reg.Preflight("columns", keys); err != nil {
			return err
		}
		for _, col := range table.Columns {
			tmpl, err := reg.Resolve("columns", col.Type)
			if err != nil {
				return err
			}
			frag, err := render.ExecuteToString(tmpls, tmpl, col)
			if err != nil {
				return fmt.Errorf("scc overlay: columns.%s: %w", col.Type, err)
			}
			if frag == "" {
				continue
			}
			parts = append(parts, frag)
		}
		table.ColumnsBody = strings.Join(parts, "\n")
	}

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

func buildFormRequest(
	tmpls *jet.Set,
	reg *render.OverlayRegistry,
	ep tir.Endpoint,
	action string,
	fields []tir.FieldConstraints,
) (formRequestVM, error) {
	req := toFormRequest(ep, action, fields)
	for _, fc := range fields {
		body, err := composeFieldRules(tmpls, reg, fc.Constraints)
		if err != nil {
			return formRequestVM{}, err
		}
		req.Rules = append(req.Rules, validationRuleVM{
			Field:     fc.Field,
			RulesBody: body,
		})
	}
	return req, nil
}

func composeFieldRules(
	tmpls *jet.Set,
	reg *render.OverlayRegistry,
	cs []tir.Constraint,
) (string, error) {
	keys := make([]string, 0, len(cs))
	hasRequired := false
	for _, c := range cs {
		keys = append(keys, c.Kind)
		if c.Kind == "required" {
			hasRequired = true
		}
	}
	if err := reg.Preflight("constraints", keys); err != nil {
		return "", err
	}

	var parts []string
	if !hasRequired {
		parts = append(parts, "'nullable'")
	}
	for _, c := range cs {
		tmpl, err := reg.Resolve("constraints", c.Kind)
		if err != nil {
			return "", err
		}
		frag, err := render.ExecuteToString(tmpls, tmpl, c)
		if err != nil {
			return "", fmt.Errorf("scc overlay: constraints.%s: %w", c.Kind, err)
		}
		if frag == "" {
			continue
		}
		parts = append(parts, frag)
	}
	return strings.Join(parts, ", "), nil
}
