package pattern

import (
	"fmt"

	"github.com/Alan/SoftwareCompiler/internal/capir"
)

// AuditLogPattern is a validation-only expander for the audit-log pattern.
// Static contract (docs/patterns/audit-log.md; schema-prep C1/C10):
//   - events ⊆ {create, update, delete, state_change, view, restore}
//     (view/restore are the reserved proposal values); illegal → PAT-002
//   - state_change ∈ events ⇒ host declares lifecycle (PAT-003)
//   - fields (field filter) resolve on the host (PAT-003)
//
// No capability projection in this wave.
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

	return validationOnlyCaps(e), nil
}
