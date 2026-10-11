package bir_test

import (
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

// actions_test.go — the BIR declaration-face negatives of RFC-0020 §4.2
// (S5b-B batch 1). Each active code's negative must fail validation with
// exactly that code; the two codes that need the derived vocabulary
// (CAP-006/007) and PAT-VAL-015's on-reference negative live in
// internal/pass/actions_test.go, and the param-face codes
// (PAT-CRUD-001..003) in internal/pattern.

// validActionsDoc is the minimal valid document every case below starts
// from; each case appends one actions-block declaration (or constraint)
// that violates exactly one code.
const validActionsDoc = `
version: "0.2"
app: { name: x, title: X }
entities:
  - name: Order
    label: 订单
    patterns: [crud]
    fields:
      - { name: code, type: string, required: true }
      - { name: status, type: enum, values: [draft, confirmed] }
`

func actionCodesOf(diagnostics []diagnostic.Diagnostic) map[string]int {
	codes := map[string]int{}
	for _, d := range diagnostics {
		codes[d.Code]++
	}
	return codes
}

func parseCase(t *testing.T, extra string) []diagnostic.Diagnostic {
	t.Helper()
	_, diagnostics, err := bir.ParseWithDiagnostics([]byte(validActionsDoc + extra))
	if err == nil {
		t.Fatalf("expected the case to fail validation, got nil error (diagnostics: %#v)", diagnostics)
	}
	return diagnostics
}

func TestActionsDeclarationNegatives(t *testing.T) {
	cases := []struct {
		name string
		yaml string
		code string
	}{
		{
			name: "CAP-001 action name violates the identifier pattern",
			yaml: `
actions:
  - name: Bad-Name
    entity: Order
`,
			code: "CAP-001",
		},
		{
			name: "CAP-002 duplicate (entity, name) pair",
			yaml: `
actions:
  - name: archive
    entity: Order
  - name: archive
    entity: Order
`,
			code: "CAP-002",
		},
		{
			name: "CAP-003 kind outside the declarable set",
			yaml: `
actions:
  - name: confirm
    entity: Order
    kind: transition
`,
			code: "CAP-003",
		},
		{
			name: "CAP-004 action names an undeclared entity",
			yaml: `
actions:
  - name: archive
    entity: Shipment
`,
			code: "CAP-004",
		},
		{
			name: "CAP-004 action has no entity at all",
			yaml: `
actions:
  - name: archive
`,
			code: "CAP-004",
		},
		{
			name: "CAP-005 command declares no effects",
			yaml: `
actions:
  - name: archive
    entity: Order
    kind: command
`,
			code: "CAP-005",
		},
		{
			name: "CAP-005 effect declares no service reference",
			yaml: `
actions:
  - name: archive
    entity: Order
    kind: command
    effects:
      - mode: sync
`,
			code: "CAP-005",
		},
		{
			name: "CAP-019 effect mode outside the closed set",
			yaml: `
actions:
  - name: archive
    entity: Order
    kind: command
    effects:
      - service: audit
        mode: async
`,
			code: "CAP-019",
		},
		{
			name: "CAP-023 selection binding delivered to a service input",
			yaml: `
capabilities:
  - kind: service
    name: audit
    usable_in: [action_effect]
    inputs:
      - { name: order, type: reference, target: Order }
actions:
  - name: archive
    entity: Order
    kind: command
    effects:
      - service: audit
    bindings:
      - { param: order, from: selection }
`,
			code: "CAP-023",
		},
		{
			name: "CAP-019 binding source outside the closed set",
			yaml: `
actions:
  - name: archive
    entity: Order
    kind: command
    effects:
      - service: audit
    bindings:
      - { param: reason, from: query }
`,
			code: "CAP-019",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			codes := actionCodesOf(parseCase(t, tc.yaml))
			if codes[tc.code] == 0 {
				t.Fatalf("expected diagnostic %s, got %v", tc.code, codes)
			}
			// The case must violate exactly its own code family: no KERN/PAT
			// noise means the base document stayed valid and the negative is
			// the only divergence.
			for code := range codes {
				if code != tc.code {
					t.Errorf("unexpected extra diagnostic %s alongside %s", code, tc.code)
				}
			}
		})
	}
}

// accumulateDoc is the base of the RFC-0021 accumulate negatives: one host
// entity carrying a lifecycle transition (the only legal mount point), a
// numeric field, a reference to itself, and the target entity.
const accumulateDoc = `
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
            - { from: draft, to: confirmed, action: approve }
    fields:
      - { name: amount, type: integer, label: 金额 }
      - { name: note, type: string, label: 备注 }
      - { name: parent, type: reference, target: Order, label: 上级 }
      - { name: status, type: enum, values: [draft, confirmed] }
`

func parseAccumulate(t *testing.T, extra string) []diagnostic.Diagnostic {
	t.Helper()
	_, diagnostics, _ := bir.ParseWithDiagnostics([]byte(accumulateDoc + extra))
	return diagnostics
}

