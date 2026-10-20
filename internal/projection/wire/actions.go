// actions.go — the action face of the wire contract (RFC-0020 §4.3/§7,
// S5b-B batch 3). Where Wire composes the read half of L4 from the lowered
// IRs, this file derives the action half from the Canonical Action
// Contracts the pass layer already derived: the L4 naming convention
// assigns every action its method and path, and the contract's call-site
// face (bindings, the L1 write projection, the transition cases) rides
// along so the two targets read one artifact instead of re-deriving it.
//
// Landing decision (task dispatch): the products go into the data
// projection document's `wire` section — the same S3c mechanism (derived
// once, read-only, the v2 templates read it from the artifact). The
// derivation is a separate entry point (AttachActions) rather than a new
// Wire input: ADR-0001 records Wire(dp, backendTIR, frontendTIR) as the L4
// producer over the lowered IRs, and the action half's input is the CapIR
// contract view, not the TIRs. Both run in runV2 between Lower and the
// artifact write.
package wire

import (
	"fmt"
	"sort"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/routepath"
)

// searchActionVerbs is the closed set of search-pattern verbs that reach the
// action face as contracts. They are not rest_resource verbs: they ride the
// pattern's SECOND endpoint (the search route), not the resource base, so
// the L4 naming convention cannot spell their paths from the base alone.
var searchActionVerbs = map[string]bool{
	"search_list": true, "list_saved_views": true, "create_saved_view": true,
	"update_saved_view": true, "delete_saved_view": true, "run_saved_view": true,
}

// ActionShape is the L4 face of one derived ActionContract: the route the
// naming convention assigns it (method + path), the parameter bindings,
// and the body face — the write projection for create/update, the
// per-case editable slices for transitions.
type ActionShape struct {
	Entity string `yaml:"entity"`
	Name   string `yaml:"name"`
	// Kind is the 8-value closed set of the contract (RFC-0020 §4.1).
	Kind   string `yaml:"kind"`
	Method string `yaml:"method"`
	Path   string `yaml:"path"`
	// Route is the semantic shape Path spells: collection base, member
	// position, logical slot, literal suffix. It carries no route punctuation
	// (A1) and does not serialize: Path remains the single spelling in the
	// artifact, and the in-memory carrier feeds the templates that need the
	// structure rather than the spelling.
	Route routepath.RoutePath `yaml:"-" json:"-"`
	// Bindings are the contract's call-site parameter bindings, verbatim.
	Bindings []capir.ActionBindingCap `yaml:"bindings,omitempty"`
	// WriteProjection is the action's body face for create/update (the DP
	// L1 write projection, RFC-0020 §7). Transitions carry their narrowed
	// faces per case instead; commands ride their declared bindings.
	WriteProjection []string `yaml:"write_projection,omitempty"`
	// Cases carries the transition topology's client half: the from set
	// (the projectable part of the case_allowed ring — B-5 filters action
	// candidates by it), the to state, and the case's editable slice.
	Cases []ActionCase `yaml:"cases,omitempty"`
	// Preconditions carries the projectable part of the preconditions ring
	// (RFC-0020 §6, B-5b): only the closed-set predicate form, which the
	// frontend compiles into a disabled entry. The CEL form is announced by
	// EXPR-PROJ-002 and omitted here — a projection that carried it would
	// put server-only semantics into a client artifact. Omitted when the
	// action declares no projectable precondition, so every action that
	// has none serializes as it did before this field existed.
	Preconditions []ActionPreconditionWire `yaml:"preconditions,omitempty"`
	// Effects carries the command's service effects (RFC-0020 §4.1) — the
	// laravel unified endpoint consumes them to invoke the S5 Declared
	// Service inside one DB transaction. Empty (omitted) for every other
	// kind; the field is omitempty so entities with no command effects
	// (and entities with no action contracts at all) serialize identically.
	Effects []ActionEffectWire `yaml:"effects,omitempty"`
}

