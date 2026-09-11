package pattern

import (
	"fmt"

	"github.com/Alan/SoftwareCompiler/internal/capir"
)

// DocumentFlowPattern is a validation-only expander for the document-flow
// pattern. Host-side static contract (docs/patterns/document-flow.md;
// schema-prep D1–D4):
//   - from / action / preserve required, preserve non-empty (PAT-002)
//   - allow_rederive ∈ {once, many} (PAT-002)
//   - trace_field: explicit ⇒ host field, reference → from (PAT-002);
//     omitted ⇒ exactly one host reference/relation → from (PAT-002)
//
// Cross-entity checks (from entity exists; preserve resolvable on from and
// accepted same-name on host — lines requires master-detail on both sides;
// source_gate resolves in from's lifecycle states) run at document level in
// internal/bir cross-entity validation.
type DocumentFlowPattern struct{}

func (DocumentFlowPattern) Name() string { return "document-flow" }

type documentFlowConfig struct {
	From          string        `json:"from"`
	Action        string        `json:"action"`
	Preserve      []string      `json:"preserve"`
	TraceField    string        `json:"trace_field"`
	AllowRederive string        `json:"allow_rederive"`
	SourceGate    *lifecyclePin `json:"source_gate"`
}

func (DocumentFlowPattern) Expand(ctx ExpandContext) (capir.EntityCapabilities, error) {
	var cfg documentFlowConfig
	if err := decodeParams("document-flow", ctx.Params, &cfg); err != nil {
		return capir.EntityCapabilities{}, err
	}
	e := ctx.Entity.Name

	if cfg.From == "" || cfg.Action == "" {
		return capir.EntityCapabilities{}, patternDiagnostic("document-flow", e, "PAT-002",
			"document-flow requires from and action")
	}
	if len(cfg.Preserve) == 0 {
		return capir.EntityCapabilities{}, patternDiagnostic("document-flow", e, "PAT-002",
			"document-flow requires a non-empty preserve list")
	}
	switch cfg.AllowRederive {
	case "", "once", "many":
	default:
		return capir.EntityCapabilities{}, patternDiagnostic("document-flow", e, "PAT-002",
			fmt.Sprintf("document-flow allow_rederive %q is not once|many", cfg.AllowRederive))
	}
	if cfg.SourceGate != nil {
		if cfg.SourceGate.Kind != "" && cfg.SourceGate.Kind != "state" {
			return capir.EntityCapabilities{}, patternDiagnostic("document-flow", e, "PAT-002",
				fmt.Sprintf("document-flow source_gate kind %q is not \"state\"", cfg.SourceGate.Kind))
		}
		if cfg.SourceGate.Name == "" {
			return capir.EntityCapabilities{}, patternDiagnostic("document-flow", e, "PAT-002",
				"document-flow source_gate requires a non-empty name")
		}
	}

	traceField := cfg.TraceField
	if cfg.TraceField != "" {
		f, ok := hostFieldByName(ctx.Entity.Fields, cfg.TraceField)
		if !ok || f.Type != "reference" || f.Target != cfg.From {
			return capir.EntityCapabilities{}, patternDiagnostic("document-flow", e, "PAT-002",
				fmt.Sprintf("document-flow trace_field %q is not a reference to %q on the host", cfg.TraceField, cfg.From))
		}
	} else {
		// trace_field inference scans reference FIELDS only (a relation to
		// `from` is not a trace back-reference).
		var refs []string
		for _, f := range ctx.Entity.Fields {
			if f.Type == "reference" && f.Target == cfg.From {
				refs = append(refs, f.Name)
			}
		}
		if len(refs) != 1 {
			return capir.EntityCapabilities{}, patternDiagnostic("document-flow", e, "PAT-002",
				fmt.Sprintf("document-flow omitted trace_field but the host has %d reference fields to %q (need exactly one, or set trace_field)",
					len(refs), cfg.From))
		}
		traceField = refs[0]
	}

	// Project the resolved flow instance. To must equal the host; the source
	// side (SourceEntity) and gate pin are the registry-contract shape.
	flow := &capir.DocumentFlowCapabilities{
		SourceEntity:  cfg.From,
		To:            e,
		DeriveAction:  cfg.Action,
		CopyRefs:      cfg.Preserve,
		TraceRefField: traceField,
		AllowRederive: cfg.AllowRederive,
	}
	if cfg.SourceGate != nil {
		flow.SourceGate = &capir.LifecyclePinCap{Kind: cfg.SourceGate.Kind, Name: cfg.SourceGate.Name}
	}

	return capir.EntityCapabilities{Entity: e, DocumentFlow: flow}, nil
}

// RenderTouches declares derive route generation on the source entity endpoint.
func (DocumentFlowPattern) RenderTouches() RenderTouches {
	return RenderTouches{Actions: []string{"derive"}}
}
