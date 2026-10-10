package scc

import (
	"database/sql"
	"fmt"
	"time"
)

// The reporting runtime (S4-B).
//
// The compiler resolves every query against the target's storage vocabulary
// and emits it as data: one cell per (range, metric), one group query per
// range. This file supplies the mechanism — the calendar arithmetic that turns
// a declared window into two instants, and the two executors that bind those
// instants and read the rows. The window bounds are computed at request time
// from the process's own clock, which is the same clock that wrote the rows,
// so a window identity holds at any instant.
//
// Every value binds, never interpolates: the window's two bounds come first
// (the range's from/to), the metric's declared scope values second.

// Stamp is the storage format of a timestamp, and the format every window
// bound is rendered in. A lexicographic comparison over it is a chronological
// one, which is what makes the range predicates correct.
const Stamp = "2006-01-02 15:04:05"

// Bound is one side of a declared window: a calendar anchor plus its offsets.
// Unbounded marks an open side — no predicate, no binding.
type Bound struct {
	Unbounded bool
	Anchor    string
	Years     int
	Months    int
	Days      int
}

// Range is one named window.
type Range struct {
	From Bound
	To   Bound
}

// BoundTime evaluates one side of a window against an instant.
//
// The anchors are the declared closed set: day is midnight today, week is the
// Monday of the current ISO week at midnight, month is the first of the month
// at midnight, year is the first of January at midnight. Offsets apply in
// years → months → days order, the order that keeps a month-long window a
// month long.
func BoundTime(now time.Time, b Bound) time.Time {
	now = now.UTC()
	y, m, d := now.Date()
	base := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	var anchored time.Time
	switch b.Anchor {
	case "week":
		// Monday is weekday 1 in Go and day 1 of an ISO week; a Sunday
		// belongs to the week that began six days earlier.
		delta := int(base.Weekday()) - 1
		if delta < 0 {
			delta = 6
		}
		anchored = base.AddDate(0, 0, -delta)
	case "month":
		anchored = time.Date(y, m, 1, 0, 0, 0, 0, time.UTC)
	case "year":
		anchored = time.Date(y, 1, 1, 0, 0, 0, 0, time.UTC)
	default:
		anchored = base
	}
	return anchored.AddDate(b.Years, b.Months, b.Days)
}

// StampNow renders the current instant in the storage stamp format. The
// artifact owns the row's timestamps — they are injected columns, not
// client-submitted fields — so the write path stamps them rather than
// accepting them.
func StampNow() string {
	return time.Now().UTC().Format(Stamp)
}

// RangeBindings renders a window's two bounds as bound values, skipping an
// open side.
func RangeBindings(r Range, now time.Time) []any {
	var out []any
	if !r.From.Unbounded {
		out = append(out, BoundTime(now, r.From).Format(Stamp))
	}
	if !r.To.Unbounded {
		out = append(out, BoundTime(now, r.To).Format(Stamp))
	}
	return out
}

// Cell is one (range, metric) scalar query, as the compiler composed it.
type Cell struct {
	Range  string
	Metric string
	SQL    string
}

// RunCells executes the range × metric matrix and answers the grid the wire
// contract's cells address: range → metric → value. A window with no rows
// answers 0 — the empty-coercion the aggregate vocabulary bakes in.
func RunCells(db *sql.DB, ranges map[string]Range, scopes map[string][]string, cells []Cell) (map[string]map[string]any, error) {
	now := time.Now()
	out := map[string]map[string]any{}
	for _, cell := range cells {
		r, ok := ranges[cell.Range]
		if !ok {
			return nil, fmt.Errorf("reporting cell names range %q, which the artifact does not declare", cell.Range)
		}
		args := RangeBindings(r, now)
		args = append(args, stringsToAny(scopes[cell.Metric])...)
		var value sql.NullFloat64
		if err := db.QueryRow(cell.SQL, args...).Scan(&value); err != nil {
			return nil, fmt.Errorf("reporting cell %s/%s: %w", cell.Range, cell.Metric, err)
		}
		if out[cell.Range] == nil {
			out[cell.Range] = map[string]any{}
		}
		if value.Valid {
			out[cell.Range][cell.Metric] = value.Float64
		} else {
			out[cell.Range][cell.Metric] = float64(0)
		}
	}
	return out, nil
}

// GroupQuery is one range's GROUP BY query of a breakdown region.
type GroupQuery struct {
	Range string
	SQL   string
}

// GroupKey is one declared key of a closed-set grouping axis.
type GroupKey struct {
	Key   string
	Label string
}

// RunBreakdown executes one grouping region: one query per range, the rows
// keyed by the grouping expression, and the declared closed set zero-filled so
// every range answers every key. A runtime set (a bucket or a via dimension)
// declares no keys, and the rows the queries produced are the answer.
func RunBreakdown(db *sql.DB, ranges map[string]Range, scope []string, queries []GroupQuery, keys []GroupKey) ([]map[string]any, error) {
	now := time.Now()
	rangeNames := make([]string, 0, len(queries))
	values := map[string]map[string]float64{}
	order := []string{}
	for _, query := range queries {
		r, ok := ranges[query.Range]
		if !ok {
			return nil, fmt.Errorf("breakdown query names range %q, which the artifact does not declare", query.Range)
		}
		args := RangeBindings(r, now)
		args = append(args, stringsToAny(scope)...)
		rows, err := db.Query(query.SQL, args...)
		if err != nil {
			return nil, fmt.Errorf("breakdown query %s: %w", query.Range, err)
		}
		rangeNames = append(rangeNames, query.Range)
		for rows.Next() {
			var key sql.NullString
			var value sql.NullFloat64
			if err := rows.Scan(&key, &value); err != nil {
				rows.Close()
				return nil, err
			}
			k := ""
			if key.Valid {
				k = key.String
			}
			if _, seen := values[k]; !seen {
				values[k] = map[string]float64{}
				order = append(order, k)
			}
			if value.Valid {
				values[k][query.Range] = value.Float64
			} else {
				values[k][query.Range] = 0
			}
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return nil, err
		}
		rows.Close()
	}
	if len(keys) == 0 {
		for _, k := range order {
			keys = append(keys, GroupKey{Key: k, Label: k})
		}
	}
	out := make([]map[string]any, 0, len(keys))
	for _, declared := range keys {
		perRange := map[string]any{}
		for _, name := range rangeNames {
			perRange[name] = values[declared.Key][name]
		}
		out = append(out, map[string]any{"key": declared.Key, "values": perRange})
	}
	return out, nil
}

func stringsToAny(values []string) []any {
	out := make([]any, 0, len(values))
	for _, v := range values {
		out = append(out, v)
	}
	return out
}
