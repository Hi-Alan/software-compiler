package pass

import (
	"fmt"
	"sort"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/projection"
	"github.com/Alan/SoftwareCompiler/internal/tir"
	"github.com/Alan/SoftwareCompiler/internal/trace"
)

// LowerOptions selects renderer names stamped onto Target IR.
type LowerOptions struct {
	BackendTarget  string
	FrontendTarget string
}

// LowerToTargetPass projects Business IR, Enrichment, and Capability IR into portable Target IR.
//
// dp carries DP's authorization verdict: the per-entity crop set (L2) and the
// per-entity runtime filter metadata. Lower applies both and classifies
// nothing: the D1 rules (readable_by restricts, writable-only does not, a
// record-level grant has no field) and the D2 rules (a role some reader holds
// keeps the field, no such role crops it) both live in internal/projection, so
// the view-level crop, the resource-level crop and the runtime filter cannot
// disagree about what is restricted. A nil dp means no field carries a
// readable_by grant, which is the same as an empty crop set.
func LowerToTargetPass(doc *bir.Document, enr *Enrichment, cap *capir.Document, dp *projection.Projection, opts LowerOptions) (*tir.BackendIR, *tir.FrontendIR, error) {
	if opts.BackendTarget == "" {
		opts.BackendTarget = "laravel"
	}
	if opts.FrontendTarget == "" {
		opts.FrontendTarget = "vue-tdesign"
	}
	if enr == nil {
		return nil, nil, &diagnostic.Error{Diagnostics: []diagnostic.Diagnostic{{
			Code:     "KERN-012",
			Severity: diagnostic.SeverityError,
			Location: "$",
			Message:  "enrichment is required",
			Source:   trace.DocumentElement("business.ir.yaml"),
		}}}
	}
	if cap == nil {
		return nil, nil, &diagnostic.Error{Diagnostics: []diagnostic.Diagnostic{{
			Code:     "KERN-012",
			Severity: diagnostic.SeverityError,
			Location: "$",
			Message:  "capability IR is required",
			Source:   trace.DocumentElement("business.ir.yaml"),
		}}}
	}

	backend := &tir.BackendIR{
		Version: doc.Version,
		Target:  opts.BackendTarget,
		App:     tir.AppMeta{Name: doc.App.Name, Title: doc.App.Title},
	}
	frontend := &tir.FrontendIR{
		Version: doc.Version,
		Target:  opts.FrontendTarget,
		App:     tir.AppMeta{Name: doc.App.Name, Title: doc.App.Title},
	}

	entityByName := map[string]bir.Entity{}
	for _, e := range doc.Entities {
		entityByName[e.Name] = e
	}

	// RFC-0017: the unit / currency lookup index. Validation already ran and
	// rejected inconsistent tables, so rebuilding the index here cannot fail;
	// using the same index Lower's callers see keeps the validated view and the
	// lowered view identical.
	unitTables := bir.ValidateUnitTables(doc, func(string, diagnostic.Severity, string, string) {})

	var tables []tir.Table

	for i, ec := range cap.Entities {
		e, ok := entityByName[ec.Entity]
		if !ok {
			return nil, nil, &diagnostic.Error{Diagnostics: []diagnostic.Diagnostic{{
				Code:     "KERN-012",
				Severity: diagnostic.SeverityError,
				Location: fmt.Sprintf("capability.entities[%d]", i),
				Message:  fmt.Sprintf("capability IR references unknown entity %q", ec.Entity),
				Source:   trace.EntityElement(ec.Entity),
			}}}
		}

		searchField := capabilitySearchField(ec)
		searchFields := capabilitySearchFields(ec)
		// cropped is D2's crop set: restricted fields that no declared role
		// may read. A restricted field some role can read is absent from it and
		// stays in the resource shape, filtered per subject at runtime via
		// runtimeAuth below. Lower applies the set; it does not decide it.
		cropped := dp.CroppedSet(ec.Entity)
		runtimeAuth := dp.RuntimeAuthorizations(ec.Entity)
		// The search surface names fields, and a name is a claim the response
		// can honor. Endpoint.SearchFields is filtered by the same set as the
		// page's, because the two come from the same declaration and a search
		// column over a field the resource does not carry is a column the
		// renderer drops in silence — the artifact would promise a searchable
		// field the generated controller never had.
		if cropped[searchField] {
			searchField = ""
		}
		searchFields = withoutCropped(searchFields, cropped)
		if ec.EmitSchema {
			table := buildTable(e, enr, searchField, unitTables)
			tables = append(tables, table)
			backend.Resources = append(backend.Resources, buildResource(e, enr, cropped, runtimeAuth, unitTables))
		}

		for _, ep := range ec.Endpoints {
			out := tir.Endpoint{
				Resource:     ep.Resource,
				Style:        ep.Style,
				Path:         ep.Path,
				Parameter:    ep.Parameter,
				Actions:      append([]string{}, ep.Actions...),
				Search:       searchField,
				SearchFields: searchFields,
				Validation:   buildValidation(e, enr, entityByName, unitTables, dp.WriteRejectedFields(ec.Entity)),
				Source:       trace.EntityElement(e.Name),
			}
			out.Computed = projectExpressionRules(ec.Computed)
			out.Constraints = projectExpressionRules(ec.Constraints)
			out.Lifecycle = projectLifecycle(ec.Lifecycle)
			out.Permissions = projectPermissions(ec.Permissions)
			out.DeleteSemantics = ec.DeleteSemantics
			if ec.DeleteSemantics == "soft_delete" {
				out.DeletedAtColumn = enr.ColumnFor(e.Name, "deleted_at")
			}
			// Lookup catalogs protect sentinel rows on their maintenance
			// endpoints: no delete, no rename of the display field.
			if sf, _, ok := lookupCatalogMeta(e); ok {
				out.SentinelColumn = enr.ColumnFor(e.Name, sf)
				out.ProtectedColumn = enr.ColumnFor(e.Name, targetDisplayField(e))
			}
			backend.Endpoints = append(backend.Endpoints, out)
		}

		for _, api := range ec.APIs {
			frontend.Apis = append(frontend.Apis, tir.API{
				Name:   api.Name,
				Entity: api.Entity,
				Base:   api.Base,
				Source: trace.EntityElement(ec.Entity),
			})
		}
		for _, menu := range ec.Menus {
			frontend.Menus = append(frontend.Menus, tir.Menu{
				Title:  menu.Title,
				Path:   menu.Path,
				Icon:   menu.Icon,
				Source: trace.EntityElement(ec.Entity),
			})
		}
		for _, page := range ec.Pages {
			frontend.Pages = append(frontend.Pages, projectPage(page, e, entityByName, ec.Lifecycle, unitTables, cropped))
		}
	}

	attachDocumentFlowDerives(backend, cap, enr, entityByName)
	attachMultiCompanyPartitions(backend, cap, enr)
	attachReceiptTransitionHooks(backend, entityByName, enr)
	attachFrontendDerives(frontend, backend)

	ordered, err := orderTablesByFK(tables)
	if err != nil {
		return nil, nil, err
	}
	backend.Schema.Tables = ordered

	return backend, frontend, nil
}

