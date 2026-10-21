// Package analytics implements the analysis track: the compile-time half of
// agent analytics (S7a).
//
// The division of labour it inherits from the reporting track (S4-B):
//
//	BIR / CapIR      decides what is true (entities, fields, auth tiers)
//	Analysis Spec    decides which query shapes to project over that truth
//
// An analysis spec may reference business facts but may never invent them.
//
// # Vocabulary ownership
//
// The agg / range / bucket / via vocabularies are NOT declared here. They have
// exactly one authoritative definition — the reporting pattern's closed sets in
// internal/pattern — and this package reads them through
// internal/pattern's exported vocabulary accessors. A second copy here would be
// a drift bug waiting to happen: reporting would accept an agg the analysis
// track rejects, and the two tracks would answer the same question
// differently. See vocabulary.go for the accessor surface and its test.
//
// What this package DOES own is the analysis-only vocabulary that reporting has
// no counterpart for: the query order keys, the compare kinds, and the require
// (correlated EXISTS) forms. Those are declared here because they exist only in
// analysis.yaml.
package analytics

import (
	"fmt"
	"sort"

	"gopkg.in/yaml.v3"
)

// SupportedVersions lists accepted analysis spec versions.
var SupportedVersions = []string{"0.1"}

// DefaultFilename is the file `scc analytics` looks for inside an app directory.
const DefaultFilename = "analysis.yaml"

// Order closed set. value_* sorts the (single) measure column; key_* sorts the
// (single) dimension key. At most one of each is meaningful, which is what the
// "at most one dimension / at most one measure" rules below protect.
const (
	OrderValueAsc  = "value_asc"
	OrderValueDesc = "value_desc"
	OrderKeyAsc    = "key_asc"
	OrderKeyDesc   = "key_desc"
)

// Orders is the closed set of order keys.
var Orders = []string{OrderValueAsc, OrderValueDesc, OrderKeyAsc, OrderKeyDesc}

// Compare kinds (closed set).
const (
	ComparePrevious = "previous"
	CompareYearAgo  = "year_ago"
)

// CompareKinds is the closed set of compare.kind values.
var CompareKinds = []string{ComparePrevious, CompareYearAgo}

// TwinIDSuffix is appended to a query's id to name the baseline twin a compare
// request is lowered into. It is a shared constant rather than a literal so the
// compiler that DERIVES the twin (compareTwin) and the validator that reserves
// its id (validateCompare) can never disagree on the name — a drift there would
// let a declared query collide with a derived one, which is the PRES-033 defect
// the reservation exists to prevent.
const TwinIDSuffix = "_prev"

// RequireWindowInherit reuses the query window on the require entity's date
// column. It is the only accepted value: a require declares either this or an
// independent Window, and the two combined are ambiguous about which edge the
// window is anchored to.
const RequireWindowInherit = "inherit"

// Require link kinds (closed set).
const LinkWithinDaysBeforeClose = "within_days_before_close"

// RequireLinkKinds is the closed set of require.link.kind values.
var RequireLinkKinds = []string{LinkWithinDaysBeforeClose}

// MaxRequireLinkDays bounds a require.link day span. A larger span is not a
// stricter filter, it is an unbounded scan wearing a number.
const MaxRequireLinkDays = 3650

// Duration pick and window closed sets.
//
// A duration measure asks "how long, in days, from a correlated entity's
// earliest date to this row's date". Only one pick is defined — `min`, the
// earliest correlated date — and only one window — `all`, the correlated
// entity's whole history — because those are the two the authoritative
// lowering spells. A second value would be a second SQL shape, not a new
// token here.
const (
	DurationPickMin   = "min"
	DurationWindowAll = "all"
)

// DurationPicks is the closed set of duration from.pick values.
var DurationPicks = []string{DurationPickMin}

// DurationWindows is the closed set of duration from.window values.
var DurationWindows = []string{DurationWindowAll}

// Document is a whole analysis.yaml.
type Document struct {
	Version string  `yaml:"version" json:"version"`
	App     string  `yaml:"app" json:"app"`
	Queries []Query `yaml:"queries" json:"queries"`
}

