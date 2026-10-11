package analytics_test

import (
	"os"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/analytics"
	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/capir"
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

// artifactSpec exercises every grouping mode, both aggregate forms, a scope
// filter, a correlated require, and every order key.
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
  - id: by_level
    entity: Visit
    dimensions: [{via: [customer], field: level}]
    measures: [{name: n, agg: count}]
    order: key_desc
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
	tg, err := render2.LoadTarget("../../templates/laravel.v2")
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
func TestGenerateRefusesAFailedCompile(t *testing.T) {
	spec := `version: "0.1"
app: crm
queries:
  - id: leak
    entity: Visit
    measures:
      - {name: n, agg: count, filter: [{field: remark, op: one_of, values: [secret]}]}
`
	doc, diags := analytics.Decode([]byte(spec), "analysis.yaml")
	if len(diags) != 0 {
		t.Fatalf("decode: %v", diags)
	}
	snap := artifactSnapshot(t)
	res := analytics.Compile(doc, snap, "sales")
	if !res.Failed() {
		t.Fatal("sensitive field in a filter must fail the compile")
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
		// sensitive, via a filter
		"      - {name: n, agg: count, filter: [{field: remark, op: is_not_empty}]}",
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
		// a via landing on an enum carries the LANDED entity's value set
		"by_level": {"normal", "vip"},
	}
	for _, q := range man.Queries {
		keys, ok := want[q.ID]
		if !ok {
			continue
		}
		var got []string
		for _, c := range q.Columns {
			if c.Role == "dimension" {
				got = c.Keys
			}
		}
		if strings.Join(got, ",") != strings.Join(keys, ",") {
			t.Errorf("%s: zero-fill closure = %v, want %v", q.ID, got, keys)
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
// semantics. If a future change moved the arithmetic into the text, this fails
// with the window's period visible in the statement, which is the bug.
func TestWindowTravelsAsBoundParameters(t *testing.T) {
	files, man := generateFor(t, artifactSpec, "finance")
	sql := sqlFor(files, "by_status", analytics.DialectSQLite)
	for _, forbidden := range []string{"now", "start of month", "-1 month", "INTERVAL"} {
		if strings.Contains(sql, forbidden) {
			t.Errorf("statement spells window arithmetic (%q); it must stay two bound parameters", forbidden)
		}
	}
	var found bool
	for _, q := range man.Queries {
		if q.ID != "by_status" {
			continue
		}
		for _, p := range q.Params {
			if p.Name != "from" && p.Name != "to" {
				continue
			}
			found = true
			if p.Kind != "date" || p.Window == nil {
				t.Errorf("parameter %s = %+v, want a date carrying its window", p.Name, p)
				continue
			}
			if p.Window.Period != "month" || p.Window.Offset != -1 {
				t.Errorf("parameter %s carries window %+v, want period=month offset=-1", p.Name, p.Window)
			}
		}
	}
	if !found {
		t.Error("no :from / :to parameters recorded; the manifest does not describe how to bind the window")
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
func TestUnloweredShapesAreRefusedNotSilentlyDropped(t *testing.T) {
	cases := []struct {
		name string
		spec string
		want string
	}{
		{"per-reference average", `version: "0.1"
app: crm
queries:
  - id: per_avg
    entity: Visit
    measures:
      - {name: n, agg: avg, field: amount, per: customer}
`, "per"},
		{"compare baseline", `version: "0.1"
app: crm
queries:
  - id: cmp
    entity: Visit
    window: {period: month}
    measures: [{name: n, agg: count}]
    compare: {kind: previous}
`, "compare"},
		{"row-relative link", `version: "0.1"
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
`, "link"},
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
			} else if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("refusal must name the unlowered shape (%q), got: %v", tc.want, err)
			}
		})
	}
}
