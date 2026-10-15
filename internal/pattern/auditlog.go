package pattern

import (
	"fmt"

	"github.com/Alan/SoftwareCompiler/internal/capir"
)

// AuditLogPattern projects audit-log capabilities onto the host entity.
// Static contract (docs/patterns/audit-log.md; schema-prep C1/C10):
//   - events ⊆ {create, update, delete, state_change, view, restore}
//     (view/restore are the reserved proposal values); illegal → PAT-002
//   - state_change ∈ events ⇒ host declares lifecycle (PAT-003)
//   - fields (field filter) resolve on the host (PAT-003)
type AuditLogPattern struct{}

func (AuditLogPattern) Name() string { return "audit-log" }

type auditLogConfig struct {
	Events              []string       `json:"events"`
	Fields              []string       `json:"fields"`
	FieldLevel          *bool          `json:"field_level"`
	Retention           map[string]any `json:"retention"`
	MergeApprovalEvents *bool          `json:"merge_approval_events"`
	IncludeActions      []string       `json:"include_actions"`
}

var auditLogAllowedEvents = map[string]bool{
	"create": true, "update": true, "delete": true, "state_change": true,
	"view": true, "restore": true,
}

func (AuditLogPattern) Expand(ctx ExpandContext) (capir.EntityCapabilities, error) {
	var cfg auditLogConfig
	if err := decodeParams("audit-log", ctx.Params, &cfg); err != nil {
		return capir.EntityCapabilities{}, err
	}
	e := ctx.Entity.Name

	hasStateChange := false
	for _, ev := range cfg.Events {
		if !auditLogAllowedEvents[ev] {
			return capir.EntityCapabilities{}, patternDiagnostic("audit-log", e, "PAT-002",
				fmt.Sprintf("audit-log event %q is outside the closed vocabulary create|update|delete|state_change|view|restore", ev))
		}
		if ev == "state_change" {
			hasStateChange = true
		}
	}
	if hasStateChange {
		if _, ok := siblingLifecycleView(ctx); !ok {
			return capir.EntityCapabilities{}, patternDiagnostic("audit-log", e, "PAT-003",
				"audit-log events include state_change but the host declares no lifecycle")
		}
	}
	for _, f := range cfg.Fields {
		if !hasHostField(ctx.Entity.Fields, f) {
			return capir.EntityCapabilities{}, patternDiagnostic("audit-log", e, "PAT-003",
				fmt.Sprintf("audit-log fields filter references %q which does not exist on the host", f))
		}
	}
	for _, a := range cfg.IncludeActions {
		if a == "" {
			return capir.EntityCapabilities{}, patternDiagnostic("audit-log", e, "PAT-002",
				"audit-log include_actions entries must be non-empty action names")
		}
	}

	// Merge cross-pattern actions into MergedEvents per composition rules.
	mergeApproval := boolOrPointer(cfg.MergeApprovalEvents)
	var mergedEvents []string
	if hasPattern(ctx, "approval") && mergeApproval {
		mergedEvents = append(mergedEvents, "submit", "approve", "reject")
	}
	if hasPattern(ctx, "assignment") {
		mergedEvents = append(mergedEvents, "assign", "reassign", "claim")
	}

	return capir.EntityCapabilities{
		Entity:   e,
		Patterns: []string{"audit-log"},
		AuditLog: &capir.AuditLogCapabilities{
			Events:              cfg.Events,
			FieldLevel:          boolOrPointer(cfg.FieldLevel),
			RetentionDays:       retentionDays(cfg.Retention),
			MergeApprovalEvents: mergeApproval,
			IncludeActions:      cfg.IncludeActions,
			MergedEvents:        mergedEvents,
		},
	}, nil
}

func boolOrPointer(p *bool) bool {
	if p == nil {
		return false
	}
	return *p
}

func retentionDays(ret map[string]any) int64 {
	if ret == nil || len(ret) == 0 {
		return 0
	}
	if d, ok := ret["days"]; ok {
		switch v := d.(type) {
		case int:
			return int64(v)
		case int64:
			return v
		case float64:
			return int64(v)
		}
	}
	return 0
}
