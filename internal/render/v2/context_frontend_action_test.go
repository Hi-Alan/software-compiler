package v2

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/projection/wire"
	"github.com/Alan/SoftwareCompiler/internal/routepath"
	"github.com/Alan/SoftwareCompiler/internal/tir"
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
			{Entity: actionFrontEntity, Name: "create", Kind: "create", Method: "POST", Path: "/quotes"},
			{Entity: actionFrontEntity, Name: "delete", Kind: "delete", Method: "DELETE", Path: "/quotes/:id",
				Route: routepath.Member("/quotes", routepath.RecordSlot, "")},
			{Entity: actionFrontEntity, Name: "get", Kind: "get", Method: "GET", Path: "/quotes/:id",
				Route: routepath.Member("/quotes", routepath.RecordSlot, "")},
			{Entity: actionFrontEntity, Name: "list", Kind: "list", Method: "GET", Path: "/quotes"},
			{Entity: actionFrontEntity, Name: "update", Kind: "update", Method: "PUT", Path: "/quotes/:id",
				Route: routepath.Member("/quotes", routepath.RecordSlot, "")},
			{Entity: actionFrontEntity, Name: "export", Kind: "export", Method: "GET", Path: "/quotes/export"},
			{Entity: actionFrontEntity, Name: "import_lines", Kind: "command", Method: "POST", Path: "/quotes/commands/import_lines",
				Bindings: []capir.ActionBindingCap{{Param: "file", From: "body"}}},
			{
				Entity: actionFrontEntity, Name: "cancel", Kind: "transition",
				Method: "POST", Path: "/quotes/:id/transitions/cancel",
				Route: routepath.Member("/quotes", routepath.RecordSlot, "/transitions/cancel"),
				Cases: []wire.ActionCase{{From: "draft", To: "cancelled"}, {From: "sent", To: "cancelled"}},
			},
			{
				Entity: actionFrontEntity, Name: "submit", Kind: "transition",
				Method: "POST", Path: "/quotes/:id/transitions/submit",
				Route: routepath.Member("/quotes", routepath.RecordSlot, "/transitions/submit"),
				Cases: []wire.ActionCase{{From: "draft", To: "pending"}},
			},
		},
		Views: []wire.ViewShape{{
			ViewID: "/quotes",
			Kind:   "list",
			Entity: actionFrontEntity,
			Sources: []wire.Source{
				{Name: "list", Method: "GET", Path: "/quotes", Response: "QuoteListResponse"},
				{Name: "detail", Method: "GET", Path: "/quotes/:id", Response: "Quote",
					Route: routepath.Member("/quotes", routepath.RecordSlot, "")},
				{Name: "submit", Method: "POST", Path: "/quotes", Response: "Quote"},
			},
		}},
	}
}

func actionFrontendFixture() *tir.Frontend {
	fields := []tir.PageField{
		{Name: "quote_number", Label: "编号", Type: "string", Required: true},
		{Name: "state", Label: "状态", Type: "enum", Values: []string{"draft", "pending", "sent", "cancelled"}, Readonly: true},
		{Name: "closed", Label: "已关闭", Type: "boolean"},
		{Name: "seq", Label: "序号", Type: "integer"},
	}
	return &tir.Frontend{
		App: tir.App{Name: "actions-demo", Title: "Actions"},
		Pages: []tir.Page{
			{Kind: "list", Entity: actionFrontEntity, Label: "报价单", Path: "/quotes", API: "quotes",
				Search: "quote_number",
				Columns: []tir.PageCol{
					{Name: "quote_number", Label: "编号", Type: "string"},
					{Name: "state", Label: "状态", Type: "enum"},
				}},
			{Kind: "form", Mode: "create", Entity: actionFrontEntity, Label: "报价单", Path: "/quotes/create", API: "quotes", Fields: fields,
				Lifecycle: &tir.PageLifecycle{Field: "state"}},
			{Kind: "form", Mode: "edit", Entity: actionFrontEntity, Label: "报价单", Path: "/quotes/:id/edit", API: "quotes", Fields: fields,
				Lifecycle: &tir.PageLifecycle{Field: "state"}},
		},
		APIs: []tir.API{{Name: "quotes", Entity: actionFrontEntity, Base: "/quotes"}},
	}
}

