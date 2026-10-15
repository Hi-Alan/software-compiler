package analytics

import (
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/pattern"
)

// This file is the catalog projection (S7a-2b, task goal 4): the compile-time
// artifact S7b's runtime and the per-app skill read instead of the BIR.
//
// # Which fields it may name
//
// The field table is derived from the SNAPSHOT — the same business-fact view
// the query lowering authorizes against — never from a presentation view's
// ReadShape. The two answer different questions: ReadShape is "what does some
// screen render", and a field no screen happens to render is still legitimately
// queryable (see Snapshot.QueryableFields). Cropping to ReadShape would make
// the analysis catalog a function of the UI, which is the wrong dependency
// direction, and it would also let a field the subject may NOT read leak in
// through a screen that renders it.
//
// # The leak rule
//
// A catalog is an authoring surface handed to a skill and a runtime, so it must
// not present a forbidden field as available. This projection therefore lists
// ONLY the fields the given subject may read, each with the authorization basis
// that admits it — sensitive / write_only / role-denied fields are omitted
// entirely, names included. The denial set is deliberately NOT enumerated here:
// it already travels in analytics.json's rejected_fields, and a catalog that
// listed every forbidden field's name would be the very leak this rule exists
// to prevent.
//
// # One vocabulary, not a second copy
//
// Every closed set below is read through its single authoritative definition:
// the reporting track's values come from internal/pattern's exported accessors
// (which read the same unexported variables reporting.go validates against),
// and the analysis-only values come from the consts in types.go. No value is
// re-listed, re-ordered into a new literal, or "normalized" here — doing so
// would be the drift bug the shared-vocabulary rule forbids.

// Catalog is the projected catalog.json: the queryable field table, the spec
// closed sets, and the app's own reporting-metric projection, all for one
// subject.
type Catalog struct {
	App     string `json:"app"`
	Subject string `json:"subject"`
	// Fields lists only the fields `Subject` may read, in declaration order.
	Fields []CatalogField `json:"fields"`
	// SpecVocabulary is the analysis.yaml closed-set vocabulary.
	SpecVocabulary SpecVocabulary `json:"spec_vocabulary"`
	// Metrics projects the app's declared reporting metrics per host entity.
	// Empty (never null) when the app declares no reporting pattern.
	Metrics []EntityMetrics `json:"metrics"`
}

// CatalogField is one queryable field. A reference carries its target, and an
// enum carries its declared value set — both are facts an analysis author
// needs (the enum set is the zero-fill closure) and neither is a column or
// table name.
type CatalogField struct {
	Entity string   `json:"entity"`
	Field  string   `json:"field"`
	Type   string   `json:"type"`
	Target string   `json:"target,omitempty"`
	Enum   []string `json:"enum,omitempty"`
	// Basis is why this subject may read the field: "unrestricted", or
	// "role:<subject>" when a field-security grant admits it. The token style
	// matches the IR's FieldGrant.Basis so a catalog and an analytics.ir.json
	// quote the same word.
	Basis string `json:"basis"`
}

// SpecVocabulary is every closed set an analysis.yaml may draw from. The
// reporting-owned sets are the analysis track's own view of S4's definitions;
// the analysis-only sets have no reporting counterpart.
type SpecVocabulary struct {
	// Version is the accepted analysis spec version set.
	Version []string `json:"version"`
	// Order / CompareKind / RequireLinkKind are analysis-only closed sets.
	Order           []string `json:"order"`
	CompareKind     []string `json:"compare_kind"`
	RequireLinkKind []string `json:"require_link_kind"`
	// The rest are the reporting track's closed sets, shared verbatim.
	Agg                []string `json:"agg"`
	Period             []string `json:"period"`
	RangeKind          []string `json:"range_kind"`
	Bucket             []string `json:"bucket"`
	FilterOp           []string `json:"filter_op"`
	NumericFieldTypes  []string `json:"numeric_field_types"`
	TemporalFieldTypes []string `json:"temporal_field_types"`
	SystemDateFields   []string `json:"system_date_fields"`
	MaxViaDepth        int      `json:"max_via_depth"`
}

// EntityMetrics is one host entity's reporting-metric projection. The entries
// restate the declaration as authoring hints for analysis.yaml; they are not
// analysis queries and the declaration's own names are not YAML keys.
type EntityMetrics struct {
	Entity     string                `json:"entity"`
	Metrics    []MetricProjection    `json:"metrics"`
	Ranges     []RangeProjection     `json:"ranges"`
	Dimensions []DimensionProjection `json:"dimensions"`
	Breakdowns []BreakdownProjection `json:"breakdowns"`
}

