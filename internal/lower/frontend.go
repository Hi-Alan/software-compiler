package lower

import (
	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/naming"
	"github.com/Alan/SoftwareCompiler/internal/tir2"
)

// lowerFrontend lowers one entity's API clients, menus and pages. The page
// facts are the frontend-controls carrier: each form field's type / enum /
// selector facts are what the target's widget registry (the nine type-keyed
// controls) selects and fills from.
func lowerFrontend(l *lowering, frontend *tir2.Frontend, ec *capir.EntityCapabilities, in *capir.EntityInput) {
	for _, api := range ec.APIs {
		frontend.APIs = append(frontend.APIs, tir2.API{
			Name:        api.Name,
			Entity:      api.Entity,
			Base:        api.Base,
			Transitions: ec.Lifecycle != nil,
		})
	}
	for _, menu := range ec.Menus {
		frontend.Menus = append(frontend.Menus, tir2.Menu{
			Title: menu.Title,
			Path:  menu.Path,
			Icon:  menu.Icon,
		})
	}
	for _, page := range ec.Pages {
		frontend.Pages = append(frontend.Pages, l.lowerPage(ec, in, page, l.authz[ec.Entity]))
	}
}

// lowerPage lowers one page shell. List pages carry columns; form pages carry
// the form fields, and — when the entity has a state machine — the lifecycle
// slice the transition buttons narrow from. The lifecycle state field is
// readonly on forms: the state changes only through transition routes.
//
// Two narrowing rules govern what a page may show, and both are the same
// judgment — a surface must not promise what the response refuses:
// Authorization-cropped fields are out of both surfaces (S3a-3), and — since
// the L2 read contract became the union of what the views grant rather than
// the input contract's full field table (R12) — a list column whose wire keys
// the L2 list row does not carry is out of the list too (R16). The second rule
// is what makes the wire cross-check (wire.listRowFields, an error when a page
// reads a key the row does not carry) true by construction rather than by
// luck: the page's read set and the response's key set are the same fact, read
// from the one carrier both derive from. A page may not keep a BIR column the
// PS narrowed away, and it may not keep one the L2 fallback never carried.
func (l *lowering) lowerPage(ec *capir.EntityCapabilities, in *capir.EntityInput, page capir.PageCap, authz *entityAuthz) tir2.Page {
	out := tir2.Page{
		Kind:         page.Kind,
		Mode:         page.Mode,
		Entity:       page.Entity,
		Label:        page.Label,
		Path:         page.Path,
		API:          page.API,
		Search:       page.Search,
		SearchFields: append([]string(nil), page.SearchFields...),
	}
	// The search surface is filtered by the same set as the shape (v1 rule,
	// S3a-3 alignment).
	if authz.Cropped[out.Search] {
		out.Search = ""
	}
	out.SearchFields = withoutCropped(out.SearchFields, authz.Cropped)
	if page.Kind == "list" {
		for _, colName := range page.ListColumns {
			f := l.field(in, colName)
			if f == nil || f.WriteOnly || f.Sensitive || authz.Cropped[f.Name] {
				continue
			}
			// A composite column reads through its flattened wire keys (an
			// address expands to its subfields, money/quantity carry their
			// satellite), so the membership test is over those keys and not over
			// the logical field name — the same expansion the L2 derivation
			// (projection.responseKeyNames) and the wire check both use.
			if !l.listColumnCarries(ec.Entity, f) {
				continue
			}
			out.Columns = append(out.Columns, tir2.PageCol{
				Name:  f.Name,
				Label: fieldLabel(f),
				Type:  f.Type,
			})
		}
	}
	if page.Kind == "form" {
		for _, fname := range page.FormFields {
			f := l.field(in, fname)
			if f == nil || authz.Cropped[f.Name] {
				continue
			}
			pf := tir2.PageField{
				Name:     f.Name,
				Label:    fieldLabel(f),
				Type:     f.Type,
				Required: f.Required,
				Readonly: f.Computed != "",
				Values:   append([]string(nil), f.Values...),
			}
			pf.Scale, pf.Currency, pf.Unit, pf.Numeric = f.Scale, f.Currency, f.Unit, numericSpec(f)
			if f.Type == "address" {
				for _, sub := range f.SubFields {
					out.Fields = append(out.Fields, tir2.PageField{Name: f.Name + "_" + sub.Name, Label: fieldLabel(f) + " " + sub.Name, Type: "string", Required: sub.Required, Readonly: pf.Readonly})
				}
				continue
			}
			// The lifecycle state field is never edited directly; it changes
			// through the transition routes only.
			if ec.Lifecycle != nil && ec.Lifecycle.Field == f.Name {
				pf.Readonly = true
			}
			if f.Type == "reference" && f.Reference != nil {
				pf.Selector = l.selector(in, f.Reference)
			}
			out.Fields = append(out.Fields, pf)
		}
		if lc := ec.Lifecycle; lc != nil {
			pl := &tir2.PageLifecycle{Field: lc.Field}
			for _, tr := range lc.Transitions {
				pl.Transitions = append(pl.Transitions, tir2.TransitionRule{
					From: tr.From, To: tr.To, Action: tr.Action,
				})
			}
			// The per-state form-narrowing slice (S3a-2): the target disables
			// fields outside the state's editable set and marks its required
			// fields. yaml.v3 sorts map keys on encode, so the map stays
			// deterministic in the artifacts.
			if len(lc.FieldRules) != 0 {
				pl.FieldRules = make(map[string]tir2.LifecycleStateFieldRules, len(lc.FieldRules))
				for state, rules := range lc.FieldRules {
					pl.FieldRules[state] = tir2.LifecycleStateFieldRules{
						Editable: append([]string(nil), rules.Editable...),
						Required: append([]string(nil), rules.Required...),
					}
				}
			}
			out.Lifecycle = pl
		}
	}
	return out
}

