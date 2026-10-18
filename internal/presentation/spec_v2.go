package presentation

import (
	"fmt"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/tir"
	"github.com/Alan/SoftwareCompiler/internal/trace"
)

// ProjectV2 applies the Presentation Spec (X6) overlay to the v2 frontend IR
// (internal/tir), mirroring the v1 Project (spec.go:341) for the
// capabilities whose v2 carriers exist:
//
//   - ps:label      — a plain list column's Label is overwritten from the
//     view's ColSpec.Label (v1 projectListColumns, spec.go:447-450).
//   - ps:form-order — a form page's Fields are reordered to the view's
//     EffectiveFormFields order (v1 projectForm, spec.go:458-468).
//   - ps:emphasis   — a plain list column's Emphasis is overwritten from the
//     view's ColSpec.Emphasis (v1 projectListColumns, spec.go:451-452); the
//     target renders it as the `em-<emphasis>` class.
//   - ps:blocks     — a form page's Blocks are written from the view's
//     MaterializeBlocks (v1 projectForm, spec.go:470-483): one tir.PageBlock
//     per group/block, ID/Type/Title/Fields carried verbatim.
//   - ps:compose    — a composed list column (view ColSpec.Kind=="compose") is
//     appended with its Format/Parts/CellExpr carrier (v1 projectListColumns,
//     spec.go:431-445): the same cellExpr(cs.Format, cs.Parts) pre-baked JS
//     expression, never re-derived downstream. Its Parts are cross-checked
//     against the entity's fields (v1 Project, spec.go:391-396, PRES-002).
//
// The rest of the v1 overlay is not ported here: ps:overlay / ps:interaction
// have no v2 carrier and stay on the frontend pending list.
//
// The v2 path already fails the build on a structurally invalid PS
// (compile.runV2's R18 gate runs LoadFromDir + validateStructure before
// Lower). That gate only checks the PS against ITSELF, though: it does not
// cross-check a form view's field names against the BIR page it projects
// onto. v1's Project does (spec.go:385-389, PRES-002), and before R50 slice A
// the v2 path ignored the PS entirely, so the reference check had no v2
// analogue and the gap was unreachable. Now that ProjectV2 consumes PS field
// names, a name that matches no page field must fail closed here too — the
// projection rebuilds page.Fields from those names, so an unknown name would
// otherwise splice a zero-valued field (empty Name) into the IR with no
// diagnostic at all: exactly the "error that does not error" this repo
// forbids (R24-A precedent). Reusing the family code PRES-002 (family-level
// code + specific message, analytics/validate.go:483) keeps one validation
// contract across v1 and v2.
//
// A nil spec (absent presentation.yaml) is a no-op: BIR alone drives the UI.
func ProjectV2(frontend *tir.Frontend, spec *Spec) []diagnostic.Diagnostic {
	if frontend == nil || spec == nil {
		return nil
	}
	var diags []diagnostic.Diagnostic

	// PRES-003 (mirror v1 Project, spec.go:344-352): the PS app binding must
	// match the BIR app name. Both sides must be non-empty before comparing,
	// so an absent PS app (or an app-less BIR) is never falsely rejected — the
	// same guard v1 uses. A mismatch is a hard error, exactly as in v1.
	if spec.App != "" && frontend.App.Name != "" && spec.App != frontend.App.Name {
		diags = append(diags, diagnostic.Diagnostic{
			Code:     "PRES-003",
			Severity: diagnostic.SeverityError,
			Message:  fmt.Sprintf("presentation spec app %q does not match BIR app %q", spec.App, frontend.App.Name),
			Location: spec.App,
			Source:   trace.DocumentElement("presentation.yaml"),
		})
	}

	// known is the entity's declared symbol set, built from every page of that
	// entity before any overlay runs — the same accumulation v1's Project does
	// (spec.go:354-369) before it validates. A compose column's Parts are
	// checked against this set, so a Part naming a field or column the entity
	// shows on ANY page is legal, exactly as in v1.
	//
	// pageKinds mirrors v1's Project (spec.go:355-362): it records which
	// (entity, kind) page surfaces actually exist, so a PS view bound to a
	// non-existent entity or to a kind the entity never renders can be flagged
	// as PRES-002 (spec.go:380-383). Before this the v2 path only iterated the
	// pages and silently skipped any view whose entity had no page, so a PS
	// pointing at a missing entity produced no diagnostic at all — the exact
	// "error that does not error" gap (R24-A) this repo forbids.
	known := map[string]map[string]bool{}
	pageKinds := map[string]map[string]bool{}
	for i := range frontend.Pages {
		p := &frontend.Pages[i]
		if known[p.Entity] == nil {
			known[p.Entity] = map[string]bool{}
			pageKinds[p.Entity] = map[string]bool{}
		}
		pageKinds[p.Entity][p.Kind] = true
		for _, f := range p.Fields {
			known[p.Entity][f.Name] = true
		}
		for _, c := range p.Columns {
			known[p.Entity][c.Name] = true
		}
	}

	// PRES-002: a PS view bound to an entity/kind that has no matching page is
	// invalid (mirror v1 Project, spec.go:380-383). api views are not pages and
	// are validated elsewhere, so they are skipped. Diagnostics only — the
	// projection loop below still runs for every matching page, so the IR is
	// byte-for-byte unchanged for valid inputs.
	//
	// A view that declares a `path` is skipped here too, for a different
	// reason: it is not an overlay on an existing page, it IS a page, and its
	// own preconditions (a form page of that entity to derive from) are
	// checked where that page is built (projectPagesV2).
	for _, view := range spec.Views {
		if view.Kind == "api" || view.Path != "" {
			continue
		}
		if _, ok := known[view.Entity]; !ok || !pageKinds[view.Entity][view.Kind] {
			diags = append(diags, diagnostic.Diagnostic{
				Code:     "PRES-002",
				Severity: diagnostic.SeverityError,
				Message:  fmt.Sprintf("presentation view %q references unknown %s view for entity %q", view.ID, view.Kind, view.Entity),
				Location: view.ID,
				Source:   presentationViewSource(view.ID),
			})
		}
	}
	// patternFormFields is each entity's form-page field set as the PATTERN
	// emitted it, captured before the overlay loop below narrows it. An
	// additional page derives its field universe from THIS, not from the
	// overlaid page: a path-less form view states what the DEFAULT page shows
	// ("the edit screen is name + phone"), which is not a statement about which
	// fields a different page of the same entity may name. Reading the narrowed
	// page instead made every overlay the gatekeeper of every page — a field
	// dropped from the default form then became unnameable everywhere, and the
	// declaration failed with a PRES-002 that pointed at the wrong author.
	//
	// Captured here because this is the only point that runs before any
	// projectFormV2 call; projectPagesV2 runs after the loop by design (an
	// overlay must not rewrite a page appended later).
	patternFormFields := map[string][]tir.PageField{}
	for i := range frontend.Pages {
		p := &frontend.Pages[i]
		if p.Kind != "form" {
			continue
		}
		if _, ok := patternFormFields[p.Entity]; !ok {
			patternFormFields[p.Entity] = append([]tir.PageField(nil), p.Fields...)
		}
	}
	for i := range frontend.Pages {
		page := &frontend.Pages[i]
		view := viewForPage(spec, page.Entity, page.Kind, page.Path)
		if view == nil {
			continue
		}
		if page.Kind == "list" {
			diags = append(diags, projectListColumnsV2(page, view, known[page.Entity])...)
		} else if page.Kind == "form" && len(EffectiveFormFields(*view)) != 0 {
			diags = append(diags, projectFormV2(page, view)...)
		}
	}
	// The additional pages come last: an overlay rewrites the page it lands
	// on, so appending a page before the overlay pass would let one
	// declaration rewrite a page it does not own.
	diags = append(diags, projectPagesV2(frontend, spec, patternFormFields)...)
	return diags
}

