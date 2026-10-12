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

// RoleTables maps an entity to the rbac role names it declares. An entity
// absent from the map has no role table, which means the compiler cannot judge
// role existence for it (see JudgeRoleIntersection).
type RoleTables map[string][]string

// Authorization is DP's authorization input: the field-level restricted set
// plus the role tables it is judged against. The two travel together because
// they answer different halves of one question — "is this field restricted"
// (Grants) and "is anyone declared who may read it" (RoleTables) — and a
// caller that supplied one without the other would silently get a different
// answer than it intended.
type Authorization struct {
	Grants     Grants
	RoleTables RoleTables
}

// EntityProjection is the L2 aggregate: per entity, the read key sets and the
// authorization metadata behind them. The field names mirror sc-mini's
// ReadShape so the two halves speak one vocabulary.
//
// S1 keeps GetKeys ≡ ListKeys **on this path**: a list row and a detail row are
// different consumptions of different endpoints, but no `detail` view kind
// exists yet (that arrives in S3a), so there is nothing to aggregate them
// separately from. The invariant is fixed by
// TestEntityProjectionGetKeysEquivListKeys — if a future change populates one
// side without the other, that test goes red rather than the divergence
// reaching a golden.
//
// ⚠️ It is NOT a package-wide invariant: DeriveV2FromPS (R12) splits the two
// endpoints deliberately, and AggregateViews is not its input. Read that test's
// doc comment before treating this as a claim about every derivation. It is
// asserted over views with real consumption, not over the empty sets this
// structure used to carry: an equality between two empty slices is satisfied by
// an implementation that populates neither.
type EntityProjection struct {
	Entity              string               `yaml:"entity"`
	ListKeys            []string             `yaml:"list_keys"`
	GetKeys             []string             `yaml:"get_keys"`
	AuthTrimmed         []string             `yaml:"auth_trimmed,omitempty"`
	FieldAuthorizations []FieldAuthorization `yaml:"field_authorizations,omitempty"`

	// L3: the request surface (S3c). The entities section carries L2 and L3
	// together — 00-decisions §2: "entities (L2, 含 L3)". QueryKeys name
	// portable intents; a target spells its transport vocabulary.
	FilterKeys []string           `yaml:"filter_keys,omitempty"`
	QueryKeys  []string           `yaml:"query_keys,omitempty"`
	Sortable   []string           `yaml:"sortable,omitempty"`
	SearchKeys []string           `yaml:"search_keys,omitempty"`
	Pagination *RequestPagination `yaml:"pagination,omitempty"`
}

