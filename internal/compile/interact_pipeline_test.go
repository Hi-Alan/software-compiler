package compile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

// The pipeline-order case (S6a batch 1, 00-decisions §8): PS Load →
// Interaction Expand → DP Derive → Lower → DP Wire → Render.
//
// The order is asserted through the artifact rather than through a list of
// stage names in the source, because a list would only assert that the source
// still reads the way it did when the list was written. What the order actually
// buys is observable: the interaction expansion resolves a rule-bound class's
// `binding` against the BIR and a pure-presentation class's slots against the
// view, so a relation whose target the view never declared has to be REJECTED —
// and it can only be rejected if it ran before the DP decided what the view
// consumes. Run the same fixture with the expansion moved after the DP and the
// relation is silently accepted, because by then the consumption set it should
// have been checked against has already been written out.

// TestPipelineOrderInteractionExpandPrecedesDPDerive is the order test. The
// fixture declares a relation targeting a field the view does not list, which is
// the one condition that distinguishes the two orders.
func TestPipelineOrderInteractionExpandPrecedesDPDerive(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "input")
	writeInput(t, input,
		`version: "0.3"
app: { name: orderapp, title: Order App }
entities:
  - name: Order
    label: 订单
    fields:
      - { name: title, type: string, required: true }
      - { name: amount, type: decimal, scale: 2 }
      - { name: state, type: enum, values: [draft, approved] }
    constraints:
      - name: total_not_empty
        kind: validation
        target: title
        message: m
        expression: "title != ''"
    patterns: [crud]
`,
		// The relation names `amount` as its SOURCE while the view declares only
		// `title`. The pure-presentation class confines a relation to its own
		// view's declared slots (§2.3 discipline 2), so this is a PRES-002 —
		// and getting that refusal is what proves the expansion saw the view
		// before the DP consumed it.
		`version: "0.1"
app: orderapp
views:
  - id: order.form.edit
    entity: Order
    kind: form
    mode: edit
    fields: [title]
    interact:
      - kind: filter-linkage
        source: amount
        target: title
        when: { field: amount, op: is_not_empty }
`)
	out := filepath.Join(dir, "out")
	res, err := Run(Options{InputDir: input, OutputDir: out, Pipeline: PipelineV2})
	if err == nil {
		t.Fatal("the compile succeeded; a relation reaching outside its view must fail the build")
	}
	if res == nil {
		t.Fatalf("the compile failed but returned no result to inspect: %v", err)
	}
	if !hasDiagCode(res.Diagnostics, "PRES-002") {
		t.Fatalf("expected PRES-002 from the interaction expansion, got %v", diagCodes(res.Diagnostics))
	}
	// The refusal must name the relation's own field, not just the view: a
	// PRES-002 raised by some other cross-check would satisfy the assertion
	// above while the relation slipped through unchecked.
	if !anyDiagMessageContains(res.Diagnostics, `field "amount"`) {
		t.Errorf("no diagnostic names the out-of-view field: %v", diagCodes(res.Diagnostics))
	}
	if !anyDiagMessageContains(res.Diagnostics, "does not declare") {
		t.Errorf("no diagnostic says the field is outside the view: %v", diagCodes(res.Diagnostics))
	}
}

// TestAdvisoryIsFrontendOnlyAndBusinessRuleIsNot is the T0 assertion for the
// scene-dependent-rule judgement (§2.3.3), and the case the whole interact
// channel exists to make decidable: on ONE input, a rule the server enforces
// reaches the backend artifact and a rule it does not reaches nothing.
//
// The assertion is on the EMITTED artifacts rather than on the IR, following the
// same division negativepatch.go draws. An IR-shape assertion cannot tell an
// advisory from one that was silently dropped during lowering — both produce an
// IR with no corresponding check — so only the product distinguishes "advisory,
// correctly frontend-only" from "advisory, gone".
func TestAdvisoryIsFrontendOnlyAndBusinessRuleIsNot(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "input")
	writeInput(t, input,
		`version: "0.3"
app: { name: orderapp, title: Order App }
entities:
  - name: Order
    label: 订单
    fields:
      - { name: title, type: string, required: true }
      - { name: amount, type: decimal, scale: 2 }
      - { name: approved_at, type: string }
    constraints:
      # Business rule, scoped by operation: an update on an approved order is
      # refused. Calling the API directly and changing the total IS a business
      # error, so the rule stays in BIR.
      - name: approved_order_is_frozen
        kind: precondition
        message: 审批后不可改
        on: [update]
        require: { field: approved_at, op: is_not_empty }
    patterns: [crud]
`,
		`version: "0.1"
app: orderapp
views:
  - id: order.form.edit
    entity: Order
    kind: form
    mode: edit
    fields: [title, amount]
    interact:
      # NOT a business error: the same bypass is legal, so the rule is advisory
      # and lives on the client only.
      - kind: conditional-required
        source: amount
        target: submit
        advisory: true
        effect: confirm
        when: { field: amount, op: greater_than, values: ["10000"] }
`)
	out := filepath.Join(dir, "out")
	res, err := Run(Options{
		InputDir: input, OutputDir: out,
		BackendTarget: "laravel", FrontendTarget: "vue-tdesign",
		TemplatesDir: "../../templates", Pipeline: PipelineV2,
	})
	if err != nil {
		t.Fatalf("the fixture must compile clean: %v", err)
	}

	// Restriction 4: the accepted advisory is announced at info grade by
	// PRES-070 (D-44), so the channel does not take effect silently. Info, not
	// error — the advisory is legal and the compile above succeeded.
	notices := 0
	for _, d := range res.Diagnostics {
		if d.Code != "PRES-070" {
			continue
		}
		notices++
		if d.Severity != diagnostic.SeverityInfo {
			t.Errorf("PRES-070 severity = %v, want info: an advisory is accepted, so its notice must not fail the build", d.Severity)
		}
	}
	if notices != 1 {
		t.Errorf("expected exactly one PRES-070 notice for the one advisory relation, got %d (%v)", notices, diagCodes(res.Diagnostics))
	}

	// The advisory reached the frontend IR and the generated page.
	fe := readFile(t, filepath.Join(out, "ir", "frontend.ir.yaml"))
	if !strings.Contains(fe, "advisory: true") {
		t.Error("the advisory relation is absent from the frontend IR")
	}

	// The business rule reached the backend product.
	backend := collectFiles(t, filepath.Join(out, "backend"))
	if !strings.Contains(backend, "approved_order_is_frozen") {
		t.Error("the the `on: [update]` precondition is absent from the backend artifact; the 422 half of the judgement is not wired")
	}

	// And the advisory's condition reached NO backend artifact. This is the
	// assertion the whole channel turns on: a threshold present in the backend
	// would mean the advisory had become server-enforced.
	if strings.Contains(backend, "10000") {
		t.Error("the advisory's threshold appears in the backend artifact; an advisory that the server enforces is not advisory")
	}
	be := readFile(t, filepath.Join(out, "ir", "backend.ir.yaml"))
	if strings.Contains(be, "advisory") || strings.Contains(be, "10000") {
		t.Error("the backend IR mentions the advisory channel; it must carry no corresponding check")
	}
}

