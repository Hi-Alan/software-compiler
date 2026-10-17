package analytics

import (
	"fmt"
	"sort"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/pattern"
)

// This file turns a compiled analysis IR into runnable SQL text plus the
// manifest that describes it (S7a-2).
//
// # The dialect ownership line
//
// This package spells NO SQL type name and NO engine-specific word. Everything
// that differs between SQLite and MySQL arrives through SQLVocabulary, which
// `*render/v2.Target` satisfies structurally — the same `storage.aggregates` /
// `storage.key_cast` / `storage.buckets` tables the reporting track already
// reads (a398a54 moved them out of Go for exactly this reason). A missing
// vocabulary entry is a build failure here, never a fallback to the other
// dialect's spelling.
//
// What this file DOES spell is the query's structure: SELECT / FROM / LEFT
// JOIN / WHERE / GROUP BY / ORDER BY / LIMIT / EXISTS / CASE WHEN. Those are
// SQL's own words, not any target's spelling of them, and the reporting
// composer keeps the same line (TestComposerSpellsNoSQLTypeName).
//
// # Why the window is two bound parameters and not date arithmetic
//
// A window is emitted as `WHERE <date col> >= :from AND <date col> < :to`.
// The period / offset / calendar-vs-rolling semantics live in the manifest's
// parameter binding, resolved by whoever executes the statement.
//
// This is not a simplification, it is the only correct answer: spelling
// "last month" as date('now','start of month','-1 month') would make the SQL
// depend on the *database's* clock and timezone, and SQLite's 'now' is UTC
// while the calendar the user means is local. The window arithmetic needs its
// own dialect vocabulary entry, which no target declares yet — so it stays on
// the executor's side of the line and the generated SQL stays portable.

// Dialect names the two storage dialects the vocabulary is keyed by. They are
// the PDO driver names `dialectSpelling` already switches on, so a target that
// declares reporting's storage tables serves this package without a second
// spelling axis.
const (
	DialectSQLite = "sqlite"
	DialectMySQL  = "mysql"
)

// Dialects is the closed set of dialects the generator emits, in output order.
var Dialects = []string{DialectSQLite, DialectMySQL}

// SQLVocabulary is everything the generator needs to know about a storage
// engine. It is declared here, as a consumer-side interface, so this package
// holds no engine vocabulary of its own and takes no dependency on the render
// package: `*render/v2.Target` satisfies it as-is.
//
// Every method's contract is the target's, not this package's — the error
// wording, the placeholder names, and the failure-on-absence behaviour are all
// the target vocabulary's existing semantics.
type SQLVocabulary interface {
	// AggregateExpr resolves an aggregate's expression form. {column} is the
	// caller's placeholder for the physical column. A missing entry, or one
	// carrying only the whole-query form, is an error.
	AggregateExpr(agg string) (string, error)
	// AggregateQuery resolves a whole-query aggregate. Placeholders are
	// {column}, {table}, {where}; the result is aliased to _v.
	AggregateQuery(agg string) (string, error)
	// KeyCastExpr resolves how the engine reads a grouping value back as text
	// with NULL collapsed to the empty string. {expr} is the grouped
	// expression.
	KeyCastExpr(dialect string) (string, error)
	// BucketExpr resolves a time-bucket's expression. {col} is the grouped
	// column.
	BucketExpr(bucket, dialect string) (string, error)
	// LinkExpr resolves a row-relative day-span link's correlated predicate.
	// Placeholders: {inner} is the require's date expression, {outer} the
	// query anchor's date expression, {days} the declared day span. A missing
	// kind or dialect arm is an error.
	LinkExpr(kind, dialect string) (string, error)
	// PerAvgQuery resolves a per-reference average's whole-query form: the
	// two-level average that reads one mean per distinct value of a reference
	// column and then the mean of those means. Placeholders: {column} is the
	// aggregated column, {table} the reading table, {where} the statement's
	// predicate conjunction, and {per_column} the reference column the inner
	// query groups by. The result is aliased to _v, like every whole-query
	// form, and the caller renames it.
	//
	// It takes no dialect: the inner AVG … GROUP BY, the outer AVG and the
	// NULL/empty collapse are spelled identically by SQLite and MySQL, exactly
	// as the median's whole-query form is. A spelling that differed per driver
	// would be a dialect-split table instead.
	PerAvgQuery() (string, error)
	// DateDiffDaysExpr resolves the whole-day distance from {start} (the
	// earlier date expression) to {end} (the later). It takes a dialect: the
	// two engines do not share a spelling for the arithmetic, so a missing arm
	// is a build failure rather than a silent fallback that would measure a
	// different span.
	DateDiffDaysExpr(dialect string) (string, error)
}

// SQLFile is one generated statement.
type SQLFile struct {
	// QueryID is the analysis query this statement answers.
	QueryID string `json:"query" yaml:"query"`
	// Dialect is the driver the text is spelled for.
	Dialect string `json:"dialect" yaml:"dialect"`
	// FileName is the artifact's path relative to the output root.
	FileName string `json:"file" yaml:"file"`
	// SQL is the statement, including its generated-file banner and its
	// terminating semicolon.
	SQL string `json:"-" yaml:"-"`
}

// SQLParam is one bound parameter a statement carries.
//
// Every value the query consumes is BOUND, never inlined. That is a security
// property, not a style choice: a declared enum value reaching the SQL text
// verbatim is an injection seam the moment a spec author writes `'); DROP …`.
//
// # A window is two parameters, each carrying ITS OWN bound
//
// The window's two edges are distinct binds: `from` is the opening edge and
// `to` the closing edge, and for a calendar window they are offsets from the
// same anchor but with different offsets (a `period: month` window is
// `{anchor: month}` .. `{anchor: month, months: 1}` before any shift). A single
// shared window value could not describe both, which is why each param now
// carries a resolved Bound. The period/offset arithmetic lives in window.go.
type SQLParam struct {
	Name string `json:"name" yaml:"name"`
	// Kind is the value's type: date, text, number, boolean. It tells the
	// executor how to bind, and it is why the boolean key pair travels as two
	// parameters instead of as a literal pair spelled in this file.
	Kind string `json:"kind" yaml:"kind"`
	// Layout is the storage format the executor uses to materialise Bound
	// (see window.go's LayoutDate / LayoutDateTime). Present on a window
	// parameter; absent on a value parameter, which carries no window.
	Layout string `json:"layout,omitempty" yaml:"layout,omitempty"`
	// Bound is THIS edge's offsets-from-anchor expression. Present on a window
	// parameter; absent on a value parameter.
	Bound *Bound `json:"bound,omitempty" yaml:"bound,omitempty"`
	// Value is the literal the parameter binds, for a filter value or a
	// grouping-key label.
	Value string `json:"value,omitempty" yaml:"value,omitempty"`
}

// Column roles. `dim` is the consumer contract's spelling (cmd/agui-emit's
// schema enumerates exactly dim|measure); a measure keeps its name.
const (
	RoleDim     = "dim"
	RoleMeasure = "measure"
)

// OrderEntry is one query-level sort key: the column to order by and whether
// the direction is descending. It is the contract's `order` element (an ARRAY,
// unlike the spec's closed-set order token).
type OrderEntry struct {
	Name string `json:"name" yaml:"name"`
	Desc bool   `json:"desc,omitempty" yaml:"desc,omitempty"`
}

