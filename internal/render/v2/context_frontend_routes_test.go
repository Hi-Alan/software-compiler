package v2

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/projection/wire"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// context_frontend_routes_test.go — the page-enumeration gate (P2-pages).
//
// The router used to carry one entry per LIST page and a template expanded the
// create and edit routes out of it by string concatenation. Two consequences
// followed, and both were silent: a page at any other path (a second form, a
// wizard step) could not be expressed at all, and a second form page of one
// entity was dropped by an entity-keyed dedup. These tests pin the replacement:
// routes enumerate PAGES, each at its own path, and the component a page mounts
// is the target's own `paths` slot for its kind.
//
// The negative half matters as much as the positive one: the shared-component
// dedup is a claim that two pages render the same thing, so a pair that does
// not is refused rather than emitted over each other.

// pageRoutesSince returns the route lines of a rendered router, i.e. everything
// after the redirect, so an assertion counts routes rather than imports.
func pageRoutesSince(t *testing.T, router string) []string {
	t.Helper()
	var out []string
	for _, line := range strings.Split(router, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "{ path: '/") && !strings.Contains(line, "redirect:") {
			out = append(out, strings.TrimSpace(line))
		}
	}
	return out
}

// TestFrontendRoutesEnumerateEveryPage drives a frontend IR that carries a
// THIRD form page for one entity — the page shape the old carrier could not
// express — and asserts the router registers it at its declared path, sharing
// the entity's component because the pages differ only in route and intent.
//
// The third page is the entity's SECOND edit page, which the edit-entry rule
// now accepts (the list still links to the first one — see
// TestFrontendSecondEditPageKeepsListEntryOnFirst). It used to carry a
// made-up mode here only so route enumeration could skip that rule; that
// workaround is gone with the rule.
func TestFrontendRoutesEnumerateEveryPage(t *testing.T) {
	r := loadRealFrontendTarget(t, "vue-tdesign")
	r.SetWire(fixtureWire())

	fe := fixtureFrontend()
	addressEdit := fe.Pages[2]
	addressEdit.Path = "/customers/:id/addressEdit"
	fe.Pages = append(fe.Pages, addressEdit)

	out := NewWriter(t.TempDir())
	if _, err := r.RenderFrontend(fe, fixtureFrontendBackend(), out); err != nil {
		t.Fatalf("render frontend: %v", err)
	}
	router := readFileString(t, filepath.Join(out.root, "frontend", "src", "router", "scc_routes.ts"))

	routes := pageRoutesSince(t, router)
	want := []string{
		"{ path: '/customers', component: CustomerList },",
		"{ path: '/customers/create', component: CustomerForm },",
		"{ path: '/customers/:id/edit', component: CustomerForm },",
		"{ path: '/customers/:id/addressEdit', component: CustomerForm },",
	}
	if len(routes) != len(want) {
		t.Fatalf("router carries %d routes, want %d:\n%s", len(routes), len(want), router)
	}
	for i := range want {
		if routes[i] != want[i] {
			t.Errorf("route %d is %q, want %q", i, routes[i], want[i])
		}
	}
	// The third page must not add a second import: one component, one
	// identifier — a duplicate import is a TypeScript duplicate declaration.
	if got := strings.Count(router, "import CustomerForm from"); got != 1 {
		t.Errorf("router imports CustomerForm %d time(s), want 1:\n%s", got, router)
	}
	// The landing redirect still names the list page, even though the routes
	// array now interleaves form pages.
	if !strings.Contains(router, "{ path: '/', redirect: '/customers' }") {
		t.Errorf("landing redirect must stay the first list page:\n%s", router)
	}
}

// TestFrontendListEditEntryUsesPagePath pins the list page's "edit" entry to
// the edit PAGE's path: the link's destination is that page's `Path` with its
// `:id` parameter filled from the row, never the list's path with "/edit"
// appended. The edit page sitting somewhere else must move the link with it.
func TestFrontendListEditEntryUsesPagePath(t *testing.T) {
	r := loadRealFrontendTarget(t, "vue-tdesign")
	r.SetWire(fixtureWire())

	fe := fixtureFrontend()
	fe.Pages[2].Path = "/customers/:id/addressEdit"

	out := NewWriter(t.TempDir())
	if _, err := r.RenderFrontend(fe, fixtureFrontendBackend(), out); err != nil {
		t.Fatalf("render frontend: %v", err)
	}
	list := readFileString(t, filepath.Join(out.root, "frontend", "src", "views", "CustomerList.vue"))

	want := "router.push(`/customers/${row.id}/addressEdit`)"
	if !strings.Contains(list, want) {
		t.Errorf("the edit entry must navigate to the edit page's own path %q\n--- page ---\n%s", want, list)
	}
	if strings.Contains(list, "${row.id}/edit`") {
		t.Errorf("the edit entry still appends /edit to the list path:\n%s", list)
	}
}

