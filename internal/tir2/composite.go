package tir2

// NumericSpec is the exact integer-conversion metadata from the Kernel snapshot.
// ToBase is the number of standard ticks per input unit, UnitScale is the
// member/currency table scale. Target-declared rounding acts only at narrowing.
type NumericSpec struct {
	ToBase    int `yaml:"to_base"`
	UnitScale int `yaml:"unit_scale"`
}