// MetricProjection is one declared reporting metric.
type MetricProjection struct {
	Name      string             `json:"name"`
	Label     string             `json:"label,omitempty"`
	Agg       string             `json:"agg"`
	Field     string             `json:"field,omitempty"`
	DateField string             `json:"date_field,omitempty"`
	Unit      string             `json:"unit,omitempty"`
	Filter    []FilterProjection `json:"filter,omitempty"`
}

// FilterProjection is one metric scope predicate.
type FilterProjection struct {
	Field  string   `json:"field"`
	Op     string   `json:"op"`
	Values []string `json:"values,omitempty"`
}

// RangeProjection is one declared named time window.
type RangeProjection struct {
	Name       string `json:"name"`
	Label      string `json:"label,omitempty"`
	Kind       string `json:"kind,omitempty"`
	Period     string `json:"period"`
	WindowDays int64  `json:"window_days,omitempty"`
	Offset     int    `json:"offset,omitempty"`
}

// DimensionProjection is one declared grouping axis.
type DimensionProjection struct {
	Name   string `json:"name"`
	Label  string `json:"label,omitempty"`
	Field  string `json:"field"`
	Via    string `json:"via,omitempty"`
	Bucket string `json:"bucket,omitempty"`
}

// BreakdownProjection references one metric and one dimension by name.
type BreakdownProjection struct {
	Name    string `json:"name"`
	Label   string `json:"label,omitempty"`
	Metric  string `json:"metric"`
	GroupBy string `json:"group_by"`
}

// BuildCatalog projects catalog.json for one subject.
//
// `snap` supplies the business facts and the authorization verdict; `cap`
// supplies the reporting-metric declarations. Nothing here reads the BIR or a
// presentation view: the queryable field set is the snapshot's answer, so the
// catalog cannot name a field the compile would refuse.
func BuildCatalog(snap *Snapshot, cap *capir.Document, subject string) *Catalog {
	cat := &Catalog{
		Fields:  []CatalogField{},
		Metrics: []EntityMetrics{},
	}
	if snap != nil {
		cat.App = snap.App
	}
	cat.Subject = subject
	cat.SpecVocabulary = specVocabulary()
	if snap == nil {
		return cat
	}

	for _, entity := range snap.Entities() {
		ent, ok := snap.Entity(entity)
		if !ok {
			continue
		}
		for _, field := range ent.FieldNames() {
			f := ent.Fields[field]
			if reason, _ := snap.FieldVisibilityOf(entity, field, subject); reason != Visible {
				continue
			}
			basis := "unrestricted"
			if len(f.ReadableBy) > 0 {
				basis = "role:" + subject
			}
			cat.Fields = append(cat.Fields, CatalogField{
				Entity: entity,
				Field:  field,
				Type:   f.Type,
				Target: f.Target,
				Enum:   append([]string(nil), f.Enum...),
				Basis:  basis,
			})
		}
	}

	cat.Metrics = projectMetrics(cap, snap, subject)
	return cat
}

// specVocabulary reads every closed set from its single definition.
func specVocabulary() SpecVocabulary {
	return SpecVocabulary{
		Version:            append([]string(nil), SupportedVersions...),
		Order:              append([]string(nil), Orders...),
		CompareKind:        append([]string(nil), CompareKinds...),
		RequireLinkKind:    append([]string(nil), RequireLinkKinds...),
		Agg:                pattern.ReportAggs(),
		Period:             pattern.ReportPeriods(),
		RangeKind:          pattern.ReportRangeKinds(),
		Bucket:             pattern.ReportBuckets(),
		FilterOp:           pattern.ReportFilterOps(),
		NumericFieldTypes:  pattern.NumericFieldTypes(),
		TemporalFieldTypes: pattern.TemporalFieldTypes(),
		SystemDateFields:   pattern.SystemDateFields(),
		MaxViaDepth:        pattern.MaxViaDepth(),
	}
}

