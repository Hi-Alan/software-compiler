package v2

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/projection/wire"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// These tests pin the render half of the additional-page work: a page whose
// content differs from its sibling form pages gets a component FILE of its
// own, while the entity's default `<Entity>Form.vue` keeps its name and its
// content byte for byte.
//
// The rule that decides which page keeps the default name is pageStems; the
// invariant that makes it safe is that the router's import and the writer's
// path resolve through the same stem, so a page can never be imported from a
// file nothing writes.

// extraImportPage is a third form page of Customer: same entity, own route,
// own (smaller) field set — the shape a presentation view with a `path`
// produces.
func extraImportPage() tir.Page {
	return tir.Page{
		Kind:   "form",
		Mode:   "create",
		Entity: "Customer",
		Label:  "客户",
		Path:   "/customers/import",
		API:    "customers",
		Fields: []tir.PageField{
			{Name: "name", Label: "名称", Type: "string", Required: true},
			{Name: "budget", Label: "预算", Type: "money"},
		},
	}
}

// TestPageStemsKeepsTheDefaultFileAndNamesAdditionalPages pins the stem rule
// on the fixture page set: list and the create/edit pair keep the entity's own
// files, and only the page that renders something else gets a stem.
func TestPageStemsKeepsTheDefaultFileAndNamesAdditionalPages(t *testing.T) {
	r := loadRealFrontendTarget(t, "vue-tdesign")

	fe := fixtureFrontend()
	fe.Pages = append(fe.Pages, extraImportPage())

	stems := pageStems(fe)
	want := []string{"", "", "", "Import"}
	for i, w := range want {
		if stems[i] != w {
			t.Errorf("page %s stem = %q, want %q", fe.Pages[i].Path, stems[i], w)
		}
	}

	components := make([]string, len(fe.Pages))
	for i := range fe.Pages {
		name, err := frontendPageComponent(r.Target, &fe.Pages[i], stems[i])
		if err != nil {
			t.Fatalf("component for %s: %v", fe.Pages[i].Path, err)
		}
		components[i] = name
	}
	// The create and edit pages are ONE component (they render the same thing),
	// and the additional page is its own. A create/edit split here would mean
	// the stem rule had started naming pages that did not need naming.
	wantComponents := []string{"CustomerList", "CustomerForm", "CustomerForm", "CustomerImportForm"}
	if strings.Join(components, ",") != strings.Join(wantComponents, ",") {
		t.Fatalf("components = %v, want %v", components, wantComponents)
	}
}

// TestFrontendAdditionalPageGetsItsOwnFileAndRoute is the end-to-end render:
// the route is there, the page has its own .vue, the default .vue is untouched,
// and every import in the router names a file the writer actually wrote.
func TestFrontendAdditionalPageGetsItsOwnFileAndRoute(t *testing.T) {
	r := loadRealFrontendTarget(t, "vue-tdesign")
	r.SetWire(fixtureWire())

	be := fixtureFrontendBackend()
	fe := fixtureFrontend()
	fe.Pages = append(fe.Pages, extraImportPage())

	// The list's "new" entry still points at the pattern's create page: a
	// second create page does not silently become the entry's destination.
	contexts, err := buildFrontendPageContexts(r, fe, be)
	if err != nil {
		t.Fatalf("page contexts: %v", err)
	}
	if got := listContextOf(t, contexts).CreatePath; got != "/customers/create" {
		t.Errorf("list CreatePath = %q, want the pattern's create page /customers/create", got)
	}

	out := NewWriter(t.TempDir())
	if _, err := r.RenderFrontend(fe, be, out); err != nil {
		t.Fatalf("render frontend: %v", err)
	}

	viewsDir := filepath.Join(out.root, "frontend", "src", "views")
	routes := readFileString(t, filepath.Join(out.root, "frontend", "src", "router", "scc_routes.ts"))

	// The route is the page's own path, mounted on its own component.
	wantRoute := "{ path: '/customers/import', component: CustomerImportForm },"
	if !strings.Contains(routes, wantRoute) {
		t.Errorf("router must carry %q\n--- router ---\n%s", wantRoute, routes)
	}

	// The import and the emitted file are one fact: every imported component
	// must exist as a written file, spelled the same.
	importRe := regexp.MustCompile(`import (\w+) from '@/views/([\w.-]+)\.vue'`)
	imports := importRe.FindAllStringSubmatch(routes, -1)
	if len(imports) == 0 {
		t.Fatalf("router declares no component imports\n%s", routes)
	}
	for _, m := range imports {
		ident, file := m[1], m[2]
		if ident != file {
			t.Errorf("import %q is spelled %q, but the manager resolves the component to its path's base name", ident, file)
		}
		if _, err := os.Stat(filepath.Join(viewsDir, file+".vue")); err != nil {
			t.Errorf("router imports %s.vue but the writer emitted no such file: %v", file, err)
		}
	}

	// The default component is not overwritten: it still carries the create/
	// edit field set (owner is only on those two pages).
	defaultForm := readFileString(t, filepath.Join(viewsDir, "CustomerForm.vue"))
	if !strings.Contains(defaultForm, "owner") {
		t.Errorf("CustomerForm.vue lost the create/edit field set:\n%s", defaultForm)
	}
	importForm := readFileString(t, filepath.Join(viewsDir, "CustomerImportForm.vue"))
	if !strings.Contains(importForm, "budget") {
		t.Errorf("CustomerImportForm.vue does not carry its own field set:\n%s", importForm)
	}
	if strings.Contains(importForm, "owner") {
		t.Errorf("CustomerImportForm.vue carries a field its own declaration never listed:\n%s", importForm)
	}
}

