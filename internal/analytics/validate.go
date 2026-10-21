package analytics

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/pattern"
)

// Validate checks a decoded analysis spec against the semantic snapshot.
//
// # Vocabulary ownership, in practice
//
// Every closed set consulted here comes from internal/pattern — the reporting
// track's single authority (see pattern/vocabulary.go). This file declares no
// agg, period, range-kind, bucket, filter-op, or via-depth value of its own.
// That is the whole point: a query and a metric answer the same questions, so
// a value one accepts and the other rejects would be a compiler bug reachable
// from a YAML file.
//
// The one thing Validate adds on top of membership is the *composition* rules
// those sets participate in — a via chain that resolves to nothing, a bucket on
// an unbounded window, a link combined with an inherited window. Those are
// analysis-specific shapes (reporting declares a via as a dotted string, a
// bucket as a single dimension, and has no require/link concept at all), so
// their rules live here rather than in the pattern package.

// Validate reports every problem it finds rather than stopping at the first, so
// one run tells an author the whole story.
func Validate(doc *Document, snap *Snapshot) []diagnostic.Diagnostic {
	var out []diagnostic.Diagnostic
	if doc == nil || snap == nil {
		return out
	}
	if doc.App != "" && doc.App != snap.App {
		out = append(out, pres("PRES-001", "app",
			fmt.Sprintf("analysis spec is for app %q but the compiled app is %q", doc.App, snap.App)))
	}
	if len(doc.Queries) == 0 {
		out = append(out, pres("PRES-041", "queries",
			"analysis spec declares no queries; every query is dead vocabulary"))
		return out
	}

	seenID := map[string]bool{}
	for i := range doc.Queries {
		q := &doc.Queries[i]
		path := "queries[" + q.ID + "]"
		if q.ID == "" {
			path = fmt.Sprintf("queries[%d]", i)
			// An unnamed query cannot be referenced by a compare twin or by
			// any consumer, and reporting it as "illegal" keeps one code for
			// the id's validity (the same condition duplicate ids violate).
			out = append(out, pres("PRES-033", path+".id",
				"query id MUST be non-empty"))
		}
		if q.ID != "" {
			if seenID[q.ID] {
				out = append(out, pres("PRES-033", path+".id",
					fmt.Sprintf("duplicate query id %q", q.ID)))
			}
			seenID[q.ID] = true
		}

		ent, ok := snap.Entity(q.Entity)
		if !ok {
			out = append(out, pres("PRES-034", path+".entity",
				fmt.Sprintf("query entity %q is not declared in the Business IR", q.Entity)))
			continue
		}

		out = append(out, validateWindow(q, path)...)
		out = append(out, validateDateField(q, ent, path)...)
		out = append(out, validateRequires(q, ent, snap, path)...)
		out = append(out, validateDimensions(q, ent, snap, path)...)
		out = append(out, validateMeasures(q, ent, snap, path)...)
		out = append(out, validateCompare(q, path, seenID)...)
	}
	return out
}

// validateWindow applies the reporting range rules to an analysis window:
// period and kind come from the reporting closed sets, and the combination
// rules (rolling needs window_days; neither rolling nor period-all takes an
// offset) are the reporting rules verbatim — a window means the same thing in
// both tracks or one of them is lying.
func validateWindow(q *Query, path string) []diagnostic.Diagnostic {
	var out []diagnostic.Diagnostic
	if q.Window == nil {
		return out
	}
	wpath := path + ".window"
	w := q.Window

	if !pattern.IsReportPeriod(w.Period) {
		out = append(out, pres("PRES-038", wpath+".period",
			fmt.Sprintf("period %q is outside the closed set %s",
				w.Period, strings.Join(pattern.ReportPeriods(), "|"))))
	}
	if !pattern.IsReportRangeKind(w.Kind) {
		out = append(out, pres("PRES-038", wpath+".kind",
			fmt.Sprintf("kind %q must be one of calendar|rolling (omit it for calendar)", w.Kind)))
		return out
	}
	kind := w.Kind
	if kind == "" {
		kind = "calendar"
	}
	if kind == "rolling" {
		if w.WindowDays <= 0 {
			out = append(out, pres("PRES-038", wpath+".window_days",
				"rolling window must declare a positive window_days"))
		}
		if w.Offset != 0 {
			out = append(out, pres("PRES-038", wpath+".offset",
				fmt.Sprintf("window combines kind rolling with offset %d; a rolling window is "+
					"anchored to today and has no period edge to shift", w.Offset)))
		}
	}
	if w.Offset != 0 && w.Period == "all" {
		out = append(out, pres("PRES-038", wpath+".offset",
			"window declares offset on period all; an unbounded window has no edge to shift"))
	}
	return out
}

