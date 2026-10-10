package conformance

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

// This file is the falsification protocol for RunAnalyticsNegativeCases: it
// proves the runner can go RED, not just green.
//
// A conformance runner that only ever passes is indistinguishable from one that
// checks nothing. So each case below takes the shipped analytics.x6 manifest,
// breaks exactly one thing, and asserts the runner notices. The mutations are
// the three that make a negative-case runner silently useless:
//
//   - a case that no longer asserts its code (the expectation deleted) — the
//     runner must not pass it for free;
//   - a case whose expected code is one nothing raises — the runner must
//     report the mismatch rather than counting it;
//   - a manifest with no cases at all — the runner must refuse rather than
//     "pass" zero checks, which is the false-protection shape the project has
//     already registered nine of.
//
// The full conformance invocation is covered separately; here the runner is
// exercised directly so a failure names the runner rather than the CLI.

// runnerFixture materializes the analytics.x6 base sample and returns a runner
// call against a manifest the caller has mutated.
func runAnalyticsManifest(t *testing.T, mutate func(manifestPath string)) error {
	t.Helper()
	root := repoSuiteDir(t)
	ext := filepath.Join(root, "extensions", "analytics.x6")

	// Copy the whole extension so the shipped manifest is never touched.
	tmp := t.TempDir()
	dst := filepath.Join(tmp, "analytics.x6")
	if err := copyTree(ext, dst); err != nil {
		t.Fatalf("copy extension: %v", err)
	}
	manifest := filepath.Join(dst, "manifest.yaml")
	if mutate != nil {
		mutate(manifest)
	}
	var passed int
	return RunAnalyticsNegativeCases(manifest, filepath.Join(root, "..", "templates"),
		"analytics.x6.negative_patch", func(string) { passed++ })
}

func repoSuiteDir(t *testing.T) string {
	t.Helper()
	// internal/conformance → repo root → conformance
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	return filepath.Join(wd, "..", "..", "conformance")
}

// TestAnalyticsRunnerPassesItsOwnManifest is the positive control: the shipped
// manifest must pass. Without this, a runner that fails everything would
// satisfy the three mutation tests below.
func TestAnalyticsRunnerPassesItsOwnManifest(t *testing.T) {
	if err := runAnalyticsManifest(t, nil); err != nil {
		t.Fatalf("shipped analytics.x6 manifest must pass: %v", err)
	}
}

// TestAnalyticsRunnerFailsWhenACaseAssertsNothing is mutation 1: strip one
// case's expect_codes. The runner must refuse the manifest rather than pass the
// case on "no error was reported".
//
// loadNegativePatchCases already rejects a case with no expect_codes, so the
// failure surfaces as a manifest error. Either way the runner must not pass.
func TestAnalyticsRunnerFailsWhenACaseAssertsNothing(t *testing.T) {
	err := runAnalyticsManifest(t, func(manifestPath string) {
		body := readFileString(t, manifestPath)
		mutated := strings.Replace(body,
			"    expect_codes: [PRES-034]\n", "", 1)
		if mutated == body {
			t.Fatalf("mutation did not apply: anchor not found")
		}
		writeFileString(t, manifestPath, mutated)
	})
	if err == nil {
		t.Fatal("runner passed a case that asserts no code — it would accept any spec")
	}
}

// TestAnalyticsRunnerFailsOnTheWrongExpectedCode is mutation 2: point a case
// at a code nothing raises. The runner must report the mismatch.
//
// This is the mutation that matters most for a registry-driven gate: the point
// of expect_codes is to pin WHICH diagnosis fires, so accepting a different one
// (or none) turns the case into a smoke test.
func TestAnalyticsRunnerFailsOnTheWrongExpectedCode(t *testing.T) {
	err := runAnalyticsManifest(t, func(manifestPath string) {
		body := readFileString(t, manifestPath)
		// PRES-069 is registered but nothing raises it, so no case can expect
		// it. If the runner accepted this, "expected code present" would be
		// satisfied by the registry rather than by the compile.
		mutated := strings.Replace(body,
			"    expect_codes: [PRES-034]\n",
			"    expect_codes: [PRES-069]\n", 1)
		if mutated == body {
			t.Fatalf("mutation did not apply: anchor not found")
		}
		writeFileString(t, manifestPath, mutated)
	})
	if err == nil {
		t.Fatal("runner accepted a case expecting a code nothing raises — " +
			"it is not checking the diagnosis, only that something was reported")
	}
	if !strings.Contains(err.Error(), "PRES-069") {
		t.Errorf("the failure must name the code that was expected, got: %v", err)
	}
}

// TestAnalyticsRunnerRefusesAnEmptyManifest is mutation 3: delete every case.
//
// This is the false-protection shape: a runner with nothing to run "passes",
// so `--extension analytics.x6` would report conformant while checking no
// analytics behavior at all.
func TestAnalyticsRunnerRefusesAnEmptyManifest(t *testing.T) {
	err := runAnalyticsManifest(t, func(manifestPath string) {
		body := readFileString(t, manifestPath)
		idx := strings.Index(body, "tests:")
		if idx < 0 {
			t.Fatalf("no tests: key in the shipped manifest")
		}
		writeFileString(t, manifestPath, body[:idx]+"tests: []\n")
	})
	if err == nil {
		t.Fatal("runner accepted a manifest with zero cases — that is the " +
			"false-protection shape (green, checks nothing)")
	}
	if !strings.Contains(err.Error(), "no negative_patch cases") {
		t.Errorf("failure should say the manifest declares no cases, got: %v", err)
	}
}

// TestAnalyticsRunnerRejectsAnUnreadableManifest keeps the harness honest at
// its own entry: a manifest path that does not exist must be an error, not an
// empty pass.
func TestAnalyticsRunnerRejectsAnUnreadableManifest(t *testing.T) {
	err := RunAnalyticsNegativeCases(
		filepath.Join(t.TempDir(), "does-not-exist.yaml"),
		"templates", "analytics.x6.negative_patch", func(string) {})
	if err == nil {
		t.Fatal("runner accepted a missing manifest")
	}
}

// TestAnalyticsNegativeCodesAreRegistered pins the negative half of the code
// lockstep for the extension: every code a case expects must exist in the
// registry. A case pinning PRES-0xx that nothing registers would fail at the
// code-literal scanner with a confusing message instead of here.
func TestAnalyticsNegativeCodesAreRegistered(t *testing.T) {
	manifest := readFileString(t, filepath.Join(repoSuiteDir(t),
		"extensions", "analytics.x6", "manifest.yaml"))
	for _, code := range expectCodesIn(manifest) {
		if _, ok := diagnostic.Lookup(code); !ok {
			t.Errorf("analytics.x6 expects %s but it is not registered", code)
		}
	}
}

// expectCodesIn extracts the expect_codes entries from a manifest body without
// pulling in a YAML dependency: the extension's manifest declares them as flat
// `expect_codes: [X, Y]` lines.
func expectCodesIn(manifest string) []string {
	var out []string
	for _, line := range strings.Split(manifest, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "expect_codes:") {
			continue
		}
		inner := strings.TrimSpace(strings.TrimPrefix(line, "expect_codes:"))
		inner = strings.TrimPrefix(inner, "[")
		inner = strings.TrimSuffix(inner, "]")
		for _, part := range strings.Split(inner, ",") {
			part = strings.TrimSpace(part)
			if part != "" {
				out = append(out, part)
			}
		}
	}
	return out
}

func readFileString(t *testing.T, path string) string {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", filepath.Base(path), err)
	}
	return string(body)
}

func writeFileString(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("write %s: %v", filepath.Base(path), err)
	}
}
