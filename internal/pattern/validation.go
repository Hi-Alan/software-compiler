package pattern

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/expression"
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

// Structured validation predicates (spec/04-expressions.md §4.3). A rule in
// this family carries its meaning in Params, never in Expression: `is unique`,
// `matchesRegex`, `=>` and `in [...]` are not Level 2 CEL, so writing them to
// Expression would hand downstream targets a string no CEL checker accepts.
const (
	predicateFieldIsUnique         = "field_is_unique"
	predicateFieldMatchesRegex     = "field_matches_regex"
	predicateFieldRange            = "field_range"
	predicateFieldEnum             = "field_enum"
	predicateCrossFieldImplication = "cross_field_implication"
	paramPredicate                 = "predicate"
	paramField                     = "field"
	paramPattern                   = "pattern"
	paramFields                    = "fields"
	paramCondition                 = "condition"
	paramMin                       = "min"
	paramMax                       = "max"
	paramValues                    = "values"
)

// buildExpressionRules translates the validation pattern's five param shapes
// into structured expression rules. Expression stays empty for every rule:
// the closed predicate vocabulary in Params is the whole contract. The single
// exception is cross_field_dependency's condition, which is authored CEL and
// is type-checked here before it is carried in Params["condition"].
func buildExpressionRules(ctx ExpandContext) ([]capir.ExpressionRule, error) {
	var rules []capir.ExpressionRule
	params := ctx.Params

	if cfg, ok := decodeTyped[uniqueConstraintConfig](params, "unique_constraint"); ok && cfg.FieldName != "" {
		rules = append(rules, structuredRule(cfg.FieldName, map[string]string{
			paramPredicate: predicateFieldIsUnique,
			paramField:     cfg.FieldName,
		}))
	}

	if cfg, ok := decodeTyped[rangeCheckConfig](params, "range_check"); ok && cfg.FieldName != "" {
		if cfg.Min == nil && cfg.Max == nil {
			return rules, nil // skip range without any bounds
		}
		ruleParams := map[string]string{
			paramPredicate: predicateFieldRange,
			paramField:     cfg.FieldName,
		}
		if cfg.Min != nil {
			ruleParams[paramMin] = fmt.Sprint(cfg.Min)
		}
		if cfg.Max != nil {
			ruleParams[paramMax] = fmt.Sprint(cfg.Max)
		}
		rules = append(rules, structuredRule(cfg.FieldName, ruleParams))
	}

	if cfg, ok := decodeTyped[formatPatternConfig](params, "format_pattern"); ok && cfg.FieldName != "" {
		rules = append(rules, structuredRule(cfg.FieldName, map[string]string{
			paramPredicate: predicateFieldMatchesRegex,
			paramField:     cfg.FieldName,
			paramPattern:   cfg.Regex,
		}))
	}

	if cfg, ok := decodeTyped[crossFieldDependencyConfig](params, "cross_field_dependency"); ok {
		if len(cfg.Fields) >= 1 && cfg.ConditionExpr != "" {
			if err := expression.Check(cfg.ConditionExpr, celFieldTypes(ctx.Entity.Fields), expression.TypeBool); err != nil {
				code := "PAT-VAL-001"
				message := err.Error()
				var celErr *expression.Error
				if errors.As(err, &celErr) {
					code = celErr.Code
					message = celErr.Message
				}
				return nil, patternDiagnostic("validation", ctx.Entity.Name, code,
					fmt.Sprintf("cross_field_dependency condition %q is not a valid boolean CEL expression: %s", cfg.ConditionExpr, message))
			}
			ruleParams := map[string]string{
				paramPredicate: predicateCrossFieldImplication,
				paramFields:    strings.Join(cfg.Fields, ","),
				paramCondition: cfg.ConditionExpr,
			}
			field := ""
			if len(cfg.Fields) == 1 {
				field = cfg.Fields[0]
			}
			rules = append(rules, structuredRule(field, ruleParams))
		}
	}

	if cfg, ok := decodeTyped[enumCheckConfig](params, "enum_check"); ok && cfg.FieldName != "" {
		if len(cfg.AllowedVals) > 0 {
			rules = append(rules, structuredRule(cfg.FieldName, map[string]string{
				paramPredicate: predicateFieldEnum,
				paramField:     cfg.FieldName,
				paramValues:    strings.Join(cfg.AllowedVals, ","),
			}))
		}
	}

	return rules, nil
}

// structuredRule is one structured validation predicate: Kind=validation,
// optional Field, empty Expression and the closed-key Params map.
func structuredRule(field string, params map[string]string) capir.ExpressionRule {
	return capir.ExpressionRule{
		Kind:   "validation",
		Field:  field,
		Params: params,
	}
}

// celFieldTypes projects the host entity's scalar fields into the type map
// expression.Check needs.
func celFieldTypes(fields []HostField) map[string]expression.Type {
	out := make(map[string]expression.Type, len(fields))
	for _, f := range fields {
		out[f.Name] = expression.FieldCELType(f.Type)
	}
	return out
}

func (ValidationPattern) Expand(ctx ExpandContext) (capir.EntityCapabilities, error) {
	e := ctx.Entity.Name

	if ruleCount(ctx.Params) == 0 {
		return capir.EntityCapabilities{}, patternDiagnostic("validation", e, "PAT-VAL-001",
			"at least one validation rule must be configured")
	}

	expressionRules, err := buildExpressionRules(ctx)
	if err != nil {
		return capir.EntityCapabilities{}, err
	}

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
