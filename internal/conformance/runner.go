// Package conformance executes the BM Spec reference conformance suite.
package conformance

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/buildinfo"
	"github.com/Alan/SoftwareCompiler/internal/compile"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/pass"
	"gopkg.in/yaml.v3"
)

// Options locates the portable suite and renderer templates.
type Options struct {
	SuiteDir     string
	TemplatesDir string
	Level        int // 0 means the implementation's claimed level
	Extensions   []string
}

// Report summarizes successful executable gates.
//
// The checks split into the three verification tiers of the plan's §9: T0 is
// the target-independent compiler layer (every check recorded before the
// targets.x6 extension runs), T1 the target static layer (`t1.` IDs) and T2
// the behavioral layer (`t2.` IDs). Skipped checks are the ones the targets
// declared but the environment could not actually execute — they are
// reported, with their reason and required flag, because "skipped" must stay
// visible for the S3d gate that requires it to be zero.
//
// NotRun checks are the fourth state (RFC-0032 §5): a manifest deliberately
// switched the layer block off, so the check was never requested. They are
// neither passes nor skips. Keeping them in their own list is what stops a
// `scenarios: false` entry from reading as a clean zero.
type Report struct {
	SpecVersion string
	// RequestedLevel is the level the caller asked the suite to prove.
	RequestedLevel int
	// AchievedLevel is the level this run actually proved. Zero means the run
	// proved none: a T0 skip, a required skip, or a required block that was
	// never requested withholds the claim rather than being rounded up.
	AchievedLevel int
	// PublishedLevel is the level conformance.yaml publishes, zero when the
	// declaration carries none. It is checked against AchievedLevel only when
	// the run is at least as broad as the claim.
	PublishedLevel int
	Checks         []string
	// CapabilityExtensions is what the build declares it supports. It is not
	// evidence that the matching extension suite executed (spec/07 §5.1).
	CapabilityExtensions []string
	// ExtensionSuites lists the suites this run executed.
	ExtensionSuites []string
	// Skipped lists the target-layer checks that did not execute.
	Skipped []SkippedCheck
	// NotRun lists the layer blocks a manifest switched off before the run.
	NotRun []NotRunCheck
}

// RequiredSkipped counts skips that carry required: true.
func (r *Report) RequiredSkipped() int {
	n := 0
	for _, s := range r.Skipped {
		if s.Required {
			n++
		}
	}
	return n
}

// RequiredNotRun counts blocks a required entry switched off.
func (r *Report) RequiredNotRun() int {
	n := 0
	for _, s := range r.NotRun {
		if s.Required {
			n++
		}
	}
	return n
}

// Conformant reports whether the run proves the level it was asked to prove
// and, when it was broad enough to exercise the published claim, whether it
// also supports that claim. Neither equality of two constants nor the
// presence of a declaration substitutes for this: both sides come from the
// run's own records.
func (r *Report) Conformant() bool {
	if r.AchievedLevel == 0 || r.AchievedLevel != r.RequestedLevel {
		return false
	}
	if r.PublishedLevel > 0 && r.RequestedLevel >= r.PublishedLevel && r.AchievedLevel != r.PublishedLevel {
		return false
	}
	return true
}

// finalize derives AchievedLevel from the run's records and refuses the one
// state the spec calls an implementation error rather than an environment gap:
// a T0 check that did not execute. T0 is target independent, so a T0 skip
// means the suite itself could not run its own core checks.
func (r *Report) finalize() error {
	r.AchievedLevel = 0
	if skipped := r.TierSkipped(0); skipped > 0 {
		return confError("t0.skip", fmt.Errorf(
			"%d T0 check(s) were skipped; T0 is target-independent, so a T0 skip is an implementation error, not an environment gap",
			skipped))
	}
	if r.RequiredSkipped() > 0 || r.RequiredNotRun() > 0 {
		return nil
	}
	r.AchievedLevel = r.RequestedLevel
	return nil
}

// TierPassed counts the checks of one verification tier that actually
// executed and passed.
func (r *Report) TierPassed(tier int) int {
	n := 0
	for _, check := range r.Checks {
		if tierOfCheck(check) == tier {
			n++
		}
	}
	return n
}

// TierSkipped counts the skipped checks of one verification tier.
func (r *Report) TierSkipped(tier int) int {
	n := 0
	for _, s := range r.Skipped {
		if tierOfCheck(s.Check) == tier {
			n++
		}
	}
	return n
}

// TierNotRun counts the layer blocks of one verification tier that the
// manifest switched off. NotRun is deliberately counted apart from
// TierPassed and TierSkipped: a block that was never requested is neither a
// pass nor a skip, and RFC-0032 §5 S7 forbids describing it as covered or as
// a clean zero.
func (r *Report) TierNotRun(tier int) int {
	n := 0
	for _, s := range r.NotRun {
		if tierOfCheck(s.Check) == tier {
			n++
		}
	}
	return n
}

// tierOfCheck classifies a check ID into its verification tier. The T0 layer
// is the default: every check the pre-target layers record is target
// independent by construction.
func tierOfCheck(check string) int {
	switch {
	case strings.HasPrefix(check, "t1."):
		return 1
	case strings.HasPrefix(check, "t2."):
		return 2
	default:
		return 0
	}
}

