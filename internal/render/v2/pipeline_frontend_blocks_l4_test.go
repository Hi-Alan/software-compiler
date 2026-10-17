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

// This file is the L4-DATA-PATH gate for the two block kinds S6a batch 3 wires
// (00-decisions §8 item 5): filter-bar and related-list.
//
// The batch's acceptance criterion is one sentence —「blocks 的数据路径都来自 L4」—
// and it is a claim about the PRODUCT, not about the IR. The golden over
// data.projection.yaml (internal/compile TestV2IRGolden/blocks-showcase) shows
// the wire contract declares a path; it says nothing about whether the emitted
// page then re-derives that path itself. The second shape is the one that
// matters: a page that spells `/api/invoices` inline is a second source of truth
// no contract change can steer, and it is invisible in every artifact this repo
// compares.
//
// So this gate reads the emitted Vue page and asserts the negative space
// directly — no transport path literal in the component — and pins the positive
// half it must use INSTEAD: the named client function the wire's source
// composed. Both halves are one gate because either alone is satisfiable by the
// wrong implementation: a page with no path literal and no fetcher call renders
// an empty region, which is not a data path at all.
//
// SCOPE: BOTH real frontend targets. templates/vue-cap now carries the same
// filter-bar and related-list branches (templates/vue-cap/overlays/list.vue.jet
// and api.ts.jet), so this file drives realFrontendTargets and asserts each
// target emits the wire's declared shapes. The gap the S6a-B3 report registered
// — cap rendered neither region — is closed by the S6a-B3 closeout; see
// docs/planning/integrate-sc-mini/reports/S6a-B3-closeout.md.

// transportPathLiteral matches a transport path as a string literal in the
// emitted TypeScript — the shape a self-assembled path takes (`'/api/x'`,
// `"/api/x"`, a template literal).
//
// It deliberately does NOT match a bare `/api/…` inside a comment, and it does
// not match the import specifier `'@/api/customers'`, which names a MODULE
// rather than a route. The import line is asserted positively in the api-client
// case instead, so nothing is left unasserted by the exclusion.
var transportPathLiteral = regexp.MustCompile(`['"\x60]/api/`)

// blocksWire is fixtureWire() plus the /customers list view carrying one
// filter-bar and one related-list region, shaped exactly as
// internal/projection/wire composes them for examples/blocks-showcase.
//
// The fixture frontend's list page declares no layout carrier, so the shape is
// unreachable without this — the same reason reportingWire exists one region
// over. The host entity is Customer and the relation is `invoices`, which is
// what makes the fetch name `fetchCustomerRelatedInvoices`
// (relatedFetchName derives it from host entity + relation).
func blocksWire() *wire.Contract {
	c := fixtureWire()
	c.Views = append(c.Views, wire.ViewShape{
		ViewID: "/customers", Kind: "list", Entity: "Customer",
		Filters: []*wire.FilterShape{{
			BlockID: "filter-bar", Kind: "filter-bar",
			Source: "list", QueryKey: "filter",
			Fields: []wire.FilterFieldView{
				{Name: "name", Label: "名称", Type: "string"},
				{Name: "level", Label: "等级", Type: "enum", Values: []string{"lead", "active"}},
			},
		}},
		Related: []*wire.RelatedShape{
			{
				BlockID: "related-list", Kind: "related-list",
				Relation: "invoices", Target: "Invoice",
				Source: "related_invoices",
				Columns: []wire.RelatedColumn{
					{Key: "id", Title: "id"},
					{Key: "amount", Title: "金额"},
				},
			},
		},
		// The SOURCE is a separate entry from the shape, and both are needed:
		// attachRelated appends one per relation after the shape is composed
		// (blocks.go), the page context reads the shape, and the api client
		// reads the source. Declaring the shape alone is what a hand-written
		// fixture gets wrong — the page would render and the fetcher would not
		// exist — so the fixture states both halves.
		Sources: []wire.Source{
			{Name: "list", Method: "GET", Path: "/api/customers", Response: "CustomerListResponse"},
			{Name: "related_invoices", Method: "GET", Path: "/api/invoices", Response: "InvoiceListResponse"},
		},
	})
	return c
}

