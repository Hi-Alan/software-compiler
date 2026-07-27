package compile_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/compile"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

type expectedDiagnostic struct {
	Code     string              `json:"code"`
	Severity diagnostic.Severity `json:"severity"`
	Location string              `json:"location,omitempty"`
}

func TestLevel1NegativeConformance(t *testing.T) {
	root := "../../conformance/level-1/negative"
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) == 0 {
		t.Fatal("no Level 1 negative conformance cases found")
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		t.Run(entry.Name(), func(t *testing.T) {
			caseRoot := filepath.Join(root, entry.Name())
			expectedBody, err := os.ReadFile(filepath.Join(caseRoot, "expected", "diagnostics.json"))
			if err != nil {
				t.Fatal(err)
			}
			var expected []expectedDiagnostic
			if err := json.Unmarshal(expectedBody, &expected); err != nil {
				t.Fatal(err)
			}

			result, checkErr := compile.Check(filepath.Join(caseRoot, "input"))
			if checkErr == nil {
				t.Fatal("negative conformance case unexpectedly passed")
			}
			if result == nil {
				t.Fatal("check did not return diagnostics result")
			}
			assertExpectedDiagnostics(t, expected, result.Diagnostics)
		})
	}
}

func TestLevel1WarningConformance(t *testing.T) {
	caseRoot := "../../conformance/level-1/warnings/unknown-hint"
	expectedBody, err := os.ReadFile(filepath.Join(caseRoot, "expected", "diagnostics.json"))
	if err != nil {
		t.Fatal(err)
	}
	var expected []expectedDiagnostic
	if err := json.Unmarshal(expectedBody, &expected); err != nil {
		t.Fatal(err)
	}

	output := filepath.Join(t.TempDir(), "output")
	result, err := compile.Run(compile.Options{
		InputDir:       filepath.Join(caseRoot, "input"),
		OutputDir:      output,
		TemplatesDir:   "../../templates",
		BackendTarget:  "laravel",
		FrontendTarget: "vue-tdesign",
	})
	if err != nil {
		t.Fatal("warning-only input must compile:", err)
	}
	assertExpectedDiagnostics(t, expected, result.Diagnostics)

	body, err := os.ReadFile(filepath.Join(output, "ir", "diagnostics.json"))
	if err != nil {
		t.Fatal(err)
	}
	var emitted []diagnostic.Diagnostic
	if err := json.Unmarshal(body, &emitted); err != nil {
		t.Fatal(err)
	}
	assertExpectedDiagnostics(t, expected, emitted)
}

func assertExpectedDiagnostics(t *testing.T, expected []expectedDiagnostic, got []diagnostic.Diagnostic) {
	t.Helper()
	if len(got) != len(expected) {
		t.Fatalf("diagnostic count mismatch: want %d, got %d\n%#v", len(expected), len(got), got)
	}
	for i := range expected {
		if got[i].Code != expected[i].Code {
			t.Errorf("diagnostic[%d] code: want %s, got %s", i, expected[i].Code, got[i].Code)
		}
		if got[i].Severity != expected[i].Severity {
			t.Errorf("diagnostic[%d] severity: want %s, got %s", i, expected[i].Severity, got[i].Severity)
		}
		if expected[i].Location != "" && got[i].Location != expected[i].Location {
			t.Errorf("diagnostic[%d] location: want %s, got %s", i, expected[i].Location, got[i].Location)
		}
	}
}
