package conformance_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/conformance"
)

// emphasisSample is a minimal Business IR that compiles cleanly under the
// laravel + vue-tdesign pair the conformance runner uses. It carries a second
// field so probes have somewhere to aim that the list view does not display.
const emphasisSample = `version: "0.2"
app:
  name: probe
  title: Probe

entities:
  - name: Customer
    label: 客户
    fields:
      - { name: name, type: string, required: true, label: 名称 }
      - { name: tier, type: enum, values: [gold, silver], label: 等级 }
    patterns:
      - crud
`

// plainListView displays one column and nothing else, so any probe that only
// touches something the view does not show is a candidate inert value.
const plainListView = `version: "0.1"
app: probe
views:
  - id: customer.list.default
    entity: Customer
    kind: list
    columns:
      - { name: name, label: 基准 }
`

// writeBaseSample writes a compiling base sample into a temp dir.
func writeBaseSample(t *testing.T, business, presentation string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "business.ir.yaml"), []byte(business), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "presentation.yaml"), []byte(presentation), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

// labelPatch aims at the list column's label, which the x6 positive checks
// already exercise, so a passing result means the probe reached the artifacts.
func labelPatch(value any) ([]conformance.Patch, error) {
	return []conformance.Patch{{
		File:  "presentation.yaml",
		Op:    "replace",
		Path:  "/views/0/columns/0/label",
		Value: value,
	}}, nil
}

// TestCheckClosedSetCoverageAcceptsDistinctValues is the positive half: each
// value is a different label, so every artifact tree differs from the base and
// from its siblings.
func TestCheckClosedSetCoverageAcceptsDistinctValues(t *testing.T) {
	base := writeBaseSample(t, emphasisSample, plainListView)

	err := conformance.CheckClosedSetCoverage(base, "../../templates", conformance.ClosedSet{
		Name:   "column-label",
		Values: []any{"客户名称", "客户", "名称"},
		Inject: labelPatch,
	})
	if err != nil {
		t.Fatalf("distinct values rejected: %v", err)
	}
}

// TestCheckClosedSetCoverageRejectsInertValue is the negative half the task
// requires: a value that leaves the artifacts untouched must fail the check,
// because the compiler accepts it while nothing downstream can observe it.
func TestCheckClosedSetCoverageRejectsInertValue(t *testing.T) {
	base := writeBaseSample(t, emphasisSample, plainListView)

	// The base column is already labelled 基准, so "基准" is a legal value that
	// produces byte-identical output.
	err := conformance.CheckClosedSetCoverage(base, "../../templates", conformance.ClosedSet{
		Name:   "column-label",
		Values: []any{"基准", "客户"},
		Inject: labelPatch,
	})
	if err == nil {
		t.Fatal("a value that changes nothing was accepted")
	}
	if !strings.Contains(err.Error(), "changes nothing") {
		t.Errorf("error %q does not explain that the value is inert", err.Error())
	}
}

// TestCheckClosedSetCoverageRejectsIndistinguishableSiblings covers the other
// inert shape: two declared values that render identically, which means at most
// one of them is actually reachable. The collision is staged through Inject so
// the test pins the check's behaviour rather than a particular compiler quirk.
func TestCheckClosedSetCoverageRejectsIndistinguishableSiblings(t *testing.T) {
	base := writeBaseSample(t, emphasisSample, plainListView)

	err := conformance.CheckClosedSetCoverage(base, "../../templates", conformance.ClosedSet{
		Name:   "column-emphasis",
		Values: []any{"primary", "secondary"},
		// Both values inject the same label, so the trees collide even though
		// the declared values differ.
		Inject: func(any) ([]conformance.Patch, error) { return labelPatch("同一个标签") },
	})
	if err == nil {
		t.Fatal("two values with identical artifacts were accepted")
	}
	if !strings.Contains(err.Error(), "identical artifacts") {
		t.Errorf("error %q does not name the indistinguishable-values failure", err.Error())
	}
}

// TestCheckClosedSetCoverageReportsInjectFailure keeps a broken probe from
// being mistaken for an inert value.
func TestCheckClosedSetCoverageReportsInjectFailure(t *testing.T) {
	base := writeBaseSample(t, emphasisSample, plainListView)

	err := conformance.CheckClosedSetCoverage(base, "../../templates", conformance.ClosedSet{
		Name:   "column-label",
		Values: []any{"a", "b"},
		Inject: func(any) ([]conformance.Patch, error) {
			return nil, os.ErrInvalid
		},
	})
	if err == nil {
		t.Fatal("expected the inject failure to surface")
	}
	if !strings.Contains(err.Error(), "inject a") {
		t.Errorf("error %q does not identify the failing probe", err.Error())
	}
}

func TestCheckClosedSetCoverageValidatesInput(t *testing.T) {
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
			err := conformance.CheckClosedSetCoverage(t.TempDir(), "../../templates", tc.set)
			if err == nil {
				t.Fatalf("expected an error for %s", tc.name)
			}
			if !strings.Contains(err.Error(), tc.wantText) {
				t.Errorf("error %q does not mention %q", err.Error(), tc.wantText)
			}
		})
	}
}
