package pattern

import (
	"github.com/Alan/SoftwareCompiler/internal/capir"
)

// MasterDetailPattern declares a strong ownership relationship between a master
// (header) entity and its detail (line) entity. Per RFC-0005, the ownership
// strength is a Kernel EdgeCarrier bit (Field.type=reference / Relation); this
// Pattern projects the "strong ownership image" — cascade delete, required
// parent reference, line ordering — onto CapIR so the Lower pass and Target
// renderers can statically consume a single, authoritative strength predicate.
type MasterDetailPattern struct{}

func (MasterDetailPattern) Name() string { return "master-detail" }

func (MasterDetailPattern) Expand(ctx ExpandContext) (capir.EntityCapabilities, error) {
	params := ctx.Params
	cascadeDelete := paramBool(params, "cascade_delete", true)
	lineOrderField := paramStr(params, "line_order_field", "")
	parentField := paramStr(params, "parent_field", "")

	onDelete := "restrict"
	if cascadeDelete {
		onDelete = "cascade"
	}

	caps := capir.EntityCapabilities{
		Entity:   ctx.Entity.Name,
		Patterns: []string{"master-detail"},
	}

	for _, rel := range ctx.Entity.Relations {
		if rel.Type != "collection" || rel.Strength != "master_detail" {
			continue
		}
		caps.Relations = append(caps.Relations, capir.EntityRelation{
			Name:           rel.Name,
			Kind:           "collection",
			Target:         rel.Target,
			Strength:       "master_detail",
			ParentField:    parentField,
			LineOrderField: lineOrderField,
			OnDelete:       onDelete,
		})
	}

	for _, f := range ctx.Entity.Fields {
		if f.Type != "reference" || f.Strength != "master_detail" {
			continue
		}
		caps.Relations = append(caps.Relations, capir.EntityRelation{
			Name:     f.Name,
			Kind:     "reference",
			Target:   f.Target,
			Strength: "master_detail",
			OnDelete: onDelete,
		})
	}

	return caps, nil
}

// RenderTouches declares the Target IR semantics this Pattern relies on.
// master-detail reuses crud's endpoints/pages; it adds cascade FK semantics on
// the backend resource relations, which Laravel renders via the foreignId overlay.
func (MasterDetailPattern) RenderTouches() RenderTouches {
	return RenderTouches{
		Actions:   append([]string{}, crudActions...),
		PageKinds: append([]string{}, crudPageKinds...),
	}
}

func paramStr(params map[string]any, key, def string) string {
	if params == nil {
		return def
	}
	if v, ok := params[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return def
}

func paramBool(params map[string]any, key string, def bool) bool {
	if params == nil {
		return def
	}
	if v, ok := params[key]; ok {
		if b, ok := v.(bool); ok {
			return b
		}
	}
	return def
}

func hasField(fields []HostField, name string) bool {
	for _, f := range fields {
		if f.Name == name {
			return true
		}
	}
	return false
}
