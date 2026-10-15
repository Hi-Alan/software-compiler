package conformance_test

import (
	"os"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/conformance"
)

// Mechanism-level negative coverage for the closed-set check on the v2 entry
// point (S3d pre-cutover batch).
//
// Why this file exists: the four negative tests in closedset_test.go cover the
// check's own failure modes — a value that changes nothing, two values that
// render identically, a probe that breaks, and malformed input — but all of
// them run through CheckClosedSetCoverage, the v1 entry point. S3d batch B
// deletes internal/tir + internal/pass + internal/render/pipeline, and with
// them those four tests. Nothing on the v2 side replaces them: the v2 suites
// (closedset_v2_test.go, closedset_v2_authz_test.go) only prove that each value
// of a *concrete* closed set changes the .v2 IR artifacts, and that out-of-set
// values are refused. None of them asks whether the check itself can still tell
// an inert value from a live one. Deleting v1 without this file would leave the
// mechanism green and empty.
//
// The v1 tests' fixtures cannot be reused verbatim: they patch
// presentation.yaml, which the v2 pipeline never reads (runV2 in
// internal/compile/compile.go does not consume it — "PS 接入 v2" is still an
// open pending batch, S3d-PROGRESS §15 item 9). So these tests use the same
// v2-consumable sample the registered sets use (v2ConstraintKindSample with
// writeV2Sample / probePatches), which keeps them honest about what the v2
// pipeline actually reads.

// TestV2ClosedSetCoverageRejectsInertValue is the v2 counterpart of
// TestCheckClosedSetCoverageRejectsInertValue: a value that leaves the
// artifacts untouched must fail the check, because the compiler accepts it
// while nothing downstream can observe it.
func TestV2ClosedSetCoverageRejectsInertValue(t *testing.T) {
	base := writeV2Sample(t, v2ConstraintKindSample)

	// The base sample's probe field is already declared type: boolean, so
	// re-declaring boolean is a legal declaration that produces byte-identical
	// .v2 IR. This is the v2 spelling of the v1 test's "the base column is
	// already labelled 基准" inert value, and it is the same inertness the
	// registered constraint-kind set documents: closedset_v2_test.go records
	// that the boolean field type emits no constraint kind of its own.
	err := conformance.CheckV2ClosedSetCoverage(base, "../../templates", conformance.ClosedSet{
		Name:   "v2.probe_field_type",
		Values: []any{"boolean", "string"},
		Inject: func(value any) ([]conformance.Patch, error) {
			return probePatches(map[string]any{"type": value}), nil
		},
	})
	if err == nil {
		t.Fatal("a value that changes nothing was accepted by the v2 entry point")
	}
	if !strings.Contains(err.Error(), "changes nothing") {
		t.Errorf("error %q does not explain that the value is inert", err.Error())
	}
}

// TestV2ClosedSetCoverageRejectsIndistinguishableSiblings is the v2 counterpart
// of TestCheckClosedSetCoverageRejectsIndistinguishableSiblings: two declared
// values that lower to the same artifacts, which means at most one of them is
// actually reachable. The collision is staged through Inject so the test pins
// the check's behaviour rather than a particular lowering quirk.
func TestV2ClosedSetCoverageRejectsIndistinguishableSiblings(t *testing.T) {
	base := writeV2Sample(t, v2ConstraintKindSample)

	err := conformance.CheckV2ClosedSetCoverage(base, "../../templates", conformance.ClosedSet{
		Name:   "v2.probe_field_emphasis",
		Values: []any{"primary", "secondary"},
		// Both values inject the same field type, so the trees collide even
		// though the declared values differ. The injected type differs from the
		// base sample's boolean, so the failure reported is the sibling
		// collision and not the inert-value one — otherwise this test would
		// pass for the wrong reason.
		Inject: func(any) ([]conformance.Patch, error) {
			return probePatches(map[string]any{"type": "string"}), nil
		},
	})
	if err == nil {
		t.Fatal("two values with identical artifacts were accepted by the v2 entry point")
	}
	if !strings.Contains(err.Error(), "identical artifacts") {
		t.Errorf("error %q does not name the indistinguishable-values failure", err.Error())
	}
}

// TestV2ClosedSetCoverageReportsInjectFailure keeps a broken probe from being
// mistaken for an inert value on the v2 entry point: the failure must name the
// probe, not the inertness.
func TestV2ClosedSetCoverageReportsInjectFailure(t *testing.T) {
	base := writeV2Sample(t, v2ConstraintKindSample)

	err := conformance.CheckV2ClosedSetCoverage(base, "../../templates", conformance.ClosedSet{
		Name:   "v2.probe_field_type",
		Values: []any{"a", "b"},
		Inject: func(any) ([]conformance.Patch, error) {
			return nil, os.ErrInvalid
		},
	})
	if err == nil {
		t.Fatal("expected the inject failure to surface from the v2 entry point")
	}
	if !strings.Contains(err.Error(), "inject a") {
		t.Errorf("error %q does not identify the failing probe", err.Error())
	}
}

// TestV2ClosedSetCoverageValidatesInput is the v2 counterpart of
// TestCheckClosedSetCoverageValidatesInput: a malformed set is refused before
// anything is compiled, so the v2 entry point cannot be driven with a set that
// would make the comparison vacuous.
func TestV2ClosedSetCoverageValidatesInput(t *testing.T) {
	noop := func(any) ([]conformance.Patch, error) { return nil, nil }
	cases := []struct {
		name     string
		set      conformance.ClosedSet
		wantText string
	}{
		{
			name:     "missing name",
			set:      conformance.ClosedSet{Values: []any{"a", "b"}, Inject: noop},
			wantText: "missing a name",
		},
		{
			name:     "single value",
			set:      conformance.ClosedSet{Name: "s", Values: []any{"a"}, Inject: noop},
			wantText: "at least two values",
		},
		{
			name:     "no inject",
			set:      conformance.ClosedSet{Name: "s", Values: []any{"a", "b"}},
			wantText: "no inject function",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := conformance.CheckV2ClosedSetCoverage(t.TempDir(), "../../templates", tc.set)
			if err == nil {
				t.Fatalf("expected an error for %s", tc.name)
			}
			if !strings.Contains(err.Error(), tc.wantText) {
				t.Errorf("error %q does not mention %q", err.Error(), tc.wantText)
			}
		})
	}
}
