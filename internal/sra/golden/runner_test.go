package golden_test

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/sra/golden"
)

func schemaRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	// internal/sra/golden → repo root → packages/sra-schema
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", "..", "packages", "sra-schema"))
	return root
}

func TestValidateSchemaAndGoldens(t *testing.T) {
	if err := golden.ValidateTree(schemaRoot(t)); err != nil {
		t.Fatal(err)
	}
}

func TestLoadStatePriorityGolden(t *testing.T) {
	path := filepath.Join(schemaRoot(t), "golden", "state-priority.yaml")
	fix, err := golden.LoadFixture(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(fix.Cases) < 2 {
		t.Fatalf("expected >=2 cases, got %d", len(fix.Cases))
	}
	if fix.Cases[0]["id"] != "TC-STATE-01" {
		t.Fatalf("unexpected first case id: %v", fix.Cases[0]["id"])
	}
}
