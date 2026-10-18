package presentation

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/prespec"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// diagMessages renders diagnostics for failure output: a test that only says
// "expected no diagnostics" leaves the reader guessing which one appeared.
func diagMessages(diags []diagnostic.Diagnostic) []string {
	out := make([]string, 0, len(diags))
	for _, d := range diags {
		out = append(out, fmt.Sprintf("%s at %s: %s", d.Code, d.Location, d.Message))
	}
	return out
}

// The tests in this file pin the additional-page half of the Presentation
// Spec: a view that declares `path` + `api` is a page of its own, not an
// overlay on the page the pattern emits.
//
// The property that makes the whole thing safe is the one asserted here in two
// places (validateStructure and viewForPage): a declaration with no `path`
// keeps meaning exactly what it meant before the field existed, and a
// declaration WITH one governs the page at that path and no other.

func extraPageFrontend() *tir.Frontend {
	fields := []tir.PageField{
		{Name: "name", Label: "名称", Type: "string", Required: true},
		{Name: "phone", Label: "电话", Type: "string"},
		{Name: "level", Label: "等级", Type: "enum", Values: []string{"normal", "vip"}},
	}
	return &tir.Frontend{
		App: tir.App{Name: "ps_extra_page"},
		Pages: []tir.Page{
			{Kind: "list", Entity: "Customer", Label: "客户", Path: "/customers", API: "customers",
				Columns: []tir.PageCol{{Name: "name", Label: "名称", Type: "string"}}},
			{Kind: "form", Mode: "create", Entity: "Customer", Label: "客户", Path: "/customers/create", API: "customers",
				Fields: fields, Lifecycle: &tir.PageLifecycle{Field: "level"}},
			{Kind: "form", Mode: "edit", Entity: "Customer", Label: "客户", Path: "/customers/:id/edit", API: "customers",
				Fields: fields, Lifecycle: &tir.PageLifecycle{Field: "level"}},
		},
		APIs: []tir.API{{Name: "customers", Entity: "Customer", Base: "/customers"}},
	}
}

func formView(id string, fields ...string) View {
	return View{ID: id, Entity: "Customer", Kind: "form", Mode: prespec.ModeEdit, Fields: fields}
}

