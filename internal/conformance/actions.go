package conformance

// actions.go — the actions.x6 extension (RFC-0020 Canonical Action
// Contract, S5b-B batch 6).
//
// The extension covers all three verification tiers over one sample:
//
//   - T0 (compiler layer, target independent): the declaration face's and
//     the contract derivation's diagnostics, each pinned by one patch that
//     diverges exactly one declaration — the same mechanism service.x6
//     uses.
//   - T1 (target static layer): the laravel v2 target's own declared
//     `verify:` checks, run over the artifact this sample compiles to. The
//     checks prove the generated app builds and its routes resolve — the
//     gate is PHP the framework must be able to load.
//   - T2 (behavioral layer): the six-ring gate driven over HTTP. Every ring
//     owns one scenario that must be DENIED: a gate whose predicate is a
//     stub admits everything, so a negative scenario is the only assertion
//     that distinguishes "the ring evaluates" from "the ring returns null".
//     Each one asserts the ring's own stable runtime code, so a ring that
//     failed for the wrong reason (or a ring that was never reached) is a
//     red check, not a green one.
//
// The sample compiles with no frontend target: the action gate is a backend
// artifact and the extension must not pay for (or fail on) a frontend tree
// it never asserts anything about.

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/compile"
	wirepkg "github.com/Alan/SoftwareCompiler/internal/projection/wire"
	render2 "github.com/Alan/SoftwareCompiler/internal/render/v2"
	"gopkg.in/yaml.v3"
)

// actionsBackendTarget is the v2 backend the extension compiles onto. It is
// named here and nowhere else in this file: the runner still executes only
// what the target declares, but the sample's T1/T2 layers exist for the
// target whose templates carry the gate.
const actionsBackendTarget = "laravel"

func runActionsX6(opts Options, recordPass func(string), recordSkip func(SkippedCheck)) error {
	root := filepath.Join(opts.SuiteDir, "extensions", "actions.x6")
	if err := RunNegativePatchCases(
		filepath.Join(root, "manifest.yaml"),
		opts.TemplatesDir,
		"actions.x6.negative_patch",
		recordPass,
	); err != nil {
		return err
	}
	if err := runActionPositiveCases(
		filepath.Join(root, "manifest.yaml"),
		templatesDirOr(opts),
		"actions.x6.positive_patch",
		recordPass,
	); err != nil {
		return err
	}
	return runActionsTargetLayers(opts, root, recordPass, recordSkip)
}

// runActionPositiveCases executes the manifest's positive_patch entries.
//
// It does not reuse RunPositivePatchCases, and the reason is a difference in
// what the two suites are about. That helper compiles the v1 pipeline and
// asserts on the Data Projection, which v1 leaves nil for a sample that
// declares no presentation.yaml (compile.go returns nil there by design —
// the v1 artifact is PS-driven). Every sample in this extension declares no
// PS: the action face is not a presentation concern, and dragging a
// presentation.yaml in only to satisfy an assertion would make the case about
// the PS rather than about actions.
//
// The v2 pipeline is the right pipeline for these cases anyway: it is where
// the action contracts are derived, and it populates the projection's wire
// section unconditionally. So the base case asserts what this extension is
// actually claiming — the compile is clean AND the L4 wire section exists.
func runActionPositiveCases(manifestPath, templatesDir, checkPrefix string, recordPass func(string)) error {
	cases, err := loadActionPositiveCases(manifestPath)
	if err != nil {
		return confError(checkPrefix, err)
	}
	for _, tc := range cases {
		check := checkPrefix + "." + tc.id
		if err := runActionPositiveCase(tc, templatesDir); err != nil {
			return confError(check, err)
		}
		recordPass(check)
	}
	return nil
}

type actionPositiveCase struct {
	id          string
	baseDir     string
	patches     []Patch
	expectCodes []string
	absentCodes []string
}

func loadActionPositiveCases(manifestPath string) ([]actionPositiveCase, error) {
	body, err := os.ReadFile(manifestPath)
	if err != nil {
		return nil, err
	}
	var manifest extensionManifest
	if err := yaml.Unmarshal(body, &manifest); err != nil {
		return nil, fmt.Errorf("parse %s: %w", filepath.Base(manifestPath), err)
	}
	baseRoot := filepath.Dir(manifestPath)
	cases := make([]actionPositiveCase, 0, len(manifest.Tests))
	for _, entry := range manifest.Tests {
		if entry.Type != testTypePositivePatch {
			continue
		}
		if entry.ID == "" {
			return nil, fmt.Errorf("positive_patch entry is missing an id")
		}
		if entry.Base == "" {
			return nil, fmt.Errorf("positive_patch %q is missing base", entry.ID)
		}
		if len(entry.Patches) == 0 {
			return nil, fmt.Errorf("positive_patch %q declares no patches", entry.ID)
		}
		// A case asserting nothing would pass on any compile that does not
		// error, which is not a test.
		if len(entry.ExpectCodes) == 0 && len(entry.AbsentCodes) == 0 {
			return nil, fmt.Errorf("positive_patch %q declares no assertion", entry.ID)
		}
		cases = append(cases, actionPositiveCase{
			id:          entry.ID,
			baseDir:     filepath.Join(baseRoot, filepath.FromSlash(entry.Base)),
			patches:     entry.Patches,
			expectCodes: entry.ExpectCodes,
			absentCodes: entry.AbsentCodes,
		})
	}
	return cases, nil
}

