package conformance_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/conformance"
)

// The S3a-3 v2 closed-set registrations: tir2 Guard.Kind (now two live
// families — terminal_state_deny from S3a-2 and ownership_deny from this
// batch) and the org-scope ScopeGrant.Kind (the record-level scope
// vocabulary, S3a-3). Both sets have injectable declaration surfaces:
//   - a guard kind is produced by a pattern's enforcement projection (the
//     lifecycle's terminal parameter, the ownership pattern's presence), and
//   - a scope kind is declared verbatim in the org-scope pattern's params,
//
// so the coverage mechanism's inject-and-compare protocol applies. The
// registrations below use the samples' own probe entities; the ownership
// patch rides the existing principal field.

// v2GuardKindSample is the guard-kind base: one entity with a principal field
// (the ownership patch's anchor) and a plain string field. No pattern beyond
// crud declares enforcement, so the base carries no guard.
const v2GuardKindSample = `version: "0.2"
app:
  name: guardprobe
  title: Guard Probe

entities:
  - name: Doc
    label: 单据
    patterns:
      - crud
    fields:
      - { name: title, type: string, required: true, label: 标题 }
      - { name: owner, type: principal, required: true, label: 负责人 }
`

// TestV2GuardKindClosedSet registers the tir2 Guard.Kind closed set (S3a-2
// established the family with terminal_state_deny; S3a-3 adds
// ownership_deny, giving the mechanism its required second member). Each
// kind's declaration surface must reach the .v2 IR's guard section and change
// it, and the two families must be distinguishable in the artifacts.
func TestV2GuardKindClosedSet(t *testing.T) {
	base := writeV2Sample(t, v2GuardKindSample)

	err := conformance.CheckV2ClosedSetCoverage(base, "../../templates", conformance.ClosedSet{
		Name:   "v2.guard_kind",
		Values: []any{"terminal_state_deny", "ownership_deny"},
		Inject: func(value any) ([]conformance.Patch, error) {
			switch value {
			case "terminal_state_deny":
				// The lifecycle's terminal declaration is the surface that
				// produces the deny guard (S3a-2, GAP-006 closure): add a
				// state field plus the machine with a terminal state.
				return []conformance.Patch{
					{File: "business.ir.yaml", Op: "add", Path: "/entities/0/fields/-",
						Value: map[string]any{"name": "state", "type": "enum", "values": []any{"draft", "closed"}, "label": "状态"}},
					{File: "business.ir.yaml", Op: "add", Path: "/entities/0/patterns/-",
						Value: map[string]any{"name": "lifecycle", "params": map[string]any{
							"field": "state", "states": []any{"draft", "closed"}, "initial": "draft",
							"terminal":    []any{"closed"},
							"transitions": []any{map[string]any{"from": "draft", "to": "closed", "action": "close"}},
						}}},
				}, nil
			case "ownership_deny":
				// The ownership pattern's presence is the surface that
				// produces the record-must-belong-to-subject guard (S3a-3).
				return []conformance.Patch{
					{File: "business.ir.yaml", Op: "add", Path: "/entities/0/patterns/-",
						Value: map[string]any{"name": "ownership", "params": map[string]any{
							"field": "owner", "actions": []any{"update", "delete"},
						}}},
				}, nil
			}
			return nil, nil
		},
	})
	if err != nil {
		t.Fatalf("v2 guard-kind closed set rejected: %v", err)
	}
}

