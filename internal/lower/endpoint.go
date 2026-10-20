package lower

import (
	"fmt"
	"sort"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/naming"
	"github.com/Alan/SoftwareCompiler/internal/projection"
	"github.com/Alan/SoftwareCompiler/internal/routepath"
	"github.com/Alan/SoftwareCompiler/internal/tir"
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
func (l *lowering) lowerEndpoint(ec *capir.EntityCapabilities, in *capir.EntityInput, authz *entityAuthz) ([]tir.Endpoint, error) {
	// One route fact per endpoint/page: Path must be exactly the semantic
	// RoutePath spelling. This is the gate that keeps a producer from
	// re-introducing route punctuation without stating what it means.
	if err := ec.ValidateRoutes(); err != nil {
		return nil, err
	}
	out := make([]tir.Endpoint, 0, len(ec.Endpoints))
	for _, ep := range ec.Endpoints {
		one, err := l.lowerOneEndpoint(ec, in, ep, authz, l.dp[ec.Entity])
		if err != nil {
			return nil, err
		}
		// The export projection rides the entity's resource endpoint (S5-B):
		// one collection-level route beside the resource's own.
		if ec.ImportExport != nil && ec.ImportExport.Export != nil {
			exp, err := l.lowerExport(ec, in, authz, l.dp[ec.Entity], ep.Path)
			if err != nil {
				return nil, err
			}
			one.Export = exp
		}
		out = append(out, one)
	}
	return out, nil
}

func (l *lowering) lowerOneEndpoint(ec *capir.EntityCapabilities, in *capir.EntityInput, ep capir.EndpointCap, authz *entityAuthz, dp *projection.EntityProjection) (tir.Endpoint, error) {
	route := ep.Route
	if route.IsZero() {
		// Legacy in-memory CapIR built before the carrier existed: the
		// spelling has no punctuation (ValidateRoutes guarantees it), so the
		// route is a collection.
		route = routepath.Collection(ep.Path)
	}
	out := tir.Endpoint{
		Resource:    ep.Resource,
		Style:       ep.Style,
		Path:        ep.Path,
		Route:       route,
		Parameter:   ep.Parameter,
		Actions:     append([]string(nil), ep.Actions...),
		Validation:  l.validation(ec, in, authz),
		Computed:    expressionRules(ec.Computed),
		Constraints: expressionRules(ec.Constraints),
	}
	search, searchFields := listSearch(ec)
	// A search column over a cropped field is a column the response never
	// carries — the v1 rule filters the search surface by the same set as the
	// shape (S3a-3 aligns the v2 lowering with it).
	if authz.Cropped[search] {
		search = ""
	}
	searchFields = withoutCropped(searchFields, authz.Cropped)
	out.Search = search
	out.SearchFields = searchFields
	out.Permissions = permissionPolicy(ec.Permissions)
	// The separation-of-duties pairs ride the entity's rbac projection onto
	// its serving endpoints.
	if ec.SoDConstraints != nil {
		for _, pair := range ec.SoDConstraints.ConflictsWith {
			out.SoD = append(out.SoD, tir.SoDPair{RoleA: pair.RoleA, RoleB: pair.RoleB})
		}
	}
	// The record-level row grants (org-scope / sharing, S3a-3).
	out.RowGrants = append([]tir.RowGrant(nil), authz.RowGrants...)
	// The multi-company partition policy (S3a-3): mirror of the v1
	// attachMultiCompanyPartitions shape. Shared definitions carry no
	// per-record partition enforcement; otherwise the dimensions and their
	// columns ride with create-injection marked.
	if mc := ec.MultiCompany; mc != nil {
		if mc.SharedDefinition {
			out.Partition = &tir.PartitionPolicy{SharedDefinition: true}
		} else {
			p := &tir.PartitionPolicy{InjectOnCreate: true}
			for _, dim := range mc.PartitionDimensions {
				p.PartitionFields = append(p.PartitionFields, dim)
				if f := l.field(in, dim); f != nil {
					p.PartitionColumns = append(p.PartitionColumns, columnFor(f))
				}
			}
			if len(p.PartitionColumns) > 0 {
				p.PrimaryPartitionColumn = p.PartitionColumns[0]
			}
			out.Partition = p
		}
	}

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

	// The request surface and the pagination envelope come from the DP's L3
	// ruling (S3c): the whitelists and the caps are derived once by the
	// projection pass and copied here — the lowering never re-derives them.
	// A list action without a DP request surface is a pipeline ordering bug,
	// reported, never silently filled from the schema.
	for _, a := range ep.Actions {
		if a != "list" {
			continue
		}
		if dp == nil || dp.Pagination == nil {
			return tir.Endpoint{}, fmt.Errorf("lower: endpoint %s serves list but entity %q has no data-projection request surface", ep.Path, ec.Entity)
		}
		out.Requests = &tir.RequestSurface{
			FilterKeys: append([]string(nil), dp.FilterKeys...),
			QueryKeys:  append([]string(nil), dp.QueryKeys...),
			Sortable:   append([]string(nil), dp.Sortable...),
			SearchKeys: append([]string(nil), dp.SearchKeys...),
		}
		out.Pagination = &tir.Pagination{
			Mode:          dp.Pagination.Mode,
			DefaultSize:   dp.Pagination.DefaultSize,
			MaxSize:       dp.Pagination.MaxSize,
			StableSortKey: dp.Pagination.StableSortKey,
		}
		break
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
			out.Guards = append(out.Guards, tir.Guard{
				Kind:       "terminal_state_deny",
				Actions:    []string{"update", "delete"},
				StateField: lc.Field,
				States:     append([]string(nil), lc.TerminalStates...),
			})
		}
		out.StateRules = stateRules(lc.FieldRules)
	}
	// The ownership enforcement side (S3a-3): the guarded actions require the
	// record to belong to the current subject. This is the Guard closed set's
	// second family (ownership_deny) — the structural half of the policy
	// product; the role matrix itself rides Permissions.
	if perm := ec.Permissions; perm != nil && perm.OwnershipField != "" && len(perm.OwnershipActions) != 0 {
		out.Guards = append(out.Guards, tir.Guard{
			Kind:    "ownership_deny",
			Actions: append([]string(nil), perm.OwnershipActions...),
			Field:   perm.OwnershipField,
		})
	}
	return out, nil
}

