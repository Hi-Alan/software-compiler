package projection

import (
	"fmt"
	"sort"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

// DefaultPageSize and DefaultMaxPageSize are the crud pattern's declared
// pagination baseline (patterns/registry/crud.yaml
// proposed_params.pagination.default, pinned to these constants by
// internal/pattern's consistency test). They are the ONLY baseline for list
// caps: targets no longer declare page sizes.
const (
	DefaultPageSize    int64 = 20
	DefaultMaxPageSize int64 = 100

	// PaginationModePage / PaginationModeCursor are the IR closed set.
	PaginationModePage   = "page"
	PaginationModeCursor = "cursor"
)

// DeriveRequests derives L3, the request surface, onto each entity's L2
// projection: the filter / sort / search / pagination whitelists, from the
// entity's declared query intents and its capability input contract.
//
// Unknown declared fields are diagnostics, never dropped (the G4 rule). It
// neither builds nor expands response shapes, and requires no backend TIR.
//
// The pagination baseline (page mode, default 20, max 100) is the crud
// pattern's declared baseline; no pattern projects capir.DefaultPageSize yet,
// so an undeclared cap falls back to that baseline and a declared one wins.
func DeriveRequests(cap *capir.Document, proj *Projection) []diagnostic.Diagnostic {
	if cap == nil || cap.InputContract == nil || proj == nil {
		return []diagnostic.Diagnostic{{Code: "WIRE-007", Severity: diagnostic.SeverityError, Message: "request projection requires a capability input contract and DP"}}
	}
	inputs := map[string]*capir.EntityInput{}
	for i := range cap.InputContract.Entities {
		e := &cap.InputContract.Entities[i]
		inputs[e.Entity] = e
	}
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
		rp := RequestPagination{Mode: PaginationModePage, DefaultSize: DefaultPageSize, MaxSize: DefaultMaxPageSize}
		if ec.DefaultPageSize > 0 {
			rp.DefaultSize = ec.DefaultPageSize
		}
		if ec.MaxPageSize > 0 {
			rp.MaxSize = ec.MaxPageSize
		}
		queryKeys := []string{"filter", "page", "size", "search", "sort", "sort_dir"}
		if ec.CursorSupport {
			rp.Mode = PaginationModeCursor
			rp.StableSortKey = ec.StableSortColumn
			queryKeys = []string{"cursor", "filter", "size", "search", "sort", "sort_dir"}
		}
		if rp.DefaultSize > rp.MaxSize {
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
		var searchKeys []string
		for _, name := range declaredSearch {
			if fields[name] == nil {
				diags = append(diags, requestError(ec.Entity, fmt.Sprintf("declared search field %q does not exist", name)))
				continue
			}
			if eligible(name) {
				searchKeys = append(searchKeys, name)
			}
		}
		var filterKeys, sortable []string
		explicit := false
		for _, intent := range ec.QueryIntents {
			if intent == "filterable" || intent == "sortable" || intent == "searchable" {
				explicit = true
			}
		}
		if explicit {
			filterKeys = append([]string(nil), searchKeys...)
			sortable = append([]string(nil), searchKeys...)
		} else {
			// v1 cap baseline: validated form/managed keys, not arbitrary
			// schema keys — the approved explicit baseline, never a
			// full-model fallback.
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
					filterKeys = append(filterKeys, name)
					sortable = append(sortable, name)
				}
			}
			filterKeys = append(filterKeys, "created_at", "updated_at")
			sortable = append(sortable, "created_at", "updated_at")
		}
		// Fill the entity's L3 fields. The request surface derives for every
		// entity that serves a list action — schema-emitting or not (a
		// read-only endpoint has a request surface even with no local
		// schema), so an absent entry is created here with an empty key set
		// rather than treated as an ordering bug.
		ep := proj.ensureEntity(ec.Entity)
		ep.FilterKeys = uniqueSorted(filterKeys)
		ep.Sortable = uniqueSorted(sortable)
		ep.SearchKeys = uniqueSorted(searchKeys)
		ep.QueryKeys = queryKeys
		ep.Pagination = &rp
	}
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
