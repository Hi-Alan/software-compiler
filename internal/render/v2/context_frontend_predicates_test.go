package v2

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/projection/wire"
)

// context_frontend_predicates_test.go — A5 (R-21): the frontend predicate and
// accessor spellings are target data. The compiler owns the ten-operator
// closed set and the placeholder substitution; target.yaml owns every
// expression. These tests pin both halves: the load-time shape checks, the
// use-time fail-loud, and the mechanical boundary that keeps JS spelling out
// of this package.

// actionVocabularyProbe is the smallest manifest LoadTarget accepts, so each
// case below adds only the action block under test.
const actionVocabularyProbe = `name: probe
kind: frontend
driver: generic
root: frontend
language: {types: {string: string}}
paths: {model: "model"}
`

func loadActionVocabularyProbe(t *testing.T, actionBlock string) (*Target, error) {
	t.Helper()
	dir := t.TempDir()
	manifest := actionVocabularyProbe + actionBlock
	if err := os.WriteFile(filepath.Join(dir, manifestName), []byte(manifest), 0o644); err != nil {
		t.Fatalf("write manifest: %v", err)
	}
	return LoadTarget(dir)
}

// TestLoadTargetRejectsMalformedPredicateVocabulary is the load-time half:
// an unknown operator, a template missing a required placeholder, or a
// placeholder no substitution would replace all fail the load, naming the
// manifest path and the offending key.
func TestLoadTargetRejectsMalformedPredicateVocabulary(t *testing.T) {
	cases := []struct {
		name   string
		action string
		key    string
	}{
		{
			name:   "unknown predicate operator",
			action: "action: {predicates: {looks_like: \"String({read})\"}}\n",
			key:    "looks_like",
		},
		{
			name:   "predicate missing read",
			action: "action: {predicates: {is_true: \"true\"}}\n",
			key:    "is_true",
		},
		{
			name:   "unknown placeholder",
			action: "action: {predicates: {is_true: \"!{read} && {reed}\"}}\n",
			key:    "is_true",
		},
		{
			name:   "value operator missing value",
			action: "action: {predicates: {equals: \"{read} !== 'x'\"}}\n",
			key:    "equals",
		},
		{
			name:   "one_of missing terms",
			action: "action: {predicates: {one_of: \"{read}\"}}\n",
			key:    "one_of",
		},
		{
			name:   "accessor missing field",
			action: "action: {accessors: {row: \"row\"}}\n",
			key:    "row",
		},
		{
			name:   "accessor unknown placeholder",
			action: "action: {accessors: {form: \"form.{field}.{name}\"}}\n",
			key:    "form",
		},
		{
			name:   "disjunction wrap missing terms",
			action: "action: {disjunction: {wrap: \"x\"}}\n",
			key:    "wrap",
		},
		{
			name:   "disjunction separator carries a placeholder",
			action: "action: {disjunction: {separator: \" {read} \", wrap: \"({terms})\"}}\n",
			key:    "separator",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := loadActionVocabularyProbe(t, tc.action)
			if err == nil {
				t.Fatalf("LoadTarget accepted the malformed vocabulary: %s", tc.action)
			}
			if !strings.Contains(err.Error(), manifestName) {
				t.Errorf("error does not name the manifest: %v", err)
			}
			if !strings.Contains(err.Error(), tc.key) {
				t.Errorf("error does not name the offending key %q: %v", tc.key, err)
			}
		})
	}
}

// The control: the exact vocabulary the shipped targets declare loads.
func TestLoadTargetAcceptsWellFormedPredicateVocabulary(t *testing.T) {
	_, err := loadActionVocabularyProbe(t, `action:
  accessors:
    row: "row.{field}"
    form: "form.{field}"
  predicates:
    is_true: "!{read}"
    equals: "{read} !== '{value}'"
    one_of: "![{terms}].includes({read})"
  disjunction:
    separator: " || "
    wrap: "({terms})"
`)
	if err != nil {
		t.Fatalf("well-formed predicate vocabulary failed to load: %v", err)
	}
}

