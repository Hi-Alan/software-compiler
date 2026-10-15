package compile_test

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/compile"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/pass"
	"github.com/Alan/SoftwareCompiler/internal/presentation"
	"github.com/Alan/SoftwareCompiler/internal/projection"
)

// This file is the zero-regression half of the R14 batch. The API-only
// declaration form (`kind: api`) is an ADDITION to the Presentation Spec, so
// every existing `kind: list|form` declaration must derive exactly what it
// derived before. The tests below pin that against the two real inputs that
// carry existing declarations — examples/crm and the presentation.x6
// conformance fixture — rather than against a synthetic spec, because a
// synthetic spec would not exercise the compose column, the form groups or the
// cross-entity reference that make those inputs worth guarding.

// entityWant is one entity's expected L2 read shape.
type entityWant struct {
	entity     string
	list, get  []string
	wantTrimTo string
}

// TestExistingPSDeclarationsUnchangedByAPIKind is the "nothing else moved"
// guard. It reads the two real PS inputs and asserts the derived L2 key sets.
//
// The assertions are on the DERIVED key sets, not on "the api branch is
// reachable": the failure this guards against is not a crash, it is an api case
// that quietly changes what a list or form view grants. Only reading the
// derived answer catches that.
func TestExistingPSDeclarationsUnchangedByAPIKind(t *testing.T) {
	for _, tc := range []struct {
		name     string
		inputDir string
	}{
		{"crm", "../../examples/crm"},
		{"presentation.x6", "../../conformance/extensions/presentation.x6/input"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cap, spec := loadCapIRAndSpec(t, tc.inputDir)

			// Every declaration in these inputs predates this batch. An api one
			// appearing here would mean the input was edited, and the "zero
			// regression" claim would no longer be about what it says.
			for _, v := range spec.Views {
				if v.Kind == "api" {
					t.Fatalf("fixture %s carries a kind:api declaration (%s); this test guards the PRE-EXISTING ones", tc.name, v.ID)
				}
			}

			dp, diags := projection.DeriveV2FromPS(cap, spec)
			if diagnostic.HasErrors(diags) {
				t.Fatalf("DeriveV2FromPS: %v", messages(diags))
			}

			// Each fixture's expected sets, verified by hand against its PS
			// declarations rather than transcribed from a run:
			//
			//   crm/Customer — the list view grants the compose column
			//   (identity ⇒ name+level) plus phone; the form's two groups grant
			//   name, phone, level. Union {name, level, phone} + system carry.
			//   crm/Contact — list grants name/email/customer, form the same
			//   three. crm/Visit — NO declaration at all, so this row is the
			//   no-consumer wide-baseline fallback: reporting metrics are not
			//   read fields, so the fallback carries the entity's own four.
			//   x6/Customer — the list view grants the compose column
			//   (identity ⇒ name+tier) plus name; the form grants tier, name.
			//   ssn is cropped on x6 (field-security readable_by names a role
			//   no role table declares) and absent from every key set — this
			//   also confirms the api addition did not disturb the crop, which
			//   is the authorization bridge the new form shares.
			//
			// crm has no field-security at all, so its AuthTrimmed is empty and
			// asserting a trim there would be asserting a rule the input does
			// not exercise.
			wantByFixture := map[string][]entityWant{
				"crm": {
					{entity: "Customer", list: []string{"id", "level", "name", "phone", "created_at", "updated_at"},
						get: []string{"id", "level", "name", "phone", "created_at", "updated_at"}},
					{entity: "Contact", list: []string{"id", "customer", "email", "name", "created_at", "updated_at"},
						get: []string{"id", "customer", "email", "name", "created_at", "updated_at"}},
					// No view consumes Visit ⇒ the no-consumer fallback.
					{entity: "Visit", list: []string{"id", "customer", "status", "amount", "created_at", "updated_at"},
						get: []string{"id", "customer", "status", "amount", "created_at", "updated_at"}},
				},
				"presentation.x6": {
					{entity: "Customer", list: []string{"id", "name", "tier", "created_at", "updated_at"},
						get: []string{"id", "name", "tier", "created_at", "updated_at"}, wantTrimTo: "ssn"},
				},
			}
			for _, want := range wantByFixture[tc.name] {
				ep := entityProjection(t, dp, want.entity)
				if ep == nil {
					t.Fatalf("%s: entity %s missing from L2 entirely", tc.name, want.entity)
				}
				if !reflect.DeepEqual(ep.ListKeys, want.list) {
					t.Errorf("%s ListKeys = %v, want %v", want.entity, ep.ListKeys, want.list)
				}
				if !reflect.DeepEqual(ep.GetKeys, want.get) {
					t.Errorf("%s GetKeys = %v, want %v", want.entity, ep.GetKeys, want.get)
				}
				if want.wantTrimTo != "" && !hasKey(ep.AuthTrimmed, want.wantTrimTo) {
					t.Errorf("%s AuthTrimmed = %v, want it to carry %q", want.entity, ep.AuthTrimmed, want.wantTrimTo)
				}
				if hasKey(ep.ListKeys, "ssn") {
					t.Errorf("%s ListKeys carries cropped ssn: %v", want.entity, ep.ListKeys)
				}
				if hasKey(ep.GetKeys, "ssn") {
					t.Errorf("%s GetKeys carries cropped ssn: %v", want.entity, ep.GetKeys)
				}
			}
		})
	}
}

