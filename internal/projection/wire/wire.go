// Package wire derives L4, the wire contract (00-decisions §2/§6): per view,
// what the client reads, from where, and in what shape. It runs after Lower —
// Wire(dp, backendTIR, frontendTIR) — and its product is only written into the
// data projection document's `wire` section; nothing consumes it inside the
// compiler, and it never flows back into the lowering or the target IRs. The
// v2 templates read the contract from the artifact (the L4-only rule), the
// compiler itself never re-derives a path or a key set the contract already
// names.
//
// Two structural rules shape the package:
//
//   - ReadShapes are taken from the DP's L2 aggregates verbatim — the wire
//     never re-derives a read key set (00-decisions §2 hard constraint 2; the
//     sc-mini wire_readshape.go second derivation is deliberately not
//     ported).
//   - The contract is one-directional: the frontend types were fixed in
//     Lower from L2 and the interface contracts, and Wire only reads the
//     target IRs. The test suite pins both halves of that statement (the
//     unmodified-TIR assertion and the `go list -deps` boundary).
package wire

import (
	"fmt"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/projection"
	"github.com/Alan/SoftwareCompiler/internal/routepath"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// CreatedIDResponse names the JSON shape a create handler returns ({id}).
const CreatedIDResponse = "CreatedId"

// Contract is the wire contract between the two halves of the application —
// DP's L4. It is generated, not authored: every path, key set and envelope is
// computed from the same IR the renderers consume, so a disagreement between
// what the client reads and what the server sends is a compile-time
// impossibility rather than a runtime surprise.
type Contract struct {
	App   string      `yaml:"app"`
	Views []ViewShape `yaml:"views"`
	// Actions is the per-action L4 face (RFC-0020 §4.3, S5b-B batch 3):
	// one entry per derived ActionContract — the method and path the naming
	// convention assigns the action plus its call-site face (bindings, the
	// L1 write projection of the body-carrying verbs, the transition cases
	// with their from sets and editable slices). Derived from the contracts
	// (the truth source; EndpointCap.Actions is a derived-compatibility
	// field RFC-0020 §4.4 downgrades), never from the endpoints, and sorted
	// by (entity, name) for byte-stable serialization.
	Actions []ActionShape `yaml:"actions,omitempty"`
	// ReadShapes is, per entity, the closed key set its two read endpoints
	// return: a list read returns exactly ListKeys, the entity read exactly
	// GetKeys. Taken from the DP's L2 aggregates — never re-derived here.
	ReadShapes []ReadShape `yaml:"read_shapes,omitempty"`
}

// ReadShape is one entity's closed response key set. It is the DP L2
// aggregate serialized under the wire section so one document answers the
// whole question.
type ReadShape struct {
	Entity string `yaml:"entity"`
	// ListKeys is the exact key set of one element of the list endpoint's
	// items array.
	ListKeys []string `yaml:"list_keys"`
	// GetKeys is the exact key set of the entity read (GET /:id, also the
	// update response).
	GetKeys []string `yaml:"get_keys"`
	// AuthTrimmed names the keys the field-visibility tiers silenced: fields
	// declared write_only or sensitive and the authorization-cropped ones.
	// They exist on the DB row but on no wire shape — the normalize-visible
	// trace of the authorization trim.
	AuthTrimmed []string `yaml:"auth_trimmed,omitempty"`
	// FieldAuthorizations names the restricted keys that stay in the shapes
	// and the roles that may read them (the runtime SRA filter's input).
	FieldAuthorizations []projection.FieldAuthorization `yaml:"field_authorizations,omitempty"`
}

// ViewShape is the data contract of one view.
type ViewShape struct {
	ViewID string `yaml:"view_id"`
	Kind   string `yaml:"kind"`
	Entity string `yaml:"entity"`
	// RowType names the TS interface the row object satisfies. A form view
	// submits Input and reads the entity JSON for prefill, so it names no
	// row type of its own.
	RowType string `yaml:"row_type,omitempty"`
	// InputType names the TS interface the form submits.
	InputType string   `yaml:"input_type,omitempty"`
	Sources   []Source `yaml:"sources"`
	// RowFields is the exact set of keys a list row carries, in order.
	RowFields []string `yaml:"row_fields,omitempty"`
	// InputFields is the exact set of keys the form submits.
	InputFields []string `yaml:"input_fields,omitempty"`
	// Stats is the statistics region this view owns.
	// 🔴 已推翻（2026-10-15，R61 复核）：原述「the v2 compiler derives no stats
	// data yet」已失效 —— S4-B reporting 已接入生产者（本文件 attachReporting）。
	// 消费点 = templates/{vue.v2,vue-cap.v2}/overlays/list.vue.jet 的 stat-bar 分支；
	// 真实模板门控 = TestRenderRealTemplateListStats（internal/render/v2/
	// pipeline_frontend_realtemplate_test.go）。契约形状未变，故保留本字段。
	Stats *StatsShape `yaml:"stats,omitempty"`
	// Breakdowns are the grouping regions this view owns, one per
	// breakdown-table block.
	// 🔴 已推翻（2026-10-15，R61 复核）：原述「No v2 producer yet (S4)」已失效 ——
	// 生产者同为本文件 attachReporting（条件：rep.Breakdowns 非空）；
	// 真实模板门控 = TestRenderRealTemplateListBreakdowns（同上文件）。
	Breakdowns []*BreakdownShape `yaml:"breakdowns,omitempty"`
	// Filters are the filter-bar regions this view owns (S6a batch 3). The
	// field closed set is the DP's L3 FilterKeys verbatim, narrowed by the
	// declaration — never chosen by the page.
	Filters []*FilterShape `yaml:"filters,omitempty"`
	// Related are the related-list regions this view owns (S6a batch 3). Each
	// reads one of the host entity's own collection edges, through its own
	// independent source.
	Related []*RelatedShape `yaml:"related,omitempty"`
	// Interactions are the view's pure-presentation relations (spec/11 §2.3):
	// the four fixed effects a list page renders as client behaviour. They
	// carry the closed-set condition and nothing else — the effect is implied
	// by Kind, and the filter-linkage's source/target were checked against the
	// query face this contract composes.
	Interactions []PureInteractionShape `yaml:"interactions,omitempty"`
}

// Source is one endpoint a view reads.
type Source struct {
	Name   string `yaml:"name"`
	Method string `yaml:"method"`
	Path   string `yaml:"path"`
	// Route is the source's semantic route shape. Path above remains the
	// serialized portable spelling (derived from this carrier); routeMatches
	// compares Base/Member/Slot/Suffix instead of searching Path for a
	// literal suffix. The carrier rides the in-memory contract the renderers
	// consume.
	Route    routepath.RoutePath `yaml:"-" json:"-"`
	Response string              `yaml:"response"`
	// Pagination is set on collection reads. Mode is the DP L3 mode; the
	// key spellings (page / per_page / total / data in the v1 target) are
	// target vocabulary (S3b V1 ruling) and stay declared by the target.
	Pagination *PaginationShape `yaml:"pagination,omitempty"`
	// QueryKeys names the portable query intents a list or lookup read may
	// send; the target spells the transport parameter names.
	QueryKeys []string `yaml:"query_keys,omitempty"`
	// FilterKeys names the filter parameters a source may send — the DP L3
	// whitelist of a list read. It is a subset of QueryKeys.
	FilterKeys []string `yaml:"filter_keys,omitempty"`
	// LookupKeys names the row keys a reference control reads from a
	// catalogue list.
	LookupKeys []string `yaml:"lookup_keys,omitempty"`
}

// PaginationShape describes the envelope of a paginated collection.
type PaginationShape struct {
	Mode string `yaml:"mode"`
	// PageKey / SizeKey / TotalKey / ItemsKey are the envelope spellings.
	// They stay empty in the v2 contract: the target vocabulary declares
	// them (S3-0 §7.3 V1 — ItemsKey is target-declared with `data` as the
	// default), and the v2 targets read their own declarations.
	PageKey  string `yaml:"page_key,omitempty"`
	SizeKey  string `yaml:"size_key,omitempty"`
	TotalKey string `yaml:"total_key,omitempty"`
	ItemsKey string `yaml:"items_key,omitempty"`
}

// StatsShape is the statistics region contract (S4-B, RFC-0018 §10): a
// matrix of range × metric, which is exactly the "N time ranges crossed with
// M measures" the presentation layer asked for. The shape is sc-mini's
// (tir/frontend.go), re-derived from the v2 backend face: the client reads
// each cell by json_path and never re-derives a key name (the jsonPath drift
// that silently empties a card is the failure this contract exists to make
// impossible).
type StatsShape struct {
	BlockID  string       `yaml:"block_id"`
	Kind     string       `yaml:"kind"`
	Endpoint string       `yaml:"endpoint"`
	Ranges   []RangeView  `yaml:"ranges"`
	Metrics  []MetricView `yaml:"metrics"`
	// Cells is the flattened render order: one entry per (range, metric)
	// pair.
	Cells []Cell `yaml:"cells"`
	// ResponseKeys documents the JSON path of each cell.
	ResponseKeys []string `yaml:"response_keys"`
}

// RangeView is one named window of a stats region.
type RangeView struct {
	Name  string `yaml:"name"`
	Label string `yaml:"label,omitempty"`
}

// MetricView is one measure of a stats or breakdown region.
type MetricView struct {
	Name  string `yaml:"name"`
	Label string `yaml:"label,omitempty"`
	Unit  string `yaml:"unit,omitempty"`
}

// Cell is one card in the statistics region.
type Cell struct {
	Range  string `yaml:"range"`
	Metric string `yaml:"metric"`
	// JSONPath is where the client reads the value from.
	JSONPath string `yaml:"json_path"`
	Label    string `yaml:"label"`
	Unit     string `yaml:"unit,omitempty"`
}

// BreakdownShape is one grouping region's contract: which declared breakdown
// it reads, from which endpoint, over which ranges — and, when the dimension
// is an enum or a boolean, the declared closed set of rows the response will
// carry. Rows non-empty means the row set is a declaration-time closed set;
// RuntimeSet marks the bucket / via dimensions whose rows come from the
// query. The response contains exactly these rows, zero-filled, which is
// what makes "the table cannot disagree with the cards" checkable on both
// ends of the wire.
type BreakdownShape struct {
	BlockID    string      `yaml:"block_id"`
	Kind       string      `yaml:"kind"`
	Name       string      `yaml:"name"`
	Label      string      `yaml:"label,omitempty"`
	Endpoint   string      `yaml:"endpoint"`
	Metric     MetricView  `yaml:"metric"`
	GroupBy    string      `yaml:"group_by"`
	GroupLabel string      `yaml:"group_label"`
	Ranges     []RangeView `yaml:"ranges"`
	// Rows is the declared closed set in declaration order; empty when the
	// row set is a runtime set.
	Rows []BreakdownRow `yaml:"rows,omitempty"`
	// RuntimeSet marks a grouping axis whose rows come from the query.
	RuntimeSet bool `yaml:"runtime_set"`
	// ResponseKeys documents one address per row × range: `<key>.<range>`.
	ResponseKeys []string `yaml:"response_keys"`
}

// BreakdownRow is one row of a grouping region: the key the response carries
// and its display label.
type BreakdownRow struct {
	Key   string `yaml:"key"`
	Label string `yaml:"label"`
}

// Wire derives the wire contract from the DP and the two lowered target IRs.
// It is read-only over its inputs: a call that mutated either IR would break
// the one-way rule the package comment states, and the test suite holds that
// line by comparing deep snapshots across a call.
//
// Returns the contract plus the diagnostics the composition raised
// (WIRE-001 — a composed source no backend route implements). Structural
// gaps — a page whose entity the DP did not project — are errors, never
// diagnostics: they are pipeline bugs, not declarable input states.
func Wire(dp *projection.Projection, backend *tir.Backend, frontend *tir.Frontend) (*Contract, []diagnostic.Diagnostic, error) {
	if dp == nil {
		return nil, nil, fmt.Errorf("wire: the data projection is required")
	}
	if backend == nil || frontend == nil {
		return nil, nil, fmt.Errorf("wire: both target IRs are required")
	}

	dpByEntity := map[string]*projection.EntityProjection{}
	for i := range dp.Entities {
		dpByEntity[dp.Entities[i].Entity] = &dp.Entities[i]
	}
	baseByAPI := map[string]string{}
	baseByEntity := map[string]string{}
	for _, api := range frontend.APIs {
		baseByAPI[api.Name] = api.Base
		baseByEntity[api.Entity] = api.Base
	}
	fieldsByEntity := map[string]map[string]tir.Field{}
	for _, ent := range backend.Entities {
		fields := make(map[string]tir.Field, len(ent.Fields))
		for _, f := range ent.Fields {
			fields[f.Name] = f
		}
		fieldsByEntity[ent.Name] = fields
	}

	var diags []diagnostic.Diagnostic
	out := &Contract{App: frontend.App.Name}
	for i := range frontend.Pages {
		page := &frontend.Pages[i]
		dpEnt := dpByEntity[page.Entity]
		if dpEnt == nil {
			return nil, nil, fmt.Errorf("wire: page %s consumes entity %q which the DP did not project", page.Path, page.Entity)
		}
		base, ok := baseByAPI[page.API]
		if !ok {
			// The page names an API client no APICap declares: the two
			// faces (page.API, frontend.APIs) diverged. That is a
			// declarable input state — WIRE-001, not a crash.
			diags = append(diags, wire001(page.Path,
				fmt.Sprintf("page %s names API %q which no frontend API entry declares; its sources cannot be composed", page.Path, page.API)))
			continue
		}
		shape := ViewShape{
			ViewID: page.Path,
			Kind:   page.Kind,
			Entity: page.Entity,
		}
		switch page.Kind {
		case "list":
			// RowType names the TS interface the row object satisfies.
			shape.RowType = page.Entity + "Row"
			rowFields, err := listRowFields(page, dpEnt, fieldsByEntity[page.Entity])
			if err != nil {
				return nil, nil, err
			}
			shape.RowFields = rowFields
			shape.Sources = append(shape.Sources, listSource(page, base, dpEnt))
		case "form":
			// A form view submits Input and reads the entity JSON for
			// prefill, so it names no row type of its own.
			shape.InputType = page.Entity + "Input"
			for _, f := range page.Fields {
				shape.InputFields = append(shape.InputFields, f.Name)
			}
			sources, srcDiags := formSources(page, base, dpEnt, dpByEntity, baseByEntity, backend)
			diags = append(diags, srcDiags...)
			shape.Sources = sources
		default:
			return nil, nil, fmt.Errorf("wire: page %s has kind %q outside the lowered set (list|form)", page.Path, page.Kind)
		}
		// The two blocks-region contracts (S6a batch 3). They run HERE, after
		// the list source is composed and before the view joins the contract,
		// because both read the source they filter or sit beside: a filter-bar
		// sends its values to the `list` source, so the source must exist before
		// the bar's shape can be checked against it.
		//
		// They run per-page rather than in one post-pass over the contract
		// because each is keyed on the page's own entity and layout, and a
		// post-pass would have to re-derive that pairing from the contract — a
		// second place where "which regions belong to which page" is decided.
		if page.Layout != nil {
			attachFilters(&shape, page.Layout.Blocks, dpEnt, fieldsByEntity[page.Entity], &diags)
			attachRelated(&shape, page.Layout.Blocks, dpByEntity, baseByEntity, backend.Relations, fieldsByEntity, &diags)
		}
		// The pure-presentation face runs whether or not the page declares a
		// layout: three of the four effects need no region, and a linkage with
		// no bar must be refused by the cross-check rather than dropped by a
		// layout guard.
		attachInteractions(&shape, page.Relations, &diags)
		out.Views = append(out.Views, shape)
	}

	// L2 verbatim: the wire's read side has exactly one source of truth.
	for i := range dp.Entities {
		ep := &dp.Entities[i]
		out.ReadShapes = append(out.ReadShapes, ReadShape{
			Entity:              ep.Entity,
			ListKeys:            append([]string(nil), ep.ListKeys...),
			GetKeys:             append([]string(nil), ep.GetKeys...),
			AuthTrimmed:         append([]string(nil), ep.AuthTrimmed...),
			FieldAuthorizations: append([]projection.FieldAuthorization(nil), ep.FieldAuthorizations...),
		})
	}

	// The reporting face (S4-B): the stats matrix and the breakdown regions
	// of every reporting host mount on the host's list view. The composition
	// is derived from the backend's reporting face (the v2 pipeline consumes
	// no PS yet, so there is no block half to compose from — the route and
	// the key set are single-sourced, and the cross-check below still
	// verifies the routes). A host without a list view composes nothing: the
	// backend route exists but no page can mount the region.
	attachReporting(out.Views, backend)

	// The independent cross-check (sc-mini's checkWireRoutes, kept alive):
	// every source the composition declared must have a backend route
	// implementing it. The sources were composed from the frontend faces
	// (APIs, pages, selectors); the routes live on the backend face — two
	// declarations that can diverge, and their agreement is checked here,
	// not assumed from a shared derivation.
	routeDiags, err := checkSourcesAgainstRoutes(out.Views, backend)
	if err != nil {
		return nil, diags, err
	}
	diags = append(diags, routeDiags...)

	return out, diags, nil
}

// wire001 builds the WIRE-001 diagnostic: a wire source with no matching
// backend route.
func wire001(location, message string) diagnostic.Diagnostic {
	return diagnostic.Diagnostic{
		Code:     "WIRE-001",
		Severity: diagnostic.SeverityError,
		Message:  message,
		Location: location,
	}
}

// listSource records the list read's contract: the DP L3 mode plus the
// declared filter and sort keys. The keys mirror what the backend store
// actually implements — both halves read the same DP L3 ruling, which is what
// makes a client/backend disagreement a construction-time impossibility.
func listSource(page *tir.Page, base string, dp *projection.EntityProjection) Source {
	pagination := &PaginationShape{}
	if dp.Pagination != nil {
		pagination.Mode = dp.Pagination.Mode
	}
	// The query intents narrow from the L3 ruling: the transport carries
	// page/size always, the keyword intent when the DP kept search keys, the
	// filter intent when the whitelist is non-empty, and the sort pair when
	// anything is sortable.
	queryKeys := []string{"page", "size"}
	if pagination.Mode == "cursor" {
		queryKeys = []string{"cursor", "size"}
	}
	if len(dp.SearchKeys) != 0 {
		queryKeys = append(queryKeys, "search")
	}
	if len(dp.FilterKeys) != 0 {
		queryKeys = append(queryKeys, "filter")
	}
	if len(dp.Sortable) != 0 {
		queryKeys = append(queryKeys, "sort", "sort_dir")
	}
	route := routepath.Collection(base)
	return Source{
		Name:       "list",
		Method:     "GET",
		Path:       route.PortableSpelling(),
		Route:      route,
		Response:   page.Entity + "ListResponse",
		Pagination: pagination,
		QueryKeys:  queryKeys,
		FilterKeys: append([]string(nil), dp.FilterKeys...),
	}
}

// listRowFields is the list view's row contract: presentation columns plus
// the keys the runtime must carry even when not shown (the PK, a reference's
// display column). Every key is checked against the DP's L2 list key set —
// a column whose keys the row does not carry is an error (the construction
// guarantee that replaces sc-mini's WIRE-003 cross-check), and composite
// fields contribute their satellite keys exactly as the L2 derivation laid
// them out. A composed column (ps:compose) carries no storage field of its
// own; its consumption is the fields it composes from, so its Parts — not its
// name — are the row keys it contributes, the same rule the L2 derivation
// uses (projection.viewConsumptionSet).
func listRowFields(page *tir.Page, dp *projection.EntityProjection, fields map[string]tir.Field) ([]string, error) {
	known := map[string]bool{}
	for _, k := range dp.ListKeys {
		known[k] = true
	}
	seen := map[string]bool{}
	var out []string
	add := func(key string) error {
		if key == "" || seen[key] {
			return nil
		}
		if !known[key] {
			return fmt.Errorf("wire: page %s reads key %q which the entity %q list row does not carry", page.Path, key, page.Entity)
		}
		seen[key] = true
		out = append(out, key)
		return nil
	}
	// addField contributes one storage field's row keys: the field itself plus,
	// for a composite, its money/quantity satellite — exactly the keys the L2
	// derivation laid out for a plain column of that name.
	addField := func(f tir.Field) error {
		if err := add(f.Name); err != nil {
			return err
		}
		switch f.Type {
		case "money":
			return add(f.Name + "_currency")
		case "quantity":
			return add(f.Name + "_unit")
		}
		return nil
	}

	if err := add("id"); err != nil {
		return nil, err
	}
	for _, col := range page.Columns {
		if col.Type == "compose" {
			// A composed column (ps:compose) has no storage field of its own:
			// its row keys are the fields it composes from, each resolved
			// exactly as a top-level column of that name — its storage field
			// plus the money/quantity satellite. The L2 derivation already
			// granted a compose column's Parts rather than its name
			// (projection.viewConsumptionSet, the rule v1's Derive and v2's
			// DeriveV2FromPS share), so deriving L4 from Parts keeps the row
			// set the upper bound of what the page actually reads. This is NOT
			// a loosening of the fail-closed check: a Part that names nothing
			// the row carries still errors here (the branch a compose column
			// name used to fall into reported "matches no key").
			for _, part := range col.Parts {
				pf, ok := fields[part]
				if !ok {
					return nil, fmt.Errorf("wire: page %s compose column %q part %q matches no key the entity %q list row carries", page.Path, col.Name, part, page.Entity)
				}
				if err := addField(pf); err != nil {
					return nil, err
				}
			}
			continue
		}
		f, ok := fields[col.Name]
		if !ok {
			// No storage field under the column name: an address-style composite
			// whose subfield keys the L2 derivation flattened. Every L2 key with
			// that prefix is the column's consumption.
			matched := false
			for _, k := range dp.ListKeys {
				if strings.HasPrefix(k, col.Name+"_") {
					matched = true
					if err := add(k); err != nil {
						return nil, err
					}
				}
			}
			if !matched {
				return nil, fmt.Errorf("wire: page %s column %q matches no key the entity %q list row carries", page.Path, col.Name, page.Entity)
			}
			continue
		}
		// A reference carries its bare id — the S3-0 §7.2 matrix is explicit
		// that a reference returns no joined label key, so the row key set is
		// the field's own (plus the money/quantity satellite constant).
		if err := addField(f); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// formSources derives the sources a form page consumes: the lookup catalogs
// its reference controls read, the entity read an edit form prefills from,
// and the submit endpoint. The lookup and detail paths are the wire's
// composition work — not copies of any single input (the live input of
// sc-mini's WIRE-001 class, kept as the composition rule here). A catalog no
// API entry declares raises WIRE-001 and contributes no source: the contract
// reports the gap, it does not silently shrink or silently guess a path.
func formSources(page *tir.Page, base string, dp *projection.EntityProjection, dpByEntity map[string]*projection.EntityProjection, baseByEntity map[string]string, backend *tir.Backend) ([]Source, []diagnostic.Diagnostic) {
	var out []Source
	var diags []diagnostic.Diagnostic
	seen := map[string]bool{}
	for _, f := range page.Fields {
		if f.Selector == nil || seen[f.Selector.Entity] {
			continue
		}
		seen[f.Selector.Entity] = true
		catalogBase, ok := baseByEntity[f.Selector.Entity]
		if !ok {
			diags = append(diags, wire001(page.Path,
				fmt.Sprintf("page %s field %q reads catalog %q which no frontend API entry declares; no backend route serves the lookup",
					page.Path, f.Name, f.Selector.Entity)))
			continue
		}
		keys := []string{"id"}
		if f.Selector.DisplayColumn != "" {
			keys = append(keys, f.Selector.DisplayColumn)
		}
		if f.Selector.SentinelField != "" {
			keys = append(keys, f.Selector.SentinelField)
		}
		// The lookup keys must be keys the catalog's list row carries — the
		// same construction guarantee the list row fields get.
		if catalog := dpByEntity[f.Selector.Entity]; catalog != nil {
			carried := map[string]bool{}
			for _, k := range catalog.ListKeys {
				carried[k] = true
			}
			for _, k := range keys {
				if !carried[k] {
					diags = append(diags, wire001(page.Path,
						fmt.Sprintf("page %s lookup %q reads key %q which the catalog %q list row does not carry",
							page.Path, f.Name, k, f.Selector.Entity)))
				}
			}
		}
		catalogRoute := routepath.Collection(catalogBase)
		out = append(out, Source{
			Name:       "lookup_" + f.Name,
			Method:     "GET",
			Path:       catalogRoute.PortableSpelling(),
			Route:      catalogRoute,
			Response:   f.Selector.Entity + "ListResponse",
			QueryKeys:  []string{"size"},
			LookupKeys: keys,
		})
	}
	edit := isEditForm(page)
	memberRoute := routepath.Member(base, routepath.RecordSlot, "")
	if edit && hasAction(backend, page.Entity, "get") {
		// Edit-prefill reads the entity's approved baseline read contract —
		// the L2 GetKeys, never a full-model fallback. writable-only fields
		// (write without read) are not required to read back: the prefill
		// subset is exactly what the L2 aggregate declares, and the form
		// renders blanks where the wire is silent.
		out = append(out, Source{
			Name:     "detail",
			Method:   "GET",
			Path:     memberRoute.PortableSpelling(),
			Route:    memberRoute,
			Response: page.Entity,
		})
	}
	if edit {
		out = append(out, Source{
			Name:     "submit",
			Method:   "PUT",
			Path:     memberRoute.PortableSpelling(),
			Route:    memberRoute,
			Response: page.Entity,
		})
	} else {
		submitRoute := routepath.Collection(base)
		out = append(out, Source{
			Name:     "submit",
			Method:   "POST",
			Path:     submitRoute.PortableSpelling(),
			Route:    submitRoute,
			Response: CreatedIDResponse,
		})
	}
	return out, diags
}

// isEditForm tells the create form from the edit form by the mode the
// pattern declared on the page (CapIR PageCap.Mode, carried through Lower
// into tir.Page.Mode) — the create/edit route a pattern expands is a
// structural fact, and the pattern is where that fact is decided. This
// replaces an earlier inference from page.Path: the wire used to search the
// route for `:id`, re-deriving in a consumer what the producer had already
// stated.
//
// A form page with an EMPTY Mode is treated as NOT an edit form. That is
// what the previous path test did to a page whose route carried no `:id`,
// so no existing declaration changes meaning — but the case should not
// arise: every form page the crud pattern expands declares its mode
// (internal/pattern/crud.go), and a form page with no mode is a pattern
// that has not been taught to say so. Treating empty as create would drop
// the edit prefill (a silent loss of a live read); treating it as edit
// would invent a consumer of the entity GET. Neither is safe to do
// silently, so the honest reading is "not declared ⇒ not edit" plus the
// comment that says why. Making the empty case an error is a behavior
// change and is not this batch's call.
func isEditForm(page *tir.Page) bool {
	return page.Mode == "edit"
}

// hasAction reports whether the entity's endpoint exposes the action.
func hasAction(backend *tir.Backend, entity, action string) bool {
	for _, ep := range backend.Endpoints {
		if ep.Resource != entity {
			continue
		}
		for _, a := range ep.Actions {
			if a == action {
				return true
			}
		}
	}
	return false
}

// routeAction names the backend action an HTTP method serves at the
// collection position and at the member position. The keys are methods, not
// path syntax: whether a source addresses a member is a fact the RoutePath
// carrier states, and this table only maps that structural position onto the
// action vocabulary.
type routeAction struct {
	collection string
	member     string
}

var routeActions = map[string]routeAction{
	"GET":    {collection: "list", member: "get"},
	"POST":   {collection: "create"},
	"PUT":    {member: "update"},
	"DELETE": {member: "delete"},
}

// checkSourcesAgainstRoutes is the kept-independent cross-check (WIRE-001,
// sc-mini checkWireRoutes's v2 form): every source the composition declared
// must map onto a backend endpoint's path and action vocabulary. The sources
// were composed from the frontend faces; the endpoints are the backend
// face — the check verifies the two declarations agree rather than trusting
// a shared derivation, which is what makes it a cross-check and not a
// self-reflection of one function's output.
//
// Before matching, each source's serialized Path is pinned to its carrier
// (CheckSpelling): Path remains the single spelling in the artifact, so a
// source whose RoutePath disagrees with it would make the cross-check match a
// different route than the one the client calls. That is a construction
// error, not a declaration gap, and it fails closed.
func checkSourcesAgainstRoutes(views []ViewShape, backend *tir.Backend) ([]diagnostic.Diagnostic, error) {
	var diags []diagnostic.Diagnostic
	for _, view := range views {
		for _, src := range view.Sources {
			if err := src.Route.CheckSpelling(src.Path); err != nil {
				return nil, fmt.Errorf("wire: view %s source %s: %w", view.ViewID, src.Name, err)
			}
			if routeMatches(backend, src) || reportingRouteMatches(backend, src) {
				continue
			}
			diags = append(diags, wire001("wire.views["+view.ViewID+"].sources["+src.Name+"]",
				fmt.Sprintf("the wire contract declares %s %s but no backend route implements it", src.Method, src.Path)))
		}
	}
	return diags, nil
}

// reportingRouteMatches reports whether the reporting face serves the
// source: a stats or breakdown read maps onto the Backend.Reporting routes
// (not resource endpoints, so the verb/action mapping does not apply — a GET
// whose transport path names the stats or a breakdown route is served).
func reportingRouteMatches(backend *tir.Backend, src Source) bool {
	if src.Method != "GET" {
		return false
	}
	rest := strings.Trim(strings.TrimPrefix(src.Path, "/"), "/")
	for i := range backend.Reporting {
		rep := &backend.Reporting[i]
		if rest == rep.Stats.Path {
			return true
		}
		for _, b := range rep.Breakdowns {
			if rest == b.Path {
				return true
			}
		}
	}
	return false
}

// attachReporting composes the stats and breakdown regions onto the host's
// list view. One view, one stats region: a host has exactly one reporting
// declaration, so its list view gets exactly one StatsShape; breakdowns
// append in declaration order. The endpoint paths carry the /api transport
// prefix (the frontend bases' lexicon) and are re-verified against the
// backend face by the cross-check.
func attachReporting(views []ViewShape, backend *tir.Backend) {
	for i := range backend.Reporting {
		rep := &backend.Reporting[i]
		statsPath := "/" + strings.TrimPrefix(rep.Stats.Path, "/")
		view := listViewById(views, rep.Entity)
		if view == nil {
			continue
		}
		if view.Stats == nil {
			shape := &StatsShape{
				BlockID:  rep.Entity + "-stats",
				Kind:     "stat-bar",
				Endpoint: statsPath,
			}
			for _, r := range rep.Ranges {
				shape.Ranges = append(shape.Ranges, RangeView{Name: r.Name, Label: r.Label})
			}
			for _, m := range rep.Metrics {
				shape.Metrics = append(shape.Metrics, MetricView{Name: m.Name, Label: m.Label, Unit: m.Unit})
			}
			for _, r := range rep.Ranges {
				for _, m := range rep.Metrics {
					shape.Cells = append(shape.Cells, Cell{
						Range: r.Name, Metric: m.Name,
						JSONPath: "." + r.Name + "." + m.Name,
						Label:    m.Label, Unit: m.Unit,
					})
					shape.ResponseKeys = append(shape.ResponseKeys, r.Name+"."+m.Name)
				}
			}
			view.Stats = shape
			statsRoute := routepath.Collection(statsPath)
			view.Sources = append(view.Sources, Source{
				Name: "stats", Method: "GET", Path: statsRoute.PortableSpelling(),
				Route: statsRoute, Response: "MetricsSummary",
			})
		}
		for _, b := range rep.Breakdowns {
			bp := "/" + strings.TrimPrefix(b.Path, "/")
			shape := &BreakdownShape{
				BlockID:    rep.Entity + "-breakdown-" + b.Name,
				Kind:       "breakdown-table",
				Name:       b.Name,
				Label:      b.Label,
				Endpoint:   bp,
				Metric:     MetricView{Name: b.Metric.Name, Label: b.Metric.Label, Unit: b.Metric.Unit},
				GroupBy:    b.GroupBy,
				GroupLabel: b.GroupLabel,
				RuntimeSet: b.RuntimeSet,
			}
			for _, r := range rep.Ranges {
				shape.Ranges = append(shape.Ranges, RangeView{Name: r.Name, Label: r.Label})
			}
			for _, k := range b.Keys {
				shape.Rows = append(shape.Rows, BreakdownRow{Key: k, Label: k})
			}
			for _, r := range rep.Ranges {
				if shape.RuntimeSet {
					// A runtime set's rows come from the query; the response
					// is read row by row, not by a declared key grid.
					break
				}
				for _, row := range shape.Rows {
					shape.ResponseKeys = append(shape.ResponseKeys, row.Key+"."+r.Name)
				}
			}
			view.Breakdowns = append(view.Breakdowns, shape)
			breakdownRoute := routepath.Collection(bp)
			view.Sources = append(view.Sources, Source{
				Name: "breakdown_" + b.Name, Method: "GET", Path: breakdownRoute.PortableSpelling(),
				Route: breakdownRoute, Response: "BreakdownRows",
			})
		}
	}
}

// listViewById finds the first list view of an entity (the crud pattern
// emits exactly one; a second host list page composes nothing more).
func listViewById(views []ViewShape, entity string) *ViewShape {
	for i := range views {
		if views[i].Kind == "list" && views[i].Entity == entity {
			return &views[i]
		}
	}
	return nil
}

// routeMatches reports whether some backend endpoint serves the source's
// method and route. The route carrier states the structural facts — base,
// member position, logical slot, literal suffix — and this check compares
// them against the endpoint's carrier instead of searching the spelling for
// route punctuation. A source that predates the carrier (a related-list read
// composed from an API base) falls back to a collection route over Path.
// The reporting routes (stats / breakdowns) are checked separately by
// reportingRouteMatches.
func routeMatches(backend *tir.Backend, src Source) bool {
	actions, ok := routeActions[src.Method]
	if !ok {
		return false
	}
	sourceRoute := src.Route
	if sourceRoute.IsZero() {
		sourceRoute = routepath.Collection(src.Path)
	}
	action := actions.collection
	if sourceRoute.Member {
		action = actions.member
	}
	if action == "" {
		return false
	}
	for i := range backend.Endpoints {
		ep := &backend.Endpoints[i]
		endpointRoute := ep.Route
		if endpointRoute.IsZero() {
			endpointRoute = routepath.Collection(ep.Path)
		}
		if !routeServes(sourceRoute, endpointRoute) {
			continue
		}
		for _, a := range ep.Actions {
			if a == action {
				return true
			}
		}
	}
	return false
}

// routeServes reports whether an endpoint at ep implements a source at src,
// ignoring the action vocabulary. A collection source is served by a
// collection endpoint. A member source is served either by an endpoint whose
// carrier states the same member position (equal logical slot and literal
// suffix) or, for the rest_resource shape, by a collection endpoint whose
// action vocabulary carries the member verb: that endpoint's member address
// is implicit in the action, and it binds the slot itself. A suffixed member
// source names a sub-route a collection endpoint does not declare.
//
// Bases compare without their leading/trailing slashes: frontend API bases
// carry the transport leading slash, backend endpoint paths do not. The
// /api prefix is transport lexicon on both faces, and equality after
// normalization is the one structural relation both declarations share.
func routeServes(src, ep routepath.RoutePath) bool {
	if strings.Trim(src.Base, "/") != strings.Trim(ep.Base, "/") {
		return false
	}
	if !src.Member {
		return !ep.Member
	}
	if !ep.Member {
		return src.Suffix == ""
	}
	return src.Slot == ep.Slot && src.Suffix == ep.Suffix
}
