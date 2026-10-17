package analytics

import (
	"fmt"
	"sort"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/naming"
	"github.com/Alan/SoftwareCompiler/internal/pattern"
)

// QueryIR is one compiled analysis query: the analysis track's own read
// contract.
//
// It is deliberately a separate type from the reporting track's metric
// capabilities rather than a reuse of them. The two describe different things —
// a reporting metric is an in-app stat over a named window, an analysis query is
// a standalone read with its own window, ordering, and limit — and sharing the
// carrier would invite each track to grow the other's fields. They share their
// *vocabulary* (see vocabulary.go), not their shape.
type QueryIR struct {
	ID      string      `json:"id" yaml:"id"`
	Label   string      `json:"label,omitempty" yaml:"label,omitempty"`
	Entity  string      `json:"entity" yaml:"entity"`
	Subject string      `json:"subject" yaml:"subject"`
	Measure []MeasureIR `json:"measures,omitempty" yaml:"measures,omitempty"`
	Keys    []string    `json:"dimension_keys,omitempty" yaml:"dimension_keys,omitempty"`
	// Dims is the full grouping-key record Keys summarizes. Keys alone is not
	// enough to render a query: it carries the result NAME, and a renderer
	// also needs the field, the via chain it walked, the bucket granularity,
	// the joins that chain implies, and the declared key set the zero-fill
	// contract enumerates. All of that is resolved HERE rather than left for a
	// consumer to re-derive, so the SQL layer never has to reach back into the
	// spec document.
	Dims []DimensionIR `json:"dimensions,omitempty" yaml:"dimensions,omitempty"`
	// Table is the physical table the statement reads. It is resolved here so
	// the naming convention is applied once, by the package that owns it,
	// rather than independently by each consumer.
	Table  string    `json:"table" yaml:"table"`
	Window *WindowIR `json:"window,omitempty" yaml:"window,omitempty"`
	// DateField is the window anchor column, resolved once. An omitted
	// date_field means the managed `created_at` timestamp, and that default is
	// normalized here so no consumer re-derives it.
	DateField string `json:"date_field" yaml:"date_field"`
	// DateFieldKind is the BIR temporal type of DateField, resolved here so the
	// SQL layer can pick the window parameter Layout without a snapshot (see
	// windowPredicates). It is EMPTY for a system anchor (created_at/updated_at),
	// which carries no declared type in the analysis track — the lowering keeps
	// its historical `date` behaviour for that case. It is not part of the
	// consumer contract: json:"-" / yaml:"-" keep it out of analytics.json.
	DateFieldKind string       `json:"-" yaml:"-"`
	Order         string       `json:"order,omitempty" yaml:"order,omitempty"`
	Limit         *int         `json:"limit,omitempty" yaml:"limit,omitempty"`
	Compare       *CompareIR   `json:"compare,omitempty" yaml:"compare,omitempty"`
	Requires      []RequireIR  `json:"requires,omitempty" yaml:"requires,omitempty"`
	Fields        []FieldGrant `json:"fields" yaml:"fields"`
	// Generated marks a query the compiler DERIVED rather than one the author
	// declared. It is set only on a compare baseline twin (compareTwin) and
	// travels into analytics.json as the consumer contract's `generated` key
	// (cmd/agui-emit/analytics.schema.json:64-72). Declared queries leave it
	// false, so the key is omitted for them (omitempty) and their manifest
	// entry is byte-identical to one compiled before compare was lowered.
	Generated bool `json:"generated,omitempty" yaml:"generated,omitempty"`
	// CompareOf names the query this one was derived from — the main query's id
	// on a compare twin, empty on everything else. It is the twin→main half of
	// the pair (D-26 ①): the MAIN query carries nothing pointing back, so a
	// consumer resolves the two by the twin's compare_of. It travels into
	// analytics.json as the contract's `compare_of` key.
	CompareOf string `json:"compare_of,omitempty" yaml:"compare_of,omitempty"`
}

// DimensionIR is one compiled grouping key.
type DimensionIR struct {
	// Name is the result column name (Dimension.ResultName).
	Name  string   `json:"name" yaml:"name"`
	Field string   `json:"field" yaml:"field"`
	Via   []string `json:"via,omitempty" yaml:"via,omitempty"`
	// Bucket is the declared time-bucket granularity, empty when the key is a
	// plain column.
	Bucket string `json:"bucket,omitempty" yaml:"bucket,omitempty"`
	// Jumps are the parent-ward hops the via chain implies, resolved in order.
	// Each carries the physical table and the ON condition, so a renderer
	// composes LEFT JOINs without re-walking the reference graph.
	Jumps []JoinIR `json:"joins,omitempty" yaml:"joins,omitempty"`
	// Owner is the physical table that holds Field: the query table for a
	// plain or bucketed key, the chain's last landing table for a via key. The
	// grouping expression is qualified by it.
	Owner string `json:"owner" yaml:"owner"`
	// Host is the table the grouping column is read from. It equals Owner
	// except for a bucketed key, which buckets a column of the query table
	// itself.
	Host string `json:"host" yaml:"host"`
	// Boolean marks a boolean key, which reads back as a declared label pair
	// rather than as a storage truth value.
	Boolean bool `json:"boolean,omitempty" yaml:"boolean,omitempty"`
	// Keys is the declared closed set the zero-fill contract enumerates: an
	// enum's values, or a boolean's label pair. Empty when the key has no
	// declared set (a via landing on a plain string), where the closure is
	// whatever the rows observed.
	Keys []string `json:"keys,omitempty" yaml:"keys,omitempty"`
}

