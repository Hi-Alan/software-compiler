package conformance_test

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/Alan/SoftwareCompiler/internal/compile"
)

// TestPresentationX6V2ReadsPS pins the state of v2's Presentation Spec
// consumption after the R50 slice A wiring — and it has been inverted twice,
// so both directions are recorded here rather than only the live one.
//
//   - Originally it asserted that runV2 consumes no presentation.yaml, so all
//     three v2 artifacts were byte-identical with and without the file.
//   - R12 (L2 wiring) made that FALSE for data.projection.yaml / the backend
//     read shape, so the frontend comparison became "must NOT change" — the
//     basis for the seven `ps:*` frontend pending entries.
//   - R50 slice A wired the label override (ps:label) and the form field order
//     (ps:form-order) into the v2 frontend IR, so the frontend comparison is
//     inverted AGAIN, now to "MUST change". The two pending entries came off
//     on exactly this basis.
//
// 🔴 What this test does NOT assert, and why: it does not assert that x6's
// DP changes with the PS, because for THIS fixture it does not. x6's Customer
// carries name / tier / ssn; its views grant name+tier and ssn is cropped by
// field-security, so the PS-granted union and the input-contract baseline are
// the SAME SET. An earlier draft of this test asserted "the DP must change" and
// went red on the wiring being correct — the assertion was wrong, not the code.
// The measurement that actually distinguishes narrow from wide needs a fixture
// whose views grant a strict subset, which is what TestV2NarrowsToTheDeclaredKeys
// builds. This test pins the x6-specific facts; that one carries the rule.
//
// What this test does assert, all of it load-bearing:
//
//   - frontend.ir.v2.yaml DOES change with the PS. This is the load-bearing
//     half after R50 slice A: the x6 list column `name` is relabelled and the
//     form pages reorder to the view's field order, so a v2 frontend IR that is
//     still PS-blind here means the projection stopped reaching the IR. The
//     five `ps:*` entries that remain on the frontend pending list
//     (compose / emphasis / blocks / interaction / overlay) keep their own
//     carriers absent, so their blind half is pinned where their carriers are.
//
//   - The x6 DP/backend being PS-insensitive IS a property of this fixture, not
//     evidence that v2 ignores the PS. It is asserted so the blindness stays
//     recorded: if someone re-points this fixture at a PS granting a strict
//     subset, the golden has to be re-examined rather than quietly regenned.
//
//   - The v1 halves, unchanged by this batch, so the file keeps stating the
//     whole split rather than only the half that moved.
func TestPresentationX6V2ReadsPS(t *testing.T) {
	inputDir := filepath.Join("..", "..", "conformance", "extensions", "presentation.x6", "input")

	// Stage the fixture twice: once whole, once with presentation.yaml removed.
	// Both staged inputs hold exactly the fixture's regular files and nothing
	// else, so any artifact difference is attributable to the PS and not to a
	// stray file.
	withPS := filepath.Join(t.TempDir(), "with")
	if err := copyDirFiles(inputDir, withPS); err != nil {
		t.Fatalf("stage input with PS: %v", err)
	}
	withoutPS := filepath.Join(t.TempDir(), "without")
	if err := copyDirFiles(inputDir, withoutPS); err != nil {
		t.Fatalf("stage input without PS: %v", err)
	}
	if err := os.Remove(filepath.Join(withoutPS, "presentation.yaml")); err != nil {
		t.Fatalf("remove presentation.yaml: %v", err)
	}

	// The frontend MUST react — this is the load-bearing half after R50 slice A
	// wired the label override (ps:label) and the form field order
	// (ps:form-order) into the v2 frontend IR. The x6 fixture renames the
	// `name` list column (客户名称) and reorders the form fields to [tier, name];
	// both are v2 frontend facts now, so the two artifacts must differ. Stated
	// as an assertion rather than left to the goldens because it is what makes
	// the shrink of the frontend pending list (7 → 5) honest: the two entries
	// came off only because this comparison moved.
	if a, b := runV2Artifact(t, withPS, "frontend.ir.v2.yaml"), runV2Artifact(t, withoutPS, "frontend.ir.v2.yaml"); a == b {
		t.Error("v2 frontend.ir.v2.yaml did NOT change when presentation.yaml was present: the " +
			"X6 frontend projection (label override / form field order) has stopped reaching " +
			"the frontend IR, or was never wired. The ps:label / ps:form-order pending entries " +
			"were removed on the basis that these facts DO reach the IR — restore them rather " +
			"than leaving the pending list claiming a gap that is no longer registered")
	}

	// The x6 BACKEND stays PS-insensitive: nothing in the backend lowering
	// consumes a Presentation Spec, so this artifact must be byte-identical
	// either way. Unchanged by R50 slice A (which touches only the frontend IR
	// and the DP's wire section).
	if a, b := runV2Artifact(t, withPS, "backend.ir.v2.yaml"), runV2Artifact(t, withoutPS, "backend.ir.v2.yaml"); a != b {
		t.Errorf("v2 backend.ir.v2.yaml changed for the x6 fixture when presentation.yaml was present.\n"+
			"Nothing in the backend lowering consumes a Presentation Spec, so this artifact must "+
			"be identical either way. A diff here means a backend capability silently grew a PS "+
			"dependency and the frontend/backend split has to be re-examined.")
	}

	// The x6 DP is NOT byte-identical any more, and the reason is recorded here
	// rather than silenced. Its L2 `entities:` section — the read key sets the
	// original assertion was about — IS still PS-insensitive: this fixture's
	// views grant name+tier and ssn is cropped by field-security, so the
	// PS-granted union equals the input-contract baseline. But its L4 `wire:`
	// section carries each view's `input_fields`, which wire.Wire builds from
	// the frontend form page's Fields (wire.go:286-288). R50 slice A projects
	// the PS form order into those fields BEFORE wire.Wire runs, so the x6 form
	// views' input_fields order now follows the PS ([tier, name] instead of the
	// BIR order [name, tier]). That is the intended propagation: the wire
	// contract must describe the frontend the compiler actually emits, so it has
	// to read the projected page surface. The assertion is therefore split — L2
	// key sets identical, L4 view order moved — rather than demanding the whole
	// file be byte-equal.
	dpWith := decodeDPMap(t, runV2Artifact(t, withPS, "data.projection.yaml"))
	dpWithout := decodeDPMap(t, runV2Artifact(t, withoutPS, "data.projection.yaml"))
	if !reflect.DeepEqual(dpWith["entities"], dpWithout["entities"]) {
		t.Errorf("v2 data.projection.yaml L2 `entities:` section changed for the x6 fixture when "+
			"presentation.yaml was present.\nThis fixture's views grant name+tier and ssn is "+
			"cropped by field-security, so the PS-granted union and the input-contract baseline "+
			"are the same set: the read key sets must be identical either way. Only the L4 "+
			"`wire:` view order is expected to move — a change here means the L2 derivation "+
			"grew a PS form-order dependency it should not have.")
	}
	if reflect.DeepEqual(dpWith["wire"], dpWithout["wire"]) {
		t.Errorf("v2 data.projection.yaml L4 `wire:` section did NOT change for the x6 fixture when "+
			"presentation.yaml was present, but the fixture's form view declares field order "+
			"[tier, name] and wire.Wire reads the projected form fields — so the wire view "+
			"input_fields order should follow it. An unchanged wire section here means "+
			"presentation.ProjectV2 ran after wire.Wire (or not at all).")
	}

	// The v1 halves, unchanged by this batch and asserted so the file keeps
	// stating the whole split. The frontend MUST reflect PS: if this stops
	// holding, x6.frontend_projection has silently stopped asserting PS
	// projection and should be re-examined rather than left in place.
	v1WithPS := runV1Frontend(t, withPS)
	v1WithoutPS := runV1Frontend(t, withoutPS)
	if v1WithPS == v1WithoutPS {
		t.Error("v1 frontend.ir.yaml no longer reflects presentation.yaml: " +
			"x6.frontend_projection has silently stopped asserting PS projection " +
			"and should be re-examined rather than left in place")
	}

	// And v1's BACKEND must NOT reflect PS — the measured basis on which
	// x6.backend_projection moved to a v2 golden in the first place.
	v1BackendWith := runV1Backend(t, withPS)
	v1BackendWithout := runV1Backend(t, withoutPS)
	if v1BackendWith != v1BackendWithout {
		t.Error("v1 backend.ir.yaml now reflects presentation.yaml: " +
			"x6.backend_projection was moved to a v2 golden on the measured basis " +
			"that v1's backend never carried PS, so that basis no longer holds")
	}
}

