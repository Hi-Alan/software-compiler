package bir

// FieldTypeVocabulary returns the closed field-type set validate.go enforces.
func FieldTypeVocabulary() map[string]bool {
	out := make(map[string]bool, len(allowedFieldTypes))
	for k, v := range allowedFieldTypes {
		out[k] = v
	}
	return out
}

// RelationTypeVocabulary returns supported relation types.
func RelationTypeVocabulary() map[string]bool {
	out := make(map[string]bool, len(allowedRelationTypes))
	for k, v := range allowedRelationTypes {
		out[k] = v
	}
	return out
}

// StrengthVocabulary returns edge strength values (KERN-REL-005).
func StrengthVocabulary() []string {
	return []string{"lookup", "master_detail"}
}

// OnDeleteVocabulary returns on_delete values (KERN-REL-006).
func OnDeleteVocabulary() []string {
	return []string{"restrict", "set_null", "cascade", "reparent"}
}

// SupportedBIRVersions returns Business IR versions accepted by validate.
func SupportedBIRVersions() map[string]bool {
	out := make(map[string]bool, len(supportedVersions))
	for k, v := range supportedVersions {
		out[k] = v
	}
	return out
}
