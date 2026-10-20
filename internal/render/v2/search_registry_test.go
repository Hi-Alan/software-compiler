package v2

// search_registry_test.go — the registry side of spec/03-patterns.md §4.1.
//
// The search pattern expands six verbs on a second endpoint (`search_list`,
// `list_saved_views`, `create_saved_view`, `update_saved_view`,
// `delete_saved_view`, `run_saved_view`). A backend target that claims the
// pattern MUST register each verb and resolve its fragment: the preflight is
// the wall between the CapIR action face and the renderer, so a missing entry
// is a build failure, never a silently absent method (impl-44, CONF-REL-03).
//
// Falsification: delete one `actions.<verb>` entry from a registry and this
// file goes red naming the target and the verb.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// specActionClosedSet is the `render_touches.actions` closed set of
// spec/03-patterns.md §4.1. It is intentionally the whole set: a backend
// target resolves every verb before rendering, so a target that claims any
// pattern owes coverage for what that pattern expands.
var specActionClosedSet = []string{
	"list", "create", "get", "update", "delete", "derive",
	"search_list", "list_saved_views", "create_saved_view",
	"update_saved_view", "delete_saved_view", "run_saved_view",
}

// searchVerbs are the six verbs the search pattern expands (spec §4.1).
var searchVerbs = []string{
	"search_list", "list_saved_views", "create_saved_view",
	"update_saved_view", "delete_saved_view", "run_saved_view",
}

// backendTargets are the three backend targets the crud-search case can
// render through.
var backendTargets = []string{"laravel", "laravel-cap", "gin"}

// TestSearchRegistryCoversSpecClosedSet is the positive half: every backend
// target registers every §4.1 verb and the fragment exists. A registry key
// pointing at a missing file is the same defect one step later, so the file
// check is part of the same assertion.
func TestSearchRegistryCoversSpecClosedSet(t *testing.T) {
	for _, name := range backendTargets {
		t.Run(name, func(t *testing.T) {
			target, err := LoadTarget(filepath.Join(templatesRoot, name))
			if err != nil {
				t.Fatalf("load target: %v", err)
			}
			reg, err := LoadRegistry(target)
			if err != nil {
				t.Fatalf("load registry: %v", err)
			}
			for _, action := range specActionClosedSet {
				rel, ok := reg.Actions[action]
				if !ok || rel == "" {
					t.Errorf("actions.%s is not registered; the §4.1 closed set must resolve before any endpoint renders", action)
					continue
				}
				if _, err := reg.resolveFragment("actions", action, "overlays/registry.yaml"); err != nil {
					t.Errorf("actions.%s: %v", action, err)
				}
				// The preflight the app context actually runs: this is the
				// call that hard-failed before impl-44.
				if _, err := reg.ActionMethod(action, "overlays/registry.yaml"); err != nil {
					t.Errorf("action preflight for %s: %v", action, err)
				}
			}
		})
	}
}

// TestSearchActionMethodsDoNotCollide pins the Laravel half of the mapping
// rule: the search verbs cannot reuse `index/store/show/update/destroy`, or
// one controller method would serve two routes with different semantics.
// `derive` is allowed to fall back to its own name (no apiResource route).
func TestSearchActionMethodsDoNotCollide(t *testing.T) {
	apiResourceMethods := map[string]bool{
		"index": true, "store": true, "show": true, "update": true, "destroy": true,
	}
	for _, name := range []string{"laravel", "laravel-cap"} {
		t.Run(name, func(t *testing.T) {
			target, err := LoadTarget(filepath.Join(templatesRoot, name))
			if err != nil {
				t.Fatalf("load target: %v", err)
			}
			reg, err := LoadRegistry(target)
			if err != nil {
				t.Fatalf("load registry: %v", err)
			}
			seen := map[string]string{}
			for _, action := range searchVerbs {
				method, ok := reg.ActionMethods[action]
				if !ok || method == "" {
					t.Errorf("action_methods.%s is missing; the search endpoint's route needs a method name", action)
					continue
				}
				if apiResourceMethods[method] {
					t.Errorf("action_methods.%s = %q collides with an apiResource method", action, method)
				}
				if prev, dup := seen[method]; dup {
					t.Errorf("action_methods.%s and %s both map to %q", prev, action, method)
				}
				seen[method] = action
			}
		})
	}
}

