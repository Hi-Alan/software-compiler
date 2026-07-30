package pattern

import (
	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/trace"
)

// ApprovalPattern freezes mutating actions (e.g. update) while a record is in a
// pending-approval state. It declares NO capability of its own; it contributes a
// non-monotonic interaction rule applied after merge (see interaction.go). It
// requires the lifecycle pattern, whose state it guards over.
type ApprovalPattern struct{}

func (ApprovalPattern) Name() string { return "approval" }

func (ApprovalPattern) Expand(ctx ExpandContext) (capir.EntityCapabilities, error) {
	// No capability fragment: approval only adds an interaction, never a capability.
	return capir.EntityCapabilities{Entity: ctx.Entity.Name}, nil
}

func (ApprovalPattern) Requires() []string { return []string{"lifecycle"} }

func (ApprovalPattern) Interactions() []InteractionRule {
	return []InteractionRule{
		{
			ID:     "approval.freeze-update",
			On:     InteractionTarget{Capability: "endpoint", Action: "update"},
			Kind:   "add_guard",
			Guard:  capir.ActionGuard{Action: "update", Expression: "state != 'pending_approval'", Source: &trace.SourceRef{Pattern: "approval"}},
			Source: &trace.SourceRef{Pattern: "approval"},
		},
	}
}
