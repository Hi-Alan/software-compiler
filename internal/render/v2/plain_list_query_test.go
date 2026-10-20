package v2

import (
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// This file pins the **plain** laravel list query surface (S3b SR-fix):
// the whitelisted keyword search, field filter and sort that the acceptance
// suite's SR-01/SR-02 exercise. The capability came from laravel-cap's
// list.php.jet; the plain target rendered a bare `search` on one column, so
// the transport query keys the wire contract declares went nowhere and the
// filter/sort intents had no rendering at all.
//
// The pins below are deliberately about the *rendered PHP*, not the context:
// the context fields were already shared (context.go SearchColumns/QueryMaps)
// and TestSearchColumnsFallbackChain / TestQueryMapsExcludesComputed already
// pin how they are derived. What was unproven is that the plain target
// consumes them — so these assert the rendered fragment carries the
// whitelists, the OR group, and both transport query names.

// plainListEntity mirrors the acceptance Partner read shape: a tenant
// reference plus string/enum list columns, and a computed key that must not
// reach the query whitelist.
func plainListEntity() tir.Entity {
	return tir.Entity{
		Name: "Partner",
		Fields: []tir.Field{
			{Name: "id", Column: "id", Type: "id", System: true},
			{Name: "tenant", Column: "tenant_id", Type: "reference"},
			{Name: "name", Column: "name", Type: "string"},
			{Name: "code", Column: "code", Type: "string"},
			{Name: "level", Column: "level", Type: "enum"},
		},
		ReadShape: tir.ReadShape{
			ListKeys: []tir.ReadKey{
				{Name: "name", Column: "name", Type: "string"},
				{Name: "code", Column: "code", Type: "string"},
				{Name: "level", Column: "level", Type: "enum"},
				{Name: "total", Column: "total", Type: "integer", Computed: true},
				{Name: "id", Column: "id", Type: "id"},
			},
		},
	}
}

// renderPlainList resolves the list fragment through the target's own
// registry (the same lookup buildMethodsBody does) rather than hardcoding the
// path, so a registry rename breaks this test loudly instead of silently
// skipping the surface it exists to pin.
func renderPlainList(t *testing.T, r *Renderer, ctx *EntityContext) string {
	t.Helper()
	rel, err := r.Registry.resolveFragment("actions", "list", "overlays/registry.yaml")
	if err != nil {
		t.Fatal(err)
	}
	rendered, err := r.execFragment(rel, ctx)
	if err != nil {
		t.Fatal(err)
	}
	if rendered == "" {
		t.Fatal("the plain target's list fragment rendered empty")
	}
	return rendered
}

func plainListRenderer(t *testing.T) *Renderer {
	t.Helper()
	tg, err := LoadTarget("../../../templates/laravel")
	if err != nil {
		t.Fatal(err)
	}
	r, err := New(tg)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func plainListContext(t *testing.T) *EntityContext {
	t.Helper()
	return &EntityContext{
		Entity: plainListEntity(),
		// The multi-field search whitelist comes from the endpoint's declared
		// search fields, resolved to physical columns — this is what makes
		// C1 a whitelist rather than a hardcoded column list.
		Endpoint: &tir.Endpoint{
			Resource:     "partner",
			SearchFields: []string{"name", "code", "level"},
		},
		// The list fragment also renders the pager caps (C4); without these
		// the template dereferences a nil PagerView.
		Pager: &PagerView{SizeKey: "per_page", DefaultSize: 20, MaxSize: 100},
	}
}

// TestPlainListRendersWhitelistedQuerySurface is the SR-01/SR-02 guard: the
// plain laravel list fragment must render the multi-field keyword search,
// the whitelisted filter and the whitelisted sort. Each intent is pinned
// separately so a regression names the capability that was dropped.
func TestPlainListRendersWhitelistedQuerySurface(t *testing.T) {
	r := plainListRenderer(t)
	ctx := plainListContext(t)
	// buildControllerView derives SearchColumns/QueryMaps itself (context.go),
	// so the fixture must not hand-set them — the point is to prove the
	// context these are derived from reaches the plain template.
	if err := buildControllerView(namingTarget(), ctx); err != nil {
		t.Fatal(err)
	}
	ctx.Model = ModelView{Name: ctx.Entity.Name}

	rendered := renderPlainList(t, r, ctx)

	for _, required := range []string{
		// C1: the contract's own query key, OR-joined over the whitelist.
		// `keywords` must NOT appear: the acceptance dialect renames the spec's
		// business vocabulary onto `search`, so a template that also answered
		// to `keywords` would expose a query key its L4 contract never declared.
		"$request->query('search', '')",
		"$searchable = ['name', 'code', 'level']",
		"$q->where($column, 'like', '%'.$keywords.'%')",
		"$q->orWhere($column, 'like', '%'.$keywords.'%')",
		// C2: the filter whitelist is logical=>physical, computed excluded.
		"$filterable = ['code' => 'code', 'level' => 'level', 'name' => 'name']",
		"$query->whereIn($column, explode(',', (string) $value))",
		// C3: the sort whitelist and the default order.
		"$sortable = ['code' => 'code', 'level' => 'level', 'name' => 'name']",
		"$query->orderBy($sortable[$sort], $sortDir)",
		"$query->orderByDesc('id')",
	} {
		if !strings.Contains(rendered, required) {
			t.Errorf("plain list.php.jet is missing %q", required)
		}
	}

	// The computed key never reaches either whitelist — a sort or filter on a
	// computed key would have to fall back to a nonexistent physical column.
	for _, forbidden := range []string{"'total'", "=> 'total'"} {
		if strings.Contains(rendered, forbidden) {
			t.Errorf("plain list.php.jet leaked the computed key via %q", forbidden)
		}
	}

	// The artifact answers to the contract's `search` only. Accepting the spec's
	// business vocabulary as a second transport key would put a query key in
	// front of clients that the L4 contract never declared — the same
	// contract-vs-artifact divergence this file's other pins guard against.
	if strings.Contains(rendered, "query('keywords'") {
		t.Error("plain list.php.jet still reads 'keywords'; the rename belongs in the " +
			"acceptance dialect (CompilerDialect::specDoList), not in the product template")
	}
}

// TestPlainListKeepsUnscopedSubjectGuard pins the one thing the port must NOT
// change: the plain target gates its subject injection on HasPermissions,
// while the cap variant gates on HasAuthSubject. They are deliberately
// different predicates, so a "harmonize the two templates" edit that swaps
// them would silently drop scopeRead from every unpartitioned endpoint.
func TestPlainListKeepsUnscopedSubjectGuard(t *testing.T) {
	r := plainListRenderer(t)

	// A permissions-carrying endpoint keeps scopeRead.
	ctx := plainListContext(t)
	ctx.Endpoint.Permissions = &tir.PermissionPolicy{}
	if err := buildControllerView(namingTarget(), ctx); err != nil {
		t.Fatal(err)
	}
	ctx.Model = ModelView{Name: ctx.Entity.Name}
	if rendered := renderPlainList(t, r, ctx); !strings.Contains(rendered, "$this->scopeRead(Partner::query())") {
		t.Error("a permissions-carrying endpoint lost its scopeRead guard")
	}

	// A partition-only endpoint does NOT get scopeRead in the plain target —
	// that is HasPermissions, not the cap variant's HasAuthSubject.
	ctx = plainListContext(t)
	ctx.Endpoint.Partition = &tir.PartitionPolicy{PartitionFields: []string{"tenant"}}
	if err := buildControllerView(namingTarget(), ctx); err != nil {
		t.Fatal(err)
	}
	ctx.Model = ModelView{Name: ctx.Entity.Name}
	if rendered := renderPlainList(t, r, ctx); strings.Contains(rendered, "scopeRead") {
		t.Error("plain target gated on HasAuthSubject (the cap predicate) instead of HasPermissions")
	}
}
