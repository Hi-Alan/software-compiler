package conformance

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"

	"github.com/Alan/SoftwareCompiler/internal/compile"
	wirepkg "github.com/Alan/SoftwareCompiler/internal/projection/wire"
	render2 "github.com/Alan/SoftwareCompiler/internal/render/v2"
	"gopkg.in/yaml.v3"
)

// The T1/T2 target layers (task T12a). The T0 layer — everything target
// independent — is the rest of this package; checks recorded here carry the
// `t1.` / `t2.` ID prefixes the report splits the three tiers by.
//
// The governing rule is the one the task text repeats: the runner executes
// and judges, the *target* declares. Every toolchain command lives in
// target.yaml's `verify:` / `runtime:` sections; nothing in this package
// names a language tool. A check whose toolchain is unavailable is recorded
// as skipped — never as a pass, never silently — and a required check's skip
// stays visible, because the S3d cutover gate demands zero skipped required
// checks.

// SkippedCheck records one check that did not actually execute because the
// environment lacks what the target declared. A skip is neither a pass nor a
// failure; the report surfaces the count, the reason and whether the check is
// required, so the S3d gate "required checks executed with zero skipped" is
// decidable.
type SkippedCheck struct {
	Check    string `json:"check"`
	Reason   string `json:"reason"`
	Required bool   `json:"required"`
}

// NotRunCheck records one layer block that the manifest deliberately switched
// off, so no check was requested for it (RFC-0032 §5.1/§5.4). It is neither a
// pass nor a skip: a `scenarios: false` entry that is merely absent from the
// pass/skip tally would report "zero skipped, zero failed" while its behavior
// coverage is zero.
//
// Check carries both identity axes S6 requires: the ID prefix names the tier
// (RFC-0032 §4.1 T1) and the suffix names the targets.yaml entry.
type NotRunCheck struct {
	Check  string `json:"check"`
	Reason string `json:"reason"`
	// Required marks the not_run as a declared coverage gap: the entry is
	// mandatory, yet the manifest disabled the block.
	Required bool `json:"required"`
}

// notRunChecks derives the blocks one entry switches off. Pure by design: it
// takes no compile result and touches no toolchain, so the same rule that the
// runner applies can be pinned against the checked-in targets.yaml in a test.
func (e targetEntry) notRunChecks() []NotRunCheck {
	if e.Scenarios {
		return nil
	}
	return []NotRunCheck{{
		Check:    "t2.behavior." + e.ID,
		Reason:   "manifest declares scenarios: false; the T2 block was not requested",
		Required: e.Required,
	}}
}

// targetsManifest is conformance/targets.yaml: the registration list of the
// per-target-layer checks. Samples are named relative to the repository root
// (the directory `scc conformance` runs from), matching examples.sh.
type targetsManifest struct {
	Extension string        `yaml:"extension"`
	Targets   []targetEntry `yaml:"targets"`
}

// targetEntry is one registration: a sample compiled through the v2 pipeline
// onto an explicit target pair, then verified through the targets' own
// declared checks.
type targetEntry struct {
	ID string `yaml:"id"`
	// Sample is the input directory (relative to the repo root).
	Sample string `yaml:"sample"`
	// Backend / Frontend are the v2 target IDs the sample renders with.
	// The v2 pipeline renders only on an explicit request, so both are
	// required — a scenario run without the frontend tree would silently
	// exercise half the wire contract.
	Backend  string `yaml:"backend"`
	Frontend string `yaml:"frontend"`
	// VerifyTargets names the targets (by v2 manifest `name`) whose verify
	// sections execute against this compile. A name that is neither the
	// entry's backend nor frontend is a manifest error: the runner must not
	// execute a target's checks that this compile did not produce.
	VerifyTargets []string `yaml:"verify_targets"`
	// Required marks the whole entry as mandatory for the S3d gate.
	Required bool `yaml:"required"`
	// Scenarios, when true, runs the sample's scenarios/*.yaml through the
	// target's runtime section (T2).
	Scenarios bool `yaml:"scenarios"`
	// OnceAbi, when true, extracts the backend target's declared once-ABI
	// subset and compares it against the entry's golden
	// (conformance/goldens/targets/<id>.once-abi.json). A target with no
	// abi-declaring once entry produces no check.
	OnceAbi bool `yaml:"once_abi"`
}

