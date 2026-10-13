package pipeline

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/tir"
	"gopkg.in/yaml.v3"
)

// tirColumnOfType builds a one-column table carrying the given BIR column type,
// for exercising toMigTable's mapping directly.
func tirColumnOfType(typ string) tir.Table {
	return tir.Table{Name: "t", Columns: []tir.Column{{Name: "c", Type: typ, Nullable: true}}}
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// guardRepoRoot returns the repository root, derived from this file's own
// location (internal/render/pipeline → repo root) so the guard is independent
// of the working directory the test binary happens to run in.
func guardRepoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", ".."))
}

// backendColumnTypeEnum extracts the column `type` enum from
// schemas/backend.ir.schema.yaml. That enum is a pure DESIGN CONTRACT: until
// this guard existed, nothing compared it against toMigTable's switch, so the
// two could drift apart silently (see the report for the worked example).
func backendColumnTypeEnum(t *testing.T) []string {
	t.Helper()
	path := filepath.Join(guardRepoRoot(t), "schemas", "backend.ir.schema.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var schema map[string]any
	if err := yaml.Unmarshal(data, &schema); err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}

	cur := any(schema)
	// properties → schema → properties → tables → items → properties →
	// columns → items → properties → type → enum
	for _, step := range []string{
		"properties", "schema", "properties", "tables", "items",
		"properties", "columns", "items", "properties", "type", "enum",
	} {
		m, ok := cur.(map[string]any)
		if !ok {
			t.Fatalf("%s: cannot descend into %q: expected mapping, got %T", path, step, cur)
		}
		next, ok := m[step]
		if !ok {
			t.Fatalf("%s: column type enum not found (missing key %q in path)", path, step)
		}
		cur = next
	}

	raw, ok := cur.([]any)
	if !ok {
		t.Fatalf("%s: column type enum is %T, want sequence", path, cur)
	}
	out := make([]string, 0, len(raw))
	for _, v := range raw {
		s, ok := v.(string)
		if !ok {
			t.Fatalf("%s: column type enum contains non-string %v (%T)", path, v, v)
		}
		out = append(out, s)
	}
	if len(out) == 0 {
		t.Fatalf("%s: column type enum is empty", path)
	}
	return out
}

// toMigTableCaseArms returns the set of BIR column types that toMigTable
// handles with an EXPLICIT `case` arm. It reads the switch from the source
// rather than inferring it from behaviour, because the behaviour alone cannot
// distinguish "explicit arm" from "fell through to default" — an arm that
// assigns mc.Type = "string" is indistinguishable from the default arm by
// output alone, yet only the former is deliberate.
//
// Parsing the AST (rather than grepping the text) means a commented-out or
// string-embedded "case \"bigint\"" cannot satisfy the guard.
func toMigTableCaseArms(t *testing.T) map[string]bool {
	t.Helper()
	path := filepath.Join(guardRepoRoot(t), "internal", "render", "pipeline", "crud_backend_vm.go")
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}

	var fn *ast.FuncDecl
	for _, decl := range file.Decls {
		if d, ok := decl.(*ast.FuncDecl); ok && d.Name.Name == "toMigTable" {
			fn = d
			break
		}
	}
	if fn == nil {
		t.Fatalf("%s: func toMigTable not found", path)
	}

	// The switch under test is the one switching on the column's Type field.
	var target *ast.SwitchStmt
	ast.Inspect(fn, func(n ast.Node) bool {
		sw, ok := n.(*ast.SwitchStmt)
		if !ok {
			return true
		}
		sel, ok := sw.Tag.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if x, ok := sel.X.(*ast.Ident); ok && x.Name == "c" && sel.Sel.Name == "Type" {
			target = sw
			return false
		}
		return true
	})
	if target == nil {
		t.Fatalf("%s: toMigTable has no `switch c.Type` statement", path)
	}

	arms := map[string]bool{}
	for _, stmt := range target.Body.List {
		cc := stmt.(*ast.CaseClause)
		for _, expr := range cc.List {
			lit, ok := expr.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				continue // non-literal case (e.g. a const); not a BIR type name
			}
			val, err := strconv.Unquote(lit.Value)
			if err != nil {
				t.Fatalf("%s: unquote case literal %s: %v", path, lit.Value, err)
			}
			arms[val] = true
		}
	}
	if len(arms) == 0 {
		t.Fatalf("%s: toMigTable's switch has no explicit string case arms", path)
	}
	return arms
}

