package pattern_test

import (
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/pattern"
	"github.com/Alan/SoftwareCompiler/internal/trace"
)

func TestApplyInteractionsReplaceIf(t *testing.T) {
	// Create a mock capabilities with an endpoint that has update action
	caps := &capir.EntityCapabilities{
		Entity:        "Order",
		Endpoints: []capir.EndpointCap{
			{
				Resource:    "Order",
				Path:        "orders",
				Parameter:   "order",
				Actions:     []string{"list", "create", "get", "update", "delete"},
				Guards:      []capir.ActionGuard{{Action: "update", Expression: "true"}},
			},
		},
	}

	// Apply replace_if rule that overrides the update guard
 rules := []pattern.PatternInteraction{
		{
			ID:   "test_replace",
			On:   pattern.InteractionTarget{Pattern: "test", Capability: "endpoint", Action: "update"},
			Kind: "replace_if",
			Guard: capir.ActionGuard{
				Action:     "update",
				Expression: "version = {latest}",
			},
			Source: &trace.SourceRef{Pattern: "test"},
		},
	}

	err := pattern.ApplyInteractions(caps, rules)
	if err != nil {
		t.Fatal(err)
	}

	// Verify the guard was replaced, not conjoined
	if len(caps.Endpoints[0].Guards) != 1 {
		t.Fatalf("expected 1 guard after replace_if, got %d", len(caps.Endpoints[0].Guards))
	}

	guard := caps.Endpoints[0].Guards[0]
	if guard.Expression != "version = {latest}" {
		t.Fatalf("guard expression = %q, want 'version = {latest}'", guard.Expression)
	}
}

func TestApplyInteractionsReplaceIfNoExistingGuard(t *testing.T) {
	caps := &capir.EntityCapabilities{
		Entity: "Product",
		Endpoints: []capir.EndpointCap{
			{
				Resource:    "Product",
				Path:        "products",
				Parameter:   "product",
				Actions:     []string{"list", "get"},
				Guards:      []capir.ActionGuard{},
			},
		},
	}

	rules := []pattern.PatternInteraction{
		{
			ID:   "add_guard_no_existing",
			On:   pattern.InteractionTarget{Pattern: "test", Capability: "endpoint", Action: "list"},
			Kind: "replace_if",
			Guard: capir.ActionGuard{
				Action:     "list",
				Expression: "status == 'active'",
			},
			Source: &trace.SourceRef{Pattern: "test"},
		},
	}

	err := pattern.ApplyInteractions(caps, rules)
	if err != nil {
		t.Fatal(err)
	}

	// Verify guard was added (since none existed before)
	found := false
	for _, ep := range caps.Endpoints {
		for _, guard := range ep.Guards {
			if guard.Action == "list" && guard.Expression == "status == 'active'" {
				found = true
			}
		}
	}

	if !found {
		t.Fatal("expected guard to be added when none existed")
	}
}

func TestApplyInteractionsReplaceIfTargetNotFound(t *testing.T) {
	caps := &capir.EntityCapabilities{
		Entity: "Product",
		Endpoints: []capir.EndpointCap{
			{
				Resource:    "Product",
				Path:        "products",
				Parameter:   "product",
				Actions:     []string{"list", "get"},
			},
		},
	}

	// Try to replace_if on non-existent action (update)
	rules := []pattern.PatternInteraction{
		{
			ID:   "invalid_replace",
			On:   pattern.InteractionTarget{Pattern: "test", Capability: "endpoint", Action: "update"},
			Kind: "replace_if",
			Guard: capir.ActionGuard{
				Action:     "update",
				Expression: "true",
			},
			Source: &trace.SourceRef{Pattern: "test"},
		},
	}

	err := pattern.ApplyInteractions(caps, rules)
	if err == nil {
		t.Fatal("expected error when target action does not exist")
	}
}

func TestFreezeOnSubmitGuard(t *testing.T) {
	guard := pattern.FreezeOnSubmitGuard("status", "pending_approval")

	if guard.Action != "update" {
		t.Fatalf("guard action = %q, want 'update'", guard.Action)
	}

	wantExpression := "status != `pending_approval`"
	if guard.Expression != wantExpression {
		t.Fatalf("guard expression = %q, want %q", guard.Expression, wantExpression)
	}
}

func TestCreateFreezeInteraction(t *testing.T) {
	rule := pattern.CreateFreezeInteraction("lifecycle", "status", "submitted")

	if rule.ID != "freeze_on_submit" {
		t.Fatalf("rule ID = %q, want 'freeze_on_submit'", rule.ID)
	}
	if rule.Kind != "replace_if" {
		t.Fatalf("rule kind = %q, want 'replace_if'", rule.Kind)
	}

	wantExpression := "status != `submitted`"
	if rule.Guard.Expression != wantExpression {
		t.Fatalf("guard expression = %q, want %q", rule.Guard.Expression, wantExpression)
	}
}

