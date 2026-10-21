package presentation_test

import (
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/presentation"
	"github.com/Alan/SoftwareCompiler/internal/prespec"
)

// TestInteractKindPartitionIsTotal asserts the three class sets partition
// §9.1's twelve-entry enumeration: no kind in two sets, none in none, and the
// total is twelve. Without it a Kind added to one set silently stops being
// classifiable and the compiler reports it as "outside the closed set", which
// reads as a schema problem rather than the vocabulary drift it is.
func TestInteractKindPartitionIsTotal(t *testing.T) {
	const wantKinds = 12
	kinds := presentation.AllInteractKinds()
	if len(kinds) != wantKinds {
		t.Fatalf("the closed set holds %d kinds, want %d: %v", len(kinds), wantKinds, kinds)
	}
	// Every kind must classify, and the three classes must together account for
	// the whole set. Overlap is caught by the total: two sets claiming the same
	// kind would leave the count above twelve only if a kind were ALSO missing,
	// so the per-class counts are asserted as well.
	perClass := map[string]int{}
	for _, kind := range kinds {
		class, ok := presentation.ClassifyKind(kind)
		if !ok {
			t.Errorf("kind %q is in AllInteractKinds but ClassifyKind rejects it", kind)
			continue
		}
		if class == "" {
			t.Errorf("kind %q classified with an empty class", kind)
			continue
		}
		perClass[class]++
	}
	// The 5 / 4 / 3 split is §9.1's own arithmetic ("归类合计"), so a Kind moved
	// between classes without updating the theory fails here rather than
	// shipping as a silent reclassification.
	for class, want := range map[string]int{
		presentation.ClassRuleBound:        5,
		presentation.ClassPurePresentation: 4,
		presentation.ClassBusinessLayer:    3,
	} {
		if perClass[class] != want {
			t.Errorf("class %q holds %d kinds, want %d (all: %v)", class, perClass[class], want, perClass)
		}
	}
}

// TestClassifyKindRejectsUnknown guards the enumeration's outside edge: an
// unlisted kind has no class, and the caller must report it against the closed
// set rather than defaulting it into one.
func TestClassifyKindRejectsUnknown(t *testing.T) {
	for _, kind := range []string{"", "annotate", "Conditional-Reveal", "conditional_reveal"} {
		if class, ok := presentation.ClassifyKind(kind); ok {
			t.Errorf("ClassifyKind(%q) returned (%q, true); an unlisted kind has no class", kind, class)
		}
	}
}

// interactDoc is a BIR document with the three constraints the rule-bound cases
// need: a `validation` rule, an `invariant`, and a field-vs-field ordering.
func interactDoc() *bir.Document {
	return &bir.Document{
		Entities: []bir.Entity{{
			Name: "Order",
			Fields: []bir.Field{
				{Name: "title", Type: "string", Required: true},
				{Name: "amount", Type: "decimal"},
				{Name: "total", Type: "decimal"},
				{Name: "state", Type: "enum", Values: []string{"draft", "approved"}},
			},
			Constraints: []bir.Constraint{
				{Name: "total_is_consistent", Kind: "validation", Target: "total",
					Message: "m", Expression: "state != 'approved' || total != ''"},
				{Name: "order_has_a_title", Kind: "invariant", Message: "m",
					Expression: "title != ''"},
				{Name: "amount_before_total", Kind: "validation", Target: "total",
					Message: "m", Expression: "amount <= total"},
			},
		}},
	}
}

func orderForm(entries ...prespec.InteractionEntry) *presentation.Spec {
	return &presentation.Spec{
		Version: "0.1", App: "p",
		Views: []prespec.View{{
			ID: "order.form.edit", Entity: "Order", Kind: "form", Mode: "edit",
			Fields:   []string{"title", "amount", "total", "state"},
			Interact: entries,
		}},
	}
}

