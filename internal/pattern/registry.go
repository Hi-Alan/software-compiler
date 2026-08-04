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
		if value.Tag != "!!str" || value.Value == "" {
			return fmt.Errorf("pattern must be a non-empty string or a {name, params} mapping")
		}
		p.Name = value.Value
		return nil
	}
	if value.Kind != yaml.MappingNode {
		return fmt.Errorf("pattern must be a string or a {name, params} mapping")
	}
	for i := 0; i < len(value.Content); i += 2 {
		key := value.Content[i].Value
		if key != "name" && key != "params" {
			return fmt.Errorf("unknown pattern property %q", key)
		}
	}
	var m struct {
		Name   string         `yaml:"name"`
		Params map[string]any `yaml:"params"`
	}
	if err := value.Decode(&m); err != nil {
		return err
	}
	if m.Name == "" {
		return fmt.Errorf("pattern name is required")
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
	Values   []string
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
	r.Register(LifecyclePattern{})
	r.Register(OwnershipPattern{})
	r.Register(RBACPattern{})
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

	merger := newCapabilityMerger(entity.Name)
	seenPatterns := map[string]bool{}
	for _, ref := range patterns {
		if seenPatterns[ref.Name] {
			return nil, fmt.Errorf("entity %s: pattern %q is duplicated (PAT-002)", entity.Name, ref.Name)
		}
		seenPatterns[ref.Name] = true

		p, ok := r.byName[ref.Name]
		if !ok {
			return nil, fmt.Errorf("entity %s: unknown pattern %q (PAT-001)", entity.Name, ref.Name)
		}
		frag, err := p.Expand(ExpandContext{Entity: entity, Params: ref.Params})
		if err != nil {
			return nil, err
		}
		if err := merger.merge(ref.Name, frag); err != nil {
			return nil, err
		}
	}
	if err := validateMergedCapabilities(entity.Name, &merger.out); err != nil {
		return nil, err
	}
	return &merger.out, nil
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
