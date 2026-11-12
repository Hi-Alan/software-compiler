package delta

import (
	"encoding/json"
	"fmt"

	"github.com/Alan/SoftwareCompiler/internal/bmedit/yamledit"
	"gopkg.in/yaml.v3"
)

// Patch is one IR edit operation (bm-editor applyIRDelta).
type Patch struct {
	Op           string          `json:"op"`
	Location     string          `json:"location,omitempty"`
	Value        string          `json:"value,omitempty"`
	EntityIndex  int             `json:"entity_index,omitempty"`
	PatternIndex int             `json:"pattern_index,omitempty"`
	PatternName  string          `json:"pattern_name,omitempty"`
	ParamKey     string          `json:"param_key,omitempty"`
	ParamJSON    json.RawMessage `json:"param_json,omitempty"`
	FieldIndex   int             `json:"field_index,omitempty"`
	FieldName    string          `json:"field_name,omitempty"`
	FieldType    string          `json:"field_type,omitempty"`
	RelationIndex  int    `json:"relation_index,omitempty"`
	RelationName   string `json:"relation_name,omitempty"`
	RelationType   string `json:"relation_type,omitempty"`
	RelationTarget string `json:"relation_target,omitempty"`
	AttrKey        string `json:"attr_key,omitempty"`
	AttrBool     bool            `json:"attr_bool,omitempty"`
	EntityName   string          `json:"entity_name,omitempty"`
	EntityLabel  string          `json:"entity_label,omitempty"`
}

// Apply runs one patch on a YAML document root.
func Apply(root *yaml.Node, raw []byte, p Patch) ([]byte, error) {
	op := p.Op
	if op == "" {
		op = "patch_scalar"
	}
	switch op {
	case "append_pattern":
		if p.PatternName == "" {
			return nil, fmt.Errorf("pattern_name required")
		}
		return yamledit.AppendPattern(root, p.EntityIndex, p.PatternName)
	case "remove_pattern":
		return yamledit.RemovePattern(root, p.EntityIndex, p.PatternIndex)
	case "append_field":
		if p.FieldName == "" || p.FieldType == "" {
			return nil, fmt.Errorf("field_name and field_type required")
		}
		return yamledit.AppendField(root, p.EntityIndex, p.FieldName, p.FieldType)
	case "remove_field":
		return yamledit.RemoveField(root, p.EntityIndex, p.FieldIndex)
	case "set_field_attr":
		if p.AttrKey == "" {
			return nil, fmt.Errorf("attr_key required")
		}
		if len(p.ParamJSON) > 0 {
			return yamledit.SetFieldAttrJSON(root, p.EntityIndex, p.FieldIndex, p.AttrKey, p.ParamJSON)
		}
		return yamledit.SetFieldAttr(root, p.EntityIndex, p.FieldIndex, p.AttrKey, p.Value, p.AttrBool)
	case "set_entity_attr":
		if p.AttrKey == "" {
			return nil, fmt.Errorf("attr_key required")
		}
		if len(p.ParamJSON) > 0 {
			return yamledit.SetEntityAttrJSON(root, p.EntityIndex, p.AttrKey, p.ParamJSON)
		}
		return yamledit.SetEntityAttr(root, p.EntityIndex, p.AttrKey, p.Value)
	case "set_pattern_param":
		if len(p.ParamJSON) > 0 {
			return yamledit.SetPatternParamJSON(root, p.EntityIndex, p.PatternIndex, p.ParamKey, p.ParamJSON)
		}
		return yamledit.SetPatternParam(root, p.EntityIndex, p.PatternIndex, p.ParamKey, p.Value)
	case "append_entity":
		if p.EntityName == "" {
			return nil, fmt.Errorf("entity_name required")
		}
		return yamledit.AppendEntity(root, p.EntityName, p.EntityLabel)
	case "remove_entity":
		return yamledit.RemoveEntity(root, p.EntityIndex)
	case "append_relation":
		if p.RelationName == "" || p.RelationType == "" || p.RelationTarget == "" {
			return nil, fmt.Errorf("relation_name, relation_type, relation_target required")
		}
		return yamledit.AppendRelation(root, p.EntityIndex, p.RelationName, p.RelationType, p.RelationTarget)
	case "remove_relation":
		return yamledit.RemoveRelation(root, p.EntityIndex, p.RelationIndex)
	case "set_relation_attr":
		if p.AttrKey == "" {
			return nil, fmt.Errorf("attr_key required")
		}
		return yamledit.SetRelationAttr(root, p.EntityIndex, p.RelationIndex, p.AttrKey, p.Value)
	case "patch_scalar":
		if p.Location == "" {
			return nil, fmt.Errorf("location required")
		}
		if _, err := yamledit.ResolveNode(root, mustParse(p.Location)); err != nil {
			return nil, err
		}
		return yamledit.PatchScalar(root, raw, p.Location, p.Value)
	default:
		return nil, fmt.Errorf("unknown op %q", op)
	}
}

// ApplyAll applies patches in order; raw is updated after each step for identity patches.
func ApplyAll(root *yaml.Node, raw []byte, patches []Patch) ([]byte, error) {
	cur := raw
	for _, p := range patches {
		out, err := Apply(root, cur, p)
		if err != nil {
			return nil, err
		}
		cur = out
		if err := yaml.Unmarshal(cur, root); err != nil {
			return nil, err
		}
	}
	return cur, nil
}

func mustParse(loc string) []yamledit.Step {
	steps, err := yamledit.ParseLocation(loc)
	if err != nil {
		panic(err)
	}
	return steps
}
