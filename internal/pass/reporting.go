package pass

import (
	"sort"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

// checkReportingRanges is the cross-host same-name range consistency check
// (RFC-0018 §5.2). A stat-bar spanning several hosts reads each host's own
// reporting declaration, and PS/DP reference cells by range name + metric
// name — so when Customer and Visit both declare `this_week` but with
// different windows, the same card means different things on different data
// sources. The declaration is a pure literal (no field references), so the
// condition is globally judgeable right after pattern expansion, before any
// lowering.
//
// sc-mini had no counterpart: its ranges were application-level, structurally
// single-sourced. The per-host declaration model introduces the drift
// surface and this check closes it (PAT-RPT-027).
func checkReportingRanges(doc *capir.Document) error {
	// name → (host → range), collected deterministically.
	byName := map[string]map[string]capir.RangeCap{}
	for i := range doc.Entities {
		rep := doc.Entities[i].Reporting
		if rep == nil {
			continue
		}
		for _, r := range rep.Ranges {
			if byName[r.Name] == nil {
				byName[r.Name] = map[string]capir.RangeCap{}
			}
			byName[r.Name][doc.Entities[i].Entity] = r
		}
	}
	names := make([]string, 0, len(byName))
	for name := range byName {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		hosts := byName[name]
		if len(hosts) < 2 {
			continue
		}
		hostList := make([]string, 0, len(hosts))
		for host := range hosts {
			hostList = append(hostList, host)
		}
		sort.Strings(hostList)
		first := hosts[hostList[0]]
		for _, host := range hostList[1:] {
			other := hosts[host]
			if first.Kind != other.Kind || first.Period != other.Period ||
				first.WindowDays != other.WindowDays || first.Offset != other.Offset {
				return diagnostic.Failf("PAT-RPT-027",
					"range %q is declared on hosts %s and %s with different windows: %s declares {kind: %s, period: %s, window_days: %d, offset: %d} but %s declares {kind: %s, period: %s, window_days: %d, offset: %d}; same-name ranges must be field-identical, or the same card reads different windows on different hosts",
					name, hostList[0], host,
					hostList[0], first.Kind, first.Period, first.WindowDays, first.Offset,
					host, other.Kind, other.Period, other.WindowDays, other.Offset)
			}
		}
	}
	return nil
}