// JoinIR is one parent-ward hop a via chain lowers to.
type JoinIR struct {
	// Table is the physical table name.
	Table string `json:"table" yaml:"table"`
	// Alias is how the query names it. It is the entity name, which is unique
	// because every hop is parent-ward and the depth cap forbids a cycle.
	Alias string `json:"alias" yaml:"alias"`
	// On is the join condition, already qualified on both sides.
	On string `json:"on" yaml:"on"`
}

// RequireIR is one compiled correlated EXISTS.
type RequireIR struct {
	Entity    string `json:"entity" yaml:"entity"`
	Table     string `json:"table" yaml:"table"`
	Alias     string `json:"alias" yaml:"alias"`
	Correlate string `json:"correlate" yaml:"correlate"`
	// On is the correlation condition, qualified on both sides.
	On string `json:"on" yaml:"on"`
	// DateField is the require's own window anchor column.
	DateField string `json:"date_field" yaml:"date_field"`
	// DateFieldKind is the BIR temporal type of DateField (see
	// QueryIR.DateFieldKind); empty for a system anchor. Not part of the
	// contract — json:"-" / yaml:"-".
	DateFieldKind string    `json:"-" yaml:"-"`
	Window        *WindowIR `json:"window,omitempty" yaml:"window,omitempty"`
	Not           bool      `json:"not,omitempty" yaml:"not,omitempty"`
	Link          *LinkIR   `json:"link,omitempty" yaml:"link,omitempty"`
}

// LinkIR is a compiled row-relative day-span constraint between a require's
// date column and the query's date anchor.
type LinkIR struct {
	Kind  string `json:"kind" yaml:"kind"`
	Days  int    `json:"days" yaml:"days"`
	Field string `json:"field" yaml:"field"`
}

// DurationIR is a compiled day-span measure: the physical columns whose
// arithmetic produces the span, resolved here so the SQL layer never reaches
// back into the snapshot.
//
// The inner query groups SubqueryTable by CorrelateColumn and takes
// MIN(FromDateColumn); the outer row joins on the same CorrelateColumn and
// measures the distance to ToColumn. CorrelateColumn is shared by both sides
// for the same reason compileRequire's ON clause is: both entities carry the
// reference, so both resolve to the same foreign key (naming.FKName). Every
// column here is a RESOLVED physical name, never the spec's logical field.
type DurationIR struct {
	// JoinAlias is how the grouped subquery is named (sc-mini's "dur0").
	JoinAlias string `json:"join_alias" yaml:"join_alias"`
	// SubqueryTable is the correlated entity's physical table (the INNER JOIN
	// right-hand side). It is a DIFFERENT table from the query table whenever
	// the from entity differs, which is what makes the INNER JOIN drop query
	// rows with no correlated row.
	SubqueryTable string `json:"subquery_table" yaml:"subquery_table"`
	// CorrelateColumn is the shared foreign key both sides join and group by.
	CorrelateColumn string `json:"correlate_column" yaml:"correlate_column"`
	// FromDateColumn is the correlated entity's temporal column the span
	// starts from; the inner query takes its MIN.
	FromDateColumn string `json:"from_date_column" yaml:"from_date_column"`
	// ToColumn is the query entity's temporal column the span ends at.
	ToColumn string `json:"to_column" yaml:"to_column"`
	// Pick is the declared pick (only "min" is defined).
	Pick string `json:"pick" yaml:"pick"`
}

// MeasureIR is one compiled aggregate column.
type MeasureIR struct {
	Name string `json:"name" yaml:"name"`
	Agg  string `json:"agg" yaml:"agg"`
	// Field is the LOGICAL field name the spec declared, kept verbatim for the
	// manifest's audit trail.
	Field string `json:"field,omitempty" yaml:"field,omitempty"`
	// Column is Field resolved to the physical storage column, by the same
	// convention this file already applies on the join side (naming.FKName in
	// viaJumps / compileRequire): a reference field stores its target's foreign
	// key, every other field stores its own name. It is resolved HERE, next to
	// Table and for the same reason Table is (see QueryIR.Table's doc): the
	// naming convention is applied once, by the package that owns it, rather
	// than re-derived by the SQL renderer — which has no snapshot and could only
	// guess. Empty exactly when Field is empty (a `count`, which reads rows).
	Column string `json:"column,omitempty" yaml:"column,omitempty"`
	// Per names a reference field the measure is averaged per distinct value
	// (a distinct-entity average rather than a distinct field count).
	Per string `json:"per,omitempty" yaml:"per,omitempty"`
	// PerColumn is Per resolved to the physical storage column, by the same
	// convention Column applies to Field (columnFor): a reference field stores
	// its target's foreign key (`<target>_id`). It is the inner GROUP BY key of
	// a per-reference average, and it is resolved HERE for the same reason
	// Column is — the renderer has no snapshot and could only guess. Empty
	// exactly when Per is empty.
	PerColumn string `json:"per_column,omitempty" yaml:"per_column,omitempty"`
	// Duration is the compiled day-span measure, nil unless the spec declared
	// one. It is a pointer for the same reason Measure.Duration is: the
	// distinction "declared a duration" and "declared a duration whose fields
	// are empty" must not collapse, and MeasureIR is JSON-marshalled into
	// analytics.ir.json, where a zero struct would read as a declared-but-empty
	// duration.
	Duration *DurationIR `json:"duration,omitempty" yaml:"duration,omitempty"`
	// Filter is the measure's scope predicate set, verbatim.
	Filter []Predicate `json:"filter,omitempty" yaml:"filter,omitempty"`
}

