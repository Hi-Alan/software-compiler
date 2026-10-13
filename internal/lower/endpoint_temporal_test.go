package lower

import (
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
)

// TestV2FieldConstraintsTemporalEmitNoStringClaim is the v2 counterpart of the
// internal/pass gate: the tir2 validation-constraint builder must not assert a
// `string` (max 255) predicate for a declared BIR 0.5 `date` / `datetime`
// field. The D1 structured predicate set has no temporal member, so neither
// emits a type-specific constraint (the same accepted-but-inert posture
// `boolean` takes).
//
// Reverting to the `default: tir2.Constraint{Kind: "string", Max: 255}` arm
// makes this test red.
func TestV2FieldConstraintsTemporalEmitNoStringClaim(t *testing.T) {
	l := &lowering{}
	ec := &capir.EntityCapabilities{Entity: "Visit"}
	in := &capir.EntityInput{Entity: "Visit"}

	for _, typ := range []string{"date", "datetime"} {
		got := l.fieldConstraints(ec, in, &capir.InputField{Name: "visited_on", Type: typ})
		if len(got) != 0 {
			t.Errorf("v2 fieldConstraints(%s) = %#v, want no constraint (a `string` predicate is a false type claim)", typ, got)
		}
	}

	got := l.fieldConstraints(ec, in, &capir.InputField{Name: "visited_on", Type: "date", Required: true})
	if len(got) != 1 || got[0].Kind != "required" {
		t.Errorf("required date constraints = %#v, want exactly [required]", got)
	}

	// Control: a genuine string field keeps its string predicate.
	if s := l.fieldConstraints(ec, in, &capir.InputField{Name: "memo", Type: "string"}); len(s) != 1 || s[0].Kind != "string" {
		t.Errorf("string constraints = %#v, want [string]", s)
	}
}
