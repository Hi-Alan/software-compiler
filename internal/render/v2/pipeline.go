package v2

import (
	"bytes"
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	jet "github.com/CloudyKit/jet/v6"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/i18n"
	"github.com/Alan/SoftwareCompiler/internal/projection/wire"
	"github.com/Alan/SoftwareCompiler/internal/render"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// Renderer drives a target's overlays over the v2 Target IR. It is generic:
// it walks scopes and renders templates, and it never branches on a target
// name — which files exist, where they go, and what they spell is the
// target's own data.
type Renderer struct {
	Target   *Target
	Registry *OverlayRegistry
	// Wire is the DP L4 wire contract (S3c). Templates read path and key-set
	// facts from it — never from a re-derivation over the TIR — after
	// SetWire; a target whose templates consume the wire contexts must have
	// it set before rendering.
	Wire *wire.Contract
	// Contracts is the CapIR capability document (S5b-B batch 6). The
	// action gate's rings read facts the wire's action face does not carry
	// — the granted roles' reference view, the attached preconditions, the
	// transition edge guards, the conjoined guard clauses — so the renderer
	// reads them from the derived contracts instead of re-deriving them.
	// Nil is legal: the gate then emits the rings it can fill from the TIR
	// and declares the rest empty (a ring with no predicate passes).
	Contracts *capir.Document
	// I18N is the loaded input corpus (S6b-B). Like Wire and Contracts it is
	// a side channel derived once by the compile pipeline and shared by both
	// renderers: translations are input, not an IR fact, so an IR golden
	// never carries them. Nil when the application declares no locales.
	I18N *i18n.Catalog

	set *jet.Set
}

// SetWire attaches the L4 contract the templates read path and key-set facts
// from. One contract per renderer: it is derived once by the compile
// pipeline and shared by the backend and frontend passes — which is what
// makes "the client reads the path the server serves" a construction fact
// rather than a coincidence.
func (r *Renderer) SetWire(c *wire.Contract) {
	r.Wire = c
}

// SetActionContracts attaches the derived CapIR action contracts the action
// gate's rings read. One document per renderer, like the wire: both are
// derived once by the compile pipeline and shared by the backend and
// frontend passes.
func (r *Renderer) SetActionContracts(doc *capir.Document) {
	r.Contracts = doc
}

// SetI18N attaches the loaded input corpus. The renderer emits the target's
// catalogs from it; it never reads the input directory itself (the compile
// pipeline owns that read, §11.2).
func (r *Renderer) SetI18N(cat *i18n.Catalog) {
	r.I18N = cat
}

// New prepares a renderer for one target: it loads the overlay registry
// (load-time validation: missing templates and undeclared slots fail here)
// and parses every overlay template.
func New(t *Target) (*Renderer, error) {
	reg, err := LoadRegistry(t)
	if err != nil {
		return nil, err
	}
	globals := map[string]any{
		"join":    strings.Join,
		"phpStr":  phpStr,
		"jsStr":   jsStr,
		"jsonStr": jsonStr,
		"goStr":   goStr,
		"pascal":  pascalIdentifier,
	}
	set, err := render.ParseOverlays(t.OverlaysDir(), globals)
	if err != nil {
		return nil, err
	}
	return &Renderer{Target: t, Registry: reg, set: set}, nil
}

// Result reports what a render pass produced.
type Result struct {
	Rendered  int
	Seeded    []string
	Preserved []string
}

// RenderBackend emits a backend target over the v2 backend IR.
func (r *Renderer) RenderBackend(be *tir.Backend, w *Writer) (*Result, error) {
	if r.Target.Kind != KindBackend {
		return nil, fmt.Errorf("target %s is a %s target, not a backend", r.Target.Name, r.Target.Kind)
	}
	// The skeleton is the target's static content — everything the compiler
	// does not generate. Only whole-tree copy matches the v1 recipe; the
	// manifest walk records every file either way.
	if err := render.CopyDir(r.Target.SkeletonDir(), filepath.Join(w.root, r.Target.Root)); err != nil {
		return nil, fmt.Errorf("copy skeleton: %w", err)
	}

	appCtx, err := buildAppContext(r, be)
	if err != nil {
		return nil, err
	}
	entityCtxs, err := buildEntityContexts(r, be)
	if err != nil {
		return nil, err
	}
	// The service contexts (S5-B): one per declared service, plus the
	// app-scope binding list the provider overlay spells.
	serviceCtxs, err := buildServiceContexts(r, be)
	if err != nil {
		return nil, err
	}
	appCtx.Services = serviceViews(serviceCtxs)

	res := &Result{}
	for _, ov := range r.Registry.Overlays {
		switch ov.Scope {
		case ScopeApp:
			if err := r.emitOverlay(&ov, appCtx, w, res); err != nil {
				return nil, err
			}
		case ScopeEntity:
			for _, ctx := range entityCtxs {
				if err := r.emitOverlay(&ov, ctx, w, res); err != nil {
					return nil, err
				}
			}
		case ScopeService:
			for _, ctx := range serviceCtxs {
				if err := r.emitOverlay(&ov, ctx, w, res); err != nil {
					return nil, err
				}
			}
		case ScopeI18N:
			// Backend catalogs are per (locale, group): the group is the
			// key's top-level classification (§11.8), and a group with no
			// key at all produces no file.
			for _, group := range i18nGroups(be.I18N) {
				for _, ctx := range i18nContexts(be.I18N, r.I18N, []string{group}) {
					if err := r.emitOverlay(&ov, ctx, w, res); err != nil {
						return nil, err
					}
				}
			}
		default:
			return nil, fmt.Errorf("overlay %s has unhandled scope %q", ov.Name, ov.Scope)
		}
	}
	res.Seeded = w.Seeded
	res.Preserved = w.Preserved
	return res, nil
}

// emitOverlay renders one overlay against a context and writes it to the
// overlay's slot. An optional overlay whose template renders nothing is
// skipped — the facts it would express are absent; a required overlay that
// renders nothing is a build error, because a silently missing file is wrong
// in a way nothing downstream checks.
func (r *Renderer) emitOverlay(ov *Overlay, ctx any, w *Writer, res *Result) error {
	out, err := r.execTemplate(ov.Template, ctx)
	if err != nil {
		return fmt.Errorf("overlay %s: %w", ov.Name, err)
	}
	if strings.TrimSpace(out) == "" {
		if ov.Optional {
			return nil
		}
		return fmt.Errorf("overlay %s rendered empty output for its context", ov.Name)
	}
	rel, err := r.Target.Slot(ov.Slot, ctx)
	if err != nil {
		return fmt.Errorf("overlay %s: %w", ov.Name, err)
	}
	if ov.Once {
		created, err := w.WriteOnce(rel, []byte(out))
		if err != nil {
			return fmt.Errorf("overlay %s: %w", ov.Name, err)
		}
		_ = created
		return nil
	}
	if err := w.Write(rel, []byte(out)); err != nil {
		return fmt.Errorf("overlay %s: %w", ov.Name, err)
	}
	res.Rendered++
	return nil
}

// OnceOutputs expands the once-declared overlays' output paths against the
// contexts they would render for, so the compile pipeline can preserve the
// developer's bytes before the render runs (S2b contract: the developer's
// copy wins).
func (r *Renderer) OnceOutputs(be *tir.Backend) ([]string, error) {
	var once []Overlay
	for _, ov := range r.Registry.Overlays {
		if ov.Once {
			once = append(once, ov)
		}
	}
	if len(once) == 0 {
		return nil, nil
	}
	appCtx, err := buildAppContext(r, be)
	if err != nil {
		return nil, err
	}
	entityCtxs, err := buildEntityContexts(r, be)
	if err != nil {
		return nil, err
	}
	serviceCtxs, err := buildServiceContexts(r, be)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, ov := range once {
		switch ov.Scope {
		case ScopeApp:
			rel, err := r.Target.Slot(ov.Slot, appCtx)
			if err != nil {
				return nil, err
			}
			out = append(out, rel)
		case ScopeEntity:
			for _, ctx := range entityCtxs {
				rel, err := r.Target.Slot(ov.Slot, ctx)
				if err != nil {
					return nil, err
				}
				out = append(out, rel)
			}
		case ScopeService:
			for _, ctx := range serviceCtxs {
				rel, err := r.Target.Slot(ov.Slot, ctx)
				if err != nil {
					return nil, err
				}
				out = append(out, rel)
			}
		default:
			return nil, fmt.Errorf("overlay %s has unhandled scope %q", ov.Name, ov.Scope)
		}
	}
	sort.Strings(out)
	return out, nil
}

// RenderFrontend emits a frontend target over the v2 frontend IR. The
// backend IR rides along because the frontend form contexts join the
// composite-type facts (scale/currency/unit) from it — both halves of one v2
// TIR from one Lower call; the render still reads nothing but the v2 TIR.
func (r *Renderer) RenderFrontend(fe *tir.Frontend, be *tir.Backend, w *Writer) (*Result, error) {
	if r.Target.Kind != KindFrontend {
		return nil, fmt.Errorf("target %s is a %s target, not a frontend", r.Target.Name, r.Target.Kind)
	}
	if err := render.CopyDir(r.Target.SkeletonDir(), filepath.Join(w.root, r.Target.Root)); err != nil {
		return nil, fmt.Errorf("copy skeleton: %w", err)
	}

	appCtx, err := buildFrontendAppContext(r, fe)
	if err != nil {
		return nil, err
	}
	apiCtxs, err := buildFrontendAPIContexts(r, fe)
	if err != nil {
		return nil, err
	}
	pageCtxs, err := buildFrontendPageContexts(r, fe, be)
	if err != nil {
		return nil, err
	}

	res := &Result{}
	for _, ov := range r.Registry.Overlays {
		switch ov.Scope {
		case ScopeApp:
			if err := r.emitOverlay(&ov, appCtx, w, res); err != nil {
				return nil, err
			}
		case ScopeAPI:
			for _, ctx := range apiCtxs {
				if err := r.emitOverlay(&ov, ctx, w, res); err != nil {
					return nil, err
				}
			}
		case ScopePage:
			for _, ctx := range pageCtxs {
				if ov.PageKind != "" && ov.PageKind != ctx.Kind {
					continue
				}
				if err := r.emitOverlay(&ov, ctx, w, res); err != nil {
					return nil, err
				}
			}
		case ScopeI18N:
			// One catalog per locale on a frontend target: the key's group
			// only classifies backend files, so the whole set goes in one
			// JSON (§11.8 vue-cap).
			for _, ctx := range i18nContexts(fe.I18N, r.I18N, nil) {
				if err := r.emitOverlay(&ov, ctx, w, res); err != nil {
					return nil, err
				}
			}
		default:
			return nil, fmt.Errorf("overlay %s has unhandled scope %q", ov.Name, ov.Scope)
		}
	}
	res.Seeded = w.Seeded
	res.Preserved = w.Preserved
	return res, nil
}

// OnceOutputsFrontend expands the frontend once-declared overlays' output
// paths against the contexts they would render for (the frontend twin of
// OnceOutputs).
func (r *Renderer) OnceOutputsFrontend(fe *tir.Frontend, be *tir.Backend) ([]string, error) {
	var once []Overlay
	for _, ov := range r.Registry.Overlays {
		if ov.Once {
			once = append(once, ov)
		}
	}
	if len(once) == 0 {
		return nil, nil
	}
	appCtx, err := buildFrontendAppContext(r, fe)
	if err != nil {
		return nil, err
	}
	apiCtxs, err := buildFrontendAPIContexts(r, fe)
	if err != nil {
		return nil, err
	}
	pageCtxs, err := buildFrontendPageContexts(r, fe, be)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, ov := range once {
		switch ov.Scope {
		case ScopeApp:
			rel, err := r.Target.Slot(ov.Slot, appCtx)
			if err != nil {
				return nil, err
			}
			out = append(out, rel)
		case ScopeAPI:
			for _, ctx := range apiCtxs {
				rel, err := r.Target.Slot(ov.Slot, ctx)
				if err != nil {
					return nil, err
				}
				out = append(out, rel)
			}
		case ScopePage:
			for _, ctx := range pageCtxs {
				if ov.PageKind != "" && ov.PageKind != ctx.Kind {
					continue
				}
				rel, err := r.Target.Slot(ov.Slot, ctx)
				if err != nil {
					return nil, err
				}
				out = append(out, rel)
			}
		default:
			return nil, fmt.Errorf("overlay %s has unhandled scope %q", ov.Name, ov.Scope)
		}
	}
	sort.Strings(out)
	return out, nil
}

// execFragment renders a registered fragment (a column, constraint or action
// piece) against its context.
func (r *Renderer) execFragment(rel string, data any) (string, error) {
	return r.execTemplate(rel, data)
}

func (r *Renderer) execTemplate(name string, data any) (string, error) {
	tmpl, err := r.set.GetTemplate(name)
	if err != nil {
		return "", fmt.Errorf("get %s: %w", name, err)
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, nil, data); err != nil {
		return "", fmt.Errorf("execute %s: %w", name, err)
	}
	return buf.String(), nil
}