// TestSearchRouteViewUsesTheCapIRPath pins the route source: the collection
// route is the endpoint's own path (CapIR's `invoices/search`), never a
// re-spelling from the resource name, and each entry carries the method the
// target's action_methods resolved. A mismatch here is the difference between
// a served endpoint and a handler nobody can reach.
func TestSearchRouteViewUsesTheCapIRPath(t *testing.T) {
	target, err := LoadTarget(filepath.Join(templatesRoot, "laravel"))
	if err != nil {
		t.Fatalf("load target: %v", err)
	}
	reg, err := LoadRegistry(target)
	if err != nil {
		t.Fatalf("load registry: %v", err)
	}
	r := &Renderer{Target: target, Registry: reg}
	ep := &tir.Endpoint{
		Resource:  "Invoice",
		Path:      "invoices/search",
		Parameter: "invoice",
		Actions:   searchVerbs,
	}
	sv, err := buildSearchRouteView(r, ep)
	if err != nil {
		t.Fatalf("build search route view: %v", err)
	}
	if sv.Path != "invoices/search" {
		t.Errorf("SearchRouteView.Path = %q, want the CapIR path", sv.Path)
	}
	want := []struct{ http, path, method string }{
		{"GET", "invoices/search", "search"},
		{"GET", "invoices/search/saved-views", "savedViews"},
		{"POST", "invoices/search/saved-views", "storeSavedView"},
		{"PUT", "invoices/search/saved-views", "updateSavedView"},
		{"DELETE", "invoices/search/saved-views", "destroySavedView"},
		{"POST", "invoices/search/saved-views", "runSavedView"},
	}
	if len(sv.Entries) != len(want) {
		t.Fatalf("got %d entries, want %d", len(sv.Entries), len(want))
	}
	for i, w := range want {
		got := sv.Entries[i]
		if got.HTTP != w.http || got.Path != w.path || got.Method != w.method {
			t.Errorf("entry %d = %s %s -> %s, want %s %s -> %s",
				i, got.HTTP, got.Path, got.Method, w.http, w.path, w.method)
		}
	}
}

// TestEndpointActionsUnionRendersOneController pins the multi-endpoint rule:
// the search endpoint's verbs join the resource endpoint's in the one method
// body the entity's controller owns.
func TestEndpointActionsUnionRendersOneController(t *testing.T) {
	be := &tir.Backend{Endpoints: []tir.Endpoint{
		{Resource: "Invoice", Path: "invoices", Actions: []string{"list", "create"}},
		{Resource: "Invoice", Path: "invoices/search", Actions: append([]string{"list"}, searchVerbs...)},
		{Resource: "Quote", Path: "quotes", Actions: []string{"list"}},
	}}
	got := endpointActions(be, "Invoice")
	want := []string{"list", "create", "search_list", "list_saved_views", "create_saved_view",
		"update_saved_view", "delete_saved_view", "run_saved_view"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("endpointActions = %v, want %v", got, want)
	}
}

// TestSavedViewsFactsFollowTheVerbSet pins the companion-table fact: it exists
// only when the search endpoint carries a persisted saved-view verb. A
// `search_list`-only endpoint (cursor pagination, or saved_views disabled)
// must not grow a table nobody asked for, and a saved-view surface must carry
// the table name and host key the migration and handlers render.
func TestSavedViewsFactsFollowTheVerbSet(t *testing.T) {
	target, err := LoadTarget(filepath.Join(templatesRoot, "laravel"))
	if err != nil {
		t.Fatalf("load target: %v", err)
	}
	r, err := New(target)
	if err != nil {
		t.Fatalf("load renderer: %v", err)
	}
	backend := func(searchActions []string) *tir.Backend {
		return &tir.Backend{
			Entities: []tir.Entity{{
				Name:   "Invoice",
				Table:  "invoices",
				Fields: []tir.Field{{Name: "number", Column: "number", Type: "string"}},
			}},
			Endpoints: []tir.Endpoint{
				{
					Resource:   "Invoice",
					Path:       "invoices",
					Parameter:  "invoice",
					Actions:    []string{"list", "create", "get", "update", "delete"},
					Pagination: &tir.Pagination{DefaultSize: 20, MaxSize: 100},
				},
				{Resource: "Invoice", Path: "invoices/search", Actions: searchActions},
			},
		}
	}

	ctxs, err := buildEntityContexts(r, backend([]string{"search_list"}))
	if err != nil {
		t.Fatalf("search_list-only: %v", err)
	}
	if ctxs[0].SavedViews != nil {
		t.Fatalf("search_list alone must not derive a saved-view table: %+v", ctxs[0].SavedViews)
	}
	if ctxs[0].Controller.HasSavedViews {
		t.Fatal("search_list alone must not mark the controller as a saved-view host")
	}
	if ctxs[0].Controller.HasAuthSubject {
		t.Fatal("search_list alone does not need the subject contract")
	}

	ctxs, err = buildEntityContexts(r, backend(searchVerbs))
	if err != nil {
		t.Fatalf("saved-view verbs: %v", err)
	}
	sv := ctxs[0].SavedViews
	if sv == nil {
		t.Fatal("saved-view verbs must derive the companion table")
	}
	if sv.Table != "invoices_saved_views" || sv.HostKey != "id" {
		t.Fatalf("SavedViews = %+v, want table invoices_saved_views host key id", sv)
	}
	if !ctxs[0].Controller.HasSavedViews {
		t.Fatal("controller must know it hosts the saved-view methods")
	}
	if !ctxs[0].Controller.HasAuthSubject {
		t.Fatal("the companion table is subject-scoped; the subject contract must be present")
	}
	if ctxs[0].Controller.HasReadScope {
		t.Fatal("saved views must not turn on the host collection's read scope")
	}
}

