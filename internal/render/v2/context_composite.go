package v2

import (
	"fmt"
	"github.com/Alan/SoftwareCompiler/internal/tir2"
)

// storageKind resolves a semantic storage type explicitly carried by lowering.
// The target vocabulary spells it; no driver branches on target names.
func storageKind(f tir2.Field) string {
	if f.StorageType != "" {
		return f.StorageType
	}
	return f.Type
}

type DefaultView struct{ Column, Value string }

func checkRounding(mode string) error {
	switch mode {
	case "half_up", "half_even", "half_down", "toward_zero", "away_from_zero", "floor", "ceiling":
		return nil
	}
	return fmt.Errorf("numeric.rounding %q is outside the supported set", mode)
}
