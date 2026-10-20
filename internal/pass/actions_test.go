package pass_test

import (
	"errors"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/pass"
	"github.com/Alan/SoftwareCompiler/internal/pattern"
)

// actions_test.go — the derived-vocabulary negatives of RFC-0020 §4.2/§6
// (S5b-B batch 1): the three checks that can only run after Expand, when
// the pattern-derived action vocabulary exists. Each case must abort
// ExpandPass with exactly its code (the pass returns a diagnostic.Error
// carrying every divergence at once).

func actionDoc(t *testing.T, actions string, constraints string) *bir.Document {
	t.Helper()
	src := `
version: "0.2"
app: { name: x, title: X }
entities:
  - name: Order
    label: 订单
    patterns: [crud]
    fields:
      - { name: code, type: string, required: true }
      - { name: status, type: enum, values: [draft, confirmed] }
` + constraints
	doc, err := bir.Parse([]byte(src))
	if err != nil {
		t.Fatalf("base document must be valid BIR: %v", err)
	}
	if actions != "" {
		adoc, err := bir.Parse([]byte(src + actions))
		if err != nil {
			// The actions block can carry its own BIR-face diagnostics; the
			// pass-layer cases below keep it clean so only the pass codes
			// fire.
			t.Fatalf("actions block must be valid at the BIR layer: %v", err)
		}
		doc = adoc
	}
	return doc
}

func passCodes(t *testing.T, actions, constraints string) map[string]int {
	t.Helper()
	doc := actionDoc(t, actions, constraints)
	_, _, err := pass.ExpandPass(doc, pattern.DefaultRegistry())
	if err == nil {
		t.Fatalf("expected ExpandPass to fail, got nil error")
	}
	var diagErr *diagnostic.Error
	if !errors.As(err, &diagErr) {
		t.Fatalf("expected diagnostic.Error, got %T", err)
	}
	codes := map[string]int{}
	for _, d := range diagErr.Diagnostics {
		codes[d.Code]++
	}
	return codes
}

func TestPassActionReferenceNegatives(t *testing.T) {
	cases := []struct {
		name        string
		actions     string
		constraints string
		code        string
	}{
		{
			name: "CAP-006 effects claimed on a derived structural verb",
			// "update" derives from crud as a structural verb; an
			// enrichment entry may not claim effects on it.
			actions: `
actions:
  - name: update
    entity: Order
    effects:
      - service: audit
`,
			code: "CAP-006",
		},
		{
			name: "CAP-007 orphan enrichment with no derived backing",
			actions: `
actions:
  - name: archive
    entity: Order
`,
			code: "CAP-007",
		},
		{
			name: "PAT-VAL-015 on: references an action the host does not have",
			constraints: `
    constraints:
      - name: draft_only
        kind: precondition
        message: 仅草稿可归档
        on: [approve]
        require: { field: status, op: equals, values: [draft] }
`,
			code: "PAT-VAL-015",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			codes := passCodes(t, tc.actions, tc.constraints)
			if codes[tc.code] == 0 {
				t.Fatalf("expected diagnostic %s, got %v", tc.code, codes)
			}
			for code := range codes {
				if code != tc.code {
					t.Errorf("unexpected extra diagnostic %s alongside %s", code, tc.code)
				}
			}
		})
	}
}

func TestPassActionReferencesPositive(t *testing.T) {
	// An enrichment entry whose name hits a derived contract (no effects),
	// plus a precondition whose on: names are all derived verbs, expand
	// without diagnostics.
	doc := actionDoc(t, `
actions:
  - name: get
    entity: Order
`, `
    constraints:
      - name: draft_only
        kind: precondition
        message: 仅草稿可归档
        on: [update, delete]
        require: { field: status, op: equals, values: [draft] }
`)
	cap, _, err := pass.ExpandPass(doc, pattern.DefaultRegistry())
	if err != nil {
		t.Fatalf("valid action references must expand cleanly: %v", err)
	}
	if len(cap.Entities) != 1 {
		t.Fatalf("entities = %d, want 1", len(cap.Entities))
	}
}

func TestPassOnConstraintOnLifecycleTransitionName(t *testing.T) {
	// on: may name a lifecycle transition: the derived vocabulary counts
	// transition names (RFC-0020 §7), so "confirm" resolves on an entity
	// with a lifecycle pattern even though no crud verb is called that.
	src := `
version: "0.2"
app: { name: x, title: X }
entities:
  - name: Order
    label: 订单
    patterns:
      - crud
      - name: lifecycle
        params:
          field: status
          states: [draft, confirmed]
          initial: draft
          transitions:
            - { action: confirm, from: draft, to: confirmed }
    fields:
      - { name: code, type: string, required: true }
      - { name: status, type: enum, values: [draft, confirmed] }
    constraints:
      - name: draft_only
        kind: precondition
        message: 仅草稿可确认
        on: [confirm]
        require: { field: status, op: equals, values: [draft] }
`
	doc, err := bir.Parse([]byte(src))
	if err != nil {
		t.Fatalf("lifecycle document must be valid BIR: %v", err)
	}
	if _, _, err := pass.ExpandPass(doc, pattern.DefaultRegistry()); err != nil {
		t.Fatalf("on: naming a lifecycle transition must resolve: %v", err)
	}
}