// TestValidateStructureAdditionalPageShape pins the structural rules on
// the pair: both halves or neither, form views only, a route that is a
// route, and — once a form view has a path — that path agrees with mode.
// An overlay view has no path, so the mode rule does not apply to it.
func TestValidateStructureAdditionalPageShape(t *testing.T) {
	valid := formView("customer.form.default", "name", "phone", "level")
	extra := View{ID: "customer.form.import", Entity: "Customer", Kind: "form", Mode: "create",
		Path: "/customers/import", API: "customers", Fields: []string{"name", "phone"}}

	cases := []struct {
		name  string
		view  View
		wants string
	}{
		{"path without api", View{ID: "v", Entity: "Customer", Kind: "form", Mode: "create",
			Path: "/customers/import", Fields: []string{"name"}}, "must also declare api"},
		{"api without path", View{ID: "v", Entity: "Customer", Kind: "form", Mode: "create",
			API: "customers", Fields: []string{"name"}}, "must also declare path"},
		{"path on a list view", View{ID: "v", Entity: "Customer", Kind: "list", Path: "/customers/today",
			API: "customers", Columns: []ColSpec{{Name: "name"}}}, "only valid on a form view"},
		{"path is not rooted", View{ID: "v", Entity: "Customer", Kind: "form", Mode: "create",
			Path: "customers/import", API: "customers", Fields: []string{"name"}}, "must begin with /"},
		{"well formed pair", extra, ""},
		{"no path is the overlay case", valid, ""},
		{"edit page at addressEdit", View{ID: "v", Entity: "Customer", Kind: "form", Mode: "edit",
			Path: "/customers/:id/addressEdit", API: "customers", Fields: []string{"name"}}, ""},
		{"pattern create page", View{ID: "v", Entity: "Resource", Kind: "form", Mode: "create",
			Path: "/resource/create", API: "resources", Fields: []string{"name"}}, ""},
		{"pattern edit page", View{ID: "v", Entity: "Resource", Kind: "form", Mode: "edit",
			Path: "/resource/:id/edit", API: "resources", Fields: []string{"name"}}, ""},
		{"edit path has no id", View{ID: "v", Entity: "Customer", Kind: "form", Mode: "edit",
			Path: "/customers/address", API: "customers", Fields: []string{"name"}},
			`page path "/customers/address" mode "edit" fails the edit rule: exactly one path segment must be ":id" and no other segment may start with ":" (":id" count 0, ":" segments none)`},
		{"create path carries id", View{ID: "v", Entity: "Customer", Kind: "form", Mode: "create",
			Path: "/customers/:id/address", API: "customers", Fields: []string{"name"}},
			`page path "/customers/:id/address" mode "create" fails the create rule: no path segment may start with ":" (segments :id)`},
		{"edit path has a second parameter", View{ID: "v", Entity: "Customer", Kind: "form", Mode: "edit",
			Path: "/customers/:id/:addr", API: "customers", Fields: []string{"name"}},
			`page path "/customers/:id/:addr" mode "edit" fails the edit rule: exactly one path segment must be ":id" and no other segment may start with ":" (":id" count 1, ":" segments :id, :addr)`},
		{"edit path repeats id", View{ID: "v", Entity: "Customer", Kind: "form", Mode: "edit",
			Path: "/customers/:id/x/:id", API: "customers", Fields: []string{"name"}},
			`page path "/customers/:id/x/:id" mode "edit" fails the edit rule: exactly one path segment must be ":id" and no other segment may start with ":" (":id" count 2, ":" segments :id, :id)`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Each case is judged on its own declaration; the second view in
			// the table is the one under test, so the first is only there as a
			// control where the case needs one.
			views := []View{tc.view}
			if tc.name == "well formed pair" {
				views = []View{valid, tc.view}
			}
			spec := &Spec{Version: "0.1", App: "ps_extra_page", Views: views}
			diags := validateStructure(spec, "presentation.yaml")
			if tc.wants == "" {
				if len(diags) != 0 {
					t.Fatalf("valid declaration reported %v", diagMessages(diags))
				}
				return
			}
			if len(diags) == 0 {
				t.Fatalf("expected a diagnostic containing %q, got none", tc.wants)
			}
			if !strings.Contains(diags[0].Message, tc.wants) {
				t.Fatalf("diagnostic = %q, want it to contain %q", diags[0].Message, tc.wants)
			}
			if diags[0].Code != "PRES-001" {
				t.Errorf("code = %s, want PRES-001 (the structural family)", diags[0].Code)
			}
			if strings.Contains(tc.wants, "fails the ") {
				if len(diags) != 1 {
					t.Fatalf("diagnostics = %v, want exactly the path/mode rule", diagMessages(diags))
				}
				if !strings.HasSuffix(diags[0].Location, ".path") {
					t.Errorf("location = %s, want the path field", diags[0].Location)
				}
			}
		})
	}
}

// TestValidateStructureRejectsDuplicatePagePath is the "one path is one page"
// gate at the spec level: whoever wrote second would displace the first page
// in the router, so the declaration is refused and both views are named.
func TestValidateStructureRejectsDuplicatePagePath(t *testing.T) {
	spec := &Spec{Version: "0.1", App: "ps_extra_page", Views: []View{
		{ID: "customer.form.a", Entity: "Customer", Kind: "form", Mode: "create",
			Path: "/customers/import", API: "customers", Fields: []string{"name"}},
		{ID: "customer.form.b", Entity: "Customer", Kind: "form", Mode: "create",
			Path: "/customers/import", API: "customers", Fields: []string{"phone"}},
	}}
	diags := validateStructure(spec, "presentation.yaml")
	if len(diags) != 1 {
		t.Fatalf("diagnostics = %v, want exactly one (the second declaration)", diagMessages(diags))
	}
	for _, want := range []string{"duplicate page path", "customer.form.a", "customer.form.b", "/customers/import"} {
		if !strings.Contains(diags[0].Message, want) {
			t.Errorf("message %q must name %q", diags[0].Message, want)
		}
	}
}

