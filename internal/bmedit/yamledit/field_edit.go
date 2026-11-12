package yamledit

import (
	"encoding/json"
	"fmt"

	"gopkg.in/yaml.v3"
)

// AppendField adds a minimal field mapping to entities[entityIdx].fields.
func AppendField(root *yaml.Node, entityIdx int, name, typ string) ([]byte, error) {
	if name == "" || typ == "" {
		return nil, fmt.Errorf("field name and type required")
	}
	entSteps := []Step{{Key: "entities", Index: entityIdx}}
	ent, err := ResolveNode(root, entSteps)
	if err != nil {
		return nil, err
	}
	seq, err := mappingValue(ent, "fields")
	if err != nil {
		seq = &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
		if err := appendMappingNode(ent, "fields", seq); err != nil {
			return nil, err
		}
	}
	field := &yaml.Node{
		Kind: yaml.MappingNode,
		Tag:  "!!map",
		Content: []*yaml.Node{
			{Kind: yaml.ScalarNode, Value: "name"},
			{Kind: yaml.ScalarNode, Tag: "!!str", Value: name},
			{Kind: yaml.ScalarNode, Value: "type"},
			{Kind: yaml.ScalarNode, Tag: "!!str", Value: typ},
		},
	}
	if err := InsertIntoSequence(seq, len(seq.Content), field); err != nil {
		return nil, err
	}
	return encodeRoot(root)
}

// RemoveField removes entities[entityIdx].fields[fieldIdx].
func RemoveField(root *yaml.Node, entityIdx, fieldIdx int) ([]byte, error) {
	entSteps := []Step{{Key: "entities", Index: entityIdx}}
	ent, err := ResolveNode(root, entSteps)
	if err != nil {
		return nil, err
	}
	seq, err := mappingValue(ent, "fields")
	if err != nil {
		return nil, fmt.Errorf("no fields")
	}
	if err := DeleteNode(seq, "", fieldIdx); err != nil {
		return nil, err
	}
	return encodeRoot(root)
}

// SetFieldAttr sets a scalar or bool on entities[entityIdx].fields[fieldIdx].
func SetFieldAttr(root *yaml.Node, entityIdx, fieldIdx int, key, value string, asBool bool) ([]byte, error) {
	field, err := resolveField(root, entityIdx, fieldIdx)
	if err != nil {
		return nil, err
	}
	if asBool {
		if err := setMappingBool(field, key, value == "true" || value == "1"); err != nil {
			return nil, err
		}
	} else {
		if err := setMappingScalar(field, key, value); err != nil {
			return nil, err
		}
	}
	return encodeRoot(root)
}

// SetFieldAttrJSON sets a non-scalar field property (e.g. values: []).
func SetFieldAttrJSON(root *yaml.Node, entityIdx, fieldIdx int, key string, jsonVal json.RawMessage) ([]byte, error) {
	field, err := resolveField(root, entityIdx, fieldIdx)
	if err != nil {
		return nil, err
	}
	var v any
	if err := json.Unmarshal(jsonVal, &v); err != nil {
		return nil, err
	}
	node, err := anyToYAMLNode(v)
	if err != nil {
		return nil, err
	}
	if err := setMappingNode(field, key, node); err != nil {
		return nil, err
	}
	return encodeRoot(root)
}

// SetEntityAttr sets a scalar on entities[entityIdx].
func SetEntityAttr(root *yaml.Node, entityIdx int, key, value string) ([]byte, error) {
	entSteps := []Step{{Key: "entities", Index: entityIdx}}
	ent, err := ResolveNode(root, entSteps)
	if err != nil {
		return nil, err
	}
	if err := setMappingScalar(ent, key, value); err != nil {
		return nil, err
	}
	return encodeRoot(root)
}

// SetEntityAttrJSON sets a list/map entity property (list_columns, form_fields).
func SetEntityAttrJSON(root *yaml.Node, entityIdx int, key string, jsonVal json.RawMessage) ([]byte, error) {
	entSteps := []Step{{Key: "entities", Index: entityIdx}}
	ent, err := ResolveNode(root, entSteps)
	if err != nil {
		return nil, err
	}
	var v any
	if err := json.Unmarshal(jsonVal, &v); err != nil {
		return nil, err
	}
	node, err := anyToYAMLNode(v)
	if err != nil {
		return nil, err
	}
	if err := setMappingNode(ent, key, node); err != nil {
		return nil, err
	}
	return encodeRoot(root)
}

func resolveField(root *yaml.Node, entityIdx, fieldIdx int) (*yaml.Node, error) {
	steps, _ := ParseLocation(fmt.Sprintf("entities[%d].fields[%d]", entityIdx, fieldIdx))
	f, err := ResolveNode(root, steps)
	if err != nil {
		return nil, err
	}
	if f.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("field is not a mapping")
	}
	return f, nil
}

func setMappingBool(m *yaml.Node, key string, value bool) error {
	if m.Kind != yaml.MappingNode {
		return fmt.Errorf("not a mapping")
	}
	val := "false"
	tag := "!!bool"
	if value {
		val = "true"
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			m.Content[i+1].Kind = yaml.ScalarNode
			m.Content[i+1].Tag = tag
			m.Content[i+1].Value = val
			return nil
		}
	}
	m.Content = append(m.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Value: key},
		&yaml.Node{Kind: yaml.ScalarNode, Tag: tag, Value: val},
	)
	return nil
}
