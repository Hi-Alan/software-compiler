package v2

import (
	"fmt"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/projection/wire"
	"github.com/Alan/SoftwareCompiler/internal/tir2"
)

// This file builds the frontend render contexts from the v2 Target IR
// (S3b vue batch). Like context.go it is generic: it reads the IR and the
// target's declared data, and it names no target and no language.
//
// One fact needs a note: the composite-type satellites (a money field's
// currency, an address field's six subkeys) are payload-shape semantics of
// the declared type system, not target lexicon. The v1 pipeline derived them
// in its lowering; the v2 frontend IR (tir2.PageField) does not carry them
// yet (they land with the composite-type batch, S3a-4). Until then the form
// context joins them from the same lowering's backend IR — both halves of one
// v2 TIR produced by one Lower call, so there is no second source to drift.
// A composite field whose facts are missing fails the build (closed-set
// discipline), never renders a degraded control.

// FrontendAppContext is the context for app-scoped frontend overlays.
type FrontendAppContext struct {
	App tir2.App
	// Menus are the navigation entries, icon-resolved against the target's
	// icon vocabulary.
	Menus []MenuView
	// Routes are the resource routes, one per list page, in IR page order.
	Routes []FrontRouteView
	// LandingPath is where '/' redirects: the first list page's path.
	LandingPath string
}

// MenuView is one sidebar entry with its target-spelled icon.
type MenuView struct {
	Title string
	Path  string
	Icon  string
}

// FrontRouteView is one resource route set (list + whichever form pages the
// entity actually has) for the routes overlay.
//
// HasCreate / HasEdit are read off the entity's own pages in fe.Pages — the
// same carrier the pages are rendered from — so the overlay never emits a
// route (or a component import) for a page the IR does not lower. They are
// never re-derived from the action subset or the BIR: the page set is the
// single statement of which pages exist (RFC-0020 §5 — the crud page surface
// converges with the verb subset).
type FrontRouteView struct {
	Entity    string
	Path      string
	HasCreate bool
	HasEdit   bool
}

// FrontendAPIContext is the context for api-scoped overlays: one API client
// entry.
type FrontendAPIContext struct {
	tir2.API
	// WireList / WireDetail are the L4 sources the client's list and entity
	// reads consume (S3c): the composed paths and the query intents. Nil
	// when the wire carries no such source for the entity. The templates
	// take their paths from these — never from the API base alone — so the
	// client calls exactly the paths the wire contract composed.
	WireList   *wire.Source
	WireDetail *wire.Source
	// WireSubmit is the create/edit submit source; its path and method are
	// the wire's ruling.
	WireSubmit *wire.Source
	// WireListPathTS / WireDetailPathTS / WireSubmitPathTS spell those
	// paths as JS template expressions (the :id parameter becomes ${id});
	// the transport lexicon is target-side, the path facts are the wire's.
	WireListPathTS   string
	WireDetailPathTS string
	WireSubmitPathTS string

	// StatsFetch is the wire's stats summary source (S4-B) with the fetch
	// function name the client spells; nil when the entity declares no
	// metrics.
	StatsFetch *StatsFetchView
	// BreakdownFetches are the entity's breakdown region sources, in wire
	// order.
	BreakdownFetches []BreakdownFetchView
	// Actions are the api.ts faces of the entity's derived action
	// contracts that this target mounts (RFC-0020 §4.3, S5b-B B-5): one
	// caller per transition, command and export contract, in wire order.
	// The five rest_resource verbs have their own callers over the wire's
	// list/detail/submit sources and appear here only as row-gating facts.
	Actions []FrontActionView
}

// StatsFetchView is the api.ts face of the stats summary source.
type StatsFetchView struct {
	// Function is the exported fetch function name.
	Function string
	// Path is the wire-composed endpoint (with the /api transport prefix).
	Path string
}

// BreakdownFetchView is the api.ts face of one breakdown region source.
type BreakdownFetchView struct {
	Function string
	Path     string
	// Name is the declared breakdown name.
	Name string
}

// wireSourcesByEntity indexes the wire contract's per-view sources by the
// view's entity.
func wireSourcesByEntity(c *wire.Contract) map[string][]*wire.Source {
	out := map[string][]*wire.Source{}
	for i := range c.Views {
		v := &c.Views[i]
		for j := range v.Sources {
			out[v.Entity] = append(out[v.Entity], &v.Sources[j])
		}
	}
	return out
}