func runActionPositiveCase(tc actionPositiveCase, templatesDir string) error {
	inputDir, cleanup, err := materializePatchedSample(negativePatchCase{
		baseDir: tc.baseDir,
		patches: tc.patches,
	})
	if err != nil {
		return err
	}
	defer cleanup()

	root, err := os.MkdirTemp("", "scc-actions-positive-out-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(root)

	result, compileErr := compile.Run(compile.Options{
		InputDir:      inputDir,
		OutputDir:     filepath.Join(root, "output"),
		TemplatesDir:  templatesDir,
		BackendTarget: actionsBackendTarget,
		Pipeline:      compile.PipelineV2,
	})
	diagnostics := compileDiagnostics(result, compileErr)
	if compileErr != nil {
		return fmt.Errorf("positive case failed to compile: %s", summarizeCodes(diagnostics))
	}
	for _, code := range tc.expectCodes {
		if !hasDiagnostic(diagnostics, code) {
			return fmt.Errorf("expected %s, got %s", code, summarizeCodes(diagnostics))
		}
	}
	for _, code := range tc.absentCodes {
		if hasDiagnostic(diagnostics, code) {
			return fmt.Errorf("expected no %s, got %s", code, summarizeCodes(diagnostics))
		}
	}
	// The wire section is the L4 face the action gate is rendered from. A
	// compile that succeeded without deriving it would leave every T1/T2
	// check below asserting over a gate that was never built.
	if result == nil || result.Projection == nil || result.Projection.Wire == nil {
		return fmt.Errorf("positive case produced no wire contract")
	}
	return nil
}

// runActionsTargetLayers compiles the sample onto the laravel v2 target and
// executes its T1 verify checks and T2 scenarios. A toolchain this
// environment lacks is a reported skip, never a pass.
func runActionsTargetLayers(opts Options, root string, recordPass func(string), recordSkip func(SkippedCheck)) error {
	tempRoot, err := os.MkdirTemp("", "scc-actions-out-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tempRoot)
	outputDir := filepath.Join(tempRoot, "output")

	result, err := compile.Run(compile.Options{
		InputDir:      filepath.Join(root, "input"),
		OutputDir:     outputDir,
		TemplatesDir:  templatesDirOr(opts),
		BackendTarget: actionsBackendTarget,
		Pipeline:      compile.PipelineV2,
	})
	if err != nil {
		return fmt.Errorf("v2 compile failed: %w", err)
	}
	targets, err := render2.Discover(templatesDirOr(opts))
	if err != nil {
		return err
	}
	backend := targets[actionsBackendTarget]
	if backend == nil {
		return fmt.Errorf("no v2 target %q under %s (discovered: %s)",
			actionsBackendTarget, templatesDirOr(opts), strings.Join(render2.Names(targets), ", "))
	}
	if backend.Root == "" {
		return fmt.Errorf("target %q declares no root; nowhere to run its checks", actionsBackendTarget)
	}
	workDir := filepath.Join(outputDir, backend.Root)
	if _, err := os.Stat(workDir); err != nil {
		return fmt.Errorf("target %q produced no %s subtree: %w", actionsBackendTarget, backend.Root, err)
	}
	for _, check := range backend.Verify {
		id := fmt.Sprintf("t1.action_verify.actions.%s.%s", backend.Name, check.Name)
		if err := runVerifyCheck(check, workDir); err != nil {
			if errors.Is(err, errVerifyToolMissing) {
				recordSkip(SkippedCheck{Check: id, Reason: err.Error(), Required: check.Required})
				continue
			}
			return fmt.Errorf("%s: %w", id, err)
		}
		recordPass(id)
	}
	return runActionScenarios(root, result, backend, workDir, recordPass, recordSkip)
}

// runActionScenarios is the T2 half: one runtime session over the compiled
// artifact, driving every scenario in the extension's scenarios/ directory.
// Each scenario is preceded by the target's declared reset (and the
// re-prepare it forces), so a scenario cannot inherit another's rows.
func runActionScenarios(root string, result *compile.Result, backend *render2.Target, workDir string, recordPass func(string), recordSkip func(SkippedCheck)) error {
	if backend.Runtime == nil {
		return fmt.Errorf("target %s declares no runtime section; the six-ring gate has no live service to drive", backend.Name)
	}
	if result.Projection == nil || result.Projection.Wire == nil {
		return fmt.Errorf("the compile produced no wire contract; the action face has nowhere to come from")
	}
	contract, ok := result.Projection.Wire.(*wirepkg.Contract)
	if !ok {
		return fmt.Errorf("the projection's wire section is not a *wire.Contract (got %T)", result.Projection.Wire)
	}
	session, err := newRuntimeSession(backend, workDir)
	if err != nil {
		return err
	}
	defer session.stop()
	if err := session.start(); err != nil {
		return fmt.Errorf("runtime start: %w", err)
	}
	scenarioDir := filepath.Join(root, "scenarios")
	entries, err := os.ReadDir(scenarioDir)
	if err != nil {
		return fmt.Errorf("scenarios: %w", err)
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".yaml") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	if len(names) == 0 {
		return fmt.Errorf("scenarios: %s declares no *.yaml scenario files", scenarioDir)
	}
	for _, name := range names {
		scenario, err := loadScenarioFile(filepath.Join(scenarioDir, name))
		if err != nil {
			return err
		}
		id := fmt.Sprintf("t2.action_behavior.actions.%s", scenario.Name)
		if err := session.runScenario(scenario, contract); err != nil {
			return fmt.Errorf("%s: %w", id, err)
		}
		recordPass(id)
	}
	return nil
}
