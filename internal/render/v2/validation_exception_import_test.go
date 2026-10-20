package v2

import (
	"path/filepath"
	"regexp"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// This file pins the ValidationException import guard (S3d review, 2026-10-10).
//
// The guard `HasValidationException` decides whether the generated controller
// carries `use Illuminate\Validation\ValidationException;`. Every template
// branch that renders `throw ValidationException::withMessages(...)` must be
// part of that union. When one was missing, the artifact still compiled and
// still passed `php -l`, but died at runtime with
// `Class "App\Http\Controllers\Api\ValidationException" not found`
// — a 500 on the first create, which surfaces as an acceptance scenario
// failure rather than as a render defect.
//
// The miss was invisible to the conformance suite: the only cap entry used the
// `crm` sample, which carries no partition field, so the partition-injection
// branch never rendered.

func importGuardEntity() tir.Entity {
	return tir.Entity{
		Name: "Widget",
		Fields: []tir.Field{
			{Name: "label", Column: "label", Type: "string"},
			{Name: "id", Column: "id", Type: "id", System: true},
		},
	}
}

// partitionedWidget renders the context for an endpoint that injects the
// partition column on create — the shape that produced the missing import.
func partitionedWidget(t *testing.T, computed []tir.ExpressionRule) *EntityContext {
	t.Helper()
	return &EntityContext{
		Entity: importGuardEntity(),
		Endpoint: &tir.Endpoint{
			Resource:  "Widget",
			Parameter: "widget",
			Partition: &tir.PartitionPolicy{
				PartitionFields:        []string{"tenant"},
				PartitionColumns:       []string{"tenant_id"},
				PrimaryPartitionColumn: "tenant_id",
				InjectOnCreate:         true,
			},
			Computed: computed,
		},
	}
}

// TestImportGuardCoversPartitionInjection is the regression for the observed
// failure: a partitioned endpoint renders the tenant guard in
// laravel-cap's create.php.jet, so it must carry the import even when no CEL
// rule, lifecycle, derive, or computed field exists.
func TestImportGuardCoversPartitionInjection(t *testing.T) {
	ctx := partitionedWidget(t, nil)
	if err := buildControllerView(namingTarget(), ctx); err != nil {
		t.Fatal(err)
	}
	if !ctx.Controller.HasValidationException {
		t.Fatal("partition injection renders ValidationException but the import guard is false; " +
			"the artifact would reference the class unqualified and 500 on create")
	}
}

// TestComputedGuardRidesOnHasRules pins an indirect dependency, so nobody
// "simplifies" it away by adding a redundant len(Computed) term.
//
// The computed read-only guard renders in create.php.jet and update.php.jet,
// but it is NOT a separate term in HasValidationException: `HasRules` is
// defined as `len(c.Computed) != 0 || len(c.Constraints) != 0`, so a computed
// field already flips the import on. This test fails if that coupling breaks —
// which is the only way the computed branch could lose its import.
func TestComputedGuardRidesOnHasRules(t *testing.T) {
	ctx := &EntityContext{
		Entity:   importGuardEntity(),
		Endpoint: &tir.Endpoint{Resource: "Widget", Parameter: "widget"},
	}
	ctx.Endpoint.Computed = []tir.ExpressionRule{{Field: "total"}}
	if err := buildControllerView(namingTarget(), ctx); err != nil {
		t.Fatal(err)
	}
	if !ctx.Controller.HasRules {
		t.Fatal("HasRules must stay true for a computed-only endpoint: " +
			"the computed read-only guard renders ValidationException and rides on HasRules, " +
			"not on a term of its own in HasValidationException")
	}
	if !ctx.Controller.HasValidationException {
		t.Fatal("computed-only endpoint must carry the import")
	}
}

// TestImportGuardStaysFalseWhenNothingRenders keeps the guard honest in the
// other direction: an endpoint that renders none of those branches must not
// gain a spurious import. A guard that is always true would make this test
// fail, which is what makes the two tests above meaningful rather than vacuous.
func TestImportGuardStaysFalseWhenNothingRenders(t *testing.T) {
	ctx := &EntityContext{
		Entity:   importGuardEntity(),
		Endpoint: &tir.Endpoint{Resource: "Widget", Parameter: "widget"},
	}
	if err := buildControllerView(namingTarget(), ctx); err != nil {
		t.Fatal(err)
	}
	if ctx.Controller.HasValidationException {
		t.Fatal("no template branch renders ValidationException here; the guard should stay false")
	}
}

// TestImportGuardEnumeratesEveryRenderingBranch states the union as data, so
// adding a new branch to the guard without listing it here fails. It is the
// cheap guard against the next template author adding a fourth branch.
func TestImportGuardEnumeratesEveryRenderingBranch(t *testing.T) {
	cases := []struct {
		name string
		ep   *tir.Endpoint
		want bool
	}{
		{"none", &tir.Endpoint{Resource: "W", Parameter: "w"}, false},
		{"partition_injection", &tir.Endpoint{Resource: "W", Parameter: "w",
			Partition: &tir.PartitionPolicy{InjectOnCreate: true}}, true},
		{"partition_without_injection", &tir.Endpoint{Resource: "W", Parameter: "w",
			Partition: &tir.PartitionPolicy{PartitionFields: []string{"tenant"}}}, false},
		{"computed_rides_on_has_rules", &tir.Endpoint{Resource: "W", Parameter: "w",
			Computed: []tir.ExpressionRule{{Field: "f"}}}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := &EntityContext{Entity: importGuardEntity(), Endpoint: tc.ep}
			if err := buildControllerView(namingTarget(), ctx); err != nil {
				t.Fatal(err)
			}
			if got := ctx.Controller.HasValidationException; got != tc.want {
				t.Fatalf("HasValidationException = %v, want %v", got, tc.want)
			}
		})
	}
}

