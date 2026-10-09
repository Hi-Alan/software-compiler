package lower

import (
	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/tir2"
)

// lowerServices projects the application-level Declared Service registry
// into the backend TIR (S5-B, RFC-0019 §3). The projection is verbatim:
// every structural check (name form, kind, usable_in closed set, reference
// targets, duplicate names/params) already ran at the BIR gate
// (bir.validateCapabilities), and the CapIR carries the result — re-judging
// here would create a second authority for the same facts.
//
// Nothing is generated per entity, and the wire's L4 generates no route for
// a service (RFC-0019 §6: this round's only consumer is the S5b Action
// effect reference). The contract and once implementation are render-side
// products, spelled by the target from its service-scope overlays.
func lowerServices(cap *capir.Document) []tir2.Service {
	if len(cap.Services) == 0 {
		return nil
	}
	out := make([]tir2.Service, 0, len(cap.Services))
	for _, s := range cap.Services {
		ts := tir2.Service{
			Name:        s.Name,
			Title:       s.Title,
			Description: s.Description,
			UsableIn:    append([]string(nil), s.UsableIn...),
		}
		for _, p := range s.Inputs {
			ts.Inputs = append(ts.Inputs, tir2.ServiceParam{
				Name: p.Name, Type: p.Type, Target: p.Target, Required: p.Required,
			})
		}
		for _, p := range s.Outputs {
			ts.Outputs = append(ts.Outputs, tir2.ServiceParam{
				Name: p.Name, Type: p.Type, Target: p.Target, Required: p.Required,
			})
		}
		for _, e := range s.Errors {
			ts.Errors = append(ts.Errors, tir2.ServiceError{Code: e.Code, Retryable: e.Retryable})
		}
		out = append(out, ts)
	}
	return out
}
