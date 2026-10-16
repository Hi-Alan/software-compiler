package analytics

import (
	"fmt"
	"sort"
)

// This file is the host-only projection artifact (S7b, D5):
// analytics.projection.json.
//
// # Why the host needs a file the catalog must never carry
//
// catalog.json is an AUTHORING surface — it is handed to a skill and to an
// agent that writes analysis.yaml — so it names only logical fields and the
// shared closed sets, and it names no physical table and no physical column
// (see catalog.go's leak rule). That is the right shape for an author, and the
// wrong shape for the RUNTIME: to substitute a predicate into a statement's
// hole, a host has to know which physical table and column the hole's entity
// lives on, and how this target spells an aggregate on each dialect.
//
// Those are exactly the facts the authoring surface must not carry, so they
// get their own file with its own audience. Nothing here reaches catalog.json,
// and nothing in catalog.json is re-derived here: the field table and the
// closed sets are read from the SAME catalog projection and the SAME
// SpecVocabulary, and the dialect vocabulary is read from the SAME SQLVocabulary
// the statements are rendered against.
//
// # What it is not
//
// It is not an IR dump. Every field below is a fact about the HOST CONTRACT —
// the physical names a predicate needs, the spellings a dialect needs, the
// grants the subject holds — and each is projected from the single place that
// already decided it rather than re-computed here. sqlgen.go's IR types
// (QueryIR, DimensionIR, JoinIR) deliberately do not appear in this file's
// shapes.

// Projection is the whole analytics.projection.json document.
type Projection struct {
	App     string `json:"app"`
	Subject string `json:"subject"`
	// SchemaVersion versions this HOST CONTRACT (see ArtifactSchemaVersion),
	// not the analysis spec. analytics.json's spec_version carries the spec's.
	SchemaVersion int `json:"schema_version"`
	// Tables maps each entity a query scans to its physical table and the
	// physical columns those queries resolve on it. Physical names appear
	// HERE and nowhere in catalog.json.
	Tables []ProjectionTable `json:"tables"`
	// Queries names, per query id, the physical tables its statement scans.
	Queries []ProjectionQuery `json:"queries"`
	// FieldAuthorization is the catalog's field table restated for the host:
	// which fields this subject may read, and on what basis. It is the same
	// verdict BuildCatalog already made (FieldVisibilityOf), not a second one.
	FieldAuthorization []ProjectionField `json:"field_authorization"`
	// DialectVocabulary is the target's own spelling, per dialect, of every
	// value the analysis closed sets can name. A host that has to render a
	// predicate in the engine's words reads it here instead of hardcoding one.
	DialectVocabulary map[string]ProjectionDialect `json:"dialect_vocabulary"`
	// ClosedSets is the vocabulary an analysis declaration may draw from,
	// read from the catalog's single source (specVocabulary).
	ClosedSets ProjectionClosedSets `json:"closed_sets"`
}

// ProjectionTable is one entity's physical shape, as the queries reference it.
type ProjectionTable struct {
	Entity string `json:"entity"`
	Table  string `json:"table"`
	// Columns are the (logical field, physical column) pairs the compiled
	// queries resolve on this entity, ordered by field name.
	Columns []ProjectionColumn `json:"columns"`
}

// ProjectionColumn is one resolved field→column pair. Both halves travel
// because they answer different questions: `field` is what a spec author (and
// catalog.json) names, `column` is what the engine reads.
type ProjectionColumn struct {
	Field  string `json:"field"`
	Column string `json:"column"`
}

// ProjectionQuery is one query's physical scan set.
type ProjectionQuery struct {
	QueryID string `json:"query_id"`
	// Tables are the physical tables the statement reads, sorted. A query that
	// correlates a require scans both.
	Tables []string `json:"tables"`
}

// ProjectionField is one authorized field, in the catalog's own tokens.
type ProjectionField struct {
	Entity string `json:"entity"`
	Field  string `json:"field"`
	Type   string `json:"type"`
	Basis  string `json:"basis"`
}

// ProjectionDialect is one dialect arm of the target's storage vocabulary.
type ProjectionDialect struct {
	// Aggregates maps a declared aggregate to the engine's spelling. An
	// expression-form aggregate carries `expr`, a whole-query form carries
	// `query` (with its {column}/{table}/{where} placeholders left in place —
	// they are part of the vocabulary the host substitutes into).
	Aggregates map[string]ProjectionAggregate `json:"aggregates"`
	// KeyCast is how the engine reads a grouping value back as text.
	KeyCast string `json:"key_cast"`
	// Buckets maps a declared bucket granularity to the engine's expression.
	Buckets map[string]string `json:"buckets"`
	// Link maps a declared link kind to the engine's correlated predicate.
	Link map[string]string `json:"link"`
	// DateDiffDays is the whole-day span arithmetic, {start}→{end}.
	DateDiffDays string `json:"date_diff_days"`
}

// ProjectionAggregate is one aggregate's spelling for one dialect.
type ProjectionAggregate struct {
	Expr  string `json:"expr,omitempty"`
	Query string `json:"query,omitempty"`
}

