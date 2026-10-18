package analytics_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/analytics"
)

// This file is the unit-level protocol for the SESSION compile (the
// request-time "spec in, SQL out" entry point).
//
// What it must prove, in order of how much damage the failure would do:
//
//  1. the session answer is the BUILD answer — a request that asks the same
//     question the committed corpus asks gets the same statement bytes, so the
//     two paths cannot answer differently;
//  2. the refusals are refusals, not empty answers: a multi-query document, a
//     compare, a forbidden field, a via grouping, a foreign dialect and a
//     protocol skew each come back as a code, never as partial SQL;
//  3. the holes still travel, because a statement whose `:scc_auth_<n>` tokens
//     arrive without their slot list is a statement the host cannot guard.

// sessionRequest decodes a spec and wraps it in a request for one subject and
// dialect. Decoding through analytics.Decode (rather than a struct literal)
// keeps the tests on the same strict path a program's stdin uses.
func sessionRequest(t *testing.T, spec, subject, dialect string) *analytics.SessionRequest {
	t.Helper()
	doc, diags := analytics.Decode([]byte(spec), "analysis.yaml")
	if len(diags) != 0 {
		t.Fatalf("spec did not decode: %v", diags)
	}
	return &analytics.SessionRequest{
		Version: analytics.SessionProtocolVersion,
		Subject: subject,
		Dialect: dialect,
		Spec:    doc,
	}
}

// mustCompileSession compiles a request that is expected to succeed.
func mustCompileSession(t *testing.T, req *analytics.SessionRequest) *analytics.SessionResult {
	t.Helper()
	res, refusal := analytics.CompileSession(req, artifactSnapshot(t), artifactTarget(t))
	if refusal != nil {
		t.Fatalf("session compile refused: %v", refusal)
	}
	return res
}

const sessionStatusSpec = `version: "0.1"
app: crm
queries:
  - id: by_status
    entity: Visit
    date_field: visited_on
    window: { period: month }
    dimensions:
      - { field: status }
    measures:
      - { name: visit_count, agg: count }
    order: key_asc
`

// TestSessionStatementIsTheBuildStatement is the property the whole slice rests
// on: the request path is not a second lowering.
//
// It compares the session answer against GenerateArtifacts' output for the
// SAME document — the call the build path (and the conformance golden) uses —
// so a session-only branch that spelled a different statement, dropped a
// GROUP BY, or reordered a column would fail here rather than in production.
func TestSessionStatementIsTheBuildStatement(t *testing.T) {
	req := sessionRequest(t, sessionStatusSpec, "finance", analytics.DialectSQLite)
	res := mustCompileSession(t, req)

	buildRes := analytics.Compile(req.Spec, artifactSnapshot(t), "finance")
	files, man, slots, err := analytics.GenerateArtifacts(buildRes, artifactTarget(t))
	if err != nil {
		t.Fatalf("build artifacts: %v", err)
	}

	var want string
	for _, f := range files {
		if f.QueryID == "by_status" && f.Dialect == analytics.DialectSQLite {
			want = f.SQL
		}
	}
	if want == "" {
		t.Fatal("the build path produced no sqlite statement for by_status")
	}
	if res.Statement.SQL != want {
		t.Errorf("the session statement is not the build statement:\nsession:\n%s\nbuild:\n%s",
			res.Statement.SQL, want)
	}

	var wantEntry analytics.SQLQuery
	for _, e := range man.Queries {
		if e.ID == "by_status" {
			wantEntry = e
		}
	}
	if res.Statement.Query.Columns[0].Keys == nil {
		t.Error("the session manifest entry dropped the dimension's declared key closure; " +
			"the host zero-fills from exactly that list")
	}
	if len(res.Statement.Query.Columns) != len(wantEntry.Columns) {
		t.Fatalf("column count: session %d, build %d", len(res.Statement.Query.Columns), len(wantEntry.Columns))
	}
	for i := range wantEntry.Columns {
		if res.Statement.Query.Columns[i].Name != wantEntry.Columns[i].Name ||
			res.Statement.Query.Columns[i].Role != wantEntry.Columns[i].Role {
			t.Errorf("column %d: session %+v, build %+v", i,
				res.Statement.Query.Columns[i], wantEntry.Columns[i])
		}
	}

	var wantSlots []analytics.Slot
	for _, s := range slots.Queries {
		if s.QueryID == "by_status" {
			wantSlots = s.Slots
		}
	}
	if len(res.Statement.Slots) != len(wantSlots) {
		t.Fatalf("slot count: session %d, build %d", len(res.Statement.Slots), len(wantSlots))
	}
	for i := range wantSlots {
		if res.Statement.Slots[i] != wantSlots[i] {
			t.Errorf("slot %d: session %+v, build %+v", i, res.Statement.Slots[i], wantSlots[i])
		}
	}
}

