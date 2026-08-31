package pattern

import (
	"reflect"
	"testing"
)

func TestLifecycleBasicExpansion(t *testing.T) {
	p := LifecyclePattern{}
	ctx := ExpandContext{
		Entity: HostEntity{
			Name: "Order",
			Fields: []HostField{
				{Name: "state", Type: "enum", Values: []string{"draft", "approved", "rejected"}},
			},
		},
		Params: map[string]any{
			"field":      "state",
			"states":     []string{"draft", "approved", "rejected"},
			"initial":    "draft",
			"transitions": []map[string]any{
				{"from": "draft", "to": "approved", "action": "approve"},
				{"from": "draft", "to": "rejected", "action": "reject"},
			},
		},
	}
	caps, err := p.Expand(ctx)
	if err != nil {
		t.Fatalf("Expand() unexpected error: %v", err)
	}
	if caps.Lifecycle == nil {
		t.Fatal("Lifecycle is nil")
	}
	if caps.Lifecycle.Field != "state" {
		t.Errorf("Lifecycle.Field = %q, want %q", caps.Lifecycle.Field, "state")
	}
	if !reflect.DeepEqual(caps.Lifecycle.States, []string{"draft", "approved", "rejected"}) {
		t.Errorf("Lifecycle.States = %v, want %v", caps.Lifecycle.States, []string{"draft", "approved", "rejected"})
	}
	if caps.Lifecycle.TerminalState {
		t.Error("Lifecycle.TerminalState = true, want false (no terminal param)")
	}
}

func TestLifecycleTerminalStates(t *testing.T) {
	p := LifecyclePattern{}
	ctx := ExpandContext{
		Entity: HostEntity{
			Name: "Order",
			Fields: []HostField{
				{Name: "state", Type: "enum", Values: []string{"draft", "approved", "rejected"}},
			},
		},
		Params: map[string]any{
			"field":      "state",
			"states":     []string{"draft", "approved", "rejected"},
			"initial":    "draft",
			"transitions": []map[string]any{
				{"from": "draft", "to": "approved", "action": "approve"},
				{"from": "draft", "to": "rejected", "action": "reject"},
			},
			"terminal": []string{"approved", "rejected"},
		},
	}
	caps, err := p.Expand(ctx)
	if err != nil {
		t.Fatalf("Expand() unexpected error: %v", err)
	}
	if caps.Lifecycle == nil {
		t.Fatal("Lifecycle is nil")
	}
	if !caps.Lifecycle.TerminalState {
		t.Error("Lifecycle.TerminalState = false, want true")
	}
	expectedTerminal := []string{"approved", "rejected"}
	if !reflect.DeepEqual(caps.Lifecycle.TerminalStates, expectedTerminal) {
		t.Errorf("Lifecycle.TerminalStates = %v, want %v", caps.Lifecycle.TerminalStates, expectedTerminal)
	}
}

func TestLifecycleNoTerminal(t *testing.T) {
	p := LifecyclePattern{}
	ctx := ExpandContext{
		Entity: HostEntity{
			Name: "Order",
			Fields: []HostField{
				{Name: "state", Type: "enum", Values: []string{"draft", "approved"}},
			},
		},
		Params: map[string]any{
			"field":      "state",
			"states":     []string{"draft", "approved"},
			"initial":    "draft",
			"transitions": []map[string]any{
				{"from": "draft", "to": "approved", "action": "approve"},
			},
		},
	}
	caps, err := p.Expand(ctx)
	if err != nil {
		t.Fatalf("Expand() unexpected error: %v", err)
	}
	if caps.Lifecycle == nil {
		t.Fatal("Lifecycle is nil")
	}
	if caps.Lifecycle.TerminalState {
		t.Error("Lifecycle.TerminalState = true, want false (no terminal param)")
	}
	if len(caps.Lifecycle.TerminalStates) != 0 {
		t.Errorf("Lifecycle.TerminalStates = %v, want empty", caps.Lifecycle.TerminalStates)
	}
}

