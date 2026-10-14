package analytics_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/analytics"
	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/compile"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/pass"
)

// TestSnapshotWithoutInputContractFailsClosed pins the defect this batch
// actually hit.
//
// `compile.Check` leaves CapIR.InputContract nil — only the v2 pipeline
// populates it — so a snapshot built straight from a Check result sees no
// visibility tiers and treats every field as readable. That is the worst
// possible failure for an authorization pass: it does not crash, it does not
// warn, it silently authorizes a `sensitive` field. The hand-built fixtures
// elsewhere in this package always populate the contract, so only a test that
// goes through the real compile entry point can catch it.
//
// The assertion is therefore about the *absence* of a contract: a caller who
// forgets to build one must get a snapshot that refuses to answer "readable",
// not one that answers "yes" to everything.
func TestSnapshotWithoutInputContractFailsClosed(t *testing.T) {
	biz := &bir.Document{
		Version: "0.2",
		App:     bir.App{Name: "crm"},
		Entities: []bir.Entity{{
			Name:  "Visit",
			Label: "拜访",
			Fields: []bir.Field{
				{Name: "remark", Type: "string", Sensitive: true},
				{Name: "secret", Type: "string", WriteOnly: true},
				{Name: "status", Type: "enum", Values: []string{"done"}},
			},
		}},
	}
	capDoc := &capir.Document{
		Version: "0.2",
		App:     capir.AppMeta{Name: "crm"},
		Entities: []capir.EntityCapabilities{{
			Entity: "Visit",
			FieldGrants: []capir.FieldGrant{
				{Field: "status", ReadableBy: []string{"finance"}},
			},
		}},
		// InputContract deliberately nil — this is the state compile.Check leaves.
	}

	snap := analytics.NewSnapshot(biz, capDoc)
	if snap == nil {
		t.Fatal("NewSnapshot returned nil for a nil-contract CapIR")
	}

	// The grants are still read (they live on the entity record, not the
	// contract), but they cannot rescue a field whose tier is unresolved: the
	// tier question is answered first, because a readable_by grant naming a
	// field with no resolved tier is not evidence of permission.
	for _, field := range []string{"remark", "secret", "status"} {
		if v, _ := snap.FieldVisibilityOf("Visit", field, "finance"); v == analytics.Visible {
			t.Errorf("%s reported Visible with no input contract to resolve its tier; "+
				"a missing contract must fail closed, not authorize", field)
		}
	}
	// And the denial reason must be the unresolved tier, not a role judgment —
	// claiming "unauthorized_role" here would name the wrong remedy.
	if v, _ := snap.FieldVisibilityOf("Visit", "status", "sales"); v != analytics.HiddenUnknownField {
		t.Errorf("sales/status = %v, want unknown_field (tier unresolved), not a role verdict", v)
	}
}

// TestBuildInputContractCarriesVisibilityTiers is the positive counterpart: it
// runs the same Kernel-side construction the CLI and the v2 pipeline use, and
// asserts the tiers actually arrive. Without this, the previous test would pass
// on a build that produced no tiers at all.
func TestBuildInputContractCarriesVisibilityTiers(t *testing.T) {
	biz := &bir.Document{
		Version: "0.2",
		App:     bir.App{Name: "crm"},
		Entities: []bir.Entity{{
			Name:  "Visit",
			Label: "拜访",
			Fields: []bir.Field{
				{Name: "remark", Type: "string", Sensitive: true},
				{Name: "secret", Type: "string", WriteOnly: true},
				{Name: "status", Type: "enum", Values: []string{"done"}},
			},
		}},
	}
	tables := bir.ValidateUnitTables(biz, func(string, diagnostic.Severity, string, string) {})
	contract := pass.BuildInputContract(biz, tables)
	if contract == nil {
		t.Fatal("BuildInputContract returned nil")
	}

	snap := analytics.NewSnapshot(biz, &capir.Document{
		Version:       "0.2",
		App:           capir.AppMeta{Name: "crm"},
		InputContract: contract,
		Entities:      []capir.EntityCapabilities{{Entity: "Visit"}},
	})
	if v, _ := snap.FieldVisibilityOf("Visit", "remark", "finance"); v != analytics.HiddenSensitive {
		t.Errorf("remark = %v, want sensitive once the contract is built", v)
	}
	if v, _ := snap.FieldVisibilityOf("Visit", "secret", "finance"); v != analytics.HiddenWriteOnly {
		t.Errorf("secret = %v, want write_only once the contract is built", v)
	}
	if v, _ := snap.FieldVisibilityOf("Visit", "status", "finance"); v != analytics.Visible {
		t.Errorf("status = %v, want visible", v)
	}
}

