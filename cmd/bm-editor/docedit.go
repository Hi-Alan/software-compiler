package main

// This file is a local adapter for internal/bmedit/docedit. The request and
// response shapes match the agreed package contract exactly:
//
//   type Patch struct { Doc, Op, Path string; Value json.RawMessage; Index *int; Key string }
//   LoadTree([]byte) (*yaml.Node,error)
//   ApplyAll(*yaml.Node, []Patch) error
//   MarshalTree(*yaml.Node) ([]byte,error)
//
// INTEGRATION: replace loadTree/applyPatches/marshalTree with the package
// functions when the concurrent package lands. No HTTP field changes.

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	docBIR      = "bir"
	docPS       = "ps"
	birFilename = "business.ir.yaml"
	psFilename  = "presentation.yaml"
)

type documentPatch struct {
	Doc   string          `json:"doc"`
	Op    string          `json:"op"`
	Path  string          `json:"path"`
	Value json.RawMessage `json:"value,omitempty"`
	Index *int            `json:"index,omitempty"`
	Key   string          `json:"key,omitempty"`
}

func canonicalDoc(doc string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(doc)) {
	case "", docBIR, "business_ir", "business.ir", birFilename:
		return docBIR, nil
	case docPS, "presentation", "presentation_spec", psFilename:
		return docPS, nil
	default:
		return "", fmt.Errorf("unknown document %q (expected bir or ps)", doc)
	}
}

func filenameForDoc(doc string) string {
	if doc == docPS {
		return psFilename
	}
	return birFilename
}

// loadTree mirrors docedit.LoadTree. An empty document is an empty YAML map,
// not a null node, so a first patch can add a root key.
func patchSegments(raw string) ([]string, error) {
	s := strings.TrimSpace(raw)
	if s == "" || s == "$" || s == "/" || s == "#" {
		return nil, nil
	}
	if strings.HasPrefix(s, "#") {
		s = s[1:]
	}
	if strings.HasPrefix(s, "/") {
		parts := strings.Split(strings.TrimPrefix(s, "/"), "/")
		out := make([]string, 0, len(parts))
		for _, part := range parts {
			if part == "" {
				continue
			}
			out = append(out, strings.ReplaceAll(strings.ReplaceAll(part, "~1", "/"), "~0", "~"))
		}
		return out, nil
	}
	// Convert brackets to dot separators, then split. Quote characters inside
	// quoted keys are not part of this compact path grammar.
	s = strings.ReplaceAll(s, "[", ".")
	s = strings.ReplaceAll(s, "]", "")
	s = strings.TrimPrefix(s, "$.")
	s = strings.TrimPrefix(s, ".")
	s = strings.Trim(s, ".")
	if s == "" {
		return nil, nil
	}
	parts := strings.Split(s, ".")
	for i, part := range parts {
		part = strings.TrimSpace(part)
		part = strings.Trim(part, "'\"")
		if part == "" {
			return nil, fmt.Errorf("invalid patch path %q", raw)
		}
		parts[i] = part
	}
	return parts, nil
}

func parentAt(root *yaml.Node, segments []string, create bool) (*yaml.Node, string, error) {
	if len(segments) == 0 {
		return nil, "", nil
	}
	cur := rootNode(root)
	for _, part := range segments[:len(segments)-1] {
		if idx, numeric := sequenceIndex(part); numeric && cur.Kind == yaml.SequenceNode {
			if idx >= len(cur.Content) {
				return nil, "", fmt.Errorf("index %d out of range", idx)
			}
			cur = cur.Content[idx]
			continue
		}
		child, ok := lookupMapValue(cur, part)
		if !ok {
			if !create {
				return nil, "", fmt.Errorf("key %q not found", part)
			}
			child = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
			if err := setMapValue(cur, part, child); err != nil {
				return nil, "", err
			}
		}
		if child.Kind == yaml.DocumentNode && len(child.Content) > 0 {
			child = child.Content[0]
		}
		cur = child
	}
	return cur, segments[len(segments)-1], nil
}

// resolveNodeAt walks all path segments, including the final one. The frontend
// addresses the container itself for add/remove/move/rename_key, while set
// addresses the value's parent plus its last key.
func resolveNodeAt(root *yaml.Node, segments []string) (*yaml.Node, bool) {
	cur := rootNode(root)
	for _, part := range segments {
		if idx, numeric := sequenceIndex(part); numeric && cur.Kind == yaml.SequenceNode {
			if idx >= len(cur.Content) {
				return nil, false
			}
			cur = cur.Content[idx]
			continue
		}
		child, ok := lookupMapValue(cur, part)
		if !ok {
			return nil, false
		}
		cur = child
	}
	return cur, true
}

func applyPatches(root *yaml.Node, patches []documentPatch) error {
	for i, p := range patches {
		if err := applyPatch(root, p); err != nil {
			return fmt.Errorf("patch %d (%s %s %s): %w", i, p.Doc, p.Op, p.Path, err)
		}
	}
	return nil
}

