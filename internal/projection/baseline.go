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
		// A catalog's list row carries its structural keys beyond the form/managed
		// baseline: the display column and the sentinel flag are what reference
		// controls read (the v1 lookup key set — id, display, is_sentinel). A
		// sentinel flag is an unmanaged boolean the second pass would skip, so it
		// joins the baseline explicitly; a display field already in the key set
		// is a no-op.
		if ec.CatalogRole != "" {
			for _, name := range []string{ec.DisplayField, ec.SentinelField} {
				if name == "" || added[name] || trimmed[name] {
					continue
				}
				if f := fieldByName(in, name); f != nil {
					added[name] = true
					appendFieldKeys(f)
				}
			}
		}
		// The CapIR pages are the v2 stand-in for the PS consumption set (no PS
		// on this path yet): a list page's declared columns are read consumption,
		// so they aggregate into the L2 baseline — the same direction the
		// PS-driven path aggregates view fields in. A column over a trimmed field
		// stays out (the trim precedes every key); a column over an undeclared
		// field is not silently added.
		for _, page := range ec.Pages {
			if page.Kind != "list" {
				continue
			}
			for _, name := range page.ListColumns {
				if added[name] || trimmed[name] {
					continue
				}
				if f := fieldByName(in, name); f != nil {
					added[name] = true
					appendFieldKeys(f)
				}
			}
		}
		add("created_at", "updated_at")

		ep.ListKeys = keys
		// S1 invariant: GetKeys ≡ ListKeys until detail views exist (S3a
		// constraint 4). One slice, two names — the equality is structural.
		ep.GetKeys = append([]string(nil), keys...)
		// The restricted fields D2 keeps under runtime filtering are part of
		// the L2 aggregate: they stay in the key sets and carry the role
		// lists the runtime SRA filter needs (PRES-PROJ-008's compile-time
		// half). Field-level here — the physical satellite-key expansion is
		// the lowering's job, and the wire contract carries the same
		// field-level record.
		ep.FieldAuthorizations = runtimeAuthorizations(proj.authorization, ec.Entity)
		ep.AuthTrimmed = authTrimmedForEntity(trimmed, ep.FieldAuthorizations)
	}

	diags := DeriveRequests(cap, proj)
	// L1 authorization prune of the reporting face (S4-B, RFC-0018 §10): a
	// metric whose consumed fields the authorization pruned is an error, not
	// a degradation. Runs after the baseline so the trim record is complete.
	diags = append(diags, reportingL1Diags(cap, proj)...)
	sortEntities(proj)
	return proj, diags
}

// runtimeAuthorizations collects one entity's restricted fields that D2 keeps
// in the read shapes under runtime filtering, with the role lists the runtime
// filter judges against. Sorted by field for determinism.
func runtimeAuthorizations(auth Authorization, entity string) []FieldAuthorization {
	fields := auth.Grants[entity]
	if len(fields) == 0 {
		return nil
	}
	known := auth.RoleTables[entity]
	names := make([]string, 0, len(fields))
	for name := range fields {
		names = append(names, name)
	}
	sort.Strings(names)
	var out []FieldAuthorization
	for _, name := range names {
		fa := fields[name]
		fa.Field = name
		verdict := JudgeRoleIntersection(fa, known)
		if !verdict.Reachable {
			continue
		}
		out = append(out, FieldAuthorization{Field: name, ReadableBy: verdict.Matching})
	}
	return out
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

// authTrimmedForEntity implements spec/09 §4.5: fields that never enter read
// keys (crop + visibility tiers) union fields kept under runtime filtering.
func authTrimmedForEntity(trimmed map[string]bool, runtime []FieldAuthorization) []string {
	if len(trimmed) == 0 && len(runtime) == 0 {
		return nil
	}
	set := make(map[string]bool, len(trimmed)+len(runtime))
	for name := range trimmed {
		set[name] = true
	}
	for _, fa := range runtime {
		set[fa.Field] = true
	}
	return sortedSetKeys(set)
}

func sortStrings(in []string) {
	sort.Strings(in)
}

func sortEntities(proj *Projection) {
	sort.Slice(proj.Entities, func(i, j int) bool {
		return proj.Entities[i].Entity < proj.Entities[j].Entity
	})
}
