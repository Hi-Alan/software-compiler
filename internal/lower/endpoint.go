package lower

import (
	"sort"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/naming"
	"github.com/Alan/SoftwareCompiler/internal/tir2"
)

// compositeTypes are the BIR 0.3 field type system members whose physical
// decomposition lowers in S3a-4 (S3-0 §7.4.3 batch table). The acceptance
// samples of this batch declare none of them; a declared one is pended, never
// silently dropped.
var compositeTypes = map[string]bool{
	"decimal": true, "money": true, "quantity": true, "address": true,
}

// lowerEndpoint lowers one entity's endpoints (the crud recipe emits one rest
// resource endpoint per entity; the shape is whatever CapIR carries). The
// validation set is the form_request carrier; the rest are the controller /
// routes / policy / current_subject / soft_delete carriers.
func (l *lowering) lowerEndpoint(ec *capir.EntityCapabilities, in *capir.EntityInput) []tir2.Endpoint {
	out := make([]tir2.Endpoint, 0, len(ec.Endpoints))
	for _, ep := range ec.Endpoints {
		out = append(out, l.lowerOneEndpoint(ec, in, ep))
	}
	return out
}

func (l *lowering) lowerOneEndpoint(ec *capir.EntityCapabilities, in *capir.EntityInput, ep capir.EndpointCap) tir2.Endpoint {
	out := tir2.Endpoint{
		Resource:    ep.Resource,
		Style:       ep.Style,
		Path:        ep.Path,
		Parameter:   ep.Parameter,
		Actions:     append([]string(nil), ep.Actions...),
		Validation:  l.validation(ec, in),
		Computed:    expressionRules(ec.Computed),
		Constraints: expressionRules(ec.Constraints),
	}
	search, searchFields := listSearch(ec)
	out.Search = search
	out.SearchFields = searchFields
	out.Permissions = permissionPolicy(ec.Permissions)

	// Lookup catalogs protect sentinel rows on their maintenance endpoints:
	// no delete, no rename of the display column.
	if ec.CatalogRole != "" {
		if sf := l.field(in, ec.SentinelField); sf != nil {
			out.SentinelColumn = columnFor(sf)
		}
		if df := l.field(in, ec.DisplayField); df != nil {
			out.ProtectedColumn = columnFor(df)
		}
	}

	// v1 equivalence (S3-0 §7.3 分页 envelope row): every list action serves a
	// paginated envelope. Declared caps ride along; undeclared ones are the
	// target vocabulary's defaults.
	for _, a := range ep.Actions {
		if a == "list" {
			out.Pagination = &tir2.Pagination{
				Mode:        "page",
				DefaultSize: ec.DefaultPageSize,
				MaxSize:     ec.MaxPageSize,
			}
			break
		}
	}
	// Independent transition routes (v1 shape: POST {path}/{param}/transitions/
	// {action}); the machine is the entity's Backend.Transitions entry. The
	// lifecycle's enforcement side rides the same marker (S3a-2): terminal
	// states deny update/delete through the endpoint's structured guard, and
	// the field rules narrow the update contract per state (GAP-006 closed on
	// the v2 side).
	if lc := ec.Lifecycle; lc != nil {
		out.Transitions = true
		if lc.TerminalState {
			out.Guards = append(out.Guards, tir2.Guard{
				Kind:       "terminal_state_deny",
				Actions:    []string{"update", "delete"},
				StateField: lc.Field,
				States:     append([]string(nil), lc.TerminalStates...),
			})
		}
		out.StateRules = stateRules(lc.FieldRules)
	}
	return out
}

