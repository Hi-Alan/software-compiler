package pattern

import (
	"fmt"
	"sort"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/trace"
)

// CrudBehaviorsPattern is the structural-family discipline that settles three
// cross-cutting concerns every structural pattern (crud/lookup/tree) shares.
//
// Without a single owner, each of these drags: Targets implement their own
// guesses and drift. This Pattern projects exactly three facets so the source
// of truth is one place:
//
//   - DeleteSemantics (required, enum: hard_delete|soft_delete). crud only
//     exposes a bare "delete" action; this Pattern selects the persistence
//     policy (soft-delete vs hard-delete). Compile-time unresolved == unset.
//   - OptimisticLock (optional). When enabled, the version field named by
//     OptimisticLockField is compared on update. The gate is applied in the
//     interaction phase (InteractionProvider -> add_guard), keeping add/update
//     monotonic while the guard is ANDed with any other guard.
//   - SystemFields (optional subset of created_at|updated_at|created_by|
//     updated_by). Records where audit timestamps/authorship come from so
//     attribution is single-sourced and no Target invents a column.
//
// A single crud-behaviors Instance per host is the single source of truth:
// duplicates on the same host are a PAT-002 (enforced by DefaultRegistry
// before merge) and any conflict between them is impossible because there is
// only ever one.
type CrudBehaviorsPattern struct{}

func (CrudBehaviorsPattern) Name() string { return "crud-behaviors" }

// Requires gates this Pattern behind crud: you cannot assert a structural-family
// behaviour surface on an entity that is not itself a CRUD entity.
func (CrudBehaviorsPattern) Requires() []string { return []string{"crud"} }

type crudBehaviorsConfig struct {
	DeleteSemantics     string `yaml:"delete_semantics" json:"delete_semantics"`
	OptimisticLock      bool   `yaml:"optimistic_lock" json:"optimistic_lock"`
	OptimisticLockField string `yaml:"optimistic_lock_field" json:"optimistic_lock_field"`
	SystemFields        struct {
		CreatedAt string `yaml:"created_at" json:"created_at"`
		UpdatedAt string `yaml:"updated_at" json:"updated_at"`
		CreatedBy string `yaml:"created_by" json:"created_by"`
		UpdatedBy string `yaml:"updated_by" json:"updated_by"`
		DeletedAt string `yaml:"deleted_at" json:"deleted_at"`
	} `yaml:"system_fields" json:"system_fields"`
}

func (CrudBehaviorsPattern) Expand(ctx ExpandContext) (capir.EntityCapabilities, error) {
	cfg := crudBehaviorsConfig{}
	if err := decodeParams("crud-behaviors", ctx.Params, &cfg); err != nil {
		return capir.EntityCapabilities{}, err
	}

	if cfg.DeleteSemantics == "" {
		return capir.EntityCapabilities{}, fmt.Errorf(
			"entity %s: crud-behavorites requires delete_semantics (hard_delete|soft_delete); omitting it leaves delete unresolved at compile time",
			ctx.Entity.Name)
	}
	switch cfg.DeleteSemantics {
	case "hard_delete", "soft_delete":
	default:
		return capir.EntityCapabilities{}, diagnostic.Failf("PAT-001",
			"entity %s: crud-behaviors delete_semantics %q invalid (allowed: hard_delete, soft_delete)",
			ctx.Entity.Name, cfg.DeleteSemantics)
	}

	var systemFields []string
	for _, field := range []string{cfg.SystemFields.CreatedAt, cfg.SystemFields.UpdatedAt,
		cfg.SystemFields.CreatedBy, cfg.SystemFields.UpdatedBy} {
		if field != "" {
			systemFields = append(systemFields, field)
		}
	}
	sort.Strings(systemFields)

	// Optimistic lock requires an existing integer/bigint/varchar version field.
	if cfg.OptimisticLock {
		if cfg.OptimisticLockField == "" {
			return capir.EntityCapabilities{}, diagnostic.Failf("PAT-002",
				"entity %s: crud-behaviors optimistic_lock requires optimistic_lock_field",
				ctx.Entity.Name)
		}
		if cfg.OptimisticLockField == cfg.DeleteSemantics { // no-op tie-break guard
			return capir.EntityCapabilities{}, fmt.Errorf(
				"entity %s: crud-behaviors optimistic_lock_field may not equal delete_semantics",
				ctx.Entity.Name)
		}
		if !hasHostField(ctx.Entity.Fields, cfg.OptimisticLockField) {
			return capir.EntityCapabilities{}, diagnostic.Failf("PAT-003",
				"entity %s: crud-behaviors optimistic_lock_field %q is not a host field",
				ctx.Entity.Name, cfg.OptimisticLockField)
		}
		// NEW: Check version_field type — must be integer|bigint|varchar.
		versionType := ""
		for _, f := range ctx.Entity.Fields {
			if f.Name == cfg.OptimisticLockField {
				versionType = f.Type
			}
		}
		if versionType != "" {
			validVersionTypes := map[string]bool{
				"integer": true, "big_int": true, "bigInteger": true,
				"integer_bigint": true, "bigint": true,
				"varchar": true, "string": true,
				// Go native types that may compile to integer/bigint.
				"int": true, "int64": true, "uint32": true, "unsigned_int_32": true,
			}
			if !validVersionTypes[versionType] {
				return capir.EntityCapabilities{}, diagnostic.Failf("PAT-002",
					"entity %s: crud-behaviors optimistic_lock_field %q type %q is not integer/bigint/varchar",
					ctx.Entity.Name, cfg.OptimisticLockField, versionType)
			}
		}
	}

	caps := capir.EntityCapabilities{
		Entity:              ctx.Entity.Name,
		Patterns:            []string{"crud-behaviors"},
		DeleteSemantics:     cfg.DeleteSemantics,
		OptimisticLock:      cfg.OptimisticLock,
		OptimisticLockField: cfg.OptimisticLockField,
		SystemFields:        systemFields,
	}
	var warn error
	if cfg.DeleteSemantics == "soft_delete" && cfg.SystemFields.DeletedAt == "" &&
		!hasHostField(ctx.Entity.Fields, "deleted_at") && !hasHostField(ctx.Entity.Fields, "_deleted_at") {
		warn = patternWarning("crud-behaviors", ctx.Entity.Name, "PAT-020",
			"soft delete is declared but deleted_at is missing; the compiler will auto-inject a tombstone field")
	}
	return caps, warn
}

// Interactions wires the optimistic-lock gate onto update. Conjoined with any
// other guards so update stays monotonic while the version compare is ANDed.
func (CrudBehaviorsPattern) Interactions(ctx ExpandContext) ([]PatternInteraction, error) {
	var cfg crudBehaviorsConfig
	if err := decodeParams("crud-behaviors", ctx.Params, &cfg); err != nil {
		return nil, err
	}
	if !cfg.OptimisticLock {
		return nil, nil
	}
	return []PatternInteraction{{
		ID:   "optimistic_lock",
		On:   InteractionTarget{Pattern: "crud-behaviors", Capability: "endpoint", Action: "update"},
		Kind: "add_guard",
		Guard: capir.ActionGuard{
			Action:     "update",
			Expression: cfg.OptimisticLockField + " = {latest}",
		},
		Source: &trace.SourceRef{Pattern: "crud-behaviors"},
	}}, nil
}
