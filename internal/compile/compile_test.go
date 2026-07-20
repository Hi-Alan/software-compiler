package compile_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/compile"
	"gopkg.in/yaml.v3"
)

func TestLowerCRMGolden(t *testing.T) {
	backend, frontend, err := compile.LowerOnly("../../examples/crm")
	if err != nil {
		t.Fatal(err)
	}

	assertYAMLFile(t, "../../testdata/crm/backend.ir.yaml", backend)
	assertYAMLFile(t, "../../testdata/crm/frontend.ir.yaml", frontend)
}

func TestLowerQuoteToCashGolden(t *testing.T) {
	backend, frontend, err := compile.LowerOnly("../../conformance/level-1/quote-to-cash/input")
	if err != nil {
		t.Fatal(err)
	}

	assertYAMLFile(t, "../../conformance/level-1/quote-to-cash/expected/backend.ir.yaml", backend)
	assertYAMLFile(t, "../../conformance/level-1/quote-to-cash/expected/frontend.ir.yaml", frontend)
}

func TestCompileRejectsUnknownBackend(t *testing.T) {
	_, err := compile.Run(compile.Options{
		InputDir:      "../../examples/crm",
		OutputDir:     t.TempDir(),
		TemplatesDir:  "../../templates",
		BackendTarget: "nestjs",
	})
	if err == nil || !strings.Contains(err.Error(), "unsupported backend") {
		t.Fatalf("expected unsupported backend error, got %v", err)
	}
}

func TestCompileRendersFiles(t *testing.T) {
	out := t.TempDir()
	_, err := compile.Run(compile.Options{
		InputDir:       "../../examples/crm",
		OutputDir:      out,
		TemplatesDir:   "../../templates",
		BackendTarget:  "laravel",
		FrontendTarget: "vue-tdesign",
	})
	if err != nil {
		t.Fatal(err)
	}

	mustExist := []string{
		"ir/capability.ir.yaml",
		"ir/backend.ir.yaml",
		"ir/frontend.ir.yaml",
		"backend/app/Models/Customer.php",
		"backend/app/Models/Contact.php",
		"backend/app/Http/Controllers/Api/CustomerController.php",
		"backend/app/Http/Requests/Customer/StoreCustomerRequest.php",
		"backend/app/Http/Requests/Customer/UpdateCustomerRequest.php",
		"backend/app/Http/Requests/Contact/StoreContactRequest.php",
		"backend/app/Http/Resources/CustomerResource.php",
		"backend/app/Http/Resources/ContactResource.php",
		"backend/routes/api.php",
		"backend/routes/scc_api.php",
		"frontend/src/views/CustomerList.vue",
		"frontend/src/views/CustomerForm.vue",
		"frontend/src/views/ContactList.vue",
		"frontend/src/api/customers.ts",
		"frontend/src/config/menu.ts",
		"frontend/src/config/scc_menu.ts",
		"frontend/src/router/index.ts",
		"frontend/src/router/scc_routes.ts",
	}
	for _, p := range mustExist {
		if _, err := os.Stat(filepath.Join(out, p)); err != nil {
			t.Errorf("missing %s: %v", p, err)
		}
	}

	ctrl, err := os.ReadFile(filepath.Join(out, "backend/app/Http/Controllers/Api/CustomerController.php"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(ctrl), "$request->all()") {
		t.Fatal("controller still uses $request->all()")
	}
	if !strings.Contains(string(ctrl), "StoreCustomerRequest") {
		t.Fatal("controller missing StoreCustomerRequest")
	}
	if !strings.Contains(string(ctrl), "Customer $customer") {
		t.Fatal("controller missing route model binding")
	}

	apiEntry, err := os.ReadFile(filepath.Join(out, "backend/routes/api.php"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(apiEntry), "scc_api.php") {
		t.Fatal("routes/api.php should require scc_api.php")
	}

	routes, err := os.ReadFile(filepath.Join(out, "backend/routes/scc_api.php"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(routes), "->parameters(['customers' => 'customer'])") {
		t.Fatal("scc_api routes missing parameters binding for customers")
	}
	if !strings.Contains(string(routes), "->only([") {
		t.Fatal("scc_api routes missing only([...])")
	}

	routerEntry, err := os.ReadFile(filepath.Join(out, "frontend/src/router/index.ts"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(routerEntry), "scc_routes") {
		t.Fatal("router/index.ts should import scc_routes")
	}

	sccRoutes, err := os.ReadFile(filepath.Join(out, "frontend/src/router/scc_routes.ts"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(sccRoutes), "CustomerList") {
		t.Fatal("scc_routes missing CustomerList")
	}

	menuEntry, err := os.ReadFile(filepath.Join(out, "frontend/src/config/menu.ts"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(menuEntry), "scc_menu") {
		t.Fatal("menu.ts should re-export scc_menu")
	}

	migDir := filepath.Join(out, "backend/database/migrations")
	entries, err := os.ReadDir(migDir)
	if err != nil {
		t.Fatal(err)
	}
	var foundCustomers, foundContacts bool
	var customersBody, contactsBody string
	for _, e := range entries {
		name := e.Name()
		body, err := os.ReadFile(filepath.Join(migDir, name))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(name, "create_customers_table") {
			foundCustomers = true
			customersBody = string(body)
		}
		if strings.Contains(name, "create_contacts_table") {
			foundContacts = true
			contactsBody = string(body)
		}
	}
	if !foundCustomers || !foundContacts {
		t.Fatalf("migrations missing: customers=%v contacts=%v", foundCustomers, foundContacts)
	}
	if !strings.Contains(customersBody, "->index(['name'])") {
		t.Fatal("customers migration missing name index")
	}
	if !strings.Contains(contactsBody, "constrained('customers')") {
		t.Fatal("contacts migration missing FK constrained(customers)")
	}

	provider, err := os.ReadFile(filepath.Join(out, "backend/app/Providers/AppServiceProvider.php"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(provider), "JsonResource::withoutWrapping()") {
		t.Fatal("AppServiceProvider missing withoutWrapping")
	}
}

func assertYAMLFile(t *testing.T, path string, got any) {
	t.Helper()
	gotBytes, err := yaml.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	wantBytes, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, gotBytes, 0o644); err != nil {
				t.Fatal(err)
			}
			t.Logf("wrote golden %s — re-run test", path)
			return
		}
		t.Fatal(err)
	}
	var want any
	var gotNode any
	if err := yaml.Unmarshal(wantBytes, &want); err != nil {
		t.Fatal(err)
	}
	if err := yaml.Unmarshal(gotBytes, &gotNode); err != nil {
		t.Fatal(err)
	}
	wantNorm, _ := yaml.Marshal(want)
	gotNorm, _ := yaml.Marshal(gotNode)
	if string(wantNorm) != string(gotNorm) {
		t.Fatalf("golden mismatch for %s\nWANT:\n%s\nGOT:\n%s", path, wantNorm, gotNorm)
	}
}
