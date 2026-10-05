package conformance

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

// writeGolden drops a `expected/diagnostics.json` body into a temp dir and
// returns its path.
func writeGolden(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "diagnostics.json")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func diag() diagnostic.Diagnostic {
	return diagnostic.Diagnostic{
		Code:     "KERN-010",
		Severity: diagnostic.SeverityError,
		Message:  "Level 1 permits only one collection from an entity to \"Source\"",
		Location: "entities[0].relations[1].target",
	}
}

// An explicit `"location": ""` in the golden is an assertion that the compiler
// emits an empty location. Under the old `!= ""` guard this was silently
// skipped, so the case passed no matter what the compiler produced. Both
// directions matter: a non-empty actual must fail against an empty expectation,
// and a non-empty expectation must fail against an empty actual.
func TestDiagnosticsGoldenEmptyLocationIsAnAssertion(t *testing.T) {
	wantEmpty := diag()
	wantEmpty.Location = "THIS-ACTUAL-LOCATION-IS-NOT-EMPTY"
	path := writeGolden(t, `[{"code":"KERN-010","severity":"error","location":""}]`)
	if err := compareDiagnosticsFile(path, []diagnostic.Diagnostic{wantEmpty}); err == nil {
		t.Error("golden location \"\" must reject a non-empty actual location; " +
			"an omitted or empty golden field must not silently skip the comparison")
	}

	gotEmpty := diag()
	gotEmpty.Location = ""
	path = writeGolden(t, `[{"code":"KERN-010","severity":"error","location":"entities[0].relations[1].target"}]`)
	if err := compareDiagnosticsFile(path, []diagnostic.Diagnostic{gotEmpty}); err == nil {
		t.Error("golden location must reject an empty actual location")
	}
}

// Same for `message`: an explicit empty string is a real assertion.
// The fixture uses a legal-but-wrong actual value. Garbage that fails to parse
// would only prove the field was read; a well-formed message that differs
// proves it was compared.
func TestDiagnosticsGoldenEmptyMessageIsAnAssertion(t *testing.T) {
	got := diag()
	got.Message = "a legal but different message"
	path := writeGolden(t, `[{"code":"KERN-010","severity":"error","message":""}]`)
	err := compareDiagnosticsFile(path, []diagnostic.Diagnostic{got})
	if err == nil {
		t.Fatal("golden message \"\" must reject a non-empty actual message")
	}
	if !strings.Contains(err.Error(), "message") {
		t.Errorf("error must name the offending field, got %q", err)
	}
}

// A present-but-wrong value in either optional field must fail. This is the
// case that proves the fields are compared rather than merely parsed.
func TestDiagnosticsGoldenComparesPresentMessageAndLocation(t *testing.T) {
	got := diag()

	path := writeGolden(t, `[{"code":"KERN-010","severity":"error","message":"a different message"}]`)
	if err := compareDiagnosticsFile(path, []diagnostic.Diagnostic{got}); err == nil {
		t.Error("a differing golden message must fail")
	}

	path = writeGolden(t, `[{"code":"KERN-010","severity":"error","location":"entities[9].name"}]`)
	if err := compareDiagnosticsFile(path, []diagnostic.Diagnostic{got}); err == nil {
		t.Error("a differing golden location must fail")
	}
}

// Omission remains a deliberate opt-out rather than an accident of decoding, so
// a golden that pins only code+severity still passes. Without this the suite
// would force every future golden to spell out prose.
func TestDiagnosticsGoldenOmittedFieldsAssertNothing(t *testing.T) {
	got := diag()
	path := writeGolden(t, `[{"code":"KERN-010","severity":"error"}]`)
	if err := compareDiagnosticsFile(path, []diagnostic.Diagnostic{got}); err != nil {
		t.Errorf("omitted optional fields must not be compared, got %v", err)
	}
}

// The empty-array golden is a count assertion, not a skipped comparison: a
// non-empty actual must fail it. `conformance/level-2/procurement` and five
// other suites ship `[]`, and the count check is what holds them to "emits no
// diagnostics" rather than to "nothing was examined".
func TestDiagnosticsGoldenEmptyArrayStillEnforcesCount(t *testing.T) {
	path := writeGolden(t, `[]`)
	if err := compareDiagnosticsFile(path, []diagnostic.Diagnostic{diag()}); err == nil {
		t.Error("an empty-array golden must reject a non-empty actual diagnostic list")
	}
	if err := compareDiagnosticsFile(path, nil); err != nil {
		t.Errorf("an empty-array golden must accept an empty actual list, got %v", err)
	}
}
