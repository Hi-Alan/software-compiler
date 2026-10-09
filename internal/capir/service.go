package capir

// ServiceCap is one Declared Service (RFC-0019 §3, S5). The main storage is
// the application-level Document.Services — this round has no Action, so no
// host entity exists and an entity-side copy would be a dead field; S5b's
// ActionContract.effects reference services by name and the entity-side
// `EntityCapabilities.Services` derived reference view is S5b's RFC ruling.
//
// The cap carries the portable contract only: names, types (BIR field-type
// closed set), and the declared error codes. Physical file names, class
// spellings, and the binding of an implementation are Target facts — they
// never travel here (RFC-0019 §3; CAP-017 rejects them at the BIR gate).
type ServiceCap struct {
	Name        string            `yaml:"name"` // ^[a-z][a-z0-9_]*$, unique
	Title       string            `yaml:"title"`
	Description string            `yaml:"description,omitempty"`
	UsableIn    []string          `yaml:"usable_in"` // closed set {action_effect}
	Inputs      []ServiceParamCap `yaml:"inputs,omitempty"`
	Outputs     []ServiceParamCap `yaml:"outputs,omitempty"`
	Errors      []ServiceErrorCap `yaml:"errors,omitempty"`
}

// ServiceParamCap is one declared service input or output. Target is set on
// reference params and names a declared entity (CAP-014).
type ServiceParamCap struct {
	Name     string `yaml:"name"`
	Type     string `yaml:"type"` // BIR field-type closed set
	Target   string `yaml:"target,omitempty"`
	Required bool   `yaml:"required,omitempty"`
}

// ServiceErrorCap is one declared service error code with its retry
// semantics.
type ServiceErrorCap struct {
	Code      string `yaml:"code"`
	Retryable bool   `yaml:"retryable,omitempty"`
}
