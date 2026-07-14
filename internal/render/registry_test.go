package render_test

import (
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/render"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

type stubBackend struct{ name string }

func (s stubBackend) Name() string { return s.name }
func (stubBackend) Render(*tir.BackendIR, string, string) error { return nil }

type stubFrontend struct{ name string }

func (s stubFrontend) Name() string { return s.name }
func (stubFrontend) Render(*tir.FrontendIR, string, string) error { return nil }

func TestRegistryLookupAndUnknown(t *testing.T) {
	render.RegisterBackend(stubBackend{name: "stub-backend"})
	render.RegisterFrontend(stubFrontend{name: "stub-frontend"})

	if _, err := render.LookupBackend("stub-backend"); err != nil {
		t.Fatal(err)
	}
	if _, err := render.LookupFrontend("stub-frontend"); err != nil {
		t.Fatal(err)
	}
	if _, err := render.LookupBackend("does-not-exist"); err == nil {
		t.Fatal("expected error for unknown backend")
	}
	if _, err := render.LookupFrontend("does-not-exist"); err == nil {
		t.Fatal("expected error for unknown frontend")
	}
}
