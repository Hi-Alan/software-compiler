package v2

import (
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/tir2"
)

func TestResourceAuthorizationsReachRuntime(t *testing.T) {
	for _, target := range []string{"laravel.v2", "laravel-cap.v2"} {
		t.Run(target, func(t *testing.T) {
			tg, err := LoadTarget("../../../templates/" + target)
			if err != nil {
				t.Fatal(err)
			}
			r, err := New(tg)
			if err != nil {
				t.Fatal(err)
			}
			ctx := &EntityContext{Model: ModelView{Name: "Invoice"}, Entity: tir2.Entity{ReadShape: tir2.ReadShape{
				ListKeys:            []tir2.ReadKey{{Name: "amount", Column: "amount", Type: "bigint"}, {Name: "amount_currency", Column: "amount_currency", Type: "string"}},
				FieldAuthorizations: []tir2.FieldAuthorization{{Field: "amount", ReadableBy: []string{"finance"}}, {Field: "amount_currency", ReadableBy: []string{"finance"}}},
			}}}
			// The resource template reads the response key set from the wire
			// contract's order (S3c) — the context carries the joined keys.
			ctx.WireListKeys = ctx.Entity.ReadShape.ListKeys
			rendered, err := r.execTemplate("resource.php.jet", ctx)
			if err != nil {
				t.Fatal(err)
			}
			for _, required := range []string{"app(Authorizer::class)->visibleFields(", "array_intersect_key($data, array_flip($visible))", "'amount_currency' => ['finance']", "(int) $this->amount"} {
				if !strings.Contains(rendered, required) {
					t.Fatalf("missing runtime contract %q", required)
				}
			}
			ctx.Entity.ReadShape.FieldAuthorizations = nil
			rendered, err = r.execTemplate("resource.php.jet", ctx)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(rendered, "Authorizer") {
				t.Fatal("unrestricted resource requires runtime unexpectedly")
			}
		})
	}
}

func TestNarrowingRequiresScaleAndRounding(t *testing.T) {
	tg, err := LoadTarget("../../../templates/laravel.v2")
	if err != nil {
		t.Fatal(err)
	}
	r, err := New(tg)
	if err != nil {
		t.Fatal(err)
	}
	scale := 2
	fields := []tir2.FieldConstraints{{Field: "amount", Numeric: &tir2.NumericSpec{ToBase: 100}, Scale: &scale, Constraints: []tir2.Constraint{{Kind: "numeric"}}}}
	rules, err := buildFieldRules(r, fields)
	if err != nil {
		t.Fatal(err)
	}
	if rules[0].ScaleFactor != 100 {
		t.Fatal(rules[0])
	}
	fields[0].Scale = nil
	if _, err = buildFieldRules(r, fields); err == nil {
		t.Fatal("missing scale accepted")
	}
	fields[0].Scale = &scale
	r.Target.Numeric.Rounding = "truncate_maybe"
	if _, err = buildFieldRules(r, fields); err == nil {
		t.Fatal("unknown rounding accepted")
	}
}
