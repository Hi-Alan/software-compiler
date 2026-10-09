package lower

import (
	"fmt"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/projection"
	"github.com/Alan/SoftwareCompiler/internal/tir2"
)

// Export lowering (S5-B, RFC-0019 §6): the import-export pattern's read-only
// half becomes one collection-level export endpoint per declaring entity.
// The lowering applies the two intersections the RFC names — the export
// columns meet the DP's L1 read projection, and the declared filters meet
// the DP's L3 request surface — so the artifact carries the pruned facts
// and nothing downstream re-derives the crop. The named-range reference
// (CAP-022) is checked here, where the reporting capability's declared
// ranges are available; the pattern expansion has no ranges to read, and
// re-parsing the sibling pattern's params would be a second authority.
//
// lowerExport returns nil when the entity declares no export projection.

func (l *lowering) lowerExport(ec *capir.EntityCapabilities, in *capir.EntityInput, authz *entityAuthz, dp *projection.EntityProjection, listPath string) (*tir2.ExportEndpoint, error) {
	ie := ec.ImportExport
	if ie == nil || ie.Export == nil {
		return nil, nil
	}
	d := ie.Export

	// The L1 read projection is the DP's ruling on which fields any read
	// surface may carry. A list-less export would re-derive that ruling
	// here — exactly the drift the DP exists to prevent — so its absence
	// fails the build.
	if dp == nil {
		return nil, lowerExportDiag("CAP-019", ec.Entity,
			fmt.Sprintf("declares an export projection but has no data-projection read surface"))
	}
	l1 := setOf(dp.ListKeys)

	// Column set: declared columns, else the pattern's exchange set, else
	// every host field — then the L1 intersection, in declaration order.
	// A field the authorization pruned is not in the L1 set, so it drops
	// here and never reaches the file header or the rows (the RFC's T2
	// negative).
	requested := d.Columns
	if len(requested) == 0 {
		requested = ie.Fields
	}
	if len(requested) == 0 {
		for i := range in.Fields {
			requested = append(requested, in.Fields[i].Name)
		}
	}
	readableBy := map[string][]string{}
	for _, fa := range authz.RuntimeFields {
		readableBy[fa.Field] = fa.ReadableBy
	}
	var cols []tir2.ExportColumn
	for _, name := range requested {
		if !l1[name] {
			continue
		}
		f := l.field(in, name)
		if f == nil {
			return nil, lowerExportDiag("CAP-015", ec.Entity,
				fmt.Sprintf("export column %q does not resolve to a host field", name))
		}
		cols = append(cols, tir2.ExportColumn{
			Field:      name,
			Column:     columnFor(f),
			Type:       f.Type,
			ReadableBy: readableBy[name],
		})
	}
	if len(cols) == 0 {
		return nil, lowerExportDiag("CAP-015", ec.Entity,
			"declares an export projection whose column set is empty after the L1 read projection")
	}

	// Filters share the list endpoint's L3 shape (RFC §6 D-expr criterion 1):
	// the same filter shape compiles into both queries. A declared filter the
	// request surface cannot carry has no shared shape to compile — fail
	// rather than silently widen the transport.
	for _, f := range d.Filters {
		if !setOf(dp.FilterKeys)[f] {
			return nil, lowerExportDiag("WIRE-007", ec.Entity,
				fmt.Sprintf("declares export filter %q, which the request surface cannot serve", f))
		}
	}

	out := &tir2.ExportEndpoint{
		Path:    listPath + "/export",
		Format:  d.Format,
		Columns: cols,
		Filters: append([]string(nil), d.Filters...),
	}

	// The time window: the anchor must resolve, the named range must be
	// declared by the host's reporting capability (CAP-022 — RFC §6: a
	// declared scope.range.from with no ranges declaration is a compile
	// error; once S4's ranges are declared the same name resolves). The
	// window lowers to the reporting projection's own Range shape — the
	// target spells one calendar arithmetic for both.
	if d.Scope != nil && d.Scope.Range != nil {
		r := d.Scope.Range
		column := ""
		if f := l.field(in, r.Field); f != nil {
			column = columnFor(f)
		} else if systemDateColumns[r.Field] {
			// The managed timestamps are recipe-injected system columns —
			// no BIR field declares them, but the anchor may sit on one
			// (the pattern layer accepts exactly the same set).
			column = r.Field
		} else {
			return nil, lowerExportDiag("CAP-019", ec.Entity,
				fmt.Sprintf("export scope.range.field %q does not resolve to a host field", r.Field))
		}
		key := &tir2.ExportRangeKey{
			Column:   column,
			Required: r.Required,
		}
		if r.From != "" {
			var found *capir.RangeCap
			if ec.Reporting != nil {
				for i := range ec.Reporting.Ranges {
					if ec.Reporting.Ranges[i].Name == r.From {
						found = &ec.Reporting.Ranges[i]
						break
					}
				}
			}
			if found == nil {
				return nil, lowerExportDiag("CAP-022", ec.Entity,
					fmt.Sprintf("declares export scope.range.from %q, which is not a declared reporting range", r.From))
			}
			from, to, err := reportingWindowBounds(*found)
			if err != nil {
				return nil, lowerExportDiag("CAP-019", ec.Entity,
					fmt.Sprintf("export range %q: %v", r.From, err))
			}
			key.Default = found.Name
			key.Ranges = append(key.Ranges, tir2.Range{Name: found.Name, Kind: found.Kind, Period: found.Period, WindowDays: found.WindowDays, From: from, To: to})
		}
		out.Range = key
	}
	return out, nil
}

// lowerExportDiag wraps one export-side failure as a structured diagnostic so
// the conformance negative-patch suite (and every other diagnostic consumer)
// can assert on the code instead of parsing error text.
func lowerExportDiag(code, entity, message string) error {
	return &diagnostic.Error{Diagnostics: []diagnostic.Diagnostic{{
		Code:     code,
		Severity: diagnostic.SeverityError,
		Message:  fmt.Sprintf("lower: entity %q: %s", entity, message),
	}}}
}

func setOf(names []string) map[string]bool {
	out := make(map[string]bool, len(names))
	for _, n := range names {
		out[n] = true
	}
	return out
}