// projectPagesV2 materializes the spec's additional pages: exactly one per
// view that states a `path`.
//
// The page is DERIVED from the entity's own form page (the one the pattern
// emits), because the facts a form page carries beyond its field set — the
// label, the lifecycle edges, the derived actions — are the entity's, and a
// second declaration of them would be a second source for one fact. Only the
// four facts the declaration owns are written over: the route it lives at, the
// API client entry it consumes, its create|edit intent, and its field set and
// blocks. The last two go through projectFormV2, the same projection the
// overlay path uses, so "what a PS field list means on a form page" has one
// implementation rather than two.
//
// A declared field set is read against the PATTERN's field set for that entity
// (patternFormFields, captured before any overlay ran), never against the page
// this one derives from. The derived page may already be narrowed by a
// path-less form view — that view describes the DEFAULT page, so a field it
// leaves out is still a field of the entity and still nameable here. Without
// the distinction, `fields: [level]` on an additional page would fail with
// "unknown field level" whenever the default form happened not to show level,
// and the only way to pass would be to repeat the default page's narrowing.
// A declaration that states no fields keeps the derived page's set as it
// stands, which is how a page "like the default one, but at its own route"
// stays a one-line declaration.
//
// `path` is the page's own route: it is never composed from the list page's
// path (no "/create", no "/:id/edit"). `api` is not checked for existence
// here either — WIRE-001 owns that cross-check for every page alike, and a
// second copy of it in this package would be a check that can disagree with
// the wire about what "the endpoint exists" means.
func projectPagesV2(frontend *tir.Frontend, spec *Spec, patternFormFields map[string][]tir.PageField) []diagnostic.Diagnostic {
	var diags []diagnostic.Diagnostic
	// occupant names what already sits at each route, so an additional page
	// that would displace something is refused by name rather than emitted on
	// top of it. The router cannot hold two pages at one path, and the second
	// write would be the one a reader believes.
	occupant := map[string]string{}
	for i := range frontend.Pages {
		p := &frontend.Pages[i]
		occupant[p.Path] = fmt.Sprintf("the %s page the pattern emits for %s", p.Kind, p.Entity)
	}
	for i := range spec.Views {
		view := &spec.Views[i]
		if view.Path == "" {
			continue
		}
		if owner, taken := occupant[view.Path]; taken {
			diags = append(diags, diagnostic.Diagnostic{
				Code:     "PRES-001",
				Severity: diagnostic.SeverityError,
				Message:  fmt.Sprintf("view %q declares the page path %q, which %s already occupies; one path is one page", view.ID, view.Path, owner),
				Location: view.ID,
				Source:   presentationViewSource(view.ID),
			})
			continue
		}
		source := formPageFor(frontend, view.Entity)
		if source == nil {
			diags = append(diags, diagnostic.Diagnostic{
				Code:     "PRES-002",
				Severity: diagnostic.SeverityError,
				Message:  fmt.Sprintf("view %q declares an additional form page for entity %q, which has no form page to derive one from", view.ID, view.Entity),
				Location: view.ID,
				Source:   presentationViewSource(view.ID),
			})
			continue
		}
		page := *source
		page.Path = view.Path
		page.API = view.API
		page.Mode = view.Mode
		// This page exists because a declaration asked for it, not because the
		// pattern generated it: the marker carries that one fact downstream
		// (render/v2 pageStems), so an additional page keeps its own component
		// file even when its content is identical to the default form's. The
		// derived page is the default form's — the pattern's create page — and
		// that page is never marked.
		page.AdditionalPage = true
		if len(EffectiveFormFields(*view)) != 0 {
			// The universe the names are looked up in is the pattern's, not
			// the (possibly narrowed) page's — see this function's doc.
			page.Fields = append([]tir.PageField(nil), patternFormFields[view.Entity]...)
			diags = append(diags, projectFormV2(&page, view)...)
		}
		frontend.Pages = append(frontend.Pages, page)
		occupant[view.Path] = fmt.Sprintf("view %q", view.ID)
	}
	return diags
}

