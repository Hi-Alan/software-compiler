package conformance

import (
	"path/filepath"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/compile"
	render2 "github.com/Alan/SoftwareCompiler/internal/render/v2"
)

// The cap pair renders the same declared service through the generic driver
// (S3d prebatch: the service trio reached laravel-cap with its once+abi
// registry entry). This check guards the crm-cap golden the same way
// TestCrmOnceAbiGolden guards the plain pair's — without the target's
// runtime, so `go test ./...` guards it too, not only the docker-gated
// suite. The extraction must equal the plain pair's: the service signature
// is a TIR fact, and the cap variant adds coverage, it does not fork
// semantics.
func TestCrmCapOnceAbiGolden(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles the crm sample")
	}
	result, err := compile.Run(compile.Options{
		InputDir:       filepath.Join("..", "..", "examples", "crm"),
		OutputDir:      filepath.Join(t.TempDir(), "output"),
		TemplatesDir:   filepath.Join("..", "..", "templates"),
		BackendTarget:  "laravel-cap",
		FrontendTarget: "vue-cap",
		Pipeline:       compile.PipelineV2,
	})
	if err != nil {
		t.Fatal(err)
	}
	targets, err := render2.Discover(filepath.Join("..", "..", "templates"))
	if err != nil {
		t.Fatal(err)
	}
	backend := targets["laravel-cap"]
	if backend == nil {
		t.Fatal("backend target laravel-cap not discovered")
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
	if err := compareOnceAbiGolden(filepath.Join("..", "..", "conformance", "goldens", "targets", "crm-cap.once-abi.json"), entries); err != nil {
		t.Fatal(err)
	}
}