// validateDateField checks the window anchor resolves to a temporal field. The
// type gate is the reporting one (date|datetime), read through the shared
// accessor.
func validateDateField(q *Query, ent *EntityView, path string) []diagnostic.Diagnostic {
	anchor := q.DateField
	if anchor == "" {
		anchor = "created_at"
	}
	if pattern.IsSystemDateField(anchor) {
		return nil
	}
	f, ok := ent.Field(anchor)
	if !ok {
		return []diagnostic.Diagnostic{pres("PRES-039", path+".date_field",
			fmt.Sprintf("date_field %s.%s is not declared", ent.Name, anchor))}
	}
	if !f.IsTemporal() {
		return []diagnostic.Diagnostic{pres("PRES-039", path+".date_field",
			fmt.Sprintf("date_field %s.%s has type %s; a time window needs a date or datetime field",
				ent.Name, anchor, f.Type))}
	}
	return nil
}

// validateDimensions applies the three mutually exclusive grouping modes and
// resolves a via chain hop by hop.
func validateDimensions(q *Query, ent *EntityView, snap *Snapshot, path string) []diagnostic.Diagnostic {
	var out []diagnostic.Diagnostic
	if len(q.Dimensions) > 1 {
		out = append(out, pres("PRES-046", path+".dimensions",
			fmt.Sprintf("query declares %d dimensions; at most one is supported", len(q.Dimensions))))
		return out
	}
	if len(q.Dimensions) == 0 {
		return out
	}
	d := q.Dimensions[0]
	dpath := path + ".dimensions[0]"

	if d.Field == "" {
		out = append(out, pres("PRES-035", dpath+".field", "dimension field is empty"))
		return out
	}
	if len(d.Via) > 0 && d.Bucket != "" {
		out = append(out, pres("PRES-046", dpath,
			"dimension cannot combine via and bucket; pick one grouping mode"))
		return out
	}
	if len(d.Via) > 0 {
		return append(out, validateVia(q, ent, snap, d, dpath)...)
	}
	if d.Bucket != "" {
		return validateBucket(q, ent, d, dpath)
	}

	f, ok := ent.Field(d.Field)
	if !ok {
		return []diagnostic.Diagnostic{pres("PRES-035", dpath+".field",
			fmt.Sprintf("dimension field %s.%s is not declared", ent.Name, d.Field))}
	}
	if !f.IsGroupable() {
		out = append(out, pres("PRES-035", dpath+".field",
			fmt.Sprintf("dimension groups %s.%s (type %s); without via or bucket only enum and "+
				"boolean fields are supported", ent.Name, d.Field, f.Type)))
	}
	return out
}

