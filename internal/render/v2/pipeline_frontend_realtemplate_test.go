package v2

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/projection/wire"
	"github.com/Alan/SoftwareCompiler/internal/tir2"
)

// This file is the REAL-TEMPLATE-axis gate (R54). Every other frontend test
// drives a synthetic target written by writeFixtureTarget with hand-written
// approximations of the real .vue.jet files (see frontendFixtureTemplates and
// blocksFixtureTemplates/composeFixtureTemplates). Those approximations are
// self-consistent, so a mutation of the REAL templates/vue.v2 and
// templates/vue-cap.v2 files left the whole repo green: the real templates
// were not load-bearing on any test.
//
// These tests load the real target directories and render the same fixture IR
// through them, asserting on the markup the real templates produce. Mutating
// the real form.vue.jet block-header branch or the real list.vue.jet cell
// branch now goes RED here.

// realTemplateDir returns the path from this package directory (repo-root's
// internal/render/v2) to a real v2 frontend target under the repo's templates/
// tree. Tests run with the package dir as the working directory, so the repo
// root is three levels up.
func realTemplateDir(name string) string {
	return filepath.Join("..", "..", "..", "templates", name)
}

// realFrontendTargets are the two real v2 frontend targets. Both carry the
// same block-header branch (form.vue.jet) and cell branch (list.vue.jet), so
// each gate below asserts both.
var realFrontendTargets = []string{"vue.v2", "vue-cap.v2"}

// TestRenderRealTemplateBlocksPanel is the ps:blocks REAL-TEMPLATE-axis gate.
//
// It loads the real target directory (not a synthetic one) and renders a
// form page carrying a tir2.PageBlock through the REAL form.vue.jet. The real
// template's block branch emits one <t-collapse-panel header="{{ .Title }}">;
// the title must be the block's Title. Mutating the real template's header
// from .Title to .ID — still a valid template — makes this fail, which is the
// proof the real file is load-bearing.
func TestRenderRealTemplateBlocksPanel(t *testing.T) {
	for _, target := range realFrontendTargets {
		t.Run(target, func(t *testing.T) {
			r := loadFrontendFixture(t, realTemplateDir(target))

			fe := fixtureFrontend()
			block := []tir2.PageBlock{{
				ID: "main", Type: "field-group", Title: "基本信息",
				Fields: []string{"name", "budget"},
			}}
			fe.Pages[1].Blocks = block
			fe.Pages[2].Blocks = block

			out := NewWriter(t.TempDir())
			if _, err := r.RenderFrontend(fe, fixtureFrontendBackend(), out); err != nil {
				t.Fatalf("render through real target %s: %v", target, err)
			}
			body, err := os.ReadFile(filepath.Join(out.root, "frontend/src/views/CustomerForm.vue"))
			if err != nil {
				t.Fatalf("read form output: %v", err)
			}
			got := string(body)

			// The real template must emit the collapse panel with the block's
			// Title reaching the header attribute.
			if !strings.Contains(got, `<t-collapse-panel header="基本信息">`) {
				t.Fatalf("real %s form.vue.jet must render the block Title into the collapse-panel header; got:\n%s", target, got)
			}
			// ...and it must be the Title, not the ID: a header reading the
			// ID is the exact shape a .Title->.ID mutation produces.
			if strings.Contains(got, `<t-collapse-panel header="main">`) {
				t.Fatalf("the panel header must be the block's Title, not its ID; got:\n%s", got)
			}
		})
	}
}

// TestRenderRealTemplateComposeColumnCell is the ps:compose REAL-TEMPLATE-axis
// gate.
//
// It loads the real target directory and renders a list page carrying a
// tir2.PageCol with a CellExpr through the REAL list.vue.jet. The real
// template's cell branch emits `, cell: (h: …) => h('span', <cell_expr>)`.
// Dropping that branch (e.g. `{{ if .CellExpr }}` -> `{{ if false }}`) makes
// this fail, which is the proof the real file is load-bearing.
func TestRenderRealTemplateComposeColumnCell(t *testing.T) {
	for _, target := range realFrontendTargets {
		t.Run(target, func(t *testing.T) {
			r := loadFrontendFixture(t, realTemplateDir(target))

			fe := fixtureFrontend()
			fe.Pages[0].Columns = append(fe.Pages[0].Columns, tir2.PageCol{
				Name: "identity", Label: "客户", Type: "compose",
				Format:   "{name} · {level}",
				Parts:    []string{"name", "level"},
				CellExpr: "row.name + ' · ' + row.level",
			})

			out := NewWriter(t.TempDir())
			if _, err := r.RenderFrontend(fe, fixtureFrontendBackend(), out); err != nil {
				t.Fatalf("render through real target %s: %v", target, err)
			}
			body, err := os.ReadFile(filepath.Join(out.root, "frontend/src/views/CustomerList.vue"))
			if err != nil {
				t.Fatalf("read list output: %v", err)
			}
			got := string(body)

			// The real template must render the composed expression through
			// the TDesign cell function.
			if !strings.Contains(got, `=> h('span', row.name + ' · ' + row.level)`) {
				t.Fatalf("real %s list.vue.jet must render the compose CellExpr as h('span', <expr>); got:\n%s", target, got)
			}
		})
	}
}