// ActionEffectWire is the wire half of one action effect. It is a
// discriminated union (RFC-0021 §3): the service variant or the accumulate
// variant. The accumulate names are logical; the target spells physical
// columns at render.
type ActionEffectWire struct {
	Service string `yaml:"service,omitempty"`
	// Mode is the closed set {sync} this round (RFC-0020 §4.1). Empty = sync.
	Mode string `yaml:"mode,omitempty"`
	// Accumulate is set on the accumulate variant (RFC-0021 §3).
	Accumulate *ActionAccumulateWire `yaml:"accumulate,omitempty"`
}

// ActionAccumulateWire is the wire half of one accumulate effect
// (RFC-0021 §3).
type ActionAccumulateWire struct {
	TargetEntity string `yaml:"target_entity"`
	TargetField  string `yaml:"target_field"`
	Via          string `yaml:"via"`
	Op           string `yaml:"op"`
	ValueField   string `yaml:"value_field"`
}

// ActionPreconditionWire is the projectable half of one action
// precondition (RFC-0020 §6, S5b-B batch B-5b).
//
// Only the closed-set `predicate` form rides the wire: it is the form the
// client can evaluate without a runtime, and it is what the frontend
// compiles into a disabled entry (the same predicate the server's
// preconditions ring enforces as a 422). The CEL `expression` form executes
// server-side only — it is announced by EXPR-PROJ-002 and never projected,
// so this struct deliberately carries no expression slot: a field that
// could hold unprojectable content would be a hole in the boundary.
type ActionPreconditionWire struct {
	Name string `yaml:"name,omitempty"`
	// Form is "predicate" for every entry the wire carries (the projection
	// rule above). It rides along so a consumer can tell the two forms
	// apart by reading the artifact, not by knowing the projection.
	Form   string   `yaml:"form"`
	Field  string   `yaml:"field"`
	Op     string   `yaml:"op"`
	Values []string `yaml:"values,omitempty"`
}

// ActionCase is one transition case's client half.
type ActionCase struct {
	From     string   `yaml:"from"`
	To       string   `yaml:"to"`
	Editable []string `yaml:"editable,omitempty"`
}

