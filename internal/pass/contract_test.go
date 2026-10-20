package pass_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/pass"
	"github.com/Alan/SoftwareCompiler/internal/pattern"
)

// contract_test.go — the Canonical Action Contract derivation tests
// (RFC-0020 §4, S5b-B batch 2). The merge-conflict negatives (ACT-001/002)
// must abort ExpandPass with exactly their code; the positives pin the
// derived shapes: transition cases normalization, precondition attachment,
// guard conjunction, command bindings/effects/error pass-through, the
// authorization reference view, and the EndpointCap.Actions consistency
// contract (a divergence would be a compiler bug, PAT-INV-001's domain).

// contractBaseDoc is a host with crud + lifecycle + one precondition, the
// minimal shape that exercises the transition contract.
const contractBaseDoc = `
version: "0.2"
app: { name: demo, title: Demo }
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
            - { from: draft, to: confirmed, action: confirm }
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

func expandDoc(t *testing.T, src string) *capir.Document {
	t.Helper()
	doc, err := bir.Parse([]byte(src))
	if err != nil {
		t.Fatalf("base document must be valid BIR: %v", err)
	}
	cap, _, err := pass.ExpandPass(doc, pattern.DefaultRegistry())
	if err != nil {
		t.Fatalf("expand must succeed: %v", err)
	}
	return cap
}

func contractByName(t *testing.T, cap *capir.Document, entity, name string) *capir.ActionContract {
	t.Helper()
	for i := range cap.Entities {
		if cap.Entities[i].Entity != entity {
			continue
		}
		for j := range cap.Entities[i].ActionContracts {
			if cap.Entities[i].ActionContracts[j].Name == name {
				return &cap.Entities[i].ActionContracts[j]
			}
		}
	}
	t.Fatalf("no action contract %s on entity %s", name, entity)
	return nil
}

func TestContractMergeConflictNegatives(t *testing.T) {
	cases := []struct {
		name string
		yaml string
		code string
	}{
		{
			name: "ACT-001 command collides with a derived structural verb",
			yaml: `
actions:
  - name: update
    entity: Order
    kind: command
    effects:
      - service: audit
`,
			code: "ACT-001",
		},
		{
			name: "ACT-001 command collides with a derived transition",
			yaml: `
actions:
  - name: confirm
    entity: Order
    kind: command
    effects:
      - service: audit
`,
			code: "ACT-001",
		},
		{
			name: "ACT-002 enrichment rebinds the derived default binding",
			yaml: `
actions:
  - name: confirm
    entity: Order
    bindings:
      - { param: id, from: body }
`,
			code: "ACT-002",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc, err := bir.Parse([]byte(contractBaseDoc + tc.yaml))
			if err != nil {
				t.Fatalf("case must parse at the BIR layer: %v", err)
			}
			_, _, err = pass.ExpandPass(doc, pattern.DefaultRegistry())
			if err == nil {
				t.Fatalf("expected ExpandPass to fail")
			}
			var diagErr *diagnostic.Error
			if !errors.As(err, &diagErr) {
				t.Fatalf("expected diagnostic.Error, got %T", err)
			}
			codes := map[string]int{}
			for _, d := range diagErr.Diagnostics {
				codes[d.Code]++
			}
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

// TestContractUndeclaredServiceEffectCAP018 is the B-4 negative: an action
// effect whose service does not exist in the capability registry raises
// CAP-018 (sc-mini SVC-008; RFC-0020 B-4). The detection lives in
// DeriveActionContracts and aborts ExpandPass with exactly that code.
func TestContractUndeclaredServiceEffectCAP018(t *testing.T) {
	yaml := contractBaseDoc + `
actions:
  - name: do_thing
    entity: Order
    kind: command
    effects:
      - service: ghost_service
        mode: sync
