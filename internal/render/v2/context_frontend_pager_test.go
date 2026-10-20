package v2

import (
	"strings"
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

// TestFrontendPagerRejectsMissingProjectedCaps pins the absence of a target
// fallback on the frontend side too: the pager caps are DP facts, so a
// hand-built TIR with a mode but no caps fails the build instead of rendering
// the target's old 20/100.
func TestFrontendPagerRejectsMissingProjectedCaps(t *testing.T) {
	dir := writeFixtureTarget(t, frontendFixtureManifest, frontendFixtureRegistry, frontendFixtureTemplates)
	r := loadFrontendFixture(t, dir)

	for _, tc := range []struct {
		name string
		pg   *tir.Pagination
		want string
	}{
		{"zero caps", &tir.Pagination{Mode: "page"}, "DP producer"},
		{"no pagination", nil, "DP-derived caps"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			be := fixtureFrontendBackend()
			be.Endpoints[0].Pagination = tc.pg
			_, err := buildFrontendPageContexts(r, fixtureFrontend(), be)
			if err == nil {
				t.Fatal("buildFrontendPageContexts accepted a list page without projected caps")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error %q does not name %q", err, tc.want)
			}
		})
	}
}

// TestFrontendOptionPageSizeReadsTargetOptionsSize: the reference option
// loader is a separate fact from the list caps. Changing the target's
// options_size changes the form field, proving the value is read and not a
// hardcoded 100.
func TestFrontendOptionPageSizeReadsTargetOptionsSize(t *testing.T) {
	manifest := strings.Replace(frontendFixtureManifest, "options_size: 100", "options_size: 77", 1)
	dir := writeFixtureTarget(t, manifest, frontendFixtureRegistry, frontendFixtureTemplates)
	r := loadFrontendFixture(t, dir)

	pages, err := buildFrontendPageContexts(r, fixtureFrontend(), fixtureFrontendBackend())
	if err != nil {
		t.Fatalf("page contexts: %v", err)
	}
	var optionSize int64
	for _, p := range pages {
		if p.Kind != "form" {
			continue
		}
		for _, f := range p.Fields {
			if f.Name == "owner" {
				optionSize = f.OptionPageSize
			}
		}
		break
	}
	if optionSize != 77 {
		t.Fatalf("reference OptionPageSize = %d, want the target's 77", optionSize)
	}
}

// TestFrontendReferenceRequiresOptionsSize: a target that renders a reference
// field without declaring options_size fails the build rather than guessing a
// page size.
func TestFrontendReferenceRequiresOptionsSize(t *testing.T) {
	manifest := strings.Replace(frontendFixtureManifest, "  options_size: 100\n", "", 1)
	dir := writeFixtureTarget(t, manifest, frontendFixtureRegistry, frontendFixtureTemplates)
	r := loadFrontendFixture(t, dir)

	_, err := buildFrontendPageContexts(r, fixtureFrontend(), fixtureFrontendBackend())
	if err == nil || !strings.Contains(err.Error(), "pagination.options_size") {
		t.Fatalf("missing options_size must fail the build naming the key, got %v", err)
	}
}
