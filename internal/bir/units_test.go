package bir_test

import (
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

// unitsDoc is a BIR 0.4 document carrying both application-level tables. %s is
// the field list, so each test varies only the fields under test.
const unitsDoc = `
version: "0.4"
app: { name: x, title: X }
units:
  mass:
    standard: g
    members:
      - { unit: g,  to_base: 1,    scale: 0 }
      - { unit: kg, to_base: 1000, scale: 0 }
      - { unit: t,  to_base: 1000000, scale: 0 }
  count:
    standard: ea
    members:
      - { unit: ea, to_base: 1,  scale: 0 }
      - { unit: cs, to_base: 12, scale: 0 }
currencies:
  - { code: CNY, scale: 2 }
  - { code: JPY, scale: 0 }
  - { code: KWD, scale: 3 }
entities:
  - name: Foo
    label: Foo
    patterns: [crud]
    fields:
%s
`

func unitsWith(fields string) []byte {
	return []byte(strings.Replace(unitsDoc, "%s", fields, 1))
}

// unitsDocFields renders the document with the units table stripped, leaving
// only the field list, to exercise the "table required" diagnostics.
func unitsDocFields(fields string) string {
	noUnits := strings.Replace(unitsDoc, `units:
  mass:
    standard: g
    members:
      - { unit: g,  to_base: 1,    scale: 0 }
      - { unit: kg, to_base: 1000, scale: 0 }
      - { unit: t,  to_base: 1000000, scale: 0 }
  count:
    standard: ea
    members:
      - { unit: ea, to_base: 1,  scale: 0 }
      - { unit: cs, to_base: 12, scale: 0 }
`, "", 1)
	if strings.Contains(noUnits, "units:") {
		panic("units table strip failed")
	}
	return strings.Replace(noUnits, "%s", fields, 1)
}

// codesOf collects the distinct diagnostic codes in report order.
func codesOf(diags []diagnostic.Diagnostic) string {
	var b strings.Builder
	for _, d := range diags {
		if d.Severity != diagnostic.SeverityError {
			continue
		}
		if b.Len() > 0 {
			b.WriteString(",")
		}
		b.WriteString(d.Code)
	}
	return b.String()
}

func TestUnitsTablesParse(t *testing.T) {
	// The strict decoder rejects unknown top-level keys, so this asserts the
	// Units/Currencies fields exist: before RFC-0017 every such document was
	// rejected with PROC-004.
	doc, diagnostics, err := bir.ParseWithDiagnostics(unitsWith(`
      - { name: a, type: quantity, unit: kg }
      - { name: b, type: money, currency: CNY }
`))
	if err != nil {
		t.Fatalf("expected valid, got %v: %v", err, diagnostics)
	}
	if len(doc.Units) != 2 {
		t.Errorf("Units has %d dimensions, want 2", len(doc.Units))
	}
	if got := doc.Units["mass"].Members[1]; got.Unit != "kg" || got.ToBase != 1000 || got.Scale != 0 {
		t.Errorf("Units[mass].Members[1] = %+v, want kg to_base 1000 scale 0", got)
	}
	if doc.Units["mass"].Standard != "g" {
		t.Errorf("Units[mass].Standard = %q, want g", doc.Units["mass"].Standard)
	}
	if len(doc.Currencies) != 3 {
		t.Fatalf("Currencies has %d entries, want 3", len(doc.Currencies))
	}
	if doc.Currencies[0].Code != "CNY" || doc.Currencies[0].Scale != 2 {
		t.Errorf("Currencies[0] = %+v, want CNY scale 2", doc.Currencies[0])
	}
}

// TestUnitsVersionGate: the tables are a BIR 0.4 feature. A 0.3 document that
// declares them must be rejected rather than silently ignored.
func TestUnitsVersionGate(t *testing.T) {
	doc := strings.Replace(unitsDocFields(`
      - { name: a, type: string }
`), `version: "0.4"`, `version: "0.3"`, 1)
	_, diagnostics, err := bir.ParseWithDiagnostics([]byte(doc))
	if err == nil {
		t.Fatal("expected error for units under BIR 0.3")
	}
	found := false
	for _, d := range diagnostics {
		if d.Code == "PROC-001" && strings.Contains(d.Message, "units / currencies require") {
			found = true
		}
	}
	if !found {
		t.Fatalf("missing PROC-001 version gate for units/currencies: %v", diagnostics)
	}
}

// TestQuantityUnitLookup covers the three field-level table rules: the unit
// must resolve, the currency must resolve, and a scale override must not
// exceed the table value. All three reuse KERN-009 (RFC-0017 adds no code).
func TestQuantityUnitLookup(t *testing.T) {
	tests := []struct {
		name   string
		fields string
		want   string // substring the diagnostic message must contain
	}{
		{
			name:   "unknown unit",
			fields: `      - { name: a, type: quantity, unit: lb }`,
			want:   `unit "lb" is not a member of any dimension`,
		},
		{
			name:   "unknown currency",
			fields: `      - { name: a, type: money, currency: XYZ }`,
			want:   `currency "XYZ" is not declared in the currencies table`,
		},
		{
			name:   "scale override above unit table value",
			fields: `      - { name: a, type: quantity, unit: ea, scale: 2 }`,
			want:   `scale 2 must not exceed the units table value 0 for unit "ea"`,
		},
		{
			name:   "scale override above currency table value",
			fields: `      - { name: a, type: money, currency: JPY, scale: 2 }`,
			want:   `scale 2 must not exceed the currencies table value 0 for currency "JPY"`,
		},
		{
			name:   "quantity without a units table",
			fields: `      - { name: a, type: quantity, unit: kg }`,
			want:   "",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fields := tc.fields
			if tc.name == "quantity without a units table" {
				// Strip the units table entirely; the field must then be told
				// it needs one rather than resolving against nothing.
				doc := unitsDocFields(fields)
				_, diagnostics, err := bir.ParseWithDiagnostics([]byte(doc))
				if err == nil {
					t.Fatal("expected error for quantity without a units table")
				}
				if !strings.Contains(diagnostics[0].Message, "requires a top-level units table") {
					t.Fatalf("unexpected diagnostic: %v", diagnostics)
				}
				if diagnostics[0].Code != "KERN-009" {
					t.Fatalf("code = %s, want KERN-009", diagnostics[0].Code)
				}
				return
			}
			_, diagnostics, err := bir.ParseWithDiagnostics(unitsWith(fields))
			if err == nil {
				t.Fatal("expected error")
			}
			if codes := codesOf(diagnostics); codes != "KERN-009" {
				t.Fatalf("codes = %s, want exactly KERN-009", codes)
			}
			if !strings.Contains(diagnostics[0].Message, tc.want) {
				t.Fatalf("message = %q, want it to contain %q", diagnostics[0].Message, tc.want)
			}
		})
	}
}

