package conformance

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/analytics"
)

// This file is the falsification protocol for RunAnalyticsArtifactCases: it
// proves the byte comparison can go RED, not just green.
//
// The negative runner's own protocol (analytics_test.go) established that a
// diagnostic assertion can be made useless by deleting it. The artifact
// runner has the same exposure from the other side: a golden that is written
// and then never compared, or compared with something that always returns
// true, reports conformance while the lowering is free to emit any statement at
// all. The project has already shipped one never-compared golden; these are
// the checks that make a second one impossible here.

// runAnalyticsArtifactManifest materializes the analytics.x6 extension, lets
// the caller mutate the input sample, and runs the artifact runner against it.
//
// The copy is not optional: mutating the shipped sample in place would make the
// mutation permanent the first time a test failed to restore it, and the next
// run would then be comparing goldens against a sample nobody wrote.
func runAnalyticsArtifactManifest(t *testing.T, mutate func(inputDir string)) (int, error) {
	t.Helper()
	root := repoSuiteDir(t)
	ext := filepath.Join(root, "extensions", "analytics.x6")

	tmp := t.TempDir()
	dst := filepath.Join(tmp, "analytics.x6")
	if err := copyTree(ext, dst); err != nil {
		t.Fatalf("copy extension: %v", err)
	}
	if mutate != nil {
		mutate(filepath.Join(dst, "input"))
	}
	passed := 0
	err := RunAnalyticsArtifactCases(filepath.Join(dst, "manifest.yaml"),
		filepath.Join(root, "..", "templates"), "analytics.x6.artifact",
		func(string) { passed++ })
	return passed, err
}

// TestAnalyticsArtifactRunnerPassesItsOwnGoldens is the positive control.
// Without it, a runner that fails everything would satisfy every mutation
// below.
func TestAnalyticsArtifactRunnerPassesItsOwnGoldens(t *testing.T) {
	passed, err := runAnalyticsArtifactManifest(t, nil)
	if err != nil {
		t.Fatalf("shipped analytics.x6 artifacts must match their goldens: %v", err)
	}
	// One check per artifact, and the base sample yields one SQL file per query
	// per dialect plus the four host/authoring JSON artifacts (manifest,
	// catalog, and the two S7b host artifacts slots + projection) and the
	// per-app skill. A count that stopped tracking the artifacts would mean
	// files are silently going uncompared.
	//
	// The floor tracks the corpus: 16 queries × 2 dialects = 32 SQL, plus
	// analytics.json + catalog.json + analytics.slots.json +
	// analytics.projection.json + the skill = 37. It is a FLOOR, so adding an
	// artifact keeps it green; dropping one below it goes red.
	if passed < 37 {
		t.Fatalf("runner compared %d artifact(s); the base sample yields at least 37 "+
			"(per-query SQL × 2 dialects + 4 JSON artifacts + 1 skill)", passed)
	}
}

// TestAnalyticsArtifactGoldenGoesRedOnAMutatedMeasure is THE test.
//
// It changes one measure — `count` becomes `count_distinct` over the same
// field — which is a declaration the validator accepts and the authorization
// pass has no reason to refuse. Nothing in the compile half can notice: the
// diagnostic layer is, by construction, blind to it. The only thing that can
// notice is the emitted bytes.
//
// The expectation is a failure that NAMES the file and the line, because a
// runner that returned a generic error would still have "gone red" for the
// wrong reason — a broken harness rather than a diff.
func TestAnalyticsArtifactGoldenGoesRedOnAMutatedMeasure(t *testing.T) {
	_, err := runAnalyticsArtifactManifest(t, func(inputDir string) {
		path := filepath.Join(inputDir, "analysis.yaml")
		body := readFileString(t, path)
		mutated := strings.Replace(body,
			"      - { name: visit_count, agg: count }\n    order: key_asc",
			"      - { name: visit_count, agg: count_distinct, field: status }\n    order: key_asc", 1)
		if mutated == body {
			t.Fatalf("mutation did not apply: anchor not found in %s", path)
		}
		writeFileString(t, path, mutated)
	})
	if err == nil {
		t.Fatal("runner passed after a measure changed from count to count_distinct — " +
			"the golden is not being compared, or is compared by something that always succeeds")
	}
	msg := err.Error()
	// The failure must be a DIFF, not a harness error. A missing golden, an
	// unreadable sample, or a compile that stopped working would all also make
	// this test pass while telling us nothing about the comparison.
	for _, want := range []string{"visits_by_status.sqlite.sql", "first difference at"} {
		if !strings.Contains(msg, want) {
			t.Errorf("failure must name %q so it is attributable to a diff, got: %v", want, msg)
		}
	}
}

