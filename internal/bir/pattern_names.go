package bir

// knownPatternNames is the authoritative pattern-name whitelist BIR
// validation (PAT-001) admits on `patterns:` entries.
//
// S3a-0 moved the PAT-001 check's data source from pattern.DefaultRegistry()
// into this file to break the bir → pattern reverse dependency (S3-0 report
// §7.4.2 constraint table, fix ①): BIR validation only needs the names, not
// the expander implementations the registry drags in.
//
// Single source of truth is preserved by a lockstep test in internal/pattern
// (TestRegistryMatchesBIRWhitelist) asserting the registry's KnownNames() and
// this list are equal as sets in both directions. A pattern registered in
// DefaultRegistry but missing here fails that test — and, fail-safe, is still
// rejected by PAT-001 until the whitelist is updated.
var knownPatternNames = []string{
	"approval", "assignment", "attachment", "audit-log", "crud", "crud-behaviors",
	"document-flow", "field-security", "import-export",
	"ledger", "lifecycle", "lookup", "master-detail",
	"multi-company", "notification", "org-scope", "ownership",
	"permission-propagation", "rbac", "reporting", "search", "sequence",
	"sharing", "snapshot", "stakeholder", "tree", "validation", "webhook",
}

// KnownPatternNames returns the sorted pattern names BIR validation admits.
func KnownPatternNames() []string {
	out := make([]string, len(knownPatternNames))
	copy(out, knownPatternNames)
	return out
}

// isKnownPattern reports whether name is in the BIR pattern whitelist.
func isKnownPattern(name string) bool {
	for _, n := range knownPatternNames {
		if n == name {
			return true
		}
	}
	return false
}