// documentedStringFallbacks lists the schema column types that intentionally
// have NO explicit `case` arm in toMigTable and instead rely on its
// `default` arm.
//
// The default arm is deliberate design, not an oversight: it carries the
// column's declared type through (mc.Type = c.Type), so BIR field type
// `principal` — lowered to column type "string" by internal/pass/lower.go —
// and the string column itself both resolve to "string" as an identity, while
// any type the switch does not name keeps its own name and is then rejected
// by Preflight("columns", …) if the target ships no fragment for it (loud,
// not silent). Because the non-cased types are NOT in the schema enum, this
// guard is deliberately ONE-DIRECTIONAL (schema ⊆ switch). Requiring the
// reverse direction would force every pass-through type into the schema enum,
// i.e. over-constrain a working fallback.
//
// Every entry must carry the reason it is a designed fallback rather than a
// forgotten arm — an undocumented value here is indistinguishable from drift.
var documentedStringFallbacks = map[string]string{
	"string": "identity: the default arm carries the declared type through (mc.Type = c.Type), and for a string column that is exactly \"string\", which is the correct rendering; the string.php.jet fragment is the one the default arm resolves",
}

// TestBackendSchemaColumnTypesHaveMigrationArm is the drift guard.
//
// It asserts one direction only — every value in backend.ir.schema.yaml's
// column `type` enum must be EITHER an explicit `case` arm in toMigTable OR a
// documented entry in documentedStringFallbacks. A schema value that satisfies
// neither is drift: the compiler would accept the column, and the render layer
// would quietly emit a text column for it, with no error anywhere.
//
// The concrete failure this exists to prevent: when bigint was added to the
// enum, updating the schema without adding `case "bigint"` would have made
// every bigint column render as `$table->string(...)` — syntactically valid
// PHP, semantically wrong, and invisible to review.
func TestBackendSchemaColumnTypesHaveMigrationArm(t *testing.T) {
	arms := toMigTableCaseArms(t)
	for _, want := range backendColumnTypeEnum(t) {
		if arms[want] {
			continue
		}
		if reason, ok := documentedStringFallbacks[want]; ok {
			t.Logf("schema column type %q relies on toMigTable's default arm — %s", want, reason)
			continue
		}
		t.Errorf("backend.ir.schema.yaml declares column type %q but toMigTable has no explicit `case %q` arm and it is not a documented fallback: it would silently render via the default arm as a text column. Either add the arm (plus its columns/%s.php.jet fragment) or record why the default arm is correct here.", want, want, want)
	}
}

// TestToMigTableEmittedTypesHaveColumnFragments is the render-side
// counterpart: every column type toMigTable can emit must resolve to a real
// `columns/<type>.php.jet` fragment in EVERY backend target.
//
// The arm guard above catches a forgotten switch arm; this catches the other
// half of the same silent-degradation pair — an arm that maps to a type name
// no target ships a fragment for. RunBackend would fail loudly there (Preflight
// rejects the unknown key), so this test localises the breakage to the actual
// cause instead of leaving it to surface as an opaque render error.
func TestToMigTableEmittedTypesHaveColumnFragments(t *testing.T) {
	root := filepath.Join(guardRepoRoot(t), "templates")
	targets, err := filepath.Glob(filepath.Join(root, "*", "target.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if len(targets) == 0 {
		t.Fatalf("no backend target manifests under %s", root)
	}

	// Emitted type names, obtained behaviourally so the expectation tracks the
	// real mapping (including the non-identity reference → foreignId rename)
	// rather than a hand-copied list that could itself drift.
	arms := toMigTableCaseArms(t)
	emitted := map[string]bool{}
	for arm := range arms {
		mc := toMigTable(tirColumnOfType(arm)).Columns[0]
		emitted[mc.Type] = true
	}

	for _, manifest := range targets {
		m, err := LoadManifest(filepath.Dir(manifest))
		if err != nil {
			t.Fatalf("%s: %v", manifest, err)
		}
		if m.Kind != KindBackend {
			continue
		}
		t.Run(m.Name, func(t *testing.T) {
			for _, typ := range sortedKeys(emitted) {
				frag := filepath.Join(root, m.Name, "overlays", "columns", typ+".php.jet")
				if _, err := os.Stat(frag); err != nil {
					t.Errorf("%s target emits column type %q but ships no fragment at %s: toMigTable would resolve to a text column (or fail Preflight)", m.Name, typ, frag)
				}
			}
		})
	}
}
