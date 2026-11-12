package pattern

import (
	"reflect"
	"sort"
	"strings"
)

// GoParamSource describes where a pattern's accepted parameter keys come from.
type GoParamSource struct {
	Typ    reflect.Type
	Manual []string
}

// goConfigTypes covers every pattern expander that accepts parameters.
var goConfigTypes = map[string]GoParamSource{
	"approval":               {Typ: reflect.TypeOf(approvalParams{})},
	"attachment":             {Typ: reflect.TypeOf(attachmentConfig{})},
	"audit-log":              {Typ: reflect.TypeOf(auditLogConfig{})},
	"crud-behaviors":         {Typ: reflect.TypeOf(crudBehaviorsConfig{})},
	"document-flow":          {Typ: reflect.TypeOf(documentFlowConfig{})},
	"field-security":         {Typ: reflect.TypeOf(fieldSecurityConfig{})},
	"import-export":          {Typ: reflect.TypeOf(importExportConfig{})},
	"ledger":                 {Typ: reflect.TypeOf(ledgerConfig{})},
	"lifecycle":              {Typ: reflect.TypeOf(lifecycleConfig{})},
	"master-detail":          {Typ: reflect.TypeOf(masterDetailConfig{})},
	"multi-company":          {Typ: reflect.TypeOf(multiCompanyConfig{})},
	"notification":           {Typ: reflect.TypeOf(notificationConfig{})},
	"org-scope":              {Typ: reflect.TypeOf(orgScopeConfig{})},
	"ownership":              {Typ: reflect.TypeOf(ownershipConfig{})},
	"permission-propagation": {Typ: reflect.TypeOf(propagationConfig{})},
	"rbac":                   {Typ: reflect.TypeOf(rbacConfig{})},
	"reporting":              {Typ: reflect.TypeOf(reportConfig{})},
	"search":                 {Typ: reflect.TypeOf(searchConfig{})},
	"sequence":               {Typ: reflect.TypeOf(sequenceConfig{})},
	"snapshot":               {Typ: reflect.TypeOf(snapshotConfig{})},
	"tree":                   {Typ: reflect.TypeOf(treeConfig{})},
	"webhook":                {Typ: reflect.TypeOf(webhookConfig{})},
	"lookup":                 {Manual: []string{"display_field", "on_delete", "sentinel_field", "sort_field", "allow_inactive", "filter", "display_i18n", "code_field"}},
	"validation":             {Manual: []string{"unique_constraint", "range_check", "format_pattern", "cross_field_dependency", "enum_check"}},
	"crud":                   {Typ: reflect.TypeOf(crudConfig{})},
}

// ParamSurface returns the parameter keys decodeParams accepts for name.
func ParamSurface(name string) ([]string, bool) {
	src, ok := goConfigTypes[name]
	if !ok {
		return nil, false
	}
	keys := map[string]bool{}
	if src.Typ != nil {
		for _, k := range structKeys(src.Typ) {
			keys[k] = true
		}
	}
	for _, k := range src.Manual {
		keys[k] = true
	}
	out := make([]string, 0, len(keys))
	for k := range keys {
		out = append(out, k)
	}
	sort.Strings(out)
	return out, true
}

// structKeys reflects json/yaml tags on a params struct (same path as decodeParams).
func structKeys(typ reflect.Type) []string {
	var keys []string
	for i := 0; i < typ.NumField(); i++ {
		f := typ.Field(i)
		if f.PkgPath != "" {
			continue
		}
		tag := f.Tag.Get("json")
		if tag == "" {
			tag = f.Tag.Get("yaml")
		}
		if tag == "" {
			keys = append(keys, strings.ToLower(f.Name))
			continue
		}
		name := splitTag(tag)
		if name != "" && name != "-" {
			keys = append(keys, name)
		}
	}
	return keys
}

func splitTag(tag string) string {
	for i := 0; i < len(tag); i++ {
		if tag[i] == ',' {
			return tag[:i]
		}
	}
	return tag
}
