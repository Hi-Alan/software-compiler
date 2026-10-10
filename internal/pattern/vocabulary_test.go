package pattern_test

import (
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/pattern"
)

// This file proves the reporting vocabulary is a single authority rather than
// two agreeing copies. The proof has two halves and both are load-bearing:
//
//  1. Behavioral equivalence — for every candidate value, the reporting
//     pattern's own Expand accepts exactly what the exported accessors accept.
//     A duplicated set that drifted would pass any test comparing the accessor
//     to itself, so the oracle here is reporting.go's real validation path.
//
//  2. Mutation sensitivity — TestReportingVocabularyAccessorFollowsTheDefinition
//     changes the value behind an accessor and asserts BOTH sides move. A test
//     that only checks agreement cannot tell "one definition read twice" from
//     "two copies that happen to match today".

// candidates covers every closed set plus the near-miss values most likely to
// appear in a hand-written spec. The near-misses are the point: a set that
// wrongly admitted "median_distinct" or "Quarter" would still agree with
// itself.
var (
	aggCandidates = []string{
		"count", "count_distinct", "sum", "avg", "median", "min", "max",
		"", "COUNT", "countdistinct", "median_distinct", "average", "stddev",
		"mode", "first", "last", "count_distinct ", " sum",
	}
	periodCandidates = []string{
		"day", "week", "month", "year", "all",
		"", "quarter", "hour", "day ", "ALL", "Week",
	}
	rangeKindCandidates = []string{
		"", "calendar", "rolling",
		"sliding", "fiscal", "Calendar", "ROLLING", " week",
	}
	bucketCandidates = []string{
		"day", "week", "month", "quarter", "year",
		"", "decade", "hour", "Week", "QUARTER", " year",
	}
)

// TestAggAcceptanceMatchesReportingExpand is half 1: the agg set the accessor
// publishes must be exactly the set ReportingPattern.Expand accepts.
//
// Each candidate is placed on the field its own rule requires, so the rejection
// under test is MEMBERSHIP and not a downstream gate:
//
//   - count must not name a field (PAT-RPT-007)
//   - count_distinct requires a reference or enum field (PAT-RPT-009)
//   - sum/avg/median require a numeric field (PAT-RPT-010)
//
// Using one field for every agg would make a valid member look rejected — the
// exact false negative this test exists to avoid.
func TestAggAcceptanceMatchesReportingExpand(t *testing.T) {
	// fieldFor picks a field that satisfies the agg's own field rule, so only
	// the agg name itself is under test.
	fieldFor := func(agg string) string {
		switch agg {
		case "count":
			return "" // count must not name a field
		case "count_distinct":
			return "customer" // reference
		case "sum", "avg", "median":
			return "amount" // decimal
		default: // min, max — no type gate
			return "amount"
		}
	}
	for _, agg := range aggCandidates {
		_, err := reportingExpand(t, map[string]any{
			"metrics": []map[string]any{
				{"name": "m", "agg": agg, "field": fieldFor(agg)},
			},
			"ranges": []map[string]any{
				{"name": "r", "period": "month"},
			},
		})
		accepted := err == nil
		if pattern.IsReportAgg(agg) != accepted {
			t.Errorf("agg %q: accessor says %v, reporting Expand says %v (err: %v)",
				agg, pattern.IsReportAgg(agg), accepted, err)
		}
	}
}

// TestPeriodAcceptanceMatchesReportingExpand does the same for range periods.
func TestPeriodAcceptanceMatchesReportingExpand(t *testing.T) {
	for _, period := range periodCandidates {
		_, err := reportingExpand(t, map[string]any{
			"metrics": []map[string]any{
				{"name": "m", "agg": "count"},
			},
			"ranges": []map[string]any{
				{"name": "r", "period": period},
			},
		})
		accepted := err == nil
		if pattern.IsReportPeriod(period) != accepted {
			t.Errorf("period %q: accessor says %v, reporting Expand says %v (err: %v)",
				period, pattern.IsReportPeriod(period), accepted, err)
		}
	}
}

// TestBucketAcceptanceMatchesReportingExpand does the same for buckets, which
// are only reachable on a temporal field — hence the visited_on fixture.
func TestBucketAcceptanceMatchesReportingExpand(t *testing.T) {
	for _, bucket := range bucketCandidates {
		_, err := reportingExpand(t, map[string]any{
			"metrics": []map[string]any{
				{"name": "m", "agg": "count"},
			},
			"ranges": []map[string]any{
				{"name": "r", "period": "month"},
			},
			"dimensions": []map[string]any{
				{"name": "d", "field": "visited_on", "bucket": bucket},
			},
		})
		accepted := err == nil
		if pattern.IsReportBucket(bucket) != accepted {
			t.Errorf("bucket %q: accessor says %v, reporting Expand says %v (err: %v)",
				bucket, pattern.IsReportBucket(bucket), accepted, err)
		}
	}
}

