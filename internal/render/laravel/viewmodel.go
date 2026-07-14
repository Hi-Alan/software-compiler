package laravel

import (
	"fmt"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// Laravel-specific view models derived from portable BackendIR.

type viewModel struct {
	App          tir.AppMeta
	Tables       []migTable
	Models       []modelVM
	Controllers  []controllerVM
	Routes       []routeVM
	Requests     []formRequestVM
	APIResources []apiResourceVM
}

type migTable struct {
	Name    string
	Columns []migColumn
	Indexes []tir.Index
}

type migColumn struct {
	Name       string
	Type       string // string | enum | foreignId | timestamp | id
	Nullable   bool
	EnumValues []string
	FKTable    string
}

type modelVM struct {
	Name      string
	Table     string
	Fillable  []string
	Casts     map[string]string
	Relations []modelRelationVM
}

type modelRelationVM struct {
	Name  string
	Type  string // hasMany | belongsTo
	Model string
	FK    string
}

type controllerVM struct {
	Name       string
	Model      string
	Parameter  string
	FieldMaps  []fieldMap // semantic → physical for create/update
	SearchCol  string
}

type fieldMap struct {
	From string
	To   string
}

type routeVM struct {
	Path       string
	Controller string
	Parameter  string
	Only       []string
}

type formRequestVM struct {
	Name   string
	Entity string
	Action string
	Rules  []validationRuleVM
}

type validationRuleVM struct {
	Field string
	Rules []string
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
	resByName := map[string]tir.Resource{}
	for _, r := range backend.Resources {
		resByName[r.Name] = r
	}

	for _, t := range backend.Schema.Tables {
		vm.Tables = append(vm.Tables, toMigTable(t))
	}

	for _, r := range backend.Resources {
		vm.Models = append(vm.Models, toModel(r))
		vm.APIResources = append(vm.APIResources, toAPIResource(r))
	}

	for _, ep := range backend.Endpoints {
		res := resByName[ep.Resource]
		ctrlName := ep.Resource + "Controller"
		vm.Controllers = append(vm.Controllers, toController(ep, res))
		vm.Routes = append(vm.Routes, routeVM{
			Path:       ep.Path,
			Controller: ctrlName,
			Parameter:  ep.Parameter,
			Only:       mapActionsToLaravel(ep.Actions),
		})
		vm.Requests = append(vm.Requests,
			toFormRequest(ep, "store", ep.Validation.Create),
			toFormRequest(ep, "update", ep.Validation.Update),
		)
	}

	return vm
}

func toMigTable(t tir.Table) migTable {
	out := migTable{Name: t.Name, Indexes: t.Indexes}
	for _, c := range t.Columns {
		mc := migColumn{Name: c.Name, Nullable: c.Nullable, EnumValues: c.EnumValues}
		switch c.Type {
		case "id":
			mc.Type = "id"
		case "reference":
			mc.Type = "foreignId"
			mc.FKTable = c.RefTable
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
		Name:      ep.Resource + "Controller",
		Model:     ep.Resource,
		Parameter: ep.Parameter,
		SearchCol: "name",
	}
	for _, f := range res.Fields {
		if f.Name != f.Column {
			c.FieldMaps = append(c.FieldMaps, fieldMap{From: f.Name, To: f.Column})
		}
	}
	return c
}

func toFormRequest(ep tir.Endpoint, action string, fields []tir.FieldConstraints) formRequestVM {
	prefix := "Store"
	if action == "update" {
		prefix = "Update"
	}
	req := formRequestVM{
		Name:   prefix + ep.Resource + "Request",
		Entity: ep.Resource,
		Action: action,
	}
	for _, fc := range fields {
		req.Rules = append(req.Rules, validationRuleVM{
			Field: fc.Field,
			Rules: constraintsToLaravel(fc.Constraints),
		})
	}
	return req
}

func constraintsToLaravel(cs []tir.Constraint) []string {
	hasRequired := false
	for _, c := range cs {
		if c.Kind == "required" {
			hasRequired = true
			break
		}
	}
	var rules []string
	if hasRequired {
		rules = append(rules, "required")
	} else {
		rules = append(rules, "nullable")
	}
	for _, c := range cs {
		switch c.Kind {
		case "required":
			// already handled
		case "string":
			rules = append(rules, "string")
			if c.Max > 0 {
				rules = append(rules, fmt.Sprintf("max:%d", c.Max))
			}
		case "enum":
			rules = append(rules, "string", "in:"+strings.Join(c.Values, ","))
		case "integer":
			rules = append(rules, "integer")
		case "exists":
			rules = append(rules, fmt.Sprintf("exists:%s,%s", c.Table, c.Column))
		}
	}
	return rules
}

func toAPIResource(r tir.Resource) apiResourceVM {
	out := apiResourceVM{Name: r.Name + "Resource"}
	for _, f := range r.Fields {
		out.Fields = append(out.Fields, apiResourceFieldVM{JSON: f.Name, Attr: f.Column})
	}
	return out
}

func mapActionsToLaravel(actions []string) []string {
	m := map[string]string{
		"list":   "index",
		"create": "store",
		"get":    "show",
		"update": "update",
		"delete": "destroy",
	}
	var out []string
	for _, a := range actions {
		if v, ok := m[a]; ok {
			out = append(out, v)
		}
	}
	return out
}
