package conformance_test

import (
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/conformance"
)

func TestExtensionIDsClosedSet(t *testing.T) {
	if len(conformance.ExtensionIDs) != 9 {
		t.Fatalf("ExtensionIDs length = %d, want 9", len(conformance.ExtensionIDs))
	}
	seen := map[string]bool{}
	for _, id := range conformance.ExtensionIDs {
		if id == "" {
			t.Fatal("ExtensionIDs contains empty string")
		}
		if seen[id] {
			t.Fatalf("duplicate extension id %q", id)
		}
		seen[id] = true
		if !conformance.KnownExtension(id) {
			t.Fatalf("KnownExtension(%q) = false", id)
		}
	}
	if !conformance.KnownExtension("layout.x6") {
		t.Fatal("expected layout.x6 in closed set")
	}
	if conformance.KnownExtension("unknown.extension") {
		t.Fatal("unknown.extension must not be known")
	}
}
