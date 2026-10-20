package v2

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/projection/wire"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// action_controller_test.go — the S5b-B B-4 render smoke for the unified
// Action endpoint. It pushes an entity that declares a command action (with
// a sync effect into the S5 Declared Service) and a lifecycle transition
// through the REAL laravel target with the wire contract set, and asserts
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

func actionBackendFixture() *tir.Backend {
	return &tir.Backend{
		App: tir.App{Name: "crm", Title: "CRM"},
		Entities: []tir.Entity{{
			Name:  "Visit",
			Table: "visits",
			Fields: []tir.Field{
				{Name: "id", Column: "id", Type: "id", System: true},
				{Name: "note", Column: "note", Type: "string"},
			},
			ReadShape: tir.ReadShape{
				ListKeys: []tir.ReadKey{{Name: "id", Column: "id", Type: "id"}, {Name: "note", Column: "note", Type: "string"}},
				GetKeys:  []tir.ReadKey{{Name: "id", Column: "id", Type: "id"}, {Name: "note", Column: "note", Type: "string"}},
			},
		}},
		Endpoints: []tir.Endpoint{{
			Resource:  "Visit",
			Style:     "rest_resource",
			Path:      "visits",
			Parameter: "visit",
			Actions:   []string{"list", "create", "get", "update", "delete"},
			Pagination: &tir.Pagination{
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

// TestActionControllerGateTableIsDerivedFromSixRingSpec proves the generated
// GATE table is a projection of SixRingSpec, not a second hand-written copy:
// the rows match the spec's names, codes and statuses in order, the row count
// is the spec's, and the template source carries none of the runtime codes.
func TestActionControllerGateTableIsDerivedFromSixRingSpec(t *testing.T) {
	r := loadRealBackendTarget(t, "laravel")
	be := actionBackendFixture()
	r.SetWire(actionWireFixture())

	out := NewWriter(t.TempDir())
	if _, err := r.RenderBackend(be, out); err != nil {
		t.Fatalf("render backend: %v", err)
	}
	bodyBytes, err := os.ReadFile(filepath.Join(out.root, "backend/app/Http/Controllers/Generated/ActionController.php"))
	if err != nil {
		t.Fatalf("action controller missing: %v", err)
	}
	body := string(bodyBytes)

	start := strings.Index(body, "private const GATE = [")
	if start < 0 {
		t.Fatal("generated controller carries no GATE table")
	}
	rest := body[start:]
	end := strings.Index(rest, "];")
	if end < 0 {
		t.Fatal("generated GATE table is not terminated")
	}
	var rows []string
	for _, line := range strings.Split(rest[:end], "\n") {
		if strings.Contains(line, "['ring' => '") {
			rows = append(rows, line)
		}
	}
	if len(rows) != len(SixRingSpec) || len(rows) != 6 {
		t.Fatalf("GATE has %d rows, want %d (SixRingSpec has %d)", len(rows), 6, len(SixRingSpec))
	}
	for i, spec := range SixRingSpec {
		for _, want := range []string{
			"'ring' => '" + ringName[spec.Ring] + "'",
			"'code' => '" + spec.Code + "'",
			"'http' => " + strconv.Itoa(spec.HTTP),
		} {
			if !strings.Contains(rows[i], want) {
				t.Errorf("GATE row %d = %s; want %q (derived from SixRingSpec row %+v)", i, rows[i], want, spec)
			}
		}
	}

	// The anti-duplication proof: both templates render the rows from the
	// context view and carry none of the runtime codes themselves, while the
	// rendered controller carries every code.
	for _, tmpl := range []string{
		"../../../templates/laravel/overlays/action_controller.php.jet",
		"../../../templates/laravel-cap/overlays/action_controller.php.jet",
	} {
		src, err := os.ReadFile(tmpl)
		if err != nil {
			t.Fatalf("read template %s: %v", tmpl, err)
		}
		if !strings.Contains(string(src), "range .ActionGateRings") {
			t.Errorf("%s must render the GATE rows from .ActionGateRings", tmpl)
		}
		for _, spec := range SixRingSpec {
			if strings.Contains(string(src), spec.Code) {
				t.Errorf("%s still hardcodes gate code %q; it must come from SixRingSpec", tmpl, spec.Code)
			}
			if !strings.Contains(body, spec.Code) {
				t.Errorf("rendered controller is missing gate code %q", spec.Code)
			}
		}
	}

	// The rows exist even when the application declares no action contract.
	bare, err := buildAppContext(loadRealBackendTarget(t, "laravel"), be)
	if err != nil {
		t.Fatalf("build app context without a wire: %v", err)
	}
	if len(bare.ActionGateRings) != len(SixRingSpec) {
		t.Fatalf("context without actions carries %d gate rings, want %d",
			len(bare.ActionGateRings), len(SixRingSpec))
	}
}
