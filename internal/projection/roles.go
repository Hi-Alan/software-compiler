package projection

import (
	"fmt"
	"sort"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/trace"
)

// This file owns D2 — the role-intersection judgment, the second half of the
// authorization story. D1 (entities.go) answers "is this field restricted";
// D2 answers "is there anyone in the declared role table who may read it".
//
// The two answers are different questions and conflating them is the defect D3
// recorded: cropping every readable_by field hides the column from the very
// role that is allowed to read it, which is a "hide the column, still return
// full data" illusion pointed the other way. D2 therefore splits the restricted
// set in two:
//
//   - Reachable (some declared role may read it) → keep the field, and let the
//     runtime SRA filter decide per subject. The compile-time warning says the
//     field is now subject to runtime filtering.
//   - Unreachable (no declared role may read it) → crop it, exactly as before.
//     Nobody could have read it anyway, so nothing is lost.
//
// When no rbac role table exists the judgment is Unknown, not Empty. The
// compiler cannot see the runtime's role source, so "I found no such role" is
// not "no such role exists" — reporting PRES-PROJ-001 there would reject
// declarations that are correct at runtime. Unknown still crops (the field is
// restricted, and an unfiltered restricted field is the security illusion D1
// exists to prevent) and never warns.

// RoleVerdict is D2's answer for one restricted field.
type RoleVerdict struct {
	// Matching is the sorted intersection of ReadableBy and the known roles.
	// It is empty whenever Crop is true or Unknown is true.
	Matching []string
	// Reachable reports that at least one known role may read the field. It is
	// only ever true when Unknown is false.
	Reachable bool
	// Crop reports that the field must not be projected into the default
	// resource shape. True for both Unreachable and Unknown: in either case no
	// role is known to be able to read it, so returning it unconditionally
	// would return data to a subject the declaration does not admit.
	Crop bool
	// Unknown reports that no role table was available to judge against.
	Unknown bool
}

// KnownRoles extracts the role names from a CapIR permission policy, sorted and
// deduplicated. It is the single definition of "roles this document declares":
// a nil policy, a policy with no roles, and an empty role slice all yield no
// known roles, which every caller must read as "do not judge statically".
func KnownRoles(perm *capir.PermissionPolicy) []string {
	if perm == nil || len(perm.Roles) == 0 {
		return nil
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(perm.Roles))
	for _, rg := range perm.Roles {
		if rg.Role == "" || seen[rg.Role] {
			continue
		}
		seen[rg.Role] = true
		out = append(out, rg.Role)
	}
	sort.Strings(out)
	return out
}

// RoleTablesByEntity maps each entity that declares an rbac role table to its
// sorted role names. Entities without a role table are absent rather than
// present-and-empty, so a caller cannot mistake "no table" for "a table with
// no roles" — the two demand different behavior (skip the judgment vs. judge
// and find nothing).
func RoleTablesByEntity(entities []capir.EntityCapabilities) map[string][]string {
	out := map[string][]string{}
	for _, ec := range entities {
		roles := KnownRoles(ec.Permissions)
		if len(roles) == 0 {
			continue
		}
		out[ec.Entity] = roles
	}
	return out
}

// JudgeRoleIntersection decides whether a restricted field is reachable, given
// the known role names. The verdict reads nothing but the two role lists, so it
// is identical for every target: a target has no say in who may read a field.
func JudgeRoleIntersection(fa FieldAuthorization, knownRoles []string) RoleVerdict {
	if len(knownRoles) == 0 {
		// No role table: the runtime holds the role vocabulary, so the
		// compiler abstains. Restricted still means restricted.
		return RoleVerdict{Crop: true, Unknown: true}
	}
	declared := make(map[string]bool, len(knownRoles))
	for _, role := range knownRoles {
		declared[role] = true
	}
	var matching []string
	seen := map[string]bool{}
	for _, role := range fa.ReadableBy {
		if !declared[role] || seen[role] {
			continue
		}
		seen[role] = true
		matching = append(matching, role)
	}
	sort.Strings(matching)
	if len(matching) == 0 {
		return RoleVerdict{Crop: true}
	}
	return RoleVerdict{Matching: matching, Reachable: true}
}