// WindowIR is a compiled time window. Kind/Period are normalized here so a
// consumer never has to re-derive the "empty kind means calendar" default.
type WindowIR struct {
	Kind       string `json:"kind" yaml:"kind"`
	Period     string `json:"period" yaml:"period"`
	WindowDays int    `json:"window_days,omitempty" yaml:"window_days,omitempty"`
	Offset     int    `json:"offset,omitempty" yaml:"offset,omitempty"`
}

// CompareIR is a compiled baseline-twin request.
type CompareIR struct {
	Kind string `json:"kind" yaml:"kind"`
}

// FieldGrant records one field whose value the compiled query OBSERVES — its
// value reaches the result set — with the authorization basis. Under Model O
// (D-25: "仅输出才算") only output fields carry a grant; a field read solely to
// gate (a predicate or join key) is not listed, because the subject never
// observes its value. It is emitted rather than merely enforced so a catalog
// or a SKILL.md can show *why* a field is queryable — an allow-list with no
// stated basis is an allow-list nobody can audit.
type FieldGrant struct {
	Field string `json:"field" yaml:"field"`
	// Basis is "unrestricted" or "role:finance" — the grant that admits this
	// subject. Stable tokens, because the catalog quotes them.
	Basis string `json:"basis" yaml:"basis"`
}

// IR is the whole compiled analysis program.
type IR struct {
	App      string      `json:"app" yaml:"app"`
	Version  string      `json:"spec_version" yaml:"spec_version"`
	Subject  string      `json:"subject" yaml:"subject"`
	Queries  []QueryIR   `json:"queries" yaml:"queries"`
	Rejected []Rejection `json:"rejected_fields,omitempty" yaml:"rejected_fields,omitempty"`
}

// CompileResult carries the compiled IR plus the diagnostics raised on the way.
//
// The two are returned together rather than as an either/or because the
// authorization story is *rejection data*: a query naming a forbidden field is a
// compile error, but the same run also reports every field that was refused and
// why, and that list is part of the output rather than a diagnostic side
// effect. Keeping it in the result is what lets the catalog (S7a-2) enumerate
// the denial set without re-running the compile.
type CompileResult struct {
	IR          *IR
	Diagnostics []diagnostic.Diagnostic
	// Rejected is every field the authorization pass refused, across all
	// queries. Populated even when Diagnostics is empty is impossible — any
	// rejection is an error — but the field exists so a caller can never
	// assume "no diagnostics" means "nothing was refused".
	Rejected []Rejection
}

// Compile turns a decoded analysis spec into the analysis IR.
//
// # Authorization model
//
// `subject` is the role the compile is being performed for. Every field whose
// value the queries OBSERVE (i.e. every field that reaches a result set) is
// checked against the snapshot's authorization rules; a field read only to
// gate (a predicate, a join key, an unprojected grouping key) is not, because
// the subject never observes its value — see the Model O ruling D-25. A
// refusal is a compile error — never a silently dropped column. The observed
// set comes from the queries themselves, so a field no presentation view
// happens to render is still legitimately queryable; the analysis track's
// observation set is not the PS one (see Snapshot.QueryableFields).
func Compile(doc *Document, snap *Snapshot, subject string) *CompileResult {
	result := &CompileResult{IR: &IR{
		App:     snap.App,
		Version: doc.Version,
		Subject: subject,
	}}
	if doc == nil || snap == nil {
		return result
	}

	// Validation first: a declaration that cannot be projected must not reach
	// the lowering, because the lowering would have to invent a meaning for it.
	// Authorization runs alongside rather than after, since a query naming an
	// unreadable field is an error even when every value it names is legal.
	result.Diagnostics = append(result.Diagnostics, Validate(doc, snap)...)

	for i := range doc.Queries {
		q := &doc.Queries[i]
		ent, ok := snap.Entity(q.Entity)
		if !ok {
			// Validate already reported the undeclared entity as PRES-034;
			// recording it as a rejection too is what lets the CLI print the
			// refusal with the same wording the validator used.
			r := Rejection{
				Entity: q.Entity,
				Field:  q.ID,
				Reason: HiddenUnknownField,
				Detail: fmt.Sprintf("query %s names entity %q, which is not declared in the Business IR", q.ID, q.Entity),
			}
			result.Rejected = append(result.Rejected, r)
			continue
		}

		query, rejections := compileQuery(q, ent, snap, subject)
		result.Rejected = append(result.Rejected, rejections...)
		result.IR.Queries = append(result.IR.Queries, query)
		// A compare request is lowered HERE, at the compile layer, into a
		// sibling baseline query rather than into a second window binding on
		// this one. That placement is what the validate-time id reservation
		// (validateCompare, PRES-033) already assumed: the twin id lives in the
		// same namespace as authored ids, so it must be born where those ids
		// are — in the IR, not in the renderer. It is also what keeps
		// GenerateSQL's contract intact: the generator consumes resolved IR and
		// re-derives nothing, so a twin the renderer invented would be a fact
		// the IR does not carry. The twin is appended immediately after its
		// main query so the manifest order is main-then-baseline, and the main
		// query keeps its own Compare (the renderer ignores it — the twin is
		// the materialization) so the IR still records what the author asked
		// for.
		if twin, ok := compareTwin(query); ok {
			result.IR.Queries = append(result.IR.Queries, twin)
		}
	}

	// The rejection list is the authorization verdict. A non-empty list means
	// some query named a field it may not read, which fails the compile.
	sortRejections(result.Rejected)
	result.IR.Rejected = result.Rejected
	return result
}

