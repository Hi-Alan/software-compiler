package pipeline_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/render/pipeline"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// softDeleteBackendIR builds the smallest BackendIR that makes
// viewModel.SoftDeletes non-empty: one resource whose endpoint declares
// delete_semantics = soft_delete.
func softDeleteBackendIR() *tir.BackendIR {
	return &tir.BackendIR{
		Version: "1",
		Target:  "laravel",
		App:     tir.AppMeta{Name: "widgets", Title: "Widgets"},
		Schema: tir.Schema{Tables: []tir.Table{{
			Name: "widgets",
			Columns: []tir.Column{
				{Name: "id", Type: "id"},
				{Name: "name", Type: "string"},
			},
		}}},
		Resources: []tir.Resource{{
			Name:   "Widget",
			Table:  "widgets",
			Fields: []tir.ResourceField{{Name: "name", Column: "name", Type: "string"}},
		}},
		Endpoints: []tir.Endpoint{{
			Resource:        "Widget",
			Style:           "rest_resource",
			Path:            "/widgets",
			Parameter:       "widget",
			Actions:         []string{"list", "create", "get", "update", "delete"},
			DeleteSemantics: "soft_delete",
			DeletedAtColumn: "deleted_at",
		}},
	}
}

// Every official backend target must be able to render the soft-delete
// migration. defaultBackendCRUDPaths sets SoftDeletesMigration for all targets
// (backendPathsFromStep starts from those defaults and no target overrides it),
// so a target whose overlays lack soft_delete_migration.php.jet fails the whole
// compile as soon as any sample declares delete_semantics: soft_delete — which
// is exactly how examples/led-erp broke against the laravel target.
//
// This guards the emit path per target instead of per template file: adding a
// third backend target that forgot the template fails here rather than at a
// sample compile.
func TestOfficialBackendTargetsRenderSoftDeleteMigration(t *testing.T) {
	root := repoTemplatesRoot(t)
	targets, err := filepath.Glob(filepath.Join(root, "*", "target.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if len(targets) == 0 {
		t.Fatalf("no backend target manifests under %s", root)
	}

	for _, manifestPath := range targets {
		dir := filepath.Dir(manifestPath)
		m, err := pipeline.LoadManifest(dir)
		if err != nil {
			t.Fatalf("%s: %v", manifestPath, err)
		}
		if m.Kind != pipeline.KindBackend {
			continue
		}
		t.Run(m.Name, func(t *testing.T) {
			out := t.TempDir()
			if err := pipeline.RunBackend(m, softDeleteBackendIR(), out); err != nil {
				t.Fatalf("RunBackend(%s) with soft_delete entity: %v", m.Name, err)
			}
			rel := "database/migrations/20000101000000_01_add_soft_deletes_to_widgets.php"
			got, err := os.ReadFile(filepath.Join(out, rel))
			if err != nil {
				t.Fatalf("%s target did not emit %s: %v", m.Name, rel, err)
			}
			for _, want := range []string{"$table->softDeletes()", "Schema::table('widgets'"} {
				if !strings.Contains(string(got), want) {
					t.Errorf("%s: emitted %s missing %q:\n%s", m.Name, rel, want, got)
				}
			}
		})
	}
}
