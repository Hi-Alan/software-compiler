package pattern

import (
	"fmt"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/trace"
)

// MasterDetailPattern declares a strong ownership relationship between a master
// (header) entity and its detail (line) entity. Per RFC-0005, the ownership
// strength is a Kernel EdgeCarrier bit (Field.type=reference / Relation); this
// Pattern projects the "strong ownership image" — cascade delete, required
// parent reference, line ordering — onto CapIR so the Lower pass and Target
// renderers can statically consume a single, authoritative strength predicate.
type MasterDetailPattern struct{}

func (MasterDetailPattern) Name() string { return "master-detail" }

type masterDetailConfig struct {
	CascadeDelete  bool   `yaml:"cascade_delete" json:"cascade_delete"`
	DeleteGuard    string `yaml:"delete_guard" json:"delete_guard"`
	LineOrderField string `yaml:"line_order_field" json:"line_order_field"`
	ParentField    string `yaml:"parent_field" json:"parent_field"`
}

func (MasterDetailPattern) Expand(ctx ExpandContext) (capir.EntityCapabilities, error) {
	cfg := masterDetailConfig{CascadeDelete: true}
	if err := decodeParams("master-detail", ctx.Params, &cfg); err != nil {
		return capir.EntityCapabilities{}, err
	}
	onDelete := "restrict"
	if cfg.CascadeDelete {
		onDelete = "cascade"
	}

	caps := capir.EntityCapabilities{
		Entity:   ctx.Entity.Name,
		Patterns: []string{"master-detail"},
	}

	// NEW: If delete_guard is set, host MUST have lifecycle (otherwise Guard can't evaluate).
	if cfg.DeleteGuard != "" {
		hasLifecycle := false
		for _, ref := range ctx.Patterns {
			if ref.Name == "lifecycle" {
				hasLifecycle = true
				break
			}
		}
		if !hasLifecycle {
			return capir.EntityCapabilities{}, fmt.Errorf(
				"entity %s: delete_guard requires lifecycle pattern on host (PAT-003)",
				ctx.Entity.Name,
			)
		}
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
			ParentField:    cfg.ParentField,
			LineOrderField: cfg.LineOrderField,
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

	if cfg.DeleteGuard != "" {
		caps.Constraints = append(caps.Constraints, capir.ExpressionRule{
			Kind:       "invariant",
			Expression: cfg.DeleteGuard,
			Message:    "delete_guard violation: cannot delete master while condition holds",
			Source:     trace.EntityElement(ctx.Entity.Name),
		})
	}

	return caps, nil
}

// RenderTouches declares the Target IR semantics this Pattern relies on.
// master-detail reuses crud's endpoints/pages; it adds cascade FK semantics on
// the backend resource relations, which the target's foreign-key column overlay renders.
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