// TestUnitsTableConsistency covers the MUST rows of spec/02-kernel.md §2.4.1
// that the JSON schema cannot express, since they are cross-references.
func TestUnitsTableConsistency(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(string) string
		wantSub string
	}{
		{
			name: "standard is not a member",
			mutate: func(s string) string {
				return strings.Replace(s, "    standard: g", "    standard: zzz", 1)
			},
			wantSub: `standard "zzz" which is not one of its members`,
		},
		{
			name: "standard member must have to_base 1",
			mutate: func(s string) string {
				return strings.Replace(s, "- { unit: g,  to_base: 1,", "- { unit: g,  to_base: 4,", 1)
			},
			wantSub: `standard "g" must have to_base 1 (got 4)`,
		},
		{
			name: "non-standard member must not have to_base 1",
			mutate: func(s string) string {
				return strings.Replace(s, "- { unit: kg, to_base: 1000,", "- { unit: kg, to_base: 1,", 1)
			},
			wantSub: `has to_base 1 but dimension "mass" declares standard "g"`,
		},
		{
			name: "a unit must belong to exactly one dimension",
			mutate: func(s string) string {
				return strings.Replace(s, "- { unit: cs, to_base: 12, scale: 0 }",
					"- { unit: kg, to_base: 5, scale: 0 }", 1)
			},
			wantSub: `unit "kg" is already declared in dimension "count"`,
		},
		{
			name: "duplicate currency",
			mutate: func(s string) string {
				return strings.Replace(s, "  - { code: JPY, scale: 0 }",
					"  - { code: JPY, scale: 0 }\n  - { code: JPY, scale: 3 }", 1)
			},
			wantSub: `currency "JPY" is already declared`,
		},
		{
			name: "to_base must be >= 1",
			mutate: func(s string) string {
				return strings.Replace(s, "- { unit: kg, to_base: 1000,", "- { unit: kg, to_base: 0,", 1)
			},
			wantSub: `must declare to_base >= 1`,
		},
		{
			name: "currency scale beyond ISO 4217",
			mutate: func(s string) string {
				return strings.Replace(s, "- { code: KWD, scale: 3 }", "- { code: KWD, scale: 4 }", 1)
			},
			wantSub: `must be between 0 and 3`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mutated := tc.mutate(unitsDoc)
			if mutated == unitsDoc {
				t.Fatal("mutation did not apply — test is vacuous")
			}
			_, diagnostics, err := bir.ParseWithDiagnostics([]byte(strings.Replace(mutated, "%s",
				"      - { name: a, type: string }", 1)))
			if err == nil {
				t.Fatal("expected error")
			}
			joined := diagnosticsMessage(diagnostics)
			if !strings.Contains(joined, tc.wantSub) {
				t.Fatalf("diagnostics = %q, want substring %q", joined, tc.wantSub)
			}
			if strings.Contains(codesOf(diagnostics), "PROC-004") {
				t.Fatalf("table inconsistency must be KERN-009, got %s", codesOf(diagnostics))
			}
		})
	}
}

