package projection

import (
	"sort"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

// entity returns one entity's L2 projection entry, or nil.
func (p *Projection) entity(name string) *EntityProjection {
	for i := range p.Entities {
		if p.Entities[i].Entity == name {
			return &p.Entities[i]
		}
	}
	return nil
}

// ensureEntity returns one entity's L2 entry, creating it when absent.
func (p *Projection) ensureEntity(name string) *EntityProjection {
	if ep := p.entity(name); ep != nil {
		return ep
	}
	p.Entities = append(p.Entities, EntityProjection{Entity: name, ListKeys: []string{}, GetKeys: []string{}})
	return &p.Entities[len(p.Entities)-1]
}

// DeriveV2 builds the v2 no-PS Data Projection: the L2 baseline read
// contracts derived from the capability input contract (the approved
// explicit baseline — the v1 buildResource shape, never a full-model
// fallback), plus the L3 request surfaces (DeriveRequests).
//
// This is the v2 counterpart of the PS-driven Derive: where Derive fills the
// read key sets from what the Presentation Spec's views were granted, the v2
// pipeline consumes no PS yet, so the read contract is the same explicit
// baseline the lowering has always served — now derived in one place, by DP,
// and consumed by the lowering instead of being re-derived there.
//
// The D1/D2 authorization classification is shared with the PS path: one
// bridge (AuthorizationFromCapIR), one crop judgment (CroppedFields).
func DeriveV2(cap *capir.Document) (*Projection, []diagnostic.Diagnostic) {
	if cap == nil {
		return nil, nil
	}
	auth := AuthorizationFromCapIR(cap.Entities)
	proj := NewProjection(auth)

	// The baseline key sets ride the input contract's field table: the
	// resolved form fields first, then the managed fields outside the form
	// (computed / principal / enum / reference — the v1 buildResource second
	// pass), framed by the system keys. write_only / sensitive fields and the
	// D2-cropped fields never enter a key set; they are the trim record.
	for i := range cap.Entities {
		ec := &cap.Entities[i]
		if !ec.EmitSchema {
			continue
		}
		in := inputFor(cap, ec.Entity)
		if in == nil {
			continue
		}
		crop := proj.CroppedSet(ec.Entity)
		ep := proj.ensureEntity(ec.Entity)

		trimmed := map[string]bool{}
		for name := range crop {
			trimmed[name] = true
		}
		// The visibility tiers trim before any key is derived: a
		// write_only / sensitive field never enters a key set.
		for j := range in.Fields {
			f := &in.Fields[j]
			if f.WriteOnly || f.Sensitive {
				trimmed[f.Name] = true
			}
		}
		var keys []string
		add := func(names ...string) {
			for _, n := range names {
				keys = append(keys, n)
			}
		}
		appendFieldKeys := func(f *capir.InputField) {
			if f == nil || trimmed[f.Name] {
				return
			}
			// Composite payload shapes: an address flattens to its subfield
			// keys; money/quantity carry their satellite constant key. The
			// names mirror the lowering's responseKeys, so the two halves
			// speak one key vocabulary.
			if f.Type == "address" {
				for _, sub := range f.SubFields {
					add(f.Name + "_" + sub.Name)
				}
				return
			}
			add(f.Name)
			switch f.Type {
			case "money":
				add(f.Name + "_currency")
			case "quantity":
				add(f.Name + "_unit")
			}
		}
		add("id")
		added := map[string]bool{"id": true}
		for _, name := range in.FormFields {
			f := fieldByName(in, name)
			if f == nil || added[f.Name] {
				continue
			}
			added[f.Name] = true
			appendFieldKeys(f)
		}
		for j := range in.Fields {
			f := &in.Fields[j]
			if added[f.Name] {
				continue
			}
			if f.Computed == "" && f.Type != "principal" && f.Type != "enum" && f.Type != "reference" {
				continue
			}
			added[f.Name] = true
			appendFieldKeys(f)
		}
		add("created_at", "updated_at")

		authTrimmed := sortedSetKeys(trimmed)

		ep.ListKeys = keys
		// S1 invariant: GetKeys ≡ ListKeys until detail views exist (S3a
		// constraint 4). One slice, two names — the equality is structural.
		ep.GetKeys = append([]string(nil), keys...)
		ep.AuthTrimmed = authTrimmed
	}

	diags := DeriveRequests(cap, proj)
	sortEntities(proj)
	return proj, diags
}

func inputFor(cap *capir.Document, entity string) *capir.EntityInput {
	if cap.InputContract == nil {
		return nil
	}
	for i := range cap.InputContract.Entities {
		if cap.InputContract.Entities[i].Entity == entity {
			return &cap.InputContract.Entities[i]
		}
	}
	return nil
}

func fieldByName(in *capir.EntityInput, name string) *capir.InputField {
	for i := range in.Fields {
		if in.Fields[i].Name == name {
			return &in.Fields[i]
		}
	}
	return nil
}

func sortedSetKeys(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for name := range set {
		out = append(out, name)
	}
	sortStrings(out)
	return out
}

func sortStrings(in []string) {
	sort.Strings(in)
}

func sortEntities(proj *Projection) {
	sort.Slice(proj.Entities, func(i, j int) bool {
		return proj.Entities[i].Entity < proj.Entities[j].Entity
	})
}
