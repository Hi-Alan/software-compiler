package conformance_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/compile"
	"github.com/Alan/SoftwareCompiler/internal/tir2"
	"gopkg.in/yaml.v3"
)

// The v2 equivalents of three v1 conformance assertion points (R9 batch 1).
//
// Why this file exists: `compile.LowerOnly` / `ProjectionOnly` back 8 call
// sites in internal/conformance/runner.go and 20 `recordPass` points that
// compare 13 checked-in v1 goldens. Those points are the load-bearing gate
// for the v1 pipeline, and until this file the v2 pipeline asserted **none**
// of the three samples below — `closedset_v2_mechanism_test.go:19-24`
// already warned that deleting v1 without v2 equivalents "would leave the
// mechanism green and empty".
//
// The v2 IR goldens that existed before this file were locked from
// `examples/` inputs (internal/compile/v2_ir_test.go), never from
// `conformance/`. That distinction is load-bearing: `examples/quote-to-cash`
// and `conformance/level-1/quote-to-cash` are different documents (196 vs 108
// lines; the example carries master-detail / ownership / rbac, the
// conformance one is the MVP level-1 schema), so the existing quote-to-cash
// golden does **not** cover the conformance sample.
//
// Each sample asserts BOTH halves:
//
//   - a byte-exact golden, so any lowering change is caught even where this
//     file's structural assertions do not reach (the v1 points were pure
//     byte-compare, and dropping to structure-only would silently weaken
//     them); and
//   - the structural facts the sample exists to pin, restated against the v2
//     carrier that carries them. These are what make the assertion fail for
//     the *right* reason, and they are what a reader must be able to check
//     against the input without diffing 1300 lines.
//
// Set R9B1_REGEN_V2CONF=1 to regenerate after an attributed lowering change
// (never blind-refresh: diff and attribute every line first).
const r9b1RegenEnv = "R9B1_REGEN_V2CONF"

// r9b1Sample binds one conformance sample to its v2 golden directory. The
// golden name is prefixed `conformance-` so it cannot collide with the
// `examples/`-sourced goldens in the same tree (notably `quote-to-cash`,
// which already exists there for a different input).
type r9b1Sample struct {
	// golden is the directory name under internal/compile/testdata/v2ir.
	golden string
	// suite is the sample's path under conformance/, using forward slashes.
	suite string
}

var r9b1Samples = []r9b1Sample{
	{golden: "conformance-level1-quote-to-cash", suite: "level-1/quote-to-cash"},
	{golden: "conformance-level2-lifecycle", suite: "level-2/lifecycle"},
	{golden: "conformance-level2-unit-conversion", suite: "level-2/unit-conversion"},
}

// r9b1V2Artifacts are the three artifacts every v2 run writes: the two
// target IRs and the data projection (whose `wire` section is DP L4).
var r9b1V2Artifacts = []string{"backend.ir.v2.yaml", "frontend.ir.v2.yaml", "data.projection.yaml"}

// r9b1Compile runs the v2 pipeline over one conformance sample and returns
// the parsed IRs plus the raw artifact bytes.
//
// No backend/frontend target is requested: the v2 pipeline is
// target-independent without one (compile.go's runV2 `renderBackend := opts.
// BackendTarget != ""`), so this stays a pure lowering check and touches no
// templates directory — the same reason TestV2IRGolden compiles without a
// target.
func r9b1Compile(t *testing.T, sample r9b1Sample) (map[string]string, *tir2.Backend, *tir2.Frontend) {
	t.Helper()
	inputDir := filepath.Join("..", "..", "conformance", filepath.FromSlash(sample.suite), "input")
	outputDir := t.TempDir()
	res, err := compile.Run(compile.Options{
		InputDir:  inputDir,
		OutputDir: outputDir,
		Pipeline:  compile.PipelineV2,
	})
	if err != nil {
		t.Fatalf("v2 compile %s: %v", sample.suite, err)
	}
	if len(res.Diagnostics) != 0 {
		t.Fatalf("v2 compile %s: expected no diagnostics, got %d: %v",
			sample.suite, len(res.Diagnostics), res.Diagnostics)
	}
	raw := make(map[string]string, len(r9b1V2Artifacts))
	for _, artifact := range r9b1V2Artifacts {
		body, err := os.ReadFile(filepath.Join(outputDir, "ir", artifact))
		if err != nil {
			t.Fatalf("read %s for %s: %v", artifact, sample.suite, err)
		}
		raw[artifact] = string(body)
	}
	// Decode from the written bytes rather than from res.BackendV2 /
	// res.FrontendV2 so the assertions read the same artifact the golden
	// compares — a struct built in memory could drift from its own
	// serialization without any of these checks noticing.
	var backend tir2.Backend
	if err := yaml.Unmarshal([]byte(raw["backend.ir.v2.yaml"]), &backend); err != nil {
		t.Fatalf("decode backend.ir.v2.yaml for %s: %v", sample.suite, err)
	}
	var frontend tir2.Frontend
	if err := yaml.Unmarshal([]byte(raw["frontend.ir.v2.yaml"]), &frontend); err != nil {
		t.Fatalf("decode frontend.ir.v2.yaml for %s: %v", sample.suite, err)
	}
	return raw, &backend, &frontend
}

