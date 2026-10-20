package compile_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/compile"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// The S3a-3 authorization tests: the ownership deny guard (the Guard closed
// set's second family), the policy product's remaining axes
// (RequiredOwner/OwnershipTarget, SoD), the field-level authorization
// classification (reachable fields stay and are filtered at runtime; unknown
// ones are cropped everywhere a read or a write could carry them), the
// org-scope closed-set row grants, the sharing skeleton, and the multi-company
// partition policy. Each case pairs its positive assertion with the mutation
// protocol: the declaration under test is removed and the v2 products must
// change.

// compileV2AuthzFixture compiles one testdata/v2authz fixture with the v2
// pipeline and decodes both .v2 IR artifacts.
func compileV2AuthzFixture(t *testing.T, name string) (*tir.Backend, *tir.Frontend) {
	t.Helper()
	inputDir := filepath.Join("testdata", "v2authz", name)
	outputDir := t.TempDir()
	if _, err := compile.Run(compile.Options{
		InputDir:  inputDir,
		OutputDir: outputDir,
		Pipeline:  compile.PipelineV2,
	}); err != nil {
		t.Fatalf("v2 compile %s: %v", name, err)
	}
	return readV2IR(t, outputDir)
}

// compileV2AuthzMutated is compileV2Mutated pointed at the v2authz fixtures.
func compileV2AuthzMutated(t *testing.T, name string, replacements map[string]string) (*tir.Backend, *tir.Frontend) {
	t.Helper()
	body := readFixtureBody(t, filepath.Join("testdata", "v2authz", name, "business.ir.yaml"))
	mutated := applyReplacements(t, name, body, replacements)
	inputDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(inputDir, "business.ir.yaml"), []byte(mutated), 0o600); err != nil {
		t.Fatalf("write mutated fixture: %v", err)
	}
	outputDir := t.TempDir()
	if _, err := compile.Run(compile.Options{
		InputDir:  inputDir,
		OutputDir: outputDir,
		Pipeline:  compile.PipelineV2,
	}); err != nil {
		t.Fatalf("v2 compile mutated %s: %v", name, err)
	}
	return readV2IR(t, outputDir)
}

// readFixtureBody reads a fixture file's contents.
func readFixtureBody(t *testing.T, path string) string {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture %s: %v", path, err)
	}
	return string(body)
}

// applyReplacements applies the mutation replacements, failing when a source
// text is missing (the mutation must actually change the declaration).
func applyReplacements(t *testing.T, name, body string, replacements map[string]string) string {
	t.Helper()
	mutated := body
	for from, to := range replacements {
		if !strings.Contains(mutated, from) {
			t.Fatalf("mutation source text %q not found in fixture %s", from, name)
		}
		mutated = strings.ReplaceAll(mutated, from, to)
	}
	return mutated
}

// entityOf returns the named entity of the backend IR.
func entityOf(t *testing.T, backend *tir.Backend, name string) *tir.Entity {
	t.Helper()
	for i := range backend.Entities {
		if backend.Entities[i].Name == name {
			return &backend.Entities[i]
		}
	}
	t.Fatalf("entity %s not found in the v2 backend IR", name)
	return nil
}

// pageOf returns the named entity's page of one kind.
func pageOf(t *testing.T, frontend *tir.Frontend, entity, kind string) *tir.Page {
	t.Helper()
	for i := range frontend.Pages {
		if frontend.Pages[i].Entity == entity && frontend.Pages[i].Kind == kind {
			return &frontend.Pages[i]
		}
	}
	t.Fatalf("page %s/%s not found in the v2 frontend IR", entity, kind)
	return nil
}

