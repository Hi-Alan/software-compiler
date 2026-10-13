package bir

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

// BIR 0.3 field type system (RFC-0015, spec 0.3.0): decimal / money /
// quantity / address. These are Kernel additions and are version-gated:
// they require Business IR version "0.3".
//
// BIR 0.4 (RFC-0017) adds the application-level unit / currency tables and
// demotes money/quantity `scale` to an override of the table value.
//
// BIR 0.5 (RFC-0023) adds the temporal types date / datetime. They are the
// first non-composite Kernel types: they take no parameters, so they take the
// non-composite early return below rather than the parameter switch, and their
// version gate is written separately (see validateFieldTypeParams).

// BIRVersion03 is the Business IR version that admits the field type system.
const BIRVersion03 = "0.3"

// BIRVersion04 is the Business IR version that admits the `units` /
// `currencies` tables (RFC-0017) and the table-driven `scale` default.
const BIRVersion04 = "0.4"

// BIRVersion05 is the Business IR version that admits the `date` /
// `datetime` temporal types (RFC-0023). It is an additive MINOR: every 0.4
// declaration stays legal.
const BIRVersion05 = "0.5"

// temporalFieldTypes are the BIR 0.5 field types introduced by RFC-0023.
// They take no type parameters and are version-gated to BIRVersion05.
var temporalFieldTypes = map[string]bool{
	"date":     true,
	"datetime": true,
}

// versionAtLeast reports whether Business IR version v is greater than or
// equal to min. Both are dotted "major.minor" strings from supportedVersions.
//
// The comparison is numeric rather than an equality enumeration, deliberately:
// RFC-0015's gates spelled "at least 0.3" as `!= 0.3 && != 0.4`, so admitting
// BIR 0.5 silently re-closed them against a 0.5 document. A minimum expressed
// as an order cannot be re-closed by adding the next MINOR.
func versionAtLeast(v, min string) bool {
	return versionRank(v) >= versionRank(min)
}

// versionRank orders dotted "major.minor" versions. A malformed string ranks
// below every real version (it is already rejected as PROC-001 by Validate, so
// a gate must not additionally accept it).
func versionRank(v string) int {
	major, minor, ok := strings.Cut(v, ".")
	if !ok {
		return -1
	}
	maj, err1 := strconv.Atoi(major)
	min, err2 := strconv.Atoi(minor)
	if err1 != nil || err2 != nil {
		return -1
	}
	return maj*1000 + min
}

// compositeFieldTypes are the BIR 0.3 field types introduced by RFC-0015.
var compositeFieldTypes = map[string]bool{
	"decimal":  true,
	"money":    true,
	"quantity": true,
	"address":  true,
}

var (
	currencyPattern = regexp.MustCompile(`^[A-Z]{3}$`)
	unitPattern     = regexp.MustCompile(`^[A-Za-z0-9]{1,16}$`)
)

// defaultScale is the fractional-digit default for decimal/money/quantity.
const defaultScale = 2

// maxScale bounds the decimal precision a business author may request.
const maxScale = 8

// maxCurrencyScale bounds a currency table's minor-unit scale. ISO 4217 has no
// currency with more than three minor digits (KWD/BHD/JOD).
const maxCurrencyScale = 3

// AddressSubFields is the normative standard address decomposition
// (RFC-0015): a business address is six fixed string subfields.
var AddressSubFields = []string{"line1", "line2", "city", "region", "country", "postal_code"}

// FieldScale returns the effective scale of a decimal/money/quantity field,
// applying the default of 2 when the author omits it.
//
// This is the BIR 0.3 rule and stays the fallback for `decimal` in every
// version. For money/quantity under BIR 0.4 use FieldScaleTables, whose default
// comes from the unit / currency table instead of the constant 2.
func FieldScale(f Field) int {
	if f.Scale == nil {
		return defaultScale
	}
	return *f.Scale
}