// validateVia walks the chain hop by hop. The depth cap is the reporting one
// (MaxViaDepth), so a chain the reporting track would refuse is refused here
// for the same reason and at the same depth.
//
// # A chain that resolves is refused, and why that is the honest answer
//
// Every hop that resolves scans ANOTHER physical table
// (naming.TableName(f.Target)) through a parent-ward LEFT JOIN
// (compile.go's viaJumps), so the query's row set is decided by two relations:
// the entity's own table and the chain's landing table. The landing table's
// row visibility can only be expressed on the JOIN's ON condition — a
// predicate moved into the WHERE would demote the LEFT JOIN to an INNER one
// and silently drop the rows the join exists to keep. The SQL generator's hole
// mechanism (see sqlgen.go's predicates) covers a relation's WHERE and has no
// ON hole, so this compiler cannot express that visibility at all.
//
// Refusing is therefore the fail-closed answer, not a limitation to be worked
// around: a query that reached the artifact layer with an unguarded join would
// leak every row of the landing table the subject may not see, and it would
// look entirely healthy. The depth cap above is checked FIRST and still owns
// its own arm; so are the chain's resolvability rules, so a chain that cannot
// lower at all still reports the reason it cannot rather than this refusal —
// one declaration, one diagnosis.
//
// Note what this does NOT refuse: the duration measure's compiler-derived
// `INNER JOIN (SELECT … GROUP BY …)` subquery. That join is built from the IR's
// own resolved columns, not from a via hop, and no host-visible relation is
// being joined — its rows are the query entity's own. It lowers as before.
func validateVia(q *Query, ent *EntityView, snap *Snapshot, d Dimension, dpath string) []diagnostic.Diagnostic {
	var out []diagnostic.Diagnostic
	if len(d.Via) > pattern.MaxViaDepth() {
		return []diagnostic.Diagnostic{pres("PRES-047", dpath+".via",
			fmt.Sprintf("via chain declares %d hops; at most %d are allowed (a chain that revisits "+
				"an entity is a cycle, and a cycle always exceeds the cap)",
				len(d.Via), pattern.MaxViaDepth()))}
	}

	cur := ent
	for i, hop := range d.Via {
		hopPath := fmt.Sprintf("%s.via[%d]", dpath, i)
		f, ok := cur.Field(hop)
		if !ok {
			return []diagnostic.Diagnostic{pres("PRES-042", hopPath,
				fmt.Sprintf("via hop %q is not declared on %s", hop, cur.Name))}
		}
		if f.Type != "reference" {
			return []diagnostic.Diagnostic{pres("PRES-042", hopPath,
				fmt.Sprintf("via hop %q on %s has type %s; every hop must name a reference field",
					hop, cur.Name, f.Type))}
		}
		if f.Target == "" {
			return []diagnostic.Diagnostic{pres("PRES-042", hopPath,
				fmt.Sprintf("via hop %q on %s declares no reference target", hop, cur.Name))}
		}
		target, ok := snap.Entity(f.Target)
		if !ok {
			return []diagnostic.Diagnostic{pres("PRES-042", hopPath,
				fmt.Sprintf("via hop %q targets entity %q, which is not declared", hop, f.Target))}
		}
		cur = target
	}
	// The landed field is only checked when the chain actually landed. Its
	// outcome is recorded in `out` rather than returned, because both branches
	// below share the same "the chain resolved, so it joins" conclusion.
	if d.Field != ViaGroupingPrimaryKey {
		tf, ok := cur.Field(d.Field)
		if !ok {
			return []diagnostic.Diagnostic{pres("PRES-043", dpath+".field",
				fmt.Sprintf("via target field %s.%s is not declared", cur.Name, d.Field))}
		}
		if !tf.IsViaGroupable() {
			out = append(out, pres("PRES-043", dpath+".field",
				fmt.Sprintf("via target field %s.%s (type %s) cannot be used as a grouping key",
					cur.Name, d.Field, tf.Type)))
		}
	}
	if len(out) > 0 {
		return out
	}
	return []diagnostic.Diagnostic{pres("PRES-047", dpath, fmt.Sprintf(
		"dimension walks via %v from %s to %s; a via hop scans the landing entity's own table as a "+
			"second relation through a LEFT JOIN, whose row visibility can only be expressed on the "+
			"join's ON condition — a predicate moved into WHERE would demote the LEFT JOIN to an "+
			"INNER one — and this compiler places no predicate slot there, so the query is refused "+
			"rather than lowered with an unguarded join",
		d.Via, ent.Name, cur.Name))}
}

