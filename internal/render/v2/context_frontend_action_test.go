package v2

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/projection/wire"
	"github.com/Alan/SoftwareCompiler/internal/tir2"
)

// context_frontend_action_test.go — the S5b-B B-5 render tests: the vue v2
// frontend consumes the derived action contracts' L4 face.
//
// The assertions below are of two kinds. The unit tests pin the context
// derivation (paths, methods and per-state candidates come from the wire,
// not from anything re-assembled in the target). The render test pushes the
// same inputs through the REAL vue-tdesign target and asserts the generated
// client and components: every call site, row entry and button they mount is
// traceable to one wire action shape.
//
// Falsification is part of the batch record, not an afterthought: the
// `ExpectMissing` assertions below are what goes RED when the wire fact is
// removed — paths are asserted per action, and the row entries are asserted
// absent for a crud subset that drops the verb.

const actionFrontEntity = "Quote"

// actionFrontWire is the L4 contract an entity like examples/quote-to-cash's
// Quote produces: the five crud verbs, one lifecycle transition with two
// cases (different from states), an export and a command.
func actionFrontWire() *wire.Contract {
	return &wire.Contract{
		App: "actions-demo",
		Actions: []wire.ActionShape{
			{Entity: actionFrontEntity, Name: "create", Kind: "create", Method: "POST", Path: "/api/quotes"},
			{Entity: actionFrontEntity, Name: "delete", Kind: "delete", Method: "DELETE", Path: "/api/quotes/:id"},
			{Entity: actionFrontEntity, Name: "get", Kind: "get", Method: "GET", Path: "/api/quotes/:id"},
			{Entity: actionFrontEntity, Name: "list", Kind: "list", Method: "GET", Path: "/api/quotes"},
			{Entity: actionFrontEntity, Name: "update", Kind: "update", Method: "PUT", Path: "/api/quotes/:id"},
			{Entity: actionFrontEntity, Name: "export", Kind: "export", Method: "GET", Path: "/api/quotes/export"},
			{Entity: actionFrontEntity, Name: "import_lines", Kind: "command", Method: "POST", Path: "/api/quotes/commands/import_lines",
				Bindings: []capir.ActionBindingCap{{Param: "file", From: "body"}}},
			{
				Entity: actionFrontEntity, Name: "cancel", Kind: "transition",
				Method: "POST", Path: "/api/quotes/:id/transitions/cancel",
				Cases: []wire.ActionCase{{From: "draft", To: "cancelled"}, {From: "sent", To: "cancelled"}},
			},
			{
				Entity: actionFrontEntity, Name: "submit", Kind: "transition",
				Method: "POST", Path: "/api/quotes/:id/transitions/submit",
				Cases: []wire.ActionCase{{From: "draft", To: "pending"}},
			},
		},
		Views: []wire.ViewShape{{
			ViewID: "/quotes",
			Kind:   "list",
			Entity: actionFrontEntity,
			Sources: []wire.Source{
				{Name: "list", Method: "GET", Path: "/api/quotes", Response: "QuoteListResponse"},
				{Name: "detail", Method: "GET", Path: "/api/quotes/:id", Response: "Quote"},
				{Name: "submit", Method: "POST", Path: "/api/quotes", Response: "Quote"},
			},
		}},
	}
}

func actionFrontendFixture() *tir2.Frontend {
	fields := []tir2.PageField{
		{Name: "quote_number", Label: "编号", Type: "string", Required: true},
		{Name: "state", Label: "状态", Type: "enum", Values: []string{"draft", "pending", "sent", "cancelled"}, Readonly: true},
		{Name: "closed", Label: "已关闭", Type: "boolean"},
		{Name: "seq", Label: "序号", Type: "integer"},
	}
	return &tir2.Frontend{
		App: tir2.App{Name: "actions-demo", Title: "Actions"},
		Pages: []tir2.Page{
			{Kind: "list", Entity: actionFrontEntity, Label: "报价单", Path: "/quotes", API: "quotes",
				Search: "quote_number",
				Columns: []tir2.PageCol{
					{Name: "quote_number", Label: "编号", Type: "string"},
					{Name: "state", Label: "状态", Type: "enum"},
				}},
			{Kind: "form", Entity: actionFrontEntity, Label: "报价单", Path: "/quotes/create", API: "quotes", Fields: fields,
				Lifecycle: &tir2.PageLifecycle{Field: "state"}},
			{Kind: "form", Entity: actionFrontEntity, Label: "报价单", Path: "/quotes/:id/edit", API: "quotes", Fields: fields,
				Lifecycle: &tir2.PageLifecycle{Field: "state"}},
		},
		APIs: []tir2.API{{Name: "quotes", Entity: actionFrontEntity, Base: "/api/quotes"}},
	}
}