`
	doc, err := bir.Parse([]byte(yaml))
	if err != nil {
		t.Fatalf("case must parse at the BIR layer: %v", err)
	}
	_, _, err = pass.ExpandPass(doc, pattern.DefaultRegistry())
	if err == nil {
		t.Fatalf("expected ExpandPass to fail on the undeclared service effect")
	}
	var diagErr *diagnostic.Error
	if !errors.As(err, &diagErr) {
		t.Fatalf("expected diagnostic.Error, got %T: %v", err, err)
	}
	codes := map[string]int{}
	for _, d := range diagErr.Diagnostics {
		codes[d.Code]++
	}
	if codes["CAP-018"] == 0 {
		t.Fatalf("expected diagnostic CAP-018, got %v", codes)
	}
	// No other code should fire for this isolated negative.
	for code := range codes {
		if code != "CAP-018" {
			t.Errorf("unexpected extra diagnostic %s alongside CAP-018", code)
		}
	}
}

func TestContractTransitionShape(t *testing.T) {
	cap := expandDoc(t, contractBaseDoc)
	c := contractByName(t, cap, "Order", "confirm")
	if c.Kind != "transition" {
		t.Fatalf("kind = %q, want transition", c.Kind)
	}
	if c.ID != "demo.order.confirm" {
		t.Fatalf("id = %q, want demo.order.confirm", c.ID)
	}
	if c.Transaction != "sync" {
		t.Fatalf("transaction = %q, want sync", c.Transaction)
	}
	if c.Transition == nil || c.Transition.Field != "status" {
		t.Fatalf("transition = %+v, want field status", c.Transition)
	}
	if len(c.Transition.Cases) != 1 {
		t.Fatalf("cases = %+v, want one", c.Transition.Cases)
	}
	if got := c.Transition.Cases[0]; got.From != "draft" || got.To != "confirmed" {
		t.Fatalf("case = %+v, want draft → confirmed", got)
	}
	if len(c.Bindings) != 1 || c.Bindings[0].Param != "id" || c.Bindings[0].From != "path" {
		t.Fatalf("bindings = %+v, want [{param: id, from: path}]", c.Bindings)
	}
	// The on:-qualified precondition attaches to the transition contract.
	if len(c.Preconditions) != 1 {
		t.Fatalf("preconditions = %+v, want one", c.Preconditions)
	}
	p := c.Preconditions[0]
	if p.Name != "draft_only" || p.Form != "predicate" || p.Field != "status" || p.Op != "equals" {
		t.Fatalf("precondition = %+v", p)
	}
	if len(p.Values) != 1 || p.Values[0] != "draft" {
		t.Fatalf("precondition values = %v, want [draft]", p.Values)
	}
}

func TestContractCELPreconditionForm(t *testing.T) {
	cap := expandDoc(t, `
version: "0.2"
app: { name: demo, title: Demo }
entities:
  - name: Order
    label: 订单
    patterns: [crud]
    fields:
      - { name: code, type: string, required: true }
      - { name: status, type: enum, values: [draft, confirmed] }
    constraints:
      - name: code_gate
        kind: precondition
        message: 编码必须以 SO 开头
        on: [update]
        expression: 'code.startsWith("SO")'
`)
	c := contractByName(t, cap, "Order", "update")
	if len(c.Preconditions) != 1 {
		t.Fatalf("preconditions = %+v, want one", c.Preconditions)
	}
	if p := c.Preconditions[0]; p.Form != "expression" || p.Expression != `code.startsWith("SO")` {
		t.Fatalf("precondition = %+v, want the CEL form", p)
	}
}

// TestContractRFC0020Case1 mirrors RFC-0020 §13 case 1 (condensed): an
// enrichment entry adds a sync effect to the derived transition contract,
// and the effect's service error codes pass through.
func TestContractRFC0020Case1(t *testing.T) {
	cap := expandDoc(t, `
version: "0.2"
app: { name: demo, title: Demo }
capabilities:
  - kind: service
    name: record_approval_notification
    title: 审批通知
    usable_in: [action_effect]
    inputs: []
    errors:
      - { code: NOTIFY_FAILED, retryable: false }