// reportingWire is fixtureWire() plus the list view's reporting regions
// (S4-B): one stats shape and one breakdown shape attached to the /customers
// list view. The real list.vue.jet renders both regions from these. The base
// fixture wire carries only the /customers/create form view, so without this
// addition the stats/breakdowns branches of the real template are
// unreachable — the page context finds no view to read a shape from.
func reportingWire() *wire.Contract {
	c := fixtureWire()
	c.Views = append(c.Views, wire.ViewShape{
		ViewID: "/customers", Kind: "list", Entity: "Customer",
		Stats: &wire.StatsShape{
			Cells: []wire.Cell{{
				Range: "this_month", Metric: "ticket_count",
				JSONPath: ".this_month.ticket_count", Label: "本月工单", Unit: "件",
			}},
		},
		Breakdowns: []*wire.BreakdownShape{{
			Name: "by_state", Label: "状态", GroupBy: "by_state", GroupLabel: "状态",
			Ranges: []wire.RangeView{{Name: "this_month", Label: "本月"}},
			Rows:   []wire.BreakdownRow{{Key: "lead", Label: "线索"}},
		}},
	})
	return c
}

// renderRealList renders the fixture frontend (optionally patched) through the
// real target directory and returns the real list.vue.jet output.
func renderRealList(t *testing.T, target string, patch func(*tir2.Frontend), w *wire.Contract) string {
	t.Helper()
	r := loadFrontendFixture(t, realTemplateDir(target))
	if w != nil {
		r.SetWire(w)
	}
	fe := fixtureFrontend()
	if patch != nil {
		patch(fe)
	}
	out := NewWriter(t.TempDir())
	if _, err := r.RenderFrontend(fe, fixtureFrontendBackend(), out); err != nil {
		t.Fatalf("render through real target %s: %v", target, err)
	}
	body, err := os.ReadFile(filepath.Join(out.root, "frontend/src/views/CustomerList.vue"))
	if err != nil {
		t.Fatalf("read list output: %v", err)
	}
	return string(body)
}

// renderRealForm is renderRealList for the form page component.
func renderRealForm(t *testing.T, target string, patch func(*tir2.Frontend)) string {
	t.Helper()
	r := loadFrontendFixture(t, realTemplateDir(target))
	fe := fixtureFrontend()
	if patch != nil {
		patch(fe)
	}
	out := NewWriter(t.TempDir())
	if _, err := r.RenderFrontend(fe, fixtureFrontendBackend(), out); err != nil {
		t.Fatalf("render through real target %s: %v", target, err)
	}
	body, err := os.ReadFile(filepath.Join(out.root, "frontend/src/views/CustomerForm.vue"))
	if err != nil {
		t.Fatalf("read form output: %v", err)
	}
	return string(body)
}

// TestRenderRealTemplateListStats is the ps:stats (S4-B reporting) REAL-TEMPLATE
// gate for the list page.
//
// It attaches one stats shape to the wire's /customers list view and renders
// through the REAL list.vue.jet. The real template's stats branch emits the
// flattened `statCells` table and the stat bar markup; the cell's json_path is
// the wire's declared read address, carried verbatim. Dropping the branch
// (`{{ if .Stats }}` -> `{{ if false }}`) removes the table and makes this
// fail, which is the proof the real file is load-bearing.
func TestRenderRealTemplateListStats(t *testing.T) {
	for _, target := range realFrontendTargets {
		t.Run(target, func(t *testing.T) {
			got := renderRealList(t, target, nil, reportingWire())

			want := "  { range: 'this_month', metric: 'ticket_count', jsonPath: '.this_month.ticket_count', label: '本月工单', unit: '件' },"
			if !strings.Contains(got, want) {
				t.Fatalf("real %s list.vue.jet must render the stats cell declared on the wire; want %q; got:\n%s", target, want, got)
			}
			if !strings.Contains(got, "const statCells = [") {
				t.Fatalf("real %s list.vue.jet must declare the statCells table; got:\n%s", target, got)
			}
			if !strings.Contains(got, `<div class="stat-bar">`) {
				t.Fatalf("real %s list.vue.jet must render the stats region markup; got:\n%s", target, got)
			}
		})
	}
}

