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

func patternCodesByStatus(status diagnostic.Status) map[string]bool {
	out := map[string]bool{}
	for _, d := range diagnostic.AllCodes() {
		if d.Namespace != diagnostic.NamespacePattern || d.Status != status {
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
	assertActiveCodesHaveRaisingSite(t, patternCodesByStatus(diagnostic.StatusActive), patternStatusNamingOnly)
}

// TestReservedPatternCodesHaveNoRaisingSite mirrors TestReservedAnalysisCodesHaveNoRaisingSite
// for PAT (cap-audit batch3b regression baseline).
func TestReservedPatternCodesHaveNoRaisingSite(t *testing.T) {
	assertReservedCodesHaveNoRaisingSite(t, patternCodesByStatus(diagnostic.StatusReserved), patternStatusNamingOnly)
}
