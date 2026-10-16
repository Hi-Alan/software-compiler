package analytics_test

import (
	"os"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/analytics"
	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	render2 "github.com/Alan/SoftwareCompiler/internal/render/v2"
)

// This file is the unit-level protocol for the SQL artifact layer (S7a-2).
//
// The conformance runner covers the byte comparison; these cover the
// properties a golden cannot express: that the two dialects come from the
// target's vocabulary rather than from a spelling in this package, that the
// output is byte-deterministic, and that the authorization verdict still
// reaches the artifact path.

// artifactSnapshot is a snapshot with every shape the lowering can reach:
// a via chain, a boolean key, a temporal field for a bucket, a reciprocal
// reference pair for a require, and the two forbidden visibility tiers.
func artifactSnapshot(t *testing.T) *analytics.Snapshot {
	t.Helper()
	biz := &bir.Document{
		Version: "0.2",
		App:     bir.App{Name: "crm", Title: "CRM"},
		Entities: []bir.Entity{
			{Name: "Customer", Label: "客户", Fields: []bir.Field{
				{Name: "name", Type: "string"},
				{Name: "level", Type: "enum", Values: []string{"normal", "vip"}},
			}},
			{Name: "Visit", Label: "拜访", Fields: []bir.Field{
				{Name: "customer", Type: "reference", Target: "Customer"},
				{Name: "status", Type: "enum", Values: []string{"planned", "done", "lost"}},
				{Name: "amount", Type: "integer"},
				{Name: "is_priority", Type: "boolean"},
				{Name: "visited_on", Type: "date"},
				{Name: "remark", Type: "string", Sensitive: true},
				{Name: "internal_token", Type: "string", WriteOnly: true},
			}},
			{Name: "Deal", Label: "商机", Fields: []bir.Field{
				{Name: "customer", Type: "reference", Target: "Customer"},
				{Name: "closed_on", Type: "date"},
				{Name: "amount", Type: "integer"},
			}},
		},
	}
	in := func(entity string, fields []bir.Field) capir.EntityInput {
		el := make([]capir.InputField, 0, len(fields))
		for _, f := range fields {
			rf := &capir.InputRef{}
			if f.Type == "reference" {
				rf.Target = f.Target
			}
			el = append(el, capir.InputField{Name: f.Name, Type: f.Type, Values: f.Values,
				Sensitive: f.Sensitive, WriteOnly: f.WriteOnly, Reference: rf})
		}
		return capir.EntityInput{Entity: entity, Fields: el}
	}
	capDoc := &capir.Document{
		Version: "0.2",
		App:     capir.AppMeta{Name: "crm", Title: "CRM"},
		InputContract: &capir.InputContract{Entities: []capir.EntityInput{
			in("Customer", biz.Entities[0].Fields),
			in("Visit", biz.Entities[1].Fields),
			in("Deal", biz.Entities[2].Fields),
		}},
	}
	return analytics.NewSnapshot(biz, capDoc)
}

// artifactSpec exercises every grouping mode the compiler still lowers, both
// aggregate forms, a scope filter, a correlated require, and every order key.
//
// It used to carry a via dimension (`by_level`) as well. S7b refuses a
// resolvable via chain (PRES-047, see via_join_rejection_test.go) because the
// hop's landing table has no predicate slot, so a clean spec cannot declare
// one — the closure assertion that hung off it moved to
// TestViaDimensionClosureSurvivesTheRefusal below, where it still runs against
// the IR the refusal leaves behind.
const artifactSpec = `version: "0.1"
app: crm
queries:
  - id: by_status
    entity: Visit
    date_field: visited_on
    window: {period: month, offset: -1}
    dimensions: [{field: status}]
    measures:
      - {name: all_rows, agg: count}
      - {name: done_rows, agg: count, filter: [{field: status, op: one_of, values: [done]}]}
    order: value_desc
    limit: 20
  - id: by_priority
    entity: Visit
    dimensions: [{field: is_priority}]
    measures: [{name: n, agg: count}]
    order: key_asc
  - id: by_month
    entity: Visit
    date_field: visited_on
    window: {period: month}
    dimensions: [{field: visited_on, bucket: month}]
    measures: [{name: n, agg: count}]
  - id: stats
    entity: Visit
    measures:
      - {name: customers, agg: count_distinct, field: customer}
      - {name: average, agg: avg, field: amount}
      - {name: total, agg: sum, field: amount, filter: [{field: status, op: equals, values: [done]}]}
  - id: no_deal
    entity: Visit
    window: {period: month}
    requires:
      - {entity: Deal, correlate: customer, date_field: closed_on, not: true}
    measures: [{name: n, agg: count_distinct, field: customer}]
    limit: 1
  - id: median_amount
    entity: Deal
    date_field: closed_on
    measures: [{name: mid, agg: median, field: amount}]
`

func artifactTarget(t *testing.T) *render2.Target {
	t.Helper()
	tg, err := render2.LoadTarget("../../templates/laravel")
	if err != nil {
		t.Fatalf("load target: %v", err)
	}
	return tg
}

func generateFor(t *testing.T, spec, subject string) ([]analytics.SQLFile, *analytics.SQLManifest) {
	t.Helper()
	doc, diags := analytics.Decode([]byte(spec), "analysis.yaml")
	if len(diags) != 0 {
		t.Fatalf("spec did not decode: %v", diags)
	}
	snap := artifactSnapshot(t)
	res := analytics.Compile(doc, snap, subject)
	if res.Failed() {
		t.Fatalf("compile failed: %v / %v", res.Diagnostics, res.Rejected)
	}
	files, man, err := analytics.GenerateSQL(res, artifactTarget(t))
	if err != nil {
		t.Fatalf("generate sql: %v", err)
	}
	return files, man
}

func sqlFor(files []analytics.SQLFile, queryID, dialect string) string {
	for _, f := range files {
		if f.QueryID == queryID && f.Dialect == dialect {
			return f.SQL
		}
	}
	return ""
}

// TestArtifactsAreByteDeterministic is the project's existing determinism gate
// applied to the artifact layer.
//
// Byte determinism is a gate rather than a nicety here: these files are
// checked in as goldens and regenerated in batches, so a map iteration that
// leaked into a parameter order would show up as a diff on a machine that
// changed nothing.
func TestArtifactsAreByteDeterministic(t *testing.T) {
	first, firstMan := generateFor(t, artifactSpec, "finance")
	second, secondMan := generateFor(t, artifactSpec, "finance")
	if len(first) != len(second) {
		t.Fatalf("artifact count differs between runs: %d vs %d", len(first), len(second))
	}
	for i := range first {
		if first[i].FileName != second[i].FileName {
			t.Fatalf("run 1 artifact %d is %q, run 2 is %q", i, first[i].FileName, second[i].FileName)
		}
		if first[i].SQL != second[i].SQL {
			t.Errorf("%s differs between two runs of one input:\nrun1:\n%s\nrun2:\n%s",
				first[i].FileName, first[i].SQL, second[i].SQL)
		}
	}
	if len(firstMan.Queries) != len(secondMan.Queries) {
		t.Fatalf("manifest query count differs: %d vs %d", len(firstMan.Queries), len(secondMan.Queries))
	}
	for i := range firstMan.Queries {
		a, b := firstMan.Queries[i], secondMan.Queries[i]
		if len(a.Params) != len(b.Params) {
			t.Errorf("%s: parameter count differs between runs: %d vs %d", a.ID, len(a.Params), len(b.Params))
			continue
		}
		for j := range a.Params {
			if a.Params[j].Name != b.Params[j].Name || a.Params[j].Value != b.Params[j].Value {
				t.Errorf("%s: parameter %d differs between runs: %+v vs %+v",
					a.ID, j, a.Params[j], b.Params[j])
			}
		}
	}
}

