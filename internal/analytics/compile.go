package analytics

import (
	"fmt"
	"sort"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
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
	ID      string       `json:"id" yaml:"id"`
	Label   string       `json:"label,omitempty" yaml:"label,omitempty"`
	Entity  string       `json:"entity" yaml:"entity"`
	Subject string       `json:"subject" yaml:"subject"`
	Measure []MeasureIR  `json:"measures,omitempty" yaml:"measures,omitempty"`
	Keys    []string     `json:"dimension_keys,omitempty" yaml:"dimension_keys,omitempty"`
	Window  *WindowIR    `json:"window,omitempty" yaml:"window,omitempty"`
	Order   string       `json:"order,omitempty" yaml:"order,omitempty"`
	Limit   *int         `json:"limit,omitempty" yaml:"limit,omitempty"`
	Compare *CompareIR   `json:"compare,omitempty" yaml:"compare,omitempty"`
	Fields  []FieldGrant `json:"fields" yaml:"fields"`
}

// MeasureIR is one compiled aggregate column.
type MeasureIR struct {
	Name  string `json:"name" yaml:"name"`
	Agg   string `json:"agg" yaml:"agg"`
	Field string `json:"field,omitempty" yaml:"field,omitempty"`
	// Per names a reference field the measure is averaged per distinct value
	// (a distinct-entity average rather than a distinct field count).
	Per string `json:"per,omitempty" yaml:"per,omitempty"`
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

// FieldGrant records one field the compiled query is allowed to read, with the
// authorization basis. It is emitted rather than merely enforced so a catalog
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
// `subject` is the role the compile is being performed for. Every field the
// queries consume is checked against the snapshot's authorization rules, and a
// refusal is a compile error — never a silently dropped column. The consumed
// set comes from the queries themselves, so a field no presentation view
// happens to render is still legitimately queryable; the analysis track's
// consumption set is not the PS one (see Snapshot.QueryableFields).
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
// when it actually *consumes* a forbidden field — Visit.secret being
// unreadable must not fail a query that only counts rows. Conflating the two
// would make every query on an entity with a sensitive field uncompilable, and
// the fix an author would reach for is to delete the sensitive field.
func compileQuery(q *Query, ent *EntityView, snap *Snapshot, subject string) (QueryIR, []Rejection) {
	// The rejection list here is used only for its reason lookup; the query's
	// own rejections are built from the consumption checks below.
	allowed, _ := snap.QueryableFields(ent.Name, subject)
	var rejections []Rejection

	out := QueryIR{
		ID:      q.ID,
		Label:   q.Label,
		Entity:  ent.Name,
		Subject: subject,
		Order:   q.Order,
		Limit:   q.Limit,
	}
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

	for i := range q.Measures {
		m := &q.Measures[i]
		// A measure's own field and its filter fields are both consumption, so
		// both go through the same authorization question as a dimension key.
		if m.Field != "" && !isAllowed(allowed, m.Field) {
			rejections = append(rejections, rejectField(snap, ent.Name, m.Field, subject,
				fmt.Sprintf("measure %s aggregates %s.%s", m.Name, ent.Name, m.Field)))
			continue
		}
		for fi := range m.Filter {
			f := m.Filter[fi].Field
			if f == "" || isAllowed(allowed, f) {
				continue
			}
			rejections = append(rejections, rejectField(snap, ent.Name, f, subject,
				fmt.Sprintf("measure %s filter[%d] reads %s.%s", m.Name, fi, ent.Name, f)))
		}
		out.Measure = append(out.Measure, MeasureIR{
			Name:   m.Name,
			Agg:    m.Agg,
			Field:  m.Field,
			Per:    m.Per,
			Filter: append([]Predicate(nil), m.Filter...),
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
	}

	// The grant list records every field the query may read, with its basis.
	// It is the auditable form of "authorization was applied".
	out.Fields = grantsFor(ent, allowed, q, subject)
	return out, rejections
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

// grantsFor enumerates the fields the query consumes and states why each is
// allowed. Only consumed fields are listed: this is a grant list for one query,
// not a table dump of the entity.
func grantsFor(ent *EntityView, allowed map[string]FieldView, q *Query, subject string) []FieldGrant {
	consumed := map[string]bool{}
	for i := range q.Measures {
		m := &q.Measures[i]
		if m.Field != "" {
			consumed[m.Field] = true
		}
		for _, f := range m.Filter {
			if f.Field != "" {
				consumed[f.Field] = true
			}
		}
	}
	for i := range q.Dimensions {
		// A via dimension's field belongs to the chain's target entity, so it
		// is consumed on THAT entity's grant list — recording it here would
		// look for it on the query entity, where it does not exist.
		if q.Dimensions[i].Field == "" {
			continue
		}
		if len(q.Dimensions[i].Via) > 0 {
			continue
		}
		consumed[q.Dimensions[i].Field] = true
	}
	if q.DateField != "" {
		consumed[q.DateField] = true
	}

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