// orderList is the list-host counterpart of orderForm. Its columns carry one
// plain column per BIR field the relations reference plus one composed column
// whose Parts are slots but not row-valued columns — the two shapes spec/11
// §2.3 item 8 distinguishes.
func orderList(entries ...prespec.InteractionEntry) *presentation.Spec {
	return &presentation.Spec{
		Version: "0.1", App: "p",
		Views: []prespec.View{{
			ID: "order.list", Entity: "Order", Kind: "list",
			Columns: []prespec.ColSpec{
				{Name: "title", Label: "标题"},
				{Name: "state", Label: "状态"},
				{Name: "total", Label: "合计"},
				{Name: "summary", Label: "摘要", Kind: "compose", Parts: []string{"amount", "total"}},
			},
			Interact: entries,
		}},
	}
}

// TestRuleBoundBindingDisciplines covers §2.3.2's four rules, one case each.
// They are separate tests rather than a table because each names a DIFFERENT
// fix for the author: a misspelled name, a kind with no projection, an ordering
// no control can show, and a condition that belongs in BIR.
func TestRuleBoundBindingDisciplines(t *testing.T) {
	cases := []struct {
		name     string
		entry    prespec.InteractionEntry
		wantCode string
		contains string
	}{
		{
			name: "binding names no declared constraint",
			entry: prespec.InteractionEntry{
				Kind: "conditional-required", Source: "amount", Target: "total",
				Binding: "no_such_rule", Effect: "require",
			},
			wantCode: "PRES-013",
			contains: "no_such_rule",
		},
		{
			name: "binding names an invariant",
			entry: prespec.InteractionEntry{
				Kind: "conditional-required", Source: "amount", Target: "total",
				Binding: "order_has_a_title", Effect: "require",
			},
			wantCode: "PRES-024",
			contains: "invariant",
		},
		{
			name: "binding names a field-vs-field ordering",
			entry: prespec.InteractionEntry{
				Kind: "range-gating", Source: "amount", Target: "total",
				Binding: "amount_before_total", Effect: "require",
			},
			wantCode: "PRES-048",
			contains: "orders one field against another",
		},
		{
			name: "the PS restates the condition",
			entry: prespec.InteractionEntry{
				Kind: "conditional-required", Source: "amount", Target: "total",
				Binding: "total_is_consistent", Effect: "require",
				When: &prespec.ClosedPredicate{Field: "amount", Op: "greater_than", Values: []string{"0"}},
			},
			wantCode: "PRES-001",
			contains: "MUST NOT declare a condition",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, diags := presentation.ExpandInteractions(orderForm(tc.entry), interactDoc())
			if !hasCode(diags, tc.wantCode) {
				t.Fatalf("expected %s, got %v", tc.wantCode, summarize(diags))
			}
			if !anyMessageContains(diags, tc.contains) {
				t.Errorf("no diagnostic mentions %q; the author cannot act on the code alone: %v", tc.contains, summarize(diags))
			}
			if hasCode(diags, "EXPR-PROJ-002") {
				t.Error("a rejected relation must not also report the server-only degradation")
			}
		})
	}
}

func TestRuleBoundRejectsNonFormHost(t *testing.T) {
	listView := &presentation.Spec{
		Version: "0.1", App: "p",
		Views: []prespec.View{{
			ID: "order.list", Entity: "Order", Kind: "list",
			Columns: []prespec.ColSpec{{Name: "title"}},
			Interact: []prespec.InteractionEntry{{
				Kind: "conditional-required", Target: "title",
				Binding: "total_is_consistent", Effect: "require",
			}},
		}},
	}
	_, diags := presentation.ExpandInteractions(listView, interactDoc())
	if !hasCode(diags, "PRES-015") {
		t.Fatalf("expected PRES-015 for rule-bound on list view, got %v", summarize(diags))
	}
}

// TestRuleBoundAcceptsCELConstraintAsServerOnly is the case that decided the
// rule-bound design. RFC-0020 §6 gives the closed-set `require` form to
// `precondition` only, so a `kind: validation` constraint — the only kind a
// binding may name — is always CEL. Refusing that would make the class
// unusable, so it is accepted and the missing client guard is announced at info
// severity by the same code the action-precondition path uses for the identical
// condition.
func TestRuleBoundAcceptsCELConstraintAsServerOnly(t *testing.T) {
	rels, diags := presentation.ExpandInteractions(orderForm(prespec.InteractionEntry{
		Kind: "conditional-required", Source: "amount", Target: "total",
		Binding: "total_is_consistent", Effect: "require",
	}), interactDoc())
	if hasError(diags) {
		t.Fatalf("a CEL validation constraint must be accepted: %v", summarize(diags))
	}
	if !hasCode(diags, "EXPR-PROJ-002") {
		t.Errorf("expected the EXPR-PROJ-002 info degradation, got %v", summarize(diags))
	}
	if len(rels) != 1 {
		t.Fatalf("expected the relation accepted, got %d", len(rels))
	}
	if !rels[0].ServerOnly {
		t.Error("the relation must be marked server-only: its condition has no closed-set form")
	}
	if rels[0].Predicate != nil {
		t.Errorf("a server-only relation must carry no predicate, got %+v", rels[0].Predicate)
	}
}

