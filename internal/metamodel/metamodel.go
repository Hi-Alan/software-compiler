package metamodel

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"

	"github.com/Alan/SoftwareCompiler/internal/bir"
	"github.com/Alan/SoftwareCompiler/internal/bmedit/registry"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/pattern"
	"github.com/Alan/SoftwareCompiler/internal/presentation"
	"gopkg.in/yaml.v3"
)

const SchemaVersion = "2.1.0"

// Document is the metamodel JSON export for bm-editor.
type Document struct {
	SchemaVersion        string                  `json:"schema_version"`
	Documents            []DocumentSchema        `json:"documents"`
	FieldTypes           []bir.FieldTypeSpec     `json:"field_types"`
	RelationTypes        []string                `json:"relation_types"`
	Strengths            []string                `json:"strengths"`
	OnDelete             []string                `json:"on_delete"`
	BIRVersions          []string                `json:"bir_versions"`
	Patterns             []registry.PatternEntry `json:"patterns"`
	InteractionRelations *InteractIndex          `json:"interaction_relations,omitempty"`
	Layout               map[string]any          `json:"layout,omitempty"`
	LayoutAssets         []Asset                 `json:"layout_assets,omitempty"`
	InteractAssets       []Asset                 `json:"interact_assets,omitempty"`
	PatternNames         []string                `json:"pattern_names"`
	Codes                []diagnostic.CodeDef    `json:"codes"`
	InteractKinds        []string                `json:"interact_kinds"`
	Unavailable          []UnavailableItem       `json:"unavailable"`
	Kernel               KernelSchema            `json:"kernel"`
	PatternCategories    []string                `json:"pattern_categories"`
	POEAFamilyMap        map[string]string       `json:"poea_family_map"`
	// Identifiers and EdgeRules expose the validator's spelling and edge
	// contracts to the editor so the client-side save check reads the same
	// tables the compiler enforces instead of copying regexes and choice
	// spaces into TypeScript.
	Identifiers bir.IdentifierRules `json:"identifiers"`
	EdgeRules   bir.EdgeRules       `json:"edge_rules"`
}

// UnavailableItem explains concepts not yet machine-declared.
type UnavailableItem struct {
	ID     string `json:"id"`
	Reason string `json:"reason"`
}

// InteractIndex mirrors patterns/interaction/interact.yaml.
type InteractIndex struct {
	RuleBoundKinds        []string          `json:"rule_bound_kinds"`
	RuleBoundEffects      []string          `json:"rule_bound_effects"`
	PurePresentationKinds []string          `json:"pure_presentation_kinds"`
	BusinessLayerKinds    []string          `json:"business_layer_kinds"`
	BusinessLayerCorrect  map[string]string `json:"business_layer_correction"`
}

// Build assembles the metamodel from repo-relative paths.
func Build(registryDir string) (Document, error) {
	return BuildFrom(DefaultSources(registryDir))
}

// BuildFrom assembles the metamodel from explicit registry roots. Tests use it
// to prove that adding a pattern, layout, or interaction asset changes the
// exported model without touching the UI.
func BuildFrom(sources Sources) (Document, error) {
	doc := Document{SchemaVersion: SchemaVersion}
	doc.Documents = DocumentSchemasFrom(sources)
	doc.Identifiers = bir.IdentifierRulesMeta()
	doc.EdgeRules = bir.EdgeRulesMeta()
	doc.FieldTypes = bir.FieldTypeSpecs()
	rt := bir.RelationTypeVocabulary()
	for k := range rt {
		doc.RelationTypes = append(doc.RelationTypes, k)
	}
	sort.Strings(doc.RelationTypes)
	doc.Strengths = bir.StrengthVocabulary()
	doc.OnDelete = bir.OnDeleteVocabulary()
	for v := range bir.SupportedBIRVersions() {
		doc.BIRVersions = append(doc.BIRVersions, v)
	}
	sort.Strings(doc.BIRVersions)
	doc.PatternNames = pattern.DefaultRegistry().KnownNames()
	patterns, err := registry.LoadPatterns(sources.RegistryDir)
	if err != nil {
		return doc, err
	}
	doc.Patterns = patterns
	doc.Codes = diagnostic.AllCodes()
	doc.InteractKinds = presentation.AllInteractKinds()
	doc.LayoutAssets = layoutAssets(sources)
	doc.InteractAssets = interactAssets(sources)
	doc.InteractionRelations = mergeInteractIndex(doc.InteractAssets)
	if doc.InteractionRelations == nil {
		doc.InteractionRelations, _ = loadInteractIndexFrom(sources)
	}
	doc.Layout = mergeLayoutSnippet(doc.LayoutAssets)
	if doc.Layout == nil {
		doc.Layout, _ = loadLayoutSnippetFrom(sources)
	}
	doc.Unavailable = []UnavailableItem{{
		ID:     "interaction.shell",
		Reason: "no machine declaration; see RFC-0033",
	}}
	doc.Kernel = KernelSchemaBIR()
	doc.POEAFamilyMap = POEAFamilies()
	cats := map[string]bool{}
	for _, p := range patterns {
		c := p.Category
		if c == "" {
			c = "other"
		}
		cats[c] = true
	}
	for c := range cats {
		doc.PatternCategories = append(doc.PatternCategories, c)
	}
	sort.Strings(doc.PatternCategories)
	return doc, nil
}

