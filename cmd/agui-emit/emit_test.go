// Golden regression for agui-emit's AG-UI event sequence.
//
// It is the T0 (compiler-layer, target-independent) home of the event-sequence
// golden that sc-mini kept in examples/agent-analytics/golden/events/ and
// checked with a shell stub (agui_stub.sh). The comparison here is the same
// fact — the emitter's stdout NDJSON must equal the committed golden byte for
// byte — expressed as a Go test so it runs in the ordinary `go test` gate
// rather than in a shell loop.
//
// The emitter (main.go) is a verbatim port of SC/cmd/agui-emit/main.go and
// writes to os.Stdout, so the test drives the built binary as a subprocess
// instead of calling into the package. That keeps the port untouched.
package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// binPath is the emitter built once in TestMain.
var binPath string

const (
	contractFixture = "testdata/contract.json"
	resultsFixture  = "testdata/results.json"
	goldenDir       = "testdata/golden"
)

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "agui-emit-bin")
	if err != nil {
		fmt.Fprintf(os.Stderr, "agui-emit test: mkdtemp: %v\n", err)
		os.Exit(1)
	}
	binPath = filepath.Join(dir, "agui-emit")
	build := exec.Command("go", "build", "-o", binPath, ".")
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "agui-emit test: go build: %v\n", err)
		os.RemoveAll(dir)
		os.Exit(1)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// runEmitter runs the built binary and returns its stdout.
func runEmitter(t *testing.T, contract, results, query string) []byte {
	t.Helper()
	args := []string{"-contract", contract, "-results", results}
	if query != "" {
		args = append(args, "-query", query)
	}
	cmd := exec.Command(binPath, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("agui-emit %v: %v\nstderr: %s", args, err, stderr.String())
	}
	return stdout.Bytes()
}

// firstDifference returns "" when a and b are equal; otherwise a message naming
// the first differing line (1-based) with a little context. This is the
// comparator the gate turns on: it must be capable of returning non-empty.
func firstDifference(a, b []byte) string {
	if bytes.Equal(a, b) {
		return ""
	}
	al := strings.Split(string(a), "\n")
	bl := strings.Split(string(b), "\n")
	n := len(al)
	if len(bl) > n {
		n = len(bl)
	}
	for i := 0; i < n; i++ {
		var av, bv string
		if i < len(al) {
			av = al[i]
		}
		if i < len(bl) {
			bv = bl[i]
		}
		if av != bv {
			return fmt.Sprintf("first difference at line %d:\n  golden: %s\n  actual: %s",
				i+1, av, bv)
		}
	}
	return fmt.Sprintf("lengths differ: golden %d bytes, actual %d bytes", len(a), len(b))
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return b
}

// The three event-sequence goldens migrated from sc-mini
// examples/agent-analytics/golden/events/.
//
// Sampling universe: exactly the three committed .ndjson files under that
// directory (source enumerated with `ls golden/events/*.ndjson`, 3 files, no
// v1 corpus and no conformance input is involved). The dimensional, the
// scalar, and the comma-separated dual-query runs are each covered; the third
// also exercises that event-block order follows the contract's query order,
// not the -query argument order.
func TestEmitMatchesEventSequenceGolden(t *testing.T) {
	cases := []struct {
		name   string
		query  string
		golden string
	}{
		{"dimensional", "visits_by_state", "visits_by_state.ndjson"},
		{"scalar", "visits_total", "visits_total.ndjson"},
		{"dual_query", "visit_customers_this_month,visit_deal_customers_this_month", "dual_query_pair.ndjson"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := runEmitter(t, contractFixture, resultsFixture, tc.query)
			want := readFile(t, filepath.Join(goldenDir, tc.golden))
			if diff := firstDifference(want, got); diff != "" {
				t.Errorf("stdout differs from golden %s: %s", tc.golden, diff)
			}
		})
	}
}

// Determinism: the emitter is a stateless pure mapping (no timestamp), so the
// same inputs must produce the same bytes on every run.
func TestEmitIsDeterministic(t *testing.T) {
	first := runEmitter(t, contractFixture, resultsFixture, "visits_by_state")
	second := runEmitter(t, contractFixture, resultsFixture, "visits_by_state")
	if diff := firstDifference(first, second); diff != "" {
		t.Errorf("two runs drifted: %s", diff)
	}
}

// Discriminating power, golden side: the comparator must report a difference
// when the expected bytes are mutated. Without this, a comparator that always
// returned "" would make the golden gate vacuous (the "green but empty" defect
// this project has hit before).
func TestComparatorCatchesGoldenMutation(t *testing.T) {
	want := readFile(t, filepath.Join(goldenDir, "visits_total.ndjson"))
	mutated := bytes.Replace(want, []byte("\"visit_count\":5"), []byte("\"visit_count\":999"), 1)
	if bytes.Equal(mutated, want) {
		t.Fatalf("mutation did not apply; fixture no longer contains \"visit_count\":5")
	}
	if diff := firstDifference(want, mutated); diff == "" {
		t.Errorf("comparator failed to flag a mutated golden — the gate would be vacuous")
	}
}

// Discriminating power, input side: change one result cell and the emitted
// stream must no longer match the golden. This proves the gate reacts to a
// change in the mapping's input, not only to a corrupted expected file.
func TestEmitGoesRedWhenResultsChange(t *testing.T) {
	dir := t.TempDir()
	mutated := bytes.Replace(readFile(t, resultsFixture),
		[]byte(`"visit_count": 5`), []byte(`"visit_count": 6`), 1)
	if bytes.Equal(mutated, readFile(t, resultsFixture)) {
		t.Fatalf("mutation did not apply; results fixture no longer contains \"visit_count\": 5")
	}
	mutatedPath := filepath.Join(dir, "results.json")
	if err := os.WriteFile(mutatedPath, mutated, 0o644); err != nil {
		t.Fatalf("write mutated results: %v", err)
	}
	got := runEmitter(t, contractFixture, mutatedPath, "visits_total")
	want := readFile(t, filepath.Join(goldenDir, "visits_total.ndjson"))
	if diff := firstDifference(want, got); diff == "" {
		t.Errorf("mutating a result cell did not break the golden match — gate is insensitive to input")
	}
}
