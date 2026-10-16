package conformance

// agui_e2e_test.go is the r26-e2e end-to-end gate.
//
// # What it closes
//
// Before this gate, the repo produced an analytics.json of a DIFFERENT SHAPE
// than what cmd/agui-emit and its consumer read. Feeding the old shape to the
// emitter exited 0 while silently degrading: the params carried a `window` the
// emitter projects away, so no consumer ever saw a bound; a dimension column
// said `role: "dimension"` where the consumer contract enumerates exactly
// `dim|measure`. Nothing went red. That is the fail-open seam this file turns
// into a red gate.
//
// # The chain
//
//	conformance/extensions/analytics.x6/input  (the corpus)
//	  -> compileAnalyticsArtifacts + GenerateSQL  (the repo's own compiler)
//	  -> analytics.json (the manifest the consumer reads)
//	  -> gen_results.py really executes sql/<id>.sqlite.sql -> results.json
//	  -> cmd/agui-emit  (built as a subprocess; main.go stays a verbatim port)
//	  -> NDJSON events
//	  -> the consumer's own assertions.
//
// # Why the assertions are the consumer's, not ours
//
// sc-mini ships an acceptance stub, examples/agent-analytics/agui_stub.sh,
// whose checks are (mostly) query-independent, so they can judge THIS repo's
// output. Its rules are ported here verbatim in spirit (checkStubRules); the
// report embeds the original source with line numbers. Two rules beyond the
// stub come from the consumer contract itself, cmd/agui-emit/analytics.schema.json:
// `column.role` is `enum ["dim","measure"]` (line 127) and `param.required`
// lists `layout` and `bound` (line 88) — the same bound the stub's line 91
// demands inside events.
//
// # Why it lives here and not under cmd/agui-emit
//
// `go list -deps ./cmd/agui-emit` must not contain any of this repo's
// internal/ packages (compiler purity: scc must never import the emitter and
// vice versa). A test under cmd/agui-emit that imported internal/ would be a
// test-only import in that directory and invite exactly the coupling the
// invariant forbids. So the gate calls the emitter as a SUBPROCESS from here,
// where importing internal/ is the point.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/analytics"
)

// aguiE2ERegenEnv rewrites the event goldens instead of comparing them. Same
// convention as S7A2_REGEN_SQL / UPDATE_GOLDEN elsewhere in the repo.
const aguiE2ERegenEnv = "AGUI_E2E_REGEN"

// fixtureDir holds the inputs and goldens this gate owns. It is deliberately
// NOT conformance/extensions/analytics.x6/expected: that directory is walked
// by RunAnalyticsArtifactCases, which fails on any file its compile did not
// produce ("a stale golden would keep passing..."). A results fixture placed
// there would be reported as an orphan.
const aguiE2EFixtureDir = "testdata/agui-e2e"

// resultsFixture is the result-row input, produced by really executing the
// compiled sql/<id>.sqlite.sql (see gen_results.py in the same directory and
// the report for the exact commands). It is committed rather than executed at
// test time so the gate is deterministic and free of a python3/sqlite3
// dependency; TestAguiE2EResultsFixtureMatchesManifest pins it to the manifest
// so it cannot drift into unrelated fake data.
const aguiE2EResultsFixture = "results.json"

// aguiE2EScalarQueryID is the repo corpus's scalar query: customer_stats is a
// whole-table aggregate (two measures, no dimension), so it emits exactly one
// columns + one row + one params block — the shape the stub's --scalar mode
// checks. The stub hardcodes sc-mini's own id (visits_total) for this check;
// this port parameterises that ONE id to the corpus under test and is
// otherwise the same rule.
const aguiE2EScalarQueryID = "customer_stats"

// aguiEvent is one NDJSON line from the emitter.
type aguiEvent struct {
	Type  string         `json:"type"`
	Name  string         `json:"name"`
	Value map[string]any `json:"value"`
}

// --- repo-root / binary / compiler plumbing -------------------------------

func aguiE2ERepoRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no go.mod above the test working directory")
		}
		dir = parent
	}
}

var (
	aguiEmitOnce sync.Once
	aguiEmitBin  string
	aguiEmitErr  error
)

// aguiEmitBinary builds cmd/agui-emit once and returns the binary path. The
// port itself is never modified, so the test drives it as a subprocess.
func aguiEmitBinary() (string, error) {
	aguiEmitOnce.Do(func() {
		root, err := aguiE2ERepoRoot()
		if err != nil {
			aguiEmitErr = err
			return
		}
		dir, err := os.MkdirTemp("", "agui-e2e-bin")
		if err != nil {
			aguiEmitErr = err
			return
		}
		bin := filepath.Join(dir, "agui-emit")
		cmd := exec.Command("go", "build", "-o", bin, "./cmd/agui-emit")
		cmd.Dir = root
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			aguiEmitErr = fmt.Errorf("build cmd/agui-emit: %v\n%s", err, stderr.String())
			return
		}
		aguiEmitBin = bin
	})
	return aguiEmitBin, aguiEmitErr
}

