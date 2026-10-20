package pattern

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/capir"
)

// ValidationPattern provides data-validation capabilities on CRUD entities.
type ValidationPattern struct{}

func (ValidationPattern) Name() string { return "validation" }

// Requires gates validation behind crud: you cannot validate an entity that is
// not itself a CRUD entity.
func (ValidationPattern) Requires() []string { return []string{"crud"} }

// --- validation rule shapes embedded in params ---

type uniqueConstraintConfig struct {
	FieldName string `json:"field_name"`
	IsUnique  bool   `json:"is_unique"`
}

type rangeCheckConfig struct {
	FieldName string      `json:"field_name"`
	Min       interface{} `json:"min"`
	Max       interface{} `json:"max"`
}

type formatPatternConfig struct {
	FieldName string `json:"field_name"`
	Regex     string `json:"regex"`
}

type crossFieldDependencyConfig struct {
	Fields        []string `json:"fields"`
	ConditionExpr string   `json:"condition_expr"`
}

type enumCheckConfig struct {
	FieldName   string   `json:"field_name"`
	AllowedVals []string `json:"allowed_values"`
}

func ruleCount(params map[string]any) int {
	count := 0
	for _, key := range []string{"unique_constraint", "range_check", "format_pattern", "cross_field_dependency", "enum_check"} {
		if _, ok := params[key]; ok {
			count++
		}
	}
	return count
}

func decodeTyped[T any](params map[string]any, key string) (T, bool) {
	var zero T
	val, ok := params[key]
	if !ok {
		return zero, false
	}
	b, err := json.Marshal(val)
	if err != nil {
		return zero, false
	}
	var target T
	if err := json.Unmarshal(b, &target); err != nil {
		return zero, false
	}
	return target, true
}

var _ = strings.Join // imported for buildExpressionRules

func buildExpressionRules(ctx ExpandContext) []capir.ExpressionRule {
	var rules []capir.ExpressionRule
	params := ctx.Params

	if cfg, ok := decodeTyped[uniqueConstraintConfig](params, "unique_constraint"); ok && cfg.FieldName != "" {
		rules = append(rules, capir.ExpressionRule{
			Kind:       "validation",
			Field:      cfg.FieldName,
			Expression: fmt.Sprintf("has(resource.%s) && resource.%s is unique", cfg.FieldName, cfg.FieldName),
		})
	}

	if cfg, ok := decodeTyped[rangeCheckConfig](params, "range_check"); ok && cfg.FieldName != "" {
		if cfg.Min == nil && cfg.Max == nil {
			return rules // skip range without any bounds
		}
		var expr string
		switch {
		case cfg.Min != nil && cfg.Max != nil:
			expr = fmt.Sprintf("has(resource.%s) && resource.%s >= %v && resource.%s <= %v",
				cfg.FieldName, cfg.FieldName, cfg.Min, cfg.FieldName, cfg.Max)
		case cfg.Min != nil:
			expr = fmt.Sprintf("has(resource.%s) && resource.%s >= %v", cfg.FieldName, cfg.FieldName, cfg.Min)
		default:
			expr = fmt.Sprintf("has(resource.%s) && resource.%s <= %v", cfg.FieldName, cfg.FieldName, cfg.Max)
		}
		rules = append(rules, capir.ExpressionRule{
			Kind:       "validation",
			Field:      cfg.FieldName,
			Expression: expr,
		})
	}

	if cfg, ok := decodeTyped[formatPatternConfig](params, "format_pattern"); ok && cfg.FieldName != "" {
		rules = append(rules, capir.ExpressionRule{
			Kind:       "validation",
			Field:      cfg.FieldName,
			Expression: fmt.Sprintf("has(resource.%s) && !resource.%s.matchesRegex(%q)", cfg.FieldName, cfg.FieldName, cfg.Regex),
		})
	}

	if cfg, ok := decodeTyped[crossFieldDependencyConfig](params, "cross_field_dependency"); ok {
		if len(cfg.Fields) >= 2 && cfg.ConditionExpr != "" {
			var andParts []string
			for _, f := range cfg.Fields {
				andParts = append(andParts, fmt.Sprintf("has(resource.%s)", f))
			}
			rules = append(rules, capir.ExpressionRule{
				Kind:       "validation",
				Expression: fmt.Sprintf("(%s) => %s", strings.Join(andParts, " && "), cfg.ConditionExpr),
			})
		} else if len(cfg.Fields) == 1 && cfg.ConditionExpr != "" {
			rules = append(rules, capir.ExpressionRule{
				Kind:       "validation",
				Field:      cfg.Fields[0],
				Expression: fmt.Sprintf("has(resource.%s) => %s", cfg.Fields[0], cfg.ConditionExpr),
			})
		}
	}

	if cfg, ok := decodeTyped[enumCheckConfig](params, "enum_check"); ok && cfg.FieldName != "" {
		if len(cfg.AllowedVals) > 0 {
			var allowed []string
			for _, v := range cfg.AllowedVals {
				allowed = append(allowed, fmt.Sprintf("%q", v))
			}
			rules = append(rules, capir.ExpressionRule{
				Kind:       "validation",
				Field:      cfg.FieldName,
				Expression: fmt.Sprintf("has(resource.%s) && resource.%s in [%s]", cfg.FieldName, cfg.FieldName, strings.Join(allowed, ", ")),
			})
		}
	}

	return rules
}

func (ValidationPattern) Expand(ctx ExpandContext) (capir.EntityCapabilities, error) {
	e := ctx.Entity.Name

	if ruleCount(ctx.Params) == 0 {
		return capir.EntityCapabilities{}, patternDiagnostic("validation", e, "PAT-VAL-001",
			"at least one validation rule must be configured")
	}

	expressionRules := buildExpressionRules(ctx)

	caps := capir.EntityCapabilities{
		Entity:      e,
		Patterns:    []string{"validation"},
		Validatable: true,
		Constraints: expressionRules,
	}
	var warn error
	if cfg, ok := decodeTyped[uniqueConstraintConfig](ctx.Params, "unique_constraint"); ok && cfg.FieldName != "" {
		if fieldSecurityAdminOnlyWritable(ctx, cfg.FieldName) {
			warn = joinWarnings(warn, patternWarning("validation", e, "PAT-VAL-WARN-002",
				fmt.Sprintf("unique_constraint targets field %q that field-security marks as admin-writable only", cfg.FieldName)))
		}
	}
	if cfg, ok := decodeTyped[rangeCheckConfig](ctx.Params, "range_check"); ok && cfg.FieldName != "" {
		if rangeCheckNarrowerThanFieldType(ctx.Entity, cfg) {
			warn = joinWarnings(warn, patternWarning("validation", e, "PAT-VAL-WARN-001",
				fmt.Sprintf("range_check on field %q uses bounds narrower than the field type's intrinsic range", cfg.FieldName)))
		}
	}
	return caps, warn
}
