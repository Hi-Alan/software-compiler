package v2

import (
	"fmt"
	"strconv"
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
	// is the vocabulary for named actions (commands, transitions).
	Label string
	// LabelKey names a role-only entry's text in the target's label
	// vocabulary (export has no business-declared name to mount). It is
	// recorded here and resolved where the entry is MOUNTED (S6a), not
	// where it is derived: a target whose templates mount no action entry
	// owes no spelling for one it never renders, and the derivation is
	// shared by every target — demanding the vocabulary there charges
	// targets that mount nothing. Empty for every action the IR names,
	// whose Label is the name itself.
	LabelKey string
	// SelectionParam is the request key that carries the row set a
	// selection-bound command was invoked on: the param of the contract's
	// `selection` binding (RFC-0020 §4.1). Empty for every action that
	// binds nothing from the selection, which is what keeps the list page
	// from growing a selection column no entry reads.
	SelectionParam string
	// SelectionGuard reports that the page declares selection-action
	// relations (spec/11 §2.3), whose conjunction the entry's enabled state
	// and handler both honour. False on every page that declares none, so the
	// entry renders exactly as it did before the class existed.
	SelectionGuard bool
	// RowPayload is the row-level entry's request body: one key per
	// binding the row can fill, in binding order. Empty when the action
	// declares no such entry.
	RowPayload []FrontPayloadEntry
	// RowAddressed reports whether the wire path carries a row id segment:
	// a row-addressed call takes the id as its first argument.
	RowAddressed bool
	// HasBody reports whether the call site may send a payload.
	HasBody bool
	// QueryParams reports that the caller takes the request envelope as
	// query params rather than a body: a list-shaped read (the search
	// route) is the page's own list request aimed at another path, so the
	// keyword search, the filter bar and paging ride where the list caller
	// puts them.
	QueryParams bool
	// Cases carries a transition's projectable case topology — the from
	// states its button appears in. Empty for every other kind.
	Cases []FrontActionCase
	// Preconditions are the action's projectable (closed-set predicate)
	// preconditions: the client half of the preconditions ring. The server
	// still enforces them — the client narrows, the server decides.
	Preconditions []FrontPrecondition
}

// FrontPayloadEntry is one request key a mounted entry fills: the declared
// param plus the row fact that fills it — the row's id (Selection) or a
// declared field off the row — not a page-side expression.
type FrontPayloadEntry struct {
	Key       string
	Selection bool
	Field     string
}

// FrontActionCase is one transition edge a button may appear in.
type FrontActionCase struct {
	From string
	To   string
}

// FrontPrecondition is one projectable precondition of an action (RFC-0020
// §6, S5b-B batch B-5b): the closed-set predicate form the wire carries and
// the client can evaluate without a runtime. The CEL form never reaches
// here — the wire withholds it and the projection announces the degradation.
type FrontPrecondition struct {
	Field  string
	Op     string
	Values []string
}

