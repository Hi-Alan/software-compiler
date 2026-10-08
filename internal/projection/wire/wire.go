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
	"github.com/Alan/SoftwareCompiler/internal/tir2"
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
	// Stats is the statistics region this view owns. The v2 compiler derives
	// no stats data yet — the type is carried so S4 fills it without moving
	// the contract's shape (task S3c 不做 list).
	Stats *StatsShape `yaml:"stats,omitempty"`
	// Breakdowns are the grouping regions this view owns, one per
	// breakdown-table block. No v2 producer yet (S4).
	Breakdowns []*BreakdownShape `yaml:"breakdowns,omitempty"`
}

// Source is one endpoint a view reads.
type Source struct {
	Name     string `yaml:"name"`
	Method   string `yaml:"method"`
	Path     string `yaml:"path"`
	Response string `yaml:"response"`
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

// StatsShape is the statistics region contract: a matrix of range × metric.
// Carried for S4; no v2 producer exists yet.
type StatsShape struct {
	BlockID      string   `yaml:"block_id"`
	Kind         string   `yaml:"kind"`
	Endpoint     string   `yaml:"endpoint"`
	ResponseKeys []string `yaml:"response_keys"`
}

// BreakdownShape is one grouping region's contract. Carried for S4; no v2
// producer exists yet.
type BreakdownShape struct {
	BlockID      string   `yaml:"block_id"`
	Kind         string   `yaml:"kind"`
	Name         string   `yaml:"name"`
	Endpoint     string   `yaml:"endpoint"`
	ResponseKeys []string `yaml:"response_keys"`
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
func Wire(dp *projection.Projection, backend *tir2.Backend, frontend *tir2.Frontend) (*Contract, []diagnostic.Diagnostic, error) {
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
	fieldsByEntity := map[string]map[string]tir2.Field{}
	for _, ent := range backend.Entities {
		fields := make(map[string]tir2.Field, len(ent.Fields))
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

	// The independent cross-check (sc-mini's checkWireRoutes, kept alive):
	// every source the composition declared must have a backend route
	// implementing it. The sources were composed from the frontend faces
	// (APIs, pages, selectors); the routes live on the backend face — two
	// declarations that can diverge, and their agreement is checked here,
	// not assumed from a shared derivation.
	diags = append(diags, checkSourcesAgainstRoutes(out.Views, backend)...)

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
func listSource(page *tir2.Page, base string, dp *projection.EntityProjection) Source {
	pagination := &PaginationShape{}
	if dp.Pagination != nil {
		pagination.Mode = dp.Pagination.Mode
	}
	// The query intents narrow from the L3 ruling: the transport carries
	// page/size always, the keyword intent when the DP kept search keys, the
	// filter intent when the whitelist is non-empty, and the sort pair when
	// anything is sortable.
	queryKeys := []string{"page", "page_size"}
	if pagination.Mode == "cursor" {
		queryKeys = []string{"cursor", "page_size"}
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
	return Source{
		Name:       "list",
		Method:     "GET",
		Path:       base,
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
// them out.
func listRowFields(page *tir2.Page, dp *projection.EntityProjection, fields map[string]tir2.Field) ([]string, error) {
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

	if err := add("id"); err != nil {
		return nil, err
	}
	for _, col := range page.Columns {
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
		if err := add(f.Name); err != nil {
			return nil, err
		}
		switch f.Type {
		case "money":
			if err := add(f.Name + "_currency"); err != nil {
				return nil, err
			}
		case "quantity":
			if err := add(f.Name + "_unit"); err != nil {
				return nil, err
			}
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
func formSources(page *tir2.Page, base string, dp *projection.EntityProjection, dpByEntity map[string]*projection.EntityProjection, baseByEntity map[string]string, backend *tir2.Backend) ([]Source, []diagnostic.Diagnostic) {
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
		out = append(out, Source{
			Name:       "lookup_" + f.Name,
			Method:     "GET",
			Path:       catalogBase,
			Response:   f.Selector.Entity + "ListResponse",
			QueryKeys:  []string{"page_size"},
			LookupKeys: keys,
		})
	}
	edit := isEditForm(page)
	if edit && hasAction(backend, page.Entity, "get") {
		// Edit-prefill reads the entity's approved baseline read contract —
		// the L2 GetKeys, never a full-model fallback. writable-only fields
		// (write without read) are not required to read back: the prefill
		// subset is exactly what the L2 aggregate declares, and the form
		// renders blanks where the wire is silent.
		out = append(out, Source{
			Name:     "detail",
			Method:   "GET",
			Path:     base + "/:id",
			Response: page.Entity,
		})
	}
	if edit {
		out = append(out, Source{
			Name:     "submit",
			Method:   "PUT",
			Path:     base + "/:id",
			Response: page.Entity,
		})
	} else {
		out = append(out, Source{
			Name:     "submit",
			Method:   "POST",
			Path:     base,
			Response: CreatedIDResponse,
		})
	}
	return out, diags
}

// isEditForm tells the create form from the edit form by the structural fact
// the lowering writes into the path (the same rule the v2 renderer applies):
// an edit route carries the :id parameter.
func isEditForm(page *tir2.Page) bool {
	return strings.Contains(page.Path, ":id")
}

// hasAction reports whether the entity's endpoint exposes the action.
func hasAction(backend *tir2.Backend, entity, action string) bool {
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

// routeActions maps the HTTP verb + path shape onto the backend action the
// route serves. The closed set the v2 crud lowering emits.
var routeActions = map[string]map[string]string{
	// method -> collection action
	"GET":    {"": "list", "/:id": "get"},
	"POST":   {"": "create"},
	"PUT":    {"/:id": "update"},
	"DELETE": {"/:id": "delete"},
}

// checkSourcesAgainstRoutes is the kept-independent cross-check (WIRE-001,
// sc-mini checkWireRoutes's v2 form): every source the composition declared
// must map onto a backend endpoint's path and action vocabulary. The sources
// were composed from the frontend faces; the endpoints are the backend
// face — the check verifies the two declarations agree rather than trusting
// a shared derivation, which is what makes it a cross-check and not a
// self-reflection of one function's output.
func checkSourcesAgainstRoutes(views []ViewShape, backend *tir2.Backend) []diagnostic.Diagnostic {
	var diags []diagnostic.Diagnostic
	for _, view := range views {
		for _, src := range view.Sources {
			if routeMatches(backend, src) {
				continue
			}
			diags = append(diags, wire001("wire.views["+view.ViewID+"].sources["+src.Name+"]",
				fmt.Sprintf("the wire contract declares %s %s but no backend route implements it", src.Method, src.Path)))
		}
	}
	return diags
}

// routeMatches reports whether some backend endpoint serves the source's
// method and path: the /api prefix is transport lexicon the frontend bases
// carry, and the remainder must equal an endpoint's resource path (an item
// source adds /:id), with the verb mapping to an action that endpoint
// exposes.
func routeMatches(backend *tir2.Backend, src Source) bool {
	shapes, ok := routeActions[src.Method]
	if !ok {
		return false
	}
	rest := strings.TrimPrefix(src.Path, "/api")
	var action string
	if strings.HasSuffix(rest, "/:id") {
		action = shapes["/:id"]
		rest = strings.TrimSuffix(rest, "/:id")
	} else {
		action = shapes[""]
	}
	if action == "" {
		return false
	}
	rest = strings.Trim(rest, "/")
	for _, ep := range backend.Endpoints {
		if ep.Path != rest {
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
