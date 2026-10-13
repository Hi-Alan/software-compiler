package wire_test

import (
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