// TestV2NarrowsToTheDeclaredKeys is the direct assertion that the L2 read
// shape is the union of what the PS views grant, expressed on an input the test
// builds itself so that the views grant DIFFERENT subsets of the entity.
//
// 🔴 Why a purpose-built fixture instead of either PS-bearing input in the tree:
// both of them happen to grant every field their entity carries. examples/crm
// gives Customer [name, phone, level] and its views grant exactly those three;
// the x6 fixture gives Customer [name, tier, ssn] and its views grant name+tier,
// with ssn independently cropped by field-security. So under the narrow rule
// and under the wide baseline these two inputs produce THE SAME KEY SET, and a
// golden comparison against either would pass just as happily against a
// compiler that ignored the PS entirely and returned every field. The existing
// goldens therefore cannot falsify the wiring; this test is what makes it
// falsifiable.
//
// The split is list = {name, tier} vs form = {name}, on an entity carrying
// name / tier / ssn. That shape is chosen for two reasons:
//
//   - `tier` is untrimmed but granted by no form view, so its ABSENCE from
//     get_keys is exactly the sc-mini rule and cannot be explained by the
//     authorization crop (which only silences ssn).
//   - get_keys ≠ list_keys is something DeriveV2 cannot produce at all — it
//     assigns the one slice to both names — so this input fails against the
//     baseline twice over, not once.
//
// ⚠️ The list view is NOT narrowed below the page columns, and that is
// deliberate rather than convenient: the frontend page surface is still
// BIR-driven (the ps:compose / ps:label gaps on the pending list), so a PS that
// granted FEWER keys than the page declares would fail the build in
// wire.listRowFields with "reads key X which the list row does not carry".
// That collision is real and is reported as a gap in R12-l2-wiring.md; dodging
// it here keeps this test pointed at the L2 rule instead of at that separate
// defect. `tier` is granted by the list view for the same reason.
//
// The assertions are on exact key SETS, compared as whole bracketed lists. A
// weaker "contains" or "does not contain" assertion would accept a compiler
// that emitted an arbitrary subset, and R12's lesson is precisely that an
// over-broad assertion fails (or passes) for the wrong reason: the first
// version of R12's lookup test failed on the fallback baseline rather than on
// the rule it meant to test.
func TestV2NarrowsToTheDeclaredKeys(t *testing.T) {
	inputDir := stageNarrowingInput(t)

	// The list view consumes name + tier; the form view consumes only name.
	// `ssn` is consumed by neither and is additionally cropped by
	// field-security — so ssn's absence proves nothing, and `tier`'s absence
	// from get_keys is what carries the assertion.
	const (
		wantList = "[id name tier created_at updated_at]"
		wantGet  = "[id name created_at updated_at]"
	)

	got := readCustomerKeys(t, inputDir)
	if got["list_keys"] != wantList {
		t.Errorf("L2 list_keys: want %s, got %s\n"+
			"the fixture's list view grants name+tier, so the list read shape must be exactly "+
			"that union with the system carry", wantList, got["list_keys"])
	}
	if got["get_keys"] != wantGet {
		t.Errorf("L2 get_keys: want %s, got %s\n"+
			"the fixture's form view consumes only [name], so the entity read shape must be "+
			"exactly that with the system carry. `tier` appearing here means runV2 used the "+
			"input contract's field table (or the list view's grants) instead of the form "+
			"view's", wantGet, got["get_keys"])
	}
	if got["auth_trimmed"] != "[ssn]" {
		t.Errorf("auth_trimmed: want [ssn], got %s — the field-security crop must survive the "+
			"PS derivation unchanged; the trim is the same bridge on both paths and a field "+
			"cropped on one and carried on the other would be a split judgment", got["auth_trimmed"])
	}

	// The negative direction, stated separately because it is the one that
	// matters for not breaking the other half of the rule: remove the PS and
	// the baseline must come back, with both endpoints wide again and equal.
	// sc-mini words it as "an endpoint no view consumes falls back to the full
	// model key set, so an API surface that outlives its screens keeps its
	// shape instead of collapsing". This also pins DeriveV2 as the live no-PS
	// path — if the fallback were deleted rather than kept, this is what says so.
	withoutPS := filepath.Join(t.TempDir(), "without")
	if err := copyDirFiles(inputDir, withoutPS); err != nil {
		t.Fatalf("stage without PS: %v", err)
	}
	if err := os.Remove(filepath.Join(withoutPS, "presentation.yaml")); err != nil {
		t.Fatalf("remove presentation.yaml: %v", err)
	}
	fallback := readCustomerKeys(t, withoutPS)
	for _, k := range []string{"id", "name", "tier", "created_at", "updated_at"} {
		if !strings.Contains(fallback["list_keys"], k) {
			t.Errorf("no-PS fallback lost key %q from list_keys (got %s): the baseline must survive "+
				"as the whole-input fallback when no presentation.yaml is present. Collapsing to the "+
				"PS-derived set here would leave an API surface that serves nothing", k, fallback["list_keys"])
		}
	}
	if !strings.Contains(fallback["get_keys"], "tier") {
		t.Errorf("no-PS fallback get_keys = %s, want the baseline to carry `tier` too: with no "+
			"presentation.yaml both endpoints fall back to DeriveV2's baseline, which assigns one "+
			"slice to both names", fallback["get_keys"])
	}
}

