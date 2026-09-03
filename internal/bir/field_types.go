package bir

import (
	"fmt"
	"regexp"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

// BIR 0.3 field type system (RFC-0015, spec 0.3.0): decimal / money /
// quantity / address. These are Kernel additions and are version-gated:
// they require Business IR version "0.3".

// BIRVersion03 is the Business IR version that admits the field type system.
const BIRVersion03 = "0.3"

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

// AddressSubFields is the normative standard address decomposition
// (RFC-0015): a business address is six fixed string subfields.
var AddressSubFields = []string{"line1", "line2", "city", "region", "country", "postal_code"}

// FieldScale returns the effective scale of a decimal/money/quantity field,
// applying the default of 2 when the author omits it.
func FieldScale(f Field) int {
	if f.Scale == nil {
		return defaultScale
	}
	return *f.Scale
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

// validateFieldTypeParams checks the BIR 0.3 type-specific parameters
// (currency / unit / scale) and the version gate. add receives the full
// field path as location; cur must point at the field element.
func validateFieldTypeParams(version string, f Field, location string, add func(string, diagnostic.Severity, string, string)) {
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
	if version != BIRVersion03 {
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
	}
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
