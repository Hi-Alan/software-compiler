package compile_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/compile"
)

// v2GoldenSample binds one golden directory under testdata/v2ir to the input
// directory the v2 pipeline lowers for it. The name doubles as the golden
// directory name.
type v2GoldenSample struct {
	name     string
	inputDir string
}

// v2ExampleSample is the common case: a sample whose input is examples/<name>.
func v2ExampleSample(name string) v2GoldenSample {
	return v2GoldenSample{name: name, inputDir: filepath.Join("..", "..", "examples", name)}
}

// TestV2IRGolden locks the v2 Target IR (internal/tir, produced by
// internal/lower) for the acceptance samples of the delivered batches:
// crm, lookup-demo and led-erp (S3a-1, S3-0 report §7.4.3 S3a-1 row), plus
// quote-to-cash and procurement (S3a-2, the relations/lifecycle row), plus
// led-erp-full (S3a-3, the authorization/partition row — multi-company,
// ownership, rbac across twelve entities). The goldens are NEW artifacts —
// they never replace a v1 golden, and nothing in the v1 pipeline reads them.
//
// What each golden pins:
//   - the storage / endpoint / transition / page / menu carriers these
//     batches lower (migration, model, form_request, api_resource,
//     controller, routes, policy, current_subject markers, soft_delete, the
//     relation edges with their pattern projections, the terminal-state deny
//     guards, the per-state write rules, the frontend field-control facts,
//     the pagination envelope), plus the S3a-3 authorization face (the
//     ownership deny guards, the partition policies, the field-level
//     authorization classification);
//   - the Pending list, so an unimplemented capability cannot masquerade as
//     a lowered one (explicit pending, never silent absence);
//   - determinism: two lowers of the same input must serialize identically.
//
// The check IDs reported for these goldens carry the `v2.` prefix (S3a task
// file, 每批的目标模板), keeping them independent of the v1 conformance IDs;
// see reports/S3a-1.md §3 and reports/S3a-2.md for the ID tables.
//
// Set S3A3_REGEN_V2IR=1 to regenerate after an attributed lowering change
// (never blind-refresh: diff and attribute every line first).
//
// The sample table is (name, inputDir), not a bare name list: most inputs
// live under examples/, but the presentation.x6 conformance fixture lives
// under conformance/extensions/ and has no examples/ counterpart. Registering
// it here is what closes GAP-011 — before this entry the three artifacts in
// testdata/v2ir/conformance-presentation-x6 were written once and compared by
// nothing (neither this test's examples/ table nor r9b1Samples, which only
// names the three conformance goldens it owns), so a lowering change could
// drift them silently. A golden that nothing reads is not a gate.
func TestV2IRGolden(t *testing.T) {
	regen := os.Getenv("S3A3_REGEN_V2IR") == "1"
	samples := []v2GoldenSample{
		v2ExampleSample("crm"),
		v2ExampleSample("led-erp"),
		v2ExampleSample("lookup-demo"),
		v2ExampleSample("quote-to-cash"),
		v2ExampleSample("procurement"),
		v2ExampleSample("led-erp-full"),
		// The layout sample (S6a batch 2). Registered as an examples/ sample
		// rather than as a conformance-fixture golden because it IS the migrated
		// showcase: one list view per layout mode, so a lowering change that
		// dropped a page's region tree would move this golden. The per-mode
		// T0 assertions live in internal/conformance (layout.x6), which compares
		// each mode's subtree separately; this entry is the whole-document half.
		v2ExampleSample("layout-showcase"),
		// The blocks sample (S6a batch 3). Registered for the same reason as
		// layout-showcase above, and for one more: before this entry the sample
		// had NO consumer anywhere in the tree — not this table, not a
		// conformance manifest, not a render test. A fixture nothing reads
		// cannot gate anything, so filter-bar's field closed set and
		// related-list's row key set were written once and never compared.
		// The wire section of data.projection.yaml is what this golden pins for
		// them: `sources` (the L4-composed paths), `filters` (query_key, the
		// closed set narrowed by the declaration) and `related` (relation,
		// target, the independent source, the declared column set).
		v2ExampleSample("blocks-showcase"),
		// The PS-bearing conformance fixture. Its golden dir keeps the
		// conformance- prefix so it cannot collide with any examples/ golden.
		{
			name:     "conformance-presentation-x6",
			inputDir: filepath.Join("..", "..", "conformance", "extensions", "presentation.x6", "input"),
		},
	}
	for _, sample := range samples {
		sample := sample
		t.Run(sample.name, func(t *testing.T) {
			name := sample.name
			inputDir := sample.inputDir
			first := runV2ForGolden(t, inputDir)
			// Determinism: a second full v2 run must serialize identically.
			second := runV2ForGolden(t, inputDir)

			for _, artifact := range []string{"backend.ir.yaml", "frontend.ir.yaml", "data.projection.yaml"} {
				if first[artifact] != second[artifact] {
					t.Fatalf("v2 lowering is not deterministic for %s: %s differs between runs", name, artifact)
				}
				goldenPath := filepath.Join("testdata", "v2ir", name, artifact)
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
					t.Fatalf("read golden (run with S3A2_REGEN_V2IR=1 to create): %v", err)
				}
				if string(want) != first[artifact] {
					t.Fatalf("v2 IR golden drifted for %s/%s\n--- want ---\n%s\n--- got ---\n%s",
						name, artifact, want, first[artifact])
				}
			}

			// The DP artifact is three-section by construction (00-decisions
			// §2): views (L1, empty without a PS), entities (L2+L3), wire (L4).
			for _, section := range []string{"views:", "entities:", "wire:"} {
				if !strings.Contains(first["data.projection.yaml"], section) {
					t.Fatalf("data projection for %s must carry the %s section", name, strings.TrimSuffix(section, ":"))
				}
			}

			// Explicit pending, locked outside the YAML so the contract is
			// visible in the test itself: the DP stages and the PS capabilities
			// that are not wired into v2 yet. dp:l2/dp:l3 are consumed since
			// S3c (the DP derives before Lower and the lowering joins it);
			// dp:l1 and dp:l4 remain pending.
			//
			// The ps: list is per-capability, not one umbrella entry, because
			// the capabilities need different fixes and a single `ps:` entry
			// would let a batch close one and leave the rest silently
			// unwired. Measured against a PS-bearing input
			// (conformance/extensions/presentation.x6/input), each name below
			// is a PS semantic the v2 frontend IR demonstrably does not carry.
			// R50 slice A removed ps:label and ps:form-order from this list:
			// presentation.ProjectV2 (compile.runV2) now overwrites a list
			// column's Label and reorders a form page's Fields, so those two
			// facts reach the IR and are no longer pending. R50 slice B then
			// removed ps:emphasis: ProjectV2 also overwrites a plain list
			// column's Emphasis, so that fact reaches the IR too. R50 slice C
			// removed ps:blocks: tir.Page now carries Blocks (tir.PageBlock)
			// and ProjectV2 writes it from the view's MaterializeBlocks. R53
			// slice D removed ps:compose: tir.PageCol now carries
			// Format/Parts/CellExpr and ProjectV2 appends a compose column with
			// cellExpr(cs.Format, cs.Parts), so a PS composed column reaches the
			// IR with its format/parts/emphasis/cell_expr.
			for _, pending := range []string{
				"dp:l1", "dp:l4",
				"ps:interaction", "ps:overlay",
			} {
				if !strings.Contains(first["frontend.ir.yaml"], "- "+pending) {
					t.Fatalf("frontend v2 IR for %s must declare pending %q explicitly", name, pending)
				}
			}
			// The PS gaps are frontend-side: the backend IR must not claim
			// them, because nothing in the backend lowering consumes a
			// Presentation Spec and an entry there would be a false pending
			// (a capability registered against the half that never had it).
			// This list keeps all seven (including the five wired by R50
			// slices A/B/C and R53 slice D): ps:label / ps:form-order /
			// ps:emphasis / ps:blocks / ps:compose are still frontend-side
			// facts, so the backend must still never carry them. Dropping them
			// here would only narrow what this negative assertion covers.
			for _, pending := range []string{
				"ps:blocks", "ps:compose", "ps:emphasis", "ps:form-order",
				"ps:interaction", "ps:label", "ps:overlay",
			} {
				if strings.Contains(first["backend.ir.yaml"], "- "+pending) {
					t.Fatalf("backend v2 IR for %s must not declare the frontend-side pending %q", name, pending)
				}
			}
		})
	}
}

// runV2ForGolden compiles one input with the v2 pipeline and returns the IR
// artifacts by name: the two .v2 IRs and the data projection (whose `wire`
// section is DP L4, S3c).
func runV2ForGolden(t *testing.T, inputDir string) map[string]string {
	t.Helper()
	outputDir := t.TempDir()
	if _, err := compile.Run(compile.Options{
		InputDir:  inputDir,
		OutputDir: outputDir,
		Pipeline:  compile.PipelineV2,
	}); err != nil {
		t.Fatalf("v2 compile %s: %v", inputDir, err)
	}
	out := make(map[string]string, 3)
	for _, artifact := range []string{"backend.ir.yaml", "frontend.ir.yaml", "data.projection.yaml"} {
		body, err := os.ReadFile(filepath.Join(outputDir, "ir", artifact))
		if err != nil {
			t.Fatalf("read %s: %v", artifact, err)
		}
		out[artifact] = string(body)
	}
	return out
}