// r9b1GoldenPath is the checked-in golden path for one sample/artifact.
func r9b1GoldenPath(sample r9b1Sample, artifact string) string {
	return filepath.Join("..", "compile", "testdata", "v2ir", sample.golden, artifact)
}

// TestV2ConformanceSampleGoldens locks the three samples byte for byte, and
// locks the v2 pipeline's determinism on them (two full runs must serialize
// identically — the same property TestV2IRGolden pins on the `examples/`
// inputs, and the one that makes a byte golden a meaningful statement).
//
// The goldens were produced by R9B1_REGEN_V2IR-style regeneration from the
// pipeline's own output and then read line by line; each sample's structural
// assertions below restate what its golden is there to pin.
func TestV2ConformanceSampleGoldens(t *testing.T) {
	regen := os.Getenv(r9b1RegenEnv) == "1"
	for _, sample := range r9b1Samples {
		sample := sample
		t.Run(sample.golden, func(t *testing.T) {
			first, _, _ := r9b1Compile(t, sample)
			second, _, _ := r9b1Compile(t, sample)
			for _, artifact := range r9b1V2Artifacts {
				if first[artifact] != second[artifact] {
					t.Fatalf("v2 lowering is not deterministic for %s: %s differs between runs",
						sample.suite, artifact)
				}
				goldenPath := r9b1GoldenPath(sample, artifact)
				if regen {
					if err := os.MkdirAll(filepath.Dir(goldenPath), 0o755); err != nil {
						t.Fatalf("mkdir: %v", err)
					}
					if err := os.WriteFile(goldenPath, []byte(first[artifact]), 0o644); err != nil {
						t.Fatalf("write golden: %v", err)
					}
					continue
				}
				want, err := os.ReadFile(goldenPath)
				if err != nil {
					t.Fatalf("read golden (run with %s=1 to create): %v", r9b1RegenEnv, err)
				}
				if string(want) != first[artifact] {
					t.Fatalf("v2 IR golden drifted for %s/%s\n--- want ---\n%s\n--- got ---\n%s",
						sample.suite, artifact, want, first[artifact])
				}
			}
		})
	}
}

