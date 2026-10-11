package analytics

import (
	"encoding/json"
	"fmt"
	"sort"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/capir"
)

// Snapshot is the immutable semantic view the analysis track compiles against.
//
// # Why a snapshot and not the BIR document
//
// The analysis lowering is not allowed to reach back into the BIR and re-derive
// facts. Two reasons, and the second is the one that bites:
//
//  1. BIR is the authoring surface. A field's visibility tier, its reference
//     target, and the entity set are all author-writable, so a lowering that
//     reads BIR re-implements every resolution rule the pass layer already
//     applied — and a future rule added there would silently not apply here.
//  2. The snapshot is the *seam* where authorization becomes a compile-time
//     fact. Once resolved here, the query lowering cannot leak a field: it
//     consults QueryableFields, which already answers "may this subject read
//     this", so there is no second code path where that question gets asked
//     differently.
//
// It is built once from the CapIR the compile front half produced (BIR →
// patterns → CapIR), which is why it is a value type and not a live view: the
// analysis track reads a fixed world, so two queries over the same snapshot
// cannot disagree about what exists.
type Snapshot struct {
	App      string
	entities map[string]*EntityView
	// order preserves declaration order so a diagnostic about "the second
	// query" names the same query on every run — map iteration order would
	// otherwise leak into output and break the byte-determinism gate.
	order []string
}

// EntityView is one entity's resolved facts, as the analysis track sees them.
type EntityView struct {
	Name   string
	Fields map[string]FieldView
	// order preserves declaration order for the same determinism reason.
	order []string
}

// FieldView is one field's resolved facts.
type FieldView struct {
	Name string
	// Type is the BIR declared type name (string, enum, reference, integer,
	// boolean, decimal, money, quantity, address). The spelling a storage
	// engine gives it is the target vocabulary's business, never the IR's.
	Type string
	// Target is the reference target entity name; empty for non-references.
	Target string
	// Enum is the declared closed set for enum fields.
	Enum []string
	// WriteOnly / Sensitive are the two visibility tiers (S3-0-decisions
	// §3.3). Both mean "no read path may name this field" — write_only is
	// writable but never read back, sensitive is invisible to the whole API
	// surface. Neither is role-dependent: no subject may query them, so they
	// are rejected before authorization is even consulted.
	WriteOnly bool
	Sensitive bool
	// ReadableBy is the sorted role list permitted to read this field, from
	// field-security's readable_by grants. Empty means unrestricted.
	ReadableBy []string
	// tierKnown records whether the input contract actually carried this
	// field's visibility tiers. False means the contract was absent, so
	// Sensitive/WriteOnly are the Go zero values rather than resolved facts —
	// and the field must not be treated as readable.
	tierKnown bool
}

// IsTemporal reports whether the field can carry a time window or a bucket.
func (f FieldView) IsTemporal() bool {
	return f.Type == "date" || f.Type == "datetime"
}

// IsGroupable reports whether the field can be a grouping key without via or
// bucket. Only enum and boolean give a *declared* closed set, which is what the
// zero-fill contract needs: an undeclared value set cannot be enumerated, so a
// gap in the result cannot be told apart from a row that never existed.
func (f FieldView) IsGroupable() bool {
	return f.Type == "enum" || f.Type == "boolean"
}

// IsNumeric reports whether sum/avg/median may aggregate the field.
func (f FieldView) IsNumeric() bool {
	switch f.Type {
	case "integer", "bigint", "decimal", "money", "quantity":
		return true
	default:
		return false
	}
}

// IsViaGroupable reports whether the field may terminate a via chain as a
// grouping key. Wider than IsGroupable: after a join the key is a row
// identifier, and a plain string is as good a key as an enum because the zero
// fill closure is derived from observed rows rather than declared.
func (f FieldView) IsViaGroupable() bool {
	switch f.Type {
	case "enum", "boolean", "string", "reference", "date", "datetime":
		return true
	default:
		return false
	}
}

