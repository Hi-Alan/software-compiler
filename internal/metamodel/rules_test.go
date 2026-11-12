package metamodel

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestIdentifierAndEdgeRulesAreExported(t *testing.T) {
	dir := filepath.Join(repoRoot(t), "patterns", "registry")
	doc, err := Build(dir)
	if err != nil {
		t.Fatal(err)
	}
	if doc.Identifiers.EntityName == "" || doc.Identifiers.MemberName == "" || doc.Identifiers.AppName == "" {
		t.Fatalf("identifier rules empty: %+v", doc.Identifiers)
	}
	if doc.Identifiers.ActionName == "" || doc.Identifiers.CapabilityName == "" {
		t.Fatalf("action/capability rules empty: %+v", doc.Identifiers)
	}
	wantReserved := []string{"created_at", "id", "updated_at"}
	if !reflect.DeepEqual(doc.Identifiers.ReservedFields, wantReserved) {
		t.Fatalf("reserved fields = %v, want %v", doc.Identifiers.ReservedFields, wantReserved)
	}
	if got := doc.EdgeRules.StrengthOnDelete["lookup"]; !reflect.DeepEqual(got, []string{"restrict", "set_null"}) {
		t.Fatalf("lookup on_delete space = %v", got)
	}
	if got := doc.EdgeRules.StrengthOnDelete["master_detail"]; !reflect.DeepEqual(got, []string{"restrict", "cascade"}) {
		t.Fatalf("master_detail on_delete space = %v", got)
	}
	if !doc.EdgeRules.ReparentSelfReferentialOnly {
		t.Fatal("reparent rule not exported")
	}
	if len(doc.EdgeRules.Strengths) != 2 || len(doc.EdgeRules.OnDelete) != 4 {
		t.Fatalf("edge closed sets = %v / %v", doc.EdgeRules.Strengths, doc.EdgeRules.OnDelete)
	}
}

func TestSchemaVersionIsScenarioUIContract(t *testing.T) {
	if SchemaVersion != "2.1.0" {
		t.Fatalf("schema version = %s, want 2.1.0", SchemaVersion)
	}
}
