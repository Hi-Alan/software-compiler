package pipeline_test

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/pattern"
	"github.com/Alan/SoftwareCompiler/internal/render"
)

func repoTemplatesRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	// internal/render/pipeline → repo root
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "../../.."))
	return filepath.Join(root, "templates")
}

// Official Targets MUST cover Pattern RenderTouches via registry (or recipe),
// not via Pattern-named template directories.
func TestOfficialTargetsCoverCrudRenderTouches(t *testing.T) {
	touches := pattern.CrudPattern{}.RenderTouches()
	root := repoTemplatesRoot(t)

	laravel, err := render.LoadOverlayRegistry(filepath.Join(root, "laravel", "overlays"))
	if err != nil {
		t.Fatal(err)
	}
	if err := laravel.Preflight("actions", touches.Actions); err != nil {
		t.Fatalf("laravel registry missing crud actions:\n%s", err)
	}
	// action_methods aliases are recommended for dialect names; require keys exist.
	for _, a := range touches.Actions {
		if laravel.ActionMethods[a] == "" {
			t.Errorf("laravel action_methods missing alias for action %q", a)
		}
	}

	// Frontend MVP: page kinds are handled by frontend_crud recipe, not registry keys.
	// Smoke-check vue registry loads; field widgets are BIR-driven, outside Pattern touches.
	if _, err := render.LoadOverlayRegistry(filepath.Join(root, "vue", "overlays")); err != nil {
		t.Fatalf("vue registry: %v", err)
	}
	for _, kind := range touches.PageKinds {
		switch kind {
		case "list", "form":
			// supported by frontend_crud
		default:
			t.Errorf("crud PageKind %q has no official frontend recipe coverage declared in test", kind)
		}
	}
}
