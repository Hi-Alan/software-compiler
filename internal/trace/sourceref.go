// Package trace defines the shared provenance type used to record where a
// derived compiler artifact (a Target IR node or a diagnostic) originated in
// the Business IR model. This is the "model -> code" leg of IR traceability:
// every generated column, resource field, page widget or diagnostic can be
// traced back to the model element (Entity/Field/Relation) that produced it.
//
// All fields use omitempty so a missing SourceRef never changes deterministic
// output and never breaks existing golden fixtures.
package trace

// SourceRef records the Business IR model element a derived node or diagnostic
// came from.
//
// Element naming convention (fill when projecting):
//
//	entity-level:   "Entity.<Name>"
//	field-level:    "Entity.<Name>.Field.<field>"
//	relation-level: "Entity.<Name>.Relation.<name>"
//
// For synthetic columns (id / created_at / updated_at) that belong to an
// entity rather than a single field, use the entity-level element.
type SourceRef struct {
	Document string `yaml:"document,omitempty" json:"document,omitempty"` // app/document id (optional)
	Element  string `yaml:"element,omitempty" json:"element,omitempty"`   // e.g. "Entity.SalesOrder.Field.grand_total"
	Pattern  string `yaml:"pattern,omitempty" json:"pattern,omitempty"`   // pattern instance that produced it (optional)
}

// DocumentElement returns provenance for diagnostics that can be located in an
// input document but cannot yet be attributed to a valid model element.
func DocumentElement(name string) *SourceRef {
	return &SourceRef{Document: name}
}

// EntityElement returns a SourceRef for an entity-level element.
func EntityElement(name string) *SourceRef {
	return &SourceRef{Element: "Entity." + name}
}

// FieldElement returns a SourceRef for a field-level element.
func FieldElement(entity, field string) *SourceRef {
	return &SourceRef{Element: "Entity." + entity + ".Field." + field}
}

// RelationElement returns a SourceRef for a relation-level element.
func RelationElement(entity, relation string) *SourceRef {
	return &SourceRef{Element: "Entity." + entity + ".Relation." + relation}
}