// renderActionFrontend renders the fixture through the real vue-tdesign
// target with an optional mutation applied to the wire contract (the mutation
// is how the batch proves its assertions can go RED).
func renderActionFrontend(t *testing.T, mutate func(*wire.Contract)) map[string]string {
	t.Helper()
	r := loadRealFrontendTarget(t, "vue-tdesign")
	w := actionFrontWire()
	if mutate != nil {
		mutate(w)
	}
	r.SetWire(w)
	out := NewWriter(t.TempDir())
	// The frontend form contexts join nothing composite here (no money,
	// address or reference field), so the backend half carries no facts.
	be := &tir2.Backend{App: tir2.App{Name: "actions-demo", Title: "Actions"}}
	if _, err := r.RenderFrontend(actionFrontendFixture(), be, out); err != nil {
		t.Fatalf("render frontend: %v", err)
	}
	files := map[string]string{}
	for _, rel := range []string{"src/api/quotes.ts", "src/views/QuoteList.vue", "src/views/QuoteForm.vue"} {
		body, err := os.ReadFile(filepath.Join(out.root, "frontend", filepath.FromSlash(rel)))
		if err != nil {
			t.Fatalf("output missing %s: %v", rel, err)
		}
		files[rel] = string(body)
	}
	return files
}

// The api.ts client carries one caller per mounted action, and every path it
// spells is the wire's — the client never re-assembles a transition route out
// of the resource base and the action name (the pre-B-5 shape).
func TestRenderFrontendActionCallersConsumeWirePaths(t *testing.T) {
	files := renderActionFrontend(t, nil)
	api := files["src/api/quotes.ts"]
	for _, want := range []string{
		"export function transitionQuoteCancel(id: number) {",
		"return http.post(`/api/quotes/${id}/transitions/cancel`)",
		"export function transitionQuoteSubmit(id: number) {",
		"return http.post(`/api/quotes/${id}/transitions/submit`)",
		// The command is collection-level, so it takes the payload and no id.
		"export function commandQuoteImportLines(data?: Record<string, unknown>) {",
		"return http.post('/api/quotes/commands/import_lines', data ?? {})",
		// The export caller reads a file body, which is the difference
		// between "an endpoint exists" and "the browser can save it".
		"export function exportQuote(params?: Record<string, unknown>) {",
		"responseType: 'blob'",
	} {
		if !strings.Contains(api, want) {
			t.Errorf("api client missing %q\n--- client ---\n%s", want, api)
		}
	}
	// The self-assembled route form is gone for good: an action name is no
	// longer concatenated onto a base anywhere in the generated client.
	if strings.Contains(api, "'/transitions/' + action") {
		t.Errorf("api client still assembles a transition route at call time:\n%s", api)
	}
}

