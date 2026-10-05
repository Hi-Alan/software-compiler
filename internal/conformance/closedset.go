package conformance

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Alan/SoftwareCompiler/internal/compile"
)

// artifactTree is a compiled output tree keyed by path relative to the output
// directory.
type artifactTree = map[string][]byte

// ClosedSet names a finite set of semantic values that the compiler accepts.
// Adding a value to such a set is only meaningful if the value changes what the
// compiler produces; a value that renders identically to its neighbours is
// accepted by the compiler but indistinguishable in the output.
type ClosedSet struct {
	// Name identifies the set in failure messages.
	Name string
	// Values are the members of the set, in declaration order.
	Values []any
	// Inject returns the patches that place one value into the base sample.
	// It is the closed-set counterpart of a negative_patch: the sample must
	// still compile, and the resulting artifacts are what gets compared.
	Inject func(value any) ([]Patch, error)
}

// CheckClosedSetCoverage compiles the base sample once, then recompiles it with
// each closed-set value injected, and asserts that every value produces an
// artifact tree distinct from the base and from every other value.
//
// The failure it exists to catch is a value that parses and validates but
// renders to the same bytes as its neighbours: declared, reachable, and inert.
//
// The compile runs the v1 pipeline; closed sets that live in the v2 lowering
// register through CheckV2ClosedSetCoverage instead.
func CheckClosedSetCoverage(baseDir, templatesDir string, set ClosedSet) error {
	return checkClosedSetCoverage(baseDir, templatesDir, compile.PipelineV1, set)
}

// CheckV2ClosedSetCoverage is the v2-pipeline counterpart of
// CheckClosedSetCoverage: the same inject-and-compare protocol, but the
// artifact tree comes from a Pipeline v2 compile — the .v2 IR artifacts the
// v2 lowering writes (no rendering yet, S3b) — so a closed set that lives in
// internal/tir2 is covered where it actually takes effect.
//
// templatesDir is accepted for signature symmetry with the v1 entry point; the
// v2 pipeline is target-independent and reads no templates.
func CheckV2ClosedSetCoverage(baseDir, templatesDir string, set ClosedSet) error {
	return checkClosedSetCoverage(baseDir, templatesDir, compile.PipelineV2, set)
}

func checkClosedSetCoverage(baseDir, templatesDir, pipeline string, set ClosedSet) error {
	if set.Name == "" {
		return fmt.Errorf("closed set is missing a name")
	}
	if len(set.Values) < 2 {
		return fmt.Errorf("closed set %q needs at least two values to compare", set.Name)
	}
	if set.Inject == nil {
		return fmt.Errorf("closed set %q has no inject function", set.Name)
	}

	base, err := compileTree(baseDir, templatesDir, pipeline, nil)
	if err != nil {
		return fmt.Errorf("closed set %q: base sample: %w", set.Name, err)
	}

	trees := make([]artifactTree, len(set.Values))
	labels := make([]string, len(set.Values))
	for index, value := range set.Values {
		label := fmt.Sprintf("%v", value)
		labels[index] = label

		patches, err := set.Inject(value)
		if err != nil {
			return fmt.Errorf("closed set %q: inject %s: %w", set.Name, label, err)
		}
		tree, err := compileTree(baseDir, templatesDir, pipeline, patches)
		if err != nil {
			return fmt.Errorf("closed set %q: value %s: %w", set.Name, label, err)
		}
		if treeEqual(tree, base) {
			return fmt.Errorf("closed set %q: value %s (index %d) produced the same artifacts as the base sample: "+
				"the value is accepted but changes nothing", set.Name, label, index)
		}
		for previous := 0; previous < index; previous++ {
			if treeEqual(tree, trees[previous]) {
				return fmt.Errorf("closed set %q: values %s and %s produced identical artifacts: "+
					"the two members are not distinguishable in the output",
					set.Name, labels[previous], label)
			}
		}
		trees[index] = tree
	}
	return nil
}

// compileTree renders the base sample, optionally with patches applied, and
// returns the artifact tree. The sample is copied before patching, so a
// checked-in fixture is never mutated and repeated calls stay independent.
func compileTree(baseDir, templatesDir, pipeline string, patches []Patch) (artifactTree, error) {
	inputDir := baseDir
	cleanup := func() {}
	if len(patches) > 0 {
		patched, remove, err := materializePatchedSample(negativePatchCase{
			baseDir: baseDir,
			patches: patches,
		})
		if err != nil {
			return nil, err
		}
		inputDir, cleanup = patched, remove
	}
	defer cleanup()

	// The output must not sit inside the input: compile.Run rejects an output
	// directory that overlaps its input, which would mask a diagnostic behind
	// a safety error.
	root, err := os.MkdirTemp("", "scc-closed-set-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(root)
	outputDir := filepath.Join(root, "output")

	if err := compileForCoverage(inputDir, outputDir, templatesDir, pipeline); err != nil {
		return nil, err
	}
	return readTree(outputDir)
}

// treeEqual reports whether two artifact trees hold identical bytes. It exists
// so callers do not reach for reflect.DeepEqual, which reports nil and empty
// slices as different even though both mean "no artifacts".
func treeEqual(a, b artifactTree) bool {
	if len(a) != len(b) {
		return false
	}
	for path, left := range a {
		right, ok := b[path]
		if !ok || !bytes.Equal(left, right) {
			return false
		}
	}
	return true
}