// TestRenderRealTemplateBlocksDataPathIsL4 is the L4-data-path gate for both
// block kinds. It renders the REAL templates/vue list page carrying a
// filter-bar and a related-list, and asserts:
//
//  1. the page spells NO transport path literal — it does not assemble its own
//     data path (the §8 rule, and the batch's acceptance sentence);
//  2. the filter bar sends the wire's declared query key and ranges over the
//     wire's declared field set — labels, types, and an enum's declared closed
//     set included — and the control it mounts is chosen by the declared type;
//  3. the related list renders the wire's declared COLUMN set and calls the
//     client function named for the wire's source.
//
// Assertions 2 and 3 are what keep assertion 1 honest. "No path literal" is
// satisfied by a page that reads nothing, so the positive half must hold or the
// gate would pass a region that silently renders empty.
//
// # The values field IS asserted; the closed set reaches the product
//
// The contract's FilterFieldView.Values (an enum field's declared closed set)
// reaches this page's context and is carried into the emitted entry
// (`{ name, label, type, values }`); the enum control then branches on the
// declared type and mounts a choice list over exactly those values. Both targets
// emit it. The registered gap this comment used to describe — the entry dropped
// `values` and every control was an unconditional t-input, so an enum filter was
// a free-text box that could submit a value the closed set excludes — is closed
// by the S6a-B3 closeout; see
// docs/planning/integrate-sc-mini/reports/S6a-B3-closeout.md.
func TestRenderRealTemplateBlocksDataPathIsL4(t *testing.T) {
	// The spelling of "the bar narrows the host's list read" differs per target:
	// the plain page folds the bar in through its withSearch/filterQuery pair,
	// while the cap shell merges it into its own buildQuery. The expectation is
	// per target so neither target's merge point goes unchecked.
	narrowList := map[string]string{
		"vue":     "await listCustomer(withSearch(filterQuery()))",
		"vue-cap": "Object.assign(params, filterQuery())",
	}
	// The plain target renders a region's BODY only inside PageFrame's region
	// slot, so the fixture declares a layout carrier naming both regions;
	// without it the page emits the script halves and no control at all, and the
	// control assertion below would be vacuous. The cap shell renders the two
	// regions inline and ignores the carrier, so the same patch is harmless
	// there.
	layoutPatch := func(fe *tir.Frontend) {
		fe.Pages[0].Layout = &tir.PageLayout{
			Type: "template", Mode: "stack-3",
			Blocks: []tir.PageLayoutBlock{
				{ID: "filter-bar", Kind: "filter-bar", Title: "筛选"},
				{ID: "related-list", Kind: "related-list", Title: "发票", Related: "invoices"},
			},
		}
	}
	for _, target := range realFrontendTargets {
		t.Run(target, func(t *testing.T) {
			got := renderRealList(t, target, layoutPatch, blocksWire())

			// ---- 1. the page assembles no path of its own --------------------
			if loc := transportPathLiteral.FindString(got); loc != "" {
				t.Fatalf("real %s list.vue.jet must not assemble a transport path — the block's "+
					"data path is L4's (the wire contract composes it, the page names the source); "+
					"found %q in:\n%s", target, loc, got)
			}

			// ---- 2. the filter bar rides the wire's declaration --------------
			// The query key is the L4 spelling, not a target's own name.
			if !strings.Contains(got, "queryKey: 'filter'") {
				t.Fatalf("real %s list.vue.jet must carry the wire's declared filter query key; got:\n%s", target, got)
			}
			// The control set is the wire's field set, one entry per declared
			// field, label included — a control rendering a raw column name would
			// be a page that re-derived the shape.
			if !strings.Contains(got, "{ name: 'name', label: '名称', type: 'string' }") {
				t.Fatalf("real %s list.vue.jet must render the wire's declared string filter field; got:\n%s", target, got)
			}
			// The enum field carries its declared closed set INTO the emitted
			// entry, and the control branches on the declared type so an enum
			// mounts a choice list over exactly those values. Both halves are the
			// gate for the closed set: an entry without `values`, or an enum
			// mounted as free text, is the defect where the contract's closed set
			// never reaches the product.
			if !strings.Contains(got, "{ name: 'level', label: '等级', type: 'enum', values: ['lead', 'active'] }") {
				t.Fatalf("real %s list.vue.jet must carry the wire's declared enum closed set into its field entry; got:\n%s", target, got)
			}
			if !strings.Contains(got, `<t-option v-for="v in f.values"`) {
				t.Fatalf("real %s list.vue.jet must mount the enum filter as a choice control over the closed set, not an unconditional text box; got:\n%s", target, got)
			}
			// The bar narrows the HOST's list request rather than opening its own,
			// and the parameter name is the one the wire declared (asserted via
			// the query key above).
			want, ok := narrowList[target]
			if !ok {
				t.Fatalf("no filter-narrowing expectation declared for target %q", target)
			}
			if !strings.Contains(got, want) {
				t.Fatalf("real %s list.vue.jet must narrow the host's list read with the filter values (%q); got:\n%s", target, want, got)
			}

			// ---- 3. the related list reads the wire's source -----------------
			// The declared column set reaches the table: a template that
			// enumerated the response instead would render whatever the row
			// happened to carry, and this table would be absent.
			if !strings.Contains(got, "const rel_related_list_columns = [") {
				t.Fatalf("real %s list.vue.jet must declare the related-list's column table from the wire; got:\n%s", target, got)
			}
			for _, want := range []string{
				"{ colKey: 'id', title: 'id' }",
				"{ colKey: 'amount', title: '金额' }",
			} {
				if !strings.Contains(got, want) {
					t.Fatalf("real %s list.vue.jet must render the wire's declared related column %s; got:\n%s", target, want, got)
				}
			}
			// The request goes through the client function api.ts emits for the
			// wire's source — the page asks for the relation by NAME, which is
			// what keeps the path in L4.
			if !strings.Contains(got, "await fetchCustomerRelatedInvoices(") {
				t.Fatalf("real %s list.vue.jet must call the client function for the wire's related source; got:\n%s", target, got)
			}
			// ...and it is its OWN request: not a parameter of the host's list
			// call.
			if strings.Contains(got, "await listCustomer(withSearch(filterQuery()), ") {
				t.Fatalf("real %s list.vue.jet must not fold the related read into the host's list request (§8: 默认独立请求); got:\n%s", target, got)
			}
		})
	}
}