func applyPatch(doc *yaml.Node, p documentPatch) error {
	op := strings.ToLower(strings.TrimSpace(p.Op))
	if op == "" {
		op = "set"
	}
	segments, err := patchSegments(p.Path)
	if err != nil {
		return err
	}
	value, err := valueNode(p.Value)
	if err != nil {
		return err
	}
	switch op {
	case "set", "replace", "update", "patch_scalar":
		if len(segments) == 0 {
			*doc = yaml.Node{Kind: yaml.DocumentNode, Content: []*yaml.Node{value}}
			return nil
		}
		parent, key, err := parentAt(doc, segments, true)
		if err != nil {
			return err
		}
		return assign(parent, key, value)
	case "add", "append", "insert":
		if len(segments) == 0 {
			return fmt.Errorf("add requires a path")
		}
		node, ok := resolveNodeAt(doc, segments)
		if ok && node.Kind == yaml.SequenceNode {
			idx := len(node.Content)
			if p.Index != nil {
				idx = *p.Index
			}
			if idx < 0 || idx > len(node.Content) {
				return fmt.Errorf("insert index %d out of range", idx)
			}
			node.Content = append(node.Content, nil)
			copy(node.Content[idx+1:], node.Content[idx:])
			node.Content[idx] = value
			return nil
		}
		if ok && node.Kind == yaml.MappingNode {
			key, payload, hasPayload := payloadKey(value)
			if p.Key != "" {
				key = p.Key
			}
			if key == "" {
				return fmt.Errorf("add to a map requires a key")
			}
			if !hasPayload {
				payload = value
			}
			return setMapValue(node, key, payload)
		}
		// Compatibility: a path that names a missing final key is still an add
		// on its parent mapping or sequence.
		parent, key, err := parentAt(doc, segments, true)
		if err != nil {
			return err
		}
		return insert(parent, key, value, p.Index, p.Key)
	case "remove", "delete":
		if len(segments) == 0 {
			return fmt.Errorf("remove requires a path")
		}
		node, ok := resolveNodeAt(doc, segments)
		if ok && node.Kind == yaml.SequenceNode {
			idx := -1
			if p.Index != nil {
				idx = *p.Index
			} else if n, numeric := sequenceIndex(segments[len(segments)-1]); numeric {
				idx = n
			}
			if idx < 0 || idx >= len(node.Content) {
				return fmt.Errorf("remove index out of range")
			}
			node.Content = append(node.Content[:idx], node.Content[idx+1:]...)
			return nil
		}
		if ok && node.Kind == yaml.MappingNode && p.Key != "" {
			return removeMapValue(node, p.Key)
		}
		parent, key, err := parentAt(doc, segments, false)
		if err != nil {
			return err
		}
		return remove(parent, key, p.Index)
	case "move":
		if len(segments) == 0 {
			return fmt.Errorf("move requires a path")
		}
		node, ok := resolveNodeAt(doc, segments)
		if ok && node.Kind == yaml.SequenceNode {
			return moveSequence(node, value, p.Index)
		}
		parent, key, err := parentAt(doc, segments, false)
		if err != nil {
			return err
		}
		return move(parent, key, value, p.Index)
	case "rename_key", "rename":
		if len(segments) == 0 {
			return fmt.Errorf("rename_key requires a path")
		}
		node, ok := resolveNodeAt(doc, segments)
		if ok && node.Kind == yaml.MappingNode {
			return renameInMap(node, value, p.Key)
		}
		parent, key, err := parentAt(doc, segments, false)
		if err != nil {
			return err
		}
		return renameKey(parent, key, value, p.Key)
	default:
		return fmt.Errorf("unsupported patch op %q", p.Op)
	}
}

func assign(parent *yaml.Node, key string, value *yaml.Node) error {
	if idx, numeric := sequenceIndex(key); numeric && parent.Kind == yaml.SequenceNode {
		if idx >= len(parent.Content) {
			return fmt.Errorf("index %d out of range", idx)
		}
		parent.Content[idx] = value
		return nil
	}
	return setMapValue(parent, key, value)
}

func insert(parent *yaml.Node, key string, value *yaml.Node, index *int, explicitKey string) error {
	if parent.Kind == yaml.SequenceNode {
		idx := len(parent.Content)
		if index != nil {
			idx = *index
		} else if n, numeric := sequenceIndex(key); numeric {
			idx = n
		}
		if idx < 0 || idx > len(parent.Content) {
			return fmt.Errorf("insert index %d out of range", idx)
		}
		parent.Content = append(parent.Content, nil)
		copy(parent.Content[idx+1:], parent.Content[idx:])
		parent.Content[idx] = value
		return nil
	}
	if parent.Kind != yaml.MappingNode {
		return fmt.Errorf("add target is neither sequence nor mapping")
	}
	// The frontend sends {key,value} for a dynamic map entry; the path's last
	// segment is the default key. A `key` field wins if present.
	k := key
	if explicitKey != "" {
		k = explicitKey
	}
	var payload map[string]json.RawMessage
	if len(value.Content) != 0 && value.Kind == yaml.MappingNode {
		if raw, err := json.Marshal(yamlNodeToJSON(value)); err == nil {
			_ = json.Unmarshal(raw, &payload)
		}
	}
	if inner, ok := payload["key"]; ok {
		var asString string
		if json.Unmarshal(inner, &asString) == nil && asString != "" {
			k = asString
			if v, ok := payload["value"]; ok {
				converted, err := valueNode(v)
				if err != nil {
					return err
				}
				value = converted
			}
		}
	}
	return setMapValue(parent, k, value)
}

