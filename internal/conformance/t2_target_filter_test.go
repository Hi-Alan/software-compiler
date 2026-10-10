package conformance

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	render2 "github.com/Alan/SoftwareCompiler/internal/render/v2"
)

// The target filter (T2 batch `targets:`). These cases are the mechanism's own
// negatives: a filter that cannot be observed failing is a filter that might not
// be doing anything at all. Each test below pins one direction of the same
// question — does the runner's answer change when the declaration changes?

// writeScenario writes one scenario file and loads it back through the same
// loader the runner uses, so a test never asserts against a hand-built struct
// the real path would not have produced.
func writeScenario(t *testing.T, body string) *scenarioFile {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "scenario.yaml")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	scenario, err := loadScenarioFile(path)
	if err != nil {
		t.Fatalf("scenario must load: %v", err)
	}
	return scenario
}

const filterableScenario = `name: filterable
steps:
  - request: {method: GET, path: /api/customers}
    expect: {status: 200}
`

// TestScenarioTargetFilterAbsentMeansEveryTarget is the backward-compatibility
// half: a scenario written before the field existed declares no target set and
// must still run on every target. Without this, adding the field would silently
// un-register every already-passing scenario.
func TestScenarioTargetFilterAbsentMeansEveryTarget(t *testing.T) {
	scenario := writeScenario(t, filterableScenario)
	if !scenario.appliesTo("gin") {
		t.Fatal("a scenario with no targets: must apply to every target")
	}
	if !scenario.appliesTo("laravel") {
		t.Fatal("a scenario with no targets: must apply to every target")
	}
	// And an explicitly empty list is the same statement written out loud.
	empty := writeScenario(t, filterableScenario+"targets: []\n")
	if !empty.appliesTo("gin") {
		t.Fatal("targets: [] must mean every target, not none")
	}
}

// TestScenarioTargetFilterSelectsNamedTargets: naming a target selects it, and
// every other target is excluded. The negative is the load-bearing half — a
// matcher that returns true for everything would pass the first assertion.
func TestScenarioTargetFilterSelectsNamedTargets(t *testing.T) {
	scenario := writeScenario(t, filterableScenario+"targets: [gin]\n")
	if !scenario.appliesTo("gin") {
		t.Fatal("a scenario declaring targets: [gin] must apply to gin")
	}
	for _, other := range []string{"laravel", "laravel-cap", "vue-tdesign", ""} {
		if scenario.appliesTo(other) {
			t.Fatalf("target %q must not be selected by targets: [gin]", other)
		}
	}
}

// TestScenarioAppliesToReportsTheReason is what makes a skip explicable rather
// than a bare count: the reason must name the scenario, the targets it asked
// for, and the target that rejected it. A skip whose reason cannot be acted on
// is the "declared and never consumed" shape in report form.
func TestScenarioAppliesToReportsTheReason(t *testing.T) {
	session := &runtimeSession{target: &render2.Target{Name: "gin"}}
	scenario := writeScenario(t, filterableScenario+"targets: [laravel]\n")

	applies, reason := session.scenarioAppliesTo(scenario)
	if applies {
		t.Fatal("a laravel-only scenario must not apply to gin")
	}
	for _, want := range []string{"filterable", "laravel", "gin"} {
		if !strings.Contains(reason, want) {
			t.Fatalf("skip reason %q must name %q", reason, want)
		}
	}
	// And the matching case reports no reason at all.
	if applies, reason := session.scenarioAppliesTo(writeScenario(t, filterableScenario)); !applies || reason != "" {
		t.Fatalf("an applicable scenario must report no skip reason (applies=%v reason=%q)", applies, reason)
	}
}

