package pattern_test

import (
	"reflect"
	"sort"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/pattern"
)

func TestCrudRenderTouchesMatchesExpand(t *testing.T) {
	ctx := pattern.ExpandContext{
		Entity: pattern.HostEntityFrom(
			"Customer",
			"客户",
			[]pattern.HostField{{Name: "name", Type: "string"}},
			[]string{"name"},
			[]string{"name"},
		),
	}
	got, err := pattern.CrudPattern{}.Expand(ctx)
	if err != nil {
		t.Fatal(err)
	}
	touches := pattern.CrudPattern{}.RenderTouches()

	if !reflect.DeepEqual(got.Endpoints[0].Actions, touches.Actions) {
		t.Fatalf("endpoint actions %v != RenderTouches.Actions %v", got.Endpoints[0].Actions, touches.Actions)
	}

	kinds := map[string]bool{}
	for _, p := range got.Pages {
		kinds[p.Kind] = true
	}
	for _, want := range touches.PageKinds {
		if !kinds[want] {
			t.Fatalf("Expand pages missing kind %q (declared in RenderTouches)", want)
		}
	}
}

func TestUnionRenderTouchesCrud(t *testing.T) {
	reg := pattern.DefaultRegistry()
	got, err := reg.UnionRenderTouches([]string{"crud"})
	if err != nil {
		t.Fatal(err)
	}
	want := pattern.CrudPattern{}.RenderTouches()
	sort.Strings(want.Actions)
	sort.Strings(want.PageKinds)
	if !reflect.DeepEqual(got.Actions, want.Actions) {
		t.Fatalf("Actions = %v, want %v", got.Actions, want.Actions)
	}
	if !reflect.DeepEqual(got.PageKinds, want.PageKinds) {
		t.Fatalf("PageKinds = %v, want %v", got.PageKinds, want.PageKinds)
	}
}

func TestUnionRenderTouchesUnknown(t *testing.T) {
	reg := pattern.DefaultRegistry()
	_, err := reg.UnionRenderTouches([]string{"nope"})
	if err == nil {
		t.Fatal("expected error for unknown pattern")
	}
}