// frontPredicateOps is the closed set of predicate operators the frontend
// compiles (RFC-0020 §6 / F18's ten operators). Each one changes the
// generated guard expression, which is what the closed-set discipline
// requires; an operator outside the set fails the render rather than
// compiling to an expression that silently admits everything.
var frontPredicateOps = map[string]bool{
	"is_empty": true, "is_not_empty": true, "equals": true, "not_equals": true,
	"is_true": true, "is_false": true, "one_of": true, "ref_is_sentinel": true,
	"greater_than": true, "less_than": true,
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

// searchActionKinds is the closed set of search-pattern verbs. They are a
// SEPARATE set from restActionKinds on purpose: the rest verbs are already
// mounted by the wire's list/detail/submit callers, so listing them as
// mounted here would be true; the search verbs were not mounted by anything,
// and folding them into restActionKinds would have written a client artifact
// with no search caller while declaring the entry mounted (impl-44 §4 R1).
// Now that this file derives a caller for each of them, they are mounted by
// name, and the API client gets one exported function per verb.
var searchActionKinds = map[string]bool{
	"search_list": true, "list_saved_views": true, "create_saved_view": true,
	"update_saved_view": true, "delete_saved_view": true, "run_saved_view": true,
}

// The search verbs' caller prefixes are this frontend target's
// overlays/registry.yaml action_methods (search, listSavedViews,
// createSavedView, ...). They are resolved through the registry rather than
// copied here: the vue and vue-cap targets own the client callers, and a
// backend target's own action_methods names its controller methods instead
// (templates/laravel/overlays/registry.yaml: savedViews / storeSavedView /
// ...). The two tables are separate facts and are not promised to be alike.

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
// no language: the caller shape (whether an id argument precedes the payload)
// is derived from the path the contract composed.
//
// It resolves no target vocabulary either. A role-only entry's text used to
// be resolved here, which charged every target for a spelling — including
// the ones whose templates mount no entry at all — because this derivation
// is shared. The key is recorded instead and resolved at the mount point.
// The one thing it does consult is the frontend target's action_methods, and
// only for the search verbs: those callers have no business-declared name, so
// their prefixes are the target's registry entries (see searchActionCaller).
func frontAction(entity string, a wire.ActionShape, reg *OverlayRegistry, transportURL func(string) string) (FrontActionView, error) {
	verb, ok := clientVerbs[strings.ToUpper(a.Method)]
	if !ok {
		return FrontActionView{}, fmt.Errorf("entity %s: action %s declares method %q which no client caller spells", entity, a.Name, a.Method)
	}
	path := a.Path
	if transportURL != nil {
		path = transportURL(a.Path)
	}
	v := FrontActionView{
		Entity:         entity,
		Name:           a.Name,
		Kind:           a.Kind,
		Method:         verb,
		Path:           path,
		PathTS:         SpellJSPath(a.Route, path),
		RowAddressed:   a.Route.Member,
		SelectionParam: selectionParam(a),
		RowPayload:     rowPayload(a),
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
		// spelling of the role (target vocabulary, like its icons). Only
		// the key travels with the derived face; the text is resolved
		// where the entry is mounted.
		v.LabelKey = "export"
	case "search_list":
		fn, err := searchActionCaller(reg, entity, a.Kind)
		if err != nil {
			return FrontActionView{}, err
		}
		v.Function = fn
		// The search read IS a list read: the page's envelope (search,
		// filter, paging) is built once and aimed at the pattern's own
		// route. The call site therefore takes query params, not a body.
		v.QueryParams = true
	case "list_saved_views", "delete_saved_view":
		fn, err := searchActionCaller(reg, entity, a.Kind)
		if err != nil {
			return FrontActionView{}, err
		}
		v.Function = fn
	case "create_saved_view", "update_saved_view", "run_saved_view":
		fn, err := searchActionCaller(reg, entity, a.Kind)
		if err != nil {
			return FrontActionView{}, err
		}
		v.Function = fn
		// A view's definition is written on create and update, and a run
		// posts the filters it runs with.
		v.HasBody = true
	}
	pre, err := frontPreconditions(entity, a)
	if err != nil {
		return FrontActionView{}, err
	}
	v.Preconditions = pre
	// A collection-level entry (a command or an export) has no record in
	// scope: there is nothing on the page whose fields a predicate could be
	// read from. Projecting one there would compile a guard over an
	// identifier that does not exist, so it fails instead — the same refusal
	// the unmounted-kind check makes one layer up.
	if len(v.Preconditions) != 0 && a.Kind != "transition" {
		return FrontActionView{}, fmt.Errorf("entity %s: action %s (kind %s) carries %d projectable preconditions but the frontend mounts it as a collection-level entry with no record to read them from", entity, a.Name, a.Kind, len(v.Preconditions))
	}
	if v.LabelKey == "" {
		v.Label = a.Name
	}
	return v, nil
}

// selectionParam returns the param of the action's `selection` binding —
// the request key that carries the row set the command was invoked on
// (RFC-0020 §4.1: `selection` is fixed as []id). Empty when the action
// binds nothing from the selection, which is the ordinary case: a crud
// verb or a transition addresses one record through its path, and an
// export takes no row set at all.
func selectionParam(a wire.ActionShape) string {
	for _, b := range a.Bindings {
		if b.From == "selection" && b.Param != "" {
			return b.Param
		}
	}
	return ""
}

// rowPayload returns the request keys a single row can fill for this
// action, or nil when the row cannot fill them all. The selection binding
// carries the row's id as a one-element row set — a batch command invoked
// on one record is still the batch command, because the L4 route is the
// collection's (RFC-0020 §4.3) — and a body binding that names a declared
// field carries that field off the row.
//
// A binding the row cannot fill makes the whole entry unmountable rather
// than mounted with a hole: a free-form body input (a `note` the user
// types, say) has no row value to send, and a command route carries no
// path segment for a `path` binding to read. Sending the rest anyway would
// be the silent-omission shape this surface must not have, so such a
// command mounts at the collection level only, where the page declares no
// value it does not have.
//
// The non-selection half is what CAP-023 guards at the declaration layer
// (a selection cannot be delivered to a single-value service input);
// nothing here delivers one anywhere but the selection's own key.
func rowPayload(a wire.ActionShape) []FrontPayloadEntry {
	if a.Kind != "command" || selectionParam(a) == "" {
		return nil
	}
	var out []FrontPayloadEntry
	for _, b := range a.Bindings {
		switch b.From {
		case "selection":
			out = append(out, FrontPayloadEntry{Key: b.Param, Selection: true})
		case "body":
			if b.Field == "" {
				return nil
			}
			out = append(out, FrontPayloadEntry{Key: b.Param, Field: b.Field})
		case "subject":
			// The subject is the caller, which the client never sends.
			continue
		default:
			// `path`: a command's route carries no id segment, so the
			// page has no value for it.
			return nil
		}
	}
	return out
}

// frontDisabledExpr compiles an action's projectable preconditions into the
// expression that is TRUE WHEN THE ENTRY MUST BE DISABLED — the negation of
// the predicate's conjunction, because the client has no runtime to evaluate
// the predicate and the template has no room for one (Jet carries no boolean
// algebra, B-5 §8.5).
//
// accessor names the target's field-accessor kind: the form page's reactive
// state, a list row. The accessor and predicate spellings are the target's
// data; this compiler owns only the operator set and the substitution. Empty
// preconditions yield an empty expression, which is what lets a page that
// gates nothing render the entry exactly as it did before this half existed.
func frontDisabledExpr(t *Target, entity string, a FrontActionView, accessor string) (string, error) {
	if len(a.Preconditions) == 0 {
		return "", nil
	}
	parts := make([]string, 0, len(a.Preconditions))
	for _, p := range a.Preconditions {
		expr, err := frontDisabledAtom(t, entity, a, p, accessor)
		if err != nil {
			return "", err
		}
		parts = append(parts, expr)
	}
	if len(parts) == 1 {
		return parts[0], nil
	}
	sep := t.Action.Disjunction.Separator
	wrap := t.Action.Disjunction.Wrap
	if sep == "" || wrap == "" {
		return "", fmt.Errorf("target %s declares no action.disjunction separator and wrap, but entity %s: action %s carries %d projectable preconditions; joining them is the target's spelling, not the compiler's",
			t.Name, entity, a.Name, len(parts))
	}
	return strings.ReplaceAll(wrap, "{terms}", strings.Join(parts, sep)), nil
}

// frontDisabledAtom spells one predicate as the expression that disables the
// entry. The operator's meaning is the compiler's closed set; the expression
// is the target's template, and the only work done here is substituting the
// field accessor, the escaped value literal, or the quoted one_of term list.
func frontDisabledAtom(t *Target, entity string, a FrontActionView, p FrontPrecondition, accessor string) (string, error) {
	if !frontPredicateOps[p.Op] {
		return "", fmt.Errorf("entity %s: action %s carries the precondition op %q, which is outside the closed predicate set the frontend compiles (an uncompiled op would silently admit every row)", entity, a.Name, p.Op)
	}
	read, err := t.AccessorExpr(accessor, p.Field)
	if err != nil {
		return "", fmt.Errorf("entity %s: action %s: %w", entity, a.Name, err)
	}
	tpl, err := t.PredicateExpr(p.Op)
	if err != nil {
		return "", fmt.Errorf("entity %s: action %s: %w", entity, a.Name, err)
	}
	expr := tpl
	switch p.Op {
	case "equals", "not_equals":
		value, err := frontPredicateValue(entity, a, p)
		if err != nil {
			return "", err
		}
		// The template supplies the quotes; the value is escaped for the
		// target's lexical boundary only.
		expr = strings.ReplaceAll(expr, "{value}", jsStr(value))
	case "one_of":
		if len(p.Values) == 0 {
			return "", fmt.Errorf("entity %s: action %s declares a one_of precondition with no values", entity, a.Name)
		}
		quoted := make([]string, 0, len(p.Values))
		for _, v := range p.Values {
			quoted = append(quoted, "'"+jsStr(v)+"'")
		}
		expr = strings.ReplaceAll(expr, "{terms}", strings.Join(quoted, ", "))
	case "greater_than", "less_than":
		value, err := frontPredicateValue(entity, a, p)
		if err != nil {
			return "", err
		}
		bound, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return "", fmt.Errorf("entity %s: action %s declares a %s precondition whose bound %q is not a number: %w", entity, a.Name, p.Op, value, err)
		}
		expr = strings.ReplaceAll(expr, "{value}", strconv.FormatFloat(bound, 'f', -1, 64))
	}
	// {read} is substituted last so no value or term can be mistaken for it.
	return strings.ReplaceAll(expr, "{read}", read), nil
}