// TestV2ConformanceSamplesDeclarePending is the explicit-pending half of the
// golden contract, asserted on all three samples rather than per-sample: an
// unimplemented capability must never be able to masquerade as a lowered one
// by simply vanishing from the artifact. These entries are the DP stages and
// the PS capabilities not wired into v2 yet (dp:l2 / dp:l3 have been consumed
// since S3c).
//
// The ps: entries are per-capability rather than one umbrella entry. The
// distinction is load-bearing: each still-pending entry needs its own fix,
// and a single entry would let a batch close one while the rest stayed
// silently unwired. R50 slice A dropped `ps:form-order` and `ps:label` from
// this list: presentation.ProjectV2 (compile.runV2) now overwrites a list
// column's Label and reorders a form page's Fields, so those two facts reach
// the frontend IR. R50 slice B then dropped `ps:emphasis`: ProjectV2 also
// overwrites a plain list column's Emphasis. R50 slice C dropped `ps:blocks`:
// tir2.Page now carries Blocks (tir2.PageBlock) and ProjectV2 writes them from
// the view's MaterializeBlocks. R53 slice D dropped `ps:compose`:
// tir2.PageCol now carries Format/Parts/CellExpr and ProjectV2 appends a
// compose column with cellExpr(cs.Format, cs.Parts). Each remaining entry is
// measured against a PS-bearing input — see reports/R11-presentation-gamma.md
// §1 for the per-capability evidence.
func TestV2ConformanceSamplesDeclarePending(t *testing.T) {
	psPending := []string{
		"ps:interaction", "ps:overlay",
	}
	// psFrontendSide is every PS capability that is a frontend-side fact: the
	// still-pending two PLUS the five wired by R50 slices A/B/C and R53 slice
	// D (ps:label / ps:form-order / ps:emphasis / ps:blocks / ps:compose).
	// Used only for the backend must-not-contain assertion, which stays at
	// full strength — a fact that is now projected into the frontend IR is
	// still not a backend fact, so the backend must still never claim it.
	psFrontendSide := []string{
		"ps:blocks", "ps:compose", "ps:emphasis", "ps:form-order",
		"ps:interaction", "ps:label", "ps:overlay",
	}
	for _, sample := range r9b1Samples {
		sample := sample
		t.Run(sample.golden, func(t *testing.T) {
			_, backend, frontend := r9b1Compile(t, sample)
			for _, pending := range append([]string{"dp:l1", "dp:l4"}, psPending...) {
				if !r9b1Contains(frontend.Pending, pending) {
					t.Errorf("frontend v2 IR for %s must declare pending %q; got %v",
						sample.suite, pending, frontend.Pending)
				}
			}
			// The backend carries the DP stages only; the PS capabilities are
			// frontend-side and must not be invented here.
			for _, pending := range []string{"dp:l1", "dp:l4"} {
				if !r9b1Contains(backend.Pending, pending) {
					t.Errorf("backend v2 IR for %s must declare pending %q; got %v",
						sample.suite, pending, backend.Pending)
				}
			}
			for _, pending := range psFrontendSide {
				if r9b1Contains(backend.Pending, pending) {
					t.Errorf("backend v2 IR for %s must not declare the frontend-side pending %q; got %v",
						sample.suite, pending, backend.Pending)
				}
			}
		})
	}
}

