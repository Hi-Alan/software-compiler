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
)

// actionsBackendTarget is the v2 backend the extension compiles onto. It is
// named here and nowhere else in this file: the runner still executes only
// what the target declares, but the sample's T1/T2 layers exist for the
// target whose templates carry the gate.
const (
	actionsBackendTarget  = "laravel"
	actionsFrontendTarget = "vue-tdesign"
)

// actionsScenarioRequired is the required attribution of this suite's T2
// scenarios (RFC-0032 §5.2 S2). The suite is only run when it is requested
// explicitly, and when it is, its behavioral half is the claim under test: a
// scenario that cannot execute withholds that claim instead of reading as a
// clean zero.
const actionsScenarioRequired = true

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
	manifest, err := loadExtensionManifest(manifestPath)
	if err != nil {
		return nil, err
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

// runActionsTargetLayers compiles the sample onto the laravel v2 backend and
// the vue-tdesign v2 frontend and executes their T1 verify checks and T2
// scenarios. A toolchain this environment lacks is a reported skip, never a
// pass.
//
// The frontend target is part of the compile from B-5b on: the action
// contract's client half (the callers, the row entries, the transition
// candidates) is a frontend artifact, and an extension that compiled only the
// backend could not assert anything about it — which is how the frontend face
// of the contract went unverified for a batch.
func runActionsTargetLayers(opts Options, root string, recordPass func(string), recordSkip func(SkippedCheck)) error {
	tempRoot, err := os.MkdirTemp("", "scc-actions-out-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tempRoot)
	outputDir := filepath.Join(tempRoot, "output")

	result, err := compile.Run(compile.Options{
		InputDir:       filepath.Join(root, "input"),
		OutputDir:      outputDir,
		TemplatesDir:   templatesDirOr(opts),
		BackendTarget:  actionsBackendTarget,
		FrontendTarget: actionsFrontendTarget,
		Pipeline:       compile.PipelineV2,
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
	frontend := targets[actionsFrontendTarget]
	if frontend == nil {
		return fmt.Errorf("no v2 target %q under %s (discovered: %s)",
			actionsFrontendTarget, templatesDirOr(opts), strings.Join(render2.Names(targets), ", "))
	}
	if backend.Root == "" {
		return fmt.Errorf("target %q declares no root; nowhere to run its checks", actionsBackendTarget)
	}
	workDir := filepath.Join(outputDir, backend.Root)
	if _, err := os.Stat(workDir); err != nil {
		return fmt.Errorf("target %q produced no %s subtree: %w", actionsBackendTarget, backend.Root, err)
	}
	// The backend first: a broken artifact would make every behavioral claim
	// after it meaningless.
	if err := runActionsVerify(backend, outputDir, recordPass, recordSkip); err != nil {
		return err
	}
	if err := runActionsVerify(frontend, outputDir, recordPass, recordSkip); err != nil {
		return err
	}
	if err := runActionFrontendChecks(templatesDirOr(opts), root, recordPass); err != nil {
		return err
	}
	// The gate's two target-language names (model class, CEL coercion) — the
	// sixth architecture violation's conformance half.
	if err := runActionGateVocabChecks(templatesDirOr(opts), root, recordPass, recordSkip); err != nil {
		return err
	}
	return runActionScenarios(root, result, backend, workDir, actionsScenarioRequired, recordPass, recordSkip)
}

// runActionsVerify executes one target's own declared verify checks against
// the subtree this compile produced for it.
func runActionsVerify(target *render2.Target, outputDir string, recordPass func(string), recordSkip func(SkippedCheck)) error {
	if target.Root == "" {
		return fmt.Errorf("target %q declares no root; nowhere to run its checks", target.Name)
	}
	workDir := filepath.Join(outputDir, target.Root)
	if _, err := os.Stat(workDir); err != nil {
		return fmt.Errorf("target %q produced no %s subtree: %w", target.Name, target.Root, err)
	}
	for _, check := range target.Verify {
		id := fmt.Sprintf("t1.action_verify.actions.%s.%s", target.Name, check.Name)
		if err := runVerifyCheck(check, workDir); err != nil {
			if errors.Is(err, errVerifyToolMissing) {
				recordSkip(SkippedCheck{Check: id, Reason: err.Error(), Required: check.Required})
				continue
			}
			return fmt.Errorf("%s: %w", id, err)
		}
		recordPass(id)
	}
	return nil
}

// runActionScenarios is the T2 half: one runtime session over the compiled
// artifact, driving every scenario in the extension's scenarios/ directory.
// Each scenario is preceded by the target's declared reset (and the
// re-prepare it forces), so a scenario cannot inherit another's rows.
//
// A block that cannot execute is a skip carrying required, never a failure
// and never a silent pass: RFC-0032 §5.2 S2 makes the required attribution
// decide whether the run may still claim a level, and this function must not
// hardcode that decision. The same rule the targets layer follows applies
// here — an environment gap is a skip; a start that fails after the toolchain
// was found is the implementation error it looks like.
func runActionScenarios(root string, result *compile.Result, backend *render2.Target, workDir string, required bool, recordPass func(string), recordSkip func(SkippedCheck)) error {
	if backend.Runtime == nil {
		recordSkip(SkippedCheck{
			Check:    "t2.action_behavior.actions",
			Reason:   fmt.Sprintf("target %s declares no runtime section, so the six-ring gate was not driven", backend.Name),
			Required: required,
		})
		return nil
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
		if runtimePrerequisite(err) {
			recordSkip(SkippedCheck{
				Check:    "t2.action_behavior.actions",
				Reason:   "runtime prerequisites are unavailable: " + err.Error(),
				Required: required,
			})
			return nil
		}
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
		// Same rule as the targets layer: a scenario that declares a target
		// set this compile did not produce is counted as skipped, never run
		// and never passed. Leaving it unhandled here would make `targets:`
		// a declaration with no consumer in this extension — the exact shape
		// of the false-protection class this suite has been bitten by.
		if applies, reason := session.scenarioAppliesTo(scenario); !applies {
			recordSkip(SkippedCheck{Check: id, Reason: reason, Required: required})
			continue
		}
		if err := session.runScenario(scenario, contract); err != nil {
			return fmt.Errorf("%s: %w", id, err)
		}
		recordPass(id)
	}
	return nil
}

// --- the frontend face (S5b-B batch B-5b) ----------------------------------
//
// Five assertions over the compiled vue-tdesign artifact, the ones B-5 named
// as the frontend half it could not land while the projection withheld the
// facts. Each asserts something about the emitted files rather than about the
// IR: a golden can be satisfied while the rendered component still calls a
// route the contract never composed.
//
// Each carries a negative, and the negatives are of two kinds because the
// assertions are of two kinds. Where the claim is about a *declaration*
// (a crud subset, the case topology, the declaration order), the negative is a
// second compile of a divergent sample. Where the claim is about what the
// *target emits*, only a template that stopped honoring the contract can
// falsify it — so the negative tampers with one template file in a copied
// templates tree and asserts the check goes red. A check whose negative is
// unreachable is not a check.

// actionFrontArtifact is the compiled frontend subtree of one input sample.
type actionFrontArtifact struct {
	// root is the frontend subtree; the caller owns its removal.
	root string
	// files maps a path relative to the frontend root to its content.
	files map[string]string
	wire  *wirepkg.Contract
}

// compileActionFrontend compiles one input dir onto the laravel + vue-tdesign
// pair and returns the frontend subtree it produced.
func compileActionFrontend(templatesDir, inputDir string) (*actionFrontArtifact, func(), error) {
	noop := func() {}
	tempRoot, err := os.MkdirTemp("", "scc-actions-frontend-")
	if err != nil {
		return nil, noop, err
	}
	cleanup := func() { _ = os.RemoveAll(tempRoot) }
	outputDir := filepath.Join(tempRoot, "output")
	result, err := compile.Run(compile.Options{
		InputDir:       inputDir,
		OutputDir:      outputDir,
		TemplatesDir:   templatesDir,
		BackendTarget:  actionsBackendTarget,
		FrontendTarget: actionsFrontendTarget,
		Pipeline:       compile.PipelineV2,
	})
	if err != nil {
		cleanup()
		return nil, noop, fmt.Errorf("v2 compile failed: %w", err)
	}
	if result.Projection == nil || result.Projection.Wire == nil {
		cleanup()
		return nil, noop, fmt.Errorf("the compile produced no wire contract")
	}
	contract, ok := result.Projection.Wire.(*wirepkg.Contract)
	if !ok {
		cleanup()
		return nil, noop, fmt.Errorf("the projection's wire is not a *wire.Contract (got %T)", result.Projection.Wire)
	}
	targets, err := render2.Discover(templatesDir)
	if err != nil {
		cleanup()
		return nil, noop, err
	}
	front := targets[actionsFrontendTarget]
	if front == nil || front.Root == "" {
		cleanup()
		return nil, noop, fmt.Errorf("no v2 target %q with a root under %s (discovered: %s)",
			actionsFrontendTarget, templatesDir, strings.Join(render2.Names(targets), ", "))
	}
	root := filepath.Join(outputDir, front.Root)
	files := map[string]string{}
	err = filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		files[filepath.ToSlash(rel)] = string(body)
		return nil
	})
	if err != nil {
		cleanup()
		return nil, noop, fmt.Errorf("read frontend artifact: %w", err)
	}
	if len(files) == 0 {
		cleanup()
		return nil, noop, fmt.Errorf("the compile produced no frontend files under %s", root)
	}
	return &actionFrontArtifact{root: root, files: files, wire: contract}, cleanup, nil
}

// file returns one artifact file found by suffix: the paths are the target's
// own declaration, so the checks name what they want rather than where the
// target put it.
func (a *actionFrontArtifact) file(suffix string) (string, bool) {
	for path, body := range a.files {
		if strings.HasSuffix(path, suffix) {
			return body, true
		}
	}
	return "", false
}

// mounted reports whether the wire action is one the frontend mounts an entry
// for (the five rest_resource verbs have their own callers over the wire's
// view sources and are not part of this face).
func mounted(kind string) bool {
	return kind == "transition" || kind == "command" || kind == "export"
}

// runActionFrontendChecks executes the five frontend assertions.
func runActionFrontendChecks(templatesDir, root string, recordPass func(string)) error {
	base := filepath.Join(root, "input")
	art, cleanup, err := compileActionFrontend(templatesDir, base)
	if err != nil {
		return confError("actions.frontend", err)
	}
	defer cleanup()

	checks := []struct {
		id  string
		run func(templatesDir, base string, art *actionFrontArtifact) error
	}{
		{"v2.action_paths_are_wire_paths", checkActionPathsAreWirePaths},
		{"v2.row_entries_follow_the_crud_subset", checkRowEntriesFollowTheCrudSubset},
		{"v2.transition_candidates_are_case_derived", checkTransitionCandidatesAreCaseDerived},
		{"v2.action_label_is_target_vocabulary", checkActionLabelIsTargetVocabulary},
		{"v2.frontend_action_artifact_is_declaration_order_independent", checkActionFrontendIsDeterministic},
	}
	for _, c := range checks {
		if err := c.run(templatesDir, base, art); err != nil {
			return confError(c.id, err)
		}
		recordPass(c.id)
	}
	return nil
}

// checkActionPathsAreWirePaths: every mounted action's caller spells exactly
// the method and path the wire composed — and no file assembles a route at
// call time out of a base and a name.
func checkActionPathsAreWirePaths(templatesDir, base string, art *actionFrontArtifact) error {
	api, ok := art.file("api/orders.ts")
	if !ok {
		return fmt.Errorf("the artifact carries no api client (files: %s)", strings.Join(sortedKeys(art.files), ", "))
	}
	checked := 0
	for _, a := range art.wire.Actions {
		if !mounted(a.Kind) {
			continue
		}
		want := "http." + strings.ToLower(a.Method) + "('" + render2.SpellJSPath(a.Route, a.Path) + "'"
		if a.Route.Member {
			want = "http." + strings.ToLower(a.Method) + "(`" + render2.SpellJSPath(a.Route, a.Path) + "`"
		}
		if !strings.Contains(api, want) {
			return fmt.Errorf("the api client never calls %s for action %s (kind %s)", want, a.Name, a.Kind)
		}
		checked++
	}
	if checked == 0 {
		return fmt.Errorf("the wire composes no mounted action; the assertion would hold for any client")
	}
	// The whole tree, not just the client: a route assembled anywhere is a
	// route the wire did not compose.
	for path, body := range art.files {
		for _, form := range []string{"'/transitions/' +", "+ '/transitions/'"} {
			if strings.Contains(body, form) {
				return fmt.Errorf("%s assembles a transition route at call time (%q): the client must call the wire's path, not rebuild it", path, form)
			}
		}
	}
	// The negative: a template that rebuilds the route out of the resource
	// base and the action name — the pre-B-5 shape — must fail the check.
	return expectFrontendCheckRed(templatesDir, base, "vue/overlays/api.ts.jet",
		"return http.{{ .Method }}(`{{ .PathTS }}`{{ if .HasBody }}, data ?? {}{{ end }})",
		"return http.{{ .Method }}(detailPath.replace(':id', String(id)) + '/transitions/' + '{{ .Name }}'{{ if .HasBody }}, data ?? {}{{ end }})",
		checkActionPathsAreWirePaths)
}

// checkRowEntriesFollowTheCrudSubset: the list page's row entries are the
// crud `actions:` subset's. The base carries every verb; a subset of [list]
// drops the operations column, the edit and delete links, and the create
// button with them.
func checkRowEntriesFollowTheCrudSubset(templatesDir, base string, art *actionFrontArtifact) error {
	list, ok := art.file("views/OrderList.vue")
	if !ok {
		return fmt.Errorf("the artifact carries no list page")
	}
	for _, want := range []string{
		"{ colKey: 'ops', title: '操作', width: 160 },",
		"router.push('/orders/create')",
		"${row.id}/edit`)",
		"@click=\"onDelete(row)\"",
	} {
		if !strings.Contains(list, want) {
			return fmt.Errorf("the full crud subset must mount %q", want)
		}
	}
	// The divergent declaration: a crud instance that exposes only the
	// collection. Nothing row-shaped may survive it.
	//
	// Three patterns name the verbs and must be narrowed together: the
	// merged capability validates ownership's axis and every rbac grant
	// against the vocabulary crud's subset leaves (PAT-003). The triple is
	// the smallest declaration of "this host has no row-shaped surface" —
	// the lifecycle's transitions are what the vocabulary keeps.
	subset, cleanup, err := compileSampleVariant(templatesDir, base, []Patch{
		{
			File: "business.ir.yaml",
			Op:   patchOpReplace,
			Path: "/entities/0/patterns/0",
			Value: map[string]any{
				"name":   "crud",
				"params": map[string]any{"actions": []string{"list"}},
			},
		},
		{
			File:  "business.ir.yaml",
			Op:    patchOpReplace,
			Path:  "/entities/0/patterns/2/params/actions",
			Value: []string{"read"},
		},
		{
			File:  "business.ir.yaml",
			Op:    patchOpReplace,
			Path:  "/entities/0/patterns/3/params/roles/0/actions",
			Value: map[string]any{"read": "standard", "approve": "standard"},
		},
	})
	if err != nil {
		return err
	}
	defer cleanup()
	list, ok = subset.file("views/OrderList.vue")
	if !ok {
		return fmt.Errorf("the subset artifact carries no list page")
	}
	for _, gone := range []string{
		"{ colKey: 'ops', title: '操作', width: 160 },",
		"router.push('/orders/create')",
		"${row.id}/edit`)",
		"@click=\"onDelete(row)\"",
	} {
		if strings.Contains(list, gone) {
			return fmt.Errorf("a crud `actions: [list]` subset still mounts %q: the row entries are not the contract's", gone)
		}
	}
	// The negative: a template that renders the operations column whatever
	// the contract says must fail the check.
	return expectFrontendCheckRed(templatesDir, base, "vue/overlays/list.vue.jet",
		"{{- if .RowOps }}\n  { colKey: 'ops', title: '操作', width: 160 },\n{{- end }}",
		"  { colKey: 'ops', title: '操作', width: 160 },",
		checkRowEntriesFollowTheCrudSubset)
}

// checkTransitionCandidatesAreCaseDerived: one candidate per wire case, and
// a case the contract drops drops its candidate with it.
func checkTransitionCandidatesAreCaseDerived(templatesDir, base string, art *actionFrontArtifact) error {
	form, ok := art.file("views/OrderForm.vue")
	if !ok {
		return fmt.Errorf("the artifact carries no form page")
	}
	cases := 0
	for _, a := range art.wire.Actions {
		if a.Kind != "transition" {
			continue
		}
		for _, cs := range a.Cases {
			cases++
			want := fmt.Sprintf("{ from: '%s', to: '%s', name: '%s'", cs.From, cs.To, a.Name)
			if !strings.Contains(form, want) {
				return fmt.Errorf("the form mounts no candidate for the wire case %s (%s → %s)", a.Name, cs.From, cs.To)
			}
		}
	}
	if cases == 0 {
		return fmt.Errorf("the wire composes no transition case; the assertion would hold for any form")
	}
	if got := strings.Count(form, "call: transitionOrder"); got != cases {
		return fmt.Errorf("the form mounts %d transition candidates, want one per wire case (%d)", got, cases)
	}
	// The divergent declaration: drop one transition, lose exactly its case.
	//
	// rbac names the same action, so the grant goes with it — the merged
	// capability validates every grant against the vocabulary the host has
	// left (PAT-003). The pair is the smallest declaration of "this host
	// cannot reject".
	subset, cleanup, err := compileSampleVariant(templatesDir, base, []Patch{
		{File: "business.ir.yaml", Op: patchOpRemove,
			Path: "/entities/0/patterns/1/params/transitions/2"},
		{File: "business.ir.yaml", Op: patchOpReplace,
			Path: "/entities/0/patterns/3/params/roles/0/actions",
			Value: map[string]any{
				"create": "standard", "read": "standard", "update": "standard",
				"delete": "standard", "submit": "standard", "approve": "standard",
			}},
	})
	if err != nil {
		return err
	}
	defer cleanup()
	form, ok = subset.file("views/OrderForm.vue")
	if !ok {
		return fmt.Errorf("the reduced artifact carries no form page")
	}
	if strings.Contains(form, "name: 'reject'") {
		return fmt.Errorf("a transition candidate survived the removal of its declaration")
	}
	if !strings.Contains(form, "name: 'approve'") || !strings.Contains(form, "name: 'submit'") {
		return fmt.Errorf("removing one transition lost another's candidate")
	}
	// The negative: a template that hard-codes a candidate must fail the
	// count assertion.
	return expectFrontendCheckRed(templatesDir, base, "vue/overlays/form.vue.jet",
		"  ].filter((item) => item.from === state)",
		"    { from: 'draft', to: 'approved', name: 'ghost', call: transitionOrderSubmit, disabled: false },\n  ].filter((item) => item.from === state)",
		checkTransitionCandidatesAreCaseDerived)
}

// checkActionLabelIsTargetVocabulary: a role-only action's entry text is the
// target's own spelling. The sample declares no export, so the check compiles
// a variant that does — and then removes the target's label table and demands
// the compile fail rather than mount an unlabelled button.
func checkActionLabelIsTargetVocabulary(templatesDir, base string, art *actionFrontArtifact) error {
	exported, cleanup, err := compileSampleVariant(templatesDir, base, []Patch{{
		File:  "business.ir.yaml",
		Op:    patchOpAdd,
		Path:  "/entities/0/patterns/-",
		Value: actionExportPattern(),
	}})
	if err != nil {
		return err
	}
	defer cleanup()
	list, ok := exported.file("views/OrderList.vue")
	if !ok {
		return fmt.Errorf("the export variant carries no list page")
	}
	if !strings.Contains(list, "exportOrder") {
		return fmt.Errorf("the export contract produced no collection-level entry")
	}
	if !strings.Contains(list, "导出") {
		return fmt.Errorf("the export entry carries no target-spelled label")
	}
	// The negative: a target that declares no spelling for the role must
	// fail the compile, not mount an unlabelled button.
	tampered, removeTemplates, err := tamperTemplates(templatesDir, "vue/overlays/registry.yaml",
		"labels:\n  export: 导出\n", "")
	if err != nil {
		return err
	}
	defer removeTemplates()
	_, variantCleanup, compileErr := compileSampleVariant(tampered, base, []Patch{{
		File:  "business.ir.yaml",
		Op:    patchOpAdd,
		Path:  "/entities/0/patterns/-",
		Value: actionExportPattern(),
	}})
	if variantCleanup != nil {
		defer variantCleanup()
	}
	if compileErr == nil {
		return fmt.Errorf("a target with no `labels.export` compiled an export entry: the label must be the target's vocabulary, never a blank")
	}
	if !strings.Contains(compileErr.Error(), "labels.export") {
		return fmt.Errorf("the missing label failed for another reason: %v", compileErr)
	}
	return nil
}

// checkActionFrontendIsDeterministic: the same semantics declared in a
// different order compiles to byte-identical frontend files.
func checkActionFrontendIsDeterministic(templatesDir, base string, art *actionFrontArtifact) error {
	// The lifecycle's transitions are the one list whose order a reader can
	// shuffle without changing the semantics: the topology is a set of edges.
	reordered, cleanup, err := compileSampleVariant(templatesDir, base, []Patch{
		{File: "business.ir.yaml", Op: patchOpReplace, Path: "/entities/0/patterns/1/params/transitions/0",
			Value: map[string]any{"from": "pending", "to": "approved", "action": "approve"}},
		{File: "business.ir.yaml", Op: patchOpReplace, Path: "/entities/0/patterns/1/params/transitions/1",
			Value: map[string]any{"from": "draft", "to": "pending", "action": "submit"}},
		{File: "business.ir.yaml", Op: patchOpReplace, Path: "/entities/0/patterns/1/params/transitions/2",
			Value: map[string]any{"from": "pending", "to": "rejected", "action": "reject"}},
	})
	if err != nil {
		return err
	}
	defer cleanup()
	if err := sameFrontendFiles(art, reordered); err != nil {
		return fmt.Errorf("the same topology declared in another order produced a different frontend artifact: %w", err)
	}
	// The negative proves the comparison has teeth: a variant whose semantics
	// differ must NOT be byte-identical, or the assertion above would hold
	// for any two compiles.
	// rbac names the transition too, so its grant is renamed with it: the
	// merged vocabulary is what both halves must agree on (PAT-003).
	renamed, cleanup2, err := compileSampleVariant(templatesDir, base, []Patch{
		{File: "business.ir.yaml", Op: patchOpReplace,
			Path: "/entities/0/patterns/1/params/transitions/0/action", Value: "send"},
		{File: "business.ir.yaml", Op: patchOpReplace,
			Path: "/entities/0/patterns/3/params/roles/0/actions",
			Value: map[string]any{
				"create": "standard", "read": "standard", "update": "standard",
				"delete": "standard", "approve": "standard", "reject": "standard",
				"send": "standard",
			}},
	})
	if err != nil {
		return err
	}
	defer cleanup2()
	if err := sameFrontendFiles(art, renamed); err == nil {
		return fmt.Errorf("a renamed transition produced a byte-identical artifact: the determinism assertion compares nothing")
	}
	return nil
}

// sameFrontendFiles compares two artifacts file by file.
func sameFrontendFiles(a, b *actionFrontArtifact) error {
	if len(a.files) != len(b.files) {
		return fmt.Errorf("%d files vs %d files", len(a.files), len(b.files))
	}
	for path, body := range a.files {
		other, ok := b.files[path]
		if !ok {
			return fmt.Errorf("%s is missing from the second artifact", path)
		}
		if other != body {
			return fmt.Errorf("%s differs", path)
		}
	}
	return nil
}

// actionExportPattern is the import-export declaration that derives the
// export contract (RFC-0019 §6 / S5-B): the export projection is the
// read-only half of the pattern, so directions carries export alone and no
// match_on is required. The columns must resolve to host fields.
func actionExportPattern() map[string]any {
	return map[string]any{
		"name": "import-export",
		"params": map[string]any{
			"directions": []string{"export"},
			"fields":     []string{"code", "amount", "status"},
			"export": map[string]any{
				"format":  "csv",
				"columns": []string{"code", "amount", "status"},
			},
		},
	}
}

// compileSampleVariant materializes a patched copy of the sample and compiles
// it onto the same target pair.
func compileSampleVariant(templatesDir, base string, patches []Patch) (*actionFrontArtifact, func(), error) {
	inputDir, cleanup, err := materializePatchedSample(negativePatchCase{baseDir: base, patches: patches})
	if err != nil {
		return nil, nil, err
	}
	defer cleanup()
	return compileActionFrontend(templatesDir, inputDir)
}

// tamperTemplates copies the templates tree and rewrites one file, so a
// check's negative can be a template that stopped honoring the contract. A
// tamper that did not apply is an error: silently compiling the untampered
// tree would turn the negative into a second positive.
func tamperTemplates(base, rel, old, new string) (string, func(), error) {
	noop := func() {}
	root, err := os.MkdirTemp("", "scc-actions-templates-")
	if err != nil {
		return "", noop, err
	}
	remove := func() { _ = os.RemoveAll(root) }
	if err := copyTree(base, root); err != nil {
		remove()
		return "", noop, fmt.Errorf("copy templates: %w", err)
	}
	path := filepath.Join(root, filepath.FromSlash(rel))
	body, err := os.ReadFile(path)
	if err != nil {
		remove()
		return "", noop, fmt.Errorf("read %s: %w", rel, err)
	}
	if !strings.Contains(string(body), old) {
		remove()
		return "", noop, fmt.Errorf("tamper target %q is not in %s; the negative would compile the untampered tree", old, rel)
	}
	if err := os.WriteFile(path, []byte(strings.Replace(string(body), old, new, 1)), 0o644); err != nil {
		remove()
		return "", noop, err
	}
	return root, remove, nil
}

// expectFrontendCheckRed re-runs one check against a tampered templates tree
// and demands it fail. The negative is the only thing separating "this
// assertion holds" from "this assertion is never false".
func expectFrontendCheckRed(templatesDir, base, rel, old, new string, check func(string, string, *actionFrontArtifact) error) error {
	tampered, remove, err := tamperTemplates(templatesDir, rel, old, new)
	if err != nil {
		return err
	}
	defer remove()
	art, cleanup, err := compileActionFrontend(tampered, base)
	if err != nil {
		// A tampered template that breaks the compile is a red of its own —
		// but it is the wrong red: the check must fail on the artifact, not
		// on a build error that says nothing about the assertion.
		return fmt.Errorf("the tampered template broke the compile instead of the assertion: %v", err)
	}
	defer cleanup()
	if err := check(tampered, base, art); err == nil {
		return fmt.Errorf("the check passed against a tampered %s: the negative does not bite", rel)
	}
	return nil
}

func sortedKeys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
