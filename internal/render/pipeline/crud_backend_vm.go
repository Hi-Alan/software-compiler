package pipeline

import (
	"fmt"
	"sort"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/tir"
)

type viewModel struct {
	App            tir.AppMeta
	Tables         []migTable
	Models         []modelVM
	Controllers    []controllerVM
	Routes         []routeVM
	Requests       []formRequestVM
	APIResources   []apiResourceVM
	HasPermissions bool
}

type migTable struct {
	Name        string
	Columns     []migColumn
	Indexes     []tir.Index
	ColumnsBody string
}

type migColumn struct {
	Name       string
	Type       string
	Nullable   bool
	Scale      int
	Max        int
	EnumValues []string
	FKTable    string
	OnDelete   string
}

// constDefaultVM is a system-managed satellite column (money currency /
// quantity unit, RFC-0015): the model fills it on create and it stays out
// of the fillable list.
type constDefaultVM struct {
	Column string
	Value  string
}

type modelVM struct {
	Name      string
	Table     string
	Fillable  []string
	Casts     map[string]string
	Defaults  []constDefaultVM
	Relations []modelRelationVM
}

type modelRelationVM struct {
	Name  string
	Type  string
	Model string
	FK    string
}

type controllerVM struct {
	Name        string
	Model       string
	Parameter   string
	FieldMaps   []fieldMap
	SearchCol   string
	HasSearch   bool
	Actions     []string
	MethodsBody string
	HasList     bool
	HasCreate   bool
	HasGet      bool
	HasUpdate   bool
	HasDelete   bool
	// Sentinel row protection (lookup catalogs). When SentinelCol is set,
	// destroy() rejects sentinel rows and update() rejects renaming
	// ProtectedCol on sentinel rows.
	SentinelCol            string // sentinel column name, empty when not a catalog
	ProtectedCol           string // protected display column name
	Computed               []expressionRuleVM
	Constraints            []expressionRuleVM
	Lifecycle              *lifecycleVM
	Permissions            *permissionVM
	HasRules               bool
	HasValidationException bool
}

type expressionRuleVM struct {
	Field      string
	Expression string
	Type       string
	Params     string
	Message    string
	Key        string
}

// phpParamMap renders the field->scalar-type map as a PHP array literal
// ('name' => 'int', ...) so the generated CelEvaluator call can coerce each
// CEL variable to its declared type before evaluation.
func phpParamMap(params map[string]string) string {
	if len(params) == 0 {
		return ""
	}
	parts := make([]string, 0, len(params))
	for name, typ := range params {
		parts = append(parts, fmt.Sprintf("'%s' => '%s'", name, typ))
	}
	sort.Strings(parts)
	return strings.Join(parts, ", ")
}

type lifecycleVM struct {
	Field       string
	Initial     string
	Transitions []tir.Transition
}

type permissionVM struct {
	OwnershipField   string
	OwnershipActions []string
	Roles            []tir.RoleGrant
}

type fieldMap struct {
	From string
	To   string
}

type routeVM struct {
	Path          string
	Controller    string
	Parameter     string
	Only          []string
	HasTransition bool
}

type formRequestVM struct {
	Name   string
	Entity string
	Action string
	Rules  []validationRuleVM
}

type validationRuleVM struct {
	Field     string
	RulesBody string
}

type apiResourceVM struct {
	Name   string
	Fields []apiResourceFieldVM
}

type apiResourceFieldVM struct {
	JSON string
	Attr string
}

func buildViewModel(backend *tir.BackendIR) *viewModel {
	vm := &viewModel{App: backend.App}
	for _, t := range backend.Schema.Tables {
		vm.Tables = append(vm.Tables, toMigTable(t))
	}
	for _, r := range backend.Resources {
		vm.Models = append(vm.Models, toModel(r))
		vm.APIResources = append(vm.APIResources, toAPIResource(r))
	}
	return vm
}

func toMigTable(t tir.Table) migTable {
	out := migTable{Name: t.Name, Indexes: t.Indexes}
	for _, c := range t.Columns {
		mc := migColumn{Name: c.Name, Nullable: c.Nullable, EnumValues: c.EnumValues, Scale: c.Scale, Max: c.Max}
		switch c.Type {
		case "id":
			mc.Type = "id"
		case "integer":
			mc.Type = "integer"
		case "decimal":
			mc.Type = "decimal"
		case "reference":
			mc.Type = "foreignId"
			mc.FKTable = c.RefTable
			mc.OnDelete = c.OnDelete
		case "enum":
			mc.Type = "enum"
		case "timestamp":
			mc.Type = "timestamp"
		default:
			mc.Type = "string"
		}
		out.Columns = append(out.Columns, mc)
	}
	return out
}

