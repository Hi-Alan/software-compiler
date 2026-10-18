package conformance

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	wirepkg "github.com/Alan/SoftwareCompiler/internal/projection/wire"
	"github.com/Alan/SoftwareCompiler/internal/tir"
	"gopkg.in/yaml.v3"
)

// Derived smoke scenarios (task T12a). The wire contract (DP's L4) names,
// per entity, the exact key sets its read endpoints return; the backend TIR
// names the required write parameters. From those two artifacts the runner
// derives, per entity in the sample's smoke matrix:
//
//   a seed write, if the matrix declares one, creating the "existing record"
//     the read endpoints need;
//   the list read — 200, and one row's key set equals the entity's ListKeys;
//   the entity read — 200, and the key set equals GetKeys;
//   the missing-required write — dropping a required field from the seed
//     (or posting an empty body when no seed exists) must be rejected 422/400,
//     after authorization has been satisfied, so an auth error can never
//     mask the input-validation verdict;
//   the cropped-key echo — every AuthTrimmed key must be absent from the read
//     response.
//
// The expectations come from the wire contract and the TIR — artifacts
// derived independently of the HTTP stack under test. The filtered keys'
// absence is asserted against the response, never produced by calling the
// filtering logic. The role and the seed body are NOT derived: they are
// business facts the sample declares in scenarios/smoke.yaml, which is what
// keeps the authorization expectations independent of the implementation.

// smokeMatrix is scenarios/smoke.yaml: the per-entity authorization and seed
// declarations the derived scenarios build on.
type smokeMatrix struct {
	Derived []smokeDerived `yaml:"derived"`
}

type smokeDerived struct {
	// Entity is the entity the scenarios derive for.
	Entity string `yaml:"entity"`
	// AsRole is the semantic role every derived request carries. Omitted for
	// samples whose API accepts anonymous requests.
	AsRole string `yaml:"as_role,omitempty"`
	// Seed is a minimal valid write body. Without it only the
	// missing-required scenario is derived (an empty-body write).
	Seed map[string]any `yaml:"seed,omitempty"`
	// ListKeysetPath locates one row object inside the list envelope. The
	// envelope spelling is target vocabulary (S3-0 §7.3 V1), so the sample
	// declares it; the default `data.0` is the v2 targets' declared ItemsKey.
	ListKeysetPath string `yaml:"list_keyset_path,omitempty"`
}

// loadSmokeMatrix reads scenarios/smoke.yaml; a missing file yields nil (the
// sample derives no scenarios — visible, not silent: the report shows the
// count of derived checks).
func loadSmokeMatrix(path string) (*smokeMatrix, error) {
	body, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var m smokeMatrix
	dec := yaml.NewDecoder(strings.NewReader(string(body)))
	dec.KnownFields(true)
	if err := dec.Decode(&m); err != nil {
		return nil, fmt.Errorf("parse %s: %w", filepath.Base(path), err)
	}
	if len(m.Derived) == 0 {
		return nil, fmt.Errorf("%s declares an empty derived matrix", filepath.Base(path))
	}
	return &m, nil
}

// deriveSmokeScenarios builds one scenario file per matrix entity.
//
// transport is the target's wire join (render2.Target.TransportURL): the
// scenarios below read resource paths out of the wire contract, and a
// request has to reach the path the server actually mounts. Passing the
// join in keeps the prefix in one place — the target manifest — instead of
// hard-coding a second copy here.
func deriveSmokeScenarios(matrix *smokeMatrix, contract *wirepkg.Contract, backend *tir.Backend, transport func(string) string) ([]*scenarioFile, error) {
	shapes := map[string]*wirepkg.ReadShape{}
	for i := range contract.ReadShapes {
		shapes[contract.ReadShapes[i].Entity] = &contract.ReadShapes[i]
	}
	var scenarios []*scenarioFile
	for _, d := range matrix.Derived {
		shape, ok := shapes[d.Entity]
		if !ok {
			return nil, fmt.Errorf("smoke matrix: entity %q has no wire read shape", d.Entity)
		}
		resourcePath, err := listSourcePath(contract, d.Entity)
		if err != nil {
			return nil, fmt.Errorf("smoke matrix: entity %q: %w", d.Entity, err)
		}
		required, err := requiredCreateFields(backend, d.Entity)
		if err != nil {
			return nil, fmt.Errorf("smoke matrix: entity %q: %w", d.Entity, err)
		}
		scenario := deriveScenario(d, shape, resourcePath, required, transport)
		scenarios = append(scenarios, scenario)
	}
	return scenarios, nil
}

// listSourcePath finds the entity's list endpoint path from the wire view
// sources — the same path the frontend API client reads, already
// cross-checked against the backend routes (WIRE-001).
func listSourcePath(contract *wirepkg.Contract, entity string) (string, error) {
	for _, view := range contract.Views {
		if view.Entity != entity || view.Kind != "list" {
			continue
		}
		for _, source := range view.Sources {
			if source.Method == "GET" && source.Pagination != nil {
				return source.Path, nil
			}
		}
	}
	return "", fmt.Errorf("no paginated GET source in the wire contract")
}

