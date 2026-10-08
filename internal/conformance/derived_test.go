package conformance

import (
	"strings"
	"testing"

	wirepkg "github.com/Alan/SoftwareCompiler/internal/projection/wire"
	"github.com/Alan/SoftwareCompiler/internal/tir2"
)

// The derived-smoke negative and shape tests. The derived scenarios' value
// depends entirely on where their expectations come from — the wire contract
// and the TIR — so these tests pin both the assembly and the independence.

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

func derivedBackend() *tir2.Backend {
	return &tir2.Backend{
		Entities: []tir2.Entity{{Name: "Customer", Table: "customers"}},
		Endpoints: []tir2.Endpoint{{
			Resource: "Customer",
			Path:     "customers",
			Actions:  []string{"list", "create", "get", "update", "delete"},
			Validation: tir2.EndpointValidation{
				Create: []tir2.FieldConstraints{
					{Field: "name", Constraints: []tir2.Constraint{{Kind: "required"}}},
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
			Name: "list", Method: "GET", Path: "/api/customers",
			Response:   "CustomerListResponse",
			Pagination: &wirepkg.PaginationShape{Mode: "page"},
		}},
	}}
	return c
}

func TestDerivedSmokeScenarioShape(t *testing.T) {
	scenarios, err := deriveSmokeScenarios(sampleMatrix(), derivedViewWire(), derivedBackend())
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
	scenarios, err := deriveSmokeScenarios(matrix, derivedViewWire(), derivedBackend())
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
	if _, err := deriveSmokeScenarios(matrix, derivedViewWire(), derivedBackend()); err == nil {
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
	scenarios, err := deriveSmokeScenarios(sampleMatrix(), derivedViewWire(), derivedBackend())
	if err != nil {
		t.Fatal(err)
	}
	ref := scenarios[0].Steps[1].Expect.Keyset.Equals
	if _, err := resolveWireKeyset(other, ref); err == nil {
		t.Fatal("a keyset reference the contract cannot answer must fail the scenario")
	}
}
