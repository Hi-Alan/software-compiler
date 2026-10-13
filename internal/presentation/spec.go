// Package presentation wires the Presentation Spec (X6) into the compiler.
//
// The spec (schemas/presentation.spec.schema.yaml) describes how BIR-derived
// UI is presented: which list columns to compose, their format/emphasis, and
// form field order. It is an additive layer — when presentation.yaml is absent
// the BIR alone drives the UI, and any unmatched view/column is ignored (BIR
// stays the safe fallback). See theory/PRESENTATION.md.
//
// One PS fact is not additive but behavioral: a form view's `mode`
// (create|edit). It decides whether the form consumes the entity read, which
// the L2 GetKeys aggregate is built from (prespec.View.PrefillsEntity), so a
// `mode: create` declaration narrows what the API must return. Absent means
// `edit` — see prespec.EffectiveMode for why that default and what it costs.
package presentation

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/prespec"
	"github.com/Alan/SoftwareCompiler/internal/tir"
	"github.com/Alan/SoftwareCompiler/internal/trace"
	"gopkg.in/yaml.v3"
)

type Spec = prespec.Spec
type View = prespec.View
type FieldGroup = prespec.FieldGroup
type BlockSpec = prespec.BlockSpec
type IncludeEntry = prespec.IncludeEntry
type ColSpec = prespec.ColSpec

// LoadFromDir loads presentation.yaml next to business.ir.yaml.
// Returns found=false (and no error) when the file is absent so BIR continues
// to drive the UI as before.
func LoadFromDir(dir string) (*Spec, bool, []diagnostic.Diagnostic, error) {
	path := filepath.Join(dir, "presentation.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, false, nil, nil
		}
		return nil, false, nil, err
	}
	var spec Spec
	decoder := yaml.NewDecoder(strings.NewReader(string(data)))
	decoder.KnownFields(true)
	if err := decoder.Decode(&spec); err != nil {
		return nil, true, []diagnostic.Diagnostic{{
			Code:     "PRES-001",
			Severity: diagnostic.SeverityError,
			Message:  "invalid presentation spec: " + err.Error(),
			Location: path,
			Source:   trace.DocumentElement(path),
		}}, nil
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return nil, true, []diagnostic.Diagnostic{{
			Code: "PRES-001", Severity: diagnostic.SeverityError,
			Message: "presentation spec must contain exactly one YAML document", Location: path, Source: trace.DocumentElement(path),
		}}, nil
	}
	diags := validateStructure(&spec, path)
	return &spec, true, diags, nil
}

