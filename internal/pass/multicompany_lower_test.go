package pass

import (
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

func TestAttachMultiCompanyPartitions(t *testing.T) {
	enr := &Enrichment{
		EntityTable: map[string]string{"SalesOrder": "sales_orders"},
		FieldColumn: map[string]map[string]string{
			"SalesOrder": {"tenant": "tenant_id", "partner": "partner_id", "owner": "owner"},
		},
	}
	capDoc := &capir.Document{
		Entities: []capir.EntityCapabilities{
			{
				Entity: "SalesOrder", EmitSchema: true,
				MultiCompany: &capir.MultiCompanyCapabilities{
					PartitionDimensions: []string{"tenant"},
					CrossPartition:      "none",
				},
				Endpoints: []capir.EndpointCap{{
					Resource: "SalesOrder", Path: "sales_orders", Parameter: "sales_order",
					Actions: []string{"list", "create"},
				}},
			},
		},
	}
	backend := &tir.BackendIR{
		Endpoints: []tir.Endpoint{{
			Resource:  "SalesOrder",
			Path:      "sales_orders",
			Parameter: "sales_order",
			Actions:   []string{"list", "create"},
		}},
	}
	attachMultiCompanyPartitions(backend, capDoc, enr)
	mc := backend.Endpoints[0].MultiCompany
	if mc == nil || !mc.Partitioned {
		t.Fatalf("expected partitioned endpoint, got %#v", mc)
	}
	if mc.PrimaryPartitionColumn != "tenant_id" {
		t.Fatalf("primary column = %q", mc.PrimaryPartitionColumn)
	}
	if !mc.InjectOnCreate {
		t.Fatal("expected inject_on_create")
	}
}

func TestAttachMultiCompanySharedDefinition(t *testing.T) {
	capDoc := &capir.Document{
		Entities: []capir.EntityCapabilities{
			{
				Entity: "Product", EmitSchema: true,
				MultiCompany: &capir.MultiCompanyCapabilities{SharedDefinition: true},
				Endpoints: []capir.EndpointCap{{
					Resource: "Product", Actions: []string{"list"},
				}},
			},
		},
	}
	backend := &tir.BackendIR{
		Endpoints: []tir.Endpoint{{Resource: "Product", Actions: []string{"list"}}},
	}
	attachMultiCompanyPartitions(backend, capDoc, &Enrichment{})
	mc := backend.Endpoints[0].MultiCompany
	if mc == nil || !mc.SharedDefinition || mc.Partitioned {
		t.Fatalf("shared definition projection = %#v", mc)
	}
}
