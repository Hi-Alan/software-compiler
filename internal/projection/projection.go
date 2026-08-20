// Package projection materializes the Data Projection (DP) derived
// intermediate state from the Presentation Spec's declared information
// requirements. DP answers "what information is needed", orthogonal to
// Presentation's "how it is presented" (see theory/DATA-PROJECTION.md).
//
// DP is a compiler-internal contract, sibling to Capability IR: it is derived
// deterministically from the PS consumption set, intersected with the BIR
// authorization set (field-security readable_by), and Lowered into the
// Backend IR resource shape. It is never a business source and never a
// security boundary.
package projection

import (
	"fmt"
	"sort"

	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/presentation"
	"github.com/Alan/SoftwareCompiler/internal/trace"
)

// Version is the DP document version emitted by this compiler.
const Version = "0.1"

// Projection is the serializable DP intermediate state. It records, per view,
// the declared consumption set and the authorization-cropped result.
type Projection struct {
	Version string          `yaml:"version"`
	Views   []ProjectedView `yaml:"views"`
}

// ProjectedView is one view's projection: its consumption set (Fields), the
// fields retained after authorization (Granted), and the fields cropped away
// (Cropped).
type ProjectedView struct {
	ID     string        `yaml:"id"`
	Entity string        `yaml:"entity"`
	Kind   string        `yaml:"kind"` // list | form
	Fields []string      `yaml:"fields"` // consumption set (PS-declared)
	Granted []string     `yaml:"granted,omitempty"`
	Cropped []CroppedField `yaml:"cropped,omitempty"`
}

// CroppedField records a field removed from the projection by authorization.
type CroppedField struct {
	Field  string `yaml:"field"`
	Reason string `yaml:"reason"` // authorization
}

// Grants maps an entity to the set of authorization-restricted field names
// (field-security readable_by). A field present in this set is restricted;
// any field absent is visible to all roles.
type Grants map[string][]string

// KnownFields maps entity -> set of existing field names. Used to validate
// that the PS consumption set references declared BIR symbols.
type KnownFields map[string]map[string]bool

// Derive materializes the DP from the Presentation Spec consumption set and
// the field-security authorization set.
//
// PRES-PROJ-001: a restricted field (declared readable_by) is requested by the
// PS consumption set — the compiler cannot safely project it into the default
// resource shape (that would be a "hide the column, still return full data"
// security illusion).
//
// PRES-PROJ-002: a field consumed by the PS does not exist on the target
// entity (self-contained symbol check), or an emphasis targets a column not in
// the view's declared column set (reserved for future view-level emphasis).
func Derive(ps *presentation.Spec, grants Grants, known KnownFields) (*Projection, []diagnostic.Diagnostic) {
	proj := &Projection{Version: Version}
	if ps == nil {
		return proj, nil
	}

	var diags []diagnostic.Diagnostic
	for _, view := range ps.Views {
		consumption := viewConsumptionSet(view)

		restricted := grants[view.Entity]
		restrictedSet := toSet(restricted)

		pv := ProjectedView{
			ID:     view.ID,
			Entity: view.Entity,
			Kind:   view.Kind,
			Fields: append([]string(nil), consumption...),
		}

		entityFields, entityKnown := known[view.Entity]
		for _, field := range consumption {
			// Validate the field exists on the entity when the symbol table is
			// available. PRES-002 in the presentation package already covers
			// this; keep DP self-contained for its own contract.
			if entityKnown && !entityFields[field] {
				diags = append(diags, diagnostic.Diagnostic{
					Code:     "PRES-PROJ-002",
					Severity: diagnostic.SeverityError,
					Message:  fmt.Sprintf("view %q consumes field %q not declared on entity %q", view.ID, field, view.Entity),
					Location: view.ID,
					Source:   viewSource(view.ID),
				})
				continue
			}
			if restrictedSet[field] {
				diags = append(diags, diagnostic.Diagnostic{
					Code:     "PRES-PROJ-001",
					Severity: diagnostic.SeverityError,
					Message:  fmt.Sprintf("view %q requests restricted field %q (field-security readable_by); it cannot be projected into the default resource shape", view.ID, field),
					Location: view.ID,
					Source:   viewSource(view.ID),
				})
				pv.Cropped = append(pv.Cropped, CroppedField{Field: field, Reason: "authorization"})
				continue
			}
			pv.Granted = append(pv.Granted, field)
		}

		// PRES-PROJ-002: emphasis on a column name outside the view's declared
		// column set. In the current schema emphasis is a column property, so
		// its name is always declared; this guard reserves the diagnostic for
		// future view-level emphasis declarations (RFC-0010 §6.3).
		columnNames := columnNameSet(view)
		for _, col := range view.Columns {
			if col.Emphasis == "" {
				continue
			}
			if !columnNames[col.Name] {
				diags = append(diags, diagnostic.Diagnostic{
					Code:     "PRES-PROJ-002",
					Severity: diagnostic.SeverityError,
					Message:  fmt.Sprintf("view %q emphasizes column %q which is not part of the declared column set", view.ID, col.Name),
					Location: view.ID,
					Source:   viewSource(view.ID),
				})
			}
		}

		proj.Views = append(proj.Views, pv)
	}

	sortDiagnostics(diags)
	return proj, diags
}

// viewConsumptionSet returns the sorted set of BIR fields a view consumes:
// form views consume Fields; list views consume column names plus the parts of
// composed columns.
func viewConsumptionSet(view presentation.View) []string {
	set := map[string]bool{}
	if view.Kind == "form" {
		for _, f := range view.Fields {
			set[f] = true
		}
	} else {
		for _, col := range view.Columns {
			if col.Kind == "compose" {
				for _, part := range col.Parts {
					set[part] = true
				}
				continue
			}
			set[col.Name] = true
		}
	}
	return sortedKeys(set)
}

// columnNameSet returns the set of column names declared by a view (including
// composed columns). Used by PRES-PROJ-002 to verify emphasis targets.
func columnNameSet(view presentation.View) map[string]bool {
	set := make(map[string]bool, len(view.Columns))
	for _, col := range view.Columns {
		set[col.Name] = true
	}
	return set
}

func toSet(list []string) map[string]bool {
	set := make(map[string]bool, len(list))
	for _, s := range list {
		set[s] = true
	}
	return set
}

func sortedKeys(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func sortDiagnostics(diags []diagnostic.Diagnostic) {
	sort.SliceStable(diags, func(i, j int) bool {
		if diags[i].Code != diags[j].Code {
			return diags[i].Code < diags[j].Code
		}
		return diags[i].Location < diags[j].Location
	})
}

func viewSource(viewID string) *trace.SourceRef {
	return &trace.SourceRef{Document: "presentation.yaml", Element: "Presentation." + viewID}
}