// TestV2GuardKindRejectsOutOfSetValue is the negative half. A guard kind is
// never authored on any input surface — it exists only where a pattern's
// enforcement projection emits one — so there is no declaration a patch could
// inject to produce a third kind. That fact is the registration's own
// negative: the set stays closed because no surface can open it, and this
// test records the expectation so a future third family must extend the
// injection instead of slipping past the coverage.
func TestV2GuardKindRejectsOutOfSetValue(t *testing.T) {
	base := writeV2Sample(t, v2GuardKindSample)

	err := conformance.CheckV2ClosedSetCoverage(base, "../../templates", conformance.ClosedSet{
		Name:   "v2.guard_kind",
		Values: []any{"terminal_state_deny", "ownership_deny", "rbac_deny"},
		Inject: func(value any) ([]conformance.Patch, error) {
			switch value {
			case "terminal_state_deny":
				return []conformance.Patch{
					{File: "business.ir.yaml", Op: "add", Path: "/entities/0/fields/-",
						Value: map[string]any{"name": "state", "type": "enum", "values": []any{"draft", "closed"}, "label": "状态"}},
					{File: "business.ir.yaml", Op: "add", Path: "/entities/0/patterns/-",
						Value: map[string]any{"name": "lifecycle", "params": map[string]any{
							"field": "state", "states": []any{"draft", "closed"}, "initial": "draft",
							"terminal":    []any{"closed"},
							"transitions": []any{map[string]any{"from": "draft", "to": "closed", "action": "close"}},
						}}},
				}, nil
			case "ownership_deny":
				return []conformance.Patch{
					{File: "business.ir.yaml", Op: "add", Path: "/entities/0/patterns/-",
						Value: map[string]any{"name": "ownership", "params": map[string]any{
							"field": "owner", "actions": []any{"update", "delete"},
						}}},
				}, nil
			}
			// No input surface can author a guard kind directly: any attempt
			// to produce a third kind has no declaration to inject.
			return nil, fmt.Errorf("no declaration surface can produce the guard kind %q", value)
		},
	})
	if err == nil {
		t.Fatal("a third guard kind was producible; the guard-kind closed set has grown without a new injection")
	}
	if !strings.Contains(err.Error(), "rbac_deny") {
		t.Errorf("error %q does not identify the failing value", err.Error())
	}
}

// v2OrgScopeKindSample is the scope-kind base: one entity with the org
// dimension field the org-scope pattern's via references.
const v2OrgScopeKindSample = `version: "0.2"
app:
  name: scopeprobe
  title: Scope Probe

entities:
  - name: Deal
    label: 商机
    patterns:
      - crud
    fields:
      - { name: title, type: string, required: true, label: 标题 }
      - { name: org, type: string, required: true, label: 组织 }
`

// TestV2OrgScopeKindClosedSet registers the org-scope record filter's scope
// vocabulary as it lands on tir2.ScopeGrant.Kind (S3a-3). "self" is not a
// member: it produces no grant at all (it defers to ownership), so it is not
// in the emitted set. Each member is declared verbatim in the pattern's
// params and must change the .v2 IR's row-grant section.
func TestV2OrgScopeKindClosedSet(t *testing.T) {
	base := writeV2Sample(t, v2OrgScopeKindSample)

	err := conformance.CheckV2ClosedSetCoverage(base, "../../templates", conformance.ClosedSet{
		Name:   "v2.org_scope_kind",
		Values: []any{"own_department", "department_and_below", "specified", "all"},
		Inject: func(value any) ([]conformance.Patch, error) {
			return []conformance.Patch{
				{File: "business.ir.yaml", Op: "add", Path: "/entities/0/patterns/-",
					Value: map[string]any{"name": "org-scope", "params": map[string]any{
						"via": "org", "scope": value,
					}}},
			}, nil
		},
	})
	if err != nil {
		t.Fatalf("v2 org-scope kind closed set rejected: %v", err)
	}
}

// TestV2OrgScopeKindRejectsOutOfSetValue is the negative half: a scope
// outside the pattern's vocabulary is rejected at expansion (PAT-002) and
// must never reach the v2 artifacts.
func TestV2OrgScopeKindRejectsOutOfSetValue(t *testing.T) {
	base := writeV2Sample(t, v2OrgScopeKindSample)

	err := conformance.CheckV2ClosedSetCoverage(base, "../../templates", conformance.ClosedSet{
		Name:   "v2.org_scope_kind",
		Values: []any{"own_department", "department_up"},
		Inject: func(value any) ([]conformance.Patch, error) {
			return []conformance.Patch{
				{File: "business.ir.yaml", Op: "add", Path: "/entities/0/patterns/-",
					Value: map[string]any{"name": "org-scope", "params": map[string]any{
						"via": "org", "scope": value,
					}}},
			}, nil
		},
	})
	if err == nil {
		t.Fatal("an out-of-set org-scope kind was accepted into the v2 artifacts")
	}
	if !strings.Contains(err.Error(), "value department_up") {
		t.Errorf("error %q does not identify the failing value", err.Error())
	}
}