// TestSQLGenSpellsNoSQLTypeName is the ownership line, mirrored from the
// reporting composer (TestComposerSpellsNoSQLTypeName).
//
// The dialect's own words live in the target's storage vocabulary. What this
// file keeps is SQL's structure — SELECT / FROM / JOIN / GROUP BY / CASE WHEN
// are not any target's spelling of anything. A type name appearing here would
// mean one declaration now means two casts, which is exactly the drift
// a398a54 removed from this tree.
func TestSQLGenSpellsNoSQLTypeName(t *testing.T) {
	body, err := os.ReadFile("sqlgen.go")
	if err != nil {
		t.Fatalf("read sqlgen.go: %v", err)
	}
	for _, spelling := range []string{" AS CHAR", " AS TEXT", " AS VARCHAR", "CAST("} {
		if strings.Contains(string(body), spelling) {
			t.Errorf("sqlgen.go still spells the SQL type %q — that belongs to the target's storage vocabulary", spelling)
		}
	}
}

// TestBothDialectsComeFromTheTargetVocabulary is the positive half: the two
// statements must differ exactly where the target says they do, and nowhere
// else.
//
// A generator that hardcoded one dialect's spelling and emitted it twice would
// produce two files that agree — and a golden comparison of two agreeing files
// would pass forever while every MySQL deployment read the key as the wrong
// type.
func TestBothDialectsComeFromTheTargetVocabulary(t *testing.T) {
	files, _ := generateFor(t, artifactSpec, "finance")
	tg := artifactTarget(t)
	// The cast's two halves are what a reader can check in the emitted text:
	// the opening (which carries the type name) and the closing (which is the
	// NULL collapse). Asserting on the whole template would require knowing
	// the expression substituted into {expr}, which is the point of varying.
	// Each half is read from the arm of the dialect under test — the closing
	// half of the sqlite arm is itself dialect-specific, since it repeats the
	// type name.
	halves := func(spelling string) (string, string, error) {
		head, tail, found := strings.Cut(spelling, "{expr}")
		if !found {
			return "", "", errNoKeyCastExpr
		}
		tail, _, _ = strings.Cut(tail, "{expr}")
		return head, tail, nil
	}
	open := map[string]string{}
	close := map[string]string{}
	for _, d := range []string{analytics.DialectSQLite, analytics.DialectMySQL} {
		spelling := tg.Storage.KeyCast.SQLite
		if d == analytics.DialectMySQL {
			spelling = tg.Storage.KeyCast.MySQL
		}
		head, tail, err := halves(spelling)
		if err != nil {
			t.Fatalf("target %s: %v", tg.Name, err)
		}
		open[d], close[d] = head, tail
	}

	for _, f := range files {
		if !strings.Contains(f.SQL, "CAST(") {
			continue
		}
		if !strings.Contains(f.SQL, open[f.Dialect]) {
			t.Errorf("%s does not open its key cast the way target %s spells %s (%q)",
				f.FileName, tg.Name, f.Dialect, open[f.Dialect])
		}
		if other := otherDialect(f.Dialect); open[other] != open[f.Dialect] &&
			strings.Contains(f.SQL, open[other]) {
			t.Errorf("%s uses the %s cast opening inside a %s statement",
				f.FileName, other, f.Dialect)
		}
		if close[f.Dialect] != "" && !strings.Contains(f.SQL, close[f.Dialect]) {
			t.Errorf("%s does not NULL-collapse its key cast (%q); a NULL group would "+
				"surface as NULL instead of the deterministic empty key", f.FileName, close[f.Dialect])
		}
	}
}

var errNoKeyCastExpr = errKeyCastExpr("storage.key_cast declares no {expr} placeholder")

type errKeyCastExpr string

func (e errKeyCastExpr) Error() string { return string(e) }

func otherDialect(d string) string {
	if d == analytics.DialectMySQL {
		return analytics.DialectSQLite
	}
	return analytics.DialectMySQL
}

// TestEveryValueIsBoundNotInlined is the injection property.
//
// A declared enum value that reaches the SQL text verbatim is a hole: the
// moment a spec author writes a quote into `values`, the statement stops being
// a query. Binding every value is what makes that impossible, so the assertion
// is that no declared value appears in the text at all.
func TestEveryValueIsBoundNotInlined(t *testing.T) {
	files, man := generateFor(t, artifactSpec, "finance")
	for _, f := range files {
		for _, q := range man.Queries {
			for _, p := range q.Params {
				if p.Value == "" || !strings.HasPrefix(p.Kind, "text") {
					continue
				}
				if strings.Contains(f.SQL, "'"+p.Value+"'") {
					t.Errorf("%s inlines the value %q; it must be bound as :%s",
						f.FileName, p.Value, p.Name)
				}
			}
		}
	}
}

// TestGenerateRefusesAFailedCompile is the fail-closed seam at the artifact
// boundary.
//
// The authorization pass DROPS a refused field from the IR rather than
// blanking it, so generating from a failed compile would emit a statement with
// fewer columns and no error — one that answers a different question than the
// spec asked and looks entirely healthy. The refusal here is what stops that.
//
// The refusal is driven by an OBSERVED field: under Model O (D-25) only a
// projected field is authorized, so the trigger is a measure whose aggregate
// source is the sensitive Visit.remark (count_distinct is the reporting agg
// that reads a non-numeric field). A filter read no longer refuses, which is
// why the trigger moved off the predicate onto the output face.
func TestGenerateRefusesAFailedCompile(t *testing.T) {
	spec := `version: "0.1"
app: crm
queries:
  - id: leak
    entity: Visit
    measures:
      - {name: n, agg: count_distinct, field: remark}
`
	doc, diags := analytics.Decode([]byte(spec), "analysis.yaml")
	if len(diags) != 0 {
		t.Fatalf("decode: %v", diags)
	}
	snap := artifactSnapshot(t)
	res := analytics.Compile(doc, snap, "sales")
	if !res.Failed() {
		t.Fatal("a sensitive field used as an aggregate source must fail the compile")
	}
	// Pin the AUTHORIZATION refusal specifically, so this stays a test of the
	// authorization seam rather than of any other refusal that happens to fail
	// the compile.
	if r, ok := rejectionFor(res, "remark"); !ok || r.Reason != analytics.HiddenSensitive {
		t.Fatalf("want a sensitive refusal of Visit.remark; got rejected=%v", res.Rejected)
	}
	files, man, err := analytics.GenerateSQL(res, artifactTarget(t))
	if err == nil {
		t.Fatal("GenerateSQL succeeded on a failed compile — the artifact path is fail-open")
	}
	if files != nil || man != nil {
		t.Error("GenerateSQL returned artifacts alongside its error; a caller that ignores the " +
			"error would write them")
	}
	// The message must say WHY, because "generation failed" sends the reader
	// looking at the generator instead of at the authorization rule.
	if !strings.Contains(err.Error(), "refused field") {
		t.Errorf("error must name the authorization refusal, got: %v", err)
	}
}

