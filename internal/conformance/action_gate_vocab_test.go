package conformance

import (
	"path/filepath"
	"strings"
	"testing"
)

// action_gate_vocab_test.go — runs the gate-vocabulary assertions on their
// own, without the extension's T1/T2 layers.
//
// Those layers need Docker (the PHP toolchain) and npm (the Vue toolchain)
// and fail for environment reasons that have nothing to do with these claims,
// which would otherwise hide whether the claims themselves hold. This test is
// the seam that keeps them honest in such an environment.
//
// The Go-artifact check is asserted SEPARATELY and TWO-STATE, because whether
// it can run depends on a template defect that is being fixed elsewhere
// (handler.go.jet:259 reads .Name off tir2.Guard, which has no such field).
// Both states are legitimate and the test asserts the channel, not the
// current state:
//
//	blocker present  → the runner records a skip; assert the skip's fields
//	blocker fixed    → the check really executes; assert it returns nil
//
// An earlier version of this file asserted only the first shape with
// `if err == nil { return }`, which passed unconditionally once the check
// stopped returning an error — the恒真 shape this project records nine of.
// Pinning a specific state instead would be worse than恒真 once the defect is
// fixed: the test would go red for a *repaired* defect, which reads like a
// regression this batch caused. See also TestGateVocabSkipIsNotVacuous.

func TestActionGateVocabChecksDirectly(t *testing.T) {
	templates, err := filepath.Abs("../../templates")
	if err != nil {
		t.Fatal(err)
	}
	input, err := filepath.Abs("../../conformance/extensions/actions.x6/input")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		id  string
		run func(string, string) error
	}{
		{"v2.gate_model_class_is_the_targets_declaration", checkGateModelClassIsTargetDeclared},
		{"v2.gate_cel_scalars_are_the_targets_declaration", checkGateCelScalarsAreTargetDeclared},
		{"v2.gate_vocab_ungoverned_fails_the_build", checkGateVocabUngovernedFailsBuild},
		{"v2.gate_go_target_declares_no_foreign_class", checkGateGoTargetDeclaresNoForeignClass},
	} {
		t.Run(c.id, func(t *testing.T) {
			if err := c.run(templates, input); err != nil {
				t.Errorf("%s: %v", c.id, err)
			}
		})
	}

	// The Go artifact check, two-state. Driving it through the runner (rather
	// than calling it directly) is the point: the runner is what decides
	// between recording a skip and reporting a pass, and a test that called
	// the check directly would not see the skip channel at all.
	var skips []SkippedCheck
	passes := map[string]bool{}
	err = runActionGateVocabChecks(templates, filepath.Dir(input),
		func(id string) { passes[id] = true },
		func(s SkippedCheck) { skips = append(skips, s) })
	if err != nil {
		t.Fatalf("the runner failed on the Go artifact check: %v", err)
	}

	const goCheck = "v2.gate_go_artifact_carries_no_foreign_class"
	switch len(skips) {
	case 0:
		// State B: the blocker is gone and the claim really ran. Assert it
		// ran AND passed — a nil skip with no pass record would mean the
		// check was dropped from the runner, which is the silent-gap shape.
		if !passes[goCheck] {
			t.Errorf("no skip and no pass for %s: the check was neither run nor skipped", goCheck)
			return
		}
		t.Logf("blocker fixed: %s executed and passed", goCheck)
	case 1:
		// State A: the blocker is still there. Assert the skip is a
		// well-formed record, NOT that it names the blocker — that string
		// disappears once the defect is repaired, and pinning it would turn
		// a fix into a failure.
		if skips[0].Check != goCheck {
			t.Errorf("skipped the wrong check: %s", skips[0].Check)
		}
		if skips[0].Required {
			t.Error("a pre-existing, separately-owned defect must not be Required (it would block the S3d gate)")
		}
		if strings.TrimSpace(skips[0].Reason) == "" {
			t.Error("the skip carries no reason; a skip nobody can act on is a silent gap")
		}
		if passes[goCheck] {
			t.Error("the check was both skipped and recorded as passing; exactly one state must be reported")
		}
		t.Logf("blocker present: %s skipped with reason %q", skips[0].Check, skips[0].Reason)
	default:
		t.Errorf("want at most one skip, got %d: %+v", len(skips), skips)
	}
}

// TestGateVocabSkipIsNotVacuous is the falsifier for the skip seam.
//
// A skip predicate that matched "the compile failed" would swallow every
// regression this batch could introduce — the false-protection shape this
// project treats as a live risk. Three things must hold, and the third is
// written to be independent of the blocker's current state (so it stays
// meaningful whether or not the template defect has been fixed):
//
//  1. the runner reports a blocked claim through the skip channel, with a
//     well-formed record;
//  2. the predicate is NARROW — an unrelated compile failure must NOT be
//     mistaken for the known blocker, or real regressions vanish;
//  3. with no skip channel available the runner fails loudly rather than
//     swallowing the gap.
func TestGateVocabSkipIsNotVacuous(t *testing.T) {
	templates, err := filepath.Abs("../../templates")
	if err != nil {
		t.Fatal(err)
	}
	input, err := filepath.Abs("../../conformance/extensions/actions.x6/input")
	if err != nil {
		t.Fatal(err)
	}

	// (2) is the load-bearing one, and it is asserted unconditionally: the
	// tampered tree fails for a reason that has nothing to do with the Go
	// render blocker, so mistaking it for the blocker would swallow real
	// regressions. The tamper removes the {entity} placeholder from the PHP
	// target's model_class, which fails the load.
	broken, remove := tamperTargetManifest(templates, gateVocabPHPBackend,
		`  model_class: "App\\Models\\{entity}"`, `  model_class: "App\\Models"`)
	if broken == "" {
		t.Fatal("could not tamper the manifest; the falsifier would run untampered")
	}
	defer remove()
	if reason, blocked := goArtifactClaimSkipReason(broken, input); blocked {
		t.Errorf("an unrelated compile failure was mistaken for the known blocker (%s): "+
			"the predicate is too broad and would hide real regressions", reason)
	}

	// (1) and (3) describe the blocked state, so they only apply while the
	// template defect is still present. Once it is fixed there is legitimately
	// no skip to record and nothing to assert about the fallback — say so
	// rather than pretending to cover it.
	_, blocked := goArtifactClaimSkipReason(templates, input)
	if !blocked {
		t.Log("the Go render blocker is already fixed: no skip is expected, so the " +
			"skip-recording and no-channel-fallback assertions do not apply today")
		return
	}

	// (1) the runner reports a blocked claim through the skip channel, as a
	// well-formed record — not as a pass and not as a failure.
	var skips []SkippedCheck
	if err := runActionGateVocabChecks(templates, filepath.Dir(input),
		func(string) {}, func(s SkippedCheck) { skips = append(skips, s) }); err != nil {
		t.Fatalf("the runner failed instead of recording the known blocker: %v", err)
	}
	if len(skips) != 1 {
		t.Fatalf("want exactly the one blocked check skipped, got %d: %+v", len(skips), skips)
	}
	if strings.TrimSpace(skips[0].Reason) == "" {
		t.Error("the recorded skip carries no reason")
	}

	// (3) with no skip channel the runner fails loudly rather than swallowing
	// the gap or panicking.
	err = runActionGateVocabChecks(templates, filepath.Dir(input), func(string) {}, nil)
	if err == nil {
		t.Error("with no skip channel available, the runner passed; an unrecordable skip must not be swallowed")
	} else if !strings.Contains(err.Error(), "cannot run and cannot record the skip") {
		t.Errorf("the no-channel failure named something else: %v", err)
	}
}
