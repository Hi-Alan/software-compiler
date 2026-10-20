package v2

import (
	"fmt"
	"sort"

	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// This file builds the service render views (S5-B, RFC-0019 §5): one
// context per declared service for the service-scope overlays, plus the
// app-scope fact list the ServiceProvider binds. Like every context builder
// it is generic — it names no target and no language; the PHP parameter
// spellings resolve through the target's language.types vocabulary, and a
// type the target cannot spell fails the build (never renders empty).

// ServiceView is one service prepared for rendering.
type ServiceView struct {
	// Name is the declared identifier; Class is its PascalCase spelling
	// (sync_erp_order → SyncErpOrder) — the mechanical identifier mapping
	// the pascal rule applies to pattern-validated names.
	Name  string
	Class string
	// ContractClass is the generated interface's class name, spelled by the
	// target's naming.service_contract_suffix. The template reads this field
	// directly, so the interface name has one source and cannot drift from
	// the name the compiler reports.
	ContractClass string
}

// ServiceContext is the context for service-scoped overlays: one declared
// service with its contract facts.
type ServiceContext struct {
	App tir.App
	// ServiceView carries the name/class spellings (the slot path templates
	// read .Class).
	ServiceView
	Service tir.Service
	// Params are the execute() parameters in declaration order, spelled
	// against the target's language vocabulary.
	Params []ServiceParamView
	// Throws are the declared error codes for the contract's @throws block.
	Throws []ServiceThrowView
}

// ServiceParamView is one typed parameter of the contract method.
type ServiceParamView struct {
	// Name is the declared parameter name (pattern-validated snake_case);
	// Type is the language spelling of the declared type.
	Name string
	Type string
	// Nullable marks an optional parameter: the contract spells it
	// nullable with a null default, so a caller may omit it.
	Nullable bool
}

// ServiceThrowView is one declared error code in the contract's failure
// surface.
type ServiceThrowView struct {
	Code string
}

// buildServiceContexts builds one context per declared service, in backend
// IR order (the CapIR declaration order, which the lowering preserved).
func buildServiceContexts(r *Renderer, be *tir.Backend) ([]*ServiceContext, error) {
	var out []*ServiceContext
	for i := range be.Services {
		svc := &be.Services[i]
		ctx, err := buildServiceContext(r, be, svc)
		if err != nil {
			return nil, fmt.Errorf("service %s: %w", svc.Name, err)
		}
		out = append(out, ctx)
	}
	return out, nil
}

func buildServiceContext(r *Renderer, be *tir.Backend, svc *tir.Service) (*ServiceContext, error) {
	class := pascalIdentifier(svc.Name)
	contractClass, err := r.Target.ServiceContractClass(class)
	if err != nil {
		return nil, err
	}
	ctx := &ServiceContext{
		App: be.App,
		ServiceView: ServiceView{
			Name:          svc.Name,
			Class:         class,
			ContractClass: contractClass,
		},
		Service: *svc,
	}
	for _, p := range svc.Inputs {
		spell, err := r.Target.TypeOf(p.Type)
		if err != nil {
			return nil, fmt.Errorf("input %s: %w", p.Name, err)
		}
		ctx.Params = append(ctx.Params, ServiceParamView{
			Name:     p.Name,
			Type:     spell,
			Nullable: !p.Required,
		})
	}
	if r.Target.Service.SortRequiredParamsFirst {
		sortParamsRequiredFirst(ctx.Params)
	}
	for _, e := range svc.Errors {
		ctx.Throws = append(ctx.Throws, ServiceThrowView{Code: e.Code})
	}
	return ctx, nil
}

// sortParamsRequiredFirst reorders the parameters so the required ones come
// first, preserving declaration order within each group. This is the target's
// spelling decision: PHP treats a required parameter after an optional one as
// implicitly optional (a deprecation, and a broken contract), while the
// declared order must stay the ABI's authority — the once-abi extraction
// reads the TIR declaration order, never this view.
func sortParamsRequiredFirst(params []ServiceParamView) {
	sort.SliceStable(params, func(i, j int) bool {
		return !params[i].Nullable && params[j].Nullable
	})
}

// serviceViews is the app-scope fact list (the ServiceProvider's bindings),
// derived from the same contexts the service-scope overlays render.
func serviceViews(ctxs []*ServiceContext) []ServiceView {
	if len(ctxs) == 0 {
		return nil
	}
	out := make([]ServiceView, 0, len(ctxs))
	for _, c := range ctxs {
		out = append(out, c.ServiceView)
	}
	return out
}
