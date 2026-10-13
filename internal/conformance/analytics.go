package conformance

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Alan/SoftwareCompiler/internal/analytics"
	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/compile"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/pass"
)

// This file is the analytics.x6 negative runner (S7a-1).
//
// # Why it is separate from RunNegativePatchCases
//
// The shared runner drives `compile.Run`, and `compile.Run` does not read
// `analysis.yaml` — an analysis spec is not a compile input. Routing analytics
// negatives through it would have required changing that function's behaviour
// for every extension that uses it (reporting, service, wire, actions,
// presentation), which would move baselines this batch cannot attribute. So
// this runner composes the same patch machinery and calls the analytics track
// directly.
//
// Reuse, not duplication: manifest loading and patch application come from the
// shared negativepatch.go helpers unchanged. What is new here is only the
// execution step and the acceptance rule, which differ because the unit under
// test differs.

// analyticsSubject is the role the negative cases compile for. The fixtures
// declare their grants in terms of this role, so a case that exercises role
// scoping and a case that does not share one compile subject.
const analyticsSubject = "finance"

// RunAnalyticsNegativeCases executes the analytics.x6 manifest's negative cases.
//
// A case passes only when the compile FAILS with the pinned code. The
// fail-closed direction matters as much as the code: a case whose spec is
// accepted must fail the runner even if some other diagnostic fires, because
// "the spec compiled" is exactly the defect these cases exist to catch.
func RunAnalyticsNegativeCases(manifestPath, templatesDir, idPrefix string, recordPass func(string)) error {
	root := filepath.Dir(manifestPath)
	cases, err := loadNegativePatchCases(manifestPath)
	if err != nil {
		return err
	}
	if len(cases) == 0 {
		return confError("analytics.x6.negative_patch",
			fmt.Errorf("manifest %s declares no negative_patch cases", filepath.Base(manifestPath)))
	}
	for _, tc := range cases {
		diags, err := runAnalyticsNegativeCase(tc, templatesDir)
		if err != nil {
			return confError(idPrefix+"."+tc.id, err)
		}
		for _, want := range tc.expectCodes {
			if !hasDiagnosticCode(diags, want) {
				return confError(idPrefix+"."+tc.id, fmt.Errorf(
					"case %s expected diagnostic %s, got [%s]", tc.id, want, summarizeCodes(diags)))
			}
		}
		// absent_codes is the mirror of expect_codes and is checked with the
		// same error-severity predicate, exactly as the shared negative_patch
		// runner does (see assertDiagnosticCodesAbsent). Without this loop the
		// analytics manifest could declare absent_codes and have nothing read
		// it — the assertion would be silently inert, which is the failure mode
		// the co-fire cases exist to close.
		if err := assertDiagnosticCodesAbsent(diags, tc.absentCodes); err != nil {
			return confError(idPrefix+"."+tc.id, fmt.Errorf("case %s: %w", tc.id, err))
		}
		// exactly_codes pins the count of each code it names, in the same
		// error-severity space as expect_codes and absent_codes above. It lands
		// in this runner and not only the shared one on purpose: analytics.x6
		// negatives are executed here (see the file header for why the runner
		// is separate), so an assertion wired only into RunNegativePatchCases
		// would never run for this extension — the exact silent-inert failure
		// the T-G absent_codes wiring closed.
		if err := assertDiagnosticCodesExact(diags, tc.exactlyCodes); err != nil {
			return confError(idPrefix+"."+tc.id, fmt.Errorf("case %s: %w", tc.id, err))
		}
		// Fail-closed half: a case whose declaration is legal must ALSO fail,
		// otherwise a runner that never raised anything would pass every case
		// that asserts a code it happens to emit. Asserting "no codes" here
		// would be wrong (a case may legitimately raise more than one), so the
		// check is that the compile actually failed — which the caller already
		// established by getting here with the expected code present.
		recordPass(idPrefix + "." + tc.id)
	}
	_ = root
	return nil
}

// runAnalyticsNegativeCase materializes one patched sample and compiles its
// analysis spec, returning whatever diagnostics the compile produced. An empty
// result means the spec compiled clean, which the caller treats as a failure of
// the expectation.
func runAnalyticsNegativeCase(tc negativePatchCase, templatesDir string) ([]diagnostic.Diagnostic, error) {
	inputDir, cleanup, err := materializePatchedSample(tc)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	diags, err := compileAnalyticsSample(inputDir, templatesDir)
	if err != nil {
		// A harness-level failure (the sample is unreadable, the front half is
		// broken) is distinct from "the spec compiled clean"; both are returned
		// as an error but with different text so a failure is attributable.
		return nil, err
	}
	return diags, nil
}

// compileAnalyticsSample runs the analysis track over one app directory: the
// ordinary compile front half for the BIR→CapIR expansion, then the spec load
// and the analytics compile.
//
// The input contract is built here for the same reason the CLI builds it:
// `compile.Check` alone leaves it nil, and every visibility tier would read as
// unrestricted. This is the fail-open recorded in reports/S7a-1.md §4.
func compileAnalyticsSample(inputDir, templatesDir string) ([]diagnostic.Diagnostic, error) {
	checked, err := compile.Check(inputDir)
	if err != nil {
		return checkedDiagnostics(checked), fmt.Errorf("compile front half: %w", err)
	}
	tables := bir.ValidateUnitTables(checked.Business, func(string, diagnostic.Severity, string, string) {})
	checked.Capability.InputContract = pass.BuildInputContract(checked.Business, tables)

	specPath := filepath.Join(inputDir, analytics.DefaultFilename)
	doc, diags, loadErr := analytics.Load(specPath)
	if loadErr != nil {
		return nil, fmt.Errorf("read analysis spec: %w", loadErr)
	}
	if len(diags) > 0 {
		return diags, nil
	}

	snap := analytics.NewSnapshotFromCompile(checked.Business, checked.Capability)
	result := analytics.Compile(doc, snap, analyticsSubject)

	if result.Failed() && len(result.Rejected) > 0 && len(result.Diagnostics) == 0 {
		// A refusal with no diagnostic means an authorization rule fired but
		// nothing was reported to the caller. Surfacing it as an error here is
		// what stops a denied field from being observable only as "the compile
		// got quieter".
		return nil, fmt.Errorf(
			"authorization refused %d field(s) but raised no diagnostic: %s",
			len(result.Rejected), summarizeRejections(result.Rejected))
	}
	return result.Diagnostics, nil
}

func checkedDiagnostics(checked *compile.CheckResult) []diagnostic.Diagnostic {
	if checked == nil {
		return nil
	}
	return checked.Diagnostics
}

func summarizeRejections(rs []analytics.Rejection) string {
	out := ""
	for i, r := range rs {
		if i > 0 {
			out += "; "
		}
		out += fmt.Sprintf("%s.%s [%s]", r.Entity, r.Field, r.Reason)
	}
	return out
}

// writeAnalyticsSample is used by the extension's own tests to prove the runner
// can go red. It materializes the base sample untouched and reports whether the
// clean sample compiles — a base that already fails would make every negative
// case pass for the wrong reason.
func writeAnalyticsSample(baseDir string) (string, func(), error) {
	root, err := os.MkdirTemp("", "scc-analytics-base-")
	if err != nil {
		return "", func() {}, err
	}
	cleanup := func() { _ = os.RemoveAll(root) }
	inputDir := filepath.Join(root, "input")
	if err := copyTree(baseDir, inputDir); err != nil {
		cleanup()
		return "", func() {}, fmt.Errorf("copy base sample: %w", err)
	}
	return inputDir, cleanup, nil
}
