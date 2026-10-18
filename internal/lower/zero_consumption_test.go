package lower

import (
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/projection"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// zeroConsumptionHost builds the minimal lowering context lowerEntity needs:
// one entity with a name/label/code pair and a single ordinary field.
func zeroConsumptionHost() (*lowering, *capir.EntityCapabilities, *capir.EntityInput) {
	l := &lowering{
		cap: &capir.Document{App: capir.AppMeta{Name: "app", Title: "app"}},
		dp: map[string]*projection.EntityProjection{
			"Item": {ListKeys: []string{"id", "created_at", "updated_at"}, GetKeys: []string{"id", "created_at", "updated_at"}},
		},
	}
	ec := &capir.EntityCapabilities{Entity: "Item", EmitSchema: true}
	in := &capir.EntityInput{
		Entity:     "Item",
		Fields:     []capir.InputField{{Name: "name", Type: "string"}, {Name: "code", Type: "string"}},
		FormFields: []string{"name", "code"},
	}
	return l, ec, in
}

func lowerZeroConsumption(t *testing.T, l *lowering, ec *capir.EntityCapabilities, in *capir.EntityInput) tir.Entity {
	t.Helper()
	auth := &entityAuthz{Cropped: map[string]bool{}}
	out, err := l.lowerEntity(ec, in, auth)
	if err != nil {
		t.Fatalf("lowerEntity: %v", err)
	}
	return out
}

// TestLowerCarriesTreeValidationKinds pins the consumer half of the
// ValidationKinds wiring: the tree pattern projects the declared runtime data
// checks, and the lowering must carry them onto the TIR tree carrier beside
// QueryIntents. Before this, the CapIR field had no consumer at all, so the
// declared checks could not reach a target.
func TestLowerCarriesTreeValidationKinds(t *testing.T) {
	l, ec, in := zeroConsumptionHost()
	ec.HasTree = true
	ec.RootMode = "forest"
	ec.OnDeleteChildren = "restrict"
	ec.QueryIntents = []string{"list_roots", "list_children", "subtree"}
	ec.ValidationKinds = []string{"acyclic", "not_self_parent", "not_descendant_parent", "root_mode"}

	out := lowerZeroConsumption(t, l, ec, in)
	if out.Tree == nil {
		t.Fatal("entity must carry the tree carrier")
	}
	want := []string{"acyclic", "not_self_parent", "not_descendant_parent", "root_mode"}
	if len(out.Tree.ValidationKinds) != len(want) {
		t.Fatalf("tree validation kinds = %v, want %v", out.Tree.ValidationKinds, want)
	}
	for i, w := range want {
		if out.Tree.ValidationKinds[i] != w {
			t.Errorf("validation kinds[%d] = %q, want %q", i, out.Tree.ValidationKinds[i], w)
		}
	}
}

// TestLowerCarriesOptimisticLockField pins the OptimisticLockField carrier.
// The pattern layer conjoins a CEL guard onto the update endpoint, but a
// guard expression does not name the column in the target IR; the field name
// had no carrier at all, so a target reading the IR could not tell which
// version field the compare is on.
func TestLowerCarriesOptimisticLockField(t *testing.T) {
	l, ec, in := zeroConsumptionHost()
	ec.DeleteSemantics = "hard_delete"
	ec.OptimisticLock = true
	ec.OptimisticLockField = "version"

	out := lowerZeroConsumption(t, l, ec, in)
	if !out.OptimisticLock {
		t.Error("optimistic lock must be carried when the capability declares it")
	}
	if out.OptimisticLockField != "version" {
		t.Errorf("optimistic lock field = %q, want version", out.OptimisticLockField)
	}
}

// TestLowerOptimisticLockAbsentWhenUndeclared is the negative half: a host
// without the declaration must not gain the carrier. Without this, a change
// that always emitted the field would pass the positive test above.
func TestLowerOptimisticLockAbsentWhenUndeclared(t *testing.T) {
	l, ec, in := zeroConsumptionHost()
	ec.DeleteSemantics = "hard_delete"

	out := lowerZeroConsumption(t, l, ec, in)
	if out.OptimisticLock || out.OptimisticLockField != "" {
		t.Errorf("undeclared optimistic lock must stay zero, got %v/%q",
			out.OptimisticLock, out.OptimisticLockField)
	}
}

// TestLowerCarriesCatalogCodeField pins the CodeField carrier. Every sibling
// of the catalog metadata (display / sentinel / sort / allow_inactive) was
// already carried; CodeField alone was dropped, losing the stable key a saved
// reference pins.
func TestLowerCarriesCatalogCodeField(t *testing.T) {
	l, ec, in := zeroConsumptionHost()
	ec.CatalogRole = "lookup_catalog"
	ec.DisplayField = "name"
	ec.CodeField = "code"

	out := lowerZeroConsumption(t, l, ec, in)
	if out.Catalog == nil {
		t.Fatal("catalog carrier must exist for a lookup_catalog host")
	}
	if out.Catalog.CodeField != "code" {
		t.Errorf("catalog code field = %q, want code", out.Catalog.CodeField)
	}
	if out.Catalog.DisplayField != "name" {
		t.Errorf("catalog display field = %q, want name (sibling must not regress)",
			out.Catalog.DisplayField)
	}
}

// TestCollectPendingPaginationHostCaps pins the two dispositioned-as-pending
// pagination caps. Paginated and PerContextPageSizeOverrides have no consumer
// and no producer (the search pattern that would set them is still
// proposal-draft), so they are registered as explicit pending instead of
// wired — visible as unimplemented rather than silently absent.
func TestCollectPendingPaginationHostCaps(t *testing.T) {
	cases := []struct {
		name    string
		mutate  func(ec *capir.EntityCapabilities)
		wantKey string
	}{
		{"paginated gate", func(ec *capir.EntityCapabilities) { ec.Paginated = true }, "pagination:host_caps"},
		{"per-context overrides", func(ec *capir.EntityCapabilities) {
			ec.PerContextPageSizeOverrides = map[string]string{"list_view": "50"}
		}, "pagination:host_caps"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			l := &lowering{pend: map[string]bool{}}
			ec := &capir.EntityCapabilities{Entity: "Item", EmitSchema: true}
			tc.mutate(ec)
			l.collectPending(ec)
			if !l.pend[tc.wantKey] {
				t.Fatalf("pending = %v, want %q registered", l.pend, tc.wantKey)
			}
		})
	}
}

