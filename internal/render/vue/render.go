package vue

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/CloudyKit/jet/v6"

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

	tmpls, err := render.ParseOverlays(overlays, map[string]any{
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
		"jsStringArray": func(v any) string {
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
	})
	if err != nil {
		return fmt.Errorf("parse vue overlays: %w", err)
	}

	reg, err := render.LoadOverlayRegistry(overlays)
	if err != nil {
		return err
	}

	var fieldTypes []string
	for _, p := range frontend.Pages {
		for _, f := range p.Fields {
			fieldTypes = append(fieldTypes, f.Type)
		}
	}
	for _, kind := range []string{"widgets", "field_init", "field_setup", "field_mount"} {
		if err := reg.Preflight(kind, fieldTypes); err != nil {
			return err
		}
	}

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
			if err := render.ExecuteTemplate(tmpls, "list.vue.jet", path, list); err != nil {
				return err
			}
		}
		if form != nil {
			data, err := buildFormData(tmpls, reg, form)
			if err != nil {
				return err
			}
			path := filepath.Join(outDir, "src/views", entity+"Form.vue")
			if err := render.ExecuteTemplate(tmpls, "form.vue.jet", path, data); err != nil {
				return err
			}
		}
	}

	for _, api := range frontend.Apis {
		path := filepath.Join(outDir, "src/api", api.Name+".ts")
		if err := render.ExecuteTemplate(tmpls, "api.ts.jet", path, api); err != nil {
			return err
		}
	}

	if err := render.ExecuteTemplate(tmpls, "scc_routes.ts.jet", filepath.Join(outDir, "src/router/scc_routes.ts"), frontend); err != nil {
		return err
	}
	if err := render.ExecuteTemplate(tmpls, "scc_menu.ts.jet", filepath.Join(outDir, "src/config/scc_menu.ts"), &menuIR); err != nil {
		return err
	}

	return nil
}

type formPageData struct {
	Entity       string
	Label        string
	API          string
	Fields       []tir.PageField
	HasReference bool
	InitBody     string
	SetupBody    string
	MountBody    string
	WidgetsBody  string
}

func buildFormData(tmpls *jet.Set, reg *render.OverlayRegistry, form *tir.Page) (formPageData, error) {
	data := formPageData{
		Entity: form.Entity,
		Label:  form.Label,
		API:    form.API,
		Fields: form.Fields,
	}
	for _, f := range form.Fields {
		if f.Type == "reference" {
			data.HasReference = true
			break
		}
	}

	var err error
	data.InitBody, err = composeFieldKind(tmpls, reg, "field_init", form.Fields, "")
	if err != nil {
		return formPageData{}, err
	}
	data.SetupBody, err = composeFieldKind(tmpls, reg, "field_setup", form.Fields, "")
	if err != nil {
		return formPageData{}, err
	}
	data.MountBody, err = composeFieldKind(tmpls, reg, "field_mount", form.Fields, "\n")
	if err != nil {
		return formPageData{}, err
	}
	data.WidgetsBody, err = composeFieldKind(tmpls, reg, "widgets", form.Fields, "\n")
	if err != nil {
		return formPageData{}, err
	}
	return data, nil
}

func composeFieldKind(
	tmpls *jet.Set,
	reg *render.OverlayRegistry,
	kind string,
	fields []tir.PageField,
	sep string,
) (string, error) {
	var parts []string
	for _, f := range fields {
		tmpl, err := reg.Resolve(kind, f.Type)
		if err != nil {
			return "", err
		}
		frag, err := render.ExecuteToString(tmpls, tmpl, f)
		if err != nil {
			return "", fmt.Errorf("scc overlay: %s.%s: %w", kind, f.Type, err)
		}
		if frag == "" {
			continue
		}
		parts = append(parts, frag)
	}
	return strings.Join(parts, sep), nil
}

func mapIcon(key string) string {
	switch key {
	case "entity", "":
		return "user"
	default:
		return key
	}
}
