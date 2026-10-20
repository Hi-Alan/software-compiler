package v2

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/projection/wire"
	"github.com/Alan/SoftwareCompiler/internal/routepath"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// The frontend fixture (S3b vue batch): a minimal frontend target, its
// registry with the widget fragment tables, and a small frontend IR with one
// list page, two form pages (create + edit, identical field sets), one menu
// and one API entry. The backend IR carries the composite field facts the
// form context joins.

const frontendFixtureManifest = `name: fixturefe
kind: frontend
driver: generic
root: frontend
skeleton: skeleton
overlays: overlays
language:
  types:
    string: string
    enum: string
    reference: number
    boolean: boolean
    money: number
    decimal: number
naming:
  controller_suffix: Controller
  service_contract_suffix: Contract
  stats_fetch: "fetch{{ .Entity }}Stats"
  breakdown_fetch: "fetch{{ .Entity }}Breakdown{{ .Name }}"
  related_fetch: "fetch{{ .Entity }}Related{{ .Name }}"
pagination:
  size_key: per_page
  options_size: 100
transport:
  api_prefix: /api
paths:
  api: "src/api/{{ .API.Name }}.ts"
  routes: "src/router.ts"
  menu: "src/menu.ts"
  list: "src/views/{{ .Entity }}List.vue"
  form: "src/views/{{ .Entity }}Form.vue"
`

const frontendFixtureRegistry = `overlays:
  - {name: routes,    template: routes.ts.jet, scope: app,  slot: routes}
  - {name: menu,      template: menu.ts.jet,   scope: app,  slot: menu}
  - {name: api,       template: api.ts.jet,    scope: api,  slot: api}
  - {name: list_page, template: list.vue.jet,  scope: page, slot: list, page_kind: list}
  - {name: form_page, template: form.vue.jet,  scope: page, slot: form, page_kind: form}
widgets:
  string: w.jet
  enum: w.jet
  reference: w.jet
  boolean: w.jet
  money: w.jet
field_init:
  string: i.jet
  enum: i.jet
  reference: i.jet
  boolean: i.jet
  money: i.jet
field_setup:
  string: s.jet
  enum: s.jet
  reference: s.jet
  boolean: s.jet
  money: s.jet
field_mount:
  string: m.jet
  enum: m.jet
  reference: m.jet
  boolean: m.jet
  money: m.jet
icons:
  entity: user
# The client-caller prefixes for the six search verbs (the frontend target's
# own action_methods, read by OverlayRegistry.ActionMethod).
action_methods:
  search_list: search
  list_saved_views: listSavedViews
  create_saved_view: createSavedView
  update_saved_view: updateSavedView
  delete_saved_view: deleteSavedView
  run_saved_view: runSavedView
# The text a role-only action entry carries (S5b-B B-5).
labels:
  export: 导出
# The mount points this fixture target's templates provide (S6a) — both, so
# the label above is actually demanded and the row entries are mounted.
action_mounts:
  - collection
  - row
`

var frontendFixtureTemplates = map[string]string{
	"routes.ts.jet": "routes {{ range .Routes }}{{ .Entity }}@{{ .Path }} {{ end }}landing {{ .LandingPath }}",
	"menu.ts.jet":   "menu {{ range .Menus }}{{ .Title }}/{{ .Icon }} {{ end }}",
	"api.ts.jet":    "api {{ .Entity }} {{ .Base }} transitions={{ .Transitions }} actions {{ range .Actions }}{{ .Kind }}:{{ .Name }}:{{ .Method }}:{{ .Path }}:{{ .PathTS }}:{{ .Function }}:{{ .Label }}:row={{ .RowAddressed }}:body={{ .HasBody }};{{ end }}",
	"list.vue.jet":  "list {{ .Entity }} cols {{ range .Columns }}{{ .Name }}:{{ .Label }} {{ end }}pager {{ .Pager.SizeKey }}/{{ .Pager.DefaultSize }}/{{ .Pager.MaxSize }} row:create={{ .RowCreate }} update={{ .RowUpdate }} delete={{ .RowDelete }} ops={{ .RowOps }} coll {{ range .CollectionActions }}{{ .Kind }}:{{ .Name }}={{ .Function }}/{{ .Label }};{{ end }}",
	"form.vue.jet":  "form {{ .Entity }} init[{{ .InitBody }}] setup[{{ .SetupBody }}] mount[{{ .MountBody }}] widgets[{{ .WidgetsBody }}] ro {{ range .ReadonlyFields }}{{ . }},{{ end }} ref={{ .HasReference }} keys {{ range .Fields }}{{ range .Keys }}{{ . }};{{ end }}{{ end }} moneyfacts {{ range .Fields }}{{ if .Type == \"money\" }}{{ .Scale }}/{{ .Currency }}{{ end }}{{ end }} wirelookup {{ range .Fields }}{{ if .WireLookupPath }}{{ .Name }}={{ .WireLookupPath }} {{ end }}{{ end }} trans {{ range .Transitions }}{{ .From }}->{{ .To }}:{{ .Name }}={{ .Function }};{{ end }} imports {{ range .TransitionActions }}{{ .Function }};{{ end }}",
	"w.jet":         "W{{ .Type }}:{{ .Name }}",
	"i.jet":         "I{{ .Name }};",
	"s.jet":         "S{{ .Name }};",
	"m.jet":         "M{{ .Name }};",
}