// TestForbiddenFieldsNeverReachAnArtifact is the same property asserted from
// the other side: not "the generator refused" but "the text does not contain
// the field". It is the assertion that survives a future refactor which moves
// the refusal somewhere else.
func TestForbiddenFieldsNeverReachAnArtifact(t *testing.T) {
	for _, spec := range []string{
		// sensitive, via a measure's aggregate
		"      - {name: n, agg: count_distinct, field: remark}",
		// write_only, via a measure's aggregate
		// (a filter read is no longer a refusal under Model O / D-25, so this
		// case moved from a predicate onto the output face)
		"      - {name: n, agg: count_distinct, field: internal_token}",
		// write_only, via a dimension
		"    dimensions: [{field: internal_token}]",
	} {
		full := `version: "0.1"
app: crm
queries:
  - id: leak
    entity: Visit
    measures:
` + spec + "\n"
		doc, diags := analytics.Decode([]byte(full), "analysis.yaml")
		if len(diags) != 0 {
			t.Fatalf("decode: %v", diags)
		}
		snap := artifactSnapshot(t)
		res := analytics.Compile(doc, snap, "finance")
		if !res.Failed() {
			t.Errorf("spec %q must fail the compile", spec)
			continue
		}
		files, _, err := analytics.GenerateSQL(res, artifactTarget(t))
		if err == nil {
			t.Errorf("spec %q produced artifacts from a failed compile", spec)
			continue
		}
		for _, f := range files {
			for _, forbidden := range []string{"remark", "internal_token"} {
				if strings.Contains(f.SQL, forbidden) {
					t.Errorf("%s leaked the forbidden field %q", f.FileName, forbidden)
				}
			}
		}
	}
}

// TestZeroFillClosureTravelsWithTheManifest pins the third artifact
// requirement.
//
// A consumer that renders a chart needs to know which groups exist even when
// the query returned no row for them. Without the closure in the manifest, a
// gap in the result is indistinguishable from a group that never existed — and
// the difference is exactly the difference between "zero" and "no data".
func TestZeroFillClosureTravelsWithTheManifest(t *testing.T) {
	_, man := generateFor(t, artifactSpec, "finance")
	want := map[string][]string{
		// an enum key carries its declared value set
		"by_status": {"planned", "done", "lost"},
		// a boolean key carries its label pair, which BIR declares nowhere
		"by_priority": {"false", "true"},
	}
	// The third entry this map used to carry — "a via landing on an enum
	// carries the LANDED entity's value set" — has no query to run against
	// here any more: S7b refuses a resolvable via chain, so no artifact golden
	// describes one. The assertion did not move with it — a closure that only
	// the IR computes is still a closure an author's zero-fill contract can
	// name, and the refusal must not silently empty it — so it lives in
	// TestViaDimensionClosureSurvivesTheRefusal below, against the IR the
	// refused compile returns.
	for _, q := range man.Queries {
		keys, ok := want[q.ID]
		if !ok {
			continue
		}
		var got []string
		for _, c := range q.Columns {
			if c.Role == analytics.RoleDim {
				got = c.Keys
			}
		}
		if strings.Join(got, ",") != strings.Join(keys, ",") {
			t.Errorf("%s: zero-fill closure = %v, want %v", q.ID, got, keys)
		}
		// The query-level `rows` carries the same closure (label == key, the
		// consumer contract's skeleton). A closure that travelled on the column
		// but not in the query-level rows would leave the contract blind to it.
		var rowKeys []string
		for _, r := range q.Rows {
			if r.Label != r.Key {
				t.Errorf("%s: row label %q != key %q", q.ID, r.Label, r.Key)
			}
			rowKeys = append(rowKeys, r.Key)
		}
		if strings.Join(rowKeys, ",") != strings.Join(keys, ",") {
			t.Errorf("%s: rows skeleton = %v, want %v", q.ID, rowKeys, keys)
		}
		delete(want, q.ID)
	}
	for id := range want {
		t.Errorf("query %s vanished from the manifest; the closure assertion never ran", id)
	}
}

// TestWindowTravelsAsBoundParameters pins the window contract.
//
// The window's period and offset are NOT portable SQL — spelling "last month"
// inline would make the statement depend on the database's clock and timezone.
// So the statement carries two placeholders and the manifest carries the
// resolved bound of each edge, SEPARATELY: a `period: month, offset: -1`
// window is from = anchor month shifted -1 month, to = anchor month unshifted.
// If a future change moved the arithmetic into the text, this fails with the
// window's period visible in the statement, which is the bug. If it collapsed
// the two edges into one shared value, the from/to bounds would agree and the
// per-edge assertions below would catch it.
func TestWindowTravelsAsBoundParameters(t *testing.T) {
	files, man := generateFor(t, artifactSpec, "finance")
	sql := sqlFor(files, "by_status", analytics.DialectSQLite)
	for _, forbidden := range []string{"now", "start of month", "-1 month", "INTERVAL"} {
		if strings.Contains(sql, forbidden) {
			t.Errorf("statement spells window arithmetic (%q); it must stay two bound parameters", forbidden)
		}
	}
	want := map[string]analytics.Bound{
		"from": {Anchor: analytics.AnchorMonth, Months: -1},
		"to":   {Anchor: analytics.AnchorMonth},
	}
	seen := map[string]bool{}
	for _, q := range man.Queries {
		if q.ID != "by_status" {
			continue
		}
		for _, p := range q.Params {
			edge, ok := want[p.Name]
			if !ok {
				continue
			}
			seen[p.Name] = true
			if p.Kind != "date" || p.Layout != analytics.LayoutDate || p.Bound == nil {
				t.Errorf("parameter %s = %+v, want a date with layout %q and a bound", p.Name, p, analytics.LayoutDate)
				continue
			}
			if *p.Bound != edge {
				t.Errorf("parameter %s bound = %+v, want %+v", p.Name, *p.Bound, edge)
			}
		}
	}
	for _, name := range []string{"from", "to"} {
		if !seen[name] {
			t.Errorf("no :%s parameter recorded; the manifest does not describe how to bind the window", name)
		}
	}
}

// TestManifestMatchesTheConsumerContractShape pins the form the result contract
// (cmd/agui-emit) reads: the dialect-free `file`, the resolved `date_column`,
// a label and role on every column, a bucket on a bucketed dimension, and the
// array form of `order`.
//
// These are the shape facts a consumer keys off; a golden alone would not say
// WHICH field moved when one regressed, and a consumer-side change would not
// touch this repo's golden at all.
func TestManifestMatchesTheConsumerContractShape(t *testing.T) {
	_, man := generateFor(t, artifactSpec, "finance")
	wantOrder := map[string]analytics.OrderEntry{
		// key_asc → the first dimension's name, ascending.
		"by_priority": {Name: "is_priority"},
		// value_desc → the first measure's name, descending.
		"by_status": {Name: "all_rows", Desc: true},
	}
	for _, q := range man.Queries {
		// The expected path is spelled literally, NOT via ManifestFileName:
		// comparing against the function under test would make the assertion a
		// tautology that survives any mutation of that function.
		wantFile := "sql/" + q.ID + ".sql"
		if q.File != wantFile {
			t.Errorf("%s: file = %q, want %q", q.ID, q.File, wantFile)
		}
		if q.DateColumn == "" {
			t.Errorf("%s: date_column is empty; the window anchor must travel", q.ID)
		}
		for _, c := range q.Columns {
			if c.Label != c.Name {
				t.Errorf("%s: column %s label = %q, want the name", q.ID, c.Name, c.Label)
			}
			switch c.Role {
			case analytics.RoleDim, analytics.RoleMeasure:
			default:
				t.Errorf("%s: column %s role = %q, want %s|%s",
					q.ID, c.Name, c.Role, analytics.RoleDim, analytics.RoleMeasure)
			}
		}
		if want, ok := wantOrder[q.ID]; ok {
			if len(q.Order) != 1 || q.Order[0] != want {
				t.Errorf("%s: order = %+v, want [%+v]", q.ID, q.Order, want)
			}
		} else if len(q.Order) != 0 {
			t.Errorf("%s: order = %+v, want none", q.ID, q.Order)
		}
	}

	// The bucket dimension (by_month) carries its granularity, and a bucketed
	// dimension has no declared rows skeleton.
	for _, q := range man.Queries {
		if q.ID != "by_month" {
			continue
		}
		if len(q.Columns) == 0 || q.Columns[0].Bucket != "month" {
			t.Errorf("by_month: dimension bucket = %+v, want a month bucket",
				q.Columns)
		}
		if len(q.Rows) != 0 {
			t.Errorf("by_month: rows = %+v, want none (a bucket has no declared closure)", q.Rows)
		}
	}
}

