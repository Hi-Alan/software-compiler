package v2

import (
	"github.com/Alan/SoftwareCompiler/internal/tir2"
	"sort"
)

// searchColumns resolves the keyword-search whitelist to physical columns
// (the v1 cap chain: the declared SearchFields when present, else the single
// Search). A declared field with no matching entity field is dropped, as the
// v1 pipeline dropped it.
func searchColumns(ep *tir2.Endpoint, ent tir2.Entity) []string {
	columns := make(map[string]string, len(ent.Fields))
	for _, f := range ent.Fields {
		columns[f.Name] = f.Column
	}
	var out []string
	for _, sf := range ep.SearchFields {
		if col, ok := columns[sf]; ok {
			out = append(out, col)
		}
	}
	if len(out) == 0 && ep.Search != "" {
		if col, ok := columns[ep.Search]; ok {
			out = []string{col}
		}
	}
	return out
}

// queryMaps flattens the entity's read-shape keys to logical-to-physical
// pairs — the whitelist source for the list query surface (the v1 pipeline
// built its filterable/sortable maps from the same response shape, computed
// keys excluded).
func queryMaps(ent tir2.Entity) []FieldMapView {
	var out []FieldMapView
	for _, k := range ent.ReadShape.ListKeys {
		if k.Computed || k.Type == "id" {
			continue
		}
		out = append(out, FieldMapView{From: k.Name, To: k.Column})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].From < out[j].From })
	return out
}