// TestV2UnitConversionSample covers the v1 assertion point
// `level2.unit_conversion` (runner.go's runUnitConversionGolden).
//
// The v1 case exists because of its scale column: one 2-digit currency
// would render identically whether the compiler read `currencies[CNY].scale`
// or kept a hardcoded default. This input carries 0-, 2- and 3-digit
// currencies plus two integer units, so an implementation that ignores the
// table produces different bytes. These assertions restate exactly that, in
// the v2 carrier that carries it (tir2.Field.Numeric / .StorageType and the
// endpoint's FieldConstraints.Numeric).
//
// What v2 does NOT carry, and this test therefore does not pretend to pin:
// `to_base` has no execution point in the artifacts — the compiler emits no
// conversion expression (RFC-0017 batch 2 report, B8), exactly as the v1
// runner's own comment records. So the assertions below pin that the table's
// values REACH the artifact, not that any value is converted. And `decimal`
// must stay untouched: RFC-0017 §4.4.4 leaves it alone, so pinning ratio as
// bigint would encode a regression as expected behavior.
func TestV2UnitConversionSample(t *testing.T) {
	sample := r9b1Sample{golden: "conformance-level2-unit-conversion", suite: "level-2/unit-conversion"}
	_, backend, frontend := r9b1Compile(t, sample)

	product := r9b1Entity(t, backend, "Product")

	// The table-driven core. Each row is (field, unit_scale, to_base) read
	// straight off conformance/level-2/unit-conversion/input: CNY→2/100,
	// JPY→0/1, KWD→3/1000, kg→0/1000, cs→0/12. Three different scales and
	// two different to_base values is what makes "read the table"
	// distinguishable from any hardcoded default.
	for _, want := range []struct {
		field     string
		unitScale int
		toBase    int
	}{
		{"price", 2, 100},
		{"yen_price", 0, 1},
		{"kwd_price", 3, 1000},
		{"weight", 0, 1000},
		{"pieces", 0, 12},
	} {
		field := r9b1Field(t, product, want.field)
		if field.StorageType != "bigint" {
			t.Errorf("%s: money/quantity must lower to the bigint storage type; got %q",
				want.field, field.StorageType)
		}
		if field.Numeric == nil {
			t.Fatalf("%s: no numeric descriptor; the unit/currency table never reached the v2 artifact",
				want.field)
		}
		if field.Numeric.UnitScale != want.unitScale || field.Numeric.ToBase != want.toBase {
			t.Errorf("%s: numeric spec drifted from the input table; want unit_scale=%d to_base=%d, got unit_scale=%d to_base=%d",
				want.field, want.unitScale, want.toBase, field.Numeric.UnitScale, field.Numeric.ToBase)
		}
	}

	// The satellite columns: `_currency` / `_unit` const columns that echo the
	// declared code back verbatim, so the response shape never has to resolve
	// the code itself.
	for _, want := range []struct{ field, origin, constValue string }{
		{"price_currency", "price", "CNY"},
		{"yen_price_currency", "yen_price", "JPY"},
		{"kwd_price_currency", "kwd_price", "KWD"},
		{"weight_unit", "weight", "kg"},
		{"pieces_unit", "pieces", "cs"},
	} {
		field := r9b1Field(t, product, want.field)
		if field.ConstValue != want.constValue {
			t.Errorf("%s: const_value want %q, got %q", want.field, want.constValue, field.ConstValue)
		}
		if field.Origin != want.origin {
			t.Errorf("%s: origin want %q, got %q", want.field, want.origin, field.Origin)
		}
	}

	// The negative counterpart: `decimal` is outside RFC-0017's integerization
	// and keeps its own storage type with no numeric descriptor. Asserting
	// otherwise would encode the regression this case's sibling negative
	// coverage exists to catch.
	ratio := r9b1Field(t, product, "ratio")
	if ratio.StorageType != "decimal" {
		t.Errorf("ratio: decimal must keep the decimal storage type; got %q", ratio.StorageType)
	}
	if ratio.Numeric != nil {
		t.Errorf("ratio: decimal must carry no numeric descriptor; got %+v", ratio.Numeric)
	}

	// The same facts must reach the write contract, not just the storage
	// shape: a lowering that dropped the numeric constraint from the endpoint
	// validation would still pass every assertion above.
	endpoint := r9b1Endpoint(t, backend, "Product")
	for _, want := range []struct {
		field     string
		unitScale int
		toBase    int
	}{
		{"price", 2, 100},
		{"yen_price", 0, 1},
		{"kwd_price", 3, 1000},
	} {
		constraint := r9b1Constraint(t, endpoint.Validation.Create, want.field)
		if constraint.Numeric == nil {
			t.Fatalf("create validation for %s carries no numeric spec", want.field)
		}
		if constraint.Numeric.UnitScale != want.unitScale || constraint.Numeric.ToBase != want.toBase {
			t.Errorf("create validation %s: want unit_scale=%d to_base=%d, got unit_scale=%d to_base=%d",
				want.field, want.unitScale, want.toBase,
				constraint.Numeric.UnitScale, constraint.Numeric.ToBase)
		}
	}

	// The unit-conversion facts are storage/validation facts; the frontend
	// must not have grown a carrier that claims otherwise.
	if r9b1PageLifecycle(t, frontend, "Product") != nil {
		t.Errorf("unit-conversion declares no lifecycle; the frontend must not carry one")
	}
}

