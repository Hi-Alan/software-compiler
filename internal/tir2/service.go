package tir2

// Declared Service (RFC-0019 §3/§5, S5-B). Backend.Services is the
// application-level service registry in target-IR form: the portable
// contract facts the target spells into its language — names, parameter
// types (declared BIR type names, spelling-free like every Type field in
// this package), and the declared error codes.
//
// Deliberately absent: file paths. The sc-mini tir.Service carried
// ContractFile/ImplFile, but those are target lexicon (app/Services/... is
// Laravel's own spelling), and this package's spelling ban
// (spelling_test.go) is a load-bearing rule. The v2 target declares the two
// output slots in its paths table (templates/laravel.v2/target.v2.yaml:
// service_contract / service_impl), and the once-ABI golden locks the
// contract *signature* — the target-independent subset the comparison
// needs — not a file path.
type Service struct {
	// Name is the declared identifier (^[a-z][a-z0-9_]*$, CAP-011).
	Name string `yaml:"name"`
	// Title / Description are the declared presentation facts.
	Title       string `yaml:"title"`
	Description string `yaml:"description,omitempty"`
	// UsableIn is the closed set {action_effect}; the only consumer this
	// round is the S5b Action effect reference, so the backend lowering
	// generates no route, no endpoint, and no caller for a service (L4 does
	// not route services — RFC-0019 §6). The contract and the once
	// implementation are the only products.
	UsableIn []string `yaml:"usable_in"`
	// Inputs / Outputs are the declared parameter lists, in declaration
	// order (the order the target spells the method's parameters in).
	Inputs  []ServiceParam `yaml:"inputs,omitempty"`
	Outputs []ServiceParam `yaml:"outputs,omitempty"`
	// Errors are the declared error codes, in declaration order; the target
	// spells them into the contract's documented failure surface.
	Errors []ServiceError `yaml:"errors,omitempty"`
}

// ServiceParam is one declared service parameter. Type is the declared BIR
// type name (no language spelling — the target's language.types table owns
// that); Target names the referenced entity for reference params.
type ServiceParam struct {
	Name     string `yaml:"name"`
	Type     string `yaml:"type"`
	Target   string `yaml:"target,omitempty"`
	Required bool   `yaml:"required,omitempty"`
}

// ServiceError is one declared service error code.
type ServiceError struct {
	Code      string `yaml:"code"`
	Retryable bool   `yaml:"retryable,omitempty"`
}
