package pattern_test

import (
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/naming"
	"github.com/Alan/SoftwareCompiler/internal/pattern"
)

// TestResourcePathIsSingleRule pins the one pluralization rule the patterns now
// share with the rest of the compiler: ResourcePath is Pluralize(ToSnake), and
// TableName uses the same composition. The literal expectations are here so a
// future "improvement" to one of the branches cannot silently change every API
// path and table name at once.
func TestResourcePathIsSingleRule(t *testing.T) {
	cases := []struct {
		entity string
		path   string
	}{
		{"Company", "companies"},
		{"Address", "addresses"},
		{"Box", "boxes"},
		{"Series", "serieses"},
		{"OrderItem", "order_items"},
		{"Bus", "buses"},
		{"Status", "statuses"},
		{"Customer", "customers"},
	}

	for _, tc := range cases {
		t.Run(tc.entity, func(t *testing.T) {
			snake := naming.ToSnake(tc.entity)
			if got, want := naming.ResourcePath(tc.entity), naming.Pluralize(snake); got != want {
				t.Fatalf("ResourcePath(%q) = %q, want Pluralize(ToSnake) = %q", tc.entity, got, want)
			}
			if got, want := naming.TableName(tc.entity), naming.ResourcePath(tc.entity); got != want {
				t.Fatalf("TableName(%q) = %q, want ResourcePath = %q", tc.entity, got, want)
			}
			if got := naming.ResourcePath(tc.entity); got != tc.path {
				t.Fatalf("ResourcePath(%q) = %q, want %q", tc.entity, got, tc.path)
			}
			if got := naming.TableName(tc.entity); got != tc.path {
				t.Fatalf("TableName(%q) = %q, want %q", tc.entity, got, tc.path)
			}
		})
	}
}

// TestCrudUsesNamingPackage makes the consumer carry the proof: the crud
// expansion must produce exactly what internal/naming derives, so a second
// per-pattern rule would show up here as a divergence rather than as a stale
// golden far downstream.
func TestCrudUsesNamingPackage(t *testing.T) {
	const entity = "Company"

	got, err := pattern.CrudPattern{}.Expand(pattern.ExpandContext{
		Entity: pattern.HostEntityFrom(
			entity,
			"公司",
			[]pattern.HostField{{Name: "name", Type: "string"}},
			[]string{"name"},
			[]string{"name"},
		),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Endpoints) != 1 {
		t.Fatalf("endpoints = %d, want 1", len(got.Endpoints))
	}

	ep := got.Endpoints[0]
	if want := naming.ResourcePath(entity); ep.Path != want {
		t.Fatalf("endpoint path = %q, want naming.ResourcePath = %q", ep.Path, want)
	}
	if want := naming.ToSnake(entity); ep.Parameter != want {
		t.Fatalf("endpoint parameter = %q, want naming.ToSnake = %q", ep.Parameter, want)
	}
}