// findSource returns the named source for an entity, or nil.
func findSource(sources []*wire.Source, name string) *wire.Source {
	for _, s := range sources {
		if s.Name == name {
			return s
		}
	}
	return nil
}

// tsPath spells a wire path as a JS template expression: the :id path
// parameter becomes a ${id} interpolation.
func tsPath(path string) string {
	return strings.ReplaceAll(path, ":id", "${id}")
}

// FrontendPageContext is the context for page-scoped overlays: one rendered
// page. The v2 frontend IR has a create and an edit form page per entity with
// identical field sets; the form context is built once per entity from the
// create page (the v1 recipe), so one component file serves both routes.
type FrontendPageContext struct {
	// Kind is the page kind (list | form) — the overlay page_kind filter
	// matches against it.
	Kind string

	Entity string
	Label  string
	Path   string
	API    string

	// List facts.
	Search    string
	HasSearch bool
	Columns   []ListColumnView
	// Pager carries the declared request-envelope vocabulary for the list
	// request; nil when the page has no search/list envelope — every crud
	// list page has one.
	Pager *PagerView

	// Stats is the reporting region the wire composed for this list page
	// (S4-B), with the api.ts fetch function name; nil when the entity
	// declares no metrics. Breakdowns are the grouping regions in wire
	// order.
	Stats      *wire.StatsShape
	StatsFetch string
	Breakdowns []FrontBreakdownView

	// Form facts.
	Fields         []FormFieldView
	HasReference   bool
	InitBody       string
	SetupBody      string
	MountBody      string
	WidgetsBody    string
	// HasBlocks / Blocks are the form's PS-projected field groups. When the
	// form carries blocks the widgets render inside a collapse panel per
	// block and WidgetsBody is left empty; otherwise WidgetsBody carries the
	// flat widget list (the v1 recipe, crud_frontend.go:243-273).
	HasBlocks      bool
	Blocks         []FormBlockView
	ReadonlyFields []string
	Lifecycle      *FormLifecycleView
	Derives        []tir2.DeriveAction

	// Action facts (RFC-0020 S5b-B B-5). The UI's entries are the
	// contract's: RowUpdate / RowDelete state whether the entity's crud
	// contract still carries those verbs (a crud `actions:` subset that
	// drops one drops its link), CollectionActions are the entity's
	// Transitions are its transition contracts flattened to one entry per
	// case — the from state each button appears in — and
	// TransitionActions are the same contracts once each (the callers the
	// component imports: a transition with several cases contributes one
	// import and several candidates). RowOps reports whether any per-row
	// entry remains: the operations column exists only while something is
	// mounted in it.
	RowCreate bool
	RowUpdate bool
	RowDelete bool
	RowOps    bool
	// RowUpdateDisabled / RowDeleteDisabled are the row entries' client half
	// of the preconditions ring (RFC-0020 §6, S5b-B batch B-5b): the
	// expression that disables the link for a row the predicate rejects,
	// read off the row the entry addresses. Empty when the contract gates
	// nothing — the link then renders exactly as it did before this half
	// existed.
	RowUpdateDisabled string
	RowDeleteDisabled string
	CollectionActions []FrontActionView
	TransitionActions []FrontActionView
	Transitions       []FormTransitionView
	// RowCommands are the entity's commands the page mounts once per row
	// (S6a): the selection-bound ones a row can fill a payload for, so a
	// batch command can be invoked on one record as a one-element row set.
	// They ride the wire's collection-level route, never a route the page
	// assembled.
	RowCommands []FrontActionView
	// HasSelection reports whether any mounted collection entry reads a
	// row set (a command binding a `selection` source). The page then
	// renders a selection column: a batch entry with nothing to select is
	// a button that cannot be pressed.
	HasSelection bool
}

// MountCollection / MountRow are the action entry mount points a target
// declares (S6a, internal/render/v2/registry.go ActionMountPoints).
const (
	MountCollection = "collection"
	MountRow        = "row"
)

// FormTransitionView is one mountable transition entry: the action's name
// and its caller, plus the one case that makes the button appear. A
// transition with several legal from states contributes several entries —
// one per state — because filtering by the current state is a per-case
// fact, not a per-action one.
type FormTransitionView struct {
	From     string
	To       string
	Name     string
	Function string
	// Disabled is the expression that disables this candidate for the record
	// currently in the form — the action's projectable preconditions read off
	// `form`. "false" when the action gates nothing, so the candidate's shape
	// does not depend on whether a precondition exists.
	Disabled string
}

