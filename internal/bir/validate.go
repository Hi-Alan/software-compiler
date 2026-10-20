package bir

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/expression"
	"github.com/Alan/SoftwareCompiler/internal/trace"
)

var allowedFieldTypes = map[string]bool{
	"string":    true,
	"enum":      true,
	"reference": true,
	"integer":   true,
	"boolean":   true,
	"principal": true,
	// BIR 0.3 field type system (RFC-0015):
	"decimal":  true,
	"money":    true,
	"quantity": true,
	"address":  true,
	// BIR 0.5 temporal types (RFC-0023): `date` is a pure date (no time
	// component), `datetime` is date + time. Both are version-gated to 0.5
	// in validateFieldTypeParams (the non-composite early return there would
	// otherwise let them through ungated).
	"date":     true,
	"datetime": true,
	// BIR 0.6 (RFC-0007 §7.0 / §11.5): `localized_string` is a Kernel field
	// type. It is non-composite and takes the `locales` / `fallback` params
	// validated by validateLocalizedField. It names no storage shape.
	"localized_string": true,
}

var allowedRelationTypes = map[string]bool{
	"collection": true,
}

// The edge-attribute closed sets (spec/02-kernel.md §2.5). `strength` and
// `on_delete` ride on two carriers — Relation and reference Field (EdgeCarrier,
// §2.5.1) — so membership is judged once, in validateEdgeVocabulary, for both.
var (
	allowedStrengths = map[string]bool{"lookup": true, "master_detail": true}
	allowedOnDelete  = map[string]bool{"restrict": true, "set_null": true, "cascade": true, "reparent": true}
)

// reservedSystemFieldNames are the columns the lowering injects into every
// entity (internal/lower/fields.go). An author field with one of these names
// would collide with the injected column, so it is rejected as KERN-002
// (spec/02-kernel.md §3.1). deleted_at is not listed: it is injected only for
// soft-delete entities and is not an unconditional system column.
var reservedSystemFieldNames = map[string]bool{
	"id":         true,
	"created_at": true,
	"updated_at": true,
}

var (
	entityNamePattern = regexp.MustCompile(`^[A-Z][A-Za-z0-9]*$`)
	memberNamePattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
)

// supportedVersions is the authoritative set of Business IR versions the
// runtime admits. schema_consistency_test.go asserts the schema's version enum
// stays a subset of this set, so adding a version here requires adding it to
// schemas/business.ir.schema.yaml in the same change.
var supportedVersions = map[string]bool{
	"0.1": true,
	"0.2": true,
	"0.3": true,
	"0.4": true,
	// 0.5 (RFC-0023) adds the `date` / `datetime` field types. It is an
	// additive MINOR (spec/08 §2.1): every 0.4 declaration stays legal.
	"0.5": true,
	// 0.6 (RFC-0007) adds the top-level `locales:` section (the application
	// language list, §11.3). Additive MINOR: every 0.5 declaration stays
	// legal. 0.5 is taken by RFC-0023's temporal types — this one is 0.6.
	"0.6": true,
}

// Validate checks Business IR structural and whitelist constraints.
func Validate(doc *Document) error {
	diagnostics := ValidateDiagnostics(doc)
	if diagnostic.HasErrors(diagnostics) {
		return &diagnostic.Error{Diagnostics: diagnostics}
	}
	return nil
}

