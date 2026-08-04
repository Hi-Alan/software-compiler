package pattern

import (
	"fmt"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/trace"
)

type LifecyclePattern struct{}

func (LifecyclePattern) Name() string { return "lifecycle" }

type lifecycleConfig struct {
	Field       string             `yaml:"field" json:"field"`
	States      []string           `yaml:"states" json:"states"`
	Initial     string             `yaml:"initial" json:"initial"`
	Transitions []capir.Transition `yaml:"transitions" json:"transitions"`
}

func (LifecyclePattern) Expand(ctx ExpandContext) (capir.EntityCapabilities, error) {
	var cfg lifecycleConfig
	if err := decodeParams("lifecycle", ctx.Params, &cfg); err != nil {
		return capir.EntityCapabilities{}, err
	}
	if cfg.Field == "" || len(cfg.States) == 0 || cfg.Initial == "" || cfg.Transitions == nil {
		return capir.EntityCapabilities{}, fmt.Errorf(
			"entity %s: lifecycle requires field, states, initial, and transitions (PAT-002)",
			ctx.Entity.Name,
		)
	}
	var stateField *HostField
	for i := range ctx.Entity.Fields {
		if ctx.Entity.Fields[i].Name == cfg.Field {
			stateField = &ctx.Entity.Fields[i]
			break
		}
	}
	if stateField == nil || stateField.Type != "enum" {
		return capir.EntityCapabilities{}, fmt.Errorf(
			"entity %s: lifecycle field %q must be an enum (PAT-003)",
			ctx.Entity.Name, cfg.Field,
		)
	}
	if len(stateField.Values) != len(cfg.States) {
		return capir.EntityCapabilities{}, fmt.Errorf(
			"entity %s: lifecycle states must equal enum values (PAT-003)", ctx.Entity.Name)
	}
	for i := range stateField.Values {
		if stateField.Values[i] != cfg.States[i] {
			return capir.EntityCapabilities{}, fmt.Errorf(
				"entity %s: lifecycle states must equal enum values in order (PAT-003)", ctx.Entity.Name)
		}
	}
	states := map[string]bool{}
	for _, state := range cfg.States {
		if state == "" || states[state] {
			return capir.EntityCapabilities{}, fmt.Errorf(
				"entity %s: lifecycle states must be non-empty and unique (PAT-003)",
				ctx.Entity.Name,
			)
		}
		states[state] = true
	}
	if !states[cfg.Initial] {
		return capir.EntityCapabilities{}, fmt.Errorf(
			"entity %s: lifecycle initial %q is not a state (PAT-003)",
			ctx.Entity.Name, cfg.Initial,
		)
	}
	seen := map[string]bool{}
	for _, tr := range cfg.Transitions {
		if !states[tr.From] || !states[tr.To] || tr.Action == "" {
			return capir.EntityCapabilities{}, fmt.Errorf(
				"entity %s: lifecycle transition has an invalid endpoint or action (PAT-003)",
				ctx.Entity.Name,
			)
		}
		key := tr.From + "\x00" + tr.Action
		if seen[key] {
			return capir.EntityCapabilities{}, fmt.Errorf(
				"entity %s: lifecycle transition (%s, %s) is duplicated (PAT-CONFLICT-001)",
				ctx.Entity.Name, tr.From, tr.Action,
			)
		}
		seen[key] = true
	}
	return capir.EntityCapabilities{
		Entity:   ctx.Entity.Name,
		Patterns: []string{"lifecycle"},
		Lifecycle: &capir.Lifecycle{
			Field: cfg.Field, States: cfg.States, Initial: cfg.Initial,
			Transitions: cfg.Transitions, Source: trace.EntityElement(ctx.Entity.Name),
		},
	}, nil
}
