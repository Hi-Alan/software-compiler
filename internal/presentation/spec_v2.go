package presentation

import (
	"fmt"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/tir2"
)

// ProjectV2 applies the Presentation Spec (X6) overlay to the v2 frontend IR
// (internal/tir2), mirroring the v1 Project (spec.go:341) for the
// capabilities whose v2 carriers exist:
//
//   - ps:label      — a plain list column's Label is overwritten from the
//     view's ColSpec.Label (v1 projectListColumns, spec.go:447-450).
//   - ps:form-order — a form page's Fields are reordered to the view's
//     EffectiveFormFields order (v1 projectForm, spec.go:458-468).
//   - ps:emphasis   — a plain list column's Emphasis is overwritten from the
//     view's ColSpec.Emphasis (v1 projectListColumns, spec.go:451-452); the
//     target renders it as the `em-<emphasis>` class.
//
// The rest of the v1 overlay is deliberately NOT ported here yet: compose
// columns (ps:compose) need PageCol.Format/Parts/CellExpr, and page blocks
// (ps:blocks) need a tir2.Page.Blocks carrier — neither of which exists in
// tir2. Those remain on the frontend pending list.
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
func ProjectV2(frontend *tir2.Frontend, spec *Spec) []diagnostic.Diagnostic {
	if frontend == nil || spec == nil {
		return nil
	}
	var diags []diagnostic.Diagnostic
	for i := range frontend.Pages {
		page := &frontend.Pages[i]
		view := findView(spec, page.Entity, page.Kind)
		if view == nil {
			continue
		}
		if page.Kind == "list" {
			projectListColumnsV2(page, view)
		} else if page.Kind == "form" && len(EffectiveFormFields(*view)) != 0 {
			diags = append(diags, projectFormV2(page, view)...)
		}
	}
	return diags
}

// projectListColumnsV2 mirrors v1's projectListColumns (spec.go:425) for the
// plain-column label and emphasis overrides. Compose columns are skipped:
// their carrier (Format/Parts/CellExpr) does not exist in tir2, so appending
// one would both fabricate a half-populated column and trip
// wire.listRowFields (a compose column name matches no storage key). A compose
// column's own label/emphasis ride with its carrier, so they are ps:compose's
// batch, not this one.
//
// Unlike projectFormV2 this stays `if idx, ok := byName[...]; ok` and does NOT
// fail closed on an unknown column name. The asymmetry is deliberate: v1's
// column check (spec.go:397) tests a column against the ENTITY's fields, but
// page.Columns here holds only the columns THIS page shows, so a perfectly
// legal entity field may simply not be on the page. Failing closed would turn
// a legitimate "column not shown here" into a false error. The form-order path
// has no such gap: EffectiveFormFields is the page's own consumed-field set,
// so a name absent from page.Fields is genuine corruption.
func projectListColumnsV2(page *tir2.Page, view *View) {
	byName := map[string]int{}
	for idx, c := range page.Columns {
		byName[c.Name] = idx
	}
	for _, cs := range view.Columns {
		if cs.Kind == "compose" {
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
}

// projectFormV2 mirrors v1's projectForm (spec.go:458) for the field order, but
// is fail-closed where v1 is: like v1 it rebuilds page.Fields in
// EffectiveFormFields order, but a name with no matching page field no longer
// silently appends the zero PageField (empty Name). It emits the same PRES-002
// error v1's Project does (spec.go:385-389, same message) and SKIPS the name,
// so an invalid PS can neither splice a phantom field into the IR nor slip
// through with no diagnostic. The caller (compile.runV2) turns these
// diagnostics into a build failure, mirroring the R18 gate.
func projectFormV2(page *tir2.Page, view *View) []diagnostic.Diagnostic {
	byName := make(map[string]tir2.PageField, len(page.Fields))
	for _, field := range page.Fields {
		byName[field.Name] = field
	}
	names := EffectiveFormFields(*view)
	var diags []diagnostic.Diagnostic
	ordered := make([]tir2.PageField, 0, len(names))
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
	return diags
}
