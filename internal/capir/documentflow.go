package capir

// DeriveMapping snapshots the existing document-flow field matching convention
// in the front half. Lowering reads this declaration; it never guesses aliases.
type DeriveMapping struct {
	SourceEntity string               `yaml:"source_entity"`
	TargetEntity string               `yaml:"target_entity"`
	Fields       []DeriveFieldMapping `yaml:"fields"`
}

type DeriveFieldMapping struct {
	SourceField string `yaml:"source_field"`
	TargetField string `yaml:"target_field"`
	// Compatibility identifies an existing v1 convention, not a new authoring
	// feature. Empty means a same-name declared field match.
	Compatibility string `yaml:"compatibility,omitempty"`
}