// Query is one analysis query declaration.
type Query struct {
	ID         string      `yaml:"id" json:"id"`
	Label      string      `yaml:"label" json:"label,omitempty"`
	Entity     string      `yaml:"entity" json:"entity"`
	DateField  string      `yaml:"date_field" json:"date_field,omitempty"`
	Window     *Window     `yaml:"window" json:"window,omitempty"`
	Requires   []Require   `yaml:"requires" json:"requires,omitempty"`
	Dimensions []Dimension `yaml:"dimensions" json:"dimensions,omitempty"`
	Measures   []Measure   `yaml:"measures" json:"measures,omitempty"`
	Order      string      `yaml:"order" json:"order,omitempty"`
	// Limit is optional: nil means unlimited; a non-nil value < 1 is rejected.
	Limit *int `yaml:"limit" json:"limit,omitempty"`
	// Compare requests a baseline twin query.
	Compare *Compare `yaml:"compare" json:"compare,omitempty"`
}

// Require is a correlated EXISTS on another entity.
type Require struct {
	Entity    string         `yaml:"entity" json:"entity"`
	Correlate string         `yaml:"correlate" json:"correlate"`
	DateField string         `yaml:"date_field" json:"date_field"`
	Window    *RequireWindow `yaml:"window" json:"window,omitempty"`
	Link      *RequireLink   `yaml:"link" json:"link,omitempty"`
	Not       bool           `yaml:"not" json:"not,omitempty"`
}

// RequireLink is a row-relative constraint between require.date_field and the
// query date anchor.
type RequireLink struct {
	Kind string `yaml:"kind" json:"kind"`
	Days int    `yaml:"days" json:"days"`
}

// RequireWindow is a require entity's own window: either the single value
// "inherit", or an independent Window. The two are mutually exclusive by type —
// a declaration carrying both cannot be decoded, so the ambiguity is a decode
// error rather than a rule the validator has to police.
type RequireWindow struct {
	Inherit bool
	Spec    *Window
}

// UnmarshalYAML accepts either the bare scalar `inherit` or a window object.
// Decoding both shapes on one key is what makes "inherit XOR an independent
// window" structural: a scalar that is not `inherit` cannot decode at all, so
// there is no third state the validator would have to reject.
func (w *RequireWindow) UnmarshalYAML(node *yaml.Node) error {
	if node == nil {
		return nil
	}
	if node.Kind == yaml.ScalarNode {
		if node.Value != RequireWindowInherit {
			return fmt.Errorf("requires window scalar must be %q", RequireWindowInherit)
		}
		w.Inherit = true
		return nil
	}
	// Decode the key set explicitly: yaml.v3 ignores keys a struct does not
	// declare, so `node.Decode(&win)` would accept a misspelled `window_day`
	// and silently run with the zero value. The rest of the spec is decoded
	// with KnownFields(true); this one nested shape must agree.
	var raw map[string]any
	if err := node.Decode(&raw); err != nil {
		return fmt.Errorf("requires window: %w", err)
	}
	keys := make([]string, 0, len(raw))
	for key := range raw {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		switch key {
		case "kind", "period", "window_days", "offset":
		default:
			return fmt.Errorf("requires window: unknown key %q (allowed: kind, period, window_days, offset)", key)
		}
	}
	var win Window
	if err := node.Decode(&win); err != nil {
		return fmt.Errorf("requires window: %w", err)
	}
	if win.Period == "" {
		return fmt.Errorf("requires window object needs period")
	}
	w.Spec = &win
	return nil
}

// MarshalYAML renders the window back to its declared shape so a decode/encode
// round trip is stable — the determinism gate compares compiled output bytes.
func (w RequireWindow) MarshalYAML() (any, error) {
	if w.Spec != nil {
		return *w.Spec, nil
	}
	return RequireWindowInherit, nil
}

// RequireInherit reports whether the require reuses the query window.
//
// It answers "what is this require's window relationship", not "does a window
// apply". A require carrying a row link has no window of its own — the link's
// day span is the constraint — so it reports false. That makes it the wrong
// question for the link conflict check: a declaration of `window: inherit`
// ALONGSIDE a link is the error, and by the time this returns false the
// declared inherit has already been erased from view. DeclaresInheritWindow
// below is the question the validator needs.
func (r Require) RequireInherit() bool {
	if r.Link != nil {
		return false
	}
	if r.Window == nil {
		return true
	}
	return r.Window.Inherit
}