// AttachActions derives the wire contract's action face from the CapIR's
// derived ActionContracts. It is read-only over the CapIR (the one-way
// rule Wire states for the TIRs holds for the contract view the same way:
// nothing derived here flows back). Entities sort by name and actions
// follow the contract order — itself sorted by name — so the serialized
// face is byte-stable across declaration orders.
//
// An entity whose contracts have no API base (no resource route can carry
// the action — a command on a host with no crud pattern, say) raises
// WIRE-001: the wire reports the gap, it does not silently drop the
// action or guess a path.
func AttachActions(contract *Contract, cap *capir.Document) []diagnostic.Diagnostic {
	if contract == nil || cap == nil {
		return nil
	}
	entities := make([]*capir.EntityCapabilities, len(cap.Entities))
	for i := range cap.Entities {
		entities[i] = &cap.Entities[i]
	}
	sort.Slice(entities, func(i, j int) bool { return entities[i].Entity < entities[j].Entity })
	var diags []diagnostic.Diagnostic
	for _, ec := range entities {
		if len(ec.ActionContracts) == 0 {
			continue
		}
		base := actionBase(ec)
		if base == "" {
			diags = append(diags, wire001("wire.actions["+ec.Entity+"]",
				fmt.Sprintf("entity %s carries action contracts but no API entry declares its resource base; no route can carry the actions", ec.Entity)))
			continue
		}
		shapes := make([]ActionShape, 0, len(ec.ActionContracts))
		// The search verbs ride the pattern's own endpoint, so their base
		// is read once for the entity rather than per contract.
		searchBase := searchActionBase(ec)
		for _, c := range ec.ActionContracts {
			if searchActionVerbs[c.Kind] && searchBase == "" {
				// Without the search endpoint there is no route the
				// contract could name, and guessing the resource base
				// would put a path in the artifact that no backend
				// serves.
				diags = append(diags, wire001("wire.actions["+ec.Entity+"."+c.Name+"]",
					fmt.Sprintf("action %s (kind %s) rides the search endpoint, which the entity's endpoints do not declare; no route can carry it", c.Name, c.Kind)))
				continue
			}
			method, route := actionRoute(c.Kind, c.Name, base, searchBase)
			shape := ActionShape{
				Entity:          ec.Entity,
				Name:            c.Name,
				Kind:            c.Kind,
				Method:          method,
				Path:            route.PortableSpelling(),
				Route:           route,
				Bindings:        append([]capir.ActionBindingCap(nil), c.Bindings...),
				WriteProjection: append([]string(nil), c.WriteProjection...),
			}
			if len(c.Effects) != 0 {
				shape.Effects = make([]ActionEffectWire, 0, len(c.Effects))
				for _, e := range c.Effects {
					if e.Accumulate != nil {
						shape.Effects = append(shape.Effects, ActionEffectWire{Accumulate: &ActionAccumulateWire{
							TargetEntity: e.Accumulate.TargetEntity,
							TargetField:  e.Accumulate.TargetField,
							Via:          e.Accumulate.Via,
							Op:           e.Accumulate.Op,
							ValueField:   e.Accumulate.ValueField,
						}})
						continue
					}
					shape.Effects = append(shape.Effects, ActionEffectWire{Service: e.Service, Mode: e.Mode})
				}
			}
			if c.Transition != nil {
				for _, cs := range c.Transition.Cases {
					shape.Cases = append(shape.Cases, ActionCase{
						From:     cs.From,
						To:       cs.To,
						Editable: append([]string(nil), cs.Editable...),
					})
				}
			}
			for _, p := range c.Preconditions {
				// The projection rule (RFC-0020 §6): the closed-set
				// predicate form rides the wire; the CEL form (the only
				// other form the contract derivation produces) executes
				// server-side and is announced, not carried. Dropping it
				// silently is what the degradation diagnostic exists to
				// prevent — a client that believed it had the whole
				// contract is a worse failure than one that knows it has
				// a part. Anything that is not the predicate form takes
				// the same branch: the projection never guesses.
				if p.Form != "predicate" {
					diags = append(diags, exprProj002(
						"wire.actions["+ec.Entity+"."+c.Name+"].preconditions",
						fmt.Sprintf("action %s carries the %s-form precondition %q, which executes server-side only; the client entry is not gated by it",
							c.Name, p.Form, preconditionName(p))))
					continue
				}
				shape.Preconditions = append(shape.Preconditions, ActionPreconditionWire{
					Name:   p.Name,
					Form:   p.Form,
					Field:  p.Field,
					Op:     p.Op,
					Values: append([]string(nil), p.Values...),
				})
			}
			shapes = append(shapes, shape)
		}
		// The contracts arrive sorted by name already; sorting here keeps
		// the face byte-stable even if a future derivation order changes —
		// the wire's determinism is this layer's own guarantee, not an
		// inherited one.
		sort.SliceStable(shapes, func(i, j int) bool { return shapes[i].Name < shapes[j].Name })
		contract.Actions = append(contract.Actions, shapes...)
	}
	return diags
}

// preconditionName names one precondition for a diagnostic: its declared
// name when it has one, otherwise the predicate it states. A diagnostic
// that could not name what degraded announces nothing.
func preconditionName(p capir.ActionPrecondition) string {
	if p.Name != "" {
		return p.Name
	}
	if p.Field == "" {
		return p.Expression
	}
	return p.Field + " " + p.Op
}

