package pattern

import (
	"fmt"

	"github.com/Alan/SoftwareCompiler/internal/capir"
)

// PermissionPropagationPattern is a validation-only expander for the
// permission-propagation pattern. Static contract
// (docs/patterns/permission-propagation.md; schema-prep B3, S4):
//   - sources non-empty; legacy top-level from/via/rules form → PAT-002
//   - each source: from / via non-empty; via resolves on the host as a
//     reference targeting from (PAT-003)
//   - direction ∈ {from_parent, to_parent_readonly}; to_parent_readonly ⇒
//     actions ⊆ [read] (PAT-002)
//
// The whole-model propagation graph acyclicity check (S4) runs at document
// level (internal/bir cross-entity validation), not here.
type PermissionPropagationPattern struct{}

func (PermissionPropagationPattern) Name() string { return "permission-propagation" }

type propagationConfig struct {
	Sources []propagationSource `json:"sources"`
	// Legacy single-source form (loader-normalized upstream; a new BIR
	// writing it directly is rejected).
	From  string           `json:"from"`
	Via   string           `json:"via"`
	Rules []map[string]any `json:"rules"`
}

type propagationSource struct {
	From      string           `json:"from"`
	Via       string           `json:"via"`
	Direction string           `json:"direction"`
	Rules     []map[string]any `json:"rules"`
}

func (PermissionPropagationPattern) Expand(ctx ExpandContext) (capir.EntityCapabilities, error) {
	var cfg propagationConfig
	if err := decodeParams("permission-propagation", ctx.Params, &cfg); err != nil {
		return capir.EntityCapabilities{}, err
	}
	e := ctx.Entity.Name

	if cfg.From != "" || cfg.Via != "" || len(cfg.Rules) > 0 {
		return capir.EntityCapabilities{}, patternDiagnostic("permission-propagation", e, "PAT-002",
			"legacy top-level from/via/rules form is rejected — declare a sources[] list")
	}
	if len(cfg.Sources) == 0 {
		return capir.EntityCapabilities{}, patternDiagnostic("permission-propagation", e, "PAT-002",
			"permission-propagation requires a non-empty sources list")
	}

	for _, src := range cfg.Sources {
		if src.From == "" || src.Via == "" {
			return capir.EntityCapabilities{}, patternDiagnostic("permission-propagation", e, "PAT-002",
				"each propagation source requires from and via")
		}
		viaField, ok := hostFieldByName(ctx.Entity.Fields, src.Via)
		if !ok || viaField.Type != "reference" || viaField.Target != src.From {
			return capir.EntityCapabilities{}, patternDiagnostic("permission-propagation", e, "PAT-003",
				fmt.Sprintf("propagation via %q does not resolve as a reference to %q on the host", src.Via, src.From))
		}
		switch src.Direction {
		case "", "from_parent", "to_parent_readonly":
		default:
			return capir.EntityCapabilities{}, patternDiagnostic("permission-propagation", e, "PAT-002",
				fmt.Sprintf("propagation direction %q is not one of from_parent|to_parent_readonly", src.Direction))
		}
		if src.Direction == "to_parent_readonly" {
			for _, rule := range src.Rules {
				actions, _ := rule["actions"].([]any)
				for _, a := range actions {
					if s, ok := a.(string); ok && s != "read" {
						return capir.EntityCapabilities{}, patternDiagnostic("permission-propagation", e, "PAT-002",
							fmt.Sprintf("to_parent_readonly propagation actions MUST ⊆ [read], got %q", s))
					}
				}
			}
		}
	}

	return validationOnlyCaps(e), nil
}

func hostFieldByName(fields []HostField, name string) (HostField, bool) {
	for _, f := range fields {
		if f.Name == name {
			return f, true
		}
	}
	return HostField{}, false
}
