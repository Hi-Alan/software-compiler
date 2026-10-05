package lower

import (
	"fmt"
	"sort"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/naming"
	"github.com/Alan/SoftwareCompiler/internal/tir2"
)

// This file carries the v2 lowering's field-level and record-level
// authorization classification (S3a-3). The D1/D2 rules are the parent
// project's (internal/projection entities.go / roles.go, delivered by S1):
// D1 answers "is this field restricted", D2 answers "is there a declared role
// that may read it". The lowering cannot import internal/projection — the
// package also carries the PS/view aggregation, whose dependencies (tir,
// presentation) would drag the v1 IR into the v2 lower closure — so the rules
// are mirrored here in their smallest form. TestAuthzMatchesProjection
// (authz_differential_test.go) pins this mirror to the projection originals
// so the two cannot drift while DP is not yet a v2 input; when DP L1–L3 join
// the v2 pipeline (S3c) the classification reads the DP result and this
// mirror retires.

// fieldAuth is one restricted field with the roles that may read it (D1's
// restricted set keeping the role dimension).
type fieldAuth struct {
	Field      string
	ReadableBy []string
}

// authzVerdict is D2's answer for one restricted field, mirroring
// projection.RoleVerdict in the shape the lowering needs.
type authzVerdict struct {
	// Matching is the sorted intersection of ReadableBy and the entity's
	// declared rbac roles; empty unless Reachable.
	Matching []string
	// Reachable reports that at least one declared role may read the field.
	Reachable bool
	// Crop reports that the field must not be projected into any read
	// surface (reachable fields stay and are filtered per subject at
	// runtime).
	Crop bool
}