// withoutCropped drops the cropped field names from a search whitelist.
func withoutCropped(fields []string, cropped map[string]bool) []string {
	if len(cropped) == 0 || len(fields) == 0 {
		return fields
	}
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		if cropped[f] {
			continue
		}
		out = append(out, f)
	}
	return out
}

// stateRules converts the lifecycle field-rule map into the endpoint's
// per-state write contract, sorted by state for determinism. A state whose
// rule lists are both empty carries no semantics and is skipped.
func stateRules(in map[string]capir.LifecycleStateFieldRules) []tir.StateRule {
	if len(in) == 0 {
		return nil
	}
	states := make([]string, 0, len(in))
	for state := range in {
		states = append(states, state)
	}
	sort.Strings(states)
	out := make([]tir.StateRule, 0, len(states))
	for _, state := range states {
		rules := in[state]
		if len(rules.Editable) == 0 && len(rules.Required) == 0 {
			continue
		}
		out = append(out, tir.StateRule{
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
// endpoint's Transitions marker). An authorization-cropped field carries
// `prohibited` on both write paths (S3a-3): a field no response could ever
// carry is not stored under a promise it will never be kept under. Emitting
// the ordinary rules for it is what makes the contradiction possible — the
// rule says the value is acceptable while the model says it is not, so the
// value would pass validation and then vanish at insert with the request
// reporting success. `prohibited` closes it in the only direction that
// cannot lose data: the request is refused and the client is told.
//
// Which fields those are is the DP's answer, not this pass's: see
// Projection.WriteRejectedFields. The mirror here is entityAuthz.Cropped,
// held to the DP's set by the authz differential test.
func (l *lowering) validation(ec *capir.EntityCapabilities, in *capir.EntityInput, authz *entityAuthz) tir.EndpointValidation {
	var create, update []tir.FieldConstraints
	// revealConstraints maps a reveal field to its conditional-required
	// constraints, triggered when the sibling reference selects a sentinel row.
	reveal := map[string][]tir.Constraint{}
	for i := range in.Fields {
		f := &in.Fields[i]
		if f.Computed != "" || f.Type == "principal" {
			continue
		}
		if authz.Cropped[f.Name] {
			// Sole constraint, on both paths: `nullable` must not be
			// prepended here (the field must be absent, not null), which is
			// the target-side rule the renderer's hasProhibited branch reads.
			cs := []tir.Constraint{{Kind: "prohibited"}}
			create = append(create, tir.FieldConstraints{Field: f.Name, Constraints: cs})
			update = append(update, tir.FieldConstraints{Field: f.Name, Constraints: append([]tir.Constraint(nil), cs...)})
			continue
		}
		if compositeTypes[f.Type] {
			for _, rules := range compositeConstraints(f) {
				create = append(create, rules)
				update = append(update, rules)
			}
			continue
		}
		cs := l.fieldConstraints(ec, in, f)
		create = append(create, tir.FieldConstraints{Field: f.Name, Constraints: cs})
		update = append(update, tir.FieldConstraints{Field: f.Name, Constraints: append([]tir.Constraint(nil), cs...)})
		if f.Type == "reference" && f.Reference != nil && f.Reference.RevealField != "" {
			cc := tir.Constraint{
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
	return tir.EndpointValidation{Create: create, Update: update}
}

// fieldConstraints is one field's structured rule set (the D1 structured
// side: these closed-set kinds feed the server 422 rules and can feed the
// client's required state — no CEL involved).
func (l *lowering) fieldConstraints(ec *capir.EntityCapabilities, in *capir.EntityInput, f *capir.InputField) []tir.Constraint {
	var out []tir.Constraint
	if f.Required {
		out = append(out, tir.Constraint{Kind: "required"})
	}
	if f.Unique {
		out = append(out, tir.Constraint{
			Kind:   "unique",
			Table:  naming.TableName(ec.Entity),
			Column: columnFor(f),
		})
	}
	switch f.Type {
	case "string":
		out = append(out, tir.Constraint{Kind: "string", Max: 255})
	case "enum":
		out = append(out, tir.Constraint{Kind: "enum", Values: append([]string(nil), f.Values...)})
	case "integer":
		out = append(out, tir.Constraint{Kind: "integer"})
	case "boolean":
		// boolean stored as integer 0/1; no extra constraint beyond required.
	case "date", "datetime":
		// RFC-0023 temporal types. The structured predicate set (D1) has no
		// temporal member, so neither emits a type-specific constraint — the
		// same accepted-but-inert posture `boolean` above takes. The default
		// arm below must not be used for them: it would assert a `string`
		// (max 255) predicate, a type claim this lowering has no authority to
		// make — the type fact rides the field itself (tir.Field.Type), and a
		// temporal predicate is the target vocabulary + D1 closed set's call.
	case "reference":
		out = append(out,
			tir.Constraint{Kind: "integer"},
			tir.Constraint{Kind: "exists", Table: naming.TableName(f.Reference.Target), Column: "id"},
		)
	default:
		// Defensive arm: the BIR field-type closed set is gated upstream
		// (validateFieldTypeParams), and every member is either cased above or
		// handled by the composite/principal skips in validation, so no
		// validated input reaches here. It is not the live temporal path.
		out = append(out, tir.Constraint{Kind: "string", Max: 255})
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

// expressionRules copies the CEL rules, dropping provenance (D4: tir nodes
// do not embed SourceRefs; CapIR keeps the full trace).
func expressionRules(in []capir.ExpressionRule) []tir.ExpressionRule {
	if len(in) == 0 {
		return nil
	}
	out := make([]tir.ExpressionRule, 0, len(in))
	for _, rule := range in {
		out = append(out, tir.ExpressionRule{
			Kind: rule.Kind, Name: rule.Name, Field: rule.Field, Expression: rule.Expression,
			Type: rule.Type, Params: rule.Params, Message: rule.Message,
		})
	}
	return out
}

// permissionPolicy copies the object/action × role policy, the ownership
// declaration (RequiredOwner / OwnershipTarget, S3a-3) and provenance stays
// in CapIR (D4).
func permissionPolicy(in *capir.PermissionPolicy) *tir.PermissionPolicy {
	if in == nil {
		return nil
	}
	out := &tir.PermissionPolicy{
		OwnershipField:   in.OwnershipField,
		OwnershipActions: append([]string(nil), in.OwnershipActions...),
	}
	// The ownership decision rides only policies that declare one: rbac-only
	// policies omit it rather than emitting a borrowed default. The target
	// check is the honest one: the pattern always fills OwnershipTarget (its
	// default User), so a non-empty target is the fingerprint that the
	// decision fields survived the pattern merge — a merged policy with an
	// empty target cannot distinguish a lost decision from a zero value.
	if in.OwnershipTarget != "" {
		out.RequiredOwner = &in.RequiredOwner
		out.OwnershipTarget = in.OwnershipTarget
	}
	for _, role := range in.Roles {
		r := tir.RoleGrant{Role: role.Role}
		for _, action := range role.Actions {
			r.Actions = append(r.Actions, tir.ActionGrant{Action: action.Action, Scope: action.Scope})
		}
		out.Roles = append(out.Roles, r)
	}
	return out
}
