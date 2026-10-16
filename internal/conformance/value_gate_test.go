package conformance

// value_gate_test.go — the r45-value-gate "value layer" gate (§60.4-3).
//
// # What it closes
//
// `testdata/agui-e2e/results.json` is the only place the analytics corpus's
// NUMERIC answers live: `customer_stats.average = 178`, the duration corpus's
// `18.3333… = 55/3`, `median_decision_days = 15`. It is produced by
// testdata/agui-e2e/gen_results.py, which really executes the compiled
// `sql/<id>.sqlite.sql` — but it is run OFFLINE and committed as a fixture
// (agui_e2e_test.go:71-76: "committed rather than executed at test time so the
// gate is deterministic and free of a python3/sqlite3 dependency"). Nothing in
// the suite re-executes the committed SQL, so the values themselves are pinned
// by no gate: "文本 golden 通过 ≠ 产物可执行" (§60.4-3).
//
// This file turns that manual step into an automatic gate. It reads the
// COMMITTED artifacts —
//
//	conformance/extensions/analytics.x6/expected/analytics.json   (the manifest)
//	conformance/extensions/analytics.x6/expected/sql/<id>.sqlite.sql
//	testdata/agui-e2e/results.json                               (the values)
//
// — loads the same schema/seed the generator uses into a throwaway sqlite
// database, binds the same window/value parameters, executes every committed
// statement, and compares the rows against the committed fixture value by
// value. A committed SQL whose SEMANTICS were changed while its text golden was
// regenerated to match (the defect family that is invisible to a byte-for-byte
// golden) now goes red here, because the rows it returns no longer equal the
// committed numbers.
//
// # Why the committed SQL is the input, not a fresh compile
//
// The artifact runner already compares a fresh compile against the committed
// text golden (analytics_artifacts.go). Re-executing a fresh compile here would
// be a second view of the same axis. The value layer's independent axis is
// "does the COMMITTED statement, run against the committed seed, yield the
// committed numbers?" — so the committed files on disk are the input. That is
// also why the E2 experiment (mutate the golden SQL, text golden and all) turns
// THIS gate red.
//
// # The INNER-vs-LEFT discriminant lives here too
//
// The R44 corpus (report R44-analytics-corpus.md; PROGRESS §63.5) chose
// `duration_by_stage` as its discriminator: with the committed `INNER JOIN`,
// customer 4's `open` deal has no matching `MIN(visited_on)` row, the whole
// `open` GROUP is dropped, and the query returns exactly ONE row (`won`
// 55/3). A `LEFT JOIN` keeps that group as `COALESCE(AVG(NULL),0) = 0` and
// returns TWO. Comparing rows as SETS (cardinality included) is therefore what
// makes the value layer catch the join-shape change, not just the text golden.
// TestValueGateGoesRedOnSQLSemanticMutation proves it without touching any file.
//
// # Skip is a third state, not a pass
//
// The gate needs a sqlite3 binary. When none is on PATH it SKIPS with a Reason
// that names the exact remediation and states plainly that the values are NOT
// verified — the repo's existing third-state discipline ("可见 + 绿 + 可裁决").
// It never silently returns green: a missing binary is visible in `go test -v`.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"
)

const (
	// valueGateExpectedDir is the artifact tree the golden SQL lives in. It is
	// deliberately the SAME tree RunAnalyticsArtifactCases compares: the gate
	// must execute the bytes the byte-for-byte golden pins, not a private copy.
	valueGateExpectedDir = "conformance/extensions/analytics.x6/expected"
	// valueGateResultsFixture is the committed value fixture (see gen_results.py).
	// It is spelled repo-root-relative because loadValueGateInputs resolves it
	// against the repo root, not the test's working directory (which is this
	// package directory).
	valueGateResultsFixture = "internal/conformance/testdata/agui-e2e/results.json"
	// valueGateBase is the reference instant every per-query `bound` is measured
	// from. It is the corpus's "now": `anchor: month, months: 0` is a month
	// start, so the main-period queries (from {month,0} to {month,1}) land on
	// [2026-01-01, 2026-02-01) — the exact window the pre-R48 gate hard-coded for
	// every query. R48 (valuegate-bound) resolves EACH query's own `bound` from
	// this base instead, so a shifted twin (e.g. `months: -2 -> -3`) binds a
	// shifted window and the value layer can see the baseline translation.
	valueGateBase = "2026-01-01"
)

