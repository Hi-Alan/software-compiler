package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"

	"gopkg.in/yaml.v3"
)

func loadTree(raw []byte) (*yaml.Node, error) {
	var node yaml.Node
	if len(bytes.TrimSpace(raw)) != 0 {
		if err := yaml.Unmarshal(raw, &node); err != nil {
			return nil, fmt.Errorf("parse YAML: %w", err)
		}
		if node.Kind == 0 {
			node.Kind = yaml.DocumentNode
		}
		if node.Kind == yaml.DocumentNode && len(node.Content) == 0 {
			node.Content = []*yaml.Node{{Kind: yaml.MappingNode, Tag: "!!map"}}
		}
		return &node, nil
	}
	node.Kind = yaml.DocumentNode
	node.Content = []*yaml.Node{{Kind: yaml.MappingNode, Tag: "!!map"}}
	return &node, nil
}

func rootNode(doc *yaml.Node) *yaml.Node {
	if doc.Kind == yaml.DocumentNode && len(doc.Content) > 0 {
		return doc.Content[0]
	}
	return doc
}

func marshalTree(doc *yaml.Node) ([]byte, error) {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(doc); err != nil {
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// patchSegments accepts the frontend's JSON Pointer (/entities/0/name), the
// legacy dotted/bracket form (entities[0].name), and a bare root "$" or "/".
func valueNode(raw json.RawMessage) (*yaml.Node, error) {
	var value any
	if len(raw) == 0 || string(raw) == "null" {
		value = nil
	} else {
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.UseNumber()
		if err := dec.Decode(&value); err != nil {
			return nil, fmt.Errorf("parse patch value: %w", err)
		}
	}
	// json.Decoder with UseNumber preserves integers, but json.Number has no
	// YAML representation: yaml.Marshal renders it as a quoted string, which
	// turns a patched `depth: 1` into `depth: "1"` and makes the compiler
	// reject every numeric edit. Materialize JSON numbers as Go numbers before
	// the YAML marshal so the document keeps its scalar types.
	value = materializeJSONNumbers(value)
	var node yaml.Node
	body, err := yaml.Marshal(value)
	if err != nil {
		return nil, err
	}
	if err := yaml.Unmarshal(body, &node); err != nil {
		return nil, err
	}
	if node.Kind == yaml.DocumentNode && len(node.Content) > 0 {
		return cloneNode(node.Content[0]), nil
	}
	return cloneNode(&node), nil
}

func cloneNode(n *yaml.Node) *yaml.Node {
	if n == nil {
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null", Value: "null"}
	}
	c := *n
	c.Content = make([]*yaml.Node, len(n.Content))
	for i, child := range n.Content {
		c.Content[i] = cloneNode(child)
	}
	c.Alias = nil
	return &c
}

func scalarNode(value string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value}
}

func lookupMapValue(parent *yaml.Node, key string) (*yaml.Node, bool) {
	if parent.Kind != yaml.MappingNode {
		return nil, false
	}
	for i := 0; i+1 < len(parent.Content); i += 2 {
		if parent.Content[i].Value == key {
			return parent.Content[i+1], true
		}
	}
	return nil, false
}

func setMapValue(parent *yaml.Node, key string, value *yaml.Node) error {
	if parent.Kind == 0 {
		*parent = yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	}
	if parent.Kind != yaml.MappingNode {
		return fmt.Errorf("expected mapping at %q", key)
	}
	for i := 0; i+1 < len(parent.Content); i += 2 {
		if parent.Content[i].Value == key {
			parent.Content[i+1] = value
			return nil
		}
	}
	parent.Content = append(parent.Content, scalarNode(key), value)
	return nil
}

func removeMapValue(parent *yaml.Node, key string) error {
	if parent.Kind != yaml.MappingNode {
		return fmt.Errorf("expected mapping at %q", key)
	}
	for i := 0; i+1 < len(parent.Content); i += 2 {
		if parent.Content[i].Value == key {
			parent.Content = append(parent.Content[:i], parent.Content[i+2:]...)
			return nil
		}
	}
	return fmt.Errorf("key %q not found", key)
}

func sequenceIndex(part string) (int, bool) {
	n, err := strconv.Atoi(part)
	return n, err == nil && n >= 0
}

// parentAt resolves the parent and final key. Missing intermediate containers
// are created only for set/add, never silently for remove/move/rename.
func yamlScalarString(node *yaml.Node) string {
	if node == nil || node.Kind != yaml.ScalarNode {
		return ""
	}
	return node.Value
}

func yamlNodeToJSON(node *yaml.Node) any {
	if node == nil {
		return nil
	}
	switch node.Kind {
	case yaml.DocumentNode:
		if len(node.Content) == 0 {
			return nil
		}
		return yamlNodeToJSON(node.Content[0])
	case yaml.MappingNode:
		out := map[string]any{}
		for i := 0; i+1 < len(node.Content); i += 2 {
			out[node.Content[i].Value] = yamlNodeToJSON(node.Content[i+1])
		}
		return out
	case yaml.SequenceNode:
		out := make([]any, 0, len(node.Content))
		for _, child := range node.Content {
			out = append(out, yamlNodeToJSON(child))
		}
		return out
	case yaml.ScalarNode:
		switch node.Tag {
		case "!!null":
			return nil
		case "!!bool":
			return node.Value == "true"
		case "!!int", "!!float":
			var n json.Number
			if err := json.Unmarshal([]byte(node.Value), &n); err == nil {
				return n
			}
			return node.Value
		default:
			return node.Value
		}
	default:
		return nil
	}
}

func payloadKey(value *yaml.Node) (string, *yaml.Node, bool) {
	if value == nil || value.Kind != yaml.MappingNode {
		return "", value, false
	}
	raw, err := json.Marshal(yamlNodeToJSON(value))
	if err != nil {
		return "", value, false
	}
	var payload map[string]json.RawMessage
	if err := json.Unmarshal(raw, &payload); err != nil {
		return "", value, false
	}
	keyRaw, ok := payload["key"]
	if !ok {
		return "", value, false
	}
	var key string
	if json.Unmarshal(keyRaw, &key) != nil || key == "" {
		return "", value, false
	}
	inner, ok := payload["value"]
	if !ok {
		return key, value, true
	}
	converted, err := valueNode(inner)
	if err != nil {
		return "", value, false
	}
	return key, converted, true
}

// materializeJSONNumbers converts json.Number values (and the containers that
// hold them) into the Go ints/floats yaml.v3 can spell as YAML numbers.
func materializeJSONNumbers(value any) any {
	switch typed := value.(type) {
	case json.Number:
		if integer, err := typed.Int64(); err == nil {
			return integer
		}
		if floating, err := typed.Float64(); err == nil {
			return floating
		}
		return typed.String()
	case map[string]any:
		out := make(map[string]any, len(typed))
		for key, child := range typed {
			out[key] = materializeJSONNumbers(child)
		}
		return out
	case []any:
		out := make([]any, len(typed))
		for index, child := range typed {
			out[index] = materializeJSONNumbers(child)
		}
		return out
	default:
		return value
	}
}
