package lower

import (
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
)

// The lower's on_delete guard is the back half of the same closed set BIR
// judges (spec/02-kernel.md §2.5.1): restrict|set_null|cascade|reparent. A
// self-referential edge declaring reparent is legal at the declaration
// surface, so the lowering must not reject it under KERN-008 (impl-45:
// before the fix this set held three values and killed the edge here).
func TestValidateRelationFactsAcceptsSelfReferentialReparent(t *testing.T) {
	cases := []struct {
		name string
		in   *capir.EntityInput
	}{
		{
			name: "relation carrier",
			in: &capir.EntityInput{
				Entity: "Category",
				Relations: []capir.InputRelation{{
					Name:     "subcategories",
					Kind:     "collection",
					Target:   "Category",
					Strength: "lookup",
					OnDelete: "reparent",
				}},
			},
		},
		{
			name: "reference field carrier",
			in: &capir.EntityInput{
				Entity: "Category",
				Fields: []capir.InputField{{
					Name: "parent",
					Type: "reference",
					Reference: &capir.InputRef{
						Target:   "Category",
						Strength: "lookup",
						OnDelete: "reparent",
					},
				}},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := validateRelationFacts(tc.in.Entity, tc.in); err != nil {
				t.Fatalf("reparent is inside the closed set: %v", err)
			}
		})
	}
}

// A value outside the four-value set still fails, and the message must name
// the whole set — the text is the only place an author learns what the set is.
func TestValidateRelationFactsRejectsOutsideOnDeleteSet(t *testing.T) {
	cases := []struct {
		name string
		in   *capir.EntityInput
	}{
		{
			name: "relation carrier",
			in: &capir.EntityInput{
				Entity: "Category",
				Relations: []capir.InputRelation{{
					Name:     "subcategories",
					Kind:     "collection",
					Target:   "Category",
					Strength: "lookup",
					OnDelete: "orphan",
				}},
			},
		},
		{
			name: "reference field carrier",
			in: &capir.EntityInput{
				Entity: "Category",
				Fields: []capir.InputField{{
					Name: "parent",
					Type: "reference",
					Reference: &capir.InputRef{
						Target:   "Category",
						Strength: "lookup",
						OnDelete: "orphan",
					},
				}},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateRelationFacts(tc.in.Entity, tc.in)
			if err == nil {
				t.Fatal("a fifth on_delete value must be rejected")
			}
			for _, want := range []string{"orphan", "restrict|set_null|cascade|reparent", "KERN-008"} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q does not mention %q", err, want)
				}
			}
		})
	}
}