// TestRenderFrontendFailsOnMissingPredicateSpelling is the use-time half: a
// target that declares predicates but omits one the application uses fails
// the render, naming the operator. It must never fall back to another
// spelling.
func TestRenderFrontendFailsOnMissingPredicateSpelling(t *testing.T) {
	tg, err := LoadTarget(filepath.Join(repoTemplatesRoot(t), "vue"))
	if err != nil {
		t.Fatalf("load templates/vue: %v", err)
	}
	delete(tg.Action.Predicates, "equals")
	r, err := New(tg)
	if err != nil {
		t.Fatalf("new renderer: %v", err)
	}
	w := actionFrontWire()
	for i := range w.Actions {
		if w.Actions[i].Name == "submit" {
			w.Actions[i].Preconditions = []wire.ActionPreconditionWire{
				{Name: "submit_gate", Form: "predicate", Field: "state", Op: "equals", Values: []string{"draft"}},
			}
		}
	}
	r.SetWire(w)
	out := NewWriter(t.TempDir())
	if _, err := r.RenderFrontend(actionFrontendFixture(), actionFrontendBackend(), out); err == nil {
		t.Fatal("render succeeded although the target declares no equals spelling")
	} else {
		if !strings.Contains(err.Error(), "equals") {
			t.Errorf("error does not name the missing operator: %v", err)
		}
		if !strings.Contains(err.Error(), tg.Name) {
			t.Errorf("error does not name the target: %v", err)
		}
	}
}

// TestFrontendTargetsDeclarePredicateVocabulary pins the shipped vocabulary:
// both frontend targets declare all ten operators, both accessors, and a
// non-empty disjunction.
func TestFrontendTargetsDeclarePredicateVocabulary(t *testing.T) {
	ops := []string{
		"is_empty", "is_not_empty", "equals", "not_equals", "is_true",
		"is_false", "one_of", "ref_is_sentinel", "greater_than", "less_than",
	}
	for _, name := range []string{"vue", "vue-cap"} {
		t.Run(name, func(t *testing.T) {
			tg, err := LoadTarget(filepath.Join(repoTemplatesRoot(t), name))
			if err != nil {
				t.Fatalf("load templates/%s: %v", name, err)
			}
			for _, op := range ops {
				if tpl, ok := tg.Action.Predicates[op]; !ok || tpl == "" {
					t.Errorf("target declares no non-empty action.predicates entry for %q", op)
				}
			}
			if len(tg.Action.Predicates) != len(ops) {
				t.Errorf("target declares %d predicates, want exactly the %d-operator closed set", len(tg.Action.Predicates), len(ops))
			}
			for _, kind := range []string{"row", "form"} {
				if tpl, ok := tg.Action.Accessors[kind]; !ok || tpl == "" {
					t.Errorf("target declares no non-empty action.accessors entry for %q", kind)
				}
			}
			if tg.Action.Disjunction.Separator == "" || tg.Action.Disjunction.Wrap == "" {
				t.Errorf("target declares an empty disjunction: separator %q, wrap %q",
					tg.Action.Disjunction.Separator, tg.Action.Disjunction.Wrap)
			}
		})
	}
}

// TestPredicateCompilerCarriesNoJavaScript is the mechanical A5 boundary:
// the predicate compiler may hold the operator set and substitution logic,
// never a JS operator or function spelling. Those live only in target.yaml.
func TestPredicateCompilerCarriesNoJavaScript(t *testing.T) {
	src, err := os.ReadFile("context_frontend_action.go")
	if err != nil {
		t.Fatalf("read predicate compiler: %v", err)
	}
	for _, banned := range []string{
		`"String(`, `"Number(`, `".includes(`, `" || "`, `"?? '"`, `"!== '"`, `"=== '"`, `"![`,
	} {
		if strings.Contains(string(src), banned) {
			t.Errorf("context_frontend_action.go carries the JS spelling %s; predicate spelling belongs to target.yaml", banned)
		}
	}
}
