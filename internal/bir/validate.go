package bir

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/pattern"
)

var allowedFieldTypes = map[string]bool{
	"string":    true,
	"enum":      true,
	"reference": true,
}

var allowedRelationTypes = map[string]bool{
	"collection": true,
}

var (
	entityNamePattern = regexp.MustCompile(`^[A-Z][A-Za-z0-9]*$`)
	memberNamePattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
)

// Validate checks Business IR structural and whitelist constraints.
func Validate(doc *Document) error {
	diagnostics := ValidateDiagnostics(doc)
	if diagnostic.HasErrors(diagnostics) {
		return &diagnostic.Error{Diagnostics: diagnostics}
	}
	return nil
}

// ValidateDiagnostics checks all Level 1 well-formedness rules in source order.
func ValidateDiagnostics(doc *Document) []diagnostic.Diagnostic {
	var diagnostics []diagnostic.Diagnostic
	add := func(code string, severity diagnostic.Severity, location, message string) {
		diagnostics = append(diagnostics, diagnostic.Diagnostic{
			Code: code, Severity: severity, Location: location, Message: message,
		})
	}

	if doc == nil {
		add("KERN-007", diagnostic.SeverityError, "$", "document is required")
		return diagnostics
	}
	if doc.Version == "" {
		add("KERN-007", diagnostic.SeverityError, "version", "version is required")
	} else if doc.Version != "0.1" {
		add("PROC-001", diagnostic.SeverityError, "version",
			fmt.Sprintf("unsupported Business IR version %q (supported: 0.1)", doc.Version))
	}
	if doc.App.Name == "" {
		add("KERN-007", diagnostic.SeverityError, "app.name", "app.name is required")
	} else if !memberNamePattern.MatchString(doc.App.Name) {
		add("KERN-006", diagnostic.SeverityError, "app.name", "app.name must be a snake_case identifier")
	}
	if strings.TrimSpace(doc.App.Title) == "" {
		add("KERN-007", diagnostic.SeverityError, "app.title", "app.title is required")
	}
	if len(doc.Entities) == 0 {
		add("KERN-007", diagnostic.SeverityError, "entities", "entities must not be empty")
	}

	names := map[string]bool{}
	for i, e := range doc.Entities {
		path := fmt.Sprintf("entities[%d]", i)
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
		for j, p := range e.Patterns {
			if seenPatterns[p] {
				add("PAT-002", diagnostic.SeverityError,
					fmt.Sprintf("%s.patterns[%d]", path, j),
					fmt.Sprintf("pattern %q is duplicated", p))
			}
			seenPatterns[p] = true
			if !pattern.DefaultRegistry().IsKnown(p) {
				allowed := strings.Join(pattern.DefaultRegistry().KnownNames(), ", ")
				add("PAT-001", diagnostic.SeverityError, path+".patterns",
					fmt.Sprintf("unsupported pattern %q (allowed: %s)", p, allowed))
			}
		}
		if len(e.Fields) == 0 {
			add("KERN-007", diagnostic.SeverityError, path+".fields", "fields must not be empty")
		}
		fieldNames := map[string]bool{}
		referenceTargets := map[string]string{}
		for j, f := range e.Fields {
			fp := fmt.Sprintf("%s.fields[%d]", path, j)
			if f.Name == "" {
				add("KERN-007", diagnostic.SeverityError, fp+".name", "field name is required")
			} else {
				if !memberNamePattern.MatchString(f.Name) {
					add("KERN-006", diagnostic.SeverityError, fp+".name",
						fmt.Sprintf("field name %q must be snake_case", f.Name))
				}
				if fieldNames[f.Name] {
					add("KERN-002", diagnostic.SeverityError, fp+".name",
						fmt.Sprintf("field name %q is duplicated", f.Name))
				}
				fieldNames[f.Name] = true
			}
			if !allowedFieldTypes[f.Type] {
				add("KERN-009", diagnostic.SeverityError, fp+".type",
					fmt.Sprintf("unsupported field type %q (allowed: string, enum, reference)", f.Type))
			}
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
			if f.Target != "" && !entityNamePattern.MatchString(f.Target) {
				add("KERN-006", diagnostic.SeverityError, fp+".target",
					fmt.Sprintf("reference target %q must be PascalCase", f.Target))
			}
			if f.Type == "reference" && f.Target != "" {
				referenceTargets[f.Target] = f.Name
			}
		}
		relationNames := map[string]bool{}
		collectionTargets := map[string]string{}
		for j, r := range e.Relations {
			rp := fmt.Sprintf("%s.relations[%d]", path, j)
			if r.Name == "" {
				add("KERN-007", diagnostic.SeverityError, rp+".name", "relation name is required")
			} else {
				if !memberNamePattern.MatchString(r.Name) {
					add("KERN-006", diagnostic.SeverityError, rp+".name",
						fmt.Sprintf("relation name %q must be snake_case", r.Name))
				}
				if relationNames[r.Name] || fieldNames[r.Name] {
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
		}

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
	}

	for i, e := range doc.Entities {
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

	return diagnostics
}
