package projection

import (
	"sort"

	"github.com/Alan/SoftwareCompiler/internal/capir"
)

// This file owns the D1 classification — the single place in the compiler that
// decides whether a field is authorization-restricted. Both the Lower pass
// (which must not project a restricted field into the default resource shape)
// and the PS-driven view derivation read the result from here. Two truths on
// "what is restricted" is how a restricted field ends up in a response while
// the golden still shows it cropped.

// FieldAuthorization is one restricted field and the roles that may read it.
// The role dimension is what makes the trim reversible at runtime: a field
// cropped at compile time is one an unauthorized reader must not see, and the
// runtime SRA filter needs the same role list to decide the opposite for an
// authorized one.
type FieldAuthorization struct {
	Field      string   `yaml:"field"`
	ReadableBy []string `yaml:"readable_by"`
}

// Grants maps an entity to its authorization-restricted fields, keyed by field
// name. Derived from CapIR field_grants by RestrictedFields — callers pass
// this, never a hand-built set, so the classification stays in one place.
type Grants map[string]map[string]FieldAuthorization

// EntityProjection is the L2 aggregate: per entity, the read key sets and the
// authorization metadata behind them. The field names mirror sc-mini's
// ReadShape so the two halves speak one vocabulary.
//
// S1 keeps GetKeys ≡ ListKeys: a list row and a detail row are different
// consumptions of different endpoints, but no `detail` view kind exists yet
// (that arrives in S3a), so there is nothing to aggregate them separately
// from. The invariant is fixed by TestEntityProjectionGetKeysEquivListKeys —
// if a future change populates one side without the other, that test goes red
// rather than the divergence reaching a golden.
type EntityProjection struct {
	Entity              string               `yaml:"entity"`
	ListKeys            []string             `yaml:"list_keys"`
	GetKeys             []string             `yaml:"get_keys"`
	AuthTrimmed         []string             `yaml:"auth_trimmed,omitempty"`
	FieldAuthorizations []FieldAuthorization `yaml:"field_authorizations,omitempty"`
}

// RestrictedFields applies D1's three-way classification to one entity's
// field grants and returns the restricted field names in sorted order:
//
//   - ReadableBy non-empty → restricted. Its visibility depends on the
//     runtime reader's role, so it is not projected into the default shape.
//   - WritableBy only → not restricted. A write grant says nothing about who
//     may read; cropping such a field would drop a column the model declares
//     and every role is allowed to see.
//   - Field == "" (a record-level grant: org-scope, sharing) → skipped. It
//     constrains rows, not columns, and must not enter a field set.
//
// Returns a fresh slice: callers hold onto it, and a shared backing array
// would let a consumer's in-place edit reach back into CapIR.
func RestrictedFields(grants []capir.FieldGrant) []string {
	auths := FieldAuthorizations(grants)
	out := make([]string, 0, len(auths))
	for _, fa := range auths {
		out = append(out, fa.Field)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// FieldAuthorizations is RestrictedFields keeping the role dimension, sorted
// by field name. AuthTrimmed and FieldAuthorizations are two views of one
// classification, so they are derived from this single function rather than
// sorted independently.
func FieldAuthorizations(grants []capir.FieldGrant) []FieldAuthorization {
	var out []FieldAuthorization
	seen := map[string]bool{}
	for _, g := range grants {
		if g.Field == "" || len(g.ReadableBy) == 0 || seen[g.Field] {
			continue
		}
		seen[g.Field] = true
		out = append(out, FieldAuthorization{
			Field:      g.Field,
			ReadableBy: append([]string(nil), g.ReadableBy...),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Field < out[j].Field })
	return out
}

// GrantsFromCapIR builds the per-entity restricted sets from CapIR. It is the
// only bridge from CapIR field_grants to DP's authorization input, so the D1
// rules are applied once for the whole compiler rather than once per consumer.
func GrantsFromCapIR(entities []capir.EntityCapabilities) Grants {
	grants := Grants{}
	for _, ec := range entities {
		auths := FieldAuthorizations(ec.FieldGrants)
		if len(auths) == 0 {
			continue
		}
		set := make(map[string]FieldAuthorization, len(auths))
		for _, fa := range auths {
			set[fa.Field] = fa
		}
		grants[ec.Entity] = set
	}
	return grants
}

// NewProjection builds the L2 entities section from the authorization sets.
// It is deliberately independent of the Presentation Spec: a field restricted
// by readable_by must be cropped from the resource shape whether or not a PS
// exists. Deriving the restricted set from PS-derived state would silently
// un-restrict every field on the no-PS path.
//
// Entities are sorted by name so the emitted YAML is byte-stable across runs —
// map iteration order would otherwise churn the golden.
func NewProjection(grants Grants) *Projection {
	proj := &Projection{Version: Version}
	names := make([]string, 0, len(grants))
	for entity := range grants {
		names = append(names, entity)
	}
	sort.Strings(names)
	for _, entity := range names {
		fields := grants[entity]
		ep := EntityProjection{Entity: entity}
		ep.AuthTrimmed = make([]string, 0, len(fields))
		ep.FieldAuthorizations = make([]FieldAuthorization, 0, len(fields))
		for field, fa := range fields {
			// The map key is the field name; the value's own Field is not
			// consulted, so a caller that builds Grants by hand cannot leave it
			// blank and produce an authorization entry with no field.
			fa.Field = field
			ep.AuthTrimmed = append(ep.AuthTrimmed, field)
			ep.FieldAuthorizations = append(ep.FieldAuthorizations, fa)
		}
		sort.Strings(ep.AuthTrimmed)
		sort.Slice(ep.FieldAuthorizations, func(i, j int) bool {
			return ep.FieldAuthorizations[i].Field < ep.FieldAuthorizations[j].Field
		})
		// S1 invariant: GetKeys ≡ ListKeys. Both are empty until S3a gives
		// the two read endpoints distinct consumption sets; see
		// EntityProjection's doc comment.
		ep.ListKeys = []string{}
		ep.GetKeys = []string{}
		proj.Entities = append(proj.Entities, ep)
	}
	return proj
}

// RestrictedSet returns the restricted field names for one entity, as the
// membership set Lower consumes when shaping a resource. It reads the DP
// output rather than re-deriving anything: Lower must not classify grants.
func (p *Projection) RestrictedSet(entity string) map[string]bool {
	if p == nil {
		return nil
	}
	for _, ep := range p.Entities {
		if ep.Entity != entity {
			continue
		}
		if len(ep.AuthTrimmed) == 0 {
			return nil
		}
		set := make(map[string]bool, len(ep.AuthTrimmed))
		for _, f := range ep.AuthTrimmed {
			set[f] = true
		}
		return set
	}
	return nil
}
