package compile_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/compile"
	"github.com/Alan/SoftwareCompiler/internal/tir"
	"gopkg.in/yaml.v3"
)

// The fixture is one crud entity plus a presentation.yaml that declares a THIRD
// form page of it — own route, own API entry, own field set. This test is the
// end-to-end statement of the feature: the page reaches the router, it gets its
// own component file, and the pages the pattern emits are untouched.
//
// The default-name half of the contract (crm's frontend/ and ir/ byte
// identical to before the feature) is not assertable from inside the repo —
// there is no committed baseline to diff against — so it is verified by probe
// and recorded in docs/planning/integrate-sc-mini/reports/PS-extra-page.md §4
// rather than claimed here.
const extraPageFixture = "testdata/pspage/extra-form-page"

func compileExtraPageFixture(t *testing.T, inputDir string) string {
	t.Helper()
	outputDir := t.TempDir()
	if _, err := compile.Run(compile.Options{
		InputDir:       inputDir,
		OutputDir:      outputDir,
		TemplatesDir:   "../../templates",
		Pipeline:       compile.PipelineV2,
		BackendTarget:  "laravel",
		FrontendTarget: "vue-tdesign",
	}); err != nil {
		t.Fatalf("v2 compile of %s: %v", inputDir, err)
	}
	return outputDir
}

func TestPSAdditionalPageReachesRouteAndOwnComponent(t *testing.T) {
	outputDir := compileExtraPageFixture(t, extraPageFixture)

	// The IR first: four pages, and the fourth is the declared page, carrying
	// the path and API the declaration stated rather than a derived pair.
	var fe tir.Frontend
	body, err := os.ReadFile(filepath.Join(outputDir, "ir", "frontend.ir.yaml"))
	if err != nil {
		t.Fatalf("read frontend IR: %v", err)
	}
	if err := yaml.Unmarshal(body, &fe); err != nil {
		t.Fatalf("decode frontend IR: %v", err)
	}
	if len(fe.Pages) != 4 {
		t.Fatalf("pages = %d, want 4 (list + create + edit + the declared page)", len(fe.Pages))
	}
	extra := fe.Pages[3]
	if extra.Kind != "form" || extra.Path != "/customers/import" || extra.API != "customers" || extra.Mode != "create" {
		t.Fatalf("additional page = %+v, want form at /customers/import on the customers API entry", extra)
	}
	if len(extra.Fields) != 2 || extra.Fields[0].Name != "name" || extra.Fields[1].Name != "phone" {
		t.Fatalf("additional page fields = %+v, want its own two-field set", extra.Fields)
	}
	// The pages the pattern emitted keep their own paths.
	for _, want := range []string{"/customers", "/customers/create", "/customers/:id/edit"} {
		found := false
		for _, p := range fe.Pages {
			if p.Path == want {
				found = true
			}
		}
		if !found {
			t.Errorf("default page %s is missing from the IR", want)
		}
	}

	// The router: every page has a route, including the declared one.
	router := readFileString(t, filepath.Join(outputDir, "frontend", "src", "router", "scc_routes.ts"))
	for _, want := range []string{
		"{ path: '/customers', component: CustomerList }",
		"{ path: '/customers/create', component: CustomerForm }",
		"{ path: '/customers/:id/edit', component: CustomerForm }",
		"{ path: '/customers/import', component: CustomerImportForm }",
	} {
		if !strings.Contains(router, want) {
			t.Errorf("router must carry %q\n--- router ---\n%s", want, router)
		}
	}

	// The components: the additional page has its own file, and the default
	// form file still carries the create/edit field set (level) that the
	// additional page does not declare.
	viewsDir := filepath.Join(outputDir, "frontend", "src", "views")
	for _, name := range []string{"CustomerList.vue", "CustomerForm.vue", "CustomerImportForm.vue"} {
		if _, err := os.Stat(filepath.Join(viewsDir, name)); err != nil {
			t.Fatalf("expected %s in the artifact: %v", name, err)
		}
	}
	if form := readFileString(t, filepath.Join(viewsDir, "CustomerForm.vue")); !strings.Contains(form, "level") {
		t.Errorf("CustomerForm.vue lost the create/edit field set (level):\n%s", form)
	}
	extraForm := readFileString(t, filepath.Join(viewsDir, "CustomerImportForm.vue"))
	if strings.Contains(extraForm, "level") {
		t.Errorf("CustomerImportForm.vue carries a field its declaration never listed:\n%s", extraForm)
	}
}

