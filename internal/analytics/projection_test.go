package analytics_test

// This file is the unit protocol for the host-only projection (S7b, D5):
// analytics.projection.json.
//
// Two properties carry the artifact. The first is that everything a RUNTIME
// needs and an AUTHOR must not see — physical table names, physical columns,
// the engine's own spellings — is in it. The second is that none of that
// reached catalog.json to get there: the split is asserted from both sides,
// because a leak is invisible from the file that has the facts.

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/analytics"
)

// projectionFixtures compiles one spec and returns the projection plus the
// catalog it was projected alongside.
func projectionFixtures(t *testing.T, spec, subject string) (*analytics.Projection, *analytics.Catalog, *analytics.CompileResult, *analytics.Snapshot) {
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
	// The catalog is projected with no capability document: the projection
	// reads only its field table and its closed sets, and neither comes from
	// the reporting declarations.
	cat := analytics.BuildCatalog(snap, nil, subject)
	p, err := analytics.BuildProjection(snap, cat, res, artifactTarget(t))
	if err != nil {
		t.Fatalf("build projection: %v", err)
	}
	return p, cat, res, snap
}

// TestProjectionNamesThePhysicalTableAndColumnOfEveryReferencedField is D5's
// positive half: the runtime can resolve a logical field to the column the
// engine actually stores it in.
//
// The reference case is the one that matters. `customer` is a logical field
// whose storage column is the foreign key `customer_id`; a projection that
// echoed the logical name would give a host a predicate over a column no
// schema declares — the same defect the measure lowering already had to fix.
func TestProjectionNamesThePhysicalTableAndColumnOfEveryReferencedField(t *testing.T) {
	p, _, _, _ := projectionFixtures(t, artifactSpec, "finance")

	byEntity := map[string]analytics.ProjectionTable{}
	for _, tbl := range p.Tables {
		byEntity[tbl.Entity] = tbl
	}

	visit, ok := byEntity["Visit"]
	if !ok {
		t.Fatalf("Visit is missing from the projection's table list: %+v", p.Tables)
	}
	if visit.Table != "visits" {
		t.Errorf("Visit's physical table = %q, want %q", visit.Table, "visits")
	}
	col := map[string]string{}
	for _, c := range visit.Columns {
		col[c.Field] = c.Column
	}
	for field, want := range map[string]string{
		// a reference stores its target's foreign key, not its own name
		"customer": "customer_id",
		// a scalar field stores itself
		"amount":      "amount",
		"status":      "status",
		"is_priority": "is_priority",
		// the managed anchor every statement's window constrains, even when
		// the spec named no date_field (queries `stats` and `no_deal`)
		"created_at": "created_at",
		// a declared temporal anchor
		"visited_on": "visited_on",
	} {
		if col[field] != want {
			t.Errorf("Visit.%s maps to column %q, want %q (all Visit columns: %+v)",
				field, col[field], want, visit.Columns)
		}
	}

	// A correlated EXISTS scans its own relation, so its entity is in the
	// table list too — with the column its own predicate anchors on.
	deal, ok := byEntity["Deal"]
	if !ok {
		t.Fatalf("Deal is missing from the projection's table list: %+v", p.Tables)
	}
	if deal.Table != "deals" {
		t.Errorf("Deal's physical table = %q, want %q", deal.Table, "deals")
	}
	foundClosed := false
	for _, c := range deal.Columns {
		if c.Field == "closed_on" && c.Column == "closed_on" {
			foundClosed = true
		}
	}
	if !foundClosed {
		t.Errorf("Deal.closed_on is missing from the projection: %+v", deal.Columns)
	}
}

// TestProjectionQueriesNameEveryTableTheirStatementScans ties the per-query
// scan set to the statement: the host cannot guard a relation it was not told
// about, and it must not be told about one the statement never reads.
func TestProjectionQueriesNameEveryTableTheirStatementScans(t *testing.T) {
	p, _, _, _ := projectionFixtures(t, artifactSpec, "finance")
	byID := map[string][]string{}
	for _, q := range p.Queries {
		byID[q.QueryID] = q.Tables
	}
	for id, want := range map[string]string{
		// a plain grouped query scans only its own table
		"by_status": "visits",
		// a correlated require adds the require entity's table
		"no_deal": "deals,visits",
	} {
		got := strings.Join(byID[id], ",")
		if got != want {
			t.Errorf("%s scans %q, want %q", id, got, want)
		}
	}
	if len(p.Queries) == 0 {
		t.Fatal("the projection declares no queries; the assertions above are vacuous")
	}
}