// exprProj002 builds the EXPR-PROJ-002 diagnostic: a precondition form that
// cannot project to the client (RFC-0020 §6). It is info-grade — the
// declaration is legal, its projection degrades — and it is raised here as
// well as at the BIR layer because this is the layer that actually withholds
// the fact: the BIR says "this declaration degrades", the wire says "this
// contract's client half is missing it".
func exprProj002(location, message string) diagnostic.Diagnostic {
	return diagnostic.Diagnostic{
		Code:     "EXPR-PROJ-002",
		Severity: diagnostic.SeverityInfo,
		Message:  message,
		Location: location,
	}
}

// actionBase returns the entity's resource base (the transport prefix the
// frontend API clients carry, e.g. /api/visits). The crud pattern emits
// exactly one API entry per resource host; an entity without one has no
// resource face for its actions to ride.
func actionBase(ec *capir.EntityCapabilities) string {
	for _, api := range ec.APIs {
		if api.Base != "" {
			return api.Base
		}
	}
	return ""
}

// searchActionBase returns the path of the endpoint that carries the search
// verbs — the pattern's own route (`/<resource>/search`), normalized to the
// leading-slash spelling the other action paths use. Empty when the entity
// declares no such endpoint: the search verbs then have no route at all.
func searchActionBase(ec *capir.EntityCapabilities) string {
	for _, ep := range ec.Endpoints {
		if ep.Path == "" {
			continue
		}
		for _, a := range ep.Actions {
			if !searchActionVerbs[a] {
				continue
			}
			if !strings.HasPrefix(ep.Path, "/") {
				return "/" + ep.Path
			}
			return ep.Path
		}
	}
	return ""
}

// actionRoute assigns the L4 method and route per the RFC-0020 §4.3 naming
// convention (no override surface): the rest_resource verbs keep the crud
// shapes, transitions keep the v1-equivalent independent route (POST member
// route with the literal /transitions/{action} suffix, the shape
// internal/lower/endpoint.go documents), commands are collection-level POSTs
// with row parameters in the body, and export rides the collection.
//
// The search verbs are the one family whose paths are not derivable from the
// resource base: they ride the search endpoint (searchBase), and their
// saved-view sub-paths are the same REST spelling the backend route tables
// emit. A search verb with an empty searchBase cannot reach here — the
// caller reports it instead of falling through to a path nothing serves.
//
// The route is built as a carrier, never by concatenating path punctuation:
// callers derive the serialized Path from PortableSpelling (the one spelling
// point) and match on Base/Member/Slot/Suffix.
func actionRoute(kind, name, base, searchBase string) (method string, route routepath.RoutePath) {
	switch kind {
	case "list":
		return "GET", routepath.Collection(base)
	case "get":
		return "GET", routepath.Member(base, routepath.RecordSlot, "")
	case "create":
		return "POST", routepath.Collection(base)
	case "update":
		return "PUT", routepath.Member(base, routepath.RecordSlot, "")
	case "delete":
		return "DELETE", routepath.Member(base, routepath.RecordSlot, "")
	case "transition":
		return "POST", routepath.Member(base, routepath.RecordSlot, "/transitions/"+name)
	case "command":
		return "POST", routepath.Collection(base + "/commands/" + name)
	case "export":
		return "GET", routepath.Collection(base + "/export")
	case "search_list":
		return "GET", routepath.Collection(searchBase)
	case "list_saved_views":
		return "GET", routepath.Collection(searchBase + "/saved-views")
	case "create_saved_view":
		return "POST", routepath.Collection(searchBase + "/saved-views")
	case "update_saved_view":
		return "PUT", routepath.Member(searchBase+"/saved-views", routepath.RecordSlot, "")
	case "delete_saved_view":
		return "DELETE", routepath.Member(searchBase+"/saved-views", routepath.RecordSlot, "")
	case "run_saved_view":
		return "POST", routepath.Member(searchBase+"/saved-views", routepath.RecordSlot, "/run")
	}
	// An out-of-set kind cannot reach here: the contract derivation only
	// produces the eight values and the closed set is covered elsewhere.
	// Falling through with the collection read is the least-privilege
	// shape a broken contract could project.
	return "GET", routepath.Collection(base)
}