// actionFrontendBackend is the minimal backend half for the action fixture:
// the Quote list endpoint carries the DP-derived caps the pager renders.
// There is no target-level page size to fall back to.
func actionFrontendBackend() *tir.Backend {
	return &tir.Backend{
		App: tir.App{Name: "actions-demo", Title: "Actions"},
		Endpoints: []tir.Endpoint{{
			Resource:   actionFrontEntity,
			Path:       "quotes",
			Actions:    []string{"list"},
			Pagination: &tir.Pagination{Mode: "page", DefaultSize: 20, MaxSize: 100},
		}},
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
	be := actionFrontendBackend()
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
	// Every candidate states its disabled fact: `false` for an action the
	// contract does not gate, so the candidate's shape does not depend on
	// whether a precondition exists.
	for _, want := range []string{
		"{ from: 'draft', to: 'cancelled', name: 'cancel', call: transitionQuoteCancel, disabled: false },",
		"{ from: 'sent', to: 'cancelled', name: 'cancel', call: transitionQuoteCancel, disabled: false },",
		"{ from: 'draft', to: 'pending', name: 'submit', call: transitionQuoteSubmit, disabled: false },",
		"await item.call(Number(id.value))",
		":disabled=\"item.disabled\"",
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

// The button a precondition gates is disabled by the predicate the wire
// projected, and by nothing else: the expression reads the record off the
// form's reactive state, which is the only place the client can see it.
func TestRenderFrontendPreconditionsDisableTheEntry(t *testing.T) {
	files := renderActionFrontend(t, func(c *wire.Contract) {
		for i := range c.Actions {
			if c.Actions[i].Name == "submit" {
				c.Actions[i].Preconditions = []wire.ActionPreconditionWire{
					{Name: "submit_requires_lines", Form: "predicate", Field: "lines_present", Op: "is_true"},
				}
			}
			if c.Actions[i].Kind == "delete" {
				c.Actions[i].Preconditions = []wire.ActionPreconditionWire{
					{Name: "no_delete_when_closed", Form: "predicate", Field: "state", Op: "not_equals", Values: []string{"cancelled"}},
				}
			}
		}
	})
	form := files["src/views/QuoteForm.vue"]
	if want := "{ from: 'draft', to: 'pending', name: 'submit', call: transitionQuoteSubmit, disabled: !form.lines_present },"; !strings.Contains(form, want) {
		t.Errorf("form missing the gated candidate %q\n--- form ---\n%s", want, form)
	}
	// The ungated transition keeps stating `false` — a gate on one action
	// does not leak into another's candidate.
	if want := "name: 'cancel', call: transitionQuoteCancel, disabled: false },"; !strings.Contains(form, want) {
		t.Errorf("an ungated transition must not inherit another's gate:\n%s", form)
	}

	list := files["src/views/QuoteList.vue"]
	if want := `<t-link theme="danger" :disabled="String(row.state ?? '') === 'cancelled'" @click="onDelete(row)">删除</t-link>`; !strings.Contains(list, want) {
		t.Errorf("list missing the gated delete link %q\n--- page ---\n%s", want, list)
	}
	// The handler refuses as well: a disabled control is a hint, not a
	// fence, and the server's ring is the only real gate.
	if want := "if (String(row.state ?? '') === 'cancelled') return"; !strings.Contains(list, want) {
		t.Errorf("the delete handler lost its guard:\n%s", list)
	}
	// The ungated edit link is untouched.
	if want := "<t-link theme=\"primary\" @click=\"router.push(`/quotes/${row.id}/edit`)\">编辑</t-link>"; !strings.Contains(list, want) {
		t.Errorf("an ungated row entry must render exactly as before:\n%s", list)
	}
}

// The CEL form is the negative: it never reaches the frontend artifact. An
// action whose only precondition is server-side must render no
// precondition-derived content at all — the button is not gated, and no
// expression referencing the field appears anywhere in the product.
func TestRenderFrontendCarriesNoCelPreconditionContent(t *testing.T) {
	files := renderActionFrontend(t, func(c *wire.Contract) {
		// The wire withholds the CEL form, so the only way it can reach the
		// artifact is a projection that stopped honoring the rule. This
		// mutation is that regression: an `expression` form riding the wire
		// with the operator the client would compile.
		for i := range c.Actions {
			if c.Actions[i].Name == "submit" {
				c.Actions[i].Preconditions = []wire.ActionPreconditionWire{
					{Name: "vip_amount_gate", Form: "expression", Field: "lines_present", Op: "is_true"},
				}
			}
		}
	})
	for _, rel := range []string{"src/views/QuoteForm.vue", "src/views/QuoteList.vue", "src/api/quotes.ts"} {
		body := files[rel]
		if strings.Contains(body, "vip_amount_gate") || strings.Contains(body, "lines_present") {
			t.Errorf("%s carries precondition-derived content from a CEL precondition:\n%s", rel, body)
		}
	}
	// And the transition that a predicate would have gated stays ungated:
	// the wire's rule is what keeps it `false`, not the template.
	if want := "name: 'submit', call: transitionQuoteSubmit, disabled: false },"; !strings.Contains(files["src/views/QuoteForm.vue"], want) {
		t.Errorf("a CEL precondition must not disable the entry:\n%s", files["src/views/QuoteForm.vue"])
	}
}

// predicateVocabularyTarget loads the shipped vue target, whose action block
// declares the full predicate vocabulary. The compiler owns the operator set;
// the spellings under test are the target's.
func predicateVocabularyTarget(t *testing.T) *Target {
	t.Helper()
	tg, err := LoadTarget(filepath.Join(repoTemplatesRoot(t), "vue"))
	if err != nil {
		t.Fatalf("load templates/vue: %v", err)
	}
	return tg
}

// The predicate operator closed set: every operator compiles to its own
// expression, and one outside the set fails the render instead of compiling
// to a guard that admits everything.
func TestFrontPreconditionsCoverTheOperatorClosedSet(t *testing.T) {
	tg := predicateVocabularyTarget(t)
	ops := []struct {
		op     string
		values []string
	}{
		{"is_empty", nil},
		{"is_not_empty", nil},
		{"equals", []string{"draft"}},
		{"not_equals", []string{"draft"}},
		{"is_true", nil},
		{"is_false", nil},
		{"one_of", []string{"draft", "sent"}},
		{"ref_is_sentinel", nil},
		{"greater_than", []string{"100"}},
		{"less_than", []string{"100"}},
	}
	seen := map[string]string{}
	for _, tc := range ops {
		got, err := frontDisabledExpr(tg, "Quote", FrontActionView{Name: "submit",
			Preconditions: []FrontPrecondition{{Field: "state", Op: tc.op, Values: tc.values}}},
			"form")
		if err != nil {
			t.Fatalf("op %s must compile: %v", tc.op, err)
		}
		if got == "" {
			t.Fatalf("op %s compiled to an empty guard", tc.op)
		}
		if other, dup := seen[got]; dup {
			t.Errorf("ops %s and %s compile to the same guard %q — one of them is a dead closed-set value", tc.op, other, got)
		}
		seen[got] = tc.op
	}
	if len(seen) != len(ops) {
		t.Errorf("operator closed set collapsed: %d distinct guards for %d operators", len(seen), len(ops))
	}
}

// An operator outside the closed set, a value-carrying predicate with no
// value, and a non-numeric bound all fail the render: each one's alternative
// is a guard that decides wrongly for every row.
func TestFrontPreconditionsRejectUncompilablePredicates(t *testing.T) {
	tg := predicateVocabularyTarget(t)
	cases := []struct {
		name string
		pre  FrontPrecondition
		want string
	}{
		{"unknown op", FrontPrecondition{Field: "state", Op: "looks_like"}, "outside the closed predicate set"},
		{"missing value", FrontPrecondition{Field: "state", Op: "equals"}, "declares a equals precondition with no value"},
		{"non-numeric bound", FrontPrecondition{Field: "amount", Op: "greater_than", Values: []string{"many"}}, "not a number"},
		{"empty one_of", FrontPrecondition{Field: "state", Op: "one_of"}, "one_of precondition with no values"},
	}
	for _, tc := range cases {
		_, err := frontDisabledExpr(tg, "Quote", FrontActionView{Name: "submit",
			Preconditions: []FrontPrecondition{tc.pre}},
			"form")
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: err = %v, want it to mention %q", tc.name, err, tc.want)
		}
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
			Method: "POST", Path: "/quotes/audit",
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

// A precondition form that is neither the projectable predicate nor the CEL
// form the wire degrades fails the render: compiling it would put semantics
// in front of the user that nothing announced as degraded.
func TestRenderFrontendRejectsUnknownPreconditionForm(t *testing.T) {
	_, err := renderActionFrontendErr(t, func(c *wire.Contract) {
		for i := range c.Actions {
			if c.Actions[i].Name == "submit" {
				c.Actions[i].Preconditions = []wire.ActionPreconditionWire{
					{Name: "mystery", Form: "cel_v2", Field: "state", Op: "is_true"},
				}
			}
		}
	})
	if err == nil || !strings.Contains(err.Error(), `precondition of form "cel_v2"`) {
		t.Fatalf("an unknown precondition form must fail the render, got %v", err)
	}
}

// The unit view: every mounted kind is spelled from the wire alone, and the
// row-addressing of a call is read off the path rather than assumed from the
// kind.
func TestFrontActionsAreDerivedFromTheWire(t *testing.T) {
	dir := writeFixtureTarget(t, frontendFixtureManifest, frontendFixtureRegistry, frontendFixtureTemplates)
	fixture := loadFixture(t, dir) // the registry is loaded for its closed-set validation and the search prefixes
	entity := "Ticket"
	got, err := frontActions(entity, []wire.ActionShape{
		{Entity: entity, Name: "approve", Kind: "transition", Method: "POST", Path: "/tickets/:id/transitions/approve",
			Route: routepath.Member("/tickets", routepath.RecordSlot, "/transitions/approve"),
			Cases: []wire.ActionCase{{From: "open", To: "done"}}},
		{Entity: entity, Name: "notify", Kind: "command", Method: "POST", Path: "/tickets/commands/notify"},
		{Entity: entity, Name: "export", Kind: "export", Method: "GET", Path: "/tickets/export"},
		{Entity: entity, Name: "update", Kind: "update", Method: "PUT", Path: "/tickets/:id",
			Route: routepath.Member("/tickets", routepath.RecordSlot, "")},
	}, fixture.Registry, nil)
	if err != nil {
		t.Fatalf("frontActions: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("expected the three mounted kinds, got %d: %+v", len(got), got)
	}
	want := []FrontActionView{
		{
			Entity: entity, Name: "approve", Kind: "transition", Method: "post",
			Path: "/tickets/:id/transitions/approve", PathTS: "/tickets/${id}/transitions/approve",
			Function: "transitionTicketApprove", Label: "approve", RowAddressed: true,
			Cases: []FrontActionCase{{From: "open", To: "done"}},
		},
		{
			Entity: entity, Name: "notify", Kind: "command", Method: "post",
			Path: "/tickets/commands/notify", PathTS: "/tickets/commands/notify",
			Function: "commandTicketNotify", Label: "notify", HasBody: true,
		},
		{
			Entity: entity, Name: "export", Kind: "export", Method: "get",
			Path: "/tickets/export", PathTS: "/tickets/export",
			Function: "exportTicket",
			// The label is the target's spelling of the role (S5b-B B-5),
			// never a string the IR carried — and it is resolved where the
			// entry is mounted, so the derived face carries the KEY only
			// (S6a). A target that mounts no action entry owes no spelling.
			LabelKey: "export",
		},
	}
	for i, w := range want {
		if g := got[i]; g.Entity != w.Entity || g.Name != w.Name || g.Kind != w.Kind ||
			g.Method != w.Method || g.Path != w.Path || g.PathTS != w.PathTS ||
			g.Function != w.Function || g.Label != w.Label || g.LabelKey != w.LabelKey ||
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
	fixture := loadFixture(t, dir) // loaded for the closed-set validation it asserts
	_, err := frontActions("Ticket", []wire.ActionShape{
		{Entity: "Ticket", Name: "approve", Kind: "transition", Method: "PATCH", Path: "/tickets/:id"},
	}, fixture.Registry, nil)
	if err == nil || !strings.Contains(err.Error(), "PATCH") {
		t.Fatalf("an unspellable method must fail, got %v", err)
	}
}

// searchFrontShapes is the L4 face the search pattern puts on the wire for
// one host: the six verbs, on the pattern's own route, with the saved-view
// sub-paths the backend route table spells. It is stated here rather than
// derived so the render tests pin the callers against literal facts.
func searchFrontShapes(entity, searchBase string) []wire.ActionShape {
	return []wire.ActionShape{
		{Entity: entity, Name: "search_list", Kind: "search_list", Method: "GET", Path: searchBase},
		{Entity: entity, Name: "list_saved_views", Kind: "list_saved_views", Method: "GET", Path: searchBase + "/saved-views"},
		{Entity: entity, Name: "create_saved_view", Kind: "create_saved_view", Method: "POST", Path: searchBase + "/saved-views"},
		{Entity: entity, Name: "update_saved_view", Kind: "update_saved_view", Method: "PUT", Path: searchBase + "/saved-views/:id",
			Route: routepath.Member(searchBase+"/saved-views", routepath.RecordSlot, "")},
		{Entity: entity, Name: "delete_saved_view", Kind: "delete_saved_view", Method: "DELETE", Path: searchBase + "/saved-views/:id",
			Route: routepath.Member(searchBase+"/saved-views", routepath.RecordSlot, "")},
		{Entity: entity, Name: "run_saved_view", Kind: "run_saved_view", Method: "POST", Path: searchBase + "/saved-views/:id/run",
			Route: routepath.Member(searchBase+"/saved-views", routepath.RecordSlot, "/run")},
	}
}

// The search verbs are MOUNTED, and mounted as their own set. The distinction
// from restActionKinds is the whole point of the batch: the rest verbs are
// reached through the wire's list/detail/submit callers, so skipping them is
// honest; the search verbs had no caller at all, and letting them through as
// "already mounted" would have produced a client with no search surface while
// the compiler reported the entry mounted.
func TestSearchActionKindsAreMountedAndSeparateFromRest(t *testing.T) {
	for kind := range searchActionKinds {
		if restActionKinds[kind] {
			t.Errorf("kind %q is in both sets: a search verb declared as already-mounted is the silent omission impl-44 §4 R1 refused", kind)
		}
		if frontActionKinds[kind] {
			t.Errorf("kind %q is in both the transition/command/export set and the search set; the two derivation branches would both run", kind)
		}
	}
	if restActionKinds["search_list"] || frontActionKinds["search_list"] {
		t.Fatal("search_list must be mounted through searchActionKinds alone")
	}
}

// Every search verb derives a caller, and the caller's shape is read off the
// wire: method and path ride the contract, the id argument comes from the
// path's :id segment, the payload flag from what the verb writes, and the
// query flag from the one verb that is a list read.
func TestFrontActionsMountSearchCallers(t *testing.T) {
	dir := writeFixtureTarget(t, frontendFixtureManifest, frontendFixtureRegistry, frontendFixtureTemplates)
	fixture := loadFixture(t, dir)
	entity := "Invoice"
	got, err := frontActions(entity, searchFrontShapes(entity, "/invoices/search"), fixture.Registry, nil)
	if err != nil {
		t.Fatalf("frontActions: %v", err)
	}
	want := []FrontActionView{
		{Name: "search_list", Kind: "search_list", Method: "get", Path: "/invoices/search", PathTS: "/invoices/search",
			Function: "searchInvoice", QueryParams: true},
		{Name: "list_saved_views", Kind: "list_saved_views", Method: "get", Path: "/invoices/search/saved-views",
			PathTS: "/invoices/search/saved-views", Function: "listSavedViewsInvoice"},
		{Name: "create_saved_view", Kind: "create_saved_view", Method: "post", Path: "/invoices/search/saved-views",
			PathTS: "/invoices/search/saved-views", Function: "createSavedViewInvoice", HasBody: true},
		{Name: "update_saved_view", Kind: "update_saved_view", Method: "put", Path: "/invoices/search/saved-views/:id",
			PathTS: "/invoices/search/saved-views/${id}", Function: "updateSavedViewInvoice", HasBody: true, RowAddressed: true},
		{Name: "delete_saved_view", Kind: "delete_saved_view", Method: "delete", Path: "/invoices/search/saved-views/:id",
			PathTS: "/invoices/search/saved-views/${id}", Function: "deleteSavedViewInvoice", RowAddressed: true},
		{Name: "run_saved_view", Kind: "run_saved_view", Method: "post", Path: "/invoices/search/saved-views/:id/run",
			PathTS: "/invoices/search/saved-views/${id}/run", Function: "runSavedViewInvoice", HasBody: true, RowAddressed: true},
	}
	if len(got) != len(want) {
		t.Fatalf("mounted %d search faces, want %d: %+v", len(got), len(want), got)
	}
	for i, w := range want {
		g := got[i]
		if g.Entity != entity || g.Name != w.Name || g.Kind != w.Kind || g.Method != w.Method ||
			g.Path != w.Path || g.PathTS != w.PathTS || g.Function != w.Function ||
			g.HasBody != w.HasBody || g.QueryParams != w.QueryParams || g.RowAddressed != w.RowAddressed {
			t.Errorf("search face %d = %+v, want %+v", i, g, w)
		}
	}
}

// The generated clients carry the search surface. The api client exports one
// caller per verb at the wire's paths — including the saved-view verbs the
// backend still answers with 501, because a client surface that stopped at
// the implemented one would hide the rest — and the list page reads from the
// search route instead of the crud list route.
func TestRenderFrontendMountsSearchSurface(t *testing.T) {
	w := actionFrontWire()
	w.Actions = append(w.Actions, searchFrontShapes(actionFrontEntity, "/quotes/search")...)
	for _, target := range []string{"vue-tdesign", "vue-cap"} {
		t.Run(target, func(t *testing.T) {
			r := loadRealFrontendTarget(t, target)
			r.SetWire(w)
			out := NewWriter(t.TempDir())
			be := actionFrontendBackend()
			if _, err := r.RenderFrontend(actionFrontendFixture(), be, out); err != nil {
				t.Fatalf("render frontend: %v", err)
			}
			api := readFileString(t, filepath.Join(out.root, "frontend/src/api/quotes.ts"))
			for _, want := range []string{
				"export function searchQuote(params?: Record<string, unknown>) {",
				"return http.get('/api/quotes/search', { params })",
				"export function listSavedViewsQuote() {",
				"return http.get('/api/quotes/search/saved-views')",
				"export function createSavedViewQuote(data?: Record<string, unknown>) {",
				"return http.post('/api/quotes/search/saved-views', data ?? {})",
				"export function updateSavedViewQuote(id: number, data?: Record<string, unknown>) {",
				"return http.put(`/api/quotes/search/saved-views/${id}`, data ?? {})",
				"export function deleteSavedViewQuote(id: number) {",
				"export function runSavedViewQuote(id: number, data?: Record<string, unknown>) {",
				"return http.post(`/api/quotes/search/saved-views/${id}/run`, data ?? {})",
			} {
				if !strings.Contains(api, want) {
					t.Errorf("api client missing %q\n--- client ---\n%s", want, api)
				}
			}
			// A path parameter left unresolved would be a caller that
			// reaches a literal ":id" route — the shape of a wire fact the
			// target could not spell.
			if strings.Contains(api, "saved-views/:id") {
				t.Errorf("api client left an unresolved path parameter:\n%s", api)
			}
		})
	}
	// Both list pages are the mount point: one request builder, aimed at the
	// search route when the wire serves one. The targets differ only in how
	// they open the response envelope — the cap shell reads `res.data`, the
	// plain page destructures — so the shared fact pinned here is the call
	// and the one builder behind it.
	for _, tc := range []struct {
		target string
		call   string
	}{
		{"vue-tdesign", "const { data } = await searchQuote(buildQuery())"},
		{"vue-cap", "const res = await searchQuote(buildQuery())"},
	} {
		t.Run(tc.target+" list page reads the search route", func(t *testing.T) {
			r := loadRealFrontendTarget(t, tc.target)
			r.SetWire(w)
			out := NewWriter(t.TempDir())
			be := actionFrontendBackend()
			if _, err := r.RenderFrontend(actionFrontendFixture(), be, out); err != nil {
				t.Fatalf("render frontend: %v", err)
			}
			page := readFileString(t, filepath.Join(out.root, "frontend/src/views/QuoteList.vue"))
			if !strings.Contains(page, tc.call) {
				t.Errorf("list page does not read the search route:\n%s", page)
			}
			if !strings.Contains(page, "import { searchQuote") {
				t.Errorf("list page does not import the search caller:\n%s", page)
			}
			// The crud list caller must not survive as a second read: one
			// page, one request.
			if strings.Contains(page, "await listQuote(") {
				t.Errorf("list page still reads the crud list route:\n%s", page)
			}
			// The search host's one request builder carries the pager
			// envelope and the keyword — the same envelope the cap page's
			// builder sends, so the two targets cannot disagree about what
			// one search read contains. The keyword rides the wire's key
			// (`search`), the one both backend reads answer to.
			if !strings.Contains(page, "function buildQuery(): Record<string, unknown>") {
				t.Errorf("list page has no request builder:\n%s", page)
			}
			if !strings.Contains(page, "params.search = keyword.value.trim()") {
				t.Errorf("list page's request builder does not carry the keyword under the wire's `search` key:\n%s", page)
			}
			if strings.Contains(page, "params.keywords") {
				t.Errorf("list page sends the spec's `keywords` spelling, which no endpoint declares:\n%s", page)
			}
		})
	}
}

// A search host whose presentation declares a filter-bar sends ONE envelope:
// the keyword under the wire's `search` key, the bar's values under the wire's
// `filter` key, and the pager. The search route is the page's read, so a bar
// merged only into the crud list caller would narrow a request the page no
// longer makes — the two callers must not diverge about what one list read is.
//
// Both template forms are pinned because they merge at different points: the
// plain target folds the bar in through filterQuery and collects the keyword in
// buildQuery, while the cap shell assigns the bar's object into buildQuery's
// params. The emitted filter fields are the wire's shape, which is the
// compiler's projection — the page spells no field it was not given.
func TestRenderFrontendSearchHostCarriesFilterEnvelope(t *testing.T) {
	w := actionFrontWire()
	w.Actions = append(w.Actions, searchFrontShapes(actionFrontEntity, "/quotes/search")...)
	w.Views[0].Filters = []*wire.FilterShape{{
		BlockID: "filters", Kind: "filter-bar", Source: "list", QueryKey: "filter",
		Fields: []wire.FilterFieldView{
			{Name: "quote_number", Label: "编号", Type: "string"},
			{Name: "state", Label: "状态", Type: "enum", Values: []string{"draft", "sent"}},
		},
	}}
	// The key the bar's values ride under differs per target: both are the
	// wire's query key, spelled at each template's merge point. So does the
	// pager: the plain page has no page-key vocabulary of its own, the cap
	// shell pages client-side.
	filterAssignment := map[string]string{
		"vue-tdesign": "params.filter = active",
		"vue-cap":     "{ filter: active }",
	}
	pager := map[string]string{
		"vue-tdesign": "const params: Record<string, unknown> = { per_page: 20 }",
		"vue-cap":     "const params: Record<string, unknown> = { per_page: pageSize.value, page: page.value }",
	}
	for _, target := range []string{"vue-tdesign", "vue-cap"} {
		t.Run(target, func(t *testing.T) {
			r := loadRealFrontendTarget(t, target)
			r.SetWire(w)
			fe := actionFrontendFixture()
			fe.Pages[0].Layout = &tir.PageLayout{
				Type: "template", Mode: "stack-3",
				Blocks: []tir.PageLayoutBlock{{ID: "filters", Kind: "filter-bar", Title: "筛选"}},
			}
			out := NewWriter(t.TempDir())
			be := actionFrontendBackend()
			if _, err := r.RenderFrontend(fe, be, out); err != nil {
				t.Fatalf("render frontend: %v", err)
			}
			page := readFileString(t, filepath.Join(out.root, "frontend/src/views/QuoteList.vue"))

			for _, want := range []string{
				// One request: the search caller takes the builder, and the
				// builder carries the bar.
				"await searchQuote(buildQuery())",
				"Object.assign(params, filterQuery())",
				// The keyword rides the wire's key, not the spec's vocabulary.
				"params.search = keyword.value.trim()",
				// The bar's parameter and field set are the compiler's
				// projection of the wire shape — nothing re-derived here.
				"queryKey: 'filter'",
				"{ name: 'quote_number', label: '编号', type: 'string' }",
				"{ name: 'state', label: '状态', type: 'enum', values: ['draft', 'sent'] }",
			} {
				if !strings.Contains(page, want) {
					t.Errorf("search host's list page missing %q\n--- page ---\n%s", want, page)
				}
			}
			if want := filterAssignment[target]; !strings.Contains(page, want) {
				t.Errorf("search host's list page does not send the bar's values under the wire's key (%q):\n%s", want, page)
			}
			if want := pager[target]; !strings.Contains(page, want) {
				t.Errorf("search host's list page does not carry the pager envelope (%q):\n%s", want, page)
			}
			if strings.Contains(page, "params.keywords") {
				t.Errorf("the search envelope must not send the spec's `keywords` key:\n%s", page)
			}
			// The bar narrows the search read; it must not open the crud list
			// route as a second read.
			if strings.Contains(page, "await listQuote(") {
				t.Errorf("the search host's page still reads the crud list route:\n%s", page)
			}
		})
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
	be := actionFrontendBackend()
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

// --- S6a: the selection-bound command and the row-level entry --------------
//
// A command is row-addressable only through its `selection` binding: the L4
// route is the collection's (RFC-0020 §4.3), so invoking a batch command on
// one record is the batch command with a one-element row set — never a
// second route the page assembled. The three tests below pin both halves
// and the refusal in between.

// selectionCommand appends a command carrying the given bindings to the
// fixture contract.
func selectionCommand(name string, bindings ...capir.ActionBindingCap) func(*wire.Contract) {
	return func(c *wire.Contract) {
		c.Actions = append(c.Actions, wire.ActionShape{
			Entity: actionFrontEntity, Name: name, Kind: "command",
			Method: "POST", Path: "/quotes/commands/" + name,
			Bindings: bindings,
		})
	}
}

// A selection-bound command mounts a selection column and a batch entry that
// posts the selected row set under the binding's declared param. Without the
// column the button could never be pressed, and without the param the row set
// would be a key the server's binding_complete ring does not read.
func TestRenderFrontendSelectionBoundCommandMountsABatchEntry(t *testing.T) {
	files := renderActionFrontend(t, selectionCommand("archive",
		capir.ActionBindingCap{Param: "rows", From: "selection"}))
	list := files["src/views/QuoteList.vue"]
	for _, want := range []string{
		"const selectedRowKeys = ref<(string | number)[]>([])",
		"{ colKey: 'row-select', type: 'multiple', width: 50 },",
		":selected-row-keys=\"selectedRowKeys\" @select-change=\"onSelectChange\"",
		"await commandQuoteArchive({ rows: selectedRowKeys.value })",
		":disabled=\"selectedRowKeys.length === 0\"",
	} {
		if !strings.Contains(list, want) {
			t.Errorf("list page missing %q\n--- page ---\n%s", want, list)
		}
	}

	// The falsification half: a command that binds no selection leaves the
	// page exactly as it was — no column, no state, no batch handler. A
	// selection column that appeared for every command would be a control
	// nothing reads.
	plain := renderActionFrontend(t, nil)
	plainList := plain["src/views/QuoteList.vue"]
	for _, absent := range []string{"row-select", "selectedRowKeys"} {
		if strings.Contains(plainList, absent) {
			t.Errorf("the page grew %q although no command binds a selection:\n%s", absent, plainList)
		}
	}
	if !strings.Contains(plainList, "await commandQuoteImportLines()") {
		t.Errorf("the ordinary collection command lost its payload-free call:\n%s", plainList)
	}
}

// The row-level entry: the same command invoked on one record. Every key it
// sends is one the row can fill — the row set from the row's id, and a body
// binding from the row's declared field.
func TestRenderFrontendRowCommandSendsTheRowAsAOneElementSelection(t *testing.T) {
	files := renderActionFrontend(t, selectionCommand("archive",
		capir.ActionBindingCap{Param: "rows", From: "selection"},
		capir.ActionBindingCap{Param: "quote", From: "body", Field: "quote_number"},
	))
	list := files["src/views/QuoteList.vue"]
	for _, want := range []string{
		"async function onRowCommandQuoteArchive(row: any) {",
		"await commandQuoteArchive({ rows: [row.id], quote: row.quote_number })",
		"@click=\"onRowCommandQuoteArchive(row)\"",
		"await commandQuoteArchive({ rows: selectedRowKeys.value })",
	} {
		if !strings.Contains(list, want) {
			t.Errorf("list page missing %q\n--- page ---\n%s", want, list)
		}
	}
}

// The row entry's payload carries facts, not spellings: the selection
// binding is the row's id and a body binding is the declared field, each
// under its declared param. Spelling them into JavaScript is the target
// template's job.
func TestRowPayloadCarriesRowFactsNotExpressions(t *testing.T) {
	a := wire.ActionShape{
		Entity: actionFrontEntity, Name: "archive", Kind: "command",
		Method: "POST", Path: "/quotes/commands/archive",
		Bindings: []capir.ActionBindingCap{
			{Param: "rows", From: "selection"},
			{Param: "quote", From: "body", Field: "quote_number"},
		},
	}
	got := rowPayload(a)
	want := []FrontPayloadEntry{
		{Key: "rows", Selection: true},
		{Key: "quote", Field: "quote_number"},
	}
	if len(got) != len(want) {
		t.Fatalf("rowPayload returned %d entries, want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("entry %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

// A row cannot fill a free-form body input, and it cannot fill a path
// binding either: mounting the entry anyway would send a payload with a hole
// in it, so the command mounts at the collection level only — where the page
// declares no value it does not have.
func TestRenderFrontendRowCommandIsNotMountedWhenTheRowCannotFillThePayload(t *testing.T) {
	for _, tc := range []struct {
		name     string
		bindings []capir.ActionBindingCap
	}{
		{"a free-form body input", []capir.ActionBindingCap{
			{Param: "rows", From: "selection"}, {Param: "note", From: "body"}}},
		{"a path binding the command route does not carry", []capir.ActionBindingCap{
			{Param: "rows", From: "selection"}, {Param: "id", From: "path"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := renderActionFrontend(t, selectionCommand("archive", tc.bindings...))
			list := files["src/views/QuoteList.vue"]
			if strings.Contains(list, "onRowCommandQuoteArchive") {
				t.Errorf("the row entry was mounted although the row has no value for %s:\n%s", tc.name, list)
			}
			if !strings.Contains(list, "await commandQuoteArchive({ rows: selectedRowKeys.value })") {
				t.Errorf("the batch entry must survive: the row set is what the server's binding_complete ring requires\n%s", list)
			}
		})
	}
}

// The mount point is what demands the vocabulary (S6a). A target whose
// templates mount no action entry owes no spelling for one it never renders —
// which is the whole point of moving the label out of the shared derivation.
func TestActionMountPointIsWhatDemandsTheLabelVocabulary(t *testing.T) {
	noLabel := strings.Replace(frontendFixtureRegistry, "labels:\n  export: 导出\n", "", 1)
	mounts := "action_mounts:\n  - collection\n  - row\n"

	// No mount point declared: the missing label costs nothing.
	dir := writeFixtureTarget(t, frontendFixtureManifest, strings.Replace(noLabel, mounts, "", 1), frontendFixtureTemplates)
	r := loadFixture(t, dir)
	r.SetWire(fixtureWire())
	if _, err := r.RenderFrontend(fixtureFrontend(), fixtureFrontendBackend(), NewWriter(t.TempDir())); err != nil {
		t.Fatalf("a target that mounts no action entry must not owe a label: %v", err)
	}

	// Same registry with the mount point restored: the label is demanded
	// again, so the mount declaration is what changed the product — not the
	// removal of a check.
	dir = writeFixtureTarget(t, frontendFixtureManifest, noLabel, frontendFixtureTemplates)
	r = loadFixture(t, dir)
	r.SetWire(fixtureWire())
	if _, err := r.RenderFrontend(fixtureFrontend(), fixtureFrontendBackend(), NewWriter(t.TempDir())); err == nil ||
		!strings.Contains(err.Error(), "labels.export") {
		t.Fatalf("a declared collection mount must demand the export label, got %v", err)
	}
}

// The mount point set is closed: a mount the generic driver does not
// implement would be a dead value.
func TestRegistryRejectsUnknownActionMount(t *testing.T) {
	dir := writeFixtureTarget(t, frontendFixtureManifest,
		strings.Replace(frontendFixtureRegistry, "  - row\n", "  - ghost\n", 1),
		frontendFixtureTemplates)
	target, err := LoadTarget(dir)
	if err != nil {
		t.Fatalf("load target: %v", err)
	}
	if _, err := New(target); err == nil || !strings.Contains(err.Error(), "action_mounts") {
		t.Fatalf("an unknown action mount must fail the registry load, got %v", err)
	}
}
