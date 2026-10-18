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

// The fixture is one crud entity whose default form is narrowed by a path-less
// PS view (name + phone), plus a SECOND mode=edit page at its own route that
// names `level` — the field the overlay took off the default screen.
//
// This test is the end-to-end statement of the two halves of the batch:
//
//   - a second edit page compiles, with its own route and its own component
//     file, while the list keeps ONE edit entry pointing at the first edit
//     page (the pattern's);
//   - a declared page's field names are resolved against the page the PATTERN
//     emitted, so a path-less overlay cannot make a field unnameable.
//
// The byte-identity of crm's frontend/ and ir/ is not assertable from inside
// the repo (no committed baseline to diff against); it is verified by probe and
// recorded in docs/planning/integrate-sc-mini/reports/PS-extra-edit-page.md §4.
const extraEditPageFixture = "testdata/pspage/extra-edit-page"

func compileExtraEditPageFixture(t *testing.T) string {
	t.Helper()
	outputDir := t.TempDir()
	if _, err := compile.Run(compile.Options{
		InputDir:       extraEditPageFixture,
		OutputDir:      outputDir,
		TemplatesDir:   "../../templates",
		Pipeline:       compile.PipelineV2,
		BackendTarget:  "laravel",
		FrontendTarget: "vue-tdesign",
	}); err != nil {
		t.Fatalf("v2 compile of %s: %v", extraEditPageFixture, err)
	}
	return outputDir
}

func TestPSSecondEditPageCompilesWithOwnFileAndRoute(t *testing.T) {
	outputDir := compileExtraEditPageFixture(t)

	// The IR: four pages, and the fourth is the second edit page carrying the
	// path/mode/api of its declaration and — the point of the batch — `level`,
	// a field the overlay removed from the default form.
	var fe tir.Frontend
	body, err := os.ReadFile(filepath.Join(outputDir, "ir", "frontend.ir.yaml"))
	if err != nil {
		t.Fatalf("read frontend IR: %v", err)
	}
	if err := yaml.Unmarshal(body, &fe); err != nil {
		t.Fatalf("decode frontend IR: %v", err)
	}
	if len(fe.Pages) != 4 {
		t.Fatalf("pages = %d, want 4 (list + create + edit + the declared edit page)", len(fe.Pages))
	}
	extra := fe.Pages[3]
	if extra.Kind != "form" || extra.Path != "/customers/:id/addressEdit" || extra.API != "customers" || extra.Mode != "edit" {
		t.Fatalf("second edit page = %+v, want a form at /customers/:id/addressEdit with mode edit", extra)
	}
	if got := fieldNames(extra.Fields); strings.Join(got, ",") != "level,name" {
		t.Fatalf("second edit page fields = %v, want [level name] — its own declared set, including the field the overlay dropped", got)
	}
	// The default pages keep the overlay's narrowing: the declared page did not
	// leak its field set back into them.
	for _, p := range fe.Pages[:3] {
		if p.Kind != "form" {
			continue
		}
		if got := strings.Join(fieldNames(p.Fields), ","); got != "name,phone" {
			t.Errorf("default form page %s carries %s, want the overlay's [name phone]", p.Path, got)
		}
	}

	// The router: four routes, the first edit page keeping the create/edit
	// component and the declared page on a component of its own.
	router := readFileString(t, filepath.Join(outputDir, "frontend", "src", "router", "scc_routes.ts"))
	for _, want := range []string{
		"{ path: '/customers', component: CustomerList }",
		"{ path: '/customers/create', component: CustomerForm }",
		"{ path: '/customers/:id/edit', component: CustomerForm }",
		"{ path: '/customers/:id/addressEdit', component: CustomerAddressEditForm }",
	} {
		if !strings.Contains(router, want) {
			t.Errorf("router must carry %q\n--- router ---\n%s", want, router)
		}
	}

	// The components: two form files, each with its own field set. The default
	// one lost `level` to the overlay and the declared one never had `phone`.
	viewsDir := filepath.Join(outputDir, "frontend", "src", "views")
	for _, name := range []string{"CustomerList.vue", "CustomerForm.vue", "CustomerAddressEditForm.vue"} {
		if _, err := os.Stat(filepath.Join(viewsDir, name)); err != nil {
			t.Fatalf("expected %s in the artifact: %v", name, err)
		}
	}
	defaultForm := readFileString(t, filepath.Join(viewsDir, "CustomerForm.vue"))
	if strings.Contains(defaultForm, "form.level") {
		t.Errorf("CustomerForm.vue still binds form.level, but the overlay took level off the default form")
	}
	if !strings.Contains(defaultForm, "form.phone") {
		t.Errorf("CustomerForm.vue lost form.phone, which the overlay keeps")
	}
	extraForm := readFileString(t, filepath.Join(viewsDir, "CustomerAddressEditForm.vue"))
	if !strings.Contains(extraForm, "form.level") || !strings.Contains(extraForm, "form.name") {
		t.Errorf("CustomerAddressEditForm.vue must bind the declared field set (level, name):\n%s", extraForm)
	}
	if strings.Contains(extraForm, "form.phone") {
		t.Errorf("CustomerAddressEditForm.vue binds form.phone, which its declaration never listed")
	}

	// The list: one edit entry, and it is the FIRST edit page's path — the
	// declaration appended a page, it did not move the button.
	list := readFileString(t, filepath.Join(viewsDir, "CustomerList.vue"))
	if !strings.Contains(list, "router.push(`/customers/${row.id}/edit`)") {
		t.Errorf("the edit entry must still navigate to the pattern's edit page:\n%s", list)
	}
	if strings.Contains(list, "addressEdit") {
		t.Errorf("the list navigates to the declared second edit page; the entry is the first edit page's")
	}
	if got := strings.Count(list, ">编辑</t-link>"); got != 1 {
		t.Errorf("the list carries %d edit links, want exactly 1 (a second edit page is not a second row entry)", got)
	}
}

// fieldNames is the ordered field name list of a page, for comparing whole
// field sets in failure messages.
func fieldNames(fields []tir.PageField) []string {
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		out = append(out, f.Name)
	}
	return out
}