// FieldScaleTables returns the effective scale of a field under the BIR 0.4
// table rules: `scale` is an override, and when it is omitted the value comes
// from the currency table (money) or the unit member's declaration (quantity).
//
// decimal has no table entry, so it keeps FieldScale's field-level-only
// precision. When no table applies (BIR 0.3, or a reference already reported
// as KERN-009) this degrades to FieldScale rather than inventing a value.
func FieldScaleTables(tables UnitTable, f Field) int {
	if f.Scale != nil {
		return *f.Scale
	}
	if s, ok := effectiveTableScale(tables, f); ok {
		return s
	}
	return defaultScale
}

// UnitTable is the validated lookup index over Document.Units, built once per
// compile by ValidateUnitTables. It exists because the schema cannot express
// cross-references: `standard` must name a member, a unit must live in exactly
// one dimension, and `to_base == 1` must identify the standard. Those are
// semantic rules, so the compiler checks them and field validation reads the
// result instead of re-walking the raw tables per field.
type UnitTable struct {
	// dimensions maps a unit code to its dimension name.
	dimensions map[string]string
	// members maps a unit code to its declaration.
	members map[string]UnitMember
	// scales maps a currency code to its minor-unit scale.
	scales map[string]int
}

// HasUnits reports whether any dimension was declared.
func (t UnitTable) HasUnits() bool { return len(t.members) > 0 }

// HasCurrencies reports whether any currency was declared.
func (t UnitTable) HasCurrencies() bool { return len(t.scales) > 0 }

// Member returns the declaration for a unit code.
func (t UnitTable) Member(unit string) (UnitMember, bool) {
	m, ok := t.members[unit]
	return m, ok
}

// CurrencyScale returns the minor-unit scale of a currency code.
func (t UnitTable) CurrencyScale(code string) (int, bool) {
	s, ok := t.scales[code]
	return s, ok
}