// aguiE2ECompileManifest runs the repo's own compiler over the analytics.x6
// corpus and returns the analytics.json bytes and the compiled result. It uses
// the same in-package helpers the artifact runner uses, so the manifest is the
// exact artifact the conformance gate already pins.
func aguiE2ECompileManifest(t *testing.T) ([]byte, *analytics.CompileResult) {
	t.Helper()
	root, err := aguiE2ERepoRoot()
	if err != nil {
		t.Fatalf("repo root: %v", err)
	}
	inputDir := filepath.Join(root, "conformance", "extensions", "analytics.x6", "input")
	res, _, err := compileAnalyticsArtifacts(inputDir)
	if err != nil {
		t.Fatalf("compile analytics corpus: %v", err)
	}
	if res.Failed() {
		t.Fatalf("corpus did not compile clean: %s", summarizeAnalyticsDiagnostics(res.Diagnostics))
	}
	tg, err := artifactTarget(filepath.Join(root, "templates"))
	if err != nil {
		t.Fatalf("artifact target: %v", err)
	}
	_, man, err := analytics.GenerateSQL(res, tg)
	if err != nil {
		t.Fatalf("generate sql: %v", err)
	}
	body, err := marshalAnalyticsManifest(man)
	if err != nil {
		t.Fatalf("marshal manifest: %v", err)
	}
	return body, res
}

// runAguiEmit writes contract+results to temp files and runs the emitter,
// failing the test if the command exits non-zero.
func runAguiEmit(t *testing.T, contract, results []byte, query string) []byte {
	t.Helper()
	stdout, stderr, err := runAguiEmitRaw(t, contract, results, query)
	if err != nil {
		t.Fatalf("agui-emit: %v\nstderr: %s", err, stderr)
	}
	return stdout
}

