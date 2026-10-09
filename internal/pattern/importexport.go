package pattern

import (
	"fmt"

	"github.com/Alan/SoftwareCompiler/internal/capir"
)

// ImportExportPattern projects import/export capabilities onto the host entity.
// Static contract (docs/patterns/import-export.md; schema-prep D7/D8/D10):
//   - directions ⊆ {import, export}, non-empty (default both) (PAT-002)
//   - import ⇒ match_on non-empty and resolving on the host (PAT-002)
//   - fields (exchange set) resolve on the host (PAT-002)
//   - formats_ceiling ⊆ {interchange, document};
//     write_modes_ceiling ⊆ {create, update, upsert, sync} (PAT-002)
type ImportExportPattern struct{}

func (ImportExportPattern) Name() string { return "import-export" }

type importExportConfig struct {
	Directions        []string                 `json:"directions"`
	MatchOn           []string                 `json:"match_on"`
	Fields            []string                 `json:"fields"`
	FormatsCeiling    []string                 `json:"formats_ceiling"`
	WriteModesCeiling []string                 `json:"write_modes_ceiling"`
	Export            *capir.ExportDeclaration `json:"export"`
}

func (ImportExportPattern) Expand(ctx ExpandContext) (capir.EntityCapabilities, error) {
	var cfg importExportConfig
	if err := decodeParams("import-export", ctx.Params, &cfg); err != nil {
		return capir.EntityCapabilities{}, err
	}
	e := ctx.Entity.Name

	directions := cfg.Directions
	if len(directions) == 0 {
		directions = []string{"import", "export"}
	}
	hasImport := false
	for _, d := range directions {
		switch d {
		case "import":
			hasImport = true
		case "export":
		default:
			return capir.EntityCapabilities{}, patternDiagnostic("import-export", e, "PAT-002",
				fmt.Sprintf("import-export direction %q is not import|export", d))
		}
	}

	if hasImport {
		if len(cfg.MatchOn) == 0 {
			return capir.EntityCapabilities{}, patternDiagnostic("import-export", e, "PAT-002",
				"import-export requires match_on when directions include import")
		}
	}
	for _, m := range cfg.MatchOn {
		if !hasHostField(ctx.Entity.Fields, m) {
			return capir.EntityCapabilities{}, patternDiagnostic("import-export", e, "PAT-002",
				fmt.Sprintf("import-export match_on %q does not exist on the host", m))
		}
	}
	for _, f := range cfg.Fields {
		if !hasHostField(ctx.Entity.Fields, f) {
			return capir.EntityCapabilities{}, patternDiagnostic("import-export", e, "PAT-002",
				fmt.Sprintf("import-export fields %q does not exist on the host", f))
		}
	}
	for _, f := range cfg.FormatsCeiling {
		if f != "interchange" && f != "document" {
			return capir.EntityCapabilities{}, patternDiagnostic("import-export", e, "PAT-002",
				fmt.Sprintf("import-export formats_ceiling %q is not interchange|document", f))
		}
	}
	knownModes := map[string]bool{"create": true, "update": true, "upsert": true, "sync": true}
	for _, m := range cfg.WriteModesCeiling {
		if !knownModes[m] {
			return capir.EntityCapabilities{}, patternDiagnostic("import-export", e, "PAT-002",
				fmt.Sprintf("import-export write_modes_ceiling %q is not one of create|update|upsert|sync", m))
		}
	}

	// The export projection's own shape (S5-B, RFC-0019 §6/§7): a declared
	// export block is validated against the host fields here, so every
	// CAP-side failure names the declaration, not the artifact.
	hasExport := false
	for _, d := range directions {
		if d == "export" {
			hasExport = true
		}
	}
	if cfg.Export != nil {
		if !hasExport {
			return capir.EntityCapabilities{}, patternDiagnostic("import-export", e, "CAP-019",
				fmt.Sprintf("import-export declares an export block but directions exclude export"))
		}
		if err := validateExportDeclaration(cfg.Export, ctx.Entity, cfg.FormatsCeiling); err != nil {
			return capir.EntityCapabilities{}, err
		}
	}

	return capir.EntityCapabilities{
		Entity:   e,
		Patterns: []string{"import-export"},
		ImportExport: &capir.ImportExportCapabilities{
			Directions:        directions,
			MatchOn:           cfg.MatchOn,
			Fields:            cfg.Fields,
			FormatsCeiling:    cfg.FormatsCeiling,
			WriteModesCeiling: cfg.WriteModesCeiling,
			StreamExport:      true, // server-side streaming by default for modern I/O
			Export:            cfg.Export,
		},
	}, nil
}

// validateExportDeclaration checks the export block against the host (RFC-0019
// §6): format closed set + ceiling family (CAP-019), column resolution
// (CAP-015), filter resolution (CAP-016), and the time-window anchor shape
// (CAP-019). The named-range reference (CAP-022) is checked at the lowering,
// which is where the reporting capability's declared ranges are available —
// re-parsing the sibling pattern's params here would be a second authority.
func validateExportDeclaration(d *capir.ExportDeclaration, host HostEntity, ceiling []string) error {
	if d.Format != "csv" && d.Format != "xlsx" {
		return patternDiagnostic("import-export", host.Name, "CAP-019",
			fmt.Sprintf("export format %q is not csv|xlsx", d.Format))
	}
	// The format must fall inside the declared ceiling family (csv/xlsx are
	// interchange formats); an undeclared ceiling admits every family.
	if len(ceiling) > 0 {
		ok := false
		for _, f := range ceiling {
			if f == "interchange" {
				ok = true
			}
		}
		if !ok {
			return patternDiagnostic("import-export", host.Name, "CAP-019",
				fmt.Sprintf("export format %q is outside the declared formats_ceiling (interchange)", d.Format))
		}
	}
	for _, c := range d.Columns {
		if !hasHostField(host.Fields, c) {
			return patternDiagnostic("import-export", host.Name, "CAP-015",
				fmt.Sprintf("export column %q does not resolve to a host field", c))
		}
	}
	for _, f := range d.Filters {
		if !hasHostField(host.Fields, f) {
			return patternDiagnostic("import-export", host.Name, "CAP-016",
				fmt.Sprintf("export filter %q does not resolve to a host field", f))
		}
	}
	if d.Scope != nil && d.Scope.Range != nil {
		r := d.Scope.Range
		if !temporalFieldTypes[hostFieldType(host, r.Field)] && !systemDateFields[r.Field] {
			return patternDiagnostic("import-export", host.Name, "CAP-019",
				fmt.Sprintf("export scope.range.field %q is not a date/datetime field (BIR 0.3 has no date/datetime type; managed timestamps are accepted)", r.Field))
		}
	}
	return nil
}

// hostFieldType returns the declared type of one host field, "" when absent.
func hostFieldType(host HostEntity, name string) string {
	for _, f := range host.Fields {
		if f.Name == name {
			return f.Type
		}
	}
	return ""
}