func loadInteractIndexFrom(sources Sources) (*InteractIndex, error) {
	path := filepath.Join(sources.InteractionDir, "interact.yaml")
	body, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var idx InteractIndex
	if err := yaml.Unmarshal(body, &idx); err != nil {
		return nil, err
	}
	return &idx, nil
}

func mergeInteractIndex(assets []Asset) *InteractIndex {
	idx := &InteractIndex{BusinessLayerCorrect: map[string]string{}}
	for _, asset := range assets {
		appendUniqueStrings(&idx.RuleBoundKinds, stringValues(asset.Data["rule_bound_kinds"]))
		appendUniqueStrings(&idx.RuleBoundEffects, stringValues(asset.Data["rule_bound_effects"]))
		appendUniqueStrings(&idx.PurePresentationKinds, stringValues(asset.Data["pure_presentation_kinds"]))
		appendUniqueStrings(&idx.BusinessLayerKinds, stringValues(asset.Data["business_layer_kinds"]))
		if corrections, ok := asset.Data["business_layer_correction"].(map[string]any); ok {
			for key, value := range corrections {
				if text, ok := value.(string); ok {
					idx.BusinessLayerCorrect[key] = text
				}
			}
		}
	}
	sort.Strings(idx.RuleBoundKinds)
	sort.Strings(idx.RuleBoundEffects)
	sort.Strings(idx.PurePresentationKinds)
	sort.Strings(idx.BusinessLayerKinds)
	if len(idx.RuleBoundKinds)+len(idx.PurePresentationKinds)+len(idx.BusinessLayerKinds) == 0 {
		return nil
	}
	if len(idx.BusinessLayerCorrect) == 0 {
		idx.BusinessLayerCorrect = nil
	}
	return idx
}

func loadLayoutSnippetFrom(sources Sources) (map[string]any, error) {
	path := filepath.Join(sources.PresentationDir, "layout.yaml")
	body, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var m map[string]any
	if err := yaml.Unmarshal(body, &m); err != nil {
		return nil, err
	}
	return layoutSnippet(m), nil
}

func mergeLayoutSnippet(assets []Asset) map[string]any {
	out := map[string]any{}
	params := map[string]any{}
	for _, asset := range assets {
		for key, value := range layoutSnippet(asset.Data) {
			if key == "params" {
				if valueMap, ok := value.(map[string]any); ok {
					for name, spec := range valueMap {
						params[name] = spec
					}
				}
				continue
			}
			out[key] = value
		}
	}
	if len(params) > 0 {
		out["params"] = params
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func layoutSnippet(m map[string]any) map[string]any {
	keep := map[string]any{}
	for _, key := range []string{"layout_modes", "arranges", "max_depth", "block_kinds", "legacy_positions", "params"} {
		if value, ok := m[key]; ok {
			keep[key] = value
		}
	}
	return keep
}

func stringValues(value any) []string {
	switch values := value.(type) {
	case []any:
		out := make([]string, 0, len(values))
		for _, item := range values {
			if text, ok := item.(string); ok {
				out = append(out, text)
			}
		}
		return out
	case []string:
		return append([]string(nil), values...)
	default:
		return nil
	}
}

func appendUniqueStrings(dst *[]string, values []string) {
	seen := make(map[string]bool, len(*dst)+len(values))
	for _, value := range *dst {
		seen[value] = true
	}
	for _, value := range values {
		if value != "" && !seen[value] {
			seen[value] = true
			*dst = append(*dst, value)
		}
	}
}

// MarshalJSON returns stable metamodel bytes.
func MarshalJSON(registryDir string) ([]byte, error) {
	doc, err := Build(registryDir)
	if err != nil {
		return nil, err
	}
	return json.MarshalIndent(doc, "", "  ")
}