// ProjectionClosedSets is the declaration vocabulary, in the catalog's tokens.
type ProjectionClosedSets struct {
	Aggregates []string `json:"aggregates"`
	Buckets    []string `json:"buckets"`
	Periods    []string `json:"periods"`
	// Anchors is the managed timestamp set a window may anchor on
	// (pattern.SystemDateFields): the columns a query's window constrains when
	// the spec declares no date_field.
	Anchors []string `json:"anchors"`
}

// BuildProjection projects analytics.projection.json for one subject.
//
// Every argument is a source this package already produced:
//
//   - `snap` resolves a logical field to its physical column through
//     EntityView.columnFor — the SAME single convention compile.go applies to
//     every measure and join leg. The column is never re-derived here; a second
//     spelling of a reference's foreign key is the drift this reuse prevents.
//   - `cat` supplies the authorized field table and the declaration
//     vocabulary, so the host contract and the authoring surface cannot
//     disagree about either.
//   - `res` supplies the compiled IR, which is what says WHICH entities and
//     fields the queries actually reference.
//   - `vocab` is the target's storage vocabulary, the same one the statements
//     are rendered against, so the spellings a host reads here are the
//     spellings already in its SQL.
//
// It fails rather than emitting a partial projection: a vocabulary entry the
// target does not declare is a build failure (the same rule GenerateArtifacts
// applies), because a dialect arm that silently went missing would hand the
// host an empty string to substitute into a statement.
//
// # Registered coverage gap
//
// `tables[].columns` lists the columns the query IR resolves EXPLICITLY: a
// measure's column and per-column, a dimension's field, a measure filter's
// field, the query's window anchor, and a require's own anchor. A duration
// measure's `to_column` / `from_date_column` are NOT listed: DurationIR carries
// the resolved physical columns but not the logical field names beside them,
// so naming the `field` half would mean either inventing a name or reverse-
// resolving one — and inventing a column name is the failure this whole
// projection exists to make impossible. The duration measure's derived
// `MIN(date)` subquery is likewise not a host-visible relation (see
// sqlgen.go's predicates), so no slot and no column entry is owed for it. This
// is the same gap §1 of the S7b construction order registers for the derived
// table's WHERE, recorded rather than left silent.
func BuildProjection(snap *Snapshot, cat *Catalog, res *CompileResult, vocab SQLVocabulary) (*Projection, error) {
	if res == nil || res.IR == nil {
		return nil, fmt.Errorf("build projection: no compiled analysis IR")
	}
	if cat == nil {
		return nil, fmt.Errorf("build projection: no catalog to project the field table and vocabulary from")
	}
	if vocab == nil {
		return nil, fmt.Errorf("build projection: no storage vocabulary supplied")
	}

	p := &Projection{
		App:                res.IR.App,
		Subject:            cat.Subject,
		SchemaVersion:      ArtifactSchemaVersion,
		Tables:             []ProjectionTable{},
		Queries:            []ProjectionQuery{},
		FieldAuthorization: []ProjectionField{},
		ClosedSets: ProjectionClosedSets{
			Aggregates: append([]string(nil), cat.SpecVocabulary.Agg...),
			Buckets:    append([]string(nil), cat.SpecVocabulary.Bucket...),
			Periods:    append([]string(nil), cat.SpecVocabulary.Period...),
			Anchors:    append([]string(nil), cat.SpecVocabulary.SystemDateFields...),
		},
	}

	for _, f := range cat.Fields {
		p.FieldAuthorization = append(p.FieldAuthorization, ProjectionField{
			Entity: f.Entity, Field: f.Field, Type: f.Type, Basis: f.Basis,
		})
	}

	voc, err := projectDialectVocabulary(vocab, cat.SpecVocabulary)
	if err != nil {
		return nil, err
	}
	p.DialectVocabulary = voc

	tables, queries, err := projectRelations(snap, res.IR)
	if err != nil {
		return nil, err
	}
	p.Tables, p.Queries = tables, queries
	return p, nil
}

