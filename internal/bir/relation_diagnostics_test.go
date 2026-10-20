package bir

import "testing"

// The relation-declaration codes (code-mapping.md §4.3, spec/02-kernel.md
// §2.5.1). Each case is a minimal Order/OrderLine document whose only defect
// is the one under test, so the assertion can also pin the Location.

// relationDoc builds a two-entity document: Order carries the relations,
// OrderLine carries the reference field. Both tails are spliced verbatim so
// the case reads as the declaration it exercises.
func relationDoc(orderRelations, orderLineFields string) string {
	return `version: "0.2"
app: { name: rel_demo, title: Relation Demo }
entities:
  - name: Order
    label: Order
    patterns: [crud]
    fields:
      - { name: no, type: string }
    relations:
` + orderRelations + `  - name: OrderLine
    label: Order line
    patterns: [crud]
    fields:
` + orderLineFields
}

func TestRelationDeclarationDiagnostics(t *testing.T) {
	const (
		plainLine   = "      - { name: order, type: reference, target: Order }\n"
		plainRel    = "      - { name: lines, type: collection, target: OrderLine }\n"
		lineLoc     = "entities[1].fields[0]"
		relationLoc = "entities[0].relations[0]"
	)

	cases := []struct {
		name string
		doc  string
		code string
		loc  string
	}{
		{
			// Two relations in one entity may not share a name. The second
			// declaration is the one reported.
			name: "duplicate-relation-name",
			doc: relationDoc(
				plainRel+
					"      - { name: lines, type: collection, target: OrderLine }\n",
				plainLine),
			code: "KERN-REL-002",
			loc:  "entities[0].relations[1].name",
		},
		{
			// strength is a closed set on the Relation carrier.
			name: "relation-strength-outside-closed-set",
			doc: relationDoc(
				"      - { name: lines, type: collection, target: OrderLine, strength: partial }\n",
				plainLine),
			code: "KERN-REL-005",
			loc:  relationLoc + ".strength",
		},
		{
			// ... and on the reference-Field carrier, with the same code.
			name: "reference-strength-outside-closed-set",
			doc: relationDoc(
				plainRel,
				"      - { name: order, type: reference, target: Order, strength: weak }\n"),
			code: "KERN-REL-005",
			loc:  lineLoc + ".strength",
		},
		{
			// on_delete is a closed set on the Relation carrier.
			name: "relation-on-delete-outside-closed-set",
			doc: relationDoc(
				"      - { name: lines, type: collection, target: OrderLine, on_delete: purge }\n",
				plainLine),
			code: "KERN-REL-006",
			loc:  relationLoc + ".on_delete",
		},
		{
			// ... and on the reference-Field carrier.
			name: "reference-on-delete-outside-closed-set",
			doc: relationDoc(
				plainRel,
				"      - { name: order, type: reference, target: Order, on_delete: purge }\n"),
			code: "KERN-REL-006",
			loc:  lineLoc + ".on_delete",
		},
		{
			// set_null nulls the FK column, so the column must admit null: a
			// required reference can never satisfy the delete behavior.
			name: "set-null-on-required-reference",
			doc: relationDoc(
				plainRel,
				"      - { name: order, type: reference, target: Order, required: true, on_delete: set_null }\n"),
			code: "KERN-REL-009",
			loc:  lineLoc + ".on_delete",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			diags := loadInlineDocDiagnostics(t, tc.doc)
			for _, d := range diags {
				if d.Code == tc.code && d.Location == tc.loc {
					return
				}
			}
			t.Fatalf("missing %s at %s in %#v", tc.code, tc.loc, diags)
		})
	}
}

// TestRelationNameCollisionWithFieldStaysKERN008 pins the split the
// duplicate-relation-name code leaves in place: a relation that reuses a
// sibling field's name is a member conflict (KERN-008), not a duplicate
// relation name (KERN-REL-002). The conformance golden
// level-1/negative/duplicate-members pins the same attribution on the wire.
func TestRelationNameCollisionWithFieldStaysKERN008(t *testing.T) {
	doc := `version: "0.2"
app: { name: rel_clash, title: Relation Clash }
entities:
  - name: Order
    label: Order
    patterns: [crud]
    fields:
      - { name: lines, type: string }
    relations:
      - { name: lines, type: collection, target: OrderLine }
  - name: OrderLine
    label: Order line
    patterns: [crud]
    fields:
      - { name: order, type: reference, target: Order }
`
	codes := validateInlineDoc(t, doc)
	if !hasCode(codes, "KERN-008") {
		t.Fatalf("relation/field name clash must stay KERN-008, got %v", codes)
	}
	if hasCode(codes, "KERN-REL-002") {
		t.Fatalf("KERN-REL-002 is relation-vs-relation only, got %v", codes)
	}
}

// TestRelationVocabularyCleanDoc is the negative side: legal edge attributes
// (including the omitted forms) must not raise a relation-declaration code.
func TestRelationVocabularyCleanDoc(t *testing.T) {
	cases := []struct {
		name      string
		relations string
		orderLine string
	}{
		{
			name:      "omitted-attributes",
			relations: "      - { name: lines, type: collection, target: OrderLine }\n",
			orderLine: "      - { name: order, type: reference, target: Order }\n",
		},
		{
			name:      "lookup-set-null-optional",
			relations: "      - { name: lines, type: collection, target: OrderLine, strength: lookup, on_delete: restrict }\n",
			orderLine: "      - { name: order, type: reference, target: Order, strength: lookup, on_delete: set_null }\n",
		},
		{
			name:      "master-detail-cascade",
			relations: "      - { name: lines, type: collection, target: OrderLine, strength: master_detail, on_delete: cascade }\n",
			orderLine: "      - { name: order, type: reference, target: Order, required: true, strength: master_detail, on_delete: cascade }\n",
		},
	}
	// The raised-today relation codes; the Reserved numbers cannot appear
	// because they have no raiser (status_consumer_test.go enforces that).
	mustStaySilent := []string{"KERN-REL-001", "KERN-REL-002", "KERN-REL-005", "KERN-REL-006", "KERN-REL-009"}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// The master_detail cases need the pattern on both ends or PAT-003
			// fires; it is unrelated to the closed-set codes under test, so the
			// assertion is scoped to the relation codes.
			codes := validateInlineDoc(t, relationDoc(tc.relations, tc.orderLine))
			for _, code := range mustStaySilent {
				if hasCode(codes, code) {
					t.Fatalf("legal edge attributes raised %s: %v", code, codes)
				}
			}
		})
	}
}