// TestAccumulateEffectNegatives pins the RFC-0021 §6/§7 accumulate reference
// and shape refusals. Each case diverges exactly one declaration and must
// raise exactly its own code family — no other accumulate code — so a
// negative cannot be satisfied by an unrelated complaint.
func TestAccumulateEffectNegatives(t *testing.T) {
	cases := []struct {
		name string
		yaml string
		code string
	}{
		{
			name: "CAP-006 accumulate on a declared command",
			yaml: `
actions:
  - name: archive
    entity: Order
    kind: command
    effects:
      - accumulate:
          target: { entity: Order, field: amount }
          via: parent
          op: add
          value: { field: amount }
`,
			code: "CAP-006",
		},
		{
			name: "CAP-024 target entity is undeclared",
			yaml: `
actions:
  - name: approve
    entity: Order
    effects:
      - accumulate:
          target: { entity: Ghost, field: amount }
          via: parent
          op: add
          value: { field: amount }
`,
			code: "CAP-024",
		},
		{
			name: "CAP-024 target field is not on the target entity",
			yaml: `
actions:
  - name: approve
    entity: Order
    effects:
      - accumulate:
          target: { entity: Order, field: ghost_field }
          via: parent
          op: add
          value: { field: amount }
`,
			code: "CAP-024",
		},
		{
			name: "CAP-024 via is not a reference",
			yaml: `
actions:
  - name: approve
    entity: Order
    effects:
      - accumulate:
          target: { entity: Order, field: amount }
          via: note
          op: add
          value: { field: amount }
`,
			code: "CAP-024",
		},
		{
			name: "CAP-024 value field is not on the host",
			yaml: `
actions:
  - name: approve
    entity: Order
    effects:
      - accumulate:
          target: { entity: Order, field: amount }
          via: parent
          op: add
          value: { field: ghost_value }
`,
			code: "CAP-024",
		},
		{
			name: "CAP-019 op outside the {add} closed set",
			yaml: `
actions:
  - name: approve
    entity: Order
    effects:
      - accumulate:
          target: { entity: Order, field: amount }
          via: parent
          op: subtract
          value: { field: amount }
`,
			code: "CAP-019",
		},
		{
			name: "CAP-019 accumulate value field is not numeric",
			yaml: `
actions:
  - name: approve
    entity: Order
    effects:
      - accumulate:
          target: { entity: Order, field: amount }
          via: parent
          op: add
          value: { field: note }
`,
			code: "CAP-019",
		},
		{
			name: "CAP-019 effect carries both variants",
			yaml: `
actions:
  - name: approve
    entity: Order
    effects:
      - service: audit
        accumulate:
          target: { entity: Order, field: amount }
          via: parent
          op: add
          value: { field: amount }
`,
			code: "CAP-019",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			codes := actionCodesOf(parseAccumulate(t, tc.yaml))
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

// TestAccumulateEffectPositive is the counterpart: a well-formed accumulate on
// a lifecycle transition — the RC-02 shape — compiles clean at the BIR layer.
// Without it, the negatives could be satisfied by rejecting every accumulate
// declaration, which would delete the capability instead of validating it.
func TestAccumulateEffectPositive(t *testing.T) {
	diagnostics := parseAccumulate(t, `
actions:
  - name: approve
    entity: Order
    effects:
      - accumulate:
          target: { entity: Order, field: amount }
          via: parent
          op: add
          value: { field: amount }
`)
	if len(diagnostics) != 0 {
		t.Fatalf("a well-formed accumulate on a transition must compile clean, got %v", actionCodesOf(diagnostics))
	}
}

func TestActionsDeclarationPositive(t *testing.T) {
	// A command with one sync effect and an enrichment entry are both legal
	// declarations at this layer (the enrichment's backing is judged in the
	// pass layer, where the derived vocabulary exists).
	doc, err := bir.Parse([]byte(validActionsDoc + `
actions:
  - name: archive
    entity: Order
    kind: command
    effects:
      - service: audit
        mode: sync
    bindings:
      - { param: reason, from: body }
      - { param: order_id, from: path, field: id }
  - name: status
    entity: Order
`))
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Actions) != 2 {
		t.Fatalf("actions = %d, want 2", len(doc.Actions))
	}
	if doc.Actions[0].Effects[0].Service != "audit" {
		t.Fatalf("effect service = %q, want audit", doc.Actions[0].Effects[0].Service)
	}
	if len(doc.Actions[0].Bindings) != 2 {
		t.Fatalf("bindings = %d, want 2", len(doc.Actions[0].Bindings))
	}
}

// TestActionSelectionBindingFeedsNoServiceInput is the CAP-023 counterpart:
// the same selection binding is legal the moment it stops naming an input of
// the effect's service. Without this half, CAP-023 could be satisfied by
// rejecting every selection binding, which would delete the ring-6 selection
// face instead of guarding it.
func TestActionSelectionBindingFeedsNoServiceInput(t *testing.T) {
	doc, err := bir.Parse([]byte(validActionsDoc + `
capabilities:
  - kind: service
    name: audit
    usable_in: [action_effect]
    inputs:
      - { name: order, type: reference, target: Order }
actions:
  - name: archive
    entity: Order
    kind: command
    effects:
      - service: audit
    bindings:
      - { param: order, from: body, field: order }
      - { param: rows, from: selection }
`))
	if err != nil {
		t.Fatalf("a selection binding that names no service input must stay legal: %v", err)
	}
	if got := doc.Actions[0].Bindings[1].From; got != "selection" {
		t.Fatalf("bindings[1].from = %q, want selection", got)
	}
}

// ---- precondition declaration face (RFC-0020 §6) ------------------------

func TestPreconditionNegatives(t *testing.T) {
	cases := []struct {
		name string
		yaml string
		code string
	}{
		{
			name: "PAT-VAL-016 precondition must not declare target",
			yaml: `
    constraints:
      - name: draft_only
        kind: precondition
        target: status
        message: 仅草稿可归档
        require: { field: status, op: equals, values: [draft] }
`,
			code: "PAT-VAL-016",
		},
		{
			name: "PAT-VAL-016 both require and expression",
			yaml: `
    constraints:
      - name: draft_only
        kind: precondition
        message: 仅草稿可归档
        require: { field: status, op: equals, values: [draft] }
        expression: status == "draft"
`,
			code: "PAT-VAL-016",
		},
		{
			name: "PAT-VAL-016 neither require nor expression",
			yaml: `
    constraints:
      - name: draft_only
        kind: precondition
        message: 仅草稿可归档
`,
			code: "PAT-VAL-016",
		},
		{
			name: "PAT-VAL-016 require field does not resolve",
			yaml: `
    constraints:
      - name: draft_only
        kind: precondition
        message: 仅草稿可归档
        require: { field: phase, op: equals, values: [draft] }
`,
			code: "PAT-VAL-016",
		},
		{
			name: "PAT-VAL-016 require op outside the closed predicate set",
			yaml: `
    constraints:
      - name: draft_only
        kind: precondition
        message: 仅草稿可归档
        require: { field: status, op: matches, values: ["^draft$"] }
`,
			code: "PAT-VAL-016",
		},
		{
			name: "PAT-VAL-016 value-taking op declares no values",
			yaml: `
    constraints:
      - name: draft_only
        kind: precondition
        message: 仅草稿可归档
        require: { field: status, op: one_of }
`,
			code: "PAT-VAL-016",
		},
		{
			name: "PAT-VAL-021 on: qualifies an invariant",
			yaml: `
    constraints:
      - name: always_code
        kind: invariant
        message: 编号必填
        expression: code != ""
        on: [create, update]
`,
			code: "PAT-VAL-021",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// The constraint rides the Order entity: splice the case into
			// the entity block by replacing its closing tail.
			full := `
version: "0.2"
app: { name: x, title: X }
entities:
  - name: Order
    label: 订单
    patterns: [crud]
    fields:
      - { name: code, type: string, required: true }
      - { name: status, type: enum, values: [draft, confirmed] }
` + tc.yaml
			_, diagnostics, err := bir.ParseWithDiagnostics([]byte(full))
			if err == nil {
				t.Fatalf("expected the case to fail validation, got nil error (diagnostics: %#v)", diagnostics)
			}
			codes := actionCodesOf(diagnostics)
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

func TestPreconditionPredicatePositive(t *testing.T) {
	// The closed-set predicate form is the projectable one and validates
	// clean: no error diagnostics at all.
	_, diagnostics, err := bir.ParseWithDiagnostics([]byte(validActionsDoc + `
    constraints:
      - name: draft_only
        kind: precondition
        message: 仅草稿可归档
        on: [update, delete]
        require: { field: status, op: equals, values: [draft] }
`))
	if err != nil {
		t.Fatalf("valid predicate precondition must pass, got %v (%#v)", err, diagnostics)
	}
}

func TestPreconditionCelFormIsInfoNotError(t *testing.T) {
	// The CEL form is a legal declaration whose projection degrades to
	// server-side only: EXPR-PROJ-002 is SeverityInfo, so Validate returns
	// no error and the code appears in the diagnostic list exactly once.
	_, diagnostics, err := bir.ParseWithDiagnostics([]byte(validActionsDoc + `
    constraints:
      - name: draft_only
        kind: precondition
        message: 仅草稿可归档
        expression: status == "draft"
`))
	if err != nil {
		t.Fatalf("CEL precondition must not fail validation, got %v (%#v)", err, diagnostics)
	}
	codes := actionCodesOf(diagnostics)
	if codes["EXPR-PROJ-002"] != 1 {
		t.Fatalf("expected exactly one EXPR-PROJ-002, got %v", codes)
	}
	for _, d := range diagnostics {
		if d.Code == "EXPR-PROJ-002" && d.Severity != diagnostic.SeverityInfo {
			t.Fatalf("EXPR-PROJ-002 must be SeverityInfo, got %q", d.Severity)
		}
	}
}
