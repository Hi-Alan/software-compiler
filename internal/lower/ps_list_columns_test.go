package lower

import (
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/projection"
)

// psColumnHost builds the minimal lowering context lowerPage needs for a list
// page: one entity, one list page whose BIR columns are the three logical
// fields, and a DP whose L2 list key set is exactly what the PS granted.
//
// The DP entry is the whole point of the fixture. listKeys is what the L2
// derivation produced from the views' consumption, so a column missing from it
// is a column the PS narrowed away — the case this file pins.
func psColumnHost(listKeys []string) (*lowering, *capir.EntityCapabilities, *capir.EntityInput, capir.PageCap) {
	l := &lowering{
		cap: &capir.Document{App: capir.AppMeta{Name: "app", Title: "app"}},
		dp: map[string]*projection.EntityProjection{
			"Item": {Entity: "Item", ListKeys: listKeys, GetKeys: listKeys},
		},
	}
	ec := &capir.EntityCapabilities{Entity: "Item", EmitSchema: true}
	in := &capir.EntityInput{
		Entity:     "Item",
		Fields:     []capir.InputField{{Name: "name", Type: "string"}, {Name: "code", Type: "string"}, {Name: "note", Type: "string"}},
		FormFields: []string{"name", "code", "note"},
	}
	page := capir.PageCap{
		Kind:        "list",
		Entity:      "Item",
		Path:        "/items",
		ListColumns: []string{"name", "code", "note"},
	}
	return l, ec, in, page
}

func lowerListColumns(t *testing.T, l *lowering, ec *capir.EntityCapabilities, in *capir.EntityInput, page capir.PageCap) []string {
	t.Helper()
	auth := &entityAuthz{Cropped: map[string]bool{}}
	out := l.lowerPage(ec, in, page, auth)
	names := make([]string, 0, len(out.Columns))
	for _, c := range out.Columns {
		names = append(names, c.Name)
	}
	return names
}

// TestListColumnsNarrowToTheL2ReadContract is the R16 core: the page's columns
// are PS-derived through the one carrier both halves read, so a column the PS
// narrowed away is not on the page.
//
// The witness is a DISCRIMINATING one, not a green-by-construction one: with
// the narrowing removed, `code` reappears and this fails. It is also the shape
// that used to be a hard build failure — the wire cross-check refused a page
// reading a key the row does not carry (sc-mini's WIRE-003). The point of
// deriving the columns from L2 is that the cross-check now holds by
// construction instead of by luck; this test pins the half that makes it so.
func TestListColumnsNarrowToTheL2ReadContract(t *testing.T) {
	// The PS granted `name` and `note`; `code` was never granted.
	l, ec, in, page := psColumnHost([]string{"id", "name", "note", "created_at", "updated_at"})

	got := lowerListColumns(t, l, ec, in, page)
	want := []string{"name", "note"}
	if len(got) != len(want) {
		t.Fatalf("list columns = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("list columns = %v, want %v", got, want)
		}
	}
}

// TestListColumnsKeepEveryGrantedColumn is the other half of the guarantee:
// narrowing must not over-apply. A PS that grants every BIR column leaves the
// page exactly as the pattern built it, so the no-PS and full-PS paths cannot
// have drifted apart.
func TestListColumnsKeepEveryGrantedColumn(t *testing.T) {
	l, ec, in, page := psColumnHost([]string{"id", "name", "code", "note", "created_at", "updated_at"})

	got := lowerListColumns(t, l, ec, in, page)
	want := []string{"name", "code", "note"}
	if len(got) != len(want) {
		t.Fatalf("list columns = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("list columns = %v, want %v", got, want)
		}
	}
}

// TestListColumnCompositeNeedsEveryWireKey pins the expansion half. A money
// column reads through its field key AND its satellite constant, so a row
// carrying only the bare field is a partial row — the same disagreement the
// wire cross-check refuses, and the reason the membership test runs over
// responseKeys rather than over the logical field name.
func TestListColumnCompositeNeedsEveryWireKey(t *testing.T) {
	scale := 2
	money := capir.InputField{Name: "price", Type: "money", Currency: "CNY", Scale: &scale}

	newHost := func(listKeys []string) (*lowering, *capir.EntityCapabilities, *capir.EntityInput, capir.PageCap) {
		l, ec, in, page := psColumnHost(listKeys)
		in.Fields = append(in.Fields, money)
		page.ListColumns = []string{"name", "price"}
		return l, ec, in, page
	}

	t.Run("satellite missing drops the column", func(t *testing.T) {
		l, ec, in, page := newHost([]string{"id", "name", "price", "created_at", "updated_at"})
		if got := lowerListColumns(t, l, ec, in, page); len(got) != 1 || got[0] != "name" {
			t.Fatalf("columns = %v, want [name]: a money column needs its satellite key", got)
		}
	})

	t.Run("both keys present keeps the column", func(t *testing.T) {
		l, ec, in, page := newHost([]string{"id", "name", "price", "price_currency", "created_at", "updated_at"})
		got := lowerListColumns(t, l, ec, in, page)
		if len(got) != 2 || got[0] != "name" || got[1] != "price" {
			t.Fatalf("columns = %v, want [name price]", got)
		}
	})
}

