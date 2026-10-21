// Package expression type-checks Level 2 CEL expressions emitted in the
// Business IR (computed fields and constraints).
//
// The compiler only validates that an expression is well-typed over the
// entity's scalar fields and that its result type matches the expected type.
// No target-specific code is generated here: the original CEL expression is
// preserved verbatim in the Portable IR and evaluated at runtime by the
// selected target's CEL runtime (e.g. carthage-software/cel-php for Laravel).
package expression

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/google/cel-go/cel"
	celast "github.com/google/cel-go/common/ast"
	"github.com/google/cel-go/common/operators"
)

// Type enumerates the scalar field types a CEL expression may reference.
type Type string

const (
	TypeBool   Type = "bool"
	TypeInt    Type = "int"
	TypeString Type = "string"
)

// FieldCELType maps a BIR field type to the CEL scalar used for type-checking
// computed fields and constraints. Single source of truth (cap-audit R1).
func FieldCELType(fieldType string) Type {
	switch fieldType {
	case "integer", "reference", "decimal":
		return TypeInt
	case "boolean":
		return TypeBool
	default:
		return TypeString
	}
}

// Error is a typed compile-time error for CEL expressions. The Code field
// mirrors the diagnostic codes used by the BIR validator.
type Error struct {
	Code    string
	Message string
}

func (e *Error) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// celType returns the cel-go environment option declaring name with the
// portable scalar type typ.
func celType(name string, typ Type) cel.EnvOption {
	switch typ {
	case TypeBool:
		return cel.Variable(name, cel.BoolType)
	case TypeInt:
		return cel.Variable(name, cel.IntType)
	case TypeString:
		return cel.Variable(name, cel.StringType)
	default:
		return cel.Variable(name, cel.DynType)
	}
}

// Check type-checks a Level 2 CEL expression over the given field types and
// verifies its result type matches want. It performs no target-specific code
// generation: the original expression is preserved so the selected target's
// CEL runtime can evaluate it at runtime.
func Check(source string, fields map[string]Type, want Type) error {
	opts := make([]cel.EnvOption, 0, len(fields))
	for name, typ := range fields {
		opts = append(opts, celType(name, typ))
	}
	env, err := cel.NewEnv(opts...)
	if err != nil {
		return &Error{Code: "EXPR-TYPE-001", Message: err.Error()}
	}
	ast, issues := env.Compile(source)
	if issues != nil && issues.Err() != nil {
		// Classify on cel-go's own wording, but do not ship it: see
		// describeCompileIssue.
		raw := issues.Errors()[0].Message
		if strings.Contains(raw, "undeclared reference") {
			return &Error{Code: "EXPR-REF-001", Message: describeCompileIssue(raw)}
		}
		return &Error{Code: "EXPR-TYPE-001", Message: describeCompileIssue(raw)}
	}
	if err := checkPortableProjection(ast); err != nil {
		return err
	}
	if ast.OutputType().String() != string(want) {
		return &Error{
			Code:    "EXPR-TYPE-001",
			Message: fmt.Sprintf("expression result is %s, want %s", ast.OutputType(), want),
		}
	}
	return nil
}

// portableOperators is the closed operator set of L2-EXPR-001: logical
// negation, conjunction, disjunction, comparisons, and integer arithmetic
// (including unary negation, which CEL encodes as the `-_` call).
var portableOperators = map[string]struct{}{
	operators.LogicalNot:    {},
	operators.LogicalAnd:    {},
	operators.LogicalOr:     {},
	operators.Equals:        {},
	operators.NotEquals:     {},
	operators.Less:          {},
	operators.LessEquals:    {},
	operators.Greater:       {},
	operators.GreaterEquals: {},
	operators.Add:           {},
	operators.Subtract:      {},
	operators.Multiply:      {},
	operators.Divide:        {},
	operators.Modulo:        {},
	operators.Negate:        {},
}

// operatorNames restates the non-portable CEL operators in the author's terms
// so the diagnostic does not leak internal spellings such as `@in`.
var operatorNames = map[string]string{
	operators.In:          "in",
	operators.Conditional: "?:",
	operators.Index:       "index",
	operators.OptIndex:    "optional index",
	operators.OptSelect:   "optional select",
}

