package yamledit

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// AppendRelation adds a relation mapping to entities[entityIdx].
func AppendRelation(root *yaml.Node, entityIdx int, name, relType, target string) ([]byte, error) {
	if name == "" || relType == "" || target == "" {
		return nil, fmt.Errorf("relation name, type, target required")
	}
	entSteps := []Step{{Key: "entities", Index: entityIdx}}
	ent, err := ResolveNode(root, entSteps)
	if err != nil {
		return nil, err
	}
	seq, err := mappingValue(ent, "relations")
	if err != nil {
		seq = &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
		if err := appendMappingNode(ent, "relations", seq); err != nil {
			return nil, err
		}
	}
	rel := &yaml.Node{
		Kind: yaml.MappingNode,
		Tag:  "!!map",
		Content: []*yaml.Node{
			{Kind: yaml.ScalarNode, Value: "name"},
			{Kind: yaml.ScalarNode, Tag: "!!str", Value: name},
			{Kind: yaml.ScalarNode, Value: "type"},
			{Kind: yaml.ScalarNode, Tag: "!!str", Value: relType},
			{Kind: yaml.ScalarNode, Value: "target"},
			{Kind: yaml.ScalarNode, Tag: "!!str", Value: target},
		},
	}
	if err := InsertIntoSequence(seq, len(seq.Content), rel); err != nil {
		return nil, err
	}
	return encodeRoot(root)
}

// RemoveRelation removes relations[relationIdx] on entities[entityIdx].
func RemoveRelation(root *yaml.Node, entityIdx, relationIdx int) ([]byte, error) {
	entSteps := []Step{{Key: "entities", Index: entityIdx}}
	ent, err := ResolveNode(root, entSteps)
	if err != nil {
		return nil, err
	}
	seq, err := mappingValue(ent, "relations")
	if err != nil {
		return nil, fmt.Errorf("no relations")
	}
	if err := DeleteNode(seq, "", relationIdx); err != nil {
		return nil, err
	}
	return encodeRoot(root)
}

// SetRelationAttr sets a scalar attribute on a relation entry.
func SetRelationAttr(root *yaml.Node, entityIdx, relationIdx int, key, value string) ([]byte, error) {
	steps, _ := ParseLocation(fmt.Sprintf("entities[%d].relations[%d]", entityIdx, relationIdx))
	rel, err := ResolveNode(root, steps)
	if err != nil {
		return nil, err
	}
	if rel.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("relation not mapping")
	}
	if err := setMappingScalar(rel, key, value); err != nil {
		return nil, err
	}
	return encodeRoot(root)
}
