package lower

import (
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/projection"
	"github.com/Alan/SoftwareCompiler/internal/tir2"
)

// findRule returns the constraint set the validation builder emitted for one
// field, on the named path. A missing field yields nil, which is how the
// callers below tell "no rules at all" from "rules that lost the kind".
func findRule(rules []tir2.FieldConstraints, field string) []tir2.Constraint {
	for _, fc := range rules {
		if fc.Field == field {
			return fc.Constraints
		}
	}
	return nil
}

func hasKind(cs []tir2.Constraint, kind string) bool {
	for _, c := range cs {
		if c.Kind == kind {
			return true
		}
	}
	return false
}

func prohibitedFixture() (*lowering, *capir.EntityCapabilities, *capir.EntityInput, *entityAuthz) {
	// `ssn` is the cropped field: the DP says no role may read it, so the
	// write contract must refuse it. `name` is the ordinary writable field and
	// is the control — it must keep its ordinary rules.
	in := &capir.EntityInput{
		Entity: "Customer",
		Fields: []capir.InputField{
			{Name: "name", Type: "string"},
			{Name: "ssn", Type: "string"},
		},
	}
	authz := &entityAuthz{Cropped: map[string]bool{"ssn": true}}
	l := &lowering{
		cap:    &capir.Document{},
		byName: map[string]*capir.EntityInput{},
		dp:     map[string]*projection.EntityProjection{},
	}
	return l, &capir.EntityCapabilities{Entity: "Customer"}, in, authz
}

// A cropped field carries `prohibited` on both write paths. Skipping it
// entirely (the pre-fix behaviour) is what let a value pass validation and
// then vanish at insert with the request reporting success.
func TestValidationCroppedFieldCarriesProhibited(t *testing.T) {
	l, ec, in, authz := prohibitedFixture()
	v := l.validation(ec, in, authz)

	for _, path := range []struct {
		name  string
		rules []tir2.FieldConstraints
	}{{"create", v.Create}, {"update", v.Update}} {
		cs := findRule(path.rules, "ssn")
		if len(cs) == 0 {
			t.Fatalf("%s: cropped field ssn got no rule at all; want prohibited", path.name)
		}
		if !hasKind(cs, "prohibited") {
			t.Fatalf("%s: ssn rules = %v, want a prohibited rule", path.name, cs)
		}
		// The prohibition is the whole rule set: ordinary type rules would
		// read "this value is acceptable" next to "this key must not be
		// present", which is the contradiction `prohibited` exists to close.
		if hasKind(cs, "string") || hasKind(cs, "required") {
			t.Fatalf("%s: ssn rules = %v, want prohibited alone", path.name, cs)
		}
	}
}

// The ordinary field is untouched: the fix must not turn every field into a
// prohibited one (which would refuse the whole request).
func TestValidationWritableFieldKeepsOrdinaryRules(t *testing.T) {
	l, ec, in, authz := prohibitedFixture()
	v := l.validation(ec, in, authz)

	for _, path := range []struct {
		name  string
		rules []tir2.FieldConstraints
	}{{"create", v.Create}, {"update", v.Update}} {
		cs := findRule(path.rules, "name")
		if len(cs) == 0 {
			t.Fatalf("%s: ordinary field name got no rule", path.name)
		}
		if hasKind(cs, "prohibited") {
			t.Fatalf("%s: writable field name must not be prohibited: %v", path.name, cs)
		}
	}
}

// create and update are separate slices holding the same constraint values.
// A shared backing array would let one path's later mutation reach the other,
// so the copy is the behaviour under test.
func TestValidationProhibitedPathsDoNotAlias(t *testing.T) {
	l, ec, in, authz := prohibitedFixture()
	v := l.validation(ec, in, authz)

	c := findRule(v.Create, "ssn")
	u := findRule(v.Update, "ssn")
	if len(c) == 0 || len(u) == 0 {
		t.Fatal("both paths must carry the ssn rule")
	}
	c[0].Kind = "mutated"
	if u[0].Kind == "mutated" {
		t.Fatal("create and update share one backing array; mutating one reaches the other")
	}
}

// No cropped field at all is the common case: the builder must not
// manufacture a prohibition nobody declared.
func TestValidationNoCroppedFieldsEmitsNoProhibited(t *testing.T) {
	in := &capir.EntityInput{
		Entity: "Customer",
		Fields: []capir.InputField{{Name: "name", Type: "string"}},
	}
	authz := &entityAuthz{Cropped: map[string]bool{}}
	l := &lowering{
		cap:    &capir.Document{},
		byName: map[string]*capir.EntityInput{},
		dp:     map[string]*projection.EntityProjection{},
	}
	v := l.validation(&capir.EntityCapabilities{Entity: "Customer"}, in, authz)

	for _, rules := range [][]tir2.FieldConstraints{v.Create, v.Update} {
		for _, fc := range rules {
			if hasKind(fc.Constraints, "prohibited") {
				t.Fatalf("field %s: prohibited emitted with an empty crop set", fc.Field)
			}
		}
	}
}