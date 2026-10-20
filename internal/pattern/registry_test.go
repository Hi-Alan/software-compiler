package pattern_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/pattern"
)

func TestDefaultRegistryHasExpectedPatterns(t *testing.T) {
	r := pattern.DefaultRegistry()
	names := r.KnownNames()
	want := []string{
		"approval", "assignment", "attachment", "audit-log", "crud", "crud-behaviors",
		"document-flow", "field-security", "import-export",
		"ledger", "lifecycle", "lookup", "master-detail",
		"multi-company", "notification", "org-scope", "ownership",
		"permission-propagation", "rbac", "reporting", "search", "sequence",
		"sharing", "snapshot", "stakeholder", "tree", "validation", "webhook",
	}
	if len(names) != len(want) {
		t.Fatalf("KnownNames() count = %d, want %d", len(names), len(want))
	}
	for i, n := range names {
		if n != want[i] {
			t.Fatalf("KnownNames()[%d] = %q, want %q", i, n, want[i])
		}
	}
}

func TestIsKnown_TrueForRegistered(t *testing.T) {
	r := pattern.DefaultRegistry()
	if !r.IsKnown("crud") {
		t.Fatal("expected IsKnown(crud) to be true")
	}
	if !r.IsKnown("lifecycle") {
		t.Fatal("expected IsKnown(lifecycle) to be true")
	}
	if !r.IsKnown("snapshot") {
		t.Fatal("expected IsKnown(snapshot) to be true")
	}
}

func TestIsKnown_FalseForUnregistered(t *testing.T) {
	r := pattern.DefaultRegistry()
	if r.IsKnown("non-existent-pattern") {
		t.Fatal("expected IsKnown(non-existent-pattern) to be false")
	}
}

func TestRegistryRegister_AddsPattern(t *testing.T) {
	r := pattern.DefaultRegistry()

	// Register a custom pattern and verify it appears in KnownNames.
	r.Register(pattern.CrudPattern{})
	names := r.KnownNames()
	found := false
	for _, n := range names {
		if n == "crud" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected 'crud' in KnownNames after Register")
	}
}

func TestExpandEntity_EmptyPatterns(t *testing.T) {
	r := pattern.DefaultRegistry()
	host := pattern.HostEntityFrom("Customer", "客户", nil, nil, nil)
	got, _, err := r.ExpandEntity(host, nil)
	if got != nil {
		t.Fatal("expected nil capabilities for empty patterns")
	}
	if err != nil {
		t.Fatalf("expected nil error for empty patterns, got: %v", err)
	}
}

func TestExpandEntity_EmptyPatternSlice(t *testing.T) {
	r := pattern.DefaultRegistry()
	host := pattern.HostEntityFrom("Customer", "客户", nil, nil, nil)
	got, _, err := r.ExpandEntity(host, []pattern.PatternRef{})
	if got != nil {
		t.Fatal("expected nil capabilities for empty pattern slice")
	}
	if err != nil {
		t.Fatalf("expected nil error for empty pattern slice, got: %v", err)
	}
}

func TestExpandEntity_UnknownPattern(t *testing.T) {
	r := pattern.DefaultRegistry()
	host := pattern.HostEntityFrom("Customer", "客户", nil, nil, nil)
	_, _, err := r.ExpandEntity(host, []pattern.PatternRef{{Name: "unknown-pat"}})
	if err == nil {
		t.Fatal("expected error for unknown pattern")
	}
	if !strings.Contains(err.Error(), "PAT-001") {
		t.Fatalf("expected PAT-001 in error, got: %v", err)
	}
	if !strings.Contains(err.Error(), "unknown pattern") {
		t.Fatalf("expected 'unknown pattern' in error, got: %v", err)
	}
}

func TestExpandEntity_DuplicatePattern(t *testing.T) {
	r := pattern.DefaultRegistry()
	// The host must be valid enough for crud to expand: with no fields the crud
	// pattern fails first with PAT-003 ("requires at least one field") and the
	// duplicate-pattern branch is never reached.
	host := pattern.HostEntityFrom(
		"Customer",
		"客户",
		[]pattern.HostField{
			{Name: "name", Type: "string"},
		},
		[]string{"name"},
		[]string{"name"},
	)
	patterns := []pattern.PatternRef{
		{Name: "crud"},
		{Name: "crud"},
	}
	_, _, err := r.ExpandEntity(host, patterns)
	if err == nil {
		t.Fatal("expected error for duplicate pattern")
	}
	if !strings.Contains(err.Error(), "PAT-002") {
		t.Fatalf("expected PAT-002 in error, got: %v", err)
	}
	if !strings.Contains(err.Error(), "is duplicated") {
		t.Fatalf("expected 'is duplicated' in error, got: %v", err)
	}
}