// Row is one declaration-time closed-set key skeleton: the zero-fill contract's
// per-query `rows` element. A non-empty list means the closure is declared
// (render every key even when the query returned no row for it); absent means
// the closure is whatever the rows observed.
type Row struct {
	Key   string `json:"key" yaml:"key"`
	Label string `json:"label" yaml:"label"`
}

// SQLColumn is one result column, as the manifest describes it.
type SQLColumn struct {
	Name string `json:"name" yaml:"name"`
	// Role is RoleDim or RoleMeasure.
	Role string `json:"role" yaml:"role"`
	// Label is the column's human label. It equals Name: the analysis spec has
	// no column-level label, and the consumer contract's label is what the
	// columns event renders — the column name is the honest label there.
	Label string `json:"label" yaml:"label"`
	// Agg is the declared aggregate, on a measure column only.
	Agg string `json:"agg,omitempty" yaml:"agg,omitempty"`
	// Bucket is the declared time-bucket granularity, on a bucketed dimension
	// column only (empty otherwise).
	Bucket string `json:"bucket,omitempty" yaml:"bucket,omitempty"`
	// Keys is the zero-fill closure: the declared key set a consumer must
	// render even when the query returns no row for it. Present only on a
	// dimension whose key set is declared.
	//
	// This is the column-level form of the same closure the query-level `rows`
	// carries; both are emitted (the query-level form is what the consumer
	// contract reads, the column-level one is this repo's superset).
	Keys []string `json:"keys,omitempty" yaml:"keys,omitempty"`
	// Filter records the measure's scope predicates, verbatim, so a consumer
	// can explain a number without re-reading the spec.
	Filter []Predicate `json:"filter,omitempty" yaml:"filter,omitempty"`
}

// SQLQuery is one query's manifest entry.
type SQLQuery struct {
	ID    string `json:"id" yaml:"id"`
	Label string `json:"label,omitempty" yaml:"label,omitempty"`
	// File is the single SQL artifact path the consumer contract names. The
	// contract declares ONE statement per query, so the path is dialect-free
	// (`sql/<id>.sql`). This repo emits one statement per dialect, so Files
	// below carries the per-dialect paths that superset needs; File is the
	// contract's single-file spelling.
	File string `json:"file" yaml:"file"`
	// Entity is the declared entity the statement reads.
	Entity string `json:"entity" yaml:"entity"`
	// Table is its physical table.
	Table string `json:"table" yaml:"table"`
	// Subject is the role this statement was compiled for. It travels in the
	// manifest because the statement is only correct for that role: the
	// authorization pass shaped which columns exist at all.
	Subject string `json:"subject" yaml:"subject"`
	// Files maps each dialect to its statement path.
	Files map[string]string `json:"files" yaml:"files"`
	// DateColumn is the window-anchor column the two bound parameters bind
	// against. It is the resolved DateField, so a consumer never re-derives
	// "no date_field means created_at".
	DateColumn string `json:"date_column" yaml:"date_column"`
	// Columns is the result column set, dimensions first.
	Columns []SQLColumn `json:"columns" yaml:"columns"`
	// Params is the bound-parameter set, in binding order.
	Params []SQLParam `json:"params,omitempty" yaml:"params,omitempty"`
	// Order restates the compiled ordering as an array of {name,desc} entries,
	// so a consumer need not parse the SQL to learn it. Absent when the query
	// declares no order.
	Order []OrderEntry `json:"order,omitempty" yaml:"order,omitempty"`
	// Limit restates the compiled row cap.
	Limit *int `json:"limit,omitempty" yaml:"limit,omitempty"`
	// Rows is the query-level zero-fill skeleton, projected from the first (and
	// only) dimension's declared closed set. Absent when that dimension has no
	// declared set (a bucket, or a plain/via string key).
	Rows []Row `json:"rows,omitempty" yaml:"rows,omitempty"`
	// Generated marks a compiler-derived query (a compare baseline twin), and
	// CompareOf names the query it was derived from. They are the consumer
	// contract's `generated` / `compare_of` keys (cmd/agui-emit/
	// analytics.schema.json:64-72), carried verbatim from the IR so the
	// manifest states the pair the same way the IR does. Both stay absent on an
	// authored query (omitempty), which is what keeps a main query's entry
	// byte-identical to one compiled before compare lowered to a sibling.
	Generated bool   `json:"generated,omitempty" yaml:"generated,omitempty"`
	CompareOf string `json:"compare_of,omitempty" yaml:"compare_of,omitempty"`
}

// SQLManifest is the whole generated artifact set: analytics.json.
type SQLManifest struct {
	App     string `json:"app" yaml:"app"`
	Version string `json:"spec_version" yaml:"spec_version"`
	Subject string `json:"subject" yaml:"subject"`
	// Dialects are the drivers every statement was emitted for.
	Dialects []string    `json:"dialects" yaml:"dialects"`
	Queries  []SQLQuery  `json:"queries" yaml:"queries"`
	Rejected []Rejection `json:"rejected_fields,omitempty" yaml:"rejected_fields,omitempty"`
}

// SQLFileName is the artifact path of one statement. The dialect is part of
// the name because both dialects of a query are emitted side by side: one file
// holding two mutually exclusive statements would be unrunnable.
func SQLFileName(queryID, dialect string) string {
	return "sql/" + queryID + "." + dialect + ".sql"
}

// ManifestFileName is the dialect-free statement path the consumer contract
// names as a query's `file`.
//
// This repo emits one statement per dialect (SQLFileName), so this form does
// not itself exist on disk — it is the contract's single-file spelling, and the
// per-dialect paths travel in the superset `files` map beside it.
func ManifestFileName(queryID string) string {
	return "sql/" + queryID + ".sql"
}

