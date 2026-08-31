package pattern

import (
	"fmt"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/capir"
)

// SequencePattern is a validation-only expander for the sequence pattern.
// Static contract (docs/patterns/sequence.md; schema-prep C7/C8):
//   - field / mask required (PAT-002); field exists on host (PAT-003)
//   - reset ∈ {never, yearly, monthly, daily}; reset ≠ never ⇒ mask carries
//     the date tokens covering that reset granularity (PAT-002) — otherwise
//     numbers repeat across periods
//   - gap_tolerance ∈ {gaps_allowed, strict_no_gap} (PAT-002)
//   - allocate_on is an RFC-0013 §6.2 action pin (default {kind: action,
//     name: create}); a non-create action MUST resolve in the host
//     lifecycle's transitions (PAT-003)
//
// No capability projection in this wave.
type SequencePattern struct{}

func (SequencePattern) Name() string { return "sequence" }

type sequenceConfig struct {
	Field        string         `json:"field"`
	Mask         string         `json:"mask"`
	Reset        string         `json:"reset"`
	AllocateOn   *lifecyclePin  `json:"allocate_on"`
	GapTolerance string         `json:"gap_tolerance"`
	Floor        map[string]any `json:"floor"`
	Ceiling      map[string]any `json:"ceiling"`
	Admin        string         `json:"admin"`
}

func (SequencePattern) Expand(ctx ExpandContext) (capir.EntityCapabilities, error) {
	var cfg sequenceConfig
	if err := decodeParams("sequence", ctx.Params, &cfg); err != nil {
		return capir.EntityCapabilities{}, err
	}
	e := ctx.Entity.Name
	if cfg.Field == "" || cfg.Mask == "" {
		return capir.EntityCapabilities{}, patternDiagnostic("sequence", e, "PAT-002",
			"sequence requires field and mask")
	}
	if !hasHostField(ctx.Entity.Fields, cfg.Field) {
		return capir.EntityCapabilities{}, patternDiagnostic("sequence", e, "PAT-003",
			fmt.Sprintf("sequence field %q does not exist on the host", cfg.Field))
	}

	reset := cfg.Reset
	if reset == "" {
		reset = "never"
	}
	switch reset {
	case "never", "yearly", "monthly", "daily":
	default:
		return capir.EntityCapabilities{}, patternDiagnostic("sequence", e, "PAT-002",
			fmt.Sprintf("sequence reset %q is not one of never|yearly|monthly|daily", cfg.Reset))
	}

	hasYear := strings.Contains(cfg.Mask, "{YYYY}") || strings.Contains(cfg.Mask, "{YY}")
	hasMonth := strings.Contains(cfg.Mask, "{MM}")
	hasDay := strings.Contains(cfg.Mask, "{DD}")
	var missing []string
	switch reset {
	case "yearly":
		if !hasYear {
			missing = []string{"year ({YYYY}/{YY})"}
		}
	case "monthly":
		if !hasYear {
			missing = append(missing, "year ({YYYY}/{YY})")
		}
		if !hasMonth {
			missing = append(missing, "month ({MM})")
		}
	case "daily":
		if !hasYear {
			missing = append(missing, "year ({YYYY}/{YY})")
		}
		if !hasMonth {
			missing = append(missing, "month ({MM})")
		}
		if !hasDay {
			missing = append(missing, "day ({DD})")
		}
	}
	if len(missing) > 0 {
		return capir.EntityCapabilities{}, patternDiagnostic("sequence", e, "PAT-002",
			fmt.Sprintf("sequence mask %q with reset %q lacks date token(s) %s — numbers would repeat across periods",
				cfg.Mask, reset, strings.Join(missing, ", ")))
	}

	switch cfg.GapTolerance {
	case "", "gaps_allowed", "strict_no_gap":
	default:
		return capir.EntityCapabilities{}, patternDiagnostic("sequence", e, "PAT-002",
			fmt.Sprintf("sequence gap_tolerance %q is not one of gaps_allowed|strict_no_gap", cfg.GapTolerance))
	}
	switch cfg.Admin {
	case "", "overlay", "off":
	default:
		return capir.EntityCapabilities{}, patternDiagnostic("sequence", e, "PAT-002",
			fmt.Sprintf("sequence admin %q is not one of overlay|off", cfg.Admin))
	}

	pin := lifecyclePin{Kind: "action", Name: "create"}
	if cfg.AllocateOn != nil {
		pin = *cfg.AllocateOn
	}
	if pin.Kind != "action" {
		return capir.EntityCapabilities{}, patternDiagnostic("sequence", e, "PAT-002",
			fmt.Sprintf("sequence allocate_on kind %q is not \"action\" in this version", pin.Kind))
	}
	if pin.Name == "" {
		return capir.EntityCapabilities{}, patternDiagnostic("sequence", e, "PAT-002",
			"sequence allocate_on requires a non-empty name")
	}
	if pin.Name != "create" {
		view, ok := siblingLifecycleView(ctx)
		if !ok || !view.actions[pin.Name] {
			return capir.EntityCapabilities{}, patternDiagnostic("sequence", e, "PAT-003",
				fmt.Sprintf("sequence allocate_on action %q does not resolve in the host lifecycle transitions", pin.Name))
		}
	}

	return capir.EntityCapabilities{
		Entity:      e,
		Patterns:    []string{"sequence"},
		EmitSchema:  true,
		Sequence: &capir.SequenceCapabilities{
			Field:          cfg.Field,
			Mask:           cfg.Mask,
			Reset:          reset,
			AllocateOn:     &capir.AllocateOnCap{Kind: pin.Kind, Name: pin.Name},
			GapTolerance:   cfg.GapTolerance,
			Admin:          cfg.Admin,
			FloorPresent:   len(cfg.Floor) > 0,
			CeilingPresent: len(cfg.Ceiling) > 0,
		},
	}, nil
}
