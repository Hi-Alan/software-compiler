package pattern

import (
	"fmt"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/trace"
)

type LifecyclePattern struct{}

func (LifecyclePattern) Name() string { return "lifecycle" }

type lifecycleConfig struct {
	Field       string                                    `yaml:"field" json:"field"`
	States      []string                                  `yaml:"states" json:"states"`
	Initial     string                                    `yaml:"initial" json:"initial"`
	Transitions []capir.Transition                        `yaml:"transitions" json:"transitions"`
	Terminal    []string                                  `yaml:"terminal" json:"terminal,omitempty"`
	FieldRules  map[string]capir.LifecycleStateFieldRules `yaml:"field_rules" json:"field_rules,omitempty"`
}

func (LifecyclePattern) Expand(ctx ExpandContext) (capir.EntityCapabilities, error) {
	var cfg lifecycleConfig
	if err := decodeParams("lifecycle", ctx.Params, &cfg); err != nil {
		return capir.EntityCapabilities{}, err
	}
	if cfg.Field == "" || len(cfg.States) == 0 || cfg.Initial == "" || cfg.Transitions == nil {
		return capir.EntityCapabilities{}, diagnostic.Failf("PAT-002",
			"entity %s: lifecycle requires field, states, initial, and transitions",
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
		return capir.EntityCapabilities{}, diagnostic.Failf("PAT-003",
			"entity %s: lifecycle field %q must be an enum",
			ctx.Entity.Name, cfg.Field,
		)
	}
	if len(stateField.Values) != len(cfg.States) {
		return capir.EntityCapabilities{}, diagnostic.Failf("PAT-003",
			"entity %s: lifecycle states must equal enum values", ctx.Entity.Name)
	}
	for i := range stateField.Values {
		if stateField.Values[i] != cfg.States[i] {
			return capir.EntityCapabilities{}, diagnostic.Failf("PAT-003",
				"entity %s: lifecycle states must equal enum values in order", ctx.Entity.Name)
		}
	}
	states := map[string]bool{}
	for _, state := range cfg.States {
		if state == "" || states[state] {
			return capir.EntityCapabilities{}, diagnostic.Failf("PAT-003",
				"entity %s: lifecycle states must be non-empty and unique",
				ctx.Entity.Name,
			)
		}
		states[state] = true
	}
	if !states[cfg.Initial] {
		return capir.EntityCapabilities{}, diagnostic.Failf("PAT-003",
			"entity %s: lifecycle initial %q is not a state",
			ctx.Entity.Name, cfg.Initial,
		)
	}
	// Track transitions grouped by (from, action). Multiple transitions with the
	// same (from, action) are allowed if their guards are provided and non-empty.
	type fromActionKey struct{ from, action string }
	grouped := map[fromActionKey][]int{}
	for i, tr := range cfg.Transitions {
		if !states[tr.From] || !states[tr.To] || tr.Action == "" {
			return capir.EntityCapabilities{}, diagnostic.Failf("PAT-003",
				"entity %s: lifecycle transition has an invalid endpoint or action",
				ctx.Entity.Name,
			)
		}
		key := fromActionKey{tr.From, tr.Action}
		grouped[key] = append(grouped[key], i)
	}
	// Check for duplicates: same (from, action) with NO guards → error.
	// Same (from, action) WITH guards at least → compile-time PAT-CONFLICT-001 only
	// if we can prove provable overlap. Guard overlap detection is conservative here:
	// different non-empty strings are assumed complementary (full solver deferred to L3).
	for k, idxs := range grouped {
		if len(idxs) == 1 {
			continue
		} // unique (from, action), no guard needed
		allHaveGuards := true
		for _, i := range idxs {
			if cfg.Transitions[i].Guard == "" {
				allHaveGuards = false
				break
			}
		}
		if !allHaveGuards {
			// At least one transition omits guard while another has different action — error
			idx := 0
			for _, i := range idxs {
				if cfg.Transitions[i].Guard == "" {
					idx = i
					break
				}
			}
			return capir.EntityCapabilities{}, diagnostic.Failf("PAT-CONFLICT-001",
				"entity %s: transition (%s, %s) requires guard for ALL duplicates — "+
					"omitting guard from index %d creates non-complementary ambiguity",
				ctx.Entity.Name, k.from, k.action, idx,
			)
		}
		// All have guards but are identical strings → still ambiguous
		if len(idxs) > 1 {
			firstGuard := cfg.Transitions[idxs[0]].Guard
			for j := 1; j < len(idxs); j++ {
				if cfg.Transitions[idxs[j]].Guard == firstGuard {
					return capir.EntityCapabilities{}, diagnostic.Failf("PAT-CONFLICT-001",
						"entity %s: transition (%s, %s) at index %d has identical guard to index %d — "+
							"guard expressions must differ for complementary routing",
						ctx.Entity.Name, k.from, k.action, idxs[j], idxs[0],
					)
				}
			}
		}
	}

	return capir.EntityCapabilities{
		Entity:   ctx.Entity.Name,
		Patterns: []string{"lifecycle"},
		Lifecycle: &capir.Lifecycle{
			Field:          cfg.Field,
			States:         cfg.States,
			Initial:        cfg.Initial,
			Transitions:    cfg.Transitions,
			TerminalState:  len(cfg.Terminal) > 0,
			TerminalStates: cfg.Terminal,
			FieldRules:     cfg.FieldRules,
			Source:         trace.EntityElement(ctx.Entity.Name),
		},
		// Per registry (terminal_states_deny_update_delete_by_default): when terminal states are declared,
		// project a constraint that update/delete on the host are denied in terminal states.
		// This is an interaction rule — rendered by the Target as guards on lifecycle transitions.
	}, nil
}

// guardedActions returns the set of actions that have guards in lifecycle transitions.
func guardedActions(cfg *lifecycleConfig) map[string]bool {
	out := make(map[string]bool)
	for _, tr := range cfg.Transitions {
		if tr.Guard != "" {
			out[tr.Action] = true
		}
	}
	return out
}

// Interactions implements InteractionProvider for guarded lifecycle transitions.
// For each transition whose Guard expression is non-empty, an add_guard rule is
// emitted so that the Target enforces the CEL predicate at runtime on the
// corresponding action. When multiple guarded transitions share the same action,
// their guards are conjoined (ANDed) monotonically.
func (LifecyclePattern) Interactions(ctx ExpandContext) ([]PatternInteraction, error) {
	var cfg lifecycleConfig
	if err := decodeParams("lifecycle", ctx.Params, &cfg); err != nil {
		return nil, err
	}

	rules := make([]PatternInteraction, 0, len(cfg.Transitions))
	actionGuards := make(map[string]string)  // action → combined guard expression
	actionSources := make(map[string]string) // action → when contributors

	for _, tr := range cfg.Transitions {
		if tr.Guard == "" {
			continue
		}
		srcPattern := trace.EntityElement(ctx.Entity.Name).Pattern
		if existing, ok := actionGuards[tr.Action]; ok {
			actionGuards[tr.Action] = fmt.Sprintf("%s && (%s)", existing, tr.Guard)
			actionSources[tr.Action] = appendContributor(actionSources[tr.Action], srcPattern)
		} else {
			actionGuards[tr.Action] = tr.Guard
			actionSources[tr.Action] = "+" + strings.TrimPrefix(srcPattern, "Entity.")
		}
	}

	// Combine all guarded actions into interaction rules.
	for action, expr := range actionGuards {
		rules = append(rules, PatternInteraction{
			ID:   fmt.Sprintf("lifecycle.guard-%s", strings.ToLower(action)),
			On:   InteractionTarget{Pattern: "lifecycle", Capability: "endpoint", Action: action},
			Kind: "add_guard",
			Guard: capir.ActionGuard{
				Action:     action,
				Expression: expr,
				Source:     &trace.SourceRef{Pattern: "lifecycle"},
			},
		})
	}
	return rules, nil
}