// valueGateSeedSQL is a verbatim transcription of testdata/agui-e2e/gen_results.py's
// SCHEMA + SEED_* + build_db(). It is a deliberate SECOND source of truth: the
// gate is an independent executor, and if the two seeds ever drift, every value
// comparison below goes red and says so — the disagreement is the alarm, not a
// silent pass. Keep it in lockstep with gen_results.py (SEED_DEALS' comment
// there explains why customer 4 has no visit).
const valueGateSeedSQL = `
CREATE TABLE customers (id INTEGER PRIMARY KEY, name TEXT, level TEXT, source TEXT);
CREATE TABLE visits (
  id INTEGER PRIMARY KEY,
  customer_id INTEGER,
  status TEXT,
  kind TEXT,
  amount INTEGER,
  is_priority BOOLEAN,
  created_at TEXT,
  visited_on TEXT,
  remark TEXT,
  internal_token TEXT
);
CREATE TABLE deals (
  id INTEGER PRIMARY KEY,
  customer_id INTEGER,
  closed_on TEXT,
  stage TEXT
);

INSERT INTO customers VALUES (1, 'Acme',     'vip',    'web');
INSERT INTO customers VALUES (2, 'Borealis', 'normal', 'store');
INSERT INTO customers VALUES (3, 'Cinder',   'vip',    'web');
INSERT INTO customers VALUES (4, 'Delta',    'normal', 'web');
-- R48: customer 5 carries the PAST-window rows the compare twins bind to; it
-- owns no in-window deal, so the R44 INNER-JOIN signature is untouched.
INSERT INTO customers VALUES (5, 'Echo',     'normal', 'web');

INSERT INTO visits VALUES (1, 1, 'planned', 'onsite', 100, 1, '2026-01-05T09:00:00Z', '2026-01-05', NULL, NULL);
INSERT INTO visits VALUES (2, 1, 'done',    'phone',  250, 1, '2026-01-06T10:00:00Z', '2026-01-06', NULL, NULL);
INSERT INTO visits VALUES (3, 2, 'done',    'onsite',  40, 0, '2026-01-07T11:00:00Z', '2026-01-07', NULL, NULL);
INSERT INTO visits VALUES (4, 2, 'lost',    'phone',    0, 0, '2026-01-08T12:00:00Z', '2026-01-08', NULL, NULL);
INSERT INTO visits VALUES (5, 3, 'done',    'onsite', 500, 1, '2026-01-09T13:00:00Z', '2026-01-09', NULL, NULL);
INSERT INTO visits VALUES (6, 3, 'planned', 'phone',   75, 0, '2025-12-31T23:00:00Z', '2025-12-31', NULL, NULL);
-- R48 past-window coverage (see gen_results.py SEED_VISITS; anchor base 2026-01-01):
--   7 -> visits_vs_prev_prev correct [-2,-1) ; 8 -> its shift [-3,-1)
--   9 -> visits_year_ago_prev correct [-12,-11) ; 10 -> its shift [-13,-11)
INSERT INTO visits VALUES (7, 5, 'done',    'onsite',  10, 0, '2025-11-10T10:00:00Z', '2025-11-10', NULL, NULL);
INSERT INTO visits VALUES (8, 5, 'done',    'onsite',  20, 0, '2025-10-10T10:00:00Z', '2025-10-10', NULL, NULL);
INSERT INTO visits VALUES (9, 5, 'done',    'onsite',  30, 0, '2025-01-15T10:00:00Z', '2025-01-15', NULL, NULL);
INSERT INTO visits VALUES (10, 5, 'done',   'onsite',  40, 0, '2024-12-15T10:00:00Z', '2024-12-15', NULL, NULL);

INSERT INTO deals VALUES (1, 1, '2026-01-20', 'won');
INSERT INTO deals VALUES (2, 2, '2026-01-16', 'won');
INSERT INTO deals VALUES (3, 3, '2026-01-31', 'won');
INSERT INTO deals VALUES (4, 4, '2026-01-15', 'open');
-- R48 deals_year_ago_prev coverage: 5 -> correct [-1y,0y); 6 -> its shift [-2y,0y)
INSERT INTO deals VALUES (5, 5, '2025-06-01', 'won');
INSERT INTO deals VALUES (6, 5, '2024-06-01', 'won');
`