// ListColumnView is one list-page column. Emphasis is the PS-projected
// visual emphasis (primary|secondary|muted|status); the list template
// renders it as TDesign's `className: 'em-<emphasis>'`. Empty = default.
// CellExpr is the composed column's (ps:compose) pre-baked render expression
// — the IR's cell_expr, carried through verbatim so the template renders it
// as TDesign's `cell:` function exactly as v1's list.vue.jet does. Empty on
// every plain column.
type ListColumnView struct {
	Name     string
	Label    string
	Type     string
	Emphasis string
	CellExpr string
}

// FrontBreakdownView is one breakdown region a list page mounts, with the
// api.ts fetch function name the page calls.
type FrontBreakdownView struct {
	Shape *wire.BreakdownShape
	Fetch string
}

// statsFetchName spells the api.ts function that reads the entity's stats
// summary; breakdownFetchName does the same per breakdown region. The page
// context and the api context derive the same names, so the import and the
// call agree by construction.
func statsFetchName(entity string) string {
	return "fetch" + entity + "Stats"
}

func breakdownFetchName(entity, breakdown string) string {
	return "fetch" + entity + "Breakdown" + pascalIdentifier(breakdown)
}

// FormFieldView is one form field prepared for the widget fragments. The
// Selector is the IR's catalog binding; Scale/Currency/Unit are the composite
// facts joined from the backend half of the same v2 TIR (see the file note).
type FormFieldView struct {
	Name     string
	Label    string
	Type     string
	Required bool
	Readonly bool
	Values   []string
	Scale    *int
	Currency string
	Unit     string
	Selector *tir2.Selector
	// Keys are the flat payload keys the field occupies (the main key plus
	// satellites for composite types), used by the load assignment.
	Keys []string
	// OptionPageSize is the option-loader request cap for reference controls
	// (the target's pagination.max_size), so the loader and the backend's
	// declared envelope agree. Set on reference fields only.
	OptionPageSize int64
	// WireLookupPath is the lookup-catalog fetch path the wire contract
	// composed for the field's catalog entity (S3c L4). The selector overlay
	// takes its URL from here — the same path the api.ts client derives from
	// — never a re-derived base. Set on reference fields only; a reference
	// field whose catalog the wire composes no lookup source for fails the
	// build.
	WireLookupPath string
}

// FormLifecycleView is the state-machine slice a form page renders.
type FormLifecycleView struct {
	Field       string
	Transitions []tir2.TransitionRule
}

// FormBlockView is one form field-group section: the block's title and the
// rendered widget body of its fields, in block order. Mirrors v1's
// formBlockData (crud_frontend.go:22-26) so the form templates port over
// unchanged.
type FormBlockView struct {
	ID    string
	Title string
	Body  string
}

// buildFrontendAppContext builds the app-scoped context from the frontend IR.
func buildFrontendAppContext(r *Renderer, fe *tir2.Frontend) (*FrontendAppContext, error) {
	ctx := &FrontendAppContext{App: fe.App}
	for _, m := range fe.Menus {
		key := m.Icon
		if key == "" {
			// An unspecified icon is the entity icon (the v1 mapping).
			key = "entity"
		}
		icon, err := r.Registry.resolveFragment("icons", key, "overlays/registry.yaml")
		if err != nil {
			return nil, fmt.Errorf("menu %s: %w", m.Title, err)
		}
		ctx.Menus = append(ctx.Menus, MenuView{Title: m.Title, Path: m.Path, Icon: icon})
	}
	for _, p := range fe.Pages {
		if p.Kind != "list" {
			continue
		}
		// Whether this entity has a create form page and/or an edit form
		// page is read from the entity's own form pages in the same IR, so
		// the routes overlay emits exactly the routes the pages lowered. A
		// crud entity whose `actions:` subset drops update has no edit page,
		// and one that drops create has no create page; emitting the route
		// anyway would point at a page that does not exist.
		rv := FrontRouteView{Entity: p.Entity, Path: p.Path}
		for _, q := range fe.Pages {
			if q.Kind != "form" || q.Entity != p.Entity {
				continue
			}
			switch q.Mode {
			case "create":
				rv.HasCreate = true
			case "edit":
				rv.HasEdit = true
			}
		}
		ctx.Routes = append(ctx.Routes, rv)
	}
	if len(ctx.Routes) > 0 {
		ctx.LandingPath = ctx.Routes[0].Path
	}
	return ctx, nil
}

