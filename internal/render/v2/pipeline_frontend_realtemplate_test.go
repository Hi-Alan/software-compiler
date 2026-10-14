package v2

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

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
