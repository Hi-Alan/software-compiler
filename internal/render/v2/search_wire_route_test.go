package v2

// search_wire_route_test.go — B5 cross-layer route consistency.
//
// The saved-view routes exist twice by construction:
//   - the wire projection assigns every action its L4 path
//     (internal/projection/wire/actions.go:searchActionBase -> actionRoute);
//   - the backend renderer spells the search endpoint's route table
//     (internal/render/v2/context.go:buildSearchRouteView).
//
// Both must name the same route. The wire is the artifact the frontend calls;
// the route table is what the backend serves. A divergence compiles on both
// sides and fails only at runtime, so it is asserted here, before rendering.
//
// The comparison is byte-for-byte for every segment except the parameter
// token: the wire spells it `:id` (its L4 convention) while the gin route
// table spells it `:viewId` (templates/gin/overlays/handler.go.jet:131). That
// name is target vocabulary and is neutralized by B3a/B3b; its position,
// prefix and suffix are the invariant this test guards.

import (
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/projection/wire"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// searchRouteFixture returns the CapIR an Invoice search pattern expands:
// the crud resource endpoint plus the pattern's own search endpoint. The
// search path is a parameter so the negative case can corrupt it.
func searchRouteFixture(searchPath string) *capir.Document {
	contracts := make([]capir.ActionContract, 0, len(searchVerbs))
	for _, verb := range searchVerbs {
		contracts = append(contracts, capir.ActionContract{
			ID: "demo.invoice." + verb, Name: verb, Subject: "Invoice",
			Kind: verb, Transaction: "sync",
		})
	}
	return &capir.Document{
		App: capir.AppMeta{Name: "demo", Title: "Demo"},
		Entities: []capir.EntityCapabilities{{
			Entity: "Invoice",
			APIs:   []capir.APICap{{Name: "invoices", Entity: "Invoice", Base: "/invoices"}},
			Endpoints: []capir.EndpointCap{
				{Resource: "Invoice", Style: "rest_resource", Path: "invoices", Parameter: "invoice",
					Actions: []string{"list", "create", "get", "update", "delete"}},
				{Resource: "Invoice", Style: "rest_resource", Path: searchPath, Parameter: "invoice",
					Actions: append([]string(nil), searchVerbs...)},
			},
			ActionContracts: contracts,
		}},
	}
}

// ginSearchRoute spells one SearchRouteEntry as templates/gin/overlays/
// handler.go.jet:131 does. It is the concrete route the backend serves.
func ginSearchRoute(entry SearchRouteEntry) string {
	path := "/" + entry.Path
	if entry.Param {
		path += "/:viewId"
	}
	return path + entry.Suffix
}

// canonicalParamName collapses the one intentional spelling difference
// between the wire path and the gin route table: the parameter token's name.
func canonicalParamName(path string) string {
	path = strings.ReplaceAll(path, "/:viewId", "/:param")
	return strings.ReplaceAll(path, "/:id", "/:param")
}

// savedViewRouteMismatches compares the wire action paths with the renderer's
// route table. It returns one message per divergence and never calls t.Fatal,
// so the negative test can inspect the result.
func savedViewRouteMismatches(contract *wire.Contract, sv SearchRouteView) []string {
	var mismatches []string
	byName := make(map[string]wire.ActionShape, len(contract.Actions))
	for _, action := range contract.Actions {
		byName[action.Name] = action
	}
	if len(sv.Entries) != len(searchVerbs) {
		mismatches = append(mismatches, "renderer route entries = "+strconv.Itoa(len(sv.Entries))+
			", want "+strconv.Itoa(len(searchVerbs)))
		return mismatches
	}
	for i, verb := range searchVerbs {
		action, ok := byName[verb]
		if !ok {
			mismatches = append(mismatches, "wire carries no action for "+verb)
			continue
		}
		entry := sv.Entries[i]
		rendered := ginSearchRoute(entry)
		if action.Method != entry.HTTP {
			mismatches = append(mismatches, verb+": wire method "+action.Method+
				" != renderer method "+entry.HTTP)
		}
		if canonicalParamName(action.Path) != canonicalParamName(rendered) {
			mismatches = append(mismatches, verb+": wire path "+action.Path+
				" != renderer route "+rendered)
			continue
		}
		// Everything but the parameter token must be byte-identical.
		if !entry.Param && action.Path != rendered {
			mismatches = append(mismatches, verb+": wire path "+action.Path+
				" != renderer route "+rendered+" (no parameter token to explain the diff)")
		}
	}
	return mismatches
}

// TestSavedViewRoutesMatchWire is the positive half: for the same search
// endpoint, the five saved-view verbs (and search_list) carry one route.
func TestSavedViewRoutesMatchWire(t *testing.T) {
	const searchPath = "invoices/search"

	contract := &wire.Contract{App: "demo"}
	if diags := wire.AttachActions(contract, searchRouteFixture(searchPath)); len(diags) != 0 {
		t.Fatalf("wire diagnostics: %+v", diags)
	}

	target, err := LoadTarget(filepath.Join(templatesRoot, "gin"))
	if err != nil {
		t.Fatalf("load gin target: %v", err)
	}
	registry, err := LoadRegistry(target)
	if err != nil {
		t.Fatalf("load gin registry: %v", err)
	}
	renderer := &Renderer{Target: target, Registry: registry}
	sv, err := buildSearchRouteView(renderer, &tir.Endpoint{
		Resource:  "Invoice",
		Path:      searchPath,
		Parameter: "invoice",
		Actions:   append([]string(nil), searchVerbs...),
	})
	if err != nil {
		t.Fatalf("build search route view: %v", err)
	}
	if sv.Path != searchPath {
		t.Fatalf("renderer search base = %q, want %q", sv.Path, searchPath)
	}

	if mismatches := savedViewRouteMismatches(contract, sv); len(mismatches) != 0 {
		t.Fatalf("wire and renderer disagree on the saved-view routes:\n  %s",
			strings.Join(mismatches, "\n  "))
	}
}

// TestSavedViewRoutesRejectDivergentWireBase is the negative half: a wire
// derived from a different search base must be reported. This is the durable
// form of B5's falsification (corrupt the base -> red).
func TestSavedViewRoutesRejectDivergentWireBase(t *testing.T) {
	contract := &wire.Contract{App: "demo"}
	if diags := wire.AttachActions(contract, searchRouteFixture("/x/saved-views")); len(diags) != 0 {
		t.Fatalf("wire diagnostics: %+v", diags)
	}

	target, err := LoadTarget(filepath.Join(templatesRoot, "gin"))
	if err != nil {
		t.Fatalf("load gin target: %v", err)
	}
	registry, err := LoadRegistry(target)
	if err != nil {
		t.Fatalf("load gin registry: %v", err)
	}
	renderer := &Renderer{Target: target, Registry: registry}
	sv, err := buildSearchRouteView(renderer, &tir.Endpoint{
		Resource:  "Invoice",
		Path:      "invoices/search",
		Parameter: "invoice",
		Actions:   append([]string(nil), searchVerbs...),
	})
	if err != nil {
		t.Fatalf("build search route view: %v", err)
	}

	mismatches := savedViewRouteMismatches(contract, sv)
	if len(mismatches) == 0 {
		t.Fatal("a wire whose search base is /x/saved-views was accepted; the route comparison has no teeth")
	}
	for _, mismatch := range mismatches {
		if !strings.Contains(mismatch, "/x/saved-views") {
			t.Errorf("mismatch does not name the corrupted base: %s", mismatch)
		}
	}
}
