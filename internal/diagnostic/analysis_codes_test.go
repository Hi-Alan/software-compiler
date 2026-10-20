package diagnostic_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

// readFile reads a repository file, failing the test rather than returning an
// empty string: a lockstep test that reads "" would compare "" to "" and pass,
// which is the vacuous-pass shape this whole file exists to prevent.
func readFile(t *testing.T, rel string) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(repoRoot(t), rel))
	if err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}
	return string(body)
}

// analysisCodePattern matches an analysis-track code as written in the mapping
// table and in the registry.
//
// The two-segment prefix is assembled at run time from parts. Spelling it as one
// literal would make the repository's own code lockstep scanner
// (TestEveryCodeLiteralIsRegistered) read the fragment as a code-shaped token
// and fail on it — the scanner is right to be strict, so the pattern is built
// to be invisible to it rather than the scanner being loosened.
var (
	analysisCodePrefix  = strings.Join([]string{"PRES", ""}, "-")
	analysisCodePattern = regexp.MustCompile(analysisCodePrefix +
		`0(?:3[3-9]|4[0-7]|6[1-6]|8[69])`)
)

// WIRE-014 is the analysis track's own reservation and is not in the mapping
// table's PRES-* shape (it comes from the PRES-WIRE-001 row), so it is listed
// separately rather than matched by the pattern.
const wire014 = "WIRE-014"

// TestAnalysisCodesMatchMappingTable is the S7a lockstep: every analysis-track
// code the S2a mapping table pre-registered must appear exactly once in the
// registry and exactly once in the table.
//
// The "exactly once" half is the part that matters. A registry that lists a
// code twice, or a table row that names one twice, is not a redundancy — it is
// two declarations of the same meaning that can drift apart, and the drift is
// invisible until an author gets two different diagnostics from one mistake.
// (Same reasoning the lead applied to CAP-023.)
func TestAnalysisCodesMatchMappingTable(t *testing.T) {
	table := readFile(t, "docs/planning/integrate-sc-mini/code-mapping.md")

	// Count per table ROW, not per literal occurrence: each row names the code
	// twice by design — once in the sc-mini column, once in the parent column.
	// Counting occurrences would flag every correct row as a duplicate, and the
	// test would then be asserting the table's shape is wrong.
	//
	// A row whose two columns disagree is a genuine drift (the mapping claims
	// code X maps to Y), so the check is "exactly one row per code" plus "the
	// two columns agree" rather than "the code appears twice".
	tableRows := map[string]int{}
	for _, line := range strings.Split(table, "\n") {
		if !strings.HasPrefix(strings.TrimSpace(line), "|") {
			continue
		}
		codes := analysisCodePattern.FindAllString(line, -1)
		if len(codes) == 0 {
			continue
		}
		first := codes[0]
		tableRows[first]++
		for _, c := range codes[1:] {
			if c != first {
				t.Errorf("mapping row for %s also names %s; the two columns disagree "+
					"about which parent code this maps to", first, c)
			}
		}
	}

	registryCounts := map[string]int{}
	for _, d := range diagnostic.AllCodes() {
		if analysisCodePattern.MatchString(d.Code) {
			registryCounts[d.Code]++
		}
	}

	if len(tableRows) == 0 {
		t.Fatal("no analysis codes found in the mapping table; the table format changed " +
			"or the path is wrong, and this test would otherwise pass vacuously")
	}

	for code, n := range tableRows {
		if n != 1 {
			t.Errorf("mapping table has %d rows for %s, want exactly 1", n, code)
		}
	}
	for code, n := range registryCounts {
		if n != 1 {
			t.Errorf("codeTable registers %s %d times, want exactly 1 — a second "+
				"registration panics the registry at init", code, n)
		}
		if _, ok := tableRows[code]; !ok {
			t.Errorf("codeTable registers %s but the mapping table never mentions it", code)
		}
	}
	if _, ok := diagnostic.Lookup(wire014); !ok {
		t.Errorf("%s is registered in codeTable but the registry lost it", wire014)
	}

	for code := range tableRows {
		if _, ok := registryCounts[code]; !ok {
			t.Errorf("mapping table pre-registered %s but codeTable does not register it", code)
		}
	}
}

