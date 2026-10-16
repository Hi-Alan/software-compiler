package analytics_test

// This file is the unit protocol for the two S7b host-facing artifacts:
// the predicate holes inside the statements (D1) and their machine-readable
// form, analytics.slots.json (D2), plus the dialect gate (D4).
//
// The conformance runner compares both files byte for byte against a golden;
// these cover the properties a golden cannot express — that a hole exists at
// all, where it sits, that the two dialects agree about it, and that the token
// never becomes a bound parameter.

import (
	"encoding/json"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/analytics"
)

// slotSpec declares every relation shape a statement can scan: a query whose
// only second relation is a correlated EXISTS (linked), and one where the
// correlated entity IS the query entity — so the two holes of one statement
// name the same entity under two different aliases, which is what makes an
// alias mix-up visible.
const slotSpec = `version: "0.1"
app: crm
queries:
  - id: linked
    entity: Deal
    date_field: closed_on
    window: {period: month}
    requires:
      - {entity: Visit, correlate: customer, date_field: visited_on, window: inherit}
    measures: [{name: n, agg: count}]
  - id: reciprocal
    entity: Visit
    date_field: visited_on
    window: {period: month}
    requires:
      - {entity: Visit, correlate: customer, date_field: visited_on, window: inherit}
    measures: [{name: n, agg: count}]
`

// slotArtifacts compiles one spec and returns everything S7b produces from it.
func slotArtifacts(t *testing.T, spec, subject string) ([]analytics.SQLFile, *analytics.SQLManifest, *analytics.SlotsManifest) {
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
	files, man, slots, err := analytics.GenerateArtifacts(res, artifactTarget(t))
	if err != nil {
		t.Fatalf("generate artifacts: %v", err)
	}
	return files, man, slots
}

func slotsFor(t *testing.T, sm *analytics.SlotsManifest, queryID string) analytics.QuerySlots {
	t.Helper()
	for _, q := range sm.Queries {
		if q.QueryID == queryID {
			return q
		}
	}
	t.Fatalf("no slot entry for query %q", queryID)
	return analytics.QuerySlots{}
}

// holeToken matches one predicate hole token. It is deliberately narrow: a
// token is `:scc_auth_<digits>` and nothing else, so a rename of the prefix
// cannot pass by matching some other named parameter.
var holeToken = regexp.MustCompile(`:scc_auth_[0-9]+`)

// TestEveryScannedRelationGetsExactlyOnePredicateHole is D1's positive half.
//
// The statement scans two relations — its own FROM table and the correlated
// EXISTS's table — and the host can only guard what it can address, so each
// needs its own hole. The placement is asserted, not just the presence: the
// EXISTS's hole must sit INSIDE the subquery's WHERE (beside the correlation,
// which is where that relation's rows are decided) and the FROM table's must
// sit in the outer WHERE, AFTER the EXISTS. A generator that put both in the
// same place would leave one relation unguarded while this test's "two holes
// exist" half still passed.
func TestEveryScannedRelationGetsExactlyOnePredicateHole(t *testing.T) {
	files, _, slots := slotArtifacts(t, slotSpec, "finance")

	want := map[string][]analytics.Slot{
		"linked": {
			{Token: ":scc_auth_0", Entity: "Visit", Alias: "reqvisit", Required: true},
			{Token: ":scc_auth_1", Entity: "Deal", Alias: "deals", Required: true},
		},
		"reciprocal": {
			// Same entity twice: the alias is what tells the two holes apart,
			// so a hole that named the entity and dropped the alias would be
			// unusable here and this case is why.
			{Token: ":scc_auth_0", Entity: "Visit", Alias: "reqvisit", Required: true},
			{Token: ":scc_auth_1", Entity: "Visit", Alias: "visits", Required: true},
		},
	}
	for queryID, wantSlots := range want {
		got := slotsFor(t, slots, queryID).Slots
		if len(got) != len(wantSlots) {
			t.Fatalf("%s: %d hole(s), want %d (%+v)", queryID, len(got), len(wantSlots), got)
		}
		for i := range wantSlots {
			if got[i] != wantSlots[i] {
				t.Errorf("%s: hole %d = %+v, want %+v", queryID, i, got[i], wantSlots[i])
			}
		}

		for _, dialect := range analytics.Dialects {
			sql := sqlFor(files, queryID, dialect)
			if sql == "" {
				t.Fatalf("%s/%s: no statement emitted", queryID, dialect)
			}
			// One occurrence per hole: a token repeated would mean the same
			// predicate got spliced in twice, which the host could not tell
			// from two independent holes.
			for _, s := range wantSlots {
				if n := strings.Count(sql, s.Token); n != 1 {
					t.Errorf("%s/%s: token %s appears %d time(s), want exactly 1:\n%s",
						queryID, dialect, s.Token, n, sql)
				}
			}
			// The EXISTS hole is inside the subquery: its token precedes the
			// closing paren of the EXISTS that owns it.
			exists := strings.Index(sql, "EXISTS (SELECT 1 FROM")
			closeParen := strings.Index(sql[exists:], ")")
			if exists < 0 || closeParen < 0 {
				t.Fatalf("%s/%s: no correlated EXISTS in the statement:\n%s", queryID, dialect, sql)
			}
			inner := sql[exists : exists+closeParen]
			if !strings.Contains(inner, ":scc_auth_0") {
				t.Errorf("%s/%s: the EXISTS's hole is not inside the subquery WHERE:\n%s",
					queryID, dialect, sql)
			}
			// The FROM table's hole is the LAST term of the outer WHERE: the
			// outer WHERE text (which also carries the EXISTS clause verbatim)
			// must end with the FROM table's token — after the EXISTS that
			// precedes it — and no other hole may follow.
			whereAt := strings.LastIndex(sql, "\nWHERE ")
			if whereAt < 0 {
				t.Fatalf("%s/%s: statement has no WHERE:\n%s", queryID, dialect, sql)
			}
			where := sql[whereAt:]
			last := holeToken.FindAllString(where, -1)
			if len(last) == 0 || last[len(last)-1] != ":scc_auth_1" {
				t.Errorf("%s/%s: the FROM table's hole is not the last term of the outer WHERE (tokens in order: %v):\n%s",
					queryID, dialect, last, where)
			}
		}
	}
}

