package metamodel

import "sort"

// AttrSpec describes one editable BIR attribute for the kernel editor UI.
type AttrSpec struct {
	Key      string   `json:"key"`
	Type     string   `json:"type"`
	Required bool     `json:"required,omitempty"`
	ForTypes []string `json:"for_types,omitempty"`
}

// KernelSchema is the machine contract for entity/field/relation attribute forms.
type KernelSchema struct {
	EntityAttrs   []AttrSpec `json:"entity_attrs"`
	FieldAttrs    []AttrSpec `json:"field_attrs"`
	RelationAttrs []AttrSpec `json:"relation_attrs"`
}

// KernelSchemaBIR exports the legacy editor catalog from the same reflected
// BIR schema the generic document form uses. It is kept for old clients; new
// clients must read documents.bir. deriving it here prevents a second,
// hand-written property list from drifting.
func KernelSchemaBIR() KernelSchema {
	root, _ := BIRSchema()["properties"].(map[string]any)
	entities := itemSchema(root["entities"])
	entityProps, _ := entities["properties"].(map[string]any)
	return KernelSchema{
		EntityAttrs:   attrsFromSchema(entities),
		FieldAttrs:    attrsFromSchema(itemSchema(entityProps["fields"])),
		RelationAttrs: attrsFromSchema(itemSchema(entityProps["relations"])),
	}
}

func itemSchema(raw any) map[string]any {
	node, _ := raw.(map[string]any)
	item, _ := node["items"].(map[string]any)
	return item
}

func attrsFromSchema(raw any) []AttrSpec {
	node, _ := raw.(map[string]any)
	properties, _ := node["properties"].(map[string]any)
	required := map[string]bool{}
	if list, ok := node["required"].([]string); ok {
		for _, key := range list {
			required[key] = true
		}
	}
	keys := make([]string, 0, len(properties))
	for key := range properties {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	out := make([]AttrSpec, 0, len(keys))
	for _, key := range keys {
		child, _ := properties[key].(map[string]any)
		kind, _ := child["type"].(string)
		out = append(out, AttrSpec{Key: key, Type: kind, Required: required[key]})
	}
	return out
}

// POEAFamilies maps registry category strings to POEA family labels for UI grouping.
func POEAFamilies() map[string]string {
	return map[string]string{
		"data":         "data",
		"process":      "process",
		"security":     "security",
		"integration":  "integration",
		"presentation": "presentation",
		"governance":   "governance",
	}
}
