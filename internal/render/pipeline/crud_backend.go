package pipeline

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/CloudyKit/jet/v6"

	"github.com/Alan/SoftwareCompiler/internal/render"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

const deterministicMigrationTimestamp = "20000101000000"

// BackendCRUDPaths configures emit paths for the generic backend CRUD recipe.
// Placeholders: {{timestamp}}, {{index}}, {{table}}, {{model}}, {{entity}}, {{name}}, {{controller}}
type BackendCRUDPaths struct {
	Migration   string `yaml:"migration"`
	Model       string `yaml:"model"`
	FormRequest string `yaml:"form_request"`
	APIResource string `yaml:"api_resource"`
	Controller  string `yaml:"controller"`
	Routes      string `yaml:"routes"`
	// Policy is the per-entity authorization policy emit path
	// (e.g. "app/Policies/{{model}}Policy.php"). Empty disables policy
	// emission, keeping legacy targets byte-identical.
	Policy string `yaml:"policy,omitempty"`
	// SoftDeletesMigration is the per-entity soft-delete migration path
	// (e.g. "database/migrations/{{timestamp}}_{{index}}_add_soft_deletes_to_{{table}}.php").
	// Empty disables soft-delete migration emission.
	SoftDeletesMigration string `yaml:"soft_deletes_migration,omitempty"`
}

func defaultBackendCRUDPaths() BackendCRUDPaths {
	return BackendCRUDPaths{
		Migration:            "database/migrations/{{timestamp}}_{{index}}_create_{{table}}_table.php",
		Model:                "app/Models/{{model}}.php",
		FormRequest:          "app/Http/Requests/{{entity}}/{{name}}.php",
		APIResource:          "app/Http/Resources/{{name}}.php",
		Controller:           "app/Http/Controllers/Api/{{controller}}.php",
		Routes:               "routes/scc_api.php",
		SoftDeletesMigration: "database/migrations/{{timestamp}}_{{index}}_add_soft_deletes_to_{{table}}.php",
	}
}

// renderBackendCRUD emits REST CRUD backend files from portable Backend IR.
// Caller must have copied the skeleton and loaded overlays.
func renderBackendCRUD(
	backend *tir.BackendIR,
	outDir string,
	tmpls *jet.Set,
	reg *render.OverlayRegistry,
	paths BackendCRUDPaths,
	numeric NumericSpec,
) error {
	if paths.Migration == "" {
		paths = defaultBackendCRUDPaths()
	}
	vm := buildViewModel(backend)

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

	vm.Routes = nil
	vm.Requests = nil
	vm.Controllers = nil
	for _, ep := range backend.Endpoints {
		res := resByName[ep.Resource]
		ctrl, err := toController(ep, res)
		if err != nil {
			return err
		}
		only, err := reg.MapActionMethods(ep.Actions)
		if err != nil {
			return err
		}
		vm.Routes = append(vm.Routes, routeVM{
			Path:          ep.Path,
			Controller:    ctrl.Name,
			Parameter:     ep.Parameter,
			Only:          only,
			HasTransition: ep.Lifecycle != nil,
			HasDerive:     len(ep.Derives) > 0,
		})

		methodsBody, err := render.ComposeFragments(tmpls, reg, "actions", ep.Actions, func(string) any {
			return map[string]any{"Controller": ctrl, "Model": findModelVM(vm, ctrl.Model)}
		})
		if err != nil {
			return err
		}
		ctrl.MethodsBody = methodsBody
		if ctrl.Permissions != nil {
			vm.HasPermissions = true
		}
		if ctrl.HasAuthSubject {
			vm.HasPermissions = true
		}
		vm.Controllers = append(vm.Controllers, ctrl)

		if hasAction(ep.Actions, "create") {
			req, err := buildFormRequest(tmpls, reg, ep, "store", ep.Validation.Create, numeric.Rounding)
			if err != nil {
				return err
			}
			vm.Requests = append(vm.Requests, req)
		}
		if hasAction(ep.Actions, "update") {
			req, err := buildFormRequest(tmpls, reg, ep, "update", ep.Validation.Update, numeric.Rounding)
			if err != nil {
				return err
			}
			vm.Requests = append(vm.Requests, req)
		}
	}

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

	for i, table := range vm.Tables {
		rel, err := expandPath(paths.Migration, map[string]string{
			"timestamp": deterministicMigrationTimestamp,
			"index":     fmt.Sprintf("%02d", i+1),
			"table":     table.Name,
		})
		if err != nil {
			return err
		}
		path := filepath.Join(outDir, rel)
		if err := render.ExecuteTemplate(tmpls, "migration.php.jet", path, table); err != nil {
			return err
		}
	}

	for _, model := range vm.Models {
		rel, err := expandPath(paths.Model, map[string]string{"model": model.Name})
		if err != nil {
			return err
		}
		path := filepath.Join(outDir, rel)
		if err := render.ExecuteTemplate(tmpls, "model.php.jet", path, model); err != nil {
			return err
		}
	}

	for _, req := range vm.Requests {
		rel, err := expandPath(paths.FormRequest, map[string]string{
			"entity": req.Entity,
			"name":   req.Name,
		})
		if err != nil {
			return err
		}
		path := filepath.Join(outDir, rel)
		if err := render.ExecuteTemplate(tmpls, "form_request.php.jet", path, req); err != nil {
			return err
		}
	}

	for _, res := range vm.APIResources {
		rel, err := expandPath(paths.APIResource, map[string]string{"name": res.Name})
		if err != nil {
			return err
		}
		path := filepath.Join(outDir, rel)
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
		rel, err := expandPath(paths.Controller, map[string]string{"controller": ctrl.Name})
		if err != nil {
			return err
		}
		path := filepath.Join(outDir, rel)
		if err := render.ExecuteTemplate(tmpls, "controller.php.jet", path, data); err != nil {
			return err
		}
		if paths.Policy != "" && ctrl.Permissions != nil {
			pol, err := expandPath(paths.Policy, map[string]string{"model": ctrl.Model})
			if err != nil {
				return err
			}
			polPath := filepath.Join(outDir, pol)
			if err := render.ExecuteTemplate(tmpls, "policy.php.jet", polPath, data); err != nil {
				return err
			}
		}
	}

	// Emit soft-delete migrations for entities with DeleteSemantics == "soft_delete".
	if paths.SoftDeletesMigration != "" {
		for i, sd := range vm.SoftDeletes {
			rel, err := expandPath(paths.SoftDeletesMigration, map[string]string{
				"timestamp":  deterministicMigrationTimestamp,
				"index":      fmt.Sprintf("%02d", i+1),
				"table":      sd.Table,
				"model":      sd.Model,
				"deleted_at": sd.DeletedAt,
			})
			if err != nil {
				return err
			}
			path := filepath.Join(outDir, rel)
			if err := render.ExecuteTemplate(tmpls, "soft_delete_migration.php.jet", path, sd); err != nil {
				return err
			}
		}
	}

	routesRel := paths.Routes
	if routesRel == "" {
		routesRel = "routes/scc_api.php"
	}
	if err := render.ExecuteTemplate(tmpls, "scc_api.php.jet", filepath.Join(outDir, routesRel), vm); err != nil {
		return err
	}
	if vm.HasPermissions {
		if err := render.ExecuteTemplate(tmpls, "current_subject.php.jet",
			filepath.Join(outDir, "app/Contracts/CurrentSubject.php"), vm); err != nil {
			return err
		}
		if err := render.ExecuteTemplate(tmpls, "laravel_current_subject.php.jet",
			filepath.Join(outDir, "app/Auth/LaravelCurrentSubject.php"), vm); err != nil {
			return err
		}
	}

	return nil
}

