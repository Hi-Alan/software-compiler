// Tests for the compare-baseline consumer: comparePairs resolves a contract's
// generated twins, and the emitter annotates each analytics.columns event with
// the resolved pair.
//
// The tests drive the built binary (binPath, from TestMain in emit_test.go) for
// the end-to-end behaviour — including the fail-closed exit code — and call
// comparePairs directly for the rule table, because the package is main and the
// function is pure. No committed fixture is added: the conformance gate
// (internal/conformance/agui_e2e_test.go) already pins the real twin contract
// byte-for-byte against events_all.ndjson, so these tests stay about the rules
// and the exit code rather than duplicating that golden.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// twinContract declares one main query (visits) and its generated twin
// (visits_prev), plus a third query with no compare markers at all.
const twinContract = `{"queries":[
  {"id":"visits","label":"visits","params":[],"columns":[{"name":"visit_count","role":"measure"}]},
  {"id":"visits_prev","label":"visits","params":[],"columns":[{"name":"visit_count","role":"measure"}],"generated":true,"compare_of":"visits"},
  {"id":"plain","label":"plain","params":[],"columns":[{"name":"deal_count","role":"measure"}]}
]}`

const twinResults = `{"visits":[{"visit_count":3}],"visits_prev":[{"visit_count":1}],"plain":[{"deal_count":2}]}`

// runEmitterExit runs the built binary and returns stdout, stderr and the exit
// code. Unlike runEmitter (emit_test.go) it does not fail the test on a
// non-zero exit — the fail-closed tests need the code itself.
func runEmitterExit(t *testing.T, contract, results []byte, query string) (stdout, stderr []byte, exit int) {
	t.Helper()
	dir := t.TempDir()
	contractPath := filepath.Join(dir, "contract.json")
	resultsPath := filepath.Join(dir, "results.json")
	if err := os.WriteFile(contractPath, contract, 0o644); err != nil {
		t.Fatalf("write contract: %v", err)
	}
	if err := os.WriteFile(resultsPath, results, 0o644); err != nil {
		t.Fatalf("write results: %v", err)
	}
	args := []string{"-contract", contractPath, "-results", resultsPath}
	if query != "" {
		args = append(args, "-query", query)
	}
	cmd := exec.Command(binPath, args...)
	var so, se bytes.Buffer
	cmd.Stdout = &so
	cmd.Stderr = &se
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			t.Fatalf("run emitter: %v", err)
		}
		return so.Bytes(), se.Bytes(), ee.ExitCode()
	}
	return so.Bytes(), se.Bytes(), 0
}

// columnsEvents decodes NDJSON and returns each analytics.columns event's value
// keyed by queryId.
func columnsEvents(t *testing.T, data []byte) map[string]map[string]any {
	t.Helper()
	out := map[string]map[string]any{}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var ev struct {
			Name  string         `json:"name"`
			Value map[string]any `json:"value"`
		}
		if err := json.Unmarshal([]byte(line), &ev); err != nil {
			t.Fatalf("event line is not JSON: %v\n%s", err, line)
		}
		if ev.Name != "analytics.columns" {
			continue
		}
		qid, _ := ev.Value["queryId"].(string)
		out[qid] = ev.Value
	}
	return out
}

