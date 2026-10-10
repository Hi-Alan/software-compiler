package v2

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"strings"
	"testing"
)

// The Go language module's tests (task S7c). They answer the two questions a
// lexical helper must answer, and both are falsifiable:
//
//  1. does escaping actually make an arbitrary value safe inside a Go string
//     literal? Proven by parsing `var _ = "<escaped>"` with go/parser and
//     unquoting the literal — a missed escape is either a parse failure or a
//     value that no longer equals the input.
//  2. is the helper reachable from a template? Proven by a fixture target
//     whose template calls goStr: without the registration the Jet set fails
//     to parse, so the test's green state depends on the wiring.

// hostileValues is the value set that would break out of a Go string literal
// if the escaper missed any one of them.
var hostileValues = []string{
	`plain`,
	`back\slash`,
	`quote"inside`,
	"newline\ninside",
	"cr\rinside",
	"tab\tinside",
	`'\''`,
	`\n`,
	`a` + "\x00" + `b`,
	`混合 "引号" 与 \ 反斜杠`,
	`/* not a comment */`,
	`%s %d %%`,
}

// TestGoStrEmbedsSafely compiles the escaped form as Go source and reads the
// literal back: the round trip is the property, not the escaped spelling.
func TestGoStrEmbedsSafely(t *testing.T) {
	for _, want := range hostileValues {
		src := "package p\n\nvar _ = \"" + goStr(want) + "\"\n"
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, "literal.go", src, 0)
		if err != nil {
			t.Fatalf("goStr(%q) produced source that does not parse: %v\nsource:\n%s", want, err, src)
		}
		var got string
		ast.Inspect(file, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			value, err := strconv.Unquote(lit.Value)
			if err != nil {
				t.Fatalf("goStr(%q) produced an un-unquotable literal %s: %v", want, lit.Value, err)
			}
			got = value
			return false
		})
		if got != want {
			t.Errorf("goStr round trip changed the value:\n got  %q\n want %q", got, want)
		}
	}
}

// TestGoStrIsRegisteredAsTemplateGlobal proves the helper is wired into the
// template set: a template that calls goStr must both parse (registration)
// and print the escaped form (semantics).
func TestGoStrIsRegisteredAsTemplateGlobal(t *testing.T) {
	// An app-scope template reading the app name through goStr. The value
	// carries a quote, so an unescaped pass-through would produce a Go
	// literal that does not parse — the second half of the assertion.
	templates := map[string]string{
		"model.php.jet":   "model {{ .Model.Name }}",
		"routes.php.jet":  "var name = \"{{ goStr(.App.Name) }}\"",
		"columns.php.jet": "column {{ .Name }}",
		"rule.php.jet":    "'rule'",
		"method.php.jet":  "method",
	}
	dir := writeFixtureTarget(t, fixtureManifest, fixtureRegistry, templates)
	target, err := LoadTarget(dir)
	if err != nil {
		t.Fatal(err)
	}
	renderer, err := New(target)
	if err != nil {
		t.Fatalf("New must accept a template that calls goStr (the helper must be a registered global): %v", err)
	}
	appCtx, err := buildAppContext(renderer, fixtureBackend())
	if err != nil {
		t.Fatal(err)
	}
	out, err := renderer.execTemplate("routes.php.jet", appCtx)
	if err != nil {
		t.Fatal(err)
	}
	if want := `var name = "fixture"`; out != want {
		t.Fatalf("rendered %q, want %q", out, want)
	}

	// The same call on a value that needs escaping: the result must still be
	// a valid Go string literal.
	appCtx.App.Name = `fi"xture`
	out, err = renderer.execTemplate("routes.php.jet", appCtx)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `\"`) {
		t.Fatalf("goStr must escape a double quote, got %q", out)
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "rendered.go", "package p\n"+out+"\n", 0); err != nil {
		t.Fatalf("rendered output is not valid Go: %v\n%s", err, out)
	}
}

