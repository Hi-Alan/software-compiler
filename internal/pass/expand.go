package pass

import (
	"fmt"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/expression"
	"github.com/Alan/SoftwareCompiler/internal/pattern"
	"github.com/Alan/SoftwareCompiler/internal/trace"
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
		Services: projectServices(doc),
	}

	for _, e := range doc.Entities {
		host := hostEntityFromBIR(e)
		capEntity, err := reg.ExpandEntity(host, e.Patterns)
		if err != nil {
			return nil, err
		}
		if capEntity == nil {
			capEntity = &capir.EntityCapabilities{Entity: e.Name}
		}
		fieldTypes := expressionFieldTypes(e)
		for _, field := range e.Fields {
			if field.Computed == "" {
				continue
			}
			if err := expression.Check(field.Computed, fieldTypes, expressionType(field.Type)); err != nil {
				return nil, fmt.Errorf("entity %s field %s: %w", e.Name, field.Name, err)
			}
			capEntity.Computed = append(capEntity.Computed, capir.ExpressionRule{
				Kind: "computed", Field: field.Name, Expression: field.Computed,
				Type: string(expressionType(field.Type)), Params: expressionParams(fieldTypes),
				Source: trace.FieldElement(e.Name, field.Name),
			})
		}
		for _, constraint := range e.Constraints {
			// RFC-0020 §6: preconditions ride the derived Action Contract
			// (S5b-B batch 2 pass), not the endpoint's field-rule set — the
			// unified Action endpoint judges them in its own ring (§11 order
			// 4). Both forms (require predicate and CEL) are validated at the
			// BIR layer; the contract derivation re-reads them from the
			// Business IR, which is the declaration's single source.
			if constraint.Kind == "precondition" {
				continue
			}
			if err := expression.Check(constraint.Expression, fieldTypes, expression.TypeBool); err != nil {
				return nil, fmt.Errorf("entity %s constraint %s: %w", e.Name, constraint.Kind, err)
			}
			source := trace.EntityElement(e.Name)
			if constraint.Target != "" {
				source = trace.FieldElement(e.Name, constraint.Target)
			}
			capEntity.Constraints = append(capEntity.Constraints, capir.ExpressionRule{
				Kind: constraint.Kind, Name: constraint.Name, Field: constraint.Target,
				Expression: constraint.Expression,
				Type:       string(expression.TypeBool), Params: expressionParams(fieldTypes),
				Message: constraint.Message, Source: source,
			})
		}
		if !capEntity.HasSemanticContent() {
			continue
		}
		out.Entities = append(out.Entities, *capEntity)
	}

	// The actions-block and constraint on: references against the derived
	// vocabulary (RFC-0020 §4.2/§6, S5b-B): CAP-006/007 need the expanded
	// action names, and PAT-VAL-015 judges every on: qualifier against them.
	// ACT-001 (command × derived-contract id collision) fires here too —
	// before the derivation, so the merge order is never undefined.
	if adiags := checkActionReferences(doc, out); len(adiags) != 0 {
		return nil, &diagnostic.Error{Diagnostics: adiags}
	}

	// The Canonical Action Contract derivation (RFC-0020 §4, S5b-B batch
	// 2): the read-only derived view of every host's actions, after every
	// entity expanded and the reference checks passed, before lowering.
	// ACT-002 (non-monotonic merge claims) fires here.
	if adiags := DeriveActionContracts(doc, out); len(adiags) != 0 {
		return nil, &diagnostic.Error{Diagnostics: adiags}
	}

	// The cross-host same-name range consistency check (RFC-0018 §5.2,
	// PAT-RPT-027): pure literal declarations, globally judgeable the moment
	// every entity has expanded.
	if err := checkReportingRanges(out); err != nil {
		return nil, err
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
			Values:   append([]string(nil), f.Values...),
			Strength: f.Strength,
			OnDelete: f.OnDelete,
			Computed: f.Computed,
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

func expressionFieldTypes(e bir.Entity) map[string]expression.Type {
	out := make(map[string]expression.Type, len(e.Fields))
	for _, field := range e.Fields {
		out[field.Name] = expressionType(field.Type)
	}
	return out
}

func expressionType(fieldType string) expression.Type {
	switch fieldType {
	case "integer", "reference":
		return expression.TypeInt
	case "boolean":
		return expression.TypeBool
	default:
		return expression.TypeString
	}
}

// expressionParams converts the portable field-type map into a string-keyed
// map suitable for carrying into the target IR, so the runtime can coerce each
// referenced variable to its declared scalar type before CEL evaluation.
func expressionParams(types map[string]expression.Type) map[string]string {
	params := make(map[string]string, len(types))
	for name, t := range types {
		params[name] = string(t)
	}
	return params
}