// ValidateUnitTables checks the internal consistency of the `units` and
// `currencies` tables and returns the lookup index used by field validation and
// by Lower. Every failure reuses KERN-009 (field type or type-specific
// parameter illegal); RFC-0017 introduces no new diagnostic code.
//
// The rules enforced here are exactly the MUST rows of spec/02-kernel.md
// §2.4.1 that the JSON schema cannot express: `standard` must name a member,
// `to_base == 1` must identify exactly the standard, and a unit must belong to
// exactly one dimension.
//
// It is exported because Lower needs the same index the validator used, and
// recomputing it there would risk the two disagreeing.
func ValidateUnitTables(doc *Document, add func(string, diagnostic.Severity, string, string)) UnitTable {
	t := UnitTable{
		dimensions: map[string]string{},
		members:    map[string]UnitMember{},
		scales:     map[string]int{},
	}
	if !versionAtLeast(doc.Version, BIRVersion04) && (len(doc.Units) > 0 || len(doc.Currencies) > 0) {
		add("PROC-001", diagnostic.SeverityError, "$",
			fmt.Sprintf("units / currencies require Business IR version %s", BIRVersion04))
		return t
	}
	// Deterministic order: map iteration is randomized, and diagnostics must
	// be emitted in a stable order for reproducible builds.
	for _, dim := range sortedUnitDims(doc.Units) {
		location := "units." + dim
		d := doc.Units[dim]
		if d.Standard == "" {
			add("KERN-009", diagnostic.SeverityError, location+".standard",
				fmt.Sprintf("dimension %q must declare a standard unit", dim))
		}
		if len(d.Members) == 0 {
			add("KERN-009", diagnostic.SeverityError, location+".members",
				fmt.Sprintf("dimension %q must declare at least one member", dim))
		}
		var standardToBase = -1
		for i, m := range d.Members {
			mloc := fmt.Sprintf("%s.members[%d]", location, i)
			if m.Unit == "" {
				add("KERN-009", diagnostic.SeverityError, mloc+".unit",
					fmt.Sprintf("dimension %q member %d must declare a unit", dim, i))
				continue
			}
			if !unitPattern.MatchString(m.Unit) {
				add("KERN-009", diagnostic.SeverityError, mloc+".unit",
					fmt.Sprintf("unit %q must be 1-16 letters or digits", m.Unit))
			}
			if m.ToBase < 1 {
				add("KERN-009", diagnostic.SeverityError, mloc+".to_base",
					fmt.Sprintf("unit %q must declare to_base >= 1 (got %d)", m.Unit, m.ToBase))
			}
			if m.Scale < 0 || m.Scale > maxScale {
				add("KERN-009", diagnostic.SeverityError, mloc+".scale",
					fmt.Sprintf("unit %q scale %d must be between 0 and %d", m.Unit, m.Scale, maxScale))
			}
			if prev, dup := t.dimensions[m.Unit]; dup {
				add("KERN-009", diagnostic.SeverityError, mloc+".unit",
					fmt.Sprintf("unit %q is already declared in dimension %q; a unit must belong to exactly one dimension",
						m.Unit, prev))
				continue
			}
			t.dimensions[m.Unit] = dim
			t.members[m.Unit] = m
			if m.Unit == d.Standard {
				standardToBase = m.ToBase
			}
			if m.ToBase == 1 && m.Unit != d.Standard {
				add("KERN-009", diagnostic.SeverityError, mloc+".to_base",
					fmt.Sprintf("unit %q has to_base 1 but dimension %q declares standard %q; "+
						"exactly the standard unit may have to_base 1", m.Unit, dim, d.Standard))
			}
		}
		if d.Standard != "" {
			if _, ok := t.members[d.Standard]; !ok {
				add("KERN-009", diagnostic.SeverityError, location+".standard",
					fmt.Sprintf("dimension %q declares standard %q which is not one of its members", dim, d.Standard))
			} else if standardToBase != 1 {
				add("KERN-009", diagnostic.SeverityError, location+".standard",
					fmt.Sprintf("dimension %q: standard %q must have to_base 1 (got %d)", dim, d.Standard, standardToBase))
			}
		}
	}
	for i, c := range doc.Currencies {
		location := fmt.Sprintf("currencies[%d]", i)
		if c.Code == "" {
			add("KERN-009", diagnostic.SeverityError, location+".code",
				"currency must declare a code")
			continue
		}
		if !currencyPattern.MatchString(c.Code) {
			add("KERN-009", diagnostic.SeverityError, location+".code",
				fmt.Sprintf("currency %q must be a 3-letter uppercase ISO 4217 code", c.Code))
		}
		if c.Scale < 0 || c.Scale > maxCurrencyScale {
			add("KERN-009", diagnostic.SeverityError, location+".scale",
				fmt.Sprintf("currency %q scale %d must be between 0 and %d (ISO 4217)", c.Code, c.Scale, maxCurrencyScale))
		}
		if prev, dup := t.scales[c.Code]; dup {
			add("KERN-009", diagnostic.SeverityError, location+".code",
				fmt.Sprintf("currency %q is already declared with scale %d", c.Code, prev))
			continue
		}
		t.scales[c.Code] = c.Scale
	}
	return t
}

func sortedUnitDims(m UnitsTable) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// FieldColumns returns the physical column names a field expands into when
// lowered. Simple types map to themselves; money/quantity gain a satellite
// column; address expands into its six standard subfields.
func FieldColumns(f Field) []string {
	switch f.Type {
	case "money":
		return []string{f.Name, f.Name + "_currency"}
	case "quantity":
		return []string{f.Name, f.Name + "_unit"}
	case "address":
		cols := make([]string, 0, len(AddressSubFields))
		for _, sub := range AddressSubFields {
			cols = append(cols, f.Name+"_"+sub)
		}
		return cols
	default:
		return []string{f.Name}
	}
}