// valueGateBound is one side of a query window as the manifest declares it: an
// anchor plus calendar offsets, resolved against valueGateBase. It mirrors the
// fields internal/analytics/window.go's Bound carries.
type valueGateBound struct {
	Anchor string `json:"anchor"`
	Years  int    `json:"years"`
	Months int    `json:"months"`
	Days   int    `json:"days"`
}

// valueGateParam is one manifest param: name, kind, any materialised `value`,
// and (R48) the `bound` the query's own window resolves from.
type valueGateParam struct {
	Name  string          `json:"name"`
	Kind  string          `json:"kind"`
	Value json.RawMessage `json:"value"`
	Bound *valueGateBound `json:"bound"`
}

// valueGateManifest is the slice of the committed analytics.json the value gate
// needs: each query's sqlite file and the params to bind.
type valueGateManifest struct {
	Queries []struct {
		ID     string            `json:"id"`
		Files  map[string]string `json:"files"`
		Params []valueGateParam  `json:"params"`
	} `json:"queries"`
}

// valueGateInputs is everything the gate reads off disk, resolved once.
type valueGateInputs struct {
	sqliteBin string
	sqlDir    string // conformance/extensions/analytics.x6/expected/sql
	manifest  valueGateManifest
	results   map[string][]map[string]any // committed results.json
}

// valueGateSQLite returns a usable sqlite3 binary path or SKIPS with a visible,
// adjudicable Reason. It never returns an empty path silently.
func valueGateSQLite(t *testing.T) string {
	t.Helper()
	bin, err := exec.LookPath("sqlite3")
	if err != nil {
		t.Skipf("value gate SKIPPED (third state — NOT a pass): no sqlite3 on PATH (%v). "+
			"The committed golden SQL was NOT executed, so results.json's values are unverified "+
			"by this gate. Remediation: `apt-get install -y sqlite3` or `brew install sqlite`, "+
			"then re-run to make this check adjudicating.", err)
	}
	return bin
}

// loadValueGateInputs reads the committed manifest, the committed value fixture
// and resolves the sqlite directory.
func loadValueGateInputs(t *testing.T, root string) *valueGateInputs {
	t.Helper()
	expected := filepath.Join(root, valueGateExpectedDir)

	manBody, err := os.ReadFile(filepath.Join(expected, "analytics.json"))
	if err != nil {
		t.Fatalf("value gate: read committed manifest: %v", err)
	}
	var man valueGateManifest
	if err := json.Unmarshal(manBody, &man); err != nil {
		t.Fatalf("value gate: manifest is not JSON: %v", err)
	}
	if len(man.Queries) == 0 {
		t.Fatalf("value gate: committed manifest declares no queries")
	}

	resBody, err := os.ReadFile(filepath.Join(root, valueGateResultsFixture))
	if err != nil {
		t.Fatalf("value gate: read committed results fixture: %v", err)
	}
	var results map[string][]map[string]any
	if err := json.Unmarshal(resBody, &results); err != nil {
		t.Fatalf("value gate: results fixture is not JSON: %v", err)
	}

	return &valueGateInputs{
		sqliteBin: valueGateSQLite(t),
		sqlDir:    filepath.Join(expected, "sql"),
		manifest:  man,
		results:   results,
	}
}

// seedDatabase builds a throwaway sqlite database from valueGateSeedSQL.
func (in *valueGateInputs) seedDatabase(t *testing.T) string {
	t.Helper()
	db := filepath.Join(t.TempDir(), "value-gate-seed.db")
	cmd := exec.Command(in.sqliteBin, db)
	cmd.Stdin = strings.NewReader(valueGateSeedSQL)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("value gate: seeding the throwaway sqlite DB failed: %v\n%s", err, stderr.String())
	}
	return db
}

