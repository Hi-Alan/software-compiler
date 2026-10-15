package scc

import (
	"database/sql"
	"fmt"
	"strings"
)

// The validation engine.
//
// The generated code emits one declarative rule table per endpoint (the
// target's own spelling of the structured constraint kinds the lowering
// produced); this file is the mechanism that walks it. A rule is data, the
// walk is not — which is why a newly added constraint kind fails to build
// (its fragment is absent from the registry's closed set) instead of silently
// passing every value.

// Check is one constraint's verdict over one submitted value. db is in scope
// because two of the kinds are existence checks over the stored rows, and the
// whole submitted body is in scope because the conditional kinds read a
// sibling field (the lookup-catalog reveal rule).
type Check func(db *sql.DB, body map[string]any, field string, value any) error

// Checks is the literal-spelling helper the constraint fragments compose
// into: a fragment renders `[]scc.Check{...}`, and the generated rule
// collects them through JoinChecks.
func Checks(cs ...Check) []Check { return cs }

// JoinChecks flattens the fragments of one field into its check list.
func JoinChecks(groups ...[]Check) []Check {
	var out []Check
	for _, g := range groups {
		out = append(out, g...)
	}
	return out
}

// NumericRule carries a declared decimal's narrowing facts (the lowering's
// 10^Scale factor and the target's rounding mode).
type NumericRule struct {
	ScaleFactor int64
	Rounding    string
}

// Rule is one field's submitted-value contract.
type Rule struct {
	// Field is the declared logical name — the wire's vocabulary, never the
	// physical column.
	Field  string
	Checks []Check
	// Numeric is set on a declared decimal / money / quantity: the value is
	// narrowed to its scaled integer before it is stored.
	Numeric *NumericRule
	// ConstValue is set on a field the declaration fixes: the compiler owns
	// the value, so no submitted value is read or checked.
	ConstValue string
}

// Validate walks the rule table over a submitted body. It returns the values
// that passed (keyed by logical name) and the per-field verdicts that did not.
//
// "not submitted" and "submitted as null" are different statements and stay
// different: an absent field is omitted from the values (so an update leaves
// the stored column alone), while an explicit null is carried through and
// empties it. Collapsing the two would make a partial update a full one.
func Validate(db *sql.DB, rules []Rule, body map[string]any) (map[string]any, map[string]string) {
	values := map[string]any{}
	errs := map[string]string{}
	for _, rule := range rules {
		if rule.ConstValue != "" {
			continue
		}
		value, present := body[rule.Field]
		for _, check := range rule.Checks {
			if err := check(db, body, rule.Field, value); err != nil {
				errs[rule.Field] = err.Error()
				break
			}
		}
		if _, failed := errs[rule.Field]; failed {
			continue
		}
		if !present {
			continue
		}
		if value == nil {
			values[rule.Field] = nil
			continue
		}
		if rule.Numeric != nil {
			narrowed, err := Narrow(value, rule.Numeric.ScaleFactor, rule.Numeric.Rounding, rule.Field)
			if err != nil {
				errs[rule.Field] = err.Error()
				continue
			}
			value = narrowed
		}
		values[rule.Field] = value
	}
	return values, errs
}

// --- the constraint kinds -------------------------------------------------

// Text renders a submitted value as text. A JSON number arrives as
// json.Number (the handlers decode with UseNumber), so its text is the
// submitted text verbatim — no float round trip.
func Text(value any) (string, bool) {
	switch v := value.(type) {
	case nil:
		return "", false
	case string:
		return v, true
	case fmt.Stringer:
		return v.String(), true
	case bool:
		if v {
			return "true", true
		}
		return "false", true
	case float64:
		return strconvFormatFloat(v), true
	default:
		return fmt.Sprintf("%v", v), true
	}
}

// Required rejects an absent or empty submitted value.
func Required(_ *sql.DB, _ map[string]any, field string, value any) error {
	text, present := Text(value)
	if !present || strings.TrimSpace(text) == "" {
		return fmt.Errorf("the %s field is required", field)
	}
	return nil
}