// TestViewForPageResolvesPerPage is the lookup half of the same rule. Three
// pages of one entity: the create and edit pages read the overlay view (no
// path), and the additional page reads ITS view — including when that view is
// declared FIRST, which is what makes the lookup order-independent rather than
// "whatever came first in the file".
func TestViewForPageResolvesPerPage(t *testing.T) {
	overlay := formView("customer.form.default", "name", "phone", "level")
	extra := View{ID: "customer.form.import", Entity: "Customer", Kind: "form", Mode: "create",
		Path: "/customers/import", API: "customers", Fields: []string{"name", "phone"}}

	for _, name := range []string{"overlay first", "additional page first"} {
		t.Run(name, func(t *testing.T) {
			views := []View{overlay, extra}
			if name == "additional page first" {
				views = []View{extra, overlay}
			}
			spec := &Spec{Version: "0.1", App: "ps_extra_page", Views: views}

			for _, pagePath := range []string{"/customers/create", "/customers/:id/edit"} {
				got := viewForPage(spec, "Customer", "form", pagePath)
				if got == nil || got.ID != overlay.ID {
					t.Fatalf("page %s resolved to %v, want the overlay view %q", pagePath, got, overlay.ID)
				}
			}
			got := viewForPage(spec, "Customer", "form", "/customers/import")
			if got == nil || got.ID != extra.ID {
				t.Fatalf("the additional page resolved to %v, want its own view %q", got, extra.ID)
			}
			// A page nobody declared falls back to the overlay view, which is
			// how every page resolved before paths existed.
			if got := viewForPage(spec, "Customer", "form", "/customers/other"); got == nil || got.ID != overlay.ID {
				t.Fatalf("an undeclared page resolved to %v, want the overlay view", got)
			}
		})
	}
}

// TestProjectV2MaterializesAdditionalPage is the producer half: the extra view
// becomes a fourth page whose route, API entry, intent and field set are its
// own, while the entity-level facts (label, lifecycle) come from the page it
// was derived from rather than being declared twice.
func TestProjectV2MaterializesAdditionalPage(t *testing.T) {
	fe := extraPageFrontend()
	spec := &Spec{Version: "0.1", App: "ps_extra_page", Views: []View{
		formView("customer.form.default", "name", "phone", "level"),
		{ID: "customer.form.import", Entity: "Customer", Kind: "form", Mode: "create",
			Path: "/customers/import", API: "customers", Fields: []string{"name", "phone"}},
	}}

	diags := ProjectV2(fe, spec)
	if len(diags) != 0 {
		t.Fatalf("unexpected diagnostics: %v", diagMessages(diags))
	}
	if len(fe.Pages) != 4 {
		t.Fatalf("pages = %d, want 4 (list + create + edit + the additional page)", len(fe.Pages))
	}

	// The default pages keep their own surfaces: the overlay view has no path,
	// so it must not have been applied to the additional page, and the
	// additional view must not have been applied to them.
	for _, p := range fe.Pages[:3] {
		if strings.Contains(p.Path, "import") {
			t.Fatalf("default page %s was replaced by the additional page", p.Path)
		}
		if p.Kind == "form" && len(p.Fields) != 3 {
			t.Errorf("default form page %s carries %d fields, want the overlay view's 3", p.Path, len(p.Fields))
		}
	}

	extra := fe.Pages[3]
	if extra.Path != "/customers/import" || extra.API != "customers" || extra.Mode != "create" {
		t.Fatalf("additional page = %+v, want its own path/api/mode", extra)
	}
	var names []string
	for _, f := range extra.Fields {
		names = append(names, f.Name)
	}
	if strings.Join(names, ",") != "name,phone" {
		t.Errorf("additional page fields = %v, want its own declared set [name phone]", names)
	}
	if extra.Label != "客户" {
		t.Errorf("label = %q, want the entity's label inherited from the page it derives from", extra.Label)
	}
	if extra.Lifecycle == nil || extra.Lifecycle.Field != "level" {
		t.Errorf("lifecycle = %+v, want the entity's lifecycle inherited (it is the entity's fact, not the page's)", extra.Lifecycle)
	}
	// The origin marker: projectPagesV2 is the only place a page is appended
	// because an author declared it, so it is the only place the marker is set.
	// The pages the pattern emitted keep the zero value — that is what keeps
	// their component files named exactly as before.
	if !extra.AdditionalPage {
		t.Errorf("the appended page is not marked as an additional page; nothing downstream can tell it from a generated one")
	}
	for _, p := range fe.Pages[:3] {
		if p.AdditionalPage {
			t.Errorf("page %s is marked as an additional page, but the pattern generated it", p.Path)
		}
	}
}

