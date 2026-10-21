// Package buildinfo exposes the reference implementation and BM Spec versions.
package buildinfo

const (
	CompilerVersion = "0.3.0-rc.1"
	SpecVersion     = "0.3.0-rc.1"
	BIRVersion      = "0.3"
	// DefaultRequestedLevel is the level `scc conformance` asks the suite to
	// prove when the caller names none. It is a request, not a claim: the level
	// this build conforms to is whatever a run of the suite proves.
	DefaultRequestedLevel = 2
)

// Declaration is the public BM Spec conformance claim for this implementation.
type Declaration struct {
	Implementation string      `yaml:"implementation" json:"implementation"`
	Version        string      `yaml:"version" json:"version"`
	Conformance    Conformance `yaml:"conformance" json:"conformance"`
}

// Conformance identifies the claimed normative profile.
type Conformance struct {
	SpecVersion string `yaml:"spec_version" json:"spec_version"`
	// Level is the level a PUBLISHED declaration claims (conformance.yaml).
	// CurrentDeclaration leaves it zero on purpose: a binary does not prove a
	// level by declaring one, and two constants that agree are not a run.
	Level      int      `yaml:"level,omitempty" json:"level,omitempty"`
	Extensions []string `yaml:"extensions" json:"extensions"`
}

// CurrentDeclaration returns a fresh, serialization-stable declaration of what
// the build IS (identity and capability extensions) — never of the level it
// has proven. The level is derived from one suite run and reported there.
func CurrentDeclaration() Declaration {
	return Declaration{
		Implementation: "scc",
		Version:        CompilerVersion,
		Conformance: Conformance{
			SpecVersion: SpecVersion,
			Extensions:  []string{"pattern.lookup", "presentation.x6"},
		},
	}
}
