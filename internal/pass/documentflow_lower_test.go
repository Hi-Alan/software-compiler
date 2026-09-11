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
