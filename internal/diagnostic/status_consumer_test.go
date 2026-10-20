package diagnostic_test

import (
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

// patternStatusNamingOnly lists files that name PAT codes for status bookkeeping
// but are not production raisers (mirrors analysis_codes_test.go allowlist).
var patternStatusNamingOnly = []string{
	"internal/diagnostic/codes.go",
	"internal/diagnostic/status_consumer_test.go",
}

// The KERN namespace uses the same naming-only allowlist as PAT: the registry
// and this file name codes for bookkeeping, they are not production raisers.
var kernelStatusNamingOnly = []string{
	"internal/diagnostic/codes.go",
	"internal/diagnostic/status_consumer_test.go",
}

// The PROC namespace uses the same naming-only allowlist as PAT and KERN: the
// registry and this file name codes for bookkeeping, they are not production
// raisers.
var processingStatusNamingOnly = []string{
	"internal/diagnostic/codes.go",
	"internal/diagnostic/status_consumer_test.go",
}

// The EXPR namespace uses the same naming-only allowlist as PAT, KERN and PROC:
// the registry and this file name codes for bookkeeping, they are not
// production raisers.
var expressionStatusNamingOnly = []string{
	"internal/diagnostic/codes.go",
	"internal/diagnostic/status_consumer_test.go",
}

// The CAP namespace uses the same naming-only allowlist as the other families:
// the registry and this file name codes for bookkeeping, they are not
// production raisers.
var capabilityStatusNamingOnly = []string{
	"internal/diagnostic/codes.go",
	"internal/diagnostic/status_consumer_test.go",
}

// The ACT namespace uses the same naming-only allowlist as the other families:
// the registry and this file name codes for bookkeeping, they are not
// production raisers.
var actionStatusNamingOnly = []string{
	"internal/diagnostic/codes.go",
	"internal/diagnostic/status_consumer_test.go",
}

// The I18N namespace uses the same naming-only allowlist as the other families:
// the registry and this file name codes for bookkeeping, they are not
// production raisers.
var i18nStatusNamingOnly = []string{
	"internal/diagnostic/codes.go",
	"internal/diagnostic/status_consumer_test.go",
}

// The WIRE namespace uses the same naming-only allowlist as PAT, plus
// analysis_codes_test.go: that file declares WIRE-014 as the analysis track's
// own reservation (const wire014) so the PRES mapping-table lockstep can see
// it. That declaration names the code, it does not raise it.
var wireStatusNamingOnly = []string{
	"internal/diagnostic/codes.go",
	"internal/diagnostic/status_consumer_test.go",
	"internal/diagnostic/analysis_codes_test.go",
}

// The PRES namespace uses the same naming-only allowlist as PAT. The family is
// checked whole, including the PRES-PROJ-* subsegment.
var presentationStatusNamingOnly = []string{
	"internal/diagnostic/codes.go",
	"internal/diagnostic/status_consumer_test.go",
}

func codesByStatus(ns diagnostic.Namespace, status diagnostic.Status) map[string]bool {
	out := map[string]bool{}
	for _, d := range diagnostic.AllCodes() {
		if d.Namespace != ns || d.Status != status {
			continue
		}
		out[d.Code] = true
	}
	return out
}

func isNamingOnlySite(file string, allow []string) bool {
	for _, a := range allow {
		if file == a {
			return true
		}
	}
	return false
}

func assertActiveCodesHaveRaisingSite(t *testing.T, active map[string]bool, namingOnly []string) {
	t.Helper()
	if len(active) == 0 {
		t.Fatal("no Active codes in set; vacuous pass")
	}
	found := scanCodeLiterals(t, repoRoot(t))
	for code := range active {
		sites, ok := found[code]
		if !ok {
			t.Errorf("%s is Active but no Go string literal names it — flip to Reserved or add a raiser", code)
			continue
		}
		raised := false
		for _, site := range sites {
			file, _, _ := strings.Cut(site, ":")
			if isNamingOnlySite(file, namingOnly) {
				continue
			}
			raised = true
			break
		}
		if !raised {
			t.Errorf("%s is Active but only named in registry/tests — add a production raiser or flip to Reserved", code)
		}
	}
}

func assertReservedCodesHaveNoRaisingSite(t *testing.T, reserved map[string]bool, namingOnly []string) {
	t.Helper()
	if len(reserved) == 0 {
		t.Skip("no Reserved PAT codes; nothing to check")
	}
	found := scanCodeLiterals(t, repoRoot(t))
	for code := range reserved {
		sites, ok := found[code]
		if !ok {
			continue
		}
		for _, site := range sites {
			file, _, _ := strings.Cut(site, ":")
			if isNamingOnlySite(file, namingOnly) {
				continue
			}
			t.Errorf("%s is Reserved but is raised at %s — flip to Active or remove the raiser", code, site)
		}
	}
}

// TestActivePatternCodesHaveARaisingSite mirrors TestActiveAnalysisCodesHaveARaisingSite
// for the PAT namespace (spec/06 §5.3.2 D4 SHOULD).
func TestActivePatternCodesHaveARaisingSite(t *testing.T) {
	assertActiveCodesHaveRaisingSite(t, codesByStatus(diagnostic.NamespacePattern, diagnostic.StatusActive), patternStatusNamingOnly)
}

// TestReservedPatternCodesHaveNoRaisingSite mirrors TestReservedAnalysisCodesHaveNoRaisingSite
// for PAT (cap-audit batch3b regression baseline).
func TestReservedPatternCodesHaveNoRaisingSite(t *testing.T) {
	assertReservedCodesHaveNoRaisingSite(t, codesByStatus(diagnostic.NamespacePattern, diagnostic.StatusReserved), patternStatusNamingOnly)
}

// TestActiveKernelCodesHaveARaisingSite applies the same gate to the KERN
// namespace (spec/06 §5.3.2 D4; cap-audit impl-15).
func TestActiveKernelCodesHaveARaisingSite(t *testing.T) {
	assertActiveCodesHaveRaisingSite(t, codesByStatus(diagnostic.NamespaceKernel, diagnostic.StatusActive), kernelStatusNamingOnly)
}

// TestReservedKernelCodesHaveNoRaisingSite is the reserved half of the KERN
// gate. Every KERN code is Active today, so the test skips with an explicit
// reason instead of passing vacuously; it starts policing D3 the moment a
// reserved KERN code lands.
func TestReservedKernelCodesHaveNoRaisingSite(t *testing.T) {
	reserved := codesByStatus(diagnostic.NamespaceKernel, diagnostic.StatusReserved)
	if len(reserved) == 0 {
		t.Skip("no Reserved KERN codes: every KERN code is Active today (nothing for D3 to check)")
	}
	assertReservedCodesHaveNoRaisingSite(t, reserved, kernelStatusNamingOnly)
}

// TestActiveProcessingCodesHaveARaisingSite applies the same gate to the PROC
// namespace (spec/06 §5.3.2 D2; cap-audit impl-16).
func TestActiveProcessingCodesHaveARaisingSite(t *testing.T) {
	assertActiveCodesHaveRaisingSite(t, codesByStatus(diagnostic.NamespaceProcessing, diagnostic.StatusActive), processingStatusNamingOnly)
}

// TestReservedProcessingCodesHaveNoRaisingSite is the reserved half of the PROC
// gate. PROC-003 is reserved today (Normalize has no warning channel), so D3
// must actually run. An empty reserved set is a failure rather than a skip: it
// would mean PROC-003 was flipped without the Normalize channel the code table
// requires, and the gate would silently stop policing it.
func TestReservedProcessingCodesHaveNoRaisingSite(t *testing.T) {
	reserved := codesByStatus(diagnostic.NamespaceProcessing, diagnostic.StatusReserved)
	if len(reserved) == 0 {
		t.Fatal("no Reserved PROC codes: PROC-003 must stay reserved until Normalize reports defaults")
	}
	assertReservedCodesHaveNoRaisingSite(t, reserved, processingStatusNamingOnly)
}

// TestActiveExpressionCodesHaveARaisingSite applies the same gate to the EXPR
// namespace (spec/06 §5.3.2 D2; cap-audit impl-17).
func TestActiveExpressionCodesHaveARaisingSite(t *testing.T) {
	assertActiveCodesHaveRaisingSite(t, codesByStatus(diagnostic.NamespaceExpression, diagnostic.StatusActive), expressionStatusNamingOnly)
}

// TestReservedExpressionCodesHaveNoRaisingSite is the reserved half of the EXPR
// gate. Every EXPR code is Active today, so the test skips with an explicit
// reason instead of passing vacuously; it starts policing D3 the moment a
// reserved EXPR code lands.
func TestReservedExpressionCodesHaveNoRaisingSite(t *testing.T) {
	reserved := codesByStatus(diagnostic.NamespaceExpression, diagnostic.StatusReserved)
	if len(reserved) == 0 {
		t.Skip("no Reserved EXPR codes: every EXPR code is Active today (nothing for D3 to check)")
	}
	assertReservedCodesHaveNoRaisingSite(t, reserved, expressionStatusNamingOnly)
}

// TestActiveCapabilityCodesHaveARaisingSite applies the same gate to the CAP
// namespace (spec/06 §5.3.2 D2; cap-audit impl-18).
func TestActiveCapabilityCodesHaveARaisingSite(t *testing.T) {
	assertActiveCodesHaveRaisingSite(t, codesByStatus(diagnostic.NamespaceCapability, diagnostic.StatusActive), capabilityStatusNamingOnly)
}

// TestReservedCapabilityCodesHaveNoRaisingSite is the reserved half of the CAP
// gate. CAP-008/009/010 are reserved today (constructed away by RFC-0019/0020),
// so D3 must actually run. An empty reserved set is a failure rather than a
// skip (mirrors the PROC-003 guard): it would mean those codes were flipped
// without the declaring preconditions they wait on.
func TestReservedCapabilityCodesHaveNoRaisingSite(t *testing.T) {
	reserved := codesByStatus(diagnostic.NamespaceCapability, diagnostic.StatusReserved)
	if len(reserved) == 0 {
		t.Fatal("no Reserved CAP codes: CAP-008/009/010 must stay reserved until their constructing preconditions exist")
	}
	for _, code := range []string{"CAP-008", "CAP-009", "CAP-010"} {
		if !reserved[code] {
			t.Errorf("%s is no longer Reserved; record the flip in a closeout before shrinking this guard", code)
		}
	}
	assertReservedCodesHaveNoRaisingSite(t, reserved, capabilityStatusNamingOnly)
}

// TestActiveActionCodesHaveARaisingSite applies the same gate to the ACT
// namespace (spec/06 §5.3.2 D2; cap-audit impl-19).
func TestActiveActionCodesHaveARaisingSite(t *testing.T) {
	assertActiveCodesHaveRaisingSite(t, codesByStatus(diagnostic.NamespaceAction, diagnostic.StatusActive), actionStatusNamingOnly)
}

// TestReservedActionCodesHaveNoRaisingSite is the reserved half of the ACT
// gate. Every ACT code is Active today (ACT-001/002 are the only merge-conflict
// codes), so the test skips with an explicit reason instead of passing
// vacuously; it starts policing D3 the moment a reserved ACT code lands.
func TestReservedActionCodesHaveNoRaisingSite(t *testing.T) {
	reserved := codesByStatus(diagnostic.NamespaceAction, diagnostic.StatusReserved)
	if len(reserved) == 0 {
		t.Skip("no Reserved ACT codes: every ACT code is Active today (nothing for D3 to check)")
	}
	assertReservedCodesHaveNoRaisingSite(t, reserved, actionStatusNamingOnly)
}

// TestActiveI18NCodesHaveARaisingSite applies the same gate to the I18N
// namespace (spec/06 §5.3.2 D2; cap-audit impl-20, the final family in the
// GAP-INFRA-7 roll).
func TestActiveI18NCodesHaveARaisingSite(t *testing.T) {
	assertActiveCodesHaveRaisingSite(t, codesByStatus(diagnostic.NamespaceI18N, diagnostic.StatusActive), i18nStatusNamingOnly)
}

// TestReservedI18NCodesHaveNoRaisingSite is the reserved half of the I18N
// gate. I18N-001 and I18N-007 are reserved today (RFC-0007 §11.3 and §11.2
// constructed their conditions away), so D3 must actually run. An empty
// reserved set is a failure rather than a skip (mirrors the CAP guard): it
// would mean those numbers were flipped without the declaring preconditions
// they wait on, and the gate would silently stop policing them.
func TestReservedI18NCodesHaveNoRaisingSite(t *testing.T) {
	reserved := codesByStatus(diagnostic.NamespaceI18N, diagnostic.StatusReserved)
	if len(reserved) == 0 {
		t.Fatal("no Reserved I18N codes: I18N-001/007 must stay reserved until the conditions RFC-0007 constructed away come back")
	}
	for _, code := range []string{"I18N-001", "I18N-007"} {
		if !reserved[code] {
			t.Errorf("%s is no longer Reserved; record the flip in a closeout before shrinking this guard", code)
		}
	}
	assertReservedCodesHaveNoRaisingSite(t, reserved, i18nStatusNamingOnly)
}

// TestActiveWireCodesHaveARaisingSite applies the same gate to the WIRE
// namespace (spec/06 §5.3.2 D2/D4; cap-audit impl-36).
func TestActiveWireCodesHaveARaisingSite(t *testing.T) {
	assertActiveCodesHaveRaisingSite(t, codesByStatus(diagnostic.NamespaceWire, diagnostic.StatusActive), wireStatusNamingOnly)
}

// TestReservedWireCodesHaveNoRaisingSite is the reserved half of the WIRE
// gate. WIRE-014 is reserved today (the hidden-field consumption refusal has
// no raiser), so D3 must actually run. An empty reserved set is a failure
// rather than a skip: it would mean WIRE-014 was flipped without the raising
// call site the code table requires.
func TestReservedWireCodesHaveNoRaisingSite(t *testing.T) {
	reserved := codesByStatus(diagnostic.NamespaceWire, diagnostic.StatusReserved)
	if len(reserved) == 0 {
		t.Fatal("no Reserved WIRE codes: WIRE-014 must stay reserved until the hidden-field refusal has a raiser")
	}
	if !reserved["WIRE-014"] {
		t.Errorf("WIRE-014 is no longer Reserved; record the flip in a closeout before shrinking this guard")
	}
	assertReservedCodesHaveNoRaisingSite(t, reserved, wireStatusNamingOnly)
}

// TestActivePresentationCodesHaveARaisingSite applies the same gate to the
// whole PRES namespace, including the PRES-PROJ-* subsegment (spec/06 §5.3.2
// D2/D4; cap-audit impl-36). The analysis-track PRES codes are additionally
// pinned by analysis_codes_test.go; this gate is family-wide and does not
// replace that mapping-table lockstep.
func TestActivePresentationCodesHaveARaisingSite(t *testing.T) {
	assertActiveCodesHaveRaisingSite(t, codesByStatus(diagnostic.NamespacePresentation, diagnostic.StatusActive), presentationStatusNamingOnly)
}

// TestReservedPresentationCodesHaveNoRaisingSite is the reserved half of the
// PRES gate. PRES-040 and PRES-PROJ-005/006/007 are reserved today, so D3
// must actually run. An empty reserved set is a failure rather than a skip:
// it would mean those codes were flipped without the raising call sites their
// conditions require.
func TestReservedPresentationCodesHaveNoRaisingSite(t *testing.T) {
	reserved := codesByStatus(diagnostic.NamespacePresentation, diagnostic.StatusReserved)
	if len(reserved) == 0 {
		t.Fatal("no Reserved PRES codes: PRES-040/PRES-PROJ-005/006/007 must stay reserved until their raisers exist")
	}
	for _, code := range []string{"PRES-040", "PRES-PROJ-005", "PRES-PROJ-006", "PRES-PROJ-007"} {
		if !reserved[code] {
			t.Errorf("%s is no longer Reserved; record the flip in a closeout before shrinking this guard", code)
		}
	}
	assertReservedCodesHaveNoRaisingSite(t, reserved, presentationStatusNamingOnly)
}
