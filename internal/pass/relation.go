package pass

import (
	"fmt"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/trace"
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

	// Bijective pairing: a reference A->B must correspond to exactly one
	// collection B->A, and vice versa. Pair on (from,to) direction rather than
	// the FK column, which is identical for reciprocal edges and therefore
	// cannot detect duplicate or ambiguous pairings.
	type pairKey struct{ from, to string }
	refByPair := map[pairKey][]refEdge{}
	for _, b := range refs {
		k := pairKey{b.from, b.to}
		refByPair[k] = append(refByPair[k], b)
	}
	collByPair := map[pairKey][]collEdge{}
	for _, h := range colls {
		k := pairKey{h.from, h.to}
		collByPair[k] = append(collByPair[k], h)
	}

	// FK column conflict: two references A->B would share FKName(B).
	for _, b := range refs {
		group := refByPair[pairKey{b.from, b.to}]
		if len(group) > 1 {
			return nil, relationDiagnostic(
				fmt.Sprintf("entities[%d].fields[%d]", b.entityIndex, b.fieldIndex),
				fmt.Sprintf("entity %s has %d references to %s; FK column %q can hold only one", b.from, len(group), b.to, b.fk),
			)
		}
	}

	// Each reference A->B must have exactly one reciprocal collection B->A.
	for _, b := range refs {
		reciprocal := collByPair[pairKey{b.to, b.from}]
		if len(reciprocal) == 0 {
			return nil, relationDiagnostic(
				fmt.Sprintf("entities[%d].fields[%d]", b.entityIndex, b.fieldIndex),
				fmt.Sprintf("reference %s.%s to %s requires a reciprocal collection on %s", b.from, b.field, b.to, b.to),
			)
		}
		if len(reciprocal) > 1 {
			h := reciprocal[0]
			return nil, relationDiagnostic(
				fmt.Sprintf("entities[%d].relations[%d]", h.entityIndex, h.relationIndex),
				fmt.Sprintf("collection %s.%s of %s has multiple reciprocal references from %s", h.from, h.name, h.to, h.to),
			)
		}
	}

	// Each collection B->A must have exactly one reciprocal reference A->B.
	for _, h := range colls {
		if byName[h.to] == nil {
			return nil, relationDiagnostic(
				fmt.Sprintf("entities[%d].relations[%d]", h.entityIndex, h.relationIndex),
				fmt.Sprintf("collection target %q is missing", h.to),
			)
		}
		if len(refByPair[pairKey{h.to, h.from}]) == 0 {
			return nil, relationDiagnostic(
				fmt.Sprintf("entities[%d].relations[%d]", h.entityIndex, h.relationIndex),
				fmt.Sprintf("collection %s.%s of %s requires a reciprocal reference field on %s", h.from, h.name, h.to, h.to),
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
		Source:   trace.DocumentElement("business.ir.yaml"),
	}}
	return &diagnostic.Error{Diagnostics: diagnostics}
}
