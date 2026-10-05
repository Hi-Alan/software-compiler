package v2

import (
	"fmt"
	"sort"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/tir2"
)

// This file builds the render contexts from the v2 Target IR. The builders
// are generic: they read the IR and the target's declared data (vocabulary
// tables, fragment registries), and they name no target and no language.
//
// Everything a template needs beyond raw IR facts is prepared here with a
// deterministic order, because map iteration would make the output unstable
// and the determinism gate would catch it one build later than it should.

// deterministicMigrationTimestamp anchors migration file names. A real clock
// would make every build produce a different file name and the determinism
// gate would fail; the timestamp is a sort anchor, not a date.
const deterministicMigrationTimestamp = "20000101000000"

// AppContext is the context for app-scoped overlays: the whole application,
// rendered once.
type AppContext struct {
	App tir2.App
	// Routes are the resource routes, in endpoint order.
	Routes []RouteView
	// HasPermissions reports whether any endpoint carries an object/action
	// policy — the marker that drives the current-subject contract.
	HasPermissions bool
}

// RouteView is one resource route for the routes overlay.
type RouteView struct {
	Path          string
	Controller    string
	Parameter     string
	Only          []string
	HasTransition bool
}

// EntityContext is the context for entity-scoped overlays: one entity with
// its endpoint and lifecycle, plus every derived view the templates spell.
type EntityContext struct {
	App      tir2.App
	Entity   tir2.Entity
	Endpoint *tir2.Endpoint
	// Transition is the entity's state machine, nil when it has none.
	Transition *tir2.Transition

	// Timestamp / Index anchor the migration file name (deterministic).
	Timestamp string
	Index     string

	Model      ModelView
	Controller ControllerView
	// Pager carries the pagination vocabulary for the list method; nil when
	// the endpoint has no list action.
	Pager *PagerView

	// ColumnsBody is the composed migration column fragment block.
	ColumnsBody string
	// MethodsBody is the composed controller method fragment block.
	MethodsBody string
	// StoreRules / UpdateRules are the composed form-request rule sets.
	StoreRules  []FieldRuleView
	UpdateRules []FieldRuleView
}

// ModelView is the model-side derived view of an entity.
type ModelView struct {
	Name string
	// Fillable is the model's writable column list, in field order.
	Fillable []string
	// Casts are the attribute casts, spelled from the target's
	// language.types vocabulary.
	Casts []CastView
	// Relations are the entity's resolved edges, in relation-table order.
	Relations []RelationView
}

// CastView is one model attribute cast.
type CastView struct {
	Column string
	// Type is the cast spelling from the target's language.types table.
	Type string
}

// RelationView is one model relation. Kind carries the IR closed set
// (collection | reference); the template spells the framework call.
type RelationView struct {
	Name  string
	Kind  string
	Model string
	FK    string
}

// ControllerView is the controller-side derived view of an endpoint.
type ControllerView struct {
	Name      string
	ModelName string
	Parameter string

	// Search is the keyword-search column (the endpoint's Search, else its
	// first whitelisted field — the v1 fallback chain).
	Search    string
	HasSearch bool

	SentinelColumn  string
	ProtectedColumn string

	Permissions    *tir2.PermissionPolicy
	HasPermissions bool

	Computed    []ExprView
	Constraints []ExprView
	HasRules    bool

	Lifecycle *LifecycleView

	HasValidationException bool

	HasList, HasCreate, HasGet, HasUpdate, HasDelete bool

	FieldMaps []FieldMapView
}

// ExprView is one CEL rule prepared for the controller. Params is the sorted
// key/value slice of the rule's parameter-type map (sorted here because map
// iteration order is not stable and the output must be).
type ExprView struct {
	Field      string
	Expression string
	Type       string
	Message    string
	Key        string
	Params     []ParamView
}

// ParamView is one entry of a CEL rule's parameter-type map.
type ParamView struct {
	Key   string
	Value string
}

// LifecycleView is the state machine slice a controller enforces.
type LifecycleView struct {
	Field   string
	Initial string
	Rules   []tir2.TransitionRule
}