// projectPage projects one page shell onto Frontend IR.
//
// cropped is D2's per-entity crop set, the same set that shapes the resource.
// It is applied here because a page column and a search field are promises to
// the reader that the response carries the value: a column bound to a field the
// API never returns renders an empty cell forever, and a search control over
// one probes a column the subject is not entitled to read. Leaving them in
// makes the Frontend IR claim a surface the Backend IR has already denied.
//
// Only statically cropped fields are removed. A field kept subject to runtime
// filtering stays, because the value does reach an authorized subject and the
// page is how that subject sees it.
//
// A page's search surface is a fallback chain, not two independent settings:
// Search names one field, SearchFields names several, and the renderer uses the
// first non-empty one. So a cropped Search is cleared and SearchFields is
// filtered — never rewritten to a substitute field, because which field ought
// to stand in is a product decision this pass has no basis to make.
func projectPage(page capir.PageCap, e bir.Entity, entityByName map[string]bir.Entity, lifecycle *capir.Lifecycle, unitTables bir.UnitTable, cropped map[string]bool) tir.Page {
	out := tir.Page{
		Kind:   page.Kind,
		Entity: page.Entity,
		Label:  page.Label,
		Path:   page.Path,
		API:    page.API,
		Search: page.Search,
		// Copied, not aliased: the filter below may shorten the slice, and a
		// shared array would let that reach back into CapIR.
		SearchFields: append([]string(nil), page.SearchFields...),
		Source:       trace.EntityElement(e.Name),
	}
	if cropped[out.Search] {
		out.Search = ""
	}
	out.SearchFields = withoutCropped(out.SearchFields, cropped)
	out.Lifecycle = projectLifecycle(lifecycle)
	for _, colName := range page.ListColumns {
		f := findField(e, colName)
		if f == nil || cropped[f.Name] {
			continue
		}
		out.Columns = append(out.Columns, tir.PageCol{
			Name:   f.Name,
			Label:  fieldLabel(*f),
			Type:   f.Type,
			Source: trace.FieldElement(e.Name, f.Name),
		})
		if f.Type == "principal" {
			out.Columns[len(out.Columns)-1].Type = "string"
		}
	}
	for _, fname := range page.FormFields {
		f := findField(e, fname)
		if f == nil {
			continue
		}
		pf := tir.PageField{
			Name:     f.Name,
			Label:    fieldLabel(*f),
			Type:     f.Type,
			Required: f.Required,
			Readonly: f.Computed != "",
			Values:   f.Values,
			Source:   trace.FieldElement(e.Name, f.Name),
		}
		if f.Type == "principal" {
			pf.Type = "string"
		}
		projectCompositePageField(&pf, *f, unitTables)
		if lifecycle != nil && lifecycle.Field == f.Name {
			pf.Readonly = true
		}
		if f.Type == "reference" {
			pf.TargetAPI = ResourcePath(f.Target)
			if t, ok := entityByName[f.Target]; ok {
				pf.TargetLabel = t.Label
				pf.TargetDisplay = targetDisplayField(t)
				if sf, so, ok := lookupCatalogMeta(t); ok {
					pf.SentinelField = sf
					pf.SortField = so
				}
			}
		}
		if f.RevealField != "" {
			pf.RevealField = f.RevealField
			if rf := findField(e, f.RevealField); rf != nil {
				pf.RevealLabel = fieldLabel(*rf)
			}
		}
		out.Fields = append(out.Fields, pf)
	}
	return out
}

