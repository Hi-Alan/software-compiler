package pattern

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/naming"
	"github.com/Alan/SoftwareCompiler/internal/routepath"
)

// SearchPattern expands search capability surface on a host entity. It requires
// the crud pattern on the same host so that list actions have a base endpoint
// to remap and a dedicated /search endpoint can be injected.
type SearchPattern struct{}

func (SearchPattern) Name() string       { return "search" }
func (SearchPattern) Requires() []string { return []string{"crud"} }

// searchConfig holds the decoded params for the search pattern.
type searchConfig struct {
	Mode              string   `yaml:"mode" json:"mode"`
	Fields            []string `yaml:"fields" json:"fields"`
	FilterOperators   []string `yaml:"filter_operators" json:"filter_operators"`
	PaginationMode    string   `yaml:"pagination_mode" json:"pagination_mode"` // sentinel: "" == not set (defaults to "offset")
	SavedViewsEnabled *bool    `yaml:"enabled" json:"enabled"`                 // nil = not specified

	filterSlots []filterSlot
}

// filterSlot is a per-field operator restriction.
type filterSlot struct {
	FieldName        string
	AllowedOperators []string
}

func (c *searchConfig) decodeFilterSlots(params map[string]any) {
	if params == nil {
		return
	}
	sv, ok := params["filter_slots"]
	if !ok {
		return
	}
	raw, err := json.Marshal(sv)
	if err != nil {
		return // ignore marshal errors for optional nested fields
	}
	var slots []struct {
		FieldName        string   `json:"field_name"`
		AllowedOperators []string `json:"allowed_operators"`
	}
	if err := json.Unmarshal(raw, &slots); err != nil {
		return
	}
	for _, s := range slots {
		if s.FieldName == "" {
			continue
		}
		c.filterSlots = append(c.filterSlots, filterSlot{
			FieldName:        s.FieldName,
			AllowedOperators: s.AllowedOperators,
		})
	}
}

func (SearchPattern) Expand(ctx ExpandContext) (capir.EntityCapabilities, error) {
	cfg := searchConfig{}
	if err := decodeParams("search", ctx.Params, &cfg); err != nil {
		return capir.EntityCapabilities{}, fmt.Errorf("entity %s: %w", ctx.Entity.Name, err)
	}

	cfg.decodeFilterSlots(ctx.Params)

	// Apply defaults.
	if cfg.Mode == "" {
		cfg.Mode = "tiered"
	}
	if cfg.PaginationMode == "" {
		cfg.PaginationMode = "offset"
	}
	if cfg.SavedViewsEnabled == nil {
		trueVal := true
		cfg.SavedViewsEnabled = &trueVal
	}

	path := naming.ResourcePath(ctx.Entity.Name)
	entityName := ctx.Entity.Name

	// --- Validate CRUD presence on this host ---
	if !hasCrudPattern(ctx.Patterns) {
		return capir.EntityCapabilities{}, fmt.Errorf(
			"entity %s: search pattern requires crud; register crud on the host first",
			entityName)
	}

	// --- Resolve search fields ---
	fields := resolveSearchFields(entityName, ctx.Entity, cfg.Fields)
	var warn error
	if len(cfg.Fields) == 0 && len(ctx.Entity.ListCols) == 0 && len(fields) > 0 {
		warn = patternWarning("search", entityName, "PAT-SRCH-WARN-002",
			"no search fields or list_columns declared; relying on implicit string/enum columns for the filterable surface")
	}
	if len(fields) == 0 {
		return capir.EntityCapabilities{}, diagnostic.Failf("PAT-SRCH-001",
			"entity %s: no searchable fields available; at least one field is required",
			entityName)
	}

	// --- Validate pagination mode ---
	if !slices.Contains([]string{"offset", "cursor"}, cfg.PaginationMode) {
		return capir.EntityCapabilities{}, diagnostic.Failf("PAT-SRCH-003",
			"entity %s: invalid pagination_mode %q",
			entityName, cfg.PaginationMode)
	}

	// --- Validate operator list is non-empty ---
	if len(cfg.FilterOperators) == 0 {
		return capir.EntityCapabilities{}, diagnostic.Failf("PAT-SRCH-003",
			"entity %s: filter_operators must declare at least one operator",
			entityName)
	}

	// --- Validate filter slot operators as subsets of global list ---
	globalOps := setOf(cfg.FilterOperators)
	for _, fs := range cfg.filterSlots {
		if !isSubset(setOf(fs.AllowedOperators), globalOps) {
			return capir.EntityCapabilities{}, diagnostic.Failf("PAT-SRCH-003",
				"entity %s: filter slot for field %q has operators not in the global filter_operators list",
				entityName, fs.FieldName)
		}
	}

	// --- CRUD list endpoint (remapped to single list action) ---
	listRoute := routepath.Collection(path)
	pageRoute := routepath.Collection("/" + path)
	listEndpoint := capir.EndpointCap{
		Resource:  ctx.Entity.Name,
		Style:     "rest_resource",
		Path:      listRoute.PortableSpelling(),
		Route:     listRoute,
		Parameter: naming.ToSnake(ctx.Entity.Name),
		Actions:   []string{"list"},
	}

	// --- Search endpoint (POST /{resource_path}/search) ---
	searchRoute := routepath.Collection(path + "/search")
	searchEndpoint := capir.EndpointCap{
		Resource:  ctx.Entity.Name,
		Style:     "rest_resource",
		Path:      searchRoute.PortableSpelling(),
		Route:     searchRoute,
		Parameter: naming.ToSnake(ctx.Entity.Name),
	}
	if *cfg.SavedViewsEnabled && cfg.PaginationMode == "offset" {
		searchEndpoint.Actions = []string{"search_list", "list_saved_views", "create_saved_view", "update_saved_view", "delete_saved_view", "run_saved_view"}
	} else {
		searchEndpoint.Actions = []string{"search_list"}
	}

	caps := capir.EntityCapabilities{
		Entity:     ctx.Entity.Name,
		Patterns:   []string{"search", "crud"},
		EmitSchema: true,
		Endpoints:  []capir.EndpointCap{listEndpoint, searchEndpoint},
		APIs: []capir.APICap{{
			Name:   path,
			Entity: ctx.Entity.Name,
			Base:   "/" + path,
		}},
		Menus: []capir.MenuCap{{
			Title: ctx.Entity.Label,
			Path:  "/" + path,
			Icon:  "entity",
		}},
		// The search pattern expands only the list surface; it declares no
		// form page, so there is no create/edit route to record and Mode
		// stays unset (mode is meaningful only on a form page —
		// capir.PageCap.Mode).
		Pages: []capir.PageCap{{
			Kind:         "list",
			Entity:       ctx.Entity.Name,
			Label:        ctx.Entity.Label,
			Path:         pageRoute.PortableSpelling(),
			Route:        pageRoute,
			API:          path,
			Search:       firstSearchableField(ctx.Entity),
			SearchFields: searchFieldNames(fields),
			ListColumns:  append([]string{}, ctx.Entity.ListCols...),
		}},
		QueryIntents: []string{
			"filterable",
			"sortable",
			"searchable",
			"paginated",
			queryIntentBool("has_saved_views", *cfg.SavedViewsEnabled && cfg.PaginationMode == "offset"),
		},
	}
	if *cfg.SavedViewsEnabled && cfg.PaginationMode == "cursor" {
		warn = joinWarnings(warn, patternWarning("search", entityName, "PAT-SRCH-WARN-001",
			"saved views are enabled with cursor pagination; bookmarkable page positions are unavailable"))
	}
	return caps, warn
}

