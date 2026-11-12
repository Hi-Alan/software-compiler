package pathguard

import (
	"path/filepath"
	"runtime"
	"testing"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller")
	}
	return filepath.Join(filepath.Dir(file), "..", "..", "..")
}

func TestValidateModelDirAllowsUnderRoot(t *testing.T) {
	root := repoRoot(t)
	crm := filepath.Join(root, "examples", "crm")
	got, err := ValidateModelDir(crm, []string{filepath.Join(root, "examples")})
	if err != nil {
		t.Fatal(err)
	}
	if got != mustAbs(t, crm) {
		t.Fatalf("got %q", got)
	}
}

func TestValidateModelDirRejectsOutside(t *testing.T) {
	root := repoRoot(t)
	_, err := ValidateModelDir("/tmp", []string{filepath.Join(root, "examples")})
	if err == nil {
		t.Fatal("expected error")
	}
}

func mustAbs(t *testing.T, p string) string {
	t.Helper()
	abs, err := filepath.Abs(p)
	if err != nil {
		t.Fatal(err)
	}
	return abs
}