// FieldMapView translates a logical input name to its physical column on the
// write path.
type FieldMapView struct {
	From string
	To   string
}

// PagerView is the declared pagination vocabulary plus the IR caps.
type PagerView struct {
	SizeKey     string
	DefaultSize int64
	MaxSize     int64
}

// FieldRuleView is one form-request field's composed rule set.
type FieldRuleView struct {
	Field string
	// Required reports whether the field's constraint set contains a
	// required rule; the template prepends the framework's optional-field
	// rule when it does not.
	Required  bool
	RulesBody string
}

// buildAppContext builds the app-scoped context from the backend IR.
func buildAppContext(r *Renderer, be *tir2.Backend) (*AppContext, error) {
	ctx := &AppContext{App: be.App}
	for i := range be.Endpoints {
		ep := &be.Endpoints[i]
		rv := RouteView{
			Path:          ep.Path,
			Controller:    ep.Resource + "Controller",
			Parameter:     ep.Parameter,
			HasTransition: ep.Transitions,
		}
		for _, a := range ep.Actions {
			m, err := r.Registry.ActionMethod(a, "overlays/registry.yaml")
			if err != nil {
				return nil, fmt.Errorf("endpoint %s: %w", ep.Resource, err)
			}
			rv.Only = append(rv.Only, m)
		}
		ctx.Routes = append(ctx.Routes, rv)
		if ep.Permissions != nil {
			ctx.HasPermissions = true
		}
	}
	return ctx, nil
}

// buildEntityContexts builds one context per schema-emitting entity, in IR
// order (the lowering's order, which the v1 render shared).
func buildEntityContexts(r *Renderer, be *tir2.Backend) ([]*EntityContext, error) {
	transitions := map[string]*tir2.Transition{}
	for i := range be.Transitions {
		tr := &be.Transitions[i]
		transitions[tr.Entity] = tr
	}
	relations := map[string][]RelationView{}
	for _, rel := range be.Relations {
		relations[rel.From] = append(relations[rel.From], RelationView{
			Name: rel.Name, Kind: rel.Kind, Model: rel.To, FK: rel.Column,
		})
	}

	var out []*EntityContext
	for i := range be.Entities {
		ent := &be.Entities[i]
		ep := endpointFor(be, ent.Name)
		if ep == nil {
			return nil, fmt.Errorf("entity %s has no endpoint; the crud batch's render requires one", ent.Name)
		}
		ctx := &EntityContext{
			App:        be.App,
			Entity:     *ent,
			Endpoint:   ep,
			Transition: transitions[ent.Name],
			Timestamp:  deterministicMigrationTimestamp,
			Index:      fmt.Sprintf("%02d", i+1),
		}
		if err := buildModelView(r.Target, ctx, relations[ent.Name]); err != nil {
			return nil, fmt.Errorf("entity %s: %w", ent.Name, err)
		}
		if err := buildControllerView(ctx); err != nil {
			return nil, fmt.Errorf("entity %s: %w", ent.Name, err)
		}
		body, err := buildColumnsBody(r, ent)
		if err != nil {
			return nil, fmt.Errorf("entity %s: %w", ent.Name, err)
		}
		ctx.ColumnsBody = body
		// The pager precedes the method composition: the list fragment reads
		// the pagination vocabulary.
		if pager, ok, err := buildPager(r.Target, ep); err != nil {
			return nil, fmt.Errorf("entity %s: %w", ent.Name, err)
		} else if ok {
			ctx.Pager = pager
		}
		methods, err := buildMethodsBody(r, ctx)
		if err != nil {
			return nil, fmt.Errorf("entity %s: %w", ent.Name, err)
		}
		ctx.MethodsBody = methods
		if ctx.StoreRules, err = buildFieldRules(r, ep.Validation.Create); err != nil {
			return nil, fmt.Errorf("entity %s: %w", ent.Name, err)
		}
		if ctx.UpdateRules, err = buildFieldRules(r, ep.Validation.Update); err != nil {
			return nil, fmt.Errorf("entity %s: %w", ent.Name, err)
		}
		out = append(out, ctx)
	}
	return out, nil
}