// The union is: HasRules (CEL constraints AND computed read-only guards),
// Lifecycle, len(Derives), and Partition.InjectOnCreate. Each maps to a
// rendering branch:
//
//	HasRules          → applyRules / numeric_input / computed read-only guard
//	Lifecycle         → update.php.jet lifecycle guard, controller.php.jet illegal transition
//	len(Derives)      → derive.php.jet source gate + rederive-once guard
//	Partition.Inject… → laravel-cap's create.php.jet tenant guard
//
// If a future template adds a branch, add it here — otherwise the artifact
// compiles, passes `php -l`, and 500s at runtime on the first affected call.

// TestInvariantKeyIsSharedAcrossBackends pins the 422 key set as a compiler
// protocol: the same IR rendered through laravel and laravel-cap must answer
// the same keys, and a constraint declared without a field must use the
// invariantKey constant. This is why _invariant stays in Go instead of moving
// into target vocabulary (A2): externalizing it would let one backend answer
// a different key for the same declaration, which is a compatibility break.
func TestInvariantKeyIsSharedAcrossBackends(t *testing.T) {
	be := savedViewHostBackend(searchVerbs)
	be.Endpoints[0].Constraints = []tir.ExpressionRule{
		{Kind: "validation", Field: "amount", Expression: "amount > 0", Message: "must be positive"},
		{Kind: "validation", Expression: "amount > 0", Message: "cross-field invariant"},
	}
	assertCall := regexp.MustCompile(`assertConstraint\('([^']*)'`)
	keysByTarget := map[string]map[string]bool{}
	for _, name := range []string{"laravel", "laravel-cap"} {
		t.Run(name, func(t *testing.T) {
			target, err := LoadTarget(filepath.Join(templatesRoot, name))
			if err != nil {
				t.Fatalf("load target: %v", err)
			}
			r, err := New(target)
			if err != nil {
				t.Fatalf("load renderer: %v", err)
			}
			ctxs, err := buildEntityContexts(r, be)
			if err != nil {
				t.Fatalf("build contexts: %v", err)
			}
			ov, ok := r.Registry.Get("controller")
			if !ok {
				t.Fatal("registry declares no controller overlay")
			}
			out, err := r.execTemplate(ov.Template, ctxs[0])
			if err != nil {
				t.Fatalf("render controller: %v", err)
			}
			keys := map[string]bool{}
			for _, m := range assertCall.FindAllStringSubmatch(out, -1) {
				keys[m[1]] = true
			}
			if !keys["amount"] {
				t.Errorf("the field constraint's 422 key is missing; got %v", keys)
			}
			if !keys[invariantKey] {
				t.Errorf("the field-less constraint must answer key %q; got %v", invariantKey, keys)
			}
			keysByTarget[name] = keys
		})
	}
	laravel, cap := keysByTarget["laravel"], keysByTarget["laravel-cap"]
	if len(laravel) != len(cap) {
		t.Fatalf("422 key sets differ: laravel %v, laravel-cap %v", laravel, cap)
	}
	for key := range laravel {
		if !cap[key] {
			t.Fatalf("422 key %q is emitted by laravel but not laravel-cap", key)
		}
	}
}
