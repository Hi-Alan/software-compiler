package bir

import (
	"fmt"
	"regexp"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

// Capability-registry validation (RFC-0019 §3/§7, S5-B). Every code here is
// the code-mapping.md §4.8 landing segment (sc-mini SVC-001..010 →
// CAP-011..020) plus CAP-021, the usable_in closed-set issue number the
// owner ruling confirmed for S5-B. (CAP-022 — export scope.range.from — is
// raised by the import-export pattern's export scope in
// internal/pattern/importexport.go, not here.)
//
// Negative-first discipline: each code's negative lives in
// conformance/extensions/service.x6 (negative_patch): the case must fail the
// compile with exactly that code.

// capabilityNamePattern is the shared identifier form (RFC-0019 §3).
var capabilityNamePattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// capabilityKinds is the kind closed set. RFC-0019 §3: sc-mini's
// kind: export|command split does not migrate — the export half became the
// import-export projection, so the only live kind is "service". A `function`
// kind has no carrier to accept it this round; declaring one is CAP-013.
var capabilityKinds = map[string]bool{"service": true}

// usableInClosedSet is the usable_in closed set (RFC-0019 §4): a single
// element. The reference-side checks (a service is registered — CAP-018 —
// and its usable_in contains action_effect per spec CAP-002) are S5b's
// consumption; this side rejects declarations that promise a use this
// compiler has no runtime for. RFC-0019 §4 deliberately leaves usable_in
// empty-list declarations unjudged here: no member means nothing to reject,
// and the S5b reference side will refuse such a service anyway.
var usableInClosedSet = map[string]bool{"action_effect": true}

// errorCodePattern pins the declared error-code shape (RFC-0019 §3 examples:
// ERP_UNAVAILABLE, INVALID_STATE). The codes are spelled into target
// artifacts, so a free-form string would be an injection surface.
var errorCodePattern = regexp.MustCompile(`^[A-Z][A-Z0-9_]*$`)

// validateCapabilities checks the application-level capability registry. It
// runs inside ValidateDiagnostics, sharing its location/source conventions.
func validateCapabilities(doc *Document, add func(code string, severity diagnostic.Severity, location, message string)) {
	entities := map[string]bool{}
	for _, e := range doc.Entities {
		entities[e.Name] = true
	}
	for i := range doc.Capabilities {
		c := &doc.Capabilities[i]
		cp := fmt.Sprintf("capabilities[%d]", i)
		// The trap field (CAP-017) is checked first: an author who wrote an
		// implementation binding is trying to reach the Target from the BIR,
		// and every later complaint would be noise next to that. A zero
		// Kind means the key was absent.
		if c.Implementation.Kind != 0 {
			add("CAP-017", diagnostic.SeverityError, cp+".implementation",
				"capabilities entry declares an implementation binding; implementation belongs to the Target, not the BIR")
		}
		if !capabilityNamePattern.MatchString(c.Name) {
			add("CAP-011", diagnostic.SeverityError, cp+".name",
				fmt.Sprintf("capability name %q does not match ^[a-z][a-z0-9_]*$", c.Name))
		}
		if !capabilityKinds[c.Kind] {
			add("CAP-013", diagnostic.SeverityError, cp+".kind",
				fmt.Sprintf("capability kind %q is not supported (this round accepts: service)", c.Kind))
		}
		for k, u := range c.UsableIn {
			if !usableInClosedSet[u] {
				add("CAP-021", diagnostic.SeverityError, fmt.Sprintf("%s.usable_in[%d]", cp, k),
					fmt.Sprintf("usable_in value %q is outside the closed set (action_effect)", u))
			}
		}
		validateServiceParams(c.Inputs, cp+".inputs", entities, add)
		// Outputs share the shape rules; their duplicate check is per-list,
		// and an input/output name echo is legal (a result may restate an
		// input).
		validateServiceParams(c.Outputs, cp+".outputs", entities, add)
		// Error codes are spelled into the contract's documented failure
		// surface, so their shape is pinned here (CAP-019's "declared shape
		// is illegal" clause): UPPER_SNAKE, like the RFC-0019 §3 examples.
		for k, e := range c.Errors {
			if !errorCodePattern.MatchString(e.Code) {
				add("CAP-019", diagnostic.SeverityError, fmt.Sprintf("%s.errors[%d].code", cp, k),
					fmt.Sprintf("error code %q does not match ^[A-Z][A-Z0-9_]*$", e.Code))
			}
		}
	}
	// CAP-012: duplicate names across the whole registry. The first
	// occurrence keeps its own diagnostics; later ones are flagged here.
	seen := map[string]int{}
	for i := range doc.Capabilities {
		name := doc.Capabilities[i].Name
		if prev, dup := seen[name]; dup {
			add("CAP-012", diagnostic.SeverityError, fmt.Sprintf("capabilities[%d].name", i),
				fmt.Sprintf("capability name %q is already declared at capabilities[%d]", name, prev))
		}
		seen[name] = i
	}
}

// validateServiceParams checks one param list: closed-set types (CAP-019),
// reference targets (CAP-014), and duplicate names within the list
// (CAP-020).
func validateServiceParams(params []ServiceParam, base string, entities map[string]bool, add func(string, diagnostic.Severity, string, string)) {
	seen := map[string]bool{}
	for k, p := range params {
		pp := fmt.Sprintf("%s[%d]", base, k)
		// Param names are spelled into target method signatures, so the
		// same identifier rule as the capability name applies (CAP-019's
		// shape clause).
		if !capabilityNamePattern.MatchString(p.Name) {
			add("CAP-019", diagnostic.SeverityError, pp+".name",
				fmt.Sprintf("param name %q does not match ^[a-z][a-z0-9_]*$", p.Name))
		}
		if !allowedFieldTypes[p.Type] {
			add("CAP-019", diagnostic.SeverityError, pp+".type",
				fmt.Sprintf("param %s declares type %q, which is outside the BIR field-type closed set", p.Name, p.Type))
		}
		if p.Type == "reference" {
			if p.Target == "" {
				add("CAP-019", diagnostic.SeverityError, pp,
					fmt.Sprintf("param %s declares type reference without target", p.Name))
			} else if !entities[p.Target] {
				add("CAP-014", diagnostic.SeverityError, pp+".target",
					fmt.Sprintf("param %s references entity %q, which is not declared", p.Name, p.Target))
			}
		}
		if seen[p.Name] {
			add("CAP-020", diagnostic.SeverityError, pp+".name",
				fmt.Sprintf("param name %q is duplicated in %s", p.Name, base))
		}
		seen[p.Name] = true
	}
}