// TestV2LifecycleSample covers the v1 assertion point `level2.lifecycle`
// (runner.go's runLifecycleGolden).
//
// The v1 case exists to isolate the lifecycle expander: `level-2/
// quote-to-cash` carries a lifecycle inside a five-state chain that also
// exercises master-detail, ownership and rbac, so a lifecycle regression is
// otherwise indistinguishable from a regression in any of them. It adds three
// shapes the quote-to-cash chain does not have — multiple terminal states,
// two distinct actions sharing one (from, to) pair, and one action reachable
// from several source states.
//
// All three shapes are asserted below against the v2 carriers:
// Backend.Transitions (the state machine itself), Endpoint.Guards (the
// terminal-state deny) and Frontend.Page.Lifecycle (the client's view). A
// golden alone would not distinguish "the expander dropped a transition" from
// "the expander dropped it and the golden was regenerated".
func TestV2LifecycleSample(t *testing.T) {
	sample := r9b1Sample{golden: "conformance-level2-lifecycle", suite: "level-2/lifecycle"}
	_, backend, frontend := r9b1Compile(t, sample)

	if len(backend.Transitions) != 1 {
		t.Fatalf("lifecycle sample: want exactly 1 transition carrier, got %d", len(backend.Transitions))
	}
	tr := backend.Transitions[0]
	if tr.Entity != "ProcurementOrder" || tr.Field != "status" {
		t.Errorf("transition carrier: want ProcurementOrder.status, got %s.%s", tr.Entity, tr.Field)
	}
	if tr.Initial != "draft" {
		t.Errorf("initial state: want draft, got %q", tr.Initial)
	}

	// The eight-state chain, in declaration order. Order matters: the sample
	// exists to pin the enumeration, and a lowering that reordered or deduped
	// it would still satisfy a set comparison.
	wantStates := []string{"draft", "submitted", "under_review", "approved", "ordered", "received", "rejected", "cancelled"}
	if len(tr.States) != len(wantStates) {
		t.Fatalf("states: want %d %v, got %d %v", len(wantStates), wantStates, len(tr.States), tr.States)
	}
	for i, want := range wantStates {
		if tr.States[i] != want {
			t.Errorf("states[%d]: want %q, got %q", i, want, tr.States[i])
		}
	}

	// Shape 1: multiple explicitly-declared terminal states (the v1 case's
	// first added shape). Three here, not the four the input comment
	// miscounts — `draft` is the initial state, not a terminal one.
	wantTerminal := []string{"received", "rejected", "cancelled"}
	if len(tr.Terminal) != len(wantTerminal) {
		t.Fatalf("terminal: want %v, got %v", wantTerminal, tr.Terminal)
	}
	for i, want := range wantTerminal {
		if tr.Terminal[i] != want {
			t.Errorf("terminal[%d]: want %q, got %q", i, want, tr.Terminal[i])
		}
	}

	// The whole edge set, from the input. `(from, action)` stays unique per
	// spec/level-2-profile.md; reject and cancel each leave several sources
	// and are declared as one transition per source.
	wantRules := []tir2.TransitionRule{
		{From: "draft", To: "submitted", Action: "submit"},
		{From: "submitted", To: "under_review", Action: "review"},
		{From: "under_review", To: "approved", Action: "approve"},
		{From: "under_review", To: "approved", Action: "escalate"},
		{From: "approved", To: "ordered", Action: "order"},
		{From: "ordered", To: "received", Action: "receive"},
		{From: "submitted", To: "rejected", Action: "reject"},
		{From: "under_review", To: "rejected", Action: "reject"},
		{From: "draft", To: "cancelled", Action: "cancel"},
		{From: "submitted", To: "cancelled", Action: "cancel"},
		{From: "under_review", To: "cancelled", Action: "cancel"},
	}
	if len(tr.Rules) != len(wantRules) {
		t.Fatalf("rules: want %d edges, got %d: %+v", len(wantRules), len(tr.Rules), tr.Rules)
	}
	for i, want := range wantRules {
		if tr.Rules[i] != want {
			t.Errorf("rules[%d]: want %+v, got %+v", i, want, tr.Rules[i])
		}
	}

	// Shape 2 restated as its own check, because it is the shape the sample
	// was built for and a positional comparison above would still pass if two
	// rules were swapped: under_review reaches approved through BOTH approve
	// and escalate. This is the positive counterpart of
	// negative/duplicate-transition.
	if r9b1CountRules(tr.Rules, "under_review", "approved") != 2 {
		t.Errorf("under_review→approved must be reachable through 2 distinct actions (approve, escalate); got %+v",
			r9b1RulesFrom(tr.Rules, "under_review"))
	}
	// Shape 3: one action from several sources — reject from 2, cancel from 3.
	for _, want := range []struct {
		action string
		count  int
	}{{"reject", 2}, {"cancel", 3}} {
		if got := r9b1CountActionSources(tr.Rules, want.action); got != want.count {
			t.Errorf("action %q must leave %d source states, got %d", want.action, want.count, got)
		}
	}
	// ...and the invariant the input is built to protect: (from, action) is
	// unique across the whole set.
	seen := map[string]bool{}
	for _, rule := range tr.Rules {
		key := rule.From + "\x00" + rule.Action
		if seen[key] {
			t.Errorf("(from, action) must be unique; %q appears twice", rule.From+"/"+rule.Action)
		}
		seen[key] = true
	}

	// The enforcement half: terminal states deny update/delete through the
	// serving endpoint's guards. Without this the state machine would be
	// declared but not enforced — the exact "declared but not executed" shape
	// the v2 pipeline is required to surface explicitly.
	endpoint := r9b1Endpoint(t, backend, "ProcurementOrder")
	if !endpoint.Transitions {
		t.Errorf("ProcurementOrder endpoint must mark that it carries the transition routes")
	}
	var deny *tir2.Guard
	for i := range endpoint.Guards {
		if endpoint.Guards[i].Kind == "terminal_state_deny" {
			deny = &endpoint.Guards[i]
			break
		}
	}
	if deny == nil {
		t.Fatalf("no terminal_state_deny guard on the ProcurementOrder endpoint; guards: %+v", endpoint.Guards)
	}
	if deny.StateField != "status" {
		t.Errorf("terminal_state_deny state_field: want status, got %q", deny.StateField)
	}
	if len(deny.States) != len(wantTerminal) {
		t.Fatalf("terminal_state_deny states: want %v, got %v", wantTerminal, deny.States)
	}
	for i, want := range wantTerminal {
		if deny.States[i] != want {
			t.Errorf("terminal_state_deny states[%d]: want %q, got %q", i, want, deny.States[i])
		}
	}
	// The denied actions are update and delete — the two that would let a
	// terminal row be mutated. A guard that denied nothing would satisfy the
	// state-set checks above.
	for _, action := range []string{"update", "delete"} {
		if !r9b1Contains(deny.Actions, action) {
			t.Errorf("terminal_state_deny must deny %q; got actions %v", action, deny.Actions)
		}
	}

	// The client's view: the state field is readonly on the form and the
	// legal edges ride along so transition buttons can narrow. Both facts are
	// in the v2 frontend carrier; without them the v1 case's frontend half has
	// no equivalent.
	lc := r9b1PageLifecycle(t, frontend, "ProcurementOrder")
	if lc == nil {
		t.Fatalf("no frontend page carries the ProcurementOrder lifecycle")
	}
	if lc.Field != "status" {
		t.Errorf("frontend lifecycle field: want status, got %q", lc.Field)
	}
	if len(lc.Transitions) != len(wantRules) {
		t.Errorf("frontend lifecycle: want %d edges, got %d", len(wantRules), len(lc.Transitions))
	}
	for i, want := range wantRules {
		if i < len(lc.Transitions) && lc.Transitions[i] != want {
			t.Errorf("frontend lifecycle transitions[%d]: want %+v, got %+v", i, want, lc.Transitions[i])
		}
	}
	statusField := r9b1FormField(t, frontend, "ProcurementOrder", "status")
	if statusField == nil {
		t.Fatalf("no form field for the lifecycle host field status")
	}
	if !statusField.Readonly {
		t.Errorf("the lifecycle host field must be readonly on the form; the server owns transitions")
	}
}

