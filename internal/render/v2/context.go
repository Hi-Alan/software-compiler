package v2

import (
	"fmt"
	"sort"

	"github.com/Alan/SoftwareCompiler/internal/projection/wire"
	"github.com/Alan/SoftwareCompiler/internal/routepath"
	"github.com/Alan/SoftwareCompiler/internal/tir"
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
	App tir.App
	// Transport is this target's HTTP mount vocabulary (from target.yaml).
	Transport TransportView
	// I18N is the i18n structure (S6b-B). Nil when no `locales:` is
	// declared; the config overlay is optional and renders nothing then.
	I18N *tir.I18N
	// Routes are the resource routes, in endpoint order.
	Routes []RouteView
	// SearchRoutes are the search endpoints' explicit routes. They cannot use
	// apiResource: their verbs are not the five resource actions, and their
	// path is the CapIR search path.
	SearchRoutes []SearchRouteView
	// HasPermissions reports whether any endpoint carries an object/action
	// policy — the marker that drives the current-subject contract.
	HasPermissions bool
	// HasAuthSubject reports whether any endpoint carries an enforced
	// subject context: an object/action policy or a non-shared partition.
	// It is the subject-contract trigger for targets that extend the
	// contract with the tenant accessor (the partition enforcement needs
	// tenantId() even where no role policy exists).
	HasAuthSubject bool
	// ReportingRoutes are the reporting hosts' route groups (S4-B): one
	// stats endpoint and one route per breakdown region, in backend
	// reporting order.
	ReportingRoutes []ReportingRouteView
	// ExportRoutes are the export projections' collection-level routes
	// (S5-B): GET {list path}/export, registered before the apiResource
	// block so the parameterized resource routes cannot shadow them.
	ExportRoutes []ExportRouteView
	// Services are the declared services' binding facts (S5-B): the
	// ServiceProvider spells one bind per entry.
	Services []ServiceView
	// Actions are the derived action contracts' L4 faces (RFC-0020 §4.3,
	// S5b-B B-4) — the unified action endpoint consumes them to emit one
	// controller that runs the six-ring gate and wires command effects into
	// the S5 Declared Service inside one transaction. Nil/empty when the
	// application declares no actions (the overlay is optional and renders
	// nothing in that case).
	Actions []wire.ActionShape
	// ActionGates are the six-ring gate's runtime registry entries (RFC-0020
	// §11, S5b-B batch 6): one per derived contract, carrying the wire face
	// (route, bindings, effects) plus the predicate facts the rings evaluate
	// — the granted roles, the input contract, the transition cases with
	// their edge guards, the preconditions and the conjoined guards. The
	// unified action endpoint and the resource controller's transition
	// method both render from this one table, so an action cannot be gated
	// differently depending on which route reached it.
	ActionGates []ActionGateView
	// ActionGateRings are the canonical six-ring rows (RFC-0020 §11), derived
	// from SixRingSpec so the generated GATE table has one authority. They
	// are populated whether or not the application declares any action.
	ActionGateRings []ActionGateRingView
}

// TransportView is the HTTP transport facts app-scoped overlays spell.
type TransportView struct {
	APIMount string
}

// RouteView is one resource route for the routes overlay.
type RouteView struct {
	HasDerive bool
	Path      string
	// Route is the semantic shape Path spells. It is here so a target's
	// templates can spell their own member punctuation from the carrier;
	// Path remains the serialized spelling for templates that read it.
	Route         routepath.RoutePath
	Controller    string
	Parameter     string
	Only          []string
	HasTransition bool
}

// SearchRouteView is the explicit route table for a search endpoint.
//
// Its Path is the CapIR endpoint path (`/<resource>/search`), never a
// re-derivation: the search pattern owns that spelling and the target only
// spells the sub-paths of the saved-view surface around it.
type SearchRouteView struct {
	Path       string
	Controller string
	Entries    []SearchRouteEntry
}

// SearchRouteEntry is one REST route of the search surface.
type SearchRouteEntry struct {
	HTTP string
	// Path is the full route path below the transport prefix. A view-addressed
	// entry carries Param (the saved-view id follows Path) and, for `run`,
	// Suffix after that id. The templates spell the parameter the way their
	// router does (`{viewId}` vs `:viewId`).
	Path   string
	Param  bool
	Suffix string
	Method string
}