// Failed reports whether the compile must be treated as a failure: either a
// registered-code diagnostic was raised, or the authorization pass refused at
// least one field.
//
// This exists so a caller cannot read "no diagnostics" as "nothing was
// refused". Until the analytics codes are registered, refusals have no code to
// raise, and an authorization gate that only reported through Diagnostics would
// be silently green on exactly the inputs it exists to catch.
func (r *CompileResult) Failed() bool {
	return diagnostic.HasErrors(r.Diagnostics) || len(r.Rejected) > 0
}

// compileQuery lowers one query against the snapshot, returning the query IR
// and every field *this query* was refused.
//
// Note the distinction that matters here: QueryableFields reports every field of
// the entity the subject may not read, which is the right answer for a catalog
// enumerating the denial set. Those are not query failures. A query fails only
// when it actually *observes* a forbidden field — i.e. projects its value into
// the output (Model O, D-25) — so Visit.secret being unreadable must not fail a
// query that only counts rows, nor a query whose predicate or join key reads
// it. Conflating the two would make every query on an entity with a sensitive
// field uncompilable, and the fix an author would reach for is to delete the
// sensitive field.
func compileQuery(q *Query, ent *EntityView, snap *Snapshot, subject string) (QueryIR, []Rejection) {
	// The rejection list here is used only for its reason lookup; the query's
	// own rejections are built from the output-field checks below.
	allowed, _ := snap.QueryableFields(ent.Name, subject)
	var rejections []Rejection

	out := QueryIR{
		ID:      q.ID,
		Label:   q.Label,
		Entity:  ent.Name,
		Subject: subject,
		Table:   naming.TableName(ent.Name),
		Order:   q.Order,
		Limit:   q.Limit,
		// The default window anchor is normalized here for the same reason the
		// window kind is: a consumer must not have to re-derive "no date_field
		// means created_at".
		DateField: q.DateField,
	}
	if out.DateField == "" {
		out.DateField = SystemDateAnchor
	}
	// The anchor's BIR type is resolved here, next to the anchor itself and
	// from the same entity view validateDateField reads it from, so the
	// lowering never has to reach back into the snapshot for it.
	out.DateFieldKind = dateFieldKind(ent, out.DateField)
	// The query's own window anchor is NOT authorized. It bounds the window
	// predicate — the column the `WHERE from/to` clause constrains — so its
	// value GATES rows but never reaches the result set. Under the Model O
	// ruling (D-25: "仅输出才算") only output fields require a grant, so
	// refusing here would deny a capability the subject never observes rather
	// than protect a read. The predicate is a design-time property of the
	// compiled artifact, not a channel the subject controls; D-25's 重开条件
	// records the host binding contract that would change that. Validate has
	// already proved an explicit anchor is a declared temporal field on this
	// entity (validateDateField); the normalized default (SystemDateAnchor) is
	// a managed column carrying no declared field.
	if q.Window != nil {
		out.Window = &WindowIR{
			// The default is normalized once, here, so no consumer re-derives
			// it. "calendar" is the documented default of an empty kind.
			Kind:       q.Window.Kind,
			Period:     q.Window.Period,
			WindowDays: q.Window.WindowDays,
			Offset:     q.Window.Offset,
		}
		if out.Window.Kind == "" {
			out.Window.Kind = "calendar"
		}
	}
	if q.Compare != nil {
		out.Compare = &CompareIR{Kind: q.Compare.Kind}
	}
	for i := range q.Requires {
		r := &q.Requires[i]
		// Neither field is authorized. A require's correlate builds the
		// correlated EXISTS's ON condition — a JOIN/GATING key — and its
		// window anchor bounds the require's own predicate; neither value
		// reaches the result set. Model O (D-25) grants only output fields,
		// so both are dropped from the authorization surface. Validate has
		// already proved the correlate is a declared reference on both sides
		// agreeing on a target (validateCorrelate) and the anchor a declared
		// temporal field on the require's own entity.
		if req, ok := compileRequire(r, ent, snap, out.Window); ok {
			out.Requires = append(out.Requires, req)
		}
	}

	for i := range q.Measures {
		m := &q.Measures[i]
		// A measure's own field is the output face: its value is aggregated
		// and projected, so it is authorized (D-25 clause 3 requires this
		// check to stay able to go red). Neither `per` (the inner GROUP BY key
		// of a per-reference average, never projected) nor a filter field (a
		// WHERE predicate) reaches the result set — both only GATE — so Model
		// O drops them from the authorization surface. Validate has already
		// proved Per names a declared reference field on this very entity
		// (validateMeasurePer) and that each filter field resolves
		// (validateMeasureFilter).
		if m.Field != "" && !isAllowed(allowed, m.Field) {
			rejections = append(rejections, rejectField(snap, ent.Name, m.Field, subject,
				fmt.Sprintf("measure %s aggregates %s.%s", m.Name, ent.Name, m.Field)))
			continue
		}
		dur, ok := compileDurationIR(m, ent, allowed, snap, subject, &rejections)
		if !ok {
			continue
		}
		out.Measure = append(out.Measure, MeasureIR{
			Name:      m.Name,
			Agg:       m.Agg,
			Field:     m.Field,
			Column:    ent.columnFor(m.Field),
			Per:       m.Per,
			PerColumn: ent.columnFor(m.Per),
			Duration:  dur,
			Filter:    append([]Predicate(nil), m.Filter...),
		})
	}

	for i := range q.Dimensions {
		d := &q.Dimensions[i]
		if d.Field == "" {
			continue
		}
		// A via dimension's grouping field lives on the entity the chain lands
		// on, not on the query entity — checking it against the query entity's
		// allowed set would refuse a legitimate query whenever the chain
		// actually worked, because the field is by construction absent from the
		// entity the query started on.
		host := dimensionHost(ent, snap, *d)
		hostAllowed, _ := snap.QueryableFields(host, subject)
		if !isAllowed(hostAllowed, d.Field) {
			rejections = append(rejections, rejectField(snap, host, d.Field, subject,
				fmt.Sprintf("dimension %s groups %s.%s", d.ResultName(), host, d.Field)))
			continue
		}
		out.Keys = append(out.Keys, d.ResultName())
		out.Dims = append(out.Dims, compileDimension(*d, ent, snap, host))
	}

	// The grant list records every field whose value the query OBSERVES — i.e.
	// every field that reaches the result set — with its basis. Under Model O
	// (D-25) it is the auditable form of "the output fields were authorized";
	// a gating read (a predicate, a join key, an unprojected GROUP BY key)
	// carries no grant because the subject never observes its value.
	out.Fields = grantsFor(ent, allowed, q, subject)
	return out, rejections
}