// The rule table: each malformed contract is refused and the error names the
// ids involved; a well-formed one resolves both directions.
func TestComparePairsRules(t *testing.T) {
	ok := func(qs ...query) (map[string]string, map[string]string, error) {
		return comparePairs(qs)
	}

	t.Run("generated twin without compare_of", func(t *testing.T) {
		_, _, err := ok(query{ID: "visits"}, query{ID: "visits_prev", Generated: true})
		if err == nil || !strings.Contains(err.Error(), `"visits_prev"`) || !strings.Contains(err.Error(), "no compare_of") {
			t.Fatalf("err = %v, want a refusal naming visits_prev", err)
		}
	})

	t.Run("compare_of names no query", func(t *testing.T) {
		_, _, err := ok(query{ID: "visits"}, query{ID: "visits_prev", Generated: true, CompareOf: "ghost"})
		if err == nil || !strings.Contains(err.Error(), `"ghost"`) {
			t.Fatalf("err = %v, want a refusal naming ghost", err)
		}
	})

	t.Run("self reference", func(t *testing.T) {
		_, _, err := ok(query{ID: "visits_prev", Generated: true, CompareOf: "visits_prev"})
		if err == nil || !strings.Contains(err.Error(), "itself") {
			t.Fatalf("err = %v, want a self-reference refusal", err)
		}
	})

	t.Run("two twins one baseline", func(t *testing.T) {
		_, _, err := ok(
			query{ID: "visits"},
			query{ID: "a_prev", Generated: true, CompareOf: "visits"},
			query{ID: "b_prev", Generated: true, CompareOf: "visits"},
		)
		if err == nil || !strings.Contains(err.Error(), `"a_prev"`) || !strings.Contains(err.Error(), `"b_prev"`) {
			t.Fatalf("err = %v, want a refusal naming both twins", err)
		}
	})

	t.Run("well formed resolves both directions", func(t *testing.T) {
		twinToMain, mainToTwin, err := ok(
			query{ID: "visits"},
			query{ID: "visits_prev", Generated: true, CompareOf: "visits"},
		)
		if err != nil {
			t.Fatalf("well-formed contract refused: %v", err)
		}
		if twinToMain["visits_prev"] != "visits" {
			t.Errorf("twinToMain[visits_prev] = %q, want visits", twinToMain["visits_prev"])
		}
		if mainToTwin["visits"] != "visits_prev" {
			t.Errorf("mainToTwin[visits] = %q, want visits_prev", mainToTwin["visits"])
		}
	})
}

// The emitter reads the markers: a twin's columns event carries generated +
// compareOf, its main carries baselineOf, and a query with no twin carries
// neither (F5 — the reverse link is derived, never assumed from the id).
func TestEmitAnnotatesComparePairs(t *testing.T) {
	stdout, stderr, exit := runEmitterExit(t, []byte(twinContract), []byte(twinResults), "")
	if exit != 0 {
		t.Fatalf("emitter exited %d on a well-formed twin contract\nstderr: %s", exit, stderr)
	}
	cols := columnsEvents(t, stdout)

	twin := cols["visits_prev"]
	if twin == nil {
		t.Fatal("no columns event for visits_prev")
	}
	if twin["generated"] != true {
		t.Errorf("twin generated = %v, want true", twin["generated"])
	}
	if twin["compareOf"] != "visits" {
		t.Errorf("twin compareOf = %v, want visits", twin["compareOf"])
	}
	if _, ok := twin["baselineOf"]; ok {
		t.Errorf("twin must not carry baselineOf, got %v", twin["baselineOf"])
	}

	main := cols["visits"]
	if main == nil {
		t.Fatal("no columns event for visits")
	}
	if main["baselineOf"] != "visits_prev" {
		t.Errorf("main baselineOf = %v, want visits_prev", main["baselineOf"])
	}
	if _, ok := main["compareOf"]; ok {
		t.Errorf("main must not carry compareOf, got %v", main["compareOf"])
	}
	if _, ok := main["generated"]; ok {
		t.Errorf("main must not carry generated, got %v", main["generated"])
	}

	// F5: a query with no compare twin gets no baselineOf (would be a false
	// value if the emitter assumed an id convention instead of reading the pair).
	plain := cols["plain"]
	if plain == nil {
		t.Fatal("no columns event for plain")
	}
	for _, k := range []string{"baselineOf", "compareOf", "generated"} {
		if v, ok := plain[k]; ok {
			t.Errorf("plain (no twin) carries %s=%v, want none", k, v)
		}
	}
}

// Fail-closed: a dangling compare_of must make the emitter exit non-zero and
// name the offending id, instead of emitting a stream as if the pair held.
func TestEmitFailsClosedOnDanglingCompareOf(t *testing.T) {
	dangling := strings.Replace(twinContract, `"compare_of":"visits"`, `"compare_of":"ghost_id"`, 1)
	if dangling == twinContract {
		t.Fatal("mutation did not apply; fixture no longer has compare_of visits")
	}
	stdout, stderr, exit := runEmitterExit(t, []byte(dangling), []byte(twinResults), "")
	if exit == 0 {
		t.Fatalf("emitter exited 0 on a dangling compare_of; it still ignores the field\nstdout: %s", stdout)
	}
	if !strings.Contains(string(stderr), "ghost_id") {
		t.Errorf("stderr does not name the dangling id:\n%s", stderr)
	}
	if len(stdout) != 0 {
		t.Errorf("emitter wrote %d byte(s) of events before refusing; a refusal must not emit a partial stream", len(stdout))
	}
}