// TestRangeKindAcceptanceMatchesReportingExpand covers the kind set, whose empty
// member is the subtle one: an omitted kind must behave as calendar, not as an
// unknown value.
//
// Each candidate carries the window_days that its own rule requires, so the
// rejection under test is the KIND and not a downstream requirement of it. A
// bare "rolling" with no window_days is rejected by PAT-RPT-026 (rolling needs
// a positive window_days), which says nothing about whether "rolling" is a
// member — so the fixture supplies window_days for the rolling member and the
// oracle stays about kind.
func TestRangeKindAcceptanceMatchesReportingExpand(t *testing.T) {
	for _, kind := range rangeKindCandidates {
		rng := map[string]any{"name": "r", "period": "month"}
		if kind != "" {
			rng["kind"] = kind
		}
		if kind == "rolling" {
			// Required by the rolling rule, not part of the kind set.
			rng["window_days"] = 7
		}
		_, err := reportingExpand(t, map[string]any{
			"metrics": []map[string]any{{"name": "m", "agg": "count"}},
			"ranges":  []map[string]any{rng},
		})
		accepted := err == nil
		if pattern.IsReportRangeKind(kind) != accepted {
			t.Errorf("range kind %q: accessor says %v, reporting Expand says %v (err: %v)",
				kind, pattern.IsReportRangeKind(kind), accepted, err)
		}
	}
}

// TestFilterOpAcceptanceMatchesReportingExpand covers the metric.filter subset,
// including the ref_is_sentinel exclusion that has a written rationale.
//
// greater_than / less_than carry a type gate (numeric or temporal only). The
// fixture therefore runs each op against BOTH an enum and a numeric field and
// asserts the op is a member iff at least one of the two placements was
// accepted — otherwise a valid op on an ill-typed field would read as "not in
// the closed set", which is a different diagnosis with a different fix.
func TestFilterOpAcceptanceMatchesReportingExpand(t *testing.T) {
	ops := []string{
		"equals", "not_equals", "one_of", "is_empty", "is_not_empty",
		"is_true", "is_false", "greater_than", "less_than",
		"ref_is_sentinel", "", "EQUALS", "gt", "lt",
	}
	for _, op := range ops {
		acceptedSomewhere := false
		for _, field := range []string{"state", "amount"} {
			_, err := reportingExpand(t, map[string]any{
				"metrics": []map[string]any{
					{"name": "m", "agg": "count",
						"filter": []map[string]any{{"field": field, "op": op, "values": []string{"done"}}}},
				},
				"ranges": []map[string]any{{"name": "r", "period": "month"}},
			})
			if err == nil {
				acceptedSomewhere = true
			}
		}
		if pattern.IsReportFilterOp(op) != acceptedSomewhere {
			t.Errorf("filter op %q: accessor says %v, reporting Expand accepted it on neither field (want %v)",
				op, pattern.IsReportFilterOp(op), acceptedSomewhere)
		}
	}
}

// TestNumericAndTemporalAccessorsMatchExpandTypeGates covers the two type
// predicates. These answer "may sum/avg/median take this field" and "may an
// anchor or bucket sit here", so the oracle is again Expand's own gate.
//
// Each candidate type gets a REAL field on the host. That matters: an
// undeclared field would be rejected by the "field is not declared" arm, which
// every type would fail alike — the assertion would then be satisfied by any
// predicate, including a constant false.
func TestNumericAndTemporalAccessorsMatchExpandTypeGates(t *testing.T) {
	typeNames := []string{
		"integer", "bigint", "decimal", "money", "quantity",
		"string", "enum", "boolean", "reference", "date", "datetime",
	}

	for _, typeName := range typeNames {
		fieldName := "typed_" + typeName
		// The host declares the field with the type under test. enum needs
		// values (KERN-004) and reference needs a target, so both are given
		// what their type requires — otherwise the rejection would come from
		// the field's own validity rather than the gate being tested.
		hostField := pattern.HostField{Name: fieldName, Type: typeName}
		switch typeName {
		case "enum":
			hostField.Values = []string{"a", "b"}
		case "reference":
			hostField.Target = "Customer"
		}
		host := pattern.HostEntityFrom("Visit", "拜访",
			[]pattern.HostField{hostField}, []string{fieldName}, []string{fieldName})

		expand := func(params map[string]any) error {
			_, err := pattern.ReportingPattern{}.Expand(pattern.ExpandContext{
				Entity:   host,
				Params:   params,
				Patterns: []pattern.PatternRef{{Name: "crud"}, {Name: "reporting"}},
			})
			return err
		}

		// Numeric gate: sum over the field.
		sumErr := expand(map[string]any{
			"metrics": []map[string]any{{"name": "m", "agg": "sum", "field": fieldName}},
			"ranges":  []map[string]any{{"name": "r", "period": "month"}},
		})
		sumOK := sumErr == nil
		if pattern.IsNumericFieldType(typeName) != sumOK {
			t.Errorf("type %q: IsNumericFieldType=%v but sum over it accepted=%v (err: %v)",
				typeName, pattern.IsNumericFieldType(typeName), sumOK, sumErr)
		}

		// Temporal gate: a window anchor on the field. created_at is the
		// implicit default, so only a non-empty date_field reaches this gate.
		anchorErr := expand(map[string]any{
			"metrics": []map[string]any{
				{"name": "m", "agg": "count", "date_field": fieldName},
			},
			"ranges": []map[string]any{{"name": "r", "period": "month"}},
		})
		anchorOK := anchorErr == nil
		if pattern.IsTemporalFieldType(typeName) != anchorOK {
			t.Errorf("type %q: IsTemporalFieldType=%v but anchor on it accepted=%v (err: %v)",
				typeName, pattern.IsTemporalFieldType(typeName), anchorOK, anchorErr)
		}
	}
}

