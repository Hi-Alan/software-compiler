package v2

import (
	"fmt"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/projection/wire"
)

// This file builds the frontend face of the derived action contracts
// (RFC-0020 §4.3/§11, S5b-B batch B-5).
//
// The action half of L4 states four facts per action: the method, the path,
// the parameter bindings, and — for transitions — the case topology's
// projectable part (the from set). The client consumes them exactly as the
// read half is consumed (S3c): the templates never assemble a path out of a
// resource base and a verb name, because the moment they do the two halves
// of the same contract can disagree and nothing downstream checks it.
//
// The L4 face is also the gate the UI's own entries read: whether a row can
// be edited or deleted is a fact about the crud `actions:` subset (B-1), and
// whether a transition button appears at all is a fact about the state the
// record is in (the case_allowed ring's projectable half). The six rings'
// server-side predicates are the backend's business (B-4/B-6); the only
// half projected here is the from set, which is derivable without a runtime.

// FrontActionView is the api.ts face of one derived action contract.
type FrontActionView struct {
	// Entity / Name / Kind identify the contract this entry was derived
	// from; Kind drives both the client's call shape and where the entry
	// point is mounted.
	Entity string
	Name   string
	Kind   string
	// Method is the wire verb in the client spelling slot (get | post |
	// put | delete).
	Method string
	// Path is the wire's composed path; PathTS is the same path as a JS
	// template expression (the row segment becomes ${id}).
	Path   string
	PathTS string
	// Function is the exported caller name the page components import.
	Function string
	// Label is the text the components mount on the entry. The action name
	// is the vocabulary for named actions (commands, transitions); the
	// role-only kinds (export) have no business-declared name, so their
	// text is the target's own spelling resolved against its label table.
	Label string
	// RowAddressed reports whether the wire path carries a row id segment:
	// a row-addressed call takes the id as its first argument.
	RowAddressed bool
	// HasBody reports whether the call site may send a payload.
	HasBody bool
	// Cases carries a transition's projectable case topology — the from
	// states its button appears in. Empty for every other kind.
	Cases []FrontActionCase
}

// FrontActionCase is one transition edge a button may appear in.
type FrontActionCase struct {
	From string
	To   string
}

// frontActionKinds is the closed set of action kinds this batch's frontend
// mounts. The five rest_resource verbs already have their own client
// functions over the wire's list/detail/submit sources (S3c); these three
// are what the action face adds, and each changes the product: a transition
// becomes a state-gated form button, a command a collection-level button,
// and an export a download entry next to the list header.
var frontActionKinds = map[string]bool{
	"transition": true,
	"command":    true,
	"export":     true,
}

// restActionKinds are the contract kinds the client already reaches through
// its dedicated callers over the wire's list/detail/submit sources: they are
// mounted, just not by this file. They are named here so an unknown kind can
// be told apart from a known-but-not-mounted one — the closed-set discipline
// wants an unknown kind to fail the render, not to vanish.
var restActionKinds = map[string]bool{
	"list": true, "get": true, "create": true, "update": true, "delete": true,
}

// clientVerbs is the client-caller spelling of the wire verbs the action
// contracts use (RFC-0020 §4.3). A verb outside the set is a contract fact
// the target cannot spell, so it fails the render instead of emitting a
// caller nobody wrote.
var clientVerbs = map[string]string{
	"GET": "get", "POST": "post", "PUT": "put", "DELETE": "delete",
}

// wireActionsByEntity indexes the wire's action shapes by their host entity,
// in wire order (entities sort by name, actions by name — the wire's own
// determinism guarantee).
func wireActionsByEntity(c *wire.Contract) map[string][]wire.ActionShape {
	out := map[string][]wire.ActionShape{}
	if c == nil {
		return out
	}
	for _, a := range c.Actions {
		out[a.Entity] = append(out[a.Entity], a)
	}
	return out
}

// frontAction builds one action's client face. It reads the wire and names
// no target: the caller shape (whether an id argument precedes the payload)
// is derived from the path the contract composed.
func frontAction(r *Renderer, entity string, a wire.ActionShape) (FrontActionView, error) {
	verb, ok := clientVerbs[strings.ToUpper(a.Method)]
	if !ok {
		return FrontActionView{}, fmt.Errorf("entity %s: action %s declares method %q which no client caller spells", entity, a.Name, a.Method)
	}
	v := FrontActionView{
		Entity:       entity,
		Name:         a.Name,
		Kind:         a.Kind,
		Method:       verb,
		Path:         a.Path,
		PathTS:       tsPath(a.Path),
		RowAddressed: strings.Contains(a.Path, ":id"),
	}
	switch a.Kind {
	case "transition":
		v.Function = frontActionName("transition", entity, a.Name)
		for _, cs := range a.Cases {
			v.Cases = append(v.Cases, FrontActionCase{From: cs.From, To: cs.To})
		}
	case "command":
		// Commands take their arguments from the bindings (RFC-0020 §4.1);
		// the body is the call-side envelope, whoever binds them.
		v.Function = frontActionName("command", entity, a.Name)
		v.HasBody = true
	case "export":
		v.Function = frontActionName("export", entity, "")
		// The export action's name is its kind — there is no business
		// declared name to mount — so its entry's text is the target's own
		// spelling of the role (target vocabulary, like its icons).
		text, err := r.Registry.resolveFragment("labels", "export", "overlays/registry.yaml")
		if err != nil {
			return FrontActionView{}, fmt.Errorf("entity %s: export action %s: %w", entity, a.Name, err)
		}
		v.Label = text
	}
	if v.Label == "" {
		v.Label = a.Name
	}
	return v, nil
}

// frontActionName spells one action's exported caller name: the kind prefix,
// the host entity, and the action name. The export action is the collection's
// single entry, so it carries no action name suffix.
func frontActionName(prefix, entity, name string) string {
	if name == "" {
		return prefix + entity
	}
	return prefix + entity + pascalIdentifier(name)
}

// frontActions builds the entity's mounted action faces in wire order.
func frontActions(r *Renderer, entity string, shapes []wire.ActionShape) ([]FrontActionView, error) {
	var out []FrontActionView
	for _, a := range shapes {
		if !frontActionKinds[a.Kind] {
			if restActionKinds[a.Kind] {
				continue
			}
			return nil, fmt.Errorf("entity %s: action %s declares kind %q, which is outside the action kind closed set the frontend mounts (a new kind must land a client-side handler with it, not pass through silently)", entity, a.Name, a.Kind)
		}
		v, err := frontAction(r, entity, a)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

// frontEntityActions builds the entity's mounted action faces, requiring
// that the wire composes some for it. Every entity a page or an API client
// serves is a crud host, and crud always derives at least the list contract;
// an entity the action face knows nothing about would render a page whose
// row entries came from nowhere, which is the silent-degradation shape the
// wire discipline forbids.
func frontEntityActions(r *Renderer, entity string, actions map[string][]wire.ActionShape) ([]FrontActionView, error) {
	shapes, ok := actions[entity]
	if !ok {
		return nil, fmt.Errorf("entity %s has no action contracts in the wire contract; the row entries are the action contract's, so the render has no source for them", entity)
	}
	return frontActions(r, entity, shapes)
}

// hasKind reports whether the entity's contracts carry the named kind.
// Absence is meaning: without an update contract there is nothing to gate
// the row's edit link on, so the link must not be rendered.
func hasKind(shapes []wire.ActionShape, kind string) bool {
	for _, a := range shapes {
		if a.Kind == kind {
			return true
		}
	}
	return false
}
