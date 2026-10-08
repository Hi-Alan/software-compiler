package pass

import (
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/patternref"
)

func TestDocumentFlowCompatibilityMappingNeedsDeclaredFields(t *testing.T) {
	doc := &bir.Document{Entities: []bir.Entity{
		{Name: "Source", Relations: []bir.Relation{{Name: "lines", Type: "collection", Target: "SourceLine"}}},
		{Name: "Target", Relations: []bir.Relation{{Name: "lines", Type: "collection", Target: "TargetLine"}}, Patterns: []patternref.PatternRef{{Name: "document-flow", Params: map[string]any{"from": "Source"}}}},
		{Name: "SourceLine", Fields: []bir.Field{{Name: "qty", Type: "integer"}, {Name: "product", Type: "reference"}}},
		{Name: "TargetLine", Fields: []bir.Field{{Name: "shipped_qty", Type: "integer"}, {Name: "product", Type: "reference"}}},
	}}
	m := documentFlowMappings(doc)
	if len(m) != 1 || len(m[0].Fields) != 2 {
		t.Fatalf("declared mapping: %+v", m)
	}
	if m[0].Fields[1].SourceField != "qty" || m[0].Fields[1].TargetField != "shipped_qty" || m[0].Fields[1].Compatibility == "" {
		t.Fatalf("legacy alias lost provenance: %+v", m)
	}
	doc.Entities[2].Fields = nil
	m = documentFlowMappings(doc)
	if len(m) != 1 || len(m[0].Fields) != 0 {
		t.Fatalf("v1 fallback invented undeclared fields: %+v", m)
	}
	doc.Entities[1].Patterns = nil
	if m = documentFlowMappings(doc); len(m) != 0 {
		t.Fatalf("mapping survives declaration removal: %+v", m)
	}
}
