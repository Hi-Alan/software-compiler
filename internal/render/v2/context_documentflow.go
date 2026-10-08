package v2

import (
	"fmt"
	"github.com/Alan/SoftwareCompiler/internal/tir2"
)

// buildDeriveBody resolves a declared recipe through the target's fragment
// registry, exactly like CRUD methods. A target without a derive fragment
// fails rather than emitting a route whose method is absent.
func buildDeriveBody(r *Renderer, ctx *EntityContext) (string, error) {
	ctx.Derives = deriveViews(ctx.Endpoint)
	if len(ctx.Endpoint.Derives) == 0 {
		return "", nil
	}
	rel, err := r.Registry.resolveFragment("actions", "derive", "overlays/registry.yaml")
	if err != nil {
		return "", fmt.Errorf("document-flow: %w", err)
	}
	return r.execFragment(rel, ctx)
}

func deriveNeedsSubject(ep *tir2.Endpoint) bool {
	for _, d := range ep.Derives {
		if d.RequireTargetCreate || d.TargetOwnerField != "" {
			return true
		}
	}
	return false
}

type DeriveView struct {
	tir2.DeriveAction
	CreateRoles     []string
	HasCreatePolicy bool
}

func deriveViews(ep *tir2.Endpoint) []DeriveView {
	var out []DeriveView
	for _, d := range ep.Derives {
		v := DeriveView{DeriveAction: d}
		if d.TargetPermissions != nil {
			v.HasCreatePolicy = len(d.TargetPermissions.Roles) > 0
			for _, role := range d.TargetPermissions.Roles {
				for _, a := range role.Actions {
					if a.Action == "create" {
						v.CreateRoles = append(v.CreateRoles, role.Role)
						break
					}
				}
			}
		}
		out = append(out, v)
	}
	return out
}
