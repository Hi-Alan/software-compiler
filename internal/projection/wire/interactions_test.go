package wire_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/projection/wire"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// This file pins the pure-presentation half of L4 (spec/11 §2.3): the
// relations ride the list view's wire shape as data, and filter-linkage — the
// one Kind whose effect leaves the page — is cross-checked against the query
// face the contract itself composed. The branch assertions are on messages for
// the same reason blocks_branch_test.go's are: every refusal here carries
// PRES-032, so only the message can say WHICH rule refused.

// pureRelation builds a PageRelation the way ProjectRelations would carry it:
// the class is derived from Kind, so the fixture does not state it twice.
func pureRelation(kind, source, target string, when *tir.RelationPredicate) tir.PageRelation {
	return tir.PageRelation{
		Kind: kind, Class: "pure-presentation",
		Source: source, Target: target, When: when,
	}
}

func pred(field, op string, values ...string) *tir.RelationPredicate {
	return &tir.RelationPredicate{Field: field, Op: op, Values: values}
}

// listView returns the composed list ViewShape, failing when the contract has
// none.
func listView(t *testing.T, contract *wire.Contract) *wire.ViewShape {
	t.Helper()
	for i := range contract.Views {
		if contract.Views[i].ViewID == "/tickets" {
			return &contract.Views[i]
		}
	}
	t.Fatalf("the contract has no list view: %+v", contract.Views)
	return nil
}

// TestPureInteractionsAreComposedOntoTheListView is the positive half: all four
// Kinds ride the shape in declaration order with their conditions intact, and
// relations of the other classes — which the page also carries — do not leak
// into the list's interaction face.
func TestPureInteractionsAreComposedOntoTheListView(t *testing.T) {
	dp, backend, frontend := blocksFixture()
	frontend.Pages[0].Relations = []tir.PageRelation{
		pureRelation("filter-linkage", "title", "created_at", pred("title", "is_not_empty")),
		pureRelation("badge-count", "", "category", pred("created_at", "is_not_empty")),
		pureRelation("master-selection", "", "title", pred("category", "is_not_empty")),
		pureRelation("selection-action", "", "title", pred("title", "equals", "open")),
		// The other classes are not the list's client behaviour: a rule-bound
		// relation renders on the form's controls and an advisory on its own
		// channel, so neither belongs in Interactions.
		{Kind: "conditional-required", Class: "rule-bound", Target: "title", Effect: "require"},
		{Kind: "conditional-reveal", Class: "rule-bound", Target: "title", Effect: "reveal", Advisory: true},
	}
	contract, diags, err := wire.Wire(dp, backend, frontend)
	if err != nil {
		t.Fatalf("Wire: %v", err)
	}
	if len(diags) != 0 {
		t.Fatalf("a legal interaction face must compose silently: %s", summarize(diags))
	}
	view := listView(t, contract)
	want := []wire.PureInteractionShape{
		{Kind: "filter-linkage", Source: "title", Target: "created_at", When: wire.PredicateShape{Field: "title", Op: "is_not_empty"}},
		{Kind: "badge-count", Target: "category", When: wire.PredicateShape{Field: "created_at", Op: "is_not_empty"}},
		{Kind: "master-selection", Target: "title", When: wire.PredicateShape{Field: "category", Op: "is_not_empty"}},
		{Kind: "selection-action", Target: "title", When: wire.PredicateShape{Field: "title", Op: "equals", Values: []string{"open"}}},
	}
	if !reflect.DeepEqual(view.Interactions, want) {
		t.Fatalf("interactions = %+v, want %+v", view.Interactions, want)
	}
}

// TestFilterLinkageNeedsAFilterBar: the linkage evaluates its condition over
// the bar's current values, so a page with no bar has nothing to drive. The
// row-level Kinds still compose — only the linkage is refused.
func TestFilterLinkageNeedsAFilterBar(t *testing.T) {
	dp, backend, frontend := blocksFixture()
	frontend.Pages[0].Layout = nil
	frontend.Pages[0].Relations = []tir.PageRelation{
		pureRelation("filter-linkage", "title", "created_at", pred("title", "is_not_empty")),
		pureRelation("badge-count", "", "category", pred("created_at", "is_not_empty")),
	}
	contract, diags, err := wire.Wire(dp, backend, frontend)
	if err != nil {
		t.Fatalf("Wire: %v", err)
	}
	d := firstDiag(t, diags, "PRES-032")
	if !strings.Contains(d.Message, "requires a filter-bar") {
		t.Fatalf("the refusal must name the missing bar; got: %s", d.Message)
	}
	view := listView(t, contract)
	if len(view.Interactions) != 1 || view.Interactions[0].Kind != "badge-count" {
		t.Fatalf("only the linkage is refused; the row-level Kind must still compose: %+v", view.Interactions)
	}
}