// TestEveryQueryEmitsBothDialects guards the artifact set's shape: a consumer
// asking for one dialect must never get a missing file.
func TestEveryQueryEmitsBothDialects(t *testing.T) {
	files, man := generateFor(t, artifactSpec, "finance")
	byQuery := map[string]map[string]bool{}
	for _, f := range files {
		if byQuery[f.QueryID] == nil {
			byQuery[f.QueryID] = map[string]bool{}
		}
		byQuery[f.QueryID][f.Dialect] = true
	}
	for _, q := range man.Queries {
		got := byQuery[q.ID]
		for _, d := range analytics.Dialects {
			if !got[d] {
				t.Errorf("query %s has no %s statement", q.ID, d)
			}
			if q.Files[d] != analytics.SQLFileName(q.ID, d) {
				t.Errorf("query %s: manifest points %s at %q, want %q",
					q.ID, d, q.Files[d], analytics.SQLFileName(q.ID, d))
			}
		}
	}
}

// TestArtifactFileNameIsASubpathOfTheOutputRoot is a containment check.
//
// The file name is assembled from the query id, which is author-supplied. A
// query id containing a separator would otherwise let a spec write outside the
// output directory — the same class of hole as inlining a value. The assertion
// is on the GENERATOR's refusal, not on the helper's shape: a helper that
// refuses nothing and a caller that checks nothing produce the same bytes.
func TestArtifactFileNameIsASubpathOfTheOutputRoot(t *testing.T) {
	for _, id := range []string{"../../etc/passwd", `..\windows`, "a/b", "", ".."} {
		doc, diags := analytics.Decode([]byte(`version: "0.1"
app: crm
queries:
  - id: "`+id+`"
    entity: Visit
    measures: [{name: n, agg: count}]
`), "analysis.yaml")
		if len(diags) != 0 {
			// The pattern layer's identifier rule refused it first, which is
			// the defence in front of this one. Still a refusal.
			continue
		}
		snap := artifactSnapshot(t)
		res := analytics.Compile(doc, snap, "finance")
		if res.Failed() {
			continue
		}
		files, _, err := analytics.GenerateSQL(res, artifactTarget(t))
		if err == nil {
			t.Errorf("query id %q produced artifact(s) %v; an id carrying a path separator "+
				"must be refused, not written", id, namesOf(files))
			continue
		}
		if files != nil {
			t.Errorf("query id %q returned artifacts alongside its error: %v", id, namesOf(files))
		}
	}
}

func namesOf(files []analytics.SQLFile) []string {
	out := make([]string, 0, len(files))
	for _, f := range files {
		out = append(out, f.FileName)
	}
	return out
}

// TestStatementCarriesTheGeneratedFileBanner keeps the artifact self-describing.
//
// A generated file that looks hand-written is one somebody will hand-edit, and
// the next compile will overwrite the edit silently.
func TestStatementCarriesTheGeneratedFileBanner(t *testing.T) {
	files, _ := generateFor(t, artifactSpec, "finance")
	for _, f := range files {
		first, _, _ := strings.Cut(f.SQL, "\n")
		if !strings.HasPrefix(first, "-- id: "+f.QueryID) {
			t.Errorf("%s first line is %q, want the generated-file banner naming the query", f.FileName, first)
		}
		if !strings.Contains(first, "do not edit") {
			t.Errorf("%s banner does not say the file is generated: %q", f.FileName, first)
		}
		if !strings.HasSuffix(f.SQL, ";\n") {
			t.Errorf("%s does not end with a terminated statement", f.FileName)
		}
	}
}

// TestUnloweredShapesAreRefusedNotSilentlyDropped pins the pending set.
//
// Each of these declarations is LEGAL — the validator accepts it — so a
// generator that quietly omitted the shape would emit a statement answering a
// different question than the spec asked. Refusing is the only safe answer
// until the shape is lowered.
//
// Two shapes have LEFT this set as their lowerings landed. The per-reference
// average sat here until T-F2 lowered it (TestPerReferenceAverageIsLowered
// ThroughTheVocabulary below). The compare baseline twin sat here until T-F7
// lowered it (TestCompareBaselineIsLoweredThroughTheWholeQueryForm below): the
// twin is no longer refused — compile.Compile derives it as a sibling query and
// the generator renders both from resolved IR — so its entry was REMOVED here
// rather than relaxed. It is kept out of this test because a case whose
// expectation is "refused" would be asserting the opposite of the lowered
// behaviour; it moved to a test that pins the twin's actual bytes.
//
// What remains is the per measure that CANNOT be lowered — one declared beside
// a sibling measure. That shape is legal (the validator rules on per's
// dimensions and agg, not on the sibling count), and lowering only the per
// measure would drop the sibling from a statement the manifest still describes,
// so it must be refused rather than lowered.
func TestUnloweredShapesAreRefusedNotSilentlyDropped(t *testing.T) {
	cases := []struct {
		name string
		spec string
		// code is the REGISTERED diagnostic code the refusal must carry. The
		// assertion moved here from a message substring (it used to be the
		// "cannot share" fragment): a caller can only assert on what is
		// structured, and a bare error left the refusal unassertable. want is
		// kept alongside it, because the code names WHICH shape was refused
		// while the message says WHY — a code alone sends the reader to the
		// table. Asserting both is strictly stronger than the old substring.
		code string
		want string
		// location is the spec path the diagnostic must point at, in the
		// validator's own grammar (queries[<id>].measures[<name>].<leaf>). It is
		// asserted EXACTLY, not merely non-empty, so a refusal that named the
		// wrong measure — or that only echoed the leaf — would go red: a
		// locatable refusal is the point, and "some location" is not locatable.
		location string
	}{
		{"per beside another measure", `version: "0.1"
app: crm
queries:
  - id: per_plus_count
    entity: Visit
    window: {period: month}
    measures:
      - {name: c, agg: count}
      - {name: n, agg: avg, field: amount, per: customer}
`, "PRES-064", "cannot share", "queries[per_plus_count].measures[n].per"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc, diags := analytics.Decode([]byte(tc.spec), "analysis.yaml")
			if len(diags) != 0 {
				t.Fatalf("decode: %v", diags)
			}
			snap := artifactSnapshot(t)
			res := analytics.Compile(doc, snap, "finance")
			if res.Failed() {
				// A validator refusal is also an acceptable refusal, but then
				// this case is not testing the generator. Say which.
				t.Skipf("validator refused the declaration first (%v); the generator's "+
					"refusal is not what this case exercises", res.Diagnostics)
			}
			if _, _, err := analytics.GenerateSQL(res, artifactTarget(t)); err == nil {
				t.Fatalf("GenerateSQL accepted %s; an unlowered shape must be refused, "+
					"not silently dropped from the statement", tc.name)
			} else {
				// The structured half: the refusal must carry the registered
				// code, so a caller can switch on it instead of matching
				// prose. This is what a bare error could not provide. It must
				// ALSO point at the offending measure's spec path, so the
				// author is sent to the spot to fix — a code alone is
				// assertable but not locatable.
				if !refusalCarriesCode(err, tc.code, tc.location) {
					t.Errorf("refusal for %s must carry the registered code %s at location %q "+
						"(an empty location is unlocatable), got: %v", tc.name, tc.code, tc.location, err)
				}
				// The prose half is kept: the code says which shape, the
				// message says why.
				if !strings.Contains(err.Error(), tc.want) {
					t.Errorf("refusal must name the unlowered shape (%q), got: %v", tc.want, err)
				}
			}
		})
	}
}