entities:
  - name: Order
    label: 订单
    patterns:
      - crud
      - name: lifecycle
        params:
          field: status
          states: [draft, approved]
          initial: draft
          terminal: [approved]
          transitions:
            - { from: draft, to: approved, action: approve, guard: "total <= 10000" }
    fields:
      - { name: code, type: string, required: true }
      - { name: total, type: integer }
      - { name: status, type: enum, values: [draft, approved] }
    constraints:
      - name: approve_gate
        kind: precondition
        message: 大额订单不可直接审批
        on: [approve]
        require: { field: total, op: less_than, values: ["10000"] }
actions:
  - name: approve
    entity: Order
    effects:
      - service: record_approval_notification
        mode: sync
`)
	c := contractByName(t, cap, "Order", "approve")
	// The enrichment's effect merged into the derived transition contract.
	if len(c.Effects) != 1 || c.Effects[0].Service != "record_approval_notification" || c.Effects[0].Mode != "sync" {
		t.Fatalf("effects = %+v", c.Effects)
	}
	// The service's error codes passed through.
	if len(c.Errors) != 1 || c.Errors[0].Code != "NOTIFY_FAILED" {
		t.Fatalf("errors = %+v", c.Errors)
	}
	// The transition guard normalized into the case.
	if len(c.Transition.Cases) != 1 || c.Transition.Cases[0].Guard != "total <= 10000" {
		t.Fatalf("cases = %+v, want the guard normalized in", c.Transition.Cases)
	}
	// The precondition attached (predicate form, projectable).
	if len(c.Preconditions) != 1 || c.Preconditions[0].Form != "predicate" {
		t.Fatalf("preconditions = %+v", c.Preconditions)
	}
	// Terminal states deny update/delete through the structured guard.
	for _, verb := range []string{"update", "delete"} {
		cv := contractByName(t, cap, "Order", verb)
		found := false
		for _, g := range cv.Guards {
			if g.Kind == "terminal_state_deny" {
				found = true
			}
		}
		if !found {
			t.Fatalf("verb %s lacks the terminal_state_deny guard: %+v", verb, cv.Guards)
		}
	}
}

// TestContractCommandShape mirrors RFC-0020 §13 case 2: the declared
// command carries its bindings, effects, and the service error codes.
func TestContractCommandShape(t *testing.T) {
	cap := expandDoc(t, `
version: "0.2"
app: { name: demo, title: Demo }
capabilities:
  - kind: service
    name: sync_erp_order
    title: 同步 ERP
    usable_in: [action_effect]
    inputs:
      - { name: order, type: reference, target: Visit, required: true }
      - { name: note, type: string }
    errors:
      - { code: ERP_UNAVAILABLE, retryable: true }
entities:
  - name: Visit
    label: 拜访
    patterns: [crud]
    fields:
      - { name: note, type: string }
actions:
  - name: sync_to_erp
    entity: Visit
    kind: command
    effects:
      - service: sync_erp_order
        mode: sync
    bindings:
      - { param: order, from: path, field: id }
      - { param: note, from: body }
`)
	c := contractByName(t, cap, "Visit", "sync_to_erp")
	if c.Kind != "command" {
		t.Fatalf("kind = %q", c.Kind)
	}
	if c.ID != "demo.visit.sync_to_erp" {
		t.Fatalf("id = %q", c.ID)
	}
	if len(c.Bindings) != 2 {
		t.Fatalf("bindings = %+v", c.Bindings)
	}
	if b := c.Bindings[0]; b.Param != "order" || b.From != "path" || b.Field != "id" {
		t.Fatalf("bindings[0] = %+v", b)
	}
	if b := c.Bindings[1]; b.Param != "note" || b.From != "body" {
		t.Fatalf("bindings[1] = %+v", b)
	}
	if len(c.Effects) != 1 || c.Effects[0].Service != "sync_erp_order" {
		t.Fatalf("effects = %+v", c.Effects)
	}
	if len(c.Errors) != 1 || c.Errors[0].Code != "ERP_UNAVAILABLE" || !c.Errors[0].Retryable {
		t.Fatalf("errors = %+v", c.Errors)
	}
}

// TestContractAuthorizationReference pins the derived authorization
// reference view: rbac roles naming the action, the ownership axis, and
// the field-security write-face flag.
func TestContractAuthorizationReference(t *testing.T) {
	cap := expandDoc(t, `
