package metamodel

import (
	"encoding/json"
	"path/filepath"
	"runtime"
	"testing"
)

func TestBuildMarshalsPatterns(t *testing.T) {
	reg := registryDir(t)
	doc, err := Build(reg)
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Patterns) == 0 {
		t.Fatal("expected patterns")
	}
	if len(doc.FieldTypes) == 0 {
		t.Fatal("expected field types")
	}
	body, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	if len(body) < 100 {
		t.Fatalf("short json: %d", len(body))
	}
	if doc.Unavailable[0].ID != "interaction.shell" {
		t.Fatalf("unavailable: %+v", doc.Unavailable)
	}
}

func registryDir(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller")
	}
	return filepath.Join(filepath.Dir(file), "..", "..", "patterns", "registry")
}