// TestSessionStatementNamesNoArtifactPath pins the one place the session
// manifest entry deliberately differs from analytics.json's.
//
// A session statement is not written to a file. Leaving `file` / `files`
// populated would hand the host a path that does not exist, and the host's
// failure mode for a missing artifact is a refusal — i.e. a request that
// compiled successfully would be refused by a lie in its own answer.
func TestSessionStatementNamesNoArtifactPath(t *testing.T) {
	res := mustCompileSession(t, sessionRequest(t, sessionStatusSpec, "finance", analytics.DialectMySQL))

	if res.Statement.Query.File != "" {
		t.Errorf("session statement names artifact %q; a session statement has no file", res.Statement.Query.File)
	}
	if len(res.Statement.Query.Files) != 0 {
		t.Errorf("session statement carries per-dialect artifact paths: %v", res.Statement.Query.Files)
	}
}

// TestSessionPicksTheRequestedDialect is the "dialect is a parameter" rule at
// the session seam.
//
// The generator renders both dialects from one IR; the session answer must hand
// back the one the request named. Asserting on the key cast is how a reader can
// see the choice in the text without pinning a whole statement: the two arms
// cast the grouped value differently, and that difference comes from the
// target's vocabulary, not from a spelling in this package.
func TestSessionPicksTheRequestedDialect(t *testing.T) {
	mysql := mustCompileSession(t, sessionRequest(t, sessionStatusSpec, "finance", analytics.DialectMySQL))
	sqlite := mustCompileSession(t, sessionRequest(t, sessionStatusSpec, "finance", analytics.DialectSQLite))

	if mysql.Dialect != analytics.DialectMySQL || sqlite.Dialect != analytics.DialectSQLite {
		t.Fatalf("dialect echo: mysql=%q sqlite=%q", mysql.Dialect, sqlite.Dialect)
	}
	if mysql.Statement.SQL == sqlite.Statement.SQL {
		t.Fatal("the two dialects produced identical SQL; the request's dialect is not reaching the generator")
	}
	if !strings.Contains(mysql.Statement.SQL, "AS CHAR") {
		t.Errorf("the mysql statement does not carry the mysql key cast:\n%s", mysql.Statement.SQL)
	}
	if !strings.Contains(sqlite.Statement.SQL, "AS TEXT") {
		t.Errorf("the sqlite statement does not carry the sqlite key cast:\n%s", sqlite.Statement.SQL)
	}
}

