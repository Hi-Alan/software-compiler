package wire_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/projection/wire"
	"github.com/Alan/SoftwareCompiler/internal/tir2"
)

// TestWireListRowCrossCheckStillFires is the R16 companion to the lowering
// change, and it exists to prove the change did not DEFANG this check.
//
// The lowering now derives a list page's columns from the entity's L2 list key
// set, so on a PS-bearing input the cross-check passes by construction. This
// test asserts the check is still a live fail-fast gate rather than something
// that became vacuous: hand `Wire` a frontend page whose column the DP's L2
// does not carry — a state the corrected lowering can no longer produce, and
// exactly what a future regression would reintroduce — and `Wire` must still
// refuse it as an error.
//
// Without this, "the cross-check passes" and "the cross-check was removed"
// look identical from the outside, which is precisely the ambiguity the batch
// was told to avoid.
func TestWireListRowCrossCheckStillFires(t *testing.T) {
	t.Run("a column the L2 does not carry is refused", func(t *testing.T) {
		dp, backend, frontend := fixture()
		// `secret` is AuthTrimmed, so the L2 list contract does not carry it.
		// The backend entity declares no storage field of that name either, so
		// the cross-check takes its "matches no key the row carries" branch —
		// the same fail-fast refusal either way.
		frontend.Pages[0].Columns = append(frontend.Pages[0].Columns,
			tir2.PageCol{Name: "secret", Type: "string"})

		_, _, err := wire.Wire(dp, backend, frontend)
		if err == nil {
			t.Fatal("a page column the list row does not carry must fail the build")
		}
		if !strings.Contains(err.Error(), `column "secret"`) {
			t.Fatalf("error = %v, want the list-row cross-check to name the uncarried column", err)
		}
	})

	t.Run("a declared field the L2 dropped is refused by key", func(t *testing.T) {
		dp, backend, frontend := fixture()
		// A stronger form: the backend DOES declare a storage field for it, so
		// the check reaches its per-key membership test (the sc-mini WIRE-003
		// form). `note` is declared on the entity and absent from ListKeys.
		backend.Entities[0].Fields = append(backend.Entities[0].Fields,
			tir2.Field{Name: "note", Column: "note", Type: "string"})
		frontend.Pages[0].Columns = append(frontend.Pages[0].Columns,
			tir2.PageCol{Name: "note", Type: "string"})

		_, _, err := wire.Wire(dp, backend, frontend)
		if err == nil {
			t.Fatal("a page reading a key the row does not carry must fail the build")
		}
		if !strings.Contains(err.Error(), `reads key "note"`) {
			t.Fatalf("error = %v, want the key-membership branch to name the uncarried key", err)
		}
	})

	t.Run("a column the L2 does carry is accepted", func(t *testing.T) {
		dp, backend, frontend := fixture()
		// The same page, with a column the L2 list contract does carry.
		frontend.Pages[0].Columns = append(frontend.Pages[0].Columns,
			tir2.PageCol{Name: "category", Type: "reference"})

		if _, _, err := wire.Wire(dp, backend, frontend); err != nil {
			t.Fatalf("a carried column must pass: %v", err)
		}
	})
}

// TestWireListRowComposeColumnKeys is the ps:compose half of the row contract.
//
// A composed column (ps:compose) has no storage field of its own; its row
// consumption is the fields it composes from. listRowFields must therefore
// derive its keys from Parts, not from its (synthetic) name — before R53 slice
// D wired the DP for a compose column, the name fell into the "matches no key"
// branch and the build failed. The positive case uses a Part (`sku`) that no
// other column shows, so the key can only have entered RowFields through the
// compose derivation: a fixture whose Parts are all otherwise-visible columns
// could not tell "derive from Parts" from "the parts happened to be columns".
func TestWireListRowComposeColumnKeys(t *testing.T) {
	t.Run("a compose column contributes its parts, not its name", func(t *testing.T) {
		dp, backend, frontend := fixture()
		// `sku` is a storage field the L2 carries, but no column shows it.
		backend.Entities[0].Fields = append(backend.Entities[0].Fields,
			tir2.Field{Name: "sku", Column: "sku", Type: "string"})
		dp.Entities[0].ListKeys = append(dp.Entities[0].ListKeys, "sku")
		frontend.Pages[0].Columns = append(frontend.Pages[0].Columns,
			tir2.PageCol{Name: "label", Type: "compose", Parts: []string{"title", "sku"}})

		contract, _, err := wire.Wire(dp, backend, frontend)
		if err != nil {
			t.Fatalf("a compose column whose Parts the row carries must build: %v", err)
		}
		list := listViewOf(t, contract, "/tickets")
		if want := []string{"id", "title", "category", "sku"}; !reflect.DeepEqual(list.RowFields, want) {
			t.Fatalf("row_fields = %v, want %v: a compose column must contribute its Parts, not its name",
				list.RowFields, want)
		}
	})

	t.Run("a compose part that names no storage field is refused", func(t *testing.T) {
		dp, backend, frontend := fixture()
		// `ghost` is not a storage field at all, so the compose derivation has
		// nothing to add: the column must fail closed, never silently emit a
		// row set the cell_expr would read past.
		frontend.Pages[0].Columns = append(frontend.Pages[0].Columns,
			tir2.PageCol{Name: "label", Type: "compose", Parts: []string{"ghost"}})

		_, _, err := wire.Wire(dp, backend, frontend)
		if err == nil {
			t.Fatal("a compose part that names no storage field must fail the build")
		}
		if !strings.Contains(err.Error(), `compose column "label" part "ghost"`) {
			t.Fatalf("error = %v, want the compose-part branch to name the uncarried part", err)
		}
	})

	t.Run("a compose part the L2 dropped is refused by key", func(t *testing.T) {
		dp, backend, frontend := fixture()
		// `note` is a storage field but the L2 list contract does not carry it,
		// so the compose derivation reaches the same key-membership refusal a
		// plain column would — the fail-closed half is not relaxed for compose.
		backend.Entities[0].Fields = append(backend.Entities[0].Fields,
			tir2.Field{Name: "note", Column: "note", Type: "string"})
		frontend.Pages[0].Columns = append(frontend.Pages[0].Columns,
			tir2.PageCol{Name: "label", Type: "compose", Parts: []string{"note"}})

		_, _, err := wire.Wire(dp, backend, frontend)
		if err == nil {
			t.Fatal("a compose part absent from the list keys must fail the build")
		}
		if !strings.Contains(err.Error(), `reads key "note"`) {
			t.Fatalf("error = %v, want the key-membership refusal to name the part", err)
		}
	})
}

func listViewOf(t *testing.T, contract *wire.Contract, viewID string) *wire.ViewShape {
	t.Helper()
	for i := range contract.Views {
		if contract.Views[i].ViewID == viewID {
			return &contract.Views[i]
		}
	}
	t.Fatalf("no wire view for %q", viewID)
	return nil
}
