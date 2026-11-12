package metamodel

import (
	"reflect"
	"sort"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/patternref"
	"github.com/Alan/SoftwareCompiler/internal/presentation"
	"github.com/Alan/SoftwareCompiler/internal/prespec"
	"gopkg.in/yaml.v3"
)

// DocumentSchema is one editable document descriptor consumed by the Web UI.
// The schema node uses the small, target-neutral vocabulary the generic
// SchemaForm understands: object, array, map, string, integer, number,
// boolean, enum, ref, any. It is derived from the runtime Go types, never
// hand-copied, so adding a field to a struct immediately makes it editable.
type DocumentSchema struct {
	ID     string         `json:"id"`
	Label  string         `json:"label"`
	Schema map[string]any `json:"schema"`
}

// BIRSchema returns the Business IR document schema derived from bir.Document.
func BIRSchema() map[string]any {
	return BIRSchemaWith(DefaultSources(""))
}

// BIRSchemaWith returns the BIR schema; sources are reserved for document
// vocabulary that also participates in application-level declarations.
func BIRSchemaWith(_ Sources) map[string]any {
	return schemaFor(reflect.TypeOf(bir.Document{}), map[string]enumSpec{
		"Document.version":       {Values: birVersions()},
		"Field.type":             {Values: fieldTypes()},
		"Field.strength":         {Values: []string{"lookup", "master_detail"}},
		"Field.on_delete":        {Values: []string{"restrict", "set_null", "cascade", "reparent"}},
		"Relation.type":          {Values: []string{"collection"}},
		"Relation.strength":      {Values: []string{"lookup", "master_detail"}},
		"Relation.on_delete":     {Values: []string{"restrict", "set_null", "cascade", "reparent"}},
		"Constraint.kind":        {Values: []string{"validation", "invariant", "precondition"}},
		"ConstraintPredicate.op": {Values: []string{"is_empty", "is_not_empty", "equals", "not_equals", "is_true", "is_false", "one_of", "ref_is_sentinel", "greater_than", "less_than"}},
		"ActionDecl.kind":        {Values: []string{"command"}},
		"ActionEffect.mode":      {Values: []string{"sync"}},
		"ActionBinding.from":     {Values: []string{"path", "body", "subject", "selection"}},
		"ActionAccumulate.op":    {Values: []string{"add"}},
		"Capability.kind":        {Values: []string{"service"}},
		"Capability.usable_in":   {Values: []string{"action_effect"}},
		"ServiceParam.type":      {Values: fieldTypes()},
	})
}

// PSSchema returns the Presentation Spec schema derived from prespec types.
func PSSchema() map[string]any {
	return PSSchemaWith(DefaultSources(""))
}

// PSSchemaWith derives the PS schema and folds declarative layout/interaction
// asset vocabularies into the relevant enum fields. The executable closed set
// remains the Go/presentation authority; this table only makes an asset's
// declared values visible to the editor.
func PSSchemaWith(sources Sources) map[string]any {
	enums := map[string]enumSpec{
		"View.kind":               {Values: []string{"list", "form", "api"}},
		"View.mode":               {Values: []string{"create", "edit"}},
		"ColSpec.emphasis":        {Values: []string{"primary", "secondary", "muted", "status"}},
		"InteractionEntry.kind":   {Values: interactKindsFrom(sources)},
		"InteractionEntry.effect": {Values: interactEffectsFrom(sources)},
		"ClosedPredicate.op":      {Values: []string{"is_empty", "is_not_empty", "equals", "not_equals", "is_true", "is_false", "one_of", "ref_is_sentinel", "greater_than", "less_than"}},
	}
	if modes := layoutValues(sources, "layout_modes"); len(modes) > 0 {
		enums["LayoutDecl.mode"] = enumSpec{Values: modes}
	}
	if arranges := layoutValues(sources, "arranges"); len(arranges) > 0 {
		enums["LayoutArrange.arrange"] = enumSpec{Values: arranges}
	}
	if kinds := layoutValues(sources, "block_kinds"); len(kinds) > 0 {
		enums["LayoutBlock.kind"] = enumSpec{Values: kinds}
	}
	if positions := layoutValues(sources, "legacy_positions"); len(positions) > 0 {
		enums["LayoutBlock.position"] = enumSpec{Values: positions}
	}
	return schemaFor(reflect.TypeOf(prespec.Spec{}), enums)
}

func interactKindsFrom(sources Sources) []string {
	out := interactKinds()
	for _, asset := range interactAssets(sources) {
		for _, key := range []string{"rule_bound_kinds", "pure_presentation_kinds", "business_layer_kinds"} {
			appendUniqueStrings(&out, stringValues(asset.Data[key]))
		}
	}
	sort.Strings(out)
	return out
}

func interactEffectsFrom(sources Sources) []string {
	out := []string{"disable", "reveal", "hide", "require", "confirm"}
	for _, asset := range interactAssets(sources) {
		appendUniqueStrings(&out, stringValues(asset.Data["rule_bound_effects"]))
	}
	sort.Strings(out)
	return out
}

