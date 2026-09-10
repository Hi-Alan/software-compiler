package bir_test

import (
	"errors"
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
	// Unique allowed on scalar types.
	doc := strings.Replace(fieldTypesDoc, "%s", `
      - { name: email, type: string, unique: true }
`, 1)
	_, diagnostics, err := bir.ParseWithDiagnostics([]byte(doc))
	if err != nil {
		t.Fatalf("expected valid for unique string, got %v: %v", err, diagnostics)
	}

	// Unique forbidden on reference types.
	doc = strings.Replace(fieldTypesDoc, "%s", `
      - { name: owner, type: reference, target: User, unique: true }
`, 1)
	_, diagnostics, err = bir.ParseWithDiagnostics([]byte(doc))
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
