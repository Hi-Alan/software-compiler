package conformance

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/projection/wire"
	render2 "github.com/Alan/SoftwareCompiler/internal/render/v2"
)

// The T2 scenario engine's negative cases. The assertions below are the ones
// the plan demands prove themselves: a wrong expected value must fail the
// scenario, a cropped key must be assertable absent, and a role outside the
// target's declared set must fail closed.

func decodeJSON(t *testing.T, body string) any {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(body), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestJSONExpectationLiteralPassesAndFails(t *testing.T) {
	root := decodeJSON(t, `{"name":"Acme","level":3,"ok":true}`)
	if err := assertJSONExpectations(root, map[string]any{"name": "Acme", "level": 3, "ok": true}); err != nil {
		t.Fatalf("matching expectations must pass: %v", err)
	}
	// The deliberate-wrong-value negative: the expectation that does not
	// hold must fail the scenario, naming the path.
	err := assertJSONExpectations(root, map[string]any{"name": "Other"})
	if err == nil {
		t.Fatal("a wrong expected value must fail")
	}
	if !strings.Contains(err.Error(), "name") {
		t.Fatalf("failure should name the path: %v", err)
	}
}

func TestJSONExpectationAbsentMatcher(t *testing.T) {
	root := decodeJSON(t, `{"name":"Acme"}`)
	if err := assertJSONExpectations(root, map[string]any{"internal_token": map[string]any{"absent": true}}); err != nil {
		t.Fatalf("absent key satisfies {absent: true}: %v", err)
	}
	// And the presence of the cropped key must fail — this is the assertion
	// that keeps a leaked write_only field from going green.
	if err := assertJSONExpectations(root, map[string]any{"name": map[string]any{"absent": true}}); err == nil {
		t.Fatal("a present key must fail the absent expectation")
	}
}

func TestJSONExpectationMatcherClosedSet(t *testing.T) {
	root := decodeJSON(t, `{"name":"Acme"}`)
	// An unknown matcher is an error, never a silent literal comparison.
	err := assertJSONExpectations(root, map[string]any{"name": map[string]any{"regexx": "x"}})
	if err == nil {
		t.Fatal("an unknown matcher must fail")
	}
	if !strings.Contains(err.Error(), "unknown matcher") {
		t.Fatalf("error should name the closed set: %v", err)
	}
	if err := assertJSONExpectations(root, map[string]any{"name": map[string]any{"regex": "^Ac.e$"}}); err != nil {
		t.Fatalf("a matching regex must pass: %v", err)
	}
	if err := assertJSONExpectations(root, map[string]any{"name": map[string]any{"regex": "^Other$"}}); err == nil {
		t.Fatal("a non-matching regex must fail")
	}
}

// sampleWire is the wire contract the keyset assertions resolve against —
// the independent expectation source, exactly as the compiler derives it.
func sampleWire() *wire.Contract {
	return &wire.Contract{
		ReadShapes: []wire.ReadShape{
			{Entity: "Customer", ListKeys: []string{"id", "name"}, GetKeys: []string{"id", "name", "note"}},
		},
	}
}

func TestKeysetAssertionBothDirections(t *testing.T) {
	contract := sampleWire()
	want, err := resolveWireKeyset(contract, "wire.read_shapes.Customer.get_keys")
	if err != nil {
		t.Fatal(err)
	}
	if len(want) != 3 {
		t.Fatalf("resolved key set wrong: %v", want)
	}
	// A response carrying exactly the declared keys passes; one extra key or
	// one missing key both fail — the closed set, not a subset test.
	got, err := objectKeysOf(decodeJSON(t, `{"id":1,"name":"x","note":"y"}`), "")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("keysets should match: %v vs %v", got, want)
	}
	extra, _ := objectKeysOf(decodeJSON(t, `{"id":1,"name":"x","note":"y","leaked":"z"}`), "")
	if strings.Join(extra, ",") == strings.Join(want, ",") {
		t.Fatal("an extra key must not satisfy the closed key set")
	}
	missing, _ := objectKeysOf(decodeJSON(t, `{"id":1,"name":"x"}`), "")
	if strings.Join(missing, ",") == strings.Join(want, ",") {
		t.Fatal("a missing key must not satisfy the closed key set")
	}
}