// ValidateDiagnostics checks versioned Business IR well-formedness in source order.
func ValidateDiagnostics(doc *Document) []diagnostic.Diagnostic {
	var diagnostics []diagnostic.Diagnostic
	// cur is the Business IR element currently being validated. Diagnostics
	// emitted while it is set are stamped with a SourceRef so each diagnostic
	// can be traced back to the model element that triggered it (the
	// "model -> diagnostic" leg of IR traceability). It is never reassigned;
	// its fields are overwritten as iteration descends into entities, then
	// fields, then relations.
	cur := &trace.SourceRef{}
	add := func(code string, severity diagnostic.Severity, location, message string) {
		var src *trace.SourceRef
		if cur.Element != "" {
			c := *cur
			src = &c
		} else {
			src = trace.DocumentElement("business.ir.yaml")
		}
		diagnostics = append(diagnostics, diagnostic.Diagnostic{
			Code: code, Severity: severity, Location: location, Message: message, Source: src,
		})
	}

	if doc == nil {
		add("KERN-007", diagnostic.SeverityError, "$", "document is required")
		return diagnostics
	}
	if doc.Version == "" {
		add("KERN-007", diagnostic.SeverityError, "version", "version is required")
	} else if !supportedVersions[doc.Version] {
		add("PROC-001", diagnostic.SeverityError, "version",
			fmt.Sprintf("unsupported Business IR version %q (supported: 0.1, 0.2, 0.3, 0.4, 0.5, 0.6)", doc.Version))
	}
	if doc.App.Name == "" {
		add("KERN-007", diagnostic.SeverityError, "app.name", "app.name is required")
	} else if !memberNamePattern.MatchString(doc.App.Name) {
		add("KERN-006", diagnostic.SeverityError, "app.name", "app.name must be a snake_case identifier")
	}
	if strings.TrimSpace(doc.App.Title) == "" {
		add("KERN-007", diagnostic.SeverityError, "app.title", "app.title is required")
	}
	// The application-level language list (BIR 0.6, RFC-0007 §11.3). It is
	// validated before the entities because a field-level
	// `localized_string.locales` is judged against it (I18N-008).
	validateLocales(doc, add)
	if len(doc.Entities) == 0 {
		add("KERN-007", diagnostic.SeverityError, "entities", "entities must not be empty")
	}

	// The unit / currency tables must be validated before the fields that
	// reference them, so a field lookup never consults a table the compiler has
	// already found inconsistent.
	unitTables := ValidateUnitTables(doc, add)

	// The application-level capability registry (RFC-0019 §3, S5-B). It is
	// validated ahead of the entities because entity lowering may consult
	// the registry's names once S5b's effects land; the registry's own
	// diagnostics are entity-independent (CAP-011..014, 017, 019..021).
	validateCapabilities(doc, add)

	// The application-level actions block (RFC-0020 §4.2, S5b-B): the
	// declaration-face codes (CAP-001..005 + the CAP-019 mode shape) are
	// entity-independent in the same way; the derived-vocabulary codes
	// (CAP-006/007, PAT-VAL-015) run in the pass layer.
	validateActions(doc, add)

	names := map[string]bool{}
	for i, e := range doc.Entities {
		path := fmt.Sprintf("entities[%d]", i)
		*cur = *trace.EntityElement(e.Name)
		if e.Name == "" {
			add("KERN-007", diagnostic.SeverityError, path+".name", "entity name is required")
		} else {
			if !entityNamePattern.MatchString(e.Name) {
				add("KERN-006", diagnostic.SeverityError, path+".name",
					fmt.Sprintf("entity name %q must be PascalCase", e.Name))
			}
			if names[e.Name] {
				add("KERN-001", diagnostic.SeverityError, path+".name",
					fmt.Sprintf("entity name %q is duplicated", e.Name))
			}
			names[e.Name] = true
		}
		if strings.TrimSpace(e.Label) == "" {
			add("KERN-007", diagnostic.SeverityError, path+".label", "entity label is required")
		}
		if len(e.Patterns) == 0 {
			add("KERN-007", diagnostic.SeverityError, path+".patterns", "patterns must not be empty")
		}
		seenPatterns := map[string]bool{}
		for j, pref := range e.Patterns {
			p := pref.Name
			if seenPatterns[p] {
				add("PAT-002", diagnostic.SeverityError,
					fmt.Sprintf("%s.patterns[%d]", path, j),
					fmt.Sprintf("pattern %q is duplicated", p))
			}
			seenPatterns[p] = true
			if !isKnownPattern(p) {
				allowed := strings.Join(KnownPatternNames(), ", ")
				add("PAT-001", diagnostic.SeverityError, path+".patterns",
					fmt.Sprintf("unsupported pattern %q (allowed: %s)", p, allowed))
			}
			if doc.Version == "0.1" && (p != "crud" || len(pref.Params) != 0) {
				add("PROC-001", diagnostic.SeverityError,
					fmt.Sprintf("%s.patterns[%d]", path, j),
					fmt.Sprintf("pattern %q requires Business IR version 0.2", p))
			}
		}
		if len(e.Fields) == 0 {
			add("KERN-007", diagnostic.SeverityError, path+".fields", "fields must not be empty")
		}
		fieldNames := map[string]bool{}
		referenceTargets := map[string]string{}
		for j, f := range e.Fields {
			fp := fmt.Sprintf("%s.fields[%d]", path, j)
			*cur = *trace.FieldElement(e.Name, f.Name)
			if f.Name == "" {
				add("KERN-007", diagnostic.SeverityError, fp+".name", "field name is required")
			} else {
				if !memberNamePattern.MatchString(f.Name) {
					add("KERN-006", diagnostic.SeverityError, fp+".name",
						fmt.Sprintf("field name %q must be snake_case", f.Name))
				}
				if reservedSystemFieldNames[f.Name] {
					add("KERN-002", diagnostic.SeverityError, fp+".name",
						fmt.Sprintf("field name %q conflicts with a system column injected by the lowering (id, created_at, updated_at)", f.Name))
				} else if fieldNames[f.Name] {
					add("KERN-002", diagnostic.SeverityError, fp+".name",
						fmt.Sprintf("field name %q is duplicated", f.Name))
				}
				fieldNames[f.Name] = true
			}
			if !allowedFieldTypes[f.Type] {
				add("KERN-009", diagnostic.SeverityError, fp+".type",
					fmt.Sprintf("unsupported field type %q", f.Type))
			}
			if doc.Version == "0.1" && allowedFieldTypes[f.Type] &&
				f.Type != "string" && f.Type != "enum" && f.Type != "reference" {
				add("PROC-001", diagnostic.SeverityError, fp+".type",
					fmt.Sprintf("field type %q requires Business IR version 0.2", f.Type))
			}
			validateFieldTypeParams(doc.Version, unitTables, f, fp, add)
			validateLocalizedField(doc, f, fp, add)
			if f.Type == "enum" && len(f.Values) == 0 {
				add("KERN-004", diagnostic.SeverityError, fp+".values", "enum requires at least one value")
			}
			if f.Type == "enum" {
				seenValues := map[string]bool{}
				for k, value := range f.Values {
					location := fmt.Sprintf("%s.values[%d]", fp, k)
					if value == "" {
						add("KERN-004", diagnostic.SeverityError, location, "enum value must not be empty")
					} else if seenValues[value] {
						add("KERN-004", diagnostic.SeverityError, location,
							fmt.Sprintf("enum value %q is duplicated", value))
					}
					seenValues[value] = true
				}
			} else if len(f.Values) != 0 {
				add("KERN-009", diagnostic.SeverityError, fp+".values",
					"values is only valid for enum fields")
			}
			if f.Type == "reference" && f.Target == "" {
				add("KERN-003", diagnostic.SeverityError, fp+".target", "reference requires target")
			} else if f.Type == "reference" && referenceTargets[f.Target] != "" {
				add("KERN-010", diagnostic.SeverityError, fp+".target",
					fmt.Sprintf("Level 1 permits only one reference from an entity to %q; first declared by field %q",
						f.Target, referenceTargets[f.Target]))
			} else if f.Type != "reference" && f.Target != "" {
				add("KERN-009", diagnostic.SeverityError, fp+".target",
					"target is only valid for reference fields")
			}
			if f.Computed != "" {
				if doc.Version == "0.1" {
					add("PROC-001", diagnostic.SeverityError, fp+".computed",
						"computed fields require Business IR version 0.2")
				}
				if f.Editable == nil || *f.Editable {
					add("KERN-009", diagnostic.SeverityError, fp+".editable",
						"computed field must explicitly declare editable: false")
				}
			} else if f.Editable != nil {
				add("KERN-009", diagnostic.SeverityError, fp+".editable",
					"editable is only valid for computed fields")
			}
			if f.Type == "principal" {
				if f.Target != "" || len(f.Values) != 0 {
					add("KERN-009", diagnostic.SeverityError, fp,
						"principal fields cannot declare target or values")
				}
			}
			// unique is only valid on scalar types (string, integer, enum).
			if f.Unique {
				allowedUnique := f.Type == "string" || f.Type == "integer" || f.Type == "enum"
				if !allowedUnique {
					add("KERN-009", diagnostic.SeverityError, fp, "unique is only valid for scalar fields (string, integer, enum)")
				}
			}
			// Field-visibility tiers (S3-0 decisions §3.3): the two flags are
			// mutually exclusive, and a sensitive field can never be required.
			if f.WriteOnly && f.Sensitive {
				add("KERN-013", diagnostic.SeverityError, fp,
					fmt.Sprintf("field %q declares both write_only and sensitive, which are mutually exclusive", f.Name))
			}
			if f.Sensitive && f.Required {
				add("KERN-014", diagnostic.SeverityError, fp,
					fmt.Sprintf("field %q is sensitive and required, but the write path can never supply it", f.Name))
			}
			if doc.Version == "0.1" && (f.Strength != "" || f.OnDelete != "") {
				add("PROC-001", diagnostic.SeverityError, fp,
					"relation strength and on_delete require Business IR version 0.2")
			}
			validateEdgeVocabulary(fp, "field", f.Name, f.Strength, f.OnDelete, add)
			// set_null nulls the FK column on parent delete, so the column must
			// admit null: a required reference can never satisfy it (§2.5.1).
			// The Relation carrier has no `required` bit of its own, so the
			// check is decidable on reference Fields only.
			if f.Type == "reference" && f.OnDelete == "set_null" && f.Required {
				add("KERN-REL-009", diagnostic.SeverityError, fp+".on_delete",
					fmt.Sprintf("field %q: on_delete=set_null requires an optional field, but the field is required", f.Name))
			}
			if f.Target != "" && !entityNamePattern.MatchString(f.Target) {
				add("KERN-006", diagnostic.SeverityError, fp+".target",
					fmt.Sprintf("reference target %q must be PascalCase", f.Target))
			}
			if f.Type == "reference" && f.Target != "" {
				referenceTargets[f.Target] = f.Name
			}
		}
		*cur = *trace.EntityElement(e.Name)
		relationNames := map[string]bool{}
		collectionTargets := map[string]string{}
		for j, r := range e.Relations {
			rp := fmt.Sprintf("%s.relations[%d]", path, j)
			*cur = *trace.RelationElement(e.Name, r.Name)
			if r.Name == "" {
				add("KERN-007", diagnostic.SeverityError, rp+".name", "relation name is required")
			} else {
				if !memberNamePattern.MatchString(r.Name) {
					add("KERN-006", diagnostic.SeverityError, rp+".name",
						fmt.Sprintf("relation name %q must be snake_case", r.Name))
				}
				// relation-vs-relation is the duplicate-relation-name
				// condition (KERN-REL-002); relation-vs-field stays KERN-008,
				// whose meaning already covers a conflicting member.
				if relationNames[r.Name] {
					add("KERN-REL-002", diagnostic.SeverityError, rp+".name",
						fmt.Sprintf("relation name %q is duplicated", r.Name))
				} else if fieldNames[r.Name] {
					add("KERN-008", diagnostic.SeverityError, rp+".name",
						fmt.Sprintf("relation name %q conflicts with another entity member", r.Name))
				}
				relationNames[r.Name] = true
			}
			if !allowedRelationTypes[r.Type] {
				add("KERN-008", diagnostic.SeverityError, rp+".type",
					fmt.Sprintf("unsupported relation type %q (allowed: collection)", r.Type))
			}
			if r.Target == "" {
				add("KERN-003", diagnostic.SeverityError, rp+".target", "relation target is required")
			} else if collectionTargets[r.Target] != "" {
				add("KERN-010", diagnostic.SeverityError, rp+".target",
					fmt.Sprintf("Level 1 permits only one collection from an entity to %q; first declared by relation %q",
						r.Target, collectionTargets[r.Target]))
			}
			if r.Target != "" {
				collectionTargets[r.Target] = r.Name
				if !entityNamePattern.MatchString(r.Target) {
					add("KERN-006", diagnostic.SeverityError, rp+".target",
						fmt.Sprintf("relation target %q must be PascalCase", r.Target))
				}
			}
			if doc.Version == "0.1" && (r.Strength != "" || r.OnDelete != "") {
				add("PROC-001", diagnostic.SeverityError, rp,
					"relation strength and on_delete require Business IR version 0.2")
			}
			validateEdgeVocabulary(rp, "relation", r.Name, r.Strength, r.OnDelete, add)
		}

		validateExpressions(doc.Version, e, path, fieldNames, add, cur)
		validateCompositeNameCollisions(e, func(code string, severity diagnostic.Severity, location, message string) {
			add(code, severity, path+location, message)
		})

		checkHints := func(key string, values []string) {
			seen := map[string]bool{}
			for j, value := range values {
				location := fmt.Sprintf("%s.%s[%d]", path, key, j)
				if !fieldNames[value] {
					add("KERN-005", diagnostic.SeverityWarning, location,
						fmt.Sprintf("presentation hint references unknown field %q", value))
				}
				if seen[value] {
					add("KERN-005", diagnostic.SeverityWarning, location,
						fmt.Sprintf("presentation hint repeats field %q", value))
				}
				seen[value] = true
			}
		}
		checkHints("list_columns", e.ListCols)
		checkHints("form_fields", e.FormFields)

		// Entity-level invariant: at most one unique field per entity at L2.
		uniqueCount := 0
		var uniqueField string
		for j, f := range e.Fields {
			if f.Unique {
				uniqueCount++
				uniqueField = f.Name
				if uniqueCount > 1 {
					*cur = *trace.FieldElement(e.Name, f.Name)
					add("KERN-009", diagnostic.SeverityError,
						fmt.Sprintf("entities[%d].fields[%d].unique", i, j),
						"at most one unique field per entity at Level 2 (first: "+uniqueField+")")
					break
				}
			}
		}
	}

	for i, e := range doc.Entities {
		*cur = *trace.EntityElement(e.Name)
		for j, f := range e.Fields {
			if f.Type == "reference" && f.Target != "" && !names[f.Target] {
				add("KERN-003", diagnostic.SeverityError,
					fmt.Sprintf("entities[%d].fields[%d].target", i, j),
					fmt.Sprintf("reference target %q not found", f.Target))
			}
		}
		for j, r := range e.Relations {
			if r.Target != "" && !names[r.Target] {
				add("KERN-003", diagnostic.SeverityError,
					fmt.Sprintf("entities[%d].relations[%d].target", i, j),
					fmt.Sprintf("relation target %q not found", r.Target))
			}
		}
	}

	validateRelationStrength(doc, names, add, cur)
	validateLookup(doc, add, cur)
	validateCrossEntityPatterns(doc, add, cur)

	return diagnostics
}

