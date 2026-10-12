package compile_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/compile"
	"github.com/Alan/SoftwareCompiler/internal/tir2"
	"gopkg.in/yaml.v3"
)

// The S3a-2 relation/lifecycle tests: master-detail and tree relation
// projections, the terminal-state deny guard (GAP-006's v2 closure) and the
// lifecycle field-rule write narrowing. Each semantic case pairs a positive
// assertion with the GAP-006 mutation protocol — the declaration is removed
// and the v2 artifacts must change (guard / state rules disappear).

// compileV2Fixture compiles one testdata fixture with the v2 pipeline and
// decodes both .v2 IR artifacts.
func compileV2Fixture(t *testing.T, name string) (*tir2.Backend, *tir2.Frontend) {
	t.Helper()
	inputDir := filepath.Join("testdata", "v2rel", name)
	outputDir := t.TempDir()
	if _, err := compile.Run(compile.Options{
		InputDir:  inputDir,
		OutputDir: outputDir,
		Pipeline:  compile.PipelineV2,
	}); err != nil {
		t.Fatalf("v2 compile %s: %v", name, err)
	}
	return readV2IR(t, outputDir)
}

// compileV2Mutated copies the fixture, rewrites business.ir.yaml with the
// given replacements, compiles the copy, and decodes both artifacts. It is
// the mutation half of the protocol: the declaration under test is deleted
// and the products must change.
func compileV2Mutated(t *testing.T, name string, replacements map[string]string) (*tir2.Backend, *tir2.Frontend) {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("testdata", "v2rel", name, "business.ir.yaml"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	mutated := string(body)
	for from, to := range replacements {
		if !strings.Contains(mutated, from) {
			t.Fatalf("mutation source text %q not found in fixture %s", from, name)
		}
		mutated = strings.ReplaceAll(mutated, from, to)
	}
	inputDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(inputDir, "business.ir.yaml"), []byte(mutated), 0o600); err != nil {
		t.Fatalf("write mutated fixture: %v", err)
	}
	outputDir := t.TempDir()
	if _, err := compile.Run(compile.Options{
		InputDir:  inputDir,
		OutputDir: outputDir,
		Pipeline:  compile.PipelineV2,
	}); err != nil {
		t.Fatalf("v2 compile mutated %s: %v", name, err)
	}
	return readV2IR(t, outputDir)
}