const (
	fixtureLifecycleField = "state"
	fixtureTransitionName = "qualify"
)

func fixtureFrontend() *tir.Frontend {
	fields := []tir.PageField{
		{Name: "name", Label: "名称", Type: "string", Required: true},
		{Name: "budget", Label: "预算", Type: "money"},
		{Name: "owner", Label: "归属", Type: "reference", Selector: &tir.Selector{
			Entity: "User", Path: "users", Display: "name", DisplayColumn: "name",
			SentinelField: "is_sentinel", SortField: "sort_order",
			RevealField: "owner_other", RevealLabel: "其他说明",
		}},
		{Name: "owner_other", Label: "其他说明", Type: "string"},
		{Name: "state", Label: "状态", Type: "enum", Values: []string{"lead", "won"}, Readonly: true},
	}
	return &tir.Frontend{
		App: tir.App{Name: "fixture", Title: "Fixture"},
		Pages: []tir.Page{
			{Kind: "list", Entity: "Customer", Label: "客户", Path: "/customers", API: "customers",
				Search: "name",
				Columns: []tir.PageCol{
					{Name: "name", Label: "名称", Type: "string"},
					{Name: "level", Label: "等级", Type: "enum"},
				}},
			// The create page carries the lifecycle slice the form's
			// transition buttons narrow against (the state field); the
			// legal edges themselves are the wire's cases, never this
			// copy (S5b-B B-5) — the PageLifecycle here states only the
			// state field's name.
			{Kind: "form", Mode: "create", Entity: "Customer", Label: "客户", Path: "/customers/create", API: "customers", Fields: fields,
				Lifecycle: &tir.PageLifecycle{Field: fixtureLifecycleField}},
			{Kind: "form", Mode: "edit", Entity: "Customer", Label: "客户", Path: "/customers/:id/edit", API: "customers", Fields: fields,
				Lifecycle: &tir.PageLifecycle{Field: fixtureLifecycleField}},
		},
		Menus: []tir.Menu{{Title: "客户", Path: "/customers", Icon: "entity"}},
		APIs:  []tir.API{{Name: "customers", Entity: "Customer", Base: "/customers", Transitions: true}},
	}
}

// fixtureFrontendBackend is the backend half whose composite facts the form
// context joins (one Customer with a money field).
func fixtureFrontendBackend() *tir.Backend {
	be := fixtureBackend()
	be.Entities[0].Fields = append(be.Entities[0].Fields,
		tir.Field{Name: "budget", Column: "budget", Type: "money", Scale: intPtr(2), Currency: "CNY"})
	return be
}