func layoutValues(sources Sources, key string) []string {
	var out []string
	for _, asset := range layoutAssets(sources) {
		appendUniqueStrings(&out, stringValues(asset.Data[key]))
	}
	sort.Strings(out)
	return out
}

// DocumentSchemas returns both editable documents in stable order.
func DocumentSchemas() []DocumentSchema {
	return DocumentSchemasFrom(DefaultSources(""))
}

// DocumentSchemasFrom returns both schemas with the supplied asset roots.
func DocumentSchemasFrom(sources Sources) []DocumentSchema {
	return []DocumentSchema{
		{ID: "bir", Label: "Business IR", Schema: BIRSchemaWith(sources)},
		{ID: "ps", Label: "Presentation Spec", Schema: PSSchemaWith(sources)},
	}
}

type enumSpec struct {
	Values []string
}

var anyFieldTypes = map[reflect.Type]bool{
	reflect.TypeOf(patternref.PatternRef{}):     true,
	reflect.TypeOf(prespec.LayoutSlot{}):        true,
	reflect.TypeOf(prespec.LayoutArrangeItem{}): true,
	reflect.TypeOf(yaml.Node{}):                 true,
}

func schemaFor(t reflect.Type, enums map[string]enumSpec) map[string]any {
	cache := map[string]map[string]any{}
	return schemaNode(t, enums, cache, 0)
}

func schemaNode(t reflect.Type, enums map[string]enumSpec, cache map[string]map[string]any, depth int) map[string]any {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t == reflect.TypeOf(patternref.PatternRef{}) {
		return map[string]any{"type": "pattern_ref", "title": "Pattern reference"}
	}
	if anyFieldTypes[t] || depth > 12 {
		return map[string]any{"type": "any"}
	}
	switch t.Kind() {
	case reflect.Interface:
		return map[string]any{"type": "any"}
	case reflect.String:
		return map[string]any{"type": "string"}
	case reflect.Bool:
		return map[string]any{"type": "boolean"}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return map[string]any{"type": "integer"}
	case reflect.Float32, reflect.Float64:
		return map[string]any{"type": "number"}
	case reflect.Slice, reflect.Array:
		return map[string]any{"type": "array", "items": schemaNode(t.Elem(), enums, cache, depth+1)}
	case reflect.Map:
		out := map[string]any{"type": "map"}
		value := schemaNode(t.Elem(), enums, cache, depth+1)
		if value["type"] != "any" {
			out["additionalProperties"] = value
		} else {
			out["additionalProperties"] = true
		}
		return out
	case reflect.Struct:
		key := t.String()
		if cached, ok := cache[key]; ok {
			return cached
		}
		out := map[string]any{"type": "object", "properties": map[string]any{}, "additionalProperties": true}
		cache[key] = out
		props := map[string]any{}
		var required []string
		for i := 0; i < t.NumField(); i++ {
			field := t.Field(i)
			if field.PkgPath != "" {
				continue
			}
			name, omitempty, skip := yamlFieldName(field)
			if skip || name == "" {
				continue
			}
			node := schemaNode(field.Type, enums, cache, depth+1)
			if spec, ok := enums[t.Name()+"."+name]; ok && len(spec.Values) > 0 {
				node = map[string]any{"type": "enum", "enum": spec.Values}
			}
			node["title"] = humanize(name)
			props[name] = node
			if !omitempty && !isOptionalKind(field.Type) {
				required = append(required, name)
			}
		}
		sort.Strings(required)
		out["properties"] = props
		if len(required) > 0 {
			out["required"] = required
		}
		return out
	default:
		return map[string]any{"type": "any"}
	}
}

func isOptionalKind(t reflect.Type) bool {
	for t.Kind() == reflect.Pointer {
		return true
	}
	return t.Kind() == reflect.Interface
}

func yamlFieldName(field reflect.StructField) (name string, omitempty, skip bool) {
	tag := field.Tag.Get("yaml")
	if tag == "-" {
		return "", false, true
	}
	parts := strings.Split(tag, ",")
	name = parts[0]
	if name == "" {
		name = strings.ToLower(field.Name)
	}
	for _, part := range parts[1:] {
		if part == "omitempty" {
			omitempty = true
		}
	}
	return name, omitempty, false
}

func humanize(key string) string {
	key = strings.ReplaceAll(key, "_", " ")
	if key == "" {
		return key
	}
	return strings.ToUpper(key[:1]) + key[1:]
}

func fieldTypes() []string {
	specs := bir.FieldTypeSpecs()
	out := make([]string, 0, len(specs))
	for _, spec := range specs {
		out = append(out, spec.Name)
	}
	sort.Strings(out)
	return out
}

func birVersions() []string {
	out := make([]string, 0)
	for v := range bir.SupportedBIRVersions() {
		out = append(out, v)
	}
	sort.Strings(out)
	return out
}

func interactKinds() []string {
	// Keep the schema free of a second closed set: presentation owns the
	// executable list. The call is cheap and makes a new kind appear here.
	return presentation.AllInteractKinds()
}
