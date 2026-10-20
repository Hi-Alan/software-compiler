package pattern

// pagination_defaults_test.go — the registry's crud pagination default is a
// DOCUMENT MIRROR, not a live default. The live baseline is DP L3
// (internal/projection/requests.go DeriveRequests). This test pins the mirror
// to the DP constants so the two cannot drift: changing either side alone
// turns red.

import (
	"os"
	"path/filepath"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/Alan/SoftwareCompiler/internal/projection"
)

func TestCrudRegistryPaginationMirrorsDPBaseline(t *testing.T) {
	body, err := os.ReadFile(filepath.Join(registryYAMLDir(), "crud.yaml"))
	if err != nil {
		t.Fatalf("read crud.yaml: %v", err)
	}
	var doc struct {
		Params         map[string]any `yaml:"params"`
		ProposedParams map[string]any `yaml:"proposed_params"`
	}
	if err := yaml.Unmarshal(body, &doc); err != nil {
		t.Fatalf("parse crud.yaml: %v", err)
	}
	// The entry lives under proposed_params today; accept params too so a
	// later promotion does not silently drop this gate.
	pagination, ok := doc.ProposedParams["pagination"].(map[string]any)
	if !ok {
		pagination, ok = doc.Params["pagination"].(map[string]any)
	}
	if !ok {
		t.Fatal("crud.yaml: params/proposed_params.pagination missing")
	}
	raw, ok := pagination["default"].(string)
	if !ok {
		t.Fatalf("crud.yaml: pagination.default is %T, want the documented flow mapping string", pagination["default"])
	}
	var defaultDoc map[string]any
	if err := yaml.Unmarshal([]byte(raw), &defaultDoc); err != nil {
		t.Fatalf("parse crud.yaml pagination.default %q: %v", raw, err)
	}

	defaultPage, ok := defaultDoc["default_page_size"].(int)
	if !ok {
		t.Fatalf("crud.yaml pagination.default declares no integer default_page_size: %v", defaultDoc)
	}
	maxPage, ok := defaultDoc["max_page_size"].(int)
	if !ok {
		t.Fatalf("crud.yaml pagination.default declares no integer max_page_size: %v", defaultDoc)
	}
	if got, want := int64(defaultPage), projection.DefaultPageSize; got != want {
		t.Fatalf("crud.yaml default_page_size = %d, DP DefaultPageSize = %d", got, want)
	}
	if got, want := int64(maxPage), projection.DefaultMaxPageSize; got != want {
		t.Fatalf("crud.yaml max_page_size = %d, DP DefaultMaxPageSize = %d", got, want)
	}

	// The registry's author-facing mode vocabulary is {offset,page}; both
	// mean the IR closed set's page mode. Any other token is a second truth.
	mode, _ := defaultDoc["mode"].(string)
	var irMode string
	switch mode {
	case "offset", "page":
		irMode = projection.PaginationModePage
	default:
		t.Fatalf("crud.yaml pagination mode = %q, want one of offset|page", mode)
	}
	if irMode != projection.PaginationModePage {
		t.Fatalf("mode %q maps to %q, want the IR page mode %q", mode, irMode, projection.PaginationModePage)
	}
	if projection.PaginationModePage == projection.PaginationModeCursor {
		t.Fatalf("projection's page and cursor modes are the same token %q", projection.PaginationModePage)
	}
}