// TestRenderRealTemplateListBreakdowns is the ps:breakdowns (S4-B reporting)
// REAL-TEMPLATE gate for the list page.
//
// It attaches one breakdown shape to the wire's /customers list view and
// renders through the REAL list.vue.jet. The real template's breakdowns branch
// emits one bd_<name>_* binding set per region (label, ranges, declared rows)
// plus the bd-section markup. Dropping the branch (`{{ if .Breakdowns }}` ->
// `{{ if false }}`) makes this fail, which is the proof the real file is
// load-bearing.
func TestRenderRealTemplateListBreakdowns(t *testing.T) {
	for _, target := range realFrontendTargets {
		t.Run(target, func(t *testing.T) {
			got := renderRealList(t, target, nil, reportingWire())

			if !strings.Contains(got, "const bd_by_state_label = '状态'") {
				t.Fatalf("real %s list.vue.jet must render the breakdown region label; got:\n%s", target, got)
			}
			if !strings.Contains(got, "const bd_by_state_ranges = [") {
				t.Fatalf("real %s list.vue.jet must render the breakdown region ranges; got:\n%s", target, got)
			}
			// The declared closed-set row must be carried (the row the
			// response is zero-filled against), not the runtime-set fallback.
			if !strings.Contains(got, "  { key: 'lead', label: '线索' },") {
				t.Fatalf("real %s list.vue.jet must carry the breakdown's declared row; got:\n%s", target, got)
			}
			if !strings.Contains(got, `<div class="bd-section">`) {
				t.Fatalf("real %s list.vue.jet must render the breakdown section markup; got:\n%s", target, got)
			}
		})
	}
}

// TestRenderRealTemplateFormDerive is the ps:derive REAL-TEMPLATE gate for the
// form page.
//
// It attaches one tir2.DeriveAction to the form pages and renders through the
// REAL form.vue.jet. The real template's derives branch imports the entity's
// derive caller, defines runDerive, and renders one invoke button per action.
// Dropping the branch (`{{ if .Derives }}` -> `{{ if false }}`) makes this
// fail, which is the proof the real file is load-bearing.
//
// Note: templates/vue-cap.v2's manifest documents that derive lowering is not
// landed in the v2 pipeline, so the cap target's form template branch is
// reached here by setting the IR directly — the branch itself is real code in
// the real file and is what this gate makes load-bearing.
func TestRenderRealTemplateFormDerive(t *testing.T) {
	for _, target := range realFrontendTargets {
		t.Run(target, func(t *testing.T) {
			derives := []tir2.DeriveAction{{Action: "convert"}}
			got := renderRealForm(t, target, func(fe *tir2.Frontend) {
				fe.Pages[1].Derives = derives
				fe.Pages[2].Derives = derives
			})

			if !strings.Contains(got, "await deriveCustomer(Number(id.value), action)") {
				t.Fatalf("real %s form.vue.jet must define runDerive against the entity's derive caller; got:\n%s", target, got)
			}
			if !strings.Contains(got, `<t-button v-if="isEdit" variant="outline" @click="runDerive('convert')">convert</t-button>`) {
				t.Fatalf("real %s form.vue.jet must render the derive action's button; got:\n%s", target, got)
			}
		})
	}
}

// TestRenderRealTemplateAddressColumnCell is the address-column REAL-TEMPLATE
// gate for the list page.
//
// It adds one column of declared type "address" and renders through the REAL
// list.vue.jet. The real template's `{{ if .Type == "address" }}` branch emits
// a cell function that joins the field's six subkeys — the address payload
// shape the form's field_init also carries (formPayloadKeys' address case).
// Dropping the branch (`{{ if .Type == "address" }}` -> `{{ if false }}`)
// makes this fail, which is the proof the real file is load-bearing.
func TestRenderRealTemplateAddressColumnCell(t *testing.T) {
	for _, target := range realFrontendTargets {
		t.Run(target, func(t *testing.T) {
			got := renderRealList(t, target, func(fe *tir2.Frontend) {
				fe.Pages[0].Columns = append(fe.Pages[0].Columns,
					tir2.PageCol{Name: "addr", Label: "地址", Type: "address"})
			}, nil)

			want := "cell: (_h: unknown, { row }: { row: Record<string, unknown> }) => [row.addr_line1, row.addr_line2, row.addr_city, row.addr_region, row.addr_country, row.addr_postal_code].filter(Boolean).join(', ')"
			if !strings.Contains(got, want) {
				t.Fatalf("real %s list.vue.jet must render an address column through its six-subkey cell function; want %q; got:\n%s", target, want, got)
			}
			// A plain column must NOT gain the address cell: the branch keys
			// on the declared type, so a regression that rendered every
			// column through it would show up here.
			if strings.Contains(got, "row.name_line1") {
				t.Fatalf("a non-address column must not render the address cell; got:\n%s", got)
			}
		})
	}
}