// NewSnapshot builds the analysis track's semantic snapshot from the compiled
// BIR and its expanded CapIR.
//
// The BIR supplies what CapIR's input contract does not carry in one place (the
// field ordering and the raw declared types), while the CapIR supplies the
// expanded facts — the input contract's visibility tiers and the field-security
// grants. Neither alone is sufficient, and taking both is deliberate: it means
// an entity only appears here if the compile front half actually resolved it,
// so a query cannot name an entity the pattern layer never expanded.
func NewSnapshot(biz *bir.Document, cap *capir.Document) *Snapshot {
	snap := &Snapshot{entities: map[string]*EntityView{}}
	if biz != nil {
		snap.App = biz.App.Name
	}
	if cap == nil {
		return snap
	}

	// ReadableBy is gathered per entity from field-security grants. CapIR keeps
	// grants on the entity's capability record, so this is where the answer
	// already lives — re-deriving it from the BIR pattern params would be a
	// second implementation of the grant merge.
	readableBy := map[string]map[string][]string{}
	for i := range cap.Entities {
		ec := &cap.Entities[i]
		for _, fg := range ec.FieldGrants {
			if fg.Field == "" || len(fg.ReadableBy) == 0 {
				continue
			}
			if readableBy[ec.Entity] == nil {
				readableBy[ec.Entity] = map[string][]string{}
			}
			readableBy[ec.Entity][fg.Field] = append(readableBy[ec.Entity][fg.Field], fg.ReadableBy...)
		}
	}
	for entity, roles := range readableBy {
		for field, list := range roles {
			readableBy[entity][field] = dedupeSorted(list)
		}
	}

	tiers := visibilityTiers(cap)

	if biz != nil {
		for i := range biz.Entities {
			ent := &biz.Entities[i]
			if _, seen := snap.entities[ent.Name]; seen {
				continue
			}
			view := &EntityView{Name: ent.Name, Fields: map[string]FieldView{}}
			for j := range ent.Fields {
				f := &ent.Fields[j]
				tier, resolved := tiers[ent.Name][f.Name]
				// A field the front half pruned is not addressable at all:
				// exposing it here would let a query name a field that no
				// other IR layer can see, which is the "hide the column,
				// still return full data" illusion the DP layers exist to
				// prevent.
				if tier.excluded {
					continue
				}
				// Tier resolution is not optional. When the input contract is
				// absent, every field's sensitive/write_only flags read as
				// false — the Go zero value — which would silently turn the
				// whole authorization pass into a no-op that authorizes a
				// `sensitive` field without a warning. So an unresolved field
				// is marked tier-unknown and treated as denied by
				// FieldVisibilityOf.
				//
				// This is reached whenever a caller builds a snapshot without
				// the contract (compile.Check alone leaves it nil), which is
				// precisely the mistake this guards.
				view.Fields[f.Name] = FieldView{
					Name:       f.Name,
					Type:       f.Type,
					Target:     f.Target,
					Enum:       append([]string(nil), f.Values...),
					WriteOnly:  tier.writeOnly,
					Sensitive:  tier.sensitive,
					ReadableBy: readableBy[ent.Name][f.Name],
					tierKnown:  resolved,
				}
				view.order = append(view.order, f.Name)
			}
			snap.entities[ent.Name] = view
			snap.order = append(snap.order, ent.Name)
		}
	}
	return snap
}

// fieldTiers is one field's resolved visibility.
type fieldTiers struct {
	writeOnly bool
	sensitive bool
	excluded  bool
	// resolved records that the input contract listed this field at all.
	resolved bool
}