// Run executes cumulative Level 1..N positive, negative, golden, and
// determinism gates.
func Run(opts Options) (*Report, error) {
	if opts.SuiteDir == "" {
		opts.SuiteDir = "conformance"
	}
	if opts.TemplatesDir == "" {
		opts.TemplatesDir = "templates"
	}
	if opts.Level == 0 {
		opts.Level = buildinfo.DefaultRequestedLevel
	}
	if opts.Level != 1 && opts.Level != 2 {
		return nil, fmt.Errorf("conformance level must be 1 or 2")
	}
	declaration := buildinfo.CurrentDeclaration()
	report := &Report{
		SpecVersion:          buildinfo.SpecVersion,
		RequestedLevel:       opts.Level,
		CapabilityExtensions: append([]string(nil), declaration.Conformance.Extensions...),
	}
	requestedExtensions := map[string]bool{}
	for _, extension := range opts.Extensions {
		if !KnownExtension(extension) {
			return report, fmt.Errorf("unknown conformance extension %q", extension)
		}
		if requestedExtensions[extension] {
			return report, fmt.Errorf("duplicate conformance extension %q", extension)
		}
		requestedExtensions[extension] = true
		report.ExtensionSuites = append(report.ExtensionSuites, extension)
	}
	recordPass := func(name string) {
		report.Checks = append(report.Checks, name)
	}

	declarationPath := filepath.Join(filepath.Dir(filepath.Clean(opts.SuiteDir)), "conformance.yaml")
	publishedLevel, err := compareDeclaration(declarationPath)
	if err != nil {
		return report, confError("declaration", err)
	}
	report.PublishedLevel = publishedLevel
	recordPass("declaration")

	levelRoot := filepath.Join(opts.SuiteDir, "level-1")
	positiveRoot := filepath.Join(levelRoot, "quote-to-cash")
	inputDir := filepath.Join(positiveRoot, "input")
	expectedDir := filepath.Join(positiveRoot, "expected")

	normalized, err := compile.Normalize(inputDir)
	if err != nil {
		return report, confError("positive.normalize", err)
	}
	if err := compareYAMLFile(filepath.Join(expectedDir, "business.ir.normalized.yaml"), normalized.Business); err != nil {
		return report, confError("positive.normalize", err)
	}
	recordPass("positive.normalize")
	beforeSecondNormalize, err := yaml.Marshal(normalized.Business)
	if err != nil {
		return report, confError("positive.normalize_idempotence", err)
	}
	if err := pass.NormalizePass(normalized.Business); err != nil {
		return report, confError("positive.normalize_idempotence", err)
	}
	afterSecondNormalize, err := yaml.Marshal(normalized.Business)
	if err != nil {
		return report, confError("positive.normalize_idempotence", err)
	}
	if !bytes.Equal(beforeSecondNormalize, afterSecondNormalize) {
		return report, confError("positive.normalize_idempotence",
			fmt.Errorf("second Normalize changed the document"))
	}
	recordPass("positive.normalize_idempotence")

	checked, err := compile.Check(inputDir)
	if err != nil {
		return report, confError("positive.expand", err)
	}
	if err := compareYAMLFile(filepath.Join(expectedDir, "capability.ir.yaml"), checked.Capability); err != nil {
		return report, confError("positive.expand", err)
	}
	recordPass("positive.expand")

	// v2 gate for `positive.backend_projection` / `positive.frontend_projection`.
	// Replaces the v1 `compile.LowerOnly` + expected/backend.ir.yaml pair; the
	// check IDs below are unchanged, so the conformance count does not move.
	//
	// Scope note, not a weakening: the v1 goldens carried a per-element
	// `source:` traceability block (198 occurrences measured in the level-1
	// backend golden) and the v2 IRs are deliberately spelling-free, so that
	// half has no v2 equivalent to assert. The byte golden + determinism
	// check below replaces everything else the v1 comparison covered.
	sample, err := runV2Sample(inputDir, v2GoldenDir(opts, v2GoldenLevel1QuoteToCash))
	if err != nil {
		return report, confError("positive.projection", err)
	}
	// The data projection (DP L2/L3/L4) is part of the same v2 lowering and
	// is compared here rather than under a new check ID: adding a recordPass
	// would move the conformance count, which downstream reads as a
	// regression. It is attributed to the backend check because the DP's wire
	// section is cross-checked against the backend route face.
	if err := sample.compare("backend.ir.yaml", "data.projection.yaml"); err != nil {
		return report, confError("positive.backend_projection", err)
	}
	recordPass("positive.backend_projection")
	if err := sample.compare("frontend.ir.yaml"); err != nil {
		return report, confError("positive.frontend_projection", err)
	}
	recordPass("positive.frontend_projection")

	if err := compareDiagnosticsFile(
		filepath.Join(expectedDir, "diagnostics.json"),
		checked.Diagnostics,
	); err != nil {
		return report, confError("positive.diagnostics", err)
	}
	recordPass("positive.diagnostics")

	if err := runDiagnosticCases(filepath.Join(levelRoot, "negative"), true, opts.TemplatesDir, recordPass); err != nil {
		return report, err
	}
	if err := runInvalidInputNoPublish(
		filepath.Join(levelRoot, "negative", "invalid-kernel", "input"),
		opts.TemplatesDir,
	); err != nil {
		return report, confError("negative.no_publish", err)
	}
	recordPass("negative.no_publish")
	if err := runDiagnosticCases(filepath.Join(levelRoot, "warnings"), false, opts.TemplatesDir, recordPass); err != nil {
		return report, err
	}

	if err := runDeterminism(inputDir, opts.TemplatesDir); err != nil {
		return report, confError("positive.determinism", err)
	}
	recordPass("positive.determinism")
	if opts.Level >= 2 {
		if err := runLevel2(opts, recordPass); err != nil {
			return report, err
		}
	}
	if requestedExtensions["presentation.x6"] {
		if err := runPresentationX6(opts, recordPass); err != nil {
			return report, err
		}
	}
	if requestedExtensions["wire.x6"] {
		if err := runWireX6(opts, recordPass); err != nil {
			return report, err
		}
	}
	if requestedExtensions["interact.x6"] {
		if err := runInteractX6(opts, recordPass); err != nil {
			return report, err
		}
	}
	if requestedExtensions["layout.x6"] {
		if err := runLayoutX6(opts, recordPass); err != nil {
			return report, err
		}
	}
	if requestedExtensions["targets.x6"] {
		recordSkip := func(s SkippedCheck) {
			report.Skipped = append(report.Skipped, s)
		}
		recordNotRun := func(s NotRunCheck) {
			report.NotRun = append(report.NotRun, s)
		}
		if err := runTargetsLayer(opts, recordPass, recordSkip, recordNotRun); err != nil {
			return report, err
		}
	}
	if requestedExtensions["reporting.x6"] {
		if err := runReportingX6(opts, recordPass); err != nil {
			return report, err
		}
	}
	if requestedExtensions["service.x6"] {
		if err := runServiceX6(opts, recordPass); err != nil {
			return report, err
		}
	}
	if requestedExtensions["analytics.x6"] {
		// S7a-1. A separate runner, not RunNegativePatchCases: compile.Run does
		// not read analysis.yaml, so the shared runner cannot reach the analysis
		// track. Changing that runner's behaviour would move the reporting /
		// service / wire / actions / presentation baselines, which this batch
		// could not attribute.
		root := filepath.Join(opts.SuiteDir, "extensions", "analytics.x6")
		if err := RunAnalyticsNegativeCases(
			filepath.Join(root, "manifest.yaml"),
			opts.TemplatesDir,
			"analytics.x6.negative_patch",
			recordPass,
		); err != nil {
			return report, err
		}
		// S7a-2. The artifact half: the negative cases assert that a bad
		// declaration is refused, which is blind by construction to a lowering
		// that compiles every query correctly and renders the wrong statement.
		// These compare the emitted SQL and manifest byte for byte against
		// checked-in goldens, one recorded check per artifact.
		if err := RunAnalyticsArtifactCases(
			filepath.Join(root, "manifest.yaml"),
			opts.TemplatesDir,
			"analytics.x6.artifact",
			recordPass,
		); err != nil {
			return report, err
		}
	}
	if requestedExtensions["actions.x6"] {
		recordSkip := func(s SkippedCheck) {
			report.Skipped = append(report.Skipped, s)
		}
		if err := runActionsX6(opts, recordPass, recordSkip); err != nil {
			return report, err
		}
	}
	if err := report.finalize(); err != nil {
		return report, err
	}
	return report, nil
}