// validateBucket applies the reporting bucket closed set and the analysis-only
// rule that a bucket needs a bounded window: an unbounded bucket sequence has
// no end to enumerate, so the zero-fill closure would be undefined.
func validateBucket(q *Query, ent *EntityView, d Dimension, dpath string) []diagnostic.Diagnostic {
	var out []diagnostic.Diagnostic
	if !pattern.IsReportBucket(d.Bucket) {
		out = append(out, pres("PRES-044", dpath+".bucket",
			fmt.Sprintf("bucket %q is outside the closed set %s",
				d.Bucket, strings.Join(pattern.ReportBuckets(), "|"))))
	}
	if q.Window == nil {
		out = append(out, pres("PRES-045", dpath+".bucket",
			"bucket dimension requires a bounded window"))
	} else if q.Window.Period == "all" {
		out = append(out, pres("PRES-045", dpath+".bucket",
			"bucket dimension cannot be used with period all (unbounded bucket sequence)"))
	}
	f, ok := ent.Field(d.Field)
	if !ok {
		return append(out, pres("PRES-035", dpath+".field",
			fmt.Sprintf("dimension field %s.%s is not declared", ent.Name, d.Field)))
	}
	if !f.IsTemporal() {
		out = append(out, pres("PRES-044", dpath+".field",
			fmt.Sprintf("bucket groups %s.%s (type %s); bucket applies only to date or datetime fields",
				ent.Name, d.Field, f.Type)))
	}
	return out
}

// validateRequires checks each correlated EXISTS: the correlate must be a
// reference pair onto the same entity on both sides, the date field must be
// temporal, and the window / link combination must have one defined meaning.
func validateRequires(q *Query, qEnt *EntityView, snap *Snapshot, path string) []diagnostic.Diagnostic {
	var out []diagnostic.Diagnostic
	needBoundedMain := false
	for i := range q.Requires {
		req := &q.Requires[i]
		rpath := fmt.Sprintf("%s.requires[%d]", path, i)
		if req.Entity == "" {
			out = append(out, pres("PRES-034", rpath+".entity", "requires entity is empty"))
			continue
		}
		reqEnt, ok := snap.Entity(req.Entity)
		if !ok {
			out = append(out, pres("PRES-034", rpath+".entity",
				fmt.Sprintf("requires entity %q is not declared", req.Entity)))
			continue
		}
		if req.Correlate == "" {
			out = append(out, pres("PRES-061", rpath+".correlate", "requires correlate field is empty"))
			continue
		}
		if req.Not && req.Link != nil {
			out = append(out, pres("PRES-065", rpath,
				"requires not cannot be used together with link"))
		}

		if req.Link != nil {
			out = append(out, validateLink(req, rpath)...)
		} else if req.IndependentWindow() != nil {
			out = append(out, validateWindowOnRequire(req.IndependentWindow(), rpath+".window")...)
		} else {
			needBoundedMain = true
		}

		if req.DateField == "" {
			out = append(out, pres("PRES-062", rpath+".date_field", "requires date_field is empty"))
			continue
		}
		// A require's date field may be a system timestamp, exactly as the
		// query's own anchor may be. Without this the two entry points would
		// disagree about the same field — the query arm accepts created_at and
		// the require arm rejected it, which is exactly the asymmetry that
		// makes a fixture's expected code depend on which arm ran first.
		if !pattern.IsSystemDateField(req.DateField) {
			df, ok := reqEnt.Field(req.DateField)
			if !ok {
				out = append(out, pres("PRES-062", rpath+".date_field",
					fmt.Sprintf("requires date_field %s.%s is not declared", req.Entity, req.DateField)))
				continue
			}
			if !df.IsTemporal() {
				out = append(out, pres("PRES-062", rpath+".date_field",
					fmt.Sprintf("requires date_field %s.%s has type %s; a time window needs a date or "+
						"datetime field", req.Entity, req.DateField, df.Type)))
			}
		}
		out = append(out, validateCorrelate(q, qEnt, reqEnt, req.Correlate, rpath+".correlate")...)
	}
	if needBoundedMain && (q.Window == nil || q.Window.Period == "all") {
		out = append(out, pres("PRES-063", path+".requires",
			"requires with window inherit needs a bounded query window"))
	}
	return out
}