func validateStructure(spec *Spec, path string) []diagnostic.Diagnostic {
	var diags []diagnostic.Diagnostic
	add := func(message, location string) {
		diags = append(diags, diagnostic.Diagnostic{Code: "PRES-001", Severity: diagnostic.SeverityError, Message: message, Location: location, Source: trace.DocumentElement(path)})
	}
	if spec.Version != "0.1" {
		add(fmt.Sprintf("unsupported presentation spec version %q (supported: 0.1)", spec.Version), path+".version")
	}
	if spec.App == "" {
		add("presentation spec app is required", path+".app")
	}
	if len(spec.Views) == 0 {
		add("presentation spec requires at least one view", path+".views")
	}
	seen := map[string]bool{}
	validEmphasis := map[string]bool{"": true, "primary": true, "secondary": true, "muted": true, "status": true}
	for i, view := range spec.Views {
		loc := fmt.Sprintf("%s.views[%d]", path, i)
		if view.ID == "" || view.Entity == "" || (view.Kind != "list" && view.Kind != "form" && view.Kind != "api") {
			add("view requires id, entity, and kind list|form|api", loc)
		}
		if seen[view.ID] {
			add(fmt.Sprintf("duplicate presentation view id %q", view.ID), loc+".id")
		}
		seen[view.ID] = true
		if view.Kind == "list" || view.Kind == "api" {
			if len(view.Fields) != 0 {
				add(view.Kind+" view must not declare fields", loc+".fields")
			}
			if len(view.Groups) != 0 {
				add(view.Kind+" view must not declare groups", loc+".groups")
			}
			if len(view.Blocks) != 0 {
				add(view.Kind+" view must not declare blocks", loc+".blocks")
			}
			// `mode` is a form-only concern (schemas/…: the kind conditionals
			// forbid it here). It is rejected rather than ignored because an
			// ignored declaration still reads as a statement: a `mode: create`
			// on a list view would look like it withheld something from the read
			// contract while actually doing nothing at all.
			if view.Mode != "" {
				add(view.Kind+" view must not declare mode (mode is a form-only concern)", loc+".mode")
			}
			// An api declaration with no columns grants nothing, so it is not a
			// declaration at all — it reads as an API surface and then silently
			// contributes no keys. Rejecting it here keeps "declared ⇒ counts"
			// true rather than leaving a no-op declaration looking like a grant.
			if view.Kind == "api" && len(view.Columns) == 0 {
				add("api view must declare at least one column (the granted field set)", loc+".columns")
			}
		}
		if view.Kind == "form" {
			if len(view.Columns) != 0 {
				add("form view must not declare columns", loc+".columns")
			}
			// A form's mode is MANDATORY (owner's ruling; sc-mini's PRES006
			// states the same). It is not cosmetic — it decides whether this
			// form consumes the entity read, so an absent mode is a statement
			// nobody made about a contract the compiler then has to guess.
			//
			// The old default (absent = edit) was a compatibility choice for
			// the two PS fixtures already in the tree; it was also the reason a
			// create form could be written without saying so and still be
			// counted as an edit consumer, leaving the over-wide GetKeys in
			// place. Making it required removes that class of silent
			// over-grant: the declaration must now name its own read behaviour.
			if view.Mode == "" {
				add("form view requires mode (create|edit): a form's read behaviour must be declared, not inferred", loc+".mode")
			}
			if view.Mode != "" && view.Mode != prespec.ModeCreate && view.Mode != prespec.ModeEdit {
				add(fmt.Sprintf("form view mode %q must be create|edit", view.Mode), loc+".mode")
			}
			validateFormLayout(view, loc, add)
		}
		// validate includes (DP v1, presence-only structural check; symbol resolution at DP Pass).
		for j, inc := range view.Includes {
			incLoc := fmt.Sprintf("%s.includes[%d]", loc, j)
			if inc.Relation == "" {
				add("include entry requires a relation reference", incLoc+".relation")
			}
			if len(inc.Fields) == 0 {
				add("include entry must declare at least one field", incLoc+".fields")
			}
			if depth := inc.DefaultDepth(); depth < 0 {
				add(fmt.Sprintf("include depth %d exceeds maximum (allowed: 1-5)", inc.Depth), incLoc+".depth")
			}
			for _, orderField := range inc.OrderBy {
				if orderField == "" {
					add("order_by items must be non-empty", incLoc+".order_by")
				}
			}
		}
		columnNames := map[string]bool{}
		for j, col := range view.Columns {
			colLoc := fmt.Sprintf("%s.columns[%d]", loc, j)
			if col.Name == "" {
				add("presentation column name is required", colLoc+".name")
			}
			if columnNames[col.Name] {
				add(fmt.Sprintf("duplicate presentation column %q", col.Name), colLoc+".name")
			}
			columnNames[col.Name] = true
			if col.Kind != "" && col.Kind != "compose" {
				add(fmt.Sprintf("unsupported presentation column kind %q", col.Kind), colLoc+".kind")
			}
			if !validEmphasis[col.Emphasis] {
				add(fmt.Sprintf("unsupported emphasis %q", col.Emphasis), colLoc+".emphasis")
			}
			if col.Kind == "compose" {
				placeholders := formatParts(col.Format)
				if len(col.Parts) == 0 || col.Format == "" || !sameStrings(placeholders, col.Parts) {
					add("compose column requires non-empty parts and format placeholders exactly matching parts", colLoc)
				}
			} else if len(col.Parts) != 0 || col.Format != "" {
				add("parts and format are only valid for compose columns", colLoc)
			}
		}
	}
	return diags
}

