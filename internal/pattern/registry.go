package pattern

import (
	"fmt"
	"sort"

	"github.com/Alan/SoftwareCompiler/internal/capir"
)

// HostField is the minimal field view needed for Pattern expansion.
type HostField struct {
	Name string
	Type string
}

// HostEntity is the minimal entity view needed for Pattern expansion.
type HostEntity struct {
	Name       string
	Label      string
	Fields     []HostField
	ListCols   []string
	FormFields []string
}

// ExpandContext supplies host entity context for Pattern expansion.
type ExpandContext struct {
	Entity HostEntity
	Params map[string]any
}

// Pattern expands one PatternInstance into portable capability fragments.
type Pattern interface {
	Name() string
	Expand(ctx ExpandContext) (capir.EntityCapabilities, error)
}

// Registry holds registered Pattern implementations.
type Registry struct {
	byName map[string]Pattern
}

// DefaultRegistry returns the MVP registry with built-in patterns.
func DefaultRegistry() *Registry {
	r := &Registry{byName: map[string]Pattern{}}
	r.Register(CrudPattern{})
	return r
}

// Register adds a pattern to the registry.
func (r *Registry) Register(p Pattern) {
	if r.byName == nil {
		r.byName = map[string]Pattern{}
	}
	r.byName[p.Name()] = p
}

// KnownNames returns sorted registered pattern names.
func (r *Registry) KnownNames() []string {
	names := make([]string, 0, len(r.byName))
	for n := range r.byName {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// IsKnown reports whether name is registered.
func (r *Registry) IsKnown(name string) bool {
	_, ok := r.byName[name]
	return ok
}

// ExpandEntity expands all patterns declared on an entity and merges the results.
func (r *Registry) ExpandEntity(entity HostEntity, patternNames []string) (*capir.EntityCapabilities, error) {
	if len(patternNames) == 0 {
		return nil, nil
	}

	var merged *capir.EntityCapabilities
	for _, name := range patternNames {
		p, ok := r.byName[name]
		if !ok {
			return nil, fmt.Errorf("entity %s: unknown pattern %q (PAT-001)", entity.Name, name)
		}
		frag, err := p.Expand(ExpandContext{Entity: entity, Params: nil})
		if err != nil {
			return nil, err
		}
		merged = mergeCapabilities(merged, &frag)
	}
	return merged, nil
}

func mergeCapabilities(dst, src *capir.EntityCapabilities) *capir.EntityCapabilities {
	if src == nil {
		return dst
	}
	if dst == nil {
		out := *src
		return &out
	}
	dst.Patterns = appendUnique(dst.Patterns, src.Patterns...)
	dst.EmitSchema = dst.EmitSchema || src.EmitSchema
	dst.Endpoints = append(dst.Endpoints, src.Endpoints...)
	dst.APIs = append(dst.APIs, src.APIs...)
	dst.Menus = append(dst.Menus, src.Menus...)
	dst.Pages = append(dst.Pages, src.Pages...)
	return dst
}

func appendUnique(dst []string, items ...string) []string {
	seen := map[string]bool{}
	for _, s := range dst {
		seen[s] = true
	}
	for _, s := range items {
		if !seen[s] {
			dst = append(dst, s)
			seen[s] = true
		}
	}
	return dst
}

// HostEntityFrom converts a host entity snapshot for Pattern expansion.
func HostEntityFrom(name, label string, fields []HostField, listCols, formFields []string) HostEntity {
	return HostEntity{
		Name:       name,
		Label:      label,
		Fields:     fields,
		ListCols:   listCols,
		FormFields: formFields,
	}
}