// formPageFor returns the entity's form page from the pattern's emission — the
// page an additional page of the same entity is derived from. Nil when the
// entity has no form page at all, which is a declarable input state and
// reported as PRES-002 by the caller.
func formPageFor(frontend *tir.Frontend, entity string) *tir.Page {
	for i := range frontend.Pages {
		if p := &frontend.Pages[i]; p.Kind == "form" && p.Entity == entity {
			return p
		}
	}
	return nil
}

// projectListColumnsV2 mirrors v1's projectListColumns (spec.go:425) for the
// plain-column label and emphasis overrides, and now also appends a compose
// column with its Format/Parts/CellExpr carrier (ps:compose), exactly as v1
// does (spec.go:431-445).
//
// A compose column's Parts are validated against the entity's declared symbol
// set (built by ProjectV2 from every page of the entity, mirroring v1's
// `known`): a Part naming nothing is a PRES-002 error and the whole column is
// SKIPPED, never appended as a half-populated column. v1's Project returns
// before projecting at all on any error (spec.go:402-404); v2 cannot abort the
// loop per page, so it applies the slice-A convention — fail closed with the
// same PRES-002 and skip the offending column rather than splice a phantom one
// into the IR. This is the v2 analogue of v1's compose Parts check
// (spec.go:391-396): before this, a compose Part was checked by nothing on the
// v2 path.
//
// Unlike projectFormV2 the plain-column half stays `if idx, ok := byName[...]`
// and does NOT fail closed on an unknown column name. The asymmetry is
// deliberate: v1's column check (spec.go:397) tests a column against the
// ENTITY's fields, but page.Columns here holds only the columns THIS page
// shows, so a perfectly legal entity field may simply not be on the page.
// Failing closed would turn a legitimate "column not shown here" into a false
// error. The form-order path has no such gap: EffectiveFormFields is the
// page's own consumed-field set, so a name absent from page.Fields is genuine
// corruption.
func projectListColumnsV2(page *tir.Page, view *View, entityFields map[string]bool) []diagnostic.Diagnostic {
	byName := map[string]int{}
	for idx, c := range page.Columns {
		byName[c.Name] = idx
	}
	var diags []diagnostic.Diagnostic
	for _, cs := range view.Columns {
		if cs.Kind == "compose" {
			unknown := false
			for _, part := range cs.Parts {
				if !entityFields[part] {
					unknown = true
					diags = append(diags, diagnostic.Diagnostic{
						Code:     "PRES-002",
						Severity: diagnostic.SeverityError,
						Message:  fmt.Sprintf("compose column %q references unknown field %q", cs.Name, part),
						Location: view.ID,
						Source:   presentationViewSource(view.ID),
					})
				}
			}
			if unknown {
				continue
			}
			page.Columns = append(page.Columns, tir.PageCol{
				Name:     cs.Name,
				Label:    cs.Label,
				Type:     "compose",
				Emphasis: cs.Emphasis,
				Format:   cs.Format,
				Parts:    append([]string(nil), cs.Parts...),
				CellExpr: cellExpr(cs.Format, cs.Parts),
			})
			continue
		}
		if idx, ok := byName[cs.Name]; ok {
			if cs.Label != "" {
				page.Columns[idx].Label = cs.Label
			}
			if cs.Emphasis != "" {
				page.Columns[idx].Emphasis = cs.Emphasis
			}
		}
	}
	return diags
}