func endpointFor(be *tir2.Backend, resource string) *tir2.Endpoint {
	for i := range be.Endpoints {
		if be.Endpoints[i].Resource == resource {
			return &be.Endpoints[i]
		}
	}
	return nil
}

// buildModelView derives the model view: the fillable list, the casts spelled
// through the target's language vocabulary, and the relations.
func buildModelView(t *Target, ctx *EntityContext, rels []RelationView) error {
	m := ModelView{Name: ctx.Entity.Name}
	for _, f := range ctx.Entity.Fields {
		if f.System {
			continue
		}
		m.Fillable = append(m.Fillable, f.Column)
		if f.Type == "enum" {
			spell, err := t.TypeOf(f.Type)
			if err != nil {
				return err
			}
			m.Casts = append(m.Casts, CastView{Column: f.Column, Type: spell})
		}
	}
	m.Relations = rels
	ctx.Model = m
	return nil
}

// buildControllerView derives the controller view from the endpoint facts.
func buildControllerView(ctx *EntityContext) error {
	ep := ctx.Endpoint
	c := ControllerView{
		Name:            ep.Resource + "Controller",
		ModelName:       ctx.Entity.Name,
		Parameter:       ep.Parameter,
		SentinelColumn:  ep.SentinelColumn,
		ProtectedColumn: ep.ProtectedColumn,
		Permissions:     ep.Permissions,
		HasPermissions:  ep.Permissions != nil,
	}
	c.Search, c.HasSearch = searchColumn(ep)
	for _, rule := range ep.Computed {
		c.Computed = append(c.Computed, exprView(rule))
	}
	for _, rule := range ep.Constraints {
		key := rule.Field
		if key == "" {
			key = "_invariant"
		}
		ev := exprView(rule)
		ev.Key = key
		c.Constraints = append(c.Constraints, ev)
	}
	c.HasRules = len(c.Computed) != 0 || len(c.Constraints) != 0
	if ctx.Transition != nil {
		c.Lifecycle = &LifecycleView{
			Field:   ctx.Transition.Field,
			Initial: ctx.Transition.Initial,
			Rules:   append([]tir2.TransitionRule(nil), ctx.Transition.Rules...),
		}
	}
	c.HasValidationException = c.HasRules || c.Lifecycle != nil
	for _, a := range ep.Actions {
		switch a {
		case "list":
			c.HasList = true
		case "create":
			c.HasCreate = true
		case "get":
			c.HasGet = true
		case "update":
			c.HasUpdate = true
		case "delete":
			c.HasDelete = true
		default:
			// An action outside the closed set fails here, so a newly added
			// action cannot silently render a controller without its method
			// (the fragment registry resolves the ones that are handled).
			return fmt.Errorf("endpoint %s: action %q is outside the known action set", ep.Resource, a)
		}
	}
	c.FieldMaps = fieldMaps(ctx.Entity, ep)
	ctx.Controller = c
	return nil
}

func exprView(rule tir2.ExpressionRule) ExprView {
	ev := ExprView{
		Field: rule.Field, Expression: rule.Expression,
		Type: rule.Type, Message: rule.Message,
	}
	for k, v := range rule.Params {
		ev.Params = append(ev.Params, ParamView{Key: k, Value: v})
	}
	sort.Slice(ev.Params, func(i, j int) bool { return ev.Params[i].Key < ev.Params[j].Key })
	return ev
}

// searchColumn applies the v1 fallback chain: the endpoint's Search names one
// column; its first whitelisted field otherwise.
func searchColumn(ep *tir2.Endpoint) (string, bool) {
	if ep.Search != "" {
		return ep.Search, true
	}
	if len(ep.SearchFields) != 0 {
		return ep.SearchFields[0], true
	}
	return "", false
}

// fieldMaps translates logical input names to physical columns for the write
// path: every validated field whose column differs from its logical name.
func fieldMaps(ent tir2.Entity, ep *tir2.Endpoint) []FieldMapView {
	columns := map[string]string{}
	for _, f := range ent.Fields {
		columns[f.Name] = f.Column
	}
	seen := map[string]bool{}
	var out []FieldMapView
	for _, fc := range ep.Validation.Create {
		col, ok := columns[fc.Field]
		if !ok || col == fc.Field || seen[fc.Field] {
			continue
		}
		seen[fc.Field] = true
		out = append(out, FieldMapView{From: fc.Field, To: col})
	}
	return out
}

