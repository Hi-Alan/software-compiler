package wire_test

import (
	"reflect"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/projection/wire"
)

// actionsFixture builds a minimal CapIR carrying derived action contracts:
// one crud host (five structural verbs, one with a declared actions-subset
// face riding the same derivation) plus a transition and a command, and a
// second entity declared out of order to pin the (entity, name) sort.
func actionsFixture() *capir.Document {
	return &capir.Document{
		App: capir.AppMeta{Name: "demo", Title: "Demo"},
		Entities: []capir.EntityCapabilities{
			{
				Entity: "Visit",
				APIs:   []capir.APICap{{Name: "visits", Entity: "Visit", Base: "/visits"}},
				ActionContracts: []capir.ActionContract{
					{ID: "demo.visit.list", Name: "list", Subject: "Visit", Kind: "list", Transaction: "sync"},
					{ID: "demo.visit.get", Name: "get", Subject: "Visit", Kind: "get", Transaction: "sync",
						Bindings: []capir.ActionBindingCap{{Param: "id", From: "path"}}},
					{ID: "demo.visit.create", Name: "create", Subject: "Visit", Kind: "create", Transaction: "sync",
						WriteProjection: []string{"note", "status"}},
					{ID: "demo.visit.update", Name: "update", Subject: "Visit", Kind: "update", Transaction: "sync",
						Bindings:        []capir.ActionBindingCap{{Param: "id", From: "path"}},
						WriteProjection: []string{"note", "status"}},
					{ID: "demo.visit.delete", Name: "delete", Subject: "Visit", Kind: "delete", Transaction: "sync",
						Bindings: []capir.ActionBindingCap{{Param: "id", From: "path"}}},
					{ID: "demo.visit.submit", Name: "submit", Subject: "Visit", Kind: "transition", Transaction: "sync",
						Bindings: []capir.ActionBindingCap{{Param: "id", From: "path"}},
						Transition: &capir.ActionTransition{
							Field: "status",
							Cases: []capir.ActionTransitionCase{
								{From: "planned", To: "done", Editable: []string{"note"}},
								{From: "planned", To: "cancelled"},
							},
						}},
					{ID: "demo.visit.sync_to_erp", Name: "sync_to_erp", Subject: "Visit", Kind: "command", Transaction: "sync",
						Bindings: []capir.ActionBindingCap{
							{Param: "order", From: "path", Field: "id"},
							{Param: "note", From: "body"},
						}},
					{ID: "demo.visit.export", Name: "export", Subject: "Visit", Kind: "export", Transaction: "sync"},
				},
			},
			{
				Entity: "Customer",
				APIs:   []capir.APICap{{Name: "customers", Entity: "Customer", Base: "/customers"}},
				ActionContracts: []capir.ActionContract{
					{ID: "demo.customer.list", Name: "list", Subject: "Customer", Kind: "list", Transaction: "sync"},
				},
			},
		},
	}
}