// TestFrontendListEditEntryAbsentWithoutEditPage is the negative half of the
// edit entry: the link exists only when the contract serves update AND a page
// exists to navigate to. Dropping the entity's only mode=edit page leaves the
// entry with no destination, so neither the context nor the artifact may carry
// one — the build stays green, the link does not appear.
//
// The delete link is asserted PRESENT as a non-vacuity control: `#ops` is
// mounted by RowOps (update || delete), so an absent edit link must not be the
// consequence of an operation column that never rendered at all.
func TestFrontendListEditEntryAbsentWithoutEditPage(t *testing.T) {
	r := loadRealFrontendTarget(t, "vue-tdesign")
	r.SetWire(fixtureWire())

	be := fixtureFrontendBackend()
	fe := fixtureFrontend()
	// Keep the list page and the create page; drop the only mode=edit page.
	fe.Pages = fe.Pages[:2]

	contexts, err := buildFrontendPageContexts(r, fe, be)
	if err != nil {
		t.Fatalf("page contexts: %v", err)
	}
	got := listContextOf(t, contexts)
	if got.EditPath != "" {
		t.Errorf("list page EditPath = %q, want empty: no mode=edit page exists to link to", got.EditPath)
	}

	out := NewWriter(t.TempDir())
	if _, err := r.RenderFrontend(fe, be, out); err != nil {
		t.Fatalf("render frontend: %v", err)
	}
	list := readFileString(t, filepath.Join(out.root, "frontend", "src", "views", "CustomerList.vue"))

	if strings.Contains(list, ">编辑</t-link>") {
		t.Errorf("the list must carry no edit link when the entity has no mode=edit page:\n%s", list)
	}
	// Non-vacuity: the operation column itself still renders.
	if !strings.Contains(list, ">删除</t-link>") {
		t.Errorf("the delete link must still render (RowOps is update||delete), so the missing edit link is the gate and not an absent #ops slot:\n%s", list)
	}
}

// TestFrontendListEditEntryAbsentWithoutUpdateVerb is the other half: the edit
// page still exists, but the wire contract no longer serves the update verb for
// the entity. The entry's destination would exist while the API behind it does
// not, so the link is withheld on the contract's fact alone.
//
// delete is deliberately left in the contract: RowOps stays true, `#ops` still
// renders, and the delete link is the non-vacuity control for the edit link's
// absence.
func TestFrontendListEditEntryAbsentWithoutUpdateVerb(t *testing.T) {
	r := loadRealFrontendTarget(t, "vue-tdesign")

	w := fixtureWire()
	kept := w.Actions[:0]
	for _, a := range w.Actions {
		if a.Entity == "Customer" && a.Kind == "update" {
			continue
		}
		kept = append(kept, a)
	}
	w.Actions = kept
	r.SetWire(w)

	be := fixtureFrontendBackend()
	fe := fixtureFrontend() // the edit page stays: only the contract changed

	contexts, err := buildFrontendPageContexts(r, fe, be)
	if err != nil {
		t.Fatalf("page contexts: %v", err)
	}
	got := listContextOf(t, contexts)
	if got.EditPath != "" {
		t.Errorf("list page EditPath = %q, want empty: the contract serves no update verb", got.EditPath)
	}
	if got.RowUpdate {
		t.Errorf("RowUpdate = true, want false: the update action was removed from the wire")
	}

	out := NewWriter(t.TempDir())
	if _, err := r.RenderFrontend(fe, be, out); err != nil {
		t.Fatalf("render frontend: %v", err)
	}
	list := readFileString(t, filepath.Join(out.root, "frontend", "src", "views", "CustomerList.vue"))

	if strings.Contains(list, ">编辑</t-link>") {
		t.Errorf("the list must carry no edit link when the contract serves no update verb:\n%s", list)
	}
	// Non-vacuity: delete stays in the contract, so the operation column renders.
	if !strings.Contains(list, ">删除</t-link>") {
		t.Errorf("the delete link must still render (delete is still in the contract), so the missing edit link is the gate and not an absent #ops slot:\n%s", list)
	}
}

// listContextOf returns the rendered list page's context, failing the test when
// the page set produced none.
func listContextOf(t *testing.T, contexts []*FrontendPageContext) *FrontendPageContext {
	t.Helper()
	for _, c := range contexts {
		if c.Kind == "list" {
			return c
		}
	}
	t.Fatalf("no list page context")
	return nil
}

