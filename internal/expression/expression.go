// Package expression implements the closed BM Spec Level 2 CEL subset.
package expression

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/google/cel-go/cel"
	exprpb "google.golang.org/genproto/googleapis/api/expr/v1alpha1"
)

// Type is a portable scalar CEL type.
type Type string

const (
	TypeBool   Type = "bool"
	TypeInt    Type = "int"
	TypeString Type = "string"
)

// Error is a structured expression validation/projection failure.
type Error struct {
	Code    string
	Message string
}

func (e *Error) Error() string { return e.Message }

// Compile type-checks source and translates the checked AST to the portable
// PHP expression subset used by the Laravel target.
func Compile(source string, fields map[string]Type, want Type) (string, error) {
	opts := make([]cel.EnvOption, 0, len(fields))
	for name, typ := range fields {
		opts = append(opts, cel.Variable(name, celType(typ)))
	}
	env, err := cel.NewEnv(opts...)
	if err != nil {
		return "", &Error{Code: "EXPR-TYPE-001", Message: err.Error()}
	}
	ast, issues := env.Compile(source)
	if issues != nil && issues.Err() != nil {
		msg := issues.Err().Error()
		code := "EXPR-TYPE-001"
		if strings.Contains(msg, "undeclared reference") {
			code = "EXPR-REF-001"
		}
		return "", &Error{Code: code, Message: msg}
	}
	if ast.OutputType().String() != string(want) {
		return "", &Error{
			Code: "EXPR-TYPE-001",
			Message: fmt.Sprintf("expression result is %s, want %s",
				ast.OutputType(), want),
		}
	}
	php, err := translate(ast.Expr())
	if err != nil {
		return "", err
	}
	return php, nil
}

func celType(typ Type) *cel.Type {
	switch typ {
	case TypeBool:
		return cel.BoolType
	case TypeInt:
		return cel.IntType
	default:
		return cel.StringType
	}
}

var binaryOperators = map[string]string{
	"_&&_": "&&",
	"_||_": "||",
	"_==_": "===",
	"_!=_": "!==",
	"_<_":  "<",
	"_<=_": "<=",
	"_>_":  ">",
	"_>=_": ">=",
	"_+_":  "+",
	"_-_":  "-",
	"_*_":  "*",
	"_/_":  "/",
	"_%_":  "%",
}

func translate(expr *exprpb.Expr) (string, error) {
	switch kind := expr.ExprKind.(type) {
	case *exprpb.Expr_IdentExpr:
		return "$values[" + strconv.Quote(kind.IdentExpr.Name) + "]", nil
	case *exprpb.Expr_ConstExpr:
		switch value := kind.ConstExpr.ConstantKind.(type) {
		case *exprpb.Constant_BoolValue:
			if value.BoolValue {
				return "true", nil
			}
			return "false", nil
		case *exprpb.Constant_Int64Value:
			return strconv.FormatInt(value.Int64Value, 10), nil
		case *exprpb.Constant_StringValue:
			escaped := strings.ReplaceAll(value.StringValue, "\\", "\\\\")
			escaped = strings.ReplaceAll(escaped, "'", "\\'")
			return "'" + escaped + "'", nil
		case *exprpb.Constant_NullValue:
			return "null", nil
		default:
			return "", projectionError("unsupported literal")
		}
	case *exprpb.Expr_CallExpr:
		call := kind.CallExpr
		if call.Target != nil {
			return "", projectionError("member calls are outside Level 2")
		}
		if call.Function == "!_" && len(call.Args) == 1 {
			arg, err := translate(call.Args[0])
			if err != nil {
				return "", err
			}
			return "(!(" + arg + "))", nil
		}
		if call.Function == "-_" && len(call.Args) == 1 {
			arg, err := translate(call.Args[0])
			if err != nil {
				return "", err
			}
			return "(-(" + arg + "))", nil
		}
		op, ok := binaryOperators[call.Function]
		if !ok || len(call.Args) != 2 {
			return "", projectionError("function or macro is outside Level 2")
		}
		left, err := translate(call.Args[0])
		if err != nil {
			return "", err
		}
		right, err := translate(call.Args[1])
		if err != nil {
			return "", err
		}
		return "((" + left + ") " + op + " (" + right + "))", nil
	default:
		return "", projectionError("member, collection, or comprehension is outside Level 2")
	}
}

func projectionError(message string) error {
	return &Error{Code: "EXPR-PROJ-001", Message: message}
}