// TestV2OwnershipDenyGuardAndPolicy locks the ownership lowering: the
// guarded actions require the record to belong to the subject (the Guard
// closed set's second family, ownership_deny), and the policy carries the
// ownership declaration (required_owner / ownership_target, with the
// pattern's decision — here an explicit false and Group). Removing the
// ownership pattern must remove the guard, the decision fields, and surface
// pattern:ownership as explicit pending.
func TestV2OwnershipDenyGuardAndPolicy(t *testing.T) {
	backend, _ := compileV2AuthzFixture(t, "own")
	ep := endpointOf(t, backend, "Doc")

	var deny *tir.Guard
	for i := range ep.Guards {
		if ep.Guards[i].Kind == "ownership_deny" {
			deny = &ep.Guards[i]
		}
	}
	if deny == nil {
		t.Fatalf("endpoint Doc must carry an ownership_deny guard, got %+v", ep.Guards)
	}
	if len(deny.Actions) != 2 || deny.Actions[0] != "update" || deny.Actions[1] != "delete" {
		t.Errorf("ownership_deny actions = %v, want [update delete]", deny.Actions)
	}
	if deny.Field != "owner" {
		t.Errorf("ownership_deny field = %q, want owner", deny.Field)
	}

	if ep.Permissions == nil {
		t.Fatalf("endpoint Doc must carry permissions")
	}
	// The declared ownership decision reaches the IR: the pattern merge
	// carries required_owner / ownership_target into the merged CapIR and
	// permissionPolicy projects them. The values are the author's, not a
	// default — the fixture declares required_owner: false and target: Group,
	// so a merged "User"/true here would mean the decision was replaced by a
	// default rather than carried.
	if ep.Permissions.RequiredOwner == nil {
		t.Fatalf("the declared required_owner decision must reach the IR, got nil")
	}
	if *ep.Permissions.RequiredOwner {
		t.Errorf("required_owner = true, want the declared false")
	}
	if ep.Permissions.OwnershipTarget != "Group" {
		t.Errorf("ownership_target = %q, want the declared Group", ep.Permissions.OwnershipTarget)
	}
	if containsPending(backend.Pending, "ownership:required-owner-decision") {
		t.Fatalf("a delivered ownership decision must not stay pending, got %v", backend.Pending)
	}
	if len(ep.Permissions.Roles) != 2 {
		t.Errorf("roles = %+v, want two role grants", ep.Permissions.Roles)
	}

	// Mutation: remove the ownership pattern; the guard and the pending
	// decision entry disappear with the declaration (the pattern itself is a
	// batch pattern, so its removal needs no pending of its own).
	mutBackend, _ := compileV2AuthzMutated(t, "own", map[string]string{
		"      - name: ownership\n        params:\n          field: owner\n          actions: [update, delete]\n          required_owner: false\n          target: Group\n": "",
	})
	mutEp := endpointOf(t, mutBackend, "Doc")
	for i := range mutEp.Guards {
		if mutEp.Guards[i].Kind == "ownership_deny" {
			t.Fatalf("removing the ownership pattern must remove the ownership_deny guard, got %+v", mutEp.Guards)
		}
	}
	if mutEp.Permissions == nil || mutEp.Permissions.OwnershipField != "" {
		t.Fatalf("removing the ownership pattern must clear the ownership declaration, got %+v", mutEp.Permissions)
	}
	if containsPending(mutBackend.Pending, "ownership:required-owner-decision") {
		t.Fatalf("removing the ownership pattern must clear the decision pending, got %v", mutBackend.Pending)
	}
}

// TestV2SoDPairs locks the rbac conflicts_with projection: the
// separation-of-duties pairs ride the serving endpoint's policy face.
// Removing conflicts_with must remove them.
func TestV2SoDPairs(t *testing.T) {
	backend, _ := compileV2AuthzFixture(t, "own")
	ep := endpointOf(t, backend, "Doc")
	if len(ep.SoD) != 1 || ep.SoD[0].RoleA != "sales" || ep.SoD[0].RoleB != "manager" {
		t.Fatalf("SoD = %+v, want one pair sales/manager", ep.SoD)
	}

	mutBackend, _ := compileV2AuthzMutated(t, "own", map[string]string{
		"          conflicts_with:\n            - { role_a: sales, role_b: manager }\n": "",
	})
	mutEp := endpointOf(t, mutBackend, "Doc")
	if len(mutEp.SoD) != 0 {
		t.Fatalf("removing conflicts_with must clear the SoD pairs, got %+v", mutEp.SoD)
	}
}

