package pass

import (
	"fmt"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// LowerOptions selects renderer names stamped onto Target IR.
type LowerOptions struct {
	BackendTarget  string
	FrontendTarget string
}

// LowerToTargetPass projects Business IR, Enrichment, and Capability IR into portable Target IR.
func LowerToTargetPass(doc *bir.Document, enr *Enrichment, cap *capir.Document, opts LowerOptions) (*tir.BackendIR, *tir.FrontendIR, error) {
	if opts.BackendTarget == "" {
		opts.BackendTarget = "laravel"
	}
	if opts.FrontendTarget == "" {
		opts.FrontendTarget = "vue-tdesign"
	}
	if enr == nil {
		return nil, nil, fmt.Errorf("enrichment is required")
	}
	if cap == nil {
		return nil, nil, fmt.Errorf("capability IR is required")
	}

	backend := &tir.BackendIR{
		Version: doc.Version,
		Target:  opts.BackendTarget,
		App:     tir.AppMeta{Name: doc.App.Name, Title: doc.App.Title},
	}
	frontend := &tir.FrontendIR{
		Version: doc.Version,
		Target:  opts.FrontendTarget,
		App:     tir.AppMeta{Name: doc.App.Name, Title: doc.App.Title},
	}

	entityByName := map[string]bir.Entity{}
	for _, e := range doc.Entities {
		entityByName[e.Name] = e
	}

	var tables []tir.Table

	for _, ec := range cap.Entities {
		e, ok := entityByName[ec.Entity]
		if !ok {
			return nil, nil, fmt.Errorf("capability IR references unknown entity %q", ec.Entity)
		}

		searchField := capabilitySearchField(ec)
		if ec.EmitSchema {
			table := buildTable(e, enr, searchField)
			tables = append(tables, table)
			backend.Resources = append(backend.Resources, buildResource(e, enr))
		}

		for _, ep := range ec.Endpoints {
			backend.Endpoints = append(backend.Endpoints, tir.Endpoint{
				Resource:   ep.Resource,
				Style:      ep.Style,
				Path:       ep.Path,
				Parameter:  ep.Parameter,
				Actions:    append([]string{}, ep.Actions...),
				Search:     searchField,
				Validation: buildValidation(e, enr),
			})
		}

		for _, api := range ec.APIs {
			frontend.Apis = append(frontend.Apis, tir.API{
				Name:   api.Name,
				Entity: api.Entity,
				Base:   api.Base,
			})
		}
		for _, menu := range ec.Menus {
			frontend.Menus = append(frontend.Menus, tir.Menu{
				Title: menu.Title,
				Path:  menu.Path,
				Icon:  menu.Icon,
			})
		}
		for _, page := range ec.Pages {
			frontend.Pages = append(frontend.Pages, projectPage(page, e, entityByName))
		}
	}

	ordered, err := orderTablesByFK(tables)
	if err != nil {
		return nil, nil, err
	}
	backend.Schema.Tables = ordered

	return backend, frontend, nil
}

func projectPage(page capir.PageCap, e bir.Entity, entityByName map[string]bir.Entity) tir.Page {
	out := tir.Page{
		Kind:   page.Kind,
		Entity: page.Entity,
		Label:  page.Label,
		Path:   page.Path,
		API:    page.API,
		Search: page.Search,
	}
	for _, colName := range page.ListColumns {
		f := findField(e, colName)
		if f == nil {
			continue
		}
		out.Columns = append(out.Columns, tir.PageCol{
			Name:  f.Name,
			Label: fieldLabel(*f),
			Type:  f.Type,
		})
	}
	for _, fname := range page.FormFields {
		f := findField(e, fname)
		if f == nil {
			continue
		}
		pf := tir.PageField{
			Name:     f.Name,
			Label:    fieldLabel(*f),
			Type:     f.Type,
			Required: f.Required,
			Values:   f.Values,
		}
		if f.Type == "reference" {
			pf.TargetAPI = ResourcePath(f.Target)
			if t, ok := entityByName[f.Target]; ok {
				pf.TargetLabel = t.Label
				pf.TargetDisplay = targetDisplayField(t)
			}
		}
		out.Fields = append(out.Fields, pf)
	}
	return out
}

func capabilitySearchField(entity capir.EntityCapabilities) string {
	for _, page := range entity.Pages {
		if page.Kind == "list" {
			return page.Search
		}
	}
	return ""
}

func targetDisplayField(entity bir.Entity) string {
	for _, field := range entity.Fields {
		if field.Type == "string" || field.Type == "enum" {
			return field.Name
		}
	}
	return "id"
}

func buildTable(e bir.Entity, enr *Enrichment, searchField string) tir.Table {
	t := tir.Table{Name: enr.TableFor(e.Name)}
	t.Columns = append(t.Columns, tir.Column{Name: "id", Type: "id", Nullable: false, Field: "id"})
	for _, f := range e.Fields {
		colName := enr.ColumnFor(e.Name, f.Name)
		col := tir.Column{Name: colName, Nullable: !f.Required, Field: f.Name}
		switch f.Type {
		case "string":
			col.Type = "string"
		case "integer":
			col.Type = "integer"
		case "enum":
			col.Type = "enum"
			col.EnumValues = f.Values
		case "reference":
			col.Type = "reference"
			col.RefTable = enr.TableFor(f.Target)
			col.RefColumn = "id"
			col.OnDelete = edgeOnDelete(f.Strength, f.OnDelete)
		default:
			col.Type = "string"
		}
		t.Columns = append(t.Columns, col)
	}
	t.Columns = append(t.Columns,
		tir.Column{Name: "created_at", Type: "timestamp", Nullable: true, Field: "created_at"},
		tir.Column{Name: "updated_at", Type: "timestamp", Nullable: true, Field: "updated_at"},
	)

	if findField(e, searchField) != nil {
		t.Indexes = append(t.Indexes, tir.Index{Columns: []string{enr.ColumnFor(e.Name, searchField)}})
	}
	return t
}

// edgeOnDelete resolves the physical on_delete clause for an edge.
// An explicit on_delete wins; otherwise master_detail defaults to cascade and
// lookup falls back to the DB's RESTRICT default (no clause emitted).
func edgeOnDelete(strength, onDelete string) string {
	if onDelete != "" {
		return onDelete
	}
	if strength == "master_detail" {
		return "cascade"
	}
	return ""
}

func buildResource(e bir.Entity, enr *Enrichment) tir.Resource {
	res := tir.Resource{
		Name:  e.Name,
		Table: enr.TableFor(e.Name),
	}
	res.Fields = append(res.Fields, tir.ResourceField{Name: "id", Column: "id", Type: "id"})
	for _, fname := range e.FormFields {
		f := findField(e, fname)
		if f == nil {
			continue
		}
		res.Fields = append(res.Fields, tir.ResourceField{
			Name:   f.Name,
			Column: enr.ColumnFor(e.Name, f.Name),
			Type:   f.Type,
		})
	}
	res.Fields = append(res.Fields,
		tir.ResourceField{Name: "created_at", Column: "created_at", Type: "timestamp"},
		tir.ResourceField{Name: "updated_at", Column: "updated_at", Type: "timestamp"},
	)

	for _, r := range e.Relations {
		if r.Type == "collection" {
			res.Relations = append(res.Relations, tir.ResourceRelation{
				Name:     r.Name,
				Kind:     "collection",
				Target:   r.Target,
				FK:       enr.CollectionFK[e.Name][r.Name],
				Strength: r.Strength,
				OnDelete: edgeOnDelete(r.Strength, r.OnDelete),
			})
		}
	}
	for _, f := range e.Fields {
		if f.Type == "reference" {
			res.Relations = append(res.Relations, tir.ResourceRelation{
				Name:     f.Name,
				Kind:     "reference",
				Target:   f.Target,
				FK:       enr.ColumnFor(e.Name, f.Name),
				Strength: f.Strength,
				OnDelete: edgeOnDelete(f.Strength, f.OnDelete),
			})
		}
	}
	return res
}

func buildValidation(e bir.Entity, enr *Enrichment) tir.EndpointValidation {
	var create, update []tir.FieldConstraints
	for _, f := range e.Fields {
		c := fieldConstraints(f, enr)
		create = append(create, tir.FieldConstraints{Field: f.Name, Constraints: c})
		update = append(update, tir.FieldConstraints{Field: f.Name, Constraints: c})
	}
	return tir.EndpointValidation{Create: create, Update: update}
}

func fieldConstraints(f bir.Field, enr *Enrichment) []tir.Constraint {
	var out []tir.Constraint
	if f.Required {
		out = append(out, tir.Constraint{Kind: "required"})
	}
	switch f.Type {
	case "string":
		out = append(out, tir.Constraint{Kind: "string", Max: 255})
	case "enum":
		out = append(out, tir.Constraint{Kind: "enum", Values: append([]string{}, f.Values...)})
	case "reference":
		out = append(out,
			tir.Constraint{Kind: "integer"},
			tir.Constraint{Kind: "exists", Table: enr.TableFor(f.Target), Column: "id"},
		)
	default:
		out = append(out, tir.Constraint{Kind: "string", Max: 255})
	}
	return out
}

// orderTablesByFK topological-sorts tables so FK parents come first.
func orderTablesByFK(tables []tir.Table) ([]tir.Table, error) {
	byName := map[string]tir.Table{}
	deps := map[string]map[string]bool{}
	for _, t := range tables {
		byName[t.Name] = t
		deps[t.Name] = map[string]bool{}
		for _, c := range t.Columns {
			if c.Type == "reference" && c.RefTable != "" && c.RefTable != t.Name {
				deps[t.Name][c.RefTable] = true
			}
		}
	}

	var ordered []tir.Table
	visited := map[string]bool{}
	visiting := map[string]bool{}

	var visit func(name string) error
	visit = func(name string) error {
		if visited[name] {
			return nil
		}
		if visiting[name] {
			return fmt.Errorf("cyclic foreign key dependency involving %s", name)
		}
		visiting[name] = true
		for _, candidate := range tables {
			if !deps[name][candidate.Name] {
				continue
			}
			if err := visit(candidate.Name); err != nil {
				return err
			}
		}
		visiting[name] = false
		visited[name] = true
		ordered = append(ordered, byName[name])
		return nil
	}

	for _, t := range tables {
		if err := visit(t.Name); err != nil {
			return nil, err
		}
	}
	return ordered, nil
}

func findField(e bir.Entity, name string) *bir.Field {
	for i := range e.Fields {
		if e.Fields[i].Name == name {
			return &e.Fields[i]
		}
	}
	return nil
}

func fieldLabel(f bir.Field) string {
	if f.Label != "" {
		return f.Label
	}
	return f.Name
}
