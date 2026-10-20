package lower

import (
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
)

// Structured validation predicates carry Params["predicate"] and no CEL
// string. They must not re-open the legacy pending entry (CONF-REL-04).
func TestCollectPendingStructuredValidationDoesNotPend(t *testing.T) {
	l := &lowering{pend: map[string]bool{}}
	l.collectPending(&capir.EntityCapabilities{
		Entity:   "OrderLine",
		Patterns: []string{"validation"},
		Constraints: []capir.ExpressionRule{{
			Kind:   "validation",
			Field:  "code",
			Params: map[string]string{"predicate": "field_is_unique", "field": "code"},
		}},
	})
	if l.pend["validation:legacy-expressions"] {
		t.Fatal("structured predicate re-opened validation:legacy-expressions")
	}
}

// A rule that still carries the legacy five-expression family must keep
// pending, so the entry remains a true statement about what is not executed.
func TestCollectPendingLegacyValidationStillPends(t *testing.T) {
	l := &lowering{pend: map[string]bool{}}
	l.collectPending(&capir.EntityCapabilities{
		Entity:   "OrderLine",
		Patterns: []string{"validation"},
		Constraints: []capir.ExpressionRule{{
			Kind:       "validation",
			Field:      "code",
			Expression: "has(resource.code) && resource.code is unique",
		}},
	})
	if !l.pend["validation:legacy-expressions"] {
		t.Fatal("legacy expression did not register validation:legacy-expressions")
	}
}

func TestHasLegacyValidationExpressions(t *testing.T) {
	cases := []struct {
		name  string
		rules []capir.ExpressionRule
		want  bool
	}{
		{
			name:  "structured predicate",
			rules: []capir.ExpressionRule{{Kind: "validation", Params: map[string]string{"predicate": "field_matches_regex"}}},
			want:  false,
		},
		{
			name: "structured predicate with leftover pseudo-CEL stays legacy",
			rules: []capir.ExpressionRule{{
				Kind:       "validation",
				Params:     map[string]string{"predicate": "field_is_unique"},
				Expression: "is unique",
			}},
			want: true,
		},
		{
			name:  "legacy is unique",
			rules: []capir.ExpressionRule{{Kind: "validation", Expression: "resource.code is unique"}},
			want:  true,
		},
		{
			name:  "legacy arrow",
			rules: []capir.ExpressionRule{{Kind: "validation", Expression: "(has(resource.a)) => b"}},
			want:  true,
		},
		{
			name:  "legacy matchesRegex",
			rules: []capir.ExpressionRule{{Kind: "validation", Expression: "!resource.code.matchesRegex(\"x\")"}},
			want:  true,
		},
		{
			name:  "non-validation kind is out of scope",
			rules: []capir.ExpressionRule{{Kind: "invariant", Expression: "a => b"}},
			want:  false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := hasLegacyValidationExpressions(tc.rules); got != tc.want {
				t.Fatalf("hasLegacyValidationExpressions = %v, want %v", got, tc.want)
			}
		})
	}
}