func readV2IR(t *testing.T, outputDir string) (*tir2.Backend, *tir2.Frontend) {
	t.Helper()
	var backend tir2.Backend
	var frontend tir2.Frontend
	read := func(name string, into any) {
		t.Helper()
		body, err := os.ReadFile(filepath.Join(outputDir, "ir", name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		if err := yaml.Unmarshal(body, into); err != nil {
			t.Fatalf("decode %s: %v", name, err)
		}
	}
	read("backend.ir.v2.yaml", &backend)
	read("frontend.ir.v2.yaml", &frontend)
	return &backend, &frontend
}

// endpointOf returns the (single) endpoint serving the named resource.
func endpointOf(t *testing.T, backend *tir2.Backend, resource string) *tir2.Endpoint {
	t.Helper()
	var found *tir2.Endpoint
	for i := range backend.Endpoints {
		if backend.Endpoints[i].Resource == resource {
			if found != nil {
				t.Fatalf("resource %s has more than one endpoint", resource)
			}
			found = &backend.Endpoints[i]
		}
	}
	if found == nil {
		t.Fatalf("resource %s has no endpoint", resource)
	}
	return found
}

// relationOf returns the named relation edge of one entity.
func relationOf(t *testing.T, backend *tir2.Backend, from, name string) *tir2.Relation {
	t.Helper()
	var found *tir2.Relation
	for i := range backend.Relations {
		r := &backend.Relations[i]
		if r.From == from && r.Name == name {
			if found != nil {
				t.Fatalf("relation %s.%s appears more than once", from, name)
			}
			found = r
		}
	}
	if found == nil {
		t.Fatalf("relation %s.%s not found in the v2 backend IR", from, name)
	}
	return found
}

// TestV2TerminalStateDenyGuard closes GAP-006 on the v2 side: terminal
// states declared on the lifecycle are projected as a structured guard on
// the entity's endpoint — update and delete are denied while the record
// sits in a terminal state (patterns/registry/lifecycle.yaml:
// terminal_states_deny_update_delete_by_default). Deleting the
// params.terminal declaration must remove the guard and change the
// artifacts; a terminal that only rode along as machine facts changed
// nothing in v1 (gap.md GAP-006).
func TestV2TerminalStateDenyGuard(t *testing.T) {
	backend, _ := compileV2Fixture(t, "lifecycle")
	ep := endpointOf(t, backend, "Ticket")
	if len(ep.Guards) != 1 {
		t.Fatalf("endpoint Ticket must carry exactly one guard, got %+v", ep.Guards)
	}
	guard := ep.Guards[0]
	if guard.Kind != "terminal_state_deny" {
		t.Errorf("guard kind = %q, want terminal_state_deny", guard.Kind)
	}
	if len(guard.Actions) != 2 || guard.Actions[0] != "update" || guard.Actions[1] != "delete" {
		t.Errorf("guard actions = %v, want [update delete]", guard.Actions)
	}
	if guard.StateField != "state" {
		t.Errorf("guard state field = %q, want state", guard.StateField)
	}
	if len(guard.States) != 1 || guard.States[0] != "closed" {
		t.Errorf("guard states = %v, want [closed]", guard.States)
	}

	// Mutation (GAP-006 protocol): delete the params.terminal declaration;
	// the guard must disappear from the v2 products.
	mutBackend, _ := compileV2Mutated(t, "lifecycle", map[string]string{
		"          terminal: [closed]\n": "",
	})
	mutEp := endpointOf(t, mutBackend, "Ticket")
	if len(mutEp.Guards) != 0 {
		t.Fatalf("removing params.terminal must remove the endpoint guard, got %+v", mutEp.Guards)
	}
}

// TestV2LifecycleFieldRulesStateRules locks the write-path enforcement of
// the lifecycle field rules: a state that declares field_rules narrows the
// endpoint's update contract (the structured per-state rule set the target
// renders as server 422 rules and client disabled state), and the frontend
// page's lifecycle slice carries the same facts for form narrowing.
// Removing the field_rules declaration must remove them from the products.
func TestV2LifecycleFieldRulesStateRules(t *testing.T) {
	backend, frontend := compileV2Fixture(t, "lifecycle")
	ep := endpointOf(t, backend, "Ticket")
	if len(ep.StateRules) != 1 {
		t.Fatalf("endpoint Ticket must carry exactly one state rule, got %+v", ep.StateRules)
	}
	rule := ep.StateRules[0]
	if rule.State != "open" {
		t.Errorf("state rule state = %q, want open", rule.State)
	}
	if len(rule.Required) != 1 || rule.Required[0] != "title" {
		t.Errorf("state rule required = %v, want [title]", rule.Required)
	}

	var page *tir2.Page
	for i := range frontend.Pages {
		if frontend.Pages[i].Entity == "Ticket" && frontend.Pages[i].Kind == "form" {
			page = &frontend.Pages[i]
		}
	}
	if page == nil || page.Lifecycle == nil {
		t.Fatalf("Ticket form page must carry the lifecycle slice")
	}
	if len(page.Lifecycle.FieldRules) != 1 {
		t.Fatalf("page lifecycle must carry one state's field rules, got %+v", page.Lifecycle.FieldRules)
	}
	if got := page.Lifecycle.FieldRules["open"]; len(got.Required) != 1 || got.Required[0] != "title" {
		t.Errorf("page lifecycle field rules for open = %+v, want required [title]", got)
	}

	mutBackend, mutFrontend := compileV2Mutated(t, "lifecycle", map[string]string{
		"          field_rules:\n            open:\n              required: [title]\n": "",
	})
	mutEp := endpointOf(t, mutBackend, "Ticket")
	if len(mutEp.StateRules) != 0 {
		t.Fatalf("removing field_rules must remove the endpoint state rules, got %+v", mutEp.StateRules)
	}
	for i := range mutFrontend.Pages {
		if mutFrontend.Pages[i].Entity == "Ticket" && mutFrontend.Pages[i].Lifecycle != nil &&
			len(mutFrontend.Pages[i].Lifecycle.FieldRules) != 0 {
			t.Fatalf("removing field_rules must clear the page lifecycle field rules")
		}
	}
}

// TestV2MasterDetailRelations locks the master-detail relation projections:
// the strong-ownership edges carry the pattern's parent_field and
// line_order_field, and the FK delete behavior follows the pattern's
// cascade_delete parameter — cascade by default, restrict when the author
// turns it off (an explicit pattern projection overrides the strength
// default; an explicit BIR on_delete still wins).
func TestV2MasterDetailRelations(t *testing.T) {
	backend, _ := compileV2Fixture(t, "md")

	lines := relationOf(t, backend, "Order", "lines")
	if lines.Kind != "collection" || lines.Strength != "master_detail" {
		t.Errorf("Order.lines = %s/%s, want collection/master_detail", lines.Kind, lines.Strength)
	}
	if lines.Column != "order_id" {
		t.Errorf("Order.lines FK column = %q, want order_id (the child-side FK)", lines.Column)
	}
	if lines.OnDelete != "cascade" {
		t.Errorf("Order.lines on_delete = %q, want cascade (cascade_delete default)", lines.OnDelete)
	}
	if lines.ParentField != "order" || lines.LineOrderField != "seq" {
		t.Errorf("Order.lines parent/line-order = %q/%q, want order/seq", lines.ParentField, lines.LineOrderField)
	}

	back := relationOf(t, backend, "Line", "order")
	if back.Kind != "reference" || back.Strength != "master_detail" {
		t.Errorf("Line.order = %s/%s, want reference/master_detail", back.Kind, back.Strength)
	}
	if back.Column != "order_id" {
		t.Errorf("Line.order FK column = %q, want order_id (both directions resolve to the same FK)", back.Column)
	}
	if back.OnDelete != "cascade" {
		t.Errorf("Line.order on_delete = %q, want cascade", back.OnDelete)
	}

	// cascade_delete: false projects restrict on both directions of the edge.
	restrictBackend, _ := compileV2Fixture(t, "md-restrict")
	if got := relationOf(t, restrictBackend, "Order", "lines").OnDelete; got != "restrict" {
		t.Errorf("md-restrict Order.lines on_delete = %q, want restrict", got)
	}
	if got := relationOf(t, restrictBackend, "Line", "order").OnDelete; got != "restrict" {
		t.Errorf("md-restrict Line.order on_delete = %q, want restrict", got)
	}
}

// TestV2TreeHierarchy locks the tree pattern's projections: the entity
// carries the hierarchy facts (root mode, parent field, delete policy, max
// depth, query intents), the self collection edge is marked self_tree with
// the declared on_delete_children, and the parent self-reference FK carries
// the mapped delete clause so the database backs the no-orphan policy.
func TestV2TreeHierarchy(t *testing.T) {
	backend, _ := compileV2Fixture(t, "tree")

	var entity *tir2.Entity
	for i := range backend.Entities {
		if backend.Entities[i].Name == "Category" {
			entity = &backend.Entities[i]
		}
	}
	if entity == nil {
		t.Fatalf("entity Category not found")
	}
	if entity.Tree == nil {
		t.Fatalf("entity Category must carry the tree hierarchy facts")
	}
	tree := entity.Tree
	if tree.RootMode != "forest" {
		t.Errorf("tree root mode = %q, want forest", tree.RootMode)
	}
	if tree.ParentField != "parent" {
		t.Errorf("tree parent field = %q, want parent", tree.ParentField)
	}
	if tree.OnDeleteChildren != "restrict" {
		t.Errorf("tree on_delete_children = %q, want restrict", tree.OnDeleteChildren)
	}
	if len(tree.QueryIntents) != 3 {
		t.Errorf("tree query intents = %v, want the forest triple", tree.QueryIntents)
	}
	// The declared runtime data checks are the declared sibling of the
	// traversal intents: the registry's accepted example (tree.yaml,
	// op project_validation_intents) expects all four on every tree host,
	// and the target IR must be able to carry them. Zero here would mean the
	// projection silently dropped a declared capability again.
	wantValidations := []string{"acyclic", "not_self_parent", "not_descendant_parent", "root_mode"}
	if len(tree.ValidationKinds) != len(wantValidations) {
		t.Fatalf("tree validation kinds = %v, want %v", tree.ValidationKinds, wantValidations)
	}
	for i, want := range wantValidations {
		if tree.ValidationKinds[i] != want {
			t.Errorf("tree validation kinds[%d] = %q, want %q", i, tree.ValidationKinds[i], want)
		}
	}

	children := relationOf(t, backend, "Category", "children")
	if !children.SelfTree {
		t.Errorf("Category.children must be marked self_tree")
	}
	if children.DeleteBehavior != "restrict" {
		t.Errorf("Category.children delete behavior = %q, want restrict", children.DeleteBehavior)
	}
	if children.Column != "category_id" {
		t.Errorf("Category.children FK column = %q, want category_id (self FK)", children.Column)
	}

	parent := relationOf(t, backend, "Category", "parent")
	if parent.OnDelete != "restrict" {
		t.Errorf("Category.parent on_delete = %q, want restrict (mapped from on_delete_children)", parent.OnDelete)
	}
}