func buildFormRequest(
	tmpls *jet.Set,
	reg *render.OverlayRegistry,
	ep tir.Endpoint,
	action string,
	fields []tir.FieldConstraints,
	rounding string,
) (formRequestVM, error) {
	req := toFormRequest(ep, action, fields)
	req.Rounding = rounding
	for _, fc := range fields {
		// System-managed satellite columns (RFC-0015) are not part of the
		// client write surface: the model defaults them on create.
		if fc.ConstValue != "" {
			continue
		}
		if ep.MultiCompany != nil && ep.MultiCompany.InjectOnCreate && isPartitionField(ep.MultiCompany.PartitionFields, fc.Field) {
			continue
		}
		body, err := composeFieldRules(tmpls, reg, fc.Constraints)
		if err != nil {
			return formRequestVM{}, err
		}
		req.Rules = append(req.Rules, validationRuleVM{
			Field:     fc.Field,
			RulesBody: body,
		})
	}
	req.Narrowing = narrowingCasts(fields, rounding)
	return req, nil
}

func composeFieldRules(
	tmpls *jet.Set,
	reg *render.OverlayRegistry,
	cs []tir.Constraint,
) (string, error) {
	keys := make([]string, 0, len(cs))
	hasRequired := false
	hasProhibited := false
	for _, c := range cs {
		keys = append(keys, c.Kind)
		if c.Kind == "required" {
			hasRequired = true
		}
		if c.Kind == "prohibited" {
			hasProhibited = true
		}
	}
	if err := reg.Preflight("constraints", keys); err != nil {
		return "", err
	}

	// `nullable` is prepended to every optional field so an absent key passes.
	// On a prohibited field it is not merely redundant but contradictory: the
	// rule set would read "this key may be null" next to "this key must not be
	// present", and the second half is the one that decides the outcome. The
	// absence of the key is what `prohibited` wants, so nothing has to be
	// prepended for it.
	var parts []string
	if !hasRequired && !hasProhibited {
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

func isPartitionField(fields []string, name string) bool {
	for _, f := range fields {
		if f == name {
			return true
		}
	}
	return false
}