// projectFormV2 mirrors v1's projectForm (spec.go:458) for the field order and
// the field-group blocks, but is fail-closed where v1 is: like v1 it rebuilds
// page.Fields in EffectiveFormFields order, but a name with no matching page
// field no longer silently appends the zero PageField (empty Name). It emits
// the same PRES-002 error v1's Project does (spec.go:385-389, same message)
// and SKIPS the name, so an invalid PS can neither splice a phantom field into
// the IR nor slip through with no diagnostic. The caller (compile.runV2) turns
// these diagnostics into a build failure, mirroring the R18 gate.
//
// The blocks half mirrors v1 verbatim (spec.go:470-483): the same
// MaterializeBlocks source, the same id/type/title/fields copy, and the same
// "no blocks ⇒ nil" clearing — so neither compiler invents a second block
// semantic.
func projectFormV2(page *tir.Page, view *View) []diagnostic.Diagnostic {
	byName := make(map[string]tir.PageField, len(page.Fields))
	for _, field := range page.Fields {
		byName[field.Name] = field
	}
	names := EffectiveFormFields(*view)
	var diags []diagnostic.Diagnostic
	ordered := make([]tir.PageField, 0, len(names))
	for _, name := range names {
		field, ok := byName[name]
		if !ok {
			diags = append(diags, diagnostic.Diagnostic{
				Code:     "PRES-002",
				Severity: diagnostic.SeverityError,
				Message:  fmt.Sprintf("form view %q references unknown field %q", view.ID, name),
				Location: view.ID,
				Source:   presentationViewSource(view.ID),
			})
			continue
		}
		ordered = append(ordered, field)
	}
	page.Fields = ordered

	blocks := MaterializeBlocks(*view)
	if len(blocks) == 0 {
		page.Blocks = nil
		return diags
	}
	page.Blocks = make([]tir.PageBlock, len(blocks))
	for i, b := range blocks {
		page.Blocks[i] = tir.PageBlock{
			ID:     b.ID,
			Type:   b.Type,
			Title:  b.Title,
			Fields: append([]string(nil), b.Fields...),
		}
	}
	return diags
}
