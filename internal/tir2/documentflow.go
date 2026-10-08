package tir2

// DeriveAction is the declared document-flow recipe, attached to its source
// endpoint. All field mappings come from CapIR's normalized field/relation
// contract; target spelling and execution live in the renderer.
type DeriveAction struct {
	TargetPermissions   *PermissionPolicy `yaml:"target_permissions,omitempty"`
	Action              string            `yaml:"action"`
	TargetEntity        string            `yaml:"target_entity"`
	TargetTable         string            `yaml:"target_table"`
	TargetParameter     string            `yaml:"target_parameter"`
	TraceField          string            `yaml:"trace_field"`
	TraceColumn         string            `yaml:"trace_column"`
	AllowRederive       string            `yaml:"allow_rederive"`
	SourceGateField     string            `yaml:"source_gate_field,omitempty"`
	SourceGateState     string            `yaml:"source_gate_state,omitempty"`
	TargetStateField    string            `yaml:"target_state_field,omitempty"`
	TargetInitialState  string            `yaml:"target_initial_state,omitempty"`
	TargetOwnerField    string            `yaml:"target_owner_field,omitempty"`
	TargetOwnerColumn   string            `yaml:"target_owner_column,omitempty"`
	RequireTargetCreate bool              `yaml:"require_target_create,omitempty"`
	CopyScalarColumns   []FieldCopy       `yaml:"copy_scalar_columns,omitempty"`
	Lines               []LineCopy        `yaml:"lines,omitempty"`
}

type FieldCopy struct {
	SourceField  string `yaml:"source_field"`
	TargetField  string `yaml:"target_field"`
	SourceColumn string `yaml:"source_column"`
	TargetColumn string `yaml:"target_column"`
}

type LineCopy struct {
	Relation           string      `yaml:"relation"`
	SourceEntity       string      `yaml:"source_entity"`
	TargetEntity       string      `yaml:"target_entity"`
	SourceTable        string      `yaml:"source_table"`
	TargetTable        string      `yaml:"target_table"`
	SourceParentColumn string      `yaml:"source_parent_column"`
	TargetParentColumn string      `yaml:"target_parent_column"`
	Fields             []FieldCopy `yaml:"fields"`
}
