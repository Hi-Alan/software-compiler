package lower

import (
	"sort"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/projection"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// uniqueIndexHost builds the minimal lowering context lowerEntity needs to
// emit an entity's Indexes: an empty capability document (entityLabel falls
// back to the entity name), an empty projection (the read shape joins no
// keys), and no field grants.
func uniqueIndexHost(fields []capir.InputField, search string, cropped ...string) (*lowering, *capir.EntityCapabilities, *capir.EntityInput, *entityAuthz) {
	dpAuthTrimmed := append([]string(nil), cropped...)
	sort.Strings(dpAuthTrimmed)
	l := &lowering{
		cap: &capir.Document{App: capir.AppMeta{Name: "app", Title: "app"}},
		dp: map[string]*projection.EntityProjection{
			"Item": {Entity: "Item", AuthTrimmed: dpAuthTrimmed},
		},
	}
	ec := &capir.EntityCapabilities{Entity: "Item", EmitSchema: true}
	if search != "" {
		ec.Pages = []capir.PageCap{{Kind: "list", Entity: "Item", Search: search}}
	}
	in := &capir.EntityInput{Entity: "Item", Fields: fields}
	authz := &entityAuthz{
		Cropped:      map[string]bool{},
		grantsByName: map[string]*capir.FieldGrant{},
	}
	for _, name := range cropped {
		authz.Cropped[name] = true
	}
	return l, ec, in, authz
}

func lowerEntityIndexes(t *testing.T, fields []capir.InputField, search string, cropped ...string) []tir.Index {
	t.Helper()
	l, ec, in, authz := uniqueIndexHost(fields, search, cropped...)
	out, err := l.lowerEntity(ec, in, authz)
	if err != nil {
		t.Fatalf("lowerEntity: %v", err)
	}
	return out.Indexes
}

// TestUniqueFieldEmitsUniqueIndex pins L2-FTS-008's physical half: a declared
// unique scalar field must arrive as a Unique index, not as a plain one. The
// cropped field is the second witness — a read-surface crop trims response
// keys, never the schema, so its constraint survives.
func TestUniqueFieldEmitsUniqueIndex(t *testing.T) {
	indexes := lowerEntityIndexes(t, []capir.InputField{
		{Name: "code", Type: "string", Unique: true},
		{Name: "secret", Type: "string", Unique: true},
		{Name: "name", Type: "string"},
	}, "", "secret")

	want := []tir.Index{
		{Columns: []string{"code"}, Unique: true},
		{Columns: []string{"secret"}, Unique: true},
	}
	if len(indexes) != len(want) {
		t.Fatalf("indexes = %+v, want %+v", indexes, want)
	}
	for i := range want {
		if indexes[i].Unique != want[i].Unique || len(indexes[i].Columns) != 1 || indexes[i].Columns[0] != want[i].Columns[0] {
			t.Fatalf("indexes = %+v, want %+v", indexes, want)
		}
	}
}

// TestSearchIndexStaysPlainAndDoesNotDuplicateTheUniqueOne pins both sides of
// the search-index rule: a non-unique search column still gets the plain
// index, and a unique search column does not get a second, redundant index.
func TestSearchIndexStaysPlainAndDoesNotDuplicateTheUniqueOne(t *testing.T) {
	plain := lowerEntityIndexes(t, []capir.InputField{
		{Name: "code", Type: "string", Unique: true},
		{Name: "name", Type: "string"},
	}, "name")
	if len(plain) != 2 {
		t.Fatalf("indexes = %+v, want the unique constraint plus the plain search index", plain)
	}
	if !plain[0].Unique || plain[0].Columns[0] != "code" {
		t.Fatalf("indexes = %+v, want the unique constraint first", plain)
	}
	if plain[1].Unique || plain[1].Columns[0] != "name" {
		t.Fatalf("indexes = %+v, want a plain index on the search column", plain)
	}

	deduped := lowerEntityIndexes(t, []capir.InputField{
		{Name: "code", Type: "string", Unique: true},
	}, "code")
	if len(deduped) != 1 || !deduped[0].Unique || deduped[0].Columns[0] != "code" {
		t.Fatalf("indexes = %+v, want the unique index to subsume the search index", deduped)
	}
}