// validateLink applies the link closed set and the rule that a row-relative
// span and an inherited calendar window cannot both describe the same edge.
func validateLink(req *Require, rpath string) []diagnostic.Diagnostic {
	var out []diagnostic.Diagnostic
	lpath := rpath + ".link"
	if !slices.Contains(RequireLinkKinds, req.Link.Kind) {
		out = append(out, pres("PRES-065", lpath+".kind",
			fmt.Sprintf("link kind %q is outside the closed set %s",
				req.Link.Kind, strings.Join(RequireLinkKinds, "|"))))
	}
	if req.Link.Days <= 0 || req.Link.Days > MaxRequireLinkDays {
		out = append(out, pres("PRES-065", lpath+".days",
			fmt.Sprintf("link days %d must be between 1 and %d", req.Link.Days, MaxRequireLinkDays)))
	}
	if req.DeclaresInheritWindow() {
		out = append(out, pres("PRES-065", rpath+".window",
			"requires with link cannot declare window inherit; the link's own day span is the constraint"))
	}
	if req.IndependentWindow() != nil {
		out = append(out, pres("PRES-065", rpath+".window",
			"requires with link cannot declare an independent window"))
	}
	return out
}

// validateWindowOnRequire applies the same window rules to a require's own
// window as to the query's, reusing the query path so the two cannot drift.
func validateWindowOnRequire(w *Window, path string) []diagnostic.Diagnostic {
	q := &Query{Window: w}
	return validateWindow(q, strings.TrimSuffix(path, ".window"))
}

// validateCorrelate checks the correlate names a reference field on both sides
// pointing at the same entity. A correlate that resolves on one side only would
// silently correlate on a different relationship than the author named.
func validateCorrelate(q *Query, qEnt, reqEnt *EntityView, correlate, path string) []diagnostic.Diagnostic {
	outer, ok := qEnt.Field(correlate)
	if !ok {
		return []diagnostic.Diagnostic{pres("PRES-061", path,
			fmt.Sprintf("correlate field %s.%s is not declared", qEnt.Name, correlate))}
	}
	inner, ok := reqEnt.Field(correlate)
	if !ok {
		return []diagnostic.Diagnostic{pres("PRES-061", path,
			fmt.Sprintf("correlate field %s.%s is not declared", reqEnt.Name, correlate))}
	}
	if outer.Type != "reference" || inner.Type != "reference" {
		return []diagnostic.Diagnostic{pres("PRES-061", path,
			fmt.Sprintf("correlate %q must be a reference field on both %s and %s",
				correlate, qEnt.Name, reqEnt.Name))}
	}
	if outer.Target == "" || inner.Target == "" || outer.Target != inner.Target {
		return []diagnostic.Diagnostic{pres("PRES-061", path,
			fmt.Sprintf("correlate %q must reference the same entity on both sides (got %q vs %q)",
				correlate, outer.Target, inner.Target))}
	}
	return nil
}

