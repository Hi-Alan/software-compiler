package v2

import (
	"fmt"
	"github.com/Alan/SoftwareCompiler/internal/tir"
	"strings"
)

// buildColumnsBody composes the migration column block: one fragment per
// field, resolved against the target's column registry. A field type the
// target does not handle fails the build (closed-set discipline).
func buildColumnsBody(r *Renderer, ent *tir.Entity) (string, error) {
	// Vocabulary coverage check: every field type must be declared in both
	// vocabulary tables, so a missing entry fails here instead of rendering
	// a schema the storage engine will reject later.
	for _, f := range ent.Fields {
		if _, err := r.Target.ColumnType(storageKind(f)); err != nil {
			return "", fmt.Errorf("field %s: %w", f.Name, err)
		}
		if _, err := r.Target.TypeOf(f.Type); err != nil {
			return "", fmt.Errorf("field %s: %w", f.Name, err)
		}
	}
	var parts []string
	for _, f := range ent.Fields {
		if f.Ref != nil {
			// The closed-set guard for delete behaviors: a newly added value
			// fails the build instead of silently losing its constraint (the
			// fragment template branches only on the values that carry an FK
			// clause; `reparent` is known and renders none, by decision).
			if err := checkOnDelete(f.Ref.OnDelete); err != nil {
				return "", fmt.Errorf("field %s: %w", f.Name, err)
			}
		}
		rel, err := r.Registry.resolveFragment("columns", storageKind(f), "overlays/registry.yaml")
		if err != nil {
			return "", fmt.Errorf("field %s: %w", f.Name, err)
		}
		frag, err := r.execFragment(rel, newColumnContext(f))
		if err != nil {
			return "", fmt.Errorf("field %s: %w", f.Name, err)
		}
		if frag == "" {
			continue
		}
		parts = append(parts, frag)
	}
	return strings.Join(parts, "\n"), nil
}

// columnContext is the context for one column fragment.
type columnContext struct {
	Name       string
	Nullable   bool
	EnumValues []string
	Scale      *int
	// Max is the declared string width; the IR carries none this batch, so
	// the fragment falls back to the engine's own default (zero renders no
	// width argument).
	Max      int
	FKTable  string
	OnDelete string
}

func newColumnContext(f tir.Field) columnContext {
	cc := columnContext{
		Name:       f.Column,
		Nullable:   !f.Required && !f.System,
		EnumValues: f.Enum,
		Scale:      f.Scale,
	}
	if f.Ref != nil {
		cc.FKTable = f.Ref.Table
		cc.OnDelete = f.Ref.OnDelete
	}
	return cc
}

// onDeleteValues is the closed set the renderer accepts, equal to the BIR's
// (spec/02-kernel.md §2.5.1). The projection differs by value: restrict,
// set_null and cascade have an FK clause, `reparent` has none — a child that
// outlives its parent cannot be expressed by a foreign key, so the column
// fragment writes the foreign key and no delete clause (the column still
// exists; only the delete rule is deferred to the tree pattern's
// DeleteBehavior). Accepting it here is what keeps the renderer from rejecting
// a declaration the kernel admits. Empty means the database's own RESTRICT.
var onDeleteValues = map[string]bool{"": true, "restrict": true, "set_null": true, "cascade": true, "reparent": true}

func checkOnDelete(v string) error {
	if !onDeleteValues[v] {
		return fmt.Errorf("on_delete %q is outside the known set (restrict|set_null|cascade|reparent)", v)
	}
	return nil
}

