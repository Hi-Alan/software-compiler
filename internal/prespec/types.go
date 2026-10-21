// Package prespec contains portable Presentation Spec data without any IR or rendering dependencies.
package prespec

import (
	"fmt"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// Spec mirrors schemas/presentation.spec.schema.yaml (X6).
type Spec struct {
	Version string `yaml:"version"`
	App     string `yaml:"app"`
	Views   []View `yaml:"views"`
}

// View is one declaration in the Presentation Spec. It is either a screen
// (kind list|form, which carries a page) or an API surface with no page at all
// (kind api, which declares a granted field set and nothing else).
//
// The kind is what the declaration is FOR, not what it renders: the DEFAULT
// pages are derived from CapIR/Pattern, never from this spec, so an
// `api`-kind declaration costs no page. The one exception is a declaration
// that states a `path` (see Path): that one adds a page, and it is the only
// way this spec brings a page into existence.
// There is no audience marker — internal-vs-external is deployment
// configuration, not an artifact fact.
type View struct {
	ID     string `yaml:"id"`
	Entity string `yaml:"entity"`
	Kind   string `yaml:"kind"` // list | form | api
	// Mode is a form's create|edit intent (see EffectiveMode). Empty on list
	// and api declarations, which the schema forbids from carrying it.
	Mode string `yaml:"mode,omitempty"`
	// Path makes this declaration an ADDITIONAL PAGE of its entity instead of
	// an overlay on the page the pattern already emits. `path` and `api` are
	// a pair: a page needs a route to be reachable at and an API entry to
	// consume, and either one alone would be a declaration the compiler has
	// to guess the other half of. Absent path (the default, and every
	// declaration in the tree before this field existed) keeps the overlay
	// behaviour unchanged.
	//
	// The route is the view's own — it is never composed from another page's
	// path (no "/create" or "/:id/edit" suffixing): a spec that wants a page
	// at /customers/import says so. `api` names an existing API client entry
	// (CapIR APICap.Name); the endpoint-exists cross-check is WIRE-001's, not
	// a second check raised here.
	Path string `yaml:"path,omitempty"`
	// API names the API client entry the additional page consumes. Required
	// exactly when Path is.
	API      string         `yaml:"api,omitempty"`
	Columns  []ColSpec      `yaml:"columns,omitempty"`
	Fields   []string       `yaml:"fields,omitempty"`
	Groups   []FieldGroup   `yaml:"groups,omitempty"`
	Blocks   []BlockSpec    `yaml:"blocks,omitempty"`
	Includes []IncludeEntry `yaml:"includes,omitempty"`
	// Interact are the view's cross-slot relations (S6a,
	// theory/INTERACTION.md §2.3). Empty on every view that declares none,
	// which is every view in the tree until S6a batch 1 lands the first
	// fixture — the field is additive, so an absent `interact` and an empty
	// one mean the same thing and neither changes a view's key set.
	Interact []InteractionEntry `yaml:"interact,omitempty"`
	// Layout is the view's page-region geometry (S6a batch 2, 00-decisions §8).
	// Nil means the page has no declared regions and renders as it did before
	// the field existed — an absent layout is NOT an empty one, because an
	// empty layout (no mode, no blocks) would be a declaration that arranges
	// nothing, and the tree form requires exactly one $main marker (PRES-053).
	Layout *LayoutDecl `yaml:"layout,omitempty"`
}

// LayoutDecl is one view's page-region declaration. It has two mutually
// exclusive authoring forms (PRES-055):
//
//	mode+slots — the named template form: one of the five modes, its slots, and
//	             optionally nested templates and arrange groups. Required on a
//	             list view; a form view's regions are its field groups.
//	blocks     — the legacy form: three positions (top|bottom|sidebar), which
//	             the layout pass normalizes into the same tree the mode form
//	             produces.
//
// The type is the declaration surface only. The closed sets (the five modes,
// their slots, whether each may nest, the three arrange kinds and the depth
// ceiling) live in internal/layouttree, and internal/presentation validates
// against those — one source, read by the validator and by the frontend
// renderer alike.
type LayoutDecl struct {
	// Mode names the template. Mutually exclusive with Blocks.
	Mode string `yaml:"mode,omitempty"`
	// Side is side-main's side placement (start|end, default end). Ignored by
	// the other modes, and rejected on a side-main that states another value.
	Side string `yaml:"side,omitempty"`
	// Slots are the mode's slot assignments. A key the mode does not declare is
	// PRES-052; a missing key simply leaves that slot empty.
	Slots map[string]LayoutSlot `yaml:"slots,omitempty"`
	// Blocks is the legacy form. Mutually exclusive with Mode.
	Blocks []LayoutBlock `yaml:"blocks,omitempty"`
}

// LayoutSlot is one slot's content. Exactly one of the four shapes may be
// present: the $main marker, a block list, a nested template, or an arrange
// group. A slot carrying two of them is a schema-level rejection
// (additionalProperties + the oneOf below), because which one won would
// otherwise be the reader's guess.
type LayoutSlot struct {
	// IsMain is the `$main` marker: this slot holds the page's record table.
	// Spelled as a map (`{main: true}`) as well as the bare string, because the
	// bare string is the readable one inside an arrange group's items and the
	// map is the one that survives being a list element unambiguously.
	IsMain bool `yaml:"-"`
	// Blocks is a plain list of regions occupying this slot.
	Blocks []LayoutBlock `yaml:"-"`
	// Nested is a child template: a further mode+slots declaration.
	Nested *LayoutDecl `yaml:"-"`
	// Arrange is a group of items laid out by one of stack|row|grid.
	Arrange *LayoutArrange `yaml:"-"`
}

// UnmarshalYAML dispatches a slot's four shapes. The shapes are
// indistinguishable by type alone (a map is either a nested template, an
// arrange group or a `{main: true}` marker), so the discriminator is the keys
// present, and a map carrying keys from two shapes is an error rather than a
// precedence rule.
func (s *LayoutSlot) UnmarshalYAML(value *yaml.Node) error {
	switch value.Kind {
	case yaml.ScalarNode:
		var marker string
		if err := value.Decode(&marker); err != nil {
			return err
		}
		if strings.TrimSpace(marker) != "$main" {
			return fmt.Errorf("a slot may only be the scalar %q; a bare string is not a block list", "$main")
		}
		s.IsMain = true
		return nil
	case yaml.SequenceNode:
		return value.Decode(&s.Blocks)
	case yaml.MappingNode:
		keys := map[string]bool{}
		for i := 0; i+1 < len(value.Content); i += 2 {
			keys[value.Content[i].Value] = true
		}
		hasMain := keys["main"] || keys["$main"]
		hasArrange := keys["arrange"] || keys["items"]
		hasTemplate := keys["mode"] || keys["slots"] || keys["side"]
		shapes := 0
		for _, present := range []bool{hasMain, hasArrange, hasTemplate} {
			if present {
				shapes++
			}
		}
		if shapes > 1 {
			return fmt.Errorf("a slot must declare exactly one shape (the $main marker, a nested `mode` template, or `arrange`); got a map mixing two or more, which would make the reader guess which one wins")
		}
		rejectUnknown := func(allowed ...string) error {
			ok := map[string]bool{}
			for _, key := range allowed {
				ok[key] = true
			}
			unknown := make([]string, 0, len(keys))
			for key := range keys {
				if !ok[key] {
					unknown = append(unknown, key)
				}
			}
			if len(unknown) == 0 {
				return nil
			}
			sort.Strings(unknown)
			return fmt.Errorf("slot carries unknown key %q; keys for this shape are %s", unknown[0], strings.Join(allowed, ", "))
		}
		switch {
		case hasMain:
			if err := rejectUnknown("main", "$main"); err != nil {
				return err
			}
			var marker struct {
				Main  bool `yaml:"main"`
				DMain bool `yaml:"$main"`
			}
			if err := value.Decode(&marker); err != nil {
				return err
			}
			if !marker.Main && !marker.DMain {
				return fmt.Errorf("slot declares main: false, which says nothing; omit the slot instead")
			}
			s.IsMain = true
			return nil
		case hasArrange:
			if err := rejectUnknown("arrange", "items", "columns"); err != nil {
				return err
			}
			var a LayoutArrange
			if err := value.Decode(&a); err != nil {
				return err
			}
			s.Arrange = &a
			return nil
		case hasTemplate:
			if err := rejectUnknown("mode", "slots", "side"); err != nil {
				return err
			}
			var nested LayoutDecl
			if err := value.Decode(&nested); err != nil {
				return err
			}
			s.Nested = &nested
			return nil
		default:
			return fmt.Errorf("a slot map must declare one of: the $main marker, `mode` (a nested template), or `arrange` (a group)")
		}
	default:
		return fmt.Errorf("a slot must be the $main marker, a block list, a nested template, or an arrange group")
	}
}

// LayoutArrange is a group of items sharing one slot, laid out by `arrange`.
type LayoutArrange struct {
	// Arrange is one of the closed set stack|row|grid (PRES-051).
	Arrange string `yaml:"arrange"`
	// Columns is the grid's column count. Meaningful for grid only; a grid that
	// omits it renders two columns, because a grid with no column count has no
	// geometry at all.
	Columns int `yaml:"columns,omitempty"`
	// Items are the group's members: block declarations, and optionally the
	// $main marker.
	Items []LayoutArrangeItem `yaml:"items"`
}

// LayoutArrangeItem is one member of an arrange group. Exactly one of IsMain /
// Block is set; an item with neither is a schema-level rejection rather than a
// silently dropped member.
type LayoutArrangeItem struct {
	IsMain bool         `yaml:"-"`
	Block  *LayoutBlock `yaml:"-"`
}

// UnmarshalYAML dispatches an arrange item's two shapes.
func (i *LayoutArrangeItem) UnmarshalYAML(value *yaml.Node) error {
	switch value.Kind {
	case yaml.ScalarNode:
		var marker string
		if err := value.Decode(&marker); err != nil {
			return err
		}
		if strings.TrimSpace(marker) != "$main" {
			return fmt.Errorf("an arrange item may only be the scalar %q or a block", "$main")
		}
		i.IsMain = true
		return nil
	case yaml.MappingNode:
		var b LayoutBlock
		if err := value.Decode(&b); err != nil {
			return err
		}
		i.Block = &b
		return nil
	default:
		return fmt.Errorf("an arrange item must be the $main marker or a block")
	}
}

// LayoutBlock is one page region inside a slot. Its Kind is the region kind
// closed set (stat-bar | breakdown-table | filter-bar — the three the target's
// render fragments cover); the kind's own parameters belong to the batch that
// wires the region's data (S6a batch 3), so they are carried here rather than
// interpreted.
type LayoutBlock struct {
	// ID names the region within the view. Optional: the layout pass derives a
	// stable one from the kind and its ordinal, so a declaration need not spell
	// it, and a frontend that needs an id has one either way.
	ID string `yaml:"id,omitempty"`
	// Kind is the region kind (the closed set above).
	Kind string `yaml:"kind"`
	// Position is the legacy form's placement (top|bottom|sidebar, PRES-018).
	// Ignored by the mode form, which places blocks by the slot they sit in.
	Position string `yaml:"position,omitempty"`
	// Title is the region's heading, when it declares one.
	Title string `yaml:"title,omitempty"`
	// Params are the kind's own parameters, carried verbatim under one key. The
	// layout pass does not read them: what a region's data comes from is the
	// batch that wires it, and reading them here would state a rule the wire
	// contract contradicts.
	//
	// They ride under a named `params` key rather than inline because the
	// decoder runs with KnownFields(true): inline would make every kind's
	// parameter vocabulary part of this package's closed set, and a kind the
	// next batch adds a parameter to would then fail to decode here first.
	Params map[string]any `yaml:"params,omitempty"`
}

// Form modes. A form either creates a record or edits one, and the distinction
// is what makes it a consumer of the entity read: an edit form PREFILLS from
// the entity GET, a create form writes without reading. sc-mini states this as
// its ModeCreate / ModeEdit pair (internal/capir/types.go).
const (
	ModeCreate = "create"
	ModeEdit   = "edit"
)

// EffectiveMode returns the view's form mode, resolving the ABSENT case.
//
// ⚠️ Absent means `edit`, which is the OPPOSITE of sc-mini's implicit rule
// (its wire_readshape.go skips every mode that is not `edit`, so a mode-less
// view there would be skipped — except that its presentation validator makes a
// form's mode MANDATORY, PRES006, so the case cannot arise). The divergence is
// a compatibility choice: both PS fixtures already in the tree declare form
// views with no mode, so reading absent as `create` would silently drop their
// forms out of the L2 GetKeys aggregate and change artifacts nobody re-declared.
// Reading it as `edit` keeps every pre-existing declaration meaning exactly
// what it meant, so the only thing this field can change is a PS that states
// `mode: create` out loud. The cost is real and is recorded rather than
// hidden: a form view that means create and omits the field still counts as an
// edit consumer, so the over-wide GetKeys survives until the declaration says
// otherwise. See docs/planning/integrate-sc-mini/reports/R15-form-mode.md.
func (v View) EffectiveMode() string {
	if v.Mode == "" {
		return ModeEdit
	}
	return v.Mode
}

// PrefillsEntity reports whether this form view consumes the entity read — the
// one predicate the L2 GetKeys aggregate asks. A non-form view never prefills
// (a list view reads the list endpoint, an api declaration is its own surface),
// so the predicate is only meaningful for kind=form and says so rather than
// letting a list view pass it by default.
func (v View) PrefillsEntity() bool {
	return v.Kind == "form" && v.EffectiveMode() == ModeEdit
}

// FieldGroup is a form field section (syntax sugar for a field-group block).
type FieldGroup struct {
	ID     string   `yaml:"id"`
	Title  string   `yaml:"title,omitempty"`
	Fields []string `yaml:"fields"`
}

// BlockSpec is a portable page block (v0: field-group only).
type BlockSpec struct {
	ID     string   `yaml:"id"`
	Type   string   `yaml:"type"`
	Title  string   `yaml:"title,omitempty"`
	Fields []string `yaml:"fields"`
}

// IncludeEntry declares a projection slice of a related entity.
type IncludeEntry struct {
	Relation string   `yaml:"relation"` // MUST ∈ host BIR declared relations (validated at DP Pass)
	Fields   []string `yaml:"fields"`   // ⊆ target entity fields; ∩ authorized_set
	Limit    *int     `yaml:"limit,omitempty"`
	OrderBy  []string `yaml:"order_by,omitempty"`
	Depth    int      `yaml:"depth,omitempty"` // default 1; max 5 (hard ceiling)
}

// DefaultDepth returns the effective depth (default 1, hard-ceiling 5).
func (ie *IncludeEntry) DefaultDepth() int {
	if ie.Depth <= 0 {
		return 1
	}
	if ie.Depth > 5 {
		return -1 // sentinel: exceeds ceiling, DP Pass must emit PRES-PROJ-004
	}
	return ie.Depth
}

// ColSpec is one column within a list view.
type ColSpec struct {
	Name     string   `yaml:"name"`
	Label    string   `yaml:"label"`
	Kind     string   `yaml:"kind,omitempty"` // compose
	Parts    []string `yaml:"parts,omitempty"`
	Format   string   `yaml:"format,omitempty"`
	Emphasis string   `yaml:"emphasis,omitempty"` // primary|secondary|muted|status
}

// InteractionEntry is one cross-slot relation declared on a view.
//
// The Kind closed set is theory/INTERACTION.md §9.1's, all twelve entries —
// including the three business-layer kinds, which are carried here precisely so
// the compiler can reject them by name (with the correct spelling in the
// message) instead of reporting them as unknown kinds. A schema-level `enum`
// rejection cannot say that.
type InteractionEntry struct {
	Kind   string `yaml:"kind"`
	Source string `yaml:"source,omitempty"`
	Target string `yaml:"target,omitempty"`
	// Binding is the rule-bound class's only handle on the rule: it names a
	// `kind: validation` constraint on the host entity. The rule-bound class
	// writes no condition of its own — that is the whole point of the
	// discipline (one statement of the rule, two renderings of it).
	Binding string `yaml:"binding,omitempty"`
	// Effect is the rule-bound and advisory classes' presentation effect.
	Effect string `yaml:"effect,omitempty"`
	// When is the pure-presentation class's condition and the advisory
	// channel's. A rule-bound relation must NOT carry one.
	When *ClosedPredicate `yaml:"when,omitempty"`
	// Advisory marks the scene-dependent channel (§2.3.3): the relation's
	// constraint is not a business error when the API is called directly, so
	// it takes effect on the frontend only.
	Advisory bool `yaml:"advisory,omitempty"`
}

// ClosedPredicate is the shared closed operator set (RFC-0020 §6's ten
// operators — the same set a BIR constraint's `require` form uses). It is
// deliberately the ONLY condition language on the presentation side: no CEL,
// no JavaScript, nothing that would need a second evaluator in the browser.
type ClosedPredicate struct {
	Field  string   `yaml:"field"`
	Op     string   `yaml:"op"`
	Values []string `yaml:"values,omitempty"`
}
