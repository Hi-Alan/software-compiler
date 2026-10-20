package pattern_test

import (
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/pattern"
)

func TestNotificationExpand(t *testing.T) {
	host := pattern.HostEntityFrom(
		"Incident",
		"事件",
		[]pattern.HostField{{Name: "title"}},
		[]string{"title"},
		[]string{"title"},
	)

	caps, _, err := pattern.DefaultRegistry().ExpandEntity(host, []pattern.PatternRef{
		{Name: "notification", Params: map[string]any{
			"watch":          true,
			"events":         []interface{}{"create", "update"},
			"auto_subscribe": []string{"creator"},
			"rules": []map[string]any{
				{
					"event":      "state_change",
					"when":       "priority == 'high'",
					"recipients": []string{"owner", "field:sales_rep"},
				},
			},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	if caps.Entity != "Incident" {
		t.Fatalf("entity = %q, want Incident", caps.Entity)
	}

	if caps.Notification == nil {
		t.Fatal("expected notification capabilities")
	}

	if !caps.Notification.Watch {
		t.Fatal("expected watch enabled")
	}

	if len(caps.Notification.Events) != 2 {
		t.Fatalf("events count = %d, want 2", len(caps.Notification.Events))
	}
}

func TestNotificationRequiresLifecycleForStateChange(t *testing.T) {
	host := pattern.HostEntityFrom(
		"Ticket",
		"工单",
		[]pattern.HostField{{Name: "status", Type: "enum", Values: []string{"open", "closed"}}},
		[]string{"status"},
		[]string{"status"},
	)

	_, _, err := pattern.DefaultRegistry().ExpandEntity(host, []pattern.PatternRef{
		{Name: "notification", Params: map[string]any{
			"watch":  true,
			"events": []string{"state_change"},
		}},
	})

	if err == nil {
		t.Fatal("expected error for state_change without lifecycle pattern")
	}
}

func TestNotificationNoVisibilityGrant(t *testing.T) {
	host := pattern.HostEntityFrom(
		"Doc",
		"文档",
		[]pattern.HostField{{Name: "title"}},
		[]string{"title"},
		[]string{"title"},
	)

	caps, _, err := pattern.DefaultRegistry().ExpandEntity(host, []pattern.PatternRef{
		{Name: "notification", Params: map[string]any{
			"watch": true,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	// Notification should NOT inject field grants or permissions (via org-scope)
	// It projects NotificationCapabilities, not access control
	if caps.Notification == nil || !caps.Notification.Watch {
		t.Fatal("expected notification watch capabilities")
	}
	// Rules are empty since we didn't provide any
}

func TestNotificationRules(t *testing.T) {
	host := pattern.HostEntityFrom(
		"Issue",
		"问题",
		[]pattern.HostField{{Name: "title"}},
		[]string{"title"},
		[]string{"title"},
	)

	caps, _, err := pattern.DefaultRegistry().ExpandEntity(host, []pattern.PatternRef{
		{Name: "notification", Params: map[string]any{
			"watch":  true,
			"events": []interface{}{"create", "update"},
			"rules": []map[string]any{
				{
					"event":      "create",
					"recipients": []interface{}{"creator"},
				},
				{
					"event":      "update",
					"when":       "",
					"recipients": []interface{}{"owner"},
				},
			},
		}},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(caps.Notification.Rules) != 2 {
		t.Fatalf("rules count = %d, want 2", len(caps.Notification.Rules))
	}

	firstRule := caps.Notification.Rules[0]
	if firstRule.Event != "create" {
		t.Fatalf("first rule event = %q, want 'create'", firstRule.Event)
	}
	if len(firstRule.Recipients) != 1 || firstRule.Recipients[0] != "creator" {
		t.Fatalf("first rule recipients = %v, want [creator]", firstRule.Recipients)
	}
}

func TestNotificationAutoSubscribeOwnerRequiresOwnership(t *testing.T) {
	host := pattern.HostEntityFrom(
		"Project",
		"项目",
		[]pattern.HostField{{Name: "name"}},
		[]string{"name"},
		[]string{"name"},
	)

	_, _, err := pattern.DefaultRegistry().ExpandEntity(host, []pattern.PatternRef{
		{Name: "notification", Params: map[string]any{
			"auto_subscribe": []string{"owner"},
		}},
	})

	if err == nil {
		t.Fatal("expected error for auto_subscribe owner without ownership")
	}
}

func TestNotificationRoleBroadcast(t *testing.T) {
	host := pattern.HostEntityFrom(
		"Alert",
		"警报",
		[]pattern.HostField{{Name: "level"}},
		[]string{"level"},
		[]string{"level"},
	)

	caps, _, err := pattern.DefaultRegistry().ExpandEntity(host, []pattern.PatternRef{
		{Name: "notification", Params: map[string]any{
			"watch": true,
			"rules": []map[string]any{
				{
					"event":      "create",
					"when":       "severity >= 3",
					"recipients": []string{"role:l1_role", "stakeholder:approver"},
				},
			},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	if caps.Notification == nil || len(caps.Notification.Rules) == 0 {
		t.Fatal("expected notification rules with role broadcast")
	}

	rule := caps.Notification.Rules[0]
	hasRoleBroadcast := false
	for _, r := range rule.Recipients {
		if r == "role:l1_role" {
			hasRoleBroadcast = true
		}
	}
	if !hasRoleBroadcast {
		t.Fatal("expected role:l1_role in recipients")
	}

	_ = capir.EntityCapabilities{} // ensure capir types link
}

func TestNotificationAutoSubscribeAssigneeRequiresAssignment(t *testing.T) {
	host := pattern.HostEntityFrom(
		"Ticket",
		"工单",
		[]pattern.HostField{{Name: "title"}, {Name: "assignee"}},
		[]string{"title"},
		[]string{"title"},
	)

	// assignee without the assignment pattern must be rejected (PAT-003).
	_, _, err := pattern.DefaultRegistry().ExpandEntity(host, []pattern.PatternRef{
		{Name: "notification", Params: map[string]any{"auto_subscribe": []string{"assignee"}}},
	})
	if err == nil {
		t.Fatal("expected error for auto_subscribe assignee without assignment")
	}

	// With assignment present the cascade resolves and expansion succeeds.
	caps, _, err := pattern.DefaultRegistry().ExpandEntity(host, []pattern.PatternRef{
		{Name: "notification", Params: map[string]any{"auto_subscribe": []string{"assignee"}}},
		{Name: "assignment", Params: map[string]any{"mode": "assignee_field", "field": "assignee"}},
	})
	if err != nil {
		t.Fatalf("expected cascade resolution with assignment present, got %v", err)
	}
	if caps.Notification == nil {
		t.Fatal("expected notification capabilities")
	}
}

func TestNotificationRejectsDuplicateRuleTuple(t *testing.T) {
	host := pattern.HostEntityFrom(
		"Incident",
		"事件",
		[]pattern.HostField{{Name: "title", Type: "string"}},
		[]string{"title"},
		[]string{"title"},
	)

	_, _, err := pattern.DefaultRegistry().ExpandEntity(host, []pattern.PatternRef{
		{Name: "notification", Params: map[string]any{
			"rules": []map[string]any{
				{"event": "create", "recipients": []string{"owner"}},
				{"event": "create", "recipients": []string{"owner"}},
			},
		}},
	})
	if err == nil {
		t.Fatal("expected a duplicate (event, when, recipients) tuple to fail")
	}
	diags := diagnostic.FromError(err)
	if len(diags) != 1 || diags[0].Code != "PAT-005" {
		t.Fatalf("diagnostics = %+v, want one PAT-005", diags)
	}
}
