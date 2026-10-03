package conformance_test

import (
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
	if len(report.Checks) != 42 {
		t.Fatalf("expected 42 core cumulative checks, got %d", len(report.Checks))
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
	if len(report.Checks) != 60 {
		t.Fatalf("expected 41 core + 19 extension checks, got %d", len(report.Checks))
	}
}

func TestUnknownExtensionFails(t *testing.T) {
	_, err := conformance.Run(conformance.Options{SuiteDir: "../../conformance", Extensions: []string{"unknown"}})
	if err == nil {
		t.Fatal("expected unknown extension error")
	}
}
