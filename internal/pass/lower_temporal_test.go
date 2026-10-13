package pass

import (
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/bir"
)

// TestBuildTableCarriesTemporalColumnType is the gate for the RFC-0023
// silent-degradation fix in buildTable. A declared BIR 0.5 `date` / `datetime`
// field must reach the portable table IR as its own declared type, never as a
// fabricated `string` column.
//
// Before the fix the switch's `default: col.Type = "string"` arm swallowed
// both temporal types, so a temporal field rendered as a text column with no
// error anywhere. Reverting the default arm to `col.Type = "string"` makes
// this test red.
func TestBuildTableCarriesTemporalColumnType(t *testing.T) {
	e := bir.Entity{Name: "Visit", Fields: []bir.Field{
		{Name: "visited_on", Type: "date"},
		{Name: "checked_in_at", Type: "datetime"},
		{Name: "memo", Type: "string"},
	}}
	tbl := buildTable(e, &Enrichment{}, "", bir.UnitTable{})

	want := map[string]string{
		"visited_on":    "date",
		"checked_in_at": "datetime",
		"memo":          "string",
	}
	seen := map[string]bool{}
	for _, c := range tbl.Columns {
		w, ok := want[c.Field]
		if !ok {
			continue // id / created_at / updated_at are system columns
		}
		seen[c.Field] = true
		if c.Type != w {
			t.Errorf("column %q lowered to type %q, want %q — a temporal type must not be silently degraded", c.Field, c.Type, w)
		}
	}
	for name := range want {
		if !seen[name] {
			t.Errorf("field %q produced no table column", name)
		}
	}
}

// TestFieldConstraintsTemporalEmitNoStringClaim pins the RFC-0023 decision for
// the validation-constraint builder: the D1 structured predicate set has no
// temporal member, so a `date` / `datetime` field emits no type-specific
// constraint rather than a fabricated `string` (max 255) predicate.
//
// Reverting to the `default: {Kind: "string", Max: 255}` arm makes this test
// red: a declared date would once again be asserted a string.
func TestFieldConstraintsTemporalEmitNoStringClaim(t *testing.T) {
	for _, typ := range []string{"date", "datetime"} {
		got := fieldConstraints(bir.Field{Name: "visited_on", Type: typ}, &Enrichment{}, "Visit")
		if len(got) != 0 {
			t.Errorf("fieldConstraints(%s) = %#v, want no constraint (a `string` predicate is a false type claim)", typ, got)
		}
	}

	// A required temporal field still emits exactly `required`.
	got := fieldConstraints(bir.Field{Name: "visited_on", Type: "date", Required: true}, &Enrichment{}, "Visit")
	if len(got) != 1 || got[0].Kind != "required" {
		t.Errorf("required date constraints = %#v, want exactly [required]", got)
	}

	// Control: a genuine string field keeps its string predicate — the fix
	// must not have widened to the identity case it legitimately serves.
	if s := fieldConstraints(bir.Field{Name: "memo", Type: "string"}, &Enrichment{}, "Visit"); len(s) != 1 || s[0].Kind != "string" {
		t.Errorf("string constraints = %#v, want [string]", s)
	}
}
