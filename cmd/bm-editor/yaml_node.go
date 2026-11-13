package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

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

// position identifies a scalar by where it starts in the source text. yaml.v3
// is 1-based for both fields; Column counts characters, so it matches a rune
// index into the raw line and stays correct after multi-byte characters.
type position struct{ Line, Column int }

// scalarSnapshot is the state of a document before patches are applied: a
// private copy of the tree plus every scalar indexed by its source position.
// The copy is what makes the comparison meaningful, because applyPatch edits
// the live tree in place and a patched value is a brand new node whose own
// Line/Column say nothing about where the old text lived.
type scalarSnapshot struct {
	tree  *yaml.Node
	nodes map[position]*yaml.Node
}

// snapshotScalars clones doc and indexes the clone's scalars by position.
func snapshotScalars(doc *yaml.Node) *scalarSnapshot {
	snapshot := &scalarSnapshot{tree: cloneNode(doc), nodes: map[position]*yaml.Node{}}
	var walk func(*yaml.Node)
	walk = func(n *yaml.Node) {
		if n == nil {
			return
		}
		if n.Kind == yaml.ScalarNode {
			snapshot.nodes[position{n.Line, n.Column}] = n
		}
		for _, child := range n.Content {
			walk(child)
		}
	}
	walk(snapshot.tree)
	return snapshot
}

// spliceScalars rewrites orig in place when every difference between orig and
// doc is the value of a scalar that already existed. The result keeps every
// other byte: flow spacing, blank lines, comments and indentation. It reports
// ok=false whenever a faithful in-place edit cannot be proven, and the caller
// then falls back to marshalTree.
//
// The fallback conditions, in the order they are tested:
//  1. the scalar count changed (a scalar was added or removed);
//  2. a scalar sits at a position the original file never had (a new node);
//  3. the tree shape changed: a node kind, or the length of a sequence or
//     mapping, differs from the snapshot;
//  4. a value cannot be spelled as a single line, or the recorded column does
//     not land on the original token (different quoting or block style).
func spliceScalars(orig []byte, doc *yaml.Node, before *scalarSnapshot) ([]byte, bool) {
	if before == nil || len(before.nodes) == 0 || doc == nil {
		return nil, false
	}
	if countScalars(doc) != len(before.nodes) {
		return nil, false
	}
	// Every scalar must have a position in the original text. A node built by
	// valueNode or scalarNode defaults to (1,1) or (0,0), so this rejects the
	// freshly created nodes that a structural change leaves behind.
	positioned := true
	walkScalars(doc, func(n *yaml.Node) {
		if _, ok := before.nodes[position{n.Line, n.Column}]; !ok {
			positioned = false
		}
	})
	if !positioned {
		return nil, false
	}
	edits, ok := scalarEdits(before.tree, doc)
	if !ok {
		return nil, false
	}
	if len(edits) == 0 {
		return orig, true
	}
	lines := strings.Split(string(orig), "\n")
	replacements := make([]textEdit, 0, len(edits))
	for _, edit := range edits {
		line, ok := lineAt(lines, edit.line)
		if !ok {
			return nil, false
		}
		runes := []rune(line)
		start := edit.column - 1
		if start < 0 || start > len(runes) {
			return nil, false
		}
		oldToken := scalarToken(edit.tree)
		newToken := scalarToken(&yaml.Node{Kind: yaml.ScalarNode, Tag: edit.tag, Value: edit.value})
		if oldToken == "" || newToken == "" {
			return nil, false
		}
		if strings.ContainsAny(oldToken, "\n") || strings.ContainsAny(newToken, "\n") {
			return nil, false
		}
		// The recorded column must land on the token exactly as the file spells
		// it; otherwise the emitter would rewrite quoting or block style.
		if !strings.HasPrefix(string(runes[start:]), oldToken) {
			return nil, false
		}
		replacements = append(replacements, textEdit{
			start: runeOffset(lines, edit.line, start),
			end:   runeOffset(lines, edit.line, start+len([]rune(oldToken))),
			text:  newToken,
		})
	}
	sort.Slice(replacements, func(i, j int) bool { return replacements[i].start < replacements[j].start })
	out := make([]byte, 0, len(orig))
	cursor := 0
	for _, edit := range replacements {
		if edit.start < cursor || edit.end > len(orig) || edit.start > edit.end {
			return nil, false
		}
		out = append(out, orig[cursor:edit.start]...)
		out = append(out, edit.text...)
		cursor = edit.end
	}
	out = append(out, orig[cursor:]...)
	return out, true
}

// scalarEdit names one scalar of the snapshot whose value must be respelled.
type scalarEdit struct {
	line, column int
	tree         *yaml.Node // the original node: supplies the old token spelling
	tag, value   string     // the patched tag and value
}

// scalarEdits walks the snapshot tree and the patched tree in parallel. A slot
// that holds a different scalar node after patching is a rewrite of the text
// that slot occupied in the original file. Any shape change aborts the splice.
func scalarEdits(before, after *yaml.Node) ([]scalarEdit, bool) {
	if before == nil || after == nil {
		return nil, before == nil && after == nil
	}
	if before.Kind != after.Kind {
		return nil, false
	}
	if before.Kind == yaml.ScalarNode {
		if before == after {
			return nil, true
		}
		if before.Tag == after.Tag && before.Value == after.Value {
			return nil, true
		}
		return []scalarEdit{{
			line:   before.Line,
			column: before.Column,
			tree:   before,
			tag:    after.Tag,
			value:  after.Value,
		}}, true
	}
	if len(before.Content) != len(after.Content) {
		return nil, false
	}
	var edits []scalarEdit
	for i := range before.Content {
		child, ok := scalarEdits(before.Content[i], after.Content[i])
		if !ok {
			return nil, false
		}
		edits = append(edits, child...)
	}
	return edits, true
}

// countScalars reports how many scalar nodes the tree holds.
func countScalars(doc *yaml.Node) int {
	count := 0
	walkScalars(doc, func(*yaml.Node) { count++ })
	return count
}

func walkScalars(doc *yaml.Node, visit func(*yaml.Node)) {
	if doc == nil {
		return
	}
	if doc.Kind == yaml.ScalarNode {
		visit(doc)
	}
	for _, child := range doc.Content {
		walkScalars(child, visit)
	}
}

// textEdit is one byte-offset replacement inside the original document.
type textEdit struct {
	start, end int
	text       string
}

// lineAt returns the 1-based line of a document split on newlines.
func lineAt(lines []string, number int) (string, bool) {
	if number < 1 || number > len(lines) {
		return "", false
	}
	return lines[number-1], true
}

// runeOffset converts a rune index inside one line into a byte offset inside
// the whole document. Working in runes first keeps multi-byte characters from
// shifting the splice point.
func runeOffset(lines []string, line, index int) int {
	offset := 0
	for i := 0; i < line-1 && i < len(lines); i++ {
		offset += len(lines[i]) + 1
	}
	if line-1 >= 0 && line-1 < len(lines) {
		runes := []rune(lines[line-1])
		if index > len(runes) {
			index = len(runes)
		}
		offset += len(string(runes[:index]))
	}
	return offset
}

// scalarToken spells one scalar the way the YAML emitter would print it, so a
// value containing ':' or '#' gains the quoting it needs.
func scalarToken(n *yaml.Node) string {
	// Comments are not part of the token: a node parsed from a file carries its
	// trailing comment, and yaml.Marshal would print that comment into the
	// token, which can never match the text at the recorded column.
	bare := *n
	bare.HeadComment, bare.LineComment, bare.FootComment = "", "", ""
	body, err := yaml.Marshal(&bare)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(body))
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