// SavedViewsView is the companion-table fact set of a resource's saved-view
// surface. A saved view is user data (name + filter + sort + visibility)
// scoped to the authenticated subject; it is not a column of the host entity,
// so the table is derived here rather than declared by the input schema.
//
// HostKey is the host table's surrogate key column. It orders the collection
// the saved views belong to; it is not a foreign key, because a saved view
// addresses the whole collection, not one row.
type SavedViewsView struct {
	Table   string
	HostKey string
}

// EntityContext is the context for entity-scoped overlays: one entity with
// its endpoint and lifecycle, plus every derived view the templates spell.
type EntityContext struct {
	DeriveBody string
	Derives    []DeriveView
	App        tir.App
	Entity     tir.Entity
	Endpoint   *tir.Endpoint
	// ActionVerbs is every action the entity's endpoints declare, in endpoint
	// order. A resource with a second (search) endpoint renders both action
	// sets in the one controller, because the resource owns one controller.
	ActionVerbs []string
	// SearchRoutes is the entity's search endpoint route table (nil when the
	// entity declares no search verb).
	SearchRoutes []SearchRouteView
	// SavedViews is the companion table the saved-view verbs persist to; nil
	// when the entity declares no saved-view verb. The host entity schema does
	// not declare this table (a saved view is user data, not a business
	// column), so the renderer carries it as a derived fact instead of
	// inventing a migration the input never asked for.
	SavedViews *SavedViewsView
	// Transition is the entity's state machine, nil when it has none.
	Transition *tir.Transition

	// Timestamp / Index anchor the migration file name (deterministic).
	Timestamp string
	Index     string

	// I18N is the locale carrier, nil when the application declares none.
	// Templates use its presence to decide whether an author-written message
	// is emitted as a key resolved at run time or as frozen source text.
	I18N *tir.I18N

	Model      ModelView
	Controller ControllerView
	// Pager carries the pagination vocabulary for the list method; nil when
	// the endpoint has no list action.
	Pager *PagerView

	// ColumnsBody is the composed migration column fragment block.
	ColumnsBody string
	Rounding    string
	// MethodsBody is the composed controller method fragment block.
	MethodsBody string
	// StoreRules / UpdateRules are the composed form-request rule sets.
	StoreRules  []FieldRuleView
	UpdateRules []FieldRuleView

	// WireListKeys / WireGetKeys are the entity's response key sets in the
	// L4 wire contract's order, joined to the physical ReadKeys (S3c).
	// Templates read the response key set from here — the wire is the only
	// statement of what the response carries; the entity shape supplies
	// only the physical column facts a wire key resolves to.
	WireListKeys []tir.ReadKey
	WireGetKeys  []tir.ReadKey

	// Reporting is the entity's reporting capability resolved against the
	// target's storage vocabulary (S4-B); nil when the entity declares no
	// metrics.
	Reporting *ReportingView

	// Export is the entity's export projection (S5-B); nil when the entity
	// declares none.
	Export *ExportView
}

// wireReadShapes indexes the wire contract's read shapes by entity.
func wireReadShapes(c *wire.Contract) map[string]*wire.ReadShape {
	out := make(map[string]*wire.ReadShape, len(c.ReadShapes))
	for i := range c.ReadShapes {
		out[c.ReadShapes[i].Entity] = &c.ReadShapes[i]
	}
	return out
}

// joinWireKeys joins a wire key list against the entity's physical ReadKeys
// (matched by name). The wire owns membership and order; the entity shape
// owns what each key physically is. A wire key with no physical fact is a
// pipeline bug — the two halves were derived from one DP.
func joinWireKeys(entity string, wireKeys []string, physical []tir.ReadKey) ([]tir.ReadKey, error) {
	byName := make(map[string]tir.ReadKey, len(physical))
	for _, k := range physical {
		byName[k.Name] = k
	}
	out := make([]tir.ReadKey, 0, len(wireKeys))
	for _, name := range wireKeys {
		k, ok := byName[name]
		if !ok {
			return nil, fmt.Errorf("entity %s: wire key %q has no physical fact on the entity shape", entity, name)
		}
		out = append(out, k)
	}
	return out, nil
}