func validateFormLayout(view View, loc string, add func(string, string)) {
	hasFields := len(view.Fields) != 0
	hasGroups := len(view.Groups) != 0
	hasBlocks := len(view.Blocks) != 0
	if !hasFields && !hasGroups && !hasBlocks {
		add("form view requires fields, groups, or blocks", loc)
		return
	}

	groupIDs := map[string]bool{}
	for j, g := range view.Groups {
		gLoc := fmt.Sprintf("%s.groups[%d]", loc, j)
		if g.ID == "" {
			add("form group id is required", gLoc+".id")
		}
		if groupIDs[g.ID] {
			add(fmt.Sprintf("duplicate form group id %q", g.ID), gLoc+".id")
		}
		groupIDs[g.ID] = true
		if len(g.Fields) == 0 {
			add("form group must declare at least one field", gLoc+".fields")
		}
		for k, field := range g.Fields {
			if field == "" {
				add("form group field names must be non-empty", fmt.Sprintf("%s.fields[%d]", gLoc, k))
			}
		}
	}

	blockIDs := map[string]bool{}
	for j, b := range view.Blocks {
		bLoc := fmt.Sprintf("%s.blocks[%d]", loc, j)
		if b.ID == "" {
			add("form block id is required", bLoc+".id")
		}
		if blockIDs[b.ID] {
			add(fmt.Sprintf("duplicate form block id %q", b.ID), bLoc+".id")
		}
		blockIDs[b.ID] = true
		if b.Type != "field-group" {
			add(fmt.Sprintf("unsupported form block type %q (supported: field-group)", b.Type), bLoc+".type")
		}
		if len(b.Fields) == 0 {
			add("form block must declare at least one field", bLoc+".fields")
		}
		for k, field := range b.Fields {
			if field == "" {
				add("form block field names must be non-empty", fmt.Sprintf("%s.fields[%d]", bLoc, k))
			}
		}
	}

	groupFields, groupDup := orderedFieldsFromGroups(view.Groups)
	if groupDup {
		add("form group fields must not repeat across groups", loc+".groups")
	}
	blockFields, blockDup := orderedFieldsFromBlocks(view.Blocks)
	if blockDup {
		add("form block fields must not repeat across blocks", loc+".blocks")
	}

	if hasFields && hasGroups && !sameStringSet(view.Fields, groupFields) {
		add("form fields and groups must declare the same field set", loc)
	}
	if hasFields && hasBlocks && !sameStringSet(view.Fields, blockFields) {
		add("form fields and blocks must declare the same field set", loc)
	}
	if hasGroups && hasBlocks && !blocksEquivalent(view.Groups, view.Blocks) {
		add("form groups and blocks must be semantically equivalent", loc)
	}
}

func orderedFieldsFromGroups(groups []FieldGroup) ([]string, bool) {
	var out []string
	seen := map[string]bool{}
	dup := false
	for _, g := range groups {
		for _, f := range g.Fields {
			if seen[f] {
				dup = true
			}
			seen[f] = true
			out = append(out, f)
		}
	}
	return out, dup
}

func orderedFieldsFromBlocks(blocks []BlockSpec) ([]string, bool) {
	var out []string
	seen := map[string]bool{}
	dup := false
	for _, b := range blocks {
		for _, f := range b.Fields {
			if seen[f] {
				dup = true
			}
			seen[f] = true
			out = append(out, f)
		}
	}
	return out, dup
}

func sameStringSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	ma := map[string]int{}
	mb := map[string]int{}
	for _, s := range a {
		ma[s]++
	}
	for _, s := range b {
		mb[s]++
	}
	if len(ma) != len(mb) {
		return false
	}
	for k, va := range ma {
		if mb[k] != va {
			return false
		}
	}
	return true
}

func blocksEquivalent(groups []FieldGroup, blocks []BlockSpec) bool {
	if len(groups) != len(blocks) {
		return false
	}
	for i, g := range groups {
		b := blocks[i]
		if g.ID != b.ID || b.Type != "field-group" || g.Title != b.Title || !sameStrings(g.Fields, b.Fields) {
			return false
		}
	}
	return true
}

// EffectiveFormFields returns the ordered consumption set for a form view.
func EffectiveFormFields(view View) []string { return prespec.EffectiveFormFields(view) }

func MaterializeBlocks(view View) []BlockSpec { return prespec.MaterializeBlocks(view) }