// visibilityTiers reads the input contract's visibility tiers per entity.
//
// "excluded" is the third state, distinct from write_only/sensitive: the input
// contract is the complete field table, so a BIR field absent from it was never
// normalized into the contract and must not be addressable.
func visibilityTiers(cap *capir.Document) map[string]map[string]fieldTiers {
	out := map[string]map[string]fieldTiers{}
	if cap == nil || cap.InputContract == nil {
		return out
	}
	for _, ent := range cap.InputContract.Entities {
		if out[ent.Entity] == nil {
			out[ent.Entity] = map[string]fieldTiers{}
		}
		for _, f := range ent.Fields {
			out[ent.Entity][f.Name] = fieldTiers{
				writeOnly: f.WriteOnly,
				sensitive: f.Sensitive,
				resolved:  true,
			}
		}
	}
	return out
}

// Entity returns the entity view, or nil when the name is not declared.
func (s *Snapshot) Entity(name string) (*EntityView, bool) {
	v, ok := s.entities[name]
	return v, ok
}

// Entities returns every entity name in declaration order.
func (s *Snapshot) Entities() []string {
	return append([]string(nil), s.order...)
}

// Field resolves one field on one entity.
func (e *EntityView) Field(name string) (FieldView, bool) {
	f, ok := e.Fields[name]
	return f, ok
}

// Fields returns every field name in declaration order.
func (e *EntityView) FieldNames() []string {
	return append([]string(nil), e.order...)
}

// FieldVisibility is why a query may not read a field.
type FieldVisibility int

const (
	// Visible means no rule forbids this subject from reading the field.
	Visible FieldVisibility = iota
	// HiddenSensitive is a `sensitive` field: invisible to the whole API
	// surface regardless of role.
	HiddenSensitive
	// HiddenWriteOnly is a `write_only` field: writable, never read back.
	HiddenWriteOnly
	// HiddenNoRole is a field whose readable_by grant excludes this subject.
	HiddenNoRole
	// HiddenUnknownField is a field the entity does not declare at all.
	HiddenUnknownField
)

// Rejection is one field a query may not read, with the reason. It is returned
// as data rather than raised as a diagnostic so the authorization story stays
// testable without a code registration, and so one query can report every
// offending field instead of stopping at the first.
//
// The JSON tags exist because a rejection is also an ARTIFACT field: the
// generated analytics.json carries the denial set so a consumer can show why a
// query is unavailable. Without them the reason would marshal as
// FieldVisibility's integer — a manifest asserting "reason: 2" that only the
// Go source can read is a manifest nobody can act on.
type Rejection struct {
	Entity string          `json:"entity" yaml:"entity"`
	Field  string          `json:"field" yaml:"field"`
	Reason FieldVisibility `json:"reason" yaml:"reason"`
	// Detail is the human-readable justification, carried so a diagnostic can
	// be built later from the rejection alone.
	Detail string `json:"detail" yaml:"detail"`
}