// ModelView is the model-side derived view of an entity.
type ModelView struct {
	Name string
	// Fillable is the model's writable column list, in field order.
	Fillable []string
	Defaults []DefaultView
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

	Permissions    *tir.PermissionPolicy
	HasPermissions bool

	// Partition is the endpoint's multi-company partition policy (nil =
	// none). The shared-definition form carries no per-record enforcement
	// and counts as absent.
	Partition    *tir.PartitionPolicy
	HasPartition bool
	// HasAuthSubject = HasPermissions || HasPartition: the endpoints whose
	// templates need the injected subject.
	HasAuthSubject bool
	// HasReadScope reports whether the read path narrows the query through
	// the subject (a role policy or a partition). It is narrower than
	// HasAuthSubject: a saved-view surface needs the subject for its
	// companion table but applies no read scope to the host collection.
	HasReadScope bool

	// HasReporting marks a host of the reporting pattern: the controller
	// renders the reporting method fragments and needs the DB facade.
	HasReporting bool

	// HasSavedViews marks a resource whose search endpoint carries the
	// saved-view verbs. The controller then owns the companion-table methods
	// and needs the Request/DB imports and the subject contract even when no
	// authorization policy is declared.
	HasSavedViews bool

	// HasCollectionQuery marks a host that renders the shared collection
	// query body: the search endpoint and a saved view's replay both call it,
	// so it renders whenever either verb is present. It is what keeps the two
	// entry points one implementation instead of two (impl-58).
	HasCollectionQuery bool

	// SearchColumns is the keyword-search whitelist resolved to physical
	// columns: the endpoint's SearchFields when it declares any, else its
	// single Search (the v1 fallback chain). A declared search field with no
	// matching entity field is dropped, as v1 dropped it.
	SearchColumns []string
	// QueryMaps are the logical-to-physical pairs of the entity's read-shape
	// keys (computed keys excluded) — the whitelist source for the list
	// query surface (field filter, sort). Read-shape order is the lowering's
	// deterministic order.
	QueryMaps []FieldMapView

	Computed    []ExprView
	Constraints []ExprView
	HasRules    bool
	// HasI18NMessages reports that at least one constraint message is
	// rendered as a translation key, so the artifact needs the translator
	// facade imported (RFC-0007 §11.8).
	HasI18NMessages bool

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
	// MessageKey is the fully qualified translation key for Message
	// ("entities.<Entity>.constraints.<name>.message"), empty when the
	// message stays a literal (RFC-0007 §11.1 #5).
	MessageKey string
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
	Rules   []tir.TransitionRule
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
	// PageKey is the page-number query key the target's client sends; empty
	// when the target's list requests carry no explicit page number.
	PageKey string
}

// FieldRuleView is one form-request field's composed rule set.
type FieldRuleView struct {
	Field string
	// Required reports whether the field's constraint set contains a
	// required rule; the template prepends the framework's optional-field
	// rule when it does not.
	Required bool
	// Prohibited reports whether the constraint set contains a `prohibited`
	// rule (the authorization write-rejection rule). The template must NOT
	// prepend `nullable` on such a field: `nullable` reads "this key may be
	// null" next to `prohibited`'s "this key must not be present", and only
	// the second half decides the outcome. `prohibited` wants the key
	// absent, so nothing is prepended for it.
	Prohibited  bool
	ScaleFactor int64
	Numeric     *tir.NumericSpec
	ConstValue  string
	RulesBody   string
}

