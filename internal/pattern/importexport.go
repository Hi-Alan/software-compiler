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
	Directions        []string `json:"directions"`
	MatchOn           []string `json:"match_on"`
	Fields            []string `json:"fields"`
	FormatsCeiling    []string `json:"formats_ceiling"`
	WriteModesCeiling []string `json:"write_modes_ceiling"`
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

	return capir.EntityCapabilities{
		Entity:     e,
		Patterns:   []string{"import-export"},
		ImportExport: &capir.ImportExportCapabilities{
			Directions:        directions,
			MatchOn:           cfg.MatchOn,
			Fields:            cfg.Fields,
			FormatsCeiling:    cfg.FormatsCeiling,
			WriteModesCeiling: cfg.WriteModesCeiling,
			StreamExport:      true, // server-side streaming by default for modern I/O
		},
	}, nil
}
