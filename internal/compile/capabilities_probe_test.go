package compile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/pattern"
)

// The S3a-5 closing batch: capabilities probes for the fourteen patterns the
// inventory registered as declared-but-unexecuted (reports/S3a-5.md §2), the
// pending split by sub-capability (§4 item 2), and the numbered
// declared-but-unexecuted diagnostic for the parameter-level strong semantics
// (§4 item 3). The fixture (testdata/v2capabilities) declares every pending
// pattern on one host plus a plain control entity; compiling it through the
// v2 pipeline pins three things the inventory demanded:
//
//  1. CapIR-level probes — each declaration's projection reaches the
//     capability IR (notification, audit-log, approval with freeze rules,
//     sequence, snapshot, ledger, assignment, stakeholder, webhook,
//     validatable, attachment storage config, propagation sources validated
//     by the pattern layer).
//  2. The pending list is exactly the expected split: whole patterns pend as
//     pattern:<name>; the validation pattern no longer pends at all — its
//     constraints are carried in the structured predicate form
//     (CONF-REL-04), so the legacy pseudo-CEL pending entry is gone.
//  3. KERN-017 warnings name the three parameter-level strong semantics
//     (approval freeze rules, field-security storage encryption, attachment
//     file limits) — carried, never silently dropped.

const probeSample = "testdata/v2capabilities"

// wantProbePending is the BACKEND pending list, asserted as an exact set.
//
// ⚠️ It is deliberately unaffected by the Presentation-Spec entries
// (`ps:compose` / `ps:emphasis` / `ps:blocks` / `ps:form-order` / `ps:label` /
// `ps:interaction` / `ps:overlay`, added by the presentation.x6 gamma batch).
// Those are registered on `Frontend.Pending` only — internal/lower appends
// them after the split, never through l.pend — so the backend list below is
// unchanged. This is the intended asymmetry, not an oversight: nothing in the
// backend lowering consumes a Presentation Spec, so a `ps:` entry on the
// backend would be a false pending against the half that never carried the
// capability. TestV2IRGolden and TestV2ConformanceSamplesDeclarePending assert
// both halves (frontend must carry them, backend must not).
//
// The exact-set assertion below is what makes that asymmetry load-bearing: a
// future batch that wrongly moves a `ps:` entry onto the backend turns THIS
// test red, which is the intended alarm.
var wantProbePending = []string{
	"dp:l1",
	"dp:l4",
	"field-security:storage",
	"pattern:approval",
	"pattern:assignment",
	"pattern:attachment",
	"pattern:audit-log",
	"pattern:ledger",
	"pattern:notification",
	"pattern:permission-propagation",
	"pattern:sequence",
	"pattern:snapshot",
	"pattern:stakeholder",
	"pattern:webhook",
}

func compileProbe(t *testing.T, inputDir string) *Result {
	t.Helper()
	result, err := Run(Options{
		InputDir:  inputDir,
		OutputDir: filepath.Join(t.TempDir(), "output"),
		Pipeline:  PipelineV2,
	})
	if err != nil {
		t.Fatalf("v2 compile failed: %v", err)
	}
	return result
}

