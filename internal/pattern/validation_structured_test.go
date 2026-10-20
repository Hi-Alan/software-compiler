package pattern_test

import (
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/pattern"
)

// expandValidation runs the validation pattern over a host whose scalar field
// types let expression.Check type-check cross-field conditions. Warning-only
// diagnostics (narrow range bounds) are not failures.
func expandValidation(t *testing.T, params map[string]any) ([]capir.ExpressionRule, error) {
	t.Helper()
	host := pattern.HostEntityFrom("OrderLine", "订单行", []pattern.HostField{
		{Name: "code", Type: "string"},
		{Name: "qty", Type: "integer"},
		{Name: "min_qty", Type: "integer"},
		{Name: "max_qty", Type: "integer"},
		{Name: "status", Type: "enum"},
	}, nil, nil)
	caps, err := pattern.ValidationPattern{}.Expand(pattern.ExpandContext{Entity: host, Params: params})
	if err != nil && !diagnostic.HasErrors(diagnostic.FromError(err)) {
		err = nil
	}
	return caps.Constraints, err
}

// every rule in the structured family must carry its meaning in Params and
// leave Expression empty: no pseudo-CEL may reach a downstream consumer.
func assertNoPseudoCEL(t *testing.T, rules []capir.ExpressionRule) {
	t.Helper()
	for _, r := range rules {
		if r.Expression != "" {
			t.Fatalf("rule %v carries expression %q; structured predicates must leave Expression empty", r.Params, r.Expression)
		}
		for _, token := range []string{"is unique", "matchesRegex", "=>", " in ["} {
			if strings.Contains(r.Expression, token) {
				t.Fatalf("rule %v carries pseudo-CEL token %q", r.Params, token)
			}
		}
		if r.Kind != "validation" {
			t.Fatalf("rule %v kind = %q, want validation", r.Params, r.Kind)
		}
	}
}

func TestValidationStructuredUnique(t *testing.T) {
	rules, err := expandValidation(t, map[string]any{
		"unique_constraint": map[string]any{"field_name": "code", "is_unique": true},
	})
	if err != nil {
		t.Fatal(err)
	}
	assertNoPseudoCEL(t, rules)
	if len(rules) != 1 {
		t.Fatalf("rules = %v, want 1", rules)
	}
	got := rules[0]
	if got.Field != "code" || got.Params["predicate"] != "field_is_unique" || got.Params["field"] != "code" {
		t.Fatalf("unique rule = %+v, want predicate=field_is_unique field=code", got)
	}
}

func TestValidationStructuredRegex(t *testing.T) {
	rules, err := expandValidation(t, map[string]any{
		"format_pattern": map[string]any{"field_name": "code", "regex": "^QT-[0-9]+$"},
	})
	if err != nil {
		t.Fatal(err)
	}
	assertNoPseudoCEL(t, rules)
	got := rules[0]
	if got.Field != "code" ||
		got.Params["predicate"] != "field_matches_regex" ||
		got.Params["field"] != "code" ||
		got.Params["pattern"] != "^QT-[0-9]+$" {
		t.Fatalf("regex rule = %+v", got)
	}
}

