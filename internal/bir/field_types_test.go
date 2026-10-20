package bir_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

const fieldTypesDoc = `
version: "0.3"
app: { name: x, title: X }
entities:
  - name: Foo
    label: Foo
    patterns: [crud]
    fields:
%s
`

func TestFieldTypeSystemPositive(t *testing.T) {
	_, diagnostics, err := bir.ParseWithDiagnostics([]byte(strings.Replace(fieldTypesDoc, "%s", `
      - { name: a, type: decimal, scale: 3 }
      - { name: b, type: money, currency: CNY }
      - { name: c, type: quantity, unit: kg, scale: 0 }
      - { name: d, type: address, required: true }
      - { name: e, type: string }
`, 1)))
	if err != nil {
		t.Fatalf("expected valid, got %v: %v", err, diagnostics)
	}
	if diagnostic.HasErrors(diagnostics) {
		t.Fatalf("unexpected errors: %v", diagnostics)
	}
}

func TestFieldTypeSystemVersionGate(t *testing.T) {
	for _, version := range []string{"0.1", "0.2"} {
		doc := strings.Replace(fieldTypesDoc, `"0.3"`, version, 1)
		doc = strings.Replace(doc, "%s", `
      - { name: a, type: money, currency: CNY }
`, 1)
		_, diagnostics, err := bir.ParseWithDiagnostics([]byte(doc))
		if err == nil {
			t.Fatalf("version %s: expected error", version)
		}
		found := false
		for _, d := range diagnostics {
			if d.Code == "PROC-001" && strings.Contains(d.Message, "version 0.3") {
				found = true
			}
		}
		if !found {
			t.Fatalf("version %s: missing PROC-001 version gate: %v", version, diagnostics)
		}
	}
}

// temporalFieldsDoc is fieldTypesDoc with the version filled in, for the
// RFC-0023 temporal types whose gate sits at 0.5.
const temporalFieldsDoc = `
version: "%s"
app: { name: x, title: X }
entities:
  - name: Foo
    label: Foo
    patterns: [crud]
    fields:
%s
`

func TestTemporalFieldTypesPositive(t *testing.T) {
	doc := fmt.Sprintf(temporalFieldsDoc, bir.BIRVersion05, `
      - { name: a, type: date, required: true }
      - { name: b, type: datetime }
      - { name: c, type: string }
`)
	_, diagnostics, err := bir.ParseWithDiagnostics([]byte(doc))
	if err != nil {
		t.Fatalf("expected a 0.5 document declaring date/datetime to validate, got %v: %v", err, diagnostics)
	}
	if diagnostic.HasErrors(diagnostics) {
		t.Fatalf("unexpected errors: %v", diagnostics)
	}
}

// TestTemporalFieldTypeVersionGate is the reachability proof RFC-0023 §6.6
// asks for: date/datetime are non-composite, so they take
// validateFieldTypeParams' early return (which only rejects currency/unit/
// scale) and never reach the composite version gate. Without a gate written
// for them a 0.2/0.3/0.4 document could declare `type: date` ungated. This
// test drives every pre-0.5 version and requires the dedicated PROC-001.
func TestTemporalFieldTypeVersionGate(t *testing.T) {
	for _, version := range []string{"0.1", "0.2", "0.3", "0.4"} {
		for _, typ := range []string{"date", "datetime"} {
			doc := fmt.Sprintf(temporalFieldsDoc, version, fmt.Sprintf(
				"      - { name: a, type: %s }\n", typ))
			_, diagnostics, err := bir.ParseWithDiagnostics([]byte(doc))
			if err == nil {
				t.Fatalf("version %s type %s: expected error", version, typ)
			}
			found := false
			for _, d := range diagnostics {
				if d.Code == "PROC-001" && strings.Contains(d.Message, "version 0.5") {
					found = true
				}
			}
			if !found {
				t.Fatalf("version %s type %s: missing PROC-001 version 0.5 gate: %v", version, typ, diagnostics)
			}
		}
	}
}

