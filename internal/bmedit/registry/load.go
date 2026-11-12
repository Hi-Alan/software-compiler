package registry

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/pattern"
	"gopkg.in/yaml.v3"
)

// PatternEntry is one patterns/registry/*.yaml file for the Editor.
type PatternEntry struct {
	Name     string                `json:"name"`
	Intent   string                `json:"intent,omitempty"`
	Category string                `json:"category,omitempty"`
	Status   string                `json:"status,omitempty"`
	Requires []string              `json:"requires,omitempty"`
	Params   map[string]ParamField `json:"params,omitempty"`
	GoKeys   []string              `json:"go_param_keys,omitempty"`
}

// ParamField describes one pattern parameter for dynamic forms. It mirrors the
// registry YAML parameter DSL closely enough that the Editor can render a
// structured control for every entry the registry declares: a scalar keeps its
// type/values/default, an array carries its element schema under Item, an
// object carries either Fields (the `fields:` spelling used by array items) or
// Properties (the `properties:` spelling), and a map carries Key/Value. The
// old shape flattened an item map into a map of fake parameters, which made
// lifecycle's transitions render as three meaningless fields; this node keeps
// the nesting the registry states.
type ParamField struct {
	Type        string                `json:"type"`
	Required    bool                  `json:"required,omitempty"`
	Default     any                   `json:"default,omitempty"`
	Description string                `json:"description,omitempty"`
	Values      []string              `json:"values,omitempty"`
	MinItems    int                   `json:"min_items,omitempty"`
	MinLength   int                   `json:"min_length,omitempty"`
	Item        *ParamField           `json:"item,omitempty"`
	Fields      map[string]ParamField `json:"fields,omitempty"`
	// RequiredFields is the `required: [a, b]` list an object item states.
	// A scalar's `required: true` is Required instead; the registry uses the
	// same key for both shapes, so the parser dispatches on the YAML node.
	RequiredFields []string              `json:"required_fields,omitempty"`
	Properties     map[string]ParamField `json:"properties,omitempty"`
	Key            *ParamField           `json:"key,omitempty"`
	Value          *ParamField           `json:"value,omitempty"`
}

// LoadPatterns reads patterns/registry and attaches Go ParamSurface keys.
func LoadPatterns(registryDir string) ([]PatternEntry, error) {
	entries, err := os.ReadDir(registryDir)
	if err != nil {
		return nil, err
	}
	var out []PatternEntry
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".yaml") {
			continue
		}
		name := strings.TrimSuffix(e.Name(), ".yaml")
		body, err := os.ReadFile(filepath.Join(registryDir, e.Name()))
		if err != nil {
			return nil, err
		}
		var doc map[string]any
		if err := yaml.Unmarshal(body, &doc); err != nil {
			return nil, err
		}
		pe := PatternEntry{Name: name}
		if v, ok := doc["intent"].(string); ok {
			pe.Intent = v
		}
		if cat, ok := doc["category"].(string); ok && pe.Category == "" {
			pe.Category = cat
		}
		if meta, ok := doc["__metadata"].(map[string]any); ok {
			if pe.Category == "" {
				pe.Category, _ = meta["category"].(string)
			}
			pe.Status, _ = meta["status"].(string)
		}
		pe.Requires = parseStringList(doc["requires"])
		if params, ok := doc["params"].(map[string]any); ok {
			pe.Params = parseParams(params)
		}
		if keys, ok := pattern.ParamSurface(name); ok {
			pe.GoKeys = keys
		}
		out = append(out, pe)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func parseStringList(v any) []string {
	arr, ok := v.([]any)
	if !ok {
		return nil
	}
	var out []string
	for _, x := range arr {
		if s, ok := x.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func parseParams(m map[string]any) map[string]ParamField {
	out := map[string]ParamField{}
	for k, v := range m {
		out[k] = parseParamField(v)
	}
	return out
}

func parseParamField(v any) ParamField {
	m, ok := v.(map[string]any)
	if !ok {
		return ParamField{Type: "string"}
	}
	if _, hasType := m["type"]; !hasType && isImplicitObject(m) {
		// `item: {roles: {...}, strategy: {...}}` and similar spots state an
		// object by listing its fields without typing the parent. Keep the
		// nesting instead of inventing scalar parameters from the schema keys.
		return ParamField{Type: "object", Fields: parseParams(m)}
	}
	pf := ParamField{}
	if t, ok := m["type"].(string); ok {
		pf.Type = CanonicalParamType(t)
	} else {
		pf.Type = "string"
	}
	switch req := m["required"].(type) {
	case bool:
		pf.Required = req
	case []any:
		pf.RequiredFields = stringValues(req)
	}
	pf.Default = m["default"]
	if d, ok := m["description"].(string); ok {
		pf.Description = d
	}
	if vals, ok := m["values"].([]any); ok {
		pf.Values = stringValues(vals)
	}
	if vals, ok := m["enum"].([]any); ok {
		pf.Values = stringValues(vals)
		if pf.Type == "" || pf.Type == "string" {
			pf.Type = "enum"
		}
	}
	pf.MinItems = intValue(m["min_items"])
	pf.MinLength = intValue(m["min_length"])
	if item, ok := m["item"].(map[string]any); ok {
		parsed := parseParamField(item)
		pf.Item = &parsed
	}
	if raw, ok := m["fields"]; ok {
		if fields, ok := raw.(map[string]any); ok {
			pf.Fields = parseParams(fields)
			if pf.Type == "" || pf.Type == "string" {
				pf.Type = "object"
			}
		}
	}
	if props, ok := m["properties"].(map[string]any); ok {
		pf.Properties = parseParams(props)
		if pf.Type == "" || pf.Type == "string" {
			pf.Type = "object"
		}
	}
	if raw, ok := m["key"]; ok {
		key := parseParamField(raw)
		pf.Key = &key
	}
	if raw, ok := m["value"]; ok {
		value := parseParamField(raw)
		pf.Value = &value
	}
	return pf
}

// implicitObjectSchemaKeys are the keys that describe a parameter node rather
// than naming one of its fields. A mapping with a type or any of these keys is
// a schema node; a mapping with none of them is an object's field table.
var implicitObjectSchemaKeys = map[string]bool{
	"type": true, "required": true, "default": true, "description": true,
	"values": true, "enum": true, "item": true, "fields": true,
	"properties": true, "key": true, "value": true,
	"min_items": true, "min_length": true, "max_items": true,
	"max_length": true, "unique_items": true, "optional_item": true,
}

func isImplicitObject(m map[string]any) bool {
	for key := range m {
		if implicitObjectSchemaKeys[key] {
			return false
		}
	}
	return len(m) > 0
}

func stringValues(values []any) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		if text, ok := value.(string); ok {
			out = append(out, text)
		}
	}
	return out
}

func intValue(value any) int {
	switch n := value.(type) {
	case int:
		return n
	case int64:
		return int(n)
	case float64:
		return int(n)
	default:
		return 0
	}
}
