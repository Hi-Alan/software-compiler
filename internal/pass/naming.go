package pass

import (
	"fmt"

	"github.com/Alan/SoftwareCompiler/internal/naming"
)

// The naming helpers below are thin delegations to internal/naming, the leaf
// package that owns the compiler's cross-target name conventions (S3a-0 moved
// the implementations there so internal/render/pipeline could share them
// without importing this package). The wrappers keep the pass package's
// established surface stable for its callers.

// ToSnake converts PascalCase / camelCase to snake_case.
func ToSnake(s string) string { return naming.ToSnake(s) }

// Pluralize applies a minimal English pluralization for table names.
func Pluralize(s string) string { return naming.Pluralize(s) }

// TableName returns snake plural table name from Entity name.
func TableName(entityName string) string { return naming.TableName(entityName) }

// FKName returns conventional foreign key column name.
func FKName(targetEntity string) string { return naming.FKName(targetEntity) }

// ResourcePath returns kebab/plural API path segment.
func ResourcePath(entityName string) string { return naming.ResourcePath(entityName) }

// Ensure reports a formatted error.
func Ensure(cond bool, format string, args ...any) error {
	if cond {
		return nil
	}
	return fmt.Errorf(format, args...)
}
