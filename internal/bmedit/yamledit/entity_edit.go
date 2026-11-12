package yamledit

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// AppendEntity appends a minimal entity to the document.
func AppendEntity(root *yaml.Node, name, label string) ([]byte, error) {
	if name == "" {
		return nil, fmt.Errorf("entity name required")
	}
	doc := docRoot(root)
	if doc.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("document root must be mapping")
	}
	seq, err := mappingValue(doc, "entities")
	if err != nil {
		seq = &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
		if err := appendMappingNode(doc, "entities", seq); err != nil {
			return nil, err
		}
	}
	ent := &yaml.Node{
		Kind: yaml.MappingNode,
		Tag:  "!!map",
		Content: []*yaml.Node{
			{Kind: yaml.ScalarNode, Value: "name"},
			{Kind: yaml.ScalarNode, Tag: "!!str", Value: name},
			{Kind: yaml.ScalarNode, Value: "fields"},
			{Kind: yaml.SequenceNode, Tag: "!!seq"},
			{Kind: yaml.ScalarNode, Value: "patterns"},
			{Kind: yaml.SequenceNode, Tag: "!!seq", Content: []*yaml.Node{
				{Kind: yaml.ScalarNode, Tag: "!!str", Value: "crud"},
			}},
		},
	}
	if label != "" {
		ent.Content = append(ent.Content,
			&yaml.Node{Kind: yaml.ScalarNode, Value: "label"},
			&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: label},
		)
	}
	if err := InsertIntoSequence(seq, len(seq.Content), ent); err != nil {
		return nil, err
	}
	return encodeRoot(root)
}

// RemoveEntity removes entities[entityIdx].
func RemoveEntity(root *yaml.Node, entityIdx int) ([]byte, error) {
	doc := docRoot(root)
	seq, err := mappingValue(doc, "entities")
	if err != nil {
		return nil, err
	}
	if err := DeleteNode(seq, "", entityIdx); err != nil {
		return nil, err
	}
	return encodeRoot(root)
}