// buildMethodsBody composes the controller method block: one fragment per
// action, in declared action order, then the reporting fragments (S4-B):
// the stats method and one method per breakdown region.
func buildMethodsBody(r *Renderer, ctx *EntityContext) (string, error) {
	var parts []string
	// One fragment per action, in the order the entity's endpoints declare
	// them: the CRUD verbs first, then the search endpoint's verbs (the
	// resource owns one controller, so both action sets render here).
	for _, a := range ctx.ActionVerbs {
		rel, err := r.Registry.resolveFragment("actions", a, "overlays/registry.yaml")
		if err != nil {
			return "", err
		}
		frag, err := r.execFragment(rel, ctx)
		if err != nil {
			return "", fmt.Errorf("actions.%s: %w", a, err)
		}
		if frag == "" {
			continue
		}
		parts = append(parts, frag)
	}
	// The export fragment (S5-B) renders after the resource actions and
	// before the reporting fragments, when the entity declares an export
	// projection.
	if ctx.Export != nil {
		rel, err := r.Registry.resolveFragment("export", ctx.Export.Format, "overlays/registry.yaml")
		if err != nil {
			return "", err
		}
		frag, err := r.execFragment(rel, ctx)
		if err != nil {
			return "", fmt.Errorf("export.%s: %w", ctx.Export.Format, err)
		}
		if frag == "" {
			return "", fmt.Errorf("export.%s rendered no method for host %s", ctx.Export.Format, ctx.Entity.Name)
		}
		parts = append(parts, frag)
	}
	// The reporting fragments render after the resource actions, in region
	// declaration order — the same order the routes overlay registered them.
	if ctx.Reporting != nil {
		rel, err := r.Registry.resolveFragment("reporting", "stats", "overlays/registry.yaml")
		if err != nil {
			return "", err
		}
		frag, err := r.execFragment(rel, ctx)
		if err != nil {
			return "", fmt.Errorf("reporting.stats: %w", err)
		}
		if frag == "" {
			return "", fmt.Errorf("reporting.stats rendered no method for host %s", ctx.Entity.Name)
		}
		parts = append(parts, frag)
		for i := range ctx.Reporting.Breakdowns {
			bd := &ctx.Reporting.Breakdowns[i]
			rel, err := r.Registry.resolveFragment("reporting", "breakdown", "overlays/registry.yaml")
			if err != nil {
				return "", err
			}
			frag, err := r.execFragment(rel, breakdownFragment{Ranges: ctx.Reporting.Ranges, Breakdown: bd})
			if err != nil {
				return "", fmt.Errorf("reporting.breakdown.%s: %w", bd.Name, err)
			}
			if frag == "" {
				return "", fmt.Errorf("reporting.breakdown.%s rendered no method for host %s", bd.Name, ctx.Entity.Name)
			}
			parts = append(parts, frag)
		}
	}
	// The shared helper renders last: it is a private body the fragments
	// above call by name, not an action of its own. One helper per host —
	// the search endpoint and a saved view's replay resolve their values from
	// different places but run the same predicates (impl-58).
	if ctx.Controller.HasCollectionQuery {
		rel, err := r.Registry.resolveFragment("helpers", "collection_query", "overlays/registry.yaml")
		if err != nil {
			return "", err
		}
		frag, err := r.execFragment(rel, ctx)
		if err != nil {
			return "", fmt.Errorf("helpers.collection_query: %w", err)
		}
		if frag == "" {
			return "", fmt.Errorf("helpers.collection_query rendered no body for host %s", ctx.Entity.Name)
		}
		parts = append(parts, frag)
	}
	// The fragments carry their own trailing newline (the template files end
	// with one), so the join is direct concatenation — matching the v1
	// fragment composition byte for byte.
	return strings.Join(parts, ""), nil
}

// breakdownFragment is the context for one breakdown method fragment: the
// host's ranges (the region's queries address them by name) and the region
// itself.
type breakdownFragment struct {
	Ranges    []ReportingRangeView
	Breakdown *ReportingBreakdownView
}

// buildFieldRules composes one form request's rule sets: per field, the
// constraint fragments joined in order. A constraint kind the target does not
// handle fails the build.
func buildFieldRules(r *Renderer, fields []tir.FieldConstraints) ([]FieldRuleView, error) {
	var out []FieldRuleView
	for _, fc := range fields {
		var parts []string
		required := false
		prohibited := false
		for _, c := range fc.Constraints {
			if c.Kind == "required" {
				required = true
			}
			if c.Kind == "prohibited" {
				prohibited = true
			}
			rel, err := r.Registry.resolveFragment("constraints", c.Kind, "overlays/registry.yaml")
			if err != nil {
				return nil, fmt.Errorf("field %s: %w", fc.Field, err)
			}
			frag, err := r.execFragment(rel, c)
			if err != nil {
				return nil, fmt.Errorf("field %s: %w", fc.Field, err)
			}
			if frag == "" {
				continue
			}
			parts = append(parts, frag)
		}
		view := FieldRuleView{Field: fc.Field, Required: required, Prohibited: prohibited, RulesBody: strings.Join(parts, ", "), Numeric: fc.Numeric, ConstValue: fc.ConstValue}
		if fc.Numeric != nil {
			if fc.Scale == nil || *fc.Scale < 0 || *fc.Scale > 18 {
				return nil, fmt.Errorf("field %s: invalid narrowing scale", fc.Field)
			}
			if err := checkRounding(r.Target.Numeric.Rounding); err != nil {
				return nil, err
			}
			view.ScaleFactor = 1
			for i := 0; i < *fc.Scale; i++ {
				view.ScaleFactor *= 10
			}
		}
		out = append(out, view)
	}
	return out, nil
}
