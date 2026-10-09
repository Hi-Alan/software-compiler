package v2

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/tir2"
)

// S5-B export-render fixtures: the base fixture target gains the export
// method fragment and the export slot wiring, and the backend endpoint
// carries one lowered export projection.

const exportRegistryPatch = `overlays:
  - {name: model, template: model.php.jet, scope: entity, slot: model}
  - {name: controller, template: controller.php.jet, scope: entity, slot: controller}
  - {name: routes, template: routes.php.jet, scope: app, slot: routes}
actions:
  list: method.php.jet
  create: method.php.jet
  get: method.php.jet
  update: method.php.jet
  delete: method.php.jet
columns:
  id: columns.php.jet
  string: columns.php.jet
  enum: columns.php.jet
  reference: columns.php.jet
  integer: columns.php.jet
  boolean: columns.php.jet
  principal: columns.php.jet
  timestamp: columns.php.jet
action_methods:
  list: index
  create: store
  get: show
  update: update
  delete: destroy
export:
  csv: export_method.php.jet
`

var exportTemplates = map[string]string{
	"model.php.jet":         "model {{ .Model.Name }} {{ .ColumnsBody }}",
	"controller.php.jet":    "controller {{ .Controller.Name }} {{ .MethodsBody }}",
	"routes.php.jet":        "routes{{ range .ExportRoutes }} export-route {{ .Path }} => {{ .Controller }}{{ end }}{{ range .Routes }} resource {{ .Path }}{{ end }}",
	"export_method.php.jet": "export-method({{ .Export.ModelName }}, {{ .Export.FileName }}{{ range .Export.Columns }}, col:{{ .Column }}{{ if .ReadableBy }}[{{ range i, r := .ReadableBy }}{{ if i > 0 }},{{ end }}{{ r }}{{ end }}]{{ end }}{{ end }}{{ if .Export.Range }}, range:{{ .Export.Range.Column }}{{ end }})",
	"columns.php.jet":       "column {{ .Name }}",
	"rule.php.jet":          "'rule'",
	"method.php.jet":        "method",
}

var exportManifest = strings.Replace(fixtureManifest, `paths:
  model: "app/Models/{{ .Model.Name }}.php"
  routes: "routes/api.php"
`, `paths:
  model: "app/Models/{{ .Model.Name }}.php"
  controller: "app/Http/Controllers/{{ .Model.Name }}Controller.php"
  routes: "routes/api.php"
`, 1)

// exportBackend is the base fixture endpoint carrying a lowered export
// projection — the column set is already L1-pruned by the lowering, so the
// render asserts the artifact spells exactly what it was handed.
func exportBackend() *tir2.Backend {
	be := fixtureBackend()
	ep := &be.Endpoints[0]
	ep.Export = &tir2.ExportEndpoint{
		Path:   "customers/export",
		Format: "csv",
		Columns: []tir2.ExportColumn{
			{Field: "name", Column: "name", Type: "string"},
			{Field: "level", Column: "level", Type: "enum", ReadableBy: []string{"manager"}},
			{Field: "secret", Column: "secret", Type: "string"},
		},
		Filters: []string{"level"},
		Range: &tir2.ExportRangeKey{
			Column:  "created_at",
			Default: "this_week",
			Ranges:  []tir2.Range{{Name: "this_week", Period: "week", From: tir2.Bound{Anchor: tir2.AnchorWeek}, To: tir2.Bound{Anchor: tir2.AnchorWeek, Days: 7}}},
		},
	}
	return be
}

// The export route registers before the resource block (the shadowing
// lesson), the method fragment reads the pruned column facts, and the
// restricted column carries its readable-by role set.
func TestExportRenderRouteAndMethod(t *testing.T) {
	dir := writeFixtureTarget(t, exportManifest, exportRegistryPatch, exportTemplates)
	r := loadFixture(t, dir)
	outDir := t.TempDir()
	if _, err := r.RenderBackend(exportBackend(), NewWriter(outDir)); err != nil {
		t.Fatalf("render: %v", err)
	}

	routes, err := os.ReadFile(filepath.Join(outDir, "backend/routes/api.php"))
	if err != nil {
		t.Fatalf("routes: %v", err)
	}
	body := string(routes)
	exportIdx := strings.Index(body, "export-route customers/export")
	resourceIdx := strings.Index(body, "resource customers")
	if exportIdx < 0 || resourceIdx < 0 {
		t.Fatalf("routes missing the export or resource block: %q", body)
	}
	if exportIdx > resourceIdx {
		t.Fatalf("the export route must register before the apiResource block: %q", body)
	}

	controller, err := os.ReadFile(filepath.Join(outDir, "backend/app/Http/Controllers/CustomerController.php"))
	if err != nil {
		t.Fatalf("controller: %v", err)
	}
	want := "controller CustomerController methodmethodmethodmethodmethodexport-method(Customer, customer-export.csv, col:name, col:level[manager], col:secret, range:created_at)"
	if strings.TrimSpace(string(controller)) != want {
		t.Fatalf("export method:\n got %q\nwant %q", strings.TrimSpace(string(controller)), want)
	}
}