// validateMeasures applies the reporting agg rules (membership, the field each
// agg requires, the numeric / reference type gates) plus the analysis-only
// per, duration and filter rules.
func validateMeasures(q *Query, ent *EntityView, snap *Snapshot, path string) []diagnostic.Diagnostic {
	var out []diagnostic.Diagnostic
	seen := map[string]bool{}
	for i := range q.Measures {
		m := &q.Measures[i]
		mpath := path + ".measures[" + m.Name + "]"
		if m.Name != "" {
			if seen[m.Name] {
				out = append(out, pres("PRES-033", mpath+".name",
					fmt.Sprintf("duplicate measure name %q", m.Name)))
			}
			seen[m.Name] = true
		}

		// A duration measure reads no declared field — its value is a computed
		// day span — so the field-shaped reporting agg rules below do not
		// apply to it; validateMeasureDuration owns its agg / pick / window
		// rules and its own correlate pair.
		if m.Duration != nil {
			out = append(out, validateMeasureDuration(q, ent, snap, m, mpath)...)
			continue
		}

		if !pattern.IsReportAgg(m.Agg) {
			out = append(out, pres("PRES-036", mpath+".agg",
				fmt.Sprintf("agg %q is outside the closed set %s",
					m.Agg, strings.Join(pattern.ReportAggs(), "|"))))
			continue
		}

		var ft FieldView
		haveField := false
		if m.Field != "" {
			f, ok := ent.Field(m.Field)
			if !ok {
				out = append(out, pres("PRES-035", mpath+".field",
					fmt.Sprintf("measure field %s.%s is not declared", ent.Name, m.Field)))
				continue
			}
			ft, haveField = f, true
		}

		switch m.Agg {
		case "count":
			if m.Field != "" {
				out = append(out, pres("PRES-036", mpath+".field",
					fmt.Sprintf("agg count counts rows and must not name a field (got %q); "+
						"use count_distinct to count a field's values", m.Field)))
			}
		case "count_distinct":
			if !haveField {
				out = append(out, pres("PRES-036", mpath+".field", "agg count_distinct requires a field"))
			} else if ft.Type != "reference" && ft.Type != "enum" {
				out = append(out, pres("PRES-036", mpath+".field",
					fmt.Sprintf("count_distinct on %s.%s (type %s) is not meaningful; distinct "+
						"counting applies to reference or enum fields", ent.Name, m.Field, ft.Type)))
			}
		case "sum", "avg", "median":
			if !haveField {
				out = append(out, pres("PRES-036", mpath+".field",
					fmt.Sprintf("agg %s requires a field", m.Agg)))
			} else if !ft.IsNumeric() {
				out = append(out, pres("PRES-036", mpath+".field",
					fmt.Sprintf("agg %s requires a numeric field, but %s.%s has type %s",
						m.Agg, ent.Name, m.Field, ft.Type)))
			}
		}

		out = append(out, validateMeasurePer(q, ent, m, mpath)...)
		out = append(out, validateMeasureFilter(ent, m, mpath)...)
	}
	return out
}

