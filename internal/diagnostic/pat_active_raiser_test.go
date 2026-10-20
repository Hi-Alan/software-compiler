package diagnostic_test

import (
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

// TestActivePatternCodesHaveARaisingSite mirrors TestActiveAnalysisCodesHaveARaisingSite
// for the PAT namespace (spec/06 §5.3.2 D4 SHOULD).
func TestActivePatternCodesHaveARaisingSite(t *testing.T) {
	active := map[string]bool{}
	for _, d := range diagnostic.AllCodes() {
		if d.Namespace != diagnostic.NamespacePattern || d.Status != diagnostic.StatusActive {
			continue
		}
		active[d.Code] = true
	}
	if len(active) == 0 {
		t.Fatal("no Active PAT codes found")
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
			if file == "internal/diagnostic/codes.go" {
				continue
			}
			if file == "internal/diagnostic/pat_active_raiser_test.go" {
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
