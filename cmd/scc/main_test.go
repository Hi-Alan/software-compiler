package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/conformance"
)

func TestParseNormalizeArgs(t *testing.T) {
	input, output := parseNormalizeArgs([]string{"examples/crm", "-o", "normalized.yaml"})
	if input != "examples/crm" || output != "normalized.yaml" {
		t.Fatalf("unexpected args: input=%q output=%q", input, output)
	}
}

func TestParseConformanceArgs(t *testing.T) {
	suite, templates, level, extensions := parseConformanceArgs([]string{
		"--level", "2",
		"--suite", "suite",
		"--templates", "target-templates",
		"--extension", "presentation.x6",
	})
	if suite != "suite" || templates != "target-templates" || level != 2 || len(extensions) != 1 || extensions[0] != "presentation.x6" {
		t.Fatalf("unexpected args: suite=%q templates=%q level=%d extensions=%v", suite, templates, level, extensions)
	}
}

func TestWriteFileAtomic(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "normalized.yaml")
	if err := writeFileAtomic(path, []byte("version: \"0.1\"\n")); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "version: \"0.1\"\n" {
		t.Fatalf("unexpected body: %q", body)
	}
}

// TestPrintConformanceReport pins the report's two claims: whether the level
// was proven (exit code included), and the evidence that was or was not
// produced. The distinction between declared capability extensions and
// executed extension suites is part of the output, because printing one list
// is how a declaration starts reading as evidence (spec/07 §5.1).
func TestPrintConformanceReport(t *testing.T) {
	tests := []struct {
		name      string
		report    *conformance.Report
		wantRC    int
		wantOut   []string
		absentOut []string
	}{
		{
			name: "proven level",
			report: &conformance.Report{
				SpecVersion: "0.3.0-rc.1", RequestedLevel: 2, AchievedLevel: 2, PublishedLevel: 2,
				Checks:               []string{"declaration"},
				CapabilityExtensions: []string{"pattern.lookup", "presentation.x6"},
				ExtensionSuites:      []string{"interact.x6"},
			},
			wantRC: 0,
			wantOut: []string{
				"conformant: BM Spec 0.3.0-rc.1 Level 2",
				"capability extensions (declared): pattern.lookup, presentation.x6",
				"extension suites (executed): interact.x6",
			},
			absentOut: []string{"not conformant"},
		},
		{
			name: "required skip withholds the claim",
			report: &conformance.Report{
				SpecVersion: "0.3.0-rc.1", RequestedLevel: 2, AchievedLevel: 0, PublishedLevel: 2,
				Skipped: []conformance.SkippedCheck{
					{Check: "t2.behavior.crm", Reason: "php absent", Required: true},
				},
			},
			wantRC: 1,
			wantOut: []string{
				"not conformant: Level 2 not claimed (1 required skipped)",
				"reason: 1 required check(s) did not execute",
				"⊘ skipped: t2.behavior.crm — php absent (REQUIRED)",
			},
		},
		{
			name: "required not-run is printed",
			report: &conformance.Report{
				SpecVersion: "0.3.0-rc.1", RequestedLevel: 2, AchievedLevel: 0, PublishedLevel: 2,
				NotRun: []conformance.NotRunCheck{
					{Check: "t2.scenario.crm", Reason: "scenarios: false", Required: true},
				},
			},
			wantRC: 1,
			wantOut: []string{
				"reason: 1 required block(s) were not requested",
				"⊘ not run: t2.scenario.crm — scenarios: false (REQUIRED)",
			},
		},
		{
			name: "T0 skip is a failure",
			report: &conformance.Report{
				SpecVersion: "0.3.0-rc.1", RequestedLevel: 2, AchievedLevel: 0, PublishedLevel: 2,
				Skipped: []conformance.SkippedCheck{
					{Check: "positive.normalize", Reason: "golden missing", Required: false},
				},
			},
			wantRC: 1,
			wantOut: []string{
				"reason: 1 T0 check(s) skipped; T0 must not skip",
			},
		},
		{
			name: "published declaration disagrees with the run",
			report: &conformance.Report{
				SpecVersion: "0.3.0-rc.1", RequestedLevel: 2, AchievedLevel: 1, PublishedLevel: 2,
			},
			wantRC: 1,
			wantOut: []string{
				"CONF-001: the published declaration claims Level 2, but this run proved Level 1",
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			if rc := printConformanceReport(&out, tc.report); rc != tc.wantRC {
				t.Fatalf("exit code = %d, want %d\n%s", rc, tc.wantRC, out.String())
			}
			for _, want := range tc.wantOut {
				if !strings.Contains(out.String(), want) {
					t.Fatalf("output does not contain %q\n%s", want, out.String())
				}
			}
			for _, absent := range tc.absentOut {
				if strings.Contains(out.String(), absent) {
					t.Fatalf("output unexpectedly contains %q\n%s", absent, out.String())
				}
			}
		})
	}
}

func TestActionContractViewSortedBySubjectAndName(t *testing.T) {
	cap := &capir.Document{
		App: capir.AppMeta{Name: "demo", Title: "Demo"},
		Entities: []capir.EntityCapabilities{
			{Entity: "Order", ActionContracts: []capir.ActionContract{
				{Subject: "Order", Name: "update"}, {Subject: "Order", Name: "create"}, {Subject: "Order", Name: "confirm"},
			}},
			{Entity: "Visit", ActionContracts: []capir.ActionContract{
				{Subject: "Visit", Name: "list"}, {Subject: "Visit", Name: "get"},
			}},
		},
	}
	got := actionContractView(cap)
	want := []struct{ subject, name string }{
		{"Order", "confirm"}, {"Order", "create"}, {"Order", "update"},
		{"Visit", "get"}, {"Visit", "list"},
	}
	if len(got) != len(want) {
		t.Fatalf("view length = %d, want %d", len(got), len(want))
	}
	for i, w := range want {
		if got[i].Subject != w.subject || got[i].Name != w.name {
			t.Fatalf("view[%d] = %s.%s, want %s.%s", i, got[i].Subject, got[i].Name, w.subject, w.name)
		}
	}
}
