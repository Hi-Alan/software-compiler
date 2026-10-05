// Package patternref is the leaf package holding the PatternRef declaration
// type shared by the Business IR and the Pattern registry.
//
// It exists to keep internal/bir from importing internal/pattern (S3a-0,
// reverse-dependency fix ① of S3-0 report §7.4.2): a BIR document declares
// pattern refs, and the pattern registry expands them, so the type must live
// below both. This package imports only yaml — no compiler-internal packages —
// so it is a legal dependency of both sides.
package patternref

import (
	"fmt"

	"gopkg.in/yaml.v3"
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
