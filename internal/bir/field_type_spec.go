package bir

// FieldTypeSpec is the machine contract for one Kernel field type (Editor + validate).
type FieldTypeSpec struct {
	Name       string   `json:"name"`
	Since      string   `json:"since,omitempty"`
	Composite  bool     `json:"composite"`
	ParamKeys  []string `json:"param_keys,omitempty"`
	Temporal   bool     `json:"temporal,omitempty"`
	Localized  bool     `json:"localized,omitempty"`
}

// FieldTypeSpecs returns metadata for every type in FieldTypeVocabulary.
func FieldTypeSpecs() []FieldTypeSpec {
	base := []FieldTypeSpec{
		{Name: "string", Since: "0.1"},
		{Name: "enum", Since: "0.1"},
		{Name: "reference", Since: "0.1"},
		{Name: "integer", Since: "0.1"},
		{Name: "boolean", Since: "0.1"},
		{Name: "principal", Since: "0.2"},
		{Name: "decimal", Since: "0.3", Composite: true, ParamKeys: []string{"scale"}},
		{Name: "money", Since: "0.3", Composite: true, ParamKeys: []string{"currency", "scale"}},
		{Name: "quantity", Since: "0.3", Composite: true, ParamKeys: []string{"unit", "scale"}},
		{Name: "address", Since: "0.3", Composite: true},
		{Name: "date", Since: "0.5", Temporal: true},
		{Name: "datetime", Since: "0.5", Temporal: true},
		{Name: "localized_string", Since: "0.6", Localized: true, ParamKeys: []string{"locales", "fallback"}},
	}
	return base
}
