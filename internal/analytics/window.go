package analytics

// window.go — the analytics track's own window-bound evaluation.
//
// # Provenance (attribution, not a cross-track import)
//
// The two functions below are a behaviour-for-behaviour port of the reporting
// track's internal/lower/reporting.go reportingWindowBounds + shiftBound
// (internal/lower/reporting.go:115-166), which are themselves line-for-line
// isomorphic to sc-mini's internal/pass/lower_backend.go windowBounds +
// shiftBound (lower_backend.go:938-993). The offsets and the anchor switch are
// identical; only the carrier type differs (tir2.Bound vs Bound here).
//
// It is reproduced here rather than imported on purpose. `tir2.Bound` and
// `reportingWindowBounds` are the REPORTING track's vocabulary; reaching into
// internal/lower from the analysis track would let one track's carrier grow
// the other's fields — exactly the coupling the package doc (types.go) says
// the two tracks keep apart. They share their *vocabulary* (the period closed
// set, read through internal/pattern), not their carriers.

// Bound is one side of a query window: an offsets-from-anchor expression the
// executor evaluates in LOCAL time (the stored timestamps are UTC; the
// boundary is converted before it is used as a parameter).
//
// An empty Anchor means that side is unbounded. Years, Months and Days stay
// apart rather than being summed into a day count because a month is not
// thirty days: turning `monthStart + 1 month` into `monthStart + 30 days`
// would put the end of February in March.
//
// The zero value omits every offset (omitempty), so `{anchor: month}` — the
// closing edge of a `period: month` window — serialises without a `months: 0`
// the executor would have to agree to ignore.
type Bound struct {
	// Anchor names the calendar instant the offsets are measured from: one of
	// day, week, month or year.
	Anchor string `json:"anchor,omitempty" yaml:"anchor,omitempty"`
	Years  int    `json:"years,omitempty" yaml:"years,omitempty"`
	Months int    `json:"months,omitempty" yaml:"months,omitempty"`
	Days   int    `json:"days,omitempty" yaml:"days,omitempty"`
}

// The calendar anchors a window bound may be measured from. They are the
// analytics track's own constants; the JSON token is what a consumer reads,
// and it is the same set the reporting track carries.
const (
	AnchorDay   = "day"
	AnchorWeek  = "week"
	AnchorMonth = "month"
	AnchorYear  = "year"
)

// windowBounds resolves a compiled window into its two bound sides.
//
// The rolling branch and the calendar switch are the port described in the
// file header. Two properties are load-bearing:
//
//   - period `all` yields an EMPTY bound on both sides (unbounded), matching
//     reporting's `return tir2.Bound{}, tir2.Bound{}, nil`.
//   - a non-zero offset shifts From and To ALIKE. Shifting only From would
//     widen the window into "the last two periods" instead of moving it, which
//     is the head error an offset can produce.
func windowBounds(w *WindowIR) (from, to Bound) {
	if w == nil {
		return Bound{}, Bound{}
	}
	if w.Kind == "rolling" {
		n := w.WindowDays
		if n <= 0 {
			n = 1
		}
		return Bound{Anchor: AnchorDay, Days: -(n - 1)},
			Bound{Anchor: AnchorDay, Days: 1}
	}
	switch w.Period {
	case "day":
		from, to = Bound{Anchor: AnchorDay}, Bound{Anchor: AnchorDay, Days: 1}
	case "week":
		from, to = Bound{Anchor: AnchorWeek}, Bound{Anchor: AnchorWeek, Days: 7}
	case "month":
		from, to = Bound{Anchor: AnchorMonth}, Bound{Anchor: AnchorMonth, Months: 1}
	case "year":
		from, to = Bound{Anchor: AnchorYear}, Bound{Anchor: AnchorYear, Years: 1}
	case "all":
		return Bound{}, Bound{}
	default:
		// Unreachable from a real spec: validateWindow rejects a period outside
		// the reporting closed set (PRES-038). Fail closed to the day window
		// rather than emit an unbounded side the author never asked for.
		from, to = Bound{Anchor: AnchorDay}, Bound{Anchor: AnchorDay, Days: 1}
	}

	if w.Offset != 0 {
		from = shiftBound(from, w.Period, w.Offset)
		to = shiftBound(to, w.Period, w.Offset)
	}
	return from, to
}

// shiftBound moves one side of a window by whole periods. Both sides move by
// the same step. Rolling and unbounded windows never reach here with an offset
// (validateWindow rejects the declaration), so the default is a deliberate
// no-op rather than a silent correction.
func shiftBound(b Bound, period string, offset int) Bound {
	switch period {
	case "day":
		b.Days += offset
	case "week":
		b.Days += 7 * offset
	case "month":
		b.Months += offset
	case "year":
		b.Years += offset
	}
	return b
}

// Canonical layouts for a window parameter's Layout (the storage format the
// executor uses when materialising a bound — not a language spelling). Same
// vocabulary reporting carries, declared here because a consumer reads the
// JSON string.
const (
	LayoutDate     = "2006-01-02"
	LayoutDateTime = "2006-01-02 15:04:05"
)

// paramLayout returns the storage layout for a window parameter of the given
// BIR temporal type. Only `datetime` widens the date layout.
func paramLayout(kind string) string {
	if kind == "datetime" {
		return LayoutDateTime
	}
	return LayoutDate
}
