package pipeline_test

import (
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/render"
	"github.com/Alan/SoftwareCompiler/internal/render/pipeline"
)

func TestDiscoverTargets(t *testing.T) {
	if err := pipeline.DiscoverTargets("../../../templates"); err != nil {
		t.Fatal(err)
	}

	foundLaravel := false
	for _, n := range render.BackendNames() {
		if n == "laravel" {
			foundLaravel = true
		}
	}
	if !foundLaravel {
		t.Fatalf("laravel not registered, backends: %v", render.BackendNames())
	}

	foundVue := false
	for _, n := range render.FrontendNames() {
		if n == "vue-tdesign" {
			foundVue = true
		}
	}
	if !foundVue {
		t.Fatalf("vue-tdesign not registered, frontends: %v", render.FrontendNames())
	}
}

func TestLoadLaravelManifest(t *testing.T) {
	m, err := pipeline.LoadManifest("../../../templates/laravel")
	if err != nil {
		t.Fatal(err)
	}
	if m.Name != "laravel" || m.Driver != "laravel" {
		t.Fatalf("unexpected manifest: %+v", m)
	}
}
