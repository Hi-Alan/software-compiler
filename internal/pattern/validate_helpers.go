package pattern

import (
	"fmt"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/trace"
)

// patternDiagnostic builds a single-error diagnostic for pattern validation
// failures (same shape as approvalDiagnostic, pattern name parameterized).
func patternDiagnostic(patternName, entity, code, message string) error {
	return &diagnostic.Error{Diagnostics: []diagnostic.Diagnostic{{
		Code:     code,
		Severity: diagnostic.SeverityError,
		Message:  fmt.Sprintf("entity %s: %s", entity, message),
		Source:   &trace.SourceRef{Pattern: patternName},
	}}}
}

func patternWarning(patternName, entity, code, message string) error {
	return &diagnostic.Error{Diagnostics: []diagnostic.Diagnostic{{
		Code:     code,
		Severity: diagnostic.SeverityWarning,
		Message:  fmt.Sprintf("entity %s: %s", entity, message),
		Source:   &trace.SourceRef{Pattern: patternName},
	}}}
}

// splitWarnings separates non-fatal pattern diagnostics from a real failure.
// A warning-only *diagnostic.Error does not abort Expand.
func splitWarnings(err error) ([]diagnostic.Diagnostic, error) {
	if err == nil {
		return nil, nil
	}
	diags := diagnostic.FromError(err)
	if len(diags) != 0 && !diagnostic.HasErrors(diags) {
		return diags, nil
	}
	return nil, err
}

func joinWarnings(a, b error) error {
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	da := diagnostic.FromError(a)
	db := diagnostic.FromError(b)
	return &diagnostic.Error{Diagnostics: append(da, db...)}
}

// lifecyclePin is the RFC-0013 §6.2 pin shape {kind, name} as written in
// pattern params (allocate_on / on_state / source_gate / on_transition).
type lifecyclePin struct {
	Kind string `json:"kind"`
	Name string `json:"name"`
}

// siblingLifecycleView resolves the lifecycle pattern instance declared on
// the same host, if any. The bool reports presence and basic validity
// (non-empty field and states).
func siblingLifecycleView(ctx ExpandContext) (lifecycleView, bool) {
	for _, ref := range ctx.Patterns {
		if ref.Name != "lifecycle" {
			continue
		}
		var cfg lifecycleConfig
		if err := decodeParams("lifecycle", ref.Params, &cfg); err != nil {
			return lifecycleView{}, false
		}
		view := lifecycleView{field: cfg.Field, states: map[string]bool{}, actions: map[string]bool{}}
		for _, s := range cfg.States {
			view.states[s] = true
		}
		for _, tr := range cfg.Transitions {
			view.actions[tr.Action] = true
		}
		if view.field == "" || len(view.states) == 0 {
			return lifecycleView{}, false
		}
		return view, true
	}
	return lifecycleView{}, false
}

// validationOnlyCaps is the empty-but-valid capability fragment returned by
// validation-only expanders: params are statically checked per the pattern
// docs, no capability is projected in this wave (README 已知缺口 column
// records the projection gap per pattern).
func validationOnlyCaps(entity string) capir.EntityCapabilities {
	return capir.EntityCapabilities{Entity: entity}
}

// boolOrFalse dereferences an optional boolean param for CapIR projection.
// A nil (undeclared) param projects as false with omitempty suppressing it.
func boolOrFalse(b *bool) bool {
	return b != nil && *b
}
