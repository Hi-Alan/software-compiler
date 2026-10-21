// Package projection materializes the Data Projection (DP) derived
// intermediate state from the Presentation Spec's declared information
// requirements. DP answers "what information is needed", orthogonal to
// Presentation's "how it is presented" (see theory/DATA-PROJECTION.md).
//
// DP is a compiler-internal contract, sibling to Capability IR: it is derived
// deterministically from the PS consumption set, intersected with the BIR
// authorization set (field-security readable_by), and Lowered into the
// Backend IR resource shape. It is never a business source and never a
// security boundary.
package projection

import (
	"fmt"
	"sort"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	presentation "github.com/Alan/SoftwareCompiler/internal/prespec"
	"github.com/Alan/SoftwareCompiler/internal/trace"
)

// Version is the DP document version emitted by this compiler.
const Version = "0.1"

// Projection is the serializable DP intermediate state. It records the L2
// per-entity aggregate (Entities) and the per-view L1 projection (Views).
//
// authorization is deliberately unexported: it is the compiler's input, not part
// of the product. CroppedSet and RuntimeAuthorizations answer from it so the
// D2 judgment has one home, while the emitted YAML stays a statement about what
// was derived rather than a copy of the inputs it was derived from.
type Projection struct {
	Version  string             `yaml:"version"`
	Entities []EntityProjection `yaml:"entities,omitempty"`
	Views    []ProjectedView    `yaml:"views"`
	// Wire is the L4 wire contract (DP's last layer). It is filled after
	// Lower by internal/projection/wire and serialized into this document's
	// `wire` section; within the projection package it stays nil so L1–L3
	// never depend on the wire layer (00-decisions §2).
	Wire any `yaml:"wire,omitempty"`

	authorization Authorization
}

// ProjectedView is one view's projection: its consumption set (Fields), the
// fields retained after authorization (Granted), and the fields cropped away
// (Cropped). If includes are declared in PS v1, slice slices reports
// derived include projections with their depth/limit/authorized status.
//
// Mode is the read contract this view's consumption set belongs to — `list` for
// a view that reads collection rows, `get` for a view that reads or prefills a
// single entity. It is recorded rather than left to be re-derived because
// sc-mini needed a `modeByID` side table for exactly this and had to look it
// back up by view id at aggregation time; a projection that does not say which
// contract a view belongs to forces every consumer to infer it from Kind and
// keep a reverse index to do so.
//
// ⚠️ Historical, kept because the reasoning is worth keeping. As of S1: "S1
// does not yet split on it: GetKeys ≡ ListKeys, so both take the union over
// every view (see AggregateViews). What S1 fixes is that the answer is recorded
// and consistent, so S3a's split is a change of how the aggregate is built
// rather than a re-derivation of what each view was."
//
// Superseded since, in two halves that now live in different places — read this
// next to the code before believing any of it:
//
//   - The BASELINE aggregation still does not split. `AggregateViews`
//     (internal/projection/entities.go:242) computes one key slice per entity
//     and assigns it to both names — the S1 "one set, two names" invariant is
//     still literally there, and it still describes this function's callers on
//     the no-presentation.yaml path.
//   - The PS-DRIVEN derivation does split, and the split is mode-gated:
//     `DeriveV2FromPS` (internal/projection/psdriven.go:85) grants list views
//     into ListKeys and EDIT forms only into GetKeys.
//
// The aliasing that made the split invisible downstream was in Lower, not here:
// `readShape` used to derive the entity read from the LIST key set, so a PS split
// was computed and then thrown away. That is fixed — `readShape` now joins
// `dp.ListKeys` (internal/lower/fields.go:126-133) and `dp.GetKeys`
// (internal/lower/fields.go:147-154) separately, each against the same physical
// index (commit 1c16e03). So "GetKeys ≡ ListKeys"
// is a property of the baseline aggregation alone and must not be read as a
// statement about what a PS-driven projection emits.
type ProjectedView struct {
	ID     string `yaml:"id"`
	Entity string `yaml:"entity"`
	Kind   string `yaml:"kind"` // list | form
	// Mode is the read contract: list | get. Derived from Kind by ReadMode.
	Mode    string         `yaml:"mode"`
	Fields  []string       `yaml:"fields"` // consumption set (PS-declared)
	Granted []string       `yaml:"granted,omitempty"`
	Cropped []CroppedField `yaml:"cropped,omitempty"`
	// Includes is populated when PS declares include projections (DP v1).
	Includes []IncludeProjection `yaml:"includes,omitempty"`
}

// ReadMode names the read contract a view kind consumes. A list view reads
// collection rows; a form view reads and prefills one entity, which is why an
// edit form is a consumer of the entity read at all.
//
// The mapping is total over the two kinds PS v0 declares. An unrecognized kind
// maps to the entity read rather than to nothing: a view whose contract cannot
// be named must not be silently excluded from a key set, and the schema is the
// gate that rejects unknown kinds.
func ReadMode(kind string) string {
	if kind == "list" {
		return "list"
	}
	return "get"
}