// TestV2FieldSecurityReachableAndCrop locks the D1/D2 field classification:
// a restricted field a declared role may read stays in the read shape and the
// pages with its runtime-filter role set (FieldAuthorizations) and write role
// set; a restricted field nobody declared can read (no role table — the
// unknown verdict) is cropped out of the read shape, the pages, the search
// and the write contract, and recorded in AuthTrimmed. A write-only grant is
// not a read restriction. Removing the readable_by declaration must undo the
// classification.
func TestV2FieldSecurityReachableAndCrop(t *testing.T) {
	backend, frontend := compileV2AuthzFixture(t, "own")
	entity := entityOf(t, backend, "Doc")
	rs := entity.ReadShape

	if len(rs.FieldAuthorizations) != 1 || rs.FieldAuthorizations[0].Field != "secret_note" {
		t.Fatalf("field authorizations = %+v, want [secret_note]", rs.FieldAuthorizations)
	}
	if got := rs.FieldAuthorizations[0].ReadableBy; len(got) != 1 || got[0] != "manager" {
		t.Errorf("secret_note readable roles = %v, want [manager]", got)
	}
	if !readKeyNames(t, rs.ListKeys)["secret_note"] {
		t.Fatalf("reachable restricted field secret_note must stay in list_keys")
	}
	if !readKeyNames(t, rs.GetKeys)["secret_note"] {
		t.Fatalf("reachable restricted field secret_note must stay in get_keys")
	}
	if !containsString(rs.AuthTrimmed, "secret_note") {
		t.Errorf("auth trimmed = %v, want secret_note (spec/09 §4.5: reachable runtime-restricted fields are listed too)", rs.AuthTrimmed)
	}

	var field *tir.Field
	for i := range entity.Fields {
		if entity.Fields[i].Name == "secret_note" {
			field = &entity.Fields[i]
		}
	}
	if field == nil || len(field.WritableBy) != 1 || field.WritableBy[0] != "manager" {
		t.Fatalf("secret_note writable_by = %+v, want [manager]", field)
	}

	listPage := pageOf(t, frontend, "Doc", "list")
	if !pageColNames(t, listPage)["secret_note"] {
		t.Fatalf("reachable restricted field must stay a list column")
	}
	formPage := pageOf(t, frontend, "Doc", "form")
	if !pageFieldNames(t, formPage)["secret_note"] {
		t.Fatalf("reachable restricted field must stay a form field")
	}

	// The crop probe: no role table on the host → unknown verdict → cropped.
	cropBackend, cropFrontend := compileV2AuthzFixture(t, "crop")
	cropEntity := entityOf(t, cropBackend, "Doc")
	cropRS := cropEntity.ReadShape
	if len(cropRS.FieldAuthorizations) != 0 {
		t.Fatalf("crop probe must have no runtime authorizations, got %+v", cropRS.FieldAuthorizations)
	}
	if readKeyNames(t, cropRS.ListKeys)["secret_note"] {
		t.Fatalf("unknown restricted field secret_note must be cropped from list_keys")
	}
	if !containsString(cropRS.AuthTrimmed, "secret_note") {
		t.Fatalf("auth trimmed = %v, must record secret_note", cropRS.AuthTrimmed)
	}
	if pageColNames(t, pageOf(t, cropFrontend, "Doc", "list"))["secret_note"] {
		t.Fatalf("unknown restricted field must be cropped from the list columns")
	}
	if pageFieldNames(t, pageOf(t, cropFrontend, "Doc", "form"))["secret_note"] {
		t.Fatalf("unknown restricted field must be cropped from the form fields")
	}
	// The write-rejection rule: a cropped field is refused on write, not
	// silently dropped. v1 states this as WriteRejectedFields
	// (write-path-validation-fix.md §3) and emits `prohibited` on both write
	// paths — so the field IS present in the validation set, carrying that
	// one rule. An earlier version of this assertion required the field to be
	// absent from the set; that encodes "skip the field", which is the defect
	// `prohibited` was introduced to close: the value would pass validation
	// and then vanish at insert while the request reported success. Asserting
	// absence here is what let the v2 side ship without the rule at all.
	for _, path := range []struct {
		name string
		set  []tir.FieldConstraints
	}{{"create", endpointOf(t, cropBackend, "Doc").Validation.Create},
		{"update", endpointOf(t, cropBackend, "Doc").Validation.Update}} {
		var got []tir.Constraint
		for _, fc := range path.set {
			if fc.Field == "secret_note" {
				got = fc.Constraints
			}
		}
		if len(got) == 0 {
			t.Fatalf("%s: cropped field secret_note must be refused, not absent; got no rule set", path.name)
		}
		if len(got) != 1 || got[0].Kind != "prohibited" {
			t.Fatalf("%s: secret_note rules = %+v, want exactly [prohibited]", path.name, got)
		}
	}
	// The write-only grant: not a read restriction, carried on the field.
	var memo *tir.Field
	for i := range cropEntity.Fields {
		if cropEntity.Fields[i].Name == "internal_memo" {
			memo = &cropEntity.Fields[i]
		}
	}
	if memo == nil || len(memo.WritableBy) != 1 || memo.WritableBy[0] != "editor" {
		t.Fatalf("internal_memo writable_by = %+v, want [editor]", memo)
	}
	if !readKeyNames(t, cropRS.ListKeys)["internal_memo"] {
		t.Fatalf("a write-only grant must not restrict the read closure")
	}

	// Mutation: remove the readable_by declaration; the classification and
	// its traces disappear from the products.
	mutBackend, _ := compileV2AuthzMutated(t, "crop", map[string]string{
		"            - field: secret_note\n              readable_by: [manager]\n": "",
	})
	mutEntity := entityOf(t, mutBackend, "Doc")
	if len(mutEntity.ReadShape.FieldAuthorizations) != 0 {
		t.Fatalf("removing readable_by must clear the field authorizations")
	}
	if containsString(mutEntity.ReadShape.AuthTrimmed, "secret_note") {
		t.Fatalf("removing readable_by must un-restrict secret_note, auth trimmed = %v", mutEntity.ReadShape.AuthTrimmed)
	}
	if !readKeyNames(t, mutEntity.ReadShape.ListKeys)["secret_note"] {
		t.Fatalf("removing readable_by must leave the field unrestricted (back in list_keys)")
	}
}

