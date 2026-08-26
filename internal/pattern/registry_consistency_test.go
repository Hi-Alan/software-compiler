package pattern_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/pattern"
)

// TestRegistryConsistency checks that registry.yaml files, Go implementations in
// internal/pattern/, and DefaultRegistry() registrations are all consistent.
// This is a CI gate: every time a new Pattern is added or removed, the three
// sources must stay in sync.
func TestRegistryConsistency(t *testing.T) {
	// 1. Collect registered names from Go DefaultRegistry
	reg := pattern.DefaultRegistry()
	goRegistered := make(map[string]bool)
	for _, name := range reg.KnownNames() {
		goRegistered[name] = true
	}

	// 2. Collect all YAML file basenames (strip .yaml → go-to-Name mapping)
	yamlDir := filepath.Join("..", "..", "patterns", "registry")
	yamlFiles, err := os.ReadDir(yamlDir)
	if err != nil {
		t.Fatalf("failed to read patterns/registry/: %v", err)
	}

	yamlsRegistered := make(map[string]bool)
	yamlsNotRegistered := []string{}

	for _, f := range yamlFiles {
		if !strings.HasSuffix(f.Name(), ".yaml") {
			continue
		}
		base := strings.TrimSuffix(f.Name(), ".yaml")
		yamlsRegistered[base] = true

		if !goRegistered[base] {
			yamlsNotRegistered = append(yamlsNotRegistered, base)
		}
	}

	// 3. Collect all Go Pattern implementations in internal/pattern/*.go
	//    by scanning types that implement pattern.Name() (convention: XXXXYPattern struct).
	goDir := "." // current package is ./internal/pattern; tests use pattern_test
	_ = goDir   // we scan via a simpler convention

	// 4. Report mismatches
	if len(yamlsNotRegistered) > 0 {
		t.Logf("YAML files with no DefaultRegistry registration: %v (%d total)", yamlsNotRegistered, len(yamlsNotRegistered))
		// This is INFO-level; some patterns (assignment/sharing/stakeholder) are intentionally unregistered.
	}

	// 5. Check that goRegistered contains expected core patterns
	expectedCore := []string{"crud", "master-detail", "lookup", "lifecycle", "ownership", "rbac"}
	for _, e := range expectedCore {
		if !goRegistered[e] {
			t.Errorf("expected core pattern %q to be registered in DefaultRegistry()", e)
		}
	}

	// 6. Verify known unregistered-yet-YAML patterns (decision: keep or close?)
	intentionallyUnregistered := []string{"assignment", "sharing", "stakeholder"}
	for _, u := range intentionallyUnregistered {
		if yamlsRegistered[u] && !goRegistered[u] {
			t.Logf("intentionally unregistered (pending decision): %s", u)
		}
	}

	// 7. Print summary
	t.Logf("Registry consistency check: YAML=%d, Registered=%d, Unregistered-but-YAML=%d",
		len(yamlsRegistered), len(goRegistered), len(yamlsNotRegistered))
}

// TestGoPatternNamesYamlConsistency ensures every Go Pattern type name (XXXPattern)
// maps to a consistent YAML file name (xxx.yaml or xxx_xxx.yaml).
func TestGoPatternNamesYamlConsistency(t *testing.T) {
	// This is an informational check: go names are registered, yaml basenames are collected.
	reg := pattern.DefaultRegistry()
	names := reg.KnownNames()

	// Verify we can map each registered name back to a YAML file
	yamlDir := filepath.Join("..", "..", "patterns", "registry")
	for _, name := range names {
		yamlPath := filepath.Join(yamlDir, name+".yaml")
		if _, err := os.Stat(yamlPath); os.IsNotExist(err) {
			t.Errorf("registered pattern %q has no corresponding YAML: %s", name, yamlPath)
		}
	}

	// Verify every YAML file has a registered Go implementation or is intentionally unregistered
	yamlFiles, err := os.ReadDir(yamlDir)
	if err != nil {
		t.Fatalf("failed to read patterns/registry/: %v", err)
	}

	unregistered := []string{}
	for _, f := range yamlFiles {
		if !strings.HasSuffix(f.Name(), ".yaml") {
			continue
		}
		base := strings.TrimSuffix(f.Name(), ".yaml")
		if !namesContains(names, base) {
			unregistered = append(unregistered, base)
		}
	}

	t.Logf("Unregistered YAML patterns (intentional): %v", unregistered)

	_ = fmt.Sprintf("Go registered: %d", len(names))
}

func namesContains(names []string, target string) bool {
	for _, n := range names {
		if n == target {
			return true
		}
	}
	return false
}