// withoutCropped returns names with the cropped entries removed, or nil if
// nothing is left. A nil result and an empty slice are the same answer here —
// both mean "this surface has no fields left" — but nil is what the renderers
// already test for, so returning it keeps them from growing a second spelling
// of "unset".
func withoutCropped(names []string, cropped map[string]bool) []string {
	if len(names) == 0 || len(cropped) == 0 {
		return names
	}
	out := make([]string, 0, len(names))
	for _, n := range names {
		if !cropped[n] {
			out = append(out, n)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func capabilitySearchField(entity capir.EntityCapabilities) string {
	for _, page := range entity.Pages {
		if page.Kind == "list" {
			return page.Search
		}
	}
	return ""
}

func capabilitySearchFields(entity capir.EntityCapabilities) []string {
	for _, page := range entity.Pages {
		if page.Kind == "list" && len(page.SearchFields) > 0 {
			return append([]string(nil), page.SearchFields...)
		}
	}
	return nil
}

func targetDisplayField(entity bir.Entity) string {
	for _, field := range entity.Fields {
		if field.Type == "string" || field.Type == "enum" {
			return field.Name
		}
	}
	return "id"
}

func buildTable(e bir.Entity, enr *Enrichment, searchField string, unitTables bir.UnitTable) tir.Table {
	t := tir.Table{Name: enr.TableFor(e.Name), Source: trace.EntityElement(e.Name)}
	t.Columns = append(t.Columns, tir.Column{Name: "id", Type: "id", Nullable: false, Field: "id", Source: trace.EntityElement(e.Name)})
	for _, f := range e.Fields {
		colName := enr.ColumnFor(e.Name, f.Name)
		if isComposite(f.Type) {
			t.Columns = append(t.Columns, compositeColumns(f, colName, trace.FieldElement(e.Name, f.Name), unitTables)...)
			continue
		}
		col := tir.Column{Name: colName, Nullable: !f.Required, Field: f.Name, Source: trace.FieldElement(e.Name, f.Name)}
		switch f.Type {
		case "string":
			col.Type = "string"
		case "integer":
			col.Type = "integer"
		case "enum":
			col.Type = "enum"
			col.EnumValues = f.Values
		case "boolean":
			col.Type = "boolean"
		case "principal":
			col.Type = "string"
		case "reference":
			col.Type = "reference"
			col.RefTable = enr.TableFor(f.Target)
			col.RefColumn = "id"
			col.OnDelete = edgeOnDelete(f.Strength, f.OnDelete)
		default:
			// Carry the declared field type through instead of fabricating a
			// `string` column. A type reaching this arm is one this lowering
			// has no storage mapping for, and calling it a string column is
			// the silent degradation RFC-0023's temporal types exposed: a
			// declared `date` / `datetime` (BIR 0.5) used to lower to a text
			// column with no error anywhere. The physical spelling is the
			// target vocabulary's decision (templates/<target>/overlays/
			// columns/<type>.jet), not the compiler's, so the portable IR
			// carries the declared name and an unmapped one fails at the
			// render boundary (toMigTable + Preflight) rather than quietly
			// becoming text. This mirrors buildResource, which already passes
			// f.Type through verbatim.
			col.Type = f.Type
		}
		t.Columns = append(t.Columns, col)
	}
	t.Columns = append(t.Columns,
		tir.Column{Name: "created_at", Type: "timestamp", Nullable: true, Field: "created_at", Source: trace.EntityElement(e.Name)},
		tir.Column{Name: "updated_at", Type: "timestamp", Nullable: true, Field: "updated_at", Source: trace.EntityElement(e.Name)},
	)

	if findField(e, searchField) != nil {
		t.Indexes = append(t.Indexes, tir.Index{Columns: []string{enr.ColumnFor(e.Name, searchField)}})
	}
	return t
}

// edgeOnDelete resolves the physical on_delete clause for an edge.
// An explicit on_delete wins; otherwise master_detail defaults to cascade and
// lookup falls back to the DB's RESTRICT default (no clause emitted).
func edgeOnDelete(strength, onDelete string) string {
	if onDelete != "" {
		return onDelete
	}
	if strength == "master_detail" {
		return "cascade"
	}
	return ""
}

// buildResource shapes one entity's API resource.
//
// cropped holds the fields DP says no declared role may read; they are left out
// of the response shape entirely. runtimeAuth holds the fields DP says some
// declared role may read: they stay in the shape and carry the roles that may
// see them, so the generated serializer can drop them per subject. Both sets
// come from DP — this function applies them and never inspects a grant, which is
// what keeps one judgment behind all three consumers (view crop, resource shape,
// runtime filter).
func buildResource(e bir.Entity, enr *Enrichment, cropped map[string]bool, runtimeAuth map[string][]string, unitTables bir.UnitTable) tir.Resource {
	res := tir.Resource{
		Name:   e.Name,
		Table:  enr.TableFor(e.Name),
		Source: trace.EntityElement(e.Name),
	}
	res.Fields = append(res.Fields, tir.ResourceField{Name: "id", Column: "id", Type: "id", Source: trace.EntityElement(e.Name)})
	added := map[string]bool{}
	for _, fname := range e.FormFields {
		f := findField(e, fname)
		if f == nil {
			continue
		}
		added[f.Name] = true
		// A cropped field is not projected into the default resource shape;
		// returning it unconditionally would be a "hide the column, still
		// return full data" security illusion (field-security).
		if cropped[f.Name] {
			continue
		}
		if isComposite(f.Type) {
			res.Fields = append(res.Fields, compositeResourceFields(*f, enr.ColumnFor(e.Name, f.Name), trace.FieldElement(e.Name, f.Name), unitTables)...)
			continue
		}
		res.Fields = append(res.Fields, tir.ResourceField{
			Name:       f.Name,
			Column:     enr.ColumnFor(e.Name, f.Name),
			Type:       f.Type,
			Computed:   f.Computed != "",
			Expression: f.Computed,
			Source:     trace.FieldElement(e.Name, f.Name),
		})
	}
	for _, f := range e.Fields {
		if added[f.Name] || cropped[f.Name] {
			continue
		}
		// Fields outside the form surface are projected when they are managed
		// (computed, principal), carry declared state (enum), or are writable
		// references the form omits (e.g. the master parent of a master-detail
		// line, supplied by the caller instead of picked in a form). Omitting
		// such fields from the resource shape would drop them from the model
		// $fillable and from the controller's input mapping, so validation
		// accepts them but the insert silently loses them (NOT NULL
		// violations) and the state never persists.
		if f.Computed == "" && f.Type != "principal" && f.Type != "enum" && f.Type != "reference" {
			continue
		}
		if isComposite(f.Type) {
			res.Fields = append(res.Fields, compositeResourceFields(f, enr.ColumnFor(e.Name, f.Name), trace.FieldElement(e.Name, f.Name), unitTables)...)
			continue
		}
		res.Fields = append(res.Fields, tir.ResourceField{
			Name: f.Name, Column: enr.ColumnFor(e.Name, f.Name), Type: f.Type,
			Computed: f.Computed != "", Expression: f.Computed,
			Source: trace.FieldElement(e.Name, f.Name),
		})
	}
	res.Fields = append(res.Fields,
		tir.ResourceField{Name: "created_at", Column: "created_at", Type: "timestamp", Source: trace.EntityElement(e.Name)},
		tir.ResourceField{Name: "updated_at", Column: "updated_at", Type: "timestamp", Source: trace.EntityElement(e.Name)},
	)

	for _, r := range e.Relations {
		if r.Type == "collection" {
			res.Relations = append(res.Relations, tir.ResourceRelation{
				Name:     r.Name,
				Kind:     "collection",
				Target:   r.Target,
				FK:       enr.CollectionFK[e.Name][r.Name],
				Strength: r.Strength,
				OnDelete: edgeOnDelete(r.Strength, r.OnDelete),
				Source:   trace.RelationElement(e.Name, r.Name),
			})
		}
	}
	for _, f := range e.Fields {
		if f.Type == "reference" {
			res.Relations = append(res.Relations, tir.ResourceRelation{
				Name:     f.Name,
				Kind:     "reference",
				Target:   f.Target,
				FK:       enr.ColumnFor(e.Name, f.Name),
				Strength: f.Strength,
				OnDelete: edgeOnDelete(f.Strength, f.OnDelete),
				Source:   trace.FieldElement(e.Name, f.Name),
			})
		}
	}
	res.FieldAuthorizations = runtimeFieldAuthorizations(e.Name, runtimeAuth, res.Fields)
	return res
}

// runtimeFieldAuthorizations converts DP's runtime filter metadata into the
// resource's authorization list, keeping only fields that actually reached the
// response shape and emitting them in field-name order so the artifact is
// byte-stable.
//
// The intersection with res.Fields is not defensive: a field DP says is
// runtime-filtered but that Lower did not project would be a field the filter
// is told about and the response never carries — a silent disagreement between
// the two halves of the same contract. Dropping it here would hide that, so the
// caller gets only what it can honor.
func runtimeFieldAuthorizations(entity string, runtimeAuth map[string][]string, fields []tir.ResourceField) []tir.ResourceFieldAuthorization {
	if len(runtimeAuth) == 0 {
		return nil
	}
	inShape := make(map[string]bool, len(fields))
	for _, f := range fields {
		inShape[f.Name] = true
	}
	names := make([]string, 0, len(runtimeAuth))
	for field := range runtimeAuth {
		if inShape[field] {
			names = append(names, field)
		}
	}
	if len(names) == 0 {
		return nil
	}
	sort.Strings(names)
	out := make([]tir.ResourceFieldAuthorization, 0, len(names))
	for _, field := range names {
		out = append(out, tir.ResourceFieldAuthorization{
			Field:      field,
			ReadableBy: append([]string(nil), runtimeAuth[field]...),
			Source:     trace.FieldElement(entity, field),
		})
	}
	return out
}

func buildValidation(e bir.Entity, enr *Enrichment, entityByName map[string]bir.Entity, unitTables bir.UnitTable, writeRejected map[string]bool) tir.EndpointValidation {
	var create, update []tir.FieldConstraints
	// revealConstraints maps a reveal field to its conditional-required
	// constraints, triggered when the sibling reference selects a sentinel row.
	revealConstraints := map[string][]tir.Constraint{}
	for _, f := range e.Fields {
		if f.Computed != "" || f.Type == "principal" {
			continue
		}
		// A field the authorization does not admit is cropped out of the
		// resource shape, and the model's fillable list is derived from that
		// shape — so a value submitted for it passes validation and then
		// vanishes at insert, with the request reporting success. Emitting the
		// ordinary rules for such a field is what makes that possible: the rule
		// says the value is acceptable while the model says it is not
		// acceptable. `prohibited` closes the contradiction in the only
		// direction that cannot lose data — the request is refused and the
		// client is told, rather than the value being accepted and dropped.
		//
		// Which fields those are is DP's answer, not this pass's: see
		// Projection.WriteRejectedFields.
		if writeRejected[f.Name] {
			c := []tir.Constraint{{Kind: "prohibited"}}
			create = append(create, tir.FieldConstraints{Field: f.Name, Constraints: c, Source: trace.FieldElement(e.Name, f.Name)})
			update = append(update, tir.FieldConstraints{Field: f.Name, Constraints: c, Source: trace.FieldElement(e.Name, f.Name)})
			continue
		}
		if isComposite(f.Type) {
			entries := compositeFieldConstraints(f, enr.ColumnFor(e.Name, f.Name), trace.FieldElement(e.Name, f.Name), unitTables)
			create = append(create, entries...)
			update = append(update, entries...)
			continue
		}
		c := fieldConstraints(f, enr, e.Name)
		create = append(create, tir.FieldConstraints{Field: f.Name, Constraints: c, Source: trace.FieldElement(e.Name, f.Name)})
		update = append(update, tir.FieldConstraints{Field: f.Name, Constraints: c, Source: trace.FieldElement(e.Name, f.Name)})
		if f.Type == "reference" && f.RevealField != "" {
			cc := tir.Constraint{
				Kind:      "conditional_required",
				DependsOn: f.Name,
				When:      "sentinel",
			}
			// Carry the catalog table + sentinel column so the backend can
			// enforce the rule server-side (query the selected row).
			if t, ok := entityByName[f.Target]; ok {
				if sf, _, ok := lookupCatalogMeta(t); ok {
					cc.Table = enr.TableFor(f.Target)
					cc.Column = sf
				}
			}
			revealConstraints[f.RevealField] = append(revealConstraints[f.RevealField], cc)
		}
	}
	for i := range create {
		if cs, ok := revealConstraints[create[i].Field]; ok {
			create[i].Constraints = append(create[i].Constraints, cs...)
			update[i].Constraints = append(update[i].Constraints, cs...)
		}
	}
	return tir.EndpointValidation{Create: create, Update: update}
}

// lookupCatalogMeta returns the sentinel/sort field names for a lookup catalog
// entity, applying the lookup pattern param defaults (is_sentinel/sort_order).
func lookupCatalogMeta(e bir.Entity) (sentinel, sort string, ok bool) {
	for _, p := range e.Patterns {
		if p.Name != "lookup" {
			continue
		}
		sentinel, sort = "is_sentinel", "sort_order"
		if p.Params != nil {
			if v, ok := p.Params["sentinel_field"]; ok {
				if s, ok := v.(string); ok && s != "" {
					sentinel = s
				}
			}
			if v, ok := p.Params["sort_field"]; ok {
				if s, ok := v.(string); ok && s != "" {
					sort = s
				}
			}
		}
		return sentinel, sort, true
	}
	return "", "", false
}

func fieldConstraints(f bir.Field, enr *Enrichment, entityName string) []tir.Constraint {
	var out []tir.Constraint
	if f.Required {
		out = append(out, tir.Constraint{Kind: "required"})
	}
	if f.Unique {
		out = append(out, tir.Constraint{
			Kind:   "unique",
			Table:  enr.TableFor(entityName),
			Column: enr.ColumnFor(entityName, f.Name),
		})
	}
	switch f.Type {
	case "string":
		out = append(out, tir.Constraint{Kind: "string", Max: 255})
	case "enum":
		out = append(out, tir.Constraint{Kind: "enum", Values: append([]string{}, f.Values...)})
	case "integer":
		out = append(out, tir.Constraint{Kind: "integer"})
	case "boolean":
		// boolean stored as integer 0/1; no extra constraint beyond required.
	case "date", "datetime":
		// RFC-0023 temporal types. The structured predicate set (D1) has no
		// temporal member, so neither emits a type-specific constraint — the
		// same accepted-but-inert posture `boolean` above takes. What must not
		// happen is the default arm below: a declared `date` used to fall
		// through and be asserted a `string` (max 255) predicate, which is a
		// type claim this pass has no authority to make — the type fact rides
		// the field itself (tir.ResourceField.Type / tir2.Field.Type). A
		// temporal predicate, if one is ever wanted, is the target vocabulary
		// (and the D1 closed set)'s decision, not the compiler's.
	case "reference":
		out = append(out,
			tir.Constraint{Kind: "integer"},
			tir.Constraint{Kind: "exists", Table: enr.TableFor(f.Target), Column: "id"},
		)
	case "principal":
		out = append(out, tir.Constraint{Kind: "string", Max: 191})
	default:
		// Defensive arm: the BIR field-type closed set is gated upstream
		// (validateFieldTypeParams), and every member is either cased above or
		// handled by the composite/principal skips in buildValidation, so no
		// validated input reaches here. It is not the live temporal path.
		out = append(out, tir.Constraint{Kind: "string", Max: 255})
	}
	return out
}

func projectExpressionRules(in []capir.ExpressionRule) []tir.ExpressionRule {
	out := make([]tir.ExpressionRule, 0, len(in))
	for _, rule := range in {
		out = append(out, tir.ExpressionRule{
			Kind: rule.Kind, Field: rule.Field, Expression: rule.Expression,
			Type: rule.Type, Params: rule.Params, Message: rule.Message, Source: rule.Source,
		})
	}
	return out
}

func projectLifecycle(in *capir.Lifecycle) *tir.Lifecycle {
	if in == nil {
		return nil
	}
	out := &tir.Lifecycle{
		Field: in.Field, States: append([]string(nil), in.States...),
		Initial: in.Initial, Source: in.Source,
	}
	for _, tr := range in.Transitions {
		out.Transitions = append(out.Transitions, tir.Transition{
			From: tr.From, To: tr.To, Action: tr.Action,
		})
	}
	return out
}

func projectPermissions(in *capir.PermissionPolicy) *tir.PermissionPolicy {
	if in == nil {
		return nil
	}
	out := &tir.PermissionPolicy{
		OwnershipField:   in.OwnershipField,
		OwnershipActions: append([]string(nil), in.OwnershipActions...),
		Source:           in.Source,
	}
	for _, role := range in.Roles {
		r := tir.RoleGrant{Role: role.Role}
		for _, action := range role.Actions {
			r.Actions = append(r.Actions, tir.ActionGrant{
				Action: action.Action, Scope: action.Scope,
			})
		}
		out.Roles = append(out.Roles, r)
	}
	return out
}

// orderTablesByFK topological-sorts tables so FK parents come first.
func orderTablesByFK(tables []tir.Table) ([]tir.Table, error) {
	byName := map[string]tir.Table{}
	deps := map[string]map[string]bool{}
	for _, t := range tables {
		byName[t.Name] = t
		deps[t.Name] = map[string]bool{}
		for _, c := range t.Columns {
			if c.Type == "reference" && c.RefTable != "" && c.RefTable != t.Name {
				deps[t.Name][c.RefTable] = true
			}
		}
	}

	var ordered []tir.Table
	visited := map[string]bool{}
	visiting := map[string]bool{}

	var visit func(name string) error
	visit = func(name string) error {
		if visited[name] {
			return nil
		}
		if visiting[name] {
			return fmt.Errorf("cyclic foreign key dependency involving %s", name)
		}
		visiting[name] = true
		for _, candidate := range tables {
			if !deps[name][candidate.Name] {
				continue
			}
			if err := visit(candidate.Name); err != nil {
				return err
			}
		}
		visiting[name] = false
		visited[name] = true
		ordered = append(ordered, byName[name])
		return nil
	}

	for _, t := range tables {
		if err := visit(t.Name); err != nil {
			return nil, err
		}
	}
	return ordered, nil
}

func fieldLabel(f bir.Field) string {
	if f.Label != "" {
		return f.Label
	}
	return f.Name
}