// TestAttachActionsRoutes pins the L4 naming convention (RFC-0020 §4.3):
// the rest_resource verbs keep their shapes, the transition keeps the
// v1-equivalent independent route, commands are collection-level POSTs,
// and export rides the collection.
func TestAttachActionsRoutes(t *testing.T) {
	contract := &wire.Contract{App: "demo"}
	if diags := wire.AttachActions(contract, actionsFixture()); len(diags) != 0 {
		t.Fatalf("unexpected diagnostics: %+v", diags)
	}
	want := map[string][2]string{
		"Customer.list":     {"GET", "/customers"},
		"Visit.list":        {"GET", "/visits"},
		"Visit.get":         {"GET", "/visits/:id"},
		"Visit.create":      {"POST", "/visits"},
		"Visit.update":      {"PUT", "/visits/:id"},
		"Visit.delete":      {"DELETE", "/visits/:id"},
		"Visit.submit":      {"POST", "/visits/:id/transitions/submit"},
		"Visit.sync_to_erp": {"POST", "/visits/commands/sync_to_erp"},
		"Visit.export":      {"GET", "/visits/export"},
	}
	if len(contract.Actions) != len(want) {
		t.Fatalf("actions = %d entries, want %d", len(contract.Actions), len(want))
	}
	for _, a := range contract.Actions {
		key := a.Entity + "." + a.Name
		route, ok := want[key]
		if !ok {
			t.Fatalf("unexpected action %s", key)
		}
		if a.Method != route[0] || a.Path != route[1] {
			t.Fatalf("%s = %s %s, want %s %s", key, a.Method, a.Path, route[0], route[1])
		}
		// Path is the single serialized spelling and the carrier is its
		// structure: the two must agree, and the rest_resource item verbs must
		// state a member position with the logical record slot.
		if got := a.Route.PortableSpelling(); got != a.Path {
			t.Fatalf("%s carrier spells %q, Path is %q", key, got, a.Path)
		}
		memberVerb := key == "Visit.get" || key == "Visit.update" || key == "Visit.delete"
		if memberVerb && (!a.Route.Member || a.Route.Slot != "id") {
			t.Fatalf("%s carrier = %+v, want a member route at slot id", key, a.Route)
		}
		delete(want, key)
	}
	// The call-site face rides along: bindings, the write projection of the
	// body-carrying verbs, and the transition cases with their editable
	// slices (the from set B-5 filters candidates by).
	byKey := map[string]wire.ActionShape{}
	for _, a := range contract.Actions {
		byKey[a.Entity+"."+a.Name] = a
	}
	if got := byKey["Visit.update"]; !reflect.DeepEqual(got.WriteProjection, []string{"note", "status"}) {
		t.Fatalf("update write projection = %v", got.WriteProjection)
	}
	if got := byKey["Visit.list"]; got.WriteProjection != nil {
		t.Fatalf("list must not carry a write projection: %v", got.WriteProjection)
	}
	if got := byKey["Visit.get"].Bindings; len(got) != 1 || got[0].Param != "id" || got[0].From != "path" {
		t.Fatalf("get bindings = %+v", got)
	}
	if got := byKey["Visit.sync_to_erp"].Bindings; len(got) != 2 || got[1].From != "body" {
		t.Fatalf("command bindings = %+v", got)
	}
	submit := byKey["Visit.submit"]
	if len(submit.Cases) != 2 {
		t.Fatalf("submit cases = %+v, want two", submit.Cases)
	}
	if got := submit.Cases[0]; got.From != "planned" || got.To != "done" || !reflect.DeepEqual(got.Editable, []string{"note"}) {
		t.Fatalf("submit case[0] = %+v", got)
	}
	if got := submit.Cases[1]; got.From != "planned" || got.To != "cancelled" || got.Editable != nil {
		t.Fatalf("submit case[1] = %+v (no narrowing declared)", got)
	}
}

// searchActionFixture builds the CapIR an entity carrying the search pattern
// produces: the crud resource endpoint plus the pattern's OWN endpoint, whose
// path is the route the search verbs ride. The six verbs are their own kinds
// (the pattern names them, not the action contract convention), so their
// routes cannot be derived from the resource base.
func searchActionFixture(withSearchEndpoint bool) *capir.Document {
	ec := capir.EntityCapabilities{
		Entity: "Invoice",
		APIs:   []capir.APICap{{Name: "invoices", Entity: "Invoice", Base: "/invoices"}},
		Endpoints: []capir.EndpointCap{{
			Resource: "Invoice", Style: "rest_resource", Path: "invoices", Parameter: "invoice",
			Actions: []string{"list", "create", "get", "update", "delete"},
		}},
		ActionContracts: []capir.ActionContract{
			{ID: "demo.invoice.search_list", Name: "search_list", Subject: "Invoice", Kind: "search_list", Transaction: "sync"},
			{ID: "demo.invoice.list_saved_views", Name: "list_saved_views", Subject: "Invoice", Kind: "list_saved_views", Transaction: "sync"},
			{ID: "demo.invoice.create_saved_view", Name: "create_saved_view", Subject: "Invoice", Kind: "create_saved_view", Transaction: "sync"},
			{ID: "demo.invoice.update_saved_view", Name: "update_saved_view", Subject: "Invoice", Kind: "update_saved_view", Transaction: "sync"},
			{ID: "demo.invoice.delete_saved_view", Name: "delete_saved_view", Subject: "Invoice", Kind: "delete_saved_view", Transaction: "sync"},
			{ID: "demo.invoice.run_saved_view", Name: "run_saved_view", Subject: "Invoice", Kind: "run_saved_view", Transaction: "sync"},
		},
	}
	if withSearchEndpoint {
		ec.Endpoints = append(ec.Endpoints, capir.EndpointCap{
			Resource: "Invoice", Style: "rest_resource", Path: "invoices/search", Parameter: "invoice",
			Actions: []string{
				"search_list", "list_saved_views", "create_saved_view",
				"update_saved_view", "delete_saved_view", "run_saved_view",
			},
		})
	}
	return &capir.Document{
		App:      capir.AppMeta{Name: "demo", Title: "Demo"},
		Entities: []capir.EntityCapabilities{ec},
	}
}