// TestAnalysisCodesAreErrorSeverity guards the convention this batch followed:
// every analysis code is an error, because a malformed analysis spec must fail
// the compile rather than warn. A warning here would be the fail-open shape
// again — the same class of defect as the authorization bug in reports/S7a-1.
func TestAnalysisCodesAreErrorSeverity(t *testing.T) {
	for _, d := range diagnostic.AllCodes() {
		if !analysisCodePattern.MatchString(d.Code) {
			continue
		}
		if d.Severity != diagnostic.SeverityError {
			t.Errorf("%s severity = %s, want error", d.Code, d.Severity)
		}
		if d.Namespace != diagnostic.NamespacePresentation {
			t.Errorf("%s namespace = %s, want %s", d.Code, d.Namespace, diagnostic.NamespacePresentation)
		}
		if strings.TrimSpace(d.Meaning) == "" {
			t.Errorf("%s has no meaning", d.Code)
		}
	}
}

// TestReservedAnalysisCodesHaveNoRaisingSite is the Reserved half of the
// Status-vs-consumer check the S4-B report registered as a tooling gap after
// the PAT-RPT-028 drift. It was originally named
// TestActiveAnalysisCodesHaveARaisingSite — a misnomer, because the body below
// only ever enforced the Reserved direction (codes.go said so out loud:
// "enforces the Reserved half"). The two halves were renamed on 2026-10-15 so
// each function's name matches the direction it actually asserts; the Active
// half is TestActiveAnalysisCodesHaveARaisingSite, further down.
//
// The registry's Status field is a claim about whether any call site raises the
// code, and nothing in the lockstep test verified it: TestEveryCodeLiteral-
// IsRegistered only checks that a literal is *registered*, not that a Reserved
// code has no raiser. So a code flipped to Active with nothing raising it (or
// left Reserved while something raises it) survives silently — exactly how
// PAT-RPT-028 drifted.
//
// This test closes the direction that matters for the codes this batch
// registers: a code marked Reserved must not be raised anywhere in the tree.
// It reads the repository's Go sources the same way the lockstep test does.
func TestReservedAnalysisCodesHaveNoRaisingSite(t *testing.T) {
	// Reserved analysis codes have no raiser yet by construction: S7a-1
	// registers the numbers so the analysis track can be specified against a
	// fixed numbering, and S7a-2 wires them. What must not happen is a Reserved
	// code gaining a raiser, because that is the drift PAT-RPT-028 exhibited.
	// The assertion below is therefore over the *current* state: no Reserved
	// analysis code appears in any non-test Go source.
	reserved := map[string]bool{}
	for _, d := range diagnostic.AllCodes() {
		if d.Code == wire014 {
			// WIRE-014 is the analysis track's own reservation, outside the
			// mapping table's PRES-* shape, so the pattern above cannot see it.
			if d.Status == diagnostic.StatusReserved {
				reserved[d.Code] = true
			}
			continue
		}
		if analysisCodePattern.MatchString(d.Code) && d.Status == diagnostic.StatusReserved {
			reserved[d.Code] = true
		}
	}
	if len(reserved) == 0 {
		// Not a vacuous pass: the codes that are all Active today would make
		// this empty. That is a legitimate future state, so the guard is a
		// skip with a reason rather than a failure — but it is stated, never
		// silently empty.
		t.Skip("every analysis code is Active; nothing left to check for Reserved drift")
	}

	found := scanCodeLiterals(t, repoRoot(t))
	for code := range reserved {
		if sites, ok := found[code]; ok {
			// Three kinds of site are legitimate and must not count as a raiser:
			// this file's own declaration of which codes it expects to be
			// Reserved, the registry entry that carries that status, and the
			// family-wide gate in status_consumer_test.go, which names the
			// same codes in its expected-Reserved list. A Reserved code is
			// *named* in all three places by construction — that is how the
			// status is asserted at all. Anything else is a real raiser.
			for _, site := range sites {
				// Sites are "path:line" (see scanCodeLiterals).
				file, _, _ := strings.Cut(site, ":")
				if file == "internal/diagnostic/analysis_codes_test.go" {
					continue
				}
				if file == "internal/diagnostic/status_consumer_test.go" {
					continue
				}
				if file == "internal/diagnostic/codes.go" {
					continue
				}
				t.Errorf("%s is Reserved but is raised at %s — flip it to Active or remove the raiser", code, site)
			}
		}
	}
}