func TestResolveWireKeysetRejectsBadReferences(t *testing.T) {
	contract := sampleWire()
	for _, ref := range []string{
		"read_shapes.Customer.get_keys",
		"wire.read_shapes.Customer.ger_keys",
		"wire.read_shapes.NoSuch.get_keys",
		"wire.read_shapes.Customer",
	} {
		if _, err := resolveWireKeyset(contract, ref); err == nil {
			t.Errorf("reference %q must be rejected", ref)
		}
	}
}

// TestLoadScenarioRejectsAssertionless pins the scenario loader's closed
// rules: a step with no expected status asserts nothing and is rejected.
func TestLoadScenarioRejectsAssertionless(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.yaml")
	if err := os.WriteFile(path, []byte("name: bad\nsteps:\n  - request:\n      method: GET\n      path: /api/customers\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := loadScenarioFile(path); err == nil {
		t.Fatal("a scenario with no expected status must be rejected")
	}
}

// TestRuntimeTargetValidation pins the load-time rules on the runtime
// section: an incomplete runtime (no prepare/start/ready) is a load error,
// and the stop method is a closed set.
func TestRuntimeTargetValidation(t *testing.T) {
	dir := t.TempDir()
	manifest := `name: fixture
kind: backend
root: backend
skeleton: skeleton
overlays: overlays
runtime:
  start: echo up
  ready_url: http://127.0.0.1:{{ .Port }}/probe
  prepare:
    - run: echo seed
`
	path := filepath.Join(dir, "target.v2.yaml")
	if err := os.WriteFile(path, []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := render2.LoadTarget(dir); err != nil {
		t.Fatalf("a complete runtime section must load: %v", err)
	}
	// Missing prepare.
	if err := os.WriteFile(path, []byte(strings.Replace(manifest, "  prepare:\n    - run: echo seed\n", "", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := render2.LoadTarget(dir); err == nil {
		t.Fatal("runtime without prepare must fail to load")
	}
	// An unknown stop method.
	withStop := strings.Replace(manifest, "  start: echo up\n", "  start: echo up\n  stop: disintegrate\n", 1)
	if err := os.WriteFile(path, []byte(withStop), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := render2.LoadTarget(dir); err == nil {
		t.Fatal("an unknown stop method must fail to load")
	}
	// Roles without a header.
	withAuth := strings.Replace(manifest, "  start: echo up\n", "  start: echo up\n  auth:\n    roles:\n      finance: Bearer x\n", 1)
	if err := os.WriteFile(path, []byte(withAuth), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := render2.LoadTarget(dir); err == nil {
		t.Fatal("auth roles without a header must fail to load")
	}
}

// TestSubstituteVarsKeepsUnknownPlaceholders: a variable the session never
// saved stays in the text and fails downstream, instead of silently becoming
// an empty string.
func TestSubstituteVarsKeepsUnknownPlaceholders(t *testing.T) {
	got := substituteVars("/api/customers/{customer_id}", map[string]string{"customer_id": "5"})
	if got != "/api/customers/5" {
		t.Fatalf("substitution wrong: %q", got)
	}
	if got := substituteVars("/api/{missing}", map[string]string{}); got != "/api/{missing}" {
		t.Fatalf("unknown placeholder must stay: %q", got)
	}
}

// TestScenarioStepRejectsRoleOutsideClosedSet exercises the auth check
// without a live service: the role lookup happens before any request is
// made, so a mistyped role fails the scenario at the runner, not with a
// confusing 401.
func TestScenarioStepRejectsRoleOutsideClosedSet(t *testing.T) {
	session := &runtimeSession{
		auth: &render2.RuntimeAuth{Header: "Authorization", Roles: map[string]string{"finance": "Bearer x"}},
		rt:   &render2.RuntimeDesc{},
		vars: map[string]string{},
	}
	step := scenarioStep{
		Request: scenarioRequest{Method: "GET", Path: "/api/customers", AsRole: "finace"},
		Expect:  scenarioExpect{Status: 200},
	}
	err := session.runScenarioStep(step, map[string]string{}, sampleWire())
	if err == nil {
		t.Fatal("a role outside the declared set must fail the step")
	}
	if !strings.Contains(err.Error(), "outside the target's declared role set") {
		t.Fatalf("error should name the closed set: %v", err)
	}
}
