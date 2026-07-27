package pass

import (
	"fmt"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

// RelationPass validates bidirectional relations and builds Enrichment
// (table names, physical FK columns). It does not write physical names back into BIR.
func RelationPass(doc *bir.Document) (*Enrichment, error) {
	enr := &Enrichment{
		EntityTable:  map[string]string{},
		FieldColumn:  map[string]map[string]string{},
		CollectionFK: map[string]map[string]string{},
	}

	byName := map[string]*bir.Entity{}
	for i := range doc.Entities {
		e := &doc.Entities[i]
		byName[e.Name] = e
		enr.EntityTable[e.Name] = TableName(e.Name)
		enr.FieldColumn[e.Name] = map[string]string{}
		enr.CollectionFK[e.Name] = map[string]string{}
		for _, f := range e.Fields {
			if f.Type == "reference" {
				enr.FieldColumn[e.Name][f.Name] = FKName(f.Target)
			} else {
				enr.FieldColumn[e.Name][f.Name] = f.Name
			}
		}
	}

	type refEdge struct {
		from, to, field, fk     string
		entityIndex, fieldIndex int
	}
	var refs []refEdge
	type collEdge struct {
		from, to, name, fk         string
		entityIndex, relationIndex int
	}
	var colls []collEdge

	for i := range doc.Entities {
		e := &doc.Entities[i]
		for fieldIndex, f := range e.Fields {
			if f.Type != "reference" {
				continue
			}
			fk := enr.FieldColumn[e.Name][f.Name]
			refs = append(refs, refEdge{
				from: e.Name, to: f.Target, field: f.Name, fk: fk,
				entityIndex: i, fieldIndex: fieldIndex,
			})
		}
		for relationIndex, r := range e.Relations {
			if r.Type != "collection" {
				continue
			}
			fk := FKName(e.Name)
			enr.CollectionFK[e.Name][r.Name] = fk
			colls = append(colls, collEdge{
				from: e.Name, to: r.Target, name: r.Name, fk: fk,
				entityIndex: i, relationIndex: relationIndex,
			})
		}
	}

	for _, b := range refs {
		found := false
		for _, h := range colls {
			if h.from == b.to && h.to == b.from && h.fk == b.fk {
				found = true
				break
			}
		}
		if !found {
			return nil, relationDiagnostic(
				fmt.Sprintf("entities[%d].fields[%d]", b.entityIndex, b.fieldIndex),
				fmt.Sprintf("reference to %s requires a reciprocal collection on %s", b.to, b.to),
			)
		}
	}

	for _, h := range colls {
		found := false
		target := byName[h.to]
		if target == nil {
			return nil, relationDiagnostic(
				fmt.Sprintf("entities[%d].relations[%d]", h.entityIndex, h.relationIndex),
				fmt.Sprintf("collection target %q is missing", h.to),
			)
		}
		for _, f := range target.Fields {
			if f.Type == "reference" && f.Target == h.from {
				fk := enr.FieldColumn[h.to][f.Name]
				if fk == h.fk {
					found = true
					break
				}
			}
		}
		if !found {
			return nil, relationDiagnostic(
				fmt.Sprintf("entities[%d].relations[%d]", h.entityIndex, h.relationIndex),
				fmt.Sprintf("collection of %s requires a reciprocal reference field on %s", h.to, h.to),
			)
		}
	}

	return enr, nil
}

func relationDiagnostic(location, message string) error {
	diagnostics := []diagnostic.Diagnostic{{
		Code:     "KERN-011",
		Severity: diagnostic.SeverityError,
		Location: location,
		Message:  message,
	}}
	return &diagnostic.Error{Diagnostics: diagnostics}
}