// stageNarrowingInput writes a self-contained input whose two views grant
// different subsets of the entity's fields, and returns its directory.
//
// It is written to a temp dir rather than checked in as a fixture because it
// exists to be a falsifier, not an example: a checked-in fixture would be one
// more golden-shaped artifact, and the whole point is that this case must fail
// if the narrow rule is removed. Keeping it in the test also keeps the
// relationship between the granted subsets and the expected key sets in one
// readable place — the assertion and the input that justifies it.
func stageNarrowingInput(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	// The entity carries three fields. `ssn` is cropped by field-security.
	// `tier` is the field the assertion turns on: untrimmed, granted by the
	// list view but not the form view, so it must be in one read shape and
	// absent from the other.
	write("business.ir.yaml", `version: "0.2"
app:
  name: narrowing
  title: Narrowing
entities:
  - name: Customer
    label: 客户
    fields:
      - { name: name, type: string, required: true, label: 名称 }
      - { name: tier, type: enum, values: [gold, silver], label: 等级 }
      - { name: ssn, type: string, label: 身份证号 }
    patterns:
      - crud
      - name: field-security
        params:
          fields:
            - { field: ssn, readable_by: [finance] }
`)
	// The delta from the x6 fixture: the list view's compose column consumes
	// name only (so `tier` reaches the list shape through a second plain
	// column), while the form view consumes [name] alone. The compose column
	// and the form group are kept so the parts-consumption and
	// group-consumption paths are exercised rather than bypassed.
	write("presentation.yaml", `version: "0.1"
app: narrowing
views:
  - id: customer.list.default
    entity: Customer
    kind: list
    columns:
      - name: identity
        label: 客户
        kind: compose
        parts: [name]
        format: "{name}"
        emphasis: primary
      - name: tier
        label: 等级
  - id: customer.form.default
    entity: Customer
    kind: form
    # "mode: edit" is what puts this form's grants in get_keys at all: only an
    # edit form prefills the entity read (prespec.PrefillsEntity). The test's
    # wantGet assertion already depends on exactly that, so "edit" is the value
    # the fixture was already running under — declared now because a form's
    # mode is mandatory (PRES-001) and silently depending on the absence case
    # would make this the kind of fixture that breaks when the default moves.
    mode: edit
    groups:
      - id: main
        title: 基本信息
        fields: [name]
`)
	return dir
}

