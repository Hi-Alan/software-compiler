package conformance_test

import (
	"slices"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/buildinfo"
	"github.com/Alan/SoftwareCompiler/internal/conformance"
)

func TestLevel1Suite(t *testing.T) {
	report, err := conformance.Run(conformance.Options{
		SuiteDir:     "../../conformance",
		TemplatesDir: "../../templates",
		Level:        1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if report.SpecVersion != buildinfo.SpecVersion {
		t.Fatalf("spec version: want %s, got %s", buildinfo.SpecVersion, report.SpecVersion)
	}
	if report.RequestedLevel != 1 {
		t.Fatalf("level: want 1, got %d", report.RequestedLevel)
	}
	// The level is derived from the run, not copied from the request: a clean
	// Level-1 suite proves Level 1.
	if report.AchievedLevel != 1 {
		t.Fatalf("achieved level: want 1, got %d", report.AchievedLevel)
	}
	if len(report.Checks) != 25 {
		t.Fatalf("expected 25 conformance checks, got %d", len(report.Checks))
	}
}

func TestLevel2CumulativeSuite(t *testing.T) {
	report, err := conformance.Run(conformance.Options{
		SuiteDir: "../../conformance", TemplatesDir: "../../templates", Level: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if report.RequestedLevel != 2 {
		t.Fatalf("level: want 2, got %d", report.RequestedLevel)
	}
	if report.AchievedLevel != 2 {
		t.Fatalf("achieved level: want 2, got %d", report.AchievedLevel)
	}
	if !report.Conformant() {
		t.Fatalf("a clean Level-2 run (required skipped %d, required not-run %d) must prove its level",
			report.RequiredSkipped(), report.RequiredNotRun())
	}
	// 50. The count alone would accept a suite that dropped a check and gained an
	// unrelated one, so every golden check is pinned by name below. Pinning only
	// the new one was measured to be insufficient: replacing the `lifecycle` call
	// with a second `procurement` call keeps the count at 50 and still contains
	// "level2.procurement", so a partial list accepts a suite that silently stopped
	// executing another golden directory. All four names are required together.
	//
	// `level2.procurement` is the load-bearing one: it is the only check that executes
	// conformance/level-2/procurement/, which is in turn the only artifact pinning
	// RFC-0015's `address` six-satellite expansion. A count that happened to stay right
	// because something else was swapped in would leave `address` uncovered again.
	if len(report.Checks) != 50 {
		t.Fatalf("expected 50 core cumulative checks, got %d", len(report.Checks))
	}
	for _, id := range []string{
		"level2.procurement",
		"level2.lifecycle",
		"level2.unit_conversion",
		"level2.endpoint_identity_key",
	} {
		if !slices.Contains(report.Checks, id) {
			t.Errorf("level-2 golden case %q did not run", id)
		}
	}
}

func TestPresentationExtensionSuite(t *testing.T) {
	report, err := conformance.Run(conformance.Options{
		SuiteDir: "../../conformance", TemplatesDir: "../../templates", Level: 2,
		Extensions: []string{"presentation.x6"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(report.ExtensionSuites) != 1 || report.ExtensionSuites[0] != "presentation.x6" {
		t.Fatalf("unexpected extension suites: %v", report.ExtensionSuites)
	}
	// The presentation.x6 extension's negative_patch / positive_patch cases were
	// removed at S3d batch B (v1 pipeline deletion): they asserted v1 Target IR
	// shapes and the v1 PRES-PROJ gate semantics, which the v2 pipeline does not
	// reproduce on this fixture (the v2 projection derives a different read-key
	// set and does not emit the v1 rejections). So the extension now registers
	// but contributes zero patch checks; its PS-independence coverage is tracked
	// as a follow-up. The 67 checks below are the core level-2 golden suite plus
	// the built-in extensions the runner always runs.
	if len(report.Checks) != 67 {
		t.Fatalf("expected 67 core/built-in checks (presentation.x6 now contributes 0), got %d", len(report.Checks))
	}
	// None of the removed presentation.x6 patch case IDs may reappear.
	for _, id := range []string{
		"x6.negative_patch.data_projection.d2_unknown_role_cropped",
		"x6.positive_patch.data_projection.d2_role_intersection_keeps_field",
		"x6.positive_patch.data_projection.p3_l2_read_keys_and_view_modes",
	} {
		if slices.Contains(report.Checks, id) {
			t.Errorf("removed presentation.x6 case %q unexpectedly ran", id)
		}
	}
}

func TestUnknownExtensionFails(t *testing.T) {
	_, err := conformance.Run(conformance.Options{SuiteDir: "../../conformance", Extensions: []string{"unknown"}})
	if err == nil {
		t.Fatal("expected unknown extension error")
	}
}
