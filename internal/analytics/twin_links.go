package analytics

import (
	"fmt"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/trace"
)

// ValidateTwinLinks checks that a generated manifest states a coherent set of
// compare-baseline twins.
//
// The pair is compiler-derived and one-directional by design (D-26 ①): a
// compare query lowers to a sibling QueryIR that carries Generated=true and
// CompareOf=<main id>, and the MAIN query carries nothing pointing back
// (compile.go:66-71). Both markers travel verbatim into the manifest
// (sqlgen.go:237-245). Until now nothing read them: a manifest could name a
// baseline that does not exist, two twins could share one baseline, or a
// non-twin could carry a compare_of, and every consumer would render it as if
// the pair were well-formed. This is the producing end's consistency gate —
// the same class of check sc-mini's analyticspublish runs when it refuses a
// generated twin (internal/analyticspublish/publish.go:78, PRES-069).
//
// It reads the manifest, not the IR, because the manifest is the artifact a
// consumer downloads: the property to protect is "the file this command is
// about to write does not state an incoherent pair", and that file is the
// manifest. The markers it reads are exactly the two the consumer contract
// declares (cmd/agui-emit/analytics.schema.json:65-72).
//
// Rules, all under the PRES-069 family code with a specific message (the
// PRES-064/066/068 idiom):
//
//  1. a generated twin must name its baseline (compare_of non-empty);
//  2. compare_of must name a query the manifest declares;
//  3. a query may not name itself;
//  4. two twins may not share one baseline;
//  5. a non-twin (Generated=false) must not carry a compare_of.
//
// A well-formed manifest — authored queries with no markers, each twin naming
// its own main query — yields no diagnostics.
func ValidateTwinLinks(m *SQLManifest) []diagnostic.Diagnostic {
	if m == nil {
		return nil
	}
	ids := make(map[string]bool, len(m.Queries))
	for _, q := range m.Queries {
		ids[q.ID] = true
	}

	var out []diagnostic.Diagnostic
	// twinOf maps a baseline's id to the twin that named it, so rule 4 can
	// report both twins when a second one claims the same baseline.
	twinOf := make(map[string]string)
	for _, q := range m.Queries {
		loc := fmt.Sprintf("queries[%s].compare_of", q.ID)

		if q.Generated && q.CompareOf == "" {
			out = append(out, twinDiag(loc,
				fmt.Sprintf("generated twin %q declares no compare_of", q.ID)))
			continue
		}
		if q.CompareOf == "" {
			continue
		}
		if q.CompareOf == q.ID {
			out = append(out, twinDiag(loc,
				fmt.Sprintf("query %q names itself as its compare_of", q.ID)))
			continue
		}
		if !ids[q.CompareOf] {
			out = append(out, twinDiag(loc,
				fmt.Sprintf("compare_of %q names no query in this manifest", q.CompareOf)))
			continue
		}
		if !q.Generated {
			out = append(out, twinDiag(loc,
				fmt.Sprintf("query %q carries compare_of %q but is not a generated twin", q.ID, q.CompareOf)))
			continue
		}
		if prev, ok := twinOf[q.CompareOf]; ok {
			out = append(out, twinDiag(loc,
				fmt.Sprintf("twins %q and %q both name baseline %q", prev, q.ID, q.CompareOf)))
			continue
		}
		twinOf[q.CompareOf] = q.ID
	}
	return out
}

// twinDiag builds a PRES-069 diagnostic at a manifest location. It takes the
// code's severity from the registry via pres (validate.go:692) so the declared
// severity stays the one place that decides it, and attaches the spec source
// the markers originate from — the twin pair is a property of analysis.yaml
// before it is a property of the manifest.
func twinDiag(location, message string) diagnostic.Diagnostic {
	d := pres("PRES-069", location, message)
	d.Source = trace.DocumentElement(DefaultFilename)
	return d
}