// TestSessionCarriesEveryHole is the host contract half: a statement that scans
// two relations leaves two holes, and both must arrive described.
//
// A correlated EXISTS gates its own relation inside the subquery's WHERE, so a
// session answer that published only the outer slot would leave the inner scan
// unguarded — the fail-open direction, and one the host cannot detect because
// the token is still there in the text.
func TestSessionCarriesEveryHole(t *testing.T) {
	spec := `version: "0.1"
app: crm
queries:
  - id: visits_with_deal
    entity: Visit
    date_field: visited_on
    window: { period: month }
    measures:
      - { name: visit_count, agg: count }
    requires:
      - { entity: Deal, correlate: customer, date_field: closed_on }
`
	res := mustCompileSession(t, sessionRequest(t, spec, "finance", analytics.DialectMySQL))

	if len(res.Statement.Slots) != 2 {
		t.Fatalf("want 2 holes (outer relation + correlated EXISTS), got %d: %+v",
			len(res.Statement.Slots), res.Statement.Slots)
	}
	seen := map[string]bool{}
	for _, slot := range res.Statement.Slots {
		if slot.Token == "" || slot.Entity == "" || slot.Alias == "" {
			t.Errorf("a hole arrived without its token, entity or alias: %+v", slot)
		}
		if !strings.Contains(res.Statement.SQL, slot.Token) {
			t.Errorf("the slot list names %q but the statement does not carry it", slot.Token)
		}
		seen[slot.Entity] = true
	}
	if !seen["Visit"] || !seen["Deal"] {
		t.Errorf("holes must describe both scanned entities, got %v", seen)
	}

	// The host builds its row-visibility probe FROM these tables; the committed
	// projection only carries entities the BUILD scanned, so a session answer
	// that omitted them could be compiled here and refused by the host later.
	tables := map[string]string{}
	for _, entry := range res.Statement.ScanTables {
		tables[entry.Entity] = entry.Table
	}
	if tables["Visit"] != "visits" || tables["Deal"] != "deals" {
		t.Errorf("scan tables = %v, want Visit→visits and Deal→deals", tables)
	}
}

// TestSessionRefusesAMultiQueryDocument keeps the build path and the request
// path from collapsing into each other.
//
// A document is the build path's unit: every query in it is lowered and
// published. A session answers one question. Accepting a document here would
// mean the endpoint silently answered "the first query", which is exactly the
// kind of implicit choice a caller cannot see in the response.
func TestSessionRefusesAMultiQueryDocument(t *testing.T) {
	spec := `version: "0.1"
app: crm
queries:
  - id: first_q
    entity: Visit
    measures: [{ name: n, agg: count }]
  - id: second_q
    entity: Visit
    measures: [{ name: n, agg: count }]
`
	_, refusal := analytics.CompileSession(sessionRequest(t, spec, "finance", analytics.DialectMySQL),
		artifactSnapshot(t), artifactTarget(t))
	if refusal == nil {
		t.Fatal("a two-query session spec must be refused")
	}
	if refusal.Code != analytics.SessionCodeMultiQuery {
		t.Errorf("code = %q, want %q", refusal.Code, analytics.SessionCodeMultiQuery)
	}
}

// TestSessionRefusesCompare records a deliberate hole in the session path.
//
// A compare is lowered into a SIBLING query, so the honest answer is two
// statements plus the pairing between them — a shape the run endpoint does not
// return and the committed golden does not cover. Refusing is D-36 #5's
// "uncovered shapes are refused, not executed" applied to this endpoint; the
// alternative would be answering only the main query and letting a caller
// believe it held the comparison.
func TestSessionRefusesCompare(t *testing.T) {
	spec := `version: "0.1"
app: crm
queries:
  - id: by_status
    entity: Visit
    window: { period: month }
    dimensions: [{ field: status }]
    measures: [{ name: n, agg: count }]
    compare: { kind: previous }
`
	_, refusal := analytics.CompileSession(sessionRequest(t, spec, "finance", analytics.DialectMySQL),
		artifactSnapshot(t), artifactTarget(t))
	if refusal == nil || refusal.Code != analytics.SessionCodeCompare {
		t.Fatalf("want a %q refusal, got %v", analytics.SessionCodeCompare, refusal)
	}
}

// TestSessionRefusesAViaDimension is the standing refusal, re-asserted on the
// path a request actually takes.
//
// The via hop has no authorization hole on its LEFT JOIN's ON condition
// (PRES-047), so the compiler refuses the query rather than lowering an
// unguarded join. The session path must not become the door that lets it in:
// the compile is the SAME call, so the refusal travels — and this test is what
// makes a future "session mode skips validation" shortcut go red.
func TestSessionRefusesAViaDimension(t *testing.T) {
	spec := `version: "0.1"
app: crm
queries:
  - id: by_level
    entity: Visit
    dimensions: [{ field: level, via: [customer] }]
    measures: [{ name: n, agg: count }]
`
	_, refusal := analytics.CompileSession(sessionRequest(t, spec, "finance", analytics.DialectMySQL),
		artifactSnapshot(t), artifactTarget(t))
	if refusal == nil {
		t.Fatal("a via grouping must stay refused until the ON hole exists")
	}
	if refusal.Code != analytics.SessionCodeSpecInvalid {
		t.Errorf("code = %q, want %q", refusal.Code, analytics.SessionCodeSpecInvalid)
	}
	codes := make([]string, 0, len(refusal.Diagnostics))
	for _, d := range refusal.Diagnostics {
		codes = append(codes, d.Code)
	}
	if !slices.Contains(codes, "PRES-047") {
		t.Errorf("the refusal must name PRES-047, got %v", codes)
	}
}

