package v2

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/routepath"
)

// route_spelling_test.go pins the B3b boundary: JS route punctuation is
// spelled in exactly one place, from the route carrier, and no production
// file in this package carries a literal member segment of its own.

func TestSpellJSPath(t *testing.T) {
	tests := []struct {
		name  string
		route routepath.RoutePath
		path  string
		want  string
	}{
		{
			name:  "zero carrier returns the input unchanged",
			route: routepath.RoutePath{},
			path:  "/orders/:id",
			want:  "/orders/:id",
		},
		{
			name:  "collection with leading slash is unchanged",
			route: routepath.Collection("/orders"),
			path:  "/orders",
			want:  "/orders",
		},
		{
			name:  "collection without leading slash is unchanged",
			route: routepath.Collection("orders"),
			path:  "orders",
			want:  "orders",
		},
		{
			name:  "bare member interpolates the record slot",
			route: routepath.Member("/orders", routepath.RecordSlot, ""),
			path:  "/orders/:id",
			want:  "/orders/${id}",
		},
		{
			name:  "suffixed member interpolates the slot and keeps the suffix",
			route: routepath.Member("/invoices/search/saved-views", routepath.RecordSlot, "/run"),
			path:  "/invoices/search/saved-views/:id/run",
			want:  "/invoices/search/saved-views/${id}/run",
		},
		{
			name:  "named slot interpolates its own name",
			route: routepath.Member("/line-items", "viewId", ""),
			path:  "/line-items/:viewId",
			want:  "/line-items/${viewId}",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := SpellJSPath(tc.route, tc.path); got != tc.want {
				t.Errorf("SpellJSPath(%+v, %q) = %q, want %q", tc.route, tc.path, got, tc.want)
			}
		})
	}
}

// TestProductionSourcesSpellNoLiteralMemberSegment is the B3b stop condition
// made mechanical: no non-test source file in this package may contain the
// quoted literal ":id". Comments may mention the portable segment unquoted;
// a quoted occurrence is the string plumbing this package must not own.
func TestProductionSourcesSpellNoLiteralMemberSegment(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("read package dir: %v", err)
	}
	checked := 0
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		if strings.Contains(string(src), "\":id\"") {
			t.Errorf("%s contains the quoted literal \":id\": the member punctuation is SpellJSPath's single responsibility", name)
		}
		checked++
	}
	if checked == 0 {
		t.Fatal("no production source files checked; the guard would pass vacuously")
	}
}

// TestLoadTargetRejectsMemberSlotTransportKey is the A1 negative: route
// punctuation is template-owned, so the manifest has no key that could carry
// member-slot syntax. LoadTarget decodes with KnownFields(true), which makes
// the closed transport vocabulary mechanical rather than a convention.
func TestLoadTargetRejectsMemberSlotTransportKey(t *testing.T) {
	const base = `name: probe
kind: backend
driver: generic
root: backend
skeleton: skeleton
overlays: overlays
language: {types: {string: string}}
paths: {model: "model"}
`
	for _, key := range []string{"member_slot", "path_param_style", "route_syntax"} {
		t.Run("rejects "+key, func(t *testing.T) {
			dir := t.TempDir()
			manifest := base + "transport: {api_prefix: /api, " + key + ": x}\n"
			if err := os.WriteFile(filepath.Join(dir, manifestName), []byte(manifest), 0o644); err != nil {
				t.Fatalf("write manifest: %v", err)
			}
			_, err := LoadTarget(dir)
			if err == nil {
				t.Fatalf("LoadTarget accepted transport.%s: member-slot syntax must stay out of the manifest", key)
			}
			if !strings.Contains(err.Error(), key) {
				t.Fatalf("LoadTarget rejected the manifest but did not name %q: %v", key, err)
			}
		})
	}
	// Control: the closed transport object still loads with its one key.
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, manifestName), []byte(base+"transport: {api_prefix: /api}\n"), 0o644); err != nil {
		t.Fatalf("write manifest: %v", err)
	}
	if _, err := LoadTarget(dir); err != nil {
		t.Fatalf("baseline transport object does not load: %v", err)
	}
}
