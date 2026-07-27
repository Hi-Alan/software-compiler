package pattern

import (
	"fmt"

	"github.com/Alan/SoftwareCompiler/internal/capir"
)

var crudActions = []string{"list", "create", "get", "update", "delete"}

// crudPageKinds are CapIR/TIR page.kind values emitted by crud Expand.
var crudPageKinds = []string{"list", "form"}

// CrudPattern expands standard CRUD lifecycle and access actions for a host entity.
type CrudPattern struct{}

func (CrudPattern) Name() string { return "crud" }

func (CrudPattern) Expand(ctx ExpandContext) (capir.EntityCapabilities, error) {
	e := ctx.Entity
	if len(e.Fields) == 0 {
		return capir.EntityCapabilities{}, fmt.Errorf("entity %s: pattern crud requires at least one field (PAT-003)", e.Name)
	}

	path := resourcePath(e.Name)
	param := routeParam(e.Name)
	apiName := path
	searchField := firstSearchableField(e)

	cap := capir.EntityCapabilities{
		Entity:     e.Name,
		Patterns:   []string{"crud"},
		EmitSchema: true,
		Endpoints: []capir.EndpointCap{{
			Resource:  e.Name,
			Style:     "rest_resource",
			Path:      path,
			Parameter: param,
			Actions:   append([]string{}, crudActions...),
		}},
		APIs: []capir.APICap{{
			Name:   apiName,
			Entity: e.Name,
			Base:   "/api/" + path,
		}},
		Menus: []capir.MenuCap{{
			Title: e.Label,
			Path:  "/" + path,
			Icon:  "entity",
		}},
		Pages: []capir.PageCap{
			{
				Kind:        "list",
				Entity:      e.Name,
				Label:       e.Label,
				Path:        "/" + path,
				API:         apiName,
				Search:      searchField,
				ListColumns: append([]string{}, e.ListCols...),
			},
			{
				Kind:       "form",
				Entity:     e.Name,
				Label:      e.Label,
				Path:       "/" + path + "/create",
				API:        apiName,
				FormFields: append([]string{}, e.FormFields...),
			},
			{
				Kind:       "form",
				Entity:     e.Name,
				Label:      e.Label,
				Path:       "/" + path + "/:id/edit",
				API:        apiName,
				FormFields: append([]string{}, e.FormFields...),
			},
		},
	}
	return cap, nil
}

func firstSearchableField(entity HostEntity) string {
	for _, field := range entity.Fields {
		if field.Type == "string" || field.Type == "enum" {
			return field.Name
		}
	}
	return ""
}
