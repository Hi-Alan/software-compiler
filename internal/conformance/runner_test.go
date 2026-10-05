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
	if report.Level != 1 {
		t.Fatalf("level: want 1, got %d", report.Level)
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
	if report.Level != 2 {
		t.Fatalf("level: want 2, got %d", report.Level)
	}
	if len(report.Checks) != 49 {
		t.Fatalf("expected 49 core cumulative checks, got %d", len(report.Checks))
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
	if len(report.Extensions) != 1 || report.Extensions[0] != "presentation.x6" {
		t.Fatalf("unexpected extensions: %v", report.Extensions)
	}
	// 49 core + 22 extension. The count alone would accept a suite that grew by
	// four checks in place of the four the D2 acceptance matrix requires, so the
	// case IDs are pinned by name below.
	if len(report.Checks) != 71 {
		t.Fatalf("expected 49 core + 22 extension checks, got %d", len(report.Checks))
	}
	// The four rows of the S1-P2 acceptance matrix (docs/planning/integrate-sc-mini/
	// tasks/S1-dp-two-layer.md). Two are negative cases and two are positive: the
	// positive ones are the only checks that can tell "kept the field" from
	// "cropped the field", so their absence has to be a failure rather than a
	// lower count.
	for _, id := range []string{
		"x6.negative_patch.data_projection.d2_unknown_role_cropped",
		"x6.positive_patch.data_projection.d2_role_intersection_keeps_field",
		"x6.positive_patch.data_projection.d2_writable_only_not_restricted",
		"x6.positive_patch.data_projection.d2_org_scope_leaves_field_cropping_alone",
	} {
		if !slices.Contains(report.Checks, id) {
			t.Errorf("D2 acceptance matrix case %q did not run", id)
		}
	}
}

func TestUnknownExtensionFails(t *testing.T) {
	_, err := conformance.Run(conformance.Options{SuiteDir: "../../conformance", Extensions: []string{"unknown"}})
	if err == nil {
		t.Fatal("expected unknown extension error")
	}
}
