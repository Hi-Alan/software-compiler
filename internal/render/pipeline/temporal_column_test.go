package pipeline

import "testing"

// TestToMigTableCarriesTemporalColumnType is the render-boundary gate for the
// RFC-0023 silent-degradation fix. toMigTable's `default: mc.Type = "string"`
// arm used to swallow any column type the switch did not name — including the
// declared temporal types `date` / `datetime` — so a temporal column rendered
// as `$table->string(...)` with no error anywhere.
//
// The fix carries the declared type through, which makes an unmapped type fail
// loudly at Preflight("columns", …) (no columns/<type> fragment) instead of
// silently becoming text. Reverting the default arm to `mc.Type = "string"`
// makes this test red.
func TestToMigTableCarriesTemporalColumnType(t *testing.T) {
	for _, typ := range []string{"date", "datetime"} {
		mc := toMigTable(tirColumnOfType(typ)).Columns[0]
		if mc.Type == "string" {
			t.Errorf("toMigTable(%q) degraded the column to %q — a declared temporal type must keep its name so an unmapped one fails at Preflight rather than silently becoming text", typ, mc.Type)
		}
		if mc.Type != typ {
			t.Errorf("toMigTable(%q) = %q, want %q (declared type carried through)", typ, mc.Type, typ)
		}
	}

	// Control: a string column is still the identity mapping — the default arm
	// must not have broken the one type it legitimately serves.
	if mc := toMigTable(tirColumnOfType("string")).Columns[0]; mc.Type != "string" {
		t.Errorf("toMigTable(\"string\") = %q, want \"string\"", mc.Type)
	}
}