// QueryableFields returns the fields of `entity` that `subject` may read, and
// the rejections for the ones it may not.
//
// The rules, in order:
//
//  1. An undeclared field is rejected (HiddenUnknownField).
//  2. `sensitive` and `write_only` are rejected for every subject. These are
//     type-level facts, not authorization: a role grant naming a write_only
//     field is a contradiction, and the type wins.
//  3. A field with a readable_by grant is readable only by a listed subject.
//
// Note what is deliberately NOT consulted: the projection's per-view consumed
// field sets. The analysis track's consumption set is the query spec itself, so
// a field no presentation view happens to render is still legitimately
// queryable. Cropping to PS consumption would make the analysis catalog a
// function of the UI, which is the wrong dependency direction.
func (s *Snapshot) QueryableFields(entity, subject string) (map[string]FieldView, []Rejection) {
	allowed := map[string]FieldView{}
	var rejections []Rejection

	ent, ok := s.entities[entity]
	if !ok {
		return allowed, []Rejection{{
			Entity: entity,
			Reason: HiddenUnknownField,
			Detail: fmt.Sprintf("entity %q is not declared in the Business IR", entity),
		}}
	}

	// Iterate the declaration order, not the map, so the rejection list is
	// deterministic.
	for _, name := range ent.order {
		f := ent.Fields[name]
		switch {
		case !f.tierKnown:
			// Fail closed. The contract never listed this field, so its tier is
			// unknown rather than "not sensitive" — and an unknown tier must not
			// be read as permission.
			rejections = append(rejections, Rejection{
				Entity: entity, Field: name, Reason: HiddenUnknownField,
				Detail: fmt.Sprintf("field %s.%s has no resolved visibility tier; "+
					"the input contract is the only source for it, so the field is treated as unreadable",
					entity, name),
			})
		case f.Sensitive:
			rejections = append(rejections, Rejection{
				Entity: entity, Field: name, Reason: HiddenSensitive,
				Detail: fmt.Sprintf("field %s.%s is sensitive: invisible to every subject", entity, name),
			})
		case f.WriteOnly:
			rejections = append(rejections, Rejection{
				Entity: entity, Field: name, Reason: HiddenWriteOnly,
				Detail: fmt.Sprintf("field %s.%s is write_only: writable but never read back", entity, name),
			})
		case len(f.ReadableBy) > 0 && !containsString(f.ReadableBy, subject):
			rejections = append(rejections, Rejection{
				Entity: entity, Field: name, Reason: HiddenNoRole,
				Detail: fmt.Sprintf("field %s.%s is readable only by %v, not by %q",
					entity, name, f.ReadableBy, subject),
			})
		default:
			allowed[name] = f
		}
	}
	return allowed, rejections
}

// FieldVisibilityOf reports why `subject` may not read one field. A field that
// is readable returns Visible.
func (s *Snapshot) FieldVisibilityOf(entity, field, subject string) (FieldVisibility, string) {
	ent, ok := s.entities[entity]
	if !ok {
		return HiddenUnknownField, fmt.Sprintf("entity %q is not declared", entity)
	}
	f, ok := ent.Fields[field]
	if !ok {
		return HiddenUnknownField, fmt.Sprintf("field %s.%s is not declared", entity, field)
	}
	switch {
	case !f.tierKnown:
		return HiddenUnknownField, fmt.Sprintf(
			"field %s.%s has no resolved visibility tier (the input contract is the only source for it)",
			entity, field)
	case f.Sensitive:
		return HiddenSensitive, fmt.Sprintf("field %s.%s is sensitive", entity, field)
	case f.WriteOnly:
		return HiddenWriteOnly, fmt.Sprintf("field %s.%s is write_only", entity, field)
	case len(f.ReadableBy) > 0 && !containsString(f.ReadableBy, subject):
		return HiddenNoRole, fmt.Sprintf("field %s.%s is not readable by %q", entity, field, subject)
	default:
		return Visible, ""
	}
}

// MarshalJSON renders the reason as its short stable token, so the generated
// manifest says "sensitive" rather than the enum's ordinal.
//
// Without this the artifact would pin the declaration order of a Go const
// block: renumbering HiddenSensitive would silently rewrite every published
// manifest's meaning. String renders are the same tokens a diagnostic and a
// catalog both quote (see FieldVisibility.String).
func (v FieldVisibility) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.String())
}

// MarshalYAML mirrors MarshalJSON so the YAML rendering of the same value
// cannot disagree with the JSON one.
func (v FieldVisibility) MarshalYAML() (any, error) { return v.String(), nil }

// String renders the visibility as the short stable token a diagnostic and a
// catalog both quote, so the two cannot drift.
func (v FieldVisibility) String() string {
	switch v {
	case Visible:
		return "visible"
	case HiddenSensitive:
		return "sensitive"
	case HiddenWriteOnly:
		return "write_only"
	case HiddenNoRole:
		return "unauthorized_role"
	default:
		return "unknown_field"
	}
}

func containsString(list []string, want string) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}

func dedupeSorted(in []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(in))
	for _, v := range in {
		if v == "" || seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	sort.Strings(out)
	return out
}
