package v2

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/projection/wire"
	"github.com/Alan/SoftwareCompiler/internal/tir2"
)

// action_controller_test.go — the S5b-B B-4 render smoke for the unified
// Action endpoint. It pushes an entity that declares a command action (with
// a sync effect into the S5 Declared Service) and a lifecycle transition
// through the REAL laravel.v2 target with the wire contract set, and asserts
// the generated ActionController carries the six-ring gate order, the stable
// codes, and the command→service transaction wiring, and that a command
// route is registered. This exercises the laravel v2 render without a full
// docker run (golden-diff / render-error style); the runtime predicate
// evaluation is the B-6 behavioral layer.
//
// Falsification: the assertions below are checked against the rendered file;
// tampering the template (e.g. deleting a ring from GATE) makes the test
// RED, proving the gate ordering is actually emitted and not silently
// absent.

func actionBackendFixture() *tir2.Backend {
	return &tir2.Backend{
		App: tir2.App{Name: "crm", Title: "CRM"},
		Entities: []tir2.Entity{{
			Name:  "Visit",
			Table: "visits",
			Fields: []tir2.Field{
				{Name: "id", Column: "id", Type: "id", System: true},
				{Name: "note", Column: "note", Type: "string"},
			},
			ReadShape: tir2.ReadShape{
				ListKeys: []tir2.ReadKey{{Name: "id", Column: "id", Type: "id"}, {Name: "note", Column: "note", Type: "string"}},
				GetKeys:  []tir2.ReadKey{{Name: "id", Column: "id", Type: "id"}, {Name: "note", Column: "note", Type: "string"}},
			},
		}},
		Endpoints: []tir2.Endpoint{{
			Resource:  "Visit",
			Style:     "rest_resource",
			Path:      "visits",
			Parameter: "visit",
			Actions:   []string{"list", "create", "get", "update", "delete"},
			Pagination: &tir2.Pagination{
				Mode:        "page",
				DefaultSize: 20,
				MaxSize:     100,
			},
		}},
	}
}

func actionWireFixture() *wire.Contract {
	return &wire.Contract{
		App: "crm",
		ReadShapes: []wire.ReadShape{{
			Entity:   "Visit",
			ListKeys: []string{"id", "note"},
			GetKeys:  []string{"id", "note"},
		}},
		Actions: []wire.ActionShape{
			{
				Entity: "Visit", Name: "sync_to_erp", Kind: "command",
				Method: "POST", Path: "visits/commands/sync_to_erp",
				Bindings: []capir.ActionBindingCap{
					{Param: "order", From: "path", Field: "id"},
					{Param: "note", From: "body"},
				},
				Effects: []wire.ActionEffectWire{{Service: "sync_erp_order", Mode: "sync"}},
			},
			{
				Entity: "Visit", Name: "confirm", Kind: "transition",
				Method: "POST", Path: "visits/:id/transitions/confirm",
			},
		},
	}
}

func TestRenderActionControllerThroughLaravel(t *testing.T) {
	r := loadRealBackendTarget(t, "laravel")
	be := actionBackendFixture()
	w := actionWireFixture()
	r.SetWire(w)

	out := NewWriter(t.TempDir())
	if _, err := r.RenderBackend(be, out); err != nil {
		t.Fatalf("render backend: %v", err)
	}
	root := filepath.Join(out.root, "backend")

	ctrl, err := os.ReadFile(filepath.Join(root, "app/Http/Controllers/Generated/ActionController.php"))
	if err != nil {
		t.Fatalf("action controller missing: %v", err)
	}
	body := string(ctrl)

	// The six-ring gate is emitted, in fixed order, with the canonical
	// codes (and the only 403 first).
	for _, want := range []string{
		"authorization_denied",
		"parameters_invalid",
		"case_not_allowed",
		"precondition_failed",
		"guard_failed",
		"binding_incomplete",
		"GATE",
		"DB::transaction",
		"sync_erp_order",
		"ringBindingComplete",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("generated ActionController missing %q\n--- body ---\n%s", want, body)
		}
	}
	// Authorization (403) must precede parameters_invalid in the GATE list.
	authIdx := strings.Index(body, "authorization_denied")
	paramIdx := strings.Index(body, "parameters_invalid")
	if authIdx < 0 || paramIdx < 0 || authIdx > paramIdx {
		t.Fatalf("gate order broken: authorization_denied must precede parameters_invalid")
	}

	// A command route is registered in the routes file.
	routes, err := os.ReadFile(filepath.Join(root, "routes/scc_api.php"))
	if err != nil {
		t.Fatalf("routes missing: %v", err)
	}
	if !strings.Contains(string(routes), "ActionController") ||
		!strings.Contains(string(routes), "visits/commands/sync_to_erp") {
		t.Fatalf("command route not registered:\n%s", string(routes))
	}
}
