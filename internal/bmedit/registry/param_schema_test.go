package registry

import (
	"path/filepath"
	"runtime"
	"testing"
)

func paramTestRegistry(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller")
	}
	return filepath.Join(filepath.Dir(file), "..", "..", "..", "patterns", "registry")
}

func TestParamFieldKeepsNestedItemShape(t *testing.T) {
	patterns, err := LoadPatterns(paramTestRegistry(t))
	if err != nil {
		t.Fatal(err)
	}
	byName := map[string]PatternEntry{}
	for _, entry := range patterns {
		byName[entry.Name] = entry
	}
	lifecycle, ok := byName["lifecycle"]
	if !ok {
		t.Fatal("lifecycle pattern missing")
	}
	transitions, ok := lifecycle.Params["transitions"]
	if !ok {
		t.Fatal("transitions param missing")
	}
	if transitions.Type != "list" || transitions.Item == nil {
		t.Fatalf("transitions = %+v", transitions)
	}
	if transitions.Item.Type != "object" {
		t.Fatalf("item type = %q, want object", transitions.Item.Type)
	}
	for _, key := range []string{"from", "to", "action", "guard"} {
		if _, ok := transitions.Item.Fields[key]; !ok {
			t.Fatalf("item field %q missing: %+v", key, transitions.Item.Fields)
		}
	}
	wantRequired := []string{"from", "to", "action"}
	for i, key := range wantRequired {
		if i >= len(transitions.Item.RequiredFields) || transitions.Item.RequiredFields[i] != key {
			t.Fatalf("required fields = %v, want %v", transitions.Item.RequiredFields, wantRequired)
		}
	}
	if transitions.Item.Fields["guard"].Required {
		t.Fatal("guard is optional")
	}
}

func TestParamMapKeepsKeyValueSchema(t *testing.T) {
	patterns, err := LoadPatterns(paramTestRegistry(t))
	if err != nil {
		t.Fatal(err)
	}
	byName := map[string]PatternEntry{}
	for _, entry := range patterns {
		byName[entry.Name] = entry
	}
	rbac, ok := byName["rbac"]
	if !ok {
		t.Fatal("rbac pattern missing")
	}
	roles, ok := rbac.Params["roles"]
	if !ok || roles.Item == nil {
		t.Fatalf("rbac roles param = %+v", roles)
	}
	actions, ok := roles.Item.Fields["actions"]
	if !ok {
		t.Fatalf("roles item fields = %v", roles.Item.Fields)
	}
	if actions.Type != "map" || actions.Key == nil || actions.Value == nil || actions.Value.Type != "enum" {
		t.Fatalf("rbac actions map shape = %+v", actions)
	}
	if len(actions.Value.Values) != 2 {
		t.Fatalf("rbac actions enum values = %v", actions.Value.Values)
	}
}
