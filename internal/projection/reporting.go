package projection

import (
	"fmt"
	"sort"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/expression"
)

// The L1 authorization prune check (S4-B, RFC-0018 §10): a reporting metric's
// consumed fields — the aggregate's field, its window anchor, its scope
// filter fields, its CEL identifiers, and the grouping axes' fields — must
// fall inside the host's L1 read projection. A field the authorization pruned
// (write_only / sensitive tier, or field-security's D2 crop) makes the metric
// unprojectable: an error diagnostic, never a silent degradation and never an
// empty cell.
//
// The check runs at L1 on purpose (RFC §10 rejected-an-alternative 1): L4
// runs after Lower, when the field is already trimmed and there is nowhere
// left to report it. Authorization projection is DP layer 1's own job.
func reportingL1Diags(cap *capir.Document, proj *Projection) []diagnostic.Diagnostic {
	var diags []diagnostic.Diagnostic
	for i := range cap.Entities {
		ec := &cap.Entities[i]
		rep := ec.Reporting
		if rep == nil {
			continue
		}
		in := inputFor(cap, ec.Entity)
		if in == nil {
			continue
		}
		trimmed := l1TrimmedSet(cap, proj, ec.Entity)
		readable := readableFieldTypes(in, trimmed)

		for _, m := range rep.Metrics {
			loc := fmt.Sprintf("entity %s: reporting metric %s", ec.Entity, m.Name)
			if m.Field != "" && trimmed[m.Field] {
				diags = append(diags, rpt028(loc,
					fmt.Sprintf("metric field %q is pruned at DP layer 1 (write-only, sensitive, or authorization-cropped); the metric cannot be projected", m.Field)))
			}
			if df := m.DateField; df != "" && df != "created_at" && df != "updated_at" && trimmed[df] {
				diags = append(diags, rpt028(loc,
					fmt.Sprintf("date_field %q is pruned at DP layer 1; the metric cannot be projected", df)))
			}
			for j, f := range m.Filter {
				if trimmed[f.Field] {
					diags = append(diags, rpt028(loc,
						fmt.Sprintf("filter[%d] field %q is pruned at DP layer 1; the metric cannot be projected", j, f.Field)))
				}
			}
			if m.Expression != "" {
				// Expand already CEL-checked the expression against every
				// declared host field; re-checking against only the
				// L1-readable fields isolates the pruned identifiers — a
				// reference failure here is exactly an authorization prune.
				if err := expression.Check(m.Expression, readable, expression.TypeInt); err != nil {
					diags = append(diags, rpt028(loc,
						fmt.Sprintf("expression references a field outside the L1 read projection: %v", err)))
				}
			}
		}

		for _, d := range rep.Dimensions {
			loc := fmt.Sprintf("entity %s: reporting dimension %s", ec.Entity, d.Name)
			if d.Via != "" {
				// The grouping field lives on the via target; its L1 belongs
				// to that entity. Resolve the dotted chain through the input
				// contract (the lowering re-resolves it and errors on a
				// broken chain; here a chain that does not resolve has
				// nothing to check).
				if term, ok := viaTerminalEntity(cap, ec.Entity, d.Via); ok && trimmedForEntity(cap, proj, term)[d.Field] {
					diags = append(diags, rpt028(loc,
						fmt.Sprintf("grouping field %q on the via target %q is pruned at DP layer 1; the metric cannot be projected", d.Field, term)))
				}
				continue
			}
			if trimmed[d.Field] {
				diags = append(diags, rpt028(loc,
					fmt.Sprintf("grouping field %q is pruned at DP layer 1 (write-only, sensitive, or authorization-cropped); the metric cannot be projected", d.Field)))
			}
		}
	}
	sort.Slice(diags, func(i, j int) bool { return diags[i].Location < diags[j].Location })
	return diags
}

// rpt028 builds the PAT-RPT-028 diagnostic.
func rpt028(location, message string) diagnostic.Diagnostic {
	return diagnostic.Diagnostic{
		Code:     "PAT-RPT-028",
		Severity: diagnostic.SeverityError,
		Message:  message,
		Location: location,
	}
}

// l1TrimmedSet is one entity's L1 prune record: the D2-cropped fields plus
// the visibility tiers (write_only / sensitive never enter a key set). The
// same trim the L2 baseline applies, asked as a membership question.
func l1TrimmedSet(cap *capir.Document, proj *Projection, entity string) map[string]bool {
	return trimmedForEntity(cap, proj, entity)
}

func trimmedForEntity(cap *capir.Document, proj *Projection, entity string) map[string]bool {
	trimmed := map[string]bool{}
	for name := range proj.CroppedSet(entity) {
		trimmed[name] = true
	}
	in := inputFor(cap, entity)
	if in == nil {
		return trimmed
	}
	for j := range in.Fields {
		f := &in.Fields[j]
		if f.WriteOnly || f.Sensitive {
			trimmed[f.Name] = true
		}
	}
	return trimmed
}

// readableFieldTypes maps the L1-readable host fields onto the CEL type
// vocabulary for the expression identifier check. Mirrors the pattern's
// own mapping (numeric composites read as int); only membership matters
// here, not the type judgment.
func readableFieldTypes(in *capir.EntityInput, trimmed map[string]bool) map[string]expression.Type {
	out := map[string]expression.Type{}
	for j := range in.Fields {
		f := &in.Fields[j]
		if trimmed[f.Name] {
			continue
		}
		switch f.Type {
		case "integer", "bigint", "decimal", "money", "quantity", "reference":
			out[f.Name] = expression.TypeInt
		case "boolean":
			out[f.Name] = expression.TypeBool
		default:
			out[f.Name] = expression.TypeString
		}
	}
	return out
}

// viaTerminalEntity walks a dotted via chain through the input contract and
// returns the entity the chain lands on. The first hop was validated against
// the host at Expand; later hops resolve exactly as the lowering's do.
func viaTerminalEntity(cap *capir.Document, entity, via string) (string, bool) {
	cur := entity
	for _, hop := range strings.Split(via, ".") {
		in := inputFor(cap, cur)
		if in == nil {
			return "", false
		}
		f := fieldByName(in, hop)
		if f == nil || f.Reference == nil {
			return "", false
		}
		cur = f.Reference.Target
	}
	return cur, true
}
