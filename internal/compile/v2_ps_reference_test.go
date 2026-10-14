package compile_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/compile"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

// birPSUnknownFormField is a minimal BIR (one Customer entity, crud pattern)
// paired with a PS whose form view names a field ("ghost") the entity does not
// declare. Before R51 the v2 path consumed the PS field order without checking
// it against the BIR page, so `ghost` was silently projected as a zero-valued
// field. It must now fail the build with PRES-002.
const birPSUnknownFormField = `version: "0.2"
app:
  name: x6demo
  title: X6 Demo
entities:
  - name: Customer
    label: 客户
    fields:
      - { name: name, type: string, required: true, label: 名称 }
      - { name: tier, type: enum, values: [gold, silver], label: 等级 }
    patterns:
      - crud
`

const psUnknownFormField = `version: "0.1"
app: x6demo
views:
  - id: customer.form.default
    entity: Customer
    kind: form
    mode: edit
    fields: [tier, name, ghost]
`

// TestV2PSUnknownFormFieldFailsClosed is the E1 positive assertion for R51: a
// PS form view naming a field the BIR page does not carry must make the v2
// build fail with a PRES-002 error (same family code + message as v1's
// Project, spec.go:387), not silently emit an empty field. Asserting the
// specific code and message — not merely "did not crash" — is the point.
func TestV2PSUnknownFormFieldFailsClosed(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "business.ir.yaml"), []byte(birPSUnknownFormField), 0o644); err != nil {
		t.Fatalf("write BIR: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "presentation.yaml"), []byte(psUnknownFormField), 0o644); err != nil {
		t.Fatalf("write PS: %v", err)
	}

	res, err := compile.Run(compile.Options{
		InputDir:  dir,
		OutputDir: t.TempDir(),
		Pipeline:  compile.PipelineV2,
	})
	if err == nil {
		t.Fatalf("expected the v2 build to fail on a form view naming an unknown field; got success (diagnostics: %v)", res.Diagnostics)
	}

	var got *diagnostic.Diagnostic
	for i := range res.Diagnostics {
		d := res.Diagnostics[i]
		if d.Code == "PRES-002" && d.Severity == diagnostic.SeverityError &&
			strings.Contains(d.Message, `references unknown field "ghost"`) {
			got = &res.Diagnostics[i]
			break
		}
	}
	if got == nil {
		t.Fatalf("expected a PRES-002 error naming unknown field %q; diagnostics: %v", "ghost", res.Diagnostics)
	}
	if !strings.Contains(got.Message, `form view "customer.form.default"`) {
		t.Fatalf("PRES-002 message must name the offending view; got %q", got.Message)
	}
}
