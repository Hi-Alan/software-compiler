package pattern

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"strings"
	"testing"
)

// The pattern library keeps implementation-progress facts (wired or not,
// executable subset, known gaps) in exactly one place: docs/patterns/README.md.
// Per-pattern docs carry the semantic contract only. These tests are the teeth
// that keep the single index from drifting away from the executable truth.

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot resolve test file path")
	}
	return filepath.Join(filepath.Dir(file), "..", "..")
}

// TestStatusIndexMatchesDefaultRegistry asserts that the executable set declared
// in the machine-checked block of docs/patterns/README.md equals DefaultRegistry.
// When adding or removing an expander, update the registry, the index table, and
// the executable block together.
func TestStatusIndexMatchesDefaultRegistry(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(repoRoot(t), "docs", "patterns", "README.md"))
	if err != nil {
		t.Fatalf("docs/patterns/README.md is the single implementation-progress index: %v", err)
	}
	got := parseExecutableBlock(t, string(data))
	want := DefaultRegistry().KnownNames()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("README executable block = %v, want DefaultRegistry %v — update the index (table + block) when adding/removing expanders", got, want)
	}
}

func parseExecutableBlock(t *testing.T, md string) []string {
	t.Helper()
	var names []string
	inFence, inExec := false, false
	for _, line := range strings.Split(md, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") {
			inFence = !inFence
			if !inFence {
				inExec = false
			}
			continue
		}
		if !inFence {
			continue
		}
		if strings.HasPrefix(trimmed, "executable:") {
			inExec = true
			continue
		}
		if !inExec {
			continue
		}
		if strings.HasPrefix(trimmed, "- ") {
			names = append(names, strings.TrimSpace(strings.TrimPrefix(trimmed, "- ")))
			continue
		}
		if trimmed != "" && !strings.HasPrefix(trimmed, "#") {
			inExec = false
		}
	}
	sort.Strings(names)
	return names
}

// TestPatternDocsCarryNoLocalExecutableSetClaims guards against the historical
// regression: local copies of the executable set ("可执行集仍仅 …") scattered
// across per-pattern docs and rotting independently. Progress facts live in the
// index; pattern docs must not restate them.
func TestPatternDocsCarryNoLocalExecutableSetClaims(t *testing.T) {
	dir := filepath.Join(repoRoot(t), "docs", "patterns")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(data), "可执行集仍仅") {
			t.Errorf("%s restates the executable set locally; progress facts belong in docs/patterns/README.md", e.Name())
		}
	}
}
