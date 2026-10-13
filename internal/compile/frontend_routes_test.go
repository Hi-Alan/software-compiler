package compile_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/compile"
	"github.com/Alan/SoftwareCompiler/internal/tir2"
	"gopkg.in/yaml.v3"
)

// The R23 route-convergence test. The routes overlay used to emit the create
// and edit route for every list page unconditionally, while the crud pattern
// lowers a form page only for the verbs the entity's `actions:` subset
// exposes (RFC-0020 §5). The two disagreed the moment a crud entity dropped
// `create` or `update`, and the router then carried routes (and component
// imports) for pages that do not exist.
//
// This is the first v2 corpus that exercises it: testdata/frontendroutes/
// route-converge declares three crud hosts whose subsets make the page sets
// differ (create-only / edit-only / list-only). The assertion is on the
// rendered router's content — the route table and the component imports —
// read straight from the compiled artifact, so it fails for the right reason
// (a route present with no page behind it) rather than on a count or on the
// compile succeeding.
//
// Everything else in the tree gives every crud entity all five verbs, so the
// route/pages agreement held there by coincidence; the fixture is the
// negative that removes the coincidence.
func TestFrontendRoutesConvergeWithPages(t *testing.T) {
	const fixture = "testdata/frontendroutes/route-converge"
	outputDir := t.TempDir()
	if _, err := compile.Run(compile.Options{
		InputDir:       fixture,
		OutputDir:      outputDir,
		TemplatesDir:   "../../templates",
		Pipeline:       compile.PipelineV2,
		BackendTarget:  "laravel",
		FrontendTarget: "vue-tdesign",
	}); err != nil {
		t.Fatalf("v2 compile of the route-converge fixture: %v", err)
	}

	// First prove the fixture is a real negative: the IR's page set must
	// actually diverge from the create+edit pair, or the route assertions
	// below would hold vacuously. Read the lowered frontend IR, not the
	// input, so the fixture's intent and the pipeline's product are tied.
	pages := readFrontendPages(t, filepath.Join(outputDir, "ir", "frontend.ir.v2.yaml"))
	wantPages := map[string][]string{
		"Order":   {"list", "create"},
		"Ticket":  {"list", "edit"},
		"Catalog": {"list"},
	}
	for entity, want := range wantPages {
		got := pages[entity]
		if strings.Join(got, ",") != strings.Join(want, ",") {
			t.Fatalf("fixture is not the negative it claims: %s lowered modes %v, want %v",
				entity, got, want)
		}
	}
	// Catalog is the case with no form page at all; without it a template
	// that kept emitting both form routes for every list page would still
	// pass the create/edit assertions. Its mode list is asserted above to be
	// exactly {"list"}, so a form page appearing here fails there.

	routes := readFileString(t, filepath.Join(outputDir, "frontend", "src", "router", "scc_routes.ts"))

	// Each route line and each Form import must exist iff the IR lowered the
	// page it points at. A missing route is as much a defect as an extra one
	// (the button/link would 404), so both directions are asserted.
	for _, tc := range []struct {
		what string
		x    string
		want int
	}{
		// Order: create exposed, update dropped.
		{"Order list route", "{ path: '/orders', component: OrderList }", 1},
		{"Order create route", "{ path: '/orders/create', component: OrderForm }", 1},
		{"Order edit route (update dropped => no edit page)", "'/orders/:id/edit'", 0},
		{"Order Form import", "import OrderForm from '@/views/OrderForm.vue'", 1},

		// Ticket: update exposed, create dropped.
		{"Ticket list route", "{ path: '/tickets', component: TicketList }", 1},
		{"Ticket edit route", "{ path: '/tickets/:id/edit', component: TicketForm }", 1},
		{"Ticket create route (create dropped => no create page)", "'/tickets/create'", 0},
		{"Ticket Form import", "import TicketForm from '@/views/TicketForm.vue'", 1},

		// Catalog: list only.
		{"Catalog list route", "{ path: '/catalogs', component: CatalogList }", 1},
		{"Catalog create route (list-only => no form page)", "'/catalogs/create'", 0},
		{"Catalog edit route (list-only => no form page)", "'/catalogs/:id/edit'", 0},
		{"Catalog Form import (no form page => no import)", "CatalogForm", 0},
	} {
		if got := strings.Count(routes, tc.x); got != tc.want {
			t.Errorf("scc_routes.ts: %s appears %d time(s), want %d\nneedle: %s\n--- rendered ---\n%s",
				tc.what, got, tc.want, tc.x, routes)
		}
	}

	// The landing redirect still names the first list page: convergence must
	// not disturb the list surface the app boots on.
	if !strings.Contains(routes, "{ path: '/', redirect: '/orders' }") {
		t.Errorf("landing redirect must still point at the first list page:\n%s", routes)
	}
}

// readFrontendPages returns, for each entity, the ordered form modes
// (create|edit) it lowers; list-only entities map to {"list"}. It reads the
// lowered frontend IR so the route assertion is tied to the pipeline's
// product rather than to the input text.
func readFrontendPages(t *testing.T, path string) map[string][]string {
	t.Helper()
	var fe tir2.Frontend
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read frontend IR: %v", err)
	}
	if err := yaml.Unmarshal(body, &fe); err != nil {
		t.Fatalf("decode frontend IR: %v", err)
	}
	out := map[string][]string{}
	for _, p := range fe.Pages {
		switch p.Kind {
		case "list":
			out[p.Entity] = append(out[p.Entity], "list")
		case "form":
			out[p.Entity] = append(out[p.Entity], p.Mode)
		}
	}
	return out
}

func readFileString(t *testing.T, path string) string {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(body)
}