// TestFrontendSecondEditPageKeepsListEntryOnFirst is the edit-entry rule with
// more than one edit page: the list carries ONE edit entry, and that entry is
// the entity's FIRST mode=edit page — the pattern's own edit screen. A second
// edit page (a PS view with its own path: "edit this record's address") is a
// page of its own, so it must survive the build with a route and a component
// file, while the list keeps pointing at the first one and gains no second
// button.
//
// The route assertions are what a "take the first and drop the rest"
// implementation fails: dropping the page from the page set shrinks the
// router, which this test counts.
func TestFrontendSecondEditPageKeepsListEntryOnFirst(t *testing.T) {
	r := loadRealFrontendTarget(t, "vue-tdesign")
	r.SetWire(fixtureWire())

	fe := fixtureFrontend()
	addressEdit := fe.Pages[2]
	addressEdit.Path = "/customers/:id/addressEdit"
	// A field set of its own: two fields where create/edit show five, so the
	// page cannot share the create/edit component file and the target has to
	// name a file for it (pageStems / paths.form's Stem).
	addressEdit.Fields = []tir.PageField{
		{Name: "name", Label: "名称", Type: "string", Required: true},
		{Name: "budget", Label: "预算", Type: "money"},
	}
	fe.Pages = append(fe.Pages, addressEdit)

	contexts, err := buildFrontendPageContexts(r, fe, fixtureFrontendBackend())
	if err != nil {
		t.Fatalf("a second mode=edit page must not fail the build: %v", err)
	}
	if got := listContextOf(t, contexts).EditPath; got != "/customers/:id/edit" {
		t.Errorf("list EditPath = %q, want the first edit page's path /customers/:id/edit", got)
	}

	out := NewWriter(t.TempDir())
	if _, err := r.RenderFrontend(fe, fixtureFrontendBackend(), out); err != nil {
		t.Fatalf("render frontend: %v", err)
	}

	// The list: one edit entry, still the first edit page's path, and it does
	// not navigate to the declared page.
	list := readFileString(t, filepath.Join(out.root, "frontend", "src", "views", "CustomerList.vue"))
	first := "router.push(`/customers/${row.id}/edit`)"
	if !strings.Contains(list, first) {
		t.Errorf("the edit entry must still navigate to the first edit page's path %q\n--- page ---\n%s", first, list)
	}
	if strings.Contains(list, "addressEdit") {
		t.Errorf("the list navigates to the second edit page; its one edit entry is the first edit page's\n--- page ---\n%s", list)
	}
	if got := strings.Count(list, ">编辑</t-link>"); got != 1 {
		t.Errorf("the list carries %d edit links, want exactly 1 — a second edit page is not a second row entry:\n%s", got, list)
	}

	// The router: the second page is still a route, with a component of its
	// own. A build that kept only the first edit page would fail here.
	router := readFileString(t, filepath.Join(out.root, "frontend", "src", "router", "scc_routes.ts"))
	routes := pageRoutesSince(t, router)
	want := []string{
		"{ path: '/customers', component: CustomerList },",
		"{ path: '/customers/create', component: CustomerForm },",
		"{ path: '/customers/:id/edit', component: CustomerForm },",
		"{ path: '/customers/:id/addressEdit', component: CustomerAddressEditForm },",
	}
	if len(routes) != len(want) {
		t.Fatalf("router carries %d routes, want %d (the second edit page must not be dropped):\n%s", len(routes), len(want), router)
	}
	for i := range want {
		if routes[i] != want[i] {
			t.Errorf("route %d is %q, want %q", i, routes[i], want[i])
		}
	}
	// Both components exist as files: the second edit page renders something
	// else, so it cannot be written over the create/edit file.
	viewsDir := filepath.Join(out.root, "frontend", "src", "views")
	for _, name := range []string{"CustomerForm.vue", "CustomerAddressEditForm.vue"} {
		if _, err := os.Stat(filepath.Join(viewsDir, name)); err != nil {
			t.Fatalf("expected %s in the artifact: %v", name, err)
		}
	}
	// Non-vacuity: the two files carry different field sets, so "own component"
	// is not a claim about a copy of the same content.
	defaultForm := readFileString(t, filepath.Join(viewsDir, "CustomerForm.vue"))
	secondForm := readFileString(t, filepath.Join(viewsDir, "CustomerAddressEditForm.vue"))
	if !strings.Contains(defaultForm, "owner") || strings.Contains(secondForm, "owner") {
		t.Errorf("the two form files must carry their own field sets (default has `owner`, the declared page does not)")
	}
}

