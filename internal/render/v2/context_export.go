package v2

import (
	"fmt"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// Export render views (S5-B, RFC-0019 §6): the lowered export projection
// prepared for the controller fragment and the routes overlay. Like every
// context builder this file names no target and no language — the CSV
// formatting vocabulary lives in the target's fragment templates.

// ExportView is one entity's export projection for the controller fragment.
type ExportView struct {
	// Path is the collection-level route ({list path}/export); the routes
	// overlay must register it before the apiResource so the parameterized
	// resource routes cannot shadow it.
	Path string
	// ModelName is the host model; Format is the declared single format.
	ModelName string
	Format    string
	// FileName is the download's file name: the model name lowercased plus
	// the format extension (mechanical, no target vocabulary involved).
	FileName string
	// Columns are the export columns in declaration order, already pruned
	// by the L1 read projection at the lowering. A restricted column keeps
	// its readable-by role set; the fragment spells the runtime cell filter.
	Columns []ExportColumnView
	// Filters are the request-facing filter columns (the L3 intersection is
	// the lowering's).
	Filters []string
	// Range is the declared time window, nil when none was declared.
	Range *ExportRangeView
	// HasRestricted marks columns carrying a readable-by restriction: the
	// fragment builds the field-authorization table and filters the cells
	// through the same Authorizer call the resource projection uses.
	HasRestricted bool
}

// ExportColumnView is one column of the export file.
type ExportColumnView struct {
	Field  string
	Column string
	Type   string
	// ReadableBy is non-empty for the field-authorization-restricted
	// columns: cells are dropped unless the requesting subject holds one of
	// these roles (the resource projection's runtime rule, same source).
	ReadableBy []string
}

// ExportRangeView is the declared time window in render form: the anchor
// column plus the reporting-shaped window (the shared calendar spelling,
// precomputed bounds) and whether the request must carry one.
type ExportRangeView struct {
	Column   string
	Required bool
	// Window is the reporting-shaped window (nil when no default was
	// declared — the export then serves an unbounded row set). The bounds
	// reuse the reporting view's precomputed modify() directives so the
	// fragments spell one calendar arithmetic.
	Window *ExportWindowView
}

// ExportWindowView is one half-open window in reporting view form.
type ExportWindowView struct {
	From ReportingBoundView
	To   ReportingBoundView
}

// ExportRouteView is one export route for the routes overlay.
type ExportRouteView struct {
	Path       string
	Controller string
}

// exportRoutes collects the export routes in endpoint order. They render
// before the apiResource block (the S4-B shadowing lesson) so the
// parameterized resource routes cannot swallow them.
func exportRoutes(t *Target, be *tir.Backend) ([]ExportRouteView, error) {
	var out []ExportRouteView
	for i := range be.Endpoints {
		ep := &be.Endpoints[i]
		if ep.Export == nil {
			continue
		}
		controller, err := t.ControllerName(ep.Resource)
		if err != nil {
			return nil, fmt.Errorf("endpoint %s: %w", ep.Resource, err)
		}
		out = append(out, ExportRouteView{
			Path:       ep.Export.Path,
			Controller: controller,
		})
	}
	return out, nil
}

// buildExportView converts the lowered export projection into its render
// view (the column facts are already pruned; nothing re-derives the crop).
func buildExportView(ep *tir.Endpoint, ent *tir.Entity) *ExportView {
	e := ep.Export
	v := &ExportView{
		Path:      e.Path,
		ModelName: ent.Name,
		Format:    e.Format,
		FileName:  strings.ToLower(ent.Name) + "-export." + e.Format,
		Filters:   append([]string(nil), e.Filters...),
	}
	for _, c := range e.Columns {
		v.Columns = append(v.Columns, ExportColumnView{
			Field:      c.Field,
			Column:     c.Column,
			Type:       c.Type,
			ReadableBy: c.ReadableBy,
		})
		if len(c.ReadableBy) > 0 {
			v.HasRestricted = true
		}
	}
	if e.Range != nil {
		rv := &ExportRangeView{
			Column:   e.Range.Column,
			Required: e.Range.Required,
		}
		if len(e.Range.Ranges) > 0 {
			w := e.Range.Ranges[0]
			rv.Window = &ExportWindowView{From: reportingBoundView(w.From), To: reportingBoundView(w.To)}
		}
		v.Range = rv
	}
	return v
}