// TestV2QuoteToCashLevel1Sample covers the v1 assertion points
// `positive.backend_projection` (runner.go:167) and
// `positive.frontend_projection` (runner.go:171) for the level-1
// quote-to-cash sample.
//
// Note on scope, because the sample names collide and the distinction is
// load-bearing: the pre-existing v2 golden named `quote-to-cash` is built
// from `examples/quote-to-cash`, a 196-line level-2 document carrying
// master-detail / ownership / rbac / lifecycle. This sample is the 108-line
// level-1 MVP schema (crud only). Neither golden covers the other, which is
// why this one exists under its own name.
//
// What is asserted is the projection the two v1 recordPass points were
// pinning: every entity reaches a rest_resource endpoint with the CRUD action
// set, a list page and two form pages, plus the menu and API entries. The
// `derives` edges are checked too, because they are what make the page/menu
// set a *projection* of the entity set rather than a coincidence of counts.
//
// What is NOT asserted, and is recorded here rather than papered over: the v1
// goldens carry a per-element `source:` traceability block (191 in backend,
// 119 in frontend, measured) and the v2 IRs carry none (0 and 0, measured
// with both an anchored shell grep and the Grep tool). The v2 IR is
// deliberately spelling-free and carries no element provenance, so the
// v1 traceability half of these two points has **no v2 equivalent to assert**
// today. That gap is registered in the R9 report rather than faked with a
// weaker substitute.
func TestV2QuoteToCashLevel1Sample(t *testing.T) {
	sample := r9b1Sample{golden: "conformance-level1-quote-to-cash", suite: "level-1/quote-to-cash"}
	_, backend, frontend := r9b1Compile(t, sample)

	// The seven MVP entities, in input order.
	wantEntities := []string{"Customer", "Contact", "Product", "Quote", "QuoteLine", "SalesOrder", "OrderLine"}
	if len(backend.Entities) != len(wantEntities) {
		t.Fatalf("backend entities: want %d %v, got %d", len(wantEntities), wantEntities, len(backend.Entities))
	}
	for i, want := range wantEntities {
		if backend.Entities[i].Name != want {
			t.Errorf("backend entities[%d]: want %q, got %q", i, want, backend.Entities[i].Name)
		}
	}

	// Each entity projects to one rest_resource endpoint exposing the CRUD
	// action set. The action list is the projection's load-bearing content:
	// an endpoint that served the right path with the wrong verbs would pass
	// a count-only check.
	wantActions := []string{"list", "create", "get", "update", "delete"}
	for _, name := range wantEntities {
		endpoint := r9b1Endpoint(t, backend, name)
		if endpoint.Style != "rest_resource" {
			t.Errorf("%s endpoint style: want rest_resource, got %q", name, endpoint.Style)
		}
		if len(endpoint.Actions) != len(wantActions) {
			t.Errorf("%s endpoint actions: want %v, got %v", name, wantActions, endpoint.Actions)
			continue
		}
		for i, want := range wantActions {
			if endpoint.Actions[i] != want {
				t.Errorf("%s endpoint actions[%d]: want %q, got %q", name, i, want, endpoint.Actions[i])
			}
		}
		if endpoint.Pagination == nil || endpoint.Pagination.Mode != "page" {
			t.Errorf("%s endpoint: want page pagination, got %+v", name, endpoint.Pagination)
		}
	}

	// The frontend is the other half of this v1 assertion point: per entity a
	// list page and two form pages (create + edit), all pointing at the one
	// api entry.
	kinds := map[string]int{}
	for _, page := range frontend.Pages {
		if !r9b1Contains(wantEntities, page.Entity) {
			continue
		}
		kinds[page.Entity+"/"+page.Kind]++
		if page.API == "" {
			t.Errorf("%s page %s: no api entry", page.Entity, page.Path)
		}
	}
	for _, name := range wantEntities {
		if kinds[name+"/list"] != 1 {
			t.Errorf("%s: want exactly 1 list page, got %d", name, kinds[name+"/list"])
		}
		if kinds[name+"/form"] != 2 {
			t.Errorf("%s: want 2 form pages (create + edit), got %d", name, kinds[name+"/form"])
		}
	}

	// Menus and API clients are the remaining two frontend carriers; their
	// per-entity presence is what ties the page paths (/customers, …) to a
	// navigable app.
	for _, name := range wantEntities {
		if !r9b1HasMenu(frontend.Menus, name) {
			t.Errorf("%s: no menu entry", name)
		}
		if !r9b1HasAPI(frontend.APIs, name) {
			t.Errorf("%s: no api client entry", name)
		}
	}
	if len(frontend.Menus) != len(wantEntities) {
		t.Errorf("menus: want %d, got %d", len(wantEntities), len(frontend.Menus))
	}
	if len(frontend.APIs) != len(wantEntities) {
		t.Errorf("apis: want %d, got %d", len(wantEntities), len(frontend.APIs))
	}

	// The declared relations must reach the backend as resolved edges. The
	// MVP schema is lookup-strength throughout (no master-detail), so a
	// strength appearing here would mean the sample's identity changed.
	wantEdges := map[string]bool{
		"Customer/contacts": true, "Customer/quotes": true, "Customer/orders": true,
		"Contact/customer": true,
		"Product/quote_lines": true, "Product/order_lines": true,
		"Quote/customer": true, "Quote/lines": true, "Quote/sales_orders": true,
		"QuoteLine/quote": true, "QuoteLine/product": true,
		"SalesOrder/customer": true, "SalesOrder/lines": true, "SalesOrder/source_quote": true,
		"OrderLine/order": true, "OrderLine/product": true,
	}
	gotEdges := map[string]bool{}
	for _, rel := range backend.Relations {
		key := rel.From + "/" + rel.Name
		if !wantEdges[key] {
			t.Errorf("unexpected relation edge %s (to %s)", key, rel.To)
		}
		gotEdges[key] = true
		if rel.Strength != "lookup" {
			t.Errorf("%s: the level-1 MVP schema declares lookup strength; got %q", key, rel.Strength)
		}
	}
	for key := range wantEdges {
		if !gotEdges[key] {
			t.Errorf("relation edge %s never reached the v2 backend IR", key)
		}
	}

	// The level-1 sample declares no lifecycle pattern, so no state machine
	// and no terminal guard may be invented for it.
	if len(backend.Transitions) != 0 {
		t.Errorf("level-1 quote-to-cash declares no lifecycle pattern; got %d transition carriers: %+v",
			len(backend.Transitions), backend.Transitions)
	}
	for _, endpoint := range backend.Endpoints {
		for _, guard := range endpoint.Guards {
			if guard.Kind == "terminal_state_deny" {
				t.Errorf("%s: no lifecycle declared, but a terminal_state_deny guard was emitted", endpoint.Resource)
			}
		}
	}
}