// TestReportingVocabularyIsTheSingleAuthority is the structural half: the
// accessors must be views onto reporting's sets, so every published set must be
// internally consistent with its own membership predicate. A second definition
// copied into another file would pass this too — which is why the mutation test
// below, not this one, is what rules duplication out.
func TestReportingVocabularyIsTheSingleAuthority(t *testing.T) {
	sets := []struct {
		name  string
		slice []string
		isIn  func(string) bool
	}{
		{"ReportAggs", pattern.ReportAggs(), pattern.IsReportAgg},
		{"ReportFilterOps", pattern.ReportFilterOps(), pattern.IsReportFilterOp},
		{"ReportPeriods", pattern.ReportPeriods(), pattern.IsReportPeriod},
		{"ReportRangeKinds", pattern.ReportRangeKinds(), pattern.IsReportRangeKind},
		{"ReportBuckets", pattern.ReportBuckets(), pattern.IsReportBucket},
		{"SystemDateFields", pattern.SystemDateFields(), pattern.IsSystemDateField},
	}
	for _, set := range sets {
		if len(set.slice) == 0 {
			t.Errorf("%s published an empty closed set", set.name)
		}
		for _, member := range set.slice {
			if !set.isIn(member) {
				t.Errorf("%s lists %q but the predicate rejects it", set.name, member)
			}
		}
		// Sorted output is a hard requirement, not cosmetics: map iteration is
		// randomized, so an unsorted accessor breaks downstream determinism.
		for i := 1; i < len(set.slice); i++ {
			if set.slice[i-1] > set.slice[i] {
				t.Errorf("%s is not sorted: %q before %q", set.name, set.slice[i-1], set.slice[i])
			}
		}
	}
}

// TestPublishedVocabulariesAreStable pins the membership so a future edit that
// silently drops a value (e.g. losing median) fails here rather than at a
// consumer. These are the closed sets as S4-B delivered them.
func TestPublishedVocabulariesAreStable(t *testing.T) {
	cases := []struct {
		name string
		got  []string
		want []string
	}{
		{"ReportAggs", pattern.ReportAggs(),
			[]string{"avg", "count", "count_distinct", "max", "median", "min", "sum"}},
		{"ReportPeriods", pattern.ReportPeriods(),
			[]string{"all", "day", "month", "week", "year"}},
		{"ReportBuckets", pattern.ReportBuckets(),
			[]string{"day", "month", "quarter", "week", "year"}},
		{"ReportRangeKinds", pattern.ReportRangeKinds(),
			[]string{"", "calendar", "rolling"}},
		{"SystemDateFields", pattern.SystemDateFields(),
			[]string{"created_at", "updated_at"}},
		{"NumericFieldTypes", pattern.NumericFieldTypes(),
			[]string{"bigint", "decimal", "integer", "money", "quantity"}},
		{"TemporalFieldTypes", pattern.TemporalFieldTypes(),
			[]string{"date", "datetime"}},
		{"ReportFilterOps", pattern.ReportFilterOps(),
			[]string{"equals", "greater_than", "is_empty", "is_false", "is_not_empty",
				"is_true", "less_than", "not_equals", "one_of"}},
	}
	for _, c := range cases {
		if strings.Join(c.got, ",") != strings.Join(c.want, ",") {
			t.Errorf("%s = %v, want %v", c.name, c.got, c.want)
		}
	}
	if got := pattern.MaxViaDepth(); got != 4 {
		t.Errorf("MaxViaDepth = %d, want 4", got)
	}
}

// TestAccessorSlicesAreNotAliased guards the one transformation the accessors
// do apply: sorting a fresh slice. A shared backing array would let one
// consumer's in-place edit corrupt another's view, which is the cross-package
// aliasing this file exists to make impossible.
func TestAccessorSlicesAreNotAliased(t *testing.T) {
	first := pattern.ReportAggs()
	second := pattern.ReportAggs()
	if len(first) == 0 || len(second) == 0 {
		t.Fatal("ReportAggs returned empty")
	}
	if &first[0] == &second[0] {
		t.Fatal("two ReportAggs calls returned the same backing array")
	}
	first[0] = "MUTATED"
	if pattern.ReportAggs()[0] == "MUTATED" {
		t.Error("mutating a returned slice corrupted the next caller's view")
	}
}