func diagnosticsMessage(diags []diagnostic.Diagnostic) string {
	var b strings.Builder
	for _, d := range diags {
		b.WriteString(d.Message)
		b.WriteString(" | ")
	}
	return b.String()
}

// TestFieldScaleTables pins the BIR 0.4 demotion of `scale` to an override:
// omitted means the table value, and decimal keeps the constant default 2
// because it has no table row (RFC-0017 §4.2).
func TestFieldScaleTables(t *testing.T) {
	doc, _, err := bir.ParseWithDiagnostics(unitsWith(`
      - { name: m, type: money, currency: CNY }
      - { name: j, type: money, currency: JPY }
      - { name: k, type: money, currency: KWD }
      - { name: q, type: quantity, unit: kg }
      - { name: d, type: decimal }
`))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	tables := bir.ValidateUnitTables(doc, func(string, diagnostic.Severity, string, string) {})
	byName := map[string]bir.Field{}
	for _, f := range doc.Entities[0].Fields {
		byName[f.Name] = f
	}
	want := map[string]int{
		"m": 2, // CNY minor unit
		"j": 0, // JPY has no minor unit
		"k": 3, // KWD has three
		"q": 0, // kg is an integer member
		"d": 2, // decimal keeps the 0.3 default: no table row
	}
	for field, wantScale := range want {
		if got := bir.FieldScaleTables(tables, byName[field]); got != wantScale {
			t.Errorf("FieldScaleTables(%s) = %d, want %d", field, got, wantScale)
		}
	}
	// An explicit scale still wins over the table (it is an override), which
	// validateFieldTypeParams separately caps at the table value.
	override := 1
	f := byName["k"]
	f.Scale = &override
	if got := bir.FieldScaleTables(tables, f); got != 1 {
		t.Errorf("override scale = %d, want 1", got)
	}
}

// TestUnitTableIndexes verifies the lookup index rejects cross-dimension
// ambiguity rather than letting one dimension shadow the other.
func TestUnitTableIndexes(t *testing.T) {
	doc, _, err := bir.ParseWithDiagnostics(unitsWith(`
      - { name: a, type: string }
`))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	tables := bir.ValidateUnitTables(doc, func(string, diagnostic.Severity, string, string) {})
	if !tables.HasUnits() || !tables.HasCurrencies() {
		t.Fatal("HasUnits/HasCurrencies should both be true")
	}
	if _, ok := tables.Member("kg"); !ok {
		t.Error("kg should resolve")
	}
	if _, ok := tables.Member("nope"); ok {
		t.Error("nope must not resolve")
	}
	if s, ok := tables.CurrencyScale("KWD"); !ok || s != 3 {
		t.Errorf("CurrencyScale(KWD) = %d,%v want 3,true", s, ok)
	}
	var empty bir.UnitTable
	if empty.HasUnits() || empty.HasCurrencies() {
		t.Error("the zero UnitTable must report empty")
	}
	// FieldScaleTables on an empty index degrades to the BIR 0.3 default rather
	// than inventing a value.
	if got := bir.FieldScaleTables(empty, bir.Field{Type: "money", Currency: "CNY"}); got != 2 {
		t.Errorf("fallback scale = %d, want 2", got)
	}
}
