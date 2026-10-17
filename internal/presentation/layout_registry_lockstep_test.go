package presentation

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"gopkg.in/yaml.v3"
)

// TestRegistryBlockClosedSetsMatchGo pins the two closed sets the Expand owns
// against the registry contract (patterns/presentation/layout.yaml), the same way
// internal/layouttree pins the mode table.
//
// The check reads the registry file rather than a duplicated constant: a
// registry YAML nothing CHECKS is worse than none, because the day the Go table
// changes the YAML keeps stating the old contract with the same confidence.
func TestRegistryBlockClosedSetsMatchGo(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("..", "..", "patterns", "presentation", "layout.yaml"))
	if err != nil {
		t.Fatalf("layout registry contract is unreadable: %v", err)
	}
	var entry struct {
		BlockKinds      []string `yaml:"block_kinds"`
		LegacyPositions []string `yaml:"legacy_positions"`
	}
	if err := yaml.Unmarshal(body, &entry); err != nil {
		t.Fatal(err)
	}
	if len(entry.BlockKinds) != len(layoutBlockKinds) {
		t.Fatalf("registry declares %d block kinds, Go refuses all but %d — one of them states a kind nothing renders or refuses one that is rendered",
			len(entry.BlockKinds), len(layoutBlockKinds))
	}
	for _, kind := range entry.BlockKinds {
		if !layoutBlockKinds[kind] {
			t.Errorf("registry declares block kind %q, the Expand refuses it", kind)
		}
	}
	if !reflect.DeepEqual(entry.LegacyPositions, legacyPositions) {
		t.Errorf("legacy positions: registry %v, Go %v — the ORDER is quoted in the diagnostic, so it is part of the contract",
			entry.LegacyPositions, legacyPositions)
	}
}