// refusalCarriesCode reports whether err carries a STRUCTURED diagnostic with
// code AND location — the assertable-and-locatable form, extracted via
// diagnostic.FromError rather than by matching the code against the error's
// prose. A test that grepped the message for "PRES-064" would pass on an error
// that merely mentioned the number in an unrelated sentence; this does not.
//
// The location half is asserted EXACTLY (equal to location, and location
// non-empty) rather than merely "non-empty": an assertion that accepted any
// path would stay green while the diagnostic pointed at the wrong measure, and
// an empty location expectation is rejected outright so a case that forgot its
// path fails loudly instead of passing vacuously.
func refusalCarriesCode(err error, code, location string) bool {
	if location == "" {
		return false
	}
	for _, d := range diagnostic.FromError(err) {
		if d.Code == code && d.Location == location {
			return true
		}
	}
	return false
}

// perSpec is a per-reference average: no dimensions (PRES-064 forbids a
// grouping key beside `per`), a declared window so the statement's WHERE is
// non-trivial, and a declared limit — the shape sc-mini's own per-avg
// exemplars use (examples/agent-analytics/analysis.yaml:132-148).
const perSpec = `version: "0.1"
app: crm
queries:
  - id: per_avg
    entity: Visit
    date_field: visited_on
    window: {period: month}
    measures:
      - {name: n, agg: avg, field: amount, per: customer}
    limit: 1
`

// TestPerReferenceAverageIsLoweredThroughTheVocabulary pins the per-reference
// average's lowering byte for byte.
//
// It REPLACED a pending-set entry (per used to be refused outright). The
// assertion is verbatim on purpose: the two-level shape IS the semantics — an
// inner mean per distinct reference value and an outer mean of those means —
// and a generator that dropped the inner GROUP BY would emit a single-level
// (row-weighted) average that compiles, runs, and returns a different number
// for a spec it accepted. That is the defect a fragment assertion cannot
// catch, so the whole statement is compared.
//
// Both dialects are asserted equal because the per-avg spelling carries no
// engine-specific word — exactly as the median's whole-query form does not.
//
// Two further properties are asserted, each tying the gate to a specific
// defect a verbatim comparison alone states only implicitly:
//   - the inner GROUP BY key is the RESOLVED physical column (customer_id, a
//     reference's foreign key), not the spec's logical field name (`customer`);
//   - a measure scope filter folds into the INNER aggregate as a CASE guard
//     (scoping the mean), never into WHERE (which would scope which groups
//     exist). The WHERE staying window-only is what proves it did not.
func TestPerReferenceAverageIsLoweredThroughTheVocabulary(t *testing.T) {
	files, _ := generateFor(t, perSpec, "finance")

	want := "-- id: per_avg  (generated — do not edit)\n" +
		"SELECT _q._v AS n\n" +
		"FROM (\n" +
		"SELECT COALESCE(AVG(per_avg), 0) AS _v FROM (SELECT AVG(visits.amount) AS per_avg " +
		"FROM visits WHERE visits.visited_on >= :from AND visits.visited_on < :to AND :scc_auth_0 " +
		"GROUP BY visits.customer_id) AS _per\n" +
		") AS _q\n" +
		"LIMIT 1;\n"
	for _, dialect := range analytics.Dialects {
		got := sqlFor(files, "per_avg", dialect)
		if got == "" {
			t.Errorf("no %s statement was emitted for the per-avg query", dialect)
			continue
		}
		if got != want {
			t.Errorf("%s statement differs from the pinned per-avg lowering:\n--- want ---\n%s\n--- got ---\n%s",
				dialect, want, got)
		}
	}

	// The physical column, not the logical field name: grouping by `customer`
	// would name a column no schema declares.
	sql := sqlFor(files, "per_avg", analytics.DialectSQLite)
	if strings.Contains(sql, "GROUP BY visits.customer)") {
		t.Errorf("per-avg groups by the LOGICAL field name (no such column on the real schema):\n%s", sql)
	}

	filtered := strings.Replace(perSpec,
		"{name: n, agg: avg, field: amount, per: customer}",
		"{name: n, agg: avg, field: amount, per: customer, filter: [{field: status, op: equals, values: [done]}]}", 1)
	if filtered == perSpec {
		t.Fatal("filter mutation did not apply: anchor not found in perSpec")
	}
	ffiles, _ := generateFor(t, filtered, "finance")
	fsql := sqlFor(ffiles, "per_avg", analytics.DialectSQLite)
	if !strings.Contains(fsql, "SELECT AVG(CASE WHEN (visits.status = :p0) THEN visits.amount END) AS per_avg") {
		t.Errorf("a filtered per-avg must fold the measure filter into the INNER aggregate:\n%s", fsql)
	}
	if !strings.Contains(fsql, "WHERE visits.visited_on >= :from AND visits.visited_on < :to AND :scc_auth_0 GROUP BY") {
		t.Errorf("the measure filter must not become a WHERE term; it scopes the mean, not which groups exist:\n%s", fsql)
	}
}

// compareSpec exercises every compare shift branch AND the "add, do not
// overwrite" rule from D-26 ②.
//
// `recent` already sits on `offset: -1`, so its baseline twin must land one
// period FURTHER back (−2). A twin that overwrote the offset with the step
// alone would land on −1 and render the MAIN window again under the twin's
// name — the silent wrong-answer a gate that only checked "a twin exists" would
// pass. The two year_ago queries pin the month (−12) and year (−1) arms.
const compareSpec = `version: "0.1"
app: crm
queries:
  - id: recent
    entity: Visit
    date_field: visited_on
    window: {period: month, offset: -1}
    measures: [{name: n, agg: count}]
    compare: {kind: previous}
  - id: last_year_month
    entity: Visit
    date_field: visited_on
    window: {period: month}
    measures: [{name: n, agg: count}]
    compare: {kind: year_ago}
  - id: last_year
    entity: Visit
    date_field: visited_on
    window: {period: year}
    measures: [{name: n, agg: count}]
    compare: {kind: year_ago}
`

