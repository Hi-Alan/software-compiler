package projection

import (
	"fmt"
	"sort"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

// RequestProjection is L3: request capabilities, independent of response keys.
// QueryKeys name portable intents; a target spells its transport vocabulary.
type RequestProjection struct {
	Entity     string             `yaml:"entity"`
	FilterKeys []string           `yaml:"filter_keys,omitempty"`
	QueryKeys  []string           `yaml:"query_keys,omitempty"`
	Sortable   []string           `yaml:"sortable,omitempty"`
	SearchKeys []string           `yaml:"search_keys,omitempty"`
	Pagination *RequestPagination `yaml:"pagination,omitempty"`
}

type RequestPagination struct {
	Mode          string `yaml:"mode"`
	DefaultSize   int64  `yaml:"default_size"`
	MaxSize       int64  `yaml:"max_size"`
	StableSortKey string `yaml:"stable_sort_key,omitempty"`
}

// DeriveRequests derives query whitelists from explicit capabilities and the
// input contract. Unknown declared fields are diagnostics, never dropped. It
// neither builds nor expands response shapes, and requires no backend TIR.
func DeriveRequests(cap *capir.Document, proj *Projection) []diagnostic.Diagnostic {
	if cap == nil || cap.InputContract == nil || proj == nil {
		return []diagnostic.Diagnostic{{Code: "WIRE-007", Severity: diagnostic.SeverityError, Message: "request projection requires a capability input contract and DP"}}
	}
	inputs := map[string]*capir.EntityInput{}
	for i := range cap.InputContract.Entities {
		e := &cap.InputContract.Entities[i]
		inputs[e.Entity] = e
	}
	var result []RequestProjection
	var diags []diagnostic.Diagnostic
	for _, ec := range cap.Entities {
		in := inputs[ec.Entity]
		if in == nil {
			diags = append(diags, requestError(ec.Entity, "entity has no input contract"))
			continue
		}
		hasList := false
		for _, ep := range ec.Endpoints {
			for _, a := range ep.Actions {
				if a == "list" {
					hasList = true
				}
			}
		}
		if !hasList {
			continue
		}
		fields := map[string]*capir.InputField{}
		for i := range in.Fields {
			f := &in.Fields[i]
			fields[f.Name] = f
		}
		crop := proj.CroppedSet(ec.Entity)
		eligible := func(name string) bool {
			f := fields[name]
			return f != nil && !crop[name] && !f.WriteOnly && !f.Sensitive && f.Computed == ""
		}
		rp := RequestProjection{Entity: ec.Entity, QueryKeys: []string{"filter", "page", "page_size", "search", "sort", "sort_dir"}, Pagination: &RequestPagination{Mode: "page", DefaultSize: 20, MaxSize: 100}}
		if ec.DefaultPageSize > 0 {
			rp.Pagination.DefaultSize = ec.DefaultPageSize
		}
		if ec.MaxPageSize > 0 {
			rp.Pagination.MaxSize = ec.MaxPageSize
		}
		if ec.CursorSupport {
			rp.Pagination.Mode = "cursor"
			rp.Pagination.StableSortKey = ec.StableSortColumn
			rp.QueryKeys = []string{"cursor", "filter", "page_size", "search", "sort", "sort_dir"}
		}
		if rp.Pagination.DefaultSize > rp.Pagination.MaxSize {
			diags = append(diags, requestError(ec.Entity, "default page size exceeds maximum"))
		}
		if ec.CursorSupport && (ec.StableSortColumn == "" || (ec.StableSortColumn != "id" && !eligible(ec.StableSortColumn))) {
			diags = append(diags, requestError(ec.Entity, "cursor pagination requires an eligible stable sort key"))
		}
		var declaredSearch []string
		for _, page := range ec.Pages {
			if page.Kind != "list" {
				continue
			}
			if len(page.SearchFields) > 0 {
				declaredSearch = append(declaredSearch, page.SearchFields...)
			} else if page.Search != "" {
				declaredSearch = append(declaredSearch, page.Search)
			}
		}
		for _, name := range declaredSearch {
			if fields[name] == nil {
				diags = append(diags, requestError(ec.Entity, fmt.Sprintf("declared search field %q does not exist", name)))
				continue
			}
			if eligible(name) {
				rp.SearchKeys = append(rp.SearchKeys, name)
			}
		}
		explicit := false
		for _, intent := range ec.QueryIntents {
			if intent == "filterable" || intent == "sortable" || intent == "searchable" {
				explicit = true
			}
		}
		if explicit {
			rp.FilterKeys = append([]string(nil), rp.SearchKeys...)
			rp.Sortable = append([]string(nil), rp.SearchKeys...)
		} else {
			// v1 cap baseline: validated form/managed keys, not arbitrary schema keys.
			baseline := map[string]bool{}
			for _, name := range in.FormFields {
				baseline[name] = true
			}
			for _, f := range in.Fields {
				if f.Computed != "" || f.Type == "principal" || f.Type == "enum" || f.Type == "reference" {
					baseline[f.Name] = true
				}
			}
			for name := range baseline {
				if eligible(name) {
					rp.FilterKeys = append(rp.FilterKeys, name)
					rp.Sortable = append(rp.Sortable, name)
				}
			}
			rp.FilterKeys = append(rp.FilterKeys, "created_at", "updated_at")
			rp.Sortable = append(rp.Sortable, "created_at", "updated_at")
		}
		rp.SearchKeys = uniqueSorted(rp.SearchKeys)
		rp.FilterKeys = uniqueSorted(rp.FilterKeys)
		rp.Sortable = uniqueSorted(rp.Sortable)
		result = append(result, rp)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Entity < result[j].Entity })
	proj.Requests = result
	return diags
}

func uniqueSorted(in []string) []string {
	seen := map[string]bool{}
	for _, k := range in {
		seen[k] = true
	}
	var out []string
	for k := range seen {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
func requestError(entity, message string) diagnostic.Diagnostic {
	return diagnostic.Diagnostic{Code: "WIRE-007", Severity: diagnostic.SeverityError, Message: fmt.Sprintf("entity %s: %s", entity, message)}
}