func TestCapabilitiesProbePendingAndDiagnostics(t *testing.T) {
	result := compileProbe(t, probeSample)

	if result.BackendV2 == nil {
		t.Fatal("no backend v2 IR")
	}
	got := result.BackendV2.Pending
	if len(got) != len(wantProbePending) {
		t.Fatalf("pending = %v (len %d), want %v", got, len(got), wantProbePending)
	}
	for i := range wantProbePending {
		if got[i] != wantProbePending[i] {
			t.Fatalf("pending[%d] = %q, want %q (full: %v)", i, got[i], wantProbePending[i], got)
		}
	}

	var kern017 []string
	for _, d := range result.Diagnostics {
		if d.Code == "KERN-017" {
			kern017 = append(kern017, d.Message)
		}
	}
	if len(kern017) != 3 {
		t.Fatalf("expected 3 KERN-017 warnings, got %d: %v", len(kern017), kern017)
	}
	for _, needle := range []string{
		"approval freeze_rules",
		"storage encrypt_at_rest",
		"attachment file configuration",
	} {
		found := false
		for _, m := range kern017 {
			if strings.Contains(m, needle) {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("no KERN-017 warning mentions %q; got %v", needle, kern017)
		}
	}
	for _, d := range result.Diagnostics {
		if d.Severity != diagnostic.SeverityWarning {
			t.Fatalf("probe sample must compile with warnings only, got %s %s", d.Code, d.Message)
		}
	}
}

// TestCapabilitiesProbeCapIRProjection pins each declaration's projection on
// the capability IR — the "carried" half of declared-but-unexecuted. A
// section that vanished here would turn the KERN-017 report into a lie about
// what was declared.
func TestCapabilitiesProbeCapIRProjection(t *testing.T) {
	result := compileProbe(t, probeSample)
	if result.Capability == nil {
		t.Fatal("no capability IR")
	}
	var probe *capir.EntityCapabilities
	for i := range result.Capability.Entities {
		if result.Capability.Entities[i].Entity == "Probe" {
			probe = &result.Capability.Entities[i]
		}
	}
	if probe == nil {
		t.Fatal("probe entity missing from capability IR")
	}
	checks := []struct {
		name string
		ok   bool
	}{
		{"notification", probe.Notification != nil && probe.Notification.Watch},
		{"audit_log", probe.AuditLog != nil},
		{"approval freeze_rules", probe.Approval != nil && len(probe.Approval.FreezeRules["submitted"]) != 0},
		{"sequence", probe.Sequence != nil},
		{"snapshot", probe.Snapshot != nil},
		{"ledger", probe.Ledger != nil},
		{"assignment", probe.Assignment != nil},
		{"stakeholder", probe.Stakeholder != nil},
		{"webhook", len(probe.WebhookEndpoints) > 0},
		{"validatable", probe.Validatable},
		{"attachment storage config", probe.Attachment != nil && probe.Attachment.StorageBackend == "s3" && probe.Attachment.MaxFileSizeBytes == 20971520 && len(probe.Attachment.FileTypes) == 2},
	}
	for _, c := range checks {
		if !c.ok {
			t.Errorf("capability IR section %s: projection missing or wrong", c.name)
		}
	}
	// The validation constraints must be carried in the structured predicate
	// form: Kind=validation, Params["predicate"], and no pseudo-CEL string.
	structured := false
	for _, r := range probe.Constraints {
		if r.Kind == "validation" && r.Params["predicate"] == "field_is_unique" && r.Field == "code" {
			structured = true
			if r.Expression != "" {
				t.Errorf("structured validation rule carries expression %q", r.Expression)
			}
		}
	}
	if !structured {
		t.Error("validation pattern constraints (Kind=validation, predicate=field_is_unique) missing from capability IR")
	}
}

// TestCapabilitiesProbeDeclarationDelta locks the pending list's sensitivity
// to declaration changes (S3a-5 §4 item 4): removing the attachment and
// validation declarations removes exactly their pending entries and the
// attachment KERN-017 warning — nothing else moves.
func TestCapabilitiesProbeDeclarationDelta(t *testing.T) {
	bodyBytes, err := os.ReadFile(filepath.Join(probeSample, "business.ir.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	body := string(bodyBytes)
	// Remove the attachment and validation pattern blocks; block boundaries
	// are the indented "- name:" markers.
	cut := func(s, header string) string {
		start := strings.Index(s, header)
		if start < 0 {
			t.Fatalf("header %q not found", header)
		}
		next := strings.Index(s[start+len(header):], "\n      - name:")
		if next < 0 {
			t.Fatalf("block after %q has no successor marker", header)
		}
		return s[:start] + s[start+len(header)+next:]
	}
	body = cut(body, "      - name: attachment")
	body = cut(body, "      - name: validation")

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "business.ir.yaml"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	result := compileProbe(t, dir)

	want := []string{
		"dp:l1",
		"dp:l4",
		"field-security:storage",
		"pattern:approval",
		"pattern:assignment",
		"pattern:audit-log",
		"pattern:ledger",
		"pattern:notification",
		"pattern:permission-propagation",
		"pattern:sequence",
		"pattern:snapshot",
		"pattern:stakeholder",
		"pattern:webhook",
	}
	got := result.BackendV2.Pending
	if len(got) != len(want) {
		t.Fatalf("pending after removal = %v (len %d), want %v", got, len(got), want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("pending[%d] = %q, want %q", i, got[i], want[i])
		}
	}
	for _, d := range result.Diagnostics {
		if d.Code == "KERN-017" && strings.Contains(d.Message, "attachment") {
			t.Fatalf("attachment KERN-017 survived the declaration removal: %s", d.Message)
		}
	}
	// The two surviving warnings: approval freeze + storage encryption.
	n := 0
	for _, d := range result.Diagnostics {
		if d.Code == "KERN-017" {
			n++
		}
	}
	if n != 2 {
		t.Fatalf("expected 2 KERN-017 warnings after removal, got %d", n)
	}
}

// TestRegistryStillCarriesAllPatterns locks the source capabilities (S3a-5
// §4 item 4): the pattern registry still registers every pattern the
// inventory reviewed — a removal would silently narrow what authors can
// declare, and the pending lists above would stop being reachable.
func TestRegistryStillCarriesAllPatterns(t *testing.T) {
	reg := pattern.DefaultRegistry()
	for _, name := range []string{
		"notification", "audit-log", "approval", "sequence", "snapshot",
		"ledger", "import-export", "reporting", "assignment", "stakeholder",
		"webhook", "validation", "attachment", "permission-propagation",
		"crud", "lookup", "lifecycle", "crud-behaviors", "master-detail",
		"tree", "rbac", "ownership", "field-security", "org-scope",
		"sharing", "multi-company", "document-flow",
	} {
		if !reg.IsKnown(name) {
			t.Errorf("pattern registry no longer carries %q", name)
		}
	}
}