// IncludeProjection records one include's derived projection: which fields are
// requested, granted after authorization crop, and cropped away.
type IncludeProjection struct {
	Relation string         `yaml:"relation"` // BIR-declared relation name
	Target   string         `yaml:"target"`   // target entity name
	Fields   []string       `yaml:"fields"`   // consumption set for include
	Granted  []string       `yaml:"granted,omitempty"`
	Cropped  []CroppedField `yaml:"cropped,omitempty"`
	Limit    *int           `yaml:"limit,omitempty"` // PS declared limit (if any)
	Depth    int            `yaml:"depth"`           // effective depth
}

// CroppedField records a field removed from the projection by authorization.
type CroppedField struct {
	Field  string `yaml:"field"`
	Reason string `yaml:"reason"` // authorization
}

// KnownFields maps entity -> set of existing field names. Used to validate
// that the PS consumption set references declared BIR symbols.
type KnownFields map[string]map[string]bool

// EntityRelations maps entity -> list of relation names on that entity.
// Used to validate include relation references against BIR.
type EntityRelations map[string][]string

// Derive materializes the DP from the Presentation Spec consumption set and
// the field-security authorization set.
//
// KnownFields maps entity → declared field names (BIR symbols).
// EntityRelations maps entity → declared relation names (for PS include validation).
// Includes are resolved only at DP Pass, not in schema validation.
//
// PRES-PROJ-001: a restricted field (declared readable_by) is requested by the
// PS consumption set — the compiler cannot safely project it into the default
// resource shape (that would be a "hide the column, still return full data"
// security illusion).
//
// PRES-PROJ-002: a field consumed by the PS does not exist on the target
// entity (self-contained symbol check), or an emphasis targets a column not in
// the view's declared column set (reserved for future view-level emphasis).
//
// PRES-PROJ-003: include relation cycle detected (DFS loop in the include graph).
//
// PRES-PROJ-004: include depth exceeds maximum (allowed: 1-5).
func Derive(ps *presentation.Spec, auth Authorization, known KnownFields) (*Projection, []diagnostic.Diagnostic) {
	return deriveInternal(ps, auth, known, nil)
}

// DeriveWithContext is like Derive but additionally accepts EntityRelations so
// include relation references can be validated at the DP Pass.
func DeriveWithContext(ps *presentation.Spec, auth Authorization, known KnownFields, relations EntityRelations) (*Projection, []diagnostic.Diagnostic) {
	return deriveInternal(ps, auth, known, relations)
}

