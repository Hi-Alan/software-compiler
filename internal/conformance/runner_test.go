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
	if len(report.Checks) != 47 {
		t.Fatalf("expected 47 cumulative checks, got %d", len(report.Checks))
	}
}
