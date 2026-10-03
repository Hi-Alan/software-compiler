package pass

import (
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

func TestAttachDocumentFlowDerives(t *testing.T) {
	doc := &bir.Document{
		Version: "0.2",
		App:     bir.App{Name: "test", Title: "Test"},
		Entities: []bir.Entity{
			{
				Name: "SalesOrder",
				Fields: []bir.Field{
					{Name: "partner", Type: "reference", Target: "Partner"},
					{Name: "state", Type: "enum", Values: []string{"draft", "approved"}},
					{Name: "owner", Type: "principal"},
				},
				Relations: []bir.Relation{{Name: "lines", Type: "collection", Target: "OrderLine", Strength: "master_detail"}},
			},
			{
				Name: "DeliveryOrder",
				Fields: []bir.Field{
					{Name: "sales_order", Type: "reference", Target: "SalesOrder"},
					{Name: "partner", Type: "reference", Target: "Partner"},
					{Name: "owner", Type: "principal"},
					{Name: "state", Type: "enum", Values: []string{"pending", "shipped"}},
				},
				Relations: []bir.Relation{{Name: "lines", Type: "collection", Target: "DeliveryOrderLine", Strength: "master_detail"}},
			},
			{
				Name: "OrderLine",
				Fields: []bir.Field{
					{Name: "sales_order", Type: "reference", Target: "SalesOrder", Strength: "master_detail"},
					{Name: "product", Type: "reference", Target: "Product"},
					{Name: "qty", Type: "integer"},
				},
			},
			{
				Name: "DeliveryOrderLine",
				Fields: []bir.Field{
					{Name: "delivery_order", Type: "reference", Target: "DeliveryOrder", Strength: "master_detail"},
					{Name: "product", Type: "reference", Target: "Product"},
					{Name: "shipped_qty", Type: "integer"},
				},
			},
		},
	}
	enr := &Enrichment{
		EntityTable: map[string]string{
			"SalesOrder": "sales_orders", "DeliveryOrder": "delivery_orders",
			"OrderLine": "order_lines", "DeliveryOrderLine": "delivery_order_lines",
		},
		FieldColumn: map[string]map[string]string{
			"SalesOrder":        {"partner": "partner_id", "state": "state"},
			"DeliveryOrder":     {"sales_order": "sales_order_id", "partner": "partner_id", "owner": "owner", "state": "state"},
			"OrderLine":         {"sales_order": "sales_order_id", "product": "product_id", "qty": "qty"},
			"DeliveryOrderLine": {"delivery_order": "delivery_order_id", "product": "product_id", "shipped_qty": "shipped_qty"},
		},
	}
	capDoc := &capir.Document{
		Entities: []capir.EntityCapabilities{
			{
				Entity: "SalesOrder", EmitSchema: true,
				Endpoints: []capir.EndpointCap{{
					Resource: "SalesOrder", Path: "sales_orders", Parameter: "sales_order",
					Actions: []string{"list", "create", "get", "update", "delete"},
				}},
			},
			{
				Entity: "DeliveryOrder", EmitSchema: true,
				DocumentFlow: &capir.DocumentFlowCapabilities{
					SourceEntity: "SalesOrder", To: "DeliveryOrder", DeriveAction: "ship_from_order",
					CopyRefs: []string{"partner", "lines"}, TraceRefField: "sales_order",
					AllowRederive: "once",
					SourceGate:    &capir.LifecyclePinCap{Kind: "state", Name: "approved"},
				},
			},
		},
	}
	entityByName := map[string]bir.Entity{}
	for _, e := range doc.Entities {
		entityByName[e.Name] = e
	}
	backend := &tir.BackendIR{
		Endpoints: []tir.Endpoint{{Resource: "SalesOrder"}},
	}
	attachDocumentFlowDerives(backend, capDoc, enr, entityByName)
	if len(backend.Endpoints[0].Derives) != 1 {
		t.Fatalf("derives = %d, want 1", len(backend.Endpoints[0].Derives))
	}
	d := backend.Endpoints[0].Derives[0]
	if d.Action != "ship_from_order" || d.TargetEntity != "DeliveryOrder" {
		t.Fatalf("derive = %+v", d)
	}
	if len(d.LineFieldColumns) == 0 || d.TraceColumn != "sales_order_id" {
		t.Fatalf("derive detail = %+v", d)
	}
}

// documentFlowFixture builds a SalesOrder -> DeliveryOrder derive whose two
// line entities share four mappable fields (product, qty, seq, tenant), the
// shape examples/led-erp-full produces. Four shared fields matter: with only
// one or two, a random map iteration has a 1/2 chance of coincidentally
// landing in sorted order and would mask a determinism regression.
func documentFlowFixture() (*bir.Document, *capir.Document, *Enrichment) {
	doc := &bir.Document{
		Version: "0.2",
		App:     bir.App{Name: "test", Title: "Test"},
		Entities: []bir.Entity{
			{
				Name: "SalesOrder",
				Fields: []bir.Field{
					{Name: "partner", Type: "reference", Target: "Partner"},
					{Name: "state", Type: "enum", Values: []string{"draft", "approved"}},
				},
				Relations: []bir.Relation{{Name: "lines", Type: "collection", Target: "OrderLine", Strength: "master_detail"}},
			},
			{
				Name: "DeliveryOrder",
				Fields: []bir.Field{
					{Name: "sales_order", Type: "reference", Target: "SalesOrder"},
					{Name: "state", Type: "enum", Values: []string{"pending", "shipped"}},
				},
				Relations: []bir.Relation{{Name: "lines", Type: "collection", Target: "DeliveryOrderLine", Strength: "master_detail"}},
			},
			{
				Name: "OrderLine",
				Fields: []bir.Field{
					{Name: "sales_order", Type: "reference", Target: "SalesOrder", Strength: "master_detail"},
					{Name: "product", Type: "reference", Target: "Product"},
					{Name: "qty", Type: "integer"},
					{Name: "seq", Type: "integer"},
					{Name: "tenant", Type: "reference", Target: "Tenant"},
				},
			},
			{
				Name: "DeliveryOrderLine",
				Fields: []bir.Field{
					{Name: "delivery_order", Type: "reference", Target: "DeliveryOrder", Strength: "master_detail"},
					{Name: "product", Type: "reference", Target: "Product"},
					{Name: "shipped_qty", Type: "integer"},
					{Name: "seq", Type: "integer"},
					{Name: "tenant", Type: "reference", Target: "Tenant"},
				},
			},
		},
	}
	enr := &Enrichment{
		FieldColumn: map[string]map[string]string{
			"OrderLine":         {"product": "product_id", "qty": "qty", "seq": "seq", "tenant": "tenant_id"},
			"DeliveryOrderLine": {"product": "product_id", "shipped_qty": "shipped_qty", "seq": "seq", "tenant": "tenant_id"},
		},
	}
	capDoc := &capir.Document{
		Entities: []capir.EntityCapabilities{{
			Entity: "DeliveryOrder",
			DocumentFlow: &capir.DocumentFlowCapabilities{
				SourceEntity: "SalesOrder", To: "DeliveryOrder", DeriveAction: "ship_from_order",
				CopyRefs: []string{"lines"}, TraceRefField: "sales_order", AllowRederive: "once",
			},
		}},
	}
	return doc, capDoc, enr
}

func documentFlowLineFieldColumns(t *testing.T) []tir.LineFieldCopy {
	t.Helper()
	doc, capDoc, enr := documentFlowFixture()
	entityByName := map[string]bir.Entity{}
	for _, e := range doc.Entities {
		entityByName[e.Name] = e
	}
	backend := &tir.BackendIR{Endpoints: []tir.Endpoint{{Resource: "SalesOrder"}}}
	attachDocumentFlowDerives(backend, capDoc, enr, entityByName)
	if len(backend.Endpoints[0].Derives) != 1 {
		t.Fatalf("derives = %d, want 1", len(backend.Endpoints[0].Derives))
	}
	return backend.Endpoints[0].Derives[0].LineFieldColumns
}

// buildDeriveAction builds LineFieldColumns by ranging over the lineFieldMap
// Go map, so a bare `for range` there let the runtime's randomized map
// iteration order reach the emitted IR and the laravel-cap controller — the
// same input compiled to byte-different artifacts. LineFieldColumns must be
// emitted in sorted source-field order instead.
func TestDocumentFlowLineFieldColumnsAreSorted(t *testing.T) {
	want := []tir.LineFieldCopy{
		{SourceColumn: "product_id", TargetColumn: "product_id"},
		{SourceColumn: "qty", TargetColumn: "shipped_qty"},
		{SourceColumn: "seq", TargetColumn: "seq"},
		{SourceColumn: "tenant_id", TargetColumn: "tenant_id"},
	}
	got := documentFlowLineFieldColumns(t)
	if len(got) != len(want) {
		t.Fatalf("LineFieldColumns = %+v, want %d entries", got, len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("LineFieldColumns[%d] = %+v, want %+v (full: %+v)", i, got[i], want[i], got)
		}
	}
}

// The artifact-level guarantee: repeated lowerings of the same input must
// produce the same LineFieldColumns. Asserting stability across many runs
// rather than a single sortedness check is what actually pins determinism —
// Go randomizes map iteration per range statement, so 200 identical results
// cannot happen by chance if the slice is built by ranging over the map.
func TestDocumentFlowLineFieldColumnsAreStableAcrossRuns(t *testing.T) {
	first := documentFlowLineFieldColumns(t)
	const runs = 200
	for i := 0; i < runs; i++ {
		got := documentFlowLineFieldColumns(t)
		if len(got) != len(first) {
			t.Fatalf("run %d: LineFieldColumns = %+v, want %+v", i, got, first)
		}
		for j := range got {
			if got[j] != first[j] {
				t.Fatalf("run %d: LineFieldColumns = %+v, want %+v", i, got, first)
			}
		}
	}
}