// TestFilterLinkageSourceMustBeABarField: the source must be a control the bar
// provides. `category` is a page column but not an L3 filter key, so the bar
// renders no control for it and nothing supplies the value.
func TestFilterLinkageSourceMustBeABarField(t *testing.T) {
	dp, backend, frontend := blocksFixture()
	frontend.Pages[0].Relations = []tir.PageRelation{
		pureRelation("filter-linkage", "category", "created_at", pred("title", "is_not_empty")),
	}
	contract, diags, err := wire.Wire(dp, backend, frontend)
	if err != nil {
		t.Fatalf("Wire: %v", err)
	}
	d := firstDiag(t, diags, "PRES-032")
	if !strings.Contains(d.Message, `reads source "category"`) {
		t.Fatalf("the refusal must name the source; got: %s", d.Message)
	}
	if !strings.Contains(d.Message, "filter-bar does not provide") {
		t.Fatalf("the refusal must say the bar provides no such control; got: %s", d.Message)
	}
	if len(listView(t, contract).Interactions) != 0 {
		t.Fatal("a refused linkage must not be composed")
	}
}

// TestFilterLinkageWhenFieldMustBeABarField: the condition is evaluated over
// the bar's current values, so reading a field the bar does not control would
// read `undefined` at every evaluation.
func TestFilterLinkageWhenFieldMustBeABarField(t *testing.T) {
	dp, backend, frontend := blocksFixture()
	frontend.Pages[0].Relations = []tir.PageRelation{
		pureRelation("filter-linkage", "title", "created_at", pred("category", "is_not_empty")),
	}
	_, diags, err := wire.Wire(dp, backend, frontend)
	if err != nil {
		t.Fatalf("Wire: %v", err)
	}
	d := firstDiag(t, diags, "PRES-032")
	if !strings.Contains(d.Message, `evaluates its `+"`when`"+` over "category"`) {
		t.Fatalf("the refusal must name the when field; got: %s", d.Message)
	}
}

// TestFilterLinkageTargetMustBeAFilterKey: the target is the parameter the
// linkage merges into the list request, so it must be one the list source
// declares — otherwise the merge is a parameter nothing reads.
func TestFilterLinkageTargetMustBeAFilterKey(t *testing.T) {
	dp, backend, frontend := blocksFixture()
	frontend.Pages[0].Relations = []tir.PageRelation{
		pureRelation("filter-linkage", "title", "category", pred("title", "is_not_empty")),
	}
	_, diags, err := wire.Wire(dp, backend, frontend)
	if err != nil {
		t.Fatalf("Wire: %v", err)
	}
	d := firstDiag(t, diags, "PRES-032")
	if !strings.Contains(d.Message, "does not declare as a filter key") {
		t.Fatalf("the refusal must say the target is outside L3; got: %s", d.Message)
	}
	for _, key := range []string{"created_at", "title", "updated_at"} {
		if !strings.Contains(d.Message, key) {
			t.Fatalf("the refusal must enumerate the legal filter keys (missing %q); got: %s", key, d.Message)
		}
	}
}

// TestPureInteractionWithoutWhenIsRefused pins the boundary refusal: a pure
// relation with no condition would compile to a guard over nothing. The
// presentation pass refuses it first (PAT-VAL-020); the wire refuses it again
// so a hand-built IR cannot carry a conditionless effect into the templates.
func TestPureInteractionWithoutWhenIsRefused(t *testing.T) {
	dp, backend, frontend := blocksFixture()
	frontend.Pages[0].Relations = []tir.PageRelation{
		pureRelation("badge-count", "", "category", nil),
	}
	contract, diags, err := wire.Wire(dp, backend, frontend)
	if err != nil {
		t.Fatalf("Wire: %v", err)
	}
	d := firstDiag(t, diags, "PRES-032")
	if !strings.Contains(d.Message, "no `when`") {
		t.Fatalf("the refusal must say the condition is missing; got: %s", d.Message)
	}
	if len(listView(t, contract).Interactions) != 0 {
		t.Fatal("a conditionless relation must not be composed")
	}
}

// TestNonListPagesCarryNoInteractions keeps the host rule total at the wire
// boundary: a relation that reached a form page's carrier (which the
// presentation pass now refuses) is not projected onto the form's shape.
func TestNonListPagesCarryNoInteractions(t *testing.T) {
	dp, backend, frontend := blocksFixture()
	frontend.Pages[1].Relations = []tir.PageRelation{
		pureRelation("badge-count", "", "title", pred("title", "is_not_empty")),
	}
	contract, _, err := wire.Wire(dp, backend, frontend)
	if err != nil {
		t.Fatalf("Wire: %v", err)
	}
	for _, v := range contract.Views {
		if v.Kind != "list" && len(v.Interactions) != 0 {
			t.Fatalf("view %s is kind %q but carries interactions: %+v", v.ViewID, v.Kind, v.Interactions)
		}
	}
}
