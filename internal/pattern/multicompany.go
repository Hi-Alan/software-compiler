package pattern

import (
	"fmt"

	"github.com/Alan/SoftwareCompiler/internal/capir"
)

// MultiCompanyPattern is a validation-only expander for the multi-company
// pattern. Static contract (docs/patterns/multi-company.md; schema-prep D16):
//   - dimensions non-empty; each resolves on the host as a reference (PAT-003)
//     and is required / non-null (PAT-002) — null-value record-level mixing
//     is Unspecified and not representable
//   - cross_partition ∈ {none, read_all, declared_pairs} (PAT-002);
//     read_all/declared_pairs semantics remain Unspecified this draft
//   - dimension fields must not be claimed by master-detail (PAT-CONFLICT-001)
//
// The check_company reference-consistency invariant (D16④) spans entities
// and runs at document level (internal/bir cross-entity validation).
type MultiCompanyPattern struct{}

func (MultiCompanyPattern) Name() string { return "multi-company" }

type multiCompanyConfig struct {
	Dimensions        []string `json:"dimensions"`
	SharedDefinitions *bool    `json:"shared_definitions"`
	CrossPartition    string   `json:"cross_partition"`
}

func (MultiCompanyPattern) Expand(ctx ExpandContext) (capir.EntityCapabilities, error) {
	var cfg multiCompanyConfig
	if err := decodeParams("multi-company", ctx.Params, &cfg); err != nil {
		return capir.EntityCapabilities{}, err
	}
	e := ctx.Entity.Name

	dims := cfg.Dimensions
	if len(dims) == 0 {
		dims = []string{"company"}
	}
	for _, d := range dims {
		f, ok := hostFieldByName(ctx.Entity.Fields, d)
		if !ok || f.Type != "reference" {
			return capir.EntityCapabilities{}, patternDiagnostic("multi-company", e, "PAT-003",
				fmt.Sprintf("multi-company dimension %q does not resolve as a reference on the host", d))
		}
		if !f.Required {
			return capir.EntityCapabilities{}, patternDiagnostic("multi-company", e, "PAT-002",
				fmt.Sprintf("multi-company dimension %q must be required (null partition values are not representable this draft)", d))
		}
		for _, rel := range ctx.Entity.Relations {
			if rel.Name == d && rel.Strength == "master_detail" {
				return capir.EntityCapabilities{}, patternDiagnostic("multi-company", e, "PAT-CONFLICT-001",
					fmt.Sprintf("multi-company dimension %q is claimed as a master-detail relation", d))
			}
		}
	}

	switch cfg.CrossPartition {
	case "", "none", "read_all", "declared_pairs":
	default:
		return capir.EntityCapabilities{}, patternDiagnostic("multi-company", e, "PAT-002",
			fmt.Sprintf("multi-company cross_partition %q is not one of none|read_all|declared_pairs", cfg.CrossPartition))
	}

	return capir.EntityCapabilities{
		Entity: e,
		MultiCompany: &capir.MultiCompanyCapabilities{
			PartitionDimensions: dims,
			SharedDefinition:    boolOrFalse(cfg.SharedDefinitions),
			CrossPartition:      cfg.CrossPartition,
		},
	}, nil
}