func runLevel2(opts Options, recordPass func(string)) error {
	root := filepath.Join(opts.SuiteDir, "level-2", "quote-to-cash")
	inputDir := filepath.Join(root, "input")
	expectedDir := filepath.Join(root, "expected")

	normalized, err := compile.Normalize(inputDir)
	if err != nil {
		return confError("level2.normalize", err)
	}
	if err := compareYAMLFile(filepath.Join(expectedDir, "business.ir.normalized.yaml"), normalized.Business); err != nil {
		return confError("level2.normalize", err)
	}
	recordPass("level2.normalize")

	checked, err := compile.Check(inputDir)
	if err != nil {
		return confError("level2.expand", err)
	}
	if err := compareYAMLFile(filepath.Join(expectedDir, "capability.ir.yaml"), checked.Capability); err != nil {
		return confError("level2.expand", err)
	}
	recordPass("level2.expand")

	// v2 gate for `level2.backend_projection` / `level2.frontend_projection`.
	// Replaces the v1 `compile.LowerOnly` call; check IDs unchanged.
	//
	// The golden here is `quote-to-cash`, NOT the `conformance-level1-` one:
	// this sample is the 196-line level-2 document, and it is byte-identical
	// to `examples/quote-to-cash/business.ir.yaml` (verified by `diff`), which
	// is where that golden was built. See v2GoldenLevel2QuoteToCash.
	level2Sample, err := runV2Sample(inputDir, v2GoldenDir(opts, v2GoldenLevel2QuoteToCash))
	if err != nil {
		return confError("level2.projection", err)
	}
	if err := level2Sample.compare("backend.ir.yaml", "data.projection.yaml"); err != nil {
		return confError("level2.backend_projection", err)
	}
	recordPass("level2.backend_projection")
	if err := level2Sample.compare("frontend.ir.yaml"); err != nil {
		return confError("level2.frontend_projection", err)
	}
	recordPass("level2.frontend_projection")
	if err := compareDiagnosticsFile(filepath.Join(expectedDir, "diagnostics.json"), checked.Diagnostics); err != nil {
		return confError("level2.diagnostics", err)
	}
	recordPass("level2.diagnostics")

	negativeRoot := filepath.Join(opts.SuiteDir, "level-2", "negative")
	if err := runDiagnosticCases(negativeRoot, true, opts.TemplatesDir, recordPass); err != nil {
		return err
	}
	if err := runInvalidInputNoPublish(
		filepath.Join(negativeRoot, "invalid-expression", "input"),
		opts.TemplatesDir,
	); err != nil {
		return confError("level2.negative.no_publish", err)
	}
	recordPass("level2.negative.no_publish")
	if err := runDeterminism(inputDir, opts.TemplatesDir); err != nil {
		return confError("level2.determinism", err)
	}
	recordPass("level2.determinism")

	if err := runEndpointIdentityKeyGolden(opts, recordPass); err != nil {
		return err
	}
	if err := runLifecycleGolden(opts, recordPass); err != nil {
		return err
	}
	if err := runUnitConversionGolden(opts, recordPass); err != nil {
		return err
	}
	if err := runProcurementGolden(opts, recordPass); err != nil {
		return err
	}

	return nil
}

// runProcurementGolden pins the RFC-0015 field type system to a golden, and it
// is the only runner that does so for `address`.
//
// `address` expands into six physical satellites (`address_line1`, `address_line2`,
// `address_city`, `address_region`, `address_country`, `address_postal_code`, with
// `required` inherited by `line1` alone). Every other checked-in golden comes from
// an input whose entities declare no `address` field, so before this case was wired
// `conformance/level-2/procurement/expected/` was the only artifact in the repository
// pinning that expansion, and nothing executed it. `decimal`, `money` and `quantity`
// are covered elsewhere (`unit-conversion`, `lifecycle`, three negative cases);
// `address` had no other home.
//
// It asserts the v2 backend / frontend / data-projection goldens because all four
// entities' patterns lower cleanly under v2, so those goldens encode real lowering
// rather than a known gap.
//
// History, kept because it explains the file's shape: this directory existed from
// the start but was never referenced by any runner path, so its golden froze at
// 2026-09-02 while `search_fields` entered the compiler on 2026-09-10 (775b4db).
// Never being compared is why it never went red and never got refreshed. Wiring it
// required adding only the 27 `search_fields` lines the three goldens were missing —
// zero deletions, zero modifications — after verifying against `internal/pattern/crud.go`
// that the compiler's output was the correct side of the diff. See
// docs/planning/integrate-sc-mini/reports/dead-fixture-wiring.md.
func runProcurementGolden(opts Options, recordPass func(string)) error {
	root := filepath.Join(opts.SuiteDir, "level-2", "procurement")
	inputDir := filepath.Join(root, "input")
	expectedDir := filepath.Join(root, "expected")

	normalized, err := compile.Normalize(inputDir)
	if err != nil {
		return confError("level2.procurement", err)
	}
	if err := compareYAMLFile(
		filepath.Join(expectedDir, "business.ir.normalized.yaml"), normalized.Business,
	); err != nil {
		return confError("level2.procurement", err)
	}

	checked, err := compile.Check(inputDir)
	if err != nil {
		return confError("level2.procurement", err)
	}
	if len(checked.Diagnostics) != 0 {
		return confError("level2.procurement",
			fmt.Errorf("expected no diagnostics, got %d", len(checked.Diagnostics)))
	}
	if err := compareYAMLFile(filepath.Join(expectedDir, "capability.ir.yaml"), checked.Capability); err != nil {
		return confError("level2.procurement", err)
	}

	// v2 gate for `level2.procurement`. Replaces the v1 `compile.LowerOnly`
	// call; the check ID is unchanged. The `procurement` v2 golden predates
	// this cutover (it was built from `examples/procurement` by
	// internal/compile/v2_ir_test.go) and applies here because
	// `conformance/level-2/procurement/input/business.ir.yaml` is
	// byte-identical to `examples/procurement/business.ir.yaml` (verified by
	// `diff`).
	//
	// What this case exists to pin is unchanged: the `address` field's
	// expansion into six physical satellites. Under v2 that reaches the
	// backend IR's field list, which the byte golden covers.
	procurementSample, err := runV2Sample(inputDir, v2GoldenDir(opts, v2GoldenProcurement))
	if err != nil {
		return confError("level2.procurement", err)
	}
	if err := procurementSample.compare(v2Artifacts...); err != nil {
		return confError("level2.procurement", err)
	}
	if err := compareDiagnosticsFile(
		filepath.Join(expectedDir, "diagnostics.json"), checked.Diagnostics,
	); err != nil {
		return confError("level2.procurement", err)
	}

	recordPass("level2.procurement")
	return nil
}

// runUnitConversionGolden pins the RFC-0017 BIR 0.4 lowering: once `units` /
// `currencies` resolve, money and quantity lower to `bigint` and their scale
// comes from the table rather than the BIR 0.3 constant default of 2.
//
// The scale column is what makes this input worth its own case. A single
// 2-digit currency would render identically whether the compiler read
// `currencies[CNY].scale` or kept the hardcoded default, so the input carries
// 0-, 2- and 3-digit currencies plus two integer units: any implementation that
// ignores the table produces different bytes and fails. `decimal` is present as
// the negative counterpart — RFC-0017 §4.4.4 leaves it untouched, so a golden
// that pinned it as bigint would encode a regression as expected behavior.
//
// The table itself reaches the artifact only as validated input echoed back in
// business.ir.normalized.yaml. What it cannot do is prove a conversion: the
// compiler emits no conversion expression, so `to_base` has no execution point
// (RFC-0017 batch 2 report, B8). Asserting a converted value here would encode
// a capability the compiler does not have.
func runUnitConversionGolden(opts Options, recordPass func(string)) error {
	root := filepath.Join(opts.SuiteDir, "level-2", "unit-conversion")
	inputDir := filepath.Join(root, "input")
	expectedDir := filepath.Join(root, "expected")

	normalized, err := compile.Normalize(inputDir)
	if err != nil {
		return confError("level2.unit_conversion", err)
	}
	if err := compareYAMLFile(
		filepath.Join(expectedDir, "business.ir.normalized.yaml"), normalized.Business,
	); err != nil {
		return confError("level2.unit_conversion", err)
	}

	checked, err := compile.Check(inputDir)
	if err != nil {
		return confError("level2.unit_conversion", err)
	}
	if len(checked.Diagnostics) != 0 {
		return confError("level2.unit_conversion",
			fmt.Errorf("expected no diagnostics, got %d", len(checked.Diagnostics)))
	}
	if err := compareYAMLFile(filepath.Join(expectedDir, "capability.ir.yaml"), checked.Capability); err != nil {
		return confError("level2.unit_conversion", err)
	}

	// v2 gate for `level2.unit_conversion`. Replaces the v1 `compile.LowerOnly`
	// call; the check ID is unchanged.
	//
	// The scale column is what the byte golden pins here: the input carries
	// 0-, 2- and 3-digit currencies plus two integer units, so a lowering
	// that ignored the unit/currency table would produce different bytes in
	// backend.ir.yaml (tir.Field.Numeric / .StorageType) and fail. The
	// structural restatement of that fact lives in
	// v2_conformance_golden_test.go's TestV2UnitConversionSample.
	unitSample, err := runV2Sample(inputDir, v2GoldenDir(opts, v2GoldenUnitConversion))
	if err != nil {
		return confError("level2.unit_conversion", err)
	}
	if err := unitSample.compare(v2Artifacts...); err != nil {
		return confError("level2.unit_conversion", err)
	}
	if err := compareDiagnosticsFile(
		filepath.Join(expectedDir, "diagnostics.json"), checked.Diagnostics,
	); err != nil {
		return confError("level2.unit_conversion", err)
	}

	recordPass("level2.unit_conversion")
	return nil
}

