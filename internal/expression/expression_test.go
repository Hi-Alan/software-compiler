package expression_test

import (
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