// Project validates BIR symbol references and applies the presentation overlay.
// Invalid references are errors and are never projected into Target IR.
func Project(frontend *tir.FrontendIR, spec *Spec) []diagnostic.Diagnostic {
	var diags []diagnostic.Diagnostic

	if spec.App != "" && frontend.App.Name != "" && spec.App != frontend.App.Name {
		diags = append(diags, diagnostic.Diagnostic{
			Code:     "PRES-003",
			Severity: diagnostic.SeverityError,
			Message:  fmt.Sprintf("presentation spec app %q does not match BIR app %q", spec.App, frontend.App.Name),
			Location: spec.App,
			Source:   trace.DocumentElement("presentation.yaml"),
		})
	}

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
	for _, view := range spec.Views {
		// An api declaration is not a page: there is no page to project onto
		// and no page surface to validate its fields against. Its fields are
		// checked against the ENTITY's declared fields by the DP pass
		// (PRES-PROJ-002), which is the right source — checking them against
		// the generated page columns here would make a legal API grant an
		// error merely because no screen happens to show the field.
		if view.Kind == "api" {
			continue
		}
		fields, ok := known[view.Entity]
		if !ok || !pageKinds[view.Entity][view.Kind] {
			diags = append(diags, diagnostic.Diagnostic{Code: "PRES-002", Severity: diagnostic.SeverityError, Message: fmt.Sprintf("presentation view %q references unknown %s view for entity %q", view.ID, view.Kind, view.Entity), Location: view.ID, Source: presentationViewSource(view.ID)})
			continue
		}
		for _, field := range EffectiveFormFields(view) {
			if !fields[field] {
				diags = append(diags, diagnostic.Diagnostic{Code: "PRES-002", Severity: diagnostic.SeverityError, Message: fmt.Sprintf("form view %q references unknown field %q", view.ID, field), Location: view.ID, Source: presentationViewSource(view.ID)})
			}
		}
		for _, col := range view.Columns {
			if col.Kind == "compose" {
				for _, part := range col.Parts {
					if !fields[part] {
						diags = append(diags, diagnostic.Diagnostic{Code: "PRES-002", Severity: diagnostic.SeverityError, Message: fmt.Sprintf("compose column %q references unknown field %q", col.Name, part), Location: view.ID, Source: presentationViewSource(view.ID)})
					}
				}
			} else if !fields[col.Name] {
				diags = append(diags, diagnostic.Diagnostic{Code: "PRES-002", Severity: diagnostic.SeverityError, Message: fmt.Sprintf("presentation column %q not found on entity %q", col.Name, view.Entity), Location: view.ID, Source: presentationViewSource(view.ID)})
			}
		}
	}
	if diagnostic.HasErrors(diags) {
		return diags
	}

	for i := range frontend.Pages {
		page := &frontend.Pages[i]
		view := findView(spec, page.Entity, page.Kind)
		if view == nil {
			continue
		}
		if page.Kind == "list" {
			projectListColumns(page, view)
		} else if page.Kind == "form" && len(EffectiveFormFields(*view)) != 0 {
			projectForm(page, view)
		}
	}
	return diags
}

func presentationViewSource(viewID string) *trace.SourceRef {
	return &trace.SourceRef{Document: "presentation.yaml", Element: "Presentation." + viewID}
}

func projectListColumns(page *tir.Page, view *View) {
	byName := map[string]int{}
	for idx, c := range page.Columns {
		byName[c.Name] = idx
	}
	for _, cs := range view.Columns {
		if cs.Kind == "compose" {
			page.Columns = append(page.Columns, tir.PageCol{
				Name:     cs.Name,
				Label:    cs.Label,
				Type:     "compose",
				Format:   cs.Format,
				Parts:    cs.Parts,
				Emphasis: cs.Emphasis,
				CellExpr: cellExpr(cs.Format, cs.Parts),
				Source: &trace.SourceRef{
					Element: "Presentation." + view.ID + ".column." + cs.Name +
						"(" + strings.Join(cs.Parts, ",") + ")",
				},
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
}

func projectForm(page *tir.Page, view *View) {
	byName := make(map[string]tir.PageField, len(page.Fields))
	for _, field := range page.Fields {
		byName[field.Name] = field
	}
	names := EffectiveFormFields(*view)
	ordered := make([]tir.PageField, 0, len(names))
	for _, name := range names {
		ordered = append(ordered, byName[name])
	}
	page.Fields = ordered

	blocks := MaterializeBlocks(*view)
	if len(blocks) == 0 {
		page.Blocks = nil
		return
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
}

func findView(spec *Spec, entity, kind string) *View {
	for i := range spec.Views {
		if spec.Views[i].Entity == entity && spec.Views[i].Kind == kind {
			return &spec.Views[i]
		}
	}
	return nil
}

var formatRe = regexp.MustCompile(`\{(\w+)\}`)

func formatParts(format string) []string {
	var out []string
	for _, match := range formatRe.FindAllStringSubmatch(format, -1) {
		out = append(out, match[1])
	}
	return out
}

func sameStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// cellExpr turns a format template ("{name} · {level}") into a JS expression
// ("row.name + ' · ' + row.level") referencing the row's fields.
func cellExpr(format string, parts []string) string {
	if format == "" {
		return ""
	}
	var b strings.Builder
	last := 0
	first := true
	for _, m := range formatRe.FindAllStringSubmatchIndex(format, -1) {
		if lit := format[last:m[0]]; lit != "" {
			if !first {
				b.WriteString(" + ")
			}
			b.WriteString(jsString(lit))
			first = false
		}
		if !first {
			b.WriteString(" + ")
		}
		b.WriteString("row." + format[m[2]:m[3]])
		first = false
		last = m[1]
	}
	if lit := format[last:]; lit != "" {
		if !first {
			b.WriteString(" + ")
		}
		b.WriteString(jsString(lit))
	}
	return b.String()
}

func jsString(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `'`, `\'`)
	return "'" + s + "'"
}