// runLifecycleGolden pins L2-LIFE-001 (lifecycle validation and projection)
// to a golden. `level-2/quote-to-cash` carries a lifecycle inside a five-state
// chain that also exercises master-detail, ownership and rbac, so a regression
// in the lifecycle expander alone is indistinguishable from a regression in any
// of them. This case isolates the pattern on its own and adds three shapes the
// quote-to-cash chain does not contain: multiple terminal states, two distinct
// actions sharing one (from, to) pair, and one action reachable from several
// source states (each split into its own transition so `(from, action)` stays
// unique per spec/level-2-profile.md).
//
// Unlike runEndpointIdentityKeyGolden this asserts the full chain: the
// lifecycle input's patterns are all registered in the Laravel overlay
// registry and its backend/frontend goldens encode real behavior rather than
// a known gap.
func runLifecycleGolden(opts Options, recordPass func(string)) error {
	root := filepath.Join(opts.SuiteDir, "level-2", "lifecycle")
	inputDir := filepath.Join(root, "input")
	expectedDir := filepath.Join(root, "expected")

	normalized, err := compile.Normalize(inputDir)
	if err != nil {
		return confError("level2.lifecycle", err)
	}
	if err := compareYAMLFile(
		filepath.Join(expectedDir, "business.ir.normalized.yaml"), normalized.Business,
	); err != nil {
		return confError("level2.lifecycle", err)
	}

	checked, err := compile.Check(inputDir)
	if err != nil {
		return confError("level2.lifecycle", err)
	}
	if len(checked.Diagnostics) != 0 {
		return confError("level2.lifecycle",
			fmt.Errorf("expected no diagnostics, got %d", len(checked.Diagnostics)))
	}
	if err := compareYAMLFile(filepath.Join(expectedDir, "capability.ir.yaml"), checked.Capability); err != nil {
		return confError("level2.lifecycle", err)
	}

	// v2 gate for `level2.lifecycle`. Replaces the v1 `compile.LowerOnly`
	// call; the check ID is unchanged.
	//
	// The byte golden covers the full chain (backend.ir.yaml carries
	// tir.Transition under Backend.Transitions plus the terminal_state_deny
	// guard on the endpoint; frontend.ir.yaml carries Page.Lifecycle). The
	// structural restatement of the three isolating shapes — multiple terminal
	// states, two actions on one (from, to) pair, one action from several
	// sources — is in v2_conformance_golden_test.go's TestV2LifecycleSample,
	// because a positional golden comparison alone cannot tell "the expander
	// dropped a transition" from "the expander dropped it and the golden was
	// regenerated".
	lifecycleSample, err := runV2Sample(inputDir, v2GoldenDir(opts, v2GoldenLifecycle))
	if err != nil {
		return confError("level2.lifecycle", err)
	}
	if err := lifecycleSample.compare(v2Artifacts...); err != nil {
		return confError("level2.lifecycle", err)
	}
	if err := compareDiagnosticsFile(
		filepath.Join(expectedDir, "diagnostics.json"), checked.Diagnostics,
	); err != nil {
		return confError("level2.lifecycle", err)
	}

	recordPass("level2.lifecycle")
	return nil
}

// runEndpointIdentityKeyGolden pins the Endpoint identity key to
// (resource, path) per RFC-0016 §3.2. Every checked-in golden to date comes
// from a single `crud` pattern, so the key change is the identity transform
// on them and they cannot detect a regression. This case declares `crud +
// search`, whose three endpoints share one `resource` and differ only in
// `path`, so it fails loudly if the key ever reverts to `resource` alone.
//
// It asserts CapIR only. That is now a scope choice, not a known gap: impl-44
// registered the six search verbs in all three backend registries and the
// Laravel/gin backends render this input, but the case owns no
// backend/frontend golden. Adding them would be a separate batch (the
// saved-view verbs are 501 until their table is declared).
func runEndpointIdentityKeyGolden(opts Options, recordPass func(string)) error {
	root := filepath.Join(opts.SuiteDir, "level-2", "crud-search")
	inputDir := filepath.Join(root, "input")
	expectedDir := filepath.Join(root, "expected")

	checked, err := compile.Check(inputDir)
	if err != nil {
		return confError("level2.endpoint_identity_key", err)
	}
	if len(checked.Diagnostics) != 0 {
		return confError("level2.endpoint_identity_key",
			fmt.Errorf("expected no diagnostics, got %d", len(checked.Diagnostics)))
	}
	if err := compareYAMLFile(filepath.Join(expectedDir, "capability.ir.yaml"), checked.Capability); err != nil {
		return confError("level2.endpoint_identity_key", err)
	}
	recordPass("level2.endpoint_identity_key")
	return nil
}

// runWireX6 exercises the wire.x6 extension (S3c): the DP L4 wire contract's
// negative cases. The v2 pipeline composes the wire contract and cross-checks
// it against the backend route face; the manifest's negative_patch cases
// diverge one declaration and expect WIRE-001.
func runWireX6(opts Options, recordPass func(string)) error {
	root := filepath.Join(opts.SuiteDir, "extensions", "wire.x6")
	return RunNegativePatchCases(
		filepath.Join(root, "manifest.yaml"),
		opts.TemplatesDir,
		"wire.x6.negative_patch",
		recordPass,
	)
}

// runInteractX6 exercises the interact.x6 extension (S6a batch 1): the
// cross-slot relations' three classes and the advisory channel's restrictions
// (theory/INTERACTION.md §2.3). The base sample compiles clean; each manifest
// case diverges exactly one declaration from it.
//
// The negative cases assert that a bad declaration is REFUSED. The positive case
// asserts the opposite property — that an accepted advisory reaches the frontend
// and no backend artifact — because a suite of refusals alone cannot tell an
// advisory channel from one that drops every advisory on the floor.
//
// WIRED (S6a batch-1 closeout, 2026-10-16): the positive runner now runs, so
// `t0.advisory_is_frontend_only` executes alongside the ten negative cases.
// Wiring it required fixing the base sample first: Order's rule-bound binding
// named `total_is_consistent` (`total >= amount`), a field-vs-field ordering, so
// the base itself raised PRES-048 and the manifest's "base compiles clean /
// diverges exactly one declaration from a legal input" premise was false. No
// decimal-vs-literal rule can replace it — `decimal` is typed `int` at the BIR
// layer but `string` at the Expand layer — so the constraint now ranges over the
// entity's string-typed fields, the base compiles clean, and the positive case
// passes. See reports/S6a-B1.md §8.1 and reports/S6a-B1-closeout.md.
func runInteractX6(opts Options, recordPass func(string)) error {
	root := filepath.Join(opts.SuiteDir, "extensions", "interact.x6")
	if err := RunNegativePatchCases(
		filepath.Join(root, "manifest.yaml"),
		opts.TemplatesDir,
		"interact.x6.negative_patch",
		recordPass,
	); err != nil {
		return err
	}
	return RunPositivePatchCases(
		filepath.Join(root, "manifest.yaml"),
		opts.TemplatesDir,
		"interact.x6.positive_patch",
		recordPass,
	)
}