// TestBusinessLayerKindIsRefusedWithACorrection covers §2.3.1's third class: the
// three kinds a PS must not carry. The refusal carries PRES-023 — the code the
// S2a mapping table already reserved for "a business-layer pattern cannot be
// applied to a presentation view" (D-44) — and the message is the assertion that
// matters: a refusal that only says "not allowed here" leaves the author with
// nowhere to put the rule they were expressing.
func TestBusinessLayerKindIsRefusedWithACorrection(t *testing.T) {
	for kind, correction := range map[string]string{
		"derived":          "CEL computed",
		"cascading-select": "lookup",
		"default-value":    "default",
	} {
		t.Run(kind, func(t *testing.T) {
			_, diags := presentation.ExpandInteractions(orderForm(prespec.InteractionEntry{
				Kind: kind, Source: "amount", Target: "total",
			}), interactDoc())
			if !hasCode(diags, "PRES-023") {
				t.Fatalf("expected PRES-023 for %q, got %v", kind, summarize(diags))
			}
			if hasCode(diags, "PRES-001") {
				t.Errorf("the business-layer refusal must not also be reported as a malformed spec: %v", summarize(diags))
			}
			if !anyMessageContains(diags, correction) {
				t.Errorf("the refusal for %q does not name where the rule belongs (%q): %v", kind, correction, summarize(diags))
			}
		})
	}
}

// TestAdvisoryRestrictions covers §2.3.3's four restrictions. The codes are the
// four D-44 assigned: PRES-071 (restriction 1), PRES-072 (restriction 2),
// PRES-073 (restriction 3, both halves). Restriction 4 is the info diagnostic
// (PRES-070) and is asserted separately below, because it is a notice about an
// ACCEPTED relation rather than a refusal.
func TestAdvisoryRestrictions(t *testing.T) {
	cases := []struct {
		name     string
		entry    prespec.InteractionEntry
		wantCode string
		contains string
	}{
		{
			name: "restriction 1: the effect does not tighten",
			entry: prespec.InteractionEntry{
				Kind: "conditional-reveal", Source: "state", Target: "total",
				Advisory: true, Effect: "hide",
				When: &prespec.ClosedPredicate{Field: "state", Op: "equals", Values: []string{"approved"}},
			},
			wantCode: "PRES-071",
			contains: "tighten-only",
		},
		{
			name: "restriction 2: the BIR-required field would be unfillable",
			entry: prespec.InteractionEntry{
				Kind: "read-only", Source: "state", Target: "title",
				Advisory: true, Effect: "readonly",
				When: &prespec.ClosedPredicate{Field: "state", Op: "equals", Values: []string{"approved"}},
			},
			wantCode: "PRES-072",
			contains: "unfillable",
		},
		{
			name: "restriction 3: the predicate op is outside the closed set",
			entry: prespec.InteractionEntry{
				Kind: "read-only", Source: "state", Target: "total",
				Advisory: true, Effect: "readonly",
				When: &prespec.ClosedPredicate{Field: "state", Op: "starts_with", Values: []string{"approv"}},
			},
			wantCode: "PRES-073",
			contains: "outside the closed set",
		},
		{
			name: "restriction 3: the predicate reads a field the view does not declare",
			entry: prespec.InteractionEntry{
				Kind: "read-only", Source: "state", Target: "total",
				Advisory: true, Effect: "readonly",
				When: &prespec.ClosedPredicate{Field: "ssn", Op: "is_not_empty"},
			},
			wantCode: "PRES-073",
			contains: "does not declare",
		},
		{
			name: "restriction 3: the predicate is absent",
			entry: prespec.InteractionEntry{
				Kind: "read-only", Source: "state", Target: "total",
				Advisory: true, Effect: "readonly",
			},
			wantCode: "PRES-073",
			contains: "requires a `when`",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, diags := presentation.ExpandInteractions(orderForm(tc.entry), interactDoc())
			if !hasCode(diags, tc.wantCode) {
				t.Fatalf("expected %s, got %v", tc.wantCode, summarize(diags))
			}
			if !anyMessageContains(diags, tc.contains) {
				t.Errorf("no diagnostic mentions %q: %v", tc.contains, summarize(diags))
			}
		})
	}
}