// TestAnalyticsArtifactGoldenGoesRedOnAMutatedFilter is the same falsification
// on the OTHER half of the lowering: the measure's scope filter.
//
// The two mutations guard against opposite halves of the same blindness. The
// measure mutation proves the aggregate spelling is compared; the filter
// mutation proves the guard folded into the aggregate is compared. A lowering
// that dropped every filter would pass the first test and fail this one.
func TestAnalyticsArtifactGoldenGoesRedOnAMutatedFilter(t *testing.T) {
	_, err := runAnalyticsArtifactManifest(t, func(inputDir string) {
		path := filepath.Join(inputDir, "analysis.yaml")
		body := readFileString(t, path)
		mutated := strings.Replace(body, "values: [done]", "values: [done, lost]", 1)
		if mutated == body {
			t.Fatalf("mutation did not apply: anchor not found in %s", path)
		}
		writeFileString(t, path, mutated)
	})
	if err == nil {
		t.Fatal("runner passed after a measure filter's value set changed — " +
			"the filter is bound as a parameter, so a golden that omitted the parameter set " +
			"would never notice")
	}
	if !strings.Contains(err.Error(), "first difference at") {
		t.Errorf("failure must be a diff, got: %v", err)
	}
}

// TestAnalyticsArtifactGoldenGoesRedOnADeletedQuery guards the reverse
// direction: a query removed from the spec must stop satisfying its golden.
//
// Without this, deleting a query would leave two goldens behind that nothing
// produces — and a runner that iterates the PRODUCED artifacts would never
// look at them, so they would sit in the tree looking like coverage. This is
// the never-compared golden arriving from the other direction.
func TestAnalyticsArtifactGoldenGoesRedOnADeletedQuery(t *testing.T) {
	_, err := runAnalyticsArtifactManifest(t, func(inputDir string) {
		path := filepath.Join(inputDir, "analysis.yaml")
		body := readFileString(t, path)
		start := strings.Index(body, "  - id: customer_stats")
		if start < 0 {
			t.Fatalf("anchor query not found in %s", path)
		}
		writeFileString(t, path, body[:start])
	})
	if err == nil {
		t.Fatal("runner passed after a query was deleted — its goldens are now stale, " +
			"and a stale golden that nothing produces is the never-compared golden this " +
			"runner exists to make impossible")
	}
	if !strings.Contains(err.Error(), "customer_stats") {
		t.Errorf("failure must name the orphaned golden, got: %v", err)
	}
}

// TestAnalyticsArtifactRunnerRefusesAMissingGolden covers the harness's own
// entry: a golden that does not exist must be an error, not a pass.
func TestAnalyticsArtifactRunnerRefusesAMissingGolden(t *testing.T) {
	_, err := runAnalyticsArtifactManifest(t, func(inputDir string) {
		// Deleting the SAMPLE rather than the golden: every produced artifact
		// is now orphaned, so the missing-golden branch must fire.
		if err := os.Remove(filepath.Join(inputDir, "analysis.yaml")); err != nil {
			t.Fatalf("remove analysis.yaml: %v", err)
		}
	})
	if err == nil {
		t.Fatal("runner passed with no analysis spec at all")
	}
}