// valueGateResolveBound resolves one param `bound` to its concrete date against
// valueGateBase, mirroring gen_results.py's resolve_bound and the anchor
// semantics internal/analytics/window.go carries: the anchor names the calendar
// instant (month -> month start, year -> year start, day/week -> the base
// itself), then years/months/days are added. Returns ok=false when the bound
// carries no anchor.
func valueGateResolveBound(b *valueGateBound) (string, bool) {
	if b == nil || b.Anchor == "" {
		return "", false
	}
	base, err := time.Parse("2006-01-02", valueGateBase)
	if err != nil {
		return "", false
	}
	a := base
	switch b.Anchor {
	case "month":
		a = time.Date(base.Year(), base.Month(), 1, 0, 0, 0, 0, time.UTC)
	case "year":
		a = time.Date(base.Year(), 1, 1, 0, 0, 0, 0, time.UTC)
	}
	a = a.AddDate(b.Years, b.Months, b.Days)
	return a.Format("2006-01-02"), true
}

// valueGateBindings mirrors gen_results.py's bindings(): a param carrying a
// `bound` resolves to that bound's date (per query — R48); any other param with
// a materialised `value` takes it; a bare date param falls back to the anchor
// base. The old behaviour bound ONE global fixed window to every query's
// from/to regardless of `bound`, which made a shifted twin indistinguishable.
func valueGateBindings(params []valueGateParam) map[string]string {
	out := map[string]string{}
	for _, p := range params {
		if p.Name == "" {
			continue
		}
		if v, ok := valueGateResolveBound(p.Bound); ok {
			out[p.Name] = v
		} else if len(p.Value) > 0 {
			out[p.Name] = valueGateRawToText(p.Value)
		} else if p.Kind == "date" {
			out[p.Name] = valueGateBase
		}
	}
	return out
}

// valueGateRawToText renders a manifest `value` as the TEXT literal the
// generator would bind (python binds str values as TEXT; JSON strings arrive
// quoted, so unquote them).
func valueGateRawToText(raw json.RawMessage) string {
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return s
	}
	return string(raw)
}

// valueGateSlotToken matches one S7b predicate hole: a `:scc_auth_<n>` named
// parameter the compiler leaves in every scanned relation's predicate list for
// the HOST to fill with a row-visibility predicate (internal/analytics/
// sqlgen.go's authSlot). It is NOT a bound value — it never appears in the
// manifest's params — so neither the sqlite CLI nor python's sqlite3 has a
// binding for it.
var valueGateSlotToken = regexp.MustCompile(`:scc_auth_[0-9]+`)

// valueGateFillSlots replaces every predicate hole with the no-op predicate
// `1 = 1`.
//
// # Why this is a faithful substitution, not a relaxation
//
// The hole stands where the host's row-visibility predicate goes. This gate has
// no subject/visibility context of its own, so it fills the hole with the
// "no restriction" predicate — which is exactly the compiler's own documented
// fallback for a hole with no authorization source (`0 = 1` when there is one,
// `1 = 1` when there is not) and exactly the pre-S7b behaviour, where no
// predicate was emitted at all. A `WHERE ... AND 1 = 1` term is a tautology, so
// the filled statement answers the SAME question as the committed fixture: the
// gate still compares the FULL row set, cardinality included. Nothing about the
// assertions is widened.
//
// # Why it is load-bearing
//
// Unfilled, the token is an unset named parameter. Python's sqlite3 (used by
// gen_results.py) raises on it. The sqlite3 CLI instead binds it to NULL, so
// `... AND :scc_auth_0` becomes `... AND NULL`, which is never true: a GROUPED
// statement then returns zero rows, and a scalar/aggregate statement still
// returns its one row but over no rows at all (e.g. `customers = 0`). Either
// way the answer is the WRONG one — with no error to say so. That is why the
// fill must happen, and TestValueGateSlotFillIsLoadBearingAndKeepsItsTeeth
// proves the gate itself would go red if it did not.
func valueGateFillSlots(sqlText string) string {
	return valueGateSlotToken.ReplaceAllString(sqlText, "1 = 1")
}

