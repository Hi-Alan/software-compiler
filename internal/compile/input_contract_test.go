package compile_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/compile"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/pass"
	"gopkg.in/yaml.v3"
)

// TestInputContractGolden locks the S3a CapIR input contract (S3-0 report
// §7.1.2, built by BuildInputContract) for every shipped example, in both
// target pairings' absence — the contract is target-independent, so one
// snapshot per example suffices.
//
// The snapshots are NEW goldens introduced by S3a-0; they do not replace any
// v1 golden and nothing in the v1 pipeline reads them. The v1 emitted
// capability.ir.yaml stays byte-identical because v1 leaves
// Document.InputContract nil.
//
// Each snapshot records, per entity: the resolved ListColumns / FormFields
// defaults, the full field table (with normalized scale / currency / unit /
// address subfields / reference facts, the write_only / sensitive tiers, and
// the field-level provenance Source), and the full declared relation table.
//
// Set S3A0_REGEN_CONTRACT=1 to regenerate after an attributed contract change
// (never blind-refresh: diff and attribute every line first).
func TestInputContractGolden(t *testing.T) {
	regen := os.Getenv("S3A0_REGEN_CONTRACT") == "1"
	examples := []string{"crm", "led-erp", "led-erp-full", "lookup-demo", "procurement", "quote-to-cash"}
	for _, name := range examples {
		name := name
		t.Run(name, func(t *testing.T) {
			inputDir := filepath.Join("..", "..", "examples", name)
			check, err := compile.Check(inputDir)
			if err != nil {
				t.Fatalf("check %s: %v", name, err)
			}
			tables := bir.ValidateUnitTables(check.Business, func(string, diagnostic.Severity, string, string) {})
			contract := pass.BuildInputContract(check.Business, tables)

			// Determinism: rebuild and require deep equality.
			tables2 := bir.ValidateUnitTables(check.Business, func(string, diagnostic.Severity, string, string) {})
			contract2 := pass.BuildInputContract(check.Business, tables2)
			if !contractsEqual(contract, contract2) {
				t.Fatal("BuildInputContract is not deterministic for identical input")
			}

			body, err := yaml.Marshal(contract)
			if err != nil {
				t.Fatalf("marshal contract: %v", err)
			}
			goldenPath := filepath.Join("testdata", "inputcontract", name+".yaml")
			if regen {
				if err := os.MkdirAll(filepath.Dir(goldenPath), 0o755); err != nil {
					t.Fatalf("mkdir: %v", err)
				}
				if err := os.WriteFile(goldenPath, body, 0o644); err != nil {
					t.Fatalf("write golden: %v", err)
				}
				return
			}
			want, err := os.ReadFile(goldenPath)
			if err != nil {
				t.Fatalf("read golden (run with S3A0_REGEN_CONTRACT=1 to create): %v", err)
			}
			if string(want) != string(body) {
				t.Fatalf("input contract golden drifted for %s\n--- want ---\n%s\n--- got ---\n%s", name, want, body)
			}
		})
	}
}

// contractsEqual compares two contracts by YAML round-trip equality, which is
// the property consumers actually depend on (serialized restore).
func contractsEqual(a, b *capir.InputContract) bool {
	ay, err := yaml.Marshal(a)
	if err != nil {
		return false
	}
	by, err := yaml.Marshal(b)
	if err != nil {
		return false
	}
	return strings.ReplaceAll(string(ay), "\r", "") == strings.ReplaceAll(string(by), "\r", "")
}

// TestInputContractAttachesToDocument pins the emission contract: a nil
// InputContract marshals to a document without the key (v1 goldens unchanged),
// and an attached one marshals under `input_contract:`.
func TestInputContractAttachesToDocument(t *testing.T) {
	v1, err := yaml.Marshal(&capir.Document{Version: "1", App: capir.AppMeta{Name: "a", Title: "t"}})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(v1), "input_contract") {
		t.Fatalf("nil InputContract must not appear in serialization:\n%s", v1)
	}
	doc := &capir.Document{Version: "1", App: capir.AppMeta{Name: "a", Title: "t"}, InputContract: &capir.InputContract{}}
	v2, err := yaml.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(v2), "input_contract") {
		t.Fatalf("attached InputContract must serialize under input_contract:\n%s", v2)
	}
}
