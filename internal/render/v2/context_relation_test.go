package v2

import (
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// This file is the gate on the frontend SPELLING of a predicate, for the
// cross-slot relations (context_relation.go).
//
// Why it exists, recorded because the absence is the interesting part.
// frontRelationGuard had NO test at all, and the neighbouring action-side test
// (TestFrontPreconditionsCoverTheOperatorClosedSet) asserts only that each
// operator compiles to a guard DISTINCT from every other operator's. Distinctness
// survives swapping the comparison signs: `>` and `<` are still two different
// strings. So inverting greater_than and less_than in frontRelationGuard left
// the whole repository green — `go test ./internal/...` PASS (21 packages), and
// conformance interact.x6 / layout.x6 / aggregate all PASS.
//
// That is the worst shape a rendering defect can take. An inverted comparison
// still COMPILES, still renders, still looks like a guard, and gates the page
// exactly backwards: a `greater_than: 10000` relation reveals the wrong rows.
// Nothing about the emitted file says it is wrong. So the assertion here is
// deliberately about the SIGN, not about the guard being present.

// relationGuard compiles one relation's predicate through the real path, so the
// assertion below reads the same function the template reads.
func relationGuard(t *testing.T, op string, values []string) string {
	t.Helper()
	rel := tir.PageRelation{
		Kind:   "conditional-reveal",
		Class:  "x",
		Source: "amount",
		Target: "detail",
		Effect: "reveal",
		When:   &tir.RelationPredicate{Field: "amount", Op: op, Values: values},
	}
	got, err := frontRelationGuard("Ledger", rel, "form.amount")
	if err != nil {
		t.Fatalf("op %s must compile: %v", op, err)
	}
	return got
}

// The comparison operators are the two whose frontend spelling carries DIRECTION,
// so they are asserted by direction rather than by presence. Every other operator
// in the closed set is polarity-free or covered by the distinctness test on the
// action side; these two are the ones a swap leaves indistinguishable.
func TestRelationComparisonOperatorsKeepTheirDirection(t *testing.T) {
	cases := []struct {
		op   string
		want string
	}{
		// greater_than means "strictly above the bound". A guard reading `<`
		// admits exactly the rows the author excluded.
		{"greater_than", "Number(form.amount ?? 0) > 100"},
		// less_than means "strictly below the bound".
		{"less_than", "Number(form.amount ?? 0) < 100"},
	}
	for _, tc := range cases {
		got := relationGuard(t, tc.op, []string{"100"})
		if got != tc.want {
			t.Errorf("%s compiled to\n\t%q\nwant\n\t%q", tc.op, got, tc.want)
		}
	}
}

// The two must stay MIRRORED, not merely both present. A change that made both
// compile to `>=`, or that routed both through one branch, passes a
// presence-per-operator test and fails this one.
func TestRelationComparisonOperatorsAreMirrored(t *testing.T) {
	gt := relationGuard(t, "greater_than", []string{"100"})
	lt := relationGuard(t, "less_than", []string{"100"})
	if !strings.Contains(gt, " > ") {
		t.Errorf("greater_than lost its strict-above reading: %q", gt)
	}
	if !strings.Contains(lt, " < ") {
		t.Errorf("less_than lost its strict-below reading: %q", lt)
	}
	if gt == lt {
		t.Errorf("both comparison operators compile to %q — one direction is dead", gt)
	}
}

// The bound is read as a NUMBER, and a non-numeric one fails the render rather
// than compiling to `Number(x) > NaN`, which is false for every row and so reads
// as a guard that gates nothing.
func TestRelationComparisonRejectsANonNumericBound(t *testing.T) {
	rel := tir.PageRelation{
		Kind: "conditional-reveal", Source: "amount", Target: "detail", Effect: "reveal",
		When: &tir.RelationPredicate{Field: "amount", Op: "greater_than", Values: []string{"many"}},
	}
	_, err := frontRelationGuard("Ledger", rel, "form.amount")
	if err == nil || !strings.Contains(err.Error(), "not a number") {
		t.Fatalf("a non-numeric bound must fail the render, got err = %v", err)
	}
}

// The relation-side closed set and the action-side one are documented as the same
// ten operators, held equal by this test. context_relation.go cites it by name;
// the test did not exist, so the claim was unchecked.
func TestRelationPredicateOpsMatchActionOps(t *testing.T) {
	if len(relationPredicateOps) != len(frontPredicateOps) {
		t.Fatalf("relation set has %d operators, action set has %d",
			len(relationPredicateOps), len(frontPredicateOps))
	}
	for op := range frontPredicateOps {
		if !relationPredicateOps[op] {
			t.Errorf("action compiles %q but the relation side rejects it", op)
		}
	}
	for op := range relationPredicateOps {
		if !frontPredicateOps[op] {
			t.Errorf("relation compiles %q but the action side rejects it", op)
		}
	}
}

// Every operator in the relation closed set must reach a guard, and no two may
// collapse onto one. This is the relation-side twin of the action-side
// distinctness test, which frontRelationGuard previously had no coverage of at
// all.
func TestRelationPredicateOpsCoverTheClosedSet(t *testing.T) {
	values := map[string][]string{
		"is_empty": nil, "is_not_empty": nil, "equals": {"draft"}, "not_equals": {"draft"},
		"is_true": nil, "is_false": nil, "one_of": {"draft", "sent"}, "ref_is_sentinel": nil,
		"greater_than": {"100"}, "less_than": {"100"},
	}
	if len(values) != len(relationPredicateOps) {
		t.Fatalf("this test covers %d operators, the closed set has %d",
			len(values), len(relationPredicateOps))
	}
	seen := map[string]string{}
	for op := range relationPredicateOps {
		got := relationGuard(t, op, values[op])
		if got == "" {
			t.Errorf("op %s compiled to an empty guard", op)
			continue
		}
		if other, dup := seen[got]; dup {
			t.Errorf("ops %s and %s compile to the same guard %q — one is a dead closed-set value", op, other, got)
		}
		seen[got] = op
	}
}
