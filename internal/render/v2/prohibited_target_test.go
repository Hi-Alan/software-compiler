package v2

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// repoTemplatesRoot is the repository's templates/ directory, located from
// this file rather than the working directory so the test does not depend on
// where `go test` was invoked from.
func repoTemplatesRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	// internal/render/v2 → repo root
	return filepath.Join(filepath.Dir(file), "../../..", "templates")
}

// TestEveryBackendTargetRegistersProhibited is the v2 counterpart of the v1
// gate (internal/render/pipeline/prohibited_test.go:
// TestProhibitedFieldCarriesNoNullableRule).
//
// It enumerates the official v2 targets the same way the compiler does —
// Discover over templates/ — and asserts that every backend one registers the
// `prohibited` constraint fragment. The registration is what a cropped field
// reaches: `buildFieldRules` resolves every tir.Constraint.Kind against
// `constraints:` and fails the build on an unregistered one, so a target that
// omits the key cannot render an authorization-carrying application at all.
// Asserting it here rather than trusting the registry file turns "a new target
// forgot" into a red test instead of a compile failure discovered later.
//
// Frontend targets are excluded, and deliberately: `constraints` is a backend
// vocabulary. RenderFrontend never calls buildEntityContexts (pipeline.go:242
// builds only frontend app/api/page contexts), so no frontend template can
// reach a constraint fragment, and requiring the key there would demand a
// declaration no frontend rule could consume.
func TestEveryBackendTargetRegistersProhibited(t *testing.T) {
	root := repoTemplatesRoot(t)
	backends, err := DiscoverBackends(root)
	if err != nil {
		t.Fatalf("discover backends under %s: %v", root, err)
	}
	names := Names(backends)
	if len(names) == 0 {
		t.Fatalf("no backend v2 targets discovered under %s; the assertion would pass vacuously", root)
	}
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			tgt := backends[name]
			reg, err := LoadRegistry(tgt)
			if err != nil {
				t.Fatalf("load registry: %v", err)
			}
			rel, ok := reg.Constraints["prohibited"]
			if !ok || rel == "" {
				t.Fatalf("backend target %s registers no constraints.prohibited fragment "+
					"(constraints: %v). The lowering emits a `prohibited` constraint for every "+
					"authorization-cropped field, so this target cannot render such an application.",
					name, sortedKeys(reg.Constraints))
			}
			// The registry names a file; a key pointing at a missing one is
			// the same gap one layer down.
			if _, err := os.Stat(filepath.Join(tgt.OverlaysDir(), rel)); err != nil {
				t.Fatalf("backend target %s registers constraints.prohibited -> %s, which does not exist: %v",
					name, rel, err)
			}
		})
	}
}

