package bir

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

// fieldVisibilityDoc builds a minimal valid BIR 0.2 document whose Customer
// entity carries one extra field declaration (rawYAML appended into the
// entity's fields list).
func fieldVisibilityDoc(t *testing.T, extraFieldYAML string) string {
	t.Helper()
	return `version: "0.2"
app:
  name: vis_demo
  title: Visibility Demo
entities:
  - name: Customer
    label: Customer
    patterns: [crud]
    fields:
      - name: name
        type: string
        required: true
` + extraFieldYAML
}

// loadInlineDocDiagnostics writes the document to a temp input dir and runs
// the strict loader (KnownFields(true) + ValidateDiagnostics), returning the
// diagnostics it produced.
func loadInlineDocDiagnostics(t *testing.T, body string) []diagnostic.Diagnostic {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "business.ir.yaml"), []byte(body), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	_, diags, err := LoadFromDirWithDiagnostics(dir)
	if err != nil {
		// The loader returns the diagnostic list alongside the error; codes
		// still identify what fired.
		_ = err
	}
	return diags
}

// validateInlineDoc is the code-only view of loadInlineDocDiagnostics.
func validateInlineDoc(t *testing.T, body string) []string {
	t.Helper()
	diags := loadInlineDocDiagnostics(t, body)
	codes := make([]string, 0, len(diags))
	for _, d := range diags {
		codes = append(codes, d.Code)
	}
	return codes
}

func hasCode(codes []string, code string) bool {
	for _, c := range codes {
		if c == code {
			return true
		}
	}
	return false
}

// TestFieldVisibilityNoCodesOnCleanDoc pins the negative side of the two
// field-visibility diagnostics: a document that uses neither flag must not
// trigger KERN-013 / KERN-014 (they fire only on illegal combinations).
func TestFieldVisibilityNoCodesOnCleanDoc(t *testing.T) {
	codes := validateInlineDoc(t, fieldVisibilityDoc(t, ""))
	if hasCode(codes, "KERN-013") || hasCode(codes, "KERN-014") {
		t.Fatalf("clean document must not trigger field-visibility codes, got %v", codes)
	}
}

// TestWriteOnlyAloneIsAccepted: a write_only field that is not sensitive and
// not required is a legal declaration (the two-tier visibility model, S3-0
// decisions §3.3).
func TestWriteOnlyAloneIsAccepted(t *testing.T) {
	codes := validateInlineDoc(t, fieldVisibilityDoc(t, `      - name: token
        type: string
        write_only: true
`))
	if hasCode(codes, "KERN-013") || hasCode(codes, "KERN-014") {
		t.Fatalf("write_only alone must be accepted, got codes %v", codes)
	}
}

// TestSensitiveAloneIsAccepted: a non-required sensitive field is legal.
func TestSensitiveAloneIsAccepted(t *testing.T) {
	codes := validateInlineDoc(t, fieldVisibilityDoc(t, `      - name: recon_code
        type: string
        sensitive: true
`))
	if hasCode(codes, "KERN-013") || hasCode(codes, "KERN-014") {
		t.Fatalf("sensitive alone (not required) must be accepted, got %v", codes)
	}
}

// TestWriteOnlyAndSensitiveMutuallyExclusive pins KERN-013: the two visibility
// tiers cannot both be declared — "both" has no third meaning to fall back to
// (sc-mini BIR-028, remapped per S3-0 decisions §3.3).
func TestWriteOnlyAndSensitiveMutuallyExclusive(t *testing.T) {
	codes := validateInlineDoc(t, fieldVisibilityDoc(t, `      - name: token
        type: string
        write_only: true
        sensitive: true
`))
	if !hasCode(codes, "KERN-013") {
		t.Fatalf("write_only + sensitive must trigger KERN-013, got %v", codes)
	}
}

// TestSensitiveRequiredIsRejected pins KERN-014: the write path never accepts
// a sensitive field, so a required one can never be satisfied (sc-mini
// BIR-030, remapped per S3-0 decisions §3.3).
func TestSensitiveRequiredIsRejected(t *testing.T) {
	codes := validateInlineDoc(t, fieldVisibilityDoc(t, `      - name: recon_code
        type: string
        required: true
        sensitive: true
`))
	if !hasCode(codes, "KERN-014") {
		t.Fatalf("required + sensitive must trigger KERN-014, got %v", codes)
	}
	// The mutual-exclusion code must stay silent: only one tier is declared.
	if hasCode(codes, "KERN-013") {
		t.Fatalf("KERN-013 must not fire when only sensitive is declared, got %v", codes)
	}
}