// validateFieldTypeParams checks the type-specific parameters
// (currency / unit / scale), the BIR 0.3 composite version gate, and the
// BIR 0.5 temporal (date / datetime) version gate. add receives the full
// field path as location; cur must point at the field element.
//
// unitTable carries the BIR 0.4 `units` / `currencies` lookup index and is
// empty for earlier versions, where unit/currency remain opaque constants.
func validateFieldTypeParams(version string, tables UnitTable, f Field, location string, add func(string, diagnostic.Severity, string, string)) {
	if temporalFieldTypes[f.Type] {
		// RFC-0023 §6.6: the temporal types are not composite, so they take
		// the early return below and never reach the composite version gate.
		// This is their reachable gate — a document below 0.5 must not declare
		// them (PROC-001 reuses RFC-0015's code position; no new code).
		if !versionAtLeast(version, BIRVersion05) {
			add("PROC-001", diagnostic.SeverityError, location+".type",
				fmt.Sprintf("field type %q requires Business IR version %s", f.Type, BIRVersion05))
		}
	}
	if !compositeFieldTypes[f.Type] {
		// Type-specific keys are only meaningful on the new types.
		if f.Currency != "" {
			add("KERN-009", diagnostic.SeverityError, location+".currency",
				"currency is only valid for money fields")
		}
		if f.Unit != "" {
			add("KERN-009", diagnostic.SeverityError, location+".unit",
				"unit is only valid for quantity fields")
		}
		if f.Scale != nil {
			add("KERN-009", diagnostic.SeverityError, location+".scale",
				"scale is only valid for decimal, money, or quantity fields")
		}
		return
	}
	if !versionAtLeast(version, BIRVersion03) {
		add("PROC-001", diagnostic.SeverityError, location+".type",
			fmt.Sprintf("field type %q requires Business IR version 0.3", f.Type))
		return
	}
	switch f.Type {
	case "money":
		if f.Currency == "" {
			add("KERN-009", diagnostic.SeverityError, location+".currency",
				"money requires a currency (ISO 4217 code, e.g. CNY)")
		} else if !currencyPattern.MatchString(f.Currency) {
			add("KERN-009", diagnostic.SeverityError, location+".currency",
				fmt.Sprintf("currency %q must be a 3-letter uppercase ISO 4217 code", f.Currency))
		} else if versionAtLeast(version, BIRVersion04) && !tables.HasCurrencies() {
			add("KERN-009", diagnostic.SeverityError, location+".currency",
				fmt.Sprintf("currency %q requires a top-level currencies table (BIR %s)", f.Currency, BIRVersion04))
		} else if versionAtLeast(version, BIRVersion04) {
			if _, ok := tables.CurrencyScale(f.Currency); !ok {
				add("KERN-009", diagnostic.SeverityError, location+".currency",
					fmt.Sprintf("currency %q is not declared in the currencies table", f.Currency))
			}
		}
		if f.Unit != "" {
			add("KERN-009", diagnostic.SeverityError, location+".unit",
				"unit is not valid for money fields")
		}
	case "quantity":
		if f.Unit == "" {
			add("KERN-009", diagnostic.SeverityError, location+".unit",
				"quantity requires a unit (unit-of-measure code, e.g. kg)")
		} else if !unitPattern.MatchString(f.Unit) {
			add("KERN-009", diagnostic.SeverityError, location+".unit",
				fmt.Sprintf("unit %q must be 1-16 letters or digits", f.Unit))
		} else if versionAtLeast(version, BIRVersion04) && !tables.HasUnits() {
			add("KERN-009", diagnostic.SeverityError, location+".unit",
				fmt.Sprintf("unit %q requires a top-level units table (BIR %s)", f.Unit, BIRVersion04))
		} else if versionAtLeast(version, BIRVersion04) {
			if _, ok := tables.Member(f.Unit); !ok {
				add("KERN-009", diagnostic.SeverityError, location+".unit",
					fmt.Sprintf("unit %q is not a member of any dimension in the units table", f.Unit))
			}
		}
		if f.Currency != "" {
			add("KERN-009", diagnostic.SeverityError, location+".currency",
				"currency is not valid for quantity fields")
		}
	case "address":
		if f.Currency != "" {
			add("KERN-009", diagnostic.SeverityError, location+".currency",
				"currency is not valid for address fields")
		}
		if f.Unit != "" {
			add("KERN-009", diagnostic.SeverityError, location+".unit",
				"unit is not valid for address fields")
		}
		if f.Scale != nil {
			add("KERN-009", diagnostic.SeverityError, location+".scale",
				"scale is not valid for address fields")
		}
		return
	case "decimal":
		if f.Currency != "" {
			add("KERN-009", diagnostic.SeverityError, location+".currency",
				"currency is not valid for decimal fields")
		}
		if f.Unit != "" {
			add("KERN-009", diagnostic.SeverityError, location+".unit",
				"unit is not valid for decimal fields")
		}
	}
	if f.Scale != nil && (*f.Scale < 0 || *f.Scale > maxScale) {
		add("KERN-009", diagnostic.SeverityError, location+".scale",
			fmt.Sprintf("scale %d must be between 0 and %d", *f.Scale, maxScale))
		return
	}
	// RFC-0017 §4.2: for money/quantity, `scale` is an override of the table
	// value and MUST NOT exceed it. `decimal` has no table entry, so the
	// field-level scale remains its only precision parameter and is exempt.
	if f.Scale != nil && versionAtLeast(version, BIRVersion04) {
		if tableScale, ok := effectiveTableScale(tables, f); ok && *f.Scale > tableScale {
			add("KERN-009", diagnostic.SeverityError, location+".scale",
				fmt.Sprintf("scale %d must not exceed the %s table value %d for %s",
					*f.Scale, scaleSourceOf(f), tableScale, scaleKeyOf(f)))
		}
	}
}

