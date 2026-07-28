package pass

import "github.com/Alan/SoftwareCompiler/internal/bir"

// Enrichment holds derived physical names. It is not part of hand-written Business IR.
type Enrichment struct {
	// EntityTable maps entity name → table name (e.g. Customer → customers).
	EntityTable map[string]string
	// FieldColumn maps entity → logical field → physical column
	// (e.g. Contact.customer → customer_id; string fields map to themselves).
	FieldColumn map[string]map[string]string
	// CollectionFK maps entity → collection relation name → FK column on the target table
	// (e.g. Customer.contacts → customer_id).
	CollectionFK map[string]map[string]string
}

// ColumnFor returns the physical column for a logical field name.
func (e *Enrichment) ColumnFor(entity, field string) string {
	if e == nil || e.FieldColumn == nil {
		return field
	}
	m := e.FieldColumn[entity]
	if m == nil {
		return field
	}
	if c, ok := m[field]; ok {
		return c
	}
	return field
}

// TableFor returns the derived table name for an entity.
func (e *Enrichment) TableFor(entity string) string {
	if e == nil || e.EntityTable == nil {
		return TableName(entity)
	}
	if t, ok := e.EntityTable[entity]; ok {
		return t
	}
	return TableName(entity)
}

// NormalizePass fills convention defaults on Business IR (presentation hints only).
func NormalizePass(doc *bir.Document) error {
	for i := range doc.Entities {
		e := &doc.Entities[i]
		var listCols []string
		var formFields []string
		for _, f := range e.Fields {
			listCols = append(listCols, f.Name)
			if f.Computed == "" && f.Type != "principal" {
				formFields = append(formFields, f.Name)
			}
		}
		if len(e.ListCols) == 0 {
			e.ListCols = listCols
		}
		if len(e.FormFields) == 0 {
			e.FormFields = formFields
		}
	}
	return nil
}
