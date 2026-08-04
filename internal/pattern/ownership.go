package pattern

import (
	"fmt"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/trace"
)

type OwnershipPattern struct{}

func (OwnershipPattern) Name() string { return "ownership" }

type ownershipConfig struct {
	Field   string   `yaml:"field" json:"field"`
	Actions []string `yaml:"actions" json:"actions"`
}

func (OwnershipPattern) Expand(ctx ExpandContext) (capir.EntityCapabilities, error) {
	var cfg ownershipConfig
	if err := decodeParams("ownership", ctx.Params, &cfg); err != nil {
		return capir.EntityCapabilities{}, err
	}
	if cfg.Field == "" {
		return capir.EntityCapabilities{}, fmt.Errorf(
			"entity %s: ownership requires field (PAT-002)", ctx.Entity.Name)
	}
	found := false
	for _, field := range ctx.Entity.Fields {
		if field.Name == cfg.Field && field.Type == "principal" {
			found = true
			break
		}
	}
	if !found {
		return capir.EntityCapabilities{}, fmt.Errorf(
			"entity %s: ownership field %q must have type principal (PAT-003)",
			ctx.Entity.Name, cfg.Field,
		)
	}
	if len(cfg.Actions) == 0 {
		cfg.Actions = []string{"read", "update", "delete"}
	}
	return capir.EntityCapabilities{
		Entity:   ctx.Entity.Name,
		Patterns: []string{"ownership"},
		Permissions: &capir.PermissionPolicy{
			OwnershipField: cfg.Field, OwnershipActions: cfg.Actions,
			Source: trace.FieldElement(ctx.Entity.Name, cfg.Field),
		},
	}, nil
}
