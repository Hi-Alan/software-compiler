package conformance_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/conformance"
)

// The v2 closed-set registration (S3a-1). The registered set runs through
// CheckV2ClosedSetCoverage, the v2-pipeline entry point of the coverage
// mechanism, so every value must reach the .v2 IR artifacts and change them.
//
// Closed sets this batch materializes that are deliberately NOT registered
// here (the reasons are normative, recorded in reports/S3a-1.md §6):
//
//   - tir2 Page.Kind (视图种类, live set list|form): the values are emitted
//     by the crud pattern's expansion, not declared on any input surface, so
//     no Patch can inject one — the mechanism's protocol needs an injectable
//     declaration. Their structure is locked by the v2 IR goldens instead
//     (internal/compile/testdata/v2ir).
//   - tir2 Page.Mode (create|edit) and the detail|dashboard kinds: no
//     producer exists yet (constraint 4; DP L1 detail views land later), so
//     a value would be inert by construction. Registration comes with the
//     batch that makes them live (README §4 discipline 5).
//   - tir2 Pagination.Mode: its only live value this batch is "page"; the
//     mechanism requires at least two values, and "cursor" has no CapIR
//     producer to inject.
//   - tir2 Relation.Kind (collection|reference): the kernel requires a
//     collection and its reciprocal reference to travel together (KERN-011),
//     so the two values always co-occur and cannot be injected one at a
//     time; an inject carrying both is indistinguishable between values.
//   - tir2 Ref/Relation.Strength (lookup|master_detail): an explicit
//     master_detail declaration without the master-detail pattern trips
//     PAT-003, so the probe belongs to the S3a-2 batch that lowers that
//     pattern.

// v2ConstraintKindSample is a minimal two-entity Business IR. Category is a
// lookup catalog with a sentinel field (the target the conditional_required
// probe needs); Item carries the probe field whose declaration each value
// reshapes. The probe starts as a bare boolean — the one field type whose
// constraint list the lowering emits no kind for — so every value, including
// "string", is materially added rather than re-stated.
const v2ConstraintKindSample = `version: "0.2"
app:
  name: probe
  title: Probe

entities:
  - name: Category
    label: 类别
    patterns:
      - crud
      - name: lookup
        params:
          display_field: name
          sentinel_field: is_sentinel
    fields:
      - { name: name, type: string, required: true, label: 名称 }
      - { name: is_sentinel, type: boolean, label: 是否哨兵项 }
  - name: Item
    label: 物品
    patterns:
      - crud
    fields:
      - { name: title, type: string, required: true, label: 标题 }
      - { name: probe, type: boolean, label: 探针 }
`

// writeV2Sample writes the base sample into a temp dir.
func writeV2Sample(t *testing.T, business string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "business.ir.yaml"), []byte(business), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

// probePatches builds patches against the probe field. The op is add, which
// the patch engine defines as "set the key" — it inserts the key when missing
// and replaces it when present — so the same helper serves keys the base
// probe does not declare.
func probePatches(values map[string]any) []conformance.Patch {
	patches := make([]conformance.Patch, 0, len(values))
	for path, value := range values {
		patches = append(patches, conformance.Patch{
			File:  "business.ir.yaml",
			Op:    "add",
			Path:  "/entities/1/fields/1/" + path,
			Value: value,
		})
	}
	return patches
}

// referenceEdgePatches turns the probe field into a reference to Category and
// adds the reciprocal collection on Category the kernel requires (KERN-011).
func referenceEdgePatches(extra map[string]any) []conformance.Patch {
	patches := probePatches(map[string]any{"type": "reference", "target": "Category"})
	for path, value := range extra {
		patches = append(patches, conformance.Patch{
			File:  "business.ir.yaml",
			Op:    "add",
			Path:  "/entities/1/fields/1/" + path,
			Value: value,
		})
	}
	patches = append(patches, conformance.Patch{
		File: "business.ir.yaml",
		Op:   "add",
		Path: "/entities/0/relations",
		Value: []any{map[string]any{
			"name": "items", "type": "collection", "target": "Item",
		}},
	})
	return patches
}

// TestV2ValidationConstraintKindClosedSet registers the tir2 Constraint.Kind
// closed set — the structured validation predicates (D1's 走前端可见 side),
// which the v2 lowering emits per field from the input contract. Each value
// is declared through the field surface that produces it and must reach the
// .v2 IR's validation section and change it. A lowering that collapsed two
// kinds into one — or accepted a declaration and dropped its kind — fails
// here.
//
// The live value set is required | string | enum | integer | exists | unique
// | conditional_required. "boolean" is absent on purpose: the boolean field
// type emits no constraint kind of its own (the fieldConstraints switch
// appends nothing for it), so it is an accepted-but-inert value and per
// README §4 discipline 5 it is not part of the emitted closed set.
func TestV2ValidationConstraintKindClosedSet(t *testing.T) {
	base := writeV2Sample(t, v2ConstraintKindSample)

	inject := func(value any) ([]conformance.Patch, error) {
		switch value {
		case "required":
			// required is type-orthogonal; keep the boolean probe.
			return probePatches(map[string]any{"required": true}), nil
		case "string":
			return probePatches(map[string]any{"type": "string"}), nil
		case "enum":
			return probePatches(map[string]any{"type": "enum", "values": []any{"a", "b"}}), nil
		case "integer":
			return probePatches(map[string]any{"type": "integer"}), nil
		case "unique":
			// unique is only legal on string/integer/enum (BIR-0xx family),
			// so it rides an integer probe.
			return probePatches(map[string]any{"type": "integer", "unique": true}), nil
		case "exists":
			return referenceEdgePatches(nil), nil
		case "conditional_required":
			// The reveal sibling is what carries the conditional_required
			// kind, triggered when the reference selects a sentinel row.
			patches := referenceEdgePatches(map[string]any{"reveal_field": "probe_note"})
			patches = append(patches, conformance.Patch{
				File:  "business.ir.yaml",
				Op:    "add",
				Path:  "/entities/1/fields/-",
				Value: map[string]any{"name": "probe_note", "type": "string", "label": "补充说明"},
			})
			return patches, nil
		}
		return nil, nil
	}

	err := conformance.CheckV2ClosedSetCoverage(base, "../../templates", conformance.ClosedSet{
		Name:   "v2.validation_constraint_kind",
		Values: []any{"required", "string", "enum", "integer", "unique", "exists", "conditional_required"},
		Inject: inject,
	})
	if err != nil {
		t.Fatalf("v2 validation constraint-kind closed set rejected: %v", err)
	}
}

// TestV2ValidationConstraintKindRejectsOutOfSetValue is the negative half
// that keeps the set closed: a declaration that would produce a kind outside
// the registered set must not reach the v2 artifacts — here an unsupported
// field type is rejected by the BIR validator before lowering.
func TestV2ValidationConstraintKindRejectsOutOfSetValue(t *testing.T) {
	base := writeV2Sample(t, v2ConstraintKindSample)

	err := conformance.CheckV2ClosedSetCoverage(base, "../../templates", conformance.ClosedSet{
		Name:   "v2.validation_constraint_kind",
		Values: []any{"required", "unsupported"},
		Inject: func(value any) ([]conformance.Patch, error) {
			if value == "required" {
				return probePatches(map[string]any{"required": true}), nil
			}
			return probePatches(map[string]any{"type": "tensor"}), nil
		},
	})
	if err == nil {
		t.Fatal("an out-of-set constraint kind was accepted into the v2 artifacts")
	}
	if !strings.Contains(err.Error(), "value unsupported") {
		t.Errorf("error %q does not identify the failing value", err.Error())
	}
}
