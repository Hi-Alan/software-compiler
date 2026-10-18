package v2

import (
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// This file pins the single source of the list page's page size: the caps
// come from the endpoint's DP L3 projection (CapIR DefaultPageSize /
// MaxPageSize when declared, the crud baseline 20/100 when not), while the
// transport key names stay the target's declared vocabulary. Before the
// frontend read the projection it rendered the target's 20/100 even when the
// backend served 50/80 — one request, two page sizes.

// listPageContext is the only list page the fixture frontend declares.
func listPageContext(t *testing.T, r *Renderer, be *tir.Backend) *FrontendPageContext {
	t.Helper()
	pages, err := buildFrontendPageContexts(r, fixtureFrontend(), be)
	if err != nil {
		t.Fatalf("page contexts: %v", err)
	}
	for _, p := range pages {
		if p.Kind == "list" {
			return p
		}
	}
	t.Fatal("no list page context built")
	return nil
}

// TestFrontendPagerUsesProjectedCaps: a declared CapIR cap reaches the
// frontend pager unchanged, and the size key remains the target's.
func TestFrontendPagerUsesProjectedCaps(t *testing.T) {
	dir := writeFixtureTarget(t, frontendFixtureManifest, frontendFixtureRegistry, frontendFixtureTemplates)
	r := loadFrontendFixture(t, dir)

	be := fixtureFrontendBackend()
	be.Endpoints[0].Pagination = &tir.Pagination{Mode: "page", DefaultSize: 50, MaxSize: 80}

	ctx := listPageContext(t, r, be)
	if ctx.Pager == nil {
		t.Fatal("list page carries no pager")
	}
	if ctx.Pager.DefaultSize != 50 || ctx.Pager.MaxSize != 80 {
		t.Fatalf("pager caps = %d/%d, want the projected 50/80",
			ctx.Pager.DefaultSize, ctx.Pager.MaxSize)
	}
	if ctx.Pager.SizeKey != "per_page" {
		t.Fatalf("size key = %q, want the target's per_page", ctx.Pager.SizeKey)
	}
}

// TestFrontendPagerUsesProjectedBaseline: without a declared cap the
// projection carries the crud baseline, and the frontend renders exactly it.
func TestFrontendPagerUsesProjectedBaseline(t *testing.T) {
	dir := writeFixtureTarget(t, frontendFixtureManifest, frontendFixtureRegistry, frontendFixtureTemplates)
	r := loadFrontendFixture(t, dir)

	be := fixtureFrontendBackend()
	be.Endpoints[0].Pagination = &tir.Pagination{Mode: "page", DefaultSize: 20, MaxSize: 100}

	ctx := listPageContext(t, r, be)
	if ctx.Pager == nil {
		t.Fatal("list page carries no pager")
	}
	if ctx.Pager.DefaultSize != 20 || ctx.Pager.MaxSize != 100 {
		t.Fatalf("pager caps = %d/%d, want the projected baseline 20/100",
			ctx.Pager.DefaultSize, ctx.Pager.MaxSize)
	}
}
