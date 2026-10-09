package pass

import (
	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/capir"
)

// projectServices carries the BIR's application-level capability registry
// into the CapIR service list (RFC-0019 §3, S5-B). The shape is a verbatim
// projection: every structural check (name form, kind, usable_in closed
// set, reference targets, duplicate names) already ran in bir's
// validateCapabilities, so this pass re-judges nothing — re-judging here
// would create a second place for the two halves to disagree.
//
// The registry is application-level and pattern-independent, so the
// projection happens in the pass (not in a Pattern Expand): RFC-0019 §3
// routes the production through "Pattern or pass", and the pass is where the
// document-level facts live.
func projectServices(doc *bir.Document) []capir.ServiceCap {
	if len(doc.Capabilities) == 0 {
		return nil
	}
	out := make([]capir.ServiceCap, 0, len(doc.Capabilities))
	for _, c := range doc.Capabilities {
		sc := capir.ServiceCap{
			Name:        c.Name,
			Title:       c.Title,
			Description: c.Description,
			UsableIn:    append([]string(nil), c.UsableIn...),
		}
		for _, p := range c.Inputs {
			sc.Inputs = append(sc.Inputs, capir.ServiceParamCap{
				Name: p.Name, Type: p.Type, Target: p.Target, Required: p.Required,
			})
		}
		for _, p := range c.Outputs {
			sc.Outputs = append(sc.Outputs, capir.ServiceParamCap{
				Name: p.Name, Type: p.Type, Target: p.Target, Required: p.Required,
			})
		}
		for _, e := range c.Errors {
			sc.Errors = append(sc.Errors, capir.ServiceErrorCap{Code: e.Code, Retryable: e.Retryable})
		}
		out = append(out, sc)
	}
	return out
}
