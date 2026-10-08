package pass

import (
	"sort"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/capir"
)

// documentFlowMappings snapshots v1's field matching for declared preserved
// collections. This compatibility adapter is deliberately in the front half;
// new lower cannot branch on domain field names. The v1 fallback to invented
// product/qty fields is not copied: every recorded pair must actually exist.
func documentFlowMappings(doc *bir.Document) []capir.DeriveMapping {
	entities := map[string]bir.Entity{}
	for _, e := range doc.Entities {
		entities[e.Name] = e
	}
	seen := map[string]bool{}
	var out []capir.DeriveMapping
	for _, target := range doc.Entities {
		for _, p := range target.Patterns {
			if p.Name != "document-flow" {
				continue
			}
			from, _ := p.Params["from"].(string)
			source, ok := entities[from]
			if !ok {
				continue
			}
			for _, sr := range source.Relations {
				if sr.Type != "collection" {
					continue
				}
				for _, tr := range target.Relations {
					if tr.Type != "collection" || tr.Name != sr.Name {
						continue
					}
					key := sr.Target + "/" + tr.Target
					if seen[key] {
						continue
					}
					seen[key] = true
					sl, sok := entities[sr.Target]
					tl, tok := entities[tr.Target]
					if !sok || !tok {
						continue
					}
					m := capir.DeriveMapping{SourceEntity: sl.Name, TargetEntity: tl.Name}
					pairs := lineFieldMap(sl, tl)
					keys := make([]string, 0, len(pairs))
					for name := range pairs {
						keys = append(keys, name)
					}
					sort.Strings(keys)
					for _, name := range keys {
						if findField(sl, name) == nil || findField(tl, pairs[name]) == nil {
							continue
						}
						f := capir.DeriveFieldMapping{SourceField: name, TargetField: pairs[name]}
						if name != pairs[name] {
							f.Compatibility = "v1-document-flow-field-alias"
						}
						m.Fields = append(m.Fields, f)
					}
					out = append(out, m)
				}
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].SourceEntity != out[j].SourceEntity {
			return out[i].SourceEntity < out[j].SourceEntity
		}
		return out[i].TargetEntity < out[j].TargetEntity
	})
	return out
}