// runAguiEmitRaw is runAguiEmit without the fatal-on-error: the fail-closed
// rules are tested by asserting the emitter REFUSES a contract, so the caller
// needs the exit status, stderr and stdout instead of a test failure.
func runAguiEmitRaw(t *testing.T, contract, results []byte, query string) ([]byte, []byte, error) {
	t.Helper()
	bin, err := aguiEmitBinary()
	if err != nil {
		t.Fatalf("emitter binary: %v", err)
	}
	dir := t.TempDir()
	contractPath := filepath.Join(dir, "analytics.json")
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
	cmd := exec.Command(bin, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	runErr := cmd.Run()
	return stdout.Bytes(), stderr.Bytes(), runErr
}

func aguiE2EReadFixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(aguiE2EFixtureDir, name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return b
}

func aguiE2EWriteGolden(t *testing.T, name string, body []byte) {
	t.Helper()
	if err := os.MkdirAll(aguiE2EFixtureDir, 0o755); err != nil {
		t.Fatalf("mkdir fixture dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(aguiE2EFixtureDir, name), body, 0o644); err != nil {
		t.Fatalf("write golden %s: %v", name, err)
	}
}

// assertGolden compares got against the committed golden (or rewrites it under
// the regen env). It returns whether the caller should keep going.
func assertGolden(t *testing.T, name string, got []byte) {
	t.Helper()
	if os.Getenv(aguiE2ERegenEnv) != "" {
		aguiE2EWriteGolden(t, name, got)
		t.Logf("[regen] %s=1 wrote %s", aguiE2ERegenEnv, name)
		return
	}
	want := aguiE2EReadFixture(t, name)
	if !bytes.Equal(want, got) {
		t.Errorf("emitted stream differs from golden %s:\n%s", name, firstLineDiff(want, got))
	}
}

func firstLineDiff(want, got []byte) string {
	wl := strings.Split(string(want), "\n")
	gl := strings.Split(string(got), "\n")
	n := len(wl)
	if len(gl) > n {
		n = len(gl)
	}
	for i := 0; i < n; i++ {
		var w, g string
		if i < len(wl) {
			w = wl[i]
		}
		if i < len(gl) {
			g = gl[i]
		}
		if w != g {
			return fmt.Sprintf("  first difference at line %d\n  golden: %s\n  actual: %s", i+1, w, g)
		}
	}
	return fmt.Sprintf("  equal lines but differing length: golden %d bytes, actual %d bytes", len(want), len(got))
}

// parseEvents decodes NDJSON into events; it fails the test on a malformed
// line (the stub would crash there too).
func parseEvents(t *testing.T, data []byte) []aguiEvent {
	t.Helper()
	var out []aguiEvent
	for i, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var ev aguiEvent
		if err := json.Unmarshal([]byte(line), &ev); err != nil {
			t.Fatalf("event line %d is not JSON: %v\n%s", i+1, err, line)
		}
		out = append(out, ev)
	}
	return out
}

// --- the consumer's assertions (ported from agui_stub.sh) -----------------

// checkStubRules ports examples/agent-analytics/agui_stub.sh lines 37-127.
// Each returned string is one `bad(...)` line the stub would print; a non-empty
// result is the stub's `failed != 0` and therefore its exit 1.
//
// The ONE substitution is the scalar query id: the stub hardcodes sc-mini's
// "visits_total", so this port takes it as an argument instead.
func checkStubRules(events []aguiEvent, scalar bool, scalarQueryID string) []string {
	var fails []string
	bad := func(format string, args ...any) { fails = append(fails, fmt.Sprintf(format, args...)) }

	if len(events) == 0 {
		bad("事件流为空")
		return fails
	}

	allCustom := true
	for _, e := range events {
		if e.Type != "CUSTOM" {
			allCustom = false
			break
		}
	}
	if !allCustom {
		bad("存在非 CUSTOM 事件")
	}

	names := make([]string, len(events))
	for i, e := range events {
		names[i] = e.Name
	}
	if names[0] != "analytics.columns" {
		bad("序列未以 analytics.columns 开头（%s）", names[0])
	}
	if names[len(names)-1] != "analytics.params" {
		bad("序列未以 analytics.params 结尾（%s）", names[len(names)-1])
	}
	for _, kind := range []string{"analytics.columns", "analytics.row", "analytics.params"} {
		found := false
		for _, n := range names {
			if n == kind {
				found = true
				break
			}
		}
		if !found {
			bad("缺少事件 %s", kind)
		}
	}

	i, n := 0, len(events)
	for i < n {
		if events[i].Name != "analytics.columns" {
			bad("块起点不是 columns（index=%d）", i)
			break
		}
		val := events[i].Value
		qid, _ := val["queryId"].(string)
		cols, _ := val["columns"].([]any)
		if len(cols) == 0 {
			bad("%s: columns 缺 name/role", qid)
		} else {
			for _, c := range cols {
				cm, _ := c.(map[string]any)
				if _, ok := cm["name"]; !ok {
					bad("%s: columns 缺 name/role", qid)
					break
				}
				if _, ok := cm["role"]; !ok {
					bad("%s: columns 缺 name/role", qid)
					break
				}
			}
		}
		i++
		rows := 0
		for i < n && events[i].Name == "analytics.row" {
			rv := events[i].Value
			if rv["queryId"] != qid {
				bad("row queryId 漂移")
			}
			_, hasCells := rv["cells"]
			_, hasIndex := rv["index"]
			if !hasCells || !hasIndex {
				bad("%s: row 缺 cells/index", qid)
			}
			rows++
			i++
		}
		if rows < 1 {
			bad("%s: 无 row 事件", qid)
		}
		if i >= n || events[i].Name != "analytics.params" {
			bad("%s: 行后不是 params", qid)
			break
		}
		pv := events[i].Value
		params, _ := pv["params"].([]any)
		fromBound := false
		for _, p := range params {
			pm, _ := p.(map[string]any)
			if pm["name"] == "from" {
				if _, ok := pm["bound"]; ok {
					fromBound = true
					break
				}
			}
		}
		if !fromBound {
			bad("%s: params 无 from.bound", qid)
		}
		i++
	}

	if scalar {
		var nCols, nRow, nParams int
		for _, e := range events {
			switch e.Name {
			case "analytics.columns":
				nCols++
			case "analytics.row":
				nRow++
			case "analytics.params":
				nParams++
			}
		}
		if !(nCols == 1 && nRow == 1 && nParams == 1) {
			bad("标量流事件计数异常 columns=%d row=%d params=%d", nCols, nRow, nParams)
		}
		hasDim := false
		for _, e := range events {
			if e.Name != "analytics.columns" {
				continue
			}
			cols, _ := e.Value["columns"].([]any)
			for _, c := range cols {
				cm, _ := c.(map[string]any)
				if cm["role"] == "dim" {
					hasDim = true
				}
			}
		}
		if hasDim {
			bad("标量流不应含 dim 列")
		}
		foundID := false
		for _, e := range events {
			if e.Value["queryId"] == scalarQueryID {
				foundID = true
				break
			}
		}
		if !foundID {
			bad("标量流缺少 %s", scalarQueryID)
		}
	}

	return fails
}

// checkConsumerContractRules ports the two rules the consumer CONTRACT
// (cmd/agui-emit/analytics.schema.json) states but the stub only partially
// exercises: role is enum dim|measure (schema line 127), and a stream carrying
// a dimension must spell it `dim` (the stub's scalar-mode check at lines
// 110-119 forbids `dim` in a scalar stream; the converse direction — a
// dimensional stream must contain one — is what the schema enum plus §27.3's
// target shape require, and it is the rule the pre-shape `role: "dimension"`
// violates).
//
// wantDim must be true for a stream over queries that declare dimensions.
func checkConsumerContractRules(events []aguiEvent, wantDim bool) []string {
	var fails []string
	hasDim := false
	for _, e := range events {
		if e.Name != "analytics.columns" {
			continue
		}
		qid, _ := e.Value["queryId"].(string)
		cols, _ := e.Value["columns"].([]any)
		for _, c := range cols {
			cm, _ := c.(map[string]any)
			role, _ := cm["role"].(string)
			if role != "dim" && role != "measure" {
				name, _ := cm["name"].(string)
				fails = append(fails, fmt.Sprintf(
					"%s: 列 %q 的 role=%q 不在消费者契约枚举 {dim,measure}（analytics.schema.json:127）",
					qid, name, role))
			}
			if role == "dim" {
				hasDim = true
			}
		}
	}
	if wantDim && !hasDim {
		fails = append(fails, "维度流未含任何 role==\"dim\" 的列")
	}
	return fails
}

// checkComparePairingRules is the consumer-side half of the manifest's compare
// twin-link contract. For every manifest query marked `generated`, the emitted
// analytics.columns event must carry `compareOf` equal to that query's
// `compare_of`, the main query it names must itself appear in the stream, and
// that main's columns event must carry the matching `baselineOf` (the reverse
// link the main query has no field of its own for — compile.go:66-71).
//
// It reads the manifest, so it can only pass if the emitter actually READ the
// two markers: an emitter that ignored them would emit neither key and fail
// here, and one that guessed the reverse link from an id convention would
// disagree with the twin's compare_of. The corpus this runs over declares
// generated twins, so a manifest that declares none is a fixture drift and is
// reported rather than passing vacuously.
func checkComparePairingRules(events []aguiEvent, manifest []byte) []string {
	var fails []string

	var man struct {
		Queries []struct {
			ID        string `json:"id"`
			Generated bool   `json:"generated"`
			CompareOf string `json:"compare_of"`
		} `json:"queries"`
	}
	if err := json.Unmarshal(manifest, &man); err != nil {
		return []string{fmt.Sprintf("manifest is not JSON: %v", err)}
	}

	columns := map[string]map[string]any{}
	for _, e := range events {
		if e.Name != "analytics.columns" {
			continue
		}
		qid, _ := e.Value["queryId"].(string)
		columns[qid] = e.Value
	}

	twins := 0
	for _, q := range man.Queries {
		if !q.Generated {
			continue
		}
		twins++
		val, ok := columns[q.ID]
		if !ok {
			fails = append(fails, fmt.Sprintf(
				"%s: manifest marks a generated twin but no analytics.columns event was emitted", q.ID))
			continue
		}
		if got, _ := val["compareOf"].(string); got != q.CompareOf {
			fails = append(fails, fmt.Sprintf(
				"%s: columns event compareOf=%q, manifest compare_of=%q", q.ID, got, q.CompareOf))
		}
		if q.CompareOf == "" {
			continue
		}
		main, ok := columns[q.CompareOf]
		if !ok {
			fails = append(fails, fmt.Sprintf(
				"%s: compare_of %q names a main query with no analytics.columns event in the stream", q.ID, q.CompareOf))
			continue
		}
		if got, _ := main["baselineOf"].(string); got != q.ID {
			fails = append(fails, fmt.Sprintf(
				"%s: main columns event baselineOf=%q, want %q (the reverse link must be derived from the twin)",
				q.CompareOf, got, q.ID))
		}
	}
	if twins == 0 {
		fails = append(fails, "manifest declares no generated twin; the compare-pairing rule has nothing to assert (fixture drift?)")
	}
	return fails
}

// --- tests ----------------------------------------------------------------

// The compiler output itself must carry the consumer shape, before any event
// is emitted. This is the structural half of "the silent downgrade is gone".
func TestAguiE2ECompiledContractCarriesConsumerShape(t *testing.T) {
	manifest, _ := aguiE2ECompileManifest(t)

	var doc struct {
		Queries []struct {
			ID      string `json:"id"`
			Columns []struct {
				Name string `json:"name"`
				Role string `json:"role"`
			} `json:"columns"`
			Params []struct {
				Name  string          `json:"name"`
				Bound json.RawMessage `json:"bound"`
			} `json:"params"`
		} `json:"queries"`
	}
	if err := json.Unmarshal(manifest, &doc); err != nil {
		t.Fatalf("manifest is not JSON: %v", err)
	}
	// This count is the corpus's query cardinality, updated in lockstep with
	// the corpus itself: R43 grew it 8 -> 9, R44-3 grew it 9 -> 11, and
	// r45-tf7-compare added three `compare` queries (visits_vs_prev,
	// visits_year_ago, deals_year_ago) whose three compiler-derived twins
	// (*_prev) brought it 11 -> 17. S7b shrank it 17 -> 16: the base sample's
	// one via-dimension query (visits_by_customer_level) is now REFUSED at
	// compile time (PRES-047 — a via hop's row visibility can only live on a
	// join's ON, which this slice does not lower), so it moved to
	// manifest.yaml as a negative case and left the base. This is an
	// EQUIVALENT-VALUE update to a cardinality that legitimately tracks the
	// corpus, NOT a relaxation: the per-query assertions below (from/to bound,
	// role ∈ {dim,measure}) are unchanged and still run over all 16.
	if len(doc.Queries) != 16 {
		t.Fatalf("corpus compiled %d queries, want 16", len(doc.Queries))
	}
	for _, q := range doc.Queries {
		var from *int
		for i := range q.Params {
			if q.Params[i].Name == "from" {
				from = &i
			}
			if q.Params[i].Name == "to" {
				if len(q.Params[i].Bound) == 0 {
					t.Errorf("%s: param to carries no bound", q.ID)
				}
			}
		}
		if from == nil {
			t.Errorf("%s: no from param", q.ID)
		} else if len(q.Params[*from].Bound) == 0 {
			t.Errorf("%s: param from carries no bound", q.ID)
		}
		for _, c := range q.Columns {
			if c.Role != "dim" && c.Role != "measure" {
				t.Errorf("%s: column %s role=%q, want dim|measure", q.ID, c.Name, c.Role)
			}
		}
	}
}

// Full stream: the repo's compiler output, driven through the emitter, must
// match the committed golden AND pass the consumer's own assertions.
func TestAguiE2EFullStreamPassesConsumerAssertions(t *testing.T) {
	manifest, _ := aguiE2ECompileManifest(t)
	results := aguiE2EReadFixture(t, aguiE2EResultsFixture)

	got := runAguiEmit(t, manifest, results, "")
	events := parseEvents(t, got)
	assertGolden(t, "events_all.ndjson", got)

	if fails := checkStubRules(events, false, ""); len(fails) > 0 {
		t.Errorf("agent-analytics stub (non-scalar) reported %d failure(s):\n  %s",
			len(fails), strings.Join(fails, "\n  "))
	}
	if fails := checkConsumerContractRules(events, true); len(fails) > 0 {
		t.Errorf("consumer contract rules reported %d failure(s):\n  %s",
			len(fails), strings.Join(fails, "\n  "))
	}
	// The compare dual of the two rules above: the emitter must have READ the
	// manifest's generated/compare_of markers and paired each twin with its main.
	if fails := checkComparePairingRules(events, manifest); len(fails) > 0 {
		t.Errorf("compare pairing rules reported %d failure(s):\n  %s",
			len(fails), strings.Join(fails, "\n  "))
	}
}

// Scalar stream: customer_stats filtered to one query is the shape the stub's
// --scalar mode checks (exactly 1x columns + row + params, and no dim column).
func TestAguiE2EScalarStreamPassesConsumerAssertions(t *testing.T) {
	manifest, _ := aguiE2ECompileManifest(t)
	results := aguiE2EReadFixture(t, aguiE2EResultsFixture)

	got := runAguiEmit(t, manifest, results, aguiE2EScalarQueryID)
	events := parseEvents(t, got)
	assertGolden(t, "events_scalar_customer_stats.ndjson", got)

	if fails := checkStubRules(events, true, aguiE2EScalarQueryID); len(fails) > 0 {
		t.Errorf("agent-analytics stub (--scalar) reported %d failure(s):\n  %s",
			len(fails), strings.Join(fails, "\n  "))
	}
	if fails := checkConsumerContractRules(events, false); len(fails) > 0 {
		t.Errorf("consumer contract rules reported %d failure(s):\n  %s",
			len(fails), strings.Join(fails, "\n  "))
	}
	// F5: customer_stats has no compare twin, so no columns event in this
	// stream may carry a compare annotation. The emitter derives the reverse
	// `baselineOf` from a twin's compare_of; an emitter that instead assumed a
	// sibling id existed would fabricate a baseline here.
	for _, e := range events {
		if e.Name != "analytics.columns" {
			continue
		}
		for _, k := range []string{"baselineOf", "compareOf", "generated"} {
			if v, ok := e.Value[k]; ok {
				t.Errorf("%s: columns event carries %s=%v in a stream with no compare twin", e.Value["queryId"], k, v)
			}
		}
	}
}

// Resident self-proof #1: mutate the produced manifest's dimension role to the
// pre-shape spelling and the checker MUST go red. This is what makes the gate
// self-contained — it does not need git history to prove it can fail.
func TestAguiE2EGateGoesRedOnRoleMutation(t *testing.T) {
	manifest, _ := aguiE2ECompileManifest(t)
	results := aguiE2EReadFixture(t, aguiE2EResultsFixture)

	mutated := mutateFirstDimRole(t, manifest, "dimension")
	events := parseEvents(t, runAguiEmit(t, mutated, results, ""))

	if fails := checkConsumerContractRules(events, true); len(fails) == 0 {
		t.Fatalf("role mutation dim->dimension did NOT turn the checker red — the gate would be vacuous")
	} else if !strings.Contains(strings.Join(fails, "\n"), "dimension") {
		t.Errorf("checker went red but did not name the offending role:\n  %s", strings.Join(fails, "\n  "))
	} else {
		t.Logf("mutation caught: %s", fails[0])
	}
}

// Resident self-proof #2: drop the `bound` from a param and the stub's line-91
// rule (ported) MUST go red.
func TestAguiE2EGateGoesRedOnMissingBound(t *testing.T) {
	manifest, _ := aguiE2ECompileManifest(t)
	results := aguiE2EReadFixture(t, aguiE2EResultsFixture)

	mutated := mutateDropFirstParamBound(t, manifest)
	events := parseEvents(t, runAguiEmit(t, mutated, results, ""))

	fails := checkStubRules(events, false, "")
	joined := strings.Join(fails, "\n")
	if !strings.Contains(joined, "params 无 from.bound") {
		t.Fatalf("dropping `bound` did NOT trigger the from.bound rule — the gate would be vacuous; got: %q", joined)
	}
	t.Logf("mutation caught: %s", fails[0])
}

// Resident self-proof #3: the compare-pairing rule (checkComparePairingRules)
// must go red when the emitted stream loses or corrupts a compareOf
// annotation. The manifest is left intact — only the consumer's OUTPUT is
// tampered with — so this is a pure test of the checker's discriminating power
// over the stream, the analogue of the role and bound self-proofs above.
func TestAguiE2EGateGoesRedOnCompareOfMutation(t *testing.T) {
	manifest, _ := aguiE2ECompileManifest(t)
	results := aguiE2EReadFixture(t, aguiE2EResultsFixture)
	events := parseEvents(t, runAguiEmit(t, manifest, results, ""))

	twin, cols := firstTwinColumnsEvent(t, manifest, events)
	if twin == "" {
		t.Fatal("no generated twin found in the manifest; the fixture this gate assumes is gone")
	}

	// (a) the annotation is deleted.
	delete(cols, "compareOf")
	if fails := checkComparePairingRules(events, manifest); len(fails) == 0 {
		t.Fatalf("deleting compareOf from %s did NOT turn the pairing rule red — the gate would be vacuous", twin)
	}

	// (b) the annotation is corrupted: the rule must catch it AND name it.
	cols["compareOf"] = "GARBAGE"
	fails := checkComparePairingRules(events, manifest)
	if len(fails) == 0 {
		t.Fatalf("corrupting compareOf on %s did NOT turn the pairing rule red", twin)
	}
	if !strings.Contains(strings.Join(fails, "\n"), "GARBAGE") {
		t.Errorf("rule went red but did not name the bad value:\n  %s", strings.Join(fails, "\n  "))
	}
	t.Logf("mutation caught: %s", fails[0])
}

// Resident self-proof #4: a contract that carries a compare_of on a query that
// is NOT a generated twin must be REFUSED by the emitter (fail closed). The
// producing end has the same rule (internal/analytics.ValidateTwinLinks rule
// 5); this proves the consumer honours it instead of silently emitting the
// contract as if every compare_of belonged to a twin. It also pins that the
// legal corpus is still accepted — a rule so broad it refused the corpus would
// go red here rather than in production.
func TestAguiE2EGateGoesRedOnNonTwinCompareOf(t *testing.T) {
	manifest, _ := aguiE2ECompileManifest(t)
	results := aguiE2EReadFixture(t, aguiE2EResultsFixture)

	// Control: the unmutated contract is accepted and emits a stream.
	if legal := runAguiEmit(t, manifest, results, ""); len(legal) == 0 {
		t.Fatalf("the legal corpus emitted no events")
	}

	mutated, victim, target := mutateNonTwinCompareOf(t, manifest)
	stdout, stderr, err := runAguiEmitRaw(t, mutated, results, "")
	if err == nil {
		t.Fatalf("emitter accepted compare_of on non-twin %q (naming %q) — rule 5 is not enforced", victim, target)
	}
	if len(stdout) != 0 {
		t.Errorf("emitter refused the contract but still wrote %d bytes of events; fail-closed must emit none", len(stdout))
	}
	joined := string(stderr)
	if !strings.Contains(joined, victim) || !strings.Contains(joined, target) {
		t.Errorf("refusal did not name the offending ids %q / %q:\n  %s", victim, target, joined)
	}
	t.Logf("rule 5 refusal: %s", strings.TrimSpace(joined))
}

// firstTwinColumnsEvent returns the id and columns-event value of the first
// generated twin the manifest declares.
func firstTwinColumnsEvent(t *testing.T, manifest []byte, events []aguiEvent) (string, map[string]any) {
	t.Helper()
	var man struct {
		Queries []struct {
			ID        string `json:"id"`
			Generated bool   `json:"generated"`
		} `json:"queries"`
	}
	if err := json.Unmarshal(manifest, &man); err != nil {
		t.Fatalf("manifest: %v", err)
	}
	for _, q := range man.Queries {
		if !q.Generated {
			continue
		}
		for _, e := range events {
			if e.Name == "analytics.columns" && e.Value["queryId"] == q.ID {
				return q.ID, e.Value
			}
		}
	}
	return "", nil
}

// The results fixture must be about THIS manifest: same query ids, every cell a
// declared column, scalar query a single row. Without this pin, a fixture of
// unrelated fake rows could pass the shape checks forever.
func TestAguiE2EResultsFixtureMatchesManifest(t *testing.T) {
	manifest, _ := aguiE2ECompileManifest(t)
	results := aguiE2EReadFixture(t, aguiE2EResultsFixture)

	var man struct {
		Queries []struct {
			ID      string `json:"id"`
			Columns []struct {
				Name string `json:"name"`
			} `json:"columns"`
		} `json:"queries"`
	}
	if err := json.Unmarshal(manifest, &man); err != nil {
		t.Fatalf("manifest: %v", err)
	}
	var rows map[string][]map[string]any
	if err := json.Unmarshal(results, &rows); err != nil {
		t.Fatalf("results fixture: %v", err)
	}
	if len(rows) != len(man.Queries) {
		t.Errorf("results fixture has %d queries, manifest has %d", len(rows), len(man.Queries))
	}
	for _, q := range man.Queries {
		qr, ok := rows[q.ID]
		if !ok {
			t.Errorf("results fixture missing query %s", q.ID)
			continue
		}
		if len(qr) == 0 {
			t.Errorf("results fixture has no rows for %s", q.ID)
		}
		declared := map[string]bool{}
		for _, c := range q.Columns {
			declared[c.Name] = true
		}
		for _, row := range qr {
			for k := range row {
				if !declared[k] {
					t.Errorf("%s: result cell %q is not a declared column", q.ID, k)
				}
			}
		}
		if q.ID == aguiE2EScalarQueryID && len(qr) != 1 {
			t.Errorf("scalar query %s has %d rows, want exactly 1", q.ID, len(qr))
		}
	}
}

// The golden must also react to a change in the INPUT (a result cell), not only
// to a mutated manifest — otherwise the golden would be blind to the mapping.
func TestAguiE2EGoldenReactsToResultMutation(t *testing.T) {
	manifest, _ := aguiE2ECompileManifest(t)
	results := aguiE2EReadFixture(t, aguiE2EResultsFixture)

	base := runAguiEmit(t, manifest, results, aguiE2EScalarQueryID)
	want := aguiE2EReadFixture(t, "events_scalar_customer_stats.ndjson")
	if !bytes.Equal(base, want) {
		t.Fatalf("baseline scalar stream already differs from its golden:\n%s", firstLineDiff(want, base))
	}

	var rows map[string][]map[string]any
	if err := json.Unmarshal(results, &rows); err != nil {
		t.Fatalf("results fixture: %v", err)
	}
	rows[aguiE2EScalarQueryID][0]["customers"] = 999
	mutatedResults, err := json.Marshal(rows)
	if err != nil {
		t.Fatalf("marshal mutated results: %v", err)
	}
	got := runAguiEmit(t, manifest, mutatedResults, aguiE2EScalarQueryID)
	if bytes.Equal(got, want) {
		t.Errorf("changing a result cell did not change the emitted stream — the golden is insensitive to input")
	}
}

// TestAguiE2EGateGoesRedOnPreShapeManifest is the historical-evidence hook.
// When AGUI_E2E_PRE_SHAPE_MANIFEST points at a pre-r26-shape analytics.json
// (obtained with `git show a626d7e:conformance/extensions/analytics.x6/expected/analytics.json`),
// the SAME checkers the live gate uses MUST go red on it: the old params carry
// no bound (stub rule) and the old dimension role is "dimension", not "dim"
// (consumer-contract rule).
//
// It is skipped by default: the live gate must never depend on git history.
// The report cites the exact command that runs it.
func TestAguiE2EGateGoesRedOnPreShapeManifest(t *testing.T) {
	path := os.Getenv("AGUI_E2E_PRE_SHAPE_MANIFEST")
	if path == "" {
		t.Skip("set AGUI_E2E_PRE_SHAPE_MANIFEST to a pre-shape analytics.json to run the historical proof")
	}
	old, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read pre-shape manifest: %v", err)
	}
	results := aguiE2EReadFixture(t, aguiE2EResultsFixture)
	events := parseEvents(t, runAguiEmit(t, old, results, ""))

	stubFails := checkStubRules(events, false, "")
	roleFails := checkConsumerContractRules(events, true)
	for _, f := range stubFails {
		t.Logf("stub checker red: %s", f)
	}
	for _, f := range roleFails {
		t.Logf("contract checker red: %s", f)
	}
	if len(stubFails) == 0 {
		t.Errorf("the pre-shape manifest did NOT trip the from.bound rule; the historical claim is wrong")
	}
	if len(roleFails) == 0 {
		t.Errorf("the pre-shape manifest did NOT trip the consumer-contract role rule; the historical claim is wrong")
	}
}