// valueGateScript renders the sqlite3 CLI script for one query: `.parameter
// set` lines (the CLI has no driver-level binding; this is the documented
// equivalent) followed by the statement.
//
// The value is wrapped as a SQL string literal INSIDE the CLI's argument:
// `.parameter set NAME VALUE` evaluates VALUE as a SQL expression, so a bare
// `2026-01-01` is computed as 2026-1-1 = 2024 and every window comparison then
// silently matches nothing. `.parameter set :from "'2026-01-01'"` binds the
// TEXT the generator binds (python's sqlite3 binds str params as TEXT).
func valueGateScript(sqlText string, binds map[string]string) string {
	names := make([]string, 0, len(binds))
	for n := range binds {
		names = append(names, n)
	}
	sort.Strings(names)

	var b strings.Builder
	for _, n := range names {
		// SQL-literal single quotes, doubled, then wrapped so the CLI hands the
		// literal (not an arithmetic expression) to sqlite for evaluation.
		v := strings.ReplaceAll(binds[n], "'", "''")
		fmt.Fprintf(&b, ".parameter set :%s \"'%s'\"\n", n, v)
	}
	b.WriteString(strings.TrimRight(valueGateFillSlots(sqlText), "\n"))
	if !strings.HasSuffix(strings.TrimSpace(sqlText), ";") {
		b.WriteString(";")
	}
	b.WriteString("\n")
	return b.String()
}

// tryExec runs one script against the seeded DB and returns sqlite3's -json
// stdout, or an error. It is the non-fatal half of execute, so a proof can ask
// "does this statement run at all?" without failing the test on a refusal.
func (in *valueGateInputs) tryExec(t *testing.T, db, script string) ([]byte, error) {
	t.Helper()
	cmd := exec.Command(in.sqliteBin, "-json", db)
	cmd.Stdin = strings.NewReader(script)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("sqlite3 exited non-zero: %v\n%s", err, stderr.String())
	}
	return stdout.Bytes(), nil
}

// execute runs one script (already rendered by valueGateScript, which applies
// the S7b slot fill) against the seeded DB and returns the rows sqlite reported
// in -json mode.
func (in *valueGateInputs) execute(t *testing.T, db, script string) []map[string]any {
	t.Helper()
	out, err := in.tryExec(t, db, script)
	if err != nil {
		t.Fatalf("value gate: %v", err)
	}
	return rowsFromJSON(t, out)
}

// rowsFromJSON parses sqlite3's -json stdout into rows, tolerating the empty
// output sqlite produces for a statement that matched nothing.
func rowsFromJSON(t *testing.T, out []byte) []map[string]any {
	t.Helper()
	body := strings.TrimSpace(string(out))
	if body == "" {
		return nil
	}
	var rows []map[string]any
	if err := json.Unmarshal([]byte(body), &rows); err != nil {
		t.Fatalf("value gate: sqlite3 -json output did not parse: %v\n%s", err, body)
	}
	return rows
}

// executeAll executes every committed sqlite statement and returns qid -> rows.
// sqlOverride, when non-nil, replaces the committed SQL text for a query id; the
// resident self-proofs use it to mutate semantics WITHOUT touching any file.
func (in *valueGateInputs) executeAll(t *testing.T, sqlOverride func(qid, sqlText string) string) map[string][]map[string]any {
	t.Helper()
	db := in.seedDatabase(t)

	got := map[string][]map[string]any{}
	for _, q := range in.manifest.Queries {
		rel, ok := q.Files["sqlite"]
		if !ok || rel == "" {
			t.Fatalf("value gate: query %s declares no sqlite file in the committed manifest", q.ID)
		}
		raw, err := os.ReadFile(filepath.Join(in.sqlDir, filepath.Base(rel)))
		if err != nil {
			t.Fatalf("value gate: read committed SQL for %s: %v", q.ID, err)
		}
		sqlText := string(raw)
		if sqlOverride != nil {
			sqlText = sqlOverride(q.ID, sqlText)
		}
		got[q.ID] = in.execute(t, db, valueGateScript(sqlText, valueGateBindings(q.Params)))
	}
	return got
}

// canonicalRow renders a row's cells sorted by column name, using encoding/json
// so both sides of the comparison are formatted by the SAME encoder (a python
// float and a sqlite float therefore compare as equal when their doubles are
// equal, and `18.3` vs `18.3333…` compare as different).
func canonicalRow(row map[string]any) string {
	keys := make([]string, 0, len(row))
	for k := range row {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		v, _ := json.Marshal(row[k])
		fmt.Fprintf(&b, "%s=%s;", k, v)
	}
	return b.String()
}

