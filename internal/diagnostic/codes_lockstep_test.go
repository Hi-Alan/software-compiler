package diagnostic_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

// namespaces is the set of code prefixes defined by spec/06 §5.3 plus the WIRE
// segment approved by ADR-0001 §15.1 and the I18N segment approved by
// RFC-0007 §11.9 (accepted, D-35). A token that starts with one of these is
// treated as a diagnostic code candidate.
var namespaces = []string{
	"KERN", "PAT", "EXPR", "CAP", "ACT", "PROC", "PRES", "WIRE", "I18N",
}

// codeToken matches a single diagnostic-code-shaped token inside a string
// literal. Codes are frequently embedded in prose (e.g. fmt.Errorf("... (PAT-003)")),
// so a whole-literal match is not sufficient.
var codeToken = regexp.MustCompile(`[A-Z][A-Z0-9]*(?:-[A-Z0-9]+)+`)

// specClauseIDs are BM Spec clause numbers that look like diagnostic codes.
// They are normative requirement identifiers, not diagnostics, and are cited
// from spec/*.md and conformance coverage tests. The judge is that the token is
// defined as a section/clause heading in a spec markdown file, and no call site
// constructs a diagnostic with it.
var specClauseIDs = map[string]bool{
	"L1-CONF-001": true, "L1-DIAG-001": true, "L1-EXP-001": true,
	"L1-HINT-001": true, "L1-KERN-001": true, "L1-KERN-002": true,
	"L1-NORM-001": true, "L1-PAT-001": true, "L1-REL-001": true,
	"L1-SER-001": true, "L2-AUTH-001": true, "L2-CONF-001": true,
	"L2-EXPR-001": true, "L2-KERN-001": true, "L2-LIFE-001": true,
	"L2-PAT-001": true, "L2-SCOPE-001": true, "L2-SER-001": true,
	"PROC-TRACE-001": true,
}

// TestCodeTableMatchesConstants guards the registry itself: no duplicate codes,
// and every entry carries a namespace that the spec defines.
func TestCodeTableMatchesConstants(t *testing.T) {
	valid := map[diagnostic.Namespace]bool{}
	for _, ns := range namespaces {
		valid[diagnostic.Namespace(ns)] = true
	}

	seen := map[string]bool{}
	for _, d := range diagnostic.AllCodes() {
		if seen[d.Code] {
			t.Errorf("duplicate code in table: %s", d.Code)
		}
		seen[d.Code] = true

		if !valid[d.Namespace] {
			t.Errorf("code %s has namespace %q, which spec/06 does not define", d.Code, d.Namespace)
		}
		if d.Severity != diagnostic.SeverityError &&
			d.Severity != diagnostic.SeverityWarning &&
			d.Severity != diagnostic.SeverityInfo {
			t.Errorf("code %s has severity %q, which is not a known severity", d.Code, d.Severity)
		}
		if d.Meaning == "" {
			t.Errorf("code %s has no meaning", d.Code)
		}
		if d.Status != diagnostic.StatusActive && d.Status != diagnostic.StatusReserved {
			t.Errorf("code %s has status %q, which is not active or reserved", d.Code, d.Status)
		}
	}
}

// TestEveryCodeLiteralIsRegistered is the lockstep test: every diagnostic-code
// literal appearing anywhere in the repository's Go sources must be registered
// in codeTable. It scans with go/parser rather than shell grep so that codes
// embedded in larger string literals are found and so that BSD/POSIX grep
// differences cannot produce a false negative.
func TestEveryCodeLiteralIsRegistered(t *testing.T) {
	root := repoRoot(t)
	found := scanCodeLiterals(t, root)

	var unregistered []string
	for code, sites := range found {
		if _, ok := diagnostic.Lookup(code); ok {
			continue
		}
		if specClauseIDs[code] {
			continue
		}
		unregistered = append(unregistered, code+" (e.g. "+sites[0]+")")
	}
	sort.Strings(unregistered)
	for _, u := range unregistered {
		t.Errorf("diagnostic code literal %s is not registered in codeTable", u)
	}
}

// TestNoSpecClauseIsRegistered guards the exclusion in the other direction: a
// spec clause number must not be registered as a diagnostic, because that would
// give one identifier two meanings.
func TestNoSpecClauseIsRegistered(t *testing.T) {
	for code := range specClauseIDs {
		if _, ok := diagnostic.Lookup(code); ok {
			t.Errorf("%s is a BM Spec clause number, not a diagnostic code; it must not be registered", code)
		}
	}
}

// scanCodeLiterals walks the repository and returns every diagnostic-code-shaped
// token that appears inside a Go string literal, mapped to the sites where it
// appears. Test files are included: a code may legitimately be referenced only
// by a test, and it still has to be registered.
func scanCodeLiterals(t *testing.T, root string) map[string][]string {
	t.Helper()
	found := map[string][]string{}

	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			switch filepath.Base(path) {
			case ".git", "node_modules", "vendor":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		// Skip this test file: it necessarily mentions unregistered-looking
		// tokens (the spec-clause list and the negative-example literal).
		if strings.HasSuffix(path, "codes_lockstep_test.go") {
			return nil
		}

		fset := token.NewFileSet()
		f, perr := parser.ParseFile(fset, path, nil, 0)
		if perr != nil {
			t.Errorf("parse %s: %v", path, perr)
			return nil
		}
		rel, _ := filepath.Rel(root, path)

		ast.Inspect(f, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			value, err := strconv.Unquote(lit.Value)
			if err != nil {
				value = strings.Trim(lit.Value, "`\"")
			}
			for _, m := range codeToken.FindAllString(value, -1) {
				if !hasNamespace(m) {
					continue
				}
				found[m] = append(found[m], fmt.Sprintf("%s:%d", rel, fset.Position(lit.Pos()).Line))
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatalf("walk repository: %v", err)
	}
	return found
}

func hasNamespace(code string) bool {
	for _, ns := range namespaces {
		if code == ns || strings.HasPrefix(code, ns+"-") {
			return true
		}
	}
	return false
}

// repoRoot returns the repository root, derived from this file's location so
// the test needs no environment setup.
func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("could not locate repository root (no go.mod found)")
		}
		dir = parent
	}
}