// compareTwin derives the baseline twin for a query that declared a compare.
//
// It returns ok=false when the query declared no compare — the common case, so
// a caller never has to ask twice. The twin is a WHOLE sibling query: the same
// entity, measures, keys, requires and grants as the main query, with three
// differences that are the entire semantics of a baseline —
//
//  1. its window is the main query's window shifted one comparison step into
//     the past;
//  2. it carries no compare of its own (a baseline is not a baseline of a
//     baseline);
//  3. it is marked as derived, naming its main query (Generated / CompareOf).
//
// The shift lands on the twin's WindowIR.Offset (D-26 ②), which is the field
// windowBounds already reads and passes through shiftBound. So the baseline
// arithmetic rides the SAME facility the author's own window offset does, and
// the renderer needs no second copy of the shift logic — the drift the ruling
// was written to avoid. Critically it is ADDED to the main query's offset, not
// substituted for it: a main query that already sits on `offset: -1` asks for
// its baseline one further period back, and overwriting the offset would
// silently hand it the main window again wearing a twin's name.
//
// The twin shares the main query's slices (measures, keys, dims, requires,
// grants). That is safe because both are read-only once the IR is built, and it
// is what makes the twin byte-for-byte the same question as its main query
// except for the window — which is the property the pair is for.
func compareTwin(main QueryIR) (QueryIR, bool) {
	if main.Compare == nil {
		return QueryIR{}, false
	}
	twin := main
	twin.ID = main.ID + TwinIDSuffix
	twin.Compare = nil
	twin.Generated = true
	twin.CompareOf = main.ID
	if main.Window != nil {
		// Copy the window rather than alias it: the offset must move on the
		// twin alone, and sharing the pointer would move the main query's
		// window with it.
		w := *main.Window
		w.Offset += compareShift(main.Compare.Kind, w.Period)
		twin.Window = &w
	}
	return twin, true
}

// compareShift is the whole-period step a compare kind moves the baseline
// window by, measured in the window's OWN period unit (so it is added to a
// WindowIR.Offset that is already in that unit, and shiftBound interprets both
// the same way):
//
//   - previous: one period back — for a month window that is one month, for a
//     year window one year, and so on, because shiftBound steps by the period.
//   - year_ago: twelve months back on a month window, one year back on a year
//     window.
//
// validateCompare (PRES-046) admits year_ago only on month/year, so those two
// arms cover every legal combination; any other pair is unreachable from a
// compiled IR and contributes no step rather than an invented one.
func compareShift(kind, period string) int {
	switch kind {
	case CompareYearAgo:
		switch period {
		case "month":
			return -12
		case "year":
			return -1
		}
	case ComparePrevious:
		return -1
	}
	return 0
}

// SystemDateAnchor is the managed timestamp a query's window sits on when the
// spec declares no date_field. It is a MEMBER of the reporting track's system
// date-field closed set, not a second declaration of it: IsSystemDateField
// decides membership and this constant only names the default the validator
// already applied (validateDateField anchors on "created_at").
const SystemDateAnchor = "created_at"

// BooleanKeyLabels is the declared key pair a boolean grouping field reads back
// as. It is the zero-fill closure for a boolean: a boolean has no BIR-declared
// value list, so without a fixed pair a gap in the result could not be told
// apart from "the row never existed".
//
// This is a RENDERING label pair, not a vocabulary: which storage literal a
// boolean is spelled as belongs to the target's storage vocabulary, and this
// package never spells one (see sqlgen.go).
var BooleanKeyLabels = [2]string{"false", "true"}