// runReportingX6 exercises the reporting.x6 extension (S4-B): the RFC-0018
// reporting pattern's diagnostic closed set. The v2 pipeline compiles the
// base sample clean; each manifest negative_patch case diverges one reporting
// declaration and expects the pattern layer to reject the compile with the
// pinned PAT-RPT code (or EXPR-PROJ-001 for the expression metric gate).
func runReportingX6(opts Options, recordPass func(string)) error {
	root := filepath.Join(opts.SuiteDir, "extensions", "reporting.x6")
	if err := RunNegativePatchCases(
		filepath.Join(root, "manifest.yaml"),
		opts.TemplatesDir,
		"reporting.x6.negative_patch",
		recordPass,
	); err != nil {
		return err
	}
	// The positive half (S7c follow-up). The negative half asserts the
	// pattern's diagnostics; these assert the artifact the compile emitted,
	// which is the only place the JOIN-shape defect is visible at all.
	return RunPositivePatchCases(
		filepath.Join(root, "manifest.yaml"),
		opts.TemplatesDir,
		"reporting.x6.positive_patch",
		recordPass,
	)
}

// runServiceX6 exercises the service.x6 extension (S5-B): the RFC-0019
// declared-service registry and export projection's diagnostic closed set.
// The v2 pipeline compiles the base sample clean; each manifest case diverges
// one declaration and expects the pinned CAP code (CAP-011..017, CAP-019,
// CAP-020/021; CAP-022 raised at the lowering, where the reporting ranges
// live; CAP-015/016 at the pattern layer). CAP-018 stays with S5b.
func runServiceX6(opts Options, recordPass func(string)) error {
	root := filepath.Join(opts.SuiteDir, "extensions", "service.x6")
	if err := RunNegativePatchCases(
		filepath.Join(root, "manifest.yaml"),
		opts.TemplatesDir,
		"service.x6.negative_patch",
		recordPass,
	); err != nil {
		return err
	}
	// The positive half. svc.000_base_compiles was declared here from the
	// start but never executed — this runner only ever called the negative
	// one, so the manifest's only positive_patch entry was dead. Wiring it
	// is not enough by itself either: it also asserts CAP-015/016 never
	// fire, and those two are raised by the v2 export-projection lowering,
	// which a v1 compile cannot reach. The positive runner now honours the
	// case's `pipeline: v2`, so the entry is reachable and live at last.
	return RunPositivePatchCases(
		filepath.Join(root, "manifest.yaml"),
		opts.TemplatesDir,
		"service.x6.positive_patch",
		recordPass,
	)
}

// runPresentationX6 exercises the independent presentation.x6 extension.
func runPresentationX6(opts Options, recordPass func(string)) error {
	root := filepath.Join(opts.SuiteDir, "extensions", "presentation.x6")
	inputDir := filepath.Join(root, "input")
	expectedDir := filepath.Join(root, "expected")

	normalized, err := compile.Normalize(inputDir)
	if err != nil {
		return confError("x6.normalize", err)
	}
	if err := compareYAMLFile(filepath.Join(expectedDir, "business.ir.normalized.yaml"), normalized.Business); err != nil {
		return confError("x6.normalize", err)
	}
	recordPass("x6.normalize")

	checked, err := compile.Check(inputDir)
	if err != nil {
		return confError("x6.expand", err)
	}
	if err := compareYAMLFile(filepath.Join(expectedDir, "capability.ir.yaml"), checked.Capability); err != nil {
		return confError("x6.expand", err)
	}
	recordPass("x6.expand")

	// ⚠️ x6 splits across two pipelines on purpose; the split is measured, not
	// stylistic. Compiling this input with and WITHOUT presentation.yaml and
	// diffing the v1 products gives:
	//
	//	with PS:    expected/backend.ir.yaml
	//	without PS: identical, byte for byte  => the backend IR is PS-independent
	//	with PS:    expected/frontend.ir.yaml
	//	without PS: DIFFERS (compose column, label/emphasis overrides,
	//	            form order, blocks all disappear) => PS-dependent
	//
	// So `x6.backend_projection` moves to a v2 golden with NO coverage loss:
	// whatever PS said, v1 never reflected it in the backend IR. The v2
	// golden re-pins the same fact on the v2 carrier, and it still pins the
	// thing this fixture exists to prove — that field-security's readable_by
	// crop reaches the generated API shape (`auth_trimmed: [ssn]` under the
	// entity read_shape, `ssn` absent from list_keys/get_keys). See gap.md
	// GAP-011 for the L2 read-shape semantics this switch does NOT settle.
	backendSample, err := runV2Sample(inputDir, v2GoldenDir(opts, v2GoldenPresentationX6))
	if err != nil {
		return confError("x6.backend_projection", err)
	}
	if err := backendSample.compare("backend.ir.yaml"); err != nil {
		return confError("x6.backend_projection", err)
	}
	recordPass("x6.backend_projection")

	// GAP-011 closed (2026-10-14): frontend projection now compared on the
	// v2 golden, not v1's compile.LowerOnly output. The v2 golden re-pins the
	// same PS-dependent facts (compose column, label/emphasis overrides,
	// PS-declared form order, form blocks); only v1's per-element `source:`
	// provenance axis is dropped (zero semantic-loss, measured in
	// reports/R58-a-gap014-gap011.md §4). Historical note: this assertion was
	// on v1 only because tir lacked carriers pre-R53; R50/R53 closed that.
	if err := backendSample.compare("frontend.ir.yaml"); err != nil {
		return confError("x6.frontend_projection", err)
	}
	recordPass("x6.frontend_projection")

	// 🔴 `x6.data_projection` is where the v1/v2 split is a genuine SEMANTIC
	// fork, not a carrier gap, so the v2 golden is compared here with the
	// fork stated in the golden's own favour rather than papered over:
	//
	//	v1 (expected/data.projection.yaml), L2 = [name, tier]
	//	    = the UNION OF WHAT THE PS VIEWS GRANT — narrow, and derived from
	//	      presentation.yaml (internal/projection/entities.go:220-223 says so
	//	      explicitly: L2 derives from L1 "otherwise the answer changes from
	//	      'what the page wants' to 'what the API returns'")
	//	v2 (v2ir/conformance-presentation-x6/data.projection.yaml), L2 =
	//	    [id, name, tier, created_at, updated_at]
	//	    = the INPUT CONTRACT BASELINE — wide, and independent of PS, because
	//	      projection.DeriveV2 (internal/projection/baseline.go:42) has no PS
	//	      to grant from
	//
	// ⛔ These two MUST NOT be compared against each other, and this golden is
	// NOT a claim that v2 reproduces v1's DP. It pins what v2 actually emits:
	// the baseline L2 shape, `auth_trimmed: [ssn]` (the field-security crop
	// the fixture exists to prove), and `views: []` — v2 emits an empty views
	// section precisely BECAUSE it consumes no PS, so an empty `views:` here is
	// the proof of the fork, not an omission in the golden.
	//
	// What is LOST, and registered as GAP-012: the v1 assertion proved that a
	// PS view's granted set reaches L2. Under v2 there is no such proof
	// available at all, because the mapping does not exist yet. Closing that
	// needs S6a + a PS→v2 projection wiring, not a conformance edit.
	if err := backendSample.compare("data.projection.yaml"); err != nil {
		return confError("x6.data_projection", err)
	}
	recordPass("x6.data_projection")

	if err := compareDiagnosticsFile(filepath.Join(expectedDir, "diagnostics.json"), checked.Diagnostics); err != nil {
		return confError("x6.diagnostics", err)
	}
	recordPass("x6.diagnostics")

	if err := runDeterminism(inputDir, opts.TemplatesDir); err != nil {
		return confError("x6.determinism", err)
	}
	recordPass("x6.determinism")
	if err := runPresentationNegativeCases(root, inputDir, opts.TemplatesDir, recordPass); err != nil {
		return err
	}
	// Manifest-declared negative cases: base sample plus structural patches.
	// These replace nothing; the fixture-directory cases above stay.
	if err := RunNegativePatchCases(
		filepath.Join(root, "manifest.yaml"),
		opts.TemplatesDir,
		"x6.negative_patch",
		recordPass,
	); err != nil {
		return err
	}
	// Manifest-declared positive cases: the compiles that must succeed with a
	// declared response shape. Kept separate from the negative runner because
	// their assertions are opposites — a case that must not compile versus a case
	// that must, with the artifact compared rather than the exit status.
	if err := RunPositivePatchCases(
		filepath.Join(root, "manifest.yaml"),
		opts.TemplatesDir,
		"x6.positive_patch",
		recordPass,
	); err != nil {
		return err
	}
	return nil
}