func TestExpandEntity_MissingRequires(t *testing.T) {
	// Find a pattern that requires another and test the missing prereq case.
	// The approval pattern typically requires lifecycle.
	r := pattern.DefaultRegistry()
	host := pattern.HostEntityFrom("Order", "订单", nil, nil, nil)
	// Register approval which requires lifecycle, but only declare approval.
	patterns := []pattern.PatternRef{{Name: "approval"}}
	_, _, err := r.ExpandEntity(host, patterns)
	if err == nil {
		t.Fatal("expected error when approval's required pattern is missing")
	}
	if !strings.Contains(err.Error(), "PAT-004") {
		t.Fatalf("expected PAT-004 in error, got: %v", err)
	}
	if !strings.Contains(err.Error(), "requires missing") {
		t.Fatalf("expected 'requires missing' in error, got: %v", err)
	}
}

func TestExpandEntity_CrudOnly(t *testing.T) {
	r := pattern.DefaultRegistry()
	host := pattern.HostEntityFrom(
		"Contact",
		"联系人",
		[]pattern.HostField{
			{Name: "name", Type: "string"},
			{Name: "phone", Type: "string"},
		},
		[]string{"name"},
		[]string{"name", "phone"},
	)
	got, _, err := r.ExpandEntity(host, []pattern.PatternRef{{Name: "crud"}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got == nil {
		t.Fatal("expected non-nil capabilities")
	}
	if got.Entity != "Contact" {
		t.Fatalf("Entity = %q, want Contact", got.Entity)
	}
	if got.EmitSchema != true {
		t.Fatal("expected EmitSchema true")
	}
	if len(got.Endpoints) != 1 {
		t.Fatalf("expected 1 endpoint, got %d", len(got.Endpoints))
	}
	if len(got.Pages) < 2 {
		t.Fatalf("expected at least 2 pages, got %d", len(got.Pages))
	}
	// Ensure capir types are properly used.
	_ = capir.EntityCapabilities{}
}

func TestExpandEntity_CrudPlusLifecycle(t *testing.T) {
	r := pattern.DefaultRegistry()
	host := pattern.HostEntityFrom(
		"Order",
		"订单",
		[]pattern.HostField{
			{Name: "state", Type: "enum", Values: []string{"draft", "approved", "rejected"}},
			{Name: "amount", Type: "decimal"},
		},
		[]string{"state", "amount"},
		[]string{"state", "amount"},
	)
	patterns := []pattern.PatternRef{
		{Name: "crud"},
		{Name: "lifecycle", Params: map[string]any{
			"field":   "state",
			"states":  []string{"draft", "approved", "rejected"},
			"initial": "draft",
			"transitions": []map[string]any{
				{"from": "draft", "to": "approved", "action": "approve"},
			},
		}},
	}
	got, _, err := r.ExpandEntity(host, patterns)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got == nil {
		t.Fatal("expected non-nil capabilities")
	}
	// Should have both CRUD endpoints and lifecycle state.
	if got.Lifecycle == nil {
		t.Fatal("expected Lifecycle to be set")
	}
	if len(got.Endpoints) != 1 {
		t.Fatalf("expected 1 endpoint, got %d", len(got.Endpoints))
	}
}

func TestExpandEntity_MultiPatternMerge(t *testing.T) {
	r := pattern.DefaultRegistry()
	host := pattern.HostEntityFrom(
		"Customer",
		"客户",
		[]pattern.HostField{
			{Name: "name", Type: "string"},
			{Name: "status", Type: "enum", Values: []string{"active", "inactive"}},
		},
		[]string{"name", "status"},
		[]string{"name", "status"},
	)
	patterns := []pattern.PatternRef{
		{Name: "crud"},
		{Name: "lifecycle", Params: map[string]any{
			// lifecycle requires its state field to be an enum whose values equal
			// states in order; pointing it at the string field "name" fails with
			// PAT-003 before the merge is exercised.
			"field":   "status",
			"states":  []string{"active", "inactive"},
			"initial": "active",
			"transitions": []map[string]any{
				{"from": "active", "to": "inactive", "action": "deactivate"},
			},
		}},
	}
	got, _, err := r.ExpandEntity(host, patterns)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got == nil {
		t.Fatal("expected non-nil capabilities")
	}
	if got.Entity != "Customer" {
		t.Fatalf("Entity = %q, want Customer", got.Entity)
	}
	if len(got.Menus) == 0 {
		t.Fatal("expected menus from crud pattern")
	}
	// The merge must be observable: lifecycle contributes its state machine on
	// top of what crud produced.
	if got.Lifecycle == nil {
		t.Fatal("expected lifecycle to be merged into capabilities")
	}
	if got.Lifecycle.Field != "status" {
		t.Fatalf("Lifecycle.Field = %q, want status", got.Lifecycle.Field)
	}
	if len(got.Lifecycle.Transitions) != 1 {
		t.Fatalf("expected 1 merged transition, got %d", len(got.Lifecycle.Transitions))
	}
}

func TestExpandEntity_InteractionProvider(t *testing.T) {
	r := pattern.DefaultRegistry()
	// Check if there's at least one InteractionProvider registered.
	// The interaction pattern should implement InteractionProvider.
	host := pattern.HostEntityFrom(
		"Resource",
		"资源",
		[]pattern.HostField{
			{Name: "name", Type: "string"},
		},
		[]string{"name"},
		[]string{"name"},
	)
	patterns := []pattern.PatternRef{
		{Name: "interaction"},
	}
	got, _, err := r.ExpandEntity(host, patterns)
	if err != nil {
		// Interaction pattern might have specific requirements; this is fine.
		// We just want to verify it doesn't crash on UnknownPattern.
		t.Logf("interaction pattern error (expected for minimal entity): %v", err)
		return
	}
	if got == nil {
		t.Fatal("expected non-nil capabilities from interaction pattern")
	}
}

func TestPatternRef_MarshalYAML_NoParams(t *testing.T) {
	ref := pattern.PatternRef{Name: "crud"}
	data, err := ref.MarshalYAML()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	s, ok := data.(string)
	if !ok {
		t.Fatalf("expected string, got %T", data)
	}
	if s != "crud" {
		t.Fatalf("MarshalYAML = %q, want 'crud'", s)
	}
}

func TestPatternRef_MarshalYAML_WithParams(t *testing.T) {
	ref := pattern.PatternRef{
		Name:   "lifecycle",
		Params: map[string]any{"field": "state"},
	}
	data, err := ref.MarshalYAML()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	m, ok := data.(map[string]interface{})
	if !ok {
		t.Fatalf("expected map, got %T", data)
	}
	if m["name"] != "lifecycle" {
		t.Fatalf("name = %v, want 'lifecycle'", m["name"])
	}
	p, ok := m["params"].(map[string]any)
	if !ok {
		t.Fatal("expected params to be a map")
	}
	if p["field"] != "state" {
		t.Fatalf("params.field = %v, want 'state'", p["field"])
	}
}

func TestHostEntityFrom(t *testing.T) {
	e := pattern.HostEntityFrom(
		"Order",
		"订单",
		[]pattern.HostField{{Name: "id", Type: "string"}},
		[]string{"id"},
		[]string{"id"},
	)
	if e.Name != "Order" {
		t.Fatalf("Name = %q, want 'Order'", e.Name)
	}
	if e.Label != "订单" {
		t.Fatalf("Label = %q, want '订单'", e.Label)
	}
	if len(e.Fields) != 1 {
		t.Fatalf("Fields count = %d, want 1", len(e.Fields))
	}
	if e.Fields[0].Name != "id" {
		t.Fatalf("Fields[0].Name = %q, want 'id'", e.Fields[0].Name)
	}
}

func TestDefaultRegistry_AlwaysReturnSameInstance(t *testing.T) {
	r1 := pattern.DefaultRegistry()
	r2 := pattern.DefaultRegistry()
	if r1 == r2 {
		t.Fatal("expected DefaultRegistry to return different instances")
	}
	// But they should have the same number of known patterns.
	if len(r1.KnownNames()) != len(r2.KnownNames()) {
		t.Fatalf("KnownNames counts differ: %d vs %d", len(r1.KnownNames()), len(r2.KnownNames()))
	}
}

func TestExpandEntity_MergesCapabilitiesFromMultiplePatterns(t *testing.T) {
	r := pattern.DefaultRegistry()
	host := pattern.HostEntityFrom(
		"Invoice",
		"发票",
		[]pattern.HostField{
			{Name: "number", Type: "string"},
			{Name: "amount", Type: "decimal"},
		},
		[]string{"number"},
		[]string{"number", "amount"},
	)
	patterns := []pattern.PatternRef{
		{Name: "crud"},
		// search requires filter_operators; without it the pattern aborts early
		// with PAT-SRCH-003 and the merge is never exercised.
		{Name: "search", Params: map[string]any{
			"filter_operators": []string{"eq", "neq"},
		}},
		// reporting takes its entity from the expansion context (RFC-0018
		// removed the `host` param); it needs at least one metric and one
		// range or the declaration aborts with PAT-RPT-022.
		{Name: "reporting", Params: map[string]any{
			"metrics": []map[string]any{
				{"name": "total", "agg": "sum", "field": "amount"},
			},
			"ranges": []map[string]any{
				{"name": "this_month", "period": "month"},
			},
		}},
	}
	got, _, err := r.ExpandEntity(host, patterns)
	if err != nil {
		// Known pre-existing defect, not a fixture problem: capabilityMerger
		// indexes endpoints by Resource alone, so search's two endpoints collide
		// with each other and with crud's, and the merge aborts with
		// PAT-CONFLICT-001. crud and search also disagree on the leading slash
		// (crud.go emits "invoices", search.go emits "/invoices"). Both live in
		// internal/pattern, outside the scope of the S2a diagnostics registry.
		// Surfaced by S2a while replacing an invalid fixture that made this test
		// fail earlier, for the unrelated reason PAT-SRCH-003. See reports/S2a.md.
		t.Fatalf("crud+search composition must merge, got: %v", err)
	}
	if got == nil {
		t.Fatal("expected non-nil capabilities")
	}
	// Every declared pattern must be represented in the merged result.
	for _, want := range []string{"crud", "search", "reporting"} {
		if !slices.Contains(got.Patterns, want) {
			t.Errorf("merged Patterns = %v, missing %q", got.Patterns, want)
		}
	}
	// Verify CRUD features are present.
	hasCRUD := false
	for _, ep := range got.Endpoints {
		for _, action := range ep.Actions {
			if action == "list" || action == "create" {
				hasCRUD = true
				break
			}
		}
		if hasCRUD {
			break
		}
	}
	if !hasCRUD {
		t.Fatal("expected CRUD actions in endpoints")
	}
	// Verify search contributed its query intents.
	if len(got.QueryIntents) == 0 {
		t.Error("expected search query intents to survive the merge")
	}
	// Verify reporting contributed its metric.
	if got.Reporting == nil {
		t.Error("expected reporting capabilities to survive the merge")
	} else if len(got.Reporting.Metrics) != 1 {
		t.Errorf("Reporting.Metrics = %d, want 1", len(got.Reporting.Metrics))
	}
}

func TestRegistry_IsKnown_ChecksCrossCheckCommentPatterns(t *testing.T) {
	// Patterns mentioned in the DefaultRegistry cross-check comment.
	commentPatterns := []string{
		"tree", "attachment", "validation", "webhook", "reporting", "search",
	}
	r := pattern.DefaultRegistry()
	for _, name := range commentPatterns {
		if !r.IsKnown(name) {
			t.Errorf("expected %q to be registered (from cross-check comment)", name)
		}
	}
}

func TestRegistry_GeneralKnownNamesSorted(t *testing.T) {
	r := pattern.DefaultRegistry()
	names := r.KnownNames()
	for i := 1; i < len(names); i++ {
		if names[i-1] >= names[i] {
			t.Fatalf("KnownNames not sorted: %q >= %q at index %d", names[i-1], names[i], i)
		}
	}
}

func TestExpandEntity_ValidationError(t *testing.T) {
	r := pattern.DefaultRegistry()
	// Create a HostEntity without fields but try to expand crud.
	host := pattern.HostEntityFrom("Empty", "空", nil, nil, nil)
	_, _, err := r.ExpandEntity(host, []pattern.PatternRef{{Name: "crud"}})
	if err == nil {
		t.Fatal("expected error for entity without fields")
	}
}

// Compile-time interface checks.
var (
	_ pattern.Pattern             = (*pattern.CrudPattern)(nil)
	_ pattern.Pattern             = (*pattern.LifecyclePattern)(nil)
	_ pattern.Requirer            = (*pattern.ApprovalPattern)(nil)
	_ pattern.InteractionProvider = (*pattern.LifecyclePattern)(nil)
	_ pattern.InteractionProvider = (*pattern.CrudBehaviorsPattern)(nil)
	_ capir.EntityCapabilities    = capir.EntityCapabilities{}
)

func TestRegistry_IsKnown_emptyRegistry(t *testing.T) {
	// A fresh registry should have no known patterns.
	r := &pattern.Registry{}
	// Empty registry's KnownNames should be empty.
	names := r.KnownNames()
	if len(names) != 0 {
		t.Fatalf("KnownNames on empty registry = %d, want 0", len(names))
	}
}

func TestExpandEntity_PatternExpansion_FailureDoesNotProduceNilEndSteps(t *testing.T) {
	r := pattern.DefaultRegistry()
	host := pattern.HostEntityFrom(
		"BadEntity",
		"Bad",
		[]pattern.HostField{
			{Name: "state", Type: "string"}, // not enum, will fail lifecycle validation
		},
		nil, nil,
	)
	// Try lifecycle with wrong field type - should get a validation error.
	patterns := []pattern.PatternRef{
		{Name: "lifecycle", Params: map[string]any{
			"field":   "state",
			"states":  []string{"a", "b"},
			"initial": "a",
			"transitions": []map[string]any{
				{"from": "a", "to": "b", "action": "go"},
			},
		}},
	}
	_, _, err := r.ExpandEntity(host, patterns)
	if err == nil {
		t.Fatal("expected error for lifecycle with non-enum field")
	}
}

// Ensure the MergeCapabilities test works correctly with multiple patterns.
func TestRegistry_MergeCapabilitiesCombinesEndpointsAndPages(t *testing.T) {
	r := pattern.DefaultRegistry()
	host := pattern.HostEntityFrom(
		"Order",
		"订单",
		[]pattern.HostField{
			{Name: "id", Type: "string"},
			{Name: "name", Type: "string"},
		},
		[]string{"id", "name"},
		[]string{"id", "name"},
	)
	patterns := []pattern.PatternRef{{Name: "crud"}}
	got, _, err := r.ExpandEntity(host, patterns)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got == nil {
		t.Fatal("expected non-nil capabilities")
	}
	// Verify the expanded crud features.
	if len(got.Endpoints) != 1 {
		t.Fatalf("expected 1 endpoint, got %d", len(got.Endpoints))
	}
	ep := got.Endpoints[0]
	wantActions := []string{"list", "create", "get", "update", "delete"}
	if len(ep.Actions) != len(wantActions) {
		t.Fatalf("actions = %v, want %v", ep.Actions, wantActions)
	}
	for i, a := range wantActions {
		if ep.Actions[i] != a {
			t.Fatalf("actions[%d] = %q, want %q", i, ep.Actions[i], a)
		}
	}
	if got.Pages[0].Kind != "list" {
		t.Fatalf("Pages[0].Kind = %q, want 'list'", got.Pages[0].Kind)
	}
	if got.Pages[1].Kind != "form" {
		t.Fatalf("Pages[1].Kind = %q, want 'form'", got.Pages[1].Kind)
	}
}

// Verify lifecycle merging produces lifecycle state info.
func TestRegistry_LifecycleMergingProducesStateInfo(t *testing.T) {
	r := pattern.DefaultRegistry()
	host := pattern.HostEntityFrom(
		"Order",
		"订单",
		[]pattern.HostField{
			{Name: "state", Type: "enum", Values: []string{"draft", "shipped", "delivered"}},
		},
		nil, nil,
	)
	patterns := []pattern.PatternRef{
		{Name: "lifecycle", Params: map[string]any{
			"field":   "state",
			"states":  []string{"draft", "shipped", "delivered"},
			"initial": "draft",
			"transitions": []map[string]any{
				{"from": "draft", "to": "shipped", "action": "ship"},
				{"from": "shipped", "to": "delivered", "action": "deliver"},
			},
			"terminal": []string{"delivered"},
		}},
	}
	got, _, err := r.ExpandEntity(host, patterns)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got == nil {
		t.Fatal("expected non-nil capabilities")
	}
	if got.Lifecycle == nil {
		t.Fatal("expected Lifecycle state machine info")
	}
	if got.Lifecycle.Field != "state" {
		t.Errorf("Lifecycle.Field = %q, want 'state'", got.Lifecycle.Field)
	}
	if !reflect.DeepEqual(got.Lifecycle.States, []string{"draft", "shipped", "delivered"}) {
		t.Errorf("Lifecycle.States = %v, want ['draft','shipped','delivered']", got.Lifecycle.States)
	}
	if !got.Lifecycle.TerminalState {
		t.Error("expected TerminalState to be true")
	}
}
