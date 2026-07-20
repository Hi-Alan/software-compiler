package pass_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/compile"
	"gopkg.in/yaml.v3"
)

func TestExpandCRMGolden(t *testing.T) {
	got, err := compile.ExpandOnly("../../examples/crm")
	if err != nil {
		t.Fatal(err)
	}
	assertYAMLGolden(t, "../../testdata/crm/capability.ir.yaml", got)
}

func assertYAMLGolden(t *testing.T, path string, got any) {
	t.Helper()
	gotBytes, err := yaml.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	wantBytes, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, gotBytes, 0o644); err != nil {
				t.Fatal(err)
			}
			t.Logf("wrote golden %s — re-run test", path)
			return
		}
		t.Fatal(err)
	}
	var want, gotNode any
	if err := yaml.Unmarshal(wantBytes, &want); err != nil {
		t.Fatal(err)
	}
	if err := yaml.Unmarshal(gotBytes, &gotNode); err != nil {
		t.Fatal(err)
	}
	wantNorm, _ := yaml.Marshal(want)
	gotNorm, _ := yaml.Marshal(gotNode)
	if string(wantNorm) != string(gotNorm) {
		t.Fatalf("golden mismatch for %s\nWANT:\n%s\nGOT:\n%s", path, wantNorm, gotNorm)
	}
}
