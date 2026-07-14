package render

import (
	"fmt"
	"sync"

	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// BackendRenderer renders portable BackendIR to a backend codebase.
type BackendRenderer interface {
	Name() string
	Render(ir *tir.BackendIR, outDir, templatesRoot string) error
}

// FrontendRenderer renders portable FrontendIR to a frontend codebase.
type FrontendRenderer interface {
	Name() string
	Render(ir *tir.FrontendIR, outDir, templatesRoot string) error
}

var (
	backendMu   sync.RWMutex
	frontendMu  sync.RWMutex
	backends    = map[string]BackendRenderer{}
	frontends   = map[string]FrontendRenderer{}
)

// RegisterBackend registers a backend renderer by name.
func RegisterBackend(r BackendRenderer) {
	backendMu.Lock()
	defer backendMu.Unlock()
	backends[r.Name()] = r
}

// RegisterFrontend registers a frontend renderer by name.
func RegisterFrontend(r FrontendRenderer) {
	frontendMu.Lock()
	defer frontendMu.Unlock()
	frontends[r.Name()] = r
}

// LookupBackend returns a registered backend renderer.
func LookupBackend(name string) (BackendRenderer, error) {
	backendMu.RLock()
	defer backendMu.RUnlock()
	r, ok := backends[name]
	if !ok {
		return nil, fmt.Errorf("unsupported backend target %q", name)
	}
	return r, nil
}

// LookupFrontend returns a registered frontend renderer.
func LookupFrontend(name string) (FrontendRenderer, error) {
	frontendMu.RLock()
	defer frontendMu.RUnlock()
	r, ok := frontends[name]
	if !ok {
		return nil, fmt.Errorf("unsupported frontend target %q", name)
	}
	return r, nil
}

// BackendNames returns registered backend target names.
func BackendNames() []string {
	backendMu.RLock()
	defer backendMu.RUnlock()
	out := make([]string, 0, len(backends))
	for k := range backends {
		out = append(out, k)
	}
	return out
}

// FrontendNames returns registered frontend target names.
func FrontendNames() []string {
	frontendMu.RLock()
	defer frontendMu.RUnlock()
	out := make([]string, 0, len(frontends))
	for k := range frontends {
		out = append(out, k)
	}
	return out
}