// TestPSAdditionalPageRefusesDuplicatePath is the same fixture with the
// declaration written twice: the build must fail and name both views, because a
// router holds one entry per path and the second page would otherwise be
// unreachable while the compiler reported success.
func TestPSAdditionalPageRefusesDuplicatePath(t *testing.T) {
	dir := t.TempDir()
	copyFixtureFile(t, filepath.Join(extraPageFixture, "business.ir.yaml"), filepath.Join(dir, "business.ir.yaml"))
	spec := readFileString(t, filepath.Join(extraPageFixture, "presentation.yaml"))
	spec += `
  - id: customer.form.import_again
    entity: Customer
    kind: form
    mode: create
    path: /customers/import
    api: customers
    fields: [name]
`
	if err := os.WriteFile(filepath.Join(dir, "presentation.yaml"), []byte(spec), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := compile.Run(compile.Options{
		InputDir:       dir,
		OutputDir:      t.TempDir(),
		TemplatesDir:   "../../templates",
		Pipeline:       compile.PipelineV2,
		BackendTarget:  "laravel",
		FrontendTarget: "vue-tdesign",
	})
	if err == nil {
		t.Fatal("two views declaring one page path must fail the build")
	}
	for _, want := range []string{"PRES-001", "/customers/import", "customer.form.import", "customer.form.import_again"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q must name %q", err, want)
		}
	}
}

// sameFieldsExtraPageFixture is the same shape as extraPageFixture except that
// the declared page states the create page's field set — same names, same
// order. Before this batch that made the page indistinguishable from the
// default form, so it was rendered into CustomerForm.vue; the declaration says
// otherwise.
const sameFieldsExtraPageFixture = "testdata/pspage/extra-same-fields-page"

// TestPSAdditionalPageWithDefaultContentKeepsOwnComponent is the fixture whose
// page is the default form's content at another route.
//
// Nothing in the emitted page DIFFERS from CustomerForm.vue — same fields, same
// widgets, same handlers — so no content-derived rule can give it its own file.
// The independent file is explicable only by the page's origin (the marker
// presentation.projectPagesV2 sets), which is what this test pins end to end.
func TestPSAdditionalPageWithDefaultContentKeepsOwnComponent(t *testing.T) {
	outputDir := compileExtraPageFixture(t, sameFieldsExtraPageFixture)

	router := readFileString(t, filepath.Join(outputDir, "frontend", "src", "router", "scc_routes.ts"))
	wantRoute := "{ path: '/customers/quick-add', component: CustomerQuickAddForm },"
	if !strings.Contains(router, wantRoute) {
		t.Fatalf("router must carry %q\n--- router ---\n%s", wantRoute, router)
	}
	// The negative that makes the assertion above about the DECLARATION: the
	// scc_routes.ts.jet template renders `component: <Name>` exactly once per
	// route, so this string can only come from a folded-in route.
	if strings.Contains(router, "{ path: '/customers/quick-add', component: CustomerForm }") {
		t.Errorf("the declared page was mounted on the default form's component\n--- router ---\n%s", router)
	}
	// The create/edit pair keeps the default component and its own routes.
	for _, want := range []string{
		"{ path: '/customers/create', component: CustomerForm },",
		"{ path: '/customers/:id/edit', component: CustomerForm },",
	} {
		if !strings.Contains(router, want) {
			t.Errorf("router must carry %q\n--- router ---\n%s", want, router)
		}
	}

	viewsDir := filepath.Join(outputDir, "frontend", "src", "views")
	if _, err := os.Stat(filepath.Join(viewsDir, "CustomerQuickAddForm.vue")); err != nil {
		t.Fatalf("the declared page has no component file of its own: %v", err)
	}
	// The default file was not overwritten: it still carries `level`, the
	// third field of the create/edit set.
	if form := readFileString(t, filepath.Join(viewsDir, "CustomerForm.vue")); !strings.Contains(form, "level") {
		t.Errorf("CustomerForm.vue lost the create/edit field set (level):\n%s", form)
	}
}

func copyFixtureFile(t *testing.T, src, dst string) {
	t.Helper()
	body, err := os.ReadFile(src)
	if err != nil {
		t.Fatalf("read %s: %v", src, err)
	}
	if err := os.WriteFile(dst, body, 0o644); err != nil {
		t.Fatalf("write %s: %v", dst, err)
	}
}
