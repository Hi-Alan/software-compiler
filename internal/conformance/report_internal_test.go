package conformance

import (
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestFinalizeDerivesAchievedLevel pins the four states' effect on the level
// claim (RFC-0032 §5, spec/07 §4.4.1 L2). The level is derived; the request
// only says how broad the run was. A required skip or a required not_run
// withholds the claim, an optional one does not, and a T0 skip is not a skip
// at all — it is an implementation error.
func TestFinalizeDerivesAchievedLevel(t *testing.T) {
	tests := []struct {
		name         string
		report       *Report
		wantAchieved int
		wantErr      string
	}{
		{
			name:         "clean",
			report:       &Report{RequestedLevel: 2},
			wantAchieved: 2,
		},
		{
			name: "optional skip does not withhold",
			report: &Report{RequestedLevel: 2, Skipped: []SkippedCheck{
				{Check: "t2.behavior.optional", Reason: "toolchain absent", Required: false},
			}},
			wantAchieved: 2,
		},
		{
			name: "required skip withholds",
			report: &Report{RequestedLevel: 2, Skipped: []SkippedCheck{
				{Check: "t2.behavior.crm", Reason: "toolchain absent", Required: true},
			}},
			wantAchieved: 0,
		},
		{
			name: "required not_run withholds",
			report: &Report{RequestedLevel: 2, NotRun: []NotRunCheck{
				{Check: "t2.scenario.crm", Reason: "scenarios: false", Required: true},
			}},
			wantAchieved: 0,
		},
		{
			name: "optional not_run does not withhold the run itself",
			report: &Report{RequestedLevel: 2, NotRun: []NotRunCheck{
				{Check: "t2.scenario.extra", Reason: "scenarios: false", Required: false},
			}},
			wantAchieved: 2,
		},
		{
			name: "T0 skip is an implementation error",
			report: &Report{RequestedLevel: 2, Skipped: []SkippedCheck{
				{Check: "positive.normalize", Reason: "golden missing", Required: false},
			}},
			wantAchieved: 0,
			wantErr:      "implementation error",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.report.finalize()
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			} else {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("want error containing %q, got %v", tc.wantErr, err)
				}
			}
			if tc.report.AchievedLevel != tc.wantAchieved {
				t.Fatalf("achieved level = %d, want %d", tc.report.AchievedLevel, tc.wantAchieved)
			}
		})
	}
}

// TestConformantNeedsProofAndAgreement pins the two independent conditions:
// the run must prove what it was asked to prove, and a run broad enough to
// exercise the published declaration must agree with it (RFC-0032 L4). A
// narrower run is allowed to say nothing about a broader publication.
func TestConformantNeedsProofAndAgreement(t *testing.T) {
	tests := []struct {
		name string
		r    *Report
		want bool
	}{
		{
			name: "clean matching run",
			r:    &Report{RequestedLevel: 2, AchievedLevel: 2, PublishedLevel: 2},
			want: true,
		},
		{
			name: "narrow run does not refute a broader publication",
			r:    &Report{RequestedLevel: 1, AchievedLevel: 1, PublishedLevel: 2},
			want: true,
		},
		{
			name: "unproven run",
			r:    &Report{RequestedLevel: 2, AchievedLevel: 0, PublishedLevel: 2},
			want: false,
		},
		{
			name: "broad enough run disagrees with the publication",
			r:    &Report{RequestedLevel: 2, AchievedLevel: 1, PublishedLevel: 2},
			want: false,
		},
		{
			name: "publication broader than the run stays unchallenged",
			r:    &Report{RequestedLevel: 2, AchievedLevel: 2, PublishedLevel: 3},
			want: true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.r.Conformant(); got != tc.want {
				t.Fatalf("Conformant() = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestRuntimePrerequisiteClassifiesEnvironmentGaps pins that only a missing
// toolchain is environmental. A migration or start that fails after the tool
// was found is the implementation error it looks like, not a prerequisite.
func TestRuntimePrerequisiteClassifiesEnvironmentGaps(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"missing executable", fmt.Errorf("start: %w", exec.ErrNotFound), true},
		{"missing verify tool", fmt.Errorf("probe: %w", errVerifyToolMissing), true},
		{"migration failed", errors.New("migrate: connection refused"), false},
		{"start crashed", errors.New("start: exit status 1"), false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := runtimePrerequisite(tc.err); got != tc.want {
				t.Fatalf("runtimePrerequisite(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}

// TestOnceAbiGoldenPathFollowsSuiteDir: a suite carries its goldens, so the
// path must be derived from the suite the caller named rather than from the
// repository the binary happens to sit in.
func TestOnceAbiGoldenPathFollowsSuiteDir(t *testing.T) {
	got := onceAbiGoldenPath(filepath.Join("custom", "suite"), "crm-gin")
	want := filepath.Join("custom", "suite", "goldens", "targets", "crm-gin.once-abi.json")
	if got != want {
		t.Fatalf("onceAbiGoldenPath = %q, want %q", got, want)
	}
}