// validateCrossEntityPatterns runs the document-level static assertions that
// span entities (validation wave 2026-08): document-flow source-side checks
// (from exists; preserve resolves on the source and is accepted same-name on
// the host, lines requires master-detail on both sides; source_gate resolves
// in the source lifecycle states), the permission-propagation graph
// acyclicity check, and the multi-company check_company reference
// consistency invariant. Per-entity param checks live in the validation-only
// expanders under internal/pattern.
func validateCrossEntityPatterns(doc *Document, add func(string, diagnostic.Severity, string, string), cur *trace.SourceRef) {
	byName := make(map[string]*Entity, len(doc.Entities))
	for i := range doc.Entities {
		byName[doc.Entities[i].Name] = &doc.Entities[i]
	}

	// --- document-flow: source-side checks ---
	for i := range doc.Entities {
		e := &doc.Entities[i]
		for _, ref := range e.Patterns {
			if ref.Name != "document-flow" {
				continue
			}
			*cur = *trace.EntityElement(e.Name)
			from, _ := ref.Params["from"].(string)
			src, fromExists := byName[from]
			if from == "" || !fromExists {
				add("PAT-003", diagnostic.SeverityError, fmt.Sprintf("entities[%d].patterns", i),
					fmt.Sprintf("document-flow from entity %q not found", from))
				continue
			}
			preserve, _ := ref.Params["preserve"].([]any)
			for _, pItem := range preserve {
				name, _ := pItem.(string)
				if !entityHasFieldOrRelation(src, name) {
					add("PAT-002", diagnostic.SeverityError, fmt.Sprintf("entities[%d].patterns", i),
						fmt.Sprintf("document-flow preserve %q does not resolve on source entity %q", name, from))
					continue
				}
				// Same-name acceptance on the host (mapping is same_name
				// only this draft): scalar names need a same-name field;
				// collection names need a same-name master-detail relation
				// on both sides.
				srcIsCollection := entityHasRelation(src, name)
				if srcIsCollection {
					if !entityHasRelation(e, name) {
						add("PAT-002", diagnostic.SeverityError, fmt.Sprintf("entities[%d].patterns", i),
							fmt.Sprintf("document-flow preserve %q: host has no same-name relation to accept the collection", name))
					}
					continue
				}
				if !entityHasField(e, name) {
					add("PAT-002", diagnostic.SeverityError, fmt.Sprintf("entities[%d].patterns", i),
						fmt.Sprintf("document-flow preserve %q: host has no same-name field (mapping is same_name only this draft)", name))
				}
			}
			// source_gate resolves in the from entity's lifecycle states.
			if gate, ok := ref.Params["source_gate"].(map[string]any); ok {
				stateName, _ := gate["name"].(string)
				if stateName != "" {
					if !entityLifecycleStates(src)[stateName] {
						add("PAT-003", diagnostic.SeverityError, fmt.Sprintf("entities[%d].patterns", i),
							fmt.Sprintf("document-flow source_gate state %q does not resolve in %q's lifecycle", stateName, from))
					}
				}
			}
		}
	}

	// --- permission-propagation: graph acyclicity (schema-prep S4) ---
	// Edge child -> source(from). A propagation cycle would deadlock source
	// resolution at runtime; the check is fully compile-time decidable.
	adj := map[string][]string{}
	for i := range doc.Entities {
		e := &doc.Entities[i]
		for _, ref := range e.Patterns {
			if ref.Name != "permission-propagation" {
				continue
			}
			sources, _ := ref.Params["sources"].([]any)
			for _, sItem := range sources {
				s, ok := sItem.(map[string]any)
				if !ok {
					continue
				}
				from, _ := s["from"].(string)
				if from != "" {
					adj[e.Name] = append(adj[e.Name], from)
				}
			}
		}
	}
	const (
		white = 0
		gray  = 1
		black = 2
	)
	color := map[string]int{}
	var cycleAt string
	var visit func(n string) bool
	visit = func(n string) bool {
		color[n] = gray
		for _, m := range adj[n] {
			switch color[m] {
			case gray:
				cycleAt = m
				return true
			case white:
				if visit(m) {
					return true
				}
			}
		}
		color[n] = black
		return false
	}
	for n := range adj {
		if color[n] == white && visit(n) {
			add("PAT-002", diagnostic.SeverityError, "entities",
				fmt.Sprintf("permission-propagation graph contains a cycle through entity %q (propagation sources must form a DAG)", cycleAt))
			break
		}
	}

	// --- multi-company: check_company reference consistency (D16④) ---
	// partitionTargets[E] = set of dimension-field targets of E's
	// multi-company declaration. A host referencing a partitioned entity Y
	// must itself carry every partition entity Y carries.
	partitionTargets := map[string]map[string]bool{}
	for i := range doc.Entities {
		e := &doc.Entities[i]
		for _, ref := range e.Patterns {
			if ref.Name != "multi-company" {
				continue
			}
			dims, _ := ref.Params["dimensions"].([]any)
			if len(dims) == 0 {
				dims = []any{"company"}
			}
			set := map[string]bool{}
			for _, dItem := range dims {
				d, _ := dItem.(string)
				if f := entityField(e, d); f != nil && f.Target != "" {
					set[f.Target] = true
				}
			}
			partitionTargets[e.Name] = set
		}
	}
	for i := range doc.Entities {
		e := &doc.Entities[i]
		selfTargets := partitionTargets[e.Name]
		for j, f := range e.Fields {
			if f.Type != "reference" {
				continue
			}
			other, partitioned := partitionTargets[f.Target]
			if !partitioned || f.Target == e.Name {
				continue
			}
			missing := []string{}
			for t := range other {
				if !selfTargets[t] {
					missing = append(missing, t)
				}
			}
			if len(missing) > 0 {
				sort.Strings(missing)
				*cur = *trace.EntityElement(e.Name)
				add("PAT-CONFLICT-001", diagnostic.SeverityError,
					fmt.Sprintf("entities[%d].fields[%d]", i, j),
					fmt.Sprintf("check_company: field %q references partitioned entity %q (dimensions %v) but %q does not carry partition dimension(s) %v",
						f.Name, f.Target, keysOf(other), e.Name, missing))
			}
		}
	}
}

