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

// TestSavedViewNamesAreUniquePerSubject is the uniqueness half of the
// companion table: the DDL carries the (subject, name) key and both write
// verbs turn a collision into the established 422 verdict instead of a 500.
// The host collection is the table itself, so no host discriminator column
// takes part in the key.
//
// Falsification: drop the UNIQUE clause, or remove either collision branch,
// and this test names the target and the fragment.
func TestSavedViewNamesAreUniquePerSubject(t *testing.T) {
	const taken = "A saved view with this name already exists."
	cases := []struct {
		target string
		// ddl is the physical unique key as each target writes it.
		ddl string
		// conflict is how the write verbs recognize the constraint violation.
		conflict string
		// verdictFragment is where the target spells the 422 verdict: the PHP
		// targets share one helper in the list fragment, the Go target names
		// the field at each call site.
		verdictFragment string
		// verdict is how that fragment answers 422 with the name field named.
		verdict string
	}{
		{
			target:          "laravel",
			ddl:             "$table->unique(['subject', 'name']);",
			conflict:        "catch (UniqueConstraintViolationException)",
			verdictFragment: "list_saved_views",
			verdict:         "], 422);",
		},
		{
			target:          "laravel-cap",
			ddl:             "$table->unique(['subject', 'name']);",
			conflict:        "catch (UniqueConstraintViolationException)",
			verdictFragment: "list_saved_views",
			verdict:         "], 422);",
		},
		{
			target:          "gin",
			ddl:             "UNIQUE (subject, name)",
			conflict:        "isSavedViewNameConflict(err)",
			verdictFragment: "create_saved_view",
			verdict:         `scc.ValidationConflict(c, "name",`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.target, func(t *testing.T) {
			target, err := LoadTarget(filepath.Join(templatesRoot, tc.target))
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
			migration, err := r.execTemplate(template, ctx)
			if err != nil {
				t.Fatalf("render saved-view migration: %v", err)
			}
			if !strings.Contains(migration, tc.ddl) {
				t.Errorf("migration does not carry the (subject, name) unique key %q:\n%s", tc.ddl, migration)
			}
			for _, action := range []string{"create_saved_view", "update_saved_view"} {
				rel, err := r.Registry.resolveFragment("actions", action, "overlays/registry.yaml")
				if err != nil {
					t.Fatalf("actions.%s: %v", action, err)
				}
				body, err := r.execFragment(rel, ctx)
				if err != nil {
					t.Fatalf("render actions.%s: %v", action, err)
				}
				if !strings.Contains(body, tc.conflict) {
					t.Errorf("actions.%s does not catch the unique-key violation (%q)", action, tc.conflict)
				}
			}
			rel, err := r.Registry.resolveFragment("actions", tc.verdictFragment, "overlays/registry.yaml")
			if err != nil {
				t.Fatalf("actions.%s: %v", tc.verdictFragment, err)
			}
			verdict, err := r.execFragment(rel, ctx)
			if err != nil {
				t.Fatalf("render actions.%s: %v", tc.verdictFragment, err)
			}
			if !strings.Contains(verdict, taken) {
				t.Errorf("the collision verdict does not carry the explicit message %q", taken)
			}
			if !strings.Contains(verdict, tc.verdict) {
				t.Errorf("the collision verdict does not use the 422 surface (%q)", tc.verdict)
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

// savedViewHostBackend is the smallest crud-search host: one entity with a
// read shape (the filter/sort whitelist source), a resource endpoint carrying
// the CRUD verbs and the keyword columns, and the search endpoint carrying
// whatever verbs the case needs.
func savedViewHostBackend(searchActions []string) *tir.Backend {
	return &tir.Backend{
		Entities: []tir.Entity{{
			Name:  "Invoice",
			Table: "invoices",
			Fields: []tir.Field{
				{Name: "id", Column: "id", Type: "id", System: true},
				{Name: "number", Column: "number", Type: "string"},
				{Name: "amount", Column: "amount", Type: "string"},
			},
			ReadShape: tir.ReadShape{ListKeys: []tir.ReadKey{
				{Name: "number", Column: "number", Type: "string"},
				{Name: "amount", Column: "amount", Type: "string"},
				{Name: "id", Column: "id", Type: "id"},
			}},
		}},
		Endpoints: []tir.Endpoint{
			{
				Resource:     "Invoice",
				Path:         "invoices",
				Parameter:    "invoice",
				Actions:      []string{"list", "create", "get", "update", "delete"},
				Pagination:   &tir.Pagination{DefaultSize: 20, MaxSize: 100},
				SearchFields: []string{"number"},
			},
			{Resource: "Invoice", Path: "invoices/search", Actions: searchActions},
		},
	}
}

// TestActionMethodPrefersActionMethods pins the lookup order the frontend
// targets depend on: action_methods is authoritative, the actions fragment
// table is the closed-set fallback (an action whose fragment mounts outside a
// route table spells its own name), and an action in neither table still
// fails. Before the reorder, a frontend target with no fragments could not
// resolve any caller prefix.
func TestActionMethodPrefersActionMethods(t *testing.T) {
	reg := &OverlayRegistry{
		Actions:       map[string]string{"derive": "methods/derive.jet"},
		ActionMethods: map[string]string{"search_list": "search"},
	}
	if got, err := reg.ActionMethod("search_list", "overlays/registry.yaml"); err != nil || got != "search" {
		t.Fatalf("action_methods entry = %q, err %v; want search", got, err)
	}
	if got, err := reg.ActionMethod("derive", "overlays/registry.yaml"); err != nil || got != "derive" {
		t.Fatalf("actions-only fallback = %q, err %v; want derive", got, err)
	}
	if _, err := reg.ActionMethod("ghost", "overlays/registry.yaml"); err == nil {
		t.Fatal("an action in neither table must still fail")
	}
}

// TestFrontendRegistriesOwnSearchCallerPrefixes pins the single source the
// renderer reads: the vue/vue-cap action_methods entries are exactly the six
// client-caller prefixes the Go map used to spell. A missing or renamed entry
// is what the negative test (fixture with related removed) turns red.
func TestFrontendRegistriesOwnSearchCallerPrefixes(t *testing.T) {
	want := map[string]string{
		"search_list":       "search",
		"list_saved_views":  "listSavedViews",
		"create_saved_view": "createSavedView",
		"update_saved_view": "updateSavedView",
		"delete_saved_view": "deleteSavedView",
		"run_saved_view":    "runSavedView",
	}
	for _, name := range []string{"vue", "vue-cap"} {
		t.Run(name, func(t *testing.T) {
			target, err := LoadTarget(filepath.Join(templatesRoot, name))
			if err != nil {
				t.Fatalf("load target: %v", err)
			}
			reg, err := LoadRegistry(target)
			if err != nil {
				t.Fatalf("load registry: %v", err)
			}
			for verb, prefix := range want {
				got, err := reg.ActionMethod(verb, "overlays/registry.yaml")
				if err != nil {
					t.Errorf("action_methods.%s: %v", verb, err)
					continue
				}
				if got != prefix {
					t.Errorf("action_methods.%s = %q, want %q", verb, got, prefix)
				}
			}
		})
	}
}

// TestRunSavedViewExecutesTheSharedCollectionQuery is impl-58's honesty half:
// `run_saved_view` answers with the collection row set — not the stored
// definition — and it gets there through the same body the search endpoint
// runs. The spelling differs by target (a PHP private method, a Go function),
// so each target names its own helper; what every target must show is one
// rendered body and two call sites (search + run).
//
// Falsification: restore the definition-only response, or copy the
// filter/sort body into the run fragment, and this test names the target.
func TestRunSavedViewExecutesTheSharedCollectionQuery(t *testing.T) {
	cases := []struct {
		target string
		// helperDecl is the shared body's declaration; exactly one per host.
		helperDecl string
		// helperCall is how the two entry points reach it: search and run.
		helperCall string
		// definition is the old response shape (the stored definition), which
		// the run fragment must not answer with any more.
		definition string
		// duplicated is a fragment of the predicate body that must live in
		// the helper, never in the run fragment.
		duplicated string
	}{
		{
			target:     "laravel",
			helperDecl: "private function collectionPage(",
			helperCall: "$this->collectionPage(",
			definition: "savedViewPayload($row)",
			duplicated: "$sortable =",
		},
		{
			target:     "laravel-cap",
			helperDecl: "private function collectionPage(",
			helperCall: "$this->collectionPage(",
			definition: "savedViewPayload($row)",
			duplicated: "$sortable =",
		},
		{
			target:     "gin",
			helperDecl: "func collectionRowsInvoice(",
			helperCall: "collectionRowsInvoice(c, ",
			definition: "savedViewResponseInvoice(",
			duplicated: "spec.WhereValues(",
		},
	}
	for _, tc := range cases {
		t.Run(tc.target, func(t *testing.T) {
			target, err := LoadTarget(filepath.Join(templatesRoot, tc.target))
			if err != nil {
				t.Fatalf("load target: %v", err)
			}
			r, err := New(target)
			if err != nil {
				t.Fatalf("load renderer: %v", err)
			}
			ctxs, err := buildEntityContexts(r, savedViewHostBackend(searchVerbs))
			if err != nil {
				t.Fatalf("build contexts: %v", err)
			}
			ctx := ctxs[0]
			if !ctx.Controller.HasCollectionQuery {
				t.Fatal("a saved-view host must render the shared collection query")
			}
			if got := strings.Count(ctx.MethodsBody, tc.helperDecl); got != 1 {
				t.Errorf("the collection query body renders %d times, want 1", got)
			}
			if got := strings.Count(ctx.MethodsBody, tc.helperCall); got != 2 {
				t.Errorf("the collection query body is called %d times, want 2 (search + run)", got)
			}

			rel, err := r.Registry.resolveFragment("actions", "run_saved_view", "overlays/registry.yaml")
			if err != nil {
				t.Fatalf("actions.run_saved_view: %v", err)
			}
			run, err := r.execFragment(rel, ctx)
			if err != nil {
				t.Fatalf("render actions.run_saved_view: %v", err)
			}
			if strings.Contains(run, tc.definition) {
				t.Errorf("run_saved_view still answers with the stored definition (%q); it must return the collection row set", tc.definition)
			}
			if !strings.Contains(run, tc.helperCall) {
				t.Errorf("run_saved_view does not reach the shared collection query (%q)", tc.helperCall)
			}
			if strings.Contains(run, tc.duplicated) {
				t.Errorf("run_saved_view re-implements the collection predicates (%q); the body belongs to the helper", tc.duplicated)
			}

			rel, err = r.Registry.resolveFragment("actions", "search_list", "overlays/registry.yaml")
			if err != nil {
				t.Fatalf("actions.search_list: %v", err)
			}
			search, err := r.execFragment(rel, ctx)
			if err != nil {
				t.Fatalf("render actions.search_list: %v", err)
			}
			if !strings.Contains(search, tc.helperCall) {
				t.Errorf("search_list does not reach the shared collection query (%q)", tc.helperCall)
			}
			if strings.Contains(search, tc.duplicated) {
				t.Errorf("search_list still carries its own copy of the collection predicates (%q)", tc.duplicated)
			}
		})
	}
}