// rowsDiffer returns "" when the two row SETS are equal (cardinality included)
// and a human-readable difference otherwise.
func rowsDiffer(qid string, got, want []map[string]any) string {
	if len(got) != len(want) {
		return fmt.Sprintf("%s: %d row(s), committed fixture has %d — the statement "+
			"answers a different question than results.json records", qid, len(got), len(want))
	}
	gs := make([]string, len(got))
	ws := make([]string, len(want))
	for i := range got {
		gs[i] = canonicalRow(got[i])
	}
	for i := range want {
		ws[i] = canonicalRow(want[i])
	}
	sort.Strings(gs)
	sort.Strings(ws)
	for i := range gs {
		if gs[i] != ws[i] {
			return fmt.Sprintf("%s: row %d differs\n    executed: %s\n    fixture:  %s", qid, i, gs[i], ws[i])
		}
	}
	return ""
}

// --- the gate -------------------------------------------------------------

// TestValueGateCommittedSQLExecutesToCommittedResults is the gate proper: every
// committed sqlite statement, executed against the committed seed, must return
// exactly the committed values.
func TestValueGateCommittedSQLExecutesToCommittedResults(t *testing.T) {
	root, err := aguiE2ERepoRoot()
	if err != nil {
		t.Fatalf("value gate: repo root: %v", err)
	}
	in := loadValueGateInputs(t, root)

	if len(in.manifest.Queries) != len(in.results) {
		t.Fatalf("value gate: committed manifest has %d queries but the results fixture has %d entries",
			len(in.manifest.Queries), len(in.results))
	}

	got := in.executeAll(t, nil)

	var diffs []string
	for _, q := range in.manifest.Queries {
		want, ok := in.results[q.ID]
		if !ok {
			diffs = append(diffs, fmt.Sprintf("%s: no committed results entry", q.ID))
			continue
		}
		if d := rowsDiffer(q.ID, got[q.ID], want); d != "" {
			diffs = append(diffs, d)
		}
	}
	// A results entry with no query is the mirror image of a missing one.
	for qid := range in.results {
		found := false
		for _, q := range in.manifest.Queries {
			if q.ID == qid {
				found = true
				break
			}
		}
		if !found {
			diffs = append(diffs, fmt.Sprintf("%s: committed results entry has no query in the manifest", qid))
		}
	}

	// The R44 duration corpus is the load-bearing coverage of this batch: report
	// its shape so "the INNER signature is one row" is visible in the log.
	for _, qid := range []string{"duration_by_stage", "duration_decision_days", "median_decision_days"} {
		if rows, ok := got[qid]; ok {
			t.Logf("value gate: %s executed %d row(s), fixture %d", qid, len(rows), len(in.results[qid]))
		}
	}

	if len(diffs) > 0 {
		t.Errorf("value gate: %d committed value(s) do not match what the committed SQL returns:\n  %s",
			len(diffs), strings.Join(diffs, "\n  "))
	}
}

// --- resident self-proofs (the gate's own teeth) ---------------------------

// TestValueGateGoesRedOnValueMutation is E1 made resident: change a committed
// number and the comparison MUST report it — otherwise the fixture could be
// edited to anything and the gate would stay green.
func TestValueGateGoesRedOnValueMutation(t *testing.T) {
	root, err := aguiE2ERepoRoot()
	if err != nil {
		t.Fatalf("value gate: repo root: %v", err)
	}
	in := loadValueGateInputs(t, root)
	got := in.executeAll(t, nil)

	const qid = "duration_by_stage"
	want := in.results[qid]
	if len(want) == 0 {
		t.Fatalf("value gate: no committed rows for %s; the fixture shape this proof assumes is gone", qid)
	}
	mutated := make([]map[string]any, len(want))
	for i, r := range want {
		clone := map[string]any{}
		for k, v := range r {
			clone[k] = v
		}
		mutated[i] = clone
	}
	mutated[0]["decision_days"] = 18.3

	if d := rowsDiffer(qid, got[qid], mutated); d == "" {
		t.Fatalf("value gate is vacuous: changing %s.decision_days 18.3333… -> 18.3 did NOT turn it red", qid)
	} else {
		t.Logf("value mutation caught: %s", d)
	}
}

