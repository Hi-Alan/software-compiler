package pattern_test

import (
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/pattern"
)

// crud_actions_test.go — the crud actions param face (RFC-0020 §5, S5b-B
// batch 1). The closed set is {list, get, create, update, delete}; the
// default is all five verbs in the canonical order, so a param-less
// declaration keeps the pre-RFC expansion byte for byte (the golden
// preservation contract). Negatives: PAT-CRUD-001 (outside the closed
// set), PAT-CRUD-002 (duplicate), PAT-CRUD-003 (empty subset or list
// omitted). Positives: the subset reassembles in canonical order and the
// page surface converges with the verbs.

func crudActionsCtx() pattern.ExpandContext {
	return pattern.ExpandContext{
		Entity: pattern.HostEntityFrom(
			"Customer",
			"客户",
			[]pattern.HostField{
				{Name: "name", Type: "string"},
				{Name: "phone", Type: "string"},
			},
			[]string{"name", "phone"},
			[]string{"name", "phone"},
		),
	}
}

func TestCrudActionsParamNegatives(t *testing.T) {
	cases := []struct {
		name    string
		actions []string
		code    string
	}{
		{
			name:    "PAT-CRUD-001 verb outside the closed set",
			actions: []string{"list", "fetch"},
			code:    "PAT-CRUD-001",
		},
		{
			name:    "PAT-CRUD-002 duplicate verb",
			actions: []string{"list", "get", "get"},
			code:    "PAT-CRUD-002",
		},
		{
			name:    "PAT-CRUD-003 empty subset",
			actions: []string{},
			code:    "PAT-CRUD-003",
		},
		{
			name:    "PAT-CRUD-003 subset omits list",
			actions: []string{"get", "update"},
			code:    "PAT-CRUD-003",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := crudActionsCtx()
			ctx.Params = map[string]any{"actions": tc.actions}
			_, err := pattern.CrudPattern{}.Expand(ctx)
			if err == nil {
				t.Fatal("expected error")
			}
			if !strings.Contains(err.Error(), tc.code) {
				t.Fatalf("expected error mentioning %s, got: %v", tc.code, err)
			}
		})
	}
}

func TestCrudActionsParamDefaultIsAllFive(t *testing.T) {
	// nil (absent) params = all five verbs in the canonical order — the
	// golden-preserving default (owner ruling Q1: identical for business
	// entities and catalog hosts).
	got, err := pattern.CrudPattern{}.Expand(crudActionsCtx())
	if err != nil {
		t.Fatal(err)
	}
	actions := got.Endpoints[0].Actions
	want := []string{"list", "create", "get", "update", "delete"}
	if len(actions) != len(want) {
		t.Fatalf("actions = %v, want %v", actions, want)
	}
	for i := range want {
		if actions[i] != want[i] {
			t.Fatalf("actions[%d] = %q, want %q (canonical order)", i, actions[i], want[i])
		}
	}
}

func TestCrudActionsSubsetReassemblesInCanonicalOrder(t *testing.T) {
	// The declaration order must not leak into the expansion: the subset is
	// reassembled in the canonical verb order so two declarations of the
	// same set expand identically (determinism contract).
	ctx := crudActionsCtx()
	ctx.Params = map[string]any{"actions": []string{"update", "list", "get"}}
	got, err := pattern.CrudPattern{}.Expand(ctx)
	if err != nil {
		t.Fatal(err)
	}
	actions := got.Endpoints[0].Actions
	want := []string{"list", "get", "update"}
	if len(actions) != len(want) {
		t.Fatalf("actions = %v, want %v", actions, want)
	}
	for i := range want {
		if actions[i] != want[i] {
			t.Fatalf("actions[%d] = %q, want %q", i, actions[i], want[i])
		}
	}
}

func TestCrudActionsReadOnlyHost(t *testing.T) {
	// A read-only host declares actions: [list] explicitly (the Q1 catalog
	// note): one endpoint, one verb, and no forms at all — the page surface
	// converges with the verbs.
	ctx := crudActionsCtx()
	ctx.Params = map[string]any{"actions": []string{"list"}}
	got, err := pattern.CrudPattern{}.Expand(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if acts := got.Endpoints[0].Actions; len(acts) != 1 || acts[0] != "list" {
		t.Fatalf("actions = %v, want [list]", acts)
	}
	if len(got.Pages) != 1 {
		t.Fatalf("pages = %d, want 1 (list only, no create/edit forms)", len(got.Pages))
	}
	if got.Pages[0].Kind != "list" {
		t.Fatalf("pages[0].Kind = %q, want list", got.Pages[0].Kind)
	}
}

func TestCrudActionsPagesConvergeWithVerbs(t *testing.T) {
	// create form rides the create verb, edit form the update verb: a
	// subset with create but not update has exactly one form page (and
	// vice versa).
	ctx := crudActionsCtx()
	ctx.Params = map[string]any{"actions": []string{"list", "get", "create"}}
	got, err := pattern.CrudPattern{}.Expand(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Pages) != 2 {
		t.Fatalf("pages = %d, want 2 (list + create form)", len(got.Pages))
	}
	if got.Pages[1].Kind != "form" || got.Pages[1].Path != "/customers/create" {
		t.Fatalf("pages[1] = %+v, want create form", got.Pages[1])
	}
}
