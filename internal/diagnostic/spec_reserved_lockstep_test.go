package diagnostic_test

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

// The reserved list in spec/06 §5.3.1 is the normative statement "these codes
// exist and MUST NOT be raised". The machine table is the per-code fact source
// (D6). Before this test they were maintained by hand on both sides, and drifted:
// eight codes listed as reserved were Active in the table, and the whole KERN
// reserved row was absent. Neither difference is visible from a single side, so
// both directions are asserted.
//
// The list uses a shorthand (ranges `X`…`004`, siblings `X-001/002`). The
// parser below understands exactly those two forms and fails on anything else,
// rather than silently skipping a term it cannot read.
var (
	backtickToken  = regexp.MustCompile("`([^`]+)`")
	trailingDigits = regexp.MustCompile(`^(.*-)(\d{3})$`)
)

func TestReservedTableMatchesRegistry(t *testing.T) {
	spec := readFile(t, "spec/06-processing-and-diagnostics.md")
	listed := parseReservedTable(t, spec)
	if len(listed) == 0 {
		t.Fatal("parsed zero reserved codes from spec/06 §5.3.1; the table shape changed and the lockstep is vacuous")
	}

	byCode := map[string]diagnostic.CodeDef{}
	for _, c := range diagnostic.AllCodes() {
		byCode[c.Code] = c
	}

	var problems []string
	for _, code := range sortedKeys(listed) {
		c, ok := byCode[code]
		if !ok {
			problems = append(problems, code+" is listed in spec/06 §5.3.1 but not registered in the machine table")
			continue
		}
		if c.Status != diagnostic.StatusReserved {
			problems = append(problems, code+" is listed as reserved in spec/06 §5.3.1 but the machine table marks it Active")
		}
	}
	for _, c := range diagnostic.AllCodes() {
		if c.Status == diagnostic.StatusReserved && !listed[c.Code] {
			problems = append(problems, c.Code+" is Reserved in the machine table but missing from spec/06 §5.3.1's reserved list")
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		t.Fatalf("spec/06 §5.3.1 and the machine table disagree:\n  %s", strings.Join(problems, "\n  "))
	}
}

// parseReservedTable reads the section's table and returns every code it names.
func parseReservedTable(t *testing.T, spec string) map[string]bool {
	t.Helper()
	const marker = "**reserved 码位**"
	start := strings.Index(spec, marker)
	if start < 0 {
		t.Fatalf("spec/06 no longer carries the %q section", marker)
	}
	rest := spec[start:]
	end := strings.Index(rest, "\n\nPattern Expand")
	if end < 0 {
		end = len(rest)
	}
	out := map[string]bool{}
	for _, line := range strings.Split(rest[:end], "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "|") {
			continue
		}
		cells := strings.Split(line, "|")
		if len(cells) < 3 {
			t.Errorf("malformed row %q", line)
			continue
		}
		prefix := strings.Trim(strings.TrimSpace(cells[1]), "`")
		cell := cells[2]
		if prefix == "前缀" || strings.HasPrefix(prefix, "---") {
			continue
		}
		for _, code := range parseReservedCell(t, line, cell) {
			if !strings.HasPrefix(code, prefix+"-") {
				t.Errorf("row %q names %s, which is outside its namespace", prefix, code)
			}
			if out[code] {
				t.Errorf("reserved list names %s twice", code)
			}
			out[code] = true
		}
	}
	return out
}

// parseReservedCell expands one cell's terms. Supported forms:
//
//	`CODE`                 a literal code
//	`CODE`…`NNN`           a numeric range from CODE to NNN
//	`PREFIX-NNN/MMM`       sibling numbers under one prefix
func parseReservedCell(t *testing.T, row, cell string) []string {
	t.Helper()
	var out []string
	for _, term := range strings.Split(cell, "、") {
		term = strings.TrimSpace(term)
		if term == "" {
			continue
		}
		tokens := backtickToken.FindAllStringSubmatch(term, -1)
		switch len(tokens) {
		case 1:
			out = append(out, expandSlashToken(t, row, tokens[0][1])...)
		case 2:
			first, last := tokens[0][1], tokens[1][1]
			m := trailingDigits.FindStringSubmatch(first)
			if m == nil || !isThreeDigits(last) {
				t.Errorf("row %q: unparseable range %q", row, term)
				continue
			}
			sep := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(term, tokens[0][0]), tokens[1][0]))
			if sep != "…" && sep != "..." {
				t.Errorf("row %q: two codes in %q are not joined by a range ellipsis, so the intended expansion is unknown", row, term)
				continue
			}
			start, _ := strconv.Atoi(m[2])
			end, _ := strconv.Atoi(last)
			if end < start {
				t.Errorf("row %q: range %q runs backwards", row, term)
				continue
			}
			for n := start; n <= end; n++ {
				out = append(out, m[1]+pad3(n))
			}
		default:
			t.Errorf("row %q: term %q has %d code tokens; the parser understands a literal, a range, or one slash form", row, term, len(tokens))
		}
	}
	return out
}

func expandSlashToken(t *testing.T, row, token string) []string {
	t.Helper()
	parts := strings.Split(token, "/")
	base := parts[0]
	if len(parts) == 1 {
		return []string{base}
	}
	m := trailingDigits.FindStringSubmatch(base)
	if m == nil {
		t.Errorf("row %q: %q does not end in a three-digit number", row, base)
		return nil
	}
	out := []string{base}
	for _, suffix := range parts[1:] {
		if !isThreeDigits(suffix) {
			t.Errorf("row %q: sibling %q in %q is not three digits", row, suffix, token)
			continue
		}
		out = append(out, m[1]+suffix)
	}
	return out
}

func isThreeDigits(s string) bool {
	if len(s) != 3 {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func pad3(n int) string {
	s := strconv.Itoa(n)
	for len(s) < 3 {
		s = "0" + s
	}
	return s
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
