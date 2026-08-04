// Package buildinfo exposes the reference implementation and BM Spec versions.
package buildinfo

const (
	CompilerVersion  = "0.2.0-rc.1"
	SpecVersion      = "0.2.0-rc.1"
	BIRVersion       = "0.2"
	ConformanceLevel = 2
)

// Declaration is the public BM Spec conformance claim for this implementation.
type Declaration struct {
	Implementation string      `yaml:"implementation" json:"implementation"`
	Version        string      `yaml:"version" json:"version"`
	Conformance    Conformance `yaml:"conformance" json:"conformance"`
}

// Conformance identifies the claimed normative profile.
type Conformance struct {
	SpecVersion string   `yaml:"spec_version" json:"spec_version"`
	Level       int      `yaml:"level" json:"level"`
	Extensions  []string `yaml:"extensions" json:"extensions"`
}

// CurrentDeclaration returns a fresh, serialization-stable declaration.
func CurrentDeclaration() Declaration {
	return Declaration{
		Implementation: "scc",
		Version:        CompilerVersion,
		Conformance: Conformance{
			SpecVersion: SpecVersion,
			Level:       ConformanceLevel,
			Extensions:  []string{"pattern.lookup", "presentation.x6"},
		},
	}
}
