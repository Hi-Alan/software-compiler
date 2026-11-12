package registry

import "strings"

// CanonicalParamType maps registry YAML param type spellings to the closed core set.
func CanonicalParamType(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "string"
	}
	switch raw {
	case "FieldName", "field_name", "principal_field":
		return "field_name"
	case "EntityType", "entity_name", "entity_ref":
		return "entity_name"
	case "ActionName", "action_name":
		return "action_name"
	case "NameList", "string_list", "enum_list", "role_list", "role_pair_list",
		"action_list", "entity_name_list", "bucket_id_list", "derived_rule_list",
		"org_edge_matrix_list", "format_family_list", "write_mode_list", "direction_list",
		"scalar_capture_list", "artifact_capture_list", "string_enum_list", "action_enum[]":
		return "list"
	case "string_enum", "enum":
		return "enum"
	case "lifecycle_pin", "capture_path":
		return "path_string"
	case "permission_predicate", "predicate", "tier_1_expression":
		return "expression"
	case "state_name", "relation_name", "reference_target", "path_string", "expression":
		return canonicalOrSelf(raw)
	case "positive_integer", "semver_string", "slug":
		return "string"
	case "counter", "money", "decimal", "date", "timestamp", "reference", "collection":
		return "string" // pattern-doc literals; params surface uses string until split
	case "severity_enum", "rule_type_enum", "visibility_enforcement_mode", "hmac_enum",
		"backoff_enum", "unique_constraint", "format_pattern", "range_check",
		"validation_rule_array", "event_vocabulary", "webhook_delivery_config",
		"dlq_config", "event_enum_list_slot", "saved_view_def", "filter_slot_def",
		"sort_slot_def", "visibility_enum", "operator_enum_list", "direction_enum_list",
		"field_list", "metric_def[]", "range_def[]", "dimension_def[]", "breakdown_def[]",
		"filter_def[]":
		return "object"
	case "array":
		return "list"
	case "discriminated_union", "struct", "export_declaration", "relationship_def",
		"storage_enum", "lifecycle_pin_with_events", "restricted_predicate":
		return "object"
	default:
		return canonicalOrSelf(raw)
	}
}

func canonicalOrSelf(s string) string {
	allowed := map[string]bool{
		"boolean": true, "integer": true, "string": true, "enum": true,
		"list": true, "map": true, "object": true,
		"field_name": true, "entity_name": true, "action_name": true, "expression": true,
		"reference_target": true, "state_name": true, "relation_name": true, "path_string": true,
	}
	if allowed[s] {
		return s
	}
	if strings.HasSuffix(s, "_list") || strings.HasSuffix(s, "_map") {
		if strings.HasSuffix(s, "_map") {
			return "map"
		}
		return "list"
	}
	return s
}

// AllowedParamCoreTypes is the closed set Editor and metamodel expose after canonicalization.
var AllowedParamCoreTypes = map[string]bool{
	"boolean": true, "integer": true, "string": true, "enum": true,
	"list": true, "map": true, "object": true,
	"field_name": true, "entity_name": true, "action_name": true, "expression": true,
	"reference_target": true, "state_name": true, "relation_name": true, "path_string": true,
}