// TestAnalyticsCatalogGoldenGoesRedOnAuthorizationChange is the catalog's own
// falsification, and it isolates the catalog from every other artifact.
//
// It drops the `sensitive: true` marker on Visit.remark. No analysis query
// names `remark`, so the compiled IR, every SQL statement, and analytics.json
// are all unchanged: the ONLY artifact whose bytes can move is catalog.json,
// whose field table is derived from the authorization verdict. A runner that
// listed catalog.json among its produced artifacts but never compared it would
// pass this test while publishing a field table that had stopped honouring the
// visibility tiers.
func TestAnalyticsCatalogGoldenGoesRedOnAuthorizationChange(t *testing.T) {
	_, err := runAnalyticsArtifactManifest(t, func(inputDir string) {
		path := filepath.Join(inputDir, "business.ir.yaml")
		body := readFileString(t, path)
		mutated := strings.Replace(body, "label: 备注, sensitive: true }", "label: 备注 }", 1)
		if mutated == body {
			t.Fatalf("mutation did not apply: anchor not found in %s", path)
		}
		writeFileString(t, path, mutated)
	})
	if err == nil {
		t.Fatal("runner passed after a field's visibility tier changed from sensitive to readable — " +
			"catalog.json's golden is not being compared, or is compared by something that always succeeds")
	}
	msg := err.Error()
	// The failure must be a diff that NAMES catalog.json, not a harness error:
	// a missing golden or a broken compile would also make this test pass while
	// telling us nothing about the comparison.
	for _, want := range []string{"catalog.json", "first difference at"} {
		if !strings.Contains(msg, want) {
			t.Errorf("failure must name %q so it is attributable to a catalog diff, got: %v", want, msg)
		}
	}
}

// TestAnalyticsSkillGoldenIsCompared is the skill's own "compared, not merely
// present" proof, and it isolates the skill from every other artifact: only the
// skill's golden is perturbed, so nothing else can explain a diff.
//
// The skill is in the artifact set for the same reason catalog.json is — it is
// handed to an agent — so its bytes must be read back, not written and
// forgotten. A runner that listed the skill among its produced artifacts but
// never compared it would pass this test while publishing any vocabulary.
func TestAnalyticsSkillGoldenIsCompared(t *testing.T) {
	root := repoSuiteDir(t)
	tmp := t.TempDir()
	dst := filepath.Join(tmp, "analytics.x6")
	if err := copyTree(filepath.Join(root, "extensions", "analytics.x6"), dst); err != nil {
		t.Fatalf("copy extension: %v", err)
	}

	// The app name is read from the corpus rather than hardcoded, so the test
	// tracks the fixture instead of a copy of one fact about it.
	_, catalog, err := compileAnalyticsArtifacts(filepath.Join(dst, "input"))
	if err != nil {
		t.Fatalf("compile analytics corpus: %v", err)
	}
	rel := analytics.SkillRelPath(catalog.App)

	golden := filepath.Join(dst, "expected", filepath.FromSlash(rel))
	body := readFileString(t, golden)
	tampered := strings.Replace(body, "- agg:", "- agg_TAMPERED:", 1)
	if tampered == body {
		t.Fatalf("mutation did not apply: anchor not found in %s", golden)
	}
	writeFileString(t, golden, tampered)

	runErr := RunAnalyticsArtifactCases(filepath.Join(dst, "manifest.yaml"),
		filepath.Join(root, "..", "templates"), "analytics.x6.artifact", func(string) {})
	if runErr == nil {
		t.Fatal("runner passed with a tampered skill golden — the skill's bytes are not being compared")
	}
	msg := runErr.Error()
	for _, want := range []string{rel, "first difference at"} {
		if !strings.Contains(msg, want) {
			t.Errorf("failure must name %q so it is attributable to a skill diff, got: %v", want, msg)
		}
	}
}

// TestAnalyticsSkillNamesNoForbiddenField enforces on real names the rule the
// skill shares with catalog.json: it is an authoring surface handed to an
// agent, so it must not name a field the subject may not read.
//
// The fixture declares `remark` (sensitive) and `internal_token` (write_only)
// precisely so this can be asserted against names that really are forbidden
// rather than a synthetic string. The golden catches a CHANGE to the skill; it
// would not catch a leak already baked into the generator, which is the failure
// this assertion exists to make impossible.
func TestAnalyticsSkillNamesNoForbiddenField(t *testing.T) {
	inputDir := filepath.Join(repoSuiteDir(t), "extensions", "analytics.x6", "input")
	_, catalog, err := compileAnalyticsArtifacts(inputDir)
	if err != nil {
		t.Fatalf("compile analytics corpus: %v", err)
	}
	body := string(analytics.BuildSkill(catalog.App))
	for _, forbidden := range []string{"remark", "internal_token"} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("skill names the forbidden field %q; it must name no field at all — "+
				"the field table forks by subject and lives in catalog.json", forbidden)
		}
	}
	if !strings.Contains(body, "catalog.json") {
		t.Fatal("skill must point the reader at catalog.json for the per-subject field table")
	}
}
