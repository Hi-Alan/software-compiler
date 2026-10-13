package lower

import (
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/projection"
	"github.com/Alan/SoftwareCompiler/internal/tir2"
)

// getKeysHost builds the minimal lowering context readShape needs, with the
// two L2 key sets given SEPARATELY. Keeping them independent in the fixture is
// the whole point: while the L2 contract was the baseline they were one and the
// same list, so a fixture that could not express them apart could not have
// caught the aliasing this file pins.
func getKeysHost(listKeys, getKeys []string) (*lowering, *capir.EntityCapabilities, *capir.EntityInput) {
	l := &lowering{
		cap: &capir.Document{App: capir.AppMeta{Name: "app", Title: "app"}},
		dp: map[string]*projection.EntityProjection{
			"Item": {Entity: "Item", ListKeys: listKeys, GetKeys: getKeys},
		},
	}
	ec := &capir.EntityCapabilities{Entity: "Item", EmitSchema: true}
	in := &capir.EntityInput{
		Entity: "Item",
		Fields: []capir.InputField{{Name: "name", Type: "string"}, {Name: "note", Type: "string"}},
	}
	return l, ec, in
}

func readShapeNames(t *testing.T, l *lowering, ec *capir.EntityCapabilities, in *capir.EntityInput, shape tir2.ReadShape) (list, get []string) {
	t.Helper()
	for _, k := range shape.ListKeys {
		list = append(list, k.Name)
	}
	for _, k := range shape.GetKeys {
		get = append(get, k.Name)
	}
	return list, get
}

func lowerGetKeysShape(t *testing.T, l *lowering, ec *capir.EntityCapabilities, in *capir.EntityInput) tir2.ReadShape {
	t.Helper()
	shape, err := l.readShape(ec, in, map[string]bool{}, &entityAuthz{Cropped: map[string]bool{}}, l.dp["Item"])
	if err != nil {
		t.Fatalf("readShape: %v", err)
	}
	return shape
}

// TestReadShapeJoinsTheDPGetKeys is the R16 second half: an EDIT form may grant
// a field no list view granted, so GetKeys is no longer the list key set, and
// the entity read must carry its own grant.
//
// The witness is discriminating. Aliasing GetKeys back to the list set (the
// pre-R16 behaviour, correct while the L2 contract was the baseline) drops
// `note` from the entity read, and the wire contract and renderer then refuse
// it as a key with no physical fact — the exact failure a PS-bearing input
// produced before this was fixed.
func TestReadShapeJoinsTheDPGetKeys(t *testing.T) {
	// The list view granted `name`; the EDIT form additionally granted `note`.
	l, ec, in := getKeysHost(
		[]string{"id", "name", "created_at", "updated_at"},
		[]string{"id", "name", "note", "created_at", "updated_at"},
	)

	list, get := readShapeNames(t, l, ec, in, lowerGetKeysShape(t, l, ec, in))

	wantList := []string{"id", "name", "created_at", "updated_at"}
	if len(list) != len(wantList) {
		t.Fatalf("ListKeys = %v, want %v", list, wantList)
	}
	for i := range wantList {
		if list[i] != wantList[i] {
			t.Fatalf("ListKeys = %v, want %v", list, wantList)
		}
	}

	wantGet := []string{"id", "name", "note", "created_at", "updated_at"}
	if len(get) != len(wantGet) {
		t.Fatalf("GetKeys = %v, want %v: the edit form's own grant must reach the entity read", get, wantGet)
	}
	for i := range wantGet {
		if get[i] != wantGet[i] {
			t.Fatalf("GetKeys = %v, want %v", get, wantGet)
		}
	}
}

// TestReadShapeKeepsTheTwoSetsIndependent pins that the two joins are really
// separate rather than one key set copied twice: a key only the entity read
// carries must not leak into the list read, and a list-only key (a catalogue
// lookup contribution) must not leak into the entity read. One-directional
// aliasing in either direction is the same defect this file is about.
func TestReadShapeKeepsTheTwoSetsIndependent(t *testing.T) {
	l, ec, in := getKeysHost(
		[]string{"id", "name", "created_at", "updated_at"},
		[]string{"id", "note", "created_at", "updated_at"},
	)

	list, get := readShapeNames(t, l, ec, in, lowerGetKeysShape(t, l, ec, in))

	if len(list) != 4 || list[1] != "name" {
		t.Fatalf("ListKeys = %v, want the list set to keep only its own grant", list)
	}
	if len(get) != 4 || get[1] != "note" {
		t.Fatalf("GetKeys = %v, want the get set to keep only its own grant", get)
	}
}

// TestReadShapeGetKeysUnresolvableIsAnError keeps the DP the single source in
// the error direction too: a get key the input contract cannot resolve is a
// pipeline bug, reported rather than silently dropped. A silently dropped key
// is the failure mode this whole file exists to prevent — it reaches the
// artifacts as a contract nobody declared.
func TestReadShapeGetKeysUnresolvableIsAnError(t *testing.T) {
	l, ec, in := getKeysHost(
		[]string{"id", "name", "created_at", "updated_at"},
		[]string{"id", "name", "ghost", "created_at", "updated_at"},
	)

	_, err := l.readShape(ec, in, map[string]bool{}, &entityAuthz{Cropped: map[string]bool{}}, l.dp["Item"])
	if err == nil {
		t.Fatal("an unresolvable DP get key must be an error, not a silent drop")
	}
}
