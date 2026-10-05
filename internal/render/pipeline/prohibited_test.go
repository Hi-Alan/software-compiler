package pipeline_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/render/pipeline"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// A field the authorization does not admit reaches the Form Request carrying
// `prohibited`. It must reach it as exactly that, on every official backend
// target.
//
// The rule is what stops a silently discarded value: the field is cropped from
// the resource shape, the model's fillable list is derived from that shape, and
// a value validation still accepts therefore passes the request and vanishes at
// insert. `prohibited` refuses the request instead, so the loss is reported to
// the client.
//
// Asserting the rendered file rather than the IR is deliberate. The failure this
// guards is a target that has no `prohibited` fragment registered: composeFieldRules
// would return an error and the compile would fail loudly, but a target that
// registered a fragment with the wrong body would emit a rule that accepts
// everything while every IR-level assertion stayed green.
func prohibitedBackendIR() *tir.BackendIR {
	return &tir.BackendIR{
		Version: "1",
		Target:  "laravel",
		App:     tir.AppMeta{Name: "shop", Title: "Shop"},
		Schema: tir.Schema{Tables: []tir.Table{{
			Name:    "customers",
			Columns: []tir.Column{{Name: "id", Type: "id"}, {Name: "name", Type: "string", Max: 255}, {Name: "ssn", Type: "string", Max: 255}},
		}}},
		Resources: []tir.Resource{{
			Name:   "Customer",
			Table:  "customers",
			Fields: []tir.ResourceField{{Name: "name", Column: "name", Type: "string"}},
		}},
		Endpoints: []tir.Endpoint{{
			Resource:  "Customer",
			Style:     "rest_resource",
			Path:      "/customers",
			Parameter: "customer",
			Actions:   []string{"list", "create", "get", "update", "delete"},
			Validation: tir.EndpointValidation{
				Create: []tir.FieldConstraints{
					{Field: "name", Constraints: []tir.Constraint{{Kind: "required"}, {Kind: "string", Max: 255}}},
					{Field: "ssn", Constraints: []tir.Constraint{{Kind: "prohibited"}}},
				},
				Update: []tir.FieldConstraints{
					{Field: "name", Constraints: []tir.Constraint{{Kind: "required"}, {Kind: "string", Max: 255}}},
					{Field: "ssn", Constraints: []tir.Constraint{{Kind: "prohibited"}}},
				},
			},
		}},
	}
}

// The `nullable` that composeFieldRules prepends to every optional field must not
// appear on a prohibited one.
//
// It is not merely redundant there. `'nullable', 'prohibited'` reads as a rule
// set that permits a null value, which is the opposite of what the field's
// exclusion means, and the ambiguity lands in generated code a reader has to
// take at face value. Absence of the key is what `prohibited` wants, so nothing
// needs prepending for it.
func TestProhibitedFieldCarriesNoNullableRule(t *testing.T) {
	root := repoTemplatesRoot(t)
	manifests, err := filepath.Glob(filepath.Join(root, "*", "target.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if len(manifests) == 0 {
		t.Fatalf("no backend target manifests under %s", root)
	}

	seen := 0
	for _, manifestPath := range manifests {
		dir := filepath.Dir(manifestPath)
		m, err := pipeline.LoadManifest(dir)
		if err != nil {
			t.Fatalf("%s: %v", manifestPath, err)
		}
		if m.Kind != pipeline.KindBackend {
			continue
		}
		seen++
		t.Run(m.Name, func(t *testing.T) {
			out := t.TempDir()
			ir := prohibitedBackendIR()
			ir.Target = m.Name
			if err := pipeline.RunBackend(m, ir, out); err != nil {
				t.Fatalf("RunBackend(%s): %v", m.Name, err)
			}
			for _, rel := range []string{
				"app/Http/Requests/Customer/StoreCustomerRequest.php",
				"app/Http/Requests/Customer/UpdateCustomerRequest.php",
			} {
				body, err := os.ReadFile(filepath.Join(out, rel))
				if err != nil {
					t.Fatalf("%s target did not emit %s: %v", m.Name, rel, err)
				}
				got := string(body)
				rule := ssnRuleLine(t, got)
				if rule != "'ssn' => ['prohibited']," {
					t.Fatalf("%s %s ssn rule = %q, want 'ssn' => ['prohibited'],", m.Name, rel, rule)
				}
			}
		})
	}
	if seen == 0 {
		t.Fatal("no backend targets exercised; the assertion would pass vacuously")
	}
}

// ssnRuleLine extracts the ssn rule from a generated Form Request so the
// assertion reads one line rather than substring-matching the whole file. It
// fails when the line is absent, which is what keeps "the rule vanished
// entirely" from being reported as a mismatch of something else.
func ssnRuleLine(t *testing.T, body string) string {
	t.Helper()
	for _, line := range strings.Split(body, "\n") {
		if strings.Contains(line, "'ssn' =>") {
			return strings.TrimSpace(line)
		}
	}
	t.Fatalf("no ssn rule in generated Form Request:\n%s", body)
	return ""
}