// listColumnCarries reports whether one entity's L2 list key set carries every
// wire key a candidate list column reads.
//
// The test runs over responseKeys — the same expansion the L2 derivation
// (projection.responseKeyNames) and the wire cross-check both apply — so an
// address column counts as carried only when the row carries every one of its
// subfield keys, and a money/quantity column only when the row carries the
// field AND its satellite. Testing the logical field name alone would let a
// composite through on a partially carried row, which is precisely the
// disagreement the cross-check exists to refuse.
//
// An entity with no DP entry keeps no columns. That is not a silent narrowing:
// lowerEntity rejects a missing DP entry outright (readShape), so no schema
// entity reaches here without one, and a non-schema entity has no list page to
// narrow in the first place.
func (l *lowering) listColumnCarries(entity string, f *capir.InputField) bool {
	dp := l.dp[entity]
	if dp == nil {
		return false
	}
	known := make(map[string]bool, len(dp.ListKeys))
	for _, k := range dp.ListKeys {
		known[k] = true
	}
	for _, k := range responseKeys(f) {
		if !known[k.Name] {
			return false
		}
	}
	return true
}

// selector builds the catalog binding of a reference form control. The
// display field is the target's declared DisplayField when it is a catalog,
// else the target's first string/enum field (the v1 targetDisplayField rule).
// Sentinel/sort facts ride along only for catalogs.
func (l *lowering) selector(in *capir.EntityInput, ref *capir.InputRef) *tir2.Selector {
	out := &tir2.Selector{
		Entity: ref.Target,
		Path:   naming.ResourcePath(ref.Target),
	}
	target := l.byName[ref.Target]
	if target == nil {
		return out
	}
	out.Label = entityLabel(l.cap, ref.Target)
	var display *capir.InputField
	sentinelField, sortField := "", ""
	if tec := l.capEntity(ref.Target); tec != nil && tec.CatalogRole != "" {
		display = l.field(target, tec.DisplayField)
		sentinelField = tec.SentinelField
		sortField = tec.SortField
	}
	if display == nil {
		// Not a catalog: fall back to the target's first string/enum field.
		for i := range target.Fields {
			if target.Fields[i].Type == "string" || target.Fields[i].Type == "enum" {
				display = &target.Fields[i]
				break
			}
		}
	}
	if display == nil {
		return out
	}
	out.Display = display.Name
	out.DisplayColumn = columnFor(display)
	out.SentinelField = sentinelField
	out.SortField = sortField
	out.RevealField = ref.RevealField
	// The reveal field is a sibling on the referencing entity, not on the
	// catalog.
	if ref.RevealField != "" {
		if rf := l.field(in, ref.RevealField); rf != nil {
			out.RevealLabel = fieldLabel(rf)
		}
	}
	return out
}

// fieldLabel prefers the declared label, else the field name (v1 rule).
func fieldLabel(f *capir.InputField) string {
	if f.Label != "" {
		return f.Label
	}
	return f.Name
}
