package v2

import (
	"fmt"
	"sort"

	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// Once-ABI extraction (T12a). A once file's ABI is the TIR subset its
// hand-written code depends on — the plan's generalization of sc-mini's
// "XSelect column set and ScanX signature" golden. The declaration lives on
// the registry's once entry (`abi:`), the extraction reads the v2 backend
// TIR, and the normalized result is what a golden compares against. The
// extraction is target independent — the ABI is a fact about the IR, not
// about how a target spells it.

// OnceAbiEntry is the normalized ABI subset one overlay declares.
type OnceAbiEntry struct {
	// Overlay is the once overlay's name.
	Overlay string `json:"overlay"`
	// Kind is the abi declaration kind (AbiKinds).
	Kind string `json:"kind"`
	// Entity names the entity the kind refers to (read_shape).
	Entity string `json:"entity,omitempty"`
	// Service names the service the kind refers to (service_signature).
	Service string `json:"service,omitempty"`
	// Keys is the sorted union of the entity's ReadShape key names — the
	// column names a hand-written reader is entitled to. Sorted, so the
	// comparison is a byte comparison of two normalized documents. Set for
	// read_shape.
	Keys []string `json:"keys,omitempty"`
	// Signature is the contract signature of a service_signature entry: the
	// method name, the typed parameter list in declaration order (order is
	// part of the signature), and the sorted declared error codes.
	Signature *ServiceSignature `json:"signature,omitempty"`
}

// ServiceSignature is the target-independent contract signature of a
// Declared Service (RFC-0019 §5): the method name, the parameter list
// (name, declared type, required — declaration order is load-bearing), and
// the declared error codes, sorted. The declared types spell the BIR type
// names, not the target's lexicon.
type ServiceSignature struct {
	Method  string                  `json:"method"`
	Params  []ServiceSignatureParam `json:"params,omitempty"`
	Returns string                  `json:"returns"`
	Errors  []string                `json:"errors,omitempty"`
}

// ServiceSignatureParam is one contract parameter.
type ServiceSignatureParam struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Required bool   `json:"required"`
}

// ExtractOnceAbi walks the registry's once entries and extracts each declared
// TIR subset from the backend IR. A declaration the IR cannot answer (an
// unknown entity, an entity with no read shape) is an error, never an empty
// extraction — a silently empty ABI would make every golden comparison pass.
func ExtractOnceAbi(be *tir.Backend, reg *OverlayRegistry) ([]OnceAbiEntry, error) {
	if be == nil {
		return nil, fmt.Errorf("once ABI extraction: the backend TIR is required")
	}
	if reg == nil {
		return nil, fmt.Errorf("once ABI extraction: the overlay registry is required")
	}
	var entries []OnceAbiEntry
	for _, overlay := range reg.Overlays {
		if !overlay.Once || len(overlay.Abi) == 0 {
			continue
		}
		// The keys iterate a map here, but each kind yields its own
		// deterministic entry, and the caller sorts the result.
		for kind, raw := range overlay.Abi {
			switch kind {
			case AbiReadShape:
				entity, ok := raw.(string)
				if !ok || entity == "" {
					return nil, fmt.Errorf("once overlay %q: abi.%s must name an entity", overlay.Name, kind)
				}
				keys, err := readShapeKeys(be, overlay.Name, entity)
				if err != nil {
					return nil, err
				}
				entries = append(entries, OnceAbiEntry{
					Overlay: overlay.Name,
					Kind:    kind,
					Entity:  entity,
					Keys:    keys,
				})
			case AbiServiceSignature:
				decl, ok := raw.(map[string]any)
				if !ok {
					return nil, fmt.Errorf("once overlay %q: abi.%s must be an object {services, method, returns}", overlay.Name, kind)
				}
				services, _ := decl["services"].(string)
				method, _ := decl["method"].(string)
				returns, _ := decl["returns"].(string)
				if services == "" || method == "" || returns == "" {
					return nil, fmt.Errorf("once overlay %q: abi.%s must carry non-empty services, method and returns", overlay.Name, kind)
				}
				sig, err := serviceSignatureEntries(be, overlay.Name, services, method, returns)
				if err != nil {
					return nil, err
				}
				entries = append(entries, sig...)
			default:
				return nil, fmt.Errorf("once overlay %q: abi kind %q is outside the known set", overlay.Name, kind)
			}
		}
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Overlay != entries[j].Overlay {
			return entries[i].Overlay < entries[j].Overlay
		}
		return entries[i].Kind < entries[j].Kind
	})
	return entries, nil
}

// readShapeKeys collects the sorted union of one entity's list and get key
// names. The union (not either side alone) is the ABI: a hand-written reader
// that scans a list row depends on the list keys, one that reads a single
// row on the get keys, and a once file may legitimately depend on both.
func readShapeKeys(be *tir.Backend, overlay, entity string) ([]string, error) {
	for i := range be.Entities {
		if be.Entities[i].Name != entity {
			continue
		}
		shape := be.Entities[i].ReadShape
		keys, err := readShapeKeysOf(shape, overlay, entity)
		if err != nil {
			return nil, err
		}
		return keys, nil
	}
	return nil, fmt.Errorf("once overlay %q: abi.read_shape names entity %s, which the backend TIR does not declare", overlay, entity)
}

// serviceSignatureEntries extracts the contract signature of the named
// service (or every declared service when services is "*"), spelling the
// method and return type the declaration carries. A service name the TIR does
// not declare is an error, never an empty extraction — a silently empty ABI
// would make every golden comparison pass.
func serviceSignatureEntries(be *tir.Backend, overlay, services, method, returns string) ([]OnceAbiEntry, error) {
	byName := map[string]*tir.Service{}
	for i := range be.Services {
		byName[be.Services[i].Name] = &be.Services[i]
	}
	names := []string{services}
	if services == "*" {
		names = make([]string, 0, len(be.Services))
		for i := range be.Services {
			names = append(names, be.Services[i].Name)
		}
		sort.Strings(names)
	}
	var entries []OnceAbiEntry
	for _, n := range names {
		svc, ok := byName[n]
		if !ok {
			return nil, fmt.Errorf("once overlay %q: abi.%s names service %s, which the backend TIR does not declare", overlay, AbiServiceSignature, n)
		}
		sig := &ServiceSignature{Method: method, Returns: returns}
		for _, p := range svc.Inputs {
			sig.Params = append(sig.Params, ServiceSignatureParam{
				Name: p.Name, Type: p.Type, Required: p.Required,
			})
		}
		for _, e := range svc.Errors {
			sig.Errors = append(sig.Errors, e.Code)
		}
		sort.Strings(sig.Errors)
		entries = append(entries, OnceAbiEntry{
			Overlay:   overlay,
			Kind:      AbiServiceSignature,
			Service:   n,
			Signature: sig,
		})
	}
	return entries, nil
}

func readShapeKeysOf(shape tir.ReadShape, overlay, entity string) ([]string, error) {
	if len(shape.ListKeys) == 0 && len(shape.GetKeys) == 0 {
		return nil, fmt.Errorf("once overlay %q: entity %s carries no read shape to extract an ABI from", overlay, entity)
	}
	seen := map[string]bool{}
	for _, key := range shape.ListKeys {
		seen[key.Name] = true
	}
	for _, key := range shape.GetKeys {
		seen[key.Name] = true
	}
	keys := make([]string, 0, len(seen))
	for name := range seen {
		keys = append(keys, name)
	}
	sort.Strings(keys)
	return keys, nil
}
