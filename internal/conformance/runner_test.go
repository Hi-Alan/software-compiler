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
	if len(report.Extensions) != 1 || report.Extensions[0] != "presentation.x6" {
		t.Fatalf("unexpected extensions: %v", report.Extensions)
	}
	// 50 core + 27 extension. The count alone would accept a suite that grew by
	// four checks in place of the four the D2 acceptance matrix requires, so the
	// case IDs are pinned by name below.
	if len(report.Checks) != 77 {
		t.Fatalf("expected 50 core + 27 extension checks, got %d", len(report.Checks))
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
		// The three S1-P3 cases. The first and second are a matched pair: a
		// compiler that removed every restricted field from the page surface
		// would pass the first and fail the second, and one that removed none
		// would fail the first. Pinning only the first would accept half the
		// defect it exists to catch.
		"x6.positive_patch.data_projection.p3_cropped_field_absent_from_page_surface",
		"x6.positive_patch.data_projection.p3_runtime_filtered_field_stays_on_page",
		"x6.positive_patch.data_projection.p3_l2_read_keys_and_view_modes",
		// The two write-path cases, a matched pair for the same reason. The
		// first says a field cropped from the resource shape must be refused on
		// write; the second says a field kept with runtime filtering must stay
		// writable. Pinning only the first would accept a compiler that
		// prohibited every restricted field — fail-closed turned into blanket
		// denial, which satisfies the first case and makes the API unusable.
		"x6.positive_patch.data_projection.write_path_rejects_cropped_field",
		"x6.positive_patch.data_projection.write_path_keeps_authorized_field_writable",
	} {
		if !slices.Contains(report.Checks, id) {
			t.Errorf("acceptance matrix case %q did not run", id)
		}
	}
}

func TestUnknownExtensionFails(t *testing.T) {
	_, err := conformance.Run(conformance.Options{SuiteDir: "../../conformance", Extensions: []string{"unknown"}})
	if err == nil {
		t.Fatal("expected unknown extension error")
	}
}