// frontPredicateValue is the single declared value of a value-carrying
// predicate. A predicate that names no value has nothing to compare against,
// and the alternative is an expression comparing against undefined.
func frontPredicateValue(entity string, a FrontActionView, p FrontPrecondition) (string, error) {
	if len(p.Values) == 0 {
		return "", fmt.Errorf("entity %s: action %s declares a %s precondition with no value", entity, a.Name, p.Op)
	}
	return p.Values[0], nil
}

// frontPreconditions is the wire's projectable preconditions in the shape the
// expression compiler reads.
//
// The CEL form is the one form the wire withholds — it announces the
// degradation instead (EXPR-PROJ-002, RFC-0020 §6) — so its arrival here is
// not an error to raise but a fact already reported: it is skipped, and the
// entry it would have gated stays ungated. Any *other* form fails the render:
// a form this layer does not know is a wire that stopped honoring the rule,
// and compiling it would put semantics in front of the user that nothing
// announced as degraded.
func frontPreconditions(entity string, a wire.ActionShape) ([]FrontPrecondition, error) {
	var out []FrontPrecondition
	for _, p := range a.Preconditions {
		if p.Form == "expression" {
			continue
		}
		if p.Form != "predicate" {
			return nil, fmt.Errorf("entity %s: action %s carries a precondition of form %q, which the frontend can neither compile nor report as degraded (only the predicate form projects and the CEL form degrades)", entity, a.Name, p.Form)
		}
		out = append(out, FrontPrecondition{
			Field: p.Field, Op: p.Op, Values: append([]string(nil), p.Values...),
		})
	}
	return out, nil
}