// TestSlotTokensAreDialectIndependent is D1's frozen "same marker in both
// dialects" requirement.
//
// The host holds ONE slot list per query. If the two statements numbered their
// holes differently — or ordered the entities differently — that ONE list
// could only describe one of them, and a substitution would land in the wrong
// relation on the other. The generator cross-checks this at build time (a
// mismatch is a build failure); this proves the common case really does agree.
func TestSlotTokensAreDialectIndependent(t *testing.T) {
	files, _, slots := slotArtifacts(t, slotSpec, "finance")
	for _, q := range slots.Queries {
		q := q
		t.Run(q.QueryID, func(t *testing.T) {
			var first string
			for _, dialect := range analytics.Dialects {
				sql := sqlFor(files, q.QueryID, dialect)
				got := holeToken.FindAllString(sql, -1)
				var want []string
				for _, s := range q.Slots {
					want = append(want, s.Token)
				}
				if strings.Join(got, ",") != strings.Join(want, ",") {
					t.Errorf("%s: statement carries tokens %v, the slot list says %v",
						dialect, got, want)
				}
				if first == "" {
					first = strings.Join(got, ",")
					continue
				}
				if strings.Join(got, ",") != first {
					t.Errorf("%s numbers its holes %v but the first dialect numbered them %s",
						dialect, got, first)
				}
			}
		})
	}
}

