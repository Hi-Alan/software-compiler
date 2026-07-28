package pattern

import (
	"fmt"

	"github.com/Alan/SoftwareCompiler/internal/capir"
)

// LookupPattern declares the host entity as a maintainable catalog of reference
// data — an open dictionary whose rows are maintained at runtime (typically via
// the companion crud pattern) rather than frozen at modeling time like a Kernel
// enum. See docs/patterns/lookup.md.
//
// Responsibilities of Expand:
//   - mark the host as a lookup_catalog;
//   - resolve the display field used by selectors and reference projection;
//   - project sentinel/sort field names so consumers and renderers can protect
//     sentinel rows, order options by sort_order, and trigger a dependent
//     reveal field when a sentinel row is chosen.
//
// Inbound reference strength defaults to lookup (RFC-0005) at the consumer edge,
// so this pattern does not need to rewrite foreign edges; it records the
// catalog-wide metadata Lower needs.
type LookupPattern struct{}

func (LookupPattern) Name() string { return "lookup" }

func (LookupPattern) Expand(ctx ExpandContext) (capir.EntityCapabilities, error) {
	params := ctx.Params
	displayField := paramStr(params, "display_field", "")
	onDelete := paramStr(params, "on_delete", "restrict")
	sentinelField := paramStr(params, "sentinel_field", "is_sentinel")
	sortField := paramStr(params, "sort_field", "sort_order")
	allowInactive := paramBool(params, "allow_inactive", false)

	// Resolve the display field when not explicitly provided.
	if displayField == "" {
		displayField = resolveLookupDisplayField(ctx.Entity.Fields)
	}
	if displayField == "" {
		return capir.EntityCapabilities{}, fmt.Errorf(
			"entity %s: lookup requires a resolvable display_field (set params.display_field or add a name/title/label field) (PAT-002)",
			ctx.Entity.Name)
	}
	if !hasHostField(ctx.Entity.Fields, displayField) {
		return capir.EntityCapabilities{}, fmt.Errorf(
			"entity %s: lookup display_field %q does not exist (PAT-002)", ctx.Entity.Name, displayField)
	}
	// Custom-named sentinel/sort fields must exist on the host.
	if _, ok := params["sentinel_field"]; ok && !hasHostField(ctx.Entity.Fields, sentinelField) {
		return capir.EntityCapabilities{}, fmt.Errorf(
			"entity %s: lookup sentinel_field %q does not exist (PAT-002)", ctx.Entity.Name, sentinelField)
	}
	if _, ok := params["sort_field"]; ok && !hasHostField(ctx.Entity.Fields, sortField) {
		return capir.EntityCapabilities{}, fmt.Errorf(
			"entity %s: lookup sort_field %q does not exist (PAT-002)", ctx.Entity.Name, sortField)
	}
	// on_delete must stay within the lookup legal space (RFC-0005).
	if onDelete != "restrict" && onDelete != "set_null" {
		return capir.EntityCapabilities{}, fmt.Errorf(
			"entity %s: lookup on_delete %q is invalid (allowed: restrict, set_null) (PAT-002)", ctx.Entity.Name, onDelete)
	}

	caps := capir.EntityCapabilities{
		Entity:        ctx.Entity.Name,
		Patterns:      []string{"lookup"},
		CatalogRole:   "lookup_catalog",
		DisplayField:  displayField,
		SentinelField: sentinelField,
		SortField:     sortField,
		AllowInactive: allowInactive,
	}
	// on_delete is recorded for documentation; enforcement lives on consumer
	// edges whose default strength is lookup (RFC-0005).
	_ = onDelete
	return caps, nil
}

// RenderTouches declares the Target IR semantics this Pattern relies on. The
// catalog is maintained through the companion crud pattern, so lookup reuses
// crud's actions and page kinds.
func (LookupPattern) RenderTouches() RenderTouches {
	return RenderTouches{
		Actions:   append([]string{}, crudActions...),
		PageKinds: append([]string{}, crudPageKinds...),
	}
}

// resolveLookupDisplayField prefers a name/title/label field, matching the
// lookup spec's display resolution precedence.
func resolveLookupDisplayField(fields []HostField) string {
	for _, name := range []string{"name", "title", "label"} {
		for _, f := range fields {
			if f.Name == name {
				return f.Name
			}
		}
	}
	return ""
}

func hasHostField(fields []HostField, name string) bool {
	for _, f := range fields {
		if f.Name == name {
			return true
		}
	}
	return false
}