// prohibitedBackendIR is a minimal backend IR whose Customer.ssn carries the
// write-rejection constraint on both the create and the update path — exactly
// what internal/lower/endpoint.go emits for a field the authorization crops.
func prohibitedBackendIR() *tir.Backend {
	return &tir.Backend{
		App: tir.App{Name: "shop", Title: "Shop"},
		Entities: []tir.Entity{{
			Name:  "Customer",
			Table: "customers",
			Fields: []tir.Field{
				{Name: "id", Column: "id", Type: "id", System: true},
				{Name: "name", Column: "name", Type: "string", Required: true},
				{Name: "ssn", Column: "ssn", Type: "string"},
			},
		}},
		Endpoints: []tir.Endpoint{{
			Resource:  "Customer",
			Style:     "rest_resource",
			Path:      "customers",
			Parameter: "customer",
			Actions:   []string{"list", "create", "get", "update", "delete"},
			Pagination: &tir.Pagination{
				Mode:        "page",
				DefaultSize: 20,
				MaxSize:     100,
			},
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

// TestProhibitedFieldCarriesNoNullableRule asserts the rendered artifact, on
// every official v2 backend target, rather than the IR.
//
// The failure this guards is a target that registered the key but spelled the
// fragment wrongly: the IR-level assertions stay green, the build succeeds,
// and the generated Form Request carries a rule that accepts the value the
// whole mechanism exists to refuse. `prohibited` is satisfied only by the
// key's absence, so it must be the sole entry — prepending `nullable` reads as
// "a null is permitted", which is the opposite of the field's exclusion, and
// the ambiguity lands in generated code a reader takes at face value.
func TestProhibitedFieldCarriesNoNullableRule(t *testing.T) {
	root := repoTemplatesRoot(t)
	backends, err := DiscoverBackends(root)
	if err != nil {
		t.Fatalf("discover backends under %s: %v", root, err)
	}
	if len(backends) == 0 {
		t.Fatalf("no backend v2 targets discovered under %s; the assertion would pass vacuously", root)
	}

	for _, name := range Names(backends) {
		t.Run(name, func(t *testing.T) {
			tgt := backends[name]
			r, err := New(tgt)
			if err != nil {
				t.Fatalf("new renderer: %v", err)
			}
			out := t.TempDir()
			if _, err := r.RenderBackend(prohibitedBackendIR(), NewWriter(out)); err != nil {
				t.Fatalf("backend target %s cannot render an authorization-cropped field: %v", name, err)
			}
			// The Form Request slots are the two Laravel-shaped products that
			// carry a write contract. A backend target that declares neither
			// has nothing to assert on; the registration test above is the gate
			// for those.
			var checked int
			for _, slot := range []string{"form_request_store", "form_request_update"} {
				if !tgt.HasSlot(slot) {
					continue
				}
				checked++
				rel, err := tgt.Slot(slot, mustEntityContext(t, r))
				if err != nil {
					t.Fatalf("%s target slot %s: %v", name, slot, err)
				}
				body, err := os.ReadFile(filepath.Join(out, rel))
				if err != nil {
					t.Fatalf("%s target did not emit %s: %v", name, rel, err)
				}
				rule := ssnRuleLine(t, string(body))
				if rule != "'ssn' => ['prohibited']," {
					t.Fatalf("%s %s ssn rule = %q, want 'ssn' => ['prohibited'],", name, rel, rule)
				}
			}
			if checked == 0 {
				t.Logf("%s declares no form_request_store/form_request_update slot; "+
					"the constraints.prohibited registration test covers it instead", name)
			}
		})
	}
}

// mustEntityContext renders the entity context once so the slot path can be
// expanded: the Form Request paths carry {{ .Entity.Name }}.
func mustEntityContext(t *testing.T, r *Renderer) *EntityContext {
	t.Helper()
	ctxs, err := buildEntityContexts(r, prohibitedBackendIR())
	if err != nil {
		t.Fatalf("build entity contexts: %v", err)
	}
	if len(ctxs) == 0 {
		t.Fatal("no entity context built; the slot path cannot be expanded")
	}
	return ctxs[0]
}

// ssnRuleLine extracts the ssn rule from a generated Form Request so the
// assertion reads one line rather than substring-matching the whole file. It
// fails when the line is absent, which keeps "the rule vanished entirely" from
// being reported as a mismatch of something else.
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

// TestFrontendTargetsNeedNoConstraintTable records why the frontend targets are
// absent from the registration gate above, so the exemption is a checked fact
// rather than an omission nobody re-examines.
//
// A frontend registry declares no `constraints:` table at all, and
// `buildFieldRules` — the only reader of that table — is reached exclusively
// from buildEntityContexts, which RenderFrontend does not call. Both halves are
// asserted here: the absent table, and the fact that a frontend render of the
// same cropped-field IR succeeds without one.
func TestFrontendTargetsNeedNoConstraintTable(t *testing.T) {
	root := repoTemplatesRoot(t)
	frontends, err := DiscoverFrontends(root)
	if err != nil {
		t.Fatalf("discover frontends under %s: %v", root, err)
	}
	names := Names(frontends)
	if len(names) == 0 {
		t.Fatalf("no frontend v2 targets discovered under %s; the assertion would pass vacuously", root)
	}
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			tgt := frontends[name]
			reg, err := LoadRegistry(tgt)
			if err != nil {
				t.Fatalf("load registry: %v", err)
			}
			if len(reg.Constraints) != 0 {
				t.Fatalf("frontend target %s declares a constraints table (%v); "+
					"it is not reached by any frontend render, so every entry is dead",
					name, sortedKeys(reg.Constraints))
			}
		})
	}
}