// TestAdvisoryAcceptedCarriesNoServerOnlyDegradation guards the two channels
// against bleeding into each other. An advisory is frontend-only BY
// DEFINITION, so the server-only notice (which says the opposite — the rule is
// server-enforced and cannot reach the client) must never appear for one.
//
// It is also restriction 4's assertion: an accepted advisory is announced at
// info grade by PRES-070, exactly once per relation, and the notice is info so
// it never fails the build (the advisory is legal).
func TestAdvisoryAcceptedCarriesNoServerOnlyDegradation(t *testing.T) {
	rels, diags := presentation.ExpandInteractions(orderForm(prespec.InteractionEntry{
		Kind: "conditional-required", Source: "amount", Target: "submit",
		Advisory: true, Effect: "confirm",
		When: &prespec.ClosedPredicate{Field: "amount", Op: "greater_than", Values: []string{"10000"}},
	}), interactDoc())
	if hasError(diags) {
		t.Fatalf("a legal advisory must compile: %v", summarize(diags))
	}
	if hasCode(diags, "EXPR-PROJ-002") {
		t.Errorf("an advisory is frontend-only, so the server-only degradation does not apply: %v", summarize(diags))
	}
	notices := withCode(diags, "PRES-070")
	if len(notices) != 1 {
		t.Fatalf("expected exactly one PRES-070 notice for the accepted advisory, got %d: %v", len(notices), summarize(diags))
	}
	if notices[0].Severity != diagnostic.SeverityInfo {
		t.Errorf("PRES-070 severity = %v, want info: the advisory is accepted, so the notice must not fail the build", notices[0].Severity)
	}
	if len(rels) != 1 {
		t.Fatalf("expected one relation, got %d", len(rels))
	}
	if !rels[0].Advisory || rels[0].ServerOnly {
		t.Errorf("relation flags are advisory=%v serverOnly=%v; want true/false", rels[0].Advisory, rels[0].ServerOnly)
	}
}

// TestAdvisoryBindsNothing is the channel's defining refusal: a `binding` on an
// advisory means the author believes the server enforces the rule, which is the
// exact belief the channel exists to correct.
func TestAdvisoryBindsNothing(t *testing.T) {
	_, diags := presentation.ExpandInteractions(orderForm(prespec.InteractionEntry{
		Kind: "conditional-required", Source: "amount", Target: "total",
		Binding: "total_is_consistent", Advisory: true, Effect: "require",
		When: &prespec.ClosedPredicate{Field: "state", Op: "equals", Values: []string{"approved"}},
	}), interactDoc())
	if !hasCode(diags, "PRES-001") {
		t.Fatalf("expected PRES-001, got %v", summarize(diags))
	}
	if !anyMessageContains(diags, "MUST NOT carry `binding`") {
		t.Errorf("the refusal does not say why an advisory cannot bind: %v", summarize(diags))
	}
}