// knownRoles mirrors projection.KnownRoles: the sorted, deduplicated role
// names an entity's permission policy declares. Empty means "no role table",
// which every consumer reads as "do not judge statically".
func knownRoles(perm *capir.PermissionPolicy) []string {
	if perm == nil || len(perm.Roles) == 0 {
		return nil
	}
	seen := map[string]bool{}
	var out []string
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

// judgeRoleIntersection mirrors projection.JudgeRoleIntersection: with no
// role table the verdict is Unknown — crop (an unfiltered restricted field is
// the security illusion D1 exists to prevent) but never claim reachable; with
// a role table the field is reachable exactly when a declared role may read
// it, and is cropped when none does.
func judgeRoleIntersection(fa fieldAuth, known []string) authzVerdict {
	if len(known) == 0 {
		return authzVerdict{Crop: true}
	}
	declared := make(map[string]bool, len(known))
	for _, role := range known {
		declared[role] = true
	}
	seen := map[string]bool{}
	var matching []string
	for _, role := range fa.ReadableBy {
		if !declared[role] || seen[role] {
			continue
		}
		seen[role] = true
		matching = append(matching, role)
	}
	sort.Strings(matching)
	if len(matching) == 0 {
		return authzVerdict{Crop: true}
	}
	return authzVerdict{Matching: matching, Reachable: true}
}

// classifyFieldGrants splits one entity's CapIR field grants into the
// field-level authorization facts (D1) and the record-level row grants the
// endpoint carries (org-scope / sharing, whose Field is empty — they constrain
// rows, not columns, and must not enter a field set).
//
// D1's three-way classification (mirroring projection.RestrictedFields):
//   - ReadableBy non-empty → restricted: its visibility depends on the
//     reader's role, so D2 decides keep-and-filter vs crop.
//   - WritableBy only → not restricted: a write grant says nothing about who
//     may read; the field dimension carries it (tir2.Field.WritableBy).
//   - Field == "" → a record-level grant, routed to row grants.
func (l *lowering) classifyFieldGrants(ec *capir.EntityCapabilities, in *capir.EntityInput) (auths []fieldAuth, writableOnly map[string][]string, rows []tir2.RowGrant, err error) {
	writableOnly = map[string][]string{}
	for _, g := range ec.FieldGrants {
		if g.Field == "" {
			rg, rerr := l.rowGrant(g, in)
			if rerr != nil {
				return nil, nil, nil, rerr
			}
			if rg != nil {
				rows = append(rows, *rg)
			}
			continue
		}
		// Field-level dimensions ride the storage field regardless of the
		// read verdict: write authorization and the declared mask/export/
		// search/when facets are facts about the column, not the response.
		if len(g.WritableBy) != 0 {
			writableOnly[g.Field] = append([]string(nil), g.WritableBy...)
		}
		if len(g.ReadableBy) == 0 {
			continue
		}
		auths = append(auths, fieldAuth{Field: g.Field, ReadableBy: append([]string(nil), g.ReadableBy...)})
	}
	sort.Slice(auths, func(i, j int) bool { return auths[i].Field < auths[j].Field })
	sort.Slice(rows, func(i, j int) bool { return rows[i].Name < rows[j].Name })
	return auths, writableOnly, rows, nil
}

// verdicts applies D2 to the D1 set, returning per field: reachable grants
// (keep in the shape, filter per subject at runtime) and the crop set (out of
// every read surface and, by the write-rejection rule, out of the write
// contract's field list too).
func verdicts(auths []fieldAuth, perm *capir.PermissionPolicy) (reachable []tir2.FieldAuthorization, cropped map[string]bool) {
	known := knownRoles(perm)
	cropped = map[string]bool{}
	for _, fa := range auths {
		v := judgeRoleIntersection(fa, known)
		if v.Reachable {
			reachable = append(reachable, tir2.FieldAuthorization{
				Field:      fa.Field,
				ReadableBy: append([]string(nil), v.Matching...),
			})
		} else {
			cropped[fa.Field] = true
		}
	}
	return reachable, cropped
}

// orgScopeKinds is the closed set of scope predicates the lowering emits on a
// ScopeGrant (the TIR-side live set of the org-scope pattern's scope
// vocabulary; "self" produces no grant at all — it defers to ownership — and
// is not a member). Registered as "v2.org_scope_kind".
var orgScopeKinds = map[string]bool{
	"own_department":       true,
	"department_and_below": true,
	"specified":            true,
	"all":                  true,
}

// rowGrant converts one record-level CapIR grant into its structural row
// filter (S3a-3). The org-scope pattern emits a small closed vocabulary of
// predicates, so the lowering parses them into ScopeGrants; a predicate
// outside that vocabulary (the long role form's author condition, the sharing
// grant's author condition) cannot compile to more than one runtime, so it is
// not disguised as a closed-set predicate — the grant's structural parts
// still lower, and the free condition is registered as explicit pending.
func (l *lowering) rowGrant(g capir.FieldGrant, in *capir.EntityInput) (*tir2.RowGrant, error) {
	out := &tir2.RowGrant{
		Name:    g.Name,
		Actions: append([]string(nil), g.Actions...),
		Compose: g.Compose,
	}
	switch {
	case g.Name == "org-scope" || strings.HasPrefix(g.Name, "org-scope:"):
		scope, ok := parseOrgScopePredicate(g.Predicate)
		if !ok {
			// Long role form: "user_has_role(r) && (<author condition>)".
			l.pend["org-scope:role-predicate"] = true
			if !strings.Contains(g.Predicate, "user_has_role") {
				return nil, fmt.Errorf("lower: entity %q org-scope grant %q carries an unrecognized predicate %q; the closed-set forms are <via> in current_user.orgs | current_user.managed_orgs | (explicit_list), or true",
					in.Entity, g.Name, g.Predicate)
			}
			// The role gate itself is structural and lowered; only the
			// author condition after the && pends.
			return out, nil
		}
		if scope.kind == "" {
			// A scope that emits no filter (self deferring to ownership)
			// should not have produced a grant at the pattern layer.
			return nil, fmt.Errorf("lower: entity %q org-scope grant %q has an empty scope predicate", in.Entity, g.Name)
		}
		if !orgScopeKinds[scope.kind] {
			return nil, fmt.Errorf("lower: entity %q org-scope grant %q has scope kind %q outside the closed set (own_department|department_and_below|specified|all)",
				in.Entity, g.Name, scope.kind)
		}
		via := scope.via
		if via == "" {
			via = "org"
		}
		f := l.field(in, via)
		if f == nil {
			return nil, fmt.Errorf("lower: entity %q org-scope grant %q names via field %q which is not a field of the entity", in.Entity, g.Name, via)
		}
		out.Scope = &tir2.ScopeGrant{Kind: scope.kind, ViaField: via, Column: columnFor(f)}
		return out, nil
	case strings.HasPrefix(g.Name, "sharing:"):
		share, rest, ok := parseSharingPredicate(g.Predicate)
		if !ok {
			return nil, fmt.Errorf("lower: entity %q sharing grant %q carries an unrecognized predicate %q", in.Entity, g.Name, g.Predicate)
		}
		out.Share = share
		if rest != "" {
			// The author condition on the share row: free-form, pends.
			l.pend["sharing:predicate"] = true
		}
		return out, nil
	default:
		return nil, fmt.Errorf("lower: entity %q carries record-level grant %q from an unrecognized pattern", in.Entity, g.Name)
	}
}

// orgScopePredicate is the parsed form of the org-scope pattern's generated
// predicates.
type orgScopePredicate struct {
	kind string
	via  string
}

// parseOrgScopePredicate recognizes exactly the predicate shapes the
// org-scope pattern emits (internal/pattern/org_scope.go
// generateOrgScopePredicate). Anything else reports not-ok so the caller can
// pend or fail instead of guessing. The recognized shapes:
//
//	<via> in current_user.orgs          → own_department
//	<via> in current_user.managed_orgs  → department_and_below
//	<via> in (explicit_list)            → specified
//	true                                → all
//	""                                  → self (no filter; kind == "")
func parseOrgScopePredicate(p string) (orgScopePredicate, bool) {
	switch strings.TrimSpace(p) {
	case "":
		return orgScopePredicate{}, true
	case "true":
		return orgScopePredicate{kind: "all"}, true
	}
	fields := strings.Fields(strings.TrimSpace(p))
	if len(fields) != 3 || fields[1] != "in" {
		return orgScopePredicate{}, false
	}
	switch fields[2] {
	case "current_user.orgs":
		return orgScopePredicate{kind: "own_department", via: fields[0]}, true
	case "current_user.managed_orgs":
		return orgScopePredicate{kind: "department_and_below", via: fields[0]}, true
	case "(explicit_list)":
		return orgScopePredicate{kind: "specified", via: fields[0]}, true
	}
	return orgScopePredicate{}, false
}

// parseSharingPredicate recognizes the sharing pattern's generated existence
// skeleton: "exists <via> where <id-field> = host.id AND <type-field> IN
// (<types>)" optionally followed by "AND <author condition>". It returns the
// structural grant and the remaining author condition ("" when absent).
func parseSharingPredicate(p string) (*tir2.ShareGrant, string, bool) {
	s := strings.TrimSpace(p)
	rest := ""
	if !strings.HasPrefix(s, "exists ") {
		return nil, "", false
	}
	// Split off the author condition on the last " AND " before parsing the
	// skeleton; the skeleton's IN list may itself contain commas but never
	// " AND ".
	if idx := strings.LastIndex(s, " AND "); idx >= 0 && !strings.Contains(s[idx:], "IN (") {
		rest = strings.TrimSpace(s[idx+len(" AND "):])
		s = strings.TrimSpace(s[:idx])
	}
	// exists <via> where <id> = host.id AND <type> IN (<types>)
	head, types, ok := cutSharingTail(s)
	if !ok {
		// The remaining author condition may have been part of what we just
		// cut; restore and fail cleanly.
		return nil, "", false
	}
	// head: exists <via> where <idcol> = host.id AND <typecol>
	parts := strings.SplitN(head, " where ", 2)
	if len(parts) != 2 {
		return nil, "", false
	}
	if !strings.HasPrefix(parts[0], "exists ") {
		return nil, "", false
	}
	via := strings.TrimSpace(strings.TrimPrefix(parts[0], "exists "))
	where := strings.TrimSpace(parts[1])
	kv := strings.Split(where, " AND ")
	if len(kv) != 2 {
		return nil, "", false
	}
	idField, ok := cutEqHost(kv[0])
	if !ok {
		return nil, "", false
	}
	typeField, ok := cutTypeField(kv[1])
	if !ok {
		return nil, "", false
	}
	return &tir2.ShareGrant{
		ViaTable:     naming.TableName(via),
		RecordColumn: idField,
		TypeColumn:   typeField,
		Types:        types,
	}, rest, true
}

// cutSharingTail splits "… AND <type> IN (<types>)" into the head and the
// parsed type list.
func cutSharingTail(s string) (string, []string, bool) {
	idx := strings.LastIndex(s, " IN (")
	if idx < 0 || !strings.HasSuffix(s, ")") {
		return "", nil, false
	}
	list := s[idx+len(" IN (") : len(s)-1]
	head := strings.TrimSpace(s[:idx])
	var types []string
	for _, t := range strings.Split(list, ",") {
		t = strings.Trim(strings.TrimSpace(t), `"'`)
		if t != "" {
			types = append(types, t)
		}
	}
	return head, types, true
}

// cutEqHost parses "<field> = host.id".
func cutEqHost(s string) (string, bool) {
	parts := strings.Fields(s)
	if len(parts) != 3 || parts[1] != "=" || parts[2] != "host.id" {
		return "", false
	}
	return strings.Trim(parts[0], `"'`), true
}

// cutTypeField parses "<field>" — the field side of the type comparison, with
// the " IN " keyword already cut away by cutSharingTail.
func cutTypeField(s string) (string, bool) {
	parts := strings.Fields(s)
	if len(parts) != 1 {
		return "", false
	}
	return strings.Trim(parts[0], `"'`), true
}
