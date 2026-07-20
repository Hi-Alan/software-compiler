package bir

import (
	"fmt"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/pattern"
)

var allowedFieldTypes = map[string]bool{
	"string":    true,
	"enum":      true,
	"reference": true,
}

var allowedRelationTypes = map[string]bool{
	"collection": true,
	"reference":  true,
}

// Validate checks Business IR structural and whitelist constraints.
func Validate(doc *Document) error {
	if doc.Version == "" {
		return fmt.Errorf("version is required")
	}
	if doc.App.Name == "" {
		return fmt.Errorf("app.name is required")
	}
	if len(doc.Entities) == 0 {
		return fmt.Errorf("entities must not be empty")
	}

	names := map[string]bool{}
	for i, e := range doc.Entities {
		path := fmt.Sprintf("entities[%d]", i)
		if e.Name == "" {
			return fmt.Errorf("%s.name is required", path)
		}
		if names[e.Name] {
			return fmt.Errorf("%s.name %q is duplicated", path, e.Name)
		}
		names[e.Name] = true
		if e.Label == "" {
			return fmt.Errorf("%s (%s).label is required", path, e.Name)
		}
		if len(e.Patterns) == 0 {
			return fmt.Errorf("%s (%s).patterns must not be empty", path, e.Name)
		}
		for _, p := range e.Patterns {
			if !pattern.DefaultRegistry().IsKnown(p) {
				allowed := strings.Join(pattern.DefaultRegistry().KnownNames(), ", ")
				return fmt.Errorf("%s (%s).patterns: unsupported %q (allowed: %s)", path, e.Name, p, allowed)
			}
		}
		if len(e.Fields) == 0 {
			return fmt.Errorf("%s (%s).fields must not be empty", path, e.Name)
		}
		fieldNames := map[string]bool{}
		for j, f := range e.Fields {
			fp := fmt.Sprintf("%s.fields[%d]", path, j)
			if f.Name == "" {
				return fmt.Errorf("%s.name is required", fp)
			}
			if fieldNames[f.Name] {
				return fmt.Errorf("%s.name %q is duplicated", fp, f.Name)
			}
			fieldNames[f.Name] = true
			if !allowedFieldTypes[f.Type] {
				return fmt.Errorf("%s (%s).type unsupported %q (allowed: string, enum, reference)", fp, f.Name, f.Type)
			}
			if f.Type == "enum" && len(f.Values) == 0 {
				return fmt.Errorf("%s (%s): enum requires values", fp, f.Name)
			}
			if f.Type == "reference" && f.Target == "" {
				return fmt.Errorf("%s (%s): reference requires target", fp, f.Name)
			}
		}
		for j, r := range e.Relations {
			rp := fmt.Sprintf("%s.relations[%d]", path, j)
			if r.Name == "" {
				return fmt.Errorf("%s.name is required", rp)
			}
			if !allowedRelationTypes[r.Type] {
				return fmt.Errorf("%s (%s).type unsupported %q (allowed: collection, reference)", rp, r.Name, r.Type)
			}
			if r.Target == "" {
				return fmt.Errorf("%s (%s).target is required", rp, r.Name)
			}
		}
	}

	for _, e := range doc.Entities {
		for _, f := range e.Fields {
			if f.Type == "reference" && !names[f.Target] {
				return fmt.Errorf("entity %s field %s: reference target %q not found", e.Name, f.Name, f.Target)
			}
		}
		for _, r := range e.Relations {
			if !names[r.Target] {
				return fmt.Errorf("entity %s relation %s: target %q not found", e.Name, r.Name, r.Target)
			}
		}
	}

	return nil
}
