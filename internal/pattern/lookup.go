package pattern

import (
	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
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
	filter := paramStr(params, "filter", "")
	displayI18n := paramBool(params, "display_i18n", false)
	codeField := paramStr(params, "code_field", "")

	// Resolve the display field when not explicitly provided.
	if displayField == "" {
		displayField = resolveLookupDisplayField(ctx.Entity.Fields)
	}
	if displayField == "" {
		return capir.EntityCapabilities{}, diagnostic.Failf("PAT-002",
			"entity %s: lookup requires a resolvable display_field (set params.display_field or add a name/title/label field)",
			ctx.Entity.Name)
	}
	if !hasHostField(ctx.Entity.Fields, displayField) {
		return capir.EntityCapabilities{}, diagnostic.Failf("PAT-002",
			"entity %s: lookup display_field %q does not exist", ctx.Entity.Name, displayField)
	}

	// Custom-named sentinel/sort fields must exist on the host.
	if _, ok := params["sentinel_field"]; ok && !hasHostField(ctx.Entity.Fields, sentinelField) {
		return capir.EntityCapabilities{}, diagnostic.Failf("PAT-002",
			"entity %s: lookup sentinel_field %q does not exist", ctx.Entity.Name, sentinelField)
	}
	if _, ok := params["sort_field"]; ok && !hasHostField(ctx.Entity.Fields, sortField) {
		return capir.EntityCapabilities{}, diagnostic.Failf("PAT-002",
			"entity %s: lookup sort_field %q does not exist", ctx.Entity.Name, sortField)
	}

	// on_delete must stay within the lookup legal space.
	if onDelete != "restrict" && onDelete != "set_null" {
		return capir.EntityCapabilities{}, diagnostic.Failf("PAT-002",
			"entity %s: lookup on_delete %q is invalid (allowed: restrict, set_null)", ctx.Entity.Name, onDelete)
	}

	// code_field validation: if present and non-empty must be an existing host field.
	if codeField != "" && !hasHostField(ctx.Entity.Fields, codeField) {
		return capir.EntityCapabilities{}, diagnostic.Failf("KERN-009",
			"entity %s: lookup code_field %q does not exist on the host", ctx.Entity.Name, codeField)
	}

	// display_i18n validation: when true, display_field MUST be localized_string type.
	if displayI18n {
		displayFieldType := ""
		for _, f := range ctx.Entity.Fields {
			if f.Name == displayField {
				displayFieldType = f.Type
			}
		}
		if displayFieldType != "localized_string" && displayFieldType != "" {
			return capir.EntityCapabilities{}, diagnostic.Failf("PAT-002",
				"entity %s: lookup display_i18n=true but display_field %q type is %q, expected localized_string",
				ctx.Entity.Name, displayField, displayFieldType)
		}
	}

	// allow_inactive: if true but host has no active/archived discriminator, error.
	if allowInactive {
		hasDiscriminator := false
		for _, fieldName := range []string{"is_active", "active", "status", "record_status"} {
			if hasHostField(ctx.Entity.Fields, fieldName) {
				hasDiscriminator = true
				break
			}
		}
		if !hasDiscriminator {
			return capir.EntityCapabilities{}, diagnostic.Failf("PAT-002",
				"entity %s: lookup allow_inactive requires an active/archived discriminator field (e.g. is_active or record_status), found none",
				ctx.Entity.Name)
		}
	}

	caps := capir.EntityCapabilities{
		Entity:        ctx.Entity.Name,
		Patterns:      []string{"lookup"},
		CatalogRole:   "lookup_catalog",
		DisplayField:  displayField,
		SentinelField: sentinelField,
		SortField:     sortField,
		AllowInactive: allowInactive,
		Filter:        filter,
		DisplayI18n:   displayI18n,
		CodeField:     codeField,
	}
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