// TestGinTargetVocabularyIsACoverageContract loads the real gin target and
// asserts every declared type the v2 TIR can carry is spelled in both
// vocabulary tables and has a migration column fragment. A type that lands
// here missing from a table fails the build (the generic driver's lookup), so
// this test locks the target side of that contract: the gin target must spell
// each member of the declared-type closed set, and the closed set must not
// drift silently.
func TestGinTargetVocabularyIsACoverageContract(t *testing.T) {
	root := "../../../templates"
	target, err := LoadTarget(root + "/gin.v2")
	if err != nil {
		t.Fatalf("load templates/gin.v2: %v", err)
	}
	if target.Name != "gin" || target.Kind != KindBackend {
		t.Fatalf("gin.v2 must register a backend target named gin, got %q/%q", target.Name, target.Kind)
	}
	reg, err := LoadRegistry(target)
	if err != nil {
		t.Fatalf("load gin.v2 registry: %v", err)
	}
	// The declared-type closed set the v2 lowering can carry (the same set
	// the laravel v2 target spells).
	types := []string{
		"id", "string", "enum", "reference", "integer", "boolean",
		"principal", "timestamp", "decimal", "money", "quantity", "bigint",
	}
	for _, ty := range types {
		if _, err := target.TypeOf(ty); err != nil {
			t.Errorf("gin.v2 language.types is missing %q: %v", ty, err)
		}
		if _, err := target.ColumnType(ty); err != nil {
			t.Errorf("gin.v2 storage.column_types is missing %q: %v", ty, err)
		}
		if _, err := reg.resolveFragment("columns", ty, "overlays/registry.yaml"); err != nil {
			t.Errorf("gin.v2 columns fragment table is missing %q: %v", ty, err)
		}
	}
	// The reporting aggregate closed set (S4-B).
	for _, agg := range []string{"count", "count_distinct", "sum", "avg", "min", "max"} {
		if _, err := target.AggregateExpr(agg); err != nil {
			t.Errorf("gin.v2 storage.aggregates has no expression form for %q: %v", agg, err)
		}
	}
	if _, err := target.AggregateQuery("median"); err != nil {
		t.Errorf("gin.v2 storage.aggregates has no whole-query form for median: %v", err)
	}
}

// TestGinTargetDeclaresOnceServiceABI locks the once declaration the S5
// Declared Service relies on: the implementation overlay is once and carries
// a service_signature ABI, and the contract is regenerated every build.
func TestGinTargetDeclaresOnceServiceABI(t *testing.T) {
	target, err := LoadTarget("../../../templates/gin.v2")
	if err != nil {
		t.Fatal(err)
	}
	reg, err := LoadRegistry(target)
	if err != nil {
		t.Fatal(err)
	}
	impl, ok := reg.Get("service_impl")
	if !ok {
		t.Fatal("gin.v2 must declare a service_impl overlay")
	}
	if !impl.Once {
		t.Error("service_impl must be once: the implementation is the developer's file")
	}
	if _, ok := impl.Abi[AbiServiceSignature]; !ok {
		t.Error("service_impl must declare the service_signature ABI")
	}
	contract, ok := reg.Get("service_contract")
	if !ok {
		t.Fatal("gin.v2 must declare a service_contract overlay")
	}
	if contract.Once || len(contract.Abi) != 0 {
		t.Error("service_contract must be regenerated every build (not once, no ABI)")
	}
}

// TestGinTargetVerifyAndRuntimeDeclarations asserts the target declares the
// T1 and T2 sections the runner executes — a target with an empty verify
// section would produce a green entry that checked nothing.
func TestGinTargetVerifyAndRuntimeDeclarations(t *testing.T) {
	target, err := LoadTarget("../../../templates/gin.v2")
	if err != nil {
		t.Fatal(err)
	}
	if len(target.Verify) == 0 {
		t.Fatal("gin.v2 declares no verify checks; the T1 layer would assert nothing")
	}
	for _, check := range target.Verify {
		if !check.Required {
			t.Errorf("verify check %q must be required: a skipped toolchain is an unresolved gate", check.Name)
		}
	}
	rt := target.Runtime
	if rt == nil {
		t.Fatal("gin.v2 declares no runtime section; it cannot host behavioral scenarios")
	}
	if rt.Start == "" || rt.ReadyURL == "" || len(rt.Reset) == 0 {
		t.Error("gin.v2 runtime must declare start, ready_url and reset")
	}
	if rt.Image != "" {
		t.Error("gin.v2 runtime must not name a container image: the runner cannot pull or build one")
	}
}