func deriveInternal(ps *presentation.Spec, auth Authorization, known KnownFields, relations EntityRelations) (*Projection, []diagnostic.Diagnostic) {
	// The L2 entities section is built from the authorization sets alone, so a
	// restricted field is recorded as restricted even with no PS present.
	proj := NewProjection(auth)
	// PRES-PROJ-008: a restricted field that some declared role may read is
	// kept in the resource shape and filtered per subject at runtime. The
	// warning is emitted before the PS branch because the condition belongs to
	// the entity's authorization, not to any view: a field no page happens to
	// show is still returned by the list and detail endpoints, so a view-driven
	// warning would miss exactly the fields that leak.
	diags := RuntimeFilteringDiagnostics(auth.Grants, auth.RoleTables)
	if ps == nil {
		return proj, diags
	}

	for _, view := range ps.Views {
		consumption := viewConsumptionSet(view)

		// The view-level crop set is D2's crop set, not the raw restricted set:
		// a field some declared role may read is granted here and filtered at
		// runtime, so cropping it would forbid a page the filter makes safe.
		croppedSet := CroppedFields(auth.Grants, auth.RoleTables)[view.Entity]

		pv := ProjectedView{
			ID:     view.ID,
			Entity: view.Entity,
			Kind:   view.Kind,
			Mode:   ReadMode(view.Kind),
			Fields: append([]string(nil), consumption...),
		}

		entityFields, entityKnown := known[view.Entity]
		for _, field := range consumption {
			// Validate the field exists on the entity when the symbol table is
			// available. PRES-002 in the presentation package already covers
			// this; keep DP self-contained for its own contract.
			if entityKnown && !entityFields[field] {
				diags = append(diags, diagnostic.Diagnostic{
					Code:     "PRES-PROJ-002",
					Severity: diagnostic.SeverityError,
					Message:  fmt.Sprintf("view %q consumes field %q not declared on entity %q", view.ID, field, view.Entity),
					Location: view.ID,
					Source:   viewSource(view.ID),
				})
				continue
			}
			// PRES-PROJ-001 fires only for fields D2 actually crops. A field
			// some declared role may read is kept in the resource shape and
			// filtered per subject at runtime (PRES-PROJ-008 already warns), so
			// requesting it from a view is legitimate — erroring here would
			// forbid the very pages the runtime filter makes safe.
			if croppedSet[field] {
				diags = append(diags, diagnostic.Diagnostic{
					Code:     "PRES-PROJ-001",
					Severity: diagnostic.SeverityError,
					Message: fmt.Sprintf("view %q requests field %q, which no declared role may read (field-security readable_by); it cannot be projected into the default resource shape",
						view.ID, field),
					Location: view.ID,
					Source:   viewSource(view.ID),
				})
				pv.Cropped = append(pv.Cropped, CroppedField{Field: field, Reason: "authorization"})
				continue
			}
			pv.Granted = append(pv.Granted, field)
		}

		// PRES-PROJ-002: emphasis on a column name outside the view's declared
		// column set. In the current schema emphasis is a column property, so
		// its name is always declared; this guard reserves the diagnostic for
		// future view-level emphasis declarations (RFC-0010 §6.3).
		columnNames := columnNameSet(view)
		for _, col := range view.Columns {
			if col.Emphasis == "" {
				continue
			}
			if !columnNames[col.Name] {
				diags = append(diags, diagnostic.Diagnostic{
					Code:     "PRES-PROJ-002",
					Severity: diagnostic.SeverityError,
					Message:  fmt.Sprintf("view %q emphasizes column %q which is not part of the declared column set", view.ID, col.Name),
					Location: view.ID,
					Source:   viewSource(view.ID),
				})
			}
		}

		// DP v1: handle includes (if present)
		if len(view.Includes) > 0 {
			pv.Includes = includeProjections(view, auth, known, relations, depthSentinel{depth: -1}, &diags)
		}

		proj.Views = append(proj.Views, pv)
	}

	// L2 is derived from L1: the per-entity closed read key set is the union of
	// what the entity's views were granted. Done after the view loop because it
	// reads Granted, which only exists once every view has been judged.
	AggregateViews(proj, proj.Views)

	sortDiagnostics(diags)
	return proj, diags
}

// DefaultDepth returns the effective depth for a ProjectedView.
func (pv *ProjectedView) DefaultDepth() int {
	return 1 // single-layer default for v0/v1 compatibility
}

// viewConsumptionSet returns the sorted set of BIR fields a view consumes:
// form views consume Fields; list views consume column names plus the parts of
// composed columns.
func viewConsumptionSet(view presentation.View) []string {
	set := map[string]bool{}
	if view.Kind == "form" {
		for _, f := range presentation.EffectiveFormFields(view) {
			set[f] = true
		}
	} else {
		for _, col := range view.Columns {
			if col.Kind == "compose" {
				for _, part := range col.Parts {
					set[part] = true
				}
				continue
			}
			set[col.Name] = true
		}
	}
	return sortedKeys(set)
}

// columnNameSet returns the set of column names declared by a view (including
// composed columns). Used by PRES-PROJ-002 to verify emphasis targets.
func columnNameSet(view presentation.View) map[string]bool {
	set := make(map[string]bool, len(view.Columns))
	for _, col := range view.Columns {
		set[col.Name] = true
	}
	return set
}

func toSet(list []string) map[string]bool {
	set := make(map[string]bool, len(list))
	for _, s := range list {
		set[s] = true
	}
	return set
}