// The row entries are the contract's: dropping a verb from the crud subset
// drops its link, and the operations column disappears with the last one.
func TestRenderFrontendRowEntriesFollowTheContract(t *testing.T) {
	files := renderActionFrontend(t, nil)
	list := files["src/views/QuoteList.vue"]
	for _, want := range []string{
		"router.push('/quotes/create')", // the create verb
		"{row.id}/edit`)",               // the update verb
		"@click=\"onDelete(row)\"",      // the delete verb
		"{ colKey: 'ops', title: '操作', width: 160 },",
	} {
		if !strings.Contains(list, want) {
			t.Errorf("list page missing %q\n--- page ---\n%s", want, list)
		}
	}

	// Delete only: the edit link is gone, the column stays.
	files = renderActionFrontend(t, func(c *wire.Contract) {
		c.Actions = withoutActionKind(c.Actions, "update")
	})
	list = files["src/views/QuoteList.vue"]
	if strings.Contains(list, "{row.id}/edit`)") {
		t.Errorf("edit link survived the deletion of the update contract:\n%s", list)
	}
	if !strings.Contains(list, "@click=\"onDelete(row)\"") {
		t.Errorf("delete link lost although the delete contract remains:\n%s", list)
	}
	if !strings.Contains(list, "{ colKey: 'ops', title: '操作', width: 160 },") {
		t.Errorf("operations column lost although one row entry remains:\n%s", list)
	}

	// No update, no delete, no create: nothing is mounted, and neither is
	// the function it would have called.
	files = renderActionFrontend(t, func(c *wire.Contract) {
		c.Actions = withoutActionKind(c.Actions, "update")
		c.Actions = withoutActionKind(c.Actions, "delete")
		c.Actions = withoutActionKind(c.Actions, "create")
	})
	list = files["src/views/QuoteList.vue"]
	if strings.Contains(list, "{ colKey: 'ops', title: '操作', width: 160 },") {
		t.Errorf("operations column survived the loss of every row entry:\n%s", list)
	}
	if strings.Contains(list, "router.push('/quotes/create')") {
		t.Errorf("create button survived the loss of the create contract:\n%s", list)
	}
	// The dedicated crud callers (list/get/create/update/delete) are the
	// wire's view sources' client — they come and go with the sources the
	// DP composed, not with the action face. This batch mounts the action
	// entries; it deliberately leaves the S3c read client alone.
}

// The transition buttons are derived per case, not per action: one transition
// with two legal from states contributes two candidates, and a case the wire
// does not carry cannot appear.
func TestRenderFrontendTransitionButtonsConsumeWireCases(t *testing.T) {
	files := renderActionFrontend(t, nil)
	form := files["src/views/QuoteForm.vue"]
	for _, want := range []string{
		"{ from: 'draft', to: 'cancelled', name: 'cancel', call: transitionQuoteCancel },",
		"{ from: 'sent', to: 'cancelled', name: 'cancel', call: transitionQuoteCancel },",
		"{ from: 'draft', to: 'pending', name: 'submit', call: transitionQuoteSubmit },",
		"await item.call(Number(id.value))",
	} {
		if !strings.Contains(form, want) {
			t.Errorf("form missing %q\n--- form ---\n%s", want, form)
		}
	}
	// The state field the candidates are narrowed by is the page's
	// lifecycle fact; the candidates themselves are the contract's.
	if !strings.Contains(form, "String(form.state ?? '')") {
		t.Errorf("form no longer narrows candidates by the lifecycle state:\n%s", form)
	}

	// Drop one of cancel's two cases: exactly one candidate must go.
	files = renderActionFrontend(t, func(c *wire.Contract) {
		for i := range c.Actions {
			if c.Actions[i].Kind == "transition" && c.Actions[i].Name == "cancel" {
				c.Actions[i].Cases = c.Actions[i].Cases[:1]
			}
		}
	})
	form = files["src/views/QuoteForm.vue"]
	if strings.Contains(form, "{ from: 'sent', to: 'cancelled', name: 'cancel'") {
		t.Errorf("a transition candidate survived the removal of its case:\n%s", form)
	}
	if !strings.Contains(form, "{ from: 'draft', to: 'cancelled', name: 'cancel'") {
		t.Errorf("the remaining case's candidate was lost:\n%s", form)
	}
	if !strings.Contains(form, "name: 'submit'") {
		t.Errorf("the other transition's candidate was lost:\n%s", form)
	}
}

// The collection-level entries: the export button carries the target's own
// spelling of the role, and the command button calls the contract's route.
func TestRenderFrontendCollectionActionsAreMounted(t *testing.T) {
	files := renderActionFrontend(t, nil)
	list := files["src/views/QuoteList.vue"]
	for _, want := range []string{
		"@click=\"onExportQuote\">导出</t-button>",
		"URL.createObjectURL(new Blob([data]))",
		"@click=\"onCommandQuoteImportLines\">import_lines</t-button>",
		"await commandQuoteImportLines()",
	} {
		if !strings.Contains(list, want) {
			t.Errorf("list page missing %q\n--- page ---\n%s", want, list)
		}
	}
}