// frontKindDisabled is the list page's half: the disabled expression of the
// entity's one contract of the named kind, read through the named accessor.
// Empty when the contract carries no precondition.
func frontKindDisabled(t *Target, entity string, shapes []wire.ActionShape, kind, accessor string) (string, error) {
	for _, a := range shapes {
		if a.Kind != kind {
			continue
		}
		pre, err := frontPreconditions(entity, a)
		if err != nil {
			return "", err
		}
		view := FrontActionView{Name: a.Name, Preconditions: pre}
		return frontDisabledExpr(t, entity, view, accessor)
	}
	return "", nil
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

// searchActionCaller spells a search verb's caller: the verb's prefix plus
// the host entity. The prefix is the frontend target's
// overlays/registry.yaml action_methods entry for the verb — the vue/vue-cap
// targets own the client's spelling, so a missing entry is a build failure
// rather than a silent fallback to the verb's IR name.
func searchActionCaller(reg *OverlayRegistry, entity, kind string) (string, error) {
	if reg == nil {
		return "", fmt.Errorf("entity %s: search verb %s has no overlay registry to resolve its caller prefix from", entity, kind)
	}
	prefix, err := reg.ActionMethod(kind, "overlays/registry.yaml")
	if err != nil {
		return "", fmt.Errorf("entity %s: search verb %s: %w", entity, kind, err)
	}
	return frontActionName(prefix, entity, ""), nil
}

// frontActions builds the entity's mounted action faces in wire order.
func frontActions(entity string, shapes []wire.ActionShape, reg *OverlayRegistry, transportURL func(string) string) ([]FrontActionView, error) {
	var out []FrontActionView
	for _, a := range shapes {
		if !frontActionKinds[a.Kind] && !searchActionKinds[a.Kind] {
			if restActionKinds[a.Kind] {
				continue
			}
			return nil, fmt.Errorf("entity %s: action %s declares kind %q, which is outside the action kind closed set the frontend mounts (a new kind must land a client-side handler with it, not pass through silently)", entity, a.Name, a.Kind)
		}
		v, err := frontAction(entity, a, reg, transportURL)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

// frontSearchActions filters the mounted faces down to the search-pattern
// verbs, in wire order. It selects from the faces frontActions built rather
// than deriving a second time, so the API client's search section and its
// generic action loop can never disagree.
func frontSearchActions(actions []FrontActionView) []FrontActionView {
	var out []FrontActionView
	for _, a := range actions {
		if searchActionKinds[a.Kind] {
			out = append(out, a)
		}
	}
	return out
}

// frontEntityActions builds the entity's mounted action faces, requiring
// that the wire composes some for it. Every entity a page or an API client
// serves is a crud host, and crud always derives at least the list contract;
// an entity the action face knows nothing about would render a page whose
// row entries came from nowhere, which is the silent-degradation shape the
// wire discipline forbids.
func frontEntityActions(entity string, actions map[string][]wire.ActionShape, reg *OverlayRegistry, transportURL func(string) string) ([]FrontActionView, error) {
	shapes, ok := actions[entity]
	if !ok {
		return nil, fmt.Errorf("entity %s has no action contracts in the wire contract; the row entries are the action contract's, so the render has no source for them", entity)
	}
	return frontActions(entity, shapes, reg, transportURL)
}

// frontRowCommands returns the entity's commands the page may mount once
// per row: the selection-bound ones whose every binding a row can fill
// (rowPayload). The selection binding is what makes a command row
// addressable — a batch command invoked on one record is the batch command
// with a one-element row set — and a command that binds no selection has
// no row fact to send at all.
func frontRowCommands(actions []FrontActionView) []FrontActionView {
	var out []FrontActionView
	for _, a := range actions {
		if a.Kind == "command" && len(a.RowPayload) != 0 {
			out = append(out, a)
		}
	}
	return out
}

// rejectGatedKind refuses a contract kind the page mounts with no record in
// scope but that carries projectable preconditions. A predicate the client
// cannot read is a gate that silently disappears, which is the one failure
// shape this surface must not have — so it is reported instead.
func rejectGatedKind(entity string, shapes []wire.ActionShape, kind string) error {
	for _, a := range shapes {
		if a.Kind != kind || len(a.Preconditions) == 0 {
			continue
		}
		return fmt.Errorf("entity %s: action %s (kind %s) carries %d projectable preconditions but the page mounts it with no record in scope to read them from", entity, a.Name, kind, len(a.Preconditions))
	}
	return nil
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