// DeclaresInheritWindow reports whether the declaration explicitly carries
// `window: inherit`, regardless of whether a link is also present.
//
// This is what PRES-065 asks: the conflict is between two DECLARED things, so
// the check must read the declaration rather than the resolved intent. Reading
// RequireInherit here would make the conflict unrepresentable — the one case
// the rule exists for is the one case it would miss.
func (r Require) DeclaresInheritWindow() bool {
	return r.Window != nil && r.Window.Inherit
}

// IndependentWindow returns the require's own window, or nil when it inherits.
func (r Require) IndependentWindow() *Window {
	if r.Window == nil || r.Window.Inherit {
		return nil
	}
	return r.Window.Spec
}

// Compare requests a baseline twin query.
type Compare struct {
	Kind string `yaml:"kind" json:"kind"`
}

// Window is a time window on a query. The period/kind vocabulary is NOT
// declared here — it comes from the reporting track's range closed set.
type Window struct {
	Kind       string `yaml:"kind" json:"kind,omitempty"` // calendar|rolling, default calendar
	Period     string `yaml:"period" json:"period"`
	WindowDays int    `yaml:"window_days" json:"window_days,omitempty"`
	Offset     int    `yaml:"offset" json:"offset,omitempty"`
}

// Dimension is one grouping key: an own-entity enum/boolean, a via chain of
// parent-ward reference hops, or a bucket.
type Dimension struct {
	Field string `yaml:"field" json:"field"`
	Name  string `yaml:"name" json:"name,omitempty"`
	// Via is the chain of reference-field hops to traverse before resolving
	// Field. Every hop is parent-ward, which is what keeps the aggregate's
	// grain intact: following a foreign key joins at most one row.
	Via    []string `yaml:"via" json:"via,omitempty"`
	Bucket string   `yaml:"bucket" json:"bucket,omitempty"`
}

// ResultName is the dimension column name in the result set.
func (d Dimension) ResultName() string {
	if d.Name != "" {
		return d.Name
	}
	return d.Field
}

// Measure is one aggregated column. The agg closed set is NOT declared here —
// it comes from the reporting track's agg closed set.
type Measure struct {
	Name string `yaml:"name" json:"name"`
	Agg  string `yaml:"agg" json:"agg"`
	// Field, Per and Duration are mutually exclusive ways to name what the
	// measure aggregates; the cross-field rules live in validateMeasures.
	Field    string           `yaml:"field" json:"field,omitempty"`
	Per      string           `yaml:"per" json:"per,omitempty"`
	Duration *MeasureDuration `yaml:"duration" json:"duration,omitempty"`
	Filter   []Predicate      `yaml:"filter" json:"filter,omitempty"`
}

// MeasureDuration is a day-span measure: the distance between a correlated
// entity's picked date and a date field on the query entity itself. It is the
// analysis-only "how long until" shape (Visit → Deal decision time).
type MeasureDuration struct {
	From    DurationFrom `yaml:"from" json:"from"`
	ToField string       `yaml:"to_field" json:"to_field"`
}

// DurationFrom locates the span's start on a correlated entity.
//
// Entity names the correlated entity; Correlate is the reference field both
// the query entity and the correlated entity carry (they must point at the
// same target, exactly as a require's correlate pair); DateField is the
// temporal field the span starts from; Pick selects which correlated date
// (only `min` is defined); Window selects which correlated rows count (only
// `all` is defined).
type DurationFrom struct {
	Entity    string `yaml:"entity" json:"entity"`
	Correlate string `yaml:"correlate" json:"correlate"`
	DateField string `yaml:"date_field" json:"date_field"`
	Pick      string `yaml:"pick" json:"pick"`
	Window    string `yaml:"window" json:"window"`
}

// Predicate is one measure scope filter.
type Predicate struct {
	Field  string   `yaml:"field" json:"field"`
	Op     string   `yaml:"op" json:"op"`
	Values []string `yaml:"values,omitempty" json:"values,omitempty"`
}

// ViaGroupingPrimaryKey groups by the joined entity row id after a via chain.
// It needs no field resolution: the lowering knows the joined row's own key.
const ViaGroupingPrimaryKey = "id"
