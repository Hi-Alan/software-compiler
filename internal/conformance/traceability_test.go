package conformance_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/compile"
	"github.com/Alan/SoftwareCompiler/internal/trace"
)

// TestLocatableDiagnosticsHaveSourceRef enforces the MDA traceability
// requirement (theory/mda/02-traceability.md) on the diagnostic leg: every
// locatable diagnostic (one that carries a Location) MUST also carry a
// non-nil SourceRef pointing back to the originating element. This is the
// analysis -> diagnostic leg of end-to-end traceability and is pipeline-
// independent, so it exercises the v2 pipeline (the only remaining pipeline
// after the S3d batch B v1 deletion).
//
// The v1-specific legs — the model -> IR traceability over the v1 BackendIR /
// FrontendIR (TestTraceabilityMandatory, TestFieldAuthorizationSourceRefIsNot
// Vacuous, checkBackendTrace, checkFrontendTrace) — were removed in the S3d
// batch B because their *tir.BackendIR / *tir.FrontendIR types no longer
// exist. The v2 IR SourceRef coverage is tracked separately as a follow-up.
func TestLocatableDiagnosticsHaveSourceRef(t *testing.T) {
	for _, root := range []string{"../../conformance/level-1/negative", "../../conformance/level-2/negative"} {
		entries, err := os.ReadDir(root)
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			name := filepath.Base(root) + "/" + entry.Name()
			t.Run(name, func(t *testing.T) {
				result, _ := compile.Check(filepath.Join(root, entry.Name(), "input"))
				if result == nil {
					t.Fatal("check returned no result")
				}
				for _, diag := range result.Diagnostics {
					if diag.Location != "" && (diag.Source == nil || (diag.Source.Element == "" && diag.Source.Document == "")) {
						t.Errorf("%s at %s has no SourceRef", diag.Code, diag.Location)
					}
				}
			})
		}
	}
}

func hasSource(s *trace.SourceRef, _ string, _ string) bool {
	return s != nil && s.Element != ""
}

func missing(kind, name string) string {
	return fmt.Sprintf("%s %q is missing a SourceRef", kind, name)
}
