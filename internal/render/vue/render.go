package vue

import (
	"fmt"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/Alan/SoftwareCompiler/internal/render"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

func init() {
	render.RegisterFrontend(&Renderer{})
}

// Renderer implements render.FrontendRenderer for Vue + TDesign.
type Renderer struct{}

func (Renderer) Name() string { return "vue-tdesign" }

// Render copies the Vue skeleton and overlays pages/apis/menus from Frontend IR.
func (Renderer) Render(frontend *tir.FrontendIR, outDir, templatesRoot string) error {
	return Render(frontend, outDir, templatesRoot)
}

// Render copies the Vue skeleton and overlays pages/apis/menus from Frontend IR.
func Render(frontend *tir.FrontendIR, outDir, templatesRoot string) error {
	skeleton, overlays := render.TargetPaths(templatesRoot, "vue")
	if err := render.CopyDir(skeleton, outDir); err != nil {
		return fmt.Errorf("copy vue skeleton: %w", err)
	}

	funcs := template.FuncMap{
		"join": strings.Join,
		"pascal": func(s string) string {
			parts := strings.Split(s, "_")
			for i, p := range parts {
				if p == "" {
					continue
				}
				parts[i] = strings.ToUpper(p[:1]) + p[1:]
			}
			return strings.Join(parts, "")
		},
		"json": func(v any) string {
			switch t := v.(type) {
			case []string:
				b := make([]string, len(t))
				for i, s := range t {
					b[i] = `"` + s + `"`
				}
				return "[" + strings.Join(b, ", ") + "]"
			default:
				return fmt.Sprintf("%v", v)
			}
		},
	}

	tmpls, err := render.ParseOverlays(overlays, funcs)
	if err != nil {
		return fmt.Errorf("parse vue overlays: %w", err)
	}

	// Map abstract icon keys to TDesign icon names before templating.
	menus := make([]tir.Menu, len(frontend.Menus))
	copy(menus, frontend.Menus)
	for i := range menus {
		menus[i].Icon = mapIcon(menus[i].Icon)
	}
	menuIR := *frontend
	menuIR.Menus = menus

	byEntity := map[string][]tir.Page{}
	for _, p := range frontend.Pages {
		byEntity[p.Entity] = append(byEntity[p.Entity], p)
	}

	for entity, pages := range byEntity {
		var list *tir.Page
		var form *tir.Page
		for i := range pages {
			switch pages[i].Kind {
			case "list":
				list = &pages[i]
			case "form":
				if form == nil || strings.Contains(pages[i].Path, "create") {
					form = &pages[i]
				}
			}
		}
		if list != nil {
			path := filepath.Join(outDir, "src/views", entity+"List.vue")
			if err := render.ExecuteTemplate(tmpls, "list.vue.tmpl", path, list); err != nil {
				return err
			}
		}
		if form != nil {
			path := filepath.Join(outDir, "src/views", entity+"Form.vue")
			if err := render.ExecuteTemplate(tmpls, "form.vue.tmpl", path, form); err != nil {
				return err
			}
		}
	}

	for _, api := range frontend.Apis {
		path := filepath.Join(outDir, "src/api", api.Name+".ts")
		if err := render.ExecuteTemplate(tmpls, "api.ts.tmpl", path, api); err != nil {
			return err
		}
	}

	if err := render.ExecuteTemplate(tmpls, "scc_routes.ts.tmpl", filepath.Join(outDir, "src/router/scc_routes.ts"), frontend); err != nil {
		return err
	}
	if err := render.ExecuteTemplate(tmpls, "scc_menu.ts.tmpl", filepath.Join(outDir, "src/config/scc_menu.ts"), &menuIR); err != nil {
		return err
	}

	return nil
}

func mapIcon(key string) string {
	switch key {
	case "entity", "":
		return "user"
	default:
		return key
	}
}
