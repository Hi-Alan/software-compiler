package yamledit

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// SetKey renames a mapping key on the parent of node (node must be a value child).
func SetKey(parent *yaml.Node, oldKey, newKey string) error {
	if parent == nil || parent.Kind != yaml.MappingNode {
		return fmt.Errorf("parent must be mapping")
	}
	for i := 0; i < len(parent.Content); i += 2 {
		if parent.Content[i].Value == oldKey {
			parent.Content[i].Value = newKey
			return nil
		}
	}
	return fmt.Errorf("key %q not found", oldKey)
}

// DeleteNode removes a mapping entry by key or sequence index.
func DeleteNode(parent *yaml.Node, key string, index int) error {
	switch parent.Kind {
	case yaml.MappingNode:
		for i := 0; i < len(parent.Content); i += 2 {
			if parent.Content[i].Value == key {
				parent.Content = append(parent.Content[:i], parent.Content[i+2:]...)
				return nil
			}
		}
		return fmt.Errorf("key %q not found", key)
	case yaml.SequenceNode:
		if index < 0 || index >= len(parent.Content) {
			return fmt.Errorf("index out of range")
		}
		parent.Content = append(parent.Content[:index], parent.Content[index+1:]...)
		return nil
	default:
		return fmt.Errorf("unsupported parent kind")
	}
}

// InsertIntoSequence inserts value at index in sequence (index may equal len for append).
func InsertIntoSequence(seq *yaml.Node, index int, value *yaml.Node) error {
	if seq.Kind != yaml.SequenceNode {
		return fmt.Errorf("not a sequence")
	}
	if index < 0 || index > len(seq.Content) {
		return fmt.Errorf("index out of range")
	}
	head := seq.Content[:index]
	tail := seq.Content[index:]
	seq.Content = append(append(head, value), tail...)
	return nil
}

// AppendMappingKey adds key -> value to mapping (fails if key exists).
func AppendMappingKey(m *yaml.Node, key, value string) error {
	if m.Kind != yaml.MappingNode {
		return fmt.Errorf("not a mapping")
	}
	for i := 0; i < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return fmt.Errorf("key %q already exists", key)
		}
	}
	m.Content = append(m.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Value: key},
		&yaml.Node{Kind: yaml.ScalarNode, Value: value},
	)
	return nil
}
