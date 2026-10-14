package analytics

import (
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

// twinDiags is a tiny constructor so each case reads as the query list it is
// about, not as a struct literal.
func twinManifest(qs ...SQLQuery) *SQLManifest {
	return &SQLManifest{Queries: qs}
}

// onlyPRES069 asserts the manifest produced exactly one PRES-069 whose message
// contains want, and that the diagnostic carries the location and source a
// caller needs to act on it. Exactly-one (not at-least-one) is the point: a
// manifest with a single defect must not answer with a spray of diagnostics,
// which would make the specific message meaningless.
func onlyPRES069(t *testing.T, m *SQLManifest, want string) {
	t.Helper()
	got := ValidateTwinLinks(m)
	if len(got) != 1 {
		t.Fatalf("ValidateTwinLinks returned %d diagnostic(s), want exactly 1:\n  %+v", len(got), got)
	}
	d := got[0]
	if d.Code != "PRES-069" {
		t.Errorf("code = %q, want PRES-069", d.Code)
	}
	if d.Severity != diagnostic.SeverityError {
		t.Errorf("severity = %v, want error (a broken twin link must fail the command)", d.Severity)
	}
	if !strings.Contains(d.Message, want) {
		t.Errorf("message %q does not contain %q", d.Message, want)
	}
	if d.Location == "" {
		t.Errorf("diagnostic carries no Location; a reader cannot find the offending query")
	}
	if d.Source == nil || d.Source.Document != DefaultFilename {
		t.Errorf("diagnostic source = %+v, want document %q", d.Source, DefaultFilename)
	}
}

// Rule 1: a generated twin must name its baseline.
func TestValidateTwinLinksGeneratedWithoutBaseline(t *testing.T) {
	onlyPRES069(t, twinManifest(
		SQLQuery{ID: "visits"},
		SQLQuery{ID: "visits_prev", Generated: true},
	), `generated twin "visits_prev" declares no compare_of`)
}

// Rule 2: compare_of must name a query the manifest declares.
func TestValidateTwinLinksBaselineNotInManifest(t *testing.T) {
	onlyPRES069(t, twinManifest(
		SQLQuery{ID: "visits"},
		SQLQuery{ID: "visits_prev", Generated: true, CompareOf: "ghost"},
	), `compare_of "ghost" names no query in this manifest`)
}

// Rule 3: a query may not name itself.
func TestValidateTwinLinksSelfReference(t *testing.T) {
	onlyPRES069(t, twinManifest(
		SQLQuery{ID: "visits_prev", Generated: true, CompareOf: "visits_prev"},
	), `names itself as its compare_of`)
}

// Rule 4: two twins may not share one baseline; both ids must be named.
func TestValidateTwinLinksDuplicateBaseline(t *testing.T) {
	onlyPRES069(t, twinManifest(
		SQLQuery{ID: "visits"},
		SQLQuery{ID: "visits_prev", Generated: true, CompareOf: "visits"},
		SQLQuery{ID: "visits_clone", Generated: true, CompareOf: "visits"},
	), `twins "visits_prev" and "visits_clone" both name baseline "visits"`)
}

// Rule 5: a non-twin must not carry a compare_of.
func TestValidateTwinLinksNonTwinWithBaseline(t *testing.T) {
	onlyPRES069(t, twinManifest(
		SQLQuery{ID: "visits"},
		SQLQuery{ID: "sneaky", Generated: false, CompareOf: "visits"},
	), `query "sneaky" carries compare_of "visits" but is not a generated twin`)
}

// A well-formed manifest — authored queries with no markers, each twin naming
// its own main query, several pairs — is clean. This is the negative control:
// without it, a validator that always returned a diagnostic would pass every
// case above.
func TestValidateTwinLinksWellFormedIsClean(t *testing.T) {
	m := twinManifest(
		SQLQuery{ID: "visits_by_status"},
		SQLQuery{ID: "visits_vs_prev"},
		SQLQuery{ID: "visits_vs_prev_prev", Generated: true, CompareOf: "visits_vs_prev"},
		SQLQuery{ID: "deals_year_ago"},
		SQLQuery{ID: "deals_year_ago_prev", Generated: true, CompareOf: "deals_year_ago"},
	)
	if got := ValidateTwinLinks(m); len(got) != 0 {
		t.Fatalf("well-formed manifest produced %d diagnostic(s):\n  %+v", len(got), got)
	}
}

// A nil manifest (a caller that never generated one) is not an error to report
// here — the caller's own nil check is the seam for "no manifest".
func TestValidateTwinLinksNilManifest(t *testing.T) {
	if got := ValidateTwinLinks(nil); got != nil {
		t.Fatalf("nil manifest produced %d diagnostic(s), want none", len(got))
	}
}