// TestServerOnlyRelationEmitsNoGuardExpression guards the T1 artifact from the
// T0-green / T1-broken shape. A relation whose condition has no closed-set form
// has no guard to evaluate, and emitting `if ()` for it produces a TypeScript
// file that does not compile — a passing IR golden over a broken page.
func TestServerOnlyRelationEmitsNoGuardExpression(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "input")
	writeInput(t, input,
		`version: "0.3"
app: { name: orderapp, title: Order App }
entities:
  - name: Order
    label: 订单
    fields:
      - { name: title, type: string, required: true }
      - { name: state, type: enum, values: [draft, approved] }
    constraints:
      # A CEL validation constraint has no closed-set form, so the shell can
      # render the relation's kind and effect but no dynamic guard.
      - name: title_not_empty
        kind: validation
        target: title
        message: m
        expression: "title != ''"
    patterns: [crud]
`,
		`version: "0.1"
app: orderapp
views:
  - id: order.form.edit
    entity: Order
    kind: form
    mode: edit
    fields: [title, state]
    interact:
      - kind: conditional-required
        source: state
        target: title
        binding: title_not_empty
        effect: require
`)
	out := filepath.Join(dir, "out")
	res, err := Run(Options{
		InputDir: input, OutputDir: out,
		BackendTarget: "laravel", FrontendTarget: "vue-tdesign",
		TemplatesDir: "../../templates", Pipeline: PipelineV2,
	})
	if err != nil {
		t.Fatalf("the fixture must compile clean: %v", err)
	}
	if !hasDiagCode(res.Diagnostics, "EXPR-PROJ-002") {
		t.Errorf("a CEL binding must be announced as server-only, got %v", diagCodes(res.Diagnostics))
	}
	page := readFile(t, filepath.Join(out, "frontend", "src", "views", "OrderForm.vue"))
	if strings.Contains(page, "if ()") {
		t.Errorf("the emitted page contains an empty `if ()`; a guardless relation must emit no guard at all:\n%s", page)
	}
}

// --- helpers -------------------------------------------------------------

func writeInput(t *testing.T, dir, business, presentation string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir input: %v", err)
	}
	for name, body := range map[string]string{
		"business.ir.yaml":  business,
		"presentation.yaml": presentation,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(body)
}

// collectFiles concatenates every file under root, so an assertion about "the
// backend artifact" reads the product rather than one file the author happened
// to name.
func collectFiles(t *testing.T, root string) string {
	t.Helper()
	var b strings.Builder
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		body, rerr := os.ReadFile(path)
		if rerr != nil {
			return rerr
		}
		b.Write(body)
		b.WriteString("\n")
		return nil
	})
	if err != nil {
		t.Fatalf("collect %s: %v", root, err)
	}
	return b.String()
}

func hasDiagCode(diags []diagnostic.Diagnostic, code string) bool {
	for _, d := range diags {
		if d.Code == code {
			return true
		}
	}
	return false
}

func anyDiagMessageContains(diags []diagnostic.Diagnostic, sub string) bool {
	for _, d := range diags {
		if strings.Contains(d.Message, sub) {
			return true
		}
	}
	return false
}

func diagCodes(diags []diagnostic.Diagnostic) []string {
	out := make([]string, 0, len(diags))
	for _, d := range diags {
		out = append(out, d.Code)
	}
	return out
}
