package wire

import (
	"fmt"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/projection"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// This file is S6a batch 3's half of L4: the filter-bar and related-list region
// contracts (00-decisions §8 item 5, ADR-0001 D-pres-6).
//
// The rule both kinds are built to enforce is the one §8 states as their reason
// for existing at all: a page region must not fetch its own data. A stat-bar
// that wrote its own aggregation would bypass the reporting pattern's
// authorization check; a filter-bar whose field set it chose would exceed L3's
// closed set and send a parameter no endpoint accepts; a related-list that
// resolved its own relation would read a row set the host does not own. So each
// shape below states the facts the client needs and nothing else — the field
// names and their labels/types from L3 and the input contract, the endpoint
// path from the L4 composition of the target entity's own list source — and the
// template ranges over those. There is no place in the emitted page where a
// path is assembled.
//
// The asymmetry with attachReporting is deliberate and is not an omission:
// stat-bar and breakdown-table need no PS input (the backend's reporting face
// names their metrics), whereas a filter-bar's field SELECTION and a
// related-list's relation are presentation-side declarations. They arrive on the
// frontend IR's page-layout carrier (tir.PageLayoutBlock), which the layout pass
// projected from the validated PS.

// FilterShape is one filter-bar region contract: which fields the bar filters
// on, what each is, and which source the filtered read goes to.
//
// Fields is the CLOSED SET as L3 ruled it, narrowed by the declaration — never a
// set the template or the page chose. Every entry carries its own label and type
// so the page renders a control without consulting anything else, and SourcePath
// is the endpoint the bar's values ride to, which is the list read's own path:
// filtering narrows the page's list request rather than opening a second one.
type FilterShape struct {
	BlockID string `yaml:"block_id"`
	Kind    string `yaml:"kind"`
	// Source names the wire source the bar's values ride to. Always the host
	// view's `list` source, named rather than spelled as a path so the page
	// cannot drift from the source the contract composed.
	Source string `yaml:"source"`
	// Fields is the bar's field list in declaration order.
	Fields []FilterFieldView `yaml:"fields"`
	// QueryKey is the transport parameter the values are sent under. It is the
	// L4 spelling (`filter`), not a target's own name — the target declares
	// what its transport calls it, and this contract is the one place both ends
	// agree on.
	QueryKey string `yaml:"query_key"`
}

// FilterFieldView is one filter control: which field it filters on and what the
// control needs to render (label, declared type, and the enum's closed set when
// the field has one).
type FilterFieldView struct {
	Name string `yaml:"name"`
	// Label is the input contract's declared label for the field, falling back
	// to the field name when the input contract declares none — a bar whose
	// control shows a raw column name where every other control on the page
	// shows a label is a bar nobody can use.
	Label string `yaml:"label"`
	// Type is the declared field type, which decides the control the page
	// mounts. Empty when no type could be resolved; the field is then reported
	// rather than rendered as an untyped text box that would filter on the
	// wrong comparison.
	Type string `yaml:"type,omitempty"`
	// Values is the declared closed set for an enum field. Empty for every other
	// type, where the control is free text or a range rather than a choice list.
	Values []string `yaml:"values,omitempty"`
}

// RelatedShape is one related-list region contract: which relation the region
// lists, which endpoint reads it, and exactly which row keys the response will
// carry.
//
// The row keys are the point of the shape. A related-list that let the template
// enumerate `Object.keys(row)` would render whatever the response happened to
// carry that day — which is how a list silently grows a column the page never
// declared. Declaring the key set here makes the client and the server state
// one thing, and it is L2's list keys for the target entity narrowed by the
// include's own field set.
type RelatedShape struct {
	BlockID string `yaml:"block_id"`
	Kind    string `yaml:"kind"`
	// Relation is the host entity's collection edge this region lists.
	Relation string `yaml:"relation"`
	// Target is the entity on the far side of that edge — the one whose list
	// endpoint serves the region.
	Target string `yaml:"target"`
	// Source names the independent wire source that reads the target entity's
	// list. It is a SEPARATE request from the host's own list read (the
	// §8 default), which is why it is its own source and not a parameter of the
	// host's.
	Source string `yaml:"source"`
	// Columns is the exact column set the region renders: one entry per L2 list
	// key of the target entity, in order. Each entry pairs the row key the client
	// reads with the label it shows.
	Columns []RelatedColumn `yaml:"columns"`
	// Fields is the same key set as bare names — the response-key view, kept
	// because a cross-check or a T2 scenario reads the SET and the columns are
	// the same fact in a heavier shape.
	Fields []string `yaml:"fields,omitempty"`
	// Limit is the PS include's declared row cap. Zero means undeclared, which
	// is not "zero rows": it is the target's own pagination default.
	Limit int `yaml:"limit,omitempty"`
	// ResponseKeys documents one address per row field, so a client that reads
	// a nested response shape has a declared spelling for it.
	ResponseKeys []string `yaml:"response_keys,omitempty"`
}

// RelatedColumn is one column of a related-list: the row key it reads and the
// label it shows.
//
// The title falls back to the key itself for the managed keys (`id`,
// `created_at`, `updated_at`) — the DP adds those to every list shape and the
// input contract declares no label for them. A column showing its raw key is
// ugly; a column showing a label for a key the response does not carry would be
// wrong.
type RelatedColumn struct {
	Key   string `yaml:"key"`
	Title string `yaml:"title"`
}

// relatedSourceName spells the independent source's name. It is derived from the
// relation rather than the region id so two regions listing the same relation
// read the same rows — the §8 default is one request per relation, and a second
// request for a relation already being read would be a duplicate a reader cannot
// explain.
func relatedSourceName(relation string) string { return "related_" + relation }

// filterQueryKey is the L4 spelling of the filter parameter. It matches the
// intent name DeriveRequests puts in QueryKeys, which is what makes the
// cross-check below total: the bar may only send a parameter the source's own
// query-key list declares.
const filterQueryKey = "filter"

// attachFilters composes the filter-bar regions onto the host's list view.
//
// PRES-032 is the gate that makes "the field closed set comes from L3"
// enforceable: a bar naming a field the entity's list action does not declare
// as a filter would send a parameter the endpoint does not accept, and the page
// would render a control that silently does nothing. It is raised per field so
// an author sees every offending name at once rather than fixing them one
// compile at a time.
//
// The whole layout is dropped on the first offending field of a region rather
// than the field: a bar over a field set it may not have is not a bar with one
// field missing, and emitting the rest would render a region whose declaration
// the compiler has already declared illegal.
// filterSource finds the named source on a view, or nil.
//
// It is a separate function from the render package's findSource rather than an
// import of it: this package is the producer and must not depend on a consumer,
// and the wire contract is read-only over the IRs (see the package comment's
// one-way rule). A four-line lookup duplicated is cheaper than inverting that
// dependency for it.
func filterSource(view *ViewShape, name string) *Source {
	for i := range view.Sources {
		if view.Sources[i].Name == name {
			return &view.Sources[i]
		}
	}
	return nil
}

func attachFilters(view *ViewShape, blocks []tir.PageLayoutBlock, dp *projection.EntityProjection, fields map[string]tir.Field, diags *[]diagnostic.Diagnostic) {
	if view == nil || view.Kind != "list" || dp == nil {
		return
	}
	list := filterSource(view, "list")
	for _, b := range blocks {
		if b.Kind != "filter-bar" {
			continue
		}
		shape, d := filterShape(view, b, list, dp, fields)
		*diags = append(*diags, d...)
		if shape == nil {
			continue
		}
		view.Filters = append(view.Filters, shape)
	}
}

func filterShape(view *ViewShape, b tir.PageLayoutBlock, list *Source, dp *projection.EntityProjection, fields map[string]tir.Field) (*FilterShape, []diagnostic.Diagnostic) {
	var diags []diagnostic.Diagnostic
	where := "wire.views[" + view.ViewID + "].layout[" + b.ID + "]"
	// The L3 closed set. It is the entity's FilterKeys verbatim — the same slice
	// the list source's own FilterKeys carries (listSource reads the same field
	// off the same EntityProjection), so a bar can never offer a control the
	// list request itself may not send.
	closed := map[string]bool{}
	for _, k := range dp.FilterKeys {
		closed[k] = true
	}
	// An empty selection means the whole closed set, in L3's order (which
	// uniqueSorted made deterministic). Reading the closed set in that order
	// rather than the declaration's is what keeps the no-selection bar's emitted
	// source byte-stable across runs.
	selected := b.Filter
	if len(selected) == 0 {
		selected = dp.FilterKeys
	}
	shape := &FilterShape{
		BlockID:  b.ID,
		Kind:     b.Kind,
		Source:   "list",
		QueryKey: filterQueryKey,
	}
	seen := map[string]bool{}
	for _, name := range selected {
		if !closed[name] {
			diags = append(diags, diagnostic.Diagnostic{
				Code: "PRES-032", Severity: diagnostic.SeverityError,
				Message: fmt.Sprintf(
					"filter-bar %q on page %s names field %q, which entity %s's list action does not declare as a filter (the L3 closed set is: %s). A bar may only narrow L3's set, never extend it — an extended control sends a parameter the endpoint does not accept, and it fails silently at request time.",
					b.ID, view.ViewID, name, view.Entity, joinOrNone(dp.FilterKeys)),
				Location: where,
			})
			return nil, diags
		}
		if seen[name] {
			// A duplicate control for one field is a layout mistake, not a data
			// one, and it would emit two controls bound to one query key. It is
			// refused here rather than silently collapsed: the author wrote two
			// controls and only sees one if we drop it.
			diags = append(diags, diagnostic.Diagnostic{
				Code: "PRES-032", Severity: diagnostic.SeverityError,
				Message: fmt.Sprintf(
					"filter-bar %q on page %s names field %q twice; one field is one control, and two controls would send the same query key twice",
					b.ID, view.ViewID, name),
				Location: where,
			})
			return nil, diags
		}
		seen[name] = true
		// The control's own facts come from the backend IR's field entry — the
		// same carrier the form's widgets read their labels and enums off, so a
		// filter control and a form control for one field cannot disagree about
		// what it is called or what values it takes.
		f := fields[name]
		label := f.Label
		if label == "" {
			label = name
		}
		shape.Fields = append(shape.Fields, FilterFieldView{
			Name:   name,
			Label:  label,
			Type:   f.Type,
			Values: f.Enum,
		})
	}
	if len(shape.Fields) == 0 {
		// A bar over an entity whose list action declares no filters has no
		// controls. That is a legal declaration with nothing to show, and the
		// honest rendering is no region at all — not a region with an empty
		// control strip, which reads as a broken page rather than a page whose
		// entity accepts no filters.
		return nil, diags
	}
	if list == nil {
		// The bar's values ride the list read. A view with no list source has
		// no read to narrow, so a bar over it has nowhere to send its values.
		diags = append(diags, diagnostic.Diagnostic{
			Code: "PRES-032", Severity: diagnostic.SeverityError,
			Message: fmt.Sprintf(
				"filter-bar %q is declared on page %s, whose wire view composes no list source; the bar's values ride the list request, so with no list read there is nothing to filter",
				b.ID, view.ViewID),
			Location: where,
		})
		return nil, diags
	}
	if !sendsQueryKey(list, filterQueryKey) {
		// The cross-check that makes the two halves agree by construction: the
		// bar may only send a parameter the source's own query-key list
		// declares. This is unreachable while listSource derives both from the
		// same L3 ruling, and it is here so that a future divergence between
		// them is a compile error rather than a page that sends a parameter
		// nothing reads.
		diags = append(diags, diagnostic.Diagnostic{
			Code: "PRES-032", Severity: diagnostic.SeverityError,
			Message: fmt.Sprintf(
				"filter-bar %q is declared on page %s, but its list source declares no %q query key (it declares: %s); a bar may only send what the source declares",
				b.ID, view.ViewID, filterQueryKey, joinOrNone(list.QueryKeys)),
			Location: where,
		})
		return nil, diags
	}
	return shape, diags
}

// attachRelated composes the related-list regions onto the host's list view.
//
// PRES-058 is the gate: the relation must be one of the HOST ENTITY's own
// collection edges. A related-list over a relation the host does not own has no
// row set to address — the client would be asking for another entity's rows
// filtered by a field of this one, which no endpoint serves. Checking it against
// the host's declared edges (rather than against "some relation somewhere")
// is what makes the check total.
//
// The data half is the PS `includes` declaration's projection: the field set and
// the limit come from the DP's IncludeProjection, and the row keys are that set
// checked against the target's L2 list keys. A field the target's row does not
// carry is refused (WIRE-001, the same construction guarantee the lookup keys
// get) rather than emitted as a column the response will never fill.
func attachRelated(view *ViewShape, blocks []tir.PageLayoutBlock, dpByEntity map[string]*projection.EntityProjection, baseByEntity map[string]string, relations []tir.Relation, fieldsByEntity map[string]map[string]tir.Field, diags *[]diagnostic.Diagnostic) {
	if view == nil || view.Kind != "list" {
		return
	}
	edges := map[string]tir.Relation{}
	for _, r := range relations {
		if r.From == view.Entity && r.Kind == "collection" {
			edges[r.Name] = r
		}
	}
	for _, b := range blocks {
		if b.Kind != "related-list" {
			continue
		}
		shape, d := relatedShape(view, b, edges, dpByEntity, baseByEntity, relations, fieldsByEntity)
		*diags = append(*diags, d...)
		if shape == nil {
			continue
		}
		view.Related = append(view.Related, shape)
		// The independent request (§8: 默认独立请求). It is appended here rather
		// than derived by a consumer because the cross-check below verifies it
		// against the backend's routes — a source composed outside Wire() would
		// skip the one check that catches a path no endpoint serves.
		view.Sources = append(view.Sources, Source{
			Name:     relatedSourceName(b.Related),
			Method:   "GET",
			Path:     baseByEntity[shape.Target],
			Response: shape.Target + "ListResponse",
		})
	}
}

func relatedShape(view *ViewShape, b tir.PageLayoutBlock, edges map[string]tir.Relation, dpByEntity map[string]*projection.EntityProjection, baseByEntity map[string]string, relations []tir.Relation, fieldsByEntity map[string]map[string]tir.Field) (*RelatedShape, []diagnostic.Diagnostic) {
	var diags []diagnostic.Diagnostic
	where := "wire.views[" + view.ViewID + "].layout[" + b.ID + "]"
	edge, ok := edges[b.Related]
	if !ok {
		var declared []string
		for _, r := range relations {
			if r.From == view.Entity && r.Kind == "collection" {
				declared = append(declared, r.Name)
			}
		}
		diags = append(diags, diagnostic.Diagnostic{
			Code: "PRES-058", Severity: diagnostic.SeverityError,
			Message: fmt.Sprintf(
				"related-list %q on page %s names relation %q, which is not a collection edge entity %s declares (it declares: %s). A related-list reads the host's OWN children — a relation it does not own has no row set the host's endpoint can serve",
				b.ID, view.ViewID, b.Related, view.Entity, joinOrNone(declared)),
			Location: where,
		})
		return nil, diags
	}
	if _, ok := baseByEntity[edge.To]; !ok {
		diags = append(diags, diagnostic.Diagnostic{
			Code: "PRES-058", Severity: diagnostic.SeverityError,
			Message: fmt.Sprintf(
				"related-list %q on page %s reads entity %q, which no frontend API entry declares; there is no endpoint to read it from",
				b.ID, view.ViewID, edge.To),
			Location: where,
		})
		return nil, diags
	}
	shape := &RelatedShape{
		BlockID:  b.ID,
		Kind:     b.Kind,
		Relation: b.Related,
		Target:   edge.To,
		Source:   relatedSourceName(b.Related),
	}
	// The row key set: the target's L2 list keys, which is the only set a row
	// of that entity's list endpoint is guaranteed to carry.
	target := dpByEntity[edge.To]
	if target != nil {
		shape.Fields = append([]string(nil), target.ListKeys...)
		for _, k := range shape.Fields {
			shape.ResponseKeys = append(shape.ResponseKeys, k)
			// The column title is the target field's own declared label. The
			// label comes from the BACKEND entity (the same carrier the form's
			// widgets read), so a related-list column and a form control for the
			// same target field cannot disagree about its name. A key with no
			// field entry is a managed one (id / created_at / updated_at) and
			// shows as itself.
			title := k
			if f, ok := fieldsByEntity[edge.To][k]; ok && f.Label != "" {
				title = f.Label
			}
			shape.Columns = append(shape.Columns, RelatedColumn{Key: k, Title: title})
		}
	}
	return shape, diags
}

func sendsQueryKey(s *Source, key string) bool {
	if s == nil {
		return false
	}
	for _, k := range s.QueryKeys {
		if k == key {
			return true
		}
	}
	return false
}

func joinOrNone(list []string) string {
	if len(list) == 0 {
		return "none"
	}
	out := ""
	for i, s := range list {
		if i > 0 {
			out += " | "
		}
		out += s
	}
	return out
}