func remove(parent *yaml.Node, key string, index *int) error {
	if parent.Kind == yaml.SequenceNode {
		idx, numeric := sequenceIndex(key)
		if index != nil {
			idx = *index
			numeric = true
		}
		if !numeric || idx < 0 || idx >= len(parent.Content) {
			return fmt.Errorf("remove index out of range")
		}
		parent.Content = append(parent.Content[:idx], parent.Content[idx+1:]...)
		return nil
	}
	return removeMapValue(parent, key)
}

func moveSequence(parent *yaml.Node, value *yaml.Node, index *int) error {
	if parent.Kind != yaml.SequenceNode {
		return fmt.Errorf("move requires a sequence parent")
	}
	from := -1
	if index != nil {
		from = *index
	}
	if from < 0 || from >= len(parent.Content) {
		return fmt.Errorf("move source index out of range")
	}
	to, err := strconv.Atoi(strings.TrimSpace(yamlScalarString(value)))
	if err != nil || to < 0 || to >= len(parent.Content) {
		return fmt.Errorf("move target index out of range")
	}
	item := parent.Content[from]
	parent.Content = append(parent.Content[:from], parent.Content[from+1:]...)
	if to > len(parent.Content) {
		to = len(parent.Content)
	}
	parent.Content = append(parent.Content, nil)
	copy(parent.Content[to+1:], parent.Content[to:])
	parent.Content[to] = item
	return nil
}

func renameInMap(parent *yaml.Node, value *yaml.Node, explicitKey string) error {
	if parent.Kind != yaml.MappingNode {
		return fmt.Errorf("rename_key requires a mapping")
	}
	from, to := explicitKey, ""
	if value != nil && value.Kind == yaml.MappingNode {
		var payload map[string]string
		if raw, err := json.Marshal(yamlNodeToJSON(value)); err == nil {
			_ = json.Unmarshal(raw, &payload)
		}
		if payload["from"] != "" {
			from = payload["from"]
		}
		to = payload["to"]
	}
	if to == "" {
		to = strings.TrimSpace(yamlScalarString(value))
	}
	if from == "" || to == "" || from == to {
		return fmt.Errorf("rename_key requires distinct from/to keys")
	}
	if _, exists := lookupMapValue(parent, to); exists {
		return fmt.Errorf("target key %q already exists", to)
	}
	for i := 0; i+1 < len(parent.Content); i += 2 {
		if parent.Content[i].Value == from {
			parent.Content[i] = scalarNode(to)
			return nil
		}
	}
	return fmt.Errorf("key %q not found", from)
}

func move(parent *yaml.Node, key string, value *yaml.Node, index *int) error {
	if parent.Kind != yaml.SequenceNode {
		return fmt.Errorf("move requires a sequence parent")
	}
	from, numeric := sequenceIndex(key)
	if index != nil {
		from = *index
		numeric = true
	}
	if !numeric || from < 0 || from >= len(parent.Content) {
		return fmt.Errorf("move source index out of range")
	}
	to := -1
	if n, err := strconv.Atoi(strings.TrimSpace(yamlScalarString(value))); err == nil {
		to = n
	}
	if to < 0 || to >= len(parent.Content) {
		return fmt.Errorf("move target index out of range")
	}
	item := parent.Content[from]
	parent.Content = append(parent.Content[:from], parent.Content[from+1:]...)
	if to > len(parent.Content) {
		to = len(parent.Content)
	}
	parent.Content = append(parent.Content, nil)
	copy(parent.Content[to+1:], parent.Content[to:])
	parent.Content[to] = item
	return nil
}

func renameKey(parent *yaml.Node, key string, value *yaml.Node, explicitKey string) error {
	node, ok := lookupMapValue(parent, key)
	if !ok {
		return fmt.Errorf("key %q not found", key)
	}
	to := explicitKey
	if to == "" {
		to = strings.TrimSpace(yamlScalarString(value))
	}
	if to == "" {
		var payload map[string]string
		if raw, err := json.Marshal(yamlNodeToJSON(value)); err == nil {
			_ = json.Unmarshal(raw, &payload)
		}
		to = payload["to"]
	}
	if to == "" || to == key {
		return fmt.Errorf("rename_key requires a distinct target key")
	}
	if _, exists := lookupMapValue(parent, to); exists {
		return fmt.Errorf("target key %q already exists", to)
	}
	for i := 0; i+1 < len(parent.Content); i += 2 {
		if parent.Content[i].Value == key {
			parent.Content[i] = scalarNode(to)
			parent.Content[i+1] = node
			return nil
		}
	}
	return fmt.Errorf("key %q not found", key)
}