// buildFrontendAPIContexts builds one context per API client entry.
func buildFrontendAPIContexts(r *Renderer, fe *tir2.Frontend) ([]*FrontendAPIContext, error) {
	var byEntity map[string][]*wire.Source
	if r.Wire != nil {
		byEntity = wireSourcesByEntity(r.Wire)
	}
	actions := wireActionsByEntity(r.Wire)
	out := make([]*FrontendAPIContext, 0, len(fe.APIs))
	for i := range fe.APIs {
		ctx := &FrontendAPIContext{API: fe.APIs[i]}
		entityActions, err := frontEntityActions(ctx.Entity, actions)
		if err != nil {
			return nil, err
		}
		ctx.Actions = entityActions
		if byEntity != nil {
			sources := byEntity[ctx.Entity]
			ctx.WireList = findSource(sources, "list")
			ctx.WireDetail = findSource(sources, "detail")
			ctx.WireSubmit = findSource(sources, "submit")
			if ctx.WireList != nil {
				ctx.WireListPathTS = tsPath(ctx.WireList.Path)
			}
			if ctx.WireDetail != nil {
				ctx.WireDetailPathTS = tsPath(ctx.WireDetail.Path)
			}
			if ctx.WireSubmit != nil {
				ctx.WireSubmitPathTS = tsPath(ctx.WireSubmit.Path)
			}
			// The reporting sources (S4-B): the wire attached one stats
			// source and one per breakdown region to the host's list view.
			// The fetch names are derived the same way the backend's
			// controller methods were, so the client and the endpoint agree
			// by construction.
			if src := findSource(sources, "stats"); src != nil {
				ctx.StatsFetch = &StatsFetchView{Function: statsFetchName(ctx.Entity), Path: src.Path}
			}
			for _, s := range sources {
				name, ok := strings.CutPrefix(s.Name, "breakdown_")
				if !ok {
					continue
				}
				ctx.BreakdownFetches = append(ctx.BreakdownFetches, BreakdownFetchView{
					Function: breakdownFetchName(ctx.Entity, name),
					Path:     s.Path,
					Name:     name,
				})
			}
		}
		out = append(out, ctx)
	}
	return out, nil
}

// buildFrontendPageContexts builds one list context per list page and one
// form context per form-page entity, in IR order.
func buildFrontendPageContexts(r *Renderer, fe *tir2.Frontend, be *tir2.Backend) ([]*FrontendPageContext, error) {
	// The composite-fact join index: entity name -> field name -> field.
	entityFields := map[string]map[string]*tir2.Field{}
	for i := range be.Entities {
		ent := &be.Entities[i]
		fields := make(map[string]*tir2.Field, len(ent.Fields))
		for j := range ent.Fields {
			fields[ent.Fields[j].Name] = &ent.Fields[j]
		}
		entityFields[ent.Name] = fields
	}

	var out []*FrontendPageContext
	formSeen := map[string]bool{}
	// One form component per entity. The v2 form template is mode-agnostic —
	// it derives create-vs-edit from the route id at runtime — so a single
	// component serves both routes; it is seeded from one form page per
	// entity: the create page when the entity has one, else its first form
	// page in IR order. Every crud entity that exposes `create` lowers a
	// create page, so the common case is unchanged byte for byte; an entity
	// whose `actions:` subset drops create lowers only an edit page, and
	// seeding from that page is what keeps the component set converged with
	// the page set — otherwise the routes overlay emits a Form import with no
	// component file behind it (R24-A).
	formSource := map[string]*tir2.Page{}
	for i := range fe.Pages {
		p := &fe.Pages[i]
		if p.Kind != "form" {
			continue
		}
		prev, ok := formSource[p.Entity]
		if !ok || (prev.Mode != "create" && p.Mode == "create") {
			formSource[p.Entity] = p
		}
	}
	actions := wireActionsByEntity(r.Wire)
	for i := range fe.Pages {
		p := &fe.Pages[i]
		switch p.Kind {
		case "list":
			ctx, err := buildListPageContext(r, p, actions)
			if err != nil {
				return nil, fmt.Errorf("page %s: %w", p.Path, err)
			}
			out = append(out, ctx)
		case "form":
			// Only the entity's chosen form page seeds its component; the
			// other form page's field set is identical and its route is
			// registered by the routes overlay.
			if formSource[p.Entity] != p {
				continue
			}
			if formSeen[p.Entity] {
				continue
			}
			formSeen[p.Entity] = true
			ctx, err := buildFormPageContext(r, p, entityFields[p.Entity], actions)
			if err != nil {
				return nil, fmt.Errorf("page %s: %w", p.Path, err)
			}
			out = append(out, ctx)
		default:
			return nil, fmt.Errorf("page %s: kind %q is outside the known page kinds (list|form)", p.Path, p.Kind)
		}
	}
	return out, nil
}

