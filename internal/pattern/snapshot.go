package pattern

import (
	"fmt"

	"github.com/Alan/SoftwareCompiler/internal/capir"
)

// SnapshotPattern is a validation-only expander for the snapshot pattern.
// Static contract (docs/patterns/snapshot.md; schema-prep C9):
//   - on_state is an RFC-0013 §6.2 state pin, required (PAT-002)
//   - fields / captures / artifacts: at least one non-empty (PAT-002)
//   - host declares lifecycle and on_state.name ∈ states (PAT-003)
//   - scope (if set) is a master-detail child of the host via a declared
//     relation with strength master_detail (PAT-003)
//   - line_set ∈ {frozen, open} (PAT-002)
//   - host-scoped fields / target_field resolve on the host (PAT-003);
//     scope-scoped existence is a cross-entity check outside this wave
//
// Multi-instance field-intersection (C9) cannot trigger under spec/03 §3.1
// same-name pattern uniqueness — recorded as a documented non-check.
type SnapshotPattern struct{}

func (SnapshotPattern) Name() string { return "snapshot" }

type snapshotConfig struct {
	OnState   *lifecyclePin      `json:"on_state"`
	Fields    []string           `json:"fields"`
	Captures  []snapshotCapture  `json:"captures"`
	Artifacts []snapshotArtifact `json:"artifacts"`
	Scope     string             `json:"scope"`
	LineSet   string             `json:"line_set"`
}

type snapshotCapture struct {
	From        string `json:"from"`
	TargetField string `json:"target_field"`
}

type snapshotArtifact struct {
	Capture     string `json:"capture"`
	TargetField string `json:"target_field"`
}

func (SnapshotPattern) Expand(ctx ExpandContext) (capir.EntityCapabilities, error) {
	var cfg snapshotConfig
	if err := decodeParams("snapshot", ctx.Params, &cfg); err != nil {
		return capir.EntityCapabilities{}, err
	}
	e := ctx.Entity.Name

	if cfg.OnState == nil || cfg.OnState.Name == "" {
		return capir.EntityCapabilities{}, patternDiagnostic("snapshot", e, "PAT-002",
			"snapshot requires an explicit on_state lifecycle pin (no create-time default in this version)")
	}
	if cfg.OnState.Kind != "" && cfg.OnState.Kind != "state" {
		return capir.EntityCapabilities{}, patternDiagnostic("snapshot", e, "PAT-002",
			fmt.Sprintf("snapshot on_state kind %q is not \"state\"", cfg.OnState.Kind))
	}
	if len(cfg.Fields) == 0 && len(cfg.Captures) == 0 && len(cfg.Artifacts) == 0 {
		return capir.EntityCapabilities{}, patternDiagnostic("snapshot", e, "PAT-002",
			"snapshot requires at least one of fields / captures / artifacts")
	}

	view, ok := siblingLifecycleView(ctx)
	if !ok {
		return capir.EntityCapabilities{}, patternDiagnostic("snapshot", e, "PAT-003",
			"snapshot requires the host to declare lifecycle")
	}
	if !view.states[cfg.OnState.Name] {
		return capir.EntityCapabilities{}, patternDiagnostic("snapshot", e, "PAT-003",
			fmt.Sprintf("snapshot on_state %q is not a state of the host lifecycle", cfg.OnState.Name))
	}

	switch cfg.LineSet {
	case "", "frozen", "open":
	default:
		return capir.EntityCapabilities{}, patternDiagnostic("snapshot", e, "PAT-002",
			fmt.Sprintf("snapshot line_set %q is not one of frozen|open", cfg.LineSet))
	}

	if cfg.Scope != "" {
		found := false
		for _, rel := range ctx.Entity.Relations {
			if rel.Target == cfg.Scope && rel.Strength == "master_detail" {
				found = true
				break
			}
		}
		if !found {
			return capir.EntityCapabilities{}, patternDiagnostic("snapshot", e, "PAT-003",
				fmt.Sprintf("snapshot scope %q is not a master-detail child of the host", cfg.Scope))
		}
	}

	// Host-scoped existence checks. With a scope set, fields live on the
	// child entity and are validated in a later cross-entity wave.
	if cfg.Scope == "" {
		for _, f := range cfg.Fields {
			if !hasHostField(ctx.Entity.Fields, f) {
				return capir.EntityCapabilities{}, patternDiagnostic("snapshot", e, "PAT-003",
					fmt.Sprintf("snapshot field %q does not exist on the host", f))
			}
		}
		for _, c := range cfg.Captures {
			if !hasHostField(ctx.Entity.Fields, c.TargetField) {
				return capir.EntityCapabilities{}, patternDiagnostic("snapshot", e, "PAT-003",
					fmt.Sprintf("snapshot captures target_field %q does not exist on the host", c.TargetField))
			}
		}
		for _, a := range cfg.Artifacts {
			if !hasHostField(ctx.Entity.Fields, a.TargetField) {
				return capir.EntityCapabilities{}, patternDiagnostic("snapshot", e, "PAT-003",
					fmt.Sprintf("snapshot artifacts target_field %q does not exist on the host", a.TargetField))
			}
		}
	}

	// Project the resolved snapshot instance. OnState is the mandatory
	// RFC-0013 §6.2 state pin; captures and artifacts map one-to-one.
	caps := &capir.SnapshotCapabilities{
		OnState: capir.LifecyclePinCap{Kind: cfg.OnState.Kind, Name: cfg.OnState.Name},
		Fields:  cfg.Fields,
		Scope:   cfg.Scope,
		LineSet: cfg.LineSet,
	}
	for _, c := range cfg.Captures {
		caps.Captures = append(caps.Captures, capir.SnapshotCaptureCap{TargetField: c.TargetField, From: c.From})
	}
	for _, a := range cfg.Artifacts {
		caps.Artifacts = append(caps.Artifacts, capir.SnapshotArtifactCap{TargetField: a.TargetField, Capture: a.Capture})
	}

	return capir.EntityCapabilities{Entity: e, Snapshot: caps}, nil
}