// compileDimension lowers one grouping key into the record a renderer needs:
// the resolved chain, the joins it implies, and the declared key set the
// zero-fill contract enumerates.
//
// It returns a record even for a chain that does not resolve (with no joins),
// because Validate already reported the broken chain: the lowering's job is to
// produce the IR, not to raise a second diagnosis with different wording.
func compileDimension(d Dimension, ent *EntityView, snap *Snapshot, host string) DimensionIR {
	out := DimensionIR{
		Name:   d.ResultName(),
		Field:  d.Field,
		Via:    append([]string(nil), d.Via...),
		Bucket: d.Bucket,
		Owner:  naming.TableName(host),
		// A bucketed key buckets a column of the query table itself even
		// though its grouping field may be declared on the landing entity —
		// the two are only ever combined through via XOR bucket, and via is
		// empty whenever bucket is set, so this is the query table.
		Host: naming.TableName(ent.Name),
	}
	if len(d.Via) > 0 {
		// Unreachable in committed artifacts (D-39, 2026-10-15).
		// validateVia refuses every resolvable via chain with PRES-047
		// before this lowering runs: a hop's row visibility can only sit
		// on JOIN ... ON, and this slice has no ON hole. viaJumps stays.
		// A later slice that adds the ON hole re-enables this path.
		// Do not delete it while the refusal is temporary.
		out.Jumps = viaJumps(ent, snap, d.Via)
		// The grouping column is qualified by the relation the chain landed
		// on, which is the last hop's alias — not the table name, which differs
		// from it whenever the chain revisits a table.
		if last := len(out.Jumps) - 1; last >= 0 {
			out.Owner = out.Jumps[last].Alias
		}
	}
	if f, ok := entityField(snap, host, d.Field); ok {
		out.Boolean = f.Type == "boolean"
		if out.Boolean {
			out.Keys = append([]string(nil), BooleanKeyLabels[:]...)
		} else if len(f.Enum) > 0 {
			out.Keys = append([]string(nil), f.Enum...)
		}
	}
	return out
}

// viaJumps resolves a parent-ward chain into the ordered joins it lowers to.
//
// The alias is the table name for the first time a table appears, so the
// common one-hop chain reads exactly as the declared entity does. A later hop
// back onto an already-joined table gets a numbered alias instead: without it
// the statement would name one relation twice and the engine would resolve the
// second reference to the first, silently grouping by the wrong row.
func viaJumps(ent *EntityView, snap *Snapshot, via []string) []JoinIR {
	var out []JoinIR
	seen := map[string]int{}
	cur := ent.Name
	for _, hop := range via {
		next, ok := snap.Entity(cur)
		if !ok {
			return out
		}
		f, ok := next.Field(hop)
		if !ok || f.Target == "" {
			return out
		}
		from, to := naming.TableName(cur), naming.TableName(f.Target)
		alias := to
		if seen[to] > 0 {
			alias = fmt.Sprintf("%s_%d", to, seen[to])
		}
		seen[to]++
		out = append(out, JoinIR{
			Table: to,
			Alias: alias,
			On:    from + "." + naming.FKName(f.Target) + " = " + alias + ".id",
		})
		cur = f.Target
	}
	return out
}

// compileRequire lowers one correlated EXISTS.
//
// It returns false when the require does not resolve, which Validate has
// already reported. Returning false rather than a half-built record is what
// keeps a broken require from rendering a join against an entity the snapshot
// never declared.
func compileRequire(r *Require, ent *EntityView, snap *Snapshot, queryWindow *WindowIR) (RequireIR, bool) {
	reqEnt, ok := snap.Entity(r.Entity)
	if !ok {
		return RequireIR{}, false
	}
	// The correlation is a reference pair: both sides name a reference to the
	// SAME third entity (Visit.customer and Deal.customer both point at
	// Customer), so the condition matches the two foreign-key columns.
	// Validate already proved the pair exists and agrees on its target.
	ref, ok := ent.Field(r.Correlate)
	if !ok || ref.Target == "" {
		return RequireIR{}, false
	}
	if _, ok := snap.Entity(ref.Target); !ok {
		return RequireIR{}, false
	}

	alias := "req" + naming.ToSnake(r.Entity)
	out := RequireIR{
		Entity:    r.Entity,
		Table:     naming.TableName(r.Entity),
		Alias:     alias,
		Correlate: r.Correlate,
		On: alias + "." + naming.FKName(ref.Target) + " = " +
			naming.TableName(ent.Name) + "." + naming.FKName(ref.Target),
		DateField: r.DateField,
		Not:       r.Not,
	}
	if out.DateField == "" {
		out.DateField = SystemDateAnchor
	}
	// Same resolution as the query arm, against the require's OWN entity: the
	// anchor column lives on the require's table, not the query's.
	out.DateFieldKind = dateFieldKind(reqEnt, out.DateField)
	// An inherit window reuses the query's; an independent one is its own.
	// A require carrying a row link has no window at all — the link's day span
	// is the constraint — which is what RequireInherit's doc records.
	if win := r.IndependentWindow(); win != nil {
		out.Window = &WindowIR{
			Kind:       win.Kind,
			Period:     win.Period,
			WindowDays: win.WindowDays,
			Offset:     win.Offset,
		}
		if out.Window.Kind == "" {
			out.Window.Kind = "calendar"
		}
	} else if r.Link == nil {
		out.Window = queryWindow
	}
	if r.Link != nil {
		out.Link = &LinkIR{Kind: r.Link.Kind, Days: r.Link.Days, Field: out.DateField}
	}
	return out, true
}