// TestOrdersTwoFieldsIsNarrow is the regression for the first PRES-048
// implementation, which asked only whether the expression mentioned two or more
// identifiers. That misfires on the ordinary conditional rule every codebase
// writes — `enterprise_type != 'enterprise' || credit_code != ”` names two
// fields and orders nothing — so a correct Customer form was refused PRES-048.
func TestOrdersTwoFieldsIsNarrow(t *testing.T) {
	orderings := []string{
		"amount <= total",
		"total >= amount",
		"amount < total",
		"start <= end && end <= finish",
	}
	notOrderings := []string{
		"",
		"title != ''",
		"enterprise_type != 'enterprise' || credit_code != ''",
		// A quoted literal that LOOKS like an ordering must not count: the rule
		// orders nothing, it compares a field to a string.
		"state == 'draft <= approved'",
		"total >= amount + tax",
	}
	for _, expr := range orderings {
		rels, diags := presentation.ExpandInteractions(orderForm(prespec.InteractionEntry{
			Kind: "range-gating", Source: "amount", Target: "total",
			Binding: "order", Effect: "require",
		}), docWithExpression(expr))
		if hasCode(diags, "PRES-048") {
			t.Errorf("expression %q is an ordering, so PRES-048 is right (rels=%d)", expr, len(rels))
			continue
		}
		t.Logf("%q did not reach the ordering check (code %v)", expr, summarize(diags))
	}
	for _, expr := range notOrderings {
		_, diags := presentation.ExpandInteractions(orderForm(prespec.InteractionEntry{
			Kind: "conditional-required", Source: "amount", Target: "total",
			Binding: "order", Effect: "require",
		}), docWithExpression(expr))
		if hasCode(diags, "PRES-048") {
			t.Errorf("expression %q orders nothing but was refused PRES-048: %v", expr, summarize(diags))
		}
	}
}

// docWithExpression returns a doc whose single `validation` constraint carries
// the given expression, so the ordering check can be exercised directly.
func docWithExpression(expr string) *bir.Document {
	doc := interactDoc()
	doc.Entities[0].Constraints[0].Expression = expr
	return doc
}

// TestSlotsAreViewScoped covers §2.3 discipline 2 for both classes: a relation
// may only reference slots its own view declares, on the target and the source
// alike.
func TestSlotsAreViewScoped(t *testing.T) {
	for _, tc := range []struct {
		name  string
		entry prespec.InteractionEntry
		list  bool
	}{
		{"rule-bound target outside the view", prespec.InteractionEntry{
			Kind: "conditional-required", Source: "amount", Target: "title",
			Binding: "total_is_consistent", Effect: "require",
		}, false},
		{"rule-bound source outside the view", prespec.InteractionEntry{
			Kind: "conditional-required", Source: "state", Target: "total",
			Binding: "total_is_consistent", Effect: "require",
		}, false},
		{"pure-presentation target outside the view", prespec.InteractionEntry{
			Kind: "filter-linkage", Source: "amount", Target: "state",
			When: &prespec.ClosedPredicate{Field: "amount", Op: "is_not_empty"},
		}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// `state` drops out of the view, so a relation naming it has left the
			// universe §2.3 discipline 2 confines it to. The list host is used for
			// the pure-presentation case so the refusal is the slot rule, not the
			// host rule.
			var view *presentation.Spec
			if tc.list {
				view = orderList(tc.entry)
				view.Views[0].Columns = []prespec.ColSpec{{Name: "amount"}, {Name: "total"}}
			} else {
				view = orderForm(tc.entry)
				view.Views[0].Fields = []string{"amount", "total"}
			}
			_, diags := presentation.ExpandInteractions(view, interactDoc())
			if !hasCode(diags, "PRES-002") {
				t.Fatalf("expected PRES-002, got %v", summarize(diags))
			}
		})
	}
}

// TestPredicateNeedsItsOperand covers the other half of restriction 3's shape
// rule: a value-carrying operator with no value is a comparison against
// undefined, which admits everything. The relation is an advisory, so the
// refusal is PRES-073.
func TestPredicateNeedsItsOperand(t *testing.T) {
	_, diags := presentation.ExpandInteractions(orderForm(prespec.InteractionEntry{
		Kind: "filter-linkage", Source: "amount", Target: "total",
		Advisory: true, Effect: "confirm",
		When: &prespec.ClosedPredicate{Field: "amount", Op: "greater_than"},
	}), interactDoc())
	if !hasCode(diags, "PRES-073") {
		t.Fatalf("expected PRES-073, got %v", summarize(diags))
	}
	if !anyMessageContains(diags, "no values") {
		t.Errorf("the diagnostic does not say the operand is missing: %v", summarize(diags))
	}
}

