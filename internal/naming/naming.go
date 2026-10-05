// Package naming holds the compiler's cross-target name conventions: case
// conversion, pluralization, table / foreign-key / API path derivation.
//
// It is a leaf package (imports nothing compiler-internal) so both the Kernel
// passes (internal/pass) and the render pipelines (internal/render/pipeline)
// can share one implementation. S3a-0 moved these here from internal/pass to
// break the render/pipeline → pass reverse dependency (S3-0 report §7.4.2
// fix ②): path naming is a shared convention, not a pass-internal detail.
//
// These conventions are cross-target by design: e.g. FKName(target) =
// snake(target) + "_id" is the module-wide foreign-key convention (S3-0
// §7.1.3), not any single backend's lexical choice.
package naming

import (
	"strings"
	"unicode"
)

// ToSnake converts PascalCase / camelCase to snake_case.
func ToSnake(s string) string {
	var b strings.Builder
	for i, r := range s {
		if unicode.IsUpper(r) {
			if i > 0 {
				b.WriteByte('_')
			}
			b.WriteRune(unicode.ToLower(r))
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// Pluralize applies a minimal English pluralization for table names.
func Pluralize(s string) string {
	lower := strings.ToLower(s)
	switch {
	case strings.HasSuffix(lower, "y") && len(s) > 1 && !isVowel(rune(lower[len(lower)-2])):
		return s[:len(s)-1] + "ies"
	case strings.HasSuffix(lower, "s") || strings.HasSuffix(lower, "x") ||
		strings.HasSuffix(lower, "z") || strings.HasSuffix(lower, "ch") || strings.HasSuffix(lower, "sh"):
		return s + "es"
	default:
		return s + "s"
	}
}

func isVowel(r rune) bool {
	switch r {
	case 'a', 'e', 'i', 'o', 'u':
		return true
	}
	return false
}

// TableName returns snake plural table name from Entity name.
func TableName(entityName string) string {
	return Pluralize(ToSnake(entityName))
}

// FKName returns conventional foreign key column name.
func FKName(targetEntity string) string {
	return ToSnake(targetEntity) + "_id"
}

// ResourcePath returns kebab/plural API path segment.
func ResourcePath(entityName string) string {
	return Pluralize(ToSnake(entityName))
}