// runPresentationNegativeCases runs the ten presentation-spec negative
// fixtures: each must FAIL with the named PRES-* code and must not publish.
//
// 🔴 As of R59-a these ten cases run on the v2 entry point (compile.Run with
// PipelineV2, see the driver below) instead of the v1 LowerOnly. The table
// below is the R57 measurement that motivated the switch; the three rows whose
// "v2 exit / code" read "0 / none" are exactly the cases R59-a closes:
//
//	case                 v1 exit / code   v2 exit / code   v2 publishes
//	unknown-field        1 / PRES-001     0 / none         yes (101 files)
//	duplicate-view       1 / PRES-001     0 / none         yes
//	wrong-app            1 / PRES-003     0 / none         yes
//	wrong-entity         1 / PRES-002     0 / none         yes
//	wrong-bir-field      1 / PRES-002     0 / none         yes
//	invalid-emphasis      1 / PRES-001     0 / none         yes
//	format-parts-mismatch 1 / PRES-001    0 / none         yes
//	restricted-field     1 / PRES-PROJ-001 0 / none        yes
//	duplicate-group-field 1 / PRES-001    0 / none         yes
//	groups-fields-mismatch 1 / PRES-001   0 / none         yes
//
// All ten codes originate in PS loading / structure validation / symbol
// validation (prespec KnownFields + validateStructure + ProjectV2) and, for
// restricted-field, ProjectV2's field check. None comes from the render stage.
//
// The earlier premise — "v2 is silent because runV2 never opens
// presentation.yaml" — was empirically overturned by R57:
// presentation.LoadFromDir (internal/compile/compile.go:303) runs INSIDE
// runV2, and ProjectV2 (compile.go:355) already cross-checks view field names
// against the lowered frontend. v2 was silent only for wrong-app /
// wrong-entity / restricted-field: the first two because ProjectV2 had no
// app/entity check (added by R59-a), the third because v2 reports PRES-002
// where v1 reports PRES-PROJ-001.
//
// ⛔ NOT DONE, DELIBERATELY, and the reason matters more than the omission:
// these are NOT rewritten to assert "v2 compiles cleanly". That rewrite is the
// exact failure this repository has already paid for once — a gate that turns
// green by asserting nothing. Asserting "no diagnostic" for a fixture whose
// whole purpose is to be rejected would make all ten cases pass on a compiler
// that had deleted the PS validator outright, and the suite would report 10
// more checks than it had the night before.
//
// They are also NOT moved into `manifest.yaml`'s `excluded:` list, because
// that key is inert: extensionManifest (internal/conformance/negativepatch.go
// :132-135) declares only `extension` and `tests`, so an entry under
// `excluded:` would be parsed by nothing and would read, to the next
// maintainer, as a live registration. Verified two ways: no `yaml:"excluded"`
// struct tag exists anywhere in the tree, and the fixture cases are a literal
// slice in this function rather than manifest-driven.
//
// So the honest state is: ten green assertions that test the v2 PS gate
// (ProjectV2 + prespec validation), which is a real gate today. They assert a
// concrete expected code, never "v2 compiles cleanly", so a compiler that
// dropped the PS validator would turn them red — the correct signal, not a
// defect to be silenced. See gap.md GAP-013 for the residual PRES-PROJ-001
// code-family mismatch (v2 reports PRES-002 for restricted-field).
func runPresentationNegativeCases(root, validInputDir, templatesDir string, recordPass func(string)) error {
	cases := []struct{ name, code string }{
		{"unknown-field", "PRES-001"},
		{"duplicate-view", "PRES-001"},
		{"wrong-app", "PRES-003"},
		{"wrong-entity", "PRES-002"},
		{"wrong-bir-field", "PRES-002"},
		{"invalid-emphasis", "PRES-001"},
		{"format-parts-mismatch", "PRES-001"},
		{"restricted-field", "PRES-002"},
		{"duplicate-group-field", "PRES-001"},
		{"groups-fields-mismatch", "PRES-001"},
	}
	business, err := os.ReadFile(filepath.Join(validInputDir, "business.ir.yaml"))
	if err != nil {
		return confError("x6.negative", err)
	}
	for _, tc := range cases {
		presentation, err := os.ReadFile(filepath.Join(root, "negative", tc.name+".yaml"))
		if err != nil {
			return confError("x6.negative."+tc.name, err)
		}
		caseDir, err := os.MkdirTemp("", "scc-x6-negative-")
		if err != nil {
			return confError("x6.negative."+tc.name, err)
		}
		if err := os.WriteFile(filepath.Join(caseDir, "business.ir.yaml"), business, 0o600); err != nil {
			_ = os.RemoveAll(caseDir)
			return confError("x6.negative."+tc.name, err)
		}
		if err := os.WriteFile(filepath.Join(caseDir, "presentation.yaml"), presentation, 0o600); err != nil {
			_ = os.RemoveAll(caseDir)
			return confError("x6.negative."+tc.name, err)
		}
		v2Out, outErr := os.MkdirTemp("", "scc-x6-negative-out-")
		if outErr != nil {
			_ = os.RemoveAll(caseDir)
			return confError("x6.negative."+tc.name, outErr)
		}
		res, lowerErr := compile.Run(compile.Options{
			InputDir:  caseDir,
			OutputDir: v2Out,
			Pipeline:  compile.PipelineV2,
		})
		_ = os.RemoveAll(v2Out)
		diagnostics := diagnostic.FromError(lowerErr)
		if res != nil && len(res.Diagnostics) != 0 {
			diagnostics = res.Diagnostics
		}
		if lowerErr == nil || !hasDiagnosticCode(diagnostics, tc.code) {
			_ = os.RemoveAll(caseDir)
			return confError("x6.negative."+tc.name, fmt.Errorf("expected %s compile error", tc.code))
		}
		if err := runInvalidInputNoPublish(caseDir, templatesDir); err != nil {
			_ = os.RemoveAll(caseDir)
			return confError("x6.negative."+tc.name+".no_publish", err)
		}
		_ = os.RemoveAll(caseDir)
		recordPass("x6.negative." + tc.name)
	}
	return nil
}

// hasDiagnosticCode reports whether an error-severity diagnostic with this code
// is present. Error-only on purpose: a negative case must fail because of the
// error it names, not because a warning happened to share the code.
func hasDiagnosticCode(diags []diagnostic.Diagnostic, code string) bool {
	for _, diag := range diags {
		if diag.Code == code && diag.Severity == diagnostic.SeverityError {
			return true
		}
	}
	return false
}

