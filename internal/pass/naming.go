package pass

import (
	"fmt"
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

// Ensure reports a formatted error.
func Ensure(cond bool, format string, args ...any) error {
	if cond {
		return nil
	}
	return fmt.Errorf(format, args...)
}