// checkPortableProjection rejects constructs outside the Level 2 portable
// scalar CEL subset (L2-EXPR-001): member traversal, calls, comprehensions and
// macros, list/map/struct literals, and non-portable operators.
//
// It runs only on a successfully type-checked AST, so a source that already
// fails the type-checker keeps its more specific EXPR-TYPE-001 / EXPR-REF-001
// diagnosis. A source that type-checks but cannot be projected through every
// layer is EXPR-PROJ-001.
func checkPortableProjection(ast *cel.Ast) error {
	if ast == nil || ast.NativeRep() == nil {
		return nil
	}
	construct := firstForbiddenConstruct(ast.NativeRep().Expr())
	if construct == "" {
		return nil
	}
	return &Error{
		Code: "EXPR-PROJ-001",
		Message: fmt.Sprintf(
			"expression uses %s, which is outside the Level 2 portable scalar CEL subset (L2-EXPR-001)",
			construct),
	}
}

// firstForbiddenConstruct walks e and returns a description of the first
// construct outside the portable subset, or "" when the whole tree is
// portable.
func firstForbiddenConstruct(e celast.Expr) string {
	switch e.Kind() {
	case celast.LiteralKind, celast.IdentKind:
		return ""
	case celast.SelectKind:
		return "member traversal (a.b)"
	case celast.ListKind:
		return "a list literal"
	case celast.MapKind:
		return "a map literal"
	case celast.StructKind:
		return "a struct literal"
	case celast.ComprehensionKind:
		return "a comprehension or macro (all/exists/map/filter)"
	case celast.CallKind:
		call := e.AsCall()
		if call.IsMemberFunction() {
			return fmt.Sprintf("a member call .%s()", call.FunctionName())
		}
		if _, ok := portableOperators[call.FunctionName()]; !ok {
			name := operatorNames[call.FunctionName()]
			if name == "" {
				name = call.FunctionName()
			}
			return fmt.Sprintf("the %q operator", name)
		}
		for _, arg := range call.Args() {
			if construct := firstForbiddenConstruct(arg); construct != "" {
				return construct
			}
		}
		return ""
	default:
		return "an unsupported construct"
	}
}

// The patterns below match cel-go's issue wording and capture only what the
// author wrote or declared: a name they referenced, or types they applied. Each
// one deliberately drops cel-go's internal vocabulary.
var (
	// `undeclared reference to 'missing' (in container '')`
	celUndeclaredRef = regexp.MustCompile(`^undeclared reference to '([^']+)'`)
	// `found no matching overload for '_>_' applied to '(int, string)'`
	celNoOverload = regexp.MustCompile(`^found no matching overload for '[^']*' applied to '\((.*)\)'`)
	// `expected type 'bool' but found 'int'`
	celExpectedType = regexp.MustCompile(`^expected type '([^']+)' but found '([^']+)'`)
	// `type 'string' does not support field selection`
	celNoFieldSelection = regexp.MustCompile(`^type '([^']+)' does not support field selection`)
)

// describeCompileIssue restates a cel-go compile issue in the compiler's own
// words.
//
// Dropped: the synthetic source name `<input>` and its `line:column`, cel-go's
// operator overload spelling (`'>_>'`, an internal encoding of `>`), the empty
// container note it appends to reference errors, and ANTLR token names. The
// line:column is dropped rather than rewritten because it counts positions
// inside the expression string, not inside the author's YAML file — reporting
// it would point at a line the author cannot find. The diagnostic's Location
// already names the offending expression, so nothing actionable is lost.
//
// Kept: the identifier the author referenced, and the operand types they
// applied. Both are things the author typed or declared, and without them the
// message would not say what to fix.
//
// An unrecognised wording yields a sentence that names no cel-go vocabulary, so
// a future cel-go release cannot leak by default.
func describeCompileIssue(raw string) string {
	if m := celUndeclaredRef.FindStringSubmatch(raw); m != nil {
		return fmt.Sprintf("expression references undeclared name %q", m[1])
	}
	if m := celNoOverload.FindStringSubmatch(raw); m != nil {
		return fmt.Sprintf("expression has no valid operation for operand types (%s)", m[1])
	}
	if m := celExpectedType.FindStringSubmatch(raw); m != nil {
		return fmt.Sprintf("expression expected type %q but found %q", m[1], m[2])
	}
	if m := celNoFieldSelection.FindStringSubmatch(raw); m != nil {
		return fmt.Sprintf("expression cannot select a field of a %q value", m[1])
	}
	if strings.HasPrefix(raw, "Syntax error:") {
		return "expression is not valid syntax"
	}
	return "expression could not be type-checked"
}
