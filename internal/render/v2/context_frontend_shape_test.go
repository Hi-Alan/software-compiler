package v2

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/projection/wire"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// context_frontend_shape_test.go — the presentation shape assertions (S6a).
//
// These are the v2 home of the v1 run.sh's frontend greps. That suite
// asserted the generated .vue file's text because it was the only place a
// rendered fact could be checked; the shape it was really pinning was "the
// page presents what the IR declared, and nothing it did not". The v2
// equivalent is the same question asked of the artifact the shipped target
// emits — not of the IR, which only proves what the renderer READ, and not
// of a golden alone, which can be satisfied while the component still binds
// a column the API never returns.
//
// Each assertion therefore reads the emitted file and each carries its own
// falsification half: a declared column that vanished, or an undeclared one
// that appeared, must be visible here rather than in a diff nobody reads.

// shapeWire is the smallest L4 contract a list page needs: one crud set, so
// the row entries and the read source exist.
func shapeWire() *wire.Contract {
	return &wire.Contract{
		App: "shape-demo",
		Actions: []wire.ActionShape{
			{Entity: "Site", Name: "list", Kind: "list", Method: "GET", Path: "/sites"},
			{Entity: "Site", Name: "create", Kind: "create", Method: "POST", Path: "/sites"},
			{Entity: "Site", Name: "update", Kind: "update", Method: "PUT", Path: "/sites/:id"},
			{Entity: "Site", Name: "delete", Kind: "delete", Method: "DELETE", Path: "/sites/:id"},
		},
		Views: []wire.ViewShape{{
			ViewID: "/sites",
			Kind:   "list",
			Entity: "Site",
			Sources: []wire.Source{
				{Name: "list", Method: "GET", Path: "/sites", Response: "SiteListResponse"},
			},
		}},
	}
}

// shapeFrontend is one list page whose columns are the three shapes the
// presentation surface owns: a plain column with a declared label, a column
// whose label is absent (the key is the title of last resort), and an
// address column the template must join over its declared planes.
func shapeFrontend(columns []tir.PageCol) *tir.Frontend {
	return &tir.Frontend{
		App: tir.App{Name: "shape-demo", Title: "Shape"},
		Pages: []tir.Page{{
			Kind:    "list",
			Entity:  "Site",
			Label:   "站点",
			Path:    "/sites",
			API:     "sites",
			Columns: columns,
		}},
		APIs: []tir.API{{Name: "sites", Entity: "Site", Base: "/sites"}},
	}
}

func renderShapeFrontend(t *testing.T, columns []tir.PageCol) string {
	t.Helper()
	r := loadRealFrontendTarget(t, "vue-tdesign")
	r.SetWire(shapeWire())
	out := NewWriter(t.TempDir())
	be := &tir.Backend{
		App: tir.App{Name: "shape-demo", Title: "Shape"},
		// The list page's pager reads DP-derived caps; there is no target
		// page-size fallback.
		Endpoints: []tir.Endpoint{{
			Resource:   "Site",
			Path:       "sites",
			Actions:    []string{"list"},
			Pagination: &tir.Pagination{Mode: "page", DefaultSize: 20, MaxSize: 100},
		}},
	}
	if _, err := r.RenderFrontend(shapeFrontend(columns), be, out); err != nil {
		t.Fatalf("render frontend: %v", err)
	}
	body, err := os.ReadFile(filepath.Join(out.root, "frontend", filepath.FromSlash("src/views/SiteList.vue")))
	if err != nil {
		t.Fatalf("list page missing: %v", err)
	}
	return string(body)
}

// The list page presents exactly the declared columns, in declaration order,
// each spelled from the IR's own key and label. This is the assertion the v1
// grep was reaching for: a golden comparison proves the renderer read the
// column; only the artifact proves the page still shows it.
func TestRenderFrontendListColumnsAreTheDeclaredShape(t *testing.T) {
	page := renderShapeFrontend(t, []tir.PageCol{
		{Name: "code", Label: "编号", Type: "string"},
		{Name: "site_address", Label: "地址", Type: "address"},
		{Name: "level", Label: "等级", Type: "enum"},
	})
	for _, want := range []string{
		"{ colKey: 'code', title: '编号' },",
		"{ colKey: 'level', title: '等级' },",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("list page missing the declared column %q\n--- page ---\n%s", want, page)
		}
	}
	// Declaration order is part of the shape: the presentation spec's
	// column list is ordered, and a renderer that sorted them would be
	// presenting a different page than the one declared.
	if strings.Index(page, "colKey: 'code'") > strings.Index(page, "colKey: 'level'") {
		t.Errorf("columns are not in declaration order:\n%s", page)
	}

	// The falsification half: a column the IR does not declare appears
	// nowhere on the page, and a declared one that was dropped is gone with
	// it — a page that rendered either would be presenting a fact no
	// declaration stated.
	trimmed := renderShapeFrontend(t, []tir.PageCol{
		{Name: "code", Label: "编号", Type: "string"},
	})
	if strings.Contains(trimmed, "colKey: 'level'") {
		t.Errorf("a column the page no longer declares is still presented:\n%s", trimmed)
	}
	if !strings.Contains(trimmed, "colKey: 'code'") {
		t.Errorf("the remaining declared column disappeared with it:\n%s", trimmed)
	}
}

// A composite column's presentation is the join over the planes the declared
// type owns — six subkeys, in the type's order, and no seventh. The v1 grep
// asserted the joined text; what it was protecting was this: a page that
// bound the column but dropped a plane would render an address with a hole
// in it, and nothing in the IR would say so.
func TestRenderFrontendAddressColumnJoinsTheDeclaredPlanes(t *testing.T) {
	page := renderShapeFrontend(t, []tir.PageCol{
		{Name: "site_address", Label: "地址", Type: "address"},
	})
	for _, plane := range []string{"line1", "line2", "city", "region", "country", "postal_code"} {
		want := "row.site_address_" + plane
		if !strings.Contains(page, want) {
			t.Errorf("address column missing the %s plane (%q)\n--- page ---\n%s", plane, want, page)
		}
	}
	if strings.Contains(page, "row.site_address_district") {
		t.Errorf("address column spells a plane the declared type does not own:\n%s", page)
	}

	// The same column declared as a plain type must NOT carry the join: the
	// cell renderer is a fact about the declared type, not about the name.
	plain := renderShapeFrontend(t, []tir.PageCol{
		{Name: "site_address", Label: "地址", Type: "string"},
	})
	if strings.Contains(plain, "site_address_line1") {
		t.Errorf("the composite join was emitted for a non-composite column:\n%s", plain)
	}
	if !strings.Contains(plain, "{ colKey: 'site_address', title: '地址' },") {
		t.Errorf("the plain column lost its own shape:\n%s", plain)
	}
}
