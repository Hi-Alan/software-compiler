package pass

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/tir"
)

func TestOrderTablesByFKIsStableForMultipleParents(t *testing.T) {
	tables := []tir.Table{
		{
			Name: "line_items",
			Columns: []tir.Column{
				{Name: "product_id", Type: "reference", RefTable: "products"},
				{Name: "order_id", Type: "reference", RefTable: "orders"},
			},
		},
		{Name: "orders"},
		{Name: "products"},
		{Name: "notes"},
	}

	ordered, err := orderTablesByFK(tables)
	if err != nil {
		t.Fatal(err)
	}
	got := tableNames(ordered)
	want := []string{"orders", "products", "line_items", "notes"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("migration order: want %v, got %v", want, got)
	}
}

func TestOrderTablesByFKAllowsSelfReference(t *testing.T) {
	tables := []tir.Table{{
		Name: "categories",
		Columns: []tir.Column{
			{Name: "parent_id", Type: "reference", RefTable: "categories"},
		},
	}}

	ordered, err := orderTablesByFK(tables)
	if err != nil {
		t.Fatal(err)
	}
	if got := tableNames(ordered); !reflect.DeepEqual(got, []string{"categories"}) {
		t.Fatalf("unexpected order: %v", got)
	}
}

func TestOrderTablesByFKRejectsCycle(t *testing.T) {
	tables := []tir.Table{
		{
			Name: "lefts",
			Columns: []tir.Column{
				{Name: "right_id", Type: "reference", RefTable: "rights"},
			},
		},
		{
			Name: "rights",
			Columns: []tir.Column{
				{Name: "left_id", Type: "reference", RefTable: "lefts"},
			},
		},
	}

	_, err := orderTablesByFK(tables)
	if err == nil || !strings.Contains(err.Error(), "cyclic foreign key dependency") {
		t.Fatalf("expected dependency cycle error, got %v", err)
	}
}

func tableNames(tables []tir.Table) []string {
	names := make([]string, len(tables))
	for i, table := range tables {
		names[i] = table.Name
	}
	return names
}
