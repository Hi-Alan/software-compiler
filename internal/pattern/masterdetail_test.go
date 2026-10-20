package pattern

import (
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

func TestMasterDetailExpandMarksCollection(t *testing.T) {
	host := HostEntity{
		Name: "Quote",
		Fields: []HostField{
			{Name: "quote_number", Type: "string"},
		},
		Relations: []HostRelation{
			{Name: "lines", Type: "collection", Target: "QuoteLine", Strength: "master_detail"},
		},
	}
	got, _, err := DefaultRegistry().ExpandEntity(host, []PatternRef{
		{Name: "crud"},
		{Name: "master-detail", Params: map[string]any{
			"parent_field":     "quote",
			"line_order_field": "seq",
			"cascade_delete":   true,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Relations) != 1 {
		t.Fatalf("expected 1 relation, got %d", len(got.Relations))
	}
	r := got.Relations[0]
	if r.Kind != "collection" || r.Strength != "master_detail" {
		t.Fatalf("unexpected relation: %+v", r)
	}
	if r.Target != "QuoteLine" || r.ParentField != "quote" || r.LineOrderField != "seq" {
		t.Fatalf("relation metadata wrong: %+v", r)
	}
	if r.OnDelete != "cascade" {
		t.Fatalf("master-detail must cascade by default, got %q", r.OnDelete)
	}
}

func TestMasterDetailExpandCascadeOff(t *testing.T) {
	host := HostEntity{
		Name: "Quote",
		Fields: []HostField{
			{Name: "quote_number", Type: "string"},
		},
		Relations: []HostRelation{
			{Name: "lines", Type: "collection", Target: "QuoteLine", Strength: "master_detail"},
		},
	}
	got, _, err := DefaultRegistry().ExpandEntity(host, []PatternRef{
		{Name: "master-detail", Params: map[string]any{"cascade_delete": false}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Relations[0].OnDelete != "restrict" {
		t.Fatalf("cascade_delete:false must yield restrict, got %q", got.Relations[0].OnDelete)
	}
}

func TestMasterDetailRejectsUnknownAndWrongTypeParams(t *testing.T) {
	host := HostEntity{Name: "Quote"}
	for _, params := range []map[string]any{
		{"unknown": true},
		{"cascade_delete": "yes"},
		{"parent_field": true},
	} {
		if _, _, err := DefaultRegistry().ExpandEntity(host, []PatternRef{{Name: "master-detail", Params: params}}); err == nil {
			t.Fatalf("expected invalid params to fail: %#v", params)
		}
	}
}

func TestMasterDetailExpandMarksReference(t *testing.T) {
	host := HostEntity{
		Name: "QuoteLine",
		Fields: []HostField{
			{Name: "quote", Type: "reference", Target: "Quote", Strength: "master_detail"},
		},
	}
	got, _, err := DefaultRegistry().ExpandEntity(host, []PatternRef{
		{Name: "crud"},
		{Name: "master-detail", Params: map[string]any{"line_order_field": "seq"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, r := range got.Relations {
		if r.Kind == "reference" && r.Target == "Quote" && r.Strength == "master_detail" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected master_detail reference relation, got %+v", got.Relations)
	}
}

func TestMasterDetailRenderTouches(t *testing.T) {
	var p Pattern = MasterDetailPattern{}
	rt, ok := p.(HasRenderTouches)
	if !ok {
		t.Fatal("master-detail must declare RenderTouches")
	}
	touches := rt.RenderTouches()
	if len(touches.Actions) == 0 {
		t.Fatal("master-detail must reuse crud actions")
	}
}

var _ = capir.EntityCapabilities{}

func TestMasterDetailDeleteGuardRequiresLifecycle(t *testing.T) {
	host := HostEntity{Name: "Quote"}
	_, _, err := DefaultRegistry().ExpandEntity(host, []PatternRef{
		{Name: "master-detail", Params: map[string]any{"delete_guard": "status == 'draft'"}},
	})
	if err == nil {
		t.Fatal("expected delete_guard without lifecycle to fail")
	}
	diags := diagnostic.FromError(err)
	if len(diags) != 1 || diags[0].Code != "PAT-DG-001" {
		t.Fatalf("diagnostics = %+v, want one PAT-DG-001", diags)
	}
}