// compileDurationIR lowers a duration measure's correlated MIN-date join. It
// returns (nil, true) when the spec declared no duration.
//
// It returns ok=false when a field was refused, having recorded a rejection;
// the caller then drops the measure from the IR exactly as it drops a measure
// whose own field was refused. Two of the reads are authorization-relevant
// (both are OUTPUT values — Model O, D-25), and each is checked against the
// entity whose table it is read from:
//
//   - the query entity's ToField (the span's end, an OUTPUT column) — the
//     query entity's allowed set, like the measure's own field;
//   - the from entity's DateField (the span's start, fed through MIN() into
//     the same `to − from.date` arithmetic, so its value transforms into the
//     output) — the FROM entity's allowed set, because that column lives on
//     the from entity's table, the same host-correct rule a via dimension
//     applies.
//
// The shared correlate is NOT authorized: it is read only in the join
// condition (the ON key and the inner GROUP BY key), so its value GATES the
// join and never reaches the result set. The ON/GROUP-BY correlate column on
// the from side is additionally derived mechanically from the shared reference
// target (naming.FKName) and is therefore not a declared field read — see the
// D-24 ruling; it is registered, not policed.
func compileDurationIR(m *Measure, ent *EntityView, allowed map[string]FieldView, snap *Snapshot, subject string, rejections *[]Rejection) (*DurationIR, bool) {
	if m.Duration == nil {
		return nil, true
	}
	from := m.Duration.From
	if m.Duration.ToField != "" && !isAllowed(allowed, m.Duration.ToField) {
		*rejections = append(*rejections, rejectField(snap, ent.Name, m.Duration.ToField, subject,
			fmt.Sprintf("measure %s duration to_field reads %s.%s", m.Name, ent.Name, m.Duration.ToField)))
		return nil, false
	}
	fromEnt, ok := snap.Entity(from.Entity)
	if !ok {
		// Validate has already reported the undeclared entity (PRES-034); the
		// lowering must not invent a second, differently-worded diagnosis.
		return nil, false
	}
	if from.DateField != "" && !pattern.IsSystemDateField(from.DateField) {
		fromAllowed, _ := snap.QueryableFields(fromEnt.Name, subject)
		if !isAllowed(fromAllowed, from.DateField) {
			*rejections = append(*rejections, rejectField(snap, fromEnt.Name, from.DateField, subject,
				fmt.Sprintf("measure %s duration reads %s.%s", m.Name, fromEnt.Name, from.DateField)))
			return nil, false
		}
	}
	return &DurationIR{
		JoinAlias:       "dur0",
		SubqueryTable:   naming.TableName(fromEnt.Name),
		CorrelateColumn: fromEnt.columnFor(from.Correlate),
		FromDateColumn:  fromEnt.columnFor(from.DateField),
		ToColumn:        ent.columnFor(m.Duration.ToField),
		Pick:            from.Pick,
	}, true
}

// dateFieldKind resolves the BIR temporal type of a window anchor column, or
// "" when the anchor is a system timestamp.
//
// It mirrors validateDateField's boundary exactly (validate.go:128-133): a
// system anchor (created_at / updated_at, the reporting track's closed set) is
// resolved WITHOUT consulting the entity's fields, because in the analysis
// track it carries no declared type — it is only given one later, in the
// lowering (internal/pass/lower.go stamps the system columns as timestamp).
// Returning "" for it is what keeps the SQL layer's historical `date` handling
// of system anchors unchanged; only an explicit date_field contributes a type.
func dateFieldKind(ent *EntityView, anchor string) string {
	if anchor == "" || pattern.IsSystemDateField(anchor) {
		return ""
	}
	f, ok := ent.Field(anchor)
	if !ok {
		return ""
	}
	return f.Type
}

// entityField resolves one field of one entity, tolerating an undeclared name.
func entityField(snap *Snapshot, entity, field string) (FieldView, bool) {
	ent, ok := snap.Entity(entity)
	if !ok {
		return FieldView{}, false
	}
	return ent.Field(field)
}

// columnFor resolves one logical field of this entity to its physical storage
// column. It is the measure-side application of the ONE reference convention
// this package already applies on the join side — naming.FKName, which
// viaJumps and compileRequire call for every foreign-key leg — and the same
// rule internal/pass/relation.go derives into Enrichment.FieldColumn
// (normalize.go:9-10) and internal/lower's columnFor (lower.go:523) applies:
// a reference field stores <target>_id, every other field stores its own name.
//
// It calls naming.FKName rather than spelling "_id" here. A second spelling of
// the convention is the drift bug this single call site exists to prevent: the
// join legs and the measure columns must agree on a reference's column, or a
// statement aggregates a column no JOIN produced.
//
// An empty field is returned as-is (a `count` names no field), and an
// undeclared field is returned unchanged, matching pass.Enrichment.ColumnFor:
// authorization already refused it, and inventing a name for a field the
// snapshot does not carry is exactly the guess this resolution removes.
func (e *EntityView) columnFor(field string) string {
	if e == nil || field == "" {
		return field
	}
	f, ok := e.Field(field)
	if !ok {
		return field
	}
	if f.Type == "reference" && f.Target != "" {
		return naming.FKName(f.Target)
	}
	return f.Name
}

// dimensionHost walks a via chain to the entity that owns the grouping field.
// It returns the query entity when the chain does not resolve — Validate has
// already reported the broken chain as a diagnostic, and the lowering must not
// invent a second (differently-worded) diagnosis for the same mistake.
func dimensionHost(ent *EntityView, snap *Snapshot, d Dimension) string {
	cur := ent.Name
	for _, hop := range d.Via {
		next, ok := snap.Entity(cur)
		if !ok {
			return ent.Name
		}
		f, ok := next.Field(hop)
		if !ok || f.Target == "" {
			return ent.Name
		}
		cur = f.Target
	}
	return cur
}