// RuntimeFilteringDiagnostics reports every field that D2 keeps in the resource
// shape subject to runtime filtering, as PRES-PROJ-008 warnings. It is the
// compile-time half of a two-part contract: the other half is the runtime SRA
// filter, and a warning whose runtime half is missing is a field returned to
// everyone.
//
// Warnings are emitted per entity, not per view: the fact that a field is
// runtime-filtered is a property of the entity's authorization, and a field
// consumed by three views is still one filtered field. Emitting per view would
// make the diagnostic count depend on how many pages happen to show the field.
//
// Output is sorted by location so the diagnostic sequence is byte-stable.
func RuntimeFilteringDiagnostics(grants Grants, knownRoles map[string][]string) []diagnostic.Diagnostic {
	entities := make([]string, 0, len(grants))
	for entity := range grants {
		entities = append(entities, entity)
	}
	sort.Strings(entities)

	var diags []diagnostic.Diagnostic
	for _, entity := range entities {
		fields := grants[entity]
		// A missing or empty role table makes every verdict Unknown, hence
		// never Reachable, so the loop below abstains per field. There is no
		// entity-level check to write here: a guard that only re-tested the
		// same condition would be a second place to keep in sync.
		known := knownRoles[entity]
		names := make([]string, 0, len(fields))
		for field := range fields {
			names = append(names, field)
		}
		sort.Strings(names)
		for _, field := range names {
			fa := fields[field]
			fa.Field = field
			verdict := JudgeRoleIntersection(fa, known)
			if !verdict.Reachable {
				continue
			}
			diags = append(diags, diagnostic.Diagnostic{
				Code:     "PRES-PROJ-008",
				Severity: diagnostic.SeverityWarning,
				Message: fmt.Sprintf(
					"field %q on entity %q is readable by %v; it is kept in the resource shape and filtered per subject at runtime",
					field, entity, verdict.Matching),
				Location: entity + "." + field,
				Source:   &trace.SourceRef{Document: "business.ir.yaml", Element: "Entity." + entity + ".Field." + field},
			})
		}
	}
	return diags
}

// CroppedFields returns, per entity, the restricted fields that must not be
// projected into the default resource shape. It is D2 applied to D1's output:
// a field lands here when it is restricted and no declared role may read it.
//
// Lower consumes this instead of the raw restricted set, which is what makes
// "compile-time crop only what no role can read" the actual behavior rather
// than an intention. It reads the role tables rather than re-deriving
// authorization, so there is still one place where the judgment lives.
func CroppedFields(grants Grants, knownRoles map[string][]string) map[string]map[string]bool {
	out := map[string]map[string]bool{}
	for entity, fields := range grants {
		known := knownRoles[entity]
		var cropped map[string]bool
		for field, fa := range fields {
			if !JudgeRoleIntersection(fa, known).Crop {
				continue
			}
			if cropped == nil {
				cropped = map[string]bool{}
			}
			cropped[field] = true
		}
		if len(cropped) == 0 {
			continue
		}
		out[entity] = cropped
	}
	return out
}

// RuntimeFilteredFields returns, per entity, the restricted fields that are
// kept in the resource shape and filtered per subject at runtime, with the
// roles that may read them. This is the metadata Lower hands to the target so
// the generated Resource can filter: without it the field would be returned to
// every subject, which is the failure the warning exists to prevent.
//
// Only reachable fields appear. A cropped field is in no response at all, so
// there is nothing for a runtime filter to decide about it.
func RuntimeFilteredFields(grants Grants, knownRoles map[string][]string) map[string]map[string][]string {
	out := map[string]map[string][]string{}
	for entity, fields := range grants {
		known := knownRoles[entity]
		for field, fa := range fields {
			verdict := JudgeRoleIntersection(fa, known)
			if !verdict.Reachable {
				continue
			}
			if out[entity] == nil {
				out[entity] = map[string][]string{}
			}
			out[entity][field] = verdict.Matching
		}
		if len(out[entity]) == 0 {
			delete(out, entity)
		}
	}
	return out
}