// TestSavedViewFragmentsPersistToTheCompanionTable is the honesty half: the
// five verbs must render real persistence against the derived table, not the
// 501 placeholder they carried before the table existed. The migration
// template is checked in the same pass so a fragment and its table cannot
// drift apart.
func TestSavedViewFragmentsPersistToTheCompanionTable(t *testing.T) {
	for _, name := range backendTargets {
		t.Run(name, func(t *testing.T) {
			target, err := LoadTarget(filepath.Join(templatesRoot, name))
			if err != nil {
				t.Fatalf("load target: %v", err)
			}
			r, err := New(target)
			if err != nil {
				t.Fatalf("load renderer: %v", err)
			}
			ctx := &EntityContext{
				Entity:     tir.Entity{Name: "Invoice", Table: "invoices"},
				SavedViews: &SavedViewsView{Table: "invoices_saved_views", HostKey: "id"},
			}
			for _, action := range searchVerbs[1:] {
				rel, err := r.Registry.resolveFragment("actions", action, "overlays/registry.yaml")
				if err != nil {
					t.Fatalf("actions.%s: %v", action, err)
				}
				body, err := r.execFragment(rel, ctx)
				if err != nil {
					t.Fatalf("render actions.%s: %v", action, err)
				}
				if strings.Contains(body, "not_implemented") || strings.Contains(body, "501") {
					t.Errorf("actions.%s still renders the 501 placeholder", action)
				}
				if !strings.Contains(body, "invoices_saved_views") {
					t.Errorf("actions.%s does not name the companion table", action)
				}
			}
			if !target.HasSlot("migration_saved_views") {
				t.Fatal("target declares no migration_saved_views slot")
			}
			var template string
			for _, ov := range r.Registry.Overlays {
				if ov.Slot == "migration_saved_views" {
					template = ov.Template
					break
				}
			}
			if template == "" {
				t.Fatal("registry declares no migration_saved_views overlay")
			}
			body, err := r.execTemplate(template, ctx)
			if err != nil {
				t.Fatalf("render saved-view migration: %v", err)
			}
			if !strings.Contains(body, "invoices_saved_views") {
				t.Fatalf("migration does not create the companion table:\n%s", body)
			}
		})
	}
}

// TestSearchActionMethodMatchesFragmentName closes the loop between the
// registry's route spelling and the fragment's declaration: the method name
// the route table emits must be the method the fragment defines. Without it a
// `search` route could point at a `searchCollection` method and nothing would
// notice until runtime (Laravel 500) — the generator's contract is checked
// here, where it is still a build error.
func TestSearchActionMethodMatchesFragmentName(t *testing.T) {
	for _, name := range []string{"laravel", "laravel-cap"} {
		t.Run(name, func(t *testing.T) {
			target, err := LoadTarget(filepath.Join(templatesRoot, name))
			if err != nil {
				t.Fatalf("load target: %v", err)
			}
			reg, err := LoadRegistry(target)
			if err != nil {
				t.Fatalf("load registry: %v", err)
			}
			for _, action := range searchVerbs {
				method := reg.ActionMethods[action]
				raw, err := os.ReadFile(filepath.Join(target.OverlaysDir(), filepath.FromSlash(reg.Actions[action])))
				if err != nil {
					t.Fatalf("actions.%s: %v", action, err)
				}
				if !strings.Contains(string(raw), "function "+method+"(") {
					t.Errorf("actions.%s maps to %q but %s does not declare that method",
						action, method, reg.Actions[action])
				}
			}
		})
	}
}