// readCustomerKeys compiles inputDir through the v2 pipeline and returns the
// Customer entity's L2 read key sets as compact bracketed strings, so the
// assertion compares whole sets and the failure message reads as the set it
// actually got.
//
// ⚠️ It deliberately does not reuse the v1 DP or the BIR: the point is to read
// what the v2 pipeline emits. It also does not compare against a golden — a
// golden cannot distinguish "narrow because the views granted little" from
// "narrow because the fixture happens to have few fields", which is exactly
// the ambiguity this fixture is built to remove.
func readCustomerKeys(t *testing.T, inputDir string) map[string]string {
	t.Helper()
	outputDir := t.TempDir()
	if _, err := compile.Run(compile.Options{
		InputDir:  inputDir,
		OutputDir: outputDir,
		Pipeline:  compile.PipelineV2,
	}); err != nil {
		t.Fatalf("v2 compile %s: %v", inputDir, err)
	}
	body, err := os.ReadFile(filepath.Join(outputDir, "ir", "data.projection.yaml"))
	if err != nil {
		t.Fatalf("read data.projection.yaml for %s: %v", inputDir, err)
	}
	var doc struct {
		Entities []struct {
			Entity      string   `yaml:"entity"`
			ListKeys    []string `yaml:"list_keys"`
			GetKeys     []string `yaml:"get_keys"`
			AuthTrimmed []string `yaml:"auth_trimmed"`
		} `yaml:"entities"`
	}
	if err := yaml.Unmarshal(body, &doc); err != nil {
		t.Fatalf("parse data.projection.yaml for %s: %v", inputDir, err)
	}
	for _, e := range doc.Entities {
		if e.Entity != "Customer" {
			continue
		}
		return map[string]string{
			"list_keys":    "[" + strings.Join(e.ListKeys, " ") + "]",
			"get_keys":     "[" + strings.Join(e.GetKeys, " ") + "]",
			"auth_trimmed": "[" + strings.Join(e.AuthTrimmed, " ") + "]",
		}
	}
	t.Fatalf("data.projection.yaml for %s carries no Customer entity section", inputDir)
	return nil
}