// --- private helpers ---

// hasCrudPattern reports whether ctx contains a crud pattern reference.
func hasCrudPattern(patterns []PatternRef) bool {
	for _, p := range patterns {
		if p.Name == "crud" {
			return true
		}
	}
	return false
}

// resolveSearchFields determines which fields participate in search.
func resolveSearchFields(entityName string, entity HostEntity, explicitFields []string) []HostField {
	// 1. Explicit fields from params.fields — validate they exist on host.
	if len(explicitFields) > 0 {
		var resolved []HostField
		for _, name := range explicitFields {
			if !hasHostField(entity.Fields, name) {
				continue // skip unknown field references (PAT-SRCH-001 would fire later if none resolve)
			}
			resolved = append(resolved, hostNamedField(entity.Fields, name))
		}
		return resolved
	}

	// 2. Fallback to list_columns if defined for the host entity.
	if len(entity.ListCols) > 0 {
		var resolved []HostField
		for _, name := range entity.ListCols {
			if isInternalField(name) {
				continue
			}
			if !hasHostField(entity.Fields, name) {
				continue
			}
			resolved = append(resolved, hostNamedField(entity.Fields, name))
		}
		if len(resolved) > 0 {
			return resolved
		}
	}

	// 3. Default to all string and enum fields on the entity (excluding internal).
	var resolved []HostField
	for _, f := range entity.Fields {
		if isInternalField(f.Name) {
			continue
		}
		if f.Type == "string" || f.Type == "enum" {
			resolved = append(resolved, f)
		}
	}
	return resolved
}

// isInternalField reports whether a field name is an auto-injected internal field.
func isInternalField(name string) bool {
	return name == "_version" || strings.HasPrefix(name, "_deleted") || name == "_created_at" || name == "_updated_at"
}

// hostNamedField returns the HostField named f from fields (assumes it exists).
func hostNamedField(fields []HostField, name string) HostField {
	for _, f := range fields {
		if f.Name == name {
			return f
		}
	}
	return HostField{}
}

// searchFieldNames extracts logical field names from resolved search fields.
func searchFieldNames(fields []HostField) []string {
	if len(fields) == 0 {
		return nil
	}
	names := make([]string, 0, len(fields))
	for _, f := range fields {
		names = append(names, f.Name)
	}
	return names
}

// setOf converts a string slice to a map for O(1) membership lookup.
func setOf(s []string) map[string]struct{} {
	m := make(map[string]struct{}, len(s))
	for _, v := range s {
		m[v] = struct{}{}
	}
	return m
}

// isSubset reports whether sub is a subset of sup.
func isSubset(sub, sup map[string]struct{}) bool {
	for k := range sub {
		if _, ok := sup[k]; !ok {
			return false
		}
	}
	return true
}

// queryIntentBool returns the intent key or empty string if condition is false.
func queryIntentBool(key string, cond bool) string {
	if cond {
		return key
	}
	return ""
}