// TestSessionRefusesAForbiddenField proves the authorization verdict still
// reaches the request path, and that it carries the reasons.
//
// `amount` is readable by finance only (authzSnapshot). Compiling it for sales
// must refuse the query outright — not return a statement with the column
// missing, which would be a silently different question — and must say which
// field and why.
func TestSessionRefusesAForbiddenField(t *testing.T) {
	spec := `version: "0.1"
app: crm
queries:
  - id: amount_total
    entity: Visit
    measures: [{ name: total, agg: sum, field: amount }]
`
	res, refusal := analytics.CompileSession(sessionRequest(t, spec, "sales", analytics.DialectMySQL),
		authzSnapshot(t), artifactTarget(t))
	if refusal == nil {
		t.Fatalf("a field the subject may not read must refuse the query, got %+v", res)
	}
	if res != nil {
		t.Error("a refused compile must not also return a statement")
	}
	if refusal.Code != analytics.SessionCodeUnauthorized {
		t.Errorf("code = %q, want %q", refusal.Code, analytics.SessionCodeUnauthorized)
	}
	if len(refusal.Rejected) == 0 {
		t.Fatal("an authorization refusal must carry its rejection list; " +
			"'unauthorized' without the field is not actionable")
	}
	if got := refusal.Rejected[0].Field; got != "amount" {
		t.Errorf("refused field = %q, want amount", got)
	}
}

// TestSessionRefusesOutsideTheDialectClosure is the stage boundary: mysql and
// the test-only sqlite. A third dialect must be refused before any work,
// because agreeing to it would mean spelling PostgreSQL with MySQL's vocabulary
// and promising a statement nobody has verified.
func TestSessionRefusesOutsideTheDialectClosure(t *testing.T) {
	_, refusal := analytics.CompileSession(sessionRequest(t, sessionStatusSpec, "finance", "postgres"),
		artifactSnapshot(t), artifactTarget(t))
	if refusal == nil || refusal.Code != analytics.SessionCodeDialect {
		t.Fatalf("want a %q refusal, got %v", analytics.SessionCodeDialect, refusal)
	}
}

// TestSessionRefusesAProtocolSkew keeps a host and a program from silently
// disagreeing about the request shape.
func TestSessionRefusesAProtocolSkew(t *testing.T) {
	req := sessionRequest(t, sessionStatusSpec, "finance", analytics.DialectMySQL)
	req.Version = "999"
	_, refusal := analytics.CompileSession(req, artifactSnapshot(t), artifactTarget(t))
	if refusal == nil || refusal.Code != analytics.SessionCodeProtocolVersion {
		t.Fatalf("want a %q refusal, got %v", analytics.SessionCodeProtocolVersion, refusal)
	}
}

// TestSessionRefusesAnotherAppsSpec is the "answer the right question" check: a
// spec written for one application compiled against another would resolve
// entity and field names in a world the author never saw.
func TestSessionRefusesAnotherAppsSpec(t *testing.T) {
	req := sessionRequest(t, sessionStatusSpec, "finance", analytics.DialectMySQL)
	req.Spec.App = "some_other_app"
	_, refusal := analytics.CompileSession(req, artifactSnapshot(t), artifactTarget(t))
	if refusal == nil || refusal.Code != analytics.SessionCodeAppMismatch {
		t.Fatalf("want a %q refusal, got %v", analytics.SessionCodeAppMismatch, refusal)
	}
}