// TestFrontendRoutesRejectDuplicatePath is the "same path declared twice" rule.
// A router keeps one entry per path, so two pages claiming one path would leave
// the second unreachable with the build still green — refused instead.
func TestFrontendRoutesRejectDuplicatePath(t *testing.T) {
	dir := writeFixtureTarget(t, frontendFixtureManifest, frontendFixtureRegistry, frontendFixtureTemplates)
	r := loadFrontendFixture(t, dir)

	fe := fixtureFrontend()
	fe.Pages[2].Path = fe.Pages[1].Path // the edit page claims the create page's path

	_, err := r.RenderFrontend(fe, fixtureFrontendBackend(), NewWriter(t.TempDir()))
	if err == nil || !strings.Contains(err.Error(), "both declare the route path") {
		t.Fatalf("a duplicate route path must fail the build, got %v", err)
	}
	if !strings.Contains(err.Error(), fe.Pages[1].Path) {
		t.Errorf("the error must name the duplicated path %q, got %v", fe.Pages[1].Path, err)
	}
}

// TestFrontendSharedComponentRejectsDivergentPages is the dedup's other half:
// two pages of one entity resolve to one component file (the target names it
// per entity), so they may differ in route and mode only. A pair that differs
// in content would be emitted one over the other — refused, naming both pages.
func TestFrontendSharedComponentRejectsDivergentPages(t *testing.T) {
	dir := writeFixtureTarget(t, frontendFixtureManifest, frontendFixtureRegistry, frontendFixtureTemplates)
	r := loadFrontendFixture(t, dir)

	fe := fixtureFrontend()
	divergent := fe.Pages[2]
	divergent.Path = "/customers/:id/addressEdit"
	divergent.Fields = []tir.PageField{{Name: "name", Label: "名称", Type: "string"}}
	fe.Pages = append(fe.Pages, divergent)

	_, err := r.RenderFrontend(fe, fixtureFrontendBackend(), NewWriter(t.TempDir()))
	if err == nil || !strings.Contains(err.Error(), "served by component") {
		t.Fatalf("two pages with different content sharing one component must fail the build, got %v", err)
	}
	for _, path := range []string{fe.Pages[1].Path, divergent.Path} {
		if !strings.Contains(err.Error(), path) {
			t.Errorf("the error must name %q, got %v", path, err)
		}
	}
}

// TestFrontendListCreateEntryUsesPagePath pins the list page's "new" entry to
// the CREATE PAGE, not to a suffix appended to the list's own path: the entry
// exists only when the contract serves create and a page exists to create on,
// and its destination is that page's declared path.
func TestFrontendListCreateEntryUsesPagePath(t *testing.T) {
	dir := writeFixtureTarget(t, frontendFixtureManifest, frontendFixtureRegistry, frontendFixtureTemplates)
	r := loadFrontendFixture(t, dir)

	be := fixtureFrontendBackend()
	cases := []struct {
		name  string
		pages func(*tir.Frontend)
		// wire patches the L4 contract's view id when the page set no longer
		// carries the page the fixture's lookup source was written for.
		wire func(*wire.Contract)
		want string
	}{
		{
			name:  "create page present",
			pages: func(*tir.Frontend) {},
			want:  "/customers/create",
		},
		{
			name: "no create page",
			pages: func(fe *tir.Frontend) {
				// The edit page keeps its own path; nothing creates.
				fe.Pages[1].Path = "/customers/:id/edit"
			},
			wire: func(c *wire.Contract) { c.Views[0].ViewID = "/customers/:id/edit" },
			want: "",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fe := fixtureFrontend()
			tc.pages(fe)
			// "no create page" reuses the edit page's page shape at that path,
			// so the remaining pages still share one component.
			if tc.want == "" {
				fe.Pages = append(fe.Pages[:1], fe.Pages[2])
			}
			if tc.wire != nil {
				w := fixtureWire()
				tc.wire(w)
				r.SetWire(w)
			}
			contexts, err := buildFrontendPageContexts(r, fe, be)
			if err != nil {
				t.Fatalf("page contexts: %v", err)
			}
			var got *FrontendPageContext
			for _, c := range contexts {
				if c.Kind == "list" {
					got = c
					break
				}
			}
			if got == nil {
				t.Fatalf("no list page context")
			}
			if got.CreatePath != tc.want {
				t.Errorf("list page CreatePath = %q, want %q", got.CreatePath, tc.want)
			}
		})
	}
}

func readFileString(t *testing.T, path string) string {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(body)
}
