package pass

import (
	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

func attachMultiCompanyPartitions(
	backend *tir.BackendIR,
	capDoc *capir.Document,
	enr *Enrichment,
) {
	capByEntity := map[string]capir.EntityCapabilities{}
	for _, ec := range capDoc.Entities {
		capByEntity[ec.Entity] = ec
	}
	for i := range backend.Endpoints {
		ec, ok := capByEntity[backend.Endpoints[i].Resource]
		if !ok || ec.MultiCompany == nil {
			continue
		}
		mc := ec.MultiCompany
		if mc.SharedDefinition {
			backend.Endpoints[i].MultiCompany = &tir.MultiCompanyPolicy{
				SharedDefinition: true,
			}
			continue
		}
		var fields, cols []string
		for _, dim := range mc.PartitionDimensions {
			fields = append(fields, dim)
			cols = append(cols, enr.ColumnFor(ec.Entity, dim))
		}
		primary := ""
		if len(cols) > 0 {
			primary = cols[0]
		}
		backend.Endpoints[i].MultiCompany = &tir.MultiCompanyPolicy{
			Partitioned:            true,
			PartitionFields:        fields,
			PartitionColumns:       cols,
			PrimaryPartitionColumn: primary,
			InjectOnCreate:         true,
		}
	}
}