// The kind closed set: an action kind the frontend does not mount must fail
// the render rather than vanish — a ninth kind would silently lose its entry.
func TestRenderFrontendRejectsUnmountedActionKind(t *testing.T) {
	_, err := renderActionFrontendErr(t, func(c *wire.Contract) {
		c.Actions = append(c.Actions, wire.ActionShape{
			Entity: actionFrontEntity, Name: "audit", Kind: "audit",
			Method: "POST", Path: "/api/quotes/audit",
		})
	})
	if err == nil || !strings.Contains(err.Error(), "kind \"audit\"") {
		t.Fatalf("unmounted action kind must fail the render, got %v", err)
	}
}

// A lifecycle the action face knows no transition for is a divergence between
// two derivations of one fact — it fails instead of rendering a form with no
// way to advance the state.
func TestRenderFrontendRejectsUntransitionedLifecycle(t *testing.T) {
	_, err := renderActionFrontendErr(t, func(c *wire.Contract) {
		var kept []wire.ActionShape
		for _, a := range c.Actions {
			if a.Kind != "transition" {
				kept = append(kept, a)
			}
		}
		c.Actions = kept
	})
	if err == nil || !strings.Contains(err.Error(), "composes no transition action") {
		t.Fatalf("a lifecycle without wire transitions must fail the render, got %v", err)
	}
}

// An entity the wire composes no action contracts for cannot have row
// entries derived for it; failing here is what keeps a page from advertising
// verbs the API does not serve.
func TestRenderFrontendRejectsEntityWithoutActionContracts(t *testing.T) {
	_, err := renderActionFrontendErr(t, func(c *wire.Contract) {
		var kept []wire.ActionShape
		for _, a := range c.Actions {
			if a.Entity != actionFrontEntity {
				kept = append(kept, a)
			}
		}
		c.Actions = kept
	})
	if err == nil || !strings.Contains(err.Error(), "no action contracts in the wire contract") {
		t.Fatalf("an entity without action contracts must fail the render, got %v", err)
	}
}

// The export entry's text is the target's vocabulary: a target that declares
// no spelling for the role fails instead of mounting an unlabelled button.
func TestRenderFrontendRejectsMissingActionLabel(t *testing.T) {
	dir := writeFixtureTarget(t, frontendFixtureManifest,
		strings.Replace(frontendFixtureRegistry, "labels:\n  export: 导出\n", "", 1),
		frontendFixtureTemplates)
	raw, err := os.ReadFile(filepath.Join(dir, "overlays/registry.yaml"))
	if err != nil {
		t.Fatalf("read patched registry: %v", err)
	}
	if strings.Contains(string(raw), "labels:") {
		t.Fatalf("fixture patch did not apply")
	}
	r := loadFixture(t, dir)
	r.SetWire(fixtureWire())
	_, err = r.RenderFrontend(fixtureFrontend(), fixtureFrontendBackend(), NewWriter(t.TempDir()))
	if err == nil || !strings.Contains(err.Error(), "labels.export") {
		t.Fatalf("a missing action label must fail the render, got %v", err)
	}
}