// TestTemporalFieldTypeRejectsParams confirms the shared non-composite branch
// still rejects currency/unit/scale on the new types (RFC-0023 §6.6: they take
// no type parameters). `required` must NOT be rejected by that branch (D5).
func TestTemporalFieldTypeRejectsParams(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{"currency on date", `      - { name: a, type: date, currency: CNY }`},
		{"unit on datetime", `      - { name: a, type: datetime, unit: kg }`},
		{"scale on date", `      - { name: a, type: date, scale: 2 }`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc := fmt.Sprintf(temporalFieldsDoc, bir.BIRVersion05, tc.body)
			_, diagnostics, err := bir.ParseWithDiagnostics([]byte(doc))
			if err == nil {
				t.Fatalf("expected error, diagnostics=%v", diagnostics)
			}
			found := false
			for _, d := range diagnostics {
				if d.Code == "KERN-009" {
					found = true
				}
			}
			if !found {
				t.Fatalf("missing KERN-009: %v", diagnostics)
			}
		})
	}
}

// TestBIR05SupersetKeepsExistingTypes guards the additive-MINOR rule
// (spec/08 §2.1): admitting 0.5 must not re-close the pre-0.5 gates. Those
// gates spelled their minimum as an equality enumeration (RFC-0015's
// `!= 0.3 && != 0.4`), so before this batch a 0.5 document was rejected for
// `money` / `quantity` / `address` / `decimal` and for `units` / `currencies`.
func TestBIR05SupersetKeepsExistingTypes(t *testing.T) {
	doc := fmt.Sprintf(`
version: %q
app: { name: x, title: X }
currencies:
  - { code: CNY, scale: 2 }
units:
  mass:
    standard: g
    members:
      - { unit: g, to_base: 1, scale: 0 }
entities:
  - name: Foo
    label: Foo
    patterns: [crud]
    fields:
      - { name: a, type: decimal, scale: 2 }
      - { name: b, type: money, currency: CNY }
      - { name: c, type: quantity, unit: g }
      - { name: d, type: address }
      - { name: e, type: date }
      - { name: f, type: datetime }
`, bir.BIRVersion05)
	_, diagnostics, err := bir.ParseWithDiagnostics([]byte(doc))
	if err != nil {
		t.Fatalf("a 0.5 document must remain a superset of 0.4, got %v: %v", err, diagnostics)
	}
	if diagnostic.HasErrors(diagnostics) {
		t.Fatalf("unexpected errors: %v", diagnostics)
	}
}

func TestFieldTypeSystemInvalidParams(t *testing.T) {
	cases := []struct {
		name string
		body string
		want string
	}{
		{"missing currency", `
      - { name: a, type: money }
`, "KERN-009"},
		{"lowercase currency", `
      - { name: a, type: money, currency: cny }
`, "KERN-009"},
		{"long currency", `
      - { name: a, type: money, currency: CNYXX }
`, "KERN-009"},
		{"missing unit", `
      - { name: a, type: quantity }
`, "KERN-009"},
		{"bad unit", `
      - { name: a, type: quantity, unit: "kg/kg" }
`, "KERN-009"},
		{"scale out of range", `
      - { name: a, type: decimal, scale: 9 }
`, "KERN-009"},
		{"negative scale", `
      - { name: a, type: decimal, scale: -1 }
`, "KERN-009"},
		{"currency on string", `
      - { name: a, type: string, currency: CNY }
`, "KERN-009"},
		{"unit on money", `
      - { name: a, type: money, currency: CNY, unit: kg }
`, "KERN-009"},
		{"scale on address", `
      - { name: a, type: address, scale: 2 }
`, "KERN-009"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc := strings.Replace(fieldTypesDoc, "%s", tc.body, 1)
			_, diagnostics, err := bir.ParseWithDiagnostics([]byte(doc))
			if err == nil {
				t.Fatalf("expected error, diagnostics=%v", diagnostics)
			}
			found := false
			for _, d := range diagnostics {
				if d.Code == tc.want {
					found = true
				}
			}
			if !found {
				t.Fatalf("missing %s: %v", tc.want, diagnostics)
			}
		})
	}
}

