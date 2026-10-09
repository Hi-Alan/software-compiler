package v2

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/tir2"
)

// S5-B service-render fixtures: the base fixture target gains the three
// service slots and overlays, and the backend IR gains one declared service.

const serviceManifestPatch = `paths:
  model: "app/Models/{{ .Model.Name }}.php"
  routes: "routes/api.php"
  service_contract: "app/Services/Generated/{{ .Class }}Contract.php"
  service_impl: "app/Services/{{ .Class }}.php"
  service_provider: "app/Providers/SccServiceProvider.php"
`

const serviceRegistry = `overlays:
  - {name: model, template: model.php.jet, scope: entity, slot: model}
  - {name: routes, template: routes.php.jet, scope: app, slot: routes}
  - {name: service_provider, template: provider.php.jet, scope: app, slot: service_provider}
  - {name: service_contract, template: contract.php.jet, scope: service, slot: service_contract}
  - {name: service_impl, template: impl.php.jet, scope: service, slot: service_impl, once: true}
columns:
  id: columns.php.jet
  string: columns.php.jet
  enum: columns.php.jet
  reference: columns.php.jet
  integer: columns.php.jet
  boolean: columns.php.jet
  principal: columns.php.jet
  timestamp: columns.php.jet
constraints:
  required: rule.php.jet
  string: rule.php.jet
actions:
  list: method.php.jet
  create: method.php.jet
  get: method.php.jet
  update: method.php.jet
  delete: method.php.jet
action_methods:
  list: index
  create: store
  get: show
  update: update
  delete: destroy
`

var serviceTemplates = map[string]string{
	"model.php.jet":    "model {{ .Model.Name }} {{ .ColumnsBody }}",
	"routes.php.jet":   "routes {{ .App.Name }}",
	"provider.php.jet": "provider{{ range .Services }} bind {{ .ContractClass }} => {{ .Class }}{{ end }}",
	"contract.php.jet": "contract {{ .Class }}Contract execute({{ range i, p := .Params }}{{ if i > 0 }}, {{ end }}{{ if p.Nullable }}?{{ end }}{{ p.PHPType }} ${{ p.PHPName }}{{ if p.Nullable }} = null{{ end }}{{ end }})",
	"impl.php.jet":     "impl {{ .Class }}",
	"columns.php.jet":  "column {{ .Name }}",
	"rule.php.jet":     "'rule'",
	"method.php.jet":   "method",
}

func serviceManifest() string {
	return strings.Replace(fixtureManifest, `paths:
  model: "app/Models/{{ .Model.Name }}.php"
  routes: "routes/api.php"
`, serviceManifestPatch, 1)
}

// serviceBackend extends the base fixture with one declared service.
func serviceBackend() *tir2.Backend {
	be := fixtureBackend()
	be.Services = []tir2.Service{{
		Name:     "sync_erp_order",
		Title:    "Sync ERP order",
		UsableIn: []string{"action_effect"},
		Inputs: []tir2.ServiceParam{
			{Name: "order", Type: "reference", Target: "Customer", Required: true},
			{Name: "note", Type: "string"},
		},
		Errors: []tir2.ServiceError{{Code: "ERP_UNAVAILABLE"}},
	}}
	return be
}

// TestServiceRenderContractImplAndProvider walks the full service surface:
// the contract and provider rewrite every build, the implementation is once,
// and the once path set contains the implementation only — the Generated/
// contract directory is never once territory.
func TestServiceRenderContractImplAndProvider(t *testing.T) {
	dir := writeFixtureTarget(t, serviceManifest(), serviceRegistry, serviceTemplates)
	r := loadFixture(t, dir)
	be := serviceBackend()
	outDir := t.TempDir()

	once, err := r.OnceOutputs(be)
	if err != nil {
		t.Fatalf("once outputs: %v", err)
	}
	if len(once) != 1 || once[0] != "backend/app/Services/SyncErpOrder.php" {
		t.Fatalf("once set must be exactly the impl file, got %v", once)
	}
	// The owner ruling for RFC-0019 §8: the Generated/ contract directory
	// must never appear in the once set. With per-service slots this holds
	// structurally — assert it so a future wildcard regression is caught.
	for _, p := range once {
		if strings.Contains(p, "Generated/") {
			t.Fatalf("Generated/ file in the once set: %s", p)
		}
	}

	out := NewWriter(outDir)
	res, err := r.RenderBackend(be, out)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if len(res.Seeded) != 1 || res.Seeded[0] != "backend/app/Services/SyncErpOrder.php" {
		t.Fatalf("impl must be seeded once, got %v", res.Seeded)
	}

	contract, err := os.ReadFile(filepath.Join(outDir, "backend/app/Services/Generated/SyncErpOrderContract.php"))
	if err != nil {
		t.Fatalf("contract: %v", err)
	}
	want := "contract SyncErpOrderContract execute(int $order, ?string $note = null)"
	if strings.TrimSpace(string(contract)) != want {
		t.Fatalf("contract body:\n got %q\nwant %q", strings.TrimSpace(string(contract)), want)
	}

	impl, err := os.ReadFile(filepath.Join(outDir, "backend/app/Services/SyncErpOrder.php"))
	if err != nil {
		t.Fatalf("impl: %v", err)
	}
	if strings.TrimSpace(string(impl)) != "impl SyncErpOrder" {
		t.Fatalf("impl body: %q", strings.TrimSpace(string(impl)))
	}

	provider, err := os.ReadFile(filepath.Join(outDir, "backend/app/Providers/SccServiceProvider.php"))
	if err != nil {
		t.Fatalf("provider: %v", err)
	}
	if strings.TrimSpace(string(provider)) != "provider bind SyncErpOrderContract => SyncErpOrder" {
		t.Fatalf("provider body: %q", strings.TrimSpace(string(provider)))
	}

	// The once file's second render preserves the developer's bytes.
	if err := os.WriteFile(filepath.Join(outDir, "backend/app/Services/SyncErpOrder.php"), []byte("developer bytes"), 0o644); err != nil {
		t.Fatal(err)
	}
	res2, err := r.RenderBackend(be, NewWriter(outDir))
	if err != nil {
		t.Fatalf("second render: %v", err)
	}
	if len(res2.Preserved) != 1 || res2.Preserved[0] != "backend/app/Services/SyncErpOrder.php" {
		t.Fatalf("second render must preserve the impl, got %v", res2.Preserved)
	}
	body, err := os.ReadFile(filepath.Join(outDir, "backend/app/Services/SyncErpOrder.php"))
	if err != nil || string(body) != "developer bytes" {
		t.Fatalf("developer bytes must survive, got %q (%v)", string(body), err)
	}
}

// A service whose declared type the target cannot spell fails the build —
// never renders an empty spelling (the tir2 spelling ban's render-side twin).
func TestServiceRenderRejectsUnspellableType(t *testing.T) {
	dir := writeFixtureTarget(t, serviceManifest(), serviceRegistry, serviceTemplates)
	r := loadFixture(t, dir)
	be := serviceBackend()
	// The fixture vocabulary has no `quantity` entry.
	be.Services[0].Inputs[1].Type = "quantity"
	_, err := r.RenderBackend(be, NewWriter(t.TempDir()))
	if err == nil || !strings.Contains(err.Error(), "service sync_erp_order") {
		t.Fatalf("unspellable param type must fail the build naming the service, got %v", err)
	}
}
