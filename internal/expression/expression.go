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
	"strings"

	"github.com/google/cel-go/cel"
)

// Type enumerates the scalar field types a CEL expression may reference.
type Type string

const (
	TypeBool   Type = "bool"
	TypeInt    Type = "int"
	TypeString Type = "string"
)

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
		msg := issues.Err().Error()
		code := "EXPR-TYPE-001"
		if strings.Contains(msg, "undeclared reference") {
			code = "EXPR-REF-001"
		}
		return &Error{Code: code, Message: msg}
	}
	if ast.OutputType().String() != string(want) {
		return &Error{
			Code:    "EXPR-TYPE-001",
			Message: fmt.Sprintf("expression result is %s, want %s", ast.OutputType(), want),
		}
	}
	return nil
}
