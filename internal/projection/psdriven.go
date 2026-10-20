package projection

import (
	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	presentation "github.com/Alan/SoftwareCompiler/internal/prespec"
)

// This file is the v2 PS-driven counterpart of DeriveV2: the same closed
// response key sets, derived from what the Presentation Spec's views were
// granted rather than from the capability input contract's field table.
//
// DeriveV2 stays the no-PS fallback (see its doc comment). It is NOT deprecated
// and NOT deprecated-by-this-file: an input with no presentation.yaml still
// derives its read contract from DeriveV2, and an endpoint no view consumes
// falls back to the very same baseline inside this file (see the
// no-consumer fallback below). The split is "PS present ⇒ narrow, PS absent ⇒
// baseline", not "old rule vs new rule".
//
// The derivation rules are sc-mini's `backendReadShapes` (internal/pass/
// wire_readshape.go), which states them as unions of what views declare:
//
//	ListKeys = every list view's granted consumption ∪ the lookup keys other
//	           entities' forms read off this catalogue's list endpoint ∪ every
//	           api declaration's granted consumption
//	GetKeys  = every EDIT form's granted consumption ∪ every api declaration's
//	           granted consumption
//
// The `EDIT` qualifier is sc-mini's own rule and it now holds here too: its
// `case capir.ViewForm:` skips every mode that is not `edit`, on the reading
// its comment states — "Edit mode is what makes a form a consumer of the entity
// read (prefill)". A create form writes; it does not prefill. The mode comes
// off the PS view (prespec.View.PrefillsEntity) rather than off the page the
// way sc-mini reads it (`modeByID`, built from fe.Pages) — same fact, and the
// PS is the earlier carrier here because pages derive from CapIR/Pattern and
// never from this spec.
//
// ⚠️ Absent mode means `edit`, not `create`, and that is a divergence from
// sc-mini's implicit rule (which reads a mode-less form as "not edit", a case
// its own PRES006 makes unreachable). It is a compatibility choice, and both
// PS fixtures in the tree declare mode-less forms: reading absent as `create`
// would drop them out of GetKeys and change artifacts no one re-declared. See
// prespec.EffectiveMode for the full reasoning and the cost it carries.
//
// The third kind (`api`) is a declared API surface with no page: the owner's
// ruling is that an API reserved for a third party is declared in the PS as a
// field grant only, and that such a declaration counts toward L2 rather than
// being retired for lack of a caller. Two properties of that ruling are worth
// stating because they are what keep it from becoming an audience concept:
//
//   - There is no audience/visibility marker anywhere on the declaration.
//     Internal-vs-external is deployment configuration, not an artifact fact;
//     an api surface serves whoever authenticates against it, through the same
//     AuthorizationFromCapIR bridge every other declaration uses.
//   - It grants into BOTH read contracts, so an entity whose only declaration
//     is an api one still gets a NARROW L2 rather than the no-consumer wide
//     baseline. "Declared ⇒ counts" would be false if one of the two sets fell
//     back to baseline while the declaration sat unread.
//
// Pages are unaffected: pages are derived from CapIR/Pattern, never from this
// spec, so an api declaration derives none and needs no page linkage.
//
// Two rules in sc-mini that this file does NOT reproduce, both because the
// carrier does not exist on our side — recorded here rather than left implicit,
// because a rule that is silently absent reads as a rule that was implemented
// and judged:
//
//   - sc-mini reads the lookup keys off declared view sources
//     (`ViewShape.Sources[].LookupKeys`). Our PS has no source declaration, so
//     the lookup contribution is derived from the reference fields a form view
//     actually consumes, resolved against the input contract's `target`. A form
//     that consumes no reference field contributes nothing.
//
// The form-mode rule is NOT in that list any more: it is implemented above
// (GetKeys counts edit forms only), sourced from the PS view's own `mode`
// rather than from a page's.