// TestV2OrgScopeRowGrants locks the org-scope lowering: the pattern's
// generated predicate parses into the closed-set ScopeGrant (kind, via field,
// physical column) on the endpoint's row grants, with the monotone_or
// composition. Changing the declared scope must change the kind; removing the
// pattern must remove the row grant.
func TestV2OrgScopeRowGrants(t *testing.T) {
	backend, _ := compileV2AuthzFixture(t, "orgscope")
	ep := endpointOf(t, backend, "Deal")
	if len(ep.RowGrants) != 1 {
		t.Fatalf("endpoint Deal must carry one row grant, got %+v", ep.RowGrants)
	}
	grant := ep.RowGrants[0]
	if grant.Name != "org-scope" || grant.Compose != "monotone_or" {
		t.Fatalf("row grant name/compose = %q/%q, want org-scope/monotone_or", grant.Name, grant.Compose)
	}
	if grant.Scope == nil {
		t.Fatalf("org-scope row grant must carry a scope predicate")
	}
	if grant.Scope.Kind != "department_and_below" {
		t.Errorf("scope kind = %q, want department_and_below", grant.Scope.Kind)
	}
	if grant.Scope.ViaField != "org" || grant.Scope.Column != "org" {
		t.Errorf("scope via/column = %q/%q, want org/org", grant.Scope.ViaField, grant.Scope.Column)
	}

	// The scope declaration is the injection face of the closed set: a
	// different declared kind must project a different kind.
	mutBackend, _ := compileV2AuthzMutated(t, "orgscope", map[string]string{
		"          scope: department_and_below": "          scope: own_department",
	})
	mutGrant := endpointOf(t, mutBackend, "Deal").RowGrants
	if len(mutGrant) != 1 || mutGrant[0].Scope == nil || mutGrant[0].Scope.Kind != "own_department" {
		t.Fatalf("changing the declared scope must change the projected kind, got %+v", mutGrant)
	}

	// Mutation: remove the pattern; the row grant disappears and the pattern
	// pends explicitly.
	noScope, _ := compileV2AuthzMutated(t, "orgscope", map[string]string{
		"      - name: org-scope\n        params:\n          via: org\n          scope: department_and_below\n": "",
	})
	if eps := endpointOf(t, noScope, "Deal"); len(eps.RowGrants) != 0 {
		t.Fatalf("removing org-scope must clear the row grants, got %+v", eps.RowGrants)
	}
}

// TestV2SharingRowGrant locks the sharing lowering: the existence skeleton
// (via table, record/type columns, types) parses into the structured
// ShareGrant, and the author's free predicate — which cannot compile to more
// than one runtime — is explicit pending, never disguised as structural.
func TestV2SharingRowGrant(t *testing.T) {
	backend, _ := compileV2AuthzFixture(t, "orgscope")
	ep := endpointOf(t, backend, "Lead")
	if len(ep.RowGrants) != 1 {
		t.Fatalf("endpoint Lead must carry one row grant, got %+v", ep.RowGrants)
	}
	grant := ep.RowGrants[0]
	if grant.Share == nil {
		t.Fatalf("sharing row grant must carry the share skeleton")
	}
	if grant.Share.ViaTable != "lead_shares" {
		t.Errorf("share via table = %q, want lead_shares", grant.Share.ViaTable)
	}
	if grant.Share.RecordColumn != "record_id" || grant.Share.TypeColumn != "record_type" {
		t.Errorf("share record/type columns = %q/%q, want record_id/record_type",
			grant.Share.RecordColumn, grant.Share.TypeColumn)
	}
	if len(grant.Share.Types) != 1 || grant.Share.Types[0] != "Lead" {
		t.Errorf("share types = %v, want [Lead]", grant.Share.Types)
	}
	if !containsPending(backend.Pending, "sharing:predicate") {
		t.Fatalf("the author's free predicate must be explicit pending, got %v", backend.Pending)
	}

	// Mutation: remove the pattern; the row grant disappears and the pending
	// entry with it.
	mutBackend, _ := compileV2AuthzMutated(t, "orgscope", map[string]string{
		"      - name: sharing\n        params:\n          via: LeadShare\n          predicate: sharee_id = current_user.id\n": "",
	})
	if eps := endpointOf(t, mutBackend, "Lead"); len(eps.RowGrants) != 0 {
		t.Fatalf("removing sharing must clear the row grants, got %+v", eps.RowGrants)
	}
	if containsPending(mutBackend.Pending, "sharing:predicate") {
		t.Fatalf("removing sharing must clear the predicate pending, got %v", mutBackend.Pending)
	}
}

