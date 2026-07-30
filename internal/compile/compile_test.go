package compile_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/buildinfo"
	"github.com/Alan/SoftwareCompiler/internal/compile"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"gopkg.in/yaml.v3"
)

func TestLowerCRMGolden(t *testing.T) {
	normalized, err := compile.Normalize("../../examples/crm")
	if err != nil {
		t.Fatal(err)
	}
	capability, err := compile.ExpandOnly("../../examples/crm")
	if err != nil {
		t.Fatal(err)
	}
	backend, frontend, err := compile.LowerOnly("../../examples/crm")
	if err != nil {
		t.Fatal(err)
	}

	assertYAMLFile(t, "../../testdata/crm/business.ir.normalized.yaml", normalized.Business)
	assertYAMLFile(t, "../../testdata/crm/capability.ir.yaml", capability)
	assertYAMLFile(t, "../../testdata/crm/backend.ir.yaml", backend)
	assertYAMLFile(t, "../../testdata/crm/frontend.ir.yaml", frontend)
}

func TestLowerQuoteToCashGolden(t *testing.T) {
	normalized, err := compile.Normalize("../../conformance/level-1/quote-to-cash/input")
	if err != nil {
		t.Fatal(err)
	}
	capability, err := compile.ExpandOnly("../../conformance/level-1/quote-to-cash/input")
	if err != nil {
		t.Fatal(err)
	}
	backend, frontend, err := compile.LowerOnly("../../conformance/level-1/quote-to-cash/input")
	if err != nil {
		t.Fatal(err)
	}

	assertYAMLFile(t, "../../conformance/level-1/quote-to-cash/expected/business.ir.normalized.yaml", normalized.Business)
	assertYAMLFile(t, "../../conformance/level-1/quote-to-cash/expected/capability.ir.yaml", capability)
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
		"ir/diagnostics.json",
		"ir/business.ir.normalized.yaml",
		"ir/conformance.yaml",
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
			if !strings.HasPrefix(name, "20000101000000_") {
				t.Fatalf("customer migration name is not deterministic: %s", name)
			}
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

	assertDiagnosticsFile(t, filepath.Join(out, "ir/diagnostics.json"), nil)
	assertYAMLFile(t, filepath.Join(out, "ir/conformance.yaml"), buildinfo.CurrentDeclaration())
}

func TestQuoteToCashDiagnosticsGolden(t *testing.T) {
	out := t.TempDir()
	result, err := compile.Run(compile.Options{
		InputDir:       "../../conformance/level-1/quote-to-cash/input",
		OutputDir:      out,
		TemplatesDir:   "../../templates",
		BackendTarget:  "laravel",
		FrontendTarget: "vue-tdesign",
	})
	if err != nil {
		t.Fatal(err)
	}

	expectedBytes, err := os.ReadFile("../../conformance/level-1/quote-to-cash/expected/diagnostics.json")
	if err != nil {
		t.Fatal(err)
	}
	var expected []diagnostic.Diagnostic
	if err := json.Unmarshal(expectedBytes, &expected); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(result.Diagnostics, expected) {
		t.Fatalf("diagnostics mismatch\nwant: %#v\ngot:  %#v", expected, result.Diagnostics)
	}
	assertDiagnosticsFile(t, filepath.Join(out, "ir/diagnostics.json"), expected)

	quoteLineController, err := os.ReadFile(filepath.Join(
		out,
		"backend/app/Http/Controllers/Api/QuoteLineController.php",
	))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(quoteLineController), "where('name'") {
		t.Fatal("QuoteLine controller searches a non-existent name column")
	}
	if !strings.Contains(string(quoteLineController), "where('qty'") {
		t.Fatal("QuoteLine controller should use its first searchable scalar field")
	}
}

func TestCompileIsDeterministic(t *testing.T) {
	root := t.TempDir()
	first := filepath.Join(root, "first")
	second := filepath.Join(root, "second")
	options := compile.Options{
		InputDir:       "../../examples/crm",
		TemplatesDir:   "../../templates",
		BackendTarget:  "laravel",
		FrontendTarget: "vue-tdesign",
	}
	options.OutputDir = first
	if _, err := compile.Run(options); err != nil {
		t.Fatal(err)
	}
	options.OutputDir = second
	if _, err := compile.Run(options); err != nil {
		t.Fatal(err)
	}

	firstFiles := readTree(t, first)
	secondFiles := readTree(t, second)
	if !reflect.DeepEqual(firstFiles, secondFiles) {
		t.Fatal("two compiles of the same input produced different output trees")
	}
}

func assertYAMLFile(t *testing.T, path string, got any) {
	t.Helper()
	gotBytes, err := yaml.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		if werr := os.WriteFile(path, gotBytes, 0o644); werr != nil {
			t.Fatal(werr)
		}
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	wantBytes, err := os.ReadFile(path)
	if err != nil {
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

func assertDiagnosticsFile(t *testing.T, path string, expected []diagnostic.Diagnostic) {
	t.Helper()
	if expected == nil {
		expected = []diagnostic.Diagnostic{}
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var got []diagnostic.Diagnostic
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, expected) {
		t.Fatalf("diagnostics file mismatch\nwant: %#v\ngot:  %#v", expected, got)
	}
}

func readTree(t *testing.T, root string) map[string][]byte {
	t.Helper()
	files := map[string][]byte{}
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		files[relative] = bytes.Clone(body)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}