// TestProjectionDialectVocabularyComesFromTheTarget pins the source of the
// spelling: every value must equal what the SAME target answers when asked
// directly, for every dialect in the closed set. A projection that hardcoded
// one engine's word would disagree with the statements rendered from the same
// target — which is exactly the drift the dialect ownership line forbids.
func TestProjectionDialectVocabularyComesFromTheTarget(t *testing.T) {
	p, _, _, _ := projectionFixtures(t, artifactSpec, "finance")
	tg := artifactTarget(t)

	if len(p.DialectVocabulary) != len(analytics.Dialects) {
		t.Fatalf("the projection publishes %d dialect arm(s), want %d",
			len(p.DialectVocabulary), len(analytics.Dialects))
	}
	for _, dialect := range analytics.Dialects {
		arm, ok := p.DialectVocabulary[dialect]
		if !ok {
			t.Fatalf("the projection has no %s arm", dialect)
		}
		cast, err := tg.KeyCastExpr(dialect)
		if err != nil {
			t.Fatalf("%s: target key cast: %v", dialect, err)
		}
		if arm.KeyCast != cast {
			t.Errorf("%s: key_cast = %q, want the target's %q", dialect, arm.KeyCast, cast)
		}
		diff, err := tg.DateDiffDaysExpr(dialect)
		if err != nil {
			t.Fatalf("%s: target date diff: %v", dialect, err)
		}
		if arm.DateDiffDays != diff {
			t.Errorf("%s: date_diff_days = %q, want the target's %q", dialect, arm.DateDiffDays, diff)
		}
		for bucket, want := range arm.Buckets {
			got, err := tg.BucketExpr(bucket, dialect)
			if err != nil {
				t.Fatalf("%s/%s: target bucket: %v", dialect, bucket, err)
			}
			if got != want {
				t.Errorf("%s/%s: bucket = %q, want the target's %q", dialect, bucket, got, want)
			}
		}
		for kind, want := range arm.Link {
			got, err := tg.LinkExpr(kind, dialect)
			if err != nil {
				t.Fatalf("%s/%s: target link: %v", dialect, kind, err)
			}
			if got != want {
				t.Errorf("%s/%s: link = %q, want the target's %q", dialect, kind, got, want)
			}
		}
		// The aggregate closed set is covered, and each entry carries at
		// least one usable spelling (median has only the whole-query form).
		for _, agg := range p.ClosedSets.Aggregates {
			entry, ok := arm.Aggregates[agg]
			if !ok {
				t.Errorf("%s: no spelling for the declared aggregate %q", dialect, agg)
				continue
			}
			if entry.Expr == "" && entry.Query == "" {
				t.Errorf("%s: aggregate %q carries no spelling at all", dialect, agg)
			}
		}
	}
	if len(p.DialectVocabulary[analytics.DialectMySQL].Buckets) == 0 {
		t.Error("the mysql arm carries no bucket spellings; the projection is not a vocabulary")
	}
}

// TestProjectionClosedSetsAreTheCatalogVocabulary pins the single source:
// the projection's closed sets must be the catalog's, value for value. A
// second copy would let the authoring surface and the runtime disagree about
// which declarations exist.
func TestProjectionClosedSetsAreTheCatalogVocabulary(t *testing.T) {
	p, cat, _, _ := projectionFixtures(t, artifactSpec, "finance")
	pairs := []struct {
		name      string
		got, want []string
	}{
		{"aggregates", p.ClosedSets.Aggregates, cat.SpecVocabulary.Agg},
		{"buckets", p.ClosedSets.Buckets, cat.SpecVocabulary.Bucket},
		{"periods", p.ClosedSets.Periods, cat.SpecVocabulary.Period},
		{"anchors", p.ClosedSets.Anchors, cat.SpecVocabulary.SystemDateFields},
	}
	for _, tc := range pairs {
		if strings.Join(tc.got, ",") != strings.Join(tc.want, ",") {
			t.Errorf("closed_sets.%s = %v, want the catalog's %v", tc.name, tc.got, tc.want)
		}
		if len(tc.got) == 0 {
			t.Errorf("closed_sets.%s is empty; the projection would publish no vocabulary", tc.name)
		}
	}
}

// TestProjectionFieldAuthorizationIsTheCatalogsVerdict is the authorization
// half: the host must be given the SAME verdict the catalog states, and it
// must be a verdict — a forbidden field is absent, not blanked.
func TestProjectionFieldAuthorizationIsTheCatalogsVerdict(t *testing.T) {
	p, cat, _, _ := projectionFixtures(t, artifactSpec, "finance")
	if len(p.FieldAuthorization) != len(cat.Fields) {
		t.Fatalf("the projection lists %d authorized field(s), the catalog lists %d",
			len(p.FieldAuthorization), len(cat.Fields))
	}
	for i := range cat.Fields {
		want := cat.Fields[i]
		got := p.FieldAuthorization[i]
		if got.Entity != want.Entity || got.Field != want.Field || got.Type != want.Type || got.Basis != want.Basis {
			t.Errorf("field %d = %+v, want %+v", i, got, want)
		}
	}
	for _, f := range p.FieldAuthorization {
		if f.Field == "remark" || f.Field == "internal_token" {
			t.Errorf("the projection publishes the forbidden field %s.%s", f.Entity, f.Field)
		}
	}
	for _, f := range p.FieldAuthorization {
		if f.Basis == "" {
			t.Errorf("%s.%s carries no authorization basis", f.Entity, f.Field)
		}
	}
}