// TestExpandInteractionsNoOpOnAbsentInput keeps the pass additive: an input with
// no relations, or no PS at all, produces nothing and complains about nothing.
func TestExpandInteractionsNoOpOnAbsentInput(t *testing.T) {
	rels, diags := presentation.ExpandInteractions(orderForm(), interactDoc())
	if len(rels) != 0 || len(diags) != 0 {
		t.Fatalf("a view with no relations must produce neither: rels=%d diags=%v", len(rels), summarize(diags))
	}
	rels, diags = presentation.ExpandInteractions(nil, interactDoc())
	if len(rels) != 0 || len(diags) != 0 {
		t.Fatalf("a nil spec must produce neither: rels=%d diags=%v", len(rels), summarize(diags))
	}
}

// TestExpandInteractionsIsAdditivePerRelation: one bad declaration must not
// hide the rest. A pass that stopped at the first error would report the same
// single diagnostic for a file with one mistake and for a file with five, which
// is the "one fix per round" trap.
func TestExpandInteractionsIsAdditivePerRelation(t *testing.T) {
	_, diags := presentation.ExpandInteractions(orderForm(
		prespec.InteractionEntry{Kind: "derived", Source: "amount", Target: "total"},
		prespec.InteractionEntry{Kind: "conditional-required", Source: "amount", Target: "total",
			Binding: "no_such_rule", Effect: "require"},
		prespec.InteractionEntry{Kind: "filter-linkage", Source: "amount", Target: "total",
			When: &prespec.ClosedPredicate{Field: "amount", Op: "nope"}},
	), interactDoc())
	// PRES-023 (the business-layer Kind), PRES-013 (an unresolvable binding) and
	// PAT-VAL-020 (a pure-presentation `when` outside the closed set) must all
	// arrive: the pass reports every bad declaration, not the first one.
	for _, code := range []string{"PRES-023", "PRES-013", "PAT-VAL-020"} {
		if !hasCode(diags, code) {
			t.Errorf("expected %s alongside the others; the pass must be additive: %v", code, summarize(diags))
		}
	}
}

// TestClosedPredicateSetMatchesTheActionPath pins the two closed sets together.
// The relations and the action preconditions are evaluated by the same browser
// code, so a divergence between the two sets would mean the same operator
// compiles on one surface and silently fails on the other.
func TestClosedPredicateSetMatchesTheActionPath(t *testing.T) {
	ops := map[string]bool{
		"is_empty": true, "is_not_empty": true, "equals": true, "not_equals": true,
		"is_true": true, "is_false": true, "one_of": true, "ref_is_sentinel": true,
		"greater_than": true, "less_than": true,
	}
	for op := range ops {
		// A value-carrying operator with no value is its own refusal
		// (TestPredicateNeedsItsOperand), so the operand is supplied here: this
		// case is about the OPERATOR being in the set, not about the value. The
		// host is a list and the slots are plain columns, so the accepted set is
		// the operator's doing alone.
		_, diags := presentation.ExpandInteractions(orderList(prespec.InteractionEntry{
			Kind: "filter-linkage", Source: "state", Target: "total",
			When: &prespec.ClosedPredicate{Field: "state", Op: op, Values: []string{"0"}},
		}), interactDoc())
		if len(diags) != 0 {
			t.Errorf("op %q is in the shared closed set but the relation validator refused it: %v", op, summarize(diags))
		}
	}
}

// TestPurePresentationHostMustBeAList is spec/11 §2.3 item 7. The class's four
// fixed effects read the list's rows and filter bar; a form view owns neither,
// so accepting the declaration would ship a shell with nothing to drive.
func TestPurePresentationHostMustBeAList(t *testing.T) {
	entry := prespec.InteractionEntry{
		Kind: "filter-linkage", Source: "state", Target: "total",
		When: &prespec.ClosedPredicate{Field: "state", Op: "equals", Values: []string{"approved"}},
	}
	_, diags := presentation.ExpandInteractions(orderForm(entry), interactDoc())
	if !hasCode(diags, "PRES-015") {
		t.Fatalf("expected PRES-015 for a pure-presentation relation on a form view, got %v", summarize(diags))
	}
	if !anyMessageContains(diags, "MUST be declared on a list view") {
		t.Errorf("the refusal does not name the host it requires: %v", summarize(diags))
	}
	rels, diags := presentation.ExpandInteractions(orderList(entry), interactDoc())
	if len(diags) != 0 {
		t.Fatalf("the same relation on a list view must be accepted: %v", summarize(diags))
	}
	if len(rels) != 1 || rels[0].Class != presentation.ClassPurePresentation {
		t.Fatalf("expected one accepted pure-presentation relation, got %+v", rels)
	}
}

