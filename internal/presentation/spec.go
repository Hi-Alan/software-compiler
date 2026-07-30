// Package presentation wires the Presentation Spec (X6) into the compiler.
//
// The spec (schemas/presentation.spec.schema.yaml) describes how BIR-derived
// UI is presented: which list columns to compose, their format/emphasis, and
// form field order. It is an additive layer — when presentation.yaml is absent
// the BIR alone drives the UI, and any unmatched view/column is ignored (BIR
// stays the safe fallback). See theory/PRESENTATION.md.
package presentation

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/tir"
	"github.com/Alan/SoftwareCompiler/internal/trace"
	"gopkg.in/yaml.v3"
)

// Spec mirrors schemas/presentation.spec.schema.yaml (X6).
type Spec struct {
	Version string `yaml:"version"`
	App     string `yaml:"app"`
	Views   []View `yaml:"views"`
}

// View is one list or form screen for an entity.
type View struct {
	ID      string    `yaml:"id"`
	Entity  string    `yaml:"entity"`
	Kind    string    `yaml:"kind"` // list | form
	Columns []ColSpec `yaml:"columns,omitempty"`
	Fields  []string  `yaml:"fields,omitempty"`
}

// ColSpec is one column within a list view.
type ColSpec struct {
	Name     string   `yaml:"name"`
	Label    string   `yaml:"label"`
	Kind     string   `yaml:"kind,omitempty"` // compose
	Parts    []string `yaml:"parts,omitempty"`
	Format   string   `yaml:"format,omitempty"`
	Emphasis string   `yaml:"emphasis,omitempty"` // primary|secondary|muted|status
}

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
	if err := yaml.Unmarshal(data, &spec); err != nil {
		return nil, true, []diagnostic.Diagnostic{{
			Code:     "PRES-001",
			Severity: diagnostic.SeverityError,
			Message:  "invalid presentation spec: " + err.Error(),
			Location: path,
		}}, nil
	}
	return &spec, true, nil, nil
}

// Project applies the presentation spec onto the frontend IR. It never fails:
// unmatched views/columns are ignored so BIR stays the safe fallback, and only
// advisory warnings are returned for genuine mismatches.
func Project(frontend *tir.FrontendIR, spec *Spec) []diagnostic.Diagnostic {
	var diags []diagnostic.Diagnostic

	if spec.App != "" && frontend.App.Name != "" && spec.App != frontend.App.Name {
		diags = append(diags, diagnostic.Diagnostic{
			Code:     "PRES-003",
			Severity: diagnostic.SeverityWarning,
			Message:  fmt.Sprintf("presentation spec app %q does not match BIR app %q", spec.App, frontend.App.Name),
			Location: spec.App,
		})
	}

	known := map[string]map[string]bool{}
	for i := range frontend.Pages {
		p := &frontend.Pages[i]
		if known[p.Entity] == nil {
			known[p.Entity] = map[string]bool{}
		}
		for _, f := range p.Fields {
			known[p.Entity][f.Name] = true
		}
		for _, c := range p.Columns {
			known[p.Entity][c.Name] = true
		}
	}

	for i := range frontend.Pages {
		page := &frontend.Pages[i]
		view := findView(spec, page.Entity, page.Kind)
		if view == nil {
			continue
		}
		if page.Kind == "list" {
			projectListColumns(page, view, known[page.Entity], &diags)
		}
	}
	return diags
}

func projectListColumns(page *tir.Page, view *View, known map[string]bool, diags *[]diagnostic.Diagnostic) {
	byName := map[string]int{}
	for idx, c := range page.Columns {
		byName[c.Name] = idx
	}
	for _, cs := range view.Columns {
		if cs.Kind == "compose" {
			for _, part := range cs.Parts {
				if !known[part] {
					*diags = append(*diags, diagnostic.Diagnostic{
						Code:     "PRES-002",
						Severity: diagnostic.SeverityWarning,
						Message:  fmt.Sprintf("compose column %q references unknown field %q", cs.Name, part),
						Location: view.ID,
					})
				}
			}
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
		} else {
			*diags = append(*diags, diagnostic.Diagnostic{
				Code:     "PRES-002",
				Severity: diagnostic.SeverityWarning,
				Message:  fmt.Sprintf("presentation column %q not found on entity %q", cs.Name, view.Entity),
				Location: view.ID,
			})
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
