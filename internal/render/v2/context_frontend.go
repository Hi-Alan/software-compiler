package v2

import (
	"fmt"
	"path"
	"reflect"
	"sort"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/projection/wire"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// This file builds the frontend render contexts from the v2 Target IR
// (S3b vue batch). Like context.go it is generic: it reads the IR and the
// target's declared data, and it names no target and no language.
//
// One fact needs a note: the composite-type satellites (a money field's
// currency, an address field's six subkeys) are payload-shape semantics of
// the declared type system, not target lexicon. The v1 pipeline derived them
// in its lowering; the v2 frontend IR (tir.PageField) does not carry them
// yet (they land with the composite-type batch, S3a-4). Until then the form
// context joins them from the same lowering's backend IR — both halves of one
// v2 TIR produced by one Lower call, so there is no second source to drift.
// A composite field whose facts are missing fails the build (closed-set
// discipline), never renders a degraded control.

// FrontendAppContext is the context for app-scoped frontend overlays.
type FrontendAppContext struct {
	App tir.App
	// Menus are the navigation entries, icon-resolved against the target's
	// icon vocabulary.
	Menus []MenuView
	// Routes are the application's routes, ONE PER PAGE of the frontend IR in
	// IR page order. The path is the page's own declared path — no route is
	// assembled by appending a suffix to a sibling page's path — so a page
	// declared at any path (a wizard step, a read-only detail, a second form)
	// reaches the router without a template knowing its shape.
	Routes []FrontRouteView
	// Imports are the component identifiers the route table imports, one per
	// distinct component, in first-use order. Two pages served by one
	// component contribute one entry — a router that imported it twice would
	// declare the identifier twice (a TypeScript error).
	Imports []string
	// LandingPath is where '/' redirects: the first list page's path.
	LandingPath string
	// I18N is the i18n structure (S6b-B). Nil when no `locales:` is
	// declared; the bootstrap overlay is optional and renders nothing then.
	I18N *tir.I18N
}

// MenuView is one sidebar entry with its target-spelled icon.
type MenuView struct {
	Title string
	Path  string
	Icon  string
}

// FrontRouteView is one route: one page of the IR, at its own path, mounting
// the component the target's `paths` table names for a page of that kind.
//
// The pairing is per PAGE, not per entity. Before this, the router carried one
// entry per LIST page and a template expanded the create and edit routes out of
// it by string concatenation, so the two facts the entry recorded (which form
// pages exist) were booleans: a third form page was inexpressible and silently
// got no route. Now the entry IS the page, which is why an additional page
// needs no template change.
//
// Kind is carried for the landing-path choice (a redirect must land on a list)
// and for the caller's own reasoning; Component is what the import and the
// route read.
type FrontRouteView struct {
	Path      string
	Component string
	Kind      string
	Entity    string
}

// pageSlotContext is the page-fact surface a target's `paths` slot may read.
//
// It is deliberately the same four field NAMES the page-scoped write path
// carries (FrontendPageContext: Kind, Entity, Path, Stem) because both sides
// must resolve one path for one page: the identifier the router imports and
// the file the writer writes are the same fact, and a target that names a page
// file from the page rather than from the entity would otherwise get an import
// pointing at a file nothing writes.
type pageSlotContext struct {
	Kind   string
	Entity string
	Path   string
	Stem   string
}

// frontendPageComponent spells the component identifier the target's `paths`
// table names for a page.
//
// The slot name is the page kind — the same convention the page overlays use
// (overlays/registry.yaml's page_kind) — and the identifier is that path's base
// name without its extension. Reading it here rather than spelling
// `<Entity>List` / `<Entity>Form` in this package keeps the import and the
// emitted file one fact: a target that renames its page files renames both
// sides, and a page kind with no declared slot fails the build instead of
// producing an import for a file nothing writes.
//
// The stem is the page's share of the name when the entity has more than one
// page of this kind (see pageStems). A target whose slot never reads Stem is
// unaffected — the field is there to be read, not required.
func frontendPageComponent(t *Target, p *tir.Page, stem string) (string, error) {
	// The closed set of page kinds, checked here because this is where a kind
	// is turned into a slot: a kind with no slot has no component, and the
	// page would be emitted against a file the router names from nothing.
	switch p.Kind {
	case "list", "form":
	default:
		return "", fmt.Errorf("kind %q is outside the known page kinds (list|form)", p.Kind)
	}
	rel, err := t.Slot(p.Kind, pageSlotContext{Kind: p.Kind, Entity: p.Entity, Path: p.Path, Stem: stem})
	if err != nil {
		return "", err
	}
	base := path.Base(rel)
	component := strings.TrimSuffix(base, path.Ext(base))
	if component == "" {
		return "", fmt.Errorf("target %s declares the %s page path %q, which names no component", t.Name, p.Kind, rel)
	}
	return component, nil
}

// pageStems assigns each page the stem its target's `paths` slot may append to
// the entity name, so that pages of one entity can have distinct component
// files.
//
// The rule has three halves, and the first half is what keeps every artifact
// emitted before this existed byte-identical:
//
//   - The entity's FIRST form page owns the entity's own file: its stem is "".
//     Every later form page that renders the same content joins it (same stem,
//     one file) — which is the create/edit pair, whose components read
//     create-vs-edit off the route at runtime.
//   - A form page that renders something else — a different field set, a
//     different block arrangement, a different relation — cannot share that
//     file, so it gets a stem of its own, derived from its own route
//     (pagePathStem). Two such pages that would still collide keep the
//     collision check in buildFrontendPageContexts: the build fails and names
//     both paths rather than letting one page be written over the other.
//   - A page the presentation layer appended is its own page: it gets its own
//     file even when it renders exactly the default one (Page.AdditionalPage).
//     Equality is the wrong question for it, because the claim that makes a
//     shared file legal — "these are one screen" — is a claim about how the
//     page came to exist. The create/edit pair IS one screen (the same form
//     reading create-vs-edit off the route), while an author-declared page is
//     a second screen that happens to look the same today; folding it into the
//     default file would make a later edit to one silently change the other,
//     and would leave the route the author declared pointing at a file named
//     after a page they did not declare.
//
// List pages keep their stem "" — a list page names its own file per entity
// and this batch adds no second list page — so the list half of both frontends
// is untouched.
func pageStems(fe *tir.Frontend) []string {
	stems := make([]string, len(fe.Pages))
	// seeds is, per entity, the pages that already own a component file. Only
	// pages the pattern generated are recorded: an appended page is never a
	// seed, so it cannot make a later page adopt its stem.
	seeds := map[string][]int{}
	for i := range fe.Pages {
		p := &fe.Pages[i]
		if p.Kind != "form" {
			continue
		}
		// An appended page is named after its own route, unconditionally. It
		// is not compared against the seeds and is not added to them: the
		// marker answers "who declared this page", and a declared page never
		// yields to — nor stands in for — a generated one.
		if p.AdditionalPage {
			stems[i] = pagePathStem(p.Path)
			continue
		}
		joined := false
		for _, seed := range seeds[p.Entity] {
			if samePageRendering(fe.Pages[seed], *p) {
				stems[i] = stems[seed]
				joined = true
				break
			}
		}
		if joined {
			continue
		}
		seeds[p.Entity] = append(seeds[p.Entity], i)
		if len(seeds[p.Entity]) > 1 {
			stems[i] = pagePathStem(p.Path)
		}
	}
	return stems
}

// pagePathStem turns a page's own route into the token a target appends to the
// entity name to name that page's component file.
//
// It is a mechanical projection, not a naming policy: the page's last literal
// path segment, with every run of non-alphanumerics acting as a word boundary.
// `/customers/import` gives "Import", `/customers/:id/address-edit` gives
// "AddressEdit". A page whose path has no literal segment (`/customers/:id`)
// falls back to the last segment with its `:param` marker dropped.
//
// The route is the only fact that distinguishes two pages of one entity, so it
// is the only input. Nothing here knows where the pattern puts a create or an
// edit page: deriving the token from "the list path plus /create" would re-state
// a convention this repo has already removed from the templates once.
func pagePathStem(routePath string) string {
	segments := strings.Split(strings.Trim(routePath, "/"), "/")
	literal, all := "", ""
	for _, seg := range segments {
		token := identifierToken(seg)
		if token == "" {
			continue
		}
		all = token
		if !strings.HasPrefix(seg, ":") {
			literal = token
		}
	}
	if literal != "" {
		return literal
	}
	return all
}

// identifierToken reduces one path segment to a Go/TS-safe filename token:
// letters and digits kept, every other run acting as a word boundary, and each
// word capitalised. A segment with nothing usable left is "".
func identifierToken(segment string) string {
	var b strings.Builder
	upper := true
	for _, r := range segment {
		isLower := r >= 'a' && r <= 'z'
		isUpper := r >= 'A' && r <= 'Z'
		isDigit := r >= '0' && r <= '9'
		switch {
		case isLower && upper:
			b.WriteRune(r - ('a' - 'A'))
			upper = false
		case isLower || isUpper || isDigit:
			b.WriteRune(r)
			upper = false
		default:
			upper = true
		}
	}
	return b.String()
}

// FrontendAPIContext is the context for api-scoped overlays: one API client
// entry.
type FrontendAPIContext struct {
	tir.API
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
	// RelatedFetchs are the independent sources each related-list reads, one per
	// declared relation (S6a batch 3). They are keyed by relation for the same
	// reason the page context keys its own map by region id: the fetch name is
	// derived from the relation, so two regions listing one relation share one
	// caller.
	RelatedFetchs []RelatedFetchView
	// Actions are the api.ts faces of the entity's derived action
	// contracts that this target mounts (RFC-0020 §4.3, S5b-B B-5): one
	// caller per transition, command, export and search contract, in wire
	// order. The five rest_resource verbs have their own callers over the
	// wire's list/detail/submit sources and appear here only as row-gating
	// facts.
	Actions []FrontActionView
	// SearchActions is the search-pattern subset of Actions, in wire
	// order: one caller per search verb the entity's wire carries. It is
	// a subset rather than a second derivation — the same faces — so a
	// target that mounts only the search surface (the cap shell) reads the
	// same facts the generic action loop does.
	SearchActions []FrontActionView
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

// RelatedFetchView is the api.ts face of one related-list's independent source
// (S6a batch 3). Path is the wire's composition — the target entity's own list
// base — so the client calls exactly the endpoint the wire cross-checked
// against the backend's routes.
type RelatedFetchView struct {
	Function string
	Path     string
	// Relation is the host's collection edge this source reads.
	Relation string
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

// wireSourceAtTransport returns a copy of the wire source with the target's
// transport prefix applied to its path. The wire contract stays prefix-free;
// only the rendered client reads the transport URL.
func wireSourceAtTransport(src *wire.Source, transport func(string) string) *wire.Source {
	if src == nil || transport == nil {
		return src
	}
	out := *src
	out.Path = transport(src.Path)
	return &out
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
	// LabelKey is the page's derived key (<viewID>.label). Empty when the
	// application declares no locales; the templates then keep the literal.
	LabelKey string
	Path     string
	API      string
	// Stem is this page's share of its component FILE name, for the target
	// whose `paths` slot names a page rather than an entity (see pageStems).
	// It matches the stem the app context used for this page's import — the
	// router and the writer must name one file — and it is "" for every page
	// that owns its entity's file, which is every page in the tree until an
	// entity has a second, differently-shaped form page.
	Stem string
	// CreatePath is the destination of the list page's "new" entry, empty when
	// the page has none. It is set only when BOTH facts hold — the action
	// contract serves create (RowCreate) and the IR lowers a create form page
	// — because either one alone would mount a button that cannot work: no
	// page means nothing to navigate to, no verb means a form whose submit
	// route does not exist. The destination is the create page's own path:
	// appending "/create" to this page's path would re-state a naming
	// convention the page set already decided, and be wrong the moment the
	// create page sits elsewhere.
	CreatePath string
	// EditPath is the destination of the list page's "edit" entry, empty when
	// the page has none. It folds BOTH facts into one value for the same
	// reason CreatePath does — the action contract serves update (RowUpdate)
	// and the IR lowers at least one edit form page — because a link gated on
	// only one of them would navigate nowhere or mount a control the API
	// cannot serve. When the entity has several edit pages the entry takes the
	// FIRST one (see buildFrontendPageContexts): one list, one edit entry. The
	// destination is that page's own path, with its member parameter waiting
	// for the row's id: appending "/edit" to this page's path would re-state a
	// naming convention the page set already decided, and point at nothing the
	// moment the edit page sits elsewhere.
	EditPath string
	// I18N reports that the application declares locales, so the templates
	// route their text through t(key) instead of embedding the source text.
	I18N bool

	// List facts.
	Search    string
	HasSearch bool
	// SearchAction is the wire's search_list caller for this entity, nil
	// when the wire serves no search route. The list page's read aims at
	// the search path when it exists: the search endpoint IS a list read
	// (same envelope, same response shape), so the page keeps one request
	// builder and only changes the caller it hands it to.
	SearchAction *FrontActionView
	Columns      []ListColumnView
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

	// Filters and Related are the two region kinds S6a batch 3 added. Both are
	// keyed by the region id the layout declared, because the page renders them
	// inside PageFrame's region slot — which addresses regions by id, not by
	// order. An id-keyed map rather than a list for the same reason: the slot
	// asks "what does region X show", and a list would make that a search whose
	// answer depends on declaration order.
	Filters map[string]*wire.FilterShape
	Related map[string]*wire.RelatedShape
	// FilterShapes is Filters as an ordered list, for the script half's
	// emission. Same shapes, same source — see FilterShapeList.
	FilterShapes FilterShapeList
	// FilterQueryKey is the transport parameter the bar's values ride under,
	// taken from the wire contract's own filter shape. Empty when the page has
	// no bar. It is a field, not a method — see FilterQueryKeyValue for why
	// that distinction is load-bearing rather than stylistic.
	FilterQueryKey FilterQueryKeyValue
	// RelatedFetch names the api.ts function each related-list calls, keyed by
	// region id. It is split from Related because the page IMPORTS one function
	// per region and Jet cannot compute a name — the import list and the call
	// site must read the same string, so both read this map.
	RelatedFetch map[string]string
	// RelatedFetchNames is RelatedFetch's values as an ordered list, which is
	// what the import statement ranges over. A map cannot be ranged over in an
	// import list and produce a stable file: text/template sorts map keys, but
	// relying on that to keep an emitted artifact byte-stable puts a property of
	// the template engine into a golden. Sorted by region id here instead, so the
	// order is stated rather than inherited.
	RelatedFetchNames []string
	// RelatedRows is Related as the ordered, template-shaped list the script
	// half emits bindings for and the template half addresses by region id.
	RelatedRows []RelatedRowView

	// Layout is the page's declared region geometry (S6a batch 2). Nil on every
	// page whose PS declares none, which is every page in the tree until a
	// fixture does — and nil is the branch the template needs, because an absent
	// layout means the page renders the way it always has while a layout means it
	// renders through PageFrame.
	Layout *LayoutView

	// Form facts.
	Fields       []FormFieldView
	HasReference bool
	InitBody     string
	SetupBody    string
	MountBody    string
	WidgetsBody  string
	// HasBlocks / Blocks are the form's PS-projected field groups. When the
	// form carries blocks the widgets render inside a collapse panel per
	// block and WidgetsBody is left empty; otherwise WidgetsBody carries the
	// flat widget list (the v1 recipe, crud_frontend.go:243-273).
	HasBlocks      bool
	Blocks         []FormBlockView
	ReadonlyFields []string
	Lifecycle      *FormLifecycleView
	Derives        []tir.DeriveAction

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
	// row set (a command binding a `selection` source) — or a
	// master-selection relation reads the selection. The page then renders a
	// selection column: a batch entry with nothing to select is a button that
	// cannot be pressed.
	HasSelection bool
	// SelectionMode is the selection column's TDesign type: "multiple" when a
	// selection-bound collection entry mounts, "single" when only
	// master-selection reads the selection. Empty when the page selects
	// nothing; the template then emits no column.
	SelectionMode string
	// The four lists below are the page's pure-presentation relations
	// (spec/11 §2.3), split by Kind. The split is a build-time one because Jet
	// can range a field but not a method, and a single list the template
	// switched on would carry four dead branches on every page.
	//
	// HasListInteractions reports that any of them is non-empty — the gate for
	// importing the shared helpers at all. A page with no relations imports
	// nothing new, which keeps every existing artifact byte-identical.
	HasListInteractions bool
	FilterLinkages      []ListInteractionView
	BadgeCounts         []ListInteractionView
	MasterSelections    []ListInteractionView
	SelectionActions    []ListInteractionView
	// SelectionGate reports that the selection-action conditions have an entry
	// to gate: a selection-bound collection action is mounted, which is also
	// what gives the page its multiple selection column. A page whose target
	// mounts no batch entry has nothing for the gate to enable, and emitting
	// the gate there would reference a selection ref the page does not own.
	SelectionGate bool
	// UsesSelectedRows reports that something on the page reads the selection
	// as rows — the master-selection strip or the batch summary. It gates the
	// helper import so a page that declares neither imports nothing extra.
	UsesSelectedRows bool
	// SelectionLabelField is the column the batch selection summary reads its
	// names from: the first selection-action's target. Empty when the page
	// declares no selection-action relation.
	SelectionLabelField string
	// UsesComputed reports whether the emitted script imports Vue's
	// `computed`, which the breakdown tables and the selection guard need.
	// It is computed here rather than tested in the template because Jet has no
	// `or` over four fields that would read clearly.
	UsesComputed bool

	// Relations are the page's cross-slot relations (S6a). Each carries a guard
	// expression over the reactive `form` and the effect to apply when it holds.
	// Empty on every page whose PS declares none, which is every page in the
	// tree until a fixture does.
	Relations []FormRelationView
	// ConfirmRelations are the relations whose effect is `confirm`, and
	// ControlRelations the ones that set control-state flags. They are split out
	// because a `confirm` changes the submit handler while every other effect
	// changes a control's state, and folding the two into one template branch
	// would make the form template carry a branch that is dead on almost every
	// page.
	//
	// They are FIELDS rather than methods because the templates range over them,
	// and Jet cannot range over a method value — a `range` over a func is a
	// runtime error in the generated template, not a compile error here, which
	// is exactly the failure mode a build-time split avoids.
	ConfirmRelations []FormRelationView
	ControlRelations []FormRelationView
}

// splitRelations fills the two template-facing views from Relations.
//
// A relation with no guard is EXCLUDED from both. That is not a filter for
// tidiness: a guardless relation is one whose condition has no closed-set form,
// so there is nothing for the browser to evaluate, and emitting `if ()` for it
// produces a TypeScript file that does not compile — a green T0 IR check over a
// broken T1 artifact. Such a relation still appears in Relations and in the
// emitted IR; it simply contributes no client behaviour, which is exactly what
// its ServerOnly fact means.
//
// A relation with a guard but no flag-setting effect appears in neither list, so
// a template iterating ControlRelations cannot emit a block that sets nothing.
func (c *FrontendPageContext) splitRelations() {
	for _, r := range c.Relations {
		if r.Guard == "" {
			continue
		}
		if r.IsConfirm {
			c.ConfirmRelations = append(c.ConfirmRelations, r)
		}
		if len(r.Effects) > 0 {
			c.ControlRelations = append(c.ControlRelations, r)
		}
	}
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
	Name  string
	Label string
	// LabelKey is the derived column key (<viewID>.columns.<col>.label).
	// Empty when the application declares no locales.
	LabelKey string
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

// FilterShapeList is the template-facing flat list of a page's filter-bar
// shapes. It exists beside the id-keyed Filters map because Jet cannot range
// over a map: the script half needs an ordered list to emit (so the emitted
// source is byte-stable rather than dependent on Go's map order) while the
// template half looks a shape up by region id. Both read the SAME shapes — this
// is one list plus one index over it, not two derivations.
type FilterShapeList []*wire.FilterShape

// FilterQueryKey is the transport parameter the page's filter values ride under.
//
// It is a FIELD rather than a method for a reason that is not stylistic: Jet
// renders a method VALUE as its address. The first draft declared this as
// `func (c *FrontendPageContext) FilterQueryKey() string`, and the emitted page
// carried the literal `params.0x102be0540 = active` — a green compile (nothing
// here type-checks the emitted TypeScript) and a filter bar that sends to a
// property named after a pointer. A field is the only shape a template can read
// a string out of.
type FilterQueryKeyValue = string

// RelatedRowView is one related-list region as the template consumes it: the
// region's id, the identifier suffix its bindings are named after, and the
// declared row key set.
//
// Suffix comes from the region ID, not the relation name, and that is not a
// stylistic choice: two regions may list the SAME relation (the wire composes one
// source for it), and naming both sets of bindings after the relation would emit
// two `rel_<x>_rows` declarations — a duplicate identifier, which is a TypeScript
// error rather than a compile-time one here. The region id is unique per view
// (the layout pass refuses a duplicate with PRES-001), so it is the one name that
// cannot collide. Non-identifier characters are folded to `_` because the
// bindings are identifiers and a declared id may contain a hyphen.
type RelatedRowView struct {
	BlockID string
	// Suffix is the JS identifier fragment for this region's bindings.
	Suffix string
	// SuffixPascal is the same fragment in PascalCase, for the loader function.
	SuffixPascal string
	// Fetch is the api.ts function the loader calls.
	Fetch string
	// Columns is the contract's column list, carried verbatim.
	Columns []wire.RelatedColumn
}

// relatedSuffix folds a region id into a JS identifier fragment.
//
// The fold is lossy on purpose in one direction only: two DIFFERENT ids that fold
// to the same suffix would still collide, and that is caught here rather than
// emitted — an id is the page author's, and two ids differing only in characters
// this drops is a declaration whose emitted page cannot compile.
func relatedSuffix(id string) (string, error) {
	out := make([]rune, 0, len(id))
	for i, r := range id {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			out = append(out, r)
		default:
			if i == 0 {
				// A leading digit is not a legal identifier start.
				out = append(out, '_')
			}
			out = append(out, '_')
		}
	}
	if len(out) == 0 {
		return "", fmt.Errorf("related-list region id %q has no characters usable in an identifier", id)
	}
	return string(out), nil
}

// The stats / breakdown / related fetch names are the target's naming
// recipes (naming.stats_fetch / breakdown_fetch / related_fetch). The page
// context and the api context resolve the same recipes, so the import and
// the call agree by construction.

// FormFieldView is one form field prepared for the widget fragments. The
// Selector is the IR's catalog binding; Scale/Currency/Unit are the composite
// facts joined from the backend half of the same v2 TIR (see the file note).
type FormFieldView struct {
	Name  string
	Label string
	// LabelKey is the entity-level derived key (<Entity>.fields.<f>.label);
	// form fields deliberately reuse the entity key rather than introducing a
	// view-level copy (RFC-0007 §11.1). Empty when no locales are declared.
	LabelKey string
	// ValueOptions are the enum options with their per-value keys
	// (<Entity>.fields.<f>.values.<v>). Empty for a non-enum field.
	ValueOptions []I18NValueOption
	Type         string
	Required     bool
	Readonly     bool
	Values       []string
	Scale        *int
	Currency     string
	Unit         string
	Selector     *tir.Selector
	// Keys are the flat payload keys the field occupies (the main key plus
	// satellites for composite types), used by the load assignment.
	Keys []string
	// OptionPageSize is the option-loader request size for reference controls
	// (the target's pagination.options_size) — a separate fact from the list
	// caps. Set on reference fields only; a target that renders a reference
	// field without declaring it fails the build.
	OptionPageSize int64
	// WireLookupPath is the lookup-catalog fetch path the wire contract
	// composed for the field's catalog entity (S3c L4). The selector overlay
	// takes its URL from here — the same path the api.ts client derives from
	// — never a re-derived base. Set on reference fields only; a reference
	// field whose catalog the wire composes no lookup source for fails the
	// build.
	WireLookupPath string
}

// I18NValueOption is one enum option. The key is present only when the
// application declares locales; when it is empty the template keeps the
// literal token, which is exactly the source text too (D6).
type I18NValueOption struct {
	Value    string
	Label    string
	LabelKey string
}

// FormLifecycleView is the state-machine slice a form page renders.
type FormLifecycleView struct {
	Field       string
	Transitions []tir.TransitionRule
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
func buildFrontendAppContext(r *Renderer, fe *tir.Frontend) (*FrontendAppContext, error) {
	ctx := &FrontendAppContext{App: fe.App, I18N: fe.I18N}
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
	// routeOwner maps a path to the page that claimed it, so a duplicate is
	// named rather than silently overwritten; imported dedupes the component
	// list without depending on a map's iteration order.
	routeOwner := map[string]string{}
	imported := map[string]bool{}
	stems := pageStems(fe)
	for i := range fe.Pages {
		p := &fe.Pages[i]
		component, err := frontendPageComponent(r.Target, p, stems[i])
		if err != nil {
			return nil, fmt.Errorf("page %s: %w", p.Path, err)
		}
		// One route per path is what a router can hold. Two pages declaring the
		// same path would leave the router's behaviour to whichever entry the
		// array happens to reach last, so it is refused here rather than
		// emitted: the emitted file would be a working router with a page
		// nobody can navigate to.
		if owner, taken := routeOwner[p.Path]; taken {
			return nil, fmt.Errorf(
				"pages %s and %s both declare the route path %q; one path is one route, and emitting both would leave the second silently unreachable",
				owner, pageLabel(p), p.Path)
		}
		routeOwner[p.Path] = pageLabel(p)
		ctx.Routes = append(ctx.Routes, FrontRouteView{
			Path:      p.Path,
			Component: component,
			Kind:      p.Kind,
			Entity:    p.Entity,
		})
		if !imported[component] {
			imported[component] = true
			ctx.Imports = append(ctx.Imports, component)
		}
	}
	// The landing page is the first LIST page, not the first route: the routes
	// array now interleaves pages of every kind, and booting an application on
	// a form would be a route table that is right and a first impression that
	// is wrong.
	for _, rt := range ctx.Routes {
		if rt.Kind == "list" {
			ctx.LandingPath = rt.Path
			break
		}
	}
	return ctx, nil
}

// pageLabel names a page in diagnostics: its entity and kind are what a reader
// has to go on, since a page has no identity field of its own.
func pageLabel(p *tir.Page) string {
	return fmt.Sprintf("%s %s page", p.Entity, p.Kind)
}

// buildFrontendAPIContexts builds one context per API client entry.
func buildFrontendAPIContexts(r *Renderer, fe *tir.Frontend) ([]*FrontendAPIContext, error) {
	var byEntity map[string][]*wire.Source
	if r.Wire != nil {
		byEntity = wireSourcesByEntity(r.Wire)
	}
	actions := wireActionsByEntity(r.Wire)
	out := make([]*FrontendAPIContext, 0, len(fe.APIs))
	for i := range fe.APIs {
		ctx := &FrontendAPIContext{API: fe.APIs[i]}
		entityActions, err := frontEntityActions(ctx.Entity, actions, r.Registry, r.Target.TransportURL)
		if err != nil {
			return nil, err
		}
		ctx.Actions = entityActions
		ctx.SearchActions = frontSearchActions(entityActions)
		if byEntity != nil {
			sources := byEntity[ctx.Entity]
			transport := func(path string) string { return r.Target.TransportURL(path) }
			ctx.WireList = wireSourceAtTransport(findSource(sources, "list"), transport)
			ctx.WireDetail = wireSourceAtTransport(findSource(sources, "detail"), transport)
			ctx.WireSubmit = wireSourceAtTransport(findSource(sources, "submit"), transport)
			if ctx.WireList != nil {
				ctx.WireListPathTS = SpellJSPath(ctx.WireList.Route, ctx.WireList.Path)
			}
			if ctx.WireDetail != nil {
				ctx.WireDetailPathTS = SpellJSPath(ctx.WireDetail.Route, ctx.WireDetail.Path)
			}
			if ctx.WireSubmit != nil {
				ctx.WireSubmitPathTS = SpellJSPath(ctx.WireSubmit.Route, ctx.WireSubmit.Path)
			}
			// The reporting sources (S4-B): the wire attached one stats
			// source and one per breakdown region to the host's list view.
			// The fetch names are derived the same way the backend's
			// controller methods were, so the client and the endpoint agree
			// by construction.
			if src := findSource(sources, "stats"); src != nil {
				fn, err := r.Target.StatsFetchName(ctx.Entity)
				if err != nil {
					return nil, fmt.Errorf("entity %s: %w", ctx.Entity, err)
				}
				ctx.StatsFetch = &StatsFetchView{Function: fn, Path: transport(src.Path)}
			}
			for _, s := range sources {
				name, ok := strings.CutPrefix(s.Name, "breakdown_")
				if !ok {
					continue
				}
				fn, err := r.Target.BreakdownFetchName(ctx.Entity, pascalIdentifier(name))
				if err != nil {
					return nil, fmt.Errorf("entity %s: %w", ctx.Entity, err)
				}
				ctx.BreakdownFetches = append(ctx.BreakdownFetches, BreakdownFetchView{
					Function: fn,
					Path:     transport(s.Path),
					Name:     name,
				})
			}
			// The related-list sources (S6a batch 3). Deduplicated by relation
			// because two regions listing one relation compose ONE source
			// (wire's relatedSourceName), and emitting the same api.ts function
			// twice would be a duplicate export.
			seenRelations := map[string]bool{}
			for _, s := range sources {
				rel, ok := strings.CutPrefix(s.Name, "related_")
				if !ok || seenRelations[rel] {
					continue
				}
				seenRelations[rel] = true
				fn, err := r.Target.RelatedFetchName(ctx.Entity, pascalIdentifier(rel))
				if err != nil {
					return nil, fmt.Errorf("entity %s: %w", ctx.Entity, err)
				}
				ctx.RelatedFetchs = append(ctx.RelatedFetchs, RelatedFetchView{
					Function: fn,
					Path:     transport(s.Path),
					Relation: rel,
				})
			}
		}
		out = append(out, ctx)
	}
	return out, nil
}

// buildFrontendPageContexts builds one context per rendered page, in IR order.
//
// The unit is the COMPONENT the page resolves to, not the entity and not the
// page. A page's component is the target's `paths` slot for its kind, so two
// pages of one entity resolve to the same file; that is legal exactly when the
// two pages render the same thing, which the seed pass below checks rather than
// assumes. Two pages that differ in more than their route (or their create/edit
// intent, which the mode-agnostic form component reads off the route at
// runtime) cannot share a file: the second would be emitted over the first and
// the build would still return 0, which is the failure this check exists to
// turn into a build error.
//
// A page gets a component FILE of its own when the target's `paths` slot reads
// the page's stem (see pageStems): the create/edit pair keeps one file because
// the two render the same thing, and a page that renders something else lands
// in a file of its own instead of being written over its sibling. The equality
// check below is still what decides whether two pages may share a file — it
// now also covers the case where two distinct stems happen to coincide.
func buildFrontendPageContexts(r *Renderer, fe *tir.Frontend, be *tir.Backend) ([]*FrontendPageContext, error) {
	// The composite-fact join index: entity name -> field name -> field.
	entityFields := map[string]map[string]*tir.Field{}
	for i := range be.Entities {
		ent := &be.Entities[i]
		fields := make(map[string]*tir.Field, len(ent.Fields))
		for j := range ent.Fields {
			fields[ent.Fields[j].Name] = &ent.Fields[j]
		}
		entityFields[ent.Name] = fields
	}

	// componentSeed is the page whose content the shared component carries.
	// The create page seeds it when the entity has one — that keeps every
	// artifact emitted before this batch byte-identical (R24-A) — otherwise the
	// first page in IR order does. Whichever seeds it, the other pages must
	// render the same content: sharing a file is a claim about equality, and a
	// claim this pass verifies instead of assuming.
	componentSeed := map[string]*tir.Page{}
	stems := pageStems(fe)
	for i := range fe.Pages {
		p := &fe.Pages[i]
		component, err := frontendPageComponent(r.Target, p, stems[i])
		if err != nil {
			return nil, fmt.Errorf("page %s: %w", p.Path, err)
		}
		seed, ok := componentSeed[component]
		if !ok {
			componentSeed[component] = p
			continue
		}
		if !samePageRendering(*seed, *p) {
			return nil, fmt.Errorf(
				"pages %s and %s are both served by component %q, but they render different content; one would be emitted over the other, so give the second page its own component path or share the field set",
				seed.Path, p.Path, component)
		}
		if seed.Mode != "create" && p.Mode == "create" {
			componentSeed[component] = p
		}
	}

	// createPath is the entity's create form page, which the list page's "new"
	// entry navigates to. It is read from the same page set the routes read, so
	// the button and the route cannot disagree about where creating a record
	// happens.
	createPath := map[string]string{}
	for i := range fe.Pages {
		p := &fe.Pages[i]
		if p.Kind != "form" || p.Mode != "create" {
			continue
		}
		if _, ok := createPath[p.Entity]; !ok {
			createPath[p.Entity] = p.Path
		}
	}

	// editPath is the entity's edit form page, which the list page's "edit"
	// entry navigates to. An entity may now have MORE than one mode=edit page:
	// a PS view that declares its own `path` is a page of its own ("edit this
	// record's address"), and the page mechanism would be pointless if the
	// only mode it accepted were create.
	//
	// The list still carries exactly ONE edit entry — a second button is not
	// this batch's to add — so the entry takes the entity's FIRST mode=edit
	// page in IR order. That page is the pattern's own edit page: the declared
	// pages are appended after the pattern's (presentation.projectPagesV2), so
	// a declaration can never move the list's entry, and the link keeps
	// reading as the default edit screen.
	//
	// The later edit pages are not dropped. Each one is a page in its own
	// right: buildFrontendAppContext emits one route per page, and a page
	// whose content differs from its sibling gets a component file of its own
	// (pageStems). They are reachable by URL; what they do not get is a second
	// entry in the list, which is a fact about the LIST page, not about them.
	//
	// The earlier code refused the second page outright. That was written when
	// an entity had one edit page and a second one existed only by accident;
	// it is not a rule about the edit mode, and it made the declaration
	// impossible.
	editPath := map[string]string{}
	for i := range fe.Pages {
		p := &fe.Pages[i]
		if p.Kind != "form" || p.Mode != "edit" {
			continue
		}
		if _, ok := editPath[p.Entity]; ok {
			continue
		}
		editPath[p.Entity] = p.Path
	}

	actions := wireActionsByEntity(r.Wire)
	var out []*FrontendPageContext
	for i := range fe.Pages {
		p := &fe.Pages[i]
		component, err := frontendPageComponent(r.Target, p, stems[i])
		if err != nil {
			return nil, fmt.Errorf("page %s: %w", p.Path, err)
		}
		if componentSeed[component] != p {
			continue
		}
		switch p.Kind {
		case "list":
			ctx, err := buildListPageContext(r, p, actions, be, createPath[p.Entity], editPath[p.Entity])
			if err != nil {
				return nil, fmt.Errorf("page %s: %w", p.Path, err)
			}
			ctx.Stem = stems[i]
			out = append(out, ctx)
		case "form":
			ctx, err := buildFormPageContext(r, p, entityFields[p.Entity], actions)
			if err != nil {
				return nil, fmt.Errorf("page %s: %w", p.Path, err)
			}
			ctx.Stem = stems[i]
			out = append(out, ctx)
		}
	}
	return out, nil
}

// samePageRendering reports whether two pages render the same component
// content: everything but the route they are mounted at and the create/edit
// intent. Both exceptions are facts the rendered page reads at runtime — the
// form component derives create-vs-edit from the route id
// (`const isEdit = computed(() => !!id.value)`) — so two pages that differ only
// in Path and Mode are one component, and any other difference is not.
//
// The AdditionalPage marker is cleared for the same reason the route is: it
// answers "who declared this page", not "what does it render", so it states
// nothing about the component's content. It is pageStems that reads the marker
// before ever asking this question — which is what keeps an appended page out
// of a shared file while leaving the comparison itself about content.
func samePageRendering(a, b tir.Page) bool {
	a.Path, b.Path = "", ""
	a.Mode, b.Mode = "", ""
	a.AdditionalPage, b.AdditionalPage = false, false
	return reflect.DeepEqual(a, b)
}

func buildListPageContext(r *Renderer, p *tir.Page, actions map[string][]wire.ActionShape, be *tir.Backend, createPath, editPath string) (*FrontendPageContext, error) {
	var err error
	ctx := &FrontendPageContext{
		Kind:     "list",
		Entity:   p.Entity,
		Label:    p.Label,
		LabelKey: pageViewID(p.Path) + ".label",
		Path:     p.Path,
		API:      p.API,
		Search:   p.Search,
		I18N:     r.I18N != nil,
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
	if ctx.RowUpdateDisabled, err = frontKindDisabled(r.Target, p.Entity, shapes, "update", "row"); err != nil {
		return nil, err
	}
	if ctx.RowDeleteDisabled, err = frontKindDisabled(r.Target, p.Entity, shapes, "delete", "row"); err != nil {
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
	collection, err := frontActions(p.Entity, shapes, r.Registry, r.Target.TransportURL)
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
				ctx.SelectionMode = "multiple"
			}
			ctx.CollectionActions = append(ctx.CollectionActions, a)
		}
	}
	// The search read: the list page calls it when the wire serves one.
	// It is not a mount decision — the caller exists in the API client
	// whenever the verb is in the wire — but where the page reads from is.
	for i := range collection {
		if collection[i].Kind == "search_list" {
			v := collection[i]
			ctx.SearchAction = &v
			break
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
	// The "new" entry: the contract must serve create and a create page must
	// exist to navigate to (see FrontendPageContext.CreatePath). Emitted only
	// when both hold, which is why the template needs no gate of its own.
	if ctx.RowCreate && createPath != "" {
		ctx.CreatePath = createPath
	}
	// The "edit" entry folds the same two facts (see
	// FrontendPageContext.EditPath): the contract must serve update and an
	// edit page must exist to navigate to. The templates gate on this one
	// field rather than on RowUpdate, so a contract that serves update but
	// lowers no edit page cannot mount a link to a route no page claims.
	if ctx.RowUpdate && editPath != "" {
		ctx.EditPath = editPath
	}
	// Type coverage: every column's declared type must be in the target's
	// language vocabulary (the frontend's coverage contract, mirroring the
	// backend's column check). A composed column's declared type is "compose"
	// — the PS column kind, not a BIR scalar — so the vocabulary carries a
	// `compose` entry; its value is the string the cell function renders.
	for _, c := range p.Columns {
		if _, err := r.Target.TypeOf(c.Type); err != nil {
			return nil, fmt.Errorf("column %s: %w", c.Name, err)
		}
		view := ListColumnView{Name: c.Name, Label: c.Label, Type: c.Type, Emphasis: c.Emphasis, CellExpr: c.CellExpr}
		if r.I18N != nil {
			view.LabelKey = pageViewID(p.Path) + ".columns." + c.Name + ".label"
		}
		ctx.Columns = append(ctx.Columns, view)
	}
	// The list request's envelope: the transport keys (size_key / page_key)
	// are the target's declared vocabulary; the caps are the endpoint's DP L3
	// projection — a declared CapIR cap wins, an undeclared one falls back to
	// the crud baseline 20/100 in DeriveRequests. Resolving through
	// buildPager, the same resolver the backend context uses, is what keeps
	// the two halves of one request from disagreeing about the page size.
	// There is no target-level fallback: a page whose entity has no projected
	// pagination has no caps to render and fails the build.
	var ep *tir.Endpoint
	if be != nil {
		ep = endpointFor(be, p.Entity)
	}
	if ep == nil || ep.Pagination == nil {
		return nil, fmt.Errorf("list page %s (entity %s): backend IR declares no paginated endpoint, so the pager has no DP-derived caps", p.Path, p.Entity)
	}
	pager, _, err := buildPager(r.Target, ep)
	if err != nil {
		return nil, err
	}
	ctx.Pager = pager
	// The declared page geometry (S6a batch 2) is read from the IR, not from
	// the wire: a layout ARRANGES the page's regions and does not declare them,
	// so its source is the PS declaration the Expand validated. Building the view
	// here — rather than in the template — is also where a region kind this
	// target cannot draw fails the build.
	ctx.Layout, err = buildLayoutView(p.Entity, p.Layout)
	if err != nil {
		return nil, err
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
				fn, err := r.Target.StatsFetchName(p.Entity)
				if err != nil {
					return nil, fmt.Errorf("page %s: %w", p.Path, err)
				}
				ctx.StatsFetch = fn
			}
			for _, bd := range view.Breakdowns {
				fn, err := r.Target.BreakdownFetchName(p.Entity, pascalIdentifier(bd.Name))
				if err != nil {
					return nil, fmt.Errorf("page %s: %w", p.Path, err)
				}
				ctx.Breakdowns = append(ctx.Breakdowns, FrontBreakdownView{
					Shape: bd,
					Fetch: fn,
				})
			}
			// The two batch-3 regions (S6a). The shapes are the wire's, carried
			// verbatim and keyed by region id; the page's region slot looks them
			// up by the id PageFrame hands it, which is how a region whose
			// declaration the wire REFUSED (PRES-032 / PRES-058 left no shape)
			// renders as an empty region rather than as a stale one.
			//
			// A page whose layout declares no region of these kinds allocates no
			// map at all, so the template's `{{ if .Filters }}` branch is not
			// merely empty — it does not exist in the emitted file.
			if len(view.Filters) > 0 {
				ctx.Filters = make(map[string]*wire.FilterShape, len(view.Filters))
				for _, f := range view.Filters {
					ctx.Filters[f.BlockID] = f
					ctx.FilterShapes = append(ctx.FilterShapes, f)
				}
				// One query key for the page: every bar sends to the same `list`
				// source (filterShape refuses any other), so the first shape's key
				// IS the page's key. Stated as an agreement rather than derived,
				// because a second bar disagreeing here would emit one `params.<k>`
				// assignment whose key silently wins.
				ctx.FilterQueryKey = view.Filters[0].QueryKey
				for _, f := range view.Filters[1:] {
					if f.QueryKey != ctx.FilterQueryKey {
						return nil, fmt.Errorf(
							"page %s: filter-bars %q and %q send their values under different query keys (%q and %q); one list read has one filter parameter, and the page emits a single assignment",
							p.Path, view.Filters[0].BlockID, f.BlockID, ctx.FilterQueryKey, f.QueryKey)
					}
				}
			}
			if len(view.Related) > 0 {
				ctx.Related = make(map[string]*wire.RelatedShape, len(view.Related))
				ctx.RelatedFetch = make(map[string]string, len(view.Related))
				ids := make([]string, 0, len(view.Related))
				for _, rel := range view.Related {
					ctx.Related[rel.BlockID] = rel
					fn, err := r.Target.RelatedFetchName(p.Entity, pascalIdentifier(rel.Relation))
					if err != nil {
						return nil, fmt.Errorf("page %s: %w", p.Path, err)
					}
					ctx.RelatedFetch[rel.BlockID] = fn
					ids = append(ids, rel.BlockID)
				}
				sort.Strings(ids)
				// Two regions naming one relation share one fetch function
				// (both read the same rows), so the import list must carry it
				// once — a duplicate import in the emitted file is a TypeScript
				// error, which is why this dedups rather than trusting the
				// declarations to differ.
				seenFetch := map[string]bool{}
				suffixOwner := map[string]string{}
				for _, id := range ids {
					fn := ctx.RelatedFetch[id]
					if !seenFetch[fn] {
						seenFetch[fn] = true
						ctx.RelatedFetchNames = append(ctx.RelatedFetchNames, fn)
					}
					suffix, err := relatedSuffix(id)
					if err != nil {
						return nil, fmt.Errorf("page %s: %w", p.Path, err)
					}
					if owner, taken := suffixOwner[suffix]; taken {
						// Two region ids that fold to one identifier would emit
						// two declarations of the same binding. Refused here
						// rather than emitted: the emitted page's failure would
						// be a TypeScript duplicate-identifier error, which no
						// gate in this tree checks for.
						return nil, fmt.Errorf(
							"page %s: related-list region ids %q and %q both name the identifier fragment %q, so their emitted bindings would collide; give one of them a distinct id",
							p.Path, owner, id, suffix)
					}
					suffixOwner[suffix] = id
					ctx.RelatedRows = append(ctx.RelatedRows, RelatedRowView{
						BlockID:      id,
						Suffix:       suffix,
						SuffixPascal: pascalIdentifier(suffix),
						Fetch:        fn,
						Columns:      ctx.Related[id].Columns,
					})
				}
			}
			// The pure-presentation face (spec/11 §2.3): the wire validated it
			// against the query face, and the renderer compiles each condition
			// through the same predicate compiler a form relation uses. The
			// compiled guards are what the template evaluates — no operator is
			// parsed in the browser.
			if len(view.Interactions) > 0 {
				if err := ctx.applyInteractions(view.Interactions); err != nil {
					return nil, err
				}
			}
		}
	}
	ctx.UsesComputed = len(ctx.Breakdowns) > 0 || len(ctx.MasterSelections) > 0 || ctx.SelectionGate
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

func buildFormPageContext(r *Renderer, p *tir.Page, fields map[string]*tir.Field, actions map[string][]wire.ActionShape) (*FrontendPageContext, error) {
	ctx := &FrontendPageContext{
		Derives:  append([]tir.DeriveAction(nil), p.Derives...),
		Kind:     "form",
		Entity:   p.Entity,
		Label:    p.Label,
		LabelKey: pageViewID(p.Path) + ".label",
		Path:     p.Path,
		API:      p.API,
		I18N:     r.I18N != nil,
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
			Keys:     bir.FieldColumns(bir.Field{Name: f.Name, Type: f.Type}),
		}
		if r.I18N != nil {
			fv.LabelKey = fieldLabelKey(p.Entity, f.Name)
		}
		// ValueOptions is populated whether or not i18n is active: the enum
		// widget renders its options from it, and an empty list would drop
		// every option from an application that declares no locales.
		for _, value := range f.Values {
			opt := I18NValueOption{Value: value, Label: value}
			if r.I18N != nil {
				opt.LabelKey = enumValueKey(p.Entity, f.Name, value)
			}
			fv.ValueOptions = append(fv.ValueOptions, opt)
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
			if r.Target.Pagination.OptionsSize <= 0 {
				return nil, fmt.Errorf("target %s declares no pagination.options_size, but the reference field %s loads options", r.Target.Name, f.Name)
			}
			fv.OptionPageSize = r.Target.Pagination.OptionsSize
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
			fv.WireLookupPath = r.Target.TransportURL(path)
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
			Transitions: append([]tir.TransitionRule(nil), p.Lifecycle.Transitions...),
		}
		// The transition candidates are the wire's cases, not the page's
		// own copy of the topology (S5b-B B-5): the from set each button
		// appears in is the case_allowed ring's projectable half, and the
		// wire is the only place it is stated once for both halves of the
		// product. A lifecycle the action face knows no transition for is
		// a divergence between two derivations of one fact — it fails here
		// rather than rendering a form with no way to advance the state.
		shapes := actions[p.Entity]
		built, err := frontActions(p.Entity, shapes, r.Registry, r.Target.TransportURL)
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
			disabled, err := frontDisabledExpr(r.Target, p.Entity, a, "form")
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

	// The cross-slot relations (S6a). Their guard expressions read the same
	// reactive `form` the transitions do, and they compile through the same
	// closed operator set — see context_relation.go for why the polarity is the
	// opposite of a transition's `disabled`.
	ctx.Relations, err = buildFormRelations(p, func(field string) string { return "form." + field })
	if err != nil {
		return nil, err
	}
	ctx.splitRelations()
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

