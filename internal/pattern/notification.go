package pattern

import (
	"fmt"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

// NotificationPattern declares subscription slots and event-notification rules on the host entity.
// It does NOT grant visibility — watching or receiving notifications is orthogonal to access control.
type NotificationPattern struct{}

func (NotificationPattern) Name() string { return "notification" }

type notificationConfig struct {
	Watch          bool               `yaml:"watch" json:"watch"`
	Events         []string           `yaml:"events" json:"events"`
	AutoSubscribe  []string           `yaml:"auto_subscribe" json:"auto_subscribe"`
	Rules          []notificationRule `yaml:"rules" json:"rules"`
	RecipientSourc string             `yaml:"recipient_sources" json:"recipient_sources"`
}

type notificationRule struct {
	Event      string   `yaml:"event" json:"event"`
	When       string   `yaml:"when,omitempty" json:"when,omitempty"`
	Recipients []string `yaml:"recipients" json:"recipients"`
}

// Valid event vocabulary shared with audit-log
var validEvents = map[string]bool{
	"create":       true,
	"update":       true,
	"delete":       true,
	"state_change": true,
}

func (NotificationPattern) Requires() []string {
	return nil // notification has no strict prerequisite patterns
}

func (p NotificationPattern) Expand(ctx ExpandContext) (capir.EntityCapabilities, error) {
	cfg := notificationConfig{}
	if err := decodeParams("notification", ctx.Params, &cfg); err != nil {
		return capir.EntityCapabilities{}, err
	}

	// Defaults — only apply if no events were specified in params.
	if len(cfg.Events) == 0 {
		cfg.Events = []string{"create", "update"}
	}

	// Validate events and check state_change requires lifecycle
	hasStateChange := false
	for _, e := range cfg.Events {
		if !validEvents[e] {
			return capir.EntityCapabilities{}, diagnostic.Failf("PAT-002",
				"notification: event %q not in closed vocabulary %v",
				e, []string{"create", "update", "delete", "state_change"})
		}
		if e == "state_change" {
			hasStateChange = true
		}
	}

	if hasStateChange {
		hasLifecycle := false
		for _, ref := range ctx.Patterns {
			if ref.Name == "lifecycle" {
				hasLifecycle = true
				break
			}
		}
		if !hasLifecycle {
			return capir.EntityCapabilities{}, diagnostic.Failf("PAT-003",
				"notification: state_change event requires lifecycle pattern on host")
		}
	}

	// Validate auto_subscribe sources
	for _, src := range cfg.AutoSubscribe {
		switch src {
		case "creator", "owner", "assignee":
			// valid
		default:
			return capir.EntityCapabilities{}, diagnostic.Failf("PAT-002",
				"notification: auto_subscribe source %q invalid (allowed: creator, owner, assignee)",
				src)
		}
	}

	// If owner in auto_subscribe, require ownership pattern
	if hasSource(cfg.AutoSubscribe, "owner") {
		if !hasPattern(ctx, "ownership") {
			return capir.EntityCapabilities{}, diagnostic.Failf("PAT-003",
				"notification: auto_subscribe owner requires ownership on host")
		}
	}

	// If assignee in auto_subscribe, require assignment pattern
	if hasSource(cfg.AutoSubscribe, "assignee") {
		if !hasPattern(ctx, "assignment") {
			return capir.EntityCapabilities{}, diagnostic.Failf("PAT-003",
				"notification: auto_subscribe assignee requires assignment on host")
		}
	}

	// Validate rules
	for i, rule := range cfg.Rules {
		if rule.Event == "" {
			return capir.EntityCapabilities{}, diagnostic.Failf("PAT-002",
				"notification: rules[%d] requires event", i)
		}
		if len(rule.Recipients) == 0 {
			return capir.EntityCapabilities{}, diagnostic.Failf("PAT-002",
				"notification: rules[%d] requires non-empty recipients", i)
		}
		if !validEvents[rule.Event] {
			return capir.EntityCapabilities{}, diagnostic.Failf("PAT-003",
				"notification: rules[%d] event %q not in events list", i, rule.Event)
		}

		for _, recipient := range rule.Recipients {
			if strings.HasPrefix(recipient, "role:") ||
				strings.HasPrefix(recipient, "stakeholder:") ||
				strings.HasPrefix(recipient, "field:") {
				// These are advanced sources — validated at runtime or by other patterns
			} else if recipient != "watchers" &&
				recipient != "creator" &&
				recipient != "owner" &&
				recipient != "assignee" {
				return capir.EntityCapabilities{}, diagnostic.Failf("PAT-002",
					"notification: rules[%d] recipients source %q not recognized", i, recipient)
			}
		}
	}

	// PAT-005: the same (event, when, recipients) tuple declared twice. The
	// tuple is compared as declared — recipient order is part of the
	// declaration, so reordering produces a different rule.
	seenRules := make(map[string]bool, len(cfg.Rules))
	for i, rule := range cfg.Rules {
		key := rule.Event + "\x00" + rule.When + "\x00" + strings.Join(rule.Recipients, "\x00")
		if seenRules[key] {
			return capir.EntityCapabilities{}, patternDiagnostic("notification", ctx.Entity.Name, "PAT-005",
				fmt.Sprintf("notification: rules[%d] duplicates an earlier (event, when, recipients) tuple", i))
		}
		seenRules[key] = true
	}

	caps := capir.EntityCapabilities{
		Entity:   ctx.Entity.Name,
		Patterns: []string{"notification"},
		Notification: &capir.NotificationCapabilities{
			BroadcastMode: "scoped", // safe default: only visible records trigger
			DedupMode:     "event+user",
		},
	}

	hasRoleBroadcast := false
	for _, rule := range cfg.Rules {
		for _, r := range rule.Recipients {
			if strings.HasPrefix(r, "role:") {
				hasRoleBroadcast = true
				break
			}
		}
		if hasRoleBroadcast {
			break
		}
	}

	if cfg.Watch {
		caps.Notification.Watch = true
		caps.Notification.Events = cfg.Events
	}

	if len(cfg.AutoSubscribe) > 0 {
		caps.Notification.AutoSubscribe = cfg.AutoSubscribe
	}

	if len(cfg.Rules) > 0 {
		caps.Notification.Rules = make([]capir.NotificationRule, len(cfg.Rules))
		for i, rule := range cfg.Rules {
			caps.Notification.Rules[i] = capir.NotificationRule{
				Event:      rule.Event,
				When:       rule.When,
				Recipients: rule.Recipients,
			}
		}

		if hasRoleBroadcast {
			// When role: recipients detected, broadcast_mode stays "scoped" (safe)
			// rather than the default. The Target enforces data visibility on delivery.
			caps.Notification.BroadcastMode = "scoped"
		}
	}

	return caps, nil
}

func hasSource(sources []string, source string) bool {
	for _, s := range sources {
		if s == source {
			return true
		}
	}
	return false
}

func hasPattern(ctx ExpandContext, patternName string) bool {
	for _, ref := range ctx.Patterns {
		if ref.Name == patternName {
			return true
		}
	}
	return false
}