// requiredCreateFields collects the required fields of the entity's create
// endpoint from the backend TIR's validation.
func requiredCreateFields(backend *tir.Backend, entity string) ([]string, error) {
	for _, ep := range backend.Endpoints {
		if ep.Resource != entity {
			continue
		}
		hasCreate := false
		for _, action := range ep.Actions {
			if action == "create" {
				hasCreate = true
			}
		}
		if !hasCreate {
			continue
		}
		var required []string
		for _, fc := range ep.Validation.Create {
			for _, c := range fc.Constraints {
				if c.Kind == "required" {
					required = append(required, fc.Field)
				}
			}
		}
		sort.Strings(required)
		return required, nil
	}
	return nil, fmt.Errorf("no create endpoint to derive the missing-required scenario from")
}

// deriveScenario assembles the per-entity scenario. resourcePath is the wire
// contract's spelling of the collection (the resource path, no mount
// prefix); transport turns it into the path a request must reach.
func deriveScenario(d smokeDerived, shape *wirepkg.ReadShape, resourcePath string, required []string, transport func(string) string) *scenarioFile {
	name := "derived." + strings.ToLower(d.Entity)
	scenario := &scenarioFile{
		Name:  name,
		Steps: []scenarioStep{},
	}
	// Every derived request targets the mounted path, never the raw wire
	// resource path: the wire says /customers, the server answers under the
	// declared transport prefix.
	listPath := transport(resourcePath)
	rowPath := d.ListKeysetPath
	if rowPath == "" {
		rowPath = "data.0"
	}
	// Step 1: the seed write, when the matrix declares one. The saved id is
	// what the entity read consumes; the list keyset assertion needs at
	// least one row to exist.
	if len(d.Seed) > 0 {
		scenario.Steps = append(scenario.Steps, scenarioStep{
			Request: scenarioRequest{
				Method: "POST",
				Path:   listPath,
				AsRole: d.AsRole,
				Body:   d.Seed,
			},
			Expect: scenarioExpect{Status: 201},
			Save:   map[string]string{"id": "id"},
		})
	}
	// Step 2: the list read's key set equals the declared ListKeys. The
	// expectation's source is the wire contract, not the response.
	scenario.Steps = append(scenario.Steps, scenarioStep{
		Request: scenarioRequest{Method: "GET", Path: listPath, AsRole: d.AsRole},
		Expect: scenarioExpect{
			Status: 200,
			Keyset: &keysetExpect{Path: rowPath, Equals: "wire.read_shapes." + d.Entity + ".list_keys"},
		},
	})
	// Step 3: the entity read's key set equals GetKeys — only when a seed
	// created a record to read.
	if len(d.Seed) > 0 {
		cropped := map[string]any{}
		for _, key := range shape.AuthTrimmed {
			cropped[key] = map[string]any{"absent": true}
		}
		step := scenarioStep{
			Request: scenarioRequest{
				Method: "GET",
				Path:   transport(resourcePath + "/{id}"),
				AsRole: d.AsRole,
			},
			Expect: scenarioExpect{
				Status: 200,
				Keyset: &keysetExpect{Equals: "wire.read_shapes." + d.Entity + ".get_keys"},
			},
		}
		if len(cropped) > 0 {
			step.Expect.JSON = cropped
		}
		scenario.Steps = append(scenario.Steps, step)
	}
	// Step 4: the missing-required write. When the seed can give up a
	// required field, drop the first; otherwise the empty body is the
	// missing-everything case. Either way authorization (the declared role)
	// is already satisfied, so a 4xx here is the input validator's verdict.
	missing := map[string]any{}
	if len(d.Seed) > 0 {
		for k, v := range d.Seed {
			missing[k] = v
		}
	}
	dropped := ""
	for _, field := range required {
		if _, present := missing[field]; present {
			delete(missing, field)
			dropped = field
			break
		}
	}
	if len(d.Seed) == 0 && len(required) == 0 {
		// A create endpoint with no required fields cannot produce a
		// missing-required case from an empty body; the entity derives no
		// write-negative. The read scenarios above still hold.
		return scenario
	}
	scenario.Steps = append(scenario.Steps, scenarioStep{
		Name: name + ".missing_required" + droppedSuffix(dropped),
		Request: scenarioRequest{
			Method: "POST",
			Path:   listPath,
			AsRole: d.AsRole,
			Body:   missing,
		},
		Expect: scenarioExpect{StatusIn: []int{422, 400}},
	})
	return scenario
}

func droppedSuffix(dropped string) string {
	if dropped == "" {
		return ""
	}
	return "." + dropped
}