// TestAttachActionsSearchRoutes pins the search verbs' L4 face to the route
// the backend actually serves. The resource base cannot carry them: the
// pattern puts them on its own endpoint (`/<resource>/search`), and the
// saved-view sub-paths are the same REST spelling the backend route table
// emits. A wire that named the resource base here would hand every client a
// path nothing serves — and the client/server disagreement would be
// invisible, because both would compile.
func TestAttachActionsSearchRoutes(t *testing.T) {
	contract := &wire.Contract{App: "demo"}
	if diags := wire.AttachActions(contract, searchActionFixture(true)); len(diags) != 0 {
		t.Fatalf("unexpected diagnostics: %+v", diags)
	}
	want := map[string][2]string{
		"Invoice.search_list":       {"GET", "/invoices/search"},
		"Invoice.list_saved_views":  {"GET", "/invoices/search/saved-views"},
		"Invoice.create_saved_view": {"POST", "/invoices/search/saved-views"},
		"Invoice.update_saved_view": {"PUT", "/invoices/search/saved-views/:id"},
		"Invoice.delete_saved_view": {"DELETE", "/invoices/search/saved-views/:id"},
		"Invoice.run_saved_view":    {"POST", "/invoices/search/saved-views/:id/run"},
	}
	if len(contract.Actions) != len(want) {
		t.Fatalf("actions = %d entries, want %d", len(contract.Actions), len(want))
	}
	for _, a := range contract.Actions {
		route, ok := want[a.Entity+"."+a.Name]
		if !ok {
			t.Fatalf("unexpected action %s.%s", a.Entity, a.Name)
		}
		if a.Method != route[0] || a.Path != route[1] {
			t.Fatalf("%s.%s = %s %s, want %s %s", a.Entity, a.Name, a.Method, a.Path, route[0], route[1])
		}
		if got := a.Route.PortableSpelling(); got != a.Path {
			t.Fatalf("%s.%s carrier spells %q, Path is %q", a.Entity, a.Name, got, a.Path)
		}
		// The saved-view routes state the same structure their spelling
		// carries: update/delete/run address one saved view.
		switch a.Name {
		case "update_saved_view", "delete_saved_view", "run_saved_view":
			if !a.Route.Member || a.Route.Slot != "id" {
				t.Fatalf("%s carrier = %+v, want a member route at slot id", a.Name, a.Route)
			}
		}
		delete(want, a.Name)
	}
}

