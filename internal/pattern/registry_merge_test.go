package pattern

import (
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
)

type staticPattern struct {
	name string
	caps capir.EntityCapabilities
}

func (p staticPattern) Name() string { return p.name }

func (p staticPattern) Expand(ExpandContext) (capir.EntityCapabilities, error) {
	return p.caps, nil
}

func TestRegistryMergesCrudAndLookupInEitherOrder(t *testing.T) {
	host := HostEntityFrom(
		"ComplaintCategory",
		"投诉类别",
		[]HostField{
			{Name: "name", Type: "string"},
			{Name: "sort_order", Type: "integer"},
			{Name: "is_sentinel", Type: "boolean"},
			{Name: "is_active", Type: "boolean"},
		},
		[]string{"name"},
		[]string{"name"},
	)
	lookup := PatternRef{Name: "lookup", Params: map[string]any{
		"display_field":  "name",
		"sort_field":     "sort_order",
		"sentinel_field": "is_sentinel",
		"allow_inactive": true,
	}}

	for _, refs := range [][]PatternRef{
		{{Name: "crud"}, lookup},
		{lookup, {Name: "crud"}},
	} {
		got, _, err := DefaultRegistry().ExpandEntity(host, refs)
		if err != nil {
			t.Fatal(err)
		}
		if !got.EmitSchema || len(got.Endpoints) != 1 {
			t.Fatalf("crud capability was lost: %+v", got)
		}
		if got.CatalogRole != "lookup_catalog" ||
			got.DisplayField != "name" ||
			got.SentinelField != "is_sentinel" ||
			got.SortField != "sort_order" ||
			!got.AllowInactive {
			t.Fatalf("lookup metadata was lost: %+v", got)
		}
	}
}

func TestRegistryRejectsDuplicatePatternWithoutBIRValidation(t *testing.T) {
	host := HostEntityFrom("Customer", "客户", []HostField{{Name: "name", Type: "string"}}, nil, nil)
	_, _, err := DefaultRegistry().ExpandEntity(host, []PatternRef{{Name: "crud"}, {Name: "crud"}})
	if err == nil || !strings.Contains(err.Error(), "PAT-002") {
		t.Fatalf("expected PAT-002, got %v", err)
	}
}

func TestCapabilityMergeAllowsMonotoneEndpointActions(t *testing.T) {
	registry := &Registry{}
	registry.Register(staticPattern{name: "base", caps: capir.EntityCapabilities{
		Entity: "Quote",
		Endpoints: []capir.EndpointCap{{
			Resource: "Quote", Style: "rest_resource", Path: "quotes", Parameter: "quote",
			Actions: []string{"get", "update"},
		}},
	}})
	registry.Register(staticPattern{name: "approval", caps: capir.EntityCapabilities{
		Entity: "Quote",
		Endpoints: []capir.EndpointCap{{
			Resource: "Quote", Style: "rest_resource", Path: "quotes", Parameter: "quote",
			Actions: []string{"update", "approve", "reject"},
		}},
	}})

	got, _, err := registry.ExpandEntity(HostEntity{Name: "Quote"}, []PatternRef{{Name: "base"}, {Name: "approval"}})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"get", "update", "approve", "reject"}
	if len(got.Endpoints) != 1 || !equalStrings(got.Endpoints[0].Actions, want) {
		t.Fatalf("actions = %v, want %v", got.Endpoints[0].Actions, want)
	}
}

func TestCapabilityMergeNormalizesDuplicatesWithinOneFragment(t *testing.T) {
	registry := &Registry{}
	registry.Register(staticPattern{name: "duplicated", caps: capir.EntityCapabilities{
		Entity: "Quote",
		Endpoints: []capir.EndpointCap{{
			Resource: "Quote", Style: "rest_resource", Path: "quotes", Parameter: "quote",
			Actions: []string{"get", "get", "update"},
		}},
		Pages: []capir.PageCap{{
			Kind: "form", Entity: "Quote", Label: "报价", Path: "/quotes/edit", API: "quotes",
			FormFields: []string{"number", "number", "customer"},
		}},
	}})

	got, _, err := registry.ExpandEntity(HostEntity{Name: "Quote"}, []PatternRef{{Name: "duplicated"}})
	if err != nil {
		t.Fatal(err)
	}
	if !equalStrings(got.Endpoints[0].Actions, []string{"get", "update"}) {
		t.Fatalf("actions were not normalized: %v", got.Endpoints[0].Actions)
	}
	if !equalStrings(got.Pages[0].FormFields, []string{"number", "customer"}) {
		t.Fatalf("form fields were not normalized: %v", got.Pages[0].FormFields)
	}
}