// TestRuntimeStepTargetFilter: the same field on a prepare step, which is where
// the real cross-target difference lives (one sample's seeds are spelled with
// one target's toolchain).
func TestRuntimeStepTargetFilter(t *testing.T) {
	var everywhere render2.RuntimeStep
	if !everywhere.AppliesTo("gin") || !everywhere.AppliesTo("laravel") {
		t.Fatal("a step with no targets: must apply to every target")
	}
	mine := render2.RuntimeStep{Run: "sqlite3 app.db '…'", Targets: []string{"gin"}}
	if !mine.AppliesTo("gin") {
		t.Fatal("a step declaring targets: [gin] must apply to gin")
	}
	if mine.AppliesTo("laravel") {
		t.Fatal("a step declaring targets: [gin] must not apply to laravel")
	}
	// A multi-target step applies to each of them and to nothing else.
	both := render2.RuntimeStep{Run: "echo", Targets: []string{"gin", "laravel-cap"}}
	for _, name := range []string{"gin", "laravel-cap"} {
		if !both.AppliesTo(name) {
			t.Fatalf("targets: [gin, laravel-cap] must apply to %q", name)
		}
	}
	if both.AppliesTo("laravel") {
		t.Fatal("laravel is not in the declared set and must be excluded")
	}
}

// TestPrepareStepsForFiltersByTarget pins the phase filtering itself — the place
// where a filter that silently returns everything would leave every other test
// above green.
func TestPrepareStepsForFiltersByTarget(t *testing.T) {
	session := &runtimeSession{target: &render2.Target{Name: "gin"}}
	steps := []render2.RuntimeStep{
		{Run: "shared", SaveOutput: "token"},
		{Run: "php artisan tinker", Targets: []string{"laravel", "laravel-cap"}},
		{Run: "sqlite3 app.db", Targets: []string{"gin"}},
	}
	got := session.prepareStepsFor(steps)
	if len(got) != 2 {
		t.Fatalf("gin must run the shared and the gin steps, got %d: %+v", len(got), got)
	}
	if got[0].Run != "shared" || got[1].Run != "sqlite3 app.db" {
		t.Fatalf("wrong steps survived the filter: %+v", got)
	}
	// The session variables a filtered-out step would have saved must not be
	// invented: the surviving step's save_output is intact, and no key from
	// the dropped step appears.
	if got[0].SaveOutput != "token" || got[1].SaveOutput != "" {
		t.Fatalf("filtering must not disturb save_output: %+v", got)
	}
}

// TestScenarioTargetSetSurvivesTheLoader: the field is parsed from YAML, not
// only settable in Go. A struct tag typo would leave every test above green
// while the real scenario files silently kept their old meaning.
func TestScenarioTargetSetSurvivesTheLoader(t *testing.T) {
	scenario := writeScenario(t, filterableScenario+"targets: [gin, laravel]\n")
	if len(scenario.Targets) != 2 {
		t.Fatalf("targets: [gin, laravel] must load as two entries, got %v", scenario.Targets)
	}
	if !scenario.appliesTo("gin") || !scenario.appliesTo("laravel") {
		t.Fatal("both declared targets must apply")
	}
	if scenario.appliesTo("laravel-cap") {
		t.Fatal("an undeclared target must not apply")
	}
}

// TestStepTargetSetSurvivesTheLoader is the same check one level down, on the
// prepare step, loaded through the real target loader rather than a literal.
func TestStepTargetSetSurvivesTheLoader(t *testing.T) {
	dir := t.TempDir()
	manifest := `name: fixture
kind: backend
root: backend
skeleton: skeleton
overlays: overlays
runtime:
  start: echo up
  ready_url: http://127.0.0.1:{{ .Port }}/probe
  prepare:
    - run: echo shared
    - run: echo php-only
      targets: [laravel]
  reset:
    - run: echo reset-gin
      targets: [gin]
`
	if err := os.WriteFile(filepath.Join(dir, "target.v2.yaml"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	target, err := render2.LoadTarget(dir)
	if err != nil {
		t.Fatalf("the manifest must load: %v", err)
	}
	if len(target.Runtime.Prepare) != 2 || len(target.Runtime.Prepare[1].Targets) != 1 {
		t.Fatalf("prepare targets did not survive the loader: %+v", target.Runtime.Prepare)
	}
	if !target.Runtime.Prepare[0].AppliesTo("gin") || target.Runtime.Prepare[1].AppliesTo("gin") {
		t.Fatal("the php-only prepare step must not apply to gin")
	}
	if !target.Runtime.Reset[0].AppliesTo("gin") {
		t.Fatal("a reset step declaring targets: [gin] must apply to gin")
	}
}