func TestValidationStructuredRange(t *testing.T) {
	rules, err := expandValidation(t, map[string]any{
		"range_check": map[string]any{"field_name": "qty", "min": 1, "max": 99},
	})
	if err != nil {
		t.Fatal(err)
	}
	assertNoPseudoCEL(t, rules)
	got := rules[0]
	if got.Params["predicate"] != "field_range" ||
		got.Params["field"] != "qty" ||
		got.Params["min"] != "1" ||
		got.Params["max"] != "99" {
		t.Fatalf("range rule = %+v", got)
	}

	// One-sided bounds keep only the declared key.
	rules, err = expandValidation(t, map[string]any{
		"range_check": map[string]any{"field_name": "qty", "min": 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := rules[0].Params["max"]; ok {
		t.Fatalf("one-sided range invented a max: %+v", rules[0])
	}
	if rules[0].Params["min"] != "1" {
		t.Fatalf("one-sided range min = %q", rules[0].Params["min"])
	}
}

func TestValidationStructuredEnum(t *testing.T) {
	rules, err := expandValidation(t, map[string]any{
		"enum_check": map[string]any{"field_name": "status", "allowed_values": []any{"draft", "sent"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	assertNoPseudoCEL(t, rules)
	got := rules[0]
	if got.Params["predicate"] != "field_enum" ||
		got.Params["field"] != "status" ||
		got.Params["values"] != "draft,sent" {
		t.Fatalf("enum rule = %+v", got)
	}
}

func TestValidationStructuredCrossFieldImplication(t *testing.T) {
	rules, err := expandValidation(t, map[string]any{
		"cross_field_dependency": map[string]any{
			"fields":         []any{"min_qty", "max_qty"},
			"condition_expr": "min_qty > max_qty",
		},
	})
	if err != nil {
		t.Fatalf("valid boolean condition rejected: %v", err)
	}
	assertNoPseudoCEL(t, rules)
	got := rules[0]
	if got.Field != "" {
		t.Fatalf("multi-field rule Field = %q, want empty", got.Field)
	}
	if got.Params["predicate"] != "cross_field_implication" ||
		got.Params["fields"] != "min_qty,max_qty" ||
		got.Params["condition"] != "min_qty > max_qty" {
		t.Fatalf("cross-field rule = %+v", got)
	}

	// A single-field implication keeps the field coordinate.
	rules, err = expandValidation(t, map[string]any{
		"cross_field_dependency": map[string]any{
			"fields":         []any{"qty"},
			"condition_expr": "qty > 0",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if rules[0].Field != "qty" || rules[0].Params["fields"] != "qty" {
		t.Fatalf("single-field rule = %+v", rules[0])
	}
}

func TestValidationCrossFieldConditionMustTypeCheck(t *testing.T) {
	cases := []struct {
		name      string
		condition string
		wantCode  string
	}{
		{"non-boolean result", "qty + 1", "EXPR-TYPE-001"},
		{"undeclared reference", "missing > 0", "EXPR-REF-001"},
		{"syntax error", "qty >", "EXPR-TYPE-001"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := expandValidation(t, map[string]any{
				"cross_field_dependency": map[string]any{
					"fields":         []any{"qty"},
					"condition_expr": tc.condition,
				},
			})
			if err == nil {
				t.Fatalf("condition %q accepted, want %s", tc.condition, tc.wantCode)
			}
			if !strings.Contains(err.Error(), tc.wantCode) {
				t.Fatalf("error = %v, want containing %s", err, tc.wantCode)
			}
		})
	}
}

// TestValidationNoPseudoCELForEveryRuleShape pins the whole closed vocabulary
// at once: five declarations on one host must each yield a structured rule and
// no Expression text.
func TestValidationNoPseudoCELForEveryRuleShape(t *testing.T) {
	rules, err := expandValidation(t, map[string]any{
		"unique_constraint":      map[string]any{"field_name": "code", "is_unique": true},
		"format_pattern":         map[string]any{"field_name": "code", "regex": "^[A-Z]+$"},
		"range_check":            map[string]any{"field_name": "qty", "min": 0, "max": 10},
		"enum_check":             map[string]any{"field_name": "status", "allowed_values": []any{"draft"}},
		"cross_field_dependency": map[string]any{"fields": []any{"min_qty", "max_qty"}, "condition_expr": "min_qty > max_qty"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(rules) != 5 {
		t.Fatalf("rules = %d, want 5", len(rules))
	}
	assertNoPseudoCEL(t, rules)
	want := map[string]bool{
		"field_is_unique":         true,
		"field_matches_regex":     true,
		"field_range":             true,
		"field_enum":              true,
		"cross_field_implication": true,
	}
	for _, r := range rules {
		p := r.Params["predicate"]
		if !want[p] {
			t.Fatalf("unexpected predicate %q", p)
		}
		delete(want, p)
	}
	if len(want) != 0 {
		t.Fatalf("missing predicates: %v", want)
	}
}