// fixtureWire is the L4 contract the form context joins the reference
// selector's lookup path from: one form view for the create page carrying
// the lookup source the wire composes for the owner field's catalog. The
// selector URL is the wire's — never a re-derived base.
//
// The action face (S5b-B B-5) states Customer's crud verbs plus a command and
// an export contract, and the transition whose cases the form page narrows
// buttons by. Every UI entry the templates mount reads one of these shapes.
func fixtureWire() *wire.Contract {
	return &wire.Contract{
		App: "fixture",
		Actions: []wire.ActionShape{
			{Entity: "Customer", Name: "create", Kind: "create", Method: "POST", Path: "/customers"},
			{Entity: "Customer", Name: "delete", Kind: "delete", Method: "DELETE", Path: "/customers/:id",
				Route: routepath.Member("/customers", routepath.RecordSlot, "")},
			{Entity: "Customer", Name: "get", Kind: "get", Method: "GET", Path: "/customers/:id",
				Route: routepath.Member("/customers", routepath.RecordSlot, "")},
			{Entity: "Customer", Name: "list", Kind: "list", Method: "GET", Path: "/customers"},
			{Entity: "Customer", Name: "update", Kind: "update", Method: "PUT", Path: "/customers/:id",
				Route: routepath.Member("/customers", routepath.RecordSlot, "")},
			{Entity: "Customer", Name: "export", Kind: "export", Method: "GET", Path: "/customers/export"},
			{Entity: "Customer", Name: "import_members", Kind: "command", Method: "POST", Path: "/customers/commands/import_members",
				Bindings: []capir.ActionBindingCap{{Param: "file", From: "body"}}},
			{
				Entity: "Customer", Name: fixtureTransitionName, Kind: "transition",
				Method: "POST", Path: "/customers/:id/transitions/" + fixtureTransitionName,
				Route:    routepath.Member("/customers", routepath.RecordSlot, "/transitions/"+fixtureTransitionName),
				Bindings: []capir.ActionBindingCap{{Param: "id", From: "path"}},
				Cases:    []wire.ActionCase{{From: "lead", To: "won"}},
			},
		},
		Views: []wire.ViewShape{
			{
				ViewID: "/customers/create",
				Kind:   "form",
				Entity: "Customer",
				Sources: []wire.Source{
					{Name: "lookup_owner", Method: "GET", Path: "/users", Response: "UserListResponse", QueryKeys: []string{"size"}},
				},
			},
		},
	}
}

func intPtr(i int) *int { return &i }

func loadFrontendFixture(t *testing.T, dir string) *Renderer {
	t.Helper()
	r := loadFixture(t, dir)
	r.SetWire(fixtureWire())
	return r
}