// DeriveV2FromPS derives the v2 Data Projection's L2 read contracts from the
// Presentation Spec's view consumption sets, plus the L3 request surfaces.
//
// auth and the per-field authorization crop are the same bridge and the same
// judgment DeriveV2 uses (AuthorizationFromCapIR / CroppedSet): the trim
// decision must not depend on which derivation produced the key set, or a field
// would be cropped on one path and carried on the other.
func DeriveV2FromPS(cap *capir.Document, ps *presentation.Spec) (*Projection, []diagnostic.Diagnostic) {
	if cap == nil {
		return nil, nil
	}
	auth := AuthorizationFromCapIR(cap.Entities)
	proj := NewProjection(auth)
	// A nil spec is the no-PS input. Every endpoint falls back to the baseline
	// below, so the derivation still runs — but there is no view to read, and
	// reading through a nil spec would panic instead of falling back.
	if ps == nil {
		ps = &presentation.Spec{}
	}

	// The fallback key set per entity is DeriveV2's own answer, not a second
	// derivation of the baseline: an endpoint no view consumes must keep
	// exactly the shape the no-PS path gives it, and two derivations of "the
	// baseline" would be two things to drift.
	base, _ := DeriveV2(cap)
	baseKeys := map[string][]string{}
	if base != nil {
		for i := range base.Entities {
			baseKeys[base.Entities[i].Entity] = base.Entities[i].ListKeys
		}
	}

	// Pass 1: per-entity, which views consume it and which keys they grant.
	type consumption struct {
		list []string
		get  []string
	}
	granted := map[string]*consumption{}
	for _, v := range ps.Views {
		ec := capEntity(cap, v.Entity)
		if ec == nil || !ec.EmitSchema {
			continue
		}
		in := inputFor(cap, v.Entity)
		if in == nil {
			continue
		}
		trimmed := trimmedSet(proj, ec, in)
		keys := responseKeyNames(in, trimmed)
		c := granted[v.Entity]
		if c == nil {
			c = &consumption{}
			granted[v.Entity] = c
		}
		for _, name := range viewConsumptionSet(v) {
			// A view consuming a field authorization refused, or one the
			// visibility tiers silenced, contributes nothing. The refusal is
			// reported by Derive (PRES-PROJ-001); the key set must not carry a
			// name no response has.
			if trimmed[name] {
				continue
			}
			exp, ok := keys[name]
			if !ok {
				// A column over a field the input contract does not declare is
				// not added. Inventing a key here is exactly the phantom-key
				// failure this derivation exists to prevent.
				continue
			}
			switch v.Kind {
			case "list":
				c.list = appendUnique(c.list, exp...)
			case "form":
				// sc-mini's mode rule, at the same place it sits there
				// (wire_readshape.go's `case capir.ViewForm:` skips every mode
				// that is not edit). The reading is the one its comment states:
				// "Edit mode is what makes a form a consumer of the entity read
				// (prefill)". A create form's fields are write-side inputs — it
				// POSTs them — so granting them into GetKeys would widen the
				// read contract with keys no read path ever asks for.
				//
				// The check is on the VIEW, not the field: a create form
				// contributes nothing here, so the entity read stays whatever the
				// remaining declarations and the no-consumer fallback below make
				// it. Absent mode means edit (prespec.EffectiveMode), which is
				// what keeps every pre-existing PS declaration unchanged.
				if !v.PrefillsEntity() {
					continue
				}
				c.get = appendUnique(c.get, exp...)
			case "api":
				// An API-only declaration grants into BOTH read contracts, and the
				// reason is the no-consumer fallback below, not a claim that it is
				// two declarations. There is no page to say which endpoint this
				// surface is, so the only honest reading of "this API returns these
				// fields" is that the entity's read shape is those fields. Putting
				// it in one set only would leave the other falling back to the wide
				// baseline — and a declared surface that silently widens is exactly
				// what the owner's ruling rules out ("an API-only declaration's L2
				// is still narrow; not a wide-baseline fallback").
				//
				// The grant is still a UNION: an entity with both a form view and an
				// api declaration keeps both sets' fields, so this can only add to
				// what a page already asked for, never remove any.
				c.list = appendUnique(c.list, exp...)
				c.get = appendUnique(c.get, exp...)
			}
		}
	}

	// Pass 2: the cross-entity lookup contribution. A form view of another
	// entity that consumes a reference field reads this catalogue's list
	// endpoint; the keys it reads are the catalogue's identity and display
	// facts, and they join this entity's ListKeys — or the select control reads
	// a key the response no longer carries.
	//
	// ⚠️ This pass is deliberately NOT mode-gated. A `mode: create` form still
	// renders its reference select controls, and a select control reads the
	// catalogue's list endpoint whether the form creates or edits — so gating
	// this on PrefillsEntity would drop lookup keys a live create screen
	// needs. It matches sc-mini, where `wireLookupSources(p)` is called for
	// every `capir.ViewForm` (internal/pass/wire.go, outside the mode test)
	// and the cross-entity branch of backendReadShapes reads every view's
	// `Sources` with no mode condition. Only the entity read itself
	// (GetKeys) is mode-gated; the lookup is not.
	for _, v := range ps.Views {
		if v.Kind != "form" {
			continue
		}
		in := inputFor(cap, v.Entity)
		if in == nil {
			continue
		}
		for _, name := range viewConsumptionSet(v) {
			f := fieldByName(in, name)
			if f == nil || f.Type != "reference" || f.Reference == nil || f.Reference.Target == "" {
				continue
			}
			target := capEntity(cap, f.Reference.Target)
			if target == nil || !target.EmitSchema {
				continue
			}
			tin := inputFor(cap, f.Reference.Target)
			if tin == nil {
				continue
			}
			c := granted[f.Reference.Target]
			if c == nil {
				c = &consumption{}
				granted[f.Reference.Target] = c
			}
			tTrimmed := trimmedSet(proj, target, tin)
			tKeys := responseKeyNames(tin, tTrimmed)
			for _, k := range lookupKeyNames(target) {
				if tTrimmed[k] {
					continue
				}
				if exp, ok := tKeys[k]; ok {
					c.list = appendUnique(c.list, exp...)
				}
			}
		}
	}

	for i := range cap.Entities {
		ec := &cap.Entities[i]
		if !ec.EmitSchema {
			continue
		}
		in := inputFor(cap, ec.Entity)
		if in == nil {
			continue
		}
		trimmed := trimmedSet(proj, ec, in)
		ep := proj.ensureEntity(ec.Entity)
		ep.FieldAuthorizations = runtimeAuthorizations(proj.authorization, ec.Entity)
		ep.AuthTrimmed = authTrimmedForEntity(trimmed, ep.FieldAuthorizations)

		c := granted[ec.Entity]
		if c != nil && len(c.list) > 0 {
			ep.ListKeys = withSystemCarry(c.list)
		} else {
			ep.ListKeys = append([]string(nil), baseKeys[ec.Entity]...)
		}
		if c != nil && len(c.get) > 0 {
			ep.GetKeys = withSystemCarry(c.get)
		} else {
			// No form view consumes this entity. The entity read keeps the
			// baseline shape: an API surface that outlives its screens keeps
			// its shape instead of collapsing.
			ep.GetKeys = append([]string(nil), baseKeys[ec.Entity]...)
		}
	}

	diags := DeriveRequests(cap, proj)
	diags = append(diags, reportingL1Diags(cap, proj)...)
	sortEntities(proj)
	sortDiagnostics(diags)
	return proj, diags
}

