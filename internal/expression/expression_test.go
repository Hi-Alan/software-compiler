package expression_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/expression"
)

func TestCheckPortableSubset(t *testing.T) {
	fields := map[string]expression.Type{
		"qty":        expression.TypeInt,
		"unit_price": expression.TypeInt,
	}
	if err := expression.Check("qty * unit_price", fields, expression.TypeInt); err != nil {
		t.Fatalf("expected portable expression to check, got %v", err)
	}
}

func TestCheckRejectsUnknownReferences(t *testing.T) {
	bad := []string{
		"missing > 0",
		"qty + unknown",
	}
	for _, src := range bad {
		if err := expression.Check(src, map[string]expression.Type{"qty": expression.TypeInt}, expression.TypeBool); err == nil {
			t.Fatalf("expected %q to be rejected", src)
		}
	}
}

func TestCheckRejectsTypeMismatch(t *testing.T) {
	fields := map[string]expression.Type{"qty": expression.TypeInt}
	if err := expression.Check("qty", fields, expression.TypeBool); err == nil {
		t.Fatalf("expected int expression to be rejected for bool target")
	}
}

func TestCheckReturnsTypedError(t *testing.T) {
	fields := map[string]expression.Type{"qty": expression.TypeInt, "unit_price": expression.TypeInt}
	err := expression.Check("qty * unit_price", fields, expression.TypeBool)
	if err == nil {
		t.Fatal("expected type mismatch error")
	}
	if !strings.Contains(err.Error(), "EXPR-TYPE-001") {
		t.Fatalf("expected EXPR-TYPE-001 code, got %v", err)
	}
}

// TestCheckRejectsPseudoValidationExpressions pins the legacy validation
// shapes from spec/04-expressions.md §4.3: none of them is portable Level 2
// CEL, so none may reach a target runtime.
func TestCheckRejectsPseudoValidationExpressions(t *testing.T) {
	fields := map[string]expression.Type{
		"qty":    expression.TypeInt,
		"name":   expression.TypeString,
		"status": expression.TypeString,
	}
	pseudo := []string{
		`qty > 0 => qty < 10`,
		`name.matchesRegex("^[a-z]+$")`,
		`name is unique`,
		`status in ["draft", "issued"]`,
		`["draft", "issued"].all(s, s != "")`,
		`["draft", "issued"].exists(s, s == "draft")`,
	}
	for _, src := range pseudo {
		if err := expression.Check(src, fields, expression.TypeBool); err == nil {
			t.Errorf("expected pseudo validation expression %q to be rejected", src)
		}
	}
}

// TestCheckReportsForbiddenConstructsAsProjectionErrors covers the constructs
// that type-check but cannot be projected: they must be EXPR-PROJ-001 rather
// than silently accepted.
func TestCheckReportsForbiddenConstructsAsProjectionErrors(t *testing.T) {
	fields := map[string]expression.Type{
		"qty":    expression.TypeInt,
		"name":   expression.TypeString,
		"status": expression.TypeString,
		"flag":   expression.TypeBool,
	}
	forbidden := []string{
		`status in ["draft", "issued"]`,
		`["draft", "issued"].all(s, s != "")`,
		`["draft", "issued"].exists(s, s == "draft")`,
		`{"a": 1} == {"a": 1}`,
		`flag ? qty > 0 : qty < 0`,
	}
	for _, src := range forbidden {
		err := expression.Check(src, fields, expression.TypeBool)
		var celErr *expression.Error
		if !errors.As(err, &celErr) || celErr.Code != "EXPR-PROJ-001" {
			t.Errorf("%q: got %v, want EXPR-PROJ-001", src, err)
		}
	}

	// Member traversal type-checks when the referenced value is dynamic, so
	// it must be caught by the projection gate rather than the type-checker.
	dynamic := map[string]expression.Type{"name": expression.Type("dyn")}
	err := expression.Check("name.foo", dynamic, expression.TypeBool)
	var celErr *expression.Error
	if !errors.As(err, &celErr) || celErr.Code != "EXPR-PROJ-001" {
		t.Errorf("member traversal: got %v, want EXPR-PROJ-001", err)
	}
}

// TestCheckAcceptsPortableSubset keeps the allowed set of L2-EXPR-001 open:
// literals, identifiers, ! && ||, comparisons, and integer arithmetic.
func TestCheckAcceptsPortableSubset(t *testing.T) {
	fields := map[string]expression.Type{
		"qty":  expression.TypeInt,
		"name": expression.TypeString,
		"flag": expression.TypeBool,
	}
	portable := []string{
		`qty > 0`,
		`!flag || qty >= 0`,
		`qty + 1 >= 0 && qty - 1 <= 100`,
		`qty * 2 / 3 % 5 == 0`,
		`-qty < 0`,
		`qty == 0 && name == "draft"`,
	}
	for _, src := range portable {
		if err := expression.Check(src, fields, expression.TypeBool); err != nil {
			t.Errorf("expected portable expression %q to check, got %v", src, err)
		}
	}
	if err := expression.Check("qty > 0", fields, expression.TypeBool); err != nil {
		t.Fatalf("expected qty > 0 to check, got %v", err)
	}
}