// validateMeasureDuration applies the analysis-only `duration` rules.
//
// A duration measure is a day span from a correlated entity's picked date to a
// temporal field on the query entity. Its value rules (field exclusivity, the
// avg|median agg restriction, the to_field / from.entity / pick / window
// shapes) are PRES-066; its conflicts with per and filter are PRES-068 — the
// two conflicts sc-mini keeps in their own code because "two ways to say what
// the measure aggregates" is a different class of mistake from "a bad value".
// A correlate that is not a shared reference pair is PRES-061, a date_field
// that is not temporal is PRES-062, and a from entity the Business IR does not
// declare is PRES-034 — each reused rather than duplicated, so the duration
// arm and the require arm cannot drift.
func validateMeasureDuration(q *Query, ent *EntityView, snap *Snapshot, m *Measure, path string) []diagnostic.Diagnostic {
	var out []diagnostic.Diagnostic
	dpath := path + ".duration"
	if m.Field != "" {
		out = append(out, pres("PRES-066", path+".field",
			"measure duration and field are mutually exclusive"))
	}
	if m.Per != "" {
		out = append(out, pres("PRES-068", path+".per",
			"measure duration cannot be used together with per"))
	}
	if len(m.Filter) > 0 {
		out = append(out, pres("PRES-068", path+".filter",
			"measure duration cannot be used together with filter"))
	}
	if m.Agg != "avg" && m.Agg != "median" {
		out = append(out, pres("PRES-066", path+".agg",
			fmt.Sprintf("measure duration is only supported with agg avg or median (got %q)", m.Agg)))
	}
	if m.Duration.ToField == "" {
		out = append(out, pres("PRES-066", dpath+".to_field", "duration to_field is empty"))
		return out
	}
	tf, ok := ent.Field(m.Duration.ToField)
	if !ok {
		out = append(out, pres("PRES-066", dpath+".to_field",
			fmt.Sprintf("duration to_field %s.%s is not declared", ent.Name, m.Duration.ToField)))
		return out
	}
	if !tf.IsTemporal() {
		out = append(out, pres("PRES-066", dpath+".to_field",
			fmt.Sprintf("duration to_field %s.%s has type %s; expected date or datetime",
				ent.Name, m.Duration.ToField, tf.Type)))
	}
	from := m.Duration.From
	fpath := dpath + ".from"
	if from.Entity == "" {
		out = append(out, pres("PRES-066", fpath+".entity", "duration from entity is empty"))
		return out
	}
	fromEnt, ok := snap.Entity(from.Entity)
	if !ok {
		out = append(out, pres("PRES-034", fpath+".entity",
			fmt.Sprintf("duration from entity %q is not declared in the Business IR", from.Entity)))
		return out
	}
	if from.Correlate == "" {
		out = append(out, pres("PRES-061", fpath+".correlate", "duration from correlate is empty"))
		return out
	}
	if from.DateField == "" {
		out = append(out, pres("PRES-062", fpath+".date_field", "duration from date_field is empty"))
		return out
	}
	df, ok := fromEnt.Field(from.DateField)
	if !ok || !df.IsTemporal() {
		out = append(out, pres("PRES-062", fpath+".date_field",
			fmt.Sprintf("duration from date_field %s.%s must be a date or datetime field",
				from.Entity, from.DateField)))
	}
	if !slices.Contains(DurationPicks, from.Pick) {
		out = append(out, pres("PRES-066", fpath+".pick",
			fmt.Sprintf("duration pick %q is outside the closed set %s",
				from.Pick, strings.Join(DurationPicks, "|"))))
	}
	if !slices.Contains(DurationWindows, from.Window) {
		out = append(out, pres("PRES-066", fpath+".window",
			fmt.Sprintf("duration window %q is outside the closed set %s",
				from.Window, strings.Join(DurationWindows, "|"))))
	}
	// The from entity's correlate must be the same reference pair the query
	// entity carries, exactly as a require's is: the join condition joins on
	// one shared foreign key, so a one-sided reference would join on a
	// different relationship than the author named.
	out = append(out, validateCorrelate(q, ent, fromEnt, from.Correlate, fpath+".correlate")...)
	return out
}

// validateMeasurePer applies the analysis-only `per` rule: averaging per
// distinct entity is only defined for one avg measure on an ungrouped query.
func validateMeasurePer(q *Query, ent *EntityView, m *Measure, path string) []diagnostic.Diagnostic {
	if m.Per == "" {
		return nil
	}
	var out []diagnostic.Diagnostic
	if len(q.Dimensions) > 0 {
		out = append(out, pres("PRES-064", path+".per",
			fmt.Sprintf("measure per %q cannot be used when the query declares dimensions", m.Per)))
	}
	if m.Agg != "avg" {
		out = append(out, pres("PRES-064", path+".per",
			fmt.Sprintf("measure per is only supported with agg avg (got %q)", m.Agg)))
	}
	f, ok := ent.Field(m.Per)
	if !ok {
		return append(out, pres("PRES-064", path+".per",
			fmt.Sprintf("measure per field %s.%s is not declared", ent.Name, m.Per)))
	}
	if f.Type != "reference" {
		out = append(out, pres("PRES-064", path+".per",
			fmt.Sprintf("measure per %s.%s must be a reference field (got %s)", ent.Name, m.Per, f.Type)))
	}
	return out
}

