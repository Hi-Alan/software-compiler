package pass_test

import (
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/pass"
	"github.com/Alan/SoftwareCompiler/internal/pattern"
)

func TestExpandPassRetainsLookupOnlyCapabilities(t *testing.T) {
	doc := &bir.Document{
		Version: "0.1",
		App:     bir.App{Name: "demo", Title: "Demo"},
		Entities: []bir.Entity{{
			Name:     "Category",
			Label:    "类别",
			Patterns: []pattern.PatternRef{{Name: "lookup"}},
			Fields: []bir.Field{
				{Name: "name", Type: "string"},
				{Name: "sort_order", Type: "integer"},
				{Name: "is_sentinel", Type: "boolean"},
			},
		}},
	}

	got, _, err := pass.ExpandPass(doc, pattern.DefaultRegistry())
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Entities) != 1 || got.Entities[0].CatalogRole != "lookup_catalog" {
		t.Fatalf("lookup-only capability was dropped: %+v", got.Entities)
	}
}

func TestExpandPassRetainsRelationOnlyCapabilities(t *testing.T) {
	doc := &bir.Document{
		Version: "0.1",
		App:     bir.App{Name: "demo", Title: "Demo"},
		Entities: []bir.Entity{{
			Name:     "Quote",
			Label:    "报价",
			Patterns: []pattern.PatternRef{{Name: "master-detail"}},
			Fields:   []bir.Field{{Name: "number", Type: "string"}},
			Relations: []bir.Relation{{
				Name: "lines", Type: "collection", Target: "QuoteLine", Strength: "master_detail",
			}},
		}},
	}

	got, _, err := pass.ExpandPass(doc, pattern.DefaultRegistry())
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Entities) != 1 || len(got.Entities[0].Relations) != 1 {
		t.Fatalf("relation-only capability was dropped: %+v", got.Entities)
	}
}