// RequestPagination is the L3 pagination contract: the mode closed set
// (page | cursor), the caps, and the stable sort key cursor mode requires.
type RequestPagination struct {
	Mode          string `yaml:"mode"`
	DefaultSize   int64  `yaml:"default_size"`
	MaxSize       int64  `yaml:"max_size"`
	StableSortKey string `yaml:"stable_sort_key,omitempty"`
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

// AuthorizationFromCapIR builds DP's authorization input from CapIR. It is the
// only bridge from CapIR field_grants and permissions to DP, so the D1 and D2
// rules are applied once for the whole compiler rather than once per consumer.
//
// The two halves are read in one pass on purpose: field grants decide what is
// restricted, and the same entity's role table decides who may read it. Reading
// them together is what lets a restricted field be told apart from a restricted
// field nobody can read.
func AuthorizationFromCapIR(entities []capir.EntityCapabilities) Authorization {
	auth := Authorization{
		Grants:     Grants{},
		RoleTables: RoleTables{},
	}
	for _, ec := range entities {
		if roles := KnownRoles(ec.Permissions); len(roles) > 0 {
			auth.RoleTables[ec.Entity] = roles
		}
		auths := FieldAuthorizations(ec.FieldGrants)
		if len(auths) == 0 {
			continue
		}
		set := make(map[string]FieldAuthorization, len(auths))
		for _, fa := range auths {
			set[fa.Field] = fa
		}
		auth.Grants[ec.Entity] = set
	}
	return auth
}

// NewProjection builds the L2 entities section from the authorization input.
// It is deliberately independent of the Presentation Spec: a field restricted
// by readable_by must be cropped from the resource shape whether or not a PS
// exists. Deriving the restricted set from PS-derived state would silently
// un-restrict every field on the no-PS path.
//
// AuthTrimmed and FieldAuthorizations record the *whole* restricted set, not
// the cropped part of it. D2's role-intersection split decides what Lower
// actually crops (see CroppedSet), but the product must keep the full record:
// a field that is kept and runtime-filtered is still authorization-trimmed,
// and a product that listed only the cropped fields could not tell a reader
// which fields the runtime has to filter.
//
// The read key sets are left empty here and filled by AggregateViews once the
// views exist: they are a property of what the pages consume, not of what the
// authorization declares. An entity with no grant and no view must not appear
// in the entities section at all — a section entry asserts "this entity has a
// closed read shape", and an entity nothing reads has none.
//
// Entities are sorted by name so the emitted YAML is byte-stable across runs —
// map iteration order would otherwise churn the golden.
func NewProjection(auth Authorization) *Projection {
	proj := &Projection{Version: Version, authorization: auth}
	names := make([]string, 0, len(auth.Grants))
	for entity := range auth.Grants {
		names = append(names, entity)
	}
	sort.Strings(names)
	for _, entity := range names {
		fields := auth.Grants[entity]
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
		// S1 invariant: GetKeys ≡ ListKeys. AggregateViews fills both from one
		// set; see EntityProjection's doc comment.
		ep.ListKeys = []string{}
		ep.GetKeys = []string{}
		proj.Entities = append(proj.Entities, ep)
	}
	return proj
}

// AggregateViews fills each entity's L2 read key sets from the views that
// consume it, and adds an entity that has views but no authorization grant.
//
// L2 is derived from L1, never the reverse: the closed read key set of an
// entity is exactly the union of what its views were granted. Using anything
// else — the entity's full field list, the resource shape — would make the
// answer "what does the API return" when the question is "what did a page ask
// for", and the two differ whenever a field is declared but unread.
//
// Granted, not the raw consumption set: a view's consumption set records what
// it asked for including fields authorization refused. Those are reported by
// PRES-PROJ-001 and must not appear in a key set claiming to describe a
// response — a key set naming a field no response carries is the same
// "declared but not delivered" illusion DP exists to prevent, one layer up.
//
// An entity whose every view was refused still appears, with empty key sets.
// Dropping it would make "no page reads this entity" and "this entity does not
// exist" the same document, and the first is a fact worth being able to read.
//
// Entities are re-sorted because a view-only entity was not in the
// authorization map and so not in the order NewProjection established.
func AggregateViews(proj *Projection, views []ProjectedView) {
	if proj == nil || len(views) == 0 {
		return
	}
	byEntity := make(map[string]*EntityProjection, len(proj.Entities))
	for i := range proj.Entities {
		byEntity[proj.Entities[i].Entity] = &proj.Entities[i]
	}
	granted := map[string]map[string]bool{}
	for _, v := range views {
		ep, ok := byEntity[v.Entity]
		if !ok {
			proj.Entities = append(proj.Entities, EntityProjection{Entity: v.Entity})
			ep = &proj.Entities[len(proj.Entities)-1]
			byEntity[v.Entity] = ep
		}
		if granted[v.Entity] == nil {
			granted[v.Entity] = map[string]bool{}
		}
		for _, field := range v.Granted {
			granted[v.Entity][field] = true
		}
	}
	for i := range proj.Entities {
		ep := &proj.Entities[i]
		keys := sortedKeys(granted[ep.Entity])
		if keys == nil {
			keys = []string{}
		}
		// S1 invariant: one set, two names. Computing them from one slice is
		// what makes the equality structural rather than a coincidence two
		// derivations happen to agree on this month.
		ep.ListKeys = keys
		ep.GetKeys = append([]string(nil), keys...)
	}
	sort.Slice(proj.Entities, func(i, j int) bool {
		return proj.Entities[i].Entity < proj.Entities[j].Entity
	})
}

// CroppedSet returns the field names Lower must keep out of the resource shape
// for one entity. It is the D2-narrowed crop set: a restricted field is cropped
// only when no declared role may read it, so a field some role can read stays
// in the shape and is filtered per subject at runtime instead.
//
// It reads the authorization input rather than re-deriving anything: Lower must
// not classify grants, and the role-intersection judgment has one home.
func (p *Projection) CroppedSet(entity string) map[string]bool {
	if p == nil {
		return nil
	}
	cropped := CroppedFields(p.authorization.Grants, p.authorization.RoleTables)[entity]
	if len(cropped) == 0 {
		return nil
	}
	return cropped
}

// WriteRejectedFields returns, for one entity, the fields a write request must
// not carry: submitting one is refused rather than silently discarded.
//
// It is the crop set, and it is asked as a separate question rather than read
// off CroppedSet at the call site because the two answer different halves of
// one contract. CroppedSet answers "may this field appear in a response";
// this answers "may a client set it". Today the answers coincide — a field
// outside the resource shape is outside the model's fillable list, so a
// validated value can never reach a column — but only because the resource
// shape is what the write surface is derived from. Keeping the write rule here
// means the day a field becomes writable without being readable (field-security
// `write_only`, ADR-0001 §D-dp-10 V1), this is the one place that has to learn
// the difference, rather than every consumer re-deriving "cropped implies
// unwritable" for itself.
//
// The rule is field-security's own 「不可reader不可write」 invariant (writable ⊆
// readable, PAT-INV-001) applied to a field the declaration does not admit at
// all: a field no declared role may read cannot have a permitted writer, and a
// value that no response could ever carry is not stored under a promise it will
// never be kept under. It reads the same authorization input as CroppedSet
// rather than re-judging it, so the read side and the write side cannot drift.
func (p *Projection) WriteRejectedFields(entity string) map[string]bool {
	return p.CroppedSet(entity)
}

// RuntimeAuthorizations returns, for one entity, the fields that stay in the
// resource shape subject to per-subject runtime filtering, mapped to the roles
// that may read them. Lower copies this onto the target Resource so the
// generated serializer can filter; without it a kept restricted field would be
// returned to every subject.
//
// A cropped field never appears: it is in no response, so there is nothing for
// a runtime filter to decide.
func (p *Projection) RuntimeAuthorizations(entity string) map[string][]string {
	if p == nil {
		return nil
	}
	return RuntimeFilteredFields(p.authorization.Grants, p.authorization.RoleTables)[entity]
}