func buildListPageContext(r *Renderer, p *tir2.Page, actions map[string][]wire.ActionShape) (*FrontendPageContext, error) {
	var err error
	ctx := &FrontendPageContext{
		Kind:   "list",
		Entity: p.Entity,
		Label:  p.Label,
		Path:   p.Path,
		API:    p.API,
		Search: p.Search,
	}
	// The row entries are the action contract's (S5b-B B-5): the edit and
	// delete links exist because the entity's crud subset still carries the
	// verb, and a subset that drops one drops its link with it. The verbs
	// are not re-derived from the page kind — the contract is the only
	// statement of which ones the API serves.
	shapes, ok := actions[p.Entity]
	if !ok {
		return nil, fmt.Errorf("entity %s has no action contracts in the wire contract; whether a row can be edited or deleted is the contract's fact", p.Entity)
	}
	ctx.RowCreate = hasKind(shapes, "create")
	ctx.RowUpdate = hasKind(shapes, "update")
	ctx.RowDelete = hasKind(shapes, "delete")
	ctx.RowOps = ctx.RowUpdate || ctx.RowDelete
	// The row entries' precondition half: a crud verb the contract gates
	// disables its link for the rows the predicate rejects.
	if ctx.RowUpdateDisabled, err = frontKindDisabled(p.Entity, shapes, "update"); err != nil {
		return nil, err
	}
	if ctx.RowDeleteDisabled, err = frontKindDisabled(p.Entity, shapes, "delete"); err != nil {
		return nil, err
	}
	// The create entry has no record in scope either — the button opens an
	// empty form — so a precondition on it cannot be read anywhere. It fails
	// here rather than compiling a guard over an identifier that does not
	// exist on the page.
	if err = rejectGatedKind(p.Entity, shapes, "create"); err != nil {
		return nil, err
	}
	// The collection-level entries (commands and exports). The derivation
	// runs for every target — the kind closed set is asserted there, and a
	// target that mounts nothing must still not be handed a kind it cannot
	// spell — but mounting is the target's own declaration: it is the one
	// that knows whether its list template has a header button row, and
	// only the mount point owes the vocabulary an entry needs (S6a).
	collection, err := frontActions(p.Entity, shapes)
	if err != nil {
		return nil, err
	}
	for _, a := range collection {
		switch a.Kind {
		case "command", "export":
			if !r.Registry.Mounts(MountCollection) {
				continue
			}
			if a.LabelKey != "" {
				text, err := r.Registry.resolveFragment("labels", a.LabelKey, "overlays/registry.yaml")
				if err != nil {
					return nil, fmt.Errorf("entity %s: %s action %s: %w", p.Entity, a.Kind, a.Name, err)
				}
				a.Label = text
			}
			if a.SelectionParam != "" {
				ctx.HasSelection = true
			}
			ctx.CollectionActions = append(ctx.CollectionActions, a)
		}
	}
	// The per-row command entries: mounted only where the target declares
	// a row mount point, for the commands a row can fill a payload for.
	if r.Registry.Mounts(MountRow) {
		ctx.RowCommands = frontRowCommands(collection)
		if len(ctx.RowCommands) != 0 {
			ctx.RowOps = true
		}
	}
	ctx.HasSearch = p.Search != ""
	// Type coverage: every column's declared type must be in the target's
	// language vocabulary (the frontend's coverage contract, mirroring the
	// backend's column check). A composed column's declared type is "compose"
	// — the PS column kind, not a BIR scalar — so the vocabulary carries a
	// `compose` entry; its value is the string the cell function renders.
	for _, c := range p.Columns {
		if _, err := r.Target.TypeOf(c.Type); err != nil {
			return nil, fmt.Errorf("column %s: %w", c.Name, err)
		}
		ctx.Columns = append(ctx.Columns, ListColumnView{Name: c.Name, Label: c.Label, Type: c.Type, Emphasis: c.Emphasis, CellExpr: c.CellExpr})
	}
	// The list request's envelope is the target's declared pagination
	// vocabulary (the frontend IR carries no caps of its own; the declared
	// caps live on the endpoint, whose defaults agree because both targets
	// declare them). A list page without declared keys is a build failure —
	// the request would silently fall back to framework defaults nobody
	// chose.
	if r.Target.Pagination.SizeKey == "" {
		return nil, fmt.Errorf("target %s declares no pagination.size_key, but the list page renders", r.Target.Name)
	}
	if r.Target.Pagination.DefaultSize == 0 || r.Target.Pagination.MaxSize == 0 {
		return nil, fmt.Errorf("target %s declares incomplete pagination caps, but the list page renders", r.Target.Name)
	}
	ctx.Pager = &PagerView{
		SizeKey:     r.Target.Pagination.SizeKey,
		DefaultSize: r.Target.Pagination.DefaultSize,
		MaxSize:     r.Target.Pagination.MaxSize,
		PageKey:     r.Target.Pagination.PageKey,
	}
	// The reporting regions (S4-B): the wire composed them onto this page's
	// view; the page mounts exactly what the contract declares, and the
	// client reads the response through the declared json paths — never by
	// re-deriving key names.
	if r.Wire != nil {
		view := wireViewByID(r.Wire, p.Path)
		if view != nil {
			if view.Stats != nil {
				ctx.Stats = view.Stats
				ctx.StatsFetch = statsFetchName(p.Entity)
			}
			for _, bd := range view.Breakdowns {
				ctx.Breakdowns = append(ctx.Breakdowns, FrontBreakdownView{
					Shape: bd,
					Fetch: breakdownFetchName(p.Entity, bd.Name),
				})
			}
		}
	}
	return ctx, nil
}