// TestV2MultiCompanyPartition locks the partition lowering: the dimensions
// ride the endpoint's PartitionPolicy with their physical columns and
// create-injection marked, mirroring the v1 partition shape. Declaring an
// unspecified cross_partition value must be explicit pending, never lowered
// as if it were none.
func TestV2MultiCompanyPartition(t *testing.T) {
	backend, _ := compileV2AuthzFixture(t, "mc")
	ep := endpointOf(t, backend, "Deal")
	if ep.Partition == nil {
		t.Fatalf("endpoint Deal must carry the partition policy")
	}
	p := ep.Partition
	if p.SharedDefinition {
		t.Errorf("partitioned host must not be marked shared definition")
	}
	if len(p.PartitionFields) != 1 || p.PartitionFields[0] != "tenant" {
		t.Errorf("partition fields = %v, want [tenant]", p.PartitionFields)
	}
	if len(p.PartitionColumns) != 1 || p.PartitionColumns[0] != "tenant_id" {
		t.Errorf("partition columns = %v, want [tenant_id]", p.PartitionColumns)
	}
	if p.PrimaryPartitionColumn != "tenant_id" {
		t.Errorf("primary partition column = %q, want tenant_id", p.PrimaryPartitionColumn)
	}
	if !p.InjectOnCreate {
		t.Errorf("create injection must be marked")
	}
	if containsPending(backend.Pending, "multi-company:cross_partition") {
		t.Fatalf("the default (none) must not pend, got %v", backend.Pending)
	}

	// Mutation: read_all is declared-but-unspecified; it must surface as
	// explicit pending (the partition carrier itself still lowers — the
	// injection and scoping of the declared dimensions are independent of the
	// cross-partition read axis).
	mutBackend, _ := compileV2AuthzMutated(t, "mc", map[string]string{
		"          dimensions: [tenant]\n": "          dimensions: [tenant]\n          cross_partition: read_all\n",
	})
	if !containsPending(mutBackend.Pending, "multi-company:cross_partition") {
		t.Fatalf("cross_partition: read_all must pend explicitly, got %v", mutBackend.Pending)
	}
}

// readKeyNames maps a read key list by name.
func readKeyNames(t *testing.T, keys []tir.ReadKey) map[string]bool {
	t.Helper()
	out := make(map[string]bool, len(keys))
	for _, k := range keys {
		out[k.Name] = true
	}
	return out
}

// pageColNames maps a list page's columns by name.
func pageColNames(t *testing.T, page *tir.Page) map[string]bool {
	t.Helper()
	out := make(map[string]bool, len(page.Columns))
	for _, c := range page.Columns {
		out[c.Name] = true
	}
	return out
}

// pageFieldNames maps a form page's fields by name.
func pageFieldNames(t *testing.T, page *tir.Page) map[string]bool {
	t.Helper()
	out := make(map[string]bool, len(page.Fields))
	for _, f := range page.Fields {
		out[f.Name] = true
	}
	return out
}

// validationFieldNames maps a validation set by field name.
func validationFieldNames(t *testing.T, set []tir.FieldConstraints) map[string]bool {
	t.Helper()
	out := make(map[string]bool, len(set))
	for _, fc := range set {
		out[fc.Field] = true
	}
	return out
}

// containsPending reports whether the pending list carries the entry.
func containsPending(pending []string, entry string) bool {
	return containsString(pending, entry)
}

// containsString reports whether the list contains the value.
func containsString(list []string, value string) bool {
	for _, v := range list {
		if v == value {
			return true
		}
	}
	return false
}