// validateMeasureFilter applies the reporting metric.filter subset.
func validateMeasureFilter(ent *EntityView, m *Measure, path string) []diagnostic.Diagnostic {
	var out []diagnostic.Diagnostic
	for fi := range m.Filter {
		f := &m.Filter[fi]
		fpath := fmt.Sprintf("%s.filter[%d]", path, fi)
		if !pattern.IsReportFilterOp(f.Op) {
			out = append(out, pres("PRES-037", fpath+".op",
				fmt.Sprintf("measure.filter op %q is outside the allowed subset %s "+
					"(ref_is_sentinel is excluded: a measure counts rows, it does not drive form behaviour)",
					f.Op, strings.Join(pattern.ReportFilterOps(), "|"))))
			continue
		}
		fl, ok := ent.Field(f.Field)
		if !ok {
			out = append(out, pres("PRES-037", fpath+".field",
				fmt.Sprintf("measure.filter field %s.%s is not declared", ent.Name, f.Field)))
			continue
		}
		switch f.Op {
		case "greater_than", "less_than":
			if !fl.IsNumeric() && !fl.IsTemporal() {
				out = append(out, pres("PRES-037", fpath+".op",
					fmt.Sprintf("op %s applies to numeric or temporal fields, but %s.%s has type %s",
						f.Op, ent.Name, f.Field, fl.Type)))
			}
		}
		switch f.Op {
		case "equals", "not_equals", "one_of", "greater_than", "less_than":
			if len(f.Values) == 0 {
				out = append(out, pres("PRES-037", fpath+".values",
					fmt.Sprintf("measure.filter op %s requires values", f.Op)))
			}
		}
	}
	return out
}

// validateCompare applies the comparison rules: a baseline twin query needs a
// bounded calendar window and cannot be combined with requires, a limit, or a
// bucket dimension.
func validateCompare(q *Query, path string, seenID map[string]bool) []diagnostic.Diagnostic {
	if q.Compare == nil {
		return nil
	}
	var out []diagnostic.Diagnostic
	cpath := path + ".compare"
	if !slices.Contains(CompareKinds, q.Compare.Kind) {
		return []diagnostic.Diagnostic{pres("PRES-046", cpath+".kind",
			fmt.Sprintf("compare kind %q is outside the closed set %s",
				q.Compare.Kind, strings.Join(CompareKinds, "|")))}
	}
	if len(q.Requires) > 0 {
		return []diagnostic.Diagnostic{pres("PRES-046", cpath,
			"compare cannot be used together with requires")}
	}
	if q.Window == nil {
		return []diagnostic.Diagnostic{pres("PRES-046", cpath,
			"compare requires a bounded window")}
	}
	if q.Window.Period == "all" {
		return []diagnostic.Diagnostic{pres("PRES-046", cpath,
			"compare cannot be used with period all")}
	}
	if q.Window.Kind == "rolling" {
		return []diagnostic.Diagnostic{pres("PRES-046", cpath,
			"compare cannot be used with a rolling window")}
	}
	if q.Limit != nil {
		return []diagnostic.Diagnostic{pres("PRES-046", cpath,
			"compare cannot be used together with limit")}
	}
	if len(q.Dimensions) > 0 && q.Dimensions[0].Bucket != "" {
		return []diagnostic.Diagnostic{pres("PRES-046", cpath,
			"compare cannot be used together with a bucket dimension")}
	}
	if q.Compare.Kind == CompareYearAgo {
		switch q.Window.Period {
		case "month", "year":
		default:
			out = append(out, pres("PRES-046", cpath+".kind",
				fmt.Sprintf("year_ago compare is not defined for period %s (use month or year)",
					q.Window.Period)))
		}
	}
	if q.ID != "" {
		twin := q.ID + TwinIDSuffix
		if seenID[twin] {
			out = append(out, pres("PRES-033", cpath,
				fmt.Sprintf("compare would emit twin query id %q but that id is already declared", twin)))
		}
	}
	return out
}

// pres builds a presentation-namespace diagnostic, taking severity from the
// registry so a code's declared severity stays the one place that decides it.
func pres(code, location, message string) diagnostic.Diagnostic {
	severity := diagnostic.SeverityError
	if def, ok := diagnostic.Lookup(code); ok {
		severity = def.Severity
	}
	return diagnostic.Diagnostic{
		Code:     code,
		Severity: severity,
		Message:  message,
		Location: location,
	}
}