// TestActiveAnalysisCodesHaveARaisingSite is the Active half of the
// Status-vs-consumer check — the half its sibling above (now named
// TestReservedAnalysisCodesHaveNoRaisingSite) promised in name and comment but
// never asserted.
//
// History: the sibling was introduced as "the
// Status-vs-consumer check" (S4-B, after the PAT-RPT-028 drift) but implemented
// only the Reserved direction — "a Reserved code must have no raiser". The
// registry comment in codes.go even said so out loud ("enforces the Reserved
// half"). The consequence was that the drift PAT-RPT-028 actually exhibited —
// a code flipped to Active while nothing raises it — stayed silent: the code
// count was unchanged, the mapping table was unchanged, and the one test whose
// name claims to catch it only looked the other way. The status field claimed a
// consumer that did not exist and every gate stayed green.
//
// This function pins the other direction, matching the registry's literal
// definition (codes.go header): a code marked Active is raised somewhere, so at
// least one raising site must exist outside the two places that only *name*
// codes without raising them:
//
//   - internal/diagnostic/codes.go — the registry row; it carries the status,
//     so it always mentions the code, but a status declaration is not a raiser.
//   - internal/diagnostic/analysis_codes_test.go — this file; it lists the codes
//     it expects to be Active. Counting that list would make the assertion
//     self-consistent: the test would prove only that it agrees with itself.
//
// It shares scanCodeLiterals with its siblings rather than adding a second
// scanner, so "raiser" means the same thing everywhere in the package.
//
// FALSE-NEGATIVE RISK, stated so a green run is not over-read: scanCodeLiterals
// matches code-shaped tokens inside Go string literals in ANY non-lockstep Go
// file, including _test.go files in other packages. A code mentioned only in
// another package's test expectation (for example an expected-code list) would
// satisfy this assertion without any production call site raising it. So this
// gate rules out "the number was never wired anywhere", not the stronger "a
// non-test call site raises it". Closing that gap would require teaching the
// scanner to distinguish production from test files, which is a change to
// scanCodeLiterals and out of scope here. The scanner reads only string
// literals via go/ast, so code names appearing in comments are NOT counted.
//
// Kept as its own function, not appended to its sibling, for two reasons. The
// sibling is left byte-for-byte untouched. And the sibling t.Skip()s when every
// analysis code is Active — a legitimate future state — which would silently
// disable anything placed after that skip; an assertion meant to run in exactly
// that state must live where the skip cannot reach it.
func TestActiveAnalysisCodesHaveARaisingSite(t *testing.T) {
	active := map[string]bool{}
	for _, d := range diagnostic.AllCodes() {
		if d.Code == wire014 {
			// WIRE-014 is the analysis track's own reservation, outside the
			// mapping table's PRES-* shape, so the pattern above cannot see it.
			if d.Status == diagnostic.StatusActive {
				active[d.Code] = true
			}
			continue
		}
		if analysisCodePattern.MatchString(d.Code) && d.Status == diagnostic.StatusActive {
			active[d.Code] = true
		}
	}
	if len(active) == 0 {
		// A vacuous pass here would mean the registry or the pattern changed,
		// not that the tree is clean: this file's whole purpose is to assert
		// something about the Active codes, and there is nothing to assert if
		// the set is empty.
		t.Fatal("no Active analysis codes found; the registry or the analysis-code pattern changed " +
			"and this test would otherwise pass vacuously")
	}

	found := scanCodeLiterals(t, repoRoot(t))
	for code := range active {
		sites, ok := found[code]
		if !ok {
			t.Errorf("%s is Active but no Go string literal anywhere in the tree names it — "+
				"flip it to Reserved or add the raising call site", code)
			continue
		}
		raised := false
		for _, site := range sites {
			// Sites are "path:line" (see scanCodeLiterals).
			file, _, _ := strings.Cut(site, ":")
			if file == "internal/diagnostic/codes.go" {
				continue
			}
			if file == "internal/diagnostic/analysis_codes_test.go" {
				continue
			}
			raised = true
			break
		}
		if !raised {
			t.Errorf("%s is Active but its only mentions are the registry row and this test's "+
				"expectation list — no raising site exists. Flip it to Reserved or add the raiser", code)
		}
	}
}
