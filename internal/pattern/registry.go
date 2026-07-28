package pattern

import (
	"fmt"
	"sort"

	"gopkg.in/yaml.v3"

	"github.com/Alan/SoftwareCompiler/internal/capir"
)

// PatternRef is a pattern declaration with optional params.
// In YAML it may be written as a scalar string ("crud") or a mapping
// ({name: master-detail, params: {child: QuoteLine}}). MarshalYAML prefers
// the scalar form when there are no params so existing goldens stay stable.
type PatternRef struct {
	Name   string
	Params map[string]any
}

// MarshalYAML emits a scalar when there are no params, else a mapping.
func (p PatternRef) MarshalYAML() (interface{}, error) {
	if len(p.Params) == 0 {
		return p.Name, nil
	}
	return map[string]interface{}{"name": p.Name, "params": p.Params}, nil
}

// UnmarshalYAML accepts either a scalar string or a {name, params} mapping.
func (p *PatternRef) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind == yaml.ScalarNode {
		p.Name = value.Value
		return nil
	}
	var m struct {
		Name   string         `yaml:"name"`
		Params map[string]any `yaml:"params"`
	}
	if err := value.Decode(&m); err != nil {
		return err
	}
	p.Name = m.Name
	p.Params = m.Params
	return nil
}

// HostField is the minimal field view needed for Pattern expansion.
type HostField struct {
	Name     string
	Type     string
	Required bool
	Target   string
	Strength string
	OnDelete string
}

// HostRelation is the minimal relation view needed for Pattern expansion.
type HostRelation struct {
	Name     string
	Type     string
	Target   string
	Strength string
	OnDelete string
}

// HostEntity is the minimal entity view needed for Pattern expansion.
type HostEntity struct {
	Name       string
	Label      string
	Fields     []HostField
	ListCols   []string
	FormFields []string
	Relations  []HostRelation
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
	r.Register(MasterDetailPattern{})
	r.Register(LookupPattern{})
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
func (r *Registry) ExpandEntity(entity HostEntity, patterns []PatternRef) (*capir.EntityCapabilities, error) {
	if len(patterns) == 0 {
		return nil, nil
	}

	var merged *capir.EntityCapabilities
	for _, ref := range patterns {
		p, ok := r.byName[ref.Name]
		if !ok {
			return nil, fmt.Errorf("entity %s: unknown pattern %q (PAT-001)", entity.Name, ref.Name)
		}
		frag, err := p.Expand(ExpandContext{Entity: entity, Params: ref.Params})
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
	dst.Relations = appendRelations(dst.Relations, src.Relations...)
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

// appendRelations merges relation fragments, deduplicating by name+kind.
func appendRelations(dst []capir.EntityRelation, items ...capir.EntityRelation) []capir.EntityRelation {
	seen := map[string]bool{}
	for _, r := range dst {
		seen[r.Name+"|"+r.Kind] = true
	}
	for _, r := range items {
		key := r.Name + "|" + r.Kind
		if seen[key] {
			continue
		}
		seen[key] = true
		dst = append(dst, r)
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