// projectMetrics projects each host entity's reporting declarations, dropping
// any entry that consumes a field the subject cannot read. The same
// authorization question the field table asks is asked here, so the two
// sections of one catalog cannot disagree about what is available.
//
// A breakdown is kept only when both the metric and the dimension it references
// survived; a reference to a dropped entry would be a catalog row pointing at
// nothing. Ranges name no field and are always kept.
func projectMetrics(cap *capir.Document, snap *Snapshot, subject string) []EntityMetrics {
	out := []EntityMetrics{}
	if cap == nil {
		return out
	}
	for i := range cap.Entities {
		ec := &cap.Entities[i]
		if ec.Reporting == nil {
			continue
		}
		rep := ec.Reporting
		group := EntityMetrics{
			Entity:     ec.Entity,
			Metrics:    []MetricProjection{},
			Ranges:     []RangeProjection{},
			Dimensions: []DimensionProjection{},
			Breakdowns: []BreakdownProjection{},
		}

		keptMetric := map[string]bool{}
		for _, m := range rep.Metrics {
			if !metricAuthorized(snap, ec.Entity, m, subject) {
				continue
			}
			keptMetric[m.Name] = true
			group.Metrics = append(group.Metrics, projectMetric(m))
		}

		keptDim := map[string]bool{}
		for _, d := range rep.Dimensions {
			if !dimensionAuthorized(snap, ec.Entity, d, subject) {
				continue
			}
			keptDim[d.Name] = true
			group.Dimensions = append(group.Dimensions, DimensionProjection{
				Name: d.Name, Label: d.Label, Field: d.Field, Via: d.Via, Bucket: d.Bucket,
			})
		}

		for _, b := range rep.Breakdowns {
			if !keptMetric[b.Metric] || !keptDim[b.GroupBy] {
				continue
			}
			group.Breakdowns = append(group.Breakdowns, BreakdownProjection{
				Name: b.Name, Label: b.Label, Metric: b.Metric, GroupBy: b.GroupBy,
			})
		}

		for _, r := range rep.Ranges {
			group.Ranges = append(group.Ranges, RangeProjection{
				Name: r.Name, Label: r.Label, Kind: r.Kind, Period: r.Period,
				WindowDays: r.WindowDays, Offset: r.Offset,
			})
		}

		out = append(out, group)
	}
	return out
}

func projectMetric(m capir.MetricCap) MetricProjection {
	p := MetricProjection{
		Name: m.Name, Label: m.Label, Agg: m.Agg, Field: m.Field,
		DateField: m.DateField, Unit: m.Unit,
	}
	for _, f := range m.Filter {
		p.Filter = append(p.Filter, FilterProjection{
			Field: f.Field, Op: f.Op, Values: append([]string(nil), f.Values...),
		})
	}
	return p
}

// metricAuthorized reports whether every field a metric reads is queryable by
// the subject: its aggregate field, its window anchor (when it is a declared
// field rather than a managed timestamp), and its scope-filter fields.
func metricAuthorized(snap *Snapshot, entity string, m capir.MetricCap, subject string) bool {
	if m.Field != "" && !fieldVisible(snap, entity, m.Field, subject) {
		return false
	}
	if m.DateField != "" && !pattern.IsSystemDateField(m.DateField) &&
		!fieldVisible(snap, entity, m.DateField, subject) {
		return false
	}
	for _, f := range m.Filter {
		if f.Field == "" || pattern.IsSystemDateField(f.Field) {
			continue
		}
		if !fieldVisible(snap, entity, f.Field, subject) {
			return false
		}
	}
	return true
}

// dimensionAuthorized reports whether a grouping axis reads a queryable field.
// A via chain resolves to its terminal entity first, because that is where the
// grouping field lives; a chain that does not resolve is dropped rather than
// projected, since the catalog cannot vouch for a field it cannot locate.
func dimensionAuthorized(snap *Snapshot, entity string, d capir.DimensionCap, subject string) bool {
	if d.Via == "" {
		return fieldVisible(snap, entity, d.Field, subject)
	}
	terminal, ok := viaTerminal(snap, entity, d.Via)
	if !ok {
		return false
	}
	return fieldVisible(snap, terminal, d.Field, subject)
}

// viaTerminal walks a dotted reference chain through the snapshot and returns
// the entity the chain lands on. It mirrors the lowering's parent-ward walk:
// every hop is a reference on the current entity.
func viaTerminal(snap *Snapshot, entity, via string) (string, bool) {
	cur := entity
	for _, hop := range strings.Split(via, ".") {
		if hop == "" {
			return "", false
		}
		ent, ok := snap.Entity(cur)
		if !ok {
			return "", false
		}
		f, ok := ent.Field(hop)
		if !ok || f.Target == "" {
			return "", false
		}
		cur = f.Target
	}
	return cur, true
}

// fieldVisible reports whether the snapshot lets this subject read one field.
func fieldVisible(snap *Snapshot, entity, field, subject string) bool {
	reason, _ := snap.FieldVisibilityOf(entity, field, subject)
	return reason == Visible
}
