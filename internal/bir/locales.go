package bir

import (
	"fmt"
	"regexp"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

// BIRVersion06 is the Business IR version that admits the top-level
// `locales:` section (RFC-0007 §11.3, owner ruling 2026-10-16). It is an
// additive MINOR: every 0.5 declaration stays legal.
//
// 0.5 is NOT this section's slot: RFC-0023 already took 0.5 for the
// `date` / `datetime` field types (see field_types.go and
// schemas/business.ir.schema.yaml). The RFC's §11.3 / §11.10 #2 originally
// proposed 0.5 because it predated that ruling; the version landed here is
// 0.6 and the RFC carries a revision note recording the change.
const BIRVersion06 = "0.6"

// localeTagPattern accepts the locale spellings a target may choose
// (RFC-0007 §11.3: the spelling is the target's, the compiler does not
// impose BCP-47 or any single separator). It admits `zh_CN`, `zh-CN`, `en`,
// `pt_BR`, `sr-Latn-RS`. Shape only: the compiler never judges whether a tag
// is a real language, because that is not a compiler fact.
var localeTagPattern = regexp.MustCompile(`^[A-Za-z]{2,8}(?:[_-][A-Za-z0-9]{2,8})*$`)

// validateLocales checks the top-level `locales:` section (RFC-0007
// §11.3 / §11.9 I18N-012).
//
// The section is optional: an application that does not use i18n MUST omit
// it and MUST NOT declare an empty table. The first entry is the source
// language and the single fallback target, so order is load-bearing.
func validateLocales(doc *Document, add func(string, diagnostic.Severity, string, string)) {
	if doc.Locales == nil {
		return
	}
	// Version gate. PROC-001 is the family code for "this declaration
	// requires a newer Business IR version" (precedent: constraints in 0.2,
	// the temporal types in 0.5). No new number for a version gate.
	if !versionAtLeast(doc.Version, BIRVersion06) {
		add("PROC-001", diagnostic.SeverityError, "locales",
			fmt.Sprintf("locales requires Business IR version %s", BIRVersion06))
		return
	}
	if len(doc.Locales) == 0 {
		add("I18N-012", diagnostic.SeverityError, "locales",
			"locales must not be an empty table; omit the section when the application does not use i18n")
		return
	}
	seen := map[string]bool{}
	for i, tag := range doc.Locales {
		location := fmt.Sprintf("locales[%d]", i)
		if !localeTagPattern.MatchString(tag) {
			add("I18N-012", diagnostic.SeverityError, location,
				fmt.Sprintf("locale tag %q is malformed (expected a shape like zh_CN, zh-CN or en)", tag))
			continue
		}
		if seen[tag] {
			add("I18N-012", diagnostic.SeverityError, location,
				fmt.Sprintf("locale tag %q is duplicated", tag))
		}
		seen[tag] = true
	}
}

// validateLocalizedField checks the `localized_string` type parameters
// (RFC-0007 §11.5 C1). The field type is a 0.6 Kernel addition; its two
// parameters are a SUBSET relation against the application list and a
// membership relation for the fallback. Neither names a column, a document
// shape or a storage strategy — those belong to the target's storage.i18n
// vocabulary (§11.6), and the compiler refuses a target that cannot honour
// them (I18N-010 / I18N-011).
func validateLocalizedField(doc *Document, f Field, location string, add func(string, diagnostic.Severity, string, string)) {
	if f.Type != "localized_string" {
		if len(f.Locales) != 0 {
			add("KERN-009", diagnostic.SeverityError, location+".locales",
				"locales is only valid for localized_string fields")
		}
		if f.Fallback != "" {
			add("KERN-009", diagnostic.SeverityError, location+".fallback",
				"fallback is only valid for localized_string fields")
		}
		return
	}
	if !versionAtLeast(doc.Version, BIRVersion06) {
		add("PROC-001", diagnostic.SeverityError, location+".type",
			fmt.Sprintf("field type %q requires Business IR version %s", f.Type, BIRVersion06))
		return
	}
	if len(doc.Locales) == 0 {
		add("I18N-008", diagnostic.SeverityError, location+".locales",
			"localized_string requires the application-level locales: list")
		return
	}
	app := map[string]bool{}
	for _, l := range doc.Locales {
		app[l] = true
	}
	effective := f.Locales
	if len(effective) == 0 {
		effective = doc.Locales
	}
	fieldLocales := map[string]bool{}
	for i, l := range effective {
		location := fmt.Sprintf("%s.locales[%d]", location, i)
		if !app[l] {
			add("I18N-008", diagnostic.SeverityError, location,
				fmt.Sprintf("localized_string locale %q is not in the application-level locales list", l))
		}
		fieldLocales[l] = true
	}
	fallback := f.Fallback
	if fallback == "" {
		fallback = doc.Locales[0]
	}
	if !fieldLocales[fallback] {
		add("I18N-009", diagnostic.SeverityError, location+".fallback",
			fmt.Sprintf("localized_string fallback %q is not one of the field's locales", fallback))
	}
}
