package analytics_test

import (
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/analytics"
	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/capir"
)

// window_paramlayout_test.go pins the layout/kind a window parameter is bound
// in being taken from the ANCHOR COLUMN's BIR temporal type — not from a
// literal "date" spelled at the lowering site.
//
// paramLayout's own doc (window.go:126-133) says it is handed a BIR temporal
// type and only `datetime` widens the date layout. Until this batch the single
// caller passed the literal "date", so the datetime arm was unreachable. These
// tests make the two arms reachable and observable through the produced
// manifest, which is the artifact the executor reads.

// layoutSnapshot carries one `date` anchor and one `datetime` anchor on the
// same entity (so one spec exercises both), plus a reference pair for the
// require arm. No entity declares created_at, so the system-anchor path is
// reached the way a real anonymous window reaches it.
func layoutSnapshot(t *testing.T) *analytics.Snapshot {
	t.Helper()
	biz := &bir.Document{
		Version: "0.5",
		App:     bir.App{Name: "crm", Title: "CRM"},
		Entities: []bir.Entity{
			{Name: "Calendar", Label: "日历", Fields: []bir.Field{
				{Name: "name", Type: "string"},
			}},
			{Name: "Session", Label: "场次", Fields: []bir.Field{
				{Name: "calendar", Type: "reference", Target: "Calendar"},
				{Name: "duration", Type: "integer"},
			}},
			{Name: "Event", Label: "事件", Fields: []bir.Field{
				{Name: "calendar", Type: "reference", Target: "Calendar"},
				{Name: "happened_on", Type: "date"},
				{Name: "stamped_at", Type: "datetime"},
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
		Version: "0.5",
		App:     capir.AppMeta{Name: "crm", Title: "CRM"},
		InputContract: &capir.InputContract{Entities: []capir.EntityInput{
			in("Calendar", biz.Entities[0].Fields),
			in("Session", biz.Entities[1].Fields),
			in("Event", biz.Entities[2].Fields),
		}},
	}
	return analytics.NewSnapshot(biz, capDoc)
}

// layoutSpec declares three query windows over the two anchor types plus a
// system anchor, and one require with an independent window on the datetime
// anchor (the second windowPredicates call site). The require carries no query
// window, so its :from/:to are the only ones on that query and the assertion
// is unambiguous.
const layoutSpec = `version: "0.1"
app: crm
queries:
  - id: q_date
    entity: Event
    date_field: happened_on
    window: {period: month}
    measures: [{name: n, agg: count}]
  - id: q_datetime
    entity: Event
    date_field: stamped_at
    window: {period: month}
    measures: [{name: n, agg: count}]
  - id: q_system
    entity: Event
    window: {period: month}
    measures: [{name: n, agg: count}]
  - id: q_require_datetime
    entity: Session
    requires:
      - {entity: Event, correlate: calendar, date_field: stamped_at, window: {period: month}}
    measures: [{name: n, agg: count}]
`

func layoutGenerateFor(t *testing.T, spec string) *analytics.SQLManifest {
	t.Helper()
	doc, diags := analytics.Decode([]byte(spec), "analysis.yaml")
	if len(diags) != 0 {
		t.Fatalf("spec did not decode: %v", diags)
	}
	snap := layoutSnapshot(t)
	res := analytics.Compile(doc, snap, "finance")
	if res.Failed() {
		t.Fatalf("compile failed: %v / %v", res.Diagnostics, res.Rejected)
	}
	_, man, err := analytics.GenerateSQL(res, artifactTarget(t))
	if err != nil {
		t.Fatalf("generate sql: %v", err)
	}
	return man
}

// windowParam returns the n-th window edge parameter named `name` of a query.
// The require arm can add a second from/to pair, so the caller indexes it.
func windowParam(t *testing.T, man *analytics.SQLManifest, queryID, name string, nth int) analytics.SQLParam {
	t.Helper()
	for _, q := range man.Queries {
		if q.ID != queryID {
			continue
		}
		seen := 0
		for _, p := range q.Params {
			if p.Name != name {
				continue
			}
			if seen == nth {
				return p
			}
			seen++
		}
		t.Fatalf("query %s: only %d :%s parameter(s), want index %d", queryID, seen, name, nth)
	}
	t.Fatalf("query %s vanished from the manifest", queryID)
	return analytics.SQLParam{}
}

// TestWindowLayoutFollowsAnchorType is the contract for this batch: the window
// parameter's Kind and Layout come from the anchor column's BIR temporal type.
//
//   - a `date` anchor keeps the date layout and the "date" kind;
//   - a `datetime` anchor widens BOTH to the datetime layout/kind;
//   - a SYSTEM anchor (no declared date_field → created_at) has no BIR type and
//     must keep the historical date layout/kind unchanged (owner's ruling
//     covers explicit date_field only).
func TestWindowLayoutFollowsAnchorType(t *testing.T) {
	man := layoutGenerateFor(t, layoutSpec)

	cases := []struct {
		query  string
		nth    int
		kind   string
		layout string
		why    string
	}{
		{"q_date", 0, "date", analytics.LayoutDate, "explicit date anchor"},
		{"q_datetime", 0, "datetime", analytics.LayoutDateTime, "explicit datetime anchor"},
		{"q_system", 0, "date", analytics.LayoutDate, "system anchor (no declared type)"},
		{"q_require_datetime", 0, "datetime", analytics.LayoutDateTime, "require arm on a datetime anchor"},
	}
	for _, c := range cases {
		for _, name := range []string{"from", "to"} {
			p := windowParam(t, man, c.query, name, c.nth)
			t.Logf("%s :%s => kind=%q layout=%q", c.query, name, p.Kind, p.Layout)
			if p.Kind != c.kind || p.Layout != c.layout {
				t.Errorf("%s (%s) :%s = kind %q layout %q, want kind %q layout %q",
					c.query, c.why, name, p.Kind, p.Layout, c.kind, c.layout)
			}
			if p.Bound == nil {
				t.Errorf("%s :%s carries no bound; the window edges must stay bound parameters", c.query, name)
			}
		}
	}
}