// --- manifest mutation helpers --------------------------------------------
func mutateFirstDimRole(t *testing.T, manifest []byte, newRole string) []byte {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(manifest, &doc); err != nil {
		t.Fatalf("manifest: %v", err)
	}
	queries, _ := doc["queries"].([]any)
	for _, q := range queries {
		qm, _ := q.(map[string]any)
		cols, _ := qm["columns"].([]any)
		for _, c := range cols {
			cm, _ := c.(map[string]any)
			if cm["role"] == "dim" {
				cm["role"] = newRole
				out, err := json.Marshal(doc)
				if err != nil {
					t.Fatalf("marshal mutated manifest: %v", err)
				}
				return out
			}
		}
	}
	t.Fatalf("no dim column found to mutate; the shape this gate assumes is gone")
	return nil
}

func mutateDropFirstParamBound(t *testing.T, manifest []byte) []byte {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(manifest, &doc); err != nil {
		t.Fatalf("manifest: %v", err)
	}
	queries, _ := doc["queries"].([]any)
	for _, q := range queries {
		qm, _ := q.(map[string]any)
		params, _ := qm["params"].([]any)
		for _, p := range params {
			pm, _ := p.(map[string]any)
			if pm["name"] == "from" {
				if _, ok := pm["bound"]; !ok {
					t.Fatalf("the from param already has no bound; nothing to drop")
				}
				delete(pm, "bound")
				out, err := json.Marshal(doc)
				if err != nil {
					t.Fatalf("marshal mutated manifest: %v", err)
				}
				return out
			}
		}
	}
	t.Fatalf("no from param found to mutate; the shape this gate assumes is gone")
	return nil
}