// extraSameFieldsPage is an additional page whose CONTENT is the default
// form's, field for field: the pattern's create page copied wholesale, with
// only its route and its origin changed. It is the shape that used to be
// folded into `CustomerForm.vue` because equality was the only question asked,
// and it is the shape the AdditionalPage marker exists to keep separate.
func extraSameFieldsPage() tir.Page {
	p := fixtureFrontend().Pages[1]
	p.Path = "/customers/quick-add"
	p.AdditionalPage = true
	return p
}

// wireWithFormViewFor is fixtureWire plus a form view at `path` carrying the
// create page's lookup source. The reference option loader reads the lookup
// path the wire composed for THAT page — wireLookupPaths is keyed by view id —
// so an additional page that renders the default form's reference field needs
// its own view to render at all. Adding it here keeps this test about the stem
// rule rather than about a missing wire entry.
func wireWithFormViewFor(path string) *wire.Contract {
	w := fixtureWire()
	w.Views = append(w.Views, wire.ViewShape{
		ViewID:  path,
		Kind:    "form",
		Entity:  "Customer",
		Sources: append([]wire.Source(nil), w.Views[0].Sources...),
	})
	return w
}

// TestFrontendAdditionalPageWithDefaultContentGetsOwnFile pins the rule that
// content equality does not fold a DECLARED page into the default form's file.
//
// The page here is the create page's content verbatim (same fields, same
// blocks, same relations — asserted below), at a route of its own, marked as
// appended. Any rule that decides the file from content alone puts it in
// CustomerForm.vue; the rule this batch installs asks who declared the page
// first, so it gets CustomerQuickAddForm.vue and the default file keeps
// serving exactly the create/edit pair.
func TestFrontendAdditionalPageWithDefaultContentGetsOwnFile(t *testing.T) {
	r := loadRealFrontendTarget(t, "vue-tdesign")
	extra := extraSameFieldsPage()
	r.SetWire(wireWithFormViewFor(extra.Path))

	fe := fixtureFrontend()
	fe.Pages = append(fe.Pages, extra)

	// Non-vacuity: the appended page really is the create page's content with
	// its route and origin changed. Without this the test would pass on a page
	// that simply renders something different.
	if !samePageRendering(fe.Pages[1], extra) {
		t.Fatalf("the fixture page must render the create page's content exactly; it does not, so this test is not about equal content")
	}

	stems := pageStems(fe)
	wantStems := []string{"", "", "", "QuickAdd"}
	for i, want := range wantStems {
		if stems[i] != want {
			t.Errorf("page %s stem = %q, want %q", fe.Pages[i].Path, stems[i], want)
		}
	}

	components := make([]string, len(fe.Pages))
	for i := range fe.Pages {
		name, err := frontendPageComponent(r.Target, &fe.Pages[i], stems[i])
		if err != nil {
			t.Fatalf("component for %s: %v", fe.Pages[i].Path, err)
		}
		components[i] = name
	}
	wantComponents := "CustomerList,CustomerForm,CustomerForm,CustomerQuickAddForm"
	if got := strings.Join(components, ","); got != wantComponents {
		t.Fatalf("components = %s, want %s", got, wantComponents)
	}

	out := NewWriter(t.TempDir())
	if _, err := r.RenderFrontend(fe, fixtureFrontendBackend(), out); err != nil {
		t.Fatalf("render frontend: %v", err)
	}

	viewsDir := filepath.Join(out.root, "frontend", "src", "views")
	routes := readFileString(t, filepath.Join(out.root, "frontend", "src", "router", "scc_routes.ts"))

	wantRoute := "{ path: '/customers/quick-add', component: CustomerQuickAddForm },"
	if !strings.Contains(routes, wantRoute) {
		t.Errorf("router must carry %q\n--- router ---\n%s", wantRoute, routes)
	}
	if _, err := os.Stat(filepath.Join(viewsDir, "CustomerQuickAddForm.vue")); err != nil {
		t.Errorf("the declared page's own component file was not written: %v", err)
	}

	// The default file serves the create/edit pair and nothing else. Counting
	// the component references is what forbids the extra route from being
	// mounted on it: three occurrences means the page was folded in.
	if got := strings.Count(routes, "component: CustomerForm }"); got != 2 {
		t.Errorf("component: CustomerForm appears %d time(s), want 2 (create + edit only)\n--- router ---\n%s", got, routes)
	}
	for _, want := range []string{
		"{ path: '/customers/create', component: CustomerForm },",
		"{ path: '/customers/:id/edit', component: CustomerForm },",
	} {
		if !strings.Contains(routes, want) {
			t.Errorf("router must carry %q\n--- router ---\n%s", want, routes)
		}
	}
	if strings.Contains(routes, "{ path: '/customers/quick-add', component: CustomerForm }") {
		t.Errorf("the declared page is mounted on the default form's component\n--- router ---\n%s", routes)
	}
	// The two files carry the same content today — that is the point — so the
	// default file's field set must still be there and the page's own file
	// must not be a stub.
	defaultForm := readFileString(t, filepath.Join(viewsDir, "CustomerForm.vue"))
	extraForm := readFileString(t, filepath.Join(viewsDir, "CustomerQuickAddForm.vue"))
	for _, f := range []string{defaultForm, extraForm} {
		if !strings.Contains(f, "owner") {
			t.Errorf("a form file lost the field set it renders:\n%s", f)
		}
	}
}

