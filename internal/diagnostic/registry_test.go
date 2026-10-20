package diagnostic_test

import (
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

// TestCodeTableListsEveryRegisteredCode guards spec/06 §5.3.2 D6: the machine
// artifact rendered by `scc codes` must cover the whole registry, mark status
// per code, and must not filter by a namespace whitelist.
func TestCodeTableListsEveryRegisteredCode(t *testing.T) {
	all := diagnostic.AllCodes()
	rows := parseCodeTable(t, diagnostic.CodeTable())

	if len(rows) != len(all) {
		t.Errorf("CodeTable() has %d data rows, AllCodes() has %d codes", len(rows), len(all))
	}

	seen := map[string]bool{}
	seenNamespaces := map[diagnostic.Namespace]bool{}
	for _, row := range rows {
		if seen[row.code] {
			t.Errorf("CodeTable() lists %s more than once", row.code)
			continue
		}
		seen[row.code] = true
		seenNamespaces[row.namespace] = true

		want, ok := diagnostic.Lookup(row.code)
		if !ok {
			t.Errorf("CodeTable() lists unregistered code %s", row.code)
			continue
		}
		if row.severity != string(want.Severity) {
			t.Errorf("%s: CodeTable() severity %q, registry %q", row.code, row.severity, want.Severity)
		}
		if row.namespace != want.Namespace {
			t.Errorf("%s: CodeTable() namespace %q, registry %q", row.code, row.namespace, want.Namespace)
		}
		if row.status != string(want.Status) {
			t.Errorf("%s: CodeTable() status %q, registry %q", row.code, row.status, want.Status)
		}
	}

	wantNamespaces := map[diagnostic.Namespace]bool{}
	for _, d := range all {
		wantNamespaces[d.Namespace] = true
		if !seen[d.Code] {
			t.Errorf("CodeTable() is missing registered code %s", d.Code)
		}
	}
	for ns := range wantNamespaces {
		if !seenNamespaces[ns] {
			t.Errorf("CodeTable() has no row for namespace %s", ns)
		}
	}
}

type codeTableRow struct {
	code      string
	severity  string
	namespace diagnostic.Namespace
	status    string
}

// parseCodeTable reads the markdown rows emitted by CodeTable(). Meanings may
// contain literal pipes, so only the first five cells are inspected.
func parseCodeTable(t *testing.T, table string) []codeTableRow {
	t.Helper()

	lines := strings.Split(strings.TrimSpace(table), "\n")
	if len(lines) < 2 {
		t.Fatalf("CodeTable() has no header: %q", table)
	}

	var rows []codeTableRow
	for _, line := range lines[2:] {
		if !strings.HasPrefix(line, "| `") {
			continue
		}
		cells := strings.SplitN(line, "|", 6)
		if len(cells) < 5 {
			t.Errorf("malformed CodeTable() row: %q", line)
			continue
		}
		rows = append(rows, codeTableRow{
			code:      strings.Trim(strings.TrimSpace(cells[1]), "`"),
			severity:  strings.TrimSpace(cells[2]),
			namespace: diagnostic.Namespace(strings.TrimSpace(cells[3])),
			status:    strings.TrimSpace(cells[4]),
		})
	}
	return rows
}