// The unit view: every mounted kind is spelled from the wire alone, and the
// row-addressing of a call is read off the path rather than assumed from the
// kind.
func TestFrontActionsAreDerivedFromTheWire(t *testing.T) {
	dir := writeFixtureTarget(t, frontendFixtureManifest, frontendFixtureRegistry, frontendFixtureTemplates)
	r := loadFixture(t, dir)
	entity := "Ticket"
	got, err := frontActions(r, entity, []wire.ActionShape{
		{Entity: entity, Name: "approve", Kind: "transition", Method: "POST", Path: "/api/tickets/:id/transitions/approve",
			Cases: []wire.ActionCase{{From: "open", To: "done"}}},
		{Entity: entity, Name: "notify", Kind: "command", Method: "POST", Path: "/api/tickets/commands/notify"},
		{Entity: entity, Name: "export", Kind: "export", Method: "GET", Path: "/api/tickets/export"},
		{Entity: entity, Name: "update", Kind: "update", Method: "PUT", Path: "/api/tickets/:id"},
	})
	if err != nil {
		t.Fatalf("frontActions: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("expected the three mounted kinds, got %d: %+v", len(got), got)
	}
	want := []FrontActionView{
		{
			Entity: entity, Name: "approve", Kind: "transition", Method: "post",
			Path: "/api/tickets/:id/transitions/approve", PathTS: "/api/tickets/${id}/transitions/approve",
			Function: "transitionTicketApprove", Label: "approve", RowAddressed: true,
			Cases: []FrontActionCase{{From: "open", To: "done"}},
		},
		{
			Entity: entity, Name: "notify", Kind: "command", Method: "post",
			Path: "/api/tickets/commands/notify", PathTS: "/api/tickets/commands/notify",
			Function: "commandTicketNotify", Label: "notify", HasBody: true,
		},
		{
			Entity: entity, Name: "export", Kind: "export", Method: "get",
			Path: "/api/tickets/export", PathTS: "/api/tickets/export",
			Function: "exportTicket",
			// The label is the target's spelling of the role (S5b-B B-5),
			// never a string the IR carried.
			Label: "导出",
		},
	}
	for i, w := range want {
		if g := got[i]; g.Entity != w.Entity || g.Name != w.Name || g.Kind != w.Kind ||
			g.Method != w.Method || g.Path != w.Path || g.PathTS != w.PathTS ||
			g.Function != w.Function || g.Label != w.Label ||
			g.RowAddressed != w.RowAddressed || g.HasBody != w.HasBody ||
			len(g.Cases) != len(w.Cases) {
			t.Errorf("action %d = %+v, want %+v", i, g, w)
			continue
		}
		for j, c := range want[i].Cases {
			if got[i].Cases[j] != c {
				t.Errorf("action %d case %d = %+v, want %+v", i, j, got[i].Cases[j], c)
			}
		}
	}
	// Every mounted kind emits a distinct call site: a kind that changed
	// nothing about the product would be a dead closed-set value.
	seen := map[string]bool{}
	for _, a := range got {
		if seen[a.Function] {
			t.Errorf("duplicate caller name %q", a.Function)
		}
		seen[a.Function] = true
	}
}

// A wire action whose method no client caller spells fails the render: the
// alternative is emitting a call that cannot exist.
func TestFrontActionsRejectUnspellableMethod(t *testing.T) {
	dir := writeFixtureTarget(t, frontendFixtureManifest, frontendFixtureRegistry, frontendFixtureTemplates)
	r := loadFixture(t, dir)
	_, err := frontActions(r, "Ticket", []wire.ActionShape{
		{Entity: "Ticket", Name: "approve", Kind: "transition", Method: "PATCH", Path: "/api/tickets/:id"},
	})
	if err == nil || !strings.Contains(err.Error(), "PATCH") {
		t.Fatalf("an unspellable method must fail, got %v", err)
	}
}

// --- helpers ---------------------------------------------------------------

func renderActionFrontendErr(t *testing.T, mutate func(*wire.Contract)) (map[string]string, error) {
	t.Helper()
	r := loadRealFrontendTarget(t, "vue-tdesign")
	w := actionFrontWire()
	mutate(w)
	r.SetWire(w)
	out := NewWriter(t.TempDir())
	be := &tir2.Backend{App: tir2.App{Name: "actions-demo", Title: "Actions"}}
	if _, err := r.RenderFrontend(actionFrontendFixture(), be, out); err != nil {
		return nil, err
	}
	files := map[string]string{}
	for _, rel := range []string{"src/api/quotes.ts", "src/views/QuoteList.vue", "src/views/QuoteForm.vue"} {
		body, err := os.ReadFile(filepath.Join(out.root, "frontend", filepath.FromSlash(rel)))
		if err != nil {
			t.Fatalf("output missing %s: %v", rel, err)
		}
		files[rel] = string(body)
	}
	return files, nil
}

func withoutActionKind(shapes []wire.ActionShape, kind string) []wire.ActionShape {
	var out []wire.ActionShape
	for _, a := range shapes {
		if a.Kind == kind {
			continue
		}
		out = append(out, a)
	}
	return out
}