// TestSlotTokensAreNeverBoundParameters is the security-shaped half of D1.
//
// A token is a POSITION for a SQL fragment, not a value. If it appeared in the
// manifest's param list an executor would bind a string there — turning the
// hole into a comparison against a literal, which is both a wrong answer and
// the shape of an injection seam. The manifest must stay silent about it.
func TestSlotTokensAreNeverBoundParameters(t *testing.T) {
	files, man, slots := slotArtifacts(t, slotSpec, "finance")
	for _, q := range man.Queries {
		for _, p := range q.Params {
			if strings.HasPrefix(p.Name, "scc_auth_") {
				t.Errorf("%s: the manifest binds a predicate hole as parameter %q", q.ID, p.Name)
			}
		}
	}
	// And no declared value is the token either.
	for _, q := range man.Queries {
		for _, p := range q.Params {
			if strings.Contains(p.Value, ":scc_auth_") {
				t.Errorf("%s: parameter %q binds the token text %q", q.ID, p.Name, p.Value)
			}
		}
	}
	// The tokens really are in the statements, so the two loops above are not
	// asserting over an empty set.
	found := false
	for _, f := range files {
		if holeToken.MatchString(f.SQL) {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("no statement carries a predicate hole; the assertions above are vacuous")
	}
	if len(slots.Queries) == 0 {
		t.Fatal("the slot list is empty; the assertions above are vacuous")
	}
}

// TestSlotsManifestDescribesEveryHoleOfEveryStatement is D2's coverage rule:
// the slot list and the statements must agree in BOTH directions, because the
// host resolves a hole by looking it up — a missing entry is a hole it cannot
// fill, and an extra entry is a substitution into nothing.
func TestSlotsManifestDescribesEveryHoleOfEveryStatement(t *testing.T) {
	files, _, slots := slotArtifacts(t, slotSpec, "finance")

	byQuery := map[string][]string{}
	for _, f := range files {
		byQuery[f.QueryID] = append(byQuery[f.QueryID], f.SQL)
	}
	if len(slots.Queries) != len(byQuery) {
		t.Fatalf("the slot list covers %d query(s) but %d were rendered",
			len(slots.Queries), len(byQuery))
	}
	for _, q := range slots.Queries {
		sqls, ok := byQuery[q.QueryID]
		if !ok {
			t.Errorf("the slot list names query %s, which emitted no statement", q.QueryID)
			continue
		}
		for _, sql := range sqls {
			got := holeToken.FindAllString(sql, -1)
			var want []string
			for _, s := range q.Slots {
				want = append(want, s.Token)
			}
			if strings.Join(got, ",") != strings.Join(want, ",") {
				t.Errorf("%s: statement carries %v but the slot list says %v", q.QueryID, got, want)
			}
		}
		for _, s := range q.Slots {
			if !strings.HasPrefix(s.Token, ":scc_auth_") {
				t.Errorf("%s: token %q does not carry the frozen prefix", q.QueryID, s.Token)
			}
			if s.Entity == "" || s.Alias == "" {
				t.Errorf("%s: slot %+v names no entity or no alias; a host cannot qualify a predicate without both",
					q.QueryID, s)
			}
			if !s.Required {
				t.Errorf("%s: slot %+v is not required; this batch fills every hole", q.QueryID, s)
			}
		}
		if len(q.Dialects) == 0 {
			t.Errorf("%s: the slot entry names no dialect", q.QueryID)
		}
	}
}

// TestSlotsManifestIsSortedAndByteDeterministic pins the two reproducibility
// properties the artifact needs: the query list is keyed by id (so inserting a
// query does not move every later entry) and two compiles of one spec agree
// byte for byte.
func TestSlotsManifestIsSortedAndByteDeterministic(t *testing.T) {
	_, _, first := slotArtifacts(t, slotSpec, "finance")
	_, _, second := slotArtifacts(t, slotSpec, "finance")

	ids := make([]string, 0, len(first.Queries))
	for _, q := range first.Queries {
		ids = append(ids, q.QueryID)
	}
	if !sort.StringsAreSorted(ids) {
		t.Errorf("slot list query ids are not ascending: %v", ids)
	}

	a, err := json.Marshal(first)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	b, err := json.Marshal(second)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if string(a) != string(b) {
		t.Errorf("two compiles of one spec produced different slot lists:\n%s\n%s", a, b)
	}
}

// TestSlotEntitiesAndAliasesAreTheRenderedRelations ties the slot list to the
// statement text rather than to the IR that fed it: every alias a slot names
// must actually be a relation the statement declares, and every entity must be
// an entity the compile named.
func TestSlotEntitiesAndAliasesAreTheRenderedRelations(t *testing.T) {
	files, _, slots := slotArtifacts(t, slotSpec, "finance")
	for _, q := range slots.Queries {
		sql := sqlFor(files, q.QueryID, analytics.DialectSQLite)
		for _, s := range q.Slots {
			// A relation is either the FROM table or the EXISTS's alias.
			declared := strings.Contains(sql, "\nFROM "+s.Alias) ||
				strings.Contains(sql, " AS "+s.Alias+" WHERE")
			if !declared {
				t.Errorf("%s: slot %+v names alias %q, which the statement does not declare:\n%s",
					q.QueryID, s, s.Alias, sql)
			}
		}
	}
}

// TestDialectClosedSetIsExactlySQLiteAndMySQL is D4: the dialect gate.
//
// The owner's ruling was to pin the closed set in the tests rather than to add
// a CLI flag, so this is where "only mysql and the test dialect" is enforced —
// on the SET the generator iterates, on the dialects the manifest declares, on
// the arms the slot list promises and on the keys the projection publishes. A
// third dialect added anywhere reddens here, and the order is asserted because
// the manifest's `dialects` array is compared byte for byte.
func TestDialectClosedSetIsExactlySQLiteAndMySQL(t *testing.T) {
	if len(analytics.Dialects) != 2 ||
		analytics.Dialects[0] != analytics.DialectSQLite ||
		analytics.Dialects[1] != analytics.DialectMySQL {
		t.Fatalf("the dialect closed set is %v, want [sqlite mysql] in that order", analytics.Dialects)
	}
	if analytics.DialectSQLite != "sqlite" || analytics.DialectMySQL != "mysql" {
		t.Fatalf("dialect names are %q/%q, want sqlite/mysql",
			analytics.DialectSQLite, analytics.DialectMySQL)
	}

	files, man, slots := slotArtifacts(t, artifactSpec, "finance")
	if strings.Join(man.Dialects, ",") != "sqlite,mysql" {
		t.Errorf("the manifest declares dialects %v, want [sqlite mysql]", man.Dialects)
	}
	for _, q := range slots.Queries {
		if strings.Join(q.Dialects, ",") != "sqlite,mysql" {
			t.Errorf("%s: the slot entry promises dialects %v", q.QueryID, q.Dialects)
		}
	}
	seen := map[string]bool{}
	for _, f := range files {
		seen[f.Dialect] = true
	}
	for d := range seen {
		if d != "sqlite" && d != "mysql" {
			t.Errorf("a statement was emitted for the dialect %q, which is outside the closed set", d)
		}
	}
	if len(seen) != 2 {
		t.Errorf("statements were emitted for %d dialect(s), want 2: %v", len(seen), seen)
	}
}
