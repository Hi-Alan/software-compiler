package conformance

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Alan/SoftwareCompiler/internal/compile"
	render2 "github.com/Alan/SoftwareCompiler/internal/render/v2"
)

// The once-ABI golden check (T12a). A once file is seeded once and then owned
// by the developer (S2b); what keeps that contract honest over time is the
// ABI lock: the TIR subset the file's code depends on is extracted from the
// backend IR, normalized, and compared against a golden. A change to the
// subset — a column renamed, a key dropped — fails here instead of stranding
// the hand-written file against a schema it was never written for.
//
// The expectation's source is the TIR itself, re-extracted per compile; the
// golden pins the declaration the once file was written against. Neither
// side reads the once file's bytes, so the check cannot be satisfied by the
// very code it guards.

// normalizeOnceAbi renders the extraction as canonical JSON: the entries are
// already sorted by (overlay, kind), each entry's keys sorted, so two
// extractions compare bytewise.
func normalizeOnceAbi(entries []render2.OnceAbiEntry) ([]byte, error) {
	body, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(body, '\n'), nil
}

// compareOnceAbiGolden compares one extraction against a checked-in golden.
// A missing golden is an error — an ABI declaration with no recorded baseline
// is an unfinished registration, not a pass.
func compareOnceAbiGolden(goldenPath string, entries []render2.OnceAbiEntry) error {
	want, err := normalizeOnceAbi(entries)
	if err != nil {
		return err
	}
	got, err := os.ReadFile(goldenPath)
	if err != nil {
		return fmt.Errorf("once ABI golden missing or unreadable (%s): %w", goldenPath, err)
	}
	if string(got) != string(want) {
		return fmt.Errorf("once ABI drift: %s does not match the current TIR extraction\n--- golden\n%s--- extracted\n%s",
			goldenPath, got, want)
	}
	return nil
}

// onceAbiGoldenPath is where an entry's ABI golden lives, relative to the
// suite it belongs to. Deriving it from SuiteDir rather than the repository
// makes a custom suite self-contained: the same suite can sit anywhere and
// still find its own goldens.
func onceAbiGoldenPath(suiteDir, entryID string) string {
	return filepath.Join(suiteDir, "goldens", "targets", entryID+".once-abi.json")
}

// runOnceAbiChecks extracts the once-ABI subset of one compiled entry's
// backend target and compares it against the entry's golden. A target with
// no abi-declaring once entry produces no check — there is nothing to lock
// yet (the first real declaration is S5's service implementation) — and
// producing no check is honest: the count is visible in the report.
func runOnceAbiChecks(suiteDir string, entry targetEntry, result *compile.Result, targets map[string]*render2.Target, recordPass func(string)) error {
	backend := targets[entry.Backend]
	if backend == nil {
		return fmt.Errorf("once ABI: backend target %q not discovered", entry.Backend)
	}
	reg, err := render2.LoadRegistry(backend)
	if err != nil {
		return err
	}
	if result.BackendV2 == nil {
		return fmt.Errorf("once ABI: the compile produced no backend TIR")
	}
	entries, err := render2.ExtractOnceAbi(result.BackendV2, reg)
	if err != nil {
		return err
	}
	if len(entries) == 0 {
		return nil
	}
	goldenPath := onceAbiGoldenPath(suiteDir, entry.ID)
	if err := compareOnceAbiGolden(goldenPath, entries); err != nil {
		return err
	}
	recordPass(fmt.Sprintf("t1.once_abi.%s", entry.ID))
	return nil
}