// safeQueryID reports whether a query id may become a file name.
//
// This is a containment check at a system boundary, not a naming style rule.
// The id is author-supplied and the artifact path is derived from it, so an id
// carrying a separator would let a spec write outside the output root — the
// same class of hole as inlining a value into the statement text. The pattern
// layer's identifier rule is the first line of defence; this is the one that
// holds even when that rule is loosened or a caller hands the IR a name the
// validator never saw.
func safeQueryID(id string) bool {
	if id == "" || id == "." || id == ".." {
		return false
	}
	if strings.ContainsAny(id, `/\`) {
		return false
	}
	// A name that is all dots would still collapse to something else once the
	// filesystem normalises it.
	return strings.Trim(id, ".") != ""
}

// GenerateSQL renders every compiled query into one statement per dialect.
//
// It takes the compiled IR and a storage vocabulary, and nothing else. That is
// deliberate: the IR already carries the resolved tables, joins, keys and
// filters, so a generator that also took the snapshot or the spec document
// would be free to re-derive a fact the compile already decided — and a
// lowering that answers a different question than the one that was authorized
// is precisely the defect this layer must not be able to introduce.
//
// It refuses a failed compile outright. That is the fail-closed seam for the
// authorization story: a refused field is dropped from the IR rather than
// blanked, so "generate from a failed compile" would emit a statement that
// silently answers a different question than the spec asked — fewer columns,
// no error. Refusing here means the only way to get SQL out of this function
// is a compile whose every field was authorized.
//
// It is the artifacts-only view of GenerateArtifacts, kept so a caller that
// wants nothing but the statements does not have to name a value it ignores.
func GenerateSQL(res *CompileResult, vocab SQLVocabulary) ([]SQLFile, *SQLManifest, error) {
	files, man, _, err := GenerateArtifacts(res, vocab)
	return files, man, err
}

// GenerateArtifacts renders the statements, the manifest and the slot list in
// one pass over the same builder.
//
// They come out of ONE function on purpose. The slot list names tokens that
// exist only inside the statement text, so a second pass over the IR — however
// careful — could name a token the text does not carry, and the host has no
// way to detect that: it would substitute into a position that is not there.
// Producing all three from one build makes that class of drift unrepresentable.
func GenerateArtifacts(res *CompileResult, vocab SQLVocabulary) ([]SQLFile, *SQLManifest, *SlotsManifest, error) {
	if res == nil || res.IR == nil {
		return nil, nil, nil, fmt.Errorf("generate sql: no compiled analysis IR")
	}
	if vocab == nil {
		return nil, nil, nil, fmt.Errorf("generate sql: no storage vocabulary supplied")
	}
	if res.Failed() {
		return nil, nil, nil, fmt.Errorf("generate sql: compile failed with %d diagnostic(s) and %d refused field(s); "+
			"no statement may be emitted from a failed compile", len(res.Diagnostics), len(res.Rejected))
	}

	man := &SQLManifest{
		App:      res.IR.App,
		Version:  res.IR.Version,
		Subject:  res.IR.Subject,
		Dialects: append([]string(nil), Dialects...),
		Rejected: res.Rejected,
	}
	slots := &SlotsManifest{
		App:           res.IR.App,
		SchemaVersion: ArtifactSchemaVersion,
		Queries:       []QuerySlots{},
	}
	var files []SQLFile
	for i := range res.IR.Queries {
		q := &res.IR.Queries[i]
		entry, qfiles, qslots, err := generateQuery(q, vocab)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("query %s: %w", q.ID, err)
		}
		man.Queries = append(man.Queries, entry)
		files = append(files, qfiles...)
		slots.Queries = append(slots.Queries, QuerySlots{
			QueryID:  q.ID,
			Dialects: append([]string(nil), Dialects...),
			Slots:    qslots,
		})
	}
	// Sorted by query id so two compiles of one spec emit byte-identical
	// files. The IR's own order is main-then-twin and would move the moment a
	// query is inserted; the manifest keeps that order because a consumer
	// reads it as a sequence, while this file is a lookup keyed by query id.
	sort.Slice(slots.Queries, func(i, j int) bool {
		return slots.Queries[i].QueryID < slots.Queries[j].QueryID
	})
	return files, man, slots, nil
}

// generateQuery renders one query in every dialect.
func generateQuery(q *QueryIR, vocab SQLVocabulary) (SQLQuery, []SQLFile, []Slot, error) {
	if !safeQueryID(q.ID) {
		return SQLQuery{}, nil, nil, fmt.Errorf(
			"query id %q cannot become an artifact file name; an id carrying a path separator "+
				"would write outside the output root", q.ID)
	}
	// A compare request is NOT handled here. It was lowered one layer up —
	// compile.Compile emits the baseline as a sibling QueryIR with its own
	// shifted window and its own Generated/CompareOf markers — so by the time a
	// query reaches this generator the comparison is already materialized: the
	// main query renders as the ordinary query it always was (its Compare is
	// inert here) and the twin renders from its own pre-shifted window. Doing
	// the shift here instead would put the baseline arithmetic in a second
	// place, which is the drift D-26 ② was written to prevent.

	entry := SQLQuery{
		ID:         q.ID,
		Label:      q.Label,
		File:       ManifestFileName(q.ID),
		Entity:     q.Entity,
		Table:      q.Table,
		Subject:    q.Subject,
		Files:      map[string]string{},
		DateColumn: q.DateField,
		Limit:      q.Limit,
		Generated:  q.Generated,
		CompareOf:  q.CompareOf,
	}

	var out []SQLFile
	var entrySlots []Slot
	haveSlots := false
	for _, dialect := range Dialects {
		b := &sqlBuilder{dialect: dialect, vocab: vocab}
		if err := b.build(q); err != nil {
			return SQLQuery{}, nil, nil, err
		}
		name := SQLFileName(q.ID, dialect)
		out = append(out, SQLFile{
			QueryID: q.ID, Dialect: dialect, FileName: name, SQL: b.text(q.ID),
		})
		entry.Files[dialect] = name
		// The manifest describes the query once. The parameter set is
		// dialect-independent by construction — every value is bound and every
		// window is two parameters — so the first dialect's builder already
		// produced the authoritative list. It is still cross-checked below
		// rather than trusted, because a future dialect-specific parameter
		// would otherwise make analytics.json describe only the first dialect.
		if len(entry.Params) == 0 {
			entry.Params = b.params
		}
		// The predicate holes travel the same way and for the same reason. A
		// hole is a named token inside the statement text, so two dialects
		// that disagreed about it would emit two statements whose holes a host
		// could not resolve from one slot list — the mismatch is refused
		// rather than recorded, because a slot manifest that describes only
		// the first dialect is worse than none.
		if !haveSlots {
			entrySlots, haveSlots = b.slots, true
			continue
		}
		if !slotsEqual(entrySlots, b.slots) {
			return SQLQuery{}, nil, nil, fmt.Errorf(
				"query %s: the %s and %s statements carry different predicate holes; "+
					"a slot list that describes one dialect cannot be handed to the host", q.ID, Dialects[0], dialect)
		}
	}
	if entry.Params == nil {
		entry.Params = []SQLParam{}
	}
	entry.Columns = columnsOf(q)
	entry.Order = orderEntriesOf(q)
	entry.Rows = rowsOf(q)
	return entry, out, entrySlots, nil
}

// slotsEqual reports whether two dialects of one query left the SAME holes, in
// the same order, for the same entities.
func slotsEqual(a, b []Slot) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// columnsOf describes the result column set, its labels, buckets and zero-fill
// closures.
func columnsOf(q *QueryIR) []SQLColumn {
	out := make([]SQLColumn, 0, len(q.Dims)+len(q.Measure))
	for _, d := range q.Dims {
		out = append(out, SQLColumn{
			Name:   d.Name,
			Role:   RoleDim,
			Label:  d.Name,
			Bucket: d.Bucket,
			Keys:   d.Keys,
		})
	}
	for _, m := range q.Measure {
		out = append(out, SQLColumn{
			Name:   m.Name,
			Role:   RoleMeasure,
			Label:  m.Name,
			Agg:    m.Agg,
			Filter: m.Filter,
		})
	}
	if out == nil {
		return []SQLColumn{}
	}
	return out
}

// orderEntriesOf projects the compiled order key into the manifest's order
// array. It mirrors sc-mini's projectOrder: value_* names the first measure,
// key_* names the first dimension's result name, and desc is true for the
// *_desc keys. An order naming a column the query does not declare yields no
// entry — the SQL layer refuses that declaration with its own error, so this
// projection must not invent a name for it.
func orderEntriesOf(q *QueryIR) []OrderEntry {
	if q.Order == "" {
		return nil
	}
	desc := q.Order == OrderValueDesc || q.Order == OrderKeyDesc
	var name string
	switch q.Order {
	case OrderValueAsc, OrderValueDesc:
		name = firstMeasure(q)
	case OrderKeyAsc, OrderKeyDesc:
		name = firstDimension(q)
	}
	if name == "" {
		return nil
	}
	return []OrderEntry{{Name: name, Desc: desc}}
}

// rowsOf projects the query-level zero-fill skeleton from the first (and only)
// dimension.
//
// The rule is sc-mini's dimensionRowsForDim / closedSetRows (pass/analytics.go):
// take dims[0]'s declared enum/boolean closed set, and label each key with the
// key itself. A bucket dimension has no declared set (its keys are a temporal
// series the window enumerates), and a dimension with no declared set (a plain
// or via string key) yields nothing — in both cases the closure is whatever the
// rows observed.
func rowsOf(q *QueryIR) []Row {
	if len(q.Dims) == 0 {
		return nil
	}
	d := q.Dims[0]
	if d.Bucket != "" || len(d.Keys) == 0 {
		return nil
	}
	out := make([]Row, 0, len(d.Keys))
	for _, k := range d.Keys {
		out = append(out, Row{Key: k, Label: k})
	}
	return out
}

// sqlBuilder composes one statement in one dialect.
type sqlBuilder struct {
	dialect string
	vocab   SQLVocabulary
	// table is the statement's own FROM table. A measure and a measure-scope
	// filter both read it, so both are qualified by it — unqualified, a
	// measure would be ambiguous the moment a via dimension put a column of
	// the same name on the joined table.
	table    string
	params   []SQLParam
	valueSeq int
	// afterFrom is a clause emitted between the FROM table and the via LEFT
	// JOINs. A duration measure fills it with its INNER JOIN against the
	// grouped MIN(date) subquery, matching sc-mini's AfterFrom slot (the join
	// is part of the FROM clause, not a WHERE term).
	afterFrom string
	// body is the statement text without the banner or the terminator, so the
	// whole-query aggregate form can substitute it whole.
	body string
	// groups accumulates the GROUP BY expressions in declaration order.
	groups []string
	// slots accumulates the predicate holes this statement carries, in the
	// order the text mentions them (see authSlot). They are recorded here
	// rather than derived afterwards because the hole IS the token: a slot
	// list computed from anything but the statement it belongs to could name
	// a token the text does not carry, which is the one failure the host has
	// no way to detect.
	slots []Slot
	// authSeq numbers the holes within this statement, from 0. It is reset by
	// construction — one builder renders one statement — and it is what makes
	// the tokens dialect-independent: both dialects walk the same predicate
	// construction order, so both see :scc_auth_0 first.
	authSeq int
}

// authSlot records one predicate hole and returns the token that stands for
// it in the statement text.
//
// The token is a NAMED PARAMETER (`:scc_auth_<n>`), the same lexical class as
// the window's `:from` / `:to`. That is deliberate: it is a placeholder an
// executor already knows how to find, and it is NOT a bound value — it never
// enters the manifest's params list, because what the host substitutes at the
// hole is a SQL FRAGMENT (a predicate), not a value to bind.
//
// entity is the scanned entity the hole belongs to and alias the relation the
// fragment must qualify its columns with: the physical table for the query's
// own FROM, the require's alias inside an EXISTS. Both travel into the slot
// manifest so the host never has to parse the statement to learn whose rows
// the hole gates.
func (b *sqlBuilder) authSlot(entity, alias string) string {
	token := fmt.Sprintf(":%s%d", authSlotPrefix, b.authSeq)
	b.authSeq++
	b.slots = append(b.slots, Slot{
		Token:    token,
		Entity:   entity,
		Alias:    alias,
		Required: true,
	})
	return token
}

// param records one bound parameter and returns its placeholder.
func (b *sqlBuilder) param(p SQLParam) string {
	b.params = append(b.params, p)
	return ":" + p.Name
}

// value binds one declared filter value. Values are never inlined into the
// statement text — see SQLParam's doc.
func (b *sqlBuilder) value(kind, v string) string {
	name := fmt.Sprintf("p%d", b.valueSeq)
	b.valueSeq++
	return b.param(SQLParam{Name: name, Kind: kind, Value: v})
}

// windowPredicates binds a window's two edges and returns the two predicates.
//
// A date's text form is deliberately not recorded here: it is the engine's
// business and the executor already owns it. What the manifest records is
// WHICH bound each edge is — the resolved offsets-from-anchor (window.go),
// separately for from and to — plus the layout the executor materialises it in.
//
// anchorKind is the anchor column's BIR temporal type (QueryIR.DateFieldKind),
// resolved at compile time. `datetime` widens both the Layout and the Kind from
// the date defaults (window.go's paramLayout); an empty kind — a system anchor,
// which has no declared type — keeps the historical date behaviour.
func (b *sqlBuilder) windowPredicates(col string, win *WindowIR, anchorKind string) []string {
	from, to := windowBounds(win)
	kind := anchorKind
	if kind == "" {
		kind = "date"
	}
	layout := paramLayout(kind)
	fromParam := b.param(SQLParam{Name: "from", Kind: kind, Layout: layout, Bound: &from})
	toParam := b.param(SQLParam{Name: "to", Kind: kind, Layout: layout, Bound: &to})
	return []string{col + " >= " + fromParam, col + " < " + toParam}
}

// text renders the finished statement: the generated-file banner, then the
// body, then the terminating semicolon.
//
// The banner is not decoration. A generated artifact that looks hand-written
// is an artifact someone will hand-edit, and the next compile will overwrite
// the edit silently — so the file says, in its own first line, that it is not
// the place to fix a wrong number.
func (b *sqlBuilder) text(queryID string) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "-- id: %s  (generated — do not edit)\n", queryID)
	sb.WriteString(b.body)
	sb.WriteString(";\n")
	return sb.String()
}

// body accumulates the statement without the banner or the terminator, so the
// whole-query aggregate form can substitute it whole.
func (b *sqlBuilder) build(q *QueryIR) error {
	b.table = q.Table
	// A per-reference average owns the statement: its inner GROUP BY cannot be
	// an expression over an outer FROM clause, so it composes its own FROM
	// (the inner subquery) and cannot share a statement with any other column.
	//
	// The validator rules on `per`'s dimensions and agg but NOT on how many
	// measures the query declares (analysis.validateMeasurePer), so a per
	// measure beside a sibling is a legal declaration that reaches here. It
	// must fail closed rather than lower only the per measure: that would drop
	// the sibling from a statement the manifest still describes.
	for _, m := range q.Measure {
		if m.Per == "" {
			continue
		}
		if len(q.Measure) != 1 {
			return unloweredRefusal("PRES-064", measureSpecPath(q, m)+".per", fmt.Sprintf(
				"measure %s declares per %q beside %d other measure(s); a per-reference "+
					"average owns its statement and cannot share one",
				m.Name, m.Per, len(q.Measure)-1))
		}
		return b.buildPerAvg(q, m)
	}
	// A duration measure reads a grouped MIN(date) subquery, so it too owns
	// the statement's FROM. It goes BEFORE the whole-query loop because a
	// median duration is a whole-query form the generic aggregate vocabulary
	// cannot spell (its median reads a JOINed table, not the plain one). The
	// same fail-closed rule as `per` applies: the validator does not bound how
	// many measures the query declares, so a duration beside a sibling is a
	// legal declaration that must be refused rather than lowered while
	// silently dropping the sibling.
	for _, m := range q.Measure {
		if m.Duration == nil {
			continue
		}
		if len(q.Measure) != 1 {
			return unloweredRefusal("PRES-066", measureSpecPath(q, m)+".duration", fmt.Sprintf(
				"measure %s declares duration beside %d other measure(s); a duration "+
					"measure owns its statement and cannot share one",
				m.Name, len(q.Measure)-1))
		}
		return b.buildDuration(q, m)
	}
	// A whole-query aggregate owns the statement: it composes its own FROM.
	for _, m := range q.Measure {
		if queryForm(b.vocab, m.Agg) {
			return b.buildWholeQuery(q, m)
		}
	}
	return b.buildComposed(q)
}

// unloweredRefusal builds the error for a LEGAL declaration this generator
// cannot lower — one the validator accepts but that would force a statement
// answering a different question than the spec asked.
//
// It carries a REGISTERED diagnostic code rather than a bare error, because a
// refusal a caller can only recognise by parsing its prose is a refusal the
// caller cannot assert on. The two codes it takes are the shapes' own:
// PRES-064 (a per measure illegal for the query shape) and PRES-066 (a
// duration measure illegal) — the same numbers the validator raises for the
// sibling rules of each shape, reused here rather than duplicated, so a spec
// author who reads the code sees one meaning for one mistake. The code's
// severity comes from the registry (pres), so it stays the one place that
// decides it.
//
// The message is kept verbatim in the diagnostic: the code says which shape
// was refused, the message says WHY (which sibling, and that the measure owns
// its statement) — a code alone would send the reader to the table.
//
// location is the spec path of the offending measure (see measureSpecPath),
// filled so the refusal is LOCATABLE and not merely assertable: a code the
// caller can switch on still sends the author to a path to fix, and an empty
// location leaves them to grep the spec for the measure name.
func unloweredRefusal(code, location, message string) error {
	return &diagnostic.Error{Diagnostics: []diagnostic.Diagnostic{pres(code, location, message)}}
}

// measureSpecPath renders the spec path of a compiled measure, for use as a
// diagnostic location.
//
// The generator reaches a measure through the compiled IR, which carries no
// path, so it rebuilds the VERY path the validator already uses for its own
// measure diagnostics — `queries[<id>]` (validate.go:50) plus
// `.measures[<name>]` (validate.go:409) — rather than minting a second,
// generator-only path syntax a spec author would have to learn. The two forms
// are kept identical on purpose: a refusal here and a refusal at validate time
// for the same measure must point the author at the same spot in the document.
//
// QueryIR.ID is the declared query's own id (compile.go:369), so `queries[<id>]`
// is the author's spelling, never a synthetic index. An empty id never reaches
// here — GenerateSQL rejects it earlier (generateQuery's safeQueryID guard).
func measureSpecPath(q *QueryIR, m MeasureIR) string {
	return "queries[" + q.ID + "].measures[" + m.Name + "]"
}

// queryForm reports whether an aggregate is spelled as a whole statement
// rather than as an expression. It is discovered by asking the vocabulary —
// never by comparing the agg name against a Go-side list, which would be a
// second copy of the aggregate closed set.
func queryForm(vocab SQLVocabulary, agg string) bool {
	if _, err := vocab.AggregateExpr(agg); err == nil {
		return false
	}
	_, err := vocab.AggregateQuery(agg)
	return err == nil
}

// buildWholeQuery emits an aggregate that owns its statement.
//
// The query form is a COMPLETE statement — SELECT, FROM, WHERE and all — so
// it is wrapped rather than concatenated: wrapping needs no surgery on the
// template's own aliases, which a string replacement would get wrong the
// moment a template aliased an inner column `_v` too.
//
// {where} must always be non-empty for the substitution to be total, so a
// query with no predicate contributes a tautology instead of leaving the
// placeholder behind.
func (b *sqlBuilder) buildWholeQuery(q *QueryIR, m MeasureIR) error {
	tmpl, err := b.vocab.AggregateQuery(m.Agg)
	if err != nil {
		return fmt.Errorf("measure %s: %w", m.Name, err)
	}
	preds, err := b.predicates(q)
	if err != nil {
		return err
	}
	if len(preds) == 0 {
		preds = []string{"1 = 1"}
	}
	sql := tmpl
	sql = strings.ReplaceAll(sql, "{where}", strings.Join(preds, " AND "))
	sql = strings.ReplaceAll(sql, "{table}", q.Table)
	// The column is the RESOLVED physical column, never the spec's logical
	// field name — see MeasureIR.Column. The renderer has no snapshot, so it
	// can only read the resolution the compile already made.
	sql = strings.ReplaceAll(sql, "{column}", columnRef(q.Table, m.Column))
	// The query form's contract is that it yields exactly one column, aliased
	// _v. Naming it here is what makes the statement's result column set agree
	// with the manifest's — a template that dropped the alias would produce a
	// statement the manifest describes but the caller cannot read.
	b.body = "SELECT _q._v AS " + m.Name + "\nFROM (\n" + sql + "\n) AS _q"
	return nil
}

// buildPerAvg emits a per-reference average: the whole-query form that reads
// one mean per distinct value of a reference column and then the mean of those
// means.
//
// The statement's two-level shape is the vocabulary's, not this file's: this
// substitutes the four placeholders and wraps the aliased result under the
// measure's name, exactly as buildWholeQuery does for a whole-query aggregate.
// What this file contributes is the STRUCTURE — which expressions fill the
// placeholders — and the two that carry a decision are:
//
//   - {where} is the statement's whole predicate set (window + correlated
//     requires), and it lands INSIDE the inner query. That is the point: the
//     mean is per distinct reference value WITHIN the window, not across the
//     whole table, so a window that filtered the outer query instead would
//     return a mean of per-reference means computed over every row.
//   - {column} carries the measure's scope filter, folded into a guarded
//     expression the same way an expression-form measure folds it (see
//     measure). A filter scopes the inner average, not which groups exist, so
//     it is a CASE guard inside the aggregate, never a WHERE term.
//
// The {per_column} placeholder is the resolved physical reference column
// (MeasureIR.PerColumn), never the spec's logical field name — the renderer has
// no snapshot, so it can only read the resolution the compile already made.
func (b *sqlBuilder) buildPerAvg(q *QueryIR, m MeasureIR) error {
	tmpl, err := b.vocab.PerAvgQuery()
	if err != nil {
		return fmt.Errorf("measure %s: %w", m.Name, err)
	}
	preds, err := b.predicates(q)
	if err != nil {
		return err
	}
	if len(preds) == 0 {
		preds = []string{"1 = 1"}
	}
	column := columnRef(q.Table, m.Column)
	if len(m.Filter) > 0 {
		guard, gerr := b.filterGuard(m)
		if gerr != nil {
			return gerr
		}
		column = "CASE WHEN " + guard + " THEN " + column + " END"
	}
	sql := tmpl
	sql = strings.ReplaceAll(sql, "{where}", strings.Join(preds, " AND "))
	sql = strings.ReplaceAll(sql, "{table}", q.Table)
	sql = strings.ReplaceAll(sql, "{column}", column)
	sql = strings.ReplaceAll(sql, "{per_column}", columnRef(q.Table, m.PerColumn))
	b.body = "SELECT _q._v AS " + m.Name + "\nFROM (\n" + sql + "\n) AS _q"
	// A scalar query yields one row; a declared limit is honoured as the
	// author's cap on that row, matching sc-mini's own per-avg statements
	// (their exemplars declare limit: 1 and their SQL carries LIMIT 1). An
	// order is not emitted: a single-row scalar has nothing to order, and
	// sc-mini's per-avg statement carries none either.
	if q.Limit != nil {
		b.body += "\nLIMIT " + fmt.Sprint(*q.Limit)
	}
	return nil
}

// buildDuration emits a duration measure: the day span from a correlated
// entity's picked date (its MIN) to a temporal field on the query entity.
//
// The statement's shape is sc-mini's (render/pipeline/analytics.go:242-299):
// an INNER JOIN against a subquery that groups the correlated entity by the
// shared reference column and takes MIN(date), then either
//
//   - the expression form (avg): the target's own `avg` expression over the
//     day diff, composed into the ordinary SELECT … GROUP BY (buildComposed
//     emits the JOIN through afterFrom); or
//   - the whole-query form (median): the target's median query wrapped around
//     the JOINed table, its value aliased to _v, exactly as buildWholeQuery
//     wraps a scalar median.
//
// The JOIN is an INNER one, and that is a SEMANTIC choice, not a style one: a
// query row whose correlated entity has NO row is DROPPED, so the aggregate's
// denominator is the rows that have a correlated row, never every row. A LEFT
// JOIN would admit an unmatched row (whose span is NULL) and answer a
// different question for the same declaration.
//
// What this file spells is SQL's own structure — INNER JOIN, the subquery, the
// outer aggregate's shape. The engine-specific day arithmetic arrives through
// the vocabulary (DateDiffDaysExpr), so this file names no date function.
func (b *sqlBuilder) buildDuration(q *QueryIR, m MeasureIR) error {
	join := b.durationJoin(m.Duration)
	if _, err := b.vocab.AggregateExpr(m.Agg); err == nil {
		// An expression-form aggregate (avg) folds into the composed SELECT.
		b.afterFrom = join
		return b.buildComposed(q)
	}
	tmpl, err := b.vocab.AggregateQuery(m.Agg)
	if err != nil {
		return fmt.Errorf("measure %s: %w", m.Name, err)
	}
	diff, err := b.durationDiff(m.Duration)
	if err != nil {
		return fmt.Errorf("measure %s: %w", m.Name, err)
	}
	preds, err := b.predicates(q)
	if err != nil {
		return err
	}
	if len(preds) == 0 {
		preds = []string{"1 = 1"}
	}
	sql := tmpl
	sql = strings.ReplaceAll(sql, "{where}", strings.Join(preds, " AND "))
	// The whole-query form's FROM is the query table AND the grouped MIN(date)
	// join: the day diff references both, so both must be in scope.
	sql = strings.ReplaceAll(sql, "{table}", q.Table+"\n"+join)
	sql = strings.ReplaceAll(sql, "{column}", diff)
	b.body = "SELECT _q._v AS " + m.Name + "\nFROM (\n" + sql + "\n) AS _q"
	return nil
}

// durationJoin spells the correlated MIN(date) join. It mirrors sc-mini's
// joinSQL byte for byte (render/pipeline/analytics.go:258-262): the subquery
// groups the correlated table by the shared reference column and takes the
// MIN of its date column, and the outer ON joins the two foreign keys. Both
// sides of the ON are the SAME physical column, because both entities carry
// the reference and so both resolve it to the same foreign key.
func (b *sqlBuilder) durationJoin(d *DurationIR) string {
	return fmt.Sprintf(
		"INNER JOIN (\n  SELECT %s, MIN(%s) AS first_on\n  FROM %s\n  GROUP BY %s\n) AS %s ON %s.%s = %s.%s",
		d.CorrelateColumn, d.FromDateColumn, d.SubqueryTable, d.CorrelateColumn,
		d.JoinAlias, d.JoinAlias, d.CorrelateColumn, b.table, d.CorrelateColumn,
	)
}

// durationDiff spells the day span: {start} is the join alias's MIN(dated
// column) (the earliest correlated date) and {end} the query table's to_column.
// The arithmetic itself is the vocabulary's, one arm per dialect.
func (b *sqlBuilder) durationDiff(d *DurationIR) (string, error) {
	tmpl, err := b.vocab.DateDiffDaysExpr(b.dialect)
	if err != nil {
		return "", err
	}
	s := strings.ReplaceAll(tmpl, "{start}", columnRef(d.JoinAlias, "first_on"))
	s = strings.ReplaceAll(s, "{end}", columnRef(b.table, d.ToColumn))
	return s, nil
}

// buildComposed emits the ordinary SELECT / FROM / [JOIN] / WHERE / GROUP BY /
// ORDER BY / LIMIT form.
func (b *sqlBuilder) buildComposed(q *QueryIR) error {
	var sb strings.Builder
	sb.WriteString("SELECT\n")

	cols := make([]string, 0, len(q.Dims)+len(q.Measure))
	for _, d := range q.Dims {
		keyExpr, err := b.dimension(d, q)
		if err != nil {
			return err
		}
		cols = append(cols, keyExpr+" AS "+d.Name)
		b.groups = append(b.groups, keyExpr)
	}
	for _, m := range q.Measure {
		expr, err := b.measure(m)
		if err != nil {
			return err
		}
		cols = append(cols, expr+" AS "+m.Name)
	}
	for i, c := range cols {
		if i > 0 {
			sb.WriteString(",\n")
		}
		sb.WriteString("       " + c)
	}

	sb.WriteString("\nFROM " + q.Table)
	// A duration measure contributes its INNER JOIN here, between the FROM
	// table and the via LEFT JOINs — sc-mini's AfterFrom slot. The join is
	// part of the FROM clause, so it must precede WHERE and GROUP BY.
	if b.afterFrom != "" {
		sb.WriteString("\n" + b.afterFrom)
	}
	// Unreachable in committed artifacts (D-39, 2026-10-15).
	// Dims[].Jumps is filled only by viaJumps, and every resolvable via
	// chain is refused with PRES-047 before SQL is written. The loop stays
	// so a later slice can put an auth hole on JOIN ... ON and compile
	// these hops again. Do not delete it while that refusal is temporary.
	for _, d := range q.Dims {
		for _, j := range d.Jumps {
			sb.WriteString("\nLEFT JOIN " + j.Table)
			if j.Alias != j.Table {
				sb.WriteString(" AS " + j.Alias)
			}
			sb.WriteString(" ON " + j.On)
		}
	}
	preds, err := b.predicates(q)
	if err != nil {
		return err
	}
	if len(preds) > 0 {
		sb.WriteString("\nWHERE " + strings.Join(preds, " AND "))
	}
	if len(b.groups) > 0 {
		sb.WriteString("\nGROUP BY " + strings.Join(b.groups, ", "))
	}
	if ob, err := b.orderBy(q); err != nil {
		return err
	} else if ob != "" {
		sb.WriteString("\nORDER BY " + ob)
	}
	if q.Limit != nil {
		sb.WriteString("\nLIMIT " + fmt.Sprint(*q.Limit))
	}
	b.body = sb.String()
	return nil
}

// dimension renders a dimension's key expression: the single expression the
// dimension GROUPs BY and is reported under.
//
// Both sides must be the SAME expression — the key cast — not two equivalent
// ones. An engine under ONLY_FULL_GROUP_BY (MySQL 8's default) admits a
// select-list expression only when it is functionally dependent on the GROUP
// BY. Grouping by the raw expression while selecting the key cast would make
// the select list a function of a grouping *expression* rather than of a
// grouping column, which the rule refuses (ERROR 1055) as soon as the grouping
// key is itself an expression — a bucket or a boolean CASE, i.e. every key that
// is not a bare column.
//
// Casting the group key on both sides is also the contract's own meaning: the
// reported key IS the cast key, so the group a raw value lands in is the key it
// is reported under. A NULL raw value therefore belongs in the same group as
// the empty key it surfaces as, instead of in a NULL group the select side then
// re-spells to the same empty key — which would report one key for two groups.
func (b *sqlBuilder) dimension(d DimensionIR, q *QueryIR) (string, error) {
	var expr string
	switch {
	case d.Bucket != "":
		tmpl, terr := b.vocab.BucketExpr(d.Bucket, b.dialect)
		if terr != nil {
			return "", fmt.Errorf("dimension %s: %w", d.Name, terr)
		}
		expr = strings.ReplaceAll(tmpl, "{col}", columnRef(d.Host, d.Field))
	case d.Boolean:
		// A boolean reads back as its declared label pair rather than as the
		// engine's truth value, so the same key means the same thing on both
		// dialects. The labels travel as bound parameters rather than as a
		// literal pair spelled here.
		truthy := b.param(SQLParam{Name: "k_true", Kind: "text", Value: BooleanKeyLabels[1]})
		falsy := b.param(SQLParam{Name: "k_false", Kind: "text", Value: BooleanKeyLabels[0]})
		expr = "CASE WHEN " + columnRef(d.Owner, d.Field) + " THEN " + truthy + " ELSE " + falsy + " END"
	default:
		expr = columnRef(d.Owner, d.Field)
	}
	keyCast, err := b.vocab.KeyCastExpr(b.dialect)
	if err != nil {
		return "", fmt.Errorf("dimension %s: %w", d.Name, err)
	}
	return strings.ReplaceAll(keyCast, "{expr}", expr), nil
}

// measure renders one aggregate column, with its scope filter folded in.
//
// The filter is folded into the aggregate as a guarded expression rather than
// moved into WHERE, because WHERE would restrict the whole statement and the
// filter scopes exactly one column: a statement that dropped the WHERE guard
// would return a different total for the unfiltered columns beside it.
func (b *sqlBuilder) measure(m MeasureIR) (string, error) {
	if m.Duration != nil {
		return b.durationMeasureExpr(m)
	}
	tmpl, err := b.vocab.AggregateExpr(m.Agg)
	if err != nil {
		return "", fmt.Errorf("measure %s: %w", m.Name, err)
	}
	if len(m.Filter) == 0 {
		// count declares no column: COUNT(*) reads rows, not a field.
		return strings.ReplaceAll(tmpl, "{column}", columnRef(b.table, m.Column)), nil
	}
	guard, err := b.filterGuard(m)
	if err != nil {
		return "", err
	}
	// A count has no column to guard, so the guarded form counts a literal 1
	// per surviving row. That is routed through the target's own `sum`
	// expression: SUM(CASE WHEN p THEN 1 ELSE 0 END) is the portable spelling
	// of a filtered count, and asking the target how it spells `sum` keeps
	// this file free of an aggregate spelling.
	if m.Column == "" {
		if tmpl, err = b.vocab.AggregateExpr("sum"); err != nil {
			return "", fmt.Errorf("measure %s: filtered count needs the storage aggregate \"sum\": %w", m.Name, err)
		}
		return strings.ReplaceAll(tmpl, "{column}", "CASE WHEN "+guard+" THEN 1 ELSE 0 END"), nil
	}
	// Non-matching rows collapse to NULL rather than to 0. That is not a
	// per-aggregate decision to be spelled here: every aggregate in the
	// reporting closed set already skips NULL — SUM and AVG over an all-NULL
	// group are NULL, and COUNT(DISTINCT …) never counted one — so coalescing
	// to 0 would invent a value the engine deliberately returns as absent.
	guarded := "CASE WHEN " + guard + " THEN " + columnRef(b.table, m.Column) + " END"
	return strings.ReplaceAll(tmpl, "{column}", guarded), nil
}

// durationMeasureExpr renders the expression-form (avg) duration aggregate:
// the target's own `avg` over the day diff, which folds its NULL/empty
// coercion to 0 in — so an empty set collapses to 0 exactly as sc-mini's
// COALESCE(AVG(…), 0) does. The measure's scope filter is never folded in:
// PRES-068 forbids duration alongside filter.
func (b *sqlBuilder) durationMeasureExpr(m MeasureIR) (string, error) {
	tmpl, err := b.vocab.AggregateExpr(m.Agg)
	if err != nil {
		return "", fmt.Errorf("measure %s: %w", m.Name, err)
	}
	diff, err := b.durationDiff(m.Duration)
	if err != nil {
		return "", fmt.Errorf("measure %s: %w", m.Name, err)
	}
	return strings.ReplaceAll(tmpl, "{column}", diff), nil
}

// filterGuard composes a measure's predicates into one boolean expression.
func (b *sqlBuilder) filterGuard(m MeasureIR) (string, error) {
	parts := make([]string, 0, len(m.Filter))
	for _, f := range m.Filter {
		p, err := b.predicate(columnRef(b.table, f.Field), f)
		if err != nil {
			return "", fmt.Errorf("measure %s: %w", m.Name, err)
		}
		parts = append(parts, p)
	}
	return "(" + strings.Join(parts, " AND ") + ")", nil
}

// predicates composes the statement's WHERE: the window edges, then the
// correlated EXISTS clauses, then this statement's own predicate holes.
//
// # The two holes
//
// Every relation the statement SCANS gets exactly one marker — a bare
// `:scc_auth_<n>` token (see authSlot) standing where the host's row-level
// predicate for that relation will be substituted. There are two such
// relations in this lowering:
//
//   - the statement's own FROM table (the query entity), whose token is
//     appended to this function's result and therefore lands in the OUTER
//     WHERE — which, for the whole-query forms, is the template's INNER
//     subquery `WHERE ({where})`, the one place the aggregate's row set is
//     decided;
//   - each correlated EXISTS's inner relation, whose token is appended to that
//     EXISTS's own predicate list and therefore lands INSIDE the subquery's
//     WHERE, beside the correlation condition.
//
// Appending the FROM table's token to the predicate LIST — rather than
// splicing it into the finished text — is what keeps it inside the template:
// `{where}` is substituted with the joined list, so a marker that never
// belonged to the list could not reach the inner subquery at all.
//
// # What is NOT a hole, deliberately
//
// A `JOIN … ON` condition has no predicate table in this IR (JoinIR.On is a
// static string resolved at compile time), so a via hop cannot take a marker.
// Such a query is refused at compile time rather than lowered with an
// unguarded join (see the PRES-047 refusal in validate.go). The duration
// measure's grouped MIN(date) subquery is likewise left unmarked: it is a
// compiler-derived relation, not one the host's row visibility is expressed
// over. Both gaps are registered rather than silent.
//
// Window first, then requires, so the WHERE clause's order is fixed by the
// query's shape rather than by map iteration — two compiles of one spec must
// produce byte-identical text. The bound parameters follow the column order
// instead (dimension, measure, then window), because that is the order the
// statement text mentions them in; the manifest records the binding order, so
// an executor never has to guess which placeholder is which.
//
// A require carries one of three constraints: its own window, a row-relative
// link, or nothing but the correlation. Exactly one reaches the EXISTS body
// beside the correlation condition, so the same require never constrains two
// different edges.
func (b *sqlBuilder) predicates(q *QueryIR) ([]string, error) {
	var out []string
	if q.Window != nil {
		out = append(out, b.windowPredicates(columnRef(q.Table, q.DateField), q.Window, q.DateFieldKind)...)
	}
	for _, r := range q.Requires {
		kw := "EXISTS"
		if r.Not {
			kw = "NOT EXISTS"
		}
		var inner []string
		if r.Window != nil {
			inner = append(inner, b.windowPredicates(r.Alias+"."+r.DateField, r.Window, r.DateFieldKind)...)
		}
		if r.Link != nil {
			lp, err := b.linkPredicate(q, r)
			if err != nil {
				return nil, err
			}
			inner = append(inner, lp)
		}
		inner = append(inner, r.On)
		// The EXISTS reads its own physical table, so it carries its own
		// hole — appended last, which is where the correlation condition
		// already sits. The token is numbered here, so this hole precedes the
		// FROM table's in both the numbering and the text.
		inner = append(inner, b.authSlot(r.Entity, r.Alias))
		out = append(out, kw+" (SELECT 1 FROM "+r.Table+" AS "+r.Alias+
			" WHERE "+strings.Join(inner, " AND ")+")")
	}
	// The statement's own scanned relation. It is appended AFTER the requires
	// so its token numbers after theirs, matching where it appears in the
	// text: the EXISTS clauses are earlier terms of the same WHERE.
	out = append(out, b.authSlot(q.Entity, q.Table))
	return out, nil
}

// linkPredicate spells one require's row-relative day-span constraint.
//
// The two date expressions are the require's own anchor ({inner}, qualified by
// the require's alias) and the query's anchor ({outer}, qualified by the query
// table); the span is the declared day count. The predicate's shape — a
// half-open interval, upper edge exclusive — is the vocabulary's, not this
// file's: this only substitutes the three placeholders, so no engine word for
// the arithmetic is spelled here.
func (b *sqlBuilder) linkPredicate(q *QueryIR, r RequireIR) (string, error) {
	tmpl, err := b.vocab.LinkExpr(r.Link.Kind, b.dialect)
	if err != nil {
		return "", fmt.Errorf("require on %s: %w", r.Entity, err)
	}
	s := strings.ReplaceAll(tmpl, "{inner}", columnRef(r.Alias, r.Link.Field))
	s = strings.ReplaceAll(s, "{outer}", columnRef(q.Table, q.DateField))
	s = strings.ReplaceAll(s, "{days}", fmt.Sprint(r.Link.Days))
	return s, nil
}

// orderBy spells the ordering. The order key names a column, and the column it
// names is the result column — so it is validated against the result set
// rather than trusted, because an ORDER BY on a name the SELECT does not
// produce is a statement the engines disagree about.
func (b *sqlBuilder) orderBy(q *QueryIR) (string, error) {
	var col, dir string
	switch q.Order {
	case "":
		return "", nil
	case OrderValueAsc:
		col, dir = firstMeasure(q), "ASC"
	case OrderValueDesc:
		col, dir = firstMeasure(q), "DESC"
	case OrderKeyAsc:
		col, dir = firstDimension(q), "ASC"
	case OrderKeyDesc:
		col, dir = firstDimension(q), "DESC"
	default:
		return "", fmt.Errorf("order %q is outside the closed set %v", q.Order, Orders)
	}
	if col == "" {
		return "", fmt.Errorf("order %q needs a %s column, which this query does not declare",
			q.Order, map[string]string{OrderValueAsc: "measure", OrderValueDesc: "measure",
				OrderKeyAsc: "dimension", OrderKeyDesc: "dimension"}[q.Order])
	}
	return col + " " + dir, nil
}

func firstMeasure(q *QueryIR) string {
	if len(q.Measure) == 0 {
		return ""
	}
	return q.Measure[0].Name
}

func firstDimension(q *QueryIR) string {
	if len(q.Dims) == 0 {
		return ""
	}
	return q.Dims[0].Name
}

// predicate spells one scope filter. The operator set is the reporting
// metric.filter subset, read from the IR verbatim — this function does not
// hold a copy of it, it is handed one.
func (b *sqlBuilder) predicate(col string, f Predicate) (string, error) {
	switch f.Op {
	case "equals":
		return col + " = " + b.value("text", one(f.Values)), nil
	case "not_equals":
		return col + " != " + b.value("text", one(f.Values)), nil
	case "one_of":
		marks := make([]string, 0, len(f.Values))
		for _, v := range f.Values {
			marks = append(marks, b.value("text", v))
		}
		return col + " IN (" + strings.Join(marks, ", ") + ")", nil
	case "is_true", "is_false":
		return col + " = " + b.value("boolean", f.Op), nil
	case "greater_than":
		return col + " > " + b.value("number", one(f.Values)), nil
	case "less_than":
		return col + " < " + b.value("number", one(f.Values)), nil
	case "is_empty", "is_not_empty":
		// Whether "empty" is 0 or '' depends on the column's declared type,
		// which the target's column vocabulary owns. Rather than re-spell that
		// type axis here, the predicate asks the storage engine for nothing it
		// cannot answer portably and defers to the engine's own NULL handling
		// for the value comparison the caller must supply.
		return "", fmt.Errorf("filter op %q has no portable spelling; it needs a storage.column_types entry this batch does not consume (S7a-2 pending)", f.Op)
	default:
		return "", fmt.Errorf("filter op %q is outside the closed set %v", f.Op, pattern.ReportFilterOps())
	}
}

// columnRef qualifies a column with its owning relation. An empty relation
// means the statement's own FROM table, which needs no qualifier — and
// qualifying it anyway would name a table the statement never declared an
// alias for.
func columnRef(relation, column string) string {
	if relation == "" || column == "" {
		return column
	}
	return relation + "." + column
}

// one returns the single declared value of a filter that takes one. A filter
// that declares none binds the empty string rather than producing a
// placeholder with nothing behind it, so the statement stays runnable and the
// manifest records what was actually bound.
func one(values []string) string {
	if len(values) == 0 {
		return ""
	}
	return values[0]
}
