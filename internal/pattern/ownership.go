package pattern

import (
	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/trace"
)

type OwnershipPattern struct{}

func (OwnershipPattern) Name() string { return "ownership" }

type ownershipConfig struct {
	Field         string   `yaml:"field" json:"field"`
	Actions       []string `yaml:"actions" json:"actions"`
	RequiredOwner *bool    `yaml:"required_owner,omitempty" json:"required_owner,omitempty"` // default true
	Target        string   `yaml:"target,omitempty" json:"target,omitempty"`                 // "User" | "Group", default "User"
}

func (OwnershipPattern) Expand(ctx ExpandContext) (capir.EntityCapabilities, error) {
	var cfg ownershipConfig
	if err := decodeParams("ownership", ctx.Params, &cfg); err != nil {
		return capir.EntityCapabilities{}, err
	}

	requiredOwner := true // default per registry L29-31
	if cfg.RequiredOwner != nil {
		requiredOwner = *cfg.RequiredOwner
	}

	target := cfg.Target
	if target == "" {
		target = "User" // default per registry L39
	}

	switch target {
	case "User", "Group":
	default:
		return capir.EntityCapabilities{}, diagnostic.Failf("PAT-002",
			"entity %s: ownership target %q must be \"User\" or \"Group\"",
			ctx.Entity.Name, target)
	}

	if cfg.Field == "" {
		return capir.EntityCapabilities{}, diagnostic.Failf("PAT-002",
			"entity %s: ownership requires field", ctx.Entity.Name)
	}
	found := false
	for _, field := range ctx.Entity.Fields {
		if field.Name == cfg.Field && field.Type == "principal" {
			found = true
			break
		}
	}
	if !found {
		return capir.EntityCapabilities{}, diagnostic.Failf("PAT-003",
			"entity %s: ownership field %q must have type principal",
			ctx.Entity.Name, cfg.Field,
		)
	}
	if len(cfg.Actions) == 0 {
		cfg.Actions = []string{"read", "update", "delete"}
	}

	// Build CapIR with required_owner and target projection.
	op := &capir.PermissionPolicy{
		OwnershipField:   cfg.Field,
		OwnershipActions: cfg.Actions,
		Source:           trace.FieldElement(ctx.Entity.Name, cfg.Field),
		RequiredOwner:    requiredOwner,
		OwnershipTarget:  target,
	}

	return capir.EntityCapabilities{
		Entity:      ctx.Entity.Name,
		Patterns:    []string{"ownership"},
		Permissions: op,
	}, nil
}
