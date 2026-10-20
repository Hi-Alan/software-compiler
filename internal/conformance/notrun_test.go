package conformance

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// The fourth scoring state (RFC-0032 §5): a manifest-switched-off layer block
// is neither a pass nor a skip. These tests pin both halves of that claim —
// the counting arithmetic, and the rule that derives a not_run from a
// targets.yaml entry.

// TestReportCountsNotRunSeparately pins the arithmetic: a not_run moves
// neither TierPassed nor TierSkipped, and each tier is counted independently.
// If not_run were folded into either count this test fails, which is the
// regression the RFC is guarding against (a `scenarios: false` entry reading
// as "zero skipped, zero failed").
func TestReportCountsNotRunSeparately(t *testing.T) {
	report := &Report{
		Checks: []string{
			"positive.normalize",
			"t1.target_verify.crm.laravel.build",
			"t2.behavior.crm.read_smoke",
		},
		Skipped: []SkippedCheck{
			{Check: "t2.behavior.crm.export", Reason: "scenario targets exclude this target", Required: true},
		},
		NotRun: []NotRunCheck{
			{Check: "t2.behavior.crm-gin", Reason: "manifest declares scenarios: false; the T2 block was not requested", Required: true},
		},
	}

	type counts struct{ passed, skipped, notRun int }
	want := map[int]counts{
		0: {passed: 1},
		1: {passed: 1},
		2: {passed: 1, skipped: 1, notRun: 1},
	}
	for tier, w := range want {
		if got := report.TierPassed(tier); got != w.passed {
			t.Errorf("T%d passed: want %d, got %d", tier, w.passed, got)
		}
		if got := report.TierSkipped(tier); got != w.skipped {
			t.Errorf("T%d skipped: want %d, got %d", tier, w.skipped, got)
		}
		if got := report.TierNotRun(tier); got != w.notRun {
			t.Errorf("T%d not_run: want %d, got %d", tier, w.notRun, got)
		}
	}

	// The three states partition the T2 records: one pass + one skip + one
	// not_run. A state disappearing into another would break the total.
	total := report.TierPassed(2) + report.TierSkipped(2) + report.TierNotRun(2)
	if total != 3 {
		t.Fatalf("T2 states must stay disjoint: pass+skip+not_run = %d, want 3", total)
	}
}

// TestCheckedInGinEntryIsNotRun locks the rule against the real manifest, not
// a hand-built struct: crm-gin is the registered `scenarios: false` gap and
// its T2 block must be reported as a required not_run. The crm entry is the
// control — the same sample with scenarios enabled produces no not_run.
func TestCheckedInGinEntryIsNotRun(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("..", "..", "conformance", "targets.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var manifest targetsManifest
	if err := yaml.Unmarshal(body, &manifest); err != nil {
		t.Fatalf("targets.yaml must parse: %v", err)
	}
	byID := map[string]targetEntry{}
	for _, entry := range manifest.Targets {
		byID[entry.ID] = entry
	}

	gin, ok := byID["crm-gin"]
	if !ok {
		t.Fatal("crm-gin entry is missing from conformance/targets.yaml")
	}
	got := gin.notRunChecks()
	if len(got) != 1 {
		t.Fatalf("crm-gin must declare exactly one not_run block, got %d: %+v", len(got), got)
	}
	block := got[0]
	if block.Check != "t2.behavior.crm-gin" {
		t.Errorf("not_run check ID: want t2.behavior.crm-gin, got %q", block.Check)
	}
	if tierOfCheck(block.Check) != 2 {
		t.Errorf("not_run must land in T2, got tier %d", tierOfCheck(block.Check))
	}
	if !block.Required {
		t.Error("crm-gin is a required entry; its not_run must be a declared coverage gap")
	}
	if !strings.Contains(block.Reason, "scenarios: false") {
		t.Errorf("reason must name the switch that caused the gap, got %q", block.Reason)
	}

	crm := byID["crm"]
	if !crm.Scenarios {
		t.Fatal("control entry crm must have scenarios enabled")
	}
	if extra := crm.notRunChecks(); len(extra) != 0 {
		t.Fatalf("an entry with scenarios: true must not be not_run: %+v", extra)
	}
}

// TestTargetNotRunCarriesEntryRequiredFlag: `required` is inherited from the
// entry (RFC-0032 §5.2 S6), so an optional entry's disabled block is still
// enumerated but not reported as a declared gap.
func TestTargetNotRunCarriesEntryRequiredFlag(t *testing.T) {
	optional := targetEntry{ID: "optional", Scenarios: false, Required: false}
	got := optional.notRunChecks()
	if len(got) != 1 || got[0].Required {
		t.Fatalf("an optional entry's not_run must not claim a required gap: %+v", got)
	}
	required := targetEntry{ID: "required", Scenarios: false, Required: true}
	if got := required.notRunChecks(); len(got) != 1 || !got[0].Required {
		t.Fatalf("a required entry's not_run must be marked required: %+v", got)
	}
}