version: "0.2"
app: { name: demo, title: Demo }
entities:
  - name: Order
    label: 订单
    patterns:
      - crud
      - name: rbac
        params:
          roles:
            - { role: admin, actions: { update: all_within_tenant, delete: standard } }
            - { role: editor, actions: { update: standard } }
      - name: ownership
        params:
          field: created_by
          actions: [update, delete]
      - name: field-security
        params:
          fields:
            - { field: note, writable_by: [admin] }
    fields:
      - { name: code, type: string, required: true }
      - { name: note, type: string }
      - { name: status, type: enum, values: [draft, confirmed] }
      - { name: created_by, type: principal }
`)
	update := contractByName(t, cap, "Order", "update")
	if update.Authorization == nil {
		t.Fatalf("update lacks the authorization reference")
	}
	// Two roles name update, sorted.
	if got := update.Authorization.Roles; len(got) != 2 || got[0] != "admin" || got[1] != "editor" {
		t.Fatalf("roles = %v, want [admin editor]", got)
	}
	if !update.Authorization.Ownership {
		t.Fatalf("update must carry the ownership axis")
	}
	if !update.Authorization.FieldSecurity {
		t.Fatalf("update must carry the field-security write-face flag")
	}
	// The structured ownership guard conjoined onto the guarded verbs.
	foundGuard := false
	for _, g := range update.Guards {
		if g.Kind == "ownership_deny" {
			foundGuard = true
		}
	}
	if !foundGuard {
		t.Fatalf("update lacks the ownership_deny guard: %+v", update.Guards)
	}
	// list is a read action: no ownership, no field-security flag.
	list := contractByName(t, cap, "Order", "list")
	if list.Authorization != nil && (list.Authorization.Ownership || list.Authorization.FieldSecurity) {
		t.Fatalf("list must not carry write-face references: %+v", list.Authorization)
	}
}

// TestContractEndpointActionsConsistency guards the derived-compatibility
// contract (RFC-0020 §4.4): EndpointCap.Actions stays consistent with the
// derived contracts — a divergence is a compiler bug (PAT-INV-001's
// domain), so this assertion is a test, not a runtime diagnostic.
func TestContractEndpointActionsConsistency(t *testing.T) {
	cap := expandDoc(t, contractBaseDoc)
	for i := range cap.Entities {
		ec := &cap.Entities[i]
		verbs := map[string]bool{}
		for _, ep := range ec.Endpoints {
			for _, a := range ep.Actions {
				verbs[a] = true
			}
		}
		contracted := map[string]bool{}
		for _, c := range ec.ActionContracts {
			switch c.Kind {
			case "list", "get", "create", "update", "delete":
				contracted[c.Name] = true
			}
		}
		for verb := range verbs {
			if !contracted[verb] {
				t.Fatalf("endpoint action %q on %s has no derived contract (PAT-INV-001 domain)", verb, ec.Entity)
			}
		}
		for verb := range contracted {
			if !verbs[verb] {
				t.Fatalf("derived contract %q on %s is absent from the endpoint actions (PAT-INV-001 domain)", verb, ec.Entity)
			}
		}
	}
}

// TestContractWriteProjection pins the B-3 input contract (RFC-0020 §7):
// create/update carry the full L1 write projection — the resolved form
// fields (declared form_fields, else every non-computed non-principal
// field); a principal field never enters the body face. The body-carrying
// verbs other than create/update (commands) ride their declared bindings
// instead and carry no write projection.
func TestContractWriteProjection(t *testing.T) {
	cap := expandDoc(t, `
version: "0.2"
app: { name: demo, title: Demo }
entities:
  - name: Order
    label: 订单
    patterns: [crud]
    fields:
      - { name: code, type: string, required: true }
      - { name: note, type: string }
      - { name: owner, type: principal }
      - { name: total, type: integer, computed: "code.size()", editable: false }