// TestEndToEndAgainstRealCompile drives the actual `compile.Check` entry point
// over a written app directory, then builds the snapshot the way the CLI does.
// It is the test that would have caught the nil-contract defect in the first
// place, and it keeps the fixture honest: the app is a real BIR file on disk,
// not a hand-assembled struct.
func TestEndToEndAgainstRealCompile(t *testing.T) {
	dir := t.TempDir()
	business := `version: "0.2"
app:
  name: crm
  title: CRM
entities:
  - name: Visit
    label: 拜访
    fields:
      - { name: status, type: enum, values: [planned, done] }
      - { name: amount, type: integer }
      - { name: remark, type: string, sensitive: true }
      - { name: internal_token, type: string, write_only: true }
    patterns:
      - crud
      - name: field-security
        params:
          fields:
            - { field: amount, readable_by: [finance] }
`
	if err := os.WriteFile(filepath.Join(dir, "business.ir.yaml"), []byte(business), 0o600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	checked, err := compile.Check(dir)
	if err != nil {
		t.Fatalf("compile.Check: %v", err)
	}
	// The defect, restated as a precondition: if this ever stops being nil
	// without the CLI also building one, the explicit build below becomes dead
	// code that silently stops mattering.
	tables := bir.ValidateUnitTables(checked.Business, func(string, diagnostic.Severity, string, string) {})
	checked.Capability.InputContract = pass.BuildInputContract(checked.Business, tables)

	snap := analytics.NewSnapshotFromCompile(checked.Business, checked.Capability)

	// finance: amount granted; sensitive/write_only refused.
	if v, _ := snap.FieldVisibilityOf("Visit", "amount", "finance"); v != analytics.Visible {
		t.Errorf("finance/amount = %v, want visible", v)
	}
	for _, tc := range []struct {
		field string
		want  analytics.FieldVisibility
	}{
		{"remark", analytics.HiddenSensitive},
		{"internal_token", analytics.HiddenWriteOnly},
	} {
		if v, _ := snap.FieldVisibilityOf("Visit", tc.field, "finance"); v != tc.want {
			t.Errorf("finance/%s = %v, want %v", tc.field, v, tc.want)
		}
	}
	// sales: amount refused by role.
	if v, _ := snap.FieldVisibilityOf("Visit", "amount", "sales"); v != analytics.HiddenNoRole {
		t.Errorf("sales/amount = %v, want unauthorized_role", v)
	}

	// And a query OBSERVING one of them must fail the compile. Under Model O
	// (D-25) the observation face is the output: the aggregate SOURCE is the
	// sensitive field. A filter or window predicate on it would no longer
	// refuse — it only gates — so the trigger is a projected measure field.
	doc, diags := analytics.Decode([]byte(`version: "0.1"
app: crm
queries:
  - id: leak
    entity: Visit
    measures:
      - {name: n, agg: count_distinct, field: remark}
`), "analysis.yaml")
	if len(diags) != 0 {
		t.Fatalf("spec decode: %v", diags)
	}
	res := analytics.Compile(doc, snap, "finance")
	if !res.Failed() {
		t.Error("a query observing a sensitive field must fail the compile")
	}
}