func TestFieldTypeSystemComputedRejected(t *testing.T) {
	doc := strings.Replace(fieldTypesDoc, "%s", `
      - { name: a, type: money, currency: CNY }
      - name: b
        type: money
        currency: CNY
        computed: "a * 2"
        editable: false
`, 1)
	_, err := bir.Parse([]byte(doc))
	var de *diagnostic.Error
	if err == nil || !errors.As(err, &de) {
		t.Fatalf("expected EXPR-TYPE-001, got %v", err)
	}
	found := false
	for _, d := range de.Diagnostics {
		if d.Code == "EXPR-TYPE-001" {
			found = true
		}
	}
	if !found {
		t.Fatalf("missing EXPR-TYPE-001: %v", de.Diagnostics)
	}
}

func TestFieldTypeSystemSupersetAllowsLevel2(t *testing.T) {
	// BIR 0.3 is a superset of 0.2: computed/strength keep working.
	doc := strings.Replace(fieldTypesDoc, "%s", `
      - { name: a, type: integer }
      - { name: b, type: integer }
      - name: c
        type: integer
        computed: "a + b"
        editable: false
`, 1)
	_, diagnostics, err := bir.ParseWithDiagnostics([]byte(doc))
	if err != nil {
		t.Fatalf("expected valid, got %v: %v", err, diagnostics)
	}
}

func TestCompositeSatelliteNameCollision(t *testing.T) {
	doc := `
version: "0.3"
app: { name: x, title: X }
entities:
  - name: Foo
    label: Foo
    patterns: [crud]
    fields:
      - { name: total, type: money, currency: CNY }
      - { name: total_currency, type: string }
`
	_, err := bir.Parse([]byte(doc))
	if err == nil {
		t.Fatal("expected satellite collision error")
	}
}

func TestUniqueFieldValidation(t *testing.T) {
	// Unique allowed on the scalar closed set (spec/02-kernel.md §3.1;
	// L2-FTS-008), and the flag must survive decoding.
	for _, field := range []string{
		`{ name: email, type: string, unique: true }`,
		`{ name: seq, type: integer, unique: true }`,
		`{ name: kind, type: enum, values: [a, b], unique: true }`,
	} {
		doc := strings.Replace(fieldTypesDoc, "%s", "\n      - "+field+"\n", 1)
		parsed, diagnostics, err := bir.ParseWithDiagnostics([]byte(doc))
		if err != nil {
			t.Fatalf("expected valid for unique %s, got %v: %v", field, err, diagnostics)
		}
		if !parsed.Entities[0].Fields[0].Unique {
			t.Fatalf("%s: Field.Unique is false after decoding unique: true", field)
		}
	}

	// The budget is per entity, not per document: two entities may each
	// declare one unique field.
	doc := `
version: "0.3"
app: { name: x, title: X }
entities:
  - name: Foo
    label: Foo
    patterns: [crud]
    fields:
      - { name: code, type: string, unique: true }
  - name: Bar
    label: Bar
    patterns: [crud]
    fields:
      - { name: code, type: string, unique: true }
`
	if _, diagnostics, err := bir.ParseWithDiagnostics([]byte(doc)); err != nil {
		t.Fatalf("expected one unique per entity to be legal, got %v: %v", err, diagnostics)
	}

	// Unique forbidden on reference types.
	doc = strings.Replace(fieldTypesDoc, "%s", `
      - { name: owner, type: reference, target: User, unique: true }
`, 1)
	_, diagnostics, err := bir.ParseWithDiagnostics([]byte(doc))
	if err == nil {
		t.Fatalf("expected error for unique on reference, got diagnostics=%v", diagnostics)
	}
	found := false
	for _, d := range diagnostics {
		if d.Code == "KERN-009" && strings.Contains(d.Message, "unique is only valid") {
			found = true
		}
	}
	if !found {
		t.Fatalf("missing unique-on-reference error: %v", diagnostics)
	}

	// Multiple unique fields in one entity rejected.
	doc = strings.Replace(fieldTypesDoc, "%s", `
      - { name: email, type: string, unique: true }
      - { name: phone, type: string, unique: true }
`, 1)
	_, diagnostics, err = bir.ParseWithDiagnostics([]byte(doc))
	if err == nil {
		t.Fatalf("expected error for multiple unique fields, got diagnostics=%v", diagnostics)
	}
	found = false
	for _, d := range diagnostics {
		if d.Code == "KERN-009" && strings.Contains(d.Message, "at most one unique") {
			found = true
		}
	}
	if !found {
		t.Fatalf("missing multiple-unique error: %v", diagnostics)
	}
}