// Prohibited rejects a submitted key the authorization cropped out of every
// read surface. Its absence is what the rule wants, so — unlike every other
// kind here — it is satisfied by the key NOT being present and refuses it the
// moment a value arrives. That direction is the whole point: the alternative
// (letting the value through and dropping it at insert) reports success for a
// write that never happened.
func Prohibited(_ *sql.DB, _ map[string]any, field string, value any) error {
	if value != nil {
		return fmt.Errorf("the %s field is prohibited", field)
	}
	return nil
}

// StringVal rejects a value longer than the declared width.
func StringVal(max int) Check {
	return func(_ *sql.DB, _ map[string]any, field string, value any) error {
		if value == nil {
			return nil
		}
		text, _ := Text(value)
		if max > 0 && len([]rune(text)) > max {
			return fmt.Errorf("the %s field must not be greater than %d characters", field, max)
		}
		return nil
	}
}

// IntegerVal rejects a value that is not an integer.
func IntegerVal(_ *sql.DB, _ map[string]any, field string, value any) error {
	if value == nil {
		return nil
	}
	text, _ := Text(value)
	if strings.TrimSpace(text) == "" {
		return nil
	}
	if _, err := Narrow(text, 1, "toward_zero", field); err != nil {
		return fmt.Errorf("the %s field must be an integer", field)
	}
	return nil
}

// NumericVal rejects a value that is not a decimal.
func NumericVal(_ *sql.DB, _ map[string]any, field string, value any) error {
	if value == nil {
		return nil
	}
	text, _ := Text(value)
	if strings.TrimSpace(text) == "" {
		return nil
	}
	if _, err := Narrow(text, 1, "toward_zero", field); err != nil {
		return fmt.Errorf("the %s field must be a number", field)
	}
	return nil
}

// EnumVal rejects a value outside the declared closed set.
func EnumVal(values []string) Check {
	return func(_ *sql.DB, _ map[string]any, field string, value any) error {
		if value == nil {
			return nil
		}
		text, _ := Text(value)
		for _, want := range values {
			if text == want {
				return nil
			}
		}
		return fmt.Errorf("the selected %s is invalid", field)
	}
}

// ExistsVal rejects a reference whose target row is absent — the declared
// foreign-key contract checked at the boundary, so a bad reference is a 422
// and never a storage error.
func ExistsVal(table, column string) Check {
	return func(db *sql.DB, _ map[string]any, field string, value any) error {
		text, present := Text(value)
		if !present || strings.TrimSpace(text) == "" {
			return nil
		}
		var found int64
		err := db.QueryRow(fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE %s = ?", table, column), text).Scan(&found)
		if err != nil {
			return fmt.Errorf("the %s field could not be checked: %v", field, err)
		}
		if found == 0 {
			return fmt.Errorf("the selected %s is invalid", field)
		}
		return nil
	}
}

// UniqueVal rejects a value a stored row already carries.
func UniqueVal(table, column string) Check {
	return func(db *sql.DB, _ map[string]any, field string, value any) error {
		text, present := Text(value)
		if !present {
			return nil
		}
		var found int64
		err := db.QueryRow(fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE %s = ?", table, column), text).Scan(&found)
		if err != nil {
			return fmt.Errorf("the %s field could not be checked: %v", field, err)
		}
		if found > 0 {
			return fmt.Errorf("the %s has already been taken", field)
		}
		return nil
	}
}

// RequiredWhen enforces a conditional requirement: the field is required when
// the sibling reference named by dependsOn selects a row whose declared
// sentinel column is set. The rule is evaluated on the server — the frontend
// reveal is a convenience, never the enforcement point.
func RequiredWhen(table, column, dependsOn string) Check {
	return func(db *sql.DB, body map[string]any, field string, value any) error {
		if _, present := Text(value); present {
			return nil
		}
		dep, ok := Text(body[dependsOn])
		if !ok || strings.TrimSpace(dep) == "" {
			return nil
		}
		var flagged sql.NullInt64
		err := db.QueryRow(fmt.Sprintf("SELECT %s FROM %s WHERE id = ?", column, table), dep).Scan(&flagged)
		if err != nil {
			return nil
		}
		if flagged.Valid && flagged.Int64 != 0 {
			return fmt.Errorf("the %s field is required", field)
		}
		return nil
	}
}