// TestCompareBaselineIsLoweredThroughTheWholeQueryForm pins the compare twin.
//
// It REPLACED the pending-set entry that used to sit in
// TestUnloweredShapesAreRefusedNotSilentlyDropped: before T-F7 a compare
// declaration was refused at generation time. Now it is lowered — compile.Compile
// emits a sibling baseline query — so the assertion is the opposite: the twin
// exists, its window is the main window shifted, and the two manifest keys name
// the pair.
//
// The shift is asserted at the IR layer (the twin's Window.Offset) because that
// is where D-26 ② puts it — the twin carries a pre-shifted WindowIR and the
// existing windowBounds/shiftBound facility rides it into the bound parameters.
// The parameters are then also asserted, because THAT is the artifact a golden
// compares: the SQL text binds :from/:to, so a twin whose window never moved
// would be byte-identical to its main query and the golden could not tell them
// apart. A shift visible only in the IR would be a shift no artifact proves.
func TestCompareBaselineIsLoweredThroughTheWholeQueryForm(t *testing.T) {
	files, man := generateFor(t, compareSpec, "finance")

	doc, diags := analytics.Decode([]byte(compareSpec), "analysis.yaml")
	if len(diags) != 0 {
		t.Fatalf("spec did not decode: %v", diags)
	}
	res := analytics.Compile(doc, artifactSnapshot(t), "finance")
	if res.Failed() {
		t.Fatalf("compile failed: %v / %v", res.Diagnostics, res.Rejected)
	}
	irByID := map[string]analytics.QueryIR{}
	for _, q := range res.IR.Queries {
		irByID[q.ID] = q
	}

	// (main id, twin id, expected twin window offset, expected from-edge bound).
	// The offset is the main query's own offset PLUS the branch step, which is
	// what makes the `recent` row discriminate "add" from "overwrite":
	// −1 + (−1) = −2, whereas an overwrite would be −1. The bound is stated
	// separately because the two period units are not interchangeable — a month
	// window's offset counts months, a year window's counts years — so a single
	// scalar would silently fold a −1 year and a −1 month together.
	for _, tc := range []struct {
		main, twin         string
		wantOffset         int
		wantMonths, wantYr int
	}{
		{"recent", "recent_prev", -2, -2, 0},
		{"last_year_month", "last_year_month_prev", -12, -12, 0},
		{"last_year", "last_year_prev", -1, 0, -1},
	} {
		main, ok := irByID[tc.main]
		if !ok {
			t.Fatalf("main query %q missing from the IR", tc.main)
		}
		// The main query KEEPS its compare request (the IR records what the
		// author asked for) — the twin is the materialization, not a move.
		if main.Compare == nil {
			t.Errorf("%s: main query lost its compare request", tc.main)
		}
		if main.Generated || main.CompareOf != "" {
			t.Errorf("%s: the main query must not be marked derived (generated=%v compare_of=%q)",
				tc.main, main.Generated, main.CompareOf)
		}
		if main.Window == nil {
			t.Fatalf("%s: main query has no window", tc.main)
		}

		twin, ok := irByID[tc.twin]
		if !ok {
			t.Fatalf("baseline twin %q was not derived", tc.twin)
		}
		if twin.Compare != nil {
			t.Errorf("%s: a baseline twin must not carry a compare of its own", tc.twin)
		}
		if !twin.Generated || twin.CompareOf != tc.main {
			t.Errorf("%s: twin must be marked generated with compare_of=%q, got generated=%v compare_of=%q",
				tc.twin, tc.main, twin.Generated, twin.CompareOf)
		}
		if twin.Window == nil {
			t.Fatalf("%s: twin has no window", tc.twin)
		}
		if twin.Window.Offset != tc.wantOffset {
			t.Errorf("%s: twin window offset = %d, want %d (main %d + step)",
				tc.twin, twin.Window.Offset, tc.wantOffset, main.Window.Offset)
		}
		// The twin must not itself declare a compare, which is what would put a
		// `_prev_prev` in the IR.
		if _, recursive := irByID[tc.twin+"_prev"]; recursive {
			t.Errorf("%s_prev exists: a twin recursed into a baseline of itself", tc.twin)
		}

		// The manifest pairs the two, and the twin's bound PARAMETER carries the
		// shift into the artifact a golden compares.
		mq := manifestQuery(t, man, tc.twin)
		if !mq.Generated || mq.CompareOf != tc.main {
			t.Errorf("%s: manifest entry must carry generated/compare_of=%q, got %v/%q",
				tc.twin, tc.main, mq.Generated, mq.CompareOf)
		}
		if mm := manifestQuery(t, man, tc.main); mm.Generated || mm.CompareOf != "" {
			t.Errorf("%s: main manifest entry must not be marked derived, got %v/%q",
				tc.main, mm.Generated, mm.CompareOf)
		}
		fm, fy := fromBoundOffset(t, mq)
		if fm != tc.wantMonths || fy != tc.wantYr {
			t.Errorf("%s: bound from-edge = {months:%d years:%d}, want {months:%d years:%d} — "+
				"the shift must reach the artifact, not stop at the IR",
				tc.twin, fm, fy, tc.wantMonths, tc.wantYr)
		}

		for _, dialect := range analytics.Dialects {
			sql := sqlFor(files, tc.twin, dialect)
			if sql == "" {
				t.Errorf("no %s statement was emitted for the twin %s", dialect, tc.twin)
				continue
			}
			banner, _, _ := strings.Cut(sql, "\n")
			if !strings.HasPrefix(banner, "-- id: "+tc.twin+" ") {
				t.Errorf("%s/%s banner does not name the twin: %q", tc.twin, dialect, banner)
			}
		}
	}

	// E2 at the unit layer: lowering must not touch the MAIN query's bytes.
	// Generating the same spec with every compare removed must yield the SAME
	// statement for each main query — the twin is purely additive.
	noCompare := strings.NewReplacer(
		"    compare: {kind: previous}\n", "",
		"    compare: {kind: year_ago}\n", "",
	).Replace(compareSpec)
	bareFiles, _ := generateFor(t, noCompare, "finance")
	for _, id := range []string{"recent", "last_year_month", "last_year"} {
		for _, dialect := range analytics.Dialects {
			got := sqlFor(files, id, dialect)
			want := sqlFor(bareFiles, id, dialect)
			if got == "" || want == "" {
				t.Fatalf("%s/%s: missing statement (with=%t without=%t)", id, dialect, got != "", want != "")
			}
			if got != want {
				t.Errorf("%s/%s changed when compare was added; the main query must be untouched:\n--- with ---\n%s\n--- without ---\n%s",
					id, dialect, got, want)
			}
		}
	}
}

// manifestQuery finds one query's manifest entry by id.
func manifestQuery(t *testing.T, man *analytics.SQLManifest, id string) analytics.SQLQuery {
	t.Helper()
	for _, q := range man.Queries {
		if q.ID == id {
			return q
		}
	}
	t.Fatalf("no manifest entry for query %q", id)
	return analytics.SQLQuery{}
}

// fromBoundOffset reads a query's window shift off its bound `from` parameter:
// the opening edge's months/years offset. It is how the shift is observable in
// analytics.json — the SQL text binds :from/:to, so the parameter is the only
// artifact that carries the number.
func fromBoundOffset(t *testing.T, q analytics.SQLQuery) (months, years int) {
	t.Helper()
	for _, p := range q.Params {
		if p.Name != "from" {
			continue
		}
		if p.Bound == nil {
			t.Fatalf("%s: from parameter carries no bound", q.ID)
		}
		return p.Bound.Months, p.Bound.Years
	}
	t.Fatalf("%s: no from parameter", q.ID)
	return 0, 0
}

// linkSpec is a require carrying a row-relative day-span link: Deal (the query
// entity, anchored on closed_on) with a correlated Visit (the require entity,
// anchored on visited_on) of the same customer, constrained to the 30 days
// before the deal closed. It is the "row-relative link" shape that used to sit
// in the pending set above; it moved here once the lowering existed.
const linkSpec = `version: "0.1"
app: crm
queries:
  - id: linked
    entity: Deal
    date_field: closed_on
    requires:
      - entity: Visit
        correlate: customer
        date_field: visited_on
        link: {kind: within_days_before_close, days: 30}
    measures: [{name: n, agg: count}]
`

// TestRowRelativeLinkIsLoweredThroughTheVocabulary pins the link lowering.
//
// The day-span arithmetic is spelled by the TARGET, never by this package:
// each dialect's arm is the only place its date function appears. The assertion
// is byte-for-byte because the half-open interval is a semantic, not a style
// choice — the upper edge must be exclusive (`<`, not `<=`) or a span of 30
// days would admit a 31st day.
func TestRowRelativeLinkIsLoweredThroughTheVocabulary(t *testing.T) {
	files, _ := generateFor(t, linkSpec, "finance")
	byDialect := map[string]string{}
	for _, f := range files {
		byDialect[f.Dialect] = f.SQL
	}
	want := map[string]string{
		"sqlite": "WHERE EXISTS (SELECT 1 FROM visits AS reqvisit WHERE " +
			"date(reqvisit.visited_on) <= date(deals.closed_on) AND " +
			"date(deals.closed_on) < date(reqvisit.visited_on, '+30 days') AND " +
			"reqvisit.customer_id = deals.customer_id AND :scc_auth_0) AND :scc_auth_1",
		"mysql": "WHERE EXISTS (SELECT 1 FROM visits AS reqvisit WHERE " +
			"DATE(reqvisit.visited_on) <= DATE(deals.closed_on) AND " +
			"DATE(deals.closed_on) < DATE_ADD(DATE(reqvisit.visited_on), INTERVAL 30 DAY) AND " +
			"reqvisit.customer_id = deals.customer_id AND :scc_auth_0) AND :scc_auth_1",
	}
	for dialect, fragment := range want {
		sql, ok := byDialect[dialect]
		if !ok {
			t.Errorf("no %s statement was emitted for the link query", dialect)
			continue
		}
		if !strings.Contains(sql, fragment) {
			t.Errorf("%s statement does not carry the vocabulary's link predicate:\nwant fragment: %s\ngot:\n%s",
				dialect, fragment, sql)
		}
	}
}