// TestRenderRealTemplateRefusedBlocksLeaveNoRegion guards the render-side half
// of the refusal. blocks.go drops the whole region when it refuses (return
// nil), so the page context must leave that block WITHOUT a shape — and the real
// template must then render nothing for it rather than an empty region that
// reads as a broken page.
//
// This is the consumer-point half of PRES-032/PRES-058. The wire's half is
// gated by conformance/extensions/wire.x6's four negative cases, and those
// assert a compile-time DIAGNOSTIC — which says nothing about the page. Without
// this case a renderer that emitted every declared block regardless would leave
// all four negative cases passing while the product showed an empty filter bar
// and a stale related-list request to the user.
//
// SCOPE: vue only — the one gate in this file that does NOT drive
// realFrontendTargets, and it cannot. Its fourth assertion says the layout
// CARRIER still reaches the page, and templates/vue-cap has no carrier: it
// mounts a region from its SHAPE (`{{- if .Filters }}`,
// templates/vue-cap/overlays/list.vue.jet:246) and ignores the layout tree.
// Driven over both targets at R69 the case fails on that assertion alone while
// the three refusal assertions pass on cap too, so the exclusion is a property
// of the mechanism under test, not of the refusal. Registered as §3 #27 instead
// of papered over with a per-target expectation.
func TestRenderRealTemplateRefusedBlocksLeaveNoRegion(t *testing.T) {
	// A wire whose /customers view carries NEITHER shape: exactly the state
	// blocks.go leaves behind when it refuses a bar or a list.
	c := fixtureWire()
	c.Views = append(c.Views, wire.ViewShape{
		ViewID: "/customers", Kind: "list", Entity: "Customer",
	})
	// The page still DECLARES both blocks — the layout carrier is the
	// presentation layer's, and the refusal happens downstream of it. That
	// separation is the point: the declaration survives, the shape does not.
	patch := func(fe *tir.Frontend) {
		fe.Pages[0].Layout = &tir.PageLayout{
			Type: "template",
			Mode: "stack-3",
			Blocks: []tir.PageLayoutBlock{
				{ID: "filter-bar", Kind: "filter-bar", Title: "筛选"},
				{ID: "related-list", Kind: "related-list", Title: "发票", Related: "invoices"},
			},
		}
	}
	got := renderRealList(t, "vue", patch, c)

	// The shape tables are absent — there is nothing to render from.
	if strings.Contains(got, "const filterShapes = [") {
		t.Fatalf("real list.vue.jet must declare no filter shape when the wire refused the bar; got:\n%s", got)
	}
	if strings.Contains(got, "const rel_related_list_columns = [") {
		t.Fatalf("real list.vue.jet must declare no related column table when the wire refused the list; got:\n%s", got)
	}
	// And no stale request: a page that still called the related client would
	// fetch a region the compiler already declared illegal.
	if strings.Contains(got, "fetchCustomerRelatedInvoices(") {
		t.Fatalf("real list.vue.jet must not request a region the wire refused; got:\n%s", got)
	}
	// The declaration itself must still reach the page — otherwise this case
	// would also pass on a renderer that dropped the layout carrier wholesale,
	// which is a different defect and would leave the whole region tree unchecked.
	if !strings.Contains(got, `"filter-bar"`) || !strings.Contains(got, `"related-list"`) {
		t.Fatalf("the layout carrier must still reach the page; only the SHAPE is dropped by a refusal; got:\n%s", got)
	}
}