// wireViewByID finds the wire view whose ViewID is the page path.
func wireViewByID(c *wire.Contract, viewID string) *wire.ViewShape {
	for i := range c.Views {
		if c.Views[i].ViewID == viewID {
			return &c.Views[i]
		}
	}
	return nil
}

// wireLookupPaths indexes the wire view of one form page's lookup sources by
// the catalog entity they read: the wire composes one lookup per catalog
// entity (the first reference field that names it) and names its response
// shape <Entity>ListResponse, so the response is the join key. The paths are
// the wire's composition — the selector overlay reads them, never a
// re-derived base.
func wireLookupPaths(c *wire.Contract, viewID string) map[string]string {
	out := map[string]string{}
	for i := range c.Views {
		v := &c.Views[i]
		if v.ViewID != viewID {
			continue
		}
		for _, s := range v.Sources {
			if strings.HasPrefix(s.Name, "lookup_") {
				out[strings.TrimSuffix(s.Response, "ListResponse")] = s.Path
			}
		}
	}
	return out
}

func buildFormPageContext(r *Renderer, p *tir2.Page, fields map[string]*tir2.Field, actions map[string][]wire.ActionShape) (*FrontendPageContext, error) {
	ctx := &FrontendPageContext{
		Derives: append([]tir2.DeriveAction(nil), p.Derives...),
		Kind:    "form",
		Entity:  p.Entity,
		Label:   p.Label,
		Path:    p.Path,
		API:     p.API,
	}

	// Reveal fields are rendered inline by their owning reference widget, so
	// they are excluded from the standalone widget list (the v1 recipe).
	revealSet := map[string]bool{}
	for _, f := range p.Fields {
		if f.Selector != nil && f.Selector.RevealField != "" {
			revealSet[f.Selector.RevealField] = true
		}
	}

	// The lookup paths the wire composed for this page's reference fields.
	// Nil wire contributes an empty index — every reference field then
	// fails below, which is what keeps the render honest about its inputs.
	var lookups map[string]string
	if r.Wire != nil {
		lookups = wireLookupPaths(r.Wire, p.Path)
	}

	for _, f := range p.Fields {
		// Type coverage: the form field's declared type must be in the
		// target's language vocabulary and in every widget fragment table —
		// a type the target cannot spell or control fails the build here.
		if _, err := r.Target.TypeOf(f.Type); err != nil {
			return nil, fmt.Errorf("field %s: %w", f.Name, err)
		}
		for _, kind := range []string{"widgets", "field_init", "field_setup", "field_mount"} {
			if _, err := r.Registry.resolveFragment(kind, f.Type, "overlays/registry.yaml"); err != nil {
				return nil, fmt.Errorf("field %s: %w", f.Name, err)
			}
		}
		fv := FormFieldView{
			Name:     f.Name,
			Label:    f.Label,
			Type:     f.Type,
			Required: f.Required,
			Readonly: f.Readonly,
			Values:   f.Values,
			Selector: f.Selector,
			Keys:     formPayloadKeys(f.Type, f.Name),
		}
		// The composite-fact join: money/decimal/quantity spell precision and
		// suffix from the declared facts, which the frontend IR does not
		// carry yet — joined from the backend half of the same TIR. A
		// composite type without its facts is a build failure: a silently
		// unprecisioned amount is wrong in a way nothing downstream checks.
		switch f.Type {
		case "decimal", "money", "quantity":
			bf, ok := fields[f.Name]
			if !ok || bf.Type != f.Type {
				return nil, fmt.Errorf("field %s: composite type %s has no backend field facts to join", f.Name, f.Type)
			}
			if bf.Scale == nil {
				return nil, fmt.Errorf("field %s: composite type %s has no declared scale", f.Name, f.Type)
			}
			fv.Scale = bf.Scale
			if f.Type == "money" {
				if bf.Currency == "" {
					return nil, fmt.Errorf("field %s: money field has no declared currency", f.Name)
				}
				fv.Currency = bf.Currency
			}
			if f.Type == "quantity" {
				if bf.Unit == "" {
					return nil, fmt.Errorf("field %s: quantity field has no declared unit", f.Name)
				}
				fv.Unit = bf.Unit
			}
		}
		if f.Type == "reference" {
			ctx.HasReference = true
			if r.Target.Pagination.MaxSize == 0 {
				return nil, fmt.Errorf("target %s declares no pagination.max_size, but the reference field %s loads options", r.Target.Name, f.Name)
			}
			fv.OptionPageSize = r.Target.Pagination.MaxSize
			if f.Selector == nil {
				return nil, fmt.Errorf("field %s: reference field declares no selector; the option loader has no catalog to read", f.Name)
			}
			// The selector's URL is the wire's lookup path — the same path
			// the api.ts client reads from the contract and the cross-check
			// verified a backend route serves. A reference field whose
			// catalog the wire composed no lookup source for fails the
			// build: a silently mis-prefixed fetch is wrong in a way
			// nothing downstream checks.
			path, ok := lookups[f.Selector.Entity]
			if !ok {
				return nil, fmt.Errorf("field %s: reference selector reads catalog %q which the wire contract composes no lookup source for", f.Name, f.Selector.Entity)
			}
			fv.WireLookupPath = path
		}
		if f.Readonly {
			ctx.ReadonlyFields = append(ctx.ReadonlyFields, f.Name)
		}
		ctx.Fields = append(ctx.Fields, fv)
	}

	var err error
	// Init/Setup/Mount operate on all fields (reveal fields need their
	// v-model initialized and their owner's option loader set up — v1 rule).
	widgetFields := make([]FormFieldView, 0, len(ctx.Fields))
	for _, f := range ctx.Fields {
		if !revealSet[f.Name] {
			widgetFields = append(widgetFields, f)
		}
	}
	if ctx.InitBody, err = composeFrontendFieldKind(r, "field_init", ctx.Fields, ""); err != nil {
		return nil, err
	}
	if ctx.SetupBody, err = composeFrontendFieldKind(r, "field_setup", ctx.Fields, ""); err != nil {
		return nil, err
	}
	if ctx.MountBody, err = composeFrontendFieldKind(r, "field_mount", ctx.Fields, "\n"); err != nil {
		return nil, err
	}
	// The block projection (ps:blocks): when the PS declared field groups,
	// each block renders its own widget body inside a collapse panel and the
	// flat widget list is NOT emitted — the v1 recipe, mirrored here. A
	// reveal field is owned by its reference widget, so it is skipped inside
	// a block too, exactly as it is skipped from the flat list above.
	if len(p.Blocks) > 0 {
		byName := make(map[string]FormFieldView, len(ctx.Fields))
		for _, f := range ctx.Fields {
			byName[f.Name] = f
		}
		for _, block := range p.Blocks {
			blockFields := make([]FormFieldView, 0, len(block.Fields))
			for _, name := range block.Fields {
				f, ok := byName[name]
				if !ok || revealSet[f.Name] {
					continue
				}
				blockFields = append(blockFields, f)
			}
			body, err := composeFrontendFieldKind(r, "widgets", blockFields, "\n")
			if err != nil {
				return nil, err
			}
			title := block.Title
			if title == "" {
				title = block.ID
			}
			ctx.Blocks = append(ctx.Blocks, FormBlockView{ID: block.ID, Title: title, Body: body})
		}
		ctx.HasBlocks = len(ctx.Blocks) > 0
	} else {
		if ctx.WidgetsBody, err = composeFrontendFieldKind(r, "widgets", widgetFields, "\n"); err != nil {
			return nil, err
		}
	}

	if p.Lifecycle != nil {
		ctx.Lifecycle = &FormLifecycleView{
			Field:       p.Lifecycle.Field,
			Transitions: append([]tir2.TransitionRule(nil), p.Lifecycle.Transitions...),
		}
		// The transition candidates are the wire's cases, not the page's
		// own copy of the topology (S5b-B B-5): the from set each button
		// appears in is the case_allowed ring's projectable half, and the
		// wire is the only place it is stated once for both halves of the
		// product. A lifecycle the action face knows no transition for is
		// a divergence between two derivations of one fact — it fails here
		// rather than rendering a form with no way to advance the state.
		shapes := actions[p.Entity]
		built, err := frontActions(p.Entity, shapes)
		if err != nil {
			return nil, err
		}
		for _, a := range built {
			if a.Kind != "transition" {
				continue
			}
			ctx.TransitionActions = append(ctx.TransitionActions, a)
			// The candidate's disabled fact is the action's projectable
			// preconditions read off the form's record: the same predicate
			// the server's preconditions ring enforces as a 422. The client
			// narrows — the server still decides.
			disabled, err := frontDisabledExpr(p.Entity, a, func(field string) string { return "form." + field })
			if err != nil {
				return nil, err
			}
			if disabled == "" {
				disabled = "false"
			}
			for _, cs := range a.Cases {
				ctx.Transitions = append(ctx.Transitions, FormTransitionView{
					From: cs.From, To: cs.To, Name: a.Name, Function: a.Function,
					Disabled: disabled,
				})
			}
		}
		if len(ctx.Transitions) == 0 {
			return nil, fmt.Errorf("entity %s: form page declares the lifecycle state field %q but the wire contract composes no transition action for it; the button's from set has no source", p.Entity, p.Lifecycle.Field)
		}
	}
	return ctx, nil
}