// TestExistingPSInputsStillCompile is the end-to-end half: both real inputs
// must still compile through the v2 path with the schema's third kind in place.
// The test above reads the derivation directly and would not notice if the api
// form had broken parsing or validation.
func TestExistingPSInputsStillCompile(t *testing.T) {
	for _, tc := range []struct {
		name     string
		inputDir string
	}{
		{"crm", "../../examples/crm"},
		{"presentation.x6", "../../conformance/extensions/presentation.x6/input"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := t.TempDir()
			res, err := compile.Run(compile.Options{
				InputDir:  tc.inputDir,
				OutputDir: out,
				Pipeline:  compile.PipelineV2,
			})
			if err != nil {
				t.Fatalf("compile %s: %v", tc.inputDir, err)
			}
			for _, d := range res.Diagnostics {
				if d.Severity == diagnostic.SeverityError {
					t.Fatalf("compile %s reported %s: %s", tc.inputDir, d.Code, d.Message)
				}
			}
			// The pages must still be there. An api declaration derives none,
			// so a regression that made the third kind swallow list/form pages
			// would show up as a missing page rather than as a diagnostic.
			if res.FrontendV2 == nil || len(res.FrontendV2.Pages) == 0 {
				t.Fatalf("%s lowered no pages", tc.name)
			}
			listPages := 0
			for i := range res.FrontendV2.Pages {
				if res.FrontendV2.Pages[i].Kind == "list" {
					listPages++
				}
			}
			if listPages == 0 {
				t.Fatalf("%s lowered no list page: %d pages total", tc.name, len(res.FrontendV2.Pages))
			}
			if _, err := os.Stat(filepath.Join(out, "ir", "data.projection.yaml")); err != nil {
				t.Fatalf("data.projection.yaml not written: %v", err)
			}
		})
	}
}

// TestAPIKindValidation covers the structural rules the schema states for the
// new kind. Each case names the rule it pins, because "an invalid declaration
// was rejected" and "the right invalid declaration was rejected" are different
// amounts of evidence.
func TestAPIKindValidation(t *testing.T) {
	const head = "version: \"0.1\"\napp: apitest\nviews:\n"
	for _, tc := range []struct {
		name     string
		body     string
		wantErrs []string
	}{
		{
			name:     "api without columns is rejected",
			body:     "  - id: a.api\n    entity: Customer\n    kind: api\n",
			wantErrs: []string{"api view must declare at least one column"},
		},
		{
			name:     "api must not carry form fields",
			body:     "  - id: a.api\n    entity: Customer\n    kind: api\n    fields: [name]\n",
			wantErrs: []string{"api view must not declare fields"},
		},
		{
			name:     "api must not carry form groups",
			body:     "  - id: a.api\n    entity: Customer\n    kind: api\n    groups: [{id: g, fields: [name]}]\n",
			wantErrs: []string{"api view must not declare groups"},
		},
		{
			name:     "api must not carry form blocks",
			body:     "  - id: a.api\n    entity: Customer\n    kind: api\n    blocks: [{id: b, type: field-group, fields: [name]}]\n",
			wantErrs: []string{"api view must not declare blocks"},
		},
		{
			name:     "unknown kind stays rejected",
			body:     "  - id: a.api\n    entity: Customer\n    kind: dashboard\n    columns: [{name: name}]\n",
			wantErrs: []string{"kind list|form|api"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			diags := loadSpecDiags(t, head+tc.body)
			for _, want := range tc.wantErrs {
				if !anyContains(diags, want) {
					t.Errorf("want a diagnostic containing %q, got %v", want, messages(diags))
				}
			}
		})
	}
}

