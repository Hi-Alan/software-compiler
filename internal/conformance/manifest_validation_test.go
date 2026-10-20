package conformance

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeManifestFixture(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "manifest.yaml")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write manifest fixture: %v", err)
	}
	return path
}

// Every manifest reader must reject an unknown tests[].type. Table-driving the
// three loaders is the point: validation lives in loadExtensionManifest, so no
// reader can drift back to a silent `continue`.
func TestLoadExtensionManifestRejectsUnknownType(t *testing.T) {
	path := writeManifestFixture(t, `
version: "0.2"
extension: fixture
tests:
  - id: fixture.bad_type
    type: bogus
    base: input
    patches:
      - file: business.ir.yaml
        op: replace
        path: /name
        value: x
    expect_codes: [PRES-001]
`)

	loaders := map[string]func(string) error{
		"negative_patch":  func(p string) error { _, err := loadNegativePatchCases(p); return err },
		"positive_patch":  func(p string) error { _, err := loadPositivePatchCases(p); return err },
		"action_positive": func(p string) error { _, err := loadActionPositiveCases(p); return err },
	}
	for name, load := range loaders {
		err := load(path)
		if err == nil {
			t.Fatalf("%s: expected an error for type: bogus", name)
		}
		if !strings.Contains(err.Error(), `unknown type "bogus"`) {
			t.Fatalf("%s: error %q does not name the offending type", name, err)
		}
	}
}

func TestLoadExtensionManifestRejectsEmptyType(t *testing.T) {
	path := writeManifestFixture(t, `
version: "0.2"
extension: fixture
tests:
  - id: fixture.no_type
    base: input
    patches:
      - file: business.ir.yaml
        op: replace
        path: /name
        value: x
    expect_codes: [PRES-001]
`)

	_, err := loadNegativePatchCases(path)
	if err == nil {
		t.Fatal("expected an error for a missing type")
	}
	if !strings.Contains(err.Error(), "has no type") {
		t.Fatalf("error %q does not name the empty type", err)
	}
}

// The unknown op sits on a negative_patch entry, and the positive loader is the
// one asked to read it. If validation ran per-branch instead of before routing,
// this would pass — the entry is not its target type.
func TestLoadExtensionManifestRejectsUnknownOpBeforeRouting(t *testing.T) {
	path := writeManifestFixture(t, `
version: "0.2"
extension: fixture
tests:
  - id: fixture.bad_op
    type: negative_patch
    base: input
    patches:
      - file: business.ir.yaml
        op: bogus
        path: /name
        value: x
    expect_codes: [PRES-001]
`)

	_, err := loadPositivePatchCases(path)
	if err == nil {
		t.Fatal("expected an error for op: bogus")
	}
	if !strings.Contains(err.Error(), `unknown op "bogus"`) {
		t.Fatalf("error %q does not name the offending op", err)
	}
}

func TestLoadExtensionManifestRejectsUnknownPipeline(t *testing.T) {
	path := writeManifestFixture(t, `
version: "0.2"
extension: fixture
tests:
  - id: fixture.bad_pipeline
    type: negative_patch
    pipeline: v1
    base: input
    patches:
      - file: business.ir.yaml
        op: replace
        path: /name
        value: x
    expect_codes: [PRES-001]
`)

	_, err := loadNegativePatchCases(path)
	if err == nil {
		t.Fatal("expected an error for pipeline: v1")
	}
	if !strings.Contains(err.Error(), `unknown pipeline "v1"`) {
		t.Fatalf("error %q does not name the offending pipeline", err)
	}
}

// A legal manifest still loads, and each loader still sees only its own type.
func TestLoadExtensionManifestAcceptsValidManifest(t *testing.T) {
	path := writeManifestFixture(t, `
version: "0.2"
extension: fixture
tests:
  - id: fixture.negative
    type: negative_patch
    pipeline: v2
    base: input
    patches:
      - file: business.ir.yaml
        op: replace
        path: /name
        value: x
    expect_codes: [PRES-001]
  - id: fixture.positive
    type: positive_patch
    base: input
    patches:
      - file: business.ir.yaml
        op: add
        path: /notes
        value: y
    expect_codes: [PRES-002]
`)

	negative, err := loadNegativePatchCases(path)
	if err != nil {
		t.Fatalf("load negative cases: %v", err)
	}
	if len(negative) != 1 || negative[0].id != "fixture.negative" {
		t.Fatalf("negative cases = %+v, want only fixture.negative", negative)
	}

	positive, err := loadPositivePatchCases(path)
	if err != nil {
		t.Fatalf("load positive cases: %v", err)
	}
	if len(positive) != 1 || positive[0].id != "fixture.positive" {
		t.Fatalf("positive cases = %+v, want only fixture.positive", positive)
	}
}

// The shipped extensions are the closed-set evidence: every tests[].type they
// declare must remain legal under M1.
func TestRepositoryExtensionManifestsPassValidation(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join("..", "..", "conformance", "extensions", "*", "manifest.yaml"))
	if err != nil {
		t.Fatalf("glob manifests: %v", err)
	}
	if len(paths) == 0 {
		t.Fatal("no extension manifests found")
	}
	for _, path := range paths {
		if _, err := loadExtensionManifest(path); err != nil {
			t.Errorf("%s: %v", path, err)
		}
	}
}
