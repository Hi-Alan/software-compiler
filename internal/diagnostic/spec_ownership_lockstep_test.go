package diagnostic_test

import (
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

// spec/11 §5 is the Condition landing point for the presentation chapter's
// codes. This test pins the two directions that matter: every code the table
// names is registered and Active (a reserved code has no Condition to land),
// and the codes this batch registered as chapter-owned cannot disappear from
// the table without the test going red.
var spec11CodeRow = regexp.MustCompile("^\\|\\s*`([A-Z][A-Z0-9-]+)`\\s*\\|")

func TestSpec11ConditionTableMatchesRegistry(t *testing.T) {
	spec := readFile(t, "spec/11-presentation-authoring.md")
	listed := parseConditionTable(t, spec, "| Code | Severity | 本章 Condition |")
	if len(listed) < 15 {
		t.Fatalf("parsed %d code rows from spec/11 §5; the table shape changed and the lockstep is vacuous", len(listed))
	}

	for _, code := range sortedStrings(listed) {
		def, ok := diagnostic.Lookup(code)
		if !ok {
			t.Errorf("spec/11 §5 names %s, which is not registered in the machine table", code)
			continue
		}
		if def.Status != diagnostic.StatusActive {
			t.Errorf("spec/11 §5 names %s as a Condition, but the machine table marks it %s", code, def.Status)
		}
	}

	// The rows added when PRES-032 took on the linkage query face and PRES-003/
	// PRES-015 got their ownership landing point. Dropping one of these rows
	// would leave a raised code with no Condition a reader can find.
	for _, code := range []string{"PRES-003", "PRES-015", "PRES-032"} {
		if !listed[code] {
			t.Errorf("spec/11 §5 no longer owns %s; the chapter raises it in code and must carry its Condition", code)
		}
	}
}

// parseConditionTable reads one markdown table starting at marker and returns
// every code in its first column. The table ends at a blank line.
func parseConditionTable(t *testing.T, spec, marker string) map[string]bool {
	t.Helper()
	start := strings.Index(spec, marker)
	if start < 0 {
		t.Fatalf("spec no longer carries the %q table", marker)
	}
	out := map[string]bool{}
	for _, line := range strings.Split(spec[start:], "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			break
		}
		if !strings.HasPrefix(line, "|") {
			continue
		}
		m := spec11CodeRow.FindStringSubmatch(line)
		if m == nil || strings.HasPrefix(m[1], "---") || m[1] == "Code" {
			continue
		}
		if out[m[1]] {
			t.Errorf("spec table names %s twice", m[1])
		}
		out[m[1]] = true
	}
	return out
}

func sortedStrings(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
