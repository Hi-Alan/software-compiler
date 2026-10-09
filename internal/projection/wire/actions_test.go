package wire_test

import (
	"reflect"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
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
				APIs:   []capir.APICap{{Name: "visits", Entity: "Visit", Base: "/api/visits"}},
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
				APIs:   []capir.APICap{{Name: "customers", Entity: "Customer", Base: "/api/customers"}},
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
		"Customer.list":     {"GET", "/api/customers"},
		"Visit.list":        {"GET", "/api/visits"},
		"Visit.get":         {"GET", "/api/visits/:id"},
		"Visit.create":      {"POST", "/api/visits"},
		"Visit.update":      {"PUT", "/api/visits/:id"},
		"Visit.delete":      {"DELETE", "/api/visits/:id"},
		"Visit.submit":      {"POST", "/api/visits/:id/transitions/submit"},
		"Visit.sync_to_erp": {"POST", "/api/visits/commands/sync_to_erp"},
		"Visit.export":      {"GET", "/api/visits/export"},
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
