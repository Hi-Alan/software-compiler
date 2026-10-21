package pattern

import (
	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/naming"
	"github.com/Alan/SoftwareCompiler/internal/routepath"
)

// crudActions is the canonical verb order. It matches the pre-RFC-0020
// hardcoded expansion byte for byte, so a default (no-param) declaration —
// and equally a subset reassembled in this order — keeps the goldens
// untouched and the determinism contract holds for any declaration order.
var crudActions = []string{"list", "create", "get", "update", "delete"}

// crudActionSet is the closed set of the crud actions param (RFC-0020 §5):
// a subset of the five verbs; the default is all of them, so an entity that
// declares no param keeps the exact expansion it had before the param
// existed (golden-preserving backward compatibility). The catalog default
// is the same five verbs — owner ruling Q1 (2026-10-09): dictionaries are
// maintained at runtime, and the sentinel/display column guards already
// protect the maintenance endpoints; read-only catalogs declare
// actions: [list] explicitly.
var crudActionSet = map[string]bool{
	"list": true, "get": true, "create": true, "update": true, "delete": true,
}

// crudConfig decodes the crud pattern's params face.
type crudConfig struct {
	// Actions is the verb subset (nil = absent = all five). An explicitly
	// empty list is a dead instance and is rejected (PAT-CRUD-003).
	Actions []string `yaml:"actions" json:"actions"`
}

// resolveCrudActions validates the declared subset and returns it in the
// canonical verb order, so two declarations of the same set in different
// orders expand identically (the S5b-B determinism contract).
func resolveCrudActions(entity string, declared []string) ([]string, error) {
	if declared == nil {
		return append([]string{}, crudActions...), nil
	}
	seen := map[string]bool{}
	for _, a := range declared {
		if !crudActionSet[a] {
			return nil, diagnostic.Failf("PAT-CRUD-001",
				"entity %s: crud actions param declares %q, outside the closed set {list, get, create, update, delete}",
				entity, a)
		}
		if seen[a] {
			return nil, diagnostic.Failf("PAT-CRUD-002",
				"entity %s: crud actions param declares %q more than once", entity, a)
		}
		seen[a] = true
	}
	if !seen["list"] {
		return nil, diagnostic.Failf("PAT-CRUD-003",
			"entity %s: crud actions param must include list (a crud instance with no list action is dead)",
			entity)
	}
	out := make([]string, 0, len(declared))
	for _, a := range crudActions {
		if seen[a] {
			out = append(out, a)
		}
	}
	return out, nil
}

// crudPageKinds are CapIR/TIR page.kind values emitted by crud Expand.
var crudPageKinds = []string{"list", "form"}

// CrudPattern expands standard CRUD lifecycle and access actions for a host entity.
type CrudPattern struct{}

func (CrudPattern) Name() string { return "crud" }

func (CrudPattern) Expand(ctx ExpandContext) (capir.EntityCapabilities, error) {
	e := ctx.Entity
	if len(e.Fields) == 0 {
		return capir.EntityCapabilities{}, diagnostic.Failf("PAT-003", "entity %s: pattern crud requires at least one field", e.Name)
	}

	var cfg crudConfig
	if err := decodeParams("crud", ctx.Params, &cfg); err != nil {
		return capir.EntityCapabilities{}, err
	}
	actions, err := resolveCrudActions(e.Name, cfg.Actions)
	if err != nil {
		return capir.EntityCapabilities{}, err
	}
	hasAction := func(name string) bool {
		for _, a := range actions {
			if a == name {
				return true
			}
		}
		return false
	}

	path := naming.ResourcePath(e.Name)
	param := naming.ToSnake(e.Name)
	apiName := path
	searchField := firstSearchableField(e)

	// Routes are assembled as semantic carriers, never as punctuation
	// strings: the edit page is a member route with logical slot id and the
	// literal suffix /edit. Path is derived from the carrier for the
	// artifacts that still serialize a concrete spelling.
	listRoute := routepath.Collection("/" + path)
	createRoute := routepath.Collection("/" + path + "/create")
	editRoute := routepath.Member("/"+path, routepath.RecordSlot, "/edit")
	endpointRoute := routepath.Collection(path)

	pages := []capir.PageCap{
		{
			Kind:         "list",
			Entity:       e.Name,
			Label:        e.Label,
			Path:         listRoute.PortableSpelling(),
			Route:        listRoute,
			API:          apiName,
			Search:       searchField,
			SearchFields: crudSearchFields(e),
			ListColumns:  append([]string{}, e.ListCols...),
		},
	}
	// The page surface converges with the verb subset (RFC-0020 §5): the
	// create form exists only when create is exposed, the edit form only
	// when update is. list/get/delete have no page of their own.
	if hasAction("create") {
		pages = append(pages, capir.PageCap{
			Kind:       "form",
			Mode:       capir.ModeCreate,
			Entity:     e.Name,
			Label:      e.Label,
			Path:       createRoute.PortableSpelling(),
			Route:      createRoute,
			API:        apiName,
			FormFields: append([]string{}, e.FormFields...),
		})
	}
	if hasAction("update") {
		pages = append(pages, capir.PageCap{
			Kind:       "form",
			Mode:       capir.ModeEdit,
			Entity:     e.Name,
			Label:      e.Label,
			Path:       editRoute.PortableSpelling(),
			Route:      editRoute,
			API:        apiName,
			FormFields: append([]string{}, e.FormFields...),
		})
	}

	cap := capir.EntityCapabilities{
		Entity:     e.Name,
		Patterns:   []string{"crud"},
		EmitSchema: true,
		Endpoints: []capir.EndpointCap{{
			Resource:  e.Name,
			Style:     "rest_resource",
			Path:      endpointRoute.PortableSpelling(),
			Route:     endpointRoute,
			Parameter: param,
			Actions:   actions,
		}},
		APIs: []capir.APICap{{
			Name:   apiName,
			Entity: e.Name,
			Base:   "/" + path,
		}},
		Menus: []capir.MenuCap{{
			Title: e.Label,
			Path:  "/" + path,
			Icon:  "entity",
		}},
		Pages: pages,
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

// crudSearchFields derives the default multi-field search surface for a plain
// crud entity: searchable fields from list_columns, falling back to all
// string/enum fields. Kept nil when there is nothing searchable so legacy
// targets keep emitting the single-column search behaviour.
func crudSearchFields(entity HostEntity) []string {
	collect := func(fields []HostField) []string {
		var names []string
		for _, f := range fields {
			if f.Type == "string" || f.Type == "enum" {
				names = append(names, f.Name)
			}
		}
		return names
	}
	if len(entity.ListCols) > 0 {
		var fromList []string
		for _, name := range entity.ListCols {
			if isInternalField(name) {
				continue
			}
			if f := hostNamedField(entity.Fields, name); f.Name != "" && (f.Type == "string" || f.Type == "enum") {
				fromList = append(fromList, name)
			}
		}
		if len(fromList) > 0 {
			return fromList
		}
	}
	return collect(entity.Fields)
}
