package pattern

import "sort"

// This file is the reporting track's vocabulary, exposed.
//
// # Why this file exists
//
// The agg / range / bucket / via vocabularies are declared once, as the
// unexported maps in reporting.go. That single definition is the point: the
// analysis track (S7a) must accept and reject exactly the same values, and a
// second copy in another package would be a drift bug waiting to happen —
// reporting would admit an agg the analysis track rejects, and the two tracks
// would answer the same question differently.
//
// Because those maps are unexported, no other package could reach them. This
// file closes that gap WITHOUT moving a single definition: every accessor
// below reads the same variable reporting.go's own validation reads, so there
// is still exactly one authority and no second copy of any value set.
//
// The rule this file follows is therefore strict: exported accessors and
// nothing else. No value set is declared, duplicated, reordered into a new
// literal, or "normalized" here. If reporting.go's judgment and an analytics
// query ever disagree, one of them stopped reading the variable — and
// TestReportingVocabularyIsTheSingleAuthority (internal/pattern) is what
// catches that.
//
// Sorted output is the one transformation applied, and it is applied to the
// *presentation* only: Go map iteration order is randomized, so an accessor
// returning map keys directly would produce a different order on every run and
// break the byte-determinism gate downstream. Sorting changes no membership.

// ReportAggs returns the closed set of aggregate names a metric may declare,
// sorted: count, count_distinct, sum, avg, median, min, max.
func ReportAggs() []string { return sortedKeys(reportAggs) }

// ReportFilterOps returns the closed set of metric.filter operators, sorted.
// ref_is_sentinel is deliberately absent — see reportFilterOps.
func ReportFilterOps() []string { return sortedKeys(reportFilterOps) }

// ReportPeriods returns the closed set of range period names, sorted:
// day, week, month, year, all.
func ReportPeriods() []string { return sortedKeys(reportPeriods) }

// ReportRangeKinds returns the closed set of range kinds, sorted. The empty
// string is a member: an omitted kind means calendar, and rejecting "" here
// would make "declare no kind" a different act from "declare calendar".
func ReportRangeKinds() []string { return sortedKeys(reportRangeKinds) }

// ReportBuckets returns the closed set of dimension bucket granularities,
// sorted: day, week, month, quarter, year.
func ReportBuckets() []string { return sortedKeys(reportBuckets) }

// SystemDateFields returns the managed timestamps the lowering injects on every
// table, sorted. Either is a valid implicit window anchor.
func SystemDateFields() []string { return sortedKeys(systemDateFields) }

// NumericFieldTypes returns the field types sum/avg/median may aggregate,
// sorted.
func NumericFieldTypes() []string { return sortedKeys(numericFieldTypes) }

// TemporalFieldTypes returns the types a window anchor or a bucket may sit on,
// sorted: date, datetime.
func TemporalFieldTypes() []string { return sortedKeys(temporalFieldTypes) }

// MaxViaDepth returns the via chain depth ceiling shared with S6c's ViaChain
// ruling.
func MaxViaDepth() int { return maxViaDepth }

// IsReportAgg reports whether agg is in the reporting closed set.
func IsReportAgg(agg string) bool { return reportAggs[agg] }

// IsReportFilterOp reports whether op is in the metric.filter subset.
func IsReportFilterOp(op string) bool { return reportFilterOps[op] }

// IsReportPeriod reports whether period is in the range period closed set.
func IsReportPeriod(period string) bool { return reportPeriods[period] }

// IsReportRangeKind reports whether kind is in the range kind closed set.
// The empty kind is a member: an omitted kind defaults to calendar.
func IsReportRangeKind(kind string) bool { return reportRangeKinds[kind] }

// IsReportBucket reports whether bucket is in the bucket closed set.
func IsReportBucket(bucket string) bool { return reportBuckets[bucket] }

// IsNumericFieldType reports whether a field of this declared type may be
// aggregated by sum, avg, or median.
func IsNumericFieldType(typeName string) bool { return numericFieldTypes[typeName] }

// IsTemporalFieldType reports whether a field of this declared type may carry a
// window anchor or a bucket.
func IsTemporalFieldType(typeName string) bool { return temporalFieldTypes[typeName] }

// IsSystemDateField reports whether name is one of the managed timestamps.
func IsSystemDateField(name string) bool { return systemDateFields[name] }

// sortedKeys returns a set's members in ascending order. It allocates a fresh
// slice every call: a shared backing array would let one consumer's in-place
// sort corrupt another's view, which is precisely the kind of cross-package
// aliasing this file exists to make impossible.
func sortedKeys(set map[string]bool) []string {
	if len(set) == 0 {
		return nil
	}
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