// withSystemCarry frames a view-derived key set with the keys every read
// carries regardless of what the views declare: the row's address and the two
// audit timestamps. They are system-carry, not view consumption — a screen
// that names no timestamp still receives one — so they are added here rather
// than derived from any view.
//
// This mirrors sc-mini's addSystemCarryKeys. The DP-side key vocabulary has no
// `<fk>_label` joined column (sc-mini's display columns are a backend SQL
// artifact; ours are the display FIELD itself, already in the key set), so
// `id` is the only non-timestamp carry here.
func withSystemCarry(keys []string) []string {
	out := make([]string, 0, len(keys)+3)
	out = append(out, "id")
	out = append(out, keys...)
	for _, k := range []string{"created_at", "updated_at"} {
		out = appendUnique(out, k)
	}
	return out
}

// lookupKeyNames returns the keys a reference select control reads off a
// catalogue's list endpoint: the row's identity, its display column, and its
// sentinel flag. These are the same three facts DeriveV2 adds for a catalog
// role (baseline.go), read here as a consumption rather than as a structural
// fact — the difference being that this file adds them because some form
// actually reads them, not because the entity happens to be a catalogue.
func lookupKeyNames(ec *capir.EntityCapabilities) []string {
	var out []string
	out = append(out, "id")
	if ec.DisplayField != "" {
		out = append(out, ec.DisplayField)
	}
	if ec.SentinelField != "" {
		out = append(out, ec.SentinelField)
	}
	return out
}

// trimmedSet returns the field names that may never enter a read key set for
// one entity: the D2-narrowed authorization crop plus the visibility tiers.
//
// It is the same set DeriveV2 records as AuthTrimmed, computed by the same two
// judgments, so the trim record on this path and on the baseline path cannot
// disagree — a disagreement would make `lower.readShape` reject the DP.
func trimmedSet(proj *Projection, ec *capir.EntityCapabilities, in *capir.EntityInput) map[string]bool {
	trimmed := map[string]bool{}
	for name := range proj.CroppedSet(ec.Entity) {
		trimmed[name] = true
	}
	for i := range in.Fields {
		f := &in.Fields[i]
		if f.WriteOnly || f.Sensitive {
			trimmed[f.Name] = true
		}
	}
	return trimmed
}

// responseKeyNames maps each field name of one entity to the wire key names it
// produces. A composite payload shape flattens: an address expands to its
// subfield keys, money and quantity carry their satellite constant key. The
// names mirror the lowering's responseKeys (internal/lower/composite.go), so a
// DP key and a lowered read key are one vocabulary and the two halves cannot
// disagree about what a field is called on the wire.
//
// A trimmed field maps to nothing: the trim precedes every key, so a suppressed
// field cannot re-enter through the expansion.
func responseKeyNames(in *capir.EntityInput, trimmed map[string]bool) map[string][]string {
	out := map[string][]string{}
	for i := range in.Fields {
		f := &in.Fields[i]
		if trimmed[f.Name] {
			continue
		}
		if f.Type == "address" {
			for _, sub := range f.SubFields {
				out[f.Name] = append(out[f.Name], f.Name+"_"+sub.Name)
			}
			continue
		}
		out[f.Name] = append(out[f.Name], f.Name)
		switch f.Type {
		case "money":
			out[f.Name] = append(out[f.Name], f.Name+"_currency")
		case "quantity":
			out[f.Name] = append(out[f.Name], f.Name+"_unit")
		}
	}
	return out
}

func appendUnique(dst []string, keys ...string) []string {
	for _, k := range keys {
		if k == "" {
			continue
		}
		seen := false
		for _, d := range dst {
			if d == k {
				seen = true
				break
			}
		}
		if !seen {
			dst = append(dst, k)
		}
	}
	return dst
}

func capEntity(cap *capir.Document, name string) *capir.EntityCapabilities {
	for i := range cap.Entities {
		if cap.Entities[i].Entity == name {
			return &cap.Entities[i]
		}
	}
	return nil
}
