package pipeline

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/CloudyKit/jet/v6"

	"github.com/Alan/SoftwareCompiler/internal/naming"
	"github.com/Alan/SoftwareCompiler/internal/render"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

type derivePageVM struct {
	Action     string
	TargetPath string
	GateField  string
	GateState  string
}

type formBlockData struct {
	ID    string
	Title string
	Body  string
}

type formPageData struct {
	Entity           string
	Label            string
	API              string
	Fields           []tir.PageField
	HasReference     bool
	InitBody         string
	SetupBody        string
	MountBody        string
	WidgetsBody      string
	HasBlocks        bool
	Blocks           []formBlockData
	Lifecycle        *tir.Lifecycle
	Derives          []derivePageVM
	DeriveTargetPath string
	ReadonlyFields   []string
}

type apiData struct {
	tir.API
	HasTransition bool
	HasDerive     bool
}

// FrontendCRUDPaths configures emit paths for the generic frontend CRUD recipe.
type FrontendCRUDPaths struct {
	List   string            `yaml:"list"`
	Form   string            `yaml:"form"`
	API    string            `yaml:"api"`
	Routes string            `yaml:"routes"`
	Menu   string            `yaml:"menu"`
	Icons  map[string]string `yaml:"icons"`
}

func defaultFrontendCRUDPaths() FrontendCRUDPaths {
	return FrontendCRUDPaths{
		List:   "src/views/{{entity}}List.vue",
		Form:   "src/views/{{entity}}Form.vue",
		API:    "src/api/{{name}}.ts",
		Routes: "src/router/scc_routes.ts",
		Menu:   "src/config/scc_menu.ts",
		Icons:  map[string]string{"entity": "user"},
	}
}

// renderFrontendCRUD emits list/form/api/router/menu from portable Frontend IR.
func renderFrontendCRUD(
	frontend *tir.FrontendIR,
	outDir string,
	tmpls *jet.Set,
	reg *render.OverlayRegistry,
	paths FrontendCRUDPaths,
) error {
	if paths.List == "" {
		paths = defaultFrontendCRUDPaths()
	}
	if paths.Icons == nil {
		paths.Icons = map[string]string{"entity": "user"}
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
		menus[i].Icon = mapIcon(menus[i].Icon, paths.Icons)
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
			rel, err := expandPath(paths.List, map[string]string{"entity": entity})
			if err != nil {
				return err
			}
			path := filepath.Join(outDir, rel)
			if err := render.ExecuteTemplate(tmpls, "list.vue.jet", path, list); err != nil {
				return err
			}
		}
		if form != nil {
			data, err := buildFormData(tmpls, reg, form)
			if err != nil {
				return err
			}
			rel, err := expandPath(paths.Form, map[string]string{"entity": entity})
			if err != nil {
				return err
			}
			path := filepath.Join(outDir, rel)
			if err := render.ExecuteTemplate(tmpls, "form.vue.jet", path, data); err != nil {
				return err
			}
		}
	}

	for _, api := range frontend.Apis {
		rel, err := expandPath(paths.API, map[string]string{"name": api.Name, "entity": api.Entity})
		if err != nil {
			return err
		}
		path := filepath.Join(outDir, rel)
		hasTransition := false
		for _, page := range frontend.Pages {
			if page.Entity == api.Entity && page.Lifecycle != nil {
				hasTransition = true
				break
			}
		}
		hasDerive := api.HasDerive
		if err := render.ExecuteTemplate(tmpls, "api.ts.jet", path, apiData{
			API: api, HasTransition: hasTransition, HasDerive: hasDerive,
		}); err != nil {
			return err
		}
	}

	if err := render.ExecuteTemplate(tmpls, "scc_routes.ts.jet", filepath.Join(outDir, paths.Routes), frontend); err != nil {
		return err
	}
	if err := render.ExecuteTemplate(tmpls, "scc_menu.ts.jet", filepath.Join(outDir, paths.Menu), &menuIR); err != nil {
		return err
	}

	return nil
}

func buildFormData(tmpls *jet.Set, reg *render.OverlayRegistry, form *tir.Page) (formPageData, error) {
	// Reveal fields are rendered inline by their owning reference widget, so
	// exclude them from the standalone widget list to avoid double rendering.
	revealSet := map[string]bool{}
	for _, f := range form.Fields {
		if f.RevealField != "" {
			revealSet[f.RevealField] = true
		}
	}
	widgetFields := make([]tir.PageField, 0, len(form.Fields))
	for _, f := range form.Fields {
		if !revealSet[f.Name] {
			widgetFields = append(widgetFields, f)
		}
	}

	data := formPageData{
		Entity:    form.Entity,
		Label:     form.Label,
		API:       form.API,
		Fields:    widgetFields,
		Lifecycle: form.Lifecycle,
	}
	for _, d := range form.Derives {
		path := naming.ResourcePath(d.TargetEntity)
		data.Derives = append(data.Derives, derivePageVM{
			Action: d.Action, TargetPath: path,
			GateField: d.SourceGateField, GateState: d.SourceGateState,
		})
		if data.DeriveTargetPath == "" {
			data.DeriveTargetPath = path
		}
	}
	for _, field := range form.Fields {
		if field.Readonly {
			data.ReadonlyFields = append(data.ReadonlyFields, field.Name)
		}
	}
	for _, f := range form.Fields {
		if f.Type == "reference" {
			data.HasReference = true
			break
		}
	}

	var err error
	// Init/Setup/Mount operate on all fields (reveal fields need their v-model
	// initialized and their owner's option loader set up).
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
	if len(form.Blocks) > 0 {
		byName := make(map[string]tir.PageField, len(form.Fields))
		for _, f := range form.Fields {
			byName[f.Name] = f
		}
		for _, block := range form.Blocks {
			blockFields := make([]tir.PageField, 0, len(block.Fields))
			for _, name := range block.Fields {
				f, ok := byName[name]
				if !ok || revealSet[f.Name] {
					continue
				}
				blockFields = append(blockFields, f)
			}
			body, err := composeFieldKind(tmpls, reg, "widgets", blockFields, "\n")
			if err != nil {
				return formPageData{}, err
			}
			title := block.Title
			if title == "" {
				title = block.ID
			}
			data.Blocks = append(data.Blocks, formBlockData{ID: block.ID, Title: title, Body: body})
		}
		data.HasBlocks = len(data.Blocks) > 0
	} else {
		data.WidgetsBody, err = composeFieldKind(tmpls, reg, "widgets", widgetFields, "\n")
		if err != nil {
			return formPageData{}, err
		}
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

func mapIcon(key string, icons map[string]string) string {
	if key == "" {
		key = "entity"
	}
	if v, ok := icons[key]; ok && v != "" {
		return v
	}
	if key == "entity" {
		return "user"
	}
	return key
}
