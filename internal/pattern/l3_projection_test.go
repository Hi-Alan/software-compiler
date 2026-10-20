package pattern

import (
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
)

// L3 wave projection tests: ledger / document-flow / snapshot / multi-company
// now project resolved semantics (incl. defaults and inferred values) into the
// CapIR, and the merger keeps those single-valued fields alive across
// multi-pattern composition.

func TestLedgerExpandProjectsCapabilities(t *testing.T) {
	host := HostEntityFrom("Item", "物料",
		[]HostField{
			{Name: "item", Type: "string"},
			{Name: "location", Type: "string"},
			{Name: "qty", Type: "integer"},
		},
		nil, nil)
	got, _, err := DefaultRegistry().ExpandEntity(host, []PatternRef{{Name: "ledger", Params: map[string]any{
		"balance_key":            []string{"item", "location"},
		"soft_events_in_journal": true,
		"allow_negative_on_hand": true,
		"posting_order":          "by_posting_datetime",
		"adjust_semantics":       "absolute",
		"event_matrix": map[string]any{
			"receive":        map[string]any{"on_hand": "+q", "reserved": "0"},
			"issue":          map[string]any{"on_hand": "-q"},
			"reserve":        map[string]any{"reserved": "+q", "on_hand": "0"},
			"commit_inbound": map[string]any{"inbound": "+q", "on_hand": "0"},
			"produce":        map[string]any{"available": "+q", "on_hand": "+q"},
		},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	if got.Ledger == nil {
		t.Fatal("ledger capability was not projected")
	}
	if !equalStrings(got.Ledger.BalanceKey, []string{"item", "location"}) {
		t.Errorf("BalanceKey = %v", got.Ledger.BalanceKey)
	}
	if !equalStrings(got.Ledger.Buckets, ledgerCanonicalBuckets) {
		t.Errorf("Buckets = %v, want canonical %v", got.Ledger.Buckets, ledgerCanonicalBuckets)
	}
	if !got.Ledger.SoftEventsInJournal || !got.Ledger.AllowNegativeOnHand {
		t.Errorf("SoftEventsInJournal/AllowNegativeOnHand not projected: %+v", got.Ledger)
	}
	if got.Ledger.PostingOrder != "by_posting_datetime" || got.Ledger.AdjustSemantics != "absolute" {
		t.Errorf("posting semantics not projected: %+v", got.Ledger)
	}
	if len(got.Ledger.EventMatrix) != 5 {
		t.Errorf("EventMatrix = %v, want 5 events", got.Ledger.EventMatrix)
	}
	if got.Ledger.OnTransition != nil {
		t.Errorf("OnTransition should be nil without a pin, got %+v", got.Ledger.OnTransition)
	}
}

func TestLedgerExpandProjectsOnTransition(t *testing.T) {
	host := HostEntityFrom("Item", "物料",
		[]HostField{
			{Name: "item", Type: "string"},
			{Name: "qty", Type: "integer"},
			{Name: "state", Type: "enum", Values: []string{"draft", "confirmed"}},
		},
		nil, nil)
	got, _, err := DefaultRegistry().ExpandEntity(host, []PatternRef{
		{Name: "ledger", Params: map[string]any{
			"balance_key": []string{"item"},
			"on_transition": map[string]any{
				"kind":   "transition",
				"name":   "confirm",
				"events": []string{"receive"},
			},
		}},
		{Name: "lifecycle", Params: map[string]any{
			"field":       "state",
			"states":      []string{"draft", "confirmed"},
			"initial":     "draft",
			"transitions": []any{map[string]any{"from": "draft", "to": "confirmed", "action": "confirm"}},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Ledger == nil || got.Ledger.OnTransition == nil {
		t.Fatalf("on_transition pin not projected: %+v", got.Ledger)
	}
	pin := got.Ledger.OnTransition
	if pin.Kind != "transition" || pin.Name != "confirm" || !equalStrings(pin.Events, []string{"receive"}) {
		t.Errorf("on_transition = %+v", pin)
	}
}

func TestDocumentFlowExpandProjectsInferredTraceField(t *testing.T) {
	host := HostEntityFrom("SalesOrder", "销售订单",
		[]HostField{
			{Name: "source_quote", Type: "reference", Target: "Quote"},
			{Name: "customer", Type: "string"},
			{Name: "order_no", Type: "string"},
		},
		nil, nil)
	got, _, err := DefaultRegistry().ExpandEntity(host, []PatternRef{{Name: "document-flow", Params: map[string]any{
		"from":     "Quote",
		"action":   "convert",
		"preserve": []string{"customer", "lines"},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	if got.DocumentFlow == nil {
		t.Fatal("document_flow capability was not projected")
	}
	df := got.DocumentFlow
	if df.SourceEntity != "Quote" || df.To != "SalesOrder" || df.DeriveAction != "convert" {
		t.Errorf("flow header = %+v", df)
	}
	if !equalStrings(df.CopyRefs, []string{"customer", "lines"}) {
		t.Errorf("CopyRefs = %v", df.CopyRefs)
	}
	if df.TraceRefField != "source_quote" {
		t.Errorf("inferred TraceRefField = %q, want source_quote", df.TraceRefField)
	}
}

func TestDocumentFlowExpandProjectsExplicitTraceFieldAndGate(t *testing.T) {
	host := HostEntityFrom("SalesOrder", "销售订单",
		[]HostField{
			{Name: "source_quote", Type: "reference", Target: "Quote"},
			{Name: "customer", Type: "string"},
		},
		nil, nil)
	got, _, err := DefaultRegistry().ExpandEntity(host, []PatternRef{{Name: "document-flow", Params: map[string]any{
		"from":           "Quote",
		"action":         "convert",
		"preserve":       []string{"customer"},
		"trace_field":    "source_quote",
		"allow_rederive": "many",
		"source_gate":    map[string]any{"kind": "state", "name": "confirmed"},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	df := got.DocumentFlow
	if df == nil {
		t.Fatal("document_flow capability was not projected")
	}
	if df.TraceRefField != "source_quote" || df.AllowRederive != "many" {
		t.Errorf("explicit fields not projected: %+v", df)
	}
	if df.SourceGate == nil || df.SourceGate.Kind != "state" || df.SourceGate.Name != "confirmed" {
		t.Errorf("source_gate pin not projected: %+v", df.SourceGate)
	}
}

func TestSnapshotExpandProjectsCapturesAndArtifacts(t *testing.T) {
	host := HostEntityFrom("Order", "订单",
		[]HostField{
			{Name: "status", Type: "enum", Values: []string{"draft", "confirmed"}},
			{Name: "total_amount", Type: "string"},
		},
		nil, nil)
	host.Relations = []HostRelation{
		{Name: "lines", Type: "collection", Target: "OrderLine", Strength: "master_detail"},
	}
	got, _, err := DefaultRegistry().ExpandEntity(host, []PatternRef{
		{Name: "snapshot", Params: map[string]any{
			"on_state": map[string]any{"kind": "state", "name": "confirmed"},
			"fields":   []string{"unit_price"},
			"captures": []any{map[string]any{"target_field": "price_copy", "from": "Product.list_price"}},
			"artifacts": []any{map[string]any{
				"target_field": "tech_spec_ref",
				"capture":      "Product.tech_parameters",
			}},
			"scope":    "OrderLine",
			"line_set": "frozen",
		}},
		{Name: "lifecycle", Params: map[string]any{
			"field":   "status",
			"states":  []string{"draft", "confirmed"},
			"initial": "draft",
			"transitions": []any{
				map[string]any{"from": "draft", "to": "confirmed", "action": "confirm"},
			},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	sp := got.Snapshot
	if sp == nil {
		t.Fatal("snapshot capability was not projected")
	}
	if sp.OnState.Kind != "state" || sp.OnState.Name != "confirmed" {
		t.Errorf("OnState = %+v", sp.OnState)
	}
	if !equalStrings(sp.Fields, []string{"unit_price"}) || sp.Scope != "OrderLine" || sp.LineSet != "frozen" {
		t.Errorf("fields/scope/line_set not projected: %+v", sp)
	}
	if len(sp.Captures) != 1 || sp.Captures[0].TargetField != "price_copy" || sp.Captures[0].From != "Product.list_price" {
		t.Errorf("Captures = %+v", sp.Captures)
	}
	if len(sp.Artifacts) != 1 || sp.Artifacts[0].TargetField != "tech_spec_ref" || sp.Artifacts[0].Capture != "Product.tech_parameters" {
		t.Errorf("Artifacts = %+v", sp.Artifacts)
	}
}

func TestMultiCompanyExpandProjectsDimensions(t *testing.T) {
	host := HostEntityFrom("Order", "订单",
		[]HostField{
			{Name: "company", Type: "reference", Target: "Company", Required: true},
			{Name: "warehouse", Type: "reference", Target: "Warehouse", Required: true},
			{Name: "name", Type: "string"},
		},
		nil, nil)

	// Default dimension (company) + explicit optional fields.
	got, _, err := DefaultRegistry().ExpandEntity(host, []PatternRef{{Name: "multi-company", Params: map[string]any{
		"cross_partition":    "read_all",
		"shared_definitions": true,
	}}})
	if err != nil {
		t.Fatal(err)
	}
	mp := got.MultiCompany
	if mp == nil {
		t.Fatal("multi_company capability was not projected")
	}
	if !equalStrings(mp.PartitionDimensions, []string{"company"}) {
		t.Errorf("default PartitionDimensions = %v, want [company]", mp.PartitionDimensions)
	}
	if !mp.SharedDefinition || mp.CrossPartition != "read_all" {
		t.Errorf("shared_definition/cross_partition not projected: %+v", mp)
	}

	// Explicit dimensions replace the default.
	got2, _, err := DefaultRegistry().ExpandEntity(host, []PatternRef{{Name: "multi-company", Params: map[string]any{
		"dimensions": []string{"company", "warehouse"},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	if !equalStrings(got2.MultiCompany.PartitionDimensions, []string{"company", "warehouse"}) {
		t.Errorf("explicit PartitionDimensions = %v", got2.MultiCompany.PartitionDimensions)
	}
	if got2.MultiCompany.SharedDefinition || got2.MultiCompany.CrossPartition != "" {
		t.Errorf("defaults leaked: %+v", got2.MultiCompany)
	}
}

// TestCapabilityMergeKeepsL3SingleValuedFields guards the merge whitelist gap:
// single-valued capability fields must survive composition, else L3 projection
// is silently dropped from the merged CapIR.
func TestCapabilityMergeKeepsL3SingleValuedFields(t *testing.T) {
	registry := &Registry{}
	registry.Register(staticPattern{name: "base", caps: capir.EntityCapabilities{
		Entity:     "Item",
		EmitSchema: true,
	}})
	registry.Register(staticPattern{name: "ledger-claim", caps: capir.EntityCapabilities{
		Entity: "Item",
		Ledger: &capir.LedgerCapabilities{BalanceKey: []string{"item"}},
	}})
	registry.Register(staticPattern{name: "flow-claim", caps: capir.EntityCapabilities{
		Entity:       "Item",
		DocumentFlow: &capir.DocumentFlowCapabilities{SourceEntity: "Quote", To: "Item", DeriveAction: "convert", TraceRefField: "q"},
		MultiCompany: &capir.MultiCompanyCapabilities{PartitionDimensions: []string{"company"}},
		Snapshot:     &capir.SnapshotCapabilities{OnState: capir.LifecyclePinCap{Kind: "state", Name: "confirmed"}},
	}})

	got, _, err := registry.ExpandEntity(HostEntity{Name: "Item"}, []PatternRef{
		{Name: "base"}, {Name: "ledger-claim"}, {Name: "flow-claim"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Ledger == nil || !equalStrings(got.Ledger.BalanceKey, []string{"item"}) {
		t.Errorf("Ledger lost in merge: %+v", got.Ledger)
	}
	if got.DocumentFlow == nil || got.DocumentFlow.SourceEntity != "Quote" {
		t.Errorf("DocumentFlow lost in merge: %+v", got.DocumentFlow)
	}
	if got.Snapshot == nil || got.Snapshot.OnState.Name != "confirmed" {
		t.Errorf("Snapshot lost in merge: %+v", got.Snapshot)
	}
	if got.MultiCompany == nil || !equalStrings(got.MultiCompany.PartitionDimensions, []string{"company"}) {
		t.Errorf("MultiCompany lost in merge: %+v", got.MultiCompany)
	}
}

func TestCapabilityMergeRejectsConflictingL3Claims(t *testing.T) {
	registry := &Registry{}
	registry.Register(staticPattern{name: "ledger-a", caps: capir.EntityCapabilities{
		Entity: "Item",
		Ledger: &capir.LedgerCapabilities{BalanceKey: []string{"item"}},
	}})
	registry.Register(staticPattern{name: "ledger-b", caps: capir.EntityCapabilities{
		Entity: "Item",
		Ledger: &capir.LedgerCapabilities{BalanceKey: []string{"location"}},
	}})
	_, _, err := registry.ExpandEntity(HostEntity{Name: "Item"}, []PatternRef{
		{Name: "ledger-a"}, {Name: "ledger-b"},
	})
	if err == nil || !strings.Contains(err.Error(), "PAT-CONFLICT-001") {
		t.Fatalf("expected PAT-CONFLICT-001 for conflicting ledger claims, got %v", err)
	}
}

// TestL3ExpandRejectsInvalidParams keeps the PAT-002/003 validation surface
// intact after the switch from validation-only to full projection.
func TestL3ExpandRejectsInvalidParams(t *testing.T) {
	cases := []struct {
		name string
		refs []PatternRef
		want string
	}{
		{
			name: "ledger empty balance_key",
			refs: []PatternRef{{Name: "ledger", Params: map[string]any{}}},
			want: "PAT-002",
		},
		{
			name: "ledger balance_key not on host",
			refs: []PatternRef{{Name: "ledger", Params: map[string]any{"balance_key": []string{"missing"}}}},
			want: "PAT-003",
		},
		{
			name: "document-flow missing preserve",
			refs: []PatternRef{{Name: "document-flow", Params: map[string]any{
				"from": "Quote", "action": "convert",
			}}},
			want: "PAT-002",
		},
		{
			name: "snapshot no captures",
			refs: []PatternRef{{Name: "snapshot", Params: map[string]any{
				"on_state": map[string]any{"kind": "state", "name": "confirmed"},
			}}},
			want: "PAT-002",
		},
		{
			name: "snapshot on_state not in lifecycle",
			refs: []PatternRef{
				{Name: "snapshot", Params: map[string]any{
					"on_state": map[string]any{"kind": "state", "name": "missing"},
					"fields":   []string{"unit_price"},
				}},
				{Name: "lifecycle", Params: map[string]any{
					"field": "status", "states": []string{"draft"}, "initial": "draft",
					"transitions": []any{},
				}},
			},
			want: "PAT-003",
		},
		{
			name: "multi-company non-reference dimension",
			refs: []PatternRef{{Name: "multi-company", Params: map[string]any{
				"dimensions": []string{"name"},
			}}},
			want: "PAT-003",
		},
	}
	host := HostEntityFrom("Order", "订单",
		[]HostField{
			{Name: "item", Type: "string"},
			{Name: "status", Type: "enum", Values: []string{"draft"}},
			{Name: "company", Type: "reference", Target: "Company", Required: true},
			{Name: "name", Type: "string"},
		},
		nil, nil)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := DefaultRegistry().ExpandEntity(host, tc.refs)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %s, got %v", tc.want, err)
			}
		})
	}
}