// TestPhysicalNamesLiveInTheProjectionAndNotInTheCatalog is the leak rule
// asserted from both sides at once.
//
// The catalog is handed to an agent authoring analysis.yaml, so a physical
// table or column name in it is a leak of the app's storage layout. The
// projection is handed to the runtime, which needs exactly those names. One
// assertion alone proves nothing — the catalog could name nothing because the
// projection named nothing either — so both halves run over the same compile.
func TestPhysicalNamesLiveInTheProjectionAndNotInTheCatalog(t *testing.T) {
	p, cat, _, _ := projectionFixtures(t, artifactSpec, "finance")

	catBody, err := json.Marshal(cat)
	if err != nil {
		t.Fatalf("marshal catalog: %v", err)
	}
	projBody, err := json.Marshal(p)
	if err != nil {
		t.Fatalf("marshal projection: %v", err)
	}
	physical := []string{"visits", "deals", "customers", "customer_id"}
	for _, name := range physical {
		if strings.Contains(string(catBody), `"`+name+`"`) {
			t.Errorf("catalog.json names the physical identifier %q; a catalog is an authoring surface and must not carry storage layout",
				name)
		}
	}
	for _, name := range []string{"visits", "deals", "customer_id"} {
		if !strings.Contains(string(projBody), `"`+name+`"`) {
			t.Errorf("the projection does not name %q; the host cannot guard a relation it cannot address", name)
		}
	}
}

// TestProjectionIsByteDeterministic keeps the artifact diffable: it is
// compared byte for byte as a golden, so a map iteration leaking into an order
// would show up as a diff on a machine that changed nothing.
func TestProjectionIsByteDeterministic(t *testing.T) {
	first, _, _, _ := projectionFixtures(t, artifactSpec, "finance")
	second, _, _, _ := projectionFixtures(t, artifactSpec, "finance")
	a, err := json.Marshal(first)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	b, err := json.Marshal(second)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if string(a) != string(b) {
		t.Errorf("two projections of one compile differ:\n%s\n%s", a, b)
	}
}

// TestProjectionRefusesAnIncompleteVocabulary is the fail-closed seam: a
// dialect arm the target does not declare must fail the build, because a
// projection with an empty spelling would hand the host an empty string to
// substitute into a statement — a silently broken predicate rather than a
// build error.
func TestProjectionRefusesAnIncompleteVocabulary(t *testing.T) {
	doc, diags := analytics.Decode([]byte(artifactSpec), "analysis.yaml")
	if len(diags) != 0 {
		t.Fatalf("spec did not decode: %v", diags)
	}
	snap := artifactSnapshot(t)
	res := analytics.Compile(doc, snap, "finance")
	cat := analytics.BuildCatalog(snap, nil, "finance")

	for _, broken := range analytics.Dialects {
		if _, err := analytics.BuildProjection(snap, cat, res, brokenVocab{
			SQLVocabulary: artifactTarget(t), dialect: broken,
		}); err == nil {
			t.Errorf("BuildProjection accepted a target with no %s key cast", broken)
		}
	}
}

// TestProjectionRefusesAMissingInput keeps the harness honest at its own
// entry: a projection needs the IR, the catalog and the vocabulary, and any
// one of them being absent is an error rather than an empty document.
func TestProjectionRefusesAMissingInput(t *testing.T) {
	doc, diags := analytics.Decode([]byte(artifactSpec), "analysis.yaml")
	if len(diags) != 0 {
		t.Fatalf("spec did not decode: %v", diags)
	}
	snap := artifactSnapshot(t)
	res := analytics.Compile(doc, snap, "finance")
	cat := analytics.BuildCatalog(snap, nil, "finance")
	tg := artifactTarget(t)

	if _, err := analytics.BuildProjection(snap, cat, nil, tg); err == nil {
		t.Error("BuildProjection accepted a nil compile result")
	}
	if _, err := analytics.BuildProjection(snap, nil, res, tg); err == nil {
		t.Error("BuildProjection accepted a nil catalog")
	}
	if _, err := analytics.BuildProjection(snap, cat, res, nil); err == nil {
		t.Error("BuildProjection accepted a nil vocabulary")
	}
}

// brokenVocab is artifactTarget with one dialect's key cast removed, so the
// "a missing vocabulary entry fails the build" rule can be exercised without a
// second target on disk.
type brokenVocab struct {
	analytics.SQLVocabulary
	dialect string
}

func (b brokenVocab) KeyCastExpr(dialect string) (string, error) {
	if dialect == b.dialect {
		return "", fmt.Errorf("storage.key_cast declares no %s arm", dialect)
	}
	return b.SQLVocabulary.KeyCastExpr(dialect)
}
