package conformance

// action_vocab.go — the actions.x6 target-vocabulary assertions (S7c
// follow-up, the sixth architecture violation).
//
// The gate's runtime registry spells two names in the *target's* language: the
// class it resolves a row through, and the scalar each field coerces a CEL
// variable to. Both were Go constants, so every backend's gate view carried a
// PHP class name — a name gin can never resolve, and one no other backend
// asked for. These checks assert the replacement is real rather than
// declared: each one is paired with a negative that tampers a *copy* of the
// templates tree and demands the assertion go red.
//
// The design rule these encode is the project's highest-priority constraint:
// the compiler knows neither the business nor the target. A decision that
// changes when the target changes belongs in target.yaml.
//
// Why every negative tampers the templates tree and not the compiler: the
// claims are about *what the target declares reaching the artifact*. A
// negative that edited Go would prove the Go code runs, not that the
// declaration is consulted — and the six fake protections this project has
// already recorded were all of that shape (declared, registered, never
// consumed).

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/compile"
	render2 "github.com/Alan/SoftwareCompiler/internal/render/v2"
)

// actionVocabBackend is the target whose declarations these checks perturb.
// gin is the load-bearing one: it is the target the old Go constants got
// wrong, so a check that only ever ran against laravel would pass against the
// code this batch removed.
const (
	gateVocabPHPBackend = "laravel"
	gateVocabGoBackend  = "gin"
)

// runActionGateVocabChecks executes the gate-vocabulary assertions.
//
// The Go-target half is split in two because gin's render of this sample
// cannot succeed today, for a reason that predates and is independent of this
// batch: templates/gin/overlays/handler.go.jet:259 ranges
// `.Endpoint.Guards` and reads `.Name`, while tir.Guard declares no Name
// field (internal/tir/endpoint.go carries Kind / Actions / StateField /
// States / Field). Reproduced on the parent commit, so it is not this batch's
// to fix — handler.go.jet is outside the authorized surface ("only the
// target.yaml vocabulary, and the template changes the new vocabulary
// forces").
//
// So the reachable half runs and the artifact half is registered but recorded
// as SKIPPED, not passed and not red:
//
//   - checkGateGoTargetDeclaresNoForeignClass reads the Go target's own
//     declaration and its template surface. It has teeth against the exact
//     defect being fixed: it goes through the same accessor the compiler uses,
//     so restoring the hardcoded "App\\Models\\" prefix turns it red.
//   - checkGateGoArtifactCarriesNoForeignClass is the artifact-level claim. It
//     compiles gin and scans the tree; while gin's render is broken it cannot
//     run, so it registers a SkippedCheck naming the blocker.
//
// Why skipped rather than red: the S3d gate's criterion is "required checks
// executed with zero skipped" — a criterion that presupposes skipped is a
// legal state. A red here would report a regression that does not exist (the
// defect predates this batch and is nobody's implementation error), and a
// silent pass would hide the gap. Skipped is the state that is neither, and it
// closes itself: once the template is fixed the skip disappears and the
// assertion runs. Required is false because a pre-existing, separately-owned
// defect must not block the cutover gate — the check still runs.
func runActionGateVocabChecks(templatesDir, root string, recordPass func(string), recordSkip func(SkippedCheck)) error {
	base := filepath.Join(root, "input")
	checks := []struct {
		id  string
		run func(templatesDir, base string) error
		// required is the check's own required attribution (RFC-0032 §5.2 S2).
		// Only the artifact-level Go check is optional, and for the reason
		// recorded on its skip predicate: a pre-existing, separately-owned
		// template defect must not block the gate. Every other check here is
		// required — a skip they cannot currently produce would still be one
		// that withholds the claim.
		required bool
		// skip, when non-nil, is how this check reports "declared but could
		// not execute" instead of failing. Only the artifact-level Go check
		// carries one.
		skip func(templatesDir, base string) (reason string, blocked bool)
	}{
		{id: "v2.gate_model_class_is_the_targets_declaration", run: checkGateModelClassIsTargetDeclared, required: true},
		{id: "v2.gate_cel_scalars_are_the_targets_declaration", run: checkGateCelScalarsAreTargetDeclared, required: true},
		{id: "v2.gate_vocab_ungoverned_fails_the_build", run: checkGateVocabUngovernedFailsBuild, required: true},
		{id: "v2.gate_go_target_declares_no_foreign_class", run: checkGateGoTargetDeclaresNoForeignClass, required: true},
		{
			id:       "v2.gate_go_artifact_carries_no_foreign_class",
			run:      checkGateGoArtifactCarriesNoForeignClass,
			required: false,
			skip:     goArtifactClaimSkipReason,
		},
	}
	for _, c := range checks {
		if c.skip != nil {
			if reason, blocked := c.skip(templatesDir, base); blocked {
				// No skip channel: report it as a failure rather than
				// swallowing the gap. A caller that cannot record a skip must
				// not receive a silent pass.
				if recordSkip == nil {
					return confError(c.id, fmt.Errorf("cannot run and cannot record the skip: %s", reason))
				}
				recordSkip(SkippedCheck{Check: c.id, Reason: reason, Required: c.required})
				continue
			}
		}
		if err := c.run(templatesDir, base); err != nil {
			return confError(c.id, err)
		}
		recordPass(c.id)
	}
	return nil
}

