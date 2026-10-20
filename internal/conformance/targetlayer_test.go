package conformance

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	render2 "github.com/Alan/SoftwareCompiler/internal/render/v2"
)

// The verify runner's negative cases (plan discipline 4: every new mechanism
// ships with a negative that proves its assertions bite). Each test builds a
// throwaway artifact directory; no compile, no toolchain, no docker.

func verifyWorkDir(t *testing.T) string {
	t.Helper()
	return t.TempDir()
}

// TestVerifyCheckPassesOnDeclaredOutcome pins the happy path: a command that
// exits cleanly and a stdout matcher that its output satisfies.
func TestVerifyCheckPassesOnDeclaredOutcome(t *testing.T) {
	dir := verifyWorkDir(t)
	check := render2.VerifyCheck{
		Name:  "probe",
		Steps: []render2.VerifyStep{{Run: "echo hello"}},
	}
	if err := runVerifyCheck(check, dir); err != nil {
		t.Fatalf("plain check should pass: %v", err)
	}
	check.ExpectStdout = "hel+o"
	if err := runVerifyCheck(check, dir); err != nil {
		t.Fatalf("matching expect_stdout should pass: %v", err)
	}
}

// TestVerifyCheckRejectsWrongStdoutExpectation is the negative that proves
// the stdout matcher bites: a deliberately wrong regex must fail the check,
// not pass vacuously.
func TestVerifyCheckRejectsWrongStdoutExpectation(t *testing.T) {
	dir := verifyWorkDir(t)
	check := render2.VerifyCheck{
		Name:         "probe",
		Steps:        []render2.VerifyStep{{Run: "echo hello"}},
		ExpectStdout: "goodbye",
	}
	if err := runVerifyCheck(check, dir); err == nil {
		t.Fatal("a wrong expect_stdout must fail the check")
	}
}

// TestVerifyCheckRejectsWrongExitExpectation is the exit-code negative: an
// expectation the command does not produce must fail.
func TestVerifyCheckRejectsWrongExitExpectation(t *testing.T) {
	dir := verifyWorkDir(t)
	check := render2.VerifyCheck{
		Name:       "probe",
		Steps:      []render2.VerifyStep{{Run: "echo hello"}},
		ExpectExit: 3,
	}
	if err := runVerifyCheck(check, dir); err == nil {
		t.Fatal("a wrong expect_exit must fail the check")
	}
	check.Steps = []render2.VerifyStep{{Run: "exit 3"}}
	check.ExpectExit = 3
	if err := runVerifyCheck(check, dir); err != nil {
		t.Fatalf("a command matching the declared exit must pass: %v", err)
	}
}

// TestVerifyCheckRejectsFailingIntermediateStep: only the final step may
// carry a non-zero expectation; an earlier failure must stop the check.
func TestVerifyCheckRejectsFailingIntermediateStep(t *testing.T) {
	dir := verifyWorkDir(t)
	check := render2.VerifyCheck{
		Name: "probe",
		Steps: []render2.VerifyStep{
			{Run: "exit 1"},
			{Run: "echo unreachable"},
		},
	}
	err := runVerifyCheck(check, dir)
	if err == nil {
		t.Fatal("a failing intermediate step must fail the check")
	}
	if !strings.Contains(err.Error(), "exit 1") {
		t.Fatalf("failure should name the failing step: %v", err)
	}
}

// TestVerifyCheckSkipsMissingTool pins the honest-skip path: a declared
// toolchain the environment does not have returns errVerifyToolMissing —
// which the runner records as skipped, never as a failure and never as a
// pass.
func TestVerifyCheckSkipsMissingTool(t *testing.T) {
	dir := verifyWorkDir(t)
	check := render2.VerifyCheck{
		Name:  "probe",
		Steps: []render2.VerifyStep{{Run: "scc-no-such-tool-xyz --version"}},
	}
	err := runVerifyCheck(check, dir)
	if !errors.Is(err, errVerifyToolMissing) {
		t.Fatalf("missing tool must map to the skip cause, got: %v", err)
	}
}

// TestVerifyImageCheckSkipsWithoutImage pins the image path's skip: a
// container image that is not present locally is a skip, and the runner does
// not pull or build. (If docker itself is absent the same skip fires; both
// are environment gaps the report must show.)
func TestVerifyImageCheckSkipsWithoutImage(t *testing.T) {
	dir := verifyWorkDir(t)
	check := render2.VerifyCheck{
		Name:  "probe",
		Image: "scc-acceptance-image-that-does-not-exist:tests",
		Steps: []render2.VerifyStep{{Run: "echo hello"}},
	}
	err := runVerifyCheck(check, dir)
	if !errors.Is(err, errVerifyToolMissing) {
		t.Fatalf("missing image must map to the skip cause, got: %v", err)
	}
}

// TestVerifyCheckRunsInArtifactDir pins the "executed against the artifact"
// semantics: a check that proves a generated file exists must see the
// target's root subtree, not the runner's cwd.
func TestVerifyCheckRunsInArtifactDir(t *testing.T) {
	dir := verifyWorkDir(t)
	if err := os.WriteFile(filepath.Join(dir, "composer.json"), []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	check := render2.VerifyCheck{
		Name:  "probe",
		Steps: []render2.VerifyStep{{Run: "test -f composer.json"}},
	}
	if err := runVerifyCheck(check, dir); err != nil {
		t.Fatalf("check should see the artifact directory: %v", err)
	}
	// And the negative direction: a missing artifact file must fail.
	check.Steps = []render2.VerifyStep{{Run: "test -f absent.txt"}}
	if err := runVerifyCheck(check, dir); err == nil {
		t.Fatal("a missing artifact file must fail the check")
	}
}

// TestTargetsManifestRejectsForeignVerifyTarget: a registration that names a
// verify target outside its own backend/frontend pair is a manifest error —
// the runner must not execute a target's checks over an artifact the compile
// did not produce.
func TestTargetsManifestRejectsForeignVerifyTarget(t *testing.T) {
	root := t.TempDir()
	suite := filepath.Join(root, "suite")
	if err := os.MkdirAll(suite, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "sample"), 0o755); err != nil {
		t.Fatal(err)
	}
	manifest := `extension: targets.x6
targets:
  - id: bad
    sample: ` + filepath.Join(root, "sample") + `
    backend: laravel
    frontend: vue-tdesign
    verify_targets: [laravel-cap]
`
	if err := os.WriteFile(filepath.Join(suite, "targets.yaml"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	err := runTargetsLayer(Options{SuiteDir: suite, TemplatesDir: "templates"},
		func(string) {}, func(SkippedCheck) {}, func(NotRunCheck) {})
	if err == nil {
		t.Fatal("a foreign verify target must be rejected")
	}
	if !strings.Contains(err.Error(), "verify target") {
		t.Fatalf("error should name the verify-target rule: %v", err)
	}
}

// TestTierOfCheck pins the three-tier classification the report splits on.
func TestTierOfCheck(t *testing.T) {
	if got := tierOfCheck("positive.normalize"); got != 0 {
		t.Errorf("T0 default wrong: %d", got)
	}
	if got := tierOfCheck("t1.target_verify.crm.laravel.build_and_routes"); got != 1 {
		t.Errorf("T1 prefix wrong: %d", got)
	}
	if got := tierOfCheck("t2.behavior.crm.read_smoke"); got != 2 {
		t.Errorf("T2 prefix wrong: %d", got)
	}
}
