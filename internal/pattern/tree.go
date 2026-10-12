package pattern

import (
	"fmt"

	"github.com/Alan/SoftwareCompiler/internal/capir"
)

// TreePattern projects tree/hierarchy capabilities onto a host entity.
// It requires:
//   - parent_field: reference to self (PAT-002)
//   - root_mode: forest or single_root (PAT-002)
//   - on_delete_children: restrict, cascade, or reparent (PAT-002)
//
// This is a validation-only expander in the current wave: it checks
// parameter contracts and projects hierarchy_role / query_intents, but
// does not yet implement complex self-collection resolution or subtree traversal.
type TreePattern struct{}

func (TreePattern) Name() string { return "tree" }

type treeConfig struct {
	ParentField      string `json:"parent_field"`
	RootMode         string `json:"root_mode"`
	OnDeleteChildren string `json:"on_delete_children"`
	MaxDepth         *int64 `json:"max_depth"`
}

const (
	treeDefaultParent       = "parent"
	rootModeForest          = "forest"
	rootModeSingleRoot      = "single_root"
onDeleteRestrict  = "restrict"
	onDeleteCascade   = "cascade"
	onDeleteReparent  = "reparent"
)

func (TreePattern) Expand(ctx ExpandContext) (capir.EntityCapabilities, error) {
	var cfg treeConfig
	if err := decodeParams("tree", ctx.Params, &cfg); err != nil {
		return capir.EntityCapabilities{}, err
	}

	e := ctx.Entity.Name

	// --- root_mode REQUIRED & VALIDATION ---
	rootMode := cfg.RootMode
	if rootMode == "" {
		return capir.EntityCapabilities{}, patternDiagnostic("tree", e, "PAT-002",
			"tree requires root_mode (forest|single_root)")
	}
	switch rootMode {
	case rootModeForest, rootModeSingleRoot:
	default:
		return capir.EntityCapabilities{}, patternDiagnostic("tree", e, "PAT-002",
			fmt.Sprintf("tree root_mode %q is not one of forest|single_root", cfg.RootMode))
	}

	// --- on_delete_children REQUIRED & VALIDATION ---
onDelete := cfg.OnDeleteChildren
	if onDelete == "" {
		return capir.EntityCapabilities{}, patternDiagnostic("tree", e, "PAT-002",
			"tree requires on_delete_children (restrict|cascade|reparent)")
	}
	switch onDelete {
	case onDeleteRestrict, onDeleteCascade, onDeleteReparent:
	default:
		return capir.EntityCapabilities{}, patternDiagnostic("tree", e, "PAT-002",
			fmt.Sprintf("tree on_delete_children %q is not one of restrict|cascade|reparent", cfg.OnDeleteChildren))
	}

	// --- parent_field resolution (default "parent") ---
	parentField := cfg.ParentField
	if parentField == "" {
		parentField = treeDefaultParent
	}

	// --- parent must reference self ---
	var parentTarget string
	for _, f := range ctx.Entity.Fields {
		if f.Name == parentField && f.Type == "reference" {
			parentTarget = f.Target
			break
		}
	}
	if parentTarget == "" {
		return capir.EntityCapabilities{}, patternDiagnostic("tree", e, "PAT-002",
			fmt.Sprintf("tree parent_field %q not found or not a reference on host entity", parentField))
	}
	if parentTarget != ctx.Entity.Name && !hasSelfReferringRelation(ctx.Entity.Relations, parentField, ctx.Entity.Name) {
		return capir.EntityCapabilities{}, patternDiagnostic("tree", e, "PAT-002",
			fmt.Sprintf("tree parent_field %q is not a self reference to %s (got target %q)", parentField, ctx.Entity.Name, parentTarget))
	}

	// --- max_depth validation ---
	if cfg.MaxDepth != nil {
		if *cfg.MaxDepth < 1 {
			return capir.EntityCapabilities{}, patternDiagnostic("tree", e, "PAT-002",
				fmt.Sprintf("tree max_depth %d must be >= 1", *cfg.MaxDepth))
		}
	}

	// --- SelfCollection ambiguity check ---
	selfCollections := countSelfReferringCollections(ctx.Entity.Relations, ctx.Entity.Name)
	if selfCollections > 1 {
		return capir.EntityCapabilities{}, patternDiagnostic("tree", e, "PAT-002",
			fmt.Sprintf("tree has %d self-referential collections — ambiguous parent resolution (need exactly one or rely on parent_field)", selfCollections))
	}

	// --- Capability projection ---
	qi := []string{"list_children"}

	if rootMode == rootModeForest {
		qi = []string{"list_roots", "list_children", "subtree"}
	} else { // single_root
		qi = []string{"path_to_root", "ancestors", "list_children"}
	}

	// The runtime data checks this host's tree edges must reject. These are
	// the tree pattern's declared validation_kinds
	// (patterns/registry/tree.yaml, op `project_validation_intents`) and are
	// the same set for every root mode: acyclicity, the self-parent and
	// descendant-parent rejections hold for a single-parent hierarchy
	// whichever root policy it declares. They are compile-time *intent* only
	// — the target/middleware owns enforcement — but they are what the
	// registry's accepted example expects the capability IR to carry, so
	// projecting them is the contract, not an optional extra.
	vk := []string{"acyclic", "not_self_parent", "not_descendant_parent", "root_mode"}

	// --- SelfTree relation (if no ambiguity) ---
	var relations []capir.EntityRelation
	if selfCollections <= 1 {
		relations = []capir.EntityRelation{
			{
				Name:           "children",
				Kind:           "collection",
				Target:         ctx.Entity.Name, // self-reference
				SelfTree:       true,
				DeleteBehavior: onDelete,
				ParentField:    parentField,
			},
		}
	}

	return capir.EntityCapabilities{
		Entity:             e,
		Patterns:           []string{"tree"},
		HasTree:            true,
		RootMode:           rootMode,
		OnDeleteChildren:   onDelete,
		MaxDepth:           cfg.MaxDepth, // nil = unbounded
		QueryIntents:       qi,
		ValidationKinds:    vk,
		Relations:          relations,
	}, nil
}

// hasSelfReferringRelation checks if a relation exists with the given name and self-referencing target.
func hasSelfReferringRelation(relations []HostRelation, name, selfTarget string) bool {
	for _, r := range relations {
		if r.Name == name && r.Target == selfTarget && r.Type == "collection" {
			return true
		}
	}
	return false
}

// countSelfReferringCollections counts collections that reference the given entity.
func countSelfReferringCollections(relations []HostRelation, selfTarget string) int {
	count := 0
	for _, r := range relations {
		if r.Type == "collection" && r.Target == selfTarget {
			count++
		}
	}
	return count
}
