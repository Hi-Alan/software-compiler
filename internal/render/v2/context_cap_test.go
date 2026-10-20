package v2

import (
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// This file pins the cap-target context derivations (S3b cap batch): the
// search-column fallback chain, the read-shape query whitelist, the
// partition-aware subject trigger, and the page-key vocabulary pass-through.
// The cap targets render through the same generic driver as laravel and
// vue — nothing here branches on a target name.

func capEndpoint() *tir.Endpoint {
	return &tir.Endpoint{
		Resource:     "Widget",
		SearchFields: []string{"label", "ghost_field"},
		Partition: &tir.PartitionPolicy{
			PartitionFields:        []string{"tenant"},
			PartitionColumns:       []string{"tenant_id"},
			PrimaryPartitionColumn: "tenant_id",
			InjectOnCreate:         true,
		},
	}
}

func capEntity() tir.Entity {
	return tir.Entity{
		Name: "Widget",
		Fields: []tir.Field{
			{Name: "label", Column: "label", Type: "string"},
			{Name: "id", Column: "id", Type: "id", System: true},
		},
		ReadShape: tir.ReadShape{
			ListKeys: []tir.ReadKey{
				{Name: "id", Column: "id", Type: "id"},
				{Name: "label", Column: "label", Type: "string"},
				{Name: "total", Column: "total", Type: "integer", Computed: true},
			},
		},
	}
}

// TestSearchColumnsFallbackChain pins the whitelist resolution: the declared
// SearchFields win, the single Search is the fallback, and a declared field
// with no entity match is dropped (the v1 chain, unchanged).
func TestSearchColumnsFallbackChain(t *testing.T) {
	ep := capEndpoint()
	cols := searchColumns(ep, capEntity())
	if len(cols) != 1 || cols[0] != "label" {
		t.Fatalf("SearchFields resolution: got %v, want [label] (ghost_field has no entity field)", cols)
	}

	ep.SearchFields = nil
	ep.Search = "label"
	cols = searchColumns(ep, capEntity())
	if len(cols) != 1 || cols[0] != "label" {
		t.Fatalf("Search fallback: got %v, want [label]", cols)
	}

	ep.Search = "absent"
	if cols := searchColumns(ep, capEntity()); len(cols) != 0 {
		t.Fatalf("unresolvable search: got %v, want none", cols)
	}
}

// TestQueryMapsExcludesComputed pins the filter/sort whitelist source: the
// read shape's non-computed keys, in shape order, logical-to-physical.
func TestQueryMapsExcludesComputed(t *testing.T) {
	maps := queryMaps(capEntity())
	if len(maps) != 1 {
		t.Fatalf("queryMaps: got %d pairs, want 1 (id and computed total excluded)", len(maps))
	}
	if maps[0].From != "label" || maps[0].To != "label" {
		t.Fatalf("queryMaps pairs: got %v, want label->label", maps)
	}
}

// TestPartitionedSubjectTrigger pins the subject trigger: a partitioned
// endpoint marks HasAuthSubject/HasPartition, the shared-definition form
// counts as unpartitioned, and permissions alone still trigger.
func TestPartitionedSubjectTrigger(t *testing.T) {
	ep := capEndpoint()
	if !partitioned(ep) {
		t.Fatal("enforced partition must count as partitioned")
	}
	ep.Partition.SharedDefinition = true
	if partitioned(ep) {
		t.Fatal("shared definition must not count as partitioned")
	}

	ep.Partition = nil
	ctx := &EntityContext{Entity: capEntity(), Endpoint: ep}
	if err := buildControllerView(namingTarget(), ctx); err != nil {
		t.Fatal(err)
	}
	if ctx.Controller.HasAuthSubject {
		t.Fatal("endpoint with neither permissions nor partition must not trigger HasAuthSubject")
	}

	ep.Permissions = &tir.PermissionPolicy{}
	if err := buildControllerView(namingTarget(), ctx); err != nil {
		t.Fatal(err)
	}
	if !ctx.Controller.HasAuthSubject {
		t.Fatal("permissions must trigger HasAuthSubject")
	}
	if ctx.Controller.HasPartition {
		t.Fatal("nil partition must not set HasPartition")
	}
}

// TestPagerCarriesPageKey pins the pass-through of the optional page-key
// vocabulary into the pager view and the DP caps into the pager numbers.
func TestPagerCarriesPageKey(t *testing.T) {
	tg := &Target{
		Name:       "pager-fixture",
		Pagination: PaginationDesc{SizeKey: "per_page", PageKey: "page"},
	}
	pager, ok, err := buildPager(tg, &tir.Endpoint{Pagination: &tir.Pagination{Mode: "page", DefaultSize: 20, MaxSize: 100}})
	if err != nil || !ok {
		t.Fatalf("buildPager: ok=%v err=%v", ok, err)
	}
	if pager.PageKey != "page" {
		t.Fatalf("PageKey = %q, want page", pager.PageKey)
	}
	if pager.DefaultSize != 20 || pager.MaxSize != 100 {
		t.Fatalf("caps = %d/%d, want the IR's 20/100", pager.DefaultSize, pager.MaxSize)
	}
}

// TestBuildPagerRejectsMissingCaps pins the removal of the target fallback:
// caps are DP L3 facts. A hand-built endpoint with a mode but zero caps is a
// producer contract violation, not an invitation to render 20/100.
func TestBuildPagerRejectsMissingCaps(t *testing.T) {
	tg := &Target{
		Name:       "pager-fixture",
		Pagination: PaginationDesc{SizeKey: "per_page", PageKey: "page"},
	}
	ep := &tir.Endpoint{
		Resource:   "Widget",
		Path:       "widgets",
		Pagination: &tir.Pagination{Mode: "page"},
	}
	if _, _, err := buildPager(tg, ep); err == nil {
		t.Fatal("buildPager accepted zero caps; the target fallback is supposed to be gone")
	} else {
		for _, want := range []string{"DP producer", "DeriveRequests", "lower/endpoint.go"} {
			if !strings.Contains(err.Error(), want) {
				t.Fatalf("error %q does not name %q", err, want)
			}
		}
	}
}

// TestRealV2TargetsLoad discovers and fully loads the repository's four v2
// targets (the fixtures above exercise the mechanics; this exercises the
// shipped data). A missing template, an undeclared slot or an unresolvable
// fragment table fails here — the load-time validation contract, applied to
// every real target including the cap variants.
func TestRealV2TargetsLoad(t *testing.T) {
	// The test binary runs in this package's directory; templates/ is three
	// levels up.
	const templatesRoot = "../../../templates"
	backs, err := DiscoverBackends("../../../templates")
	if err != nil {
		t.Fatal(err)
	}
	fronts, err := DiscoverFrontends("../../../templates")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"laravel", "laravel-cap"} {
		tg, ok := backs[name]
		if !ok {
			t.Fatalf("backend target %q not discovered (found %v)", name, Names(backs))
		}
		if _, err := New(tg); err != nil {
			t.Fatalf("load %s: %v", name, err)
		}
	}
	for _, name := range []string{"vue-tdesign", "vue-cap"} {
		tg, ok := fronts[name]
		if !ok {
			t.Fatalf("frontend target %q not discovered (found %v)", name, Names(fronts))
		}
		if _, err := New(tg); err != nil {
			t.Fatalf("load %s: %v", name, err)
		}
	}
}