// projectDialectVocabulary reads every closed-set value's spelling out of the
// target for each dialect the generator emits.
//
// The dialect keys come from sqlgen.go's Dialects — the closed set — and never
// from a literal spelled here, so adding a dialect to the closed set without a
// vocabulary arm fails the build instead of producing a third JSON key nobody
// can honour.
func projectDialectVocabulary(vocab SQLVocabulary, sv SpecVocabulary) (map[string]ProjectionDialect, error) {
	out := map[string]ProjectionDialect{}
	for _, dialect := range Dialects {
		arm := ProjectionDialect{
			Aggregates: map[string]ProjectionAggregate{},
			Buckets:    map[string]string{},
			Link:       map[string]string{},
		}
		for _, agg := range sv.Agg {
			var entry ProjectionAggregate
			if expr, err := vocab.AggregateExpr(agg); err == nil {
				entry.Expr = expr
			}
			if q, err := vocab.AggregateQuery(agg); err == nil {
				entry.Query = q
			}
			// An aggregate in the closed set that the target can spell
			// NEITHER way is a target that cannot answer the declaration at
			// all; the SQL layer would fail on it, so the projection does too.
			if entry.Expr == "" && entry.Query == "" {
				return nil, fmt.Errorf(
					"build projection: target spells no form of aggregate %q for the %s dialect", agg, dialect)
			}
			arm.Aggregates[agg] = entry
		}
		cast, err := vocab.KeyCastExpr(dialect)
		if err != nil {
			return nil, fmt.Errorf("build projection: %s vocabulary: %w", dialect, err)
		}
		arm.KeyCast = cast
		for _, bucket := range sv.Bucket {
			expr, err := vocab.BucketExpr(bucket, dialect)
			if err != nil {
				return nil, fmt.Errorf("build projection: %s vocabulary: %w", dialect, err)
			}
			arm.Buckets[bucket] = expr
		}
		for _, kind := range sv.RequireLinkKind {
			expr, err := vocab.LinkExpr(kind, dialect)
			if err != nil {
				return nil, fmt.Errorf("build projection: %s vocabulary: %w", dialect, err)
			}
			arm.Link[kind] = expr
		}
		diff, err := vocab.DateDiffDaysExpr(dialect)
		if err != nil {
			return nil, fmt.Errorf("build projection: %s vocabulary: %w", dialect, err)
		}
		arm.DateDiffDays = diff
		out[dialect] = arm
	}
	return out, nil
}

// projectRelations derives the physical table/column picture and the per-query
// scan set from the compiled IR.
func projectRelations(snap *Snapshot, ir *IR) ([]ProjectionTable, []ProjectionQuery, error) {
	type acc struct {
		table string
		cols  map[string]string
	}
	byEntity := map[string]*acc{}
	order := []string{}
	add := func(entity, table, field, column string) {
		if entity == "" || table == "" {
			return
		}
		a, ok := byEntity[entity]
		if !ok {
			a = &acc{table: table, cols: map[string]string{}}
			byEntity[entity] = a
			order = append(order, entity)
		}
		if field != "" && column != "" {
			a.cols[field] = column
		}
	}

	queries := make([]ProjectionQuery, 0, len(ir.Queries))
	for i := range ir.Queries {
		q := &ir.Queries[i]
		ent, ok := snap.Entity(q.Entity)
		if !ok {
			return nil, nil, fmt.Errorf(
				"build projection: query %s names entity %q, which is not in the snapshot", q.ID, q.Entity)
		}
		scan := map[string]bool{}
		if q.Table != "" {
			scan[q.Table] = true
		}

		// The statement's own relation. The window anchor is included because
		// every statement constrains it: it is the column the two window
		// parameters bind against, whether the spec declared it or the
		// managed default supplied it.
		add(q.Entity, q.Table, q.DateField, ent.columnFor(q.DateField))
		for _, m := range q.Measure {
			add(q.Entity, q.Table, m.Field, m.Column)
			add(q.Entity, q.Table, m.Per, m.PerColumn)
			for _, f := range m.Filter {
				add(q.Entity, q.Table, f.Field, ent.columnFor(f.Field))
			}
		}
		for _, d := range q.Dims {
			// Only a grouping key that lives on the query's OWN table is
			// resolvable here. A via dimension's key lives on the landing
			// entity, and a query that declared one never reaches this
			// function: Compile refuses it (validate.go's PRES-047).
			if d.Owner != q.Table {
				continue
			}
			add(q.Entity, q.Table, d.Field, ent.columnFor(d.Field))
		}

		// A correlated EXISTS scans its own relation, so it contributes both a
		// table to the query's scan set and its anchor column to that entity.
		for _, r := range q.Requires {
			reqEnt, ok := snap.Entity(r.Entity)
			if !ok {
				return nil, nil, fmt.Errorf(
					"build projection: query %s requires entity %q, which is not in the snapshot", q.ID, r.Entity)
			}
			scan[r.Table] = true
			add(r.Entity, r.Table, r.DateField, reqEnt.columnFor(r.DateField))
		}

		tables := make([]string, 0, len(scan))
		for t := range scan {
			tables = append(tables, t)
		}
		sort.Strings(tables)
		queries = append(queries, ProjectionQuery{QueryID: q.ID, Tables: tables})
	}
	sort.Slice(queries, func(i, j int) bool { return queries[i].QueryID < queries[j].QueryID })

	sort.Strings(order)
	tables := make([]ProjectionTable, 0, len(order))
	for _, entity := range order {
		a := byEntity[entity]
		fields := make([]string, 0, len(a.cols))
		for f := range a.cols {
			fields = append(fields, f)
		}
		sort.Strings(fields)
		cols := make([]ProjectionColumn, 0, len(fields))
		for _, f := range fields {
			cols = append(cols, ProjectionColumn{Field: f, Column: a.cols[f]})
		}
		tables = append(tables, ProjectionTable{Entity: entity, Table: a.table, Columns: cols})
	}
	return tables, queries, nil
}
