package lower

import (
	"math/rand"
	"sort"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/projection"
)

// The D1/D2 rules the v2 lowering applies to field grants are a mirror of the
// parent project's originals (internal/projection entities.go / roles.go):
// the lowering cannot import that package — it also carries the PS/view
// aggregation, whose dependencies would drag the v1 IR into the v2 lower
// closure — so this differential test pins the mirror to the originals over
// randomized inputs. A semantic change on either side breaks here instead of
// drifting into the artifacts. When DP joins the v2 pipeline (S3c) the
// classification reads the DP result and this mirror retires.
func TestAuthzMatchesProjection(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	roles := []string{"sales", "manager", "finance", "auditor", "ghost"}
	for round := 0; round < 200; round++ {
		// A random role table: sometimes empty (the unknown verdict).
		var perm *capir.PermissionPolicy
		if rng.Intn(4) != 0 {
			perm = &capir.PermissionPolicy{}
			for _, role := range roles {
				if rng.Intn(3) == 0 {
					perm.Roles = append(perm.Roles, capir.RoleGrant{Role: role})
				}
			}
		}
		// Random grants: restricted (readable_by), writable-only, and
		// record-level (empty field) shapes. The record-level shape here is
		// inert for the classification (it routes to row grants, whose
		// predicate parsing needs the entity's fields — covered by the
		// compile-level v2authz fixtures, not by this field-axis test).
		var grants []capir.FieldGrant
		for _, field := range []string{"alpha", "beta", "gamma"} {
			switch rng.Intn(4) {
			case 0:
				grants = append(grants, capir.FieldGrant{Field: field, ReadableBy: randomRoles(rng, roles)})
			case 1:
				grants = append(grants, capir.FieldGrant{Field: field, WritableBy: randomRoles(rng, roles)})
			case 2:
				grants = append(grants, capir.FieldGrant{Field: field, ReadableBy: randomRoles(rng, roles), WritableBy: randomRoles(rng, roles)})
			}
			// case 3: no grant for the field.
		}

		// The v2 mirror: classify + judge.
		auths, _, _, err := (&lowering{}).classifyFieldGrants(&capir.EntityCapabilities{
			FieldGrants: grants,
			Permissions: perm,
		}, &capir.EntityInput{})
		if err != nil {
			t.Fatalf("round %d: classifyFieldGrants: %v", round, err)
		}
		reachable, cropped := verdicts(auths, perm)

		// The originals, straight from the projection package.
		projReachable := projection.RuntimeFilteredFields(
			projection.AuthorizationFromCapIR([]capir.EntityCapabilities{{
				FieldGrants: grants, Permissions: perm,
			}}).Grants,
			projection.RoleTablesByEntity([]capir.EntityCapabilities{{
				FieldGrants: grants, Permissions: perm,
			}}),
		)
		projCropped := projection.CroppedFields(
			projection.AuthorizationFromCapIR([]capir.EntityCapabilities{{
				FieldGrants: grants, Permissions: perm,
			}}).Grants,
			projection.RoleTablesByEntity([]capir.EntityCapabilities{{
				FieldGrants: grants, Permissions: perm,
			}}),
		)

		// Compare the reachable sets.
		wantReachable := map[string][]string{}
		for field, roleSet := range projReachable[""] {
			wantReachable[field] = roleSet
		}
		gotReachable := map[string][]string{}
		for _, fa := range reachable {
			gotReachable[fa.Field] = fa.ReadableBy
		}
		if len(wantReachable) != len(gotReachable) {
			t.Fatalf("round %d: reachable set size %d != projection's %d (%v vs %v)",
				round, len(gotReachable), len(wantReachable), gotReachable, wantReachable)
		}
		for field, wantRoles := range wantReachable {
			gotRoles := gotReachable[field]
			if len(gotRoles) != len(wantRoles) {
				t.Fatalf("round %d: field %q reachable roles %v != projection's %v", round, field, gotRoles, wantRoles)
			}
			sort.Strings(gotRoles)
			for i := range wantRoles {
				if gotRoles[i] != wantRoles[i] {
					t.Fatalf("round %d: field %q reachable roles %v != projection's %v", round, field, gotRoles, wantRoles)
				}
			}
		}
		// Compare the crop sets.
		wantCropped := projCropped[""]
		if (wantCropped == nil) != (len(cropped) == 0) && len(wantCropped)+len(cropped) != 0 {
			t.Fatalf("round %d: crop set %v != projection's %v", round, cropped, wantCropped)
		}
		for field := range wantCropped {
			if !cropped[field] {
				t.Fatalf("round %d: projection crops %q, the mirror does not (%v)", round, field, cropped)
			}
		}
		for field := range cropped {
			if !wantCropped[field] {
				t.Fatalf("round %d: the mirror crops %q, projection does not (%v)", round, field, wantCropped)
			}
		}
	}
}

// randomRoles picks a random subset of the role vocabulary.
func randomRoles(rng *rand.Rand, roles []string) []string {
	var out []string
	for _, role := range roles {
		if rng.Intn(2) == 0 {
			out = append(out, role)
		}
	}
	return out
}