// mutateNonTwinCompareOf gives a query that is NOT a generated twin a
// compare_of naming another query that really exists. Every structural rule
// except "a compare_of belongs to a twin" is satisfied, so a consumer that
// checked only those would emit the contract as if the pair were well formed.
// It returns the mutated manifest and the two ids involved.
func mutateNonTwinCompareOf(t *testing.T, manifest []byte) ([]byte, string, string) {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(manifest, &doc); err != nil {
		t.Fatalf("manifest: %v", err)
	}
	queries, _ := doc["queries"].([]any)
	var victim map[string]any
	var victimID, targetID string
	for _, q := range queries {
		qm, _ := q.(map[string]any)
		id, _ := qm["id"].(string)
		if id == "" {
			continue
		}
		if g, _ := qm["generated"].(bool); !g && victim == nil {
			victim, victimID = qm, id
			continue
		}
		if targetID == "" && id != victimID {
			targetID = id
		}
	}
	if victim == nil || targetID == "" {
		t.Fatalf("manifest has no non-twin query plus a second id to mutate; the shape this gate assumes is gone")
	}
	victim["compare_of"] = targetID
	out, err := json.Marshal(doc)
	if err != nil {
		t.Fatalf("marshal mutated manifest: %v", err)
	}
	return out, victimID, targetID
}