func toModel(r tir.Resource) modelVM {
	m := modelVM{
		Name:  r.Name,
		Table: r.Table,
		Casts: map[string]string{},
	}
	for _, f := range r.Fields {
		if f.Type == "id" || f.Type == "timestamp" {
			continue
		}
		if f.ConstValue != "" {
			m.Defaults = append(m.Defaults, constDefaultVM{Column: f.Column, Value: f.ConstValue})
			continue
		}
		m.Fillable = append(m.Fillable, f.Column)
		if f.Type == "enum" {
			m.Casts[f.Column] = "string"
		}
	}
	for _, rel := range r.Relations {
		switch rel.Kind {
		case "collection":
			m.Relations = append(m.Relations, modelRelationVM{
				Name:  rel.Name,
				Type:  "hasMany",
				Model: rel.Target,
				FK:    rel.FK,
			})
		case "reference":
			m.Relations = append(m.Relations, modelRelationVM{
				Name:  rel.Name,
				Type:  "belongsTo",
				Model: rel.Target,
				FK:    rel.FK,
			})
		}
	}
	return m
}

func toController(ep tir.Endpoint, res tir.Resource) controllerVM {
	c := controllerVM{
		Name:         ep.Resource + "Controller",
		Model:        ep.Resource,
		Parameter:    ep.Parameter,
		Actions:      append([]string(nil), ep.Actions...),
		SentinelCol:  ep.SentinelColumn,
		ProtectedCol: ep.ProtectedColumn,
	}
	for _, rule := range ep.Computed {
		c.Computed = append(c.Computed, expressionRuleVM{
			Field: rule.Field, Expression: rule.Expression, Type: rule.Type,
			Params: phpParamMap(rule.Params), Key: rule.Field,
		})
	}
	for _, rule := range ep.Constraints {
		key := rule.Field
		if key == "" {
			key = "_invariant"
		}
		c.Constraints = append(c.Constraints, expressionRuleVM{
			Field: rule.Field, Expression: rule.Expression, Type: rule.Type,
			Params: phpParamMap(rule.Params), Message: rule.Message, Key: key,
		})
	}
	if ep.Lifecycle != nil {
		c.Lifecycle = &lifecycleVM{
			Field: ep.Lifecycle.Field, Initial: ep.Lifecycle.Initial,
			Transitions: append([]tir.Transition(nil), ep.Lifecycle.Transitions...),
		}
	}
	if ep.Permissions != nil {
		c.Permissions = &permissionVM{
			OwnershipField:   ep.Permissions.OwnershipField,
			OwnershipActions: append([]string(nil), ep.Permissions.OwnershipActions...),
			Roles:            append([]tir.RoleGrant(nil), ep.Permissions.Roles...),
		}
	}
	c.HasRules = len(c.Computed) != 0 || len(c.Constraints) != 0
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
		}
	}
	for _, f := range res.Fields {
		if f.Name != f.Column {
			c.FieldMaps = append(c.FieldMaps, fieldMap{From: f.Name, To: f.Column})
		}
		if !c.HasSearch && f.Name == ep.Search {
			c.SearchCol = f.Column
			c.HasSearch = true
		}
	}
	return c
}

func toFormRequest(ep tir.Endpoint, action string, fields []tir.FieldConstraints) formRequestVM {
	prefix := "Store"
	if action == "update" {
		prefix = "Update"
	}
	return formRequestVM{
		Name:   prefix + ep.Resource + "Request",
		Entity: ep.Resource,
		Action: action,
	}
}

func toAPIResource(r tir.Resource) apiResourceVM {
	out := apiResourceVM{Name: r.Name + "Resource"}
	for _, f := range r.Fields {
		out.Fields = append(out.Fields, apiResourceFieldVM{JSON: f.Name, Attr: f.Column})
	}
	return out
}

func hasAction(actions []string, want string) bool {
	for _, a := range actions {
		if a == want {
			return true
		}
	}
	return false
}

func findModelVM(vm *viewModel, name string) *modelVM {
	for i := range vm.Models {
		if vm.Models[i].Name == name {
			return &vm.Models[i]
		}
	}
	return nil
}

func columnTypes(cols []migColumn) []string {
	out := make([]string, len(cols))
	for i, c := range cols {
		out[i] = c.Type
	}
	return out
}

func constraintKinds(fields []tir.FieldConstraints) []string {
	var out []string
	seen := map[string]bool{}
	for _, f := range fields {
		for _, c := range f.Constraints {
			if !seen[c.Kind] {
				seen[c.Kind] = true
				out = append(out, c.Kind)
			}
		}
	}
	return out
}