// buildPager resolves the pagination vocabulary for the list action: the
// target's declared keys and caps, overridden by the IR's declared caps.
// A list action without declared keys and caps is a build failure — the
// envelope would silently fall back to framework defaults nobody chose.
func buildPager(t *Target, ep *tir2.Endpoint) (*PagerView, bool, error) {
	if ep.Pagination == nil {
		return nil, false, nil
	}
	if t.Pagination.SizeKey == "" {
		return nil, false, fmt.Errorf("target %s declares no pagination.size_key, but the list action paginates", t.Name)
	}
	p := &PagerView{
		SizeKey:     t.Pagination.SizeKey,
		DefaultSize: ep.Pagination.DefaultSize,
		MaxSize:     ep.Pagination.MaxSize,
	}
	if p.DefaultSize == 0 {
		if t.Pagination.DefaultSize == 0 {
			return nil, false, fmt.Errorf("target %s declares no pagination.default_size, and the IR declares none", t.Name)
		}
		p.DefaultSize = t.Pagination.DefaultSize
	}
	if p.MaxSize == 0 {
		if t.Pagination.MaxSize == 0 {
			return nil, false, fmt.Errorf("target %s declares no pagination.max_size, and the IR declares none", t.Name)
		}
		p.MaxSize = t.Pagination.MaxSize
	}
	return p, true, nil
}

// buildColumnsBody composes the migration column block: one fragment per
// field, resolved against the target's column registry. A field type the
// target does not handle fails the build (closed-set discipline).
func buildColumnsBody(r *Renderer, ent *tir2.Entity) (string, error) {
	// Vocabulary coverage check: every field type must be declared in both
	// vocabulary tables, so a missing entry fails here instead of rendering
	// a schema the storage engine will reject later.
	for _, f := range ent.Fields {
		if _, err := r.Target.ColumnType(f.Type); err != nil {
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
			// fragment template branches only on the known values).
			if err := checkOnDelete(f.Ref.OnDelete); err != nil {
				return "", fmt.Errorf("field %s: %w", f.Name, err)
			}
		}
		rel, err := r.Registry.resolveFragment("columns", f.Type, "overlays/registry.yaml")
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

func newColumnContext(f tir2.Field) columnContext {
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

// onDeleteValues is the closed set of effective delete behaviors the IR can
// carry (BIR schema restrict|set_null|cascade; reparent is the tree pattern's,
// pended with its batch). Empty means the database's own RESTRICT.
var onDeleteValues = map[string]bool{"": true, "restrict": true, "set_null": true, "cascade": true}

func checkOnDelete(v string) error {
	if !onDeleteValues[v] {
		return fmt.Errorf("on_delete %q is outside the known set (restrict|set_null|cascade)", v)
	}
	return nil
}

// buildMethodsBody composes the controller method block: one fragment per
// action, in declared action order.
func buildMethodsBody(r *Renderer, ctx *EntityContext) (string, error) {
	var parts []string
	for _, a := range ctx.Endpoint.Actions {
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
	// The fragments carry their own trailing newline (the template files end
	// with one), so the join is direct concatenation — matching the v1
	// fragment composition byte for byte.
	return strings.Join(parts, ""), nil
}

// buildFieldRules composes one form request's rule sets: per field, the
// constraint fragments joined in order. A constraint kind the target does not
// handle fails the build.
func buildFieldRules(r *Renderer, fields []tir2.FieldConstraints) ([]FieldRuleView, error) {
	var out []FieldRuleView
	for _, fc := range fields {
		var parts []string
		required := false
		for _, c := range fc.Constraints {
			if c.Kind == "required" {
				required = true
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
		out = append(out, FieldRuleView{Field: fc.Field, Required: required, RulesBody: strings.Join(parts, ", ")})
	}
	return out, nil
}
