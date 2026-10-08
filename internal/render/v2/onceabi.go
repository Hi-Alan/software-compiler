package v2

import (
	"fmt"
	"sort"

	"github.com/Alan/SoftwareCompiler/internal/tir2"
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
	Entity string `json:"entity"`
	// Keys is the sorted union of the entity's ReadShape key names — the
	// column names a hand-written reader is entitled to. Sorted, so the
	// comparison is a byte comparison of two normalized documents.
	Keys []string `json:"keys"`
}

// ExtractOnceAbi walks the registry's once entries and extracts each declared
// TIR subset from the backend IR. A declaration the IR cannot answer (an
// unknown entity, an entity with no read shape) is an error, never an empty
// extraction — a silently empty ABI would make every golden comparison pass.
func ExtractOnceAbi(be *tir2.Backend, reg *OverlayRegistry) ([]OnceAbiEntry, error) {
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
func readShapeKeys(be *tir2.Backend, overlay, entity string) ([]string, error) {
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

func readShapeKeysOf(shape tir2.ReadShape, overlay, entity string) ([]string, error) {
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