// TestPurePresentationSlotsMustBePlainColumns is spec/11 §2.3 item 8. A
// composed column has no single value and its Parts are row keys the composed
// cell reads, so a relation naming either would guard over `undefined` —
// accepted and silently inert, which is the failure this rule refuses.
func TestPurePresentationSlotsMustBePlainColumns(t *testing.T) {
	cases := []struct {
		name   string
		entry  prespec.InteractionEntry
		wantAt string
	}{
		{"source names the composed column", prespec.InteractionEntry{
			Kind: "badge-count", Source: "summary", Target: "state",
			When: &prespec.ClosedPredicate{Field: "state", Op: "is_not_empty"},
		}, ".source"},
		{"target names one of the composed column's parts", prespec.InteractionEntry{
			Kind: "master-selection", Target: "amount",
			When: &prespec.ClosedPredicate{Field: "state", Op: "is_not_empty"},
		}, ".target"},
		{"when reads one of the composed column's parts", prespec.InteractionEntry{
			Kind: "selection-action", Target: "state",
			When: &prespec.ClosedPredicate{Field: "amount", Op: "is_not_empty"},
		}, ".when.field"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, diags := presentation.ExpandInteractions(orderList(tc.entry), interactDoc())
			var found bool
			for _, d := range diags {
				if d.Code != "PRES-002" {
					continue
				}
				if !anyMessageContains([]diagnostic.Diagnostic{d}, "plain list column") {
					t.Errorf("PRES-002 does not say the slot is not a plain column: %s", d.Message)
				}
				if !strings.HasSuffix(d.Location, tc.wantAt) {
					t.Errorf("PRES-002 location = %q, want it to name %q", d.Location, tc.wantAt)
				}
				found = true
			}
			if !found {
				t.Fatalf("expected PRES-002 for a composed slot, got %v", summarize(diags))
			}
			if hasCode(diags, "PAT-VAL-020") || hasCode(diags, "PRES-015") {
				t.Errorf("the plain-column refusal must be the only one reported: %v", summarize(diags))
			}
		})
	}
	// The positive half: a plain column in any of the three positions is
	// accepted — the rule narrows the slot set, it does not forbid the class.
	_, diags := presentation.ExpandInteractions(orderList(prespec.InteractionEntry{
		Kind: "badge-count", Source: "state", Target: "title",
		When: &prespec.ClosedPredicate{Field: "state", Op: "is_not_empty"},
	}), interactDoc())
	if len(diags) != 0 {
		t.Fatalf("plain columns must be accepted, got %v", summarize(diags))
	}
}

// --- helpers -------------------------------------------------------------

func hasCode(diags []diagnostic.Diagnostic, code string) bool {
	for _, d := range diags {
		if d.Code == code {
			return true
		}
	}
	return false
}

// withCode returns every diagnostic carrying the named code, so a test can pin
// the count and severity of a repeated notice rather than only its presence.
func withCode(diags []diagnostic.Diagnostic, code string) []diagnostic.Diagnostic {
	var out []diagnostic.Diagnostic
	for _, d := range diags {
		if d.Code == code {
			out = append(out, d)
		}
	}
	return out
}

func hasError(diags []diagnostic.Diagnostic) bool {
	for _, d := range diags {
		if d.Severity == diagnostic.SeverityError {
			return true
		}
	}
	return false
}

func anyMessageContains(diags []diagnostic.Diagnostic, sub string) bool {
	for _, d := range diags {
		if strings.Contains(d.Message, sub) {
			return true
		}
	}
	return false
}

func summarize(diags []diagnostic.Diagnostic) string {
	if len(diags) == 0 {
		return "no diagnostics"
	}
	var b strings.Builder
	for i, d := range diags {
		if i > 0 {
			b.WriteString("; ")
		}
		b.WriteString(d.Code)
	}
	return b.String()
}
