package expression_test

import (
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/expression"
)

// forbiddenInDiagnostics are cel-go's private words. Each would tell the author
// something about the compiler's expression-checker internals rather than about
// their expression, so none may appear in a diagnostic.
var forbiddenInDiagnostics = []string{
	"<input>",          // cel-go's synthetic source name; not a file
	"ERROR:",           // cel-go's display envelope
	"in container",     // cel-go's scope-tracking note
	"mismatched input", // ANTLR token vocabulary
	"expecting {",      // ANTLR token vocabulary
	"Syntax error:",    // ANTLR envelope
}

// fields is the portable scalar environment every case below is checked against,
// matching the types the BIR validator allows in a computed field or constraint.
var fields = map[string]expression.Type{
	"qty":  expression.TypeInt,
	"name": expression.TypeString,
	"flag": expression.TypeBool,
}

// TestCheckErrorsCarryNoCelGoVocabulary drives each rejection shape through the
// real type-checker and asserts the message names nothing from cel-go.
//
// The cases are chosen to cover each branch describeCompileIssue recognises plus
// two it does not, because the guarantee for an unrecognised wording is that it
// is quiet rather than accurate: a future cel-go release must not leak by
// default.
func TestCheckErrorsCarryNoCelGoVocabulary(t *testing.T) {
	cases := []struct {
		name   string
		source string
	}{
		// recognised branches
		{"no-matching-overload", `qty > "0"`},
		{"overload-reversed-operands", `name > 0`},
		{"undeclared-reference", `missing > 0`},
		{"undeclared-function", `nosuchfunc(name)`},
		{"expected-type-mismatch", `flag && qty`},
		{"field-selection-on-scalar", `name.foo`},
		{"syntax-error", `qty >`},
		// unrecognised: must still be quiet
		{"unknown-construct", `qty.matches(name)`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := expression.Check(c.source, fields, expression.TypeBool)
			if err == nil {
				t.Fatal("expression was accepted; a passing case proves nothing " +
					"about error text")
			}
			msg := err.Error()
			for _, bad := range forbiddenInDiagnostics {
				if strings.Contains(msg, bad) {
					t.Errorf("message %q leaks cel-go vocabulary %q", msg, bad)
				}
			}
			if strings.Contains(msg, "\n") {
				t.Errorf("message %q spans lines; cel-go's source snippet leaked", msg)
			}
		})
	}
}

// TestCheckErrorsNameTheAuthorsOwnText is the other half of the contract: a
// message stripped of library vocabulary is worthless unless it still says what
// to fix. These assert the two facts the author needs -- which name they
// referenced, and which operand types they applied -- survive the rewrite.
//
// This is the assertion that fails if someone "fixes" a leak by deleting
// information instead of rewriting it.
func TestCheckErrorsNameTheAuthorsOwnText(t *testing.T) {
	cases := []struct {
		name   string
		source string
		want   []string
	}{
		{"undeclared-reference", `missing > 0`, []string{"missing"}},
		{"undeclared-function", `nosuchfunc(name)`, []string{"nosuchfunc"}},
		{"overload-keeps-operand-types", `qty > "0"`, []string{"int", "string"}},
		{"field-selection-names-type", `name.foo`, []string{"string"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := expression.Check(c.source, fields, expression.TypeBool)
			if err == nil {
				t.Fatal("expression was accepted; expected a rejection")
			}
			for _, want := range c.want {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("message %q does not mention %q, so the author "+
						"cannot tell which part of the expression is wrong",
						err.Error(), want)
				}
			}
		})
	}
}

// TestCheckDoesNotReportCelGoPositions pins the deliberate omission of cel-go's
// line:column. Those positions count within the expression string, not within
// the author's YAML file, so reporting them would point at a line the author
// cannot find -- worse than saying nothing. The diagnostic's own Location names
// the offending expression instead.
func TestCheckDoesNotReportCelGoPositions(t *testing.T) {
	for _, src := range []string{`qty > "0"`, `missing > 0`} {
		err := expression.Check(src, fields, expression.TypeBool)
		if err == nil {
			t.Fatalf("%q was accepted", src)
		}
		msg := err.Error()
		// A cel-go position always renders as "<input>:LINE:COLUMN:".
		if strings.Contains(msg, ":1:") || strings.Contains(msg, ":2:") {
			t.Errorf("message %q carries a cel-go line:column position", msg)
		}
	}
}

// TestCheckResultTypeMismatchIsUnchanged guards the boundary this task was told
// not to cross: the compiler's own result-type prose is not library output and
// must keep its existing wording. Only the cel-go passthrough branch changed.
func TestCheckResultTypeMismatchIsUnchanged(t *testing.T) {
	err := expression.Check("flag", fields, expression.TypeInt)
	if err == nil {
		t.Fatal("expected a result-type mismatch")
	}
	const want = "EXPR-TYPE-001: expression result is bool, want int"
	if err.Error() != want {
		t.Errorf("message = %q, want %q", err.Error(), want)
	}
}

// TestCheckAssignsCodesFromTheSameClassification locks the code-selection rule to
// the same classification the message rewrite uses, so the two cannot drift: an
// undeclared reference is EXPR-REF-001 and everything else is EXPR-TYPE-001.
//
// Every case below asks for TypeBool, so a bare `flag` is valid and belongs in
// neither list; the result-type branch is covered by
// TestCheckResultTypeMismatchIsUnchanged.
func TestCheckAssignsCodesFromTheSameClassification(t *testing.T) {
	cases := []struct {
		source string
		want   string
	}{
		{`missing > 0`, "EXPR-REF-001"},
		{`nosuchfunc(name)`, "EXPR-REF-001"},
		{`qty > "0"`, "EXPR-TYPE-001"},
		{`qty >`, "EXPR-TYPE-001"},
		{`name.foo`, "EXPR-TYPE-001"},
	}
	for _, c := range cases {
		err := expression.Check(c.source, fields, expression.TypeBool)
		if err == nil {
			t.Fatalf("%q was accepted", c.source)
		}
		if !strings.HasPrefix(err.Error(), c.want+":") {
			t.Errorf("%q gave %q, want prefix %q", c.source, err.Error(), c.want+":")
		}
	}
}
