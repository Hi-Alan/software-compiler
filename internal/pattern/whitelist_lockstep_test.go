package pattern_test

import (
	"sort"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/pattern"
)

// TestRegistryMatchesBIRWhitelist keeps the pattern registry and the BIR
// validation whitelist (internal/bir/pattern_names.go) a single source of
// truth in both directions. BIR validation reads the whitelist directly since
// S3a-0 broke the bir → pattern reverse dependency (S3-0 report §7.4.2 fix ①);
// without this test a pattern registered here but missing there would be
// rejected with PAT-001 at validation time instead of failing loudly here.
func TestRegistryMatchesBIRWhitelist(t *testing.T) {
	registry := map[string]bool{}
	for _, n := range pattern.DefaultRegistry().KnownNames() {
		registry[n] = true
	}
	whitelist := map[string]bool{}
	for _, n := range bir.KnownPatternNames() {
		whitelist[n] = true
	}

	var missingFromWhitelist []string
	for n := range registry {
		if !whitelist[n] {
			missingFromWhitelist = append(missingFromWhitelist, n)
		}
	}
	var missingFromRegistry []string
	for n := range whitelist {
		if !registry[n] {
			missingFromRegistry = append(missingFromRegistry, n)
		}
	}
	if len(missingFromWhitelist) != 0 || len(missingFromRegistry) != 0 {
		sort.Strings(missingFromWhitelist)
		sort.Strings(missingFromRegistry)
		t.Fatalf("pattern registry and BIR whitelist drifted: registered but not whitelisted %v; whitelisted but not registered %v (update internal/bir/pattern_names.go in the same change)",
			missingFromWhitelist, missingFromRegistry)
	}
	if len(registry) == 0 {
		t.Fatal("both registry and whitelist are empty; the lockstep is vacuous")
	}
}