// isAllowed reports whether the authorization pass admitted a field.
func isAllowed(allowed map[string]FieldView, field string) bool {
	_, ok := allowed[field]
	return ok
}

// grantsFor enumerates the fields whose values the query OBSERVES and states
// why each is allowed. Under Model O (D-25: "仅输出才算") a field is observed
// exactly when its value reaches the result set, so this is the grant list for
// the query's OUTPUT columns — not a table dump of the entity, and not every
// field the statement happens to read. A field read only to GATE (a predicate,
// a join key, an unprojected GROUP BY key) carries no grant because the
// subject never observes its value; the SQL still names the column, it is
// simply not an authorization-relevant read.
func grantsFor(ent *EntityView, allowed map[string]FieldView, q *Query, subject string) []FieldGrant {
	consumed := map[string]bool{}
	for i := range q.Measures {
		m := &q.Measures[i]
		// The measure's own field: aggregated and projected, so its value IS
		// the output.
		if m.Field != "" {
			consumed[m.Field] = true
		}
		// `per` is NOT registered: it is the inner GROUP BY key of a
		// per-reference average, read to group but never projected, so no
		// value of it reaches the result set.
		// A duration measure's to_field (the span's end, an output column) is
		// observed on THIS entity. The from entity's date_field is fed through
		// MIN() into the same `to − from.date` arithmetic, so its value
		// transforms into the output — it is observed on the FROM entity, so
		// it is registered here only when that entity is this one. The shared
		// correlate is a join key only and is not registered.
		if m.Duration != nil {
			if m.Duration.ToField != "" {
				consumed[m.Duration.ToField] = true
			}
			if df := m.Duration.From.DateField; df != "" && !pattern.IsSystemDateField(df) &&
				m.Duration.From.Entity == ent.Name {
				consumed[df] = true
			}
		}
		// A measure's filter fields are NOT registered: they are WHERE
		// predicates, read only to gate rows, never projected.
	}
	for i := range q.Dimensions {
		// A via dimension's field belongs to the chain's target entity, so it
		// is consumed on THAT entity's grant list — recording it here would
		// look for it on the query entity, where it does not exist. A plain
		// dimension's field is the grouping key AND is projected, so its value
		// is observed.
		if q.Dimensions[i].Field == "" {
			continue
		}
		if len(q.Dimensions[i].Via) > 0 {
			continue
		}
		consumed[q.Dimensions[i].Field] = true
	}
	// The query's own window anchor is NOT registered: it bounds the window
	// predicate and so gates rows, but its value is never projected.
	// A require's correlate (the EXISTS ON key) and its window anchor are NOT
	// registered either: both gate the correlated subquery and reach no output.

	out := make([]FieldGrant, 0, len(consumed))
	// Iterate the entity's declaration order so the grant list is deterministic
	// and diffable between runs.
	for _, name := range ent.FieldNames() {
		if !consumed[name] {
			continue
		}
		f := allowed[name]
		basis := "unrestricted"
		if len(f.ReadableBy) > 0 {
			basis = "role:" + subject
		}
		out = append(out, FieldGrant{Field: name, Basis: basis})
	}
	return out
}

// rejectField builds a rejection whose reason and detail both come from the
// snapshot's own rule, so a query lowering can never describe a denial
// differently from the rule that produced it. `why` is the query-level context
// ("measure visit_total aggregates Visit.amount"); the rule supplies the rest.
//
// The snapshot is passed explicitly rather than reached through package state:
// the authorization question must be answerable from the arguments alone, so a
// future second caller cannot accidentally consult a different world.
func rejectField(snap *Snapshot, entity, field, subject, why string) Rejection {
	reason, detail := snap.FieldVisibilityOf(entity, field, subject)
	if reason == Visible {
		// The snapshot permits the field, so the refusal came from the caller
		// passing a field outside the allowed set — a compiler bug, not an
		// authorization decision. Fail closed and say so, because treating it
		// as "unauthorized" would hide the defect behind a plausible message.
		reason = HiddenUnknownField
		detail = fmt.Sprintf("%s.%s is inside the allowed set for %q but the query refused it "+
			"(compiler inconsistency)", entity, field, subject)
	}
	if why != "" {
		detail = why + ": " + detail
	}
	return Rejection{Entity: entity, Field: field, Reason: reason, Detail: detail}
}

// sortRejections gives the rejection list a stable order so two compiles of the
// same input emit byte-identical output. It is an insertion sort because the
// list is the size of a query's field count — a handful — and a stable,
// dependency-free order is worth more here than asymptotics.
func sortRejections(rs []Rejection) {
	sort.SliceStable(rs, func(i, j int) bool {
		if rs[i].Entity != rs[j].Entity {
			return rs[i].Entity < rs[j].Entity
		}
		return rs[i].Field < rs[j].Field
	})
}

// NewSnapshotFromCompile builds the analysis snapshot from a compile front-half
// result. It is the seam that keeps the analysis lowering off the BIR: the
// caller hands over the already-expanded documents and gets an immutable view.
func NewSnapshotFromCompile(biz *bir.Document, cap *capir.Document) *Snapshot {
	return NewSnapshot(biz, cap)
}