// TestValueGateGoesRedOnSQLSemanticMutation is E2 made resident, and it is the
// batch's key layer: the committed SQL's SEMANTICS are changed while the file
// on disk is untouched, and the gate MUST report the value/cardinality drift.
//
// Two mutations, both on the R44 discriminator `duration_by_stage`:
//
//	(a) MIN( -> MAX(     the span start moves, the `won` average changes;
//	(b) INNER JOIN -> LEFT JOIN   the `open` group is kept, so 1 row becomes 2.
//
// (b) is the group-count discriminant §63.5 first produced by hand; this proves
// the VALUE layer catches it, independent of the text golden.
func TestValueGateGoesRedOnSQLSemanticMutation(t *testing.T) {
	root, err := aguiE2ERepoRoot()
	if err != nil {
		t.Fatalf("value gate: repo root: %v", err)
	}
	in := loadValueGateInputs(t, root)

	const qid = "duration_by_stage"
	want := in.results[qid]
	if len(want) != 1 {
		t.Fatalf("value gate: committed %s fixture has %d row(s), want 1 (the INNER-join signature); "+
			"the R44 discriminant this proof relies on changed shape", qid, len(want))
	}

	// (a) MIN -> MAX: same algorithm shape, different rows.
	maxed := in.executeAll(t, func(id, sqlText string) string {
		if id != qid {
			return sqlText
		}
		return strings.Replace(sqlText, "MIN(visited_on)", "MAX(visited_on)", 1)
	})
	if d := rowsDiffer(qid, maxed[qid], want); d == "" {
		t.Errorf("value gate is vacuous: MIN( -> MAX( in %s did NOT turn it red", qid)
	} else {
		t.Logf("MIN->MAX mutation caught: %s", d)
	}

	// (b) INNER JOIN -> LEFT JOIN: the group count must move 1 -> 2.
	lefted := in.executeAll(t, func(id, sqlText string) string {
		if id != qid {
			return sqlText
		}
		return strings.Replace(sqlText, "INNER JOIN", "LEFT JOIN", 1)
	})
	if len(lefted[qid]) != 2 {
		t.Errorf("value gate: LEFT JOIN mutation returned %d row(s), want 2 (open + won); "+
			"the group-count discriminant is not observable at the value layer", len(lefted[qid]))
	}
	if d := rowsDiffer(qid, lefted[qid], want); d == "" {
		t.Errorf("value gate is vacuous: INNER -> LEFT in %s did NOT turn it red", qid)
	} else {
		t.Logf("INNER->LEFT mutation caught: %s", d)
	}
}