func TestCapabilityMergeUnionsPageFields(t *testing.T) {
	registry := &Registry{}
	registry.Register(staticPattern{name: "base", caps: capir.EntityCapabilities{
		Entity: "Quote",
		Pages: []capir.PageCap{{
			Kind: "form", Entity: "Quote", Label: "报价", Path: "/quotes/edit", API: "quotes",
			FormFields: []string{"number", "customer"},
		}},
	}})
	registry.Register(staticPattern{name: "extra", caps: capir.EntityCapabilities{
		Entity: "Quote",
		Pages: []capir.PageCap{{
			Kind: "form", Entity: "Quote", Label: "报价", Path: "/quotes/edit", API: "quotes",
			FormFields: []string{"customer", "note"},
		}},
	}})

	got, _, err := registry.ExpandEntity(HostEntity{Name: "Quote"}, []PatternRef{{Name: "base"}, {Name: "extra"}})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"number", "customer", "note"}
	if len(got.Pages) != 1 || !equalStrings(got.Pages[0].FormFields, want) {
		t.Fatalf("form fields = %v, want %v", got.Pages[0].FormFields, want)
	}
}

func TestCapabilityMergeDeduplicatesEqualClaims(t *testing.T) {
	api := capir.APICap{Name: "quotes", Entity: "Quote", Base: "/quotes"}
	menu := capir.MenuCap{Title: "报价", Path: "/quotes", Icon: "entity"}
	relation := capir.EntityRelation{Name: "lines", Kind: "collection", Target: "QuoteLine", Strength: "master_detail"}
	caps := capir.EntityCapabilities{
		Entity: "Quote", APIs: []capir.APICap{api}, Menus: []capir.MenuCap{menu},
		Relations: []capir.EntityRelation{relation},
	}
	registry := &Registry{}
	registry.Register(staticPattern{name: "one", caps: caps})
	registry.Register(staticPattern{name: "two", caps: caps})

	got, _, err := registry.ExpandEntity(HostEntity{Name: "Quote"}, []PatternRef{{Name: "one"}, {Name: "two"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.APIs) != 1 || len(got.Menus) != 1 || len(got.Relations) != 1 {
		t.Fatalf("equal claims were not deduplicated: %+v", got)
	}
}

func TestCapabilityMergeRejectsConflictingClaims(t *testing.T) {
	tests := []struct {
		name string
		a    capir.EntityCapabilities
		b    capir.EntityCapabilities
		key  string
	}{
		{
			name: "endpoint shape",
			a: capir.EntityCapabilities{Entity: "Quote", Endpoints: []capir.EndpointCap{{
				Resource: "Quote", Style: "rest_resource", Path: "quotes", Parameter: "quote",
			}}},
			b: capir.EntityCapabilities{Entity: "Quote", Endpoints: []capir.EndpointCap{{
				Resource: "Quote", Style: "rpc", Path: "quotes", Parameter: "id",
			}}},
			key: "endpoints[Quote|quotes]",
		},
		{
			name: "API",
			a:    capir.EntityCapabilities{Entity: "Quote", APIs: []capir.APICap{{Name: "quotes", Entity: "Quote", Base: "/quotes"}}},
			b:    capir.EntityCapabilities{Entity: "Quote", APIs: []capir.APICap{{Name: "quotes", Entity: "Quote", Base: "/v2/quotes"}}},
			key:  "apis[quotes]",
		},
		{
			name: "menu",
			a:    capir.EntityCapabilities{Entity: "Quote", Menus: []capir.MenuCap{{Title: "报价", Path: "/quotes", Icon: "entity"}}},
			b:    capir.EntityCapabilities{Entity: "Quote", Menus: []capir.MenuCap{{Title: "报价单", Path: "/quotes", Icon: "file"}}},
			key:  "menus[/quotes]",
		},
		{
			name: "page shape",
			a:    capir.EntityCapabilities{Entity: "Quote", Pages: []capir.PageCap{{Kind: "list", Entity: "Quote", Label: "报价", Path: "/quotes", API: "quotes"}}},
			b:    capir.EntityCapabilities{Entity: "Quote", Pages: []capir.PageCap{{Kind: "form", Entity: "Quote", Label: "报价", Path: "/quotes", API: "quotes"}}},
			key:  "pages[/quotes]",
		},
		{
			name: "relation",
			a:    capir.EntityCapabilities{Entity: "Quote", Relations: []capir.EntityRelation{{Name: "lines", Kind: "collection", Target: "QuoteLine", Strength: "master_detail"}}},
			b:    capir.EntityCapabilities{Entity: "Quote", Relations: []capir.EntityRelation{{Name: "lines", Kind: "collection", Target: "DraftLine", Strength: "master_detail"}}},
			key:  "relations[lines|collection]",
		},
		{
			name: "lookup metadata",
			a:    capir.EntityCapabilities{Entity: "Quote", CatalogRole: "lookup_catalog", DisplayField: "name", SortField: "sort_order"},
			b:    capir.EntityCapabilities{Entity: "Quote", CatalogRole: "lookup_catalog", DisplayField: "title", SortField: "sort_order"},
			key:  "lookup_metadata",
		},
		{
			name: "lookup boolean zero value",
			a:    capir.EntityCapabilities{Entity: "Quote", CatalogRole: "lookup_catalog", DisplayField: "name", AllowInactive: false},
			b:    capir.EntityCapabilities{Entity: "Quote", CatalogRole: "lookup_catalog", DisplayField: "name", AllowInactive: true},
			key:  "lookup_metadata",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			registry := &Registry{}
			registry.Register(staticPattern{name: "one", caps: tc.a})
			registry.Register(staticPattern{name: "two", caps: tc.b})
			_, _, err := registry.ExpandEntity(HostEntity{Name: "Quote"}, []PatternRef{{Name: "one"}, {Name: "two"}})
			if err == nil || !strings.Contains(err.Error(), "PAT-CONFLICT-001") || !strings.Contains(err.Error(), tc.key) {
				t.Fatalf("expected conflict for %s, got %v", tc.key, err)
			}
			if !strings.Contains(err.Error(), `pattern "one"`) || !strings.Contains(err.Error(), `pattern "two"`) {
				t.Fatalf("conflict does not identify both origins: %v", err)
			}
		})
	}
}

func TestCapabilityMergeRejectsInvalidFragment(t *testing.T) {
	tests := []struct {
		name string
		caps capir.EntityCapabilities
		code string
	}{
		{
			name: "empty fragment entity",
			caps: capir.EntityCapabilities{},
			code: "PAT-INV-001",
		},
		{
			name: "wrong fragment entity",
			caps: capir.EntityCapabilities{Entity: "Customer"},
			code: "PAT-CONFLICT-001",
		},
		{
			name: "wrong nested entity",
			caps: capir.EntityCapabilities{
				Entity: "Quote",
				APIs:   []capir.APICap{{Name: "customers", Entity: "Customer", Base: "/customers"}},
			},
			code: "PAT-INV-001",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			registry := &Registry{}
			registry.Register(staticPattern{name: "bad", caps: tc.caps})
			_, _, err := registry.ExpandEntity(HostEntity{Name: "Quote"}, []PatternRef{{Name: "bad"}})
			if err == nil || !strings.Contains(err.Error(), tc.code) {
				t.Fatalf("expected %s, got %v", tc.code, err)
			}
		})
	}
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

type requiringPattern struct {
	staticPattern
	requires []string
}

func (p requiringPattern) Requires() []string { return p.requires }

func TestExpandEntityRejectsMissingRequires(t *testing.T) {
	dep := requiringPattern{
		staticPattern: staticPattern{name: "needsLifecycle", caps: capir.EntityCapabilities{Entity: "Thing"}},
		requires:      []string{"lifecycle"},
	}
	registry := &Registry{}
	registry.Register(dep)
	registry.Register(staticPattern{name: "lifecycle", caps: capir.EntityCapabilities{Entity: "Thing"}})

	host := HostEntityFrom("Thing", "Thing", nil, nil, nil)

	// Missing prerequisite pattern -> PAT-004 before any merge.
	if _, _, err := registry.ExpandEntity(host, []PatternRef{{Name: "needsLifecycle"}}); err == nil ||
		!strings.Contains(err.Error(), "PAT-004") || !strings.Contains(err.Error(), "lifecycle") {
		t.Fatalf("expected PAT-004 naming lifecycle, got %v", err)
	}

	// Satisfied when declared together -> no error.
	if _, _, err := registry.ExpandEntity(host, []PatternRef{{Name: "needsLifecycle"}, {Name: "lifecycle"}}); err != nil {
		t.Fatalf("expected no error when requires satisfied, got %v", err)
	}
}

func TestApprovalFreezesUpdateViaInteraction(t *testing.T) {
	host := HostEntity{
		Name: "Quote",
		Fields: []HostField{
			{Name: "state", Type: "enum", Values: []string{"draft", "pending_approval", "approved"}},
			{Name: "name", Type: "string"},
		},
	}
	lifecycleParams := map[string]any{
		"field":   "state",
		"states":  []any{"draft", "pending_approval", "approved"},
		"initial": "draft",
		"transitions": []any{
			map[string]any{"from": "draft", "to": "pending_approval", "action": "submit"},
			map[string]any{"from": "pending_approval", "to": "approved", "action": "approve"},
			map[string]any{"from": "approved", "to": "draft", "action": "reopen"},
		},
	}
	approvalParams := map[string]any{
		"when":             "grand_total > 50000",
		"approver":         map[string]any{"kind": "role", "role": "sales_manager"},
		"freeze_on_submit": true,
	}
	caps, _, err := DefaultRegistry().ExpandEntity(host, []PatternRef{
		{Name: "crud"},
		{Name: "lifecycle", Params: lifecycleParams},
		{Name: "approval", Params: approvalParams},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var guard *capir.ActionGuard
	for i := range caps.Endpoints {
		for j := range caps.Endpoints[i].Guards {
			g := caps.Endpoints[i].Guards[j]
			if g.Action == "update" {
				guard = &g
			}
		}
	}
	if guard == nil {
		t.Fatalf("expected approval to attach a guard on update")
	}
	// The expression must be derived from lifecycle params, not hardcoded.
	if guard.Expression != "state != 'pending_approval'" {
		t.Fatalf("guard expression = %q, want %q", guard.Expression, "state != 'pending_approval'")
	}
	if guard.Source == nil || guard.Source.Pattern != "approval" {
		t.Fatalf("guard must credit approval as contributor, got %v", guard.Source)
	}
	hasUpdate := false
	for _, a := range caps.Endpoints[0].Actions {
		if a == "update" {
			hasUpdate = true
			break
		}
	}
	if !hasUpdate {
		t.Fatalf("update must remain in the vocabulary (monotonic); got %v", caps.Endpoints[0].Actions)
	}

	// approval interaction targeting a missing action must error (PAT-INV-002).
	if _, _, err := DefaultRegistry().ExpandEntity(host, []PatternRef{
		{Name: "lifecycle", Params: lifecycleParams},
		{Name: "approval", Params: approvalParams},
	}); err == nil {
		t.Fatalf("expected error when approval interaction targets missing action")
	}
}

func TestApprovalRequiresCoreParams(t *testing.T) {
	host := HostEntity{
		Name: "Quote",
		Fields: []HostField{
			{Name: "state", Type: "enum", Values: []string{"draft", "pending_approval", "approved"}},
		},
	}
	lifecycleParams := map[string]any{
		"field":   "state",
		"states":  []any{"draft", "pending_approval", "approved"},
		"initial": "draft",
		"transitions": []any{
			map[string]any{"from": "draft", "to": "pending_approval", "action": "submit"},
		},
	}

	// Bare approval (no params) must be rejected with PAT-002.
	if _, _, err := DefaultRegistry().ExpandEntity(host, []PatternRef{
		{Name: "crud"},
		{Name: "lifecycle", Params: lifecycleParams},
		{Name: "approval"},
	}); err == nil || !strings.Contains(err.Error(), "PAT-002") {
		t.Fatalf("expected PAT-002 for missing approval params, got %v", err)
	}

	// on_approve must correspond to an existing lifecycle transition action.
	if _, _, err := DefaultRegistry().ExpandEntity(host, []PatternRef{
		{Name: "crud"},
		{Name: "lifecycle", Params: lifecycleParams},
		{Name: "approval", Params: map[string]any{
			"when": "true", "approver": map[string]any{"kind": "role", "role": "sales_manager"}, "freeze_on_submit": true,
			"on_approve": "confirm",
		}},
	}); err == nil || !strings.Contains(err.Error(), "PAT-002") {
		t.Fatalf("expected PAT-002 for unresolvable on_approve, got %v", err)
	}
}

func TestApprovalFreezeSwitchIsHonored(t *testing.T) {
	host := HostEntity{
		Name: "Quote",
		Fields: []HostField{
			{Name: "status", Type: "enum", Values: []string{"open", "in_review", "closed"}},
		},
	}
	lifecycleParams := map[string]any{
		"field":   "status",
		"states":  []any{"open", "in_review", "closed"},
		"initial": "open",
		"transitions": []any{
			map[string]any{"from": "open", "to": "in_review", "action": "submit"},
			map[string]any{"from": "in_review", "to": "closed", "action": "approve"},
		},
	}
	countGuards := func(refs []PatternRef) int {
		caps, _, err := DefaultRegistry().ExpandEntity(host, refs)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		n := 0
		for i := range caps.Endpoints {
			n += len(caps.Endpoints[i].Guards)
		}
		return n
	}

	// freeze_on_submit: false -> approval claims no freeze at all.
	if n := countGuards([]PatternRef{
		{Name: "crud"},
		{Name: "lifecycle", Params: lifecycleParams},
		{Name: "approval", Params: map[string]any{
			"when": "true", "approver": map[string]any{"kind": "role", "role": "sales_manager"}, "freeze_on_submit": false,
		}},
	}); n != 0 {
		t.Fatalf("freeze_on_submit=false must not attach guards, got %d", n)
	}

	// freeze_on_submit: true with a non-default field name and an explicit
	// pending_state -> guard must be derived from lifecycle params.
	caps, _, err := DefaultRegistry().ExpandEntity(host, []PatternRef{
		{Name: "crud"},
		{Name: "lifecycle", Params: lifecycleParams},
		{Name: "approval", Params: map[string]any{
			"when": "true", "approver": map[string]any{"kind": "role", "role": "sales_manager"}, "freeze_on_submit": true,
			"pending_state": "in_review",
		}},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var expr string
	for i := range caps.Endpoints {
		for _, g := range caps.Endpoints[i].Guards {
			if g.Action == "update" {
				expr = g.Expression
			}
		}
	}
	if expr != "status != 'in_review'" {
		t.Fatalf("guard expression = %q, want %q", expr, "status != 'in_review'")
	}
}

type replaceIfPattern struct {
	staticPattern
	rule PatternInteraction
}

func (p replaceIfPattern) Interactions(ExpandContext) ([]PatternInteraction, error) {
	return []PatternInteraction{p.rule}, nil
}

func TestReplaceIfIsGatedUntilRealUseCases(t *testing.T) {
	dep := replaceIfPattern{
		staticPattern: staticPattern{name: "freezer", caps: capir.EntityCapabilities{Entity: "Thing"}},
		rule: PatternInteraction{
			ID:    "freezer.replace",
			On:    InteractionTarget{Capability: "endpoint", Action: "update"},
			Kind:  "replace_if",
			Guard: capir.ActionGuard{Action: "update", Expression: "false"},
		},
	}
	registry := &Registry{}
	registry.Register(dep)
	host := HostEntityFrom("Thing", "Thing", nil, nil, nil)
	if _, _, err := registry.ExpandEntity(host, []PatternRef{{Name: "freezer"}}); err == nil ||
		!strings.Contains(err.Error(), "replace_if") {
		t.Fatalf("expected replace_if to be reserved, got %v", err)
	}
}
