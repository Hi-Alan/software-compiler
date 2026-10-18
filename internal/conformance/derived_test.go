package conformance

import (
	"strings"
	"testing"

	wirepkg "github.com/Alan/SoftwareCompiler/internal/projection/wire"
	render2 "github.com/Alan/SoftwareCompiler/internal/render/v2"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// The derived-smoke negative and shape tests. The derived scenarios' value
// depends entirely on where their expectations come from — the wire contract
// and the TIR — so these tests pin both the assembly and the independence.

// derivedTransport is the target's own wire join, built the way the renderer
// builds it (a Target whose transport.api_prefix is the only input). Using
// the real function keeps these tests honest about the one place the prefix
// is applied.
func derivedTransport(prefix string) func(string) string {
	t := &render2.Target{Transport: render2.TransportDesc{APIPrefix: prefix}}
	return t.TransportURL
}

func sampleMatrix() *smokeMatrix {
	return &smokeMatrix{Derived: []smokeDerived{{
		Entity: "Customer",
		Seed:   map[string]any{"name": "Smoke", "phone": "x"},
	}}}
}

func derivedWire() *wirepkg.Contract {
	return &wirepkg.Contract{
		ReadShapes: []wirepkg.ReadShape{{
			Entity:      "Customer",
			ListKeys:    []string{"id", "name", "phone"},
			GetKeys:     []string{"id", "name", "phone"},
			AuthTrimmed: []string{"internal_note"},
		}},
	}
}

func derivedBackend() *tir.Backend {
	return &tir.Backend{
		Entities: []tir.Entity{{Name: "Customer", Table: "customers"}},
		Endpoints: []tir.Endpoint{{
			Resource: "Customer",
			Path:     "customers",
			Actions:  []string{"list", "create", "get", "update", "delete"},
			Validation: tir.EndpointValidation{
				Create: []tir.FieldConstraints{
					{Field: "name", Constraints: []tir.Constraint{{Kind: "required"}}},
				},
			},
		}},
	}
}

func derivedViewWire() *wirepkg.Contract {
	c := derivedWire()
	c.Views = []wirepkg.ViewShape{{
		ViewID: "customer.list.default", Kind: "list", Entity: "Customer",
		Sources: []wirepkg.Source{{
			// The wire contract carries the resource path; the mount prefix
			// is the target's, applied by transport at request time.
			Name: "list", Method: "GET", Path: "/customers",
			Response:   "CustomerListResponse",
			Pagination: &wirepkg.PaginationShape{Mode: "page"},
		}},
	}}
	return c
}

func TestDerivedSmokeScenarioShape(t *testing.T) {
	scenarios, err := deriveSmokeScenarios(sampleMatrix(), derivedViewWire(), derivedBackend(), derivedTransport("/api"))
	if err != nil {
		t.Fatal(err)
	}
	if len(scenarios) != 1 {
		t.Fatalf("one derived scenario expected, got %d", len(scenarios))
	}
	s := scenarios[0]
	if s.Name != "derived.customer" {
		t.Fatalf("scenario name wrong: %q", s.Name)
	}
	// seed POST → list keyset → detail keyset (+ cropped absent) →
	// missing-required POST.
	if len(s.Steps) != 4 {
		t.Fatalf("expected 4 steps, got %d", len(s.Steps))
	}
	// The wire names the resource path; the request must reach the mounted
	// path. With transport.api_prefix /api that is /api/customers — the same
	// path the server hangs its routes from.
	for i, want := range []string{"/api/customers", "/api/customers", "/api/customers/{id}", "/api/customers"} {
		if got := s.Steps[i].Request.Path; got != want {
			t.Fatalf("step %d path = %q, want %q", i, got, want)
		}
	}
	if s.Steps[0].Request.Method != "POST" || s.Steps[0].Expect.Status != 201 {
		t.Fatalf("step 0 should be the seed write: %+v", s.Steps[0])
	}
	if s.Steps[1].Expect.Keyset == nil ||
		s.Steps[1].Expect.Keyset.Equals != "wire.read_shapes.Customer.list_keys" ||
		s.Steps[1].Expect.Keyset.Path != "data.0" {
		t.Fatalf("step 1 should assert the list key set: %+v", s.Steps[1].Expect)
	}
	if s.Steps[2].Expect.Keyset == nil ||
		s.Steps[2].Expect.Keyset.Equals != "wire.read_shapes.Customer.get_keys" {
		t.Fatalf("step 2 should assert the entity key set: %+v", s.Steps[2].Expect)
	}
	// The cropped key's absence comes from AuthTrimmed, not from calling the
	// filter under test.
	if got := s.Steps[2].Expect.JSON["internal_note"]; got == nil || got.(map[string]any)["absent"] != true {
		t.Fatalf("step 2 must assert the cropped key absent: %+v", s.Steps[2].Expect.JSON)
	}
	if len(s.Steps[3].Expect.StatusIn) == 0 {
		t.Fatalf("step 3 must accept the framework's validation status: %+v", s.Steps[3].Expect)
	}
	body, err := s.Steps[3].requestBody(nil)
	if err != nil {
		t.Fatal(err)
	}
	// The missing-required write drops exactly the required field from the
	// seed: the verdict is the validator's, not an auth error's.
	if !strings.Contains(body, `"phone"`) || strings.Contains(body, `"name"`) {
		t.Fatalf("missing-required body should drop the required field, got %s", body)
	}
}

// TestDerivedSmokeWithoutSeedOnlyDerivesWriteNegative: without a seed the
// list keyset assertion has no row to look at (vacuously satisfiable), so
// only the empty-body missing-required scenario is derived.
func TestDerivedSmokeWithoutSeedOnlyDerivesWriteNegative(t *testing.T) {
	matrix := &smokeMatrix{Derived: []smokeDerived{{Entity: "Customer"}}}
	scenarios, err := deriveSmokeScenarios(matrix, derivedViewWire(), derivedBackend(), derivedTransport("/api"))
	if err != nil {
		t.Fatal(err)
	}
	if len(scenarios) != 1 {
		t.Fatalf("one derived scenario expected, got %d", len(scenarios))
	}
	if len(scenarios[0].Steps) != 2 {
		t.Fatalf("expected list read + missing-required, got %d steps", len(scenarios[0].Steps))
	}
	if scenarios[0].Steps[0].Expect.Status != 200 {
		t.Fatalf("list read should still be asserted: %+v", scenarios[0].Steps[0])
	}
}

// TestDerivedSmokeRejectsUnknownEntity: a matrix entry the wire contract
// cannot answer is an error, never an empty scenario.
func TestDerivedSmokeRejectsUnknownEntity(t *testing.T) {
	matrix := &smokeMatrix{Derived: []smokeDerived{{Entity: "NoSuch"}}}
	if _, err := deriveSmokeScenarios(matrix, derivedViewWire(), derivedBackend(), derivedTransport("/api")); err == nil {
		t.Fatal("unknown entity must be rejected")
	}
}

// TestDerivedKeysetAssertionFailsOnWrongEntity is the falsification proof at
// the expectation layer: the derived keyset reference resolves against the
// wire contract, so a declaration that names a different contract than the
// one under test cannot silently pass.
func TestDerivedKeysetAssertionFailsOnWrongEntity(t *testing.T) {
	// The derived scenario references Customer's contract; resolve it
	// against a contract that knows a different entity only.
	other := &wirepkg.Contract{
		ReadShapes: []wirepkg.ReadShape{{Entity: "Vendor", ListKeys: []string{"id"}}},
	}
	scenarios, err := deriveSmokeScenarios(sampleMatrix(), derivedViewWire(), derivedBackend(), derivedTransport("/api"))
	if err != nil {
		t.Fatal(err)
	}
	ref := scenarios[0].Steps[1].Expect.Keyset.Equals
	if _, err := resolveWireKeyset(other, ref); err == nil {
		t.Fatal("a keyset reference the contract cannot answer must fail the scenario")
	}
}

// TestDerivedSmokeFollowsTargetPrefix: the prefix belongs to the target, not
// to the wire. A target that mounts its API under /v1 must be driven at
// /v1/customers, and the entity read at /v1/customers/{id} — one prefix, both
// request kinds. A derived path that stayed at /api while the server mounted
// /v1 would be a 404 no assertion could explain.
func TestDerivedSmokeFollowsTargetPrefix(t *testing.T) {
	scenarios, err := deriveSmokeScenarios(sampleMatrix(), derivedViewWire(), derivedBackend(), derivedTransport("/v1"))
	if err != nil {
		t.Fatal(err)
	}
	s := scenarios[0]
	for i, want := range []string{"/v1/customers", "/v1/customers", "/v1/customers/{id}", "/v1/customers"} {
		if got := s.Steps[i].Request.Path; got != want {
			t.Fatalf("step %d path = %q, want %q", i, got, want)
		}
	}
}