// TestLinkVocabularyFailsOnAnUndeclaredKindOrArm is the other half of the
// ownership line: a kind or dialect arm the target does not declare is a build
// failure, never a silent fallback to the other dialect's spelling.
func TestLinkVocabularyFailsOnAnUndeclaredKindOrArm(t *testing.T) {
	tg := artifactTarget(t)
	if _, err := tg.LinkExpr("no_such_kind", "sqlite"); err == nil {
		t.Error("LinkExpr resolved an undeclared kind; a missing vocabulary entry must fail the build")
	} else if !strings.Contains(err.Error(), "storage.link") {
		t.Errorf("the failure did not name storage.link: %v", err)
	}
	if _, err := tg.LinkExpr(analytics.LinkWithinDaysBeforeClose, "postgres"); err == nil {
		t.Error("LinkExpr resolved an unknown dialect; it must be outside the known set")
	}
}

// durationSpec is the CROSS-ENTITY duration shape: Deal (the query entity,
// anchored on closed_on) with a span from Visit's earliest visited_on over the
// shared `customer` reference. The from entity is NOT the query entity, so the
// INNER JOIN can drop a deal whose customer has no visit — the shape that pins
// the join KIND, not merely that a statement was emitted.
const durationSpec = `version: "0.1"
app: crm
queries:
  - id: decision_days
    entity: Deal
    date_field: closed_on
    window: {period: month}
    measures:
      - name: decision_days
        agg: avg
        duration:
          from: {entity: Visit, correlate: customer, date_field: visited_on, pick: min, window: all}
          to_field: closed_on
    limit: 1
`

// durationMedianSpec is the same span with the other admitted agg (median),
// which lowers through the whole-query form rather than the composed SELECT.
const durationMedianSpec = `version: "0.1"
app: crm
queries:
  - id: decision_days_median
    entity: Deal
    date_field: closed_on
    window: {period: month}
    measures:
      - name: decision_days
        agg: median
        duration:
          from: {entity: Visit, correlate: customer, date_field: visited_on, pick: min, window: all}
          to_field: closed_on
    limit: 1
`

// TestDurationIsLoweredThroughTheVocabulary pins the duration lowering.
//
// It is byte-for-byte because the join KIND is a semantic, not a style choice:
// the subquery groups the correlated entity by the shared reference and takes
// MIN(date), the outer join is an INNER one (a query row with no correlated row
// is DROPPED, not kept as a NULL span), and the span is the target's day-diff
// arithmetic. Both dialects are asserted so the per-dialect day arithmetic
// (julianday vs DATEDIFF) is pinned, and the ON clause is asserted to join the
// two foreign keys by their RESOLVED physical column (customer_id), never the
// spec's logical name (`customer`).
func TestDurationIsLoweredThroughTheVocabulary(t *testing.T) {
	files, _ := generateFor(t, durationSpec, "finance")

	want := map[string]string{
		"sqlite": "-- id: decision_days  (generated — do not edit)\n" +
			"SELECT\n" +
			"       COALESCE(AVG(CAST((julianday(deals.closed_on) - julianday(dur0.first_on)) AS INTEGER)), 0) AS decision_days\n" +
			"FROM deals\n" +
			"INNER JOIN (\n" +
			"  SELECT customer_id, MIN(visited_on) AS first_on\n" +
			"  FROM visits\n" +
			"  GROUP BY customer_id\n" +
			") AS dur0 ON dur0.customer_id = deals.customer_id\n" +
			"WHERE deals.closed_on >= :from AND deals.closed_on < :to AND :scc_auth_0\n" +
			"LIMIT 1;\n",
		"mysql": "-- id: decision_days  (generated — do not edit)\n" +
			"SELECT\n" +
			"       COALESCE(AVG(DATEDIFF(deals.closed_on, dur0.first_on)), 0) AS decision_days\n" +
			"FROM deals\n" +
			"INNER JOIN (\n" +
			"  SELECT customer_id, MIN(visited_on) AS first_on\n" +
			"  FROM visits\n" +
			"  GROUP BY customer_id\n" +
			") AS dur0 ON dur0.customer_id = deals.customer_id\n" +
			"WHERE deals.closed_on >= :from AND deals.closed_on < :to AND :scc_auth_0\n" +
			"LIMIT 1;\n",
	}
	for dialect, expected := range want {
		got := sqlFor(files, "decision_days", dialect)
		if got == "" {
			t.Errorf("no %s statement was emitted for the duration query", dialect)
			continue
		}
		if got != expected {
			t.Errorf("%s statement differs from the pinned duration lowering:\n--- want ---\n%s\n--- got ---\n%s",
				dialect, expected, got)
		}
	}
}

// TestDurationJoinIsInnerAndSpansTheCorrelatedMinDate makes the semantic core
// explicit and independent of the exact byte spelling: the join must be INNER
// (never LEFT, which would keep unmatched query rows as a NULL span), it must
// take the MIN of the correlated date, and the ON must be the shared resolved
// foreign key.
func TestDurationJoinIsInnerAndSpansTheCorrelatedMinDate(t *testing.T) {
	files, _ := generateFor(t, durationSpec, "finance")
	for _, dialect := range analytics.Dialects {
		sql := sqlFor(files, "decision_days", dialect)
		for _, want := range []string{
			"INNER JOIN (",
			"SELECT customer_id, MIN(visited_on) AS first_on",
			"FROM visits",
			"GROUP BY customer_id",
			") AS dur0 ON dur0.customer_id = deals.customer_id",
		} {
			if !strings.Contains(sql, want) {
				t.Errorf("%s: duration statement is missing %q:\n%s", dialect, want, sql)
			}
		}
		if strings.Contains(sql, "LEFT JOIN") {
			t.Errorf("%s: duration must use an INNER JOIN, not a LEFT JOIN — a LEFT join would keep "+
				"an unmatched query row as a NULL span:\n%s", dialect, sql)
		}
		// The ON clause joins the RESOLVED foreign key, never the logical name.
		if strings.Contains(sql, "dur0.customer =") || strings.Contains(sql, "= deals.customer\n") {
			t.Errorf("%s: the ON clause names the LOGICAL field (no such column on the real schema):\n%s", dialect, sql)
		}
	}
}

// TestDurationMedianIsLoweredThroughTheWholeQueryForm pins the median arm: a
// median duration owns its statement (the diff is ranked, not averaged), so it
// is wrapped under the target's whole-query form exactly as a scalar median is.
func TestDurationMedianIsLoweredThroughTheWholeQueryForm(t *testing.T) {
	files, _ := generateFor(t, durationMedianSpec, "finance")
	for _, dialect := range analytics.Dialects {
		sql := sqlFor(files, "decision_days_median", dialect)
		if sql == "" {
			t.Errorf("no %s statement was emitted for the median duration query", dialect)
			continue
		}
		for _, want := range []string{
			"SELECT _q._v AS decision_days",
			"INNER JOIN (",
			"SELECT customer_id, MIN(visited_on) AS first_on",
		} {
			if !strings.Contains(sql, want) {
				t.Errorf("%s: median duration statement is missing %q:\n%s", dialect, want, sql)
			}
		}
	}
}