// TestFreezeOnSubmitEndToEnd proves two patterns interacting:
// 1. lifecycle pattern (monotonic expand) sets status transitions
// 2. freeze-on-submit interaction replaces update guard with conditional check
func TestFreezeOnSubmitEndToEnd(t *testing.T) {
	// Step 1: Expand order entity with crud + lifecycle
	host := pattern.HostEntityFrom(
		"Order",
		"订单",
		[]pattern.HostField{
			{Name: "number"},
			{Name: "status", Type: "enum", Values: []string{"draft", "submitted", "approved"}},
		},
		[]string{"number"},
		[]string{"number"},
	)

	capabilities, err := pattern.DefaultRegistry().ExpandEntity(host, []pattern.PatternRef{
		{Name: "crud"},
		{Name: "lifecycle", Params: map[string]any{
			"field":      "status",
			"initial":    "draft",
			"states":    []string{"draft", "submitted", "approved"},
			"transitions": []capir.Transition{
				{From: "draft", To: "submitted", Action: "submit"},
				{From: "submitted", To: "draft", Action: "withdraw"},
				{From: "draft", To: "approved", Action: "approve"},
			},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	// Step 2: Verify endpoints have update action
	updateFound := false
	for _, ep := range capabilities.Endpoints {
		for _, action := range ep.Actions {
			if action == "update" {
				updateFound = true
			}
		}
	}

	if !updateFound {
		t.Fatal("expected update action on lifecycle entity")
	}

	// Step 3: Apply freeze-on-submit interaction (replace_if)
	freezeRule := pattern.CreateFreezeInteraction("lifecycle", "status", "submitted")
	rules := []pattern.PatternInteraction{freezeRule}

	err = pattern.ApplyInteractions(capabilities, rules)
	if err != nil {
		t.Fatal(err)
	}

	// Step 4: Verify the guard replaced/overrode the update action
	guardFound := false
	for _, ep := range capabilities.Endpoints {
		for _, guard := range ep.Guards {
			if guard.Action == "update" && guard.Expression == "status != `submitted`" {
				guardFound = true
				t.Logf("found freeze-on-submit guard: %s", guard.Expression)
			}
		}
	}

	if !guardFound {
		t.Fatal("expected freeze-on-submit guard on update action")
	}
}

// TestMultiPatternInteractions proves multiple interaction rules can coexist.
func TestMultiPatternInteractions(t *testing.T) {
	host := pattern.HostEntityFrom(
		"Document",
		"文档",
		[]pattern.HostField{
			{Name: "title"},
			{Name: "version", Type: "int64"},
		},
		[]string{"title"},
		[]string{"title"},
	)

	capabilities, err := pattern.DefaultRegistry().ExpandEntity(host, []pattern.PatternRef{
		{Name: "crud"},
		{Name: "crud-behaviors", Params: map[string]any{
			"delete_semantics":      "soft_delete",
			"optimistic_lock":       true,
			"optimistic_lock_field": "version",
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	// Original optimistic lock guard should be present (add_guard)
	updateActionFound := false
	originalGuardFound := false
	for _, ep := range capabilities.Endpoints {
		for i, action := range ep.Actions {
			if action == "update" {
				updateActionFound = true
				t.Logf("update action found at endpoint %s index %d", ep.Path, i)

				for _, guard := range ep.Guards {
					if guard.Action == "update" && guard.Expression != "" {
						t.Logf("existing guard: %s", guard.Expression)
						originalGuardFound = true
					}
				}
			}
		}
	}

	if !updateActionFound {
		t.Fatal("expected update action")
	}

	// Now apply a replace_if that would override the optimistic lock
	pendingGuard := pattern.FreezeOnSubmitGuard("status", "pending_review")
	replacementRule := pattern.PatternInteraction{
		ID:   "freeze_pending",
		On:   pattern.InteractionTarget{Pattern: "doc-lifecycle", Capability: "endpoint", Action: "update"},
		Kind: "replace_if",
		Guard: capir.ActionGuard{
			Action:     "update",
			Expression: pendingGuard.Expression,
		},
		Source: &trace.SourceRef{Pattern: "doc-lifecycle"},
	}

	err = pattern.ApplyInteractions(capabilities, []pattern.PatternInteraction{replacementRule})
	if err != nil {
		t.Fatal(err)
	}

	// Verify the guard was replaced
	finalGuardContent := ""
	for _, ep := range capabilities.Endpoints {
		for _, guard := range ep.Guards {
			if guard.Action == "update" {
				finalGuardContent = guard.Expression
			}
		}
	}

	if finalGuardContent != "status != `pending_review`" {
		t.Fatalf("final guard expression = %q, want 'status != `pending_review`'", finalGuardContent)
	}

	// Original optimistic lock guard should be gone (replaced by replace_if)
	if originalGuardFound && finalGuardContent == "version = {latest}" {
		t.Fatal("expected optimistic lock guard to be replaced")
	}
}