// TestRenderFrontendFixture walks the whole frontend fixture once: one output
// per app/api/page overlay, the edit form page deduplicated into the create
// page's component, the widget composition and composite-fact join spelled.
func TestRenderFrontendFixture(t *testing.T) {
	dir := writeFixtureTarget(t, frontendFixtureManifest, frontendFixtureRegistry, frontendFixtureTemplates)
	r := loadFrontendFixture(t, dir)
	out := NewWriter(t.TempDir())
	res, err := r.RenderFrontend(fixtureFrontend(), fixtureFrontendBackend(), out)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if res.Rendered != 5 {
		t.Fatalf("expected 5 rendered files (routes/menu/api/list/form), got %d", res.Rendered)
	}

	mustContain := map[string][]string{
		"frontend/src/router.ts":        {"Customer@/customers", "landing /customers"},
		"frontend/src/menu.ts":          {"客户/user"},
		"frontend/src/api/customers.ts": {"api Customer /customers", "transitions=true", "/api/customers/export"},
		"frontend/src/views/CustomerList.vue": {
			"name:名称", "level:等级", "pager per_page/20/100",
		},
		"frontend/src/views/CustomerForm.vue": {
			// init covers every field, including the reveal field...
			"Iname;Ibudget;Iowner;Iowner_other;",
			// ...widgets exclude the reveal field (rendered by its owner)...
			"Wstring:name", "Wmoney:budget", "Wreference:owner",
			// ...the money facts are joined from the backend half...
			"2/CNY",
			// ...and the payload keys cover the composite satellites.
			"budget;budget_currency;",
			// ...and the reference selector's URL is the wire's lookup path.
			"wirelookup owner=/api/users",
		},
	}
	for rel, wants := range mustContain {
		body, err := os.ReadFile(filepath.Join(out.root, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatalf("output missing %s: %v", rel, err)
		}
		for _, want := range wants {
			if !strings.Contains(string(body), want) {
				t.Fatalf("%s does not contain %q:\n%s", rel, want, string(body))
			}
		}
	}
	// The reveal field must not be a standalone widget...
	body, _ := os.ReadFile(filepath.Join(out.root, "frontend/src/views/CustomerForm.vue"))
	if strings.Contains(string(body), "Wstring:owner_other") {
		t.Fatalf("reveal field must be rendered by its owner, not standalone:\n%s", string(body))
	}
	// ...and the edit page must not duplicate the create page's component:
	// the routes overlay registers both routes against one file.
	if _, err := os.Stat(filepath.Join(out.root, "src/views")); err == nil {
		t.Fatalf("unexpected unrooted views directory")
	}
}

// blocksFixtureTemplates is frontendFixtureTemplates with the form template
// extended to mirror the real v2 targets' block branch
// (templates/vue/overlays/form.vue.jet:100-110): a form that declares
// blocks renders one titled panel per block and does NOT fall back to the flat
// widget list. The shared fixture is copied rather than edited so the other
// frontend tests keep asserting the flat-list shape unchanged.
func blocksFixtureTemplates() map[string]string {
	tpl := make(map[string]string, len(frontendFixtureTemplates))
	for k, v := range frontendFixtureTemplates {
		tpl[k] = v
	}
	tpl["form.vue.jet"] = "form {{ .Entity }} widgets[{{ .WidgetsBody }}] " +
		"blocks[{{ if .HasBlocks }}{{ range .Blocks }}panel({{ .Title }})[{{ .Body }}];{{ end }}{{ end }}]"
	return tpl
}

// TestRenderFrontendBlocksRenderPanel is the ps:blocks RENDER-axis gate.
//
// ps:blocks gained a second carrier in R50 slice C: tir.Page.Blocks (IR) and
// the rendered collapse panel (view model -> template). The IR axis is gated
// by TestV2IRGolden/conformance-presentation-x6, but before this test the
// render axis had NO gate: mutating context_frontend.go's block branch
// (`if len(p.Blocks) > 0` -> `if false && …`, still compiling) drops every
// <t-collapse-panel> from the rendered form while the entire repo stays green,
// because nothing rendered a PS-bearing form and looked at the output.
//
// This test drives the same code path (a form page carrying tir.PageBlock
// values) and asserts the block is what the view model renders: the panel
// appears with the block's title and fields, and the flat widget list is
// suppressed. It fails for the right reason under the mutation above — the
// panel section goes empty and the fields fall back into the flat list.
func TestRenderFrontendBlocksRenderPanel(t *testing.T) {
	dir := writeFixtureTarget(t, frontendFixtureManifest, frontendFixtureRegistry, blocksFixtureTemplates())
	r := loadFrontendFixture(t, dir)

	fe := fixtureFrontend()
	// One declared field group, over the create and edit form pages (both
	// project to the same CustomerForm.vue component, so which one renders is
	// irrelevant — both must carry the block).
	block := []tir.PageBlock{{
		ID: "main", Type: "field-group", Title: "基本信息",
		Fields: []string{"name", "budget"},
	}}
	fe.Pages[1].Blocks = block
	fe.Pages[2].Blocks = block

	out := NewWriter(t.TempDir())
	if _, err := r.RenderFrontend(fe, fixtureFrontendBackend(), out); err != nil {
		t.Fatalf("render: %v", err)
	}
	body, err := os.ReadFile(filepath.Join(out.root, "frontend/src/views/CustomerForm.vue"))
	if err != nil {
		t.Fatalf("read form output: %v", err)
	}
	got := string(body)

	// The declared block must render as a titled panel that carries the
	// block's fields — not an empty panel, and not the flat list.
	if !strings.Contains(got, "panel(基本信息)[Wstring:name") {
		t.Fatalf("a PS-declared form block must render its panel with the block's fields; got:\n%s", got)
	}
	if !strings.Contains(got, "Wmoney:budget") {
		t.Fatalf("the block's second field must render inside the panel; got:\n%s", got)
	}
	// The flat widget list must be suppressed when blocks are declared — the
	// panel is the only place the fields may appear. This is the half the
	// mutation violates: it leaves WidgetsBody populated and Blocks empty.
	if strings.Contains(got, "widgets[Wstring:name") {
		t.Fatalf("with blocks declared the flat widget list must not be emitted as well; got:\n%s", got)
	}
}

// The frontend once outputs are enumerable before the render runs.
func TestFrontendOnceOutputsExpand(t *testing.T) {
	registry := strings.Replace(frontendFixtureRegistry,
		"{name: routes,    template: routes.ts.jet, scope: app,  slot: routes}",
		"{name: routes,    template: routes.ts.jet, scope: app,  slot: routes, once: true}", 1)
	dir := writeFixtureTarget(t, frontendFixtureManifest, registry, frontendFixtureTemplates)
	r := loadFrontendFixture(t, dir)
	once, err := r.OnceOutputsFrontend(fixtureFrontend(), fixtureFrontendBackend())
	if err != nil {
		t.Fatalf("once outputs: %v", err)
	}
	if len(once) != 1 || once[0] != "frontend/src/router.ts" {
		t.Fatalf("unexpected once outputs: %v", once)
	}
}

// --- frontend closed-set negatives ------------------------------------------

// A form field type present in language.types but absent from a widget
// fragment table fails the build — a control the target cannot spell must
// never render as an empty string.
func TestRenderFrontendRejectsUnhandledWidgetType(t *testing.T) {
	dir := writeFixtureTarget(t, frontendFixtureManifest, frontendFixtureRegistry, frontendFixtureTemplates)
	r := loadFrontendFixture(t, dir)
	fe := fixtureFrontend()
	// Both form pages, because the fixture's two form pages share ONE component
	// (CustomerForm.vue) and a component cannot be half re-typed: mutating only
	// the create page would be refused by the shared-component content check
	// before the widget vocabulary was ever consulted.
	for _, i := range []int{1, 2} {
		fe.Pages[i].Fields = append(fe.Pages[i].Fields, tir.PageField{Name: "score", Label: "评分", Type: "decimal"})
	}
	_, err := r.RenderFrontend(fe, fixtureFrontendBackend(), NewWriter(t.TempDir()))
	if err == nil || !strings.Contains(err.Error(), "field score") || !strings.Contains(err.Error(), "widgets.decimal") {
		t.Fatalf("unhandled widget type must fail the render, got %v", err)
	}
}

// A money form field whose backend half carries no facts fails the build —
// the precision/currency join is mandatory, a silently unprecisioned amount
// is wrong in a way nothing downstream checks.
func TestRenderFrontendRejectsCompositeFactsMissing(t *testing.T) {
	dir := writeFixtureTarget(t, frontendFixtureManifest, frontendFixtureRegistry, frontendFixtureTemplates)
	r := loadFrontendFixture(t, dir)
	_, err := r.RenderFrontend(fixtureFrontend(), fixtureBackend(), NewWriter(t.TempDir()))
	if err == nil || !strings.Contains(err.Error(), "budget") || !strings.Contains(err.Error(), "no backend field facts") {
		t.Fatalf("composite facts join must fail loudly, got %v", err)
	}
}

// A menu icon key outside the target's icon table fails the build.
func TestRenderFrontendRejectsUnknownIcon(t *testing.T) {
	dir := writeFixtureTarget(t, frontendFixtureManifest, frontendFixtureRegistry, frontendFixtureTemplates)
	r := loadFrontendFixture(t, dir)
	fe := fixtureFrontend()
	fe.Menus[0].Icon = "dashboard"
	_, err := r.RenderFrontend(fe, fixtureFrontendBackend(), NewWriter(t.TempDir()))
	if err == nil || !strings.Contains(err.Error(), "icons.dashboard") {
		t.Fatalf("unknown icon key must fail the render, got %v", err)
	}
}

// A page kind outside the live closed set fails the render (the IR can only
// carry list|form today; a new kind must be handled, not skipped).
func TestRenderFrontendRejectsUnknownPageKind(t *testing.T) {
	dir := writeFixtureTarget(t, frontendFixtureManifest, frontendFixtureRegistry, frontendFixtureTemplates)
	r := loadFrontendFixture(t, dir)
	fe := fixtureFrontend()
	fe.Pages[0].Kind = "dashboard"
	_, err := r.RenderFrontend(fe, fixtureFrontendBackend(), NewWriter(t.TempDir()))
	if err == nil || !strings.Contains(err.Error(), "outside the known page kinds") {
		t.Fatalf("unknown page kind must fail the render, got %v", err)
	}
}

// A list page without declared pagination vocabulary fails the build.
func TestRenderFrontendRejectsMissingPaginationVocabulary(t *testing.T) {
	manifest := strings.Replace(frontendFixtureManifest, "  size_key: per_page\n", "", 1)
	if manifest == frontendFixtureManifest {
		t.Fatalf("fixture patch did not apply")
	}
	dir := writeFixtureTarget(t, manifest, frontendFixtureRegistry, frontendFixtureTemplates)
	r := loadFrontendFixture(t, dir)
	_, err := r.RenderFrontend(fixtureFrontend(), fixtureFrontendBackend(), NewWriter(t.TempDir()))
	if err == nil || !strings.Contains(err.Error(), "pagination.size_key") {
		t.Fatalf("missing pagination vocabulary must fail the render, got %v", err)
	}
}

// A reference field whose catalog the wire contract composes no lookup
// source for fails the build — the selector's URL is the wire's, so an
// unwired catalog must never fall back to a re-derived base.
func TestRenderFrontendRejectsUnwiredCatalog(t *testing.T) {
	dir := writeFixtureTarget(t, frontendFixtureManifest, frontendFixtureRegistry, frontendFixtureTemplates)
	r := loadFrontendFixture(t, dir)
	fe := fixtureFrontend()
	fe.Pages[1].Fields[2].Selector.Entity = "Region"
	_, err := r.RenderFrontend(fe, fixtureFrontendBackend(), NewWriter(t.TempDir()))
	if err == nil || !strings.Contains(err.Error(), "field owner") || !strings.Contains(err.Error(), "no lookup source") {
		t.Fatalf("unwired catalog must fail the render, got %v", err)
	}
}

// A reference field without a selector binding fails the build — the option
// loader would have no catalog to read and no wire path to read it from.
func TestRenderFrontendRejectsSelectorlessReference(t *testing.T) {
	dir := writeFixtureTarget(t, frontendFixtureManifest, frontendFixtureRegistry, frontendFixtureTemplates)
	r := loadFrontendFixture(t, dir)
	fe := fixtureFrontend()
	fe.Pages[1].Fields[2].Selector = nil
	_, err := r.RenderFrontend(fe, fixtureFrontendBackend(), NewWriter(t.TempDir()))
	if err == nil || !strings.Contains(err.Error(), "field owner") || !strings.Contains(err.Error(), "no selector") {
		t.Fatalf("selectorless reference must fail the render, got %v", err)
	}
}

// --- registry load-time validation for the new fields -----------------------

// page_kind outside the closed set (list|form) fails the load.
func TestLoadRegistryRejectsPageKindOutsideClosedSet(t *testing.T) {
	registry := strings.Replace(frontendFixtureRegistry,
		"page_kind: list}", "page_kind: detail}", 1)
	dir := writeFixtureTarget(t, frontendFixtureManifest, registry, frontendFixtureTemplates)
	_, err := loadTargetAndRegistry(dir)
	if err == nil || !strings.Contains(err.Error(), "outside the known page kinds") {
		t.Fatalf("page_kind outside the closed set must fail the load, got %v", err)
	}
}

// page_kind on a non-page-scope overlay fails the load.
func TestLoadRegistryRejectsPageKindOnNonPageScope(t *testing.T) {
	registry := strings.Replace(frontendFixtureRegistry,
		"{name: menu,      template: menu.ts.jet,   scope: app,  slot: menu}",
		"{name: menu,      template: menu.ts.jet,   scope: app,  slot: menu, page_kind: list}", 1)
	dir := writeFixtureTarget(t, frontendFixtureManifest, registry, frontendFixtureTemplates)
	_, err := loadTargetAndRegistry(dir)
	if err == nil || !strings.Contains(err.Error(), "not a page-scope overlay") {
		t.Fatalf("page_kind on a non-page overlay must fail the load, got %v", err)
	}
}

// --- closed-set helpers and the JS language module --------------------------

// formPayloadKeys is the composite payload-shape helper: money and quantity
// occupy their main key plus the fixed satellite, address the six subkeys,
// and every other declared type exactly its own key. A new satellite-carrying
// type that skips handling here would silently lose its satellites on the
// load path — the money/quantity/address branches are asserted individually
// so the shape stays pinned.
func TestFormPayloadKeys(t *testing.T) {
	col := func(typ, name string) []string {
		return bir.FieldColumns(bir.Field{Name: name, Type: typ})
	}
	if got := col("money", "total"); len(got) != 2 || got[0] != "total" || got[1] != "total_currency" {
		t.Fatalf("money keys = %v", got)
	}
	if got := col("quantity", "qty"); len(got) != 2 || got[1] != "qty_unit" {
		t.Fatalf("quantity keys = %v", got)
	}
	if got := col("address", "addr"); len(got) != 6 || got[0] != "addr_line1" || got[5] != "addr_postal_code" {
		t.Fatalf("address keys = %v", got)
	}
	if got := col("string", "name"); len(got) != 1 || got[0] != "name" {
		t.Fatalf("simple keys = %v", got)
	}
}

// The JS string escaper is the package's frontend language module; its
// contract is that a quote, backslash or line terminator in an author-written
// label cannot break out of the single-quoted literal it is placed in.
func TestJsStrEscapesSpecials(t *testing.T) {
	cases := map[string]string{
		`客户`:          `客户`,
		`it's`:        `it\'s`,
		`back\slash`:  `back\\slash`,
		"line\nbreak": `line\nbreak`,
		"cr\r":        `cr\r`,
		``:            ``,
	}
	for in, want := range cases {
		if got := jsStr(in); got != want {
			t.Errorf("jsStr(%q) = %q, want %q", in, got, want)
		}
	}
}

// composeFixtureTemplates mirrors the real v2 targets' list branch
// (templates/vue/overlays/list.vue.jet:23): a column carrying a CellExpr
// renders as a TDesign `cell:` function instead of a plain key. The shared
// fixture is copied rather than edited so the other frontend tests keep
// asserting the plain-column shape unchanged.
func composeFixtureTemplates() map[string]string {
	tpl := make(map[string]string, len(frontendFixtureTemplates))
	for k, v := range frontendFixtureTemplates {
		tpl[k] = v
	}
	tpl["list.vue.jet"] = "list {{ .Entity }} cols {{ range .Columns }}{{ .Name }}:{{ .Label }}" +
		"{{ if .CellExpr }} cell({{ .CellExpr }}){{ end }} {{ end }}"
	return tpl
}

// TestRenderFrontendComposeColumnCell is the ps:compose RENDER-axis gate.
//
// ps:compose has a second carrier below the IR: ListColumnView.CellExpr (the
// list view model, filled from tir.PageCol.CellExpr) and the `cell:` branch
// the two real list templates render from it. The IR axis is gated by
// TestV2IRGolden/conformance-presentation-x6, but without this test the render
// axis is ungated: mutating context_frontend.go's fill (dropping CellExpr) or
// the templates' `{{ if .CellExpr }}` branch leaves the whole repo green while
// the composed cell silently disappears from every generated list page. R53
// added this gate alongside the ps:blocks one (TestRenderFrontendBlocksRenderPanel)
// for the same reason.
//
// It drives the same code path (a list page carrying a tir.PageCol with a
// CellExpr) and asserts the pre-baked expression is what the view model
// renders — matching the real targets' `h('span', <expr>)`.
func TestRenderFrontendComposeColumnCell(t *testing.T) {
	manifest := strings.Replace(frontendFixtureManifest,
		"    string: string\n", "    string: string\n    compose: string\n", 1)
	dir := writeFixtureTarget(t, manifest, frontendFixtureRegistry, composeFixtureTemplates())
	r := loadFrontendFixture(t, dir)

	fe := fixtureFrontend()
	fe.Pages[0].Columns = append(fe.Pages[0].Columns, tir.PageCol{
		Name: "identity", Label: "客户", Type: "compose",
		Format:   "{name} · {level}",
		Parts:    []string{"name", "level"},
		CellExpr: "row.name + ' · ' + row.level",
	})

	out := NewWriter(t.TempDir())
	if _, err := r.RenderFrontend(fe, fixtureFrontendBackend(), out); err != nil {
		t.Fatalf("render: %v", err)
	}
	body, err := os.ReadFile(filepath.Join(out.root, "frontend/src/views/CustomerList.vue"))
	if err != nil {
		t.Fatalf("read list output: %v", err)
	}
	got := string(body)

	if !strings.Contains(got, "identity:客户 cell(row.name + ' · ' + row.level)") {
		t.Fatalf("a compose column's CellExpr must render as the cell function; got:\n%s", got)
	}
	// The plain columns must NOT gain a cell function: the branch keys on the
	// expression, so a regression that rendered every column through `cell:`
	// would show up here.
	if strings.Contains(got, "name:名称 cell(") {
		t.Fatalf("a plain column must not render a cell function; got:\n%s", got)
	}
}