func TestLifecycleFieldRulesProjection(t *testing.T) {
	p := LifecyclePattern{}
	ctx := ExpandContext{
		Entity: HostEntity{
			Name: "Order",
			Fields: []HostField{
				{Name: "state", Type: "enum", Values: []string{"draft", "approved"}},
			},
		},
		Params: map[string]any{
			"field":      "state",
			"states":     []string{"draft", "approved"},
			"initial":    "draft",
			"transitions": []map[string]any{
				{"from": "draft", "to": "approved", "action": "approve"},
			},
			"field_rules": map[string]any{
				"draft": map[string][]string{
					"editable": {"title", "amount"},
					"required": {"title"},
				},
				"approved": map[string][]string{
					"editable": []string{},
					"required": {"title", "amount"},
				},
			},
		},
	}
	caps, err := p.Expand(ctx)
	if err != nil {
		t.Fatalf("Expand() unexpected error: %v", err)
	}
	if caps.Lifecycle == nil {
		t.Fatal("Lifecycle is nil")
	}
	if caps.Lifecycle.FieldRules == nil {
		t.Fatal("Lifecycle.FieldRules is nil")
	}
	draftRules, ok := caps.Lifecycle.FieldRules["draft"]
	if !ok {
		t.Fatal("FieldRules missing key 'draft'")
	}
	expectedEditable := []string{"title", "amount"}
	expectedRequired := []string{"title"}
	if !reflect.DeepEqual(draftRules.Editable, expectedEditable) {
		t.Errorf("FieldRules['draft'].Editable = %v, want %v", draftRules.Editable, expectedEditable)
	}
	if !reflect.DeepEqual(draftRules.Required, expectedRequired) {
		t.Errorf("FieldRules['draft'].Required = %v, want %v", draftRules.Required, expectedRequired)
	}
	approvedRules, ok := caps.Lifecycle.FieldRules["approved"]
	if !ok {
		t.Fatal("FieldRules missing key 'approved'")
	}
	expectedApprovedRequired := []string{"title", "amount"}
	if !reflect.DeepEqual(approvedRules.Editable, []string{}) {
		t.Errorf("FieldRules['approved'].Editable = %v, want empty", approvedRules.Editable)
	}
	if !reflect.DeepEqual(approvedRules.Required, expectedApprovedRequired) {
		t.Errorf("FieldRules['approved'].Required = %v, want %v", approvedRules.Required, expectedApprovedRequired)
	}
}

func TestLifecycleTerminalAndFieldRulesCombined(t *testing.T) {
	p := LifecyclePattern{}
	ctx := ExpandContext{
		Entity: HostEntity{
			Name: "Invoice",
			Fields: []HostField{
				{Name: "state", Type: "enum", Values: []string{"pending", "paid", "cancelled"}},
			},
		},
		Params: map[string]any{
			"field":      "state",
			"states":     []string{"pending", "paid", "cancelled"},
			"initial":    "pending",
			"transitions": []map[string]any{
				{"from": "pending", "to": "paid", "action": "pay"},
				{"from": "pending", "to": "cancelled", "action": "cancel"},
			},
			"terminal": []string{"paid", "cancelled"},
			"field_rules": map[string]any{
				"pending": map[string][]string{
					"editable": {"amount", "vendor"},
					"required": {"amount"},
				},
				"paid": map[string][]string{
					"editable": []string{},
					"required": {"amount", "vendor", "payment_date"},
				},
			},
		},
	}
	caps, err := p.Expand(ctx)
	if err != nil {
		t.Fatalf("Expand() unexpected error: %v", err)
	}
	if caps.Lifecycle == nil {
		t.Fatal("Lifecycle is nil")
	}
	// Terminal states should be set
	if !caps.Lifecycle.TerminalState {
		t.Error("TerminalState = false, want true")
	}
	expectedTerminal := []string{"paid", "cancelled"}
	if !reflect.DeepEqual(caps.Lifecycle.TerminalStates, expectedTerminal) {
		t.Errorf("TerminalStates = %v, want %v", caps.Lifecycle.TerminalStates, expectedTerminal)
	}
	// Field rules should be projected
	if caps.Lifecycle.FieldRules == nil {
		t.Fatal("FieldRules is nil")
	}
	paidRules := caps.Lifecycle.FieldRules["paid"]
	if len(paidRules.Editable) != 0 {
		t.Errorf("FieldRules['paid'].Editable = %v, want empty (terminal state denies updates)", paidRules.Editable)
	}
}