// --- helpers -------------------------------------------------------------

func r9b1Contains(list []string, want string) bool {
	for _, got := range list {
		if got == want {
			return true
		}
	}
	return false
}

func r9b1Entity(t *testing.T, backend *tir2.Backend, name string) *tir2.Entity {
	t.Helper()
	for i := range backend.Entities {
		if backend.Entities[i].Name == name {
			return &backend.Entities[i]
		}
	}
	t.Fatalf("entity %s not lowered (have %d entities)", name, len(backend.Entities))
	return nil
}

func r9b1Field(t *testing.T, entity *tir2.Entity, name string) *tir2.Field {
	t.Helper()
	for i := range entity.Fields {
		if entity.Fields[i].Name == name {
			return &entity.Fields[i]
		}
	}
	t.Fatalf("entity %s has no field %s", entity.Name, name)
	return nil
}

func r9b1Endpoint(t *testing.T, backend *tir2.Backend, resource string) *tir2.Endpoint {
	t.Helper()
	for i := range backend.Endpoints {
		if backend.Endpoints[i].Resource == resource {
			return &backend.Endpoints[i]
		}
	}
	t.Fatalf("no endpoint lowered for resource %s", resource)
	return nil
}

func r9b1Constraint(t *testing.T, list []tir2.FieldConstraints, field string) *tir2.FieldConstraints {
	t.Helper()
	for i := range list {
		if list[i].Field == field {
			return &list[i]
		}
	}
	t.Fatalf("no constraint entry for field %s", field)
	return nil
}