// TestRenderRealTemplateBlocksReadTheApiClient is the file-level half of the
// L4 rule, on the OTHER file.
//
// The gate above reads the page. This reads the api client module the page
// imports, and asserts the transport path is declared THERE — once, inside the
// fetcher for the wire's composed source. It is the positive counterpart to the
// page's negative assertion: together they say the path is written down exactly
// once, in the layer that owns it, and the page only ever names it.
//
// It also pins the two-regions-one-request rule blocks.go's relatedSourceName
// exists to enforce: two related regions over the SAME relation must produce
// ONE fetcher, because a second request for a relation already being read is a
// duplicate no reader can explain. The dedup is in the page context
// (context_frontend.go seenFetch), so the assertion belongs on the emitted file.
//
// The module is named for the HOST entity, not the target: relatedFetchName
// derives the fetcher from (host entity, relation), and the api module is the
// host's. Asserting the host's module is therefore also asserting that naming
// rule — a fetcher filed under the target's entity would be a different (and
// wrong) derivation.
//
// SCOPE: BOTH real frontend targets, like the page-level gate above. Every
// target renders its own api-scoped overlay (templates/<target>/overlays/
// api.ts.jet) into its own api module; asserting only vue's left cap's
// {{- range .RelatedFetchs }} branch with no gate over it, so the cap page
// could call a client function the cap module never declared and every
// artifact this repo compares would stay green. Each target is read at ITS
// own module path (the target's declared paths.api under its root), never at
// a path borrowed from the other target.
func TestRenderRealTemplateBlocksReadTheApiClient(t *testing.T) {
	// The api client module each target writes, relative to out.root: the
	// target's declared root ("frontend") + paths.api
	// ("src/api/{{ .API.Name }}.ts"), with .API.Name the host entity's API
	// entry name ("customers") — a TIR fact, target-independent. Both targets
	// declare the same root and the same paths.api today, so the two land on
	// the same path; it is spelled per target so a target that moved its api
	// module is read at ITS path rather than silently mis-asserted.
	apiModule := map[string]string{
		"vue":     "frontend/src/api/customers.ts",
		"vue-cap": "frontend/src/api/customers.ts",
	}
	// The transport line the fetcher spells. Both real api.ts.jet files emit
	// `http.get('/api/invoices', { params })`; what differs between the
	// targets is only the http IMPORT (@/services/http in cap, ./http in
	// vue), which is asserted nowhere here and is not the fetcher's call.
	// Spelled per target so a target whose fetcher call moved is still read
	// at its real spelling.
	transportLine := map[string]string{
		"vue":     "return http.get('/api/invoices', { params })",
		"vue-cap": "return http.get('/api/invoices', { params })",
	}
	for _, target := range realFrontendTargets {
		t.Run(target, func(t *testing.T) {
			r := loadFrontendFixture(t, realTemplateDir(target))
			// Two related regions over the same relation, which
			// relatedSourceName derives to the same source name.
			c := fixtureWire()
			c.Views = append(c.Views, wire.ViewShape{
				ViewID: "/customers", Kind: "list", Entity: "Customer",
				Related: []*wire.RelatedShape{
					{BlockID: "rel-a", Kind: "related-list", Relation: "invoices", Target: "Invoice", Source: "related_invoices"},
					{BlockID: "rel-b", Kind: "related-list", Relation: "invoices", Target: "Invoice", Source: "related_invoices"},
				},
				// ONE source for the relation, both regions read it — which is
				// what relatedSourceName buys and what the one-fetcher
				// assertion below checks. Two sources would be the duplicate
				// this rule prevents.
				Sources: []wire.Source{
					{Name: "list", Method: "GET", Path: "/api/customers", Response: "CustomerListResponse"},
					{Name: "related_invoices", Method: "GET", Path: "/api/invoices", Response: "InvoiceListResponse"},
				},
			})
			r.SetWire(c)
			out := NewWriter(t.TempDir())
			if _, err := r.RenderFrontend(fixtureFrontend(), fixtureFrontendBackend(), out); err != nil {
				t.Fatalf("render through real target %s: %v", target, err)
			}
			path, ok := apiModule[target]
			if !ok {
				t.Fatalf("no api-client module path declared for target %q", target)
			}
			body, err := os.ReadFile(filepath.Join(out.root, path))
			if err != nil {
				t.Fatalf("read real target %s's api client module (%s): %v", target, path, err)
			}
			got := string(body)

			// The transport path appears once, inside the fetcher — the
			// page's negative assertion above says it appears NOWHERE else.
			want, ok := transportLine[target]
			if !ok {
				t.Fatalf("no transport-line expectation declared for target %q", target)
			}
			if !strings.Contains(got, want) {
				t.Fatalf("real %s api.ts.jet must declare the related source's transport path in its fetcher (%q); got:\n%s", target, want, got)
			}
			// One request per relation: the fetcher is declared exactly once
			// no matter how many regions read it.
			if n := strings.Count(got, "export function fetchCustomerRelatedInvoices("); n != 1 {
				t.Fatalf("real %s api.ts.jet must declare ONE fetcher for the relation (two regions read it); got %d declarations:\n%s", target, n, got)
			}
		})
	}
}