// TestCollectPendingCrudBehaviorsIndependentOfDeleteSemantics pins that a
// declared optimistic lock or system-field attribution is registered as
// pending on its own declaration, not on DeleteSemantics. The two entries
// used to sit behind `DeleteSemantics == "soft_delete"`, so a hard_delete
// host declaring optimistic_lock lowered with no pending entry at all — the
// one host shape where the missing compare-and-swap is most likely was the
// one shape the gap list stayed silent about. The first two cases fail on
// that gate; the negative case keeps the entries from firing on a host that
// declares neither.
func TestCollectPendingCrudBehaviorsIndependentOfDeleteSemantics(t *testing.T) {
	cases := []struct {
		name     string
		mutate   func(ec *capir.EntityCapabilities)
		wantLock bool
		wantSys  bool
	}{
		{
			name: "optimistic lock with hard delete",
			mutate: func(ec *capir.EntityCapabilities) {
				ec.DeleteSemantics = "hard_delete"
				ec.OptimisticLock = true
				ec.OptimisticLockField = "version"
			},
			wantLock: true,
		},
		{
			name: "system fields with hard delete",
			mutate: func(ec *capir.EntityCapabilities) {
				ec.DeleteSemantics = "hard_delete"
				ec.SystemFields = []string{"created_at", "updated_at"}
			},
			wantSys: true,
		},
		{
			name: "both with soft delete keep the pre-existing entries",
			mutate: func(ec *capir.EntityCapabilities) {
				ec.DeleteSemantics = "soft_delete"
				ec.OptimisticLock = true
				ec.SystemFields = []string{"created_at"}
			},
			wantLock: true,
			wantSys:  true,
		},
		{
			name:   "neither declared",
			mutate: func(ec *capir.EntityCapabilities) { ec.DeleteSemantics = "soft_delete" },
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			l := &lowering{pend: map[string]bool{}}
			ec := &capir.EntityCapabilities{Entity: "Item", EmitSchema: true, Patterns: []string{"crud"}}
			tc.mutate(ec)
			l.collectPending(ec)
			if got := l.pend["crud-behaviors:optimistic_lock"]; got != tc.wantLock {
				t.Errorf("crud-behaviors:optimistic_lock pending = %v, want %v (pend=%v)", got, tc.wantLock, l.pend)
			}
			if got := l.pend["crud-behaviors:system_fields"]; got != tc.wantSys {
				t.Errorf("crud-behaviors:system_fields pending = %v, want %v (pend=%v)", got, tc.wantSys, l.pend)
			}
		})
	}
}

// TestCollectPendingNoPaginationPendingWhenUndeclared is the negative half:
// the entry must not fire on a host that declares none of the caps, or every
// entity would claim a pending it never asked for.
func TestCollectPendingNoPaginationPendingWhenUndeclared(t *testing.T) {
	l := &lowering{pend: map[string]bool{}}
	l.collectPending(&capir.EntityCapabilities{Entity: "Item", EmitSchema: true, Patterns: []string{"crud"}})
	if l.pend["pagination:host_caps"] {
		t.Errorf("pagination pending must not fire when no cap is declared; got %v", l.pend)
	}
}