// TestAPIKindAcceptedByValidation is the other side: a well-formed api
// declaration must produce NO structural diagnostic. Without it, the rejection
// cases above would also pass against an implementation that rejects api
// outright — which would satisfy every one of them.
func TestAPIKindAcceptedByValidation(t *testing.T) {
	body := "version: \"0.1\"\napp: apitest\nviews:\n" +
		"  - id: a.api\n    entity: Customer\n    kind: api\n    columns:\n      - {name: name}\n      - {name: tier}\n"
	spec, diags := loadSpec(t, body)
	if diagnostic.HasErrors(diags) {
		t.Fatalf("a well-formed api declaration was rejected: %v", messages(diags))
	}
	if len(spec.Views) != 1 || spec.Views[0].Kind != "api" {
		t.Fatalf("api declaration did not survive loading: %+v", spec.Views)
	}
	if len(spec.Views[0].Columns) != 2 {
		t.Fatalf("api columns = %d, want 2", len(spec.Views[0].Columns))
	}
}

// --- helpers ---

// loadCapIRAndSpec rebuilds the same CapIR + PS pair the v2 pipeline derives
// from, without going through a full compile: the input contract is built
// Kernel-side from the BIR and the PS is loaded from the same directory.
func loadCapIRAndSpec(t *testing.T, inputDir string) (*capir.Document, *presentation.Spec) {
	t.Helper()
	check, err := compile.Check(inputDir)
	if err != nil {
		t.Fatalf("Check %s: %v", inputDir, err)
	}
	tables := bir.ValidateUnitTables(check.Business, func(string, diagnostic.Severity, string, string) {})
	check.Capability.InputContract = pass.BuildInputContract(check.Business, tables)
	spec, found, diags, err := presentation.LoadFromDir(inputDir)
	if err != nil {
		t.Fatalf("LoadFromDir %s: %v", inputDir, err)
	}
	if !found {
		t.Fatalf("%s has no presentation.yaml", inputDir)
	}
	if diagnostic.HasErrors(diags) {
		t.Fatalf("%s PS structural diagnostics: %v", inputDir, messages(diags))
	}
	return check.Capability, spec
}

func loadSpec(t *testing.T, body string) (*presentation.Spec, []diagnostic.Diagnostic) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "presentation.yaml"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	spec, found, diags, err := presentation.LoadFromDir(dir)
	if err != nil {
		t.Fatalf("LoadFromDir: %v", err)
	}
	if !found {
		t.Fatal("spec not found")
	}
	return spec, diags
}

func loadSpecDiags(t *testing.T, body string) []diagnostic.Diagnostic {
	t.Helper()
	_, diags := loadSpec(t, body)
	return diags
}

// entityProjection finds one entity's L2 projection. Returning nil for a
// missing entity lets the same expectation table serve both fixtures, which
// declare different entity sets.
func entityProjection(t *testing.T, dp *projection.Projection, name string) *projection.EntityProjection {
	t.Helper()
	for i := range dp.Entities {
		if dp.Entities[i].Entity == name {
			return &dp.Entities[i]
		}
	}
	return nil
}

func hasKey(keys []string, name string) bool {
	for _, k := range keys {
		if k == name {
			return true
		}
	}
	return false
}

func anyContains(diags []diagnostic.Diagnostic, want string) bool {
	for _, d := range diags {
		if strings.Contains(d.Message, want) {
			return true
		}
	}
	return false
}

func messages(diags []diagnostic.Diagnostic) []string {
	out := make([]string, 0, len(diags))
	for _, d := range diags {
		out = append(out, d.Code+": "+d.Message)
	}
	return out
}