// TestAttachActionsSearchWithoutSearchEndpoint is the negative: a search verb
// with no search endpoint has no route to ride, so it is reported (WIRE-001)
// and withheld — never pointed at the resource base, which would be a path
// the backend does not serve and the frontend would call anyway.
func TestAttachActionsSearchWithoutSearchEndpoint(t *testing.T) {
	contract := &wire.Contract{App: "demo"}
	diags := wire.AttachActions(contract, searchActionFixture(false))
	if len(diags) != 6 {
		t.Fatalf("diagnostics = %+v, want one WIRE-001 per search verb", diags)
	}
	for _, d := range diags {
		if d.Code != "WIRE-001" {
			t.Fatalf("diagnostic code = %q, want WIRE-001", d.Code)
		}
	}
	if len(contract.Actions) != 0 {
		t.Fatalf("actions = %+v, want none (no route can carry them)", contract.Actions)
	}
}

// TestAttachActionsSortedDeterministic pins the wire face's determinism:
// entities sort by name and actions follow the contract order (already
// sorted by name), so two derivations serialize identically regardless of
// declaration order.
func TestAttachActionsSortedDeterministic(t *testing.T) {
	first := &wire.Contract{App: "demo"}
	if diags := wire.AttachActions(first, actionsFixture()); len(diags) != 0 {
		t.Fatalf("unexpected diagnostics: %+v", diags)
	}
	second := &wire.Contract{App: "demo"}
	if diags := wire.AttachActions(second, actionsFixture()); len(diags) != 0 {
		t.Fatalf("unexpected diagnostics: %+v", diags)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatal("two AttachActions runs disagree")
	}
	for i := 1; i < len(first.Actions); i++ {
		prev, cur := first.Actions[i-1], first.Actions[i]
		if prev.Entity > cur.Entity || (prev.Entity == cur.Entity && prev.Name > cur.Name) {
			t.Fatalf("actions not sorted by (entity, name): %s.%s before %s.%s",
				prev.Entity, prev.Name, cur.Entity, cur.Name)
		}
	}
	if first.Actions[0].Entity != "Customer" {
		t.Fatalf("Customer must sort before Visit: %+v", first.Actions[0])
	}
}

// preconditionFixture builds a CapIR whose one transition carries the given
// precondition forms (RFC-0020 §6): the closed-set predicate (projectable)
// and the CEL expression (server-side only). The rest of the host is the
// minimum the action face needs — a crud base and a transition to gate.
func preconditionFixture(preconditions ...capir.ActionPrecondition) *capir.Document {
	return &capir.Document{
		App: capir.AppMeta{Name: "demo", Title: "Demo"},
		Entities: []capir.EntityCapabilities{{
			Entity: "Order",
			APIs:   []capir.APICap{{Name: "orders", Entity: "Order", Base: "/orders"}},
			ActionContracts: []capir.ActionContract{
				{ID: "demo.order.list", Name: "list", Subject: "Order", Kind: "list", Transaction: "sync"},
				{ID: "demo.order.approve", Name: "approve", Subject: "Order", Kind: "transition", Transaction: "sync",
					Bindings:      []capir.ActionBindingCap{{Param: "id", From: "path"}},
					Preconditions: preconditions,
					Transition: &capir.ActionTransition{
						Field: "status",
						Cases: []capir.ActionTransitionCase{{From: "pending", To: "approved"}},
					}},
			},
		}},
	}
}

