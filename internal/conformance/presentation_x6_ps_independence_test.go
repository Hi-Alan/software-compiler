package conformance_test

import (
	"os"
	"path/filepath"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/Alan/SoftwareCompiler/internal/compile"
)

// TestPresentationX6V2IsPSIndependent is the machine-readable form of the
// measurement that justified moving x6.backend_projection to a v2 golden.
//
// The claim is narrow and load-bearing: runV2 consumes no presentation.yaml, so
// its three artifacts for this fixture must be byte-identical whether or not the
// file is present. Measured on HEAD (the finding that decided the batch):
//
//	with PS / without PS -> backend.ir.v2.yaml, frontend.ir.v2.yaml and
//	                        data.projection.yaml all byte-identical
//	v1 backend.ir.yaml  -> also byte-identical (so switching it to v2 loses no
//	                        PS coverage)
//	v1 frontend.ir.yaml -> DIFFERS (so switching THAT one to v2 would compare a
//	                        PS-free golden against a PS-free compiler: green, and
//	                        empty — which is why it stayed on v1, GAP-011)
//
// Why this needs to be a test rather than a comment: the v2 golden in
// internal/compile/testdata/v2ir/conformance-presentation-x6 was captured from
// an input that DOES carry presentation.yaml. If a future batch wires PS into
// runV2, every artifact would drift and the golden would fail — correctly. But
// the failure would read as "golden drifted", and the maintainer would regen it
// without learning that the whole justification for moving the assertion was
// "v2 ignores PS". This test fails at the CAUSE (v2 started reading PS) instead,
// while the golden still passes, so the two together say precisely which change
// did what.
//
// It also pins the v1 half that justifies keeping frontend_projection on v1: if
// v1 ever stops reflecting PS in the frontend IR, that assertion has silently
// become a non-assertion and should be re-examined (either way — toward a v2
// cut or toward being deleted as redundant).
func TestPresentationX6V2IsPSIndependent(t *testing.T) {
	inputDir := filepath.Join("..", "..", "conformance", "extensions", "presentation.x6", "input")

	// Stage the fixture twice: once whole, once with presentation.yaml removed.
	// Both staged inputs hold exactly the fixture's regular files and nothing
	// else, so any artifact difference is attributable to the PS and not to a
	// stray file.
	withPS := filepath.Join(t.TempDir(), "with")
	if err := copyDirFiles(inputDir, withPS); err != nil {
		t.Fatalf("stage input with PS: %v", err)
	}
	withoutPS := filepath.Join(t.TempDir(), "without")
	if err := copyDirFiles(inputDir, withoutPS); err != nil {
		t.Fatalf("stage input without PS: %v", err)
	}
	if err := os.Remove(filepath.Join(withoutPS, "presentation.yaml")); err != nil {
		t.Fatalf("remove presentation.yaml: %v", err)
	}

	for _, artifact := range []string{"backend.ir.v2.yaml", "frontend.ir.v2.yaml", "data.projection.yaml"} {
		a := runV2Artifact(t, withPS, artifact)
		b := runV2Artifact(t, withoutPS, artifact)
		if a != b {
			t.Errorf("v2 %s changed when presentation.yaml was present: v2 is reading the presentation spec, "+
				"so the x6 v2 golden no longer means what its comments claim it means", artifact)
		}
	}
	// The v1 half: frontend MUST reflect PS. If this stops holding, the
	// x6.frontend_projection assertion has stopped being a PS assertion.
	v1WithPS := runV1Frontend(t, withPS)
	v1WithoutPS := runV1Frontend(t, withoutPS)
	if v1WithPS == v1WithoutPS {
		t.Error("v1 frontend.ir.yaml no longer reflects presentation.yaml: " +
			"x6.frontend_projection has silently stopped asserting PS projection " +
			"and should be re-examined rather than left in place")
	}

	// And the other half of the justification for the v2 cut: v1's BACKEND must
	// NOT reflect PS. If it starts to, the v2 golden is no longer equivalent to
	// what it replaced and the assertion's scope has grown without anyone
	// noticing.
	v1BackendWith := runV1Backend(t, withPS)
	v1BackendWithout := runV1Backend(t, withoutPS)
	if v1BackendWith != v1BackendWithout {
		t.Error("v1 backend.ir.yaml now reflects presentation.yaml: " +
			"x6.backend_projection was moved to a v2 golden on the measured basis " +
			"that v1's backend never carried PS, so that basis no longer holds")
	}
}

// copyDirFiles copies every regular file from src into dst. Used instead of a
// recursive copy so the staged input holds exactly the fixture files and
// nothing else — a stray artifact would make the two staged inputs differ for a
// reason unrelated to PS.
func copyDirFiles(src, dst string) error {
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	for _, entry := range entries {
		if !entry.Type().IsRegular() {
			continue
		}
		body, err := os.ReadFile(filepath.Join(src, entry.Name()))
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dst, entry.Name()), body, 0o600); err != nil {
			return err
		}
	}
	return nil
}

func runV2Artifact(t *testing.T, inputDir, artifact string) string {
	t.Helper()
	outputDir := t.TempDir()
	if _, err := compile.Run(compile.Options{
		InputDir:  inputDir,
		OutputDir: outputDir,
		Pipeline:  compile.PipelineV2,
	}); err != nil {
		t.Fatalf("v2 compile %s: %v", inputDir, err)
	}
	body, err := os.ReadFile(filepath.Join(outputDir, "ir", artifact))
	if err != nil {
		t.Fatalf("read v2 %s for %s: %v", artifact, inputDir, err)
	}
	return string(body)
}

func runV1Frontend(t *testing.T, inputDir string) string {
	t.Helper()
	_, frontend, err := compile.LowerOnly(inputDir)
	if err != nil {
		t.Fatalf("v1 lower %s: %v", inputDir, err)
	}
	body, err := yaml.Marshal(frontend)
	if err != nil {
		t.Fatalf("marshal v1 frontend for %s: %v", inputDir, err)
	}
	return string(body)
}

func runV1Backend(t *testing.T, inputDir string) string {
	t.Helper()
	backend, _, err := compile.LowerOnly(inputDir)
	if err != nil {
		t.Fatalf("v1 lower %s: %v", inputDir, err)
	}
	body, err := yaml.Marshal(backend)
	if err != nil {
		t.Fatalf("marshal v1 backend for %s: %v", inputDir, err)
	}
	return string(body)
}