// TestDurationBesideASiblingFailsClosed mirrors the per-reference rule: the
// validator does not bound how many measures a query declares, so a duration
// beside a sibling is legal but is refused here rather than lowered while
// silently dropping the sibling.
func TestDurationBesideASiblingFailsClosed(t *testing.T) {
	const spec = `version: "0.1"
app: crm
queries:
  - id: decision_days
    entity: Deal
    date_field: closed_on
    window: {period: month}
    measures:
      - {name: sibling, agg: count}
      - name: decision_days
        agg: avg
        duration:
          from: {entity: Visit, correlate: customer, date_field: visited_on, pick: min, window: all}
          to_field: closed_on
`
	doc, diags := analytics.Decode([]byte(spec), "analysis.yaml")
	if len(diags) != 0 {
		t.Fatalf("spec did not decode: %v", diags)
	}
	res := analytics.Compile(doc, artifactSnapshot(t), "finance")
	if res.Failed() {
		t.Fatalf("compile failed: %v / %v", res.Diagnostics, res.Rejected)
	}
	_, _, err := analytics.GenerateSQL(res, artifactTarget(t))
	if err == nil {
		t.Fatal("a duration measure beside a sibling lowered without error; it must fail closed " +
			"rather than emit a statement that drops the sibling")
	}
	// The refusal must be assertable AND locatable: it carries the registered
	// code for the duration shape AND points at the offending measure's spec
	// path. This used to be a bare error, which a caller could not switch on —
	// the §60.4-4 gap this test now pins shut; the location half shuts the
	// sibling gap that a code alone left open (a code with an empty location
	// says what went wrong but not where).
	if !refusalCarriesCode(err, "PRES-066", "queries[decision_days].measures[decision_days].duration") {
		t.Errorf("the duration-sibling refusal must carry the registered code PRES-066 at "+
			"location %q (a bare error is unassertable, an empty location is unlocatable), got: %v",
			"queries[decision_days].measures[decision_days].duration", err)
	}
}

// TestDateDiffDaysVocabularyFailsOnAnUnknownDialect is the ownership half: a
// dialect the target does not spell is a build failure, never a silent fallback
// to the other arm (which would measure a different span).
func TestDateDiffDaysVocabularyFailsOnAnUnknownDialect(t *testing.T) {
	tg := artifactTarget(t)
	if _, err := tg.DateDiffDaysExpr("postgres"); err == nil {
		t.Error("DateDiffDaysExpr resolved an unknown dialect; it must be outside the known set")
	}
}

// referenceMeasureSpec exercises a measure over a REFERENCE field for each agg
// the field type admits, plus one non-reference control and one guarded
// (filtered) reference measure.
//
// `customer` is a reference to Customer, so its storage column is the foreign
// key (naming.FKName: Customer → customer_id), NOT the logical name `customer`.
// `amount` is an integer and stores itself — the control that must NOT be
// renamed.
const referenceMeasureSpec = `version: "0.1"
app: crm
queries:
  - id: distinct_customers
    entity: Visit
    measures: [{name: customers, agg: count_distinct, field: customer}]
  - id: min_customer
    entity: Visit
    measures: [{name: lo, agg: min, field: customer}]
  - id: max_customer
    entity: Visit
    measures: [{name: hi, agg: max, field: customer}]
  - id: guarded_distinct
    entity: Visit
    measures:
      - {name: customers_done, agg: count_distinct, field: customer, filter: [{field: status, op: equals, values: [done]}]}
  - id: sum_amount
    entity: Visit
    measures: [{name: total, agg: sum, field: amount}]
`

// TestReferenceMeasureAggregatesThePhysicalForeignKeyColumn pins the column a
// measure actually aggregates.
//
// The spec's `field:` is a LOGICAL field name; the storage column is not it.
// A reference field stores its target's foreign key, so a measure that keeps
// the logical name renders `COUNT(DISTINCT visits.customer)` — a statement
// that compiles, renders, passes every shape check, and then dies on the real
// schema with `no such column: visits.customer`. Nothing in the pre-r26 gate
// read the column, so the defect sat in a committed golden.
//
// Both directions are asserted: the reference measure resolves to the foreign
// key, and a non-reference measure is NOT renamed. The manifest's audit field
// keeps the logical name — the two facts are different and both are wanted.
func TestReferenceMeasureAggregatesThePhysicalForeignKeyColumn(t *testing.T) {
	doc, diags := analytics.Decode([]byte(referenceMeasureSpec), "analysis.yaml")
	if len(diags) != 0 {
		t.Fatalf("spec did not decode: %v", diags)
	}
	snap := artifactSnapshot(t)
	res := analytics.Compile(doc, snap, "finance")
	if res.Failed() {
		t.Fatalf("compile failed: %v / %v", res.Diagnostics, res.Rejected)
	}
	files, _, err := analytics.GenerateSQL(res, artifactTarget(t))
	if err != nil {
		t.Fatalf("generate sql: %v", err)
	}

	cases := []struct {
		query, fragment string
	}{
		// count_distinct admits a reference (the batch's defect).
		{"distinct_customers", "COUNT(DISTINCT visits.customer_id)"},
		// min/max carry no type gate, so a reference is admissible here too.
		{"min_customer", "COALESCE(MIN(visits.customer_id), 0)"},
		{"max_customer", "COALESCE(MAX(visits.customer_id), 0)"},
		// the guarded arm: the CASE-with-THEN expression must also carry the
		// physical column, or a filtered reference measure regresses alone.
		{"guarded_distinct", "THEN visits.customer_id END"},
		// the control: a self-named field must not be renamed to `amount_id`.
		{"sum_amount", "COALESCE(SUM(visits.amount), 0)"},
	}
	for _, tc := range cases {
		for _, dialect := range analytics.Dialects {
			sql := sqlFor(files, tc.query, dialect)
			if sql == "" {
				t.Errorf("%s.%s: no statement emitted", tc.query, dialect)
				continue
			}
			if !strings.Contains(sql, tc.fragment) {
				t.Errorf("%s.%s does not aggregate the physical column:\n  want fragment: %s\n  got:\n%s",
					tc.query, dialect, tc.fragment, sql)
			}
		}
	}

	// The exact text this batch replaced. Asserting its absence ties the gate
	// to the defect rather than only to the fixed shape: a renderer switched
	// back to the logical name reproduces it verbatim.
	if sql := sqlFor(files, "distinct_customers", analytics.DialectSQLite); strings.Contains(sql, "COUNT(DISTINCT visits.customer)") {
		t.Errorf("distinct_customers still aggregates the LOGICAL field name "+
			"(no such column on the real schema):\n%s", sql)
	}

	// The IR keeps BOTH facts: Field is the declared logical name (the
	// manifest's audit trail), Column is the resolved physical column.
	byID := map[string]analytics.MeasureIR{}
	for _, q := range res.IR.Queries {
		if len(q.Measure) == 1 {
			byID[q.ID] = q.Measure[0]
		}
	}
	for id, want := range map[string]struct{ field, column string }{
		"distinct_customers": {"customer", "customer_id"},
		"min_customer":       {"customer", "customer_id"},
		"max_customer":       {"customer", "customer_id"},
		"sum_amount":         {"amount", "amount"},
	} {
		got, ok := byID[id]
		if !ok {
			t.Errorf("%s: no measure in the IR", id)
			continue
		}
		if got.Column != want.column {
			t.Errorf("%s: MeasureIR.Column = %q, want %q", id, got.Column, want.column)
		}
		if got.Field != want.field {
			t.Errorf("%s: MeasureIR.Field = %q, want the declared logical name %q",
				id, got.Field, want.field)
		}
	}
}