// copyDirFiles copies every regular file from src into dst. Used instead of a
// recursive copy so the staged input holds exactly the fixture files and
// nothing else — a stray artifact would make the two staged inputs differ for a
// reason unrelated to PS.
func copyDirFiles(src, dst string) error {
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	for _, entry := range entries {
		if !entry.Type().IsRegular() {
			continue
		}
		body, err := os.ReadFile(filepath.Join(src, entry.Name()))
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dst, entry.Name()), body, 0o600); err != nil {
			return err
		}
	}
	return nil
}

func runV2Artifact(t *testing.T, inputDir, artifact string) string {
	t.Helper()
	outputDir := t.TempDir()
	if _, err := compile.Run(compile.Options{
		InputDir:  inputDir,
		OutputDir: outputDir,
		Pipeline:  compile.PipelineV2,
	}); err != nil {
		t.Fatalf("v2 compile %s: %v", inputDir, err)
	}
	body, err := os.ReadFile(filepath.Join(outputDir, "ir", artifact))
	if err != nil {
		t.Fatalf("read v2 %s for %s: %v", artifact, inputDir, err)
	}
	return string(body)
}

// decodeDPMap parses a data.projection.yaml body into its top-level sections
// (entities / views / wire) so a test can compare one section without the
// others — used to split the x6 DP's PS-insensitive L2 key sets from its
// PS-derived L4 wire view order.
func decodeDPMap(t *testing.T, body string) map[string]any {
	t.Helper()
	var doc map[string]any
	if err := yaml.Unmarshal([]byte(body), &doc); err != nil {
		t.Fatalf("parse data.projection.yaml: %v", err)
	}
	return doc
}

func runV1Frontend(t *testing.T, inputDir string) string {
	t.Helper()
	_, frontend, err := compile.LowerOnly(inputDir)
	if err != nil {
		t.Fatalf("v1 lower %s: %v", inputDir, err)
	}
	body, err := yaml.Marshal(frontend)
	if err != nil {
		t.Fatalf("marshal v1 frontend for %s: %v", inputDir, err)
	}
	return string(body)
}

func runV1Backend(t *testing.T, inputDir string) string {
	t.Helper()
	backend, _, err := compile.LowerOnly(inputDir)
	if err != nil {
		t.Fatalf("v1 lower %s: %v", inputDir, err)
	}
	body, err := yaml.Marshal(backend)
	if err != nil {
		t.Fatalf("marshal v1 backend for %s: %v", inputDir, err)
	}
	return string(body)
}