func entityHasField(e *Entity, name string) bool {
	return entityField(e, name) != nil
}

func entityField(e *Entity, name string) *Field {
	for i := range e.Fields {
		if e.Fields[i].Name == name {
			return &e.Fields[i]
		}
	}
	return nil
}

func entityHasRelation(e *Entity, name string) bool {
	for i := range e.Relations {
		if e.Relations[i].Name == name {
			return true
		}
	}
	return false
}

func entityHasFieldOrRelation(e *Entity, name string) bool {
	return entityHasField(e, name) || entityHasRelation(e, name)
}

// entityLifecycleStates resolves the entity's lifecycle pattern states
// (empty map when absent or unresolvable).
func entityLifecycleStates(e *Entity) map[string]bool {
	out := map[string]bool{}
	for _, ref := range e.Patterns {
		if ref.Name != "lifecycle" {
			continue
		}
		states, _ := ref.Params["states"].([]any)
		for _, s := range states {
			if name, ok := s.(string); ok {
				out[name] = true
			}
		}
		return out
	}
	return out
}

func keysOf(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func validateExpressions(
	version string,
	entity Entity,
	path string,
	fieldNames map[string]bool,
	add func(string, diagnostic.Severity, string, string),
	cur *trace.SourceRef,
) {
	if len(entity.Constraints) != 0 && version == "0.1" {
		add("PROC-001", diagnostic.SeverityError, path+".constraints",
			"constraints require Business IR version 0.2")
	}
	fieldTypes := map[string]expression.Type{}
	for _, field := range entity.Fields {
		fieldTypes[field.Name] = expression.FieldCELType(field.Type)
	}
	for i, field := range entity.Fields {
		if field.Computed == "" || version == "0.1" {
			continue
		}
		*cur = *trace.FieldElement(entity.Name, field.Name)
		if field.Type != "integer" && field.Type != "decimal" && field.Type != "string" && field.Type != "boolean" {
			add("EXPR-TYPE-001", diagnostic.SeverityError,
				fmt.Sprintf("%s.fields[%d].computed", path, i),
				"computed fields must have scalar integer, string, boolean, or decimal type; "+
					"money, quantity, and address are not supported by the Level 2 scalar CEL subset")
			continue
		}
		// Only type-check CEL when the output type is known (not string-dummy
		// for money/quantity/address). Decimal uses TypeInt because the CEL
		// environment models amounts as integer/cents.
		if field.Type != "money" && field.Type != "quantity" && field.Type != "address" {
			if err := expression.Check(field.Computed, fieldTypes, fieldTypes[field.Name]); err != nil {
				addExpressionError(err, fmt.Sprintf("%s.fields[%d].computed", path, i), add)
			}
		}
	}
	for i, constraint := range entity.Constraints {
		location := fmt.Sprintf("%s.constraints[%d]", path, i)
		*cur = *trace.EntityElement(entity.Name)
		if constraint.Kind != "validation" && constraint.Kind != "invariant" && constraint.Kind != "precondition" {
			add("KERN-009", diagnostic.SeverityError, location+".kind",
				"constraint kind must be validation, invariant, or precondition")
		}
		// RFC-0020 §6/§7: on limits a constraint to the named actions and is
		// legal on precondition and validation only (invariant means "always
		// holds", so qualifying it by action is self-contradictory).
		if len(constraint.On) != 0 && constraint.Kind != "precondition" && constraint.Kind != "validation" {
			add("PAT-VAL-021", diagnostic.SeverityError, location+".on",
				fmt.Sprintf("constraint kind %q does not support on: (action qualification is legal on precondition and validation only)", constraint.Kind))
		}
		if constraint.Kind == "precondition" {
			validatePrecondition(entity, constraint, location, fieldNames, fieldTypes, add)
			continue
		}
		if constraint.Kind == "validation" {
			if constraint.Target == "" || !fieldNames[constraint.Target] {
				add("KERN-003", diagnostic.SeverityError, location+".target",
					"validation target must name a field on the entity")
			} else {
				*cur = *trace.FieldElement(entity.Name, constraint.Target)
			}
		} else if constraint.Target != "" {
			add("KERN-009", diagnostic.SeverityError, location+".target",
				"invariant must not declare target")
		}
		if strings.TrimSpace(constraint.Message) == "" {
			add("KERN-007", diagnostic.SeverityError, location+".message",
				"constraint message is required")
		}
		if err := expression.Check(constraint.Expression, fieldTypes, expression.TypeBool); err != nil {
			addExpressionError(err, location+".expression", add)
		}
	}
}

// validatePrecondition judges one kind: precondition constraint (RFC-0020
// §6). The two forms are mutually exclusive: the closed-set predicate
// (require) projects to the client as a disabled button; the CEL
// (expression) executes server-side only and is announced by the
// info-grade EXPR-PROJ-002 rather than rejected. Every shape violation on
// this surface is PAT-VAL-016 (sc-mini CST-012's mapping).
func validatePrecondition(
	entity Entity,
	constraint Constraint,
	location string,
	fieldNames map[string]bool,
	fieldTypes map[string]expression.Type,
	add func(string, diagnostic.Severity, string, string),
) {
	if constraint.Target != "" {
		add("PAT-VAL-016", diagnostic.SeverityError, location+".target",
			"precondition must not declare target; the require predicate names its own field")
	}
	hasRequire := constraint.Require != nil
	hasExpression := constraint.Expression != ""
	if hasRequire && hasExpression {
		add("PAT-VAL-016", diagnostic.SeverityError, location,
			"precondition declares both require and expression; the two forms are mutually exclusive")
		return
	}
	if !hasRequire && !hasExpression {
		add("PAT-VAL-016", diagnostic.SeverityError, location,
			"precondition declares neither require nor expression")
		return
	}
	if strings.TrimSpace(constraint.Message) == "" {
		add("KERN-007", diagnostic.SeverityError, location+".message",
			"constraint message is required")
	}
	if hasExpression {
		if err := expression.Check(constraint.Expression, fieldTypes, expression.TypeBool); err != nil {
			addExpressionError(err, location+".expression", add)
		}
		// The CEL form is a legal declaration whose projection degrades to
		// server-side only — announced, never rejected (RFC-0020 §6).
		add("EXPR-PROJ-002", diagnostic.SeverityInfo, location+".expression",
			"CEL-form precondition executes server-side only; the closed-set predicate form (require) is the projectable one")
		return
	}
	predicate := *constraint.Require
	if predicate.Field == "" || !fieldNames[predicate.Field] {
		add("PAT-VAL-016", diagnostic.SeverityError, location+".require.field",
			fmt.Sprintf("precondition require field %q does not resolve on entity %s", predicate.Field, entity.Name))
	}
	if !constraintPredicateOps[predicate.Op] {
		add("PAT-VAL-016", diagnostic.SeverityError, location+".require.op",
			fmt.Sprintf("precondition require op %q is outside the closed predicate set", predicate.Op))
	}
	if constraintPredicateNeedsValues[predicate.Op] && len(predicate.Values) == 0 {
		add("PAT-VAL-016", diagnostic.SeverityError, location+".require.values",
			fmt.Sprintf("precondition require op %q declares no values", predicate.Op))
	}
}

// constraintPredicateOps is the shared closed predicate set (RFC-0020 §6:
// the interaction RuleBinding set, sc-mini's ten operators).
var constraintPredicateOps = map[string]bool{
	"is_empty": true, "is_not_empty": true, "equals": true, "not_equals": true,
	"is_true": true, "is_false": true, "one_of": true, "ref_is_sentinel": true,
	"greater_than": true, "less_than": true,
}

// constraintPredicateNeedsValues lists the operators whose right-hand operand
// travels in Values. The unary forms (is_empty/is_not_empty/is_true/
// is_false/ref_is_sentinel) carry none.
var constraintPredicateNeedsValues = map[string]bool{
	"equals": true, "not_equals": true, "one_of": true,
	"greater_than": true, "less_than": true,
}

func addExpressionError(
	err error,
	location string,
	add func(string, diagnostic.Severity, string, string),
) {
	code := "EXPR-TYPE-001"
	if exprErr, ok := err.(*expression.Error); ok {
		code = exprErr.Code
	}
	add(code, diagnostic.SeverityError, location, err.Error())
}

// validateEdgeVocabulary enforces the closed sets of the two edge attributes
// (spec/02-kernel.md §2.5): strength ∈ {lookup, master_detail} and on_delete ∈
// {restrict, set_null, cascade, reparent}. Both carriers go through this one
// function so a Relation edge and a reference Field are judged identically
// (EdgeCarrier, §2.5.1). An omitted attribute is legal — the default is
// applied downstream — so only a declared value is judged.
func validateEdgeVocabulary(loc, kind, name, strength, onDelete string, add func(string, diagnostic.Severity, string, string)) {
	if strength != "" && !allowedStrengths[strength] {
		add("KERN-REL-005", diagnostic.SeverityError, loc+".strength",
			fmt.Sprintf("%s %q: strength %q is not one of lookup|master_detail", kind, name, strength))
	}
	if onDelete != "" && !allowedOnDelete[onDelete] {
		add("KERN-REL-006", diagnostic.SeverityError, loc+".on_delete",
			fmt.Sprintf("%s %q: on_delete %q is not one of restrict|set_null|cascade|reparent", kind, name, onDelete))
	}
}

// validateRelationStrength enforces RFC-0005 relation ownership strength rules.
//   - on_delete legality per strength (KERN-REL-001)
//   - explicit strength=master_detail without a backing master-detail pattern (PAT-003)
//   - master/detail endpoint strength pairing (PAT-CONFLICT-001)
//   - master-detail parent reference must be required (PAT-003)
func validateRelationStrength(doc *Document, names map[string]bool, add func(string, diagnostic.Severity, string, string), cur *trace.SourceRef) {
	byName := map[string]*Entity{}
	indexByName := map[string]int{}
	for i := range doc.Entities {
		byName[doc.Entities[i].Name] = &doc.Entities[i]
		indexByName[doc.Entities[i].Name] = i
	}

	eff := func(s string) string {
		if s == "" {
			return "lookup"
		}
		return s
	}
	hasPattern := func(e *Entity, name string) bool {
		for _, p := range e.Patterns {
			if p.Name == name {
				return true
			}
		}
		return false
	}

	// Per-edge legality + PAT-003 (master_detail strength without the pattern).
	for i := range doc.Entities {
		e := &doc.Entities[i]
		path := fmt.Sprintf("entities[%d]", i)
		*cur = *trace.EntityElement(e.Name)
		md := hasPattern(e, "master-detail")
		checkEdge := func(loc, edgeName, strength, onDelete, targetEntity string) {
			s := eff(strength)
			switch {
			case s == "lookup" && onDelete == "cascade":
				add("KERN-REL-001", diagnostic.SeverityError, loc,
					fmt.Sprintf("relation %q: on_delete=cascade is not allowed for lookup strength", edgeName))
			case s == "master_detail" && onDelete == "set_null":
				add("KERN-REL-001", diagnostic.SeverityError, loc,
					fmt.Sprintf("relation %q: on_delete=set_null is not allowed for master_detail strength", edgeName))
			case onDelete == "reparent" && targetEntity != e.Name:
				add("KERN-REL-001", diagnostic.SeverityError, loc,
					fmt.Sprintf("relation %q: on_delete=reparent is only allowed on self-referential edges (target must be %q)", edgeName, e.Name))
			case s == "master_detail" && !md:
				add("PAT-003", diagnostic.SeverityError, loc,
					fmt.Sprintf("relation %q declares strength=master_detail but entity %q does not declare the master-detail pattern", edgeName, e.Name))
			}
		}
		for j, r := range e.Relations {
			*cur = *trace.RelationElement(e.Name, r.Name)
			checkEdge(fmt.Sprintf("%s.relations[%d]", path, j), r.Name, r.Strength, r.OnDelete, r.Target)
		}
		for j, f := range e.Fields {
			if f.Type != "reference" {
				continue
			}
			*cur = *trace.FieldElement(e.Name, f.Name)
			checkEdge(fmt.Sprintf("%s.fields[%d]", path, j), f.Name, f.Strength, f.OnDelete, f.Target)
		}
	}

	// Pairing consistency (PAT-CONFLICT-001) and required parent (PAT-003).
	for i := range doc.Entities {
		e := &doc.Entities[i]
		path := fmt.Sprintf("entities[%d]", i)
		*cur = *trace.EntityElement(e.Name)
		for j, r := range e.Relations {
			*cur = *trace.RelationElement(e.Name, r.Name)
			if eff(r.Strength) != "master_detail" {
				continue
			}
			detail, ok := byName[r.Target]
			if !ok {
				continue
			}
			*cur = *trace.EntityElement(detail.Name)
			di := indexByName[detail.Name]
			var backIdx = -1
			for k := range detail.Fields {
				if detail.Fields[k].Type == "reference" && detail.Fields[k].Target == e.Name {
					backIdx = k
					break
				}
			}
			if backIdx < 0 {
				add("PAT-CONFLICT-001", diagnostic.SeverityError,
					fmt.Sprintf("%s.relations[%d]", path, j),
					fmt.Sprintf("master collection %s.%s is master_detail but detail %s has no back-reference to %s",
						e.Name, r.Name, r.Target, e.Name))
				continue
			}
			back := detail.Fields[backIdx]
			if eff(back.Strength) != "master_detail" {
				add("PAT-CONFLICT-001", diagnostic.SeverityError,
					fmt.Sprintf("%s.relations[%d]", path, j),
					fmt.Sprintf("master collection %s.%s is master_detail but detail back-reference %s.%s has strength=%s (must be master_detail)",
						e.Name, r.Name, detail.Name, back.Name, eff(back.Strength)))
			}
			if !back.Required {
				add("PAT-003", diagnostic.SeverityError,
					fmt.Sprintf("entities[%d].fields[%d]", di, backIdx),
					fmt.Sprintf("master-detail parent reference %s.%s must be required", detail.Name, back.Name))
			}
		}
	}
}

// validateLookup enforces lookup-pattern structural rules:
//   - custom-named sentinel_field / sort_field must exist on the host;
//   - a reference field's reveal_field must name an existing sibling string
//     field and point at a catalog entity that declares the lookup pattern
//     (so the sentinel / reveal semantics are meaningful).
func validateLookup(doc *Document, add func(string, diagnostic.Severity, string, string), cur *trace.SourceRef) {
	byName := map[string]*Entity{}
	for i := range doc.Entities {
		byName[doc.Entities[i].Name] = &doc.Entities[i]
	}
	hasPattern := func(e *Entity, name string) bool {
		for _, p := range e.Patterns {
			if p.Name == name {
				return true
			}
		}
		return false
	}
	lookupParams := func(e *Entity) map[string]any {
		for _, p := range e.Patterns {
			if p.Name == "lookup" {
				return p.Params
			}
		}
		return nil
	}
	fieldByName := func(e *Entity, name string) *Field {
		for j := range e.Fields {
			if e.Fields[j].Name == name {
				return &e.Fields[j]
			}
		}
		return nil
	}

	for i := range doc.Entities {
		e := &doc.Entities[i]
		path := fmt.Sprintf("entities[%d]", i)
		*cur = *trace.EntityElement(e.Name)

		if hasPattern(e, "lookup") {
			if params := lookupParams(e); params != nil {
				if v, ok := params["sentinel_field"]; ok {
					if s, ok := v.(string); ok && fieldByName(e, s) == nil {
						add("KERN-009", diagnostic.SeverityError, path,
							fmt.Sprintf("lookup sentinel_field %q does not exist on entity %q", s, e.Name))
					}
				}
				if v, ok := params["sort_field"]; ok {
					if s, ok := v.(string); ok && fieldByName(e, s) == nil {
						add("KERN-009", diagnostic.SeverityError, path,
							fmt.Sprintf("lookup sort_field %q does not exist on entity %q", s, e.Name))
					}
				}
			}
		}

		for j, f := range e.Fields {
			if f.Type != "reference" || f.RevealField == "" {
				continue
			}
			fp := fmt.Sprintf("%s.fields[%d]", path, j)
			*cur = *trace.FieldElement(e.Name, f.Name)
			sib := fieldByName(e, f.RevealField)
			if sib == nil {
				add("KERN-009", diagnostic.SeverityError, fp+".reveal_field",
					fmt.Sprintf("reveal_field %q does not name an existing field on entity %q", f.RevealField, e.Name))
				continue
			}
			if sib.Type != "string" {
				add("KERN-009", diagnostic.SeverityError, fp+".reveal_field",
					fmt.Sprintf("reveal_field %q must reference a string field (got %q)", f.RevealField, sib.Type))
			}
			if t, ok := byName[f.Target]; ok {
				if !hasPattern(t, "lookup") {
					add("KERN-009", diagnostic.SeverityError, fp+".reveal_field",
						fmt.Sprintf("reveal_field references target %q which does not declare the lookup pattern", f.Target))
				}
			}
		}
	}
}