// TestAttachActionsProjectsOnlyPredicatePreconditions is the projection rule
// of RFC-0020 §6: the closed-set predicate form rides the wire (it is what
// the frontend compiles into a disabled entry), the CEL form does not —
// it is announced by EXPR-PROJ-002 and withheld.
//
// The negative half is the point of the test: a CEL precondition that
// reached the client artifact would put server-only semantics in front of a
// user who can read the source, and a predicate that silently failed to
// reach it would leave a button enabled that the server rejects.
func TestAttachActionsProjectsOnlyPredicatePreconditions(t *testing.T) {
	predicate := capir.ActionPrecondition{
		Name: "approve_requires_lines", Form: "predicate",
		Field: "lines_present", Op: "is_true", Message: "无行项目不可审批",
	}
	cel := capir.ActionPrecondition{
		Name: "vip_amount_gate", Form: "expression",
		Expression: "amount > 100", Message: "大额订单才可审批",
	}

	// The predicate form projects, verbatim and in order.
	contract := &wire.Contract{App: "demo"}
	if diags := wire.AttachActions(contract, preconditionFixture(predicate)); len(diags) != 0 {
		t.Fatalf("unexpected diagnostics: %+v", diags)
	}
	approve := actionByKey(t, contract, "Order.approve")
	want := []wire.ActionPreconditionWire{{
		Name: "approve_requires_lines", Form: "predicate", Field: "lines_present", Op: "is_true",
	}}
	if !reflect.DeepEqual(approve.Preconditions, want) {
		t.Fatalf("approve preconditions = %+v, want %+v", approve.Preconditions, want)
	}

	// The CEL form does not project: it degrades, announced.
	contract = &wire.Contract{App: "demo"}
	diags := wire.AttachActions(contract, preconditionFixture(cel))
	if len(diags) != 1 || diags[0].Code != "EXPR-PROJ-002" {
		t.Fatalf("CEL precondition diagnostics = %+v, want one EXPR-PROJ-002", diags)
	}
	if diags[0].Severity != diagnostic.SeverityInfo {
		t.Fatalf("EXPR-PROJ-002 severity = %q, want info (a legal declaration that degrades, not a rejection)", diags[0].Severity)
	}
	approve = actionByKey(t, contract, "Order.approve")
	if approve.Preconditions != nil {
		t.Fatalf("a CEL precondition reached the wire contract: %+v", approve.Preconditions)
	}

	// Both forms on one action: the predicate rides, the CEL degrades.
	contract = &wire.Contract{App: "demo"}
	diags = wire.AttachActions(contract, preconditionFixture(predicate, cel))
	if len(diags) != 1 || diags[0].Code != "EXPR-PROJ-002" {
		t.Fatalf("mixed diagnostics = %+v, want one EXPR-PROJ-002", diags)
	}
	approve = actionByKey(t, contract, "Order.approve")
	if !reflect.DeepEqual(approve.Preconditions, want) {
		t.Fatalf("mixed preconditions = %+v, want only the predicate %+v", approve.Preconditions, want)
	}
}

// An action with no precondition serializes as it did before the projection
// existed: the field is omitted, so no existing artifact moves.
func TestAttachActionsWithoutPreconditionsCarriesNone(t *testing.T) {
	contract := &wire.Contract{App: "demo"}
	if diags := wire.AttachActions(contract, preconditionFixture()); len(diags) != 0 {
		t.Fatalf("unexpected diagnostics: %+v", diags)
	}
	if got := actionByKey(t, contract, "Order.approve").Preconditions; got != nil {
		t.Fatalf("preconditions = %+v, want none", got)
	}
}

func actionByKey(t *testing.T, contract *wire.Contract, key string) wire.ActionShape {
	t.Helper()
	for _, a := range contract.Actions {
		if a.Entity+"."+a.Name == key {
			return a
		}
	}
	t.Fatalf("wire carries no action %s (got %d actions)", key, len(contract.Actions))
	return wire.ActionShape{}
}

// TestAttachActionsWithoutResourceBase is the negative for the action
// face's composability (WIRE-001): an entity whose contracts have no API
// base — no resource route can carry the action — is reported, never
// silently dropped or silently guessed.
func TestAttachActionsWithoutResourceBase(t *testing.T) {
	cap := &capir.Document{
		App: capir.AppMeta{Name: "demo", Title: "Demo"},
		Entities: []capir.EntityCapabilities{{
			Entity: "Orphan",
			ActionContracts: []capir.ActionContract{
				{ID: "demo.orphan.ping", Name: "ping", Subject: "Orphan", Kind: "command", Transaction: "sync"},
			},
		}},
	}
	contract := &wire.Contract{App: "demo"}
	diags := wire.AttachActions(contract, cap)
	if len(diags) != 1 || diags[0].Code != "WIRE-001" {
		t.Fatalf("diagnostics = %+v, want one WIRE-001", diags)
	}
	if len(contract.Actions) != 0 {
		t.Fatalf("actions = %+v, want none", contract.Actions)
	}
}
