package pattern_test

import (
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/pattern"
)

// treeSalesOrgHost is the SalesOrg self-reference tree from tree.yaml:
// nullable `parent` reference to itself, with a sibling_order integer field.
func treeSalesOrgHost() pattern.HostEntity {
	fields := []pattern.HostField{
		{Name: "name", Type: "string", Required: true},
		{Name: "parent", Type: "reference", Target: "SalesOrg"},
		{Name: "sibling_order", Type: "integer"},
	}
	return pattern.HostEntityFrom(
		"SalesOrg",
		"销售组织",
		fields,
		[]string{"name"},
		[]string{"name", "parent"},
	)
}

// salesOrgWithSingleSelfCollection adds exactly one self-referential child
// collection so the default children_relation resolves without a parameter.
func salesOrgWithSelfCollection() pattern.HostEntity {
	host := treeSalesOrgHost()
	host.Relations = []pattern.HostRelation{
		{Name: "children", Type: "collection", Target: "SalesOrg"},
	}
	return host
}

func TestTreeExpandHappyPath(t *testing.T) {
	got, err := pattern.TreePattern{}.Expand(pattern.ExpandContext{
		Entity: treeSalesOrgHost(),
		Params: map[string]any{
			"parent_field":       "parent",
			"root_mode":          "forest",
			"on_delete_children": "restrict",
			"max_depth":          int64(5),
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Entity != "SalesOrg" || got.Patterns[0] != "tree" {
		t.Fatalf("entity/pattern = %q/%v", got.Entity, got.Patterns)
	}
	if !got.HasTree || got.RootMode != "forest" || got.OnDeleteChildren != "restrict" {
		t.Fatalf("tree projection = %+v", got)
	}
	if got.MaxDepth == nil || *got.MaxDepth != 5 {
		t.Fatalf("max_depth = %v, want 5", got.MaxDepth)
	}
	if got.QueryIntents[0] != "list_roots" || got.QueryIntents[2] != "subtree" {
		t.Fatalf("query_intents = %v", got.QueryIntents)
	}
	// The declared runtime data checks. patterns/registry/tree.yaml's accepted
	// example expects exactly this set on the projected capability IR, and
	// the field used to have no producer at all — a zero here is the exact
	// regression this assertion exists to catch.
	wantValidations := []string{"acyclic", "not_self_parent", "not_descendant_parent", "root_mode"}
	if len(got.ValidationKinds) != len(wantValidations) {
		t.Fatalf("validation_kinds = %v, want %v", got.ValidationKinds, wantValidations)
	}
	for i, want := range wantValidations {
		if got.ValidationKinds[i] != want {
			t.Errorf("validation_kinds[%d] = %q, want %q", i, got.ValidationKinds[i], want)
		}
	}

	var selfTree *capir.EntityRelation
	for i := range got.Relations {
		if got.Relations[i].SelfTree {
			selfTree = &got.Relations[i]
		}
	}
	if selfTree == nil {
		t.Fatal("expected a self-tree collection edge projected")
	}
	if selfTree.Kind != "collection" || selfTree.Target != "SalesOrg" {
		t.Fatalf("self-tree edge kind/target = %q/%q", selfTree.Kind, selfTree.Target)
	}
	if selfTree.DeleteBehavior != "restrict" {
		t.Fatalf("delete_behavior = %q, want restrict", selfTree.DeleteBehavior)
	}
}

func TestTreeDefaultParentField(t *testing.T) {
	// parent_field omitted → resolves to the default "parent".
	got, err := pattern.TreePattern{}.Expand(pattern.ExpandContext{
		Entity: treeSalesOrgHost(),
		Params: map[string]any{
			"root_mode":          "single_root",
			"on_delete_children": "reparent",
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Relations[0].ParentField != "parent" {
		t.Fatalf("parent_field default = %q, want parent", got.Relations[0].ParentField)
	}
}

func TestTreeAmbiguousSelfCollections(t *testing.T) {
	// Two existing self-referential host collections → ambiguous (PAT-002);
	// resolve_or_inject_self_collection requires a single, resolvable target.
	host := treeSalesOrgHost()
	host.Relations = []pattern.HostRelation{
		{Name: "children", Type: "collection", Target: "SalesOrg"},
		{Name: "descendants", Type: "collection", Target: "SalesOrg"},
	}
	_, err := pattern.TreePattern{}.Expand(pattern.ExpandContext{
		Entity: host,
		Params: map[string]any{
			"root_mode":          "forest",
			"on_delete_children": "cascade",
		},
	})
	if err == nil || !strings.Contains(err.Error(), "ambiguous") {
		t.Fatalf("expected ambiguous self-collection error, got %v", err)
	}
}

func TestTreeAutoResolvesUniqueSelfCollection(t *testing.T) {
	// A single existing self-collection named "descendants" is auto-adopted.
	got, err := pattern.TreePattern{}.Expand(pattern.ExpandContext{
		Entity: salesOrgWithSelfCollection(),
		Params: map[string]any{
			"root_mode":          "forest",
			"on_delete_children": "cascade",
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Relations[0].Name != "children" {
		t.Fatalf("default children_relation = %q, want resolved self-collection", got.Relations[0].Name)
	}
}

func TestTreeRequiresRootMode(t *testing.T) {
	_, err := pattern.TreePattern{}.Expand(pattern.ExpandContext{
		Entity: treeSalesOrgHost(),
		Params: map[string]any{
			"on_delete_children": "restrict",
		},
	})
	if err == nil || !strings.Contains(err.Error(), "root_mode") {
		t.Fatalf("expected root_mode required error, got %v", err)
	}
}

func TestTreeInvalidRootMode(t *testing.T) {
	_, err := pattern.TreePattern{}.Expand(pattern.ExpandContext{
		Entity: treeSalesOrgHost(),
		Params: map[string]any{
			"root_mode":          "single_root",
			"on_delete_children": "restrict",
		},
	})
	_ = err

	_, err = pattern.TreePattern{}.Expand(pattern.ExpandContext{
		Entity: treeSalesOrgHost(),
		Params: map[string]any{
			"root_mode":          "binary",
			"on_delete_children": "restrict",
		},
	})
	if err == nil || !strings.Contains(err.Error(), "root_mode") {
		t.Fatalf("expected invalid root_mode error, got %v", err)
	}
}

func TestTreeInvalidOnDeleteChildren(t *testing.T) {
	_, err := pattern.TreePattern{}.Expand(pattern.ExpandContext{
		Entity: treeSalesOrgHost(),
		Params: map[string]any{
			"root_mode":          "forest",
			"on_delete_children": "explode",
		},
	})
	if err == nil || !strings.Contains(err.Error(), "on_delete_children") {
		t.Fatalf("expected invalid on_delete_children error, got %v", err)
	}
}

func TestTreeParentTargetMismatch(t *testing.T) {
	// `parent` references a different entity → PAT-002 (self reference required).
	host := pattern.HostEntityFrom(
		"SalesOrg",
		"销售组织",
		[]pattern.HostField{
			{Name: "name", Type: "string", Required: true},
			{Name: "parent", Type: "reference", Target: "Customer"},
		},
		[]string{"name"},
		[]string{"name", "parent"},
	)
	_, err := pattern.TreePattern{}.Expand(pattern.ExpandContext{
		Entity: host,
		Params: map[string]any{
			"root_mode":          "forest",
			"on_delete_children": "restrict",
		},
	})
	if err == nil || !strings.Contains(err.Error(), "self reference") {
		t.Fatalf("expected self-reference mismatch error, got %v", err)
	}
}

func TestTreeInvalidMaxDepth(t *testing.T) {
	_, err := pattern.TreePattern{}.Expand(pattern.ExpandContext{
		Entity: treeSalesOrgHost(),
		Params: map[string]any{
			"root_mode":          "forest",
			"on_delete_children": "cascade",
			"max_depth":          int64(0),
		},
	})
	if err == nil || !strings.Contains(err.Error(), "max_depth") {
		t.Fatalf("expected max_depth >= 1 error, got %v", err)
	}
}