// TestValueGateSlotFillIsLoadBearingAndKeepsItsTeeth is the S7b evidence that
// filling the predicate holes did not neuter the value gate.
//
// # The three facts it pins
//
//  1. LOAD-BEARING: the committed statement, executed with its hole UNFILLED,
//     does NOT return the committed rows. The sqlite CLI binds an unset named
//     parameter to NULL, so `... AND :scc_auth_0` is never true and the
//     statement answers over no rows (a scalar/aggregate statement still emits
//     its one row, but zero-valued) — the fill is a correctness fix, not
//     cosmetic.
//  2. CONTENT IS COMPARED: filling the hole with `1 = 0` (a hole that admits
//     nothing) ALSO fails to match — the gate's row comparison therefore
//     covers what the host substitutes, so a host that filled the hole wrongly
//     would show up as a value mismatch.
//  3. TEETH SURVIVE THE FILL: with the hole filled with `1 = 1`, a semantic
//     mutation to the SAME statement (AVG -> SUM) still turns the comparison
//     red. This is the "still goes red after substitution" proof: the fill
//     happens on the path the mutation proofs run through (valueGateScript),
//     and it does not blur the axis they measure.
func TestValueGateSlotFillIsLoadBearingAndKeepsItsTeeth(t *testing.T) {
	root, err := aguiE2ERepoRoot()
	if err != nil {
		t.Fatalf("value gate: repo root: %v", err)
	}
	in := loadValueGateInputs(t, root)

	// customer_stats is a slot-bearing statement: `... AND :scc_auth_0`.
	const qid = "customer_stats"
	raw, err := os.ReadFile(filepath.Join(in.sqlDir, qid+".sqlite.sql"))
	if err != nil {
		t.Fatalf("value gate: read committed SQL for %s: %v", qid, err)
	}
	sqlText := string(raw)
	if !valueGateSlotToken.MatchString(sqlText) {
		t.Fatalf("committed %s carries no predicate hole; this proof assumes the S7b lowering", qid)
	}
	want, ok := in.results[qid]
	if !ok || len(want) == 0 {
		t.Fatalf("value gate: no committed rows for %s; cannot prove the fill's effect", qid)
	}

	params, ok := in.queryParams(qid)
	if !ok {
		t.Fatalf("value gate: %s not found in the committed manifest", qid)
	}
	binds := valueGateBindings(params)
	db := in.seedDatabase(t)

	// (1) Unfilled: the hole is an unset named parameter. Either sqlite refuses
	//     the statement outright, or it binds NULL and the statement answers
	//     nothing — both mean the fill is load-bearing, never cosmetic.
	if out, execErr := in.tryExec(t, db, valueGateScriptNoFill(sqlText, binds)); execErr != nil {
		t.Logf("unfilled hole refused by sqlite (load-bearing): %v", execErr)
	} else if d := rowsDiffer(qid, rowsFromJSON(t, out), want); d == "" {
		t.Errorf("the UNFILLED statement matched the committed rows; the hole is not load-bearing")
	} else {
		t.Logf("unfilled hole detected: %s", d)
	}

	// (2) Filled with a false predicate: content of the hole is covered.
	closedText := valueGateSlotToken.ReplaceAllString(sqlText, "1 = 0")
	falseFilled := in.execute(t, db, valueGateScriptNoFill(closedText, binds))
	if d := rowsDiffer(qid, falseFilled, want); d == "" {
		t.Errorf("filling the hole with `1 = 0` still matched; the gate cannot see the hole's content")
	} else {
		t.Logf("false-filled hole detected: %s", d)
	}

	// (3) Filled with the no-op: matches, AND a semantic mutation still bites.
	filled := in.execute(t, db, valueGateScript(sqlText, binds))
	if d := rowsDiffer(qid, filled, want); d != "" {
		t.Fatalf("the `1 = 1` fill does not reproduce the committed rows: %s", d)
	}
	mutated := in.executeAll(t, func(id, s string) string {
		if id != qid {
			return s
		}
		return strings.Replace(s, "AVG(visits.amount)", "SUM(visits.amount)", 1)
	})
	if d := rowsDiffer(qid, mutated[qid], want); d == "" {
		t.Errorf("after filling the slot, AVG -> SUM in %s did NOT turn it red; the fill masked the axis", qid)
	} else {
		t.Logf("semantic mutation caught through the filled slot: %s", d)
	}
}

// queryParams returns the committed manifest's params for one query id, so a
// proof can bind exactly what the gate binds.
func (in *valueGateInputs) queryParams(qid string) ([]valueGateParam, bool) {
	for _, q := range in.manifest.Queries {
		if q.ID == qid {
			return q.Params, true
		}
	}
	return nil, false
}

// valueGateScriptNoFill is valueGateScript WITHOUT the slot substitution, so a
// proof can execute a statement carrying raw `:scc_auth_<n>` tokens (or tokens
// the caller already rewrote itself).
func valueGateScriptNoFill(sqlText string, binds map[string]string) string {
	names := make([]string, 0, len(binds))
	for n := range binds {
		names = append(names, n)
	}
	sort.Strings(names)

	var b strings.Builder
	for _, n := range names {
		v := strings.ReplaceAll(binds[n], "'", "''")
		fmt.Fprintf(&b, ".parameter set :%s \"'%s'\"\n", n, v)
	}
	b.WriteString(strings.TrimRight(sqlText, "\n"))
	if !strings.HasSuffix(strings.TrimSpace(sqlText), ";") {
		b.WriteString(";")
	}
	b.WriteString("\n")
	return b.String()
}