// hasDiagnostic reports whether a diagnostic with this code is present at any
// severity. A positive case asserting a warning needs this: the warning IS the
// expected outcome, so requiring SeverityError would make the assertion
// unsatisfiable rather than strict.
func hasDiagnostic(diags []diagnostic.Diagnostic, code string) bool {
	for _, diag := range diags {
		if diag.Code == code {
			return true
		}
	}
	return false
}

func runInvalidInputNoPublish(inputDir, templatesDir string) error {
	root, err := os.MkdirTemp("", "scc-conformance-invalid-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(root)
	outputDir := filepath.Join(root, "output")
	_, compileErr := compile.Run(compile.Options{
		InputDir:       inputDir,
		OutputDir:      outputDir,
		TemplatesDir:   templatesDir,
		BackendTarget:  "laravel",
		FrontendTarget: "vue-tdesign",
		// These cases assert the presentation-spec diagnostics (PRES-001…003).
		// The v1 pipeline that originally produced these wordings was removed in
		// the S3d batch B (v1 deletion); the negative cases now exercise the v2
		// pipeline, which loads presentation.yaml and fails the build on its
		// diagnostics. Kept pinned to v2 explicitly so the package default change
		// cannot silently stop exercising this path.
		Pipeline: compile.PipelineV2,
	})
	if compileErr == nil {
		return fmt.Errorf("invalid input unexpectedly compiled")
	}
	if _, err := os.Stat(outputDir); !os.IsNotExist(err) {
		return fmt.Errorf("invalid input published an output directory")
	}
	return nil
}

// compileForCoverage runs a full compile into outputDir. Every check in this
// package goes through it so the target pair and the pipeline stay in one
// place: the default frontend name in cmd/scc has no matching template
// directory, so a check that names targets explicitly must keep naming the
// same ones. The v2 pipeline (pipeline == compile.PipelineV2) renders nothing
// and reads no templates; the compared tree is its IR tree.
func compileForCoverage(inputDir, outputDir, templatesDir, pipeline string) error {
	_, err := compile.Run(compile.Options{
		InputDir:       inputDir,
		OutputDir:      outputDir,
		TemplatesDir:   templatesDir,
		BackendTarget:  "laravel",
		FrontendTarget: "vue-tdesign",
		Pipeline:       pipeline,
	})
	return err
}

// compareDeclaration checks the published declaration's identity and
// capability extensions against the build, and returns the level it publishes.
//
// The level is deliberately NOT compared with a build constant: two constants
// that agree are not a run (RFC-0032 §6.1 L4). The caller keeps the value and
// the report checks it against what this run actually proved.
func compareDeclaration(path string) (int, error) {
	body, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	var published buildinfo.Declaration
	if err := yaml.Unmarshal(body, &published); err != nil {
		return 0, err
	}
	claimed := published.Conformance.Level
	published.Conformance.Level = 0
	current := buildinfo.CurrentDeclaration()
	if !reflect.DeepEqual(published, current) {
		return 0, fmt.Errorf("published declaration does not match compiler build info")
	}
	return claimed, nil
}

func runDiagnosticCases(root string, expectError bool, templatesDir string, pass func(string)) error {
	entries, err := os.ReadDir(root)
	if err != nil {
		return confError(filepath.Base(root), err)
	}
	if len(entries) == 0 {
		return confError(filepath.Base(root), fmt.Errorf("no cases found"))
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := filepath.Base(root) + "." + entry.Name()
		caseRoot := filepath.Join(root, entry.Name())
		result, checkErr := compile.Check(filepath.Join(caseRoot, "input"))
		if expectError && checkErr == nil {
			return confError(name, fmt.Errorf("negative case unexpectedly passed"))
		}
		if !expectError && checkErr != nil {
			return confError(name, checkErr)
		}
		if result == nil {
			return confError(name, fmt.Errorf("check returned no result"))
		}
		diagnostics := result.Diagnostics
		if !expectError {
			tempRoot, err := os.MkdirTemp("", "scc-conformance-warning-")
			if err != nil {
				return confError(name, err)
			}
			outputDir := filepath.Join(tempRoot, "output")
			compiled, compileErr := compile.Run(compile.Options{
				InputDir:       filepath.Join(caseRoot, "input"),
				OutputDir:      outputDir,
				TemplatesDir:   templatesDir,
				BackendTarget:  "laravel",
				FrontendTarget: "vue-tdesign",
			})
			if compileErr != nil {
				_ = os.RemoveAll(tempRoot)
				return confError(name, compileErr)
			}
			diagnostics = compiled.Diagnostics
			emitted, readErr := readDiagnostics(filepath.Join(outputDir, "ir", "diagnostics.json"))
			_ = os.RemoveAll(tempRoot)
			if readErr != nil {
				return confError(name, readErr)
			}
			if !reflect.DeepEqual(emitted, diagnostics) {
				return confError(name, fmt.Errorf("emitted diagnostics differ from compile result"))
			}
		}
		if err := compareDiagnosticsFile(
			filepath.Join(caseRoot, "expected", "diagnostics.json"),
			diagnostics,
		); err != nil {
			return confError(name, err)
		}
		pass(name)
	}
	return nil
}

func readDiagnostics(path string) ([]diagnostic.Diagnostic, error) {
	body, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var diagnostics []diagnostic.Diagnostic
	if err := json.Unmarshal(body, &diagnostics); err != nil {
		return nil, err
	}
	return diagnostics, nil
}

// expectedDiagnostic is one entry of a `expected/diagnostics.json` golden.
//
// Message and Location are *string so that "key absent" and "key present but
// empty" stay distinguishable. With a plain string both decode to "", and a
// comparison guarded by `!= ""` cannot tell an intentional omission from an
// assertion that the field is empty — the guard then silently skips the field
// for *every* entry, which is how a suite ends up green while asserting
// nothing about 45 of its own diagnostic entries.
//
// Semantics of each field:
//
//   - absent (nil): the golden does not pin this field. Nothing is asserted.
//     Deliberate opt-out, still available, but now a visible authorial choice.
//   - present: the value must match exactly, including "" — an explicit
//     `"message": ""` asserts the compiler emits an empty message.
//
// Code and Severity are always compared.
type expectedDiagnostic struct {
	Code     string              `json:"code"`
	Severity diagnostic.Severity `json:"severity"`
	Message  *string             `json:"message,omitempty"`
	Location *string             `json:"location,omitempty"`
}

// compareOptional reports whether got satisfies want for a golden field that
// may be absent. Returns true when the field is satisfied.
//
// An absent want (nil) asserts nothing and is satisfied by any got — that is
// the documented opt-out, not an oversight. A present want is compared
// exactly, so an empty string in the golden is an assertion that the compiler
// produced an empty value, and a wrong-but-legal value fails.
func compareOptional(want *string, got string) bool {
	if want == nil {
		return true
	}
	return *want == got
}

func compareDiagnosticsFile(path string, got []diagnostic.Diagnostic) error {
	body, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var expected []expectedDiagnostic
	if err := json.Unmarshal(body, &expected); err != nil {
		return err
	}
	if len(expected) != len(got) {
		return fmt.Errorf("diagnostic count: want %d, got %d", len(expected), len(got))
	}
	for i := range expected {
		if expected[i].Code != got[i].Code || expected[i].Severity != got[i].Severity {
			return fmt.Errorf("diagnostic[%d]: want %s/%s, got %s/%s",
				i, expected[i].Code, expected[i].Severity, got[i].Code, got[i].Severity)
		}
		if !compareOptional(expected[i].Location, got[i].Location) {
			return fmt.Errorf("diagnostic[%d] location: want %q, got %q",
				i, *expected[i].Location, got[i].Location)
		}
		if !compareOptional(expected[i].Message, got[i].Message) {
			return fmt.Errorf("diagnostic[%d] message: want %q, got %q",
				i, *expected[i].Message, got[i].Message)
		}
	}
	return nil
}

// v2Artifacts is the artifact set the v2 pipeline writes under `ir/` on every
// run: the two Target IRs plus the data projection (whose `wire` section is
// DP L4). All three are byte-compared — dropping one would make the golden a
// weaker statement than the v1 points these replaced, which compared their IR
// pair with no structural narrowing.
var v2Artifacts = []string{"backend.ir.yaml", "frontend.ir.yaml", "data.projection.yaml"}

// Checked-in v2 golden directory names, one per conformance sample.
//
// ⛔ `v2GoldenLevel2QuoteToCash` is `quote-to-cash`, NOT
// `conformance-level1-quote-to-cash` — the two are DIFFERENT documents that
// share a name, and picking the level-1 one would compare the level-2 sample
// against a golden built from the 108-line level-1 MVP schema. Measured: the
// level-2 sample's v2 output differs from `conformance-level1-quote-to-cash`
// on all three artifacts and matches `quote-to-cash` on all three. It matches
// because `conformance/level-2/quote-to-cash/input/business.ir.yaml` is
// byte-identical to `examples/quote-to-cash/business.ir.yaml` (196 lines,
// `diff` reports no difference), which is where the `quote-to-cash` golden
// comes from. The `conformance-` prefix used by the level-1 / lifecycle /
// unit-conversion goldens exists precisely to keep the two apart.
const (
	v2GoldenLevel1QuoteToCash = "conformance-level1-quote-to-cash"
	v2GoldenLevel2QuoteToCash = "quote-to-cash"
	v2GoldenProcurement       = "procurement"
	v2GoldenUnitConversion    = "conformance-level2-unit-conversion"
	v2GoldenLifecycle         = "conformance-level2-lifecycle"
	// v2GoldenPresentationX6 covers conformance/extensions/presentation.x6/input.
	// It is NOT an `examples/` sample: its business.ir.yaml (19 lines, one
	// entity, three fields, a field-security readable_by) exists only inside
	// the conformance tree, which is why this golden has no examples/
	// counterpart and needs no disambiguating prefix beyond `conformance-`.
	v2GoldenPresentationX6 = "conformance-presentation-x6"
)

// v2GoldenDir resolves the checked-in v2 golden directory for one sample.
//
// The repository root is the parent of the conformance suite directory, which
// is the same anchor `Run` already uses for `conformance.yaml`
// (`filepath.Dir(filepath.Clean(opts.SuiteDir))`). Resolving it this way keeps
// the path correct whether the caller passed a relative suite dir (the CLI
// default) or an absolute one.
//
// Golden names carry a `conformance-` prefix wherever an `examples/`-sourced
// golden of a plausible name already exists in the same tree, because those
// are DIFFERENT documents for the same-sounding name — see the note on
// v2GoldenQuoteToCash below.
func v2GoldenDir(opts Options, name string) string {
	return filepath.Join(
		filepath.Dir(filepath.Clean(opts.SuiteDir)),
		"internal", "compile", "testdata", "v2ir", name,
	)
}

// v2Sample is one conformance sample compiled through the v2 pipeline.
type v2Sample struct {
	// goldenDir is the checked-in golden directory this sample is compared to.
	goldenDir string
	// artifacts holds the artifact bodies by file name, read back from the
	// written files rather than from compile.Result so the assertion reads the
	// same bytes the golden compares.
	artifacts map[string]string
}

// runV2Sample compiles one input with the v2 pipeline TWICE and returns the
// first run's artifacts.
//
// Two runs are load-bearing, not belt-and-braces: a byte golden only asserts
// anything if the same input serializes identically every time, so a
// nondeterministic lowering must fail the assertion rather than be blessed by
// whatever the golden happened to capture. This mirrors the determinism half
// of internal/conformance/v2_conformance_golden_test.go and of
// internal/compile/v2_ir_test.go's TestV2IRGolden.
//
// No backend/frontend target is requested: the v2 pipeline is
// target-independent without one, so this touches no templates directory.
func runV2Sample(inputDir, goldenDir string) (*v2Sample, error) {
	root, err := os.MkdirTemp("", "scc-conformance-v2-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(root)

	runs := make([]map[string]string, 2)
	for i := range runs {
		outputDir := filepath.Join(root, fmt.Sprintf("run%d", i))
		if _, err := compile.Run(compile.Options{
			InputDir:  inputDir,
			OutputDir: outputDir,
			Pipeline:  compile.PipelineV2,
		}); err != nil {
			return nil, err
		}
		runs[i] = make(map[string]string, len(v2Artifacts))
		for _, artifact := range v2Artifacts {
			body, err := os.ReadFile(filepath.Join(outputDir, "ir", artifact))
			if err != nil {
				return nil, fmt.Errorf("read v2 artifact %s: %w", artifact, err)
			}
			runs[i][artifact] = string(body)
		}
	}
	for _, artifact := range v2Artifacts {
		if runs[0][artifact] != runs[1][artifact] {
			return nil, fmt.Errorf(
				"v2 lowering is not deterministic: %s differs between two runs of the same input", artifact)
		}
	}
	return &v2Sample{goldenDir: goldenDir, artifacts: runs[0]}, nil
}

// compare byte-compares the named artifacts against the checked-in golden.
// Every failure names the artifact and both file paths, because a bare
// "golden mismatch" across three multi-hundred-line IRs is not actionable.
func (s *v2Sample) compare(names ...string) error {
	for _, artifact := range names {
		goldenPath := filepath.Join(s.goldenDir, artifact)
		want, err := os.ReadFile(goldenPath)
		if err != nil {
			return fmt.Errorf("read v2 golden %s: %w", goldenPath, err)
		}
		if got := s.artifacts[artifact]; string(want) != got {
			return fmt.Errorf("v2 golden drifted for %s (golden %s)", artifact, goldenPath)
		}
	}
	return nil
}

func compareYAMLFile(path string, got any) error {
	expectedBody, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var expectedNode any
	if err := yaml.Unmarshal(expectedBody, &expectedNode); err != nil {
		return err
	}
	gotBody, err := yaml.Marshal(got)
	if err != nil {
		return err
	}
	var gotNode any
	if err := yaml.Unmarshal(gotBody, &gotNode); err != nil {
		return err
	}
	if !reflect.DeepEqual(expectedNode, gotNode) {
		return fmt.Errorf("golden mismatch for %s", path)
	}
	return nil
}

func runDeterminism(inputDir, templatesDir string) error {
	root, err := os.MkdirTemp("", "scc-conformance-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(root)
	first := filepath.Join(root, "first")
	second := filepath.Join(root, "second")
	options := compile.Options{
		InputDir:       inputDir,
		TemplatesDir:   templatesDir,
		BackendTarget:  "laravel",
		FrontendTarget: "vue-tdesign",
		OutputDir:      first,
	}
	if _, err := compile.Run(options); err != nil {
		return err
	}
	options.OutputDir = second
	if _, err := compile.Run(options); err != nil {
		return err
	}
	firstFiles, err := readTree(first)
	if err != nil {
		return err
	}
	secondFiles, err := readTree(second)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(firstFiles, secondFiles) {
		return fmt.Errorf("two complete compiles produced different output trees")
	}
	return nil
}

func readTree(root string) (map[string][]byte, error) {
	files := map[string][]byte{}
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		files[relative] = bytes.Clone(body)
		return nil
	})
	return files, err
}

func confError(check string, err error) error {
	return fmt.Errorf("CONF-001 %s: %w", check, err)
}