// buildAppContext builds the app-scoped context from the backend IR.
func buildAppContext(r *Renderer, be *tir.Backend) (*AppContext, error) {
	ctx := &AppContext{
		App:       be.App,
		I18N:      be.I18N,
		Transport: TransportView{APIMount: r.Target.Transport.APIPrefix},
	}
	seenRoute := map[string]bool{}
	for i := range be.Endpoints {
		ep := &be.Endpoints[i]
		// Saved views require the authenticated subject even when no
		// authorization policy is declared: the companion table is scoped by
		// subject, so the subject contract is part of the surface.
		if hasSavedViewVerb(ep.Actions) {
			ctx.HasAuthSubject = true
		}
		if hasSearchVerb(ep.Actions) {
			sv, err := buildSearchRouteView(r, ep)
			if err != nil {
				return nil, fmt.Errorf("endpoint %s: %w", ep.Resource, err)
			}
			ctx.SearchRoutes = append(ctx.SearchRoutes, sv)
			continue
		}
		controller, err := r.Target.ControllerName(ep.Resource)
		if err != nil {
			return nil, fmt.Errorf("endpoint %s: %w", ep.Resource, err)
		}
		route := ep.Route
		if route.IsZero() {
			// A zero carrier on an unpunctuated path is a legacy collection
			// route, the same fallback the wire uses.
			route = routepath.Collection(ep.Path)
		}
		rv := RouteView{
			HasDerive:     len(ep.Derives) > 0,
			Path:          ep.Path,
			Route:         route,
			Controller:    controller,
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
		// One resource route per controller: a resource that somehow carries
		// two non-search endpoints must still not emit two imports or two
		// registrations for the same class.
		if seenRoute[rv.Controller] {
			continue
		}
		seenRoute[rv.Controller] = true
		ctx.Routes = append(ctx.Routes, rv)
		if ep.Permissions != nil {
			ctx.HasPermissions = true
		}
		if partitioned(ep) || deriveNeedsSubject(ep) {
			ctx.HasAuthSubject = true
		}
	}
	if ctx.HasPermissions {
		ctx.HasAuthSubject = true
	}
	// The reporting hosts' routes (S4-B): the routes overlay spells one GET
	// per stats endpoint and per breakdown region, next to the resources.
	reportRoutes, err := reportingRoutes(r.Target, be)
	if err != nil {
		return nil, err
	}
	ctx.ReportingRoutes = reportRoutes
	// The export projections' routes (S5-B), in endpoint order.
	exportRouteViews, err := exportRoutes(r.Target, be)
	if err != nil {
		return nil, err
	}
	ctx.ExportRoutes = exportRouteViews
	// The action contracts' L4 faces (S5b-B B-4) for the unified action
	// endpoint. Guarded: a backend rendered without a wire contract (the
	// v2 pipeline always sets one, but a bare render test may not) leaves
	// Actions nil and the optional overlay renders nothing.
	if r.Wire != nil {
		ctx.Actions = append(ctx.Actions, r.Wire.Actions...)
	}
	gates, err := buildActionGates(r, be)
	if err != nil {
		return nil, err
	}
	ctx.ActionGates = gates
	// The canonical gate rows come from SixRingSpec alone, so they exist even
	// when the application declares no action contract.
	ctx.ActionGateRings = buildActionGateRings()
	return ctx, nil
}

// hasSearchVerb reports whether an endpoint carries a §4.1 search action. The
// six search verbs live on the pattern's second endpoint, never on the CRUD
// resource endpoint.
func hasSearchVerb(actions []string) bool {
	for _, a := range actions {
		switch a {
		case "search_list", "list_saved_views", "create_saved_view",
			"update_saved_view", "delete_saved_view", "run_saved_view":
			return true
		}
	}
	return false
}

// hasSavedViewVerb reports whether an endpoint carries the five persisted
// saved-view verbs (as opposed to only `search_list`). The companion table is
// needed only when one of these is present; cursor pagination and
// `saved_views.enabled: false` both expand `search_list` alone.
func hasSavedViewVerb(actions []string) bool {
	for _, a := range actions {
		switch a {
		case "list_saved_views", "create_saved_view", "update_saved_view",
			"delete_saved_view", "run_saved_view":
			return true
		}
	}
	return false
}

// buildSearchRouteView spells an endpoint's search verbs as REST routes.
//
// The endpoint's Path is CapIR's own (`/<resource>/search`); the saved-view
// sub-paths are this renderer's convention around it. The method names come
// from the target's action_methods, so the route table and the fragment
// declaration cannot drift apart.
func buildSearchRouteView(r *Renderer, ep *tir.Endpoint) (SearchRouteView, error) {
	controller, err := r.Target.ControllerName(ep.Resource)
	if err != nil {
		return SearchRouteView{}, err
	}
	sv := SearchRouteView{Path: ep.Path, Controller: controller}
	for _, a := range ep.Actions {
		m, err := r.Registry.ActionMethod(a, "overlays/registry.yaml")
		if err != nil {
			return SearchRouteView{}, err
		}
		switch a {
		case "search_list":
			sv.Entries = append(sv.Entries, SearchRouteEntry{HTTP: "GET", Path: ep.Path, Method: m})
		case "list_saved_views":
			sv.Entries = append(sv.Entries, SearchRouteEntry{HTTP: "GET", Path: ep.Path + "/saved-views", Method: m})
		case "create_saved_view":
			sv.Entries = append(sv.Entries, SearchRouteEntry{HTTP: "POST", Path: ep.Path + "/saved-views", Method: m})
		case "update_saved_view":
			sv.Entries = append(sv.Entries, SearchRouteEntry{HTTP: "PUT", Path: ep.Path + "/saved-views", Param: true, Method: m})
		case "delete_saved_view":
			sv.Entries = append(sv.Entries, SearchRouteEntry{HTTP: "DELETE", Path: ep.Path + "/saved-views", Param: true, Method: m})
		case "run_saved_view":
			sv.Entries = append(sv.Entries, SearchRouteEntry{HTTP: "POST", Path: ep.Path + "/saved-views", Param: true, Suffix: "/run", Method: m})
		}
	}
	return sv, nil
}

// endpointActions is the union of every endpoint's actions for one resource,
// in endpoint order. A resource renders one controller, so its search
// endpoint's methods belong in the same method body.
func endpointActions(be *tir.Backend, resource string) []string {
	var out []string
	seen := map[string]bool{}
	for i := range be.Endpoints {
		if be.Endpoints[i].Resource != resource {
			continue
		}
		for _, a := range be.Endpoints[i].Actions {
			if seen[a] {
				continue
			}
			seen[a] = true
			out = append(out, a)
		}
	}
	return out
}

// partitioned reports whether an endpoint's partition policy enforces
// per-record partitioning; the shared-definition form does not.
func partitioned(ep *tir.Endpoint) bool {
	return ep.Partition != nil && !ep.Partition.SharedDefinition
}

// buildEntityContexts builds one context per schema-emitting entity, in IR
// order (the lowering's order, which the v1 render shared).
func buildEntityContexts(r *Renderer, be *tir.Backend) ([]*EntityContext, error) {
	transitions := map[string]*tir.Transition{}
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
			I18N:       be.I18N,
		}
		ctx.ActionVerbs = endpointActions(be, ent.Name)
		if hasSavedViewVerb(ctx.ActionVerbs) {
			// The companion table is derived from the host table name: one
			// table per host collection, not one shared table with a host
			// discriminator column. The physical key column is the surrogate
			// id the lowering injects into every entity (migration fragment
			// `columns/id` renders nothing because it heads the column list).
			ctx.SavedViews = &SavedViewsView{
				Table:   ent.Table + "_saved_views",
				HostKey: "id",
			}
		}
		for j := range be.Endpoints {
			sep := &be.Endpoints[j]
			if sep.Resource != ent.Name || !hasSearchVerb(sep.Actions) {
				continue
			}
			sv, err := buildSearchRouteView(r, sep)
			if err != nil {
				return nil, fmt.Errorf("entity %s: %w", ent.Name, err)
			}
			ctx.SearchRoutes = append(ctx.SearchRoutes, sv)
		}
		// The L4 key sets (S3c): templates render the response from the
		// wire contract's key order, not from a re-derivation.
		if r.Wire != nil {
			rs := wireReadShapes(r.Wire)[ent.Name]
			if rs == nil {
				return nil, fmt.Errorf("entity %s has no wire read shape; the wire contract must cover every entity", ent.Name)
			}
			wireList, err := joinWireKeys(ent.Name, rs.ListKeys, ent.ReadShape.ListKeys)
			if err != nil {
				return nil, err
			}
			wireGet, err := joinWireKeys(ent.Name, rs.GetKeys, ent.ReadShape.GetKeys)
			if err != nil {
				return nil, err
			}
			ctx.WireListKeys = wireList
			ctx.WireGetKeys = wireGet
		}
		// The reporting view (S4-B): the host's capability resolved against the
		// target's vocabulary. Built before the controller view, whose use-line
		// (the DB facade) branches on its presence.
		for i := range be.Reporting {
			if be.Reporting[i].Entity != ent.Name {
				continue
			}
			rv, err := buildReportingView(r, &be.Reporting[i])
			if err != nil {
				return nil, fmt.Errorf("entity %s: %w", ent.Name, err)
			}
			ctx.Reporting = rv
			break
		}
		if err := buildModelView(r.Target, ctx, relations[ent.Name]); err != nil {
			return nil, fmt.Errorf("entity %s: %w", ent.Name, err)
		}
		// The export view (S5-B) precedes the method composition: the export
		// fragment reads the pruned column facts from it.
		if ep.Export != nil {
			ctx.Export = buildExportView(ep, ent)
		}
		if err := buildControllerView(r.Target, ctx); err != nil {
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
		if ctx.DeriveBody, err = buildDeriveBody(r, ctx); err != nil {
			return nil, fmt.Errorf("entity %s: %w", ent.Name, err)
		}
		ctx.Rounding = r.Target.Numeric.Rounding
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

func endpointFor(be *tir.Backend, resource string) *tir.Endpoint {
	var fallback *tir.Endpoint
	for i := range be.Endpoints {
		if be.Endpoints[i].Resource != resource {
			continue
		}
		// The controller/migration/model views spell the resource endpoint's
		// facts (route parameter, write contracts, pager). A search endpoint
		// shares the resource but not those facts, so it is only the
		// fallback for the (pattern-requires-crud) case where no resource
		// endpoint exists.
		if !hasSearchVerb(be.Endpoints[i].Actions) {
			return &be.Endpoints[i]
		}
		if fallback == nil {
			fallback = &be.Endpoints[i]
		}
	}
	return fallback
}

// buildModelView derives the model view: the fillable list, the casts spelled
// through the target's language vocabulary, and the relations.
func buildModelView(t *Target, ctx *EntityContext, rels []RelationView) error {
	m := ModelView{Name: ctx.Entity.Name}
	for _, f := range ctx.Entity.Fields {
		if f.ConstValue != "" {
			m.Defaults = append(m.Defaults, DefaultView{Column: f.Column, Value: f.ConstValue})
			continue
		}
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

// invariantKey is the 422 response key for a constraint declared without a
// field — an entity-level invariant. It is a compiler protocol key, not
// target vocabulary (A2): the same IR rendered through any backend target
// must answer the same 422 key set, so externalizing this spelling per target
// would turn a compatibility guarantee into a target difference.
const invariantKey = "_invariant"

// buildControllerView derives the controller view from the endpoint facts.
func buildControllerView(t *Target, ctx *EntityContext) error {
	ep := ctx.Endpoint
	name, err := t.ControllerName(ep.Resource)
	if err != nil {
		return err
	}
	c := ControllerView{
		Name:            name,
		ModelName:       ctx.Entity.Name,
		Parameter:       ep.Parameter,
		SentinelColumn:  ep.SentinelColumn,
		ProtectedColumn: ep.ProtectedColumn,
		Permissions:     ep.Permissions,
		HasPermissions:  ep.Permissions != nil,
	}
	if partitioned(ep) {
		c.Partition = ep.Partition
		c.HasPartition = true
	}
	c.HasSavedViews = ctx.SavedViews != nil
	for _, a := range ctx.ActionVerbs {
		if a == "search_list" || a == "run_saved_view" {
			c.HasCollectionQuery = true
			break
		}
	}
	c.HasReadScope = c.HasPermissions || c.HasPartition
	c.HasAuthSubject = c.HasPermissions || c.HasPartition || deriveNeedsSubject(ep) || c.HasSavedViews
	c.HasReporting = ctx.Reporting != nil
	c.SearchColumns = searchColumns(ep, ctx.Entity)
	c.QueryMaps = queryMaps(ctx.Entity)
	c.Search, c.HasSearch = searchColumn(ep)
	for _, rule := range ep.Computed {
		c.Computed = append(c.Computed, exprView(rule))
	}
	for _, rule := range ep.Constraints {
		// Structured validation predicates (CONF-REL-04) carry the whole
		// contract in Params with an empty Expression; the target has no
		// structured-predicate renderer yet, so they are not emitted as CEL.
		// Emitting the empty string would call CelEvaluator with "" and fail
		// at runtime, and re-synthesizing the old pseudo-CEL is forbidden by
		// spec/04 §4.3. The rule stays on the TIR endpoint contract; the
		// bridge to a rendered 422 check is recorded in the impl-37 closeout.
		if structuredValidationPredicate(rule) {
			continue
		}
		key := rule.Field
		if key == "" {
			key = invariantKey
		}
		ev := exprView(rule)
		ev.Key = key
		// RFC-0007 §11.1 #5 / §11.8: when the application declares locales,
		// an author-written constraint message is emitted as a translation
		// key the runtime resolves, not as text frozen in one language. The
		// key needs the constraint's declared name; a constraint without one
		// keeps its literal message, because inventing a coordinate would
		// make the catalog key unstable across renames.
		if ctx.I18N != nil && rule.Name != "" && rule.Message != "" {
			ev.MessageKey = tir.I18NGroupEntities + "." + ctx.Entity.Name + ".constraints." + rule.Name + ".message"
		}
		c.Constraints = append(c.Constraints, ev)
	}
	c.HasRules = len(c.Computed) != 0 || len(c.Constraints) != 0
	for _, ev := range c.Constraints {
		if ev.MessageKey != "" {
			c.HasI18NMessages = true
			break
		}
	}
	if ctx.Transition != nil {
		c.Lifecycle = &LifecycleView{
			Field:   ctx.Transition.Field,
			Initial: ctx.Transition.Initial,
			Rules:   append([]tir.TransitionRule(nil), ctx.Transition.Rules...),
		}
	}
	// The import guard must be the UNION of every branch that renders
	// `throw ValidationException::withMessages(...)`. Missing one produces an
	// artifact that references the class in the current namespace and dies at
	// runtime with `Class "...\ValidationException" not found` — a 500 on the
	// first create, which reads as a scenario failure rather than a render bug.
	//
	// HasRules already covers the computed read-only guards (create/update
	// render them under `range .Controller.Computed`, and HasRules is true
	// whenever Computed is non-empty). Lifecycle covers the lifecycle guard and
	// the illegal-transition arm; len(Derives) covers derive.php.jet. The one
	// condition that was missing is the cap target's partition injection guard
	// — cap-only, which is why the `crm` conformance sample never rendered it.
	c.HasValidationException = c.HasRules || c.Lifecycle != nil || len(ep.Derives) > 0 ||
		(c.Partition != nil && c.Partition.InjectOnCreate)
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

// structuredValidationPredicate reports whether a constraint is carried as the
// closed validation predicate vocabulary (Params["predicate"]) instead of a
// CEL string (spec/04-expressions.md §4.3, CONF-REL-04). The empty Expression
// is part of the test: BIR-declared constraints also carry a Params map (the
// field→type coercion table), so predicate presence alone would misclassify an
// entity that happens to have a field named "predicate".
func structuredValidationPredicate(rule tir.ExpressionRule) bool {
	return rule.Kind == "validation" && rule.Expression == "" && rule.Params["predicate"] != ""
}

func exprView(rule tir.ExpressionRule) ExprView {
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
func searchColumn(ep *tir.Endpoint) (string, bool) {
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
func fieldMaps(ent tir.Entity, ep *tir.Endpoint) []FieldMapView {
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
// target's declared keys and the IR's declared caps. The caps have exactly
// one source — DP L3 (internal/projection/requests.go DeriveRequests), copied
// into the TIR by lower/endpoint.go. A zero cap is therefore a producer
// contract violation, never a cue to fall back to target vocabulary: the
// envelope would silently use a page size nobody projected.
func buildPager(t *Target, ep *tir.Endpoint) (*PagerView, bool, error) {
	if ep.Pagination == nil {
		return nil, false, nil
	}
	if t.Pagination.SizeKey == "" {
		return nil, false, fmt.Errorf("target %s declares no pagination.size_key, but the list action paginates", t.Name)
	}
	if ep.Pagination.DefaultSize <= 0 || ep.Pagination.MaxSize <= 0 {
		return nil, false, fmt.Errorf(
			"endpoint %s (entity %s) declares pagination mode %q but no caps (default_size=%d, max_size=%d): a zero cap is a DP producer contract violation — DeriveRequests (internal/projection/requests.go) must fill them from RequestPagination and lower/endpoint.go must copy them into the TIR; targets do not declare list page sizes",
			ep.Path, ep.Resource, ep.Pagination.Mode, ep.Pagination.DefaultSize, ep.Pagination.MaxSize)
	}
	return &PagerView{
		SizeKey:     t.Pagination.SizeKey,
		DefaultSize: ep.Pagination.DefaultSize,
		MaxSize:     ep.Pagination.MaxSize,
		PageKey:     t.Pagination.PageKey,
	}, true, nil
}
