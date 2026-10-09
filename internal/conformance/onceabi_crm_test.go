package conformance

import (
	"path/filepath"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/compile"
	render2 "github.com/Alan/SoftwareCompiler/internal/render/v2"
)

// The crm sample declares the first real abi once overlay (the service
// implementation, S5-B / RFC-0019 §5). This check runs the same extraction
// the targets.x6 once-abi layer runs, without the target's runtime — so the
// golden is guarded by `go test ./...` too, not only by the docker-gated
// suite.
func TestCrmOnceAbiGolden(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles the crm sample")
	}
	result, err := compile.Run(compile.Options{
		InputDir:       filepath.Join("..", "..", "examples", "crm"),
		OutputDir:      filepath.Join(t.TempDir(), "output"),
		TemplatesDir:   filepath.Join("..", "..", "templates"),
		BackendTarget:  "laravel",
		FrontendTarget: "vue-tdesign",
		Pipeline:       compile.PipelineV2,
	})
	if err != nil {
		t.Fatal(err)
	}
	targets, err := render2.Discover(filepath.Join("..", "..", "templates"))
	if err != nil {
		t.Fatal(err)
	}
	backend := targets["laravel"]
	if backend == nil {
		t.Fatal("backend target laravel not discovered")
	}
	reg, err := render2.LoadRegistry(backend)
	if err != nil {
		t.Fatal(err)
	}
	entries, err := render2.ExtractOnceAbi(result.BackendV2, reg)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected exactly one once-abi entry (the service impl), got %d: %+v", len(entries), entries)
	}
	if err := compareOnceAbiGolden(filepath.Join("..", "..", "conformance", "goldens", "targets", "crm.once-abi.json"), entries); err != nil {
		t.Fatal(err)
	}
}