// effectiveTableScale resolves the BIR 0.4 table value a field's scale
// overrides: the currency's minor-unit scale for money, the unit member's scale
// for quantity. ok is false when no table entry applies (no table declared, or
// the referenced code is unknown — already reported as KERN-009), in which case
// no ceiling is enforced and the plain maxScale range check stands.
func effectiveTableScale(tables UnitTable, f Field) (int, bool) {
	switch f.Type {
	case "money":
		return tables.CurrencyScale(f.Currency)
	case "quantity":
		m, ok := tables.Member(f.Unit)
		if !ok {
			return 0, false
		}
		return m.Scale, true
	}
	return 0, false
}

func scaleSourceOf(f Field) string {
	if f.Type == "money" {
		return "currencies"
	}
	return "units"
}

func scaleKeyOf(f Field) string {
	if f.Type == "money" {
		return fmt.Sprintf("currency %q", f.Currency)
	}
	return fmt.Sprintf("unit %q", f.Unit)
}

// validateCompositeNameCollisions rejects fields whose declared names
// collide with the satellite/sub columns a composite field expands into
// (duplicate physical columns would break the generated migration).
func validateCompositeNameCollisions(e Entity, add func(string, diagnostic.Severity, string, string)) {
	declared := make(map[string]int, len(e.Fields))
	for _, f := range e.Fields {
		declared[f.Name] = 0
	}
	for i := range e.Fields {
		declared[e.Fields[i].Name] = i
	}
	for _, f := range e.Fields {
		if !compositeFieldTypes[f.Type] {
			continue
		}
		for _, col := range FieldColumns(f) {
			if col == f.Name {
				continue
			}
			if j, ok := declared[col]; ok {
				add("KERN-009", diagnostic.SeverityError,
					fmt.Sprintf("fields[%d]", j),
					fmt.Sprintf("field %q collides with the %s expansion column of field %q", col, f.Type, f.Name))
			}
		}
	}
}