// errVerifyToolMissing marks the one legitimate skip cause in the verify
// runner: the toolchain the target declared is not available in this
// environment. Every other verification failure is a real failure.
var errVerifyToolMissing = errors.New("declared verify tool is not available")

// runTargetsLayer executes the targets manifest's entries. It is called by
// Run when the targets.x6 extension is requested. recordPass receives the
// checks that actually executed and passed; recordSkip receives the ones that
// could not, with the reason; recordNotRun receives the blocks the manifest
// switched off, before execution starts, so the report can never mistake them
// for a clean zero.
func runTargetsLayer(opts Options, recordPass func(string), recordSkip func(SkippedCheck), recordNotRun func(NotRunCheck)) error {
	manifestPath := filepath.Join(opts.SuiteDir, "targets.yaml")
	body, err := os.ReadFile(manifestPath)
	if err != nil {
		return confError("targets.manifest", err)
	}
	var manifest targetsManifest
	if err := yaml.Unmarshal(body, &manifest); err != nil {
		return confError("targets.manifest", fmt.Errorf("parse %s: %w", manifestPath, err))
	}
	seen := map[string]bool{}
	for _, entry := range manifest.Targets {
		if entry.ID == "" {
			return confError("targets.manifest", fmt.Errorf("%s: a targets entry is missing its id", manifestPath))
		}
		if seen[entry.ID] {
			return confError("targets.manifest", fmt.Errorf("%s: duplicate targets entry %q", manifestPath, entry.ID))
		}
		seen[entry.ID] = true
		if entry.Sample == "" || entry.Backend == "" || entry.Frontend == "" {
			return confError("targets.manifest", fmt.Errorf("%s: entry %q must declare sample, backend and frontend", manifestPath, entry.ID))
		}
		if _, err := os.Stat(entry.Sample); err != nil {
			return confError("targets.manifest", fmt.Errorf("entry %q sample %s: %w", entry.ID, entry.Sample, err))
		}
		for _, name := range entry.VerifyTargets {
			if name != entry.Backend && name != entry.Frontend {
				return confError("targets.manifest",
					fmt.Errorf("entry %q names verify target %q, which is neither its backend (%q) nor frontend (%q) — this compile did not produce that target's artifact",
						entry.ID, name, entry.Backend, entry.Frontend))
			}
		}
		for _, notRun := range entry.notRunChecks() {
			recordNotRun(notRun)
		}
		if err := runTargetEntry(opts, entry, recordPass, recordSkip); err != nil {
			return confError("targets."+entry.ID, err)
		}
	}
	return nil
}