// TestListColumnAddressNeedsEverySubfieldKey pins the address expansion: an
// address flattens to one key per subfield, and a row carrying only some of
// them is the partial composite the check exists to refuse.
func TestListColumnAddressNeedsEverySubfieldKey(t *testing.T) {
	addr := capir.InputField{
		Name:      "addr",
		Type:      "address",
		SubFields: []capir.InputSubField{{Name: "line1"}, {Name: "city"}},
	}
	l, ec, in, page := psColumnHost([]string{"id", "name", "addr_line1", "created_at", "updated_at"})
	in.Fields = append(in.Fields, addr)
	page.ListColumns = []string{"name", "addr"}

	got := lowerListColumns(t, l, ec, in, page)
	if len(got) != 1 || got[0] != "name" {
		t.Fatalf("columns = %v, want [name]: an address needs every subfield key", got)
	}
}

// TestListColumnsPreserveTheExistingTrimRules guards against the narrowing
// being mistaken for a replacement of the S3a-3 rules. Authorization cropping
// and the visibility tiers still remove their columns, and they compose with
// the L2 narrowing rather than replacing it: `code` is dropped by the
// authorization crop and `note` by the write-only tier, while `name` — granted
// by the PS and trimmed by neither — survives both.
func TestListColumnsPreserveTheExistingTrimRules(t *testing.T) {
	l, ec, in, page := psColumnHost([]string{"id", "name", "code", "note", "created_at", "updated_at"})
	in.Fields[2].WriteOnly = true // `note` is write-only
	page.ListColumns = []string{"name", "code", "note"}

	auth := &entityAuthz{Cropped: map[string]bool{"code": true}}
	out := l.lowerPage(ec, in, page, auth)
	if len(out.Columns) != 1 || out.Columns[0].Name != "name" {
		t.Fatalf("columns = %+v, want exactly [name]: write-only and authorization-cropped fields stay off the page", out.Columns)
	}
}

// TestListColumnNoDPEntryKeepsNoColumns states the no-carrier case honestly
// rather than letting it read as a silent narrowing. A missing DP entry cannot
// happen for a schema entity (lowerEntity rejects it in readShape), but the
// page lowering must not invent a column over a key set nobody declared — an
// unbacked column is exactly what the cross-check refuses.
func TestListColumnNoDPEntryKeepsNoColumns(t *testing.T) {
	l, ec, in, page := psColumnHost(nil)
	delete(l.dp, "Item")

	if got := lowerListColumns(t, l, ec, in, page); len(got) != 0 {
		t.Fatalf("columns = %v, want none: with no L2 entry no column is backed", got)
	}
}

// TestListPageColumnsStaySortedByBIR pins that narrowing filters and never
// reorders: the page's column order is still the pattern's, so a PS that
// narrows a middle column leaves its neighbours in place.
func TestListPageColumnsStaySortedByBIR(t *testing.T) {
	l, ec, in, page := psColumnHost([]string{"id", "name", "note", "created_at", "updated_at"})

	got := lowerListColumns(t, l, ec, in, page)
	want := []string{"name", "note"}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("columns = %v, want %v: narrowing must filter, not reorder", got, want)
	}
}

// TestLowerPageColumnsAreWireSafe is the property the batch exists to make
// true, asserted directly rather than through the compiler: every column the
// page lowering emits reads through wire keys the entity's L2 list contract
// carries. It is the local form of the wire cross-check's guarantee, and it is
// what makes `wire.Wire` pass on a PS-bearing input by construction.
func TestLowerPageColumnsAreWireSafe(t *testing.T) {
	l, ec, in, page := psColumnHost([]string{"id", "name", "created_at", "updated_at"})
	scale := 2
	in.Fields = append(in.Fields,
		capir.InputField{Name: "price", Type: "money", Currency: "CNY", Scale: &scale},
		capir.InputField{Name: "addr", Type: "address", SubFields: []capir.InputSubField{{Name: "line1"}, {Name: "city"}}},
	)
	page.ListColumns = []string{"name", "code", "note", "price", "addr"}

	auth := &entityAuthz{Cropped: map[string]bool{}}
	out := l.lowerPage(ec, in, page, auth)

	carried := map[string]bool{}
	for _, k := range l.dp["Item"].ListKeys {
		carried[k] = true
	}
	for _, col := range out.Columns {
		var f *capir.InputField
		for i := range in.Fields {
			if in.Fields[i].Name == col.Name {
				f = &in.Fields[i]
				break
			}
		}
		if f == nil {
			t.Fatalf("column %q names no input-contract field", col.Name)
		}
		for _, k := range responseKeys(f) {
			if !carried[k.Name] {
				t.Fatalf("column %q reads key %q which the L2 list contract does not carry; columns = %+v",
					col.Name, k.Name, out.Columns)
			}
		}
	}
	if len(out.Columns) != 1 || out.Columns[0].Name != "name" {
		t.Fatalf("columns = %+v, want exactly [name]", out.Columns)
	}
}