// TestFrontendDefaultPagesKeepOneFormFile is the no-declaration half: an
// application that appends no page keeps exactly the files it had — one list
// component, one form component serving create and edit — and no stemmed form
// file appears anywhere. Without this, "additional pages get their own file"
// could be satisfied by giving every page one.
func TestFrontendDefaultPagesKeepOneFormFile(t *testing.T) {
	r := loadRealFrontendTarget(t, "vue-tdesign")
	r.SetWire(fixtureWire())

	fe := fixtureFrontend()
	stems := pageStems(fe)
	if got := strings.Join(stems, ","); got != ",," {
		t.Fatalf("stems = %q, want [\"\" \"\" \"\"] — no page of the default set carries a stem", stems)
	}
	var components []string
	for i := range fe.Pages {
		name, err := frontendPageComponent(r.Target, &fe.Pages[i], stems[i])
		if err != nil {
			t.Fatalf("component for %s: %v", fe.Pages[i].Path, err)
		}
		components = append(components, name)
	}
	if got := strings.Join(components, ","); got != "CustomerList,CustomerForm,CustomerForm" {
		t.Fatalf("components = %s, want CustomerList,CustomerForm,CustomerForm", got)
	}

	out := NewWriter(t.TempDir())
	if _, err := r.RenderFrontend(fe, fixtureFrontendBackend(), out); err != nil {
		t.Fatalf("render frontend: %v", err)
	}
	entries, err := os.ReadDir(filepath.Join(out.root, "frontend", "src", "views"))
	if err != nil {
		t.Fatalf("read views dir: %v", err)
	}
	var files []string
	for _, e := range entries {
		// The views directory carries the target's own bookkeeping file as
		// well; this assertion is about PAGE components.
		if strings.HasSuffix(e.Name(), ".vue") {
			files = append(files, e.Name())
		}
	}
	if got := strings.Join(files, ","); got != "CustomerForm.vue,CustomerList.vue" {
		t.Fatalf("views = %s, want exactly the two default components", got)
	}
}

// TestFrontendStemCollisionFailsBuild is the negative that keeps the gate
// honest: two additional pages whose stems coincide resolve to one component
// file, and because they render different things the build fails and names
// both routes. The alternative — writing the second over the first — is the
// failure mode the whole check exists to prevent.
func TestFrontendStemCollisionFailsBuild(t *testing.T) {
	r := loadRealFrontendTarget(t, "vue-tdesign")
	r.SetWire(fixtureWire())

	fe := fixtureFrontend()
	first := extraImportPage()
	second := extraImportPage()
	second.Path = "/customers/:id/import"
	second.Fields = []tir.PageField{{Name: "name", Label: "名称", Type: "string"}}
	fe.Pages = append(fe.Pages, first, second)

	_, err := r.RenderFrontend(fe, fixtureFrontendBackend(), NewWriter(t.TempDir()))
	if err == nil {
		t.Fatal("two differently-shaped pages resolving to one component file must fail the build")
	}
	for _, want := range []string{first.Path, second.Path, "CustomerImportForm"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q must name %q", err, want)
		}
	}
}