`)
	want := []string{"code", "note"}
	for _, verb := range []string{"create", "update"} {
		c := contractByName(t, cap, "Order", verb)
		if got := c.WriteProjection; !reflect.DeepEqual(got, want) {
			t.Fatalf("%s write projection = %v, want %v (computed and principal excluded)", verb, got, want)
		}
	}
	// The declared form_fields override rides the same face.
	cap2 := expandDoc(t, `
version: "0.2"
app: { name: demo, title: Demo }
entities:
  - name: Order
    label: 订单
    patterns: [crud]
    form_fields: [code]
    fields:
      - { name: code, type: string, required: true }
      - { name: note, type: string }
`)
	if got := contractByName(t, cap2, "Order", "create").WriteProjection; !reflect.DeepEqual(got, []string{"code"}) {
		t.Fatalf("declared form_fields override = %v, want [code]", got)
	}
	// Verbs without a body face carry none.
	for _, verb := range []string{"list", "get", "delete"} {
		if got := contractByName(t, cap, "Order", verb).WriteProjection; got != nil {
			t.Fatalf("%s must not carry a write projection: %v", verb, got)
		}
	}
}

// TestContractTransitionCaseEditable pins the transition narrowing
// (RFC-0020 §7): each case's editable slice is the L1 write projection
// intersected with the lifecycle field_rules of the case's from state.
// A from state without rules narrows nothing (full face); a declared
// empty editable narrows to nothing (the case is a pure state change).
func TestContractTransitionCaseEditable(t *testing.T) {
	cap := expandDoc(t, `
version: "0.2"
app: { name: demo, title: Demo }
entities:
  - name: Order
    label: 订单
    patterns:
      - crud
      - name: lifecycle
        params:
          field: status
          states: [draft, pending, approved]
          initial: draft
          field_rules:
            draft: { editable: [note] }
            pending: { editable: [] }
          transitions:
            - { from: draft, to: pending, action: submit }
            - { from: pending, to: approved, action: approve }
    fields:
      - { name: code, type: string, required: true }
      - { name: note, type: string }
      - { name: status, type: enum, values: [draft, pending, approved] }
`)
	// draft declares editable: [note] → the case narrows to [note].
	submit := contractByName(t, cap, "Order", "submit")
	if got := submit.Transition.Cases[0].Editable; !reflect.DeepEqual(got, []string{"note"}) {
		t.Fatalf("submit case editable = %v, want [note] (L1 ∩ field_rules[draft])", got)
	}
	// pending declares editable: [] → the case narrows to nothing.
	approve := contractByName(t, cap, "Order", "approve")
	if got := approve.Transition.Cases[0].Editable; got != nil {
		t.Fatalf("approve case editable = %v, want nil (field_rules[pending] is empty)", got)
	}
	// An undeclared from state narrows nothing: full face.
	cap2 := expandDoc(t, contractBaseDoc) // no field_rules declared
	confirm := contractByName(t, cap2, "Order", "confirm")
	if got := confirm.Transition.Cases[0].Editable; !reflect.DeepEqual(got, []string{"code", "status"}) {
		t.Fatalf("confirm case editable = %v, want the full L1 face [code status]", got)
	}
}

// TestContractDeterministicOutput pins the §4.4 determinism contract at
// the entity face: the contracts are sorted by name, so re-running the
// derivation yields identical output (the conformance golden in B-6 pins
// the document-level bytes).
func TestContractDeterministicOutput(t *testing.T) {
	cap := expandDoc(t, contractBaseDoc)
	ec := &cap.Entities[0]
	if len(ec.ActionContracts) == 0 {
		t.Fatal("expected derived contracts")
	}
	for i := 1; i < len(ec.ActionContracts); i++ {
		if ec.ActionContracts[i-1].Name > ec.ActionContracts[i].Name {
			t.Fatalf("contracts not sorted by name: %q before %q",
				ec.ActionContracts[i-1].Name, ec.ActionContracts[i].Name)
		}
	}
	names := make([]string, 0, len(ec.ActionContracts))
	for _, c := range ec.ActionContracts {
		names = append(names, c.Name)
	}
	if strings.Join(names, ",") != "confirm,create,delete,get,list,update" {
		t.Fatalf("names = %v", names)
	}
}