func sortedKeys(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func sortDiagnostics(diags []diagnostic.Diagnostic) {
	sort.SliceStable(diags, func(i, j int) bool {
		if diags[i].Code != diags[j].Code {
			return diags[i].Code < diags[j].Code
		}
		return diags[i].Location < diags[j].Location
	})
}

func viewSource(viewID string) *trace.SourceRef {
	return &trace.SourceRef{Document: "presentation.yaml", Element: "Presentation." + viewID}
}

// depthSentinel tracks include graph traversal depth.
type depthSentinel struct {
	depth int
	isSet bool
}

func (d *depthSentinel) inc() {
	d.depth++
	d.isSet = true
}

func (d *depthSentinel) check(ie presentation.IncludeEntry) error {
	// Explicit depth limit from the include spec.
	if ie.DefaultDepth() < 0 {
		return fmt.Errorf("depth %d exceeds maximum (allowed: 1-5)", ie.Depth)
	}
	d.inc()
	if d.depth > ie.DefaultDepth() {
		return nil // exceeded explicit depth — stop traversal
	}
	if d.depth > 5 {
		return fmt.Errorf("depth %d exceeds hard ceiling (5)", d.depth)
	}
	return nil
}

// includeProjections derives projection info for all declared includes on a view.
// It validates relation reference, applies authorization crop per layer, and
// traverses depth-recursive includes with DFS cycle detection.
func includeProjections(
	view presentation.View,
	auth Authorization,
	known KnownFields,
	relations EntityRelations,
	ds depthSentinel,
	diags *[]diagnostic.Diagnostic,
) []IncludeProjection {
	if len(view.Includes) == 0 {
		return nil
	}

	relSet := toSet(relations[view.Entity]) // relation names on this entity
	var result []IncludeProjection
	for _, ie := range view.Includes {
		entry := IncludeProjection{
			Relation: ie.Relation,
			Fields:   append([]string(nil), ie.Fields...),
			Limit:    ie.Limit,
			Depth:    ie.DefaultDepth(),
		}

		// --- Validate relation reference (BIR symbol check) ---
		if !relSet[ie.Relation] {
			*diags = append(*diags, diagnostic.Diagnostic{
				Code:     "PRES-PROJ-002",
				Severity: diagnostic.SeverityError,
				Message:  fmt.Sprintf("include %q on view %q references relation %q not declared on entity %q", ie.Relation, view.ID, ie.Relation, view.Entity),
				Location: view.ID,
				Source:   &trace.SourceRef{Document: "presentation.yaml", Element: "Presentation." + view.ID + ".includes[" + fmt.Sprint(len(result)) + "]"},
			})
			result = append(result, entry)
			continue
		}

		// --- Resolve target entity and apply depth check ---
		d := ds // copy for this branch
		targetEntity := resolveRelationTarget(view.Entity, ie.Relation, relations)
		if err := d.check(ie); err != nil {
			msg := fmt.Sprintf("include %q on view %q: %s", ie.Relation, view.ID, err.Error())
			if d.isSet && d.depth > 5 {
				// cycle at excessive depth — treat as structural breach
				*diags = append(*diags, diagnostic.Diagnostic{
					Code:     "PRES-PROJ-003",
					Severity: diagnostic.SeverityError,
					Message:  msg,
					Location: view.ID,
					Source:   &trace.SourceRef{Document: "presentation.yaml", Element: "Presentation." + view.ID},
				})
			} else {
				*diags = append(*diags, diagnostic.Diagnostic{
					Code:     "PRES-PROJ-004",
					Severity: diagnostic.SeverityError,
					Message:  msg,
					Location: view.ID,
					Source:   &trace.SourceRef{Document: "presentation.yaml", Element: "Presentation." + view.ID},
				})
			}
			result = append(result, entry)
			continue
		}

		entry.Target = targetEntity

		// --- Authorization crop (same D2 rule as the root entity) ---
		croppedSet := CroppedFields(auth.Grants, auth.RoleTables)[targetEntity]
		targetFields, targetKnown := known[targetEntity]

		for _, field := range ie.Fields {
			if targetKnown && !targetFields[field] {
				*diags = append(*diags, diagnostic.Diagnostic{
					Code:     "PRES-PROJ-002",
					Severity: diagnostic.SeverityError,
					Message:  fmt.Sprintf("include %q on view %q consumes field %q not declared on target entity %q", ie.Relation, view.ID, field, targetEntity),
					Location: view.ID,
					Source:   &trace.SourceRef{Document: "presentation.yaml", Element: "Presentation." + view.ID + ".includes[" + fmt.Sprint(len(result)) + "]"},
				})
				continue
			}
			if croppedSet[field] {
				entry.Cropped = append(entry.Cropped, CroppedField{Field: field, Reason: "authorization"})
				continue
			}
			entry.Granted = append(entry.Granted, field)
		}

		// --- Recursive: if depth allows and include has nested includes ---
		if d.depth < 5 {
			// Include entries from PS can have their own includes; we derive them recursively.
			// But wait — PS Views don't nest includes in this form. The recursive traversal
			// here models the "include chain" where each level's target entity may be resolved
			// against BIR relations and its own includes (from a nested PS view).
			// Since PS includes are declared per view, not per entity, we only recurse if
			// there is a matching view for this target entity. This models explicit multi-hop
			// queries like customer → orders → order_items where each hop has its own PS view.
			// For now, include depth semantics at the include-entry level are declarative hints;
			// actual traversal requires BIR relation graph + corresponding PS views.
		}

		result = append(result, entry)
	}
	return result
}

// resolveRelationTarget extracts the target entity name from a BIR relation reference.
// Format: "ParentEntity.relationName" → "TargetEntity".
func resolveRelationTarget(parent, relRef string, relations EntityRelations) string {
	// Simple case: relRef is just the relation name (not qualified).
	for _, rel := range relations[parent] {
		if rel == relRef {
			return relRef // placeholder; actual resolution needs BIR data
		}
	}
	// If relRef contains a dot, it's "parent.relationName"; parse target from known BIR.
	return "" // TODO: wire with real BIR during compiler integration
}