// runTargetEntry compiles one entry and executes its declared target-layer
// checks: the T1 verify sections first (a broken artifact would make every
// behavioral claim after it meaningless), then the T2 scenarios.
func runTargetEntry(opts Options, entry targetEntry, recordPass func(string), recordSkip func(SkippedCheck)) error {
	outputDir, err := os.MkdirTemp("", "scc-targets-out-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(outputDir)
	outputDir = filepath.Join(outputDir, "output")

	result, err := compile.Run(compile.Options{
		InputDir:       entry.Sample,
		OutputDir:      outputDir,
		TemplatesDir:   opts.TemplatesDir,
		BackendTarget:  entry.Backend,
		FrontendTarget: entry.Frontend,
		Pipeline:       compile.PipelineV2,
	})
	if err != nil {
		return fmt.Errorf("v2 compile failed: %w", err)
	}

	targets, err := render2.Discover(templatesDirOr(opts))
	if err != nil {
		return err
	}
	for _, name := range sortedUnique(entry.VerifyTargets) {
		target, ok := targets[name]
		if !ok {
			return fmt.Errorf("no v2 target %q under %s (discovered: %s)", name, templatesDirOr(opts), strings.Join(render2.Names(targets), ", "))
		}
		if target.Root == "" {
			return fmt.Errorf("target %q declares no root; nowhere to run its verify checks", name)
		}
		workDir := filepath.Join(outputDir, target.Root)
		if _, err := os.Stat(workDir); err != nil {
			return fmt.Errorf("target %q produced no %s subtree: %w", name, target.Root, err)
		}
		for _, check := range target.Verify {
			id := fmt.Sprintf("t1.target_verify.%s.%s.%s", entry.ID, target.Name, check.Name)
			if err := runVerifyCheck(check, workDir); err != nil {
				if errors.Is(err, errVerifyToolMissing) {
					recordSkip(SkippedCheck{Check: id, Reason: err.Error(), Required: entry.Required || check.Required})
					continue
				}
				return fmt.Errorf("%s: %w", id, err)
			}
			recordPass(id)
		}
	}
	if entry.Scenarios {
		if err := runEntryScenarios(entry, result, targets, outputDir, recordPass, recordSkip); err != nil {
			return err
		}
	}
	if entry.OnceAbi {
		if err := runOnceAbiChecks(opts.SuiteDir, entry, result, targets, recordPass); err != nil {
			return err
		}
	}
	return nil
}

// runEntryScenarios is the T2 half of one entry: the backend target's
// runtime section hosts a session, and every scenario file in the sample's
// scenarios/ directory runs against it, each preceded by the declared reset.
func runEntryScenarios(entry targetEntry, result *compile.Result, targets map[string]*render2.Target, outputDir string, recordPass func(string), recordSkip func(SkippedCheck)) error {
	backend := targets[entry.Backend]
	if backend == nil {
		return fmt.Errorf("scenario run: backend target %q not discovered", entry.Backend)
	}
	if backend.Runtime == nil {
		// A target that declares no runtime has no service to drive. That is a
		// declared coverage gap, not a defect in the generated artifact: record
		// it as a skip for the whole T2 block so the report cannot read as a
		// clean zero (RFC-0032 §5.2 S6).
		recordSkip(SkippedCheck{
			Check:    "t2.behavior." + entry.ID,
			Reason:   fmt.Sprintf("target %s declares no runtime section, so the entry's T2 block was not executed", entry.Backend),
			Required: entry.Required,
		})
		return nil
	}
	if result.Projection == nil || result.Projection.Wire == nil {
		return fmt.Errorf("scenario run: the compile produced no wire contract; keyset assertions have no source")
	}
	contract, ok := result.Projection.Wire.(*wirepkg.Contract)
	if !ok {
		return fmt.Errorf("scenario run: the projection's wire section is not a *wire.Contract (got %T)", result.Projection.Wire)
	}
	workDir := filepath.Join(outputDir, backend.Root)
	session, err := newRuntimeSession(backend, workDir)
	if err != nil {
		return err
	}
	defer session.stop()
	if err := session.start(); err != nil {
		if runtimePrerequisite(err) {
			recordSkip(SkippedCheck{
				Check:    "t2.behavior." + entry.ID,
				Reason:   "runtime prerequisites are unavailable: " + err.Error(),
				Required: entry.Required,
			})
			return nil
		}
		return fmt.Errorf("runtime start: %w", err)
	}
	scenarioDir := filepath.Join(entry.Sample, "scenarios")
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
	var scenarios []*scenarioFile
	for _, name := range names {
		// smoke.yaml is the derived-scenario matrix, not a scenario itself.
		if name == "smoke.yaml" {
			continue
		}
		scenario, err := loadScenarioFile(filepath.Join(scenarioDir, name))
		if err != nil {
			return err
		}
		scenarios = append(scenarios, scenario)
	}
	// The derived smoke scenarios (T12a): the wire contract and the smoke
	// matrix (scenarios/smoke.yaml — the sample's independent authorization
	// and seed declarations) generate the per-entity read/missing-required
	// scenarios. They run alongside the handwritten ones.
	if result.BackendV2 == nil {
		return fmt.Errorf("scenarios: the compile produced no backend TIR; the derived scenarios have no source")
	}
	matrix, err := loadSmokeMatrix(filepath.Join(scenarioDir, "smoke.yaml"))
	if err != nil {
		return err
	}
	if matrix != nil {
		// The derived requests mount where the target says: its own
		// transport join, not a second spelling of the prefix.
		derived, err := deriveSmokeScenarios(matrix, contract, result.BackendV2, backend.TransportURL)
		if err != nil {
			return err
		}
		scenarios = append(scenarios, derived...)
	}
	for _, scenario := range scenarios {
		id := fmt.Sprintf("t2.behavior.%s.%s", entry.ID, scenario.Name)
		// A scenario that declares a target set this compile did not produce
		// is skipped and counted as skipped — never as a pass, and never
		// executed against a database its seeds never reached.
		if applies, reason := session.scenarioAppliesTo(scenario); !applies {
			recordSkip(SkippedCheck{Check: id, Reason: reason, Required: entry.Required})
			continue
		}
		if err := session.runScenario(scenario, contract); err != nil {
			return fmt.Errorf("%s: %w", id, err)
		}
		recordPass(id)
	}
	return nil
}

// runVerifyCheck executes one declared T1 check. The commands run inside the
// target's artifact subtree; an image check runs the whole step sequence in
// one container so state built by an earlier step (a vendor directory, a
// generated key) survives into the later ones.
func runVerifyCheck(check render2.VerifyCheck, workDir string) error {
	if check.Image != "" {
		return runVerifyCheckInImage(check, workDir)
	}
	var lastStdout string
	for i, step := range check.Steps {
		last := i == len(check.Steps)-1
		stdout, exitCode, output, err := runVerifyCommand(step.Run, workDir, nil)
		if err != nil {
			if errors.Is(err, errVerifyToolMissing) {
				return fmt.Errorf("%w (command: %s)", errVerifyToolMissing, firstToken(step.Run))
			}
			return fmt.Errorf("step %d (%s) could not run: %v", i, step.Run, err)
		}
		want := 0
		if last {
			want = check.ExpectExit
		}
		if exitCode != want {
			return fmt.Errorf("step %d (%s) exited %d, want %d\n%s", i, step.Run, exitCode, want, tailOf(output))
		}
		lastStdout = stdout
	}
	if check.ExpectStdout != "" {
		re, err := regexp.Compile(check.ExpectStdout)
		if err != nil {
			return fmt.Errorf("expect_stdout is not a valid RE2: %w", err)
		}
		if !re.MatchString(lastStdout) {
			return fmt.Errorf("stdout does not match %q (got: %s)", check.ExpectStdout, tailOf(lastStdout))
		}
	}
	return nil
}

// runVerifyCheckInImage runs the check's whole step sequence in one container
// invocation: `step1 && step2 && ...`. The && chain enforces the invariant
// that only the final step may exit with a non-zero expectation, and the
// container's exit code is therefore the final step's.
func runVerifyCheckInImage(check render2.VerifyCheck, workDir string) error {
	if !execAvailable("docker") {
		return fmt.Errorf("%w (docker not on PATH; image %s requested by the target)", errVerifyToolMissing, check.Image)
	}
	if !imageExists(check.Image) {
		return fmt.Errorf("%w (image %s not present locally; build it first — the runner does not pull or build)", errVerifyToolMissing, check.Image)
	}
	joined := make([]string, 0, len(check.Steps))
	for _, step := range check.Steps {
		joined = append(joined, step.Run)
	}
	script := strings.Join(joined, " && ")
	args := []string{"run", "--rm", "-v", workDir + ":/app", "-w", "/app", check.Image, "sh", "-c", script}
	cmd := exec.Command("docker", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err != nil {
		if exitCodeOf(err) == check.ExpectExit {
			// The only legal non-zero outcome: the final step's declared one.
		} else if isSIGKILL(err) {
			// A container killed by SIGKILL (exit status 137) is the canonical
			// signature of the OOM killer. This is an environment/resource
			// problem — NOT a defect in the generated artifact — so we must
			// say so explicitly, otherwise the failure reads like a product bug
			// and wastes a whole diagnosis cycle (see actions.x6 137 incident).
			return fmt.Errorf("image %s: container killed by SIGKILL (exit status 137) — almost certainly the OOM killer.\n"+
				"The verify container runs inside the OrbStack Linux VM (Total Memory ~15.66GiB), not the macOS host.\n"+
				"A full `composer install` (Laravel 12 dependency tree) can spike past the VM's free memory when other\n"+
				"containers/services are occupying the VM. Mitigations, in order of preference:\n"+
				"  1. stop unrelated containers before conformance: docker stop <other-containers>\n"+
				"  2. raise the OrbStack VM memory limit (Settings -> Resources)\n"+
				"  3. pre-bake vendor/ into the acceptance image so `composer install` is skipped\n"+
				"Underlying error: %v", check.Image, err)
		} else {
			return fmt.Errorf("image %s: %v\n%s", check.Image, err, tailOf(stderr.String()))
		}
	}
	if check.ExpectStdout != "" {
		re, err := regexp.Compile(check.ExpectStdout)
		if err != nil {
			return fmt.Errorf("expect_stdout is not a valid RE2: %w", err)
		}
		if !re.MatchString(stdout.String()) {
			return fmt.Errorf("stdout does not match %q (got: %s)", check.ExpectStdout, tailOf(stdout.String()))
		}
	}
	return nil
}

// runVerifyCommand runs one shell command in dir, with extra environment.
// Before running it answers the skip question honestly: the declared tool
// must exist. The first token's PATH lookup decides; a shell builtin falls
// back to `command -v` inside a shell, so `test` and friends are not mistaken
// for a missing toolchain.
//
// Returns the command's stdout, its exit code, and its combined output for
// the failure report. The error is non-nil only when the command could not
// run at all — a non-zero exit is a value, not an error.
func runVerifyCommand(commandLine, dir string, env []string) (stdout string, exitCode int, output string, err error) {
	token := firstToken(commandLine)
	if token != "" {
		if _, lookErr := exec.LookPath(token); lookErr != nil {
			probe := exec.Command("/bin/sh", "-c", "command -v "+shellQuote(token))
			probe.Dir = dir
			if probeErr := probe.Run(); probeErr != nil {
				return "", -1, "", fmt.Errorf("%w: %s", errVerifyToolMissing, token)
			}
		}
	}
	cmd := exec.Command("/bin/sh", "-c", commandLine)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	var stdoutBuf, outputBuf bytes.Buffer
	cmd.Stdout = &stdoutBuf
	cmd.Stderr = &outputBuf
	runErr := cmd.Run()
	output = outputBuf.String()
	if runErr == nil {
		return stdoutBuf.String(), 0, output, nil
	}
	var exitErr *exec.ExitError
	if errors.As(runErr, &exitErr) {
		return stdoutBuf.String(), exitErr.ExitCode(), output, nil
	}
	return stdoutBuf.String(), -1, output, runErr
}

func execAvailable(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

func imageExists(image string) bool {
	return exec.Command("docker", "image", "inspect", image).Run() == nil
}

func firstToken(commandLine string) string {
	fields := strings.Fields(commandLine)
	if len(fields) == 0 {
		return ""
	}
	return fields[0]
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'"
}

// exitCodeOf extracts a command's exit code; a non-exit error (the command
// never ran) reports -1 so it can never equal a declared expectation.
func exitCodeOf(err error) int {
	if err == nil {
		return 0
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return exitErr.ExitCode()
	}
	return -1
}

// isSIGKILL reports whether err comes from a process killed by SIGKILL
// (signal 9), reported by the shell/Go as "exit status 137" (128+9).
// exitCodeOf returns -1 in this case (Go's ExitCode() is -1 on signal), so we
// must inspect the signal directly, with the error-string form as a fallback.
func isSIGKILL(err error) bool {
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		return false
	}
	if ws, ok := exitErr.Sys().(syscall.WaitStatus); ok {
		return ws.Signal() == syscall.SIGKILL
	}
	return strings.Contains(err.Error(), "exit status 137")
}

func tailOf(s string) string {
	s = strings.TrimRight(s, "\n")
	if s == "" {
		return "(no output)"
	}
	lines := strings.Split(s, "\n")
	if len(lines) > 40 {
		lines = lines[len(lines)-40:]
	}
	return strings.Join(lines, "\n")
}

func sortedUnique(values []string) []string {
	out := append([]string(nil), values...)
	sort.Strings(out)
	uniq := out[:0]
	for i, v := range out {
		if i == 0 || v != out[i-1] {
			uniq = append(uniq, v)
		}
	}
	return uniq
}

func templatesDirOr(opts Options) string {
	if opts.TemplatesDir == "" {
		return "templates"
	}
	return opts.TemplatesDir
}
