package pass

import (
	"github.com/Alan/SoftwareCompiler/internal/naming"
)

// The naming helpers below are thin delegations to internal/naming, the leaf
// package that owns the compiler's cross-target name conventions (S3a-0 moved
// the implementations there so they could be shared without importing this
// package). The wrappers keep the pass package's established surface stable
// for its callers.
//
// ⚠️ This note once added "so internal/render/pipeline could share them" — that
// package was removed with the v1 pipeline in the S3d batch B cutover (commit
// 5a6c19b). The ToSnake / Pluralize / ResourcePath / Ensure wrappers that had
// no caller in internal/** or cmd/** were dropped with it; TableName / FKName
// stay because the pass package still consumes them (normalize.go, relation.go).

// TableName returns snake plural table name from Entity name.
func TableName(entityName string) string { return naming.TableName(entityName) }

// FKName returns conventional foreign key column name.
func FKName(targetEntity string) string { return naming.FKName(targetEntity) }