// stateRules converts the lifecycle field-rule map into the endpoint's
// per-state write contract, sorted by state for determinism. A state whose
// rule lists are both empty carries no semantics and is skipped.
func stateRules(in map[string]capir.LifecycleStateFieldRules) []tir2.StateRule {
	if len(in) == 0 {
		return nil
	}
	states := make([]string, 0, len(in))
	for state := range in {
		states = append(states, state)
	}
	sort.Strings(states)
	out := make([]tir2.StateRule, 0, len(states))
	for _, state := range states {
		rules := in[state]
		if len(rules.Editable) == 0 && len(rules.Required) == 0 {
			continue
		}
		out = append(out, tir2.StateRule{
			State:    state,
			Editable: append([]string(nil), rules.Editable...),
			Required: append([]string(nil), rules.Required...),
		})
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// validation builds the create/update constraint sets from the input
// contract's field table. The rules mirror the v1 field-constraint builder:
// computed and principal fields take no client rules; composite types are
// S3a-4 and pended; the lifecycle state field keeps its ordinary rules (the
// direct-update rejection lives on the controller side, keyed by the
// endpoint's Transitions marker).
func (l *lowering) validation(ec *capir.EntityCapabilities, in *capir.EntityInput) tir2.EndpointValidation {
	var create, update []tir2.FieldConstraints
	// revealConstraints maps a reveal field to its conditional-required
	// constraints, triggered when the sibling reference selects a sentinel row.
	reveal := map[string][]tir2.Constraint{}
	for i := range in.Fields {
		f := &in.Fields[i]
		if f.Computed != "" || f.Type == "principal" {
			continue
		}
		if compositeTypes[f.Type] {
			l.pend["field-types:composite"] = true
			continue
		}
		cs := l.fieldConstraints(ec, in, f)
		create = append(create, tir2.FieldConstraints{Field: f.Name, Constraints: cs})
		update = append(update, tir2.FieldConstraints{Field: f.Name, Constraints: append([]tir2.Constraint(nil), cs...)})
		if f.Type == "reference" && f.Reference != nil && f.Reference.RevealField != "" {
			cc := tir2.Constraint{
				Kind:      "conditional_required",
				DependsOn: f.Name,
				When:      "sentinel",
			}
			// Carry the catalog table + sentinel column so the backend can
			// enforce the rule server-side (query the selected row).
			if target := l.byName[f.Reference.Target]; target != nil {
				if tec := l.capEntity(f.Reference.Target); tec != nil && tec.SentinelField != "" {
					if sf := l.field(target, tec.SentinelField); sf != nil {
						cc.Table = naming.TableName(f.Reference.Target)
						cc.Column = columnFor(sf)
					}
				}
			}
			reveal[f.Reference.RevealField] = append(reveal[f.Reference.RevealField], cc)
		}
	}
	for i := range create {
		if cs, ok := reveal[create[i].Field]; ok {
			create[i].Constraints = append(create[i].Constraints, cs...)
			update[i].Constraints = append(update[i].Constraints, cs...)
		}
	}
	return tir2.EndpointValidation{Create: create, Update: update}
}

// fieldConstraints is one field's structured rule set (the D1 structured
// side: these closed-set kinds feed the server 422 rules and can feed the
// client's required state — no CEL involved).
func (l *lowering) fieldConstraints(ec *capir.EntityCapabilities, in *capir.EntityInput, f *capir.InputField) []tir2.Constraint {
	var out []tir2.Constraint
	if f.Required {
		out = append(out, tir2.Constraint{Kind: "required"})
	}
	if f.Unique {
		out = append(out, tir2.Constraint{
			Kind:   "unique",
			Table:  naming.TableName(ec.Entity),
			Column: columnFor(f),
		})
	}
	switch f.Type {
	case "string":
		out = append(out, tir2.Constraint{Kind: "string", Max: 255})
	case "enum":
		out = append(out, tir2.Constraint{Kind: "enum", Values: append([]string(nil), f.Values...)})
	case "integer":
		out = append(out, tir2.Constraint{Kind: "integer"})
	case "boolean":
		// boolean stored as integer 0/1; no extra constraint beyond required.
	case "reference":
		out = append(out,
			tir2.Constraint{Kind: "integer"},
			tir2.Constraint{Kind: "exists", Table: naming.TableName(f.Reference.Target), Column: "id"},
		)
	default:
		out = append(out, tir2.Constraint{Kind: "string", Max: 255})
	}
	return out
}

// listSearch reads the list page's keyword-search surface (the v1 fallback
// chain: Search names one field, SearchFields names several; the target uses
// the first non-empty one).
func listSearch(ec *capir.EntityCapabilities) (string, []string) {
	for _, page := range ec.Pages {
		if page.Kind == "list" {
			return page.Search, append([]string(nil), page.SearchFields...)
		}
	}
	return "", nil
}

// expressionRules copies the CEL rules, dropping provenance (D4: tir2 nodes
// do not embed SourceRefs; CapIR keeps the full trace).
func expressionRules(in []capir.ExpressionRule) []tir2.ExpressionRule {
	if len(in) == 0 {
		return nil
	}
	out := make([]tir2.ExpressionRule, 0, len(in))
	for _, rule := range in {
		out = append(out, tir2.ExpressionRule{
			Kind: rule.Kind, Field: rule.Field, Expression: rule.Expression,
			Type: rule.Type, Params: rule.Params, Message: rule.Message,
		})
	}
	return out
}

// permissionPolicy copies the object/action × role policy (provenance stays
// in CapIR, D4).
func permissionPolicy(in *capir.PermissionPolicy) *tir2.PermissionPolicy {
	if in == nil {
		return nil
	}
	out := &tir2.PermissionPolicy{
		OwnershipField:   in.OwnershipField,
		OwnershipActions: append([]string(nil), in.OwnershipActions...),
	}
	for _, role := range in.Roles {
		r := tir2.RoleGrant{Role: role.Role}
		for _, action := range role.Actions {
			r.Actions = append(r.Actions, tir2.ActionGrant{Action: action.Action, Scope: action.Scope})
		}
		out.Roles = append(out.Roles, r)
	}
	return out
}