// TestProjectV2AdditionalPageNamesFieldsTheOverlayRemoved pins where a declared
// page's field names are resolved. The default form is narrowed by a path-less
// view (name + phone), and the additional page names `level`: a field of the
// page the PATTERN emitted, which the overlay took off the default screen. The
// declaration must succeed, because an overlay states what the DEFAULT page
// shows — not which fields exist.
//
// The second half is the non-vacuity control: a name that exists nowhere is
// still refused with PRES-002 and skipped, so "resolved against the pattern's
// page" did not become "anything is accepted".
func TestProjectV2AdditionalPageNamesFieldsTheOverlayRemoved(t *testing.T) {
	newSpec := func(fields []string) *Spec {
		return &Spec{Version: "0.1", App: "ps_extra_page", Views: []View{
			formView("customer.form.default", "name", "phone"),
			{ID: "customer.form.address-edit", Entity: "Customer", Kind: "form", Mode: prespec.ModeEdit,
				Path: "/customers/:id/addressEdit", API: "customers", Fields: fields},
		}}
	}
	names := func(p tir.Page) string { return strings.Join(pageFieldNames(p), ",") }

	fe := extraPageFrontend()
	diags := ProjectV2(fe, newSpec([]string{"level", "name"}))
	if len(diags) != 0 {
		t.Fatalf("a declared page naming a field the overlay dropped must compile, got %v", diagMessages(diags))
	}
	if len(fe.Pages) != 4 {
		t.Fatalf("pages = %d, want 4", len(fe.Pages))
	}
	// The default pages keep the overlay's narrowing; the declared page gets
	// its own set, `level` included.
	if got := names(fe.Pages[1]); got != "name,phone" {
		t.Errorf("default create page fields = %s, want the overlay's [name phone]", got)
	}
	if got := names(fe.Pages[3]); got != "level,name" {
		t.Errorf("declared page fields = %s, want its own [level name]", got)
	}

	// Non-vacuity: an invented name is still an error, and it does not appear
	// in the IR as a half-built field.
	fe = extraPageFrontend()
	diags = ProjectV2(fe, newSpec([]string{"level", "bogus"}))
	if len(diags) != 1 || diags[0].Code != "PRES-002" {
		t.Fatalf("diagnostics = %v, want one PRES-002 for the unknown name", diagMessages(diags))
	}
	if !strings.Contains(diags[0].Message, "bogus") {
		t.Errorf("message %q must name the unknown field", diags[0].Message)
	}
	if len(fe.Pages) != 4 {
		t.Fatalf("pages = %d, want the page still appended (the error is what stops the build)", len(fe.Pages))
	}
	if got := names(fe.Pages[3]); got != "level" {
		t.Errorf("declared page fields = %s, want the unknown name skipped rather than spliced in as an empty field", got)
	}
}