// composeFrontendFieldKind renders one fragment kind per field and joins the
// pieces. An unregistered type fails the build (checked again here so the
// composition path cannot bypass the preflight).
func composeFrontendFieldKind(r *Renderer, kind string, fields []FormFieldView, sep string) (string, error) {
	var parts []string
	for _, f := range fields {
		rel, err := r.Registry.resolveFragment(kind, f.Type, "overlays/registry.yaml")
		if err != nil {
			return "", fmt.Errorf("field %s: %w", f.Name, err)
		}
		frag, err := r.execFragment(rel, f)
		if err != nil {
			return "", fmt.Errorf("%s.%s: %w", kind, f.Type, err)
		}
		if frag == "" {
			continue
		}
		parts = append(parts, frag)
	}
	return strings.Join(parts, sep), nil
}

// formPayloadKeys returns the flat form keys a declared type occupies in the
// frontend payload: the main key plus satellites (money/quantity) or the six
// address subkeys. Simple types occupy their own key.
//
// This mirrors the v1 lowering's compositeKeys (the RFC-0015 payload shape):
// the v2 frontend IR does not carry the keys yet, so the render context
// derives them until the composite batch lifts the facts into tir2 (S3a-4).
func formPayloadKeys(declaredType, name string) []string {
	switch declaredType {
	case "money":
		return []string{name, name + "_currency"}
	case "quantity":
		return []string{name, name + "_unit"}
	case "address":
		return []string{
			name + "_line1", name + "_line2", name + "_city",
			name + "_region", name + "_country", name + "_postal_code",
		}
	default:
		return []string{name}
	}
}