func r9b1PageLifecycle(t *testing.T, frontend *tir2.Frontend, entity string) *tir2.PageLifecycle {
	t.Helper()
	for _, page := range frontend.Pages {
		if page.Entity == entity && page.Lifecycle != nil {
			return page.Lifecycle
		}
	}
	return nil
}

func r9b1FormField(t *testing.T, frontend *tir2.Frontend, entity, field string) *tir2.PageField {
	t.Helper()
	for _, page := range frontend.Pages {
		if page.Entity != entity || page.Kind != "form" {
			continue
		}
		for i := range page.Fields {
			if page.Fields[i].Name == field {
				return &page.Fields[i]
			}
		}
	}
	return nil
}

func r9b1HasMenu(menus []tir2.Menu, entity string) bool {
	for _, menu := range menus {
		if menu.Title == r9b1EntityLabel(entity) {
			return true
		}
	}
	return false
}

// r9b1EntityLabel is the display label the level-1 sample gives each entity.
// The menu carries the label (not the entity name), so this is the join key.
func r9b1EntityLabel(entity string) string {
	switch entity {
	case "Customer":
		return "客户"
	case "Contact":
		return "联系人"
	case "Product":
		return "商品"
	case "Quote":
		return "报价单"
	case "QuoteLine":
		return "报价明细"
	case "SalesOrder":
		return "销售订单"
	case "OrderLine":
		return "订单明细"
	}
	return ""
}

func r9b1HasAPI(apis []tir2.API, entity string) bool {
	for _, api := range apis {
		if api.Entity == entity {
			return true
		}
	}
	return false
}

func r9b1CountRules(rules []tir2.TransitionRule, from, to string) int {
	n := 0
	for _, rule := range rules {
		if rule.From == from && rule.To == to {
			n++
		}
	}
	return n
}

func r9b1RulesFrom(rules []tir2.TransitionRule, from string) []tir2.TransitionRule {
	var out []tir2.TransitionRule
	for _, rule := range rules {
		if rule.From == from {
			out = append(out, rule)
		}
	}
	return out
}

func r9b1CountActionSources(rules []tir2.TransitionRule, action string) int {
	seen := map[string]bool{}
	for _, rule := range rules {
		if rule.Action == action {
			seen[rule.From] = true
		}
	}
	return len(seen)
}