// TestProjectV2MarksAdditionalPageWithTheDefaultFormsContent is the projection
// half of "a declared page is its own page": the marker is a fact about the
// DECLARATION, so it is set even when the declaration states exactly the field
// set the default form shows. A mark derived from content would be zero here,
// and the render side would then fold this page into the default component
// file.
func TestProjectV2MarksAdditionalPageWithTheDefaultFormsContent(t *testing.T) {
	fe := extraPageFrontend()
	spec := &Spec{Version: "0.1", App: "ps_extra_page", Views: []View{
		formView("customer.form.default", "name", "phone", "level"),
		{ID: "customer.form.quick_add", Entity: "Customer", Kind: "form", Mode: "create",
			Path: "/customers/quick-add", API: "customers", Fields: []string{"name", "phone", "level"}},
	}}

	diags := ProjectV2(fe, spec)
	if len(diags) != 0 {
		t.Fatalf("unexpected diagnostics: %v", diagMessages(diags))
	}
	if len(fe.Pages) != 4 {
		t.Fatalf("pages = %d, want 4", len(fe.Pages))
	}
	extra := fe.Pages[3]
	if !extra.AdditionalPage {
		t.Fatalf("a declared page whose fields match the default form is still a declared page, but the marker is false")
	}

	// The stronger claim: apart from the route it lives at and the marker, the
	// page IS the default create page. That is what makes the render-side test
	// about equal content rather than about a page that merely looks similar.
	stripped := func(p tir.Page) tir.Page {
		p.Path, p.API, p.Mode, p.AdditionalPage = "", "", "", false
		return p
	}
	if !reflect.DeepEqual(stripped(fe.Pages[1]), stripped(extra)) {
		t.Fatalf("the declared page's content differs from the default create page:\ncreate = %+v\npage   = %+v", stripped(fe.Pages[1]), stripped(extra))
	}
}

// pageFieldNames is the ordered field name list, so a failure message states
// the whole set instead of one index.
func pageFieldNames(p tir.Page) []string {
	out := make([]string, 0, len(p.Fields))
	for _, f := range p.Fields {
		out = append(out, f.Name)
	}
	return out
}

// TestProjectV2RefusesOccupiedPath: an additional page may not be declared on
// a route the pattern already emits. It is the same failure as two views
// declaring one path — the second write would be the one a reader believes —
// and it fails at compile time rather than at render time.
func TestProjectV2RefusesOccupiedPath(t *testing.T) {
	fe := extraPageFrontend()
	spec := &Spec{Version: "0.1", App: "ps_extra_page", Views: []View{
		{ID: "customer.form.clash", Entity: "Customer", Kind: "form", Mode: "create",
			Path: "/customers/create", API: "customers", Fields: []string{"name"}},
	}}
	diags := ProjectV2(fe, spec)
	if len(diags) != 1 || diags[0].Code != "PRES-001" {
		t.Fatalf("diagnostics = %v, want one PRES-001", diagMessages(diags))
	}
	for _, want := range []string{"/customers/create", "customer.form.clash", "already occupies"} {
		if !strings.Contains(diags[0].Message, want) {
			t.Errorf("message %q must name %q", diags[0].Message, want)
		}
	}
	if len(fe.Pages) != 3 {
		t.Errorf("pages = %d, want the refused page not to be appended", len(fe.Pages))
	}
}

// TestProjectV2AdditionalPageNeedsAFormSurface: an entity with no form page has
// nothing to derive an additional form page from, and the declaration says so
// rather than producing a page with an empty field set.
func TestProjectV2AdditionalPageNeedsAFormSurface(t *testing.T) {
	fe := &tir.Frontend{
		App: tir.App{Name: "ps_extra_page"},
		Pages: []tir.Page{{Kind: "list", Entity: "Customer", Label: "客户", Path: "/customers", API: "customers",
			Columns: []tir.PageCol{{Name: "name", Label: "名称", Type: "string"}}}},
	}
	spec := &Spec{Version: "0.1", App: "ps_extra_page", Views: []View{
		{ID: "customer.form.import", Entity: "Customer", Kind: "form", Mode: "create",
			Path: "/customers/import", API: "customers", Fields: []string{"name"}},
	}}
	diags := ProjectV2(fe, spec)
	if len(diags) != 1 || diags[0].Code != "PRES-002" {
		t.Fatalf("diagnostics = %v, want one PRES-002", diagMessages(diags))
	}
	if !strings.Contains(diags[0].Message, "no form page to derive one from") {
		t.Errorf("message = %q, want it to say why the page cannot be built", diags[0].Message)
	}
	if len(fe.Pages) != 1 {
		t.Errorf("pages = %d, want no page appended", len(fe.Pages))
	}
}