// ginRenderBlocker is the pre-existing template defect that keeps the Go
// target's artifact unrenderable for this sample. Matched narrowly so a real
// regression of this batch's own claim is never mistaken for it.
const ginRenderBlocker = "tir.Guard"

// checkGateGoTargetDeclaresNoForeignClass: the Go target declares no
// namespaced model class, and its own template surface names none either.
//
// The declaration half goes through Target.ActionModelClass — the compiler's
// own accessor — so a compiler that answered with a hardcoded PHP namespace
// (the defect this batch removes) fails here without any render being needed.
func checkGateGoTargetDeclaresNoForeignClass(templatesDir, _ string) error {
	declared, err := declaredModelClass(templatesDir, gateVocabGoBackend)
	if err != nil {
		return err
	}
	if strings.Contains(declared, `\`) {
		return fmt.Errorf("the Go target resolves rows through the namespaced class %q; a namespaced class is not this target's spelling", declared)
	}
	if declared != "Order" {
		return fmt.Errorf("the Go target declares the model class %q, want the entity's own struct name", declared)
	}
	// The target's own surface: a template that spelled a PHP class would put
	// one in the artifact no matter what the compiler did.
	surface, err := os.ReadFile(filepath.Join(templatesDir, gateVocabGoBackend, "target.yaml"))
	if err != nil {
		return err
	}
	for _, foreign := range []string{"App\\Models", "Eloquent"} {
		if strings.Contains(string(surface), foreign) {
			return fmt.Errorf("the Go target's own manifest names %q; the vocabulary it declares is its own language's", foreign)
		}
	}
	return nil
}

// goArtifactClaimSkipReason reports whether the Go artifact-level claim cannot
// execute, and why.
//
// It is deliberately narrow. `blocked` is true only for the pre-existing
// template defect (ginRenderBlocker): any other compile error — including a
// regression introduced by this batch — returns false, so the claim runs and
// fails loudly instead of being skipped. A skip predicate that matched "the
// compile failed" would swallow exactly the failures it exists to catch.
func goArtifactClaimSkipReason(templatesDir, base string) (string, bool) {
	_, cleanup, err := compileGateBackend(templatesDir, base, gateVocabGoBackend)
	if cleanup != nil {
		defer cleanup()
	}
	if err == nil {
		return "", false
	}
	if !strings.Contains(err.Error(), ginRenderBlocker) {
		return "", false
	}
	return fmt.Sprintf("the Go target cannot render this sample, so its artifact was never produced to scan: %v; the blocker is a pre-existing template defect outside this batch (see reports/S7c-followup-gate-vocab.md §8), and this check resumes covering the claim once it is fixed", err), true
}

// checkGateGoArtifactCarriesNoForeignClass: the Go artifact names no foreign
// class. Blocked today by a pre-existing, separately-owned template defect;
// the runner records it as a skip (see runActionGateVocabChecks) rather than
// letting it pass quietly or fail as a phantom regression.
func checkGateGoArtifactCarriesNoForeignClass(templatesDir, base string) error {
	art, cleanup, err := compileGateBackend(templatesDir, base, gateVocabGoBackend)
	if err != nil {
		return err
	}
	defer cleanup()
	for path, body := range art.files {
		for _, foreign := range []string{"App\\Models", "Eloquent"} {
			if strings.Contains(body, foreign) {
				return fmt.Errorf("%s names %q: the Go artifact carries a foreign language's class name", path, foreign)
			}
		}
	}
	// The gate's registry must still name every unserved contract — the
	// declared gap is honest only while the declaration is rendered.
	if routes, ok := art.file("routes.go"); ok {
		if !strings.Contains(routes, "SCC_UNSUPPORTED") {
			return fmt.Errorf("the Go artifact dropped the sentence admitting it serves no action endpoint; the gap is now silent")
		}
	}
	return nil
}

// gateArtifact is one compiled backend subtree, keyed by slash-relative path.
type gateArtifact struct {
	root  string
	files map[string]string
}

func (a gateArtifact) file(suffix string) (string, bool) {
	for path, body := range a.files {
		if strings.HasSuffix(path, suffix) {
			return body, true
		}
	}
	return "", false
}

// compileGateBackend compiles one input onto one backend target and reads the
// files it produced.
func compileGateBackend(templatesDir, inputDir, target string) (gateArtifact, func(), error) {
	noop := func() {}
	tempRoot, err := os.MkdirTemp("", "scc-gate-vocab-")
	if err != nil {
		return gateArtifact{}, noop, err
	}
	cleanup := func() { _ = os.RemoveAll(tempRoot) }
	outputDir := filepath.Join(tempRoot, "output")
	if _, err := compile.Run(compile.Options{
		InputDir:      inputDir,
		OutputDir:     outputDir,
		TemplatesDir:  templatesDir,
		BackendTarget: target,
		Pipeline:      compile.PipelineV2,
	}); err != nil {
		cleanup()
		return gateArtifact{}, noop, fmt.Errorf("v2 compile onto %s: %w", target, err)
	}
	targets, err := render2.Discover(templatesDir)
	if err != nil {
		cleanup()
		return gateArtifact{}, noop, err
	}
	tg := targets[target]
	if tg == nil || tg.Root == "" {
		cleanup()
		return gateArtifact{}, noop, fmt.Errorf("no v2 target %q with a root under %s", target, templatesDir)
	}
	root := filepath.Join(outputDir, tg.Root)
	files := map[string]string{}
	err = filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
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
		return gateArtifact{}, noop, fmt.Errorf("read %s artifact: %w", target, err)
	}
	if len(files) == 0 {
		cleanup()
		return gateArtifact{}, noop, fmt.Errorf("the compile produced no %s files under %s", target, root)
	}
	return gateArtifact{root: root, files: files}, cleanup, nil
}

// checkGateModelClassIsTargetDeclared: the model class in the artifact comes
// verbatim from the target's own declaration — and changing that declaration
// changes the artifact.
//
// The second half is the one with teeth. Asserting only "the artifact says
// App\Models\X" would hold against a Go constant, because that constant said
// the same thing; the tamper is what separates "read from the declaration"
// from "hardcoded to the right value". It is the closed-set discipline applied
// to a vocabulary value: a new value must change the product.
func checkGateModelClassIsTargetDeclared(templatesDir, base string) error {
	declared, err := declaredModelClass(templatesDir, gateVocabPHPBackend)
	if err != nil {
		return err
	}
	art, cleanup, err := compileGateBackend(templatesDir, base, gateVocabPHPBackend)
	if err != nil {
		return err
	}
	defer cleanup()
	ctrl, ok := art.file("ActionController.php")
	if !ok {
		return fmt.Errorf("the artifact carries no ActionController (files: %s)", strings.Join(sortedGateKeys(art.files), ", "))
	}
	if !strings.Contains(ctrl, declared) {
		return fmt.Errorf("the gate registry does not carry the declared model class %q", declared)
	}

	// The negative: re-spell the declaration and demand the artifact follow.
	// A compiler that ignored the declaration would render the old class and
	// this would pass — so it is the assertion's only falsifier.
	//
	// The anchor is the whole declaration line rather than the class name
	// alone: `model_class` also appears as a *paths* slot, and an anchor that
	// matches two places would rewrite the wrong one and leave the check
	// passing for the wrong reason.
	tampered, remove := tamperTargetManifest(templatesDir, gateVocabPHPBackend,
		`  model_class: "App\\Models\\{entity}"`,
		`  model_class: "App\\Domain\\{entity}"`)
	defer remove()
	if tampered == "" {
		return fmt.Errorf("the laravel manifest's model_class no longer has the shape this negative tampers with; the check would run against the untampered target")
	}
	tamperedArt, tamperedCleanup, err := compileGateBackend(tampered, base, gateVocabPHPBackend)
	if err != nil {
		return fmt.Errorf("the re-spelled target broke the compile instead of the assertion: %w", err)
	}
	defer tamperedCleanup()
	ctrl, ok = tamperedArt.file("ActionController.php")
	if !ok {
		return fmt.Errorf("the re-spelled artifact carries no ActionController")
	}
	if !strings.Contains(ctrl, `App\Domain\`) {
		return fmt.Errorf("the artifact still spells the old class after the declaration changed: the gate does not read the target's model_class\n--- model line ---\n%s",
			firstLineContaining(ctrl, "'model' =>"))
	}
	return nil
}

// checkGateCelScalarsAreTargetDeclared: the CEL coercion scalars in the
// artifact come from the target's declaration, and re-spelling one changes the
// artifact.
//
// The value is picked from the table's own dead zone on purpose. Coercing a
// timestamp as `datetime` would be the interesting-looking choice, but this
// target's CEL runtime applies int|bool|string and falls through anything else
// — so that tamper would change bytes while breaking the gate. The claim under
// test is "the declaration is what reaches the artifact", and a change that
// keeps the artifact valid tests it without conflating it with a second claim.
func checkGateCelScalarsAreTargetDeclared(templatesDir, base string) error {
	art, cleanup, err := compileGateBackend(templatesDir, base, gateVocabPHPBackend)
	if err != nil {
		return err
	}
	defer cleanup()
	ctrl, ok := art.file("ActionController.php")
	if !ok {
		return fmt.Errorf("the artifact carries no ActionController (files: %s)", strings.Join(sortedGateKeys(art.files), ", "))
	}
	if !strings.Contains(ctrl, "'cel_types' => [") {
		return fmt.Errorf("the gate registry carries no cel_types map")
	}
	// At least one coercion must actually be present: an empty map satisfies
	// the line above.
	coercions := 0
	for _, ty := range []string{"integer", "boolean", "string"} {
		if strings.Contains(ctrl, fmt.Sprintf("=> '%s'", coercionSpelling(templatesDir, gateVocabPHPBackend, ty))) {
			coercions++
		}
	}
	if coercions == 0 {
		return fmt.Errorf("no declared coercion spelling reaches the artifact: %s", firstCoercionLine(ctrl))
	}

	// The negative: re-spell one coercion and demand the artifact follow.
	//
	// The anchor must be unique in the file. `integer: int` occurs in BOTH
	// `language.types` (the model cast) and `action.cel_types` (the coercion),
	// and a first-match rewrite would silently change the cast table instead —
	// leaving the artifact untouched and this check passing for the wrong
	// reason (observed: the first version of this negative did exactly that).
	// The anchor below spans the coercion table's own distinctive neighbours,
	// so it can only match inside `cel_types`.
	tampered, remove := tamperTargetManifest(templatesDir, gateVocabPHPBackend,
		"    reference: string\n    integer: int\n",
		"    reference: string\n    integer: string\n")
	defer remove()
	if tampered == "" {
		return fmt.Errorf("the laravel manifest's cel_types no longer has the shape this negative tampers with (the anchor must be unique — `integer: int` also occurs in language.types); the check would run against the untampered target")
	}
	tamperedArt, tamperedCleanup, err := compileGateBackend(tampered, base, gateVocabPHPBackend)
	if err != nil {
		return fmt.Errorf("the re-spelled coercion broke the compile instead of the assertion: %w", err)
	}
	defer tamperedCleanup()
	ctrl, ok = tamperedArt.file("ActionController.php")
	if !ok {
		return fmt.Errorf("the re-spelled artifact carries no ActionController")
	}
	if !strings.Contains(ctrl, "'amount' => 'string'") {
		return fmt.Errorf("the artifact does not coerce the sample's integer field (amount) as string after the declaration changed: the gate does not read the target's cel_types\n--- cel_types line ---\n%s",
			firstCoercionLine(ctrl))
	}
	return nil
}

// checkGateVocabUngovernedFailsBuild: a target that renders the gate but
// declares no model_class fails the build. This is the fail-closed half —
// without it, "read from the declaration" could be satisfied by falling back
// to a convention whenever the declaration is missing, which is the exact
// defect being fixed.
func checkGateVocabUngovernedFailsBuild(templatesDir, base string) error {
	tampered, remove := stripTargetActionSection(templatesDir, gateVocabPHPBackend)
	defer remove()
	if tampered == "" {
		return fmt.Errorf("could not strip the action section; the check would compile the ungoverned target")
	}
	_, cleanup, err := compileGateBackend(tampered, base, gateVocabPHPBackend)
	if cleanup != nil {
		defer cleanup()
	}
	if err == nil {
		return fmt.Errorf("a target that declares no action.model_class compiled an action gate: the gate's row resolution must fail the build, never borrow another target's spelling")
	}
	if !strings.Contains(err.Error(), "action.model_class") {
		return fmt.Errorf("the ungoverned target failed for another reason: %v", err)
	}
	return nil
}

// The Go target's foreign-class claim lives in two registered checks —
// checkGateGoTargetDeclaresNoForeignClass (the declaration, always runnable)
// and checkGateGoArtifactCarriesNoForeignClass (the artifact, blocked by a
// pre-existing template defect). An earlier single merged version of that pair
// was left unregistered on the reasoning that a blocked check should not turn
// actions.x6 permanently red. That reasoning was half right and the conclusion
// wrong: dropping the claim entirely is the silent-gap shape this project
// counts as a false protection. Registering it keeps the blocker visible and
// named, which is what lets the next agent fix it without re-deriving that
// something is missing.

// --- target manifest tampering -----------------------------------------------

// tamperTargetManifest copies the templates tree and rewrites one line of one
// target's manifest.
//
// The anchor must be UNIQUE in the file, and this enforces it: an anchor
// occurring more than once means a first-match rewrite would edit an arbitrary
// one of them, and the negative would then pass (or fail) for a reason that has
// nothing to do with the claim under test. That is not a hypothetical — it is
// how this file's first CEL negative went wrong, silently rewriting
// `language.types` instead of `action.cel_types`.
//
// An empty return means no rewrite happened; callers treat it as an error
// rather than compiling the untampered tree.
func tamperTargetManifest(base, target, old, new string) (string, func()) {
	root, err := copyTreeToTemp(base)
	if err != nil {
		return "", func() {}
	}
	remove := func() { _ = os.RemoveAll(root) }
	path := filepath.Join(root, filepath.FromSlash(target), "target.yaml")
	body, err := os.ReadFile(path)
	if err != nil {
		remove()
		return "", func() {}
	}
	if n := strings.Count(string(body), old); n != 1 {
		remove()
		return "", func() {}
	}
	if err := os.WriteFile(path, []byte(strings.Replace(string(body), old, new, 1)), 0o644); err != nil {
		remove()
		return "", func() {}
	}
	return root, remove
}

// stripTargetActionSection copies the templates tree with one target's whole
// `action:` block removed — the governance gap a target must not be able to
// compile through.
func stripTargetActionSection(base, target string) (string, func()) {
	root, err := copyTreeToTemp(base)
	if err != nil {
		return "", func() {}
	}
	remove := func() { _ = os.RemoveAll(root) }
	path := filepath.Join(root, filepath.FromSlash(target), "target.yaml")
	body, err := os.ReadFile(path)
	if err != nil {
		remove()
		return "", func() {}
	}
	stripped, ok := cutYAMLTopLevelSection(string(body), "action")
	if !ok {
		remove()
		return "", func() {}
	}
	if err := os.WriteFile(path, []byte(stripped), 0o644); err != nil {
		remove()
		return "", func() {}
	}
	return root, remove
}

// cutYAMLTopLevelSection removes a top-level key with its comment header and
// everything indented under it. Reports false when the key is absent, so the
// caller's negative cannot silently degrade into a second positive.
func cutYAMLTopLevelSection(body, key string) (string, bool) {
	lines := strings.Split(body, "\n")
	at := -1
	for i, line := range lines {
		if line == key+":" {
			at = i
			break
		}
	}
	if at < 0 {
		return body, false
	}
	start := at
	for start > 0 && strings.HasPrefix(lines[start-1], "#") {
		start--
	}
	end := at
	for end+1 < len(lines) && (lines[end+1] == "" || strings.HasPrefix(lines[end+1], " ")) {
		end++
	}
	kept := make([]string, 0, len(lines))
	kept = append(kept, lines[:start]...)
	kept = append(kept, lines[end+1:]...)
	return strings.Join(kept, "\n"), true
}

// declaredModelClass renders one target's declared model_class for a probe
// entity, so the assertion reads the declaration rather than restating it.
func declaredModelClass(templatesDir, target string) (string, error) {
	targets, err := render2.Discover(templatesDir)
	if err != nil {
		return "", err
	}
	tg := targets[target]
	if tg == nil {
		return "", fmt.Errorf("no v2 target %q under %s", target, templatesDir)
	}
	class, err := tg.ActionModelClass("Order")
	if err != nil {
		return "", fmt.Errorf("target %s: %w", target, err)
	}
	return class, nil
}

// coercionSpelling reads one entry out of a target's declared coercion table.
func coercionSpelling(templatesDir, target, declaredType string) string {
	targets, err := render2.Discover(templatesDir)
	if err != nil {
		return ""
	}
	tg := targets[target]
	if tg == nil {
		return ""
	}
	return tg.Action.CelTypes[declaredType]
}

func firstCoercionLine(ctrl string) string {
	if line := firstLineContaining(ctrl, "cel_types"); line != "" {
		return line
	}
	return "(no cel_types line)"
}

// firstLineContaining returns the first line of body holding needle, trimmed.
// It is the failure-message half of a check: "the artifact does not say X" is
// only actionable if it also shows what the artifact does say.
func firstLineContaining(body, needle string) string {
	for _, line := range strings.Split(body, "\n") {
		if strings.Contains(line, needle) {
			return strings.TrimSpace(line)
		}
	}
	return ""
}

func sortedGateKeys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// copyTreeToTemp copies a whole templates tree into a temp dir, so a negative
// can perturb a target's declarations without touching the working tree (which
// other agents share).
func copyTreeToTemp(base string) (string, error) {
	root, err := os.MkdirTemp("", "scc-gate-vocab-templates-")
	if err != nil {
		return "", err
	}
	if err := copyTree(base, root); err != nil {
		_ = os.RemoveAll(root)
		return "", err
	}
	return root, nil
}
