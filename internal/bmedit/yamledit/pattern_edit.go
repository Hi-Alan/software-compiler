package yamledit

import (
	"bytes"
	"encoding/json"
	"fmt"

	"gopkg.in/yaml.v3"
)

func docRoot(root *yaml.Node) *yaml.Node {
	if root.Kind == yaml.DocumentNode && len(root.Content) > 0 {
		return root.Content[0]
	}
	return root
}

// AppendPattern appends a pattern ref (scalar name) to entities[entityIdx].patterns.
func AppendPattern(root *yaml.Node, entityIdx int, patternName string) ([]byte, error) {
	entSteps := []Step{{Key: "entities", Index: entityIdx}}
	ent, err := ResolveNode(root, entSteps)
	if err != nil {
		return nil, err
	}
	seq, err := mappingValue(ent, "patterns")
	if err != nil {
		seq = &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
		if err := appendMappingNode(ent, "patterns", seq); err != nil {
			return nil, err
		}
	}
	if seq.Kind != yaml.SequenceNode {
		return nil, fmt.Errorf("patterns is not a sequence")
	}
	ref := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: patternName}
	if err := InsertIntoSequence(seq, len(seq.Content), ref); err != nil {
		return nil, err
	}
	return encodeRoot(root)
}

// RemovePattern removes patterns[patternIdx] from entities[entityIdx].
func RemovePattern(root *yaml.Node, entityIdx, patternIdx int) ([]byte, error) {
	entSteps := []Step{{Key: "entities", Index: entityIdx}}
	ent, err := ResolveNode(root, entSteps)
	if err != nil {
		return nil, err
	}
	seq, err := mappingValue(ent, "patterns")
	if err != nil {
		return nil, fmt.Errorf("no patterns")
	}
	if err := DeleteNode(seq, "", patternIdx); err != nil {
		return nil, err
	}
	return encodeRoot(root)
}

// SetPatternParam sets entities[entityIdx].patterns[patternIdx].params[paramKey] to a scalar.
func SetPatternParam(root *yaml.Node, entityIdx, patternIdx int, paramKey, value string) ([]byte, error) {
	loc := fmt.Sprintf("entities[%d].patterns[%d]", entityIdx, patternIdx)
	steps, _ := ParseLocation(loc)
	pat, err := ResolveNode(root, steps)
	if err != nil {
		return nil, err
	}
	name, err := patternRefName(pat)
	if err != nil {
		return nil, err
	}
	if err := ensurePatternMapping(pat, name); err != nil {
		return nil, err
	}
	params, err := mappingValue(pat, "params")
	if err != nil {
		params = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		if err := appendMappingNode(pat, "params", params); err != nil {
			return nil, err
		}
	}
	if err := setMappingScalar(params, paramKey, value); err != nil {
		return nil, err
	}
	return encodeRoot(root)
}

// SetPatternParamJSON sets a param from JSON (scalar, array, or object).
func SetPatternParamJSON(root *yaml.Node, entityIdx, patternIdx int, paramKey string, jsonVal json.RawMessage) ([]byte, error) {
	steps, _ := ParseLocation(fmt.Sprintf("entities[%d].patterns[%d]", entityIdx, patternIdx))
	pat, err := ResolveNode(root, steps)
	if err != nil {
		return nil, err
	}
	name, err := patternRefName(pat)
	if err != nil {
		return nil, err
	}
	if err := ensurePatternMapping(pat, name); err != nil {
		return nil, err
	}
	params, err := mappingValue(pat, "params")
	if err != nil {
		params = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		if err := appendMappingNode(pat, "params", params); err != nil {
			return nil, err
		}
	}
	var v any
	if err := json.Unmarshal(jsonVal, &v); err != nil {
		return nil, err
	}
	node, err := anyToYAMLNode(v)
	if err != nil {
		return nil, err
	}
	if err := setMappingNode(params, paramKey, node); err != nil {
		return nil, err
	}
	return encodeRoot(root)
}

func patternRefName(pat *yaml.Node) (string, error) {
	if pat.Kind == yaml.ScalarNode {
		return pat.Value, nil
	}
	if pat.Kind != yaml.MappingNode {
		return "", fmt.Errorf("pattern ref must be scalar or mapping")
	}
	n, err := mappingValue(pat, "name")
	if err != nil {
		return "", err
	}
	if n.Kind != yaml.ScalarNode {
		return "", fmt.Errorf("pattern name must be scalar")
	}
	return n.Value, nil
}

func ensurePatternMapping(pat *yaml.Node, name string) error {
	if pat.Kind == yaml.MappingNode {
		return nil
	}
	if pat.Kind != yaml.ScalarNode {
		return fmt.Errorf("unexpected pattern node")
	}
	*pat = yaml.Node{
		Kind: yaml.MappingNode,
		Tag:  "!!map",
		Content: []*yaml.Node{
			{Kind: yaml.ScalarNode, Value: "name"},
			{Kind: yaml.ScalarNode, Tag: "!!str", Value: name},
			{Kind: yaml.ScalarNode, Value: "params"},
			{Kind: yaml.MappingNode, Tag: "!!map"},
		},
	}
	return nil
}

func mappingValue(m *yaml.Node, key string) (*yaml.Node, error) {
	if m.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("not a mapping")
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1], nil
		}
	}
	return nil, fmt.Errorf("key %q not found", key)
}

func appendMappingNode(m *yaml.Node, key string, val *yaml.Node) error {
	if m.Kind != yaml.MappingNode {
		return fmt.Errorf("not a mapping")
	}
	m.Content = append(m.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Value: key},
		val,
	)
	return nil
}

func setMappingScalar(m *yaml.Node, key, value string) error {
	if m.Kind != yaml.MappingNode {
		return fmt.Errorf("not a mapping")
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			SetScalar(m.Content[i+1], value)
			return nil
		}
	}
	m.Content = append(m.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Value: key},
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value},
	)
	return nil
}

func setMappingNode(m *yaml.Node, key string, val *yaml.Node) error {
	if m.Kind != yaml.MappingNode {
		return fmt.Errorf("not a mapping")
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			m.Content[i+1] = val
			return nil
		}
	}
	m.Content = append(m.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Value: key},
		val,
	)
	return nil
}

func anyToYAMLNode(v any) (*yaml.Node, error) {
	b, err := yaml.Marshal(v)
	if err != nil {
		return nil, err
	}
	var n yaml.Node
	if err := yaml.Unmarshal(b, &n); err != nil {
		return nil, err
	}
	if n.Kind == yaml.DocumentNode && len(n.Content) > 0 {
		return n.Content[0], nil
	}
	return &n, nil
}

func encodeRoot(root *yaml.Node) ([]byte, error) {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(root); err != nil {
		return nil, err
	}
	_ = enc.Close()
	return buf.Bytes(), nil
}
