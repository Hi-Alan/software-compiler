package pass

import (
	"fmt"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/pattern"
)

// ExpandPass expands Pattern instances on Business IR into Capability IR.
func ExpandPass(doc *bir.Document, reg *pattern.Registry) (*capir.Document, error) {
	if doc == nil {
		return nil, fmt.Errorf("document is required")
	}
	if reg == nil {
		reg = pattern.DefaultRegistry()
	}

	out := &capir.Document{
		Version: doc.Version,
		App: capir.AppMeta{
			Name:  doc.App.Name,
			Title: doc.App.Title,
		},
	}

	for _, e := range doc.Entities {
		host := hostEntityFromBIR(e)
		capEntity, err := reg.ExpandEntity(host, e.Patterns)
		if err != nil {
			return nil, err
		}
		if capEntity == nil {
			continue
		}
		if !capEntity.EmitSchema && len(capEntity.Endpoints) == 0 &&
			len(capEntity.APIs) == 0 && len(capEntity.Menus) == 0 && len(capEntity.Pages) == 0 {
			continue
		}
		out.Entities = append(out.Entities, *capEntity)
	}

	return out, nil
}

func hostEntityFromBIR(e bir.Entity) pattern.HostEntity {
	fields := make([]pattern.HostField, len(e.Fields))
	for i, f := range e.Fields {
		fields[i] = pattern.HostField{
			Name:     f.Name,
			Type:     f.Type,
			Required: f.Required,
			Target:   f.Target,
			Strength: f.Strength,
			OnDelete: f.OnDelete,
		}
	}
	relations := make([]pattern.HostRelation, len(e.Relations))
	for i, r := range e.Relations {
		relations[i] = pattern.HostRelation{
			Name:     r.Name,
			Type:     r.Type,
			Target:   r.Target,
			Strength: r.Strength,
			OnDelete: r.OnDelete,
		}
	}
	host := pattern.HostEntityFrom(e.Name, e.Label, fields, e.ListCols, e.FormFields)
	host.Relations = relations
	return host
}
