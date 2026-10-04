package pattern

import (
	"fmt"
	"sort"

	"gopkg.in/yaml.v3"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/trace"
)

// PatternRef is a pattern declaration with optional params.
// In YAML it may be written as a scalar string ("crud") or a mapping
// ({name: master-detail, params: {child: QuoteLine}}). MarshalYAML prefers
// the scalar form when there are no params so existing goldens stay stable.
type PatternRef struct {
	Name   string
	Params map[string]any
}

// MarshalYAML emits a scalar when there are no params, else a mapping.
func (p PatternRef) MarshalYAML() (interface{}, error) {
	if len(p.Params) == 0 {
		return p.Name, nil
	}
	return map[string]interface{}{"name": p.Name, "params": p.Params}, nil
}

// UnmarshalYAML accepts either a scalar string or a {name, params} mapping.
func (p *PatternRef) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind == yaml.ScalarNode {
		if value.Tag != "!!str" || value.Value == "" {
			return fmt.Errorf("pattern must be a non-empty string or a {name, params} mapping")
		}
		p.Name = value.Value
		return nil
	}
	if value.Kind != yaml.MappingNode {
		return fmt.Errorf("pattern must be a string or a {name, params} mapping")
	}
	for i := 0; i < len(value.Content); i += 2 {
		key := value.Content[i].Value
		if key != "name" && key != "params" {
			return fmt.Errorf("unknown pattern property %q", key)
		}
	}
	var m struct {
		Name   string         `yaml:"name"`
		Params map[string]any `yaml:"params"`
	}
	if err := value.Decode(&m); err != nil {
		return err
	}
	if m.Name == "" {
		return fmt.Errorf("pattern name is required")
	}
	p.Name = m.Name
	p.Params = m.Params
	return nil
}

// HostField is the minimal field view needed for Pattern expansion.
type HostField struct {
	Name     string
	Type     string
	Required bool
	Target   string
	Values   []string
	Strength string
	OnDelete string
	// Computed carries the Level 2 scalar CEL expression for computed
	// fields; consumed by the field-security computed reference ban (B8).
	Computed string
}

// HostRelation is the minimal relation view needed for Pattern expansion.
type HostRelation struct {
	Name     string
	Type     string
	Target   string
	Strength string
	OnDelete string
}

// HostEntity is the minimal entity view needed for Pattern expansion.
type HostEntity struct {
	Name       string
	Label      string
	Fields     []HostField
	ListCols   []string
	FormFields []string
	Relations  []HostRelation
}

// ExpandContext supplies host entity context for Pattern expansion.
// Patterns is the full set of pattern instances declared on the host entity,
// so a pattern may resolve sibling params (e.g. approval reading lifecycle's
// field/states) instead of hardcoding them.
type ExpandContext struct {
	Entity   HostEntity
	Params   map[string]any
	Patterns []PatternRef
}

// Pattern expands one PatternInstance into portable capability fragments.
type Pattern interface {
	Name() string
	Expand(ctx ExpandContext) (capir.EntityCapabilities, error)
}

// Requirer is an optional interface a Pattern MAY implement to declare other
// patterns that must be present in the same BIR expansion. ExpandEntity enforces
// this prerequisite (PAT-004). Implementing it is opt-in and does not change the
// behavior of patterns that do not.
type Requirer interface {
	Requires() []string
}

// Registry holds registered Pattern implementations.
type Registry struct {
	byName map[string]Pattern
}

// DefaultRegistry returns the MVP registry with built-in patterns.
// Validation-only expanders (sequence / audit-log / snapshot /
// permission-propagation / ledger / multi-company / import-export /
// document-flow) statically check their documented param contracts and
// project no capability in this wave — the README implementation-progress
// index records the projection gap per pattern.
func DefaultRegistry() *Registry {
	r := &Registry{byName: map[string]Pattern{}}
	r.Register(CrudPattern{})
	r.Register(CrudBehaviorsPattern{}) // P0: was implemented but unregistered → BIR PAT-001 before fix
	r.Register(MasterDetailPattern{})
	r.Register(LookupPattern{})
	r.Register(LifecyclePattern{})
	r.Register(OwnershipPattern{})
	r.Register(StakeholderPattern{})
	r.Register(RBACPattern{})
	r.Register(ApprovalPattern{})
	r.Register(FieldSecurityPattern{})
	r.Register(NotificationPattern{}) // P1: was implemented but unregistered → BIR PAT-001 before fix
	r.Register(OrgScopePattern{})     // P1: was implemented but unregistered → BIR PAT-001 before fix
	r.Register(SharingPattern{})      // G10 SRA flat-grant: record-level sharing via monotone OR
	// Validation-only wave (2026-08): machine checks for the static
	// assertions landed in the 2026-08-20/25/26 pattern-doc batches.
	r.Register(SequencePattern{})
	r.Register(AuditLogPattern{})
	r.Register(SnapshotPattern{})
	r.Register(PermissionPropagationPattern{})
	r.Register(LedgerPattern{})
	r.Register(MultiCompanyPattern{})
	r.Register(ImportExportPattern{})
	r.Register(DocumentFlowPattern{})
	// CRUD-Behaviors, Notification, OrgScope, Tree: registered 2026-08-26 during
	// cross-check (P1/N1-N4). Previously implemented but unregistered → BIR PAT-001.
	r.Register(TreePattern{})          // P2: full hierarchy projection; test coverage 10/10.
	r.Register(AttachmentPattern{})    // file/attachment management — upload, download, preview.
	r.Register(ValidationPattern{})    // data-validation on CRUD entities.
	r.Register(WebhookPattern{})       // webhook dispatch for any entity.
	r.Register(ReportingPattern{})     // reporting/analytics: metrics/dimensions/filters.
	r.Register(SearchPattern{})        // search: tiered filter, saved_views, cursor/offset pagination (2026-08-27).
	r.Register(AssignmentPattern{})    // P0: assign/reassign work to users/groups (2026-08-31 fix)
	return r
}

// Register adds a pattern to the registry.
func (r *Registry) Register(p Pattern) {
	if r.byName == nil {
		r.byName = map[string]Pattern{}
	}
	r.byName[p.Name()] = p
}

// KnownNames returns sorted registered pattern names.
func (r *Registry) KnownNames() []string {
	names := make([]string, 0, len(r.byName))
	for n := range r.byName {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// IsKnown reports whether name is registered.
func (r *Registry) IsKnown(name string) bool {
	_, ok := r.byName[name]
	return ok
}

// ExpandEntity expands all patterns declared on an entity and merges the results.
func (r *Registry) ExpandEntity(entity HostEntity, patterns []PatternRef) (*capir.EntityCapabilities, error) {
	if len(patterns) == 0 {
		return nil, nil
	}

	merger := newCapabilityMerger(entity.Name)
	seenPatterns := map[string]bool{}

	// requires pre-check: a pattern's declared Requires() must be present among
	// the patterns declared in this entity's BIR. Missing prerequisite -> PAT-004.
	declared := make(map[string]bool, len(patterns))
	for _, ref := range patterns {
		declared[ref.Name] = true
	}
	for _, ref := range patterns {
		if reqr, ok := r.byName[ref.Name].(Requirer); ok {
			for _, req := range reqr.Requires() {
				if !declared[req] {
					return nil, mergeDiagnostic("PAT-004",
						fmt.Sprintf("entity %s: pattern %q requires missing pattern %q", entity.Name, ref.Name, req),
						&trace.SourceRef{Pattern: ref.Name})
				}
			}
		}
	}

	for _, ref := range patterns {
		if seenPatterns[ref.Name] {
			return nil, mergeDiagnostic("PAT-002",
				fmt.Sprintf("entity %s: pattern %q is duplicated", entity.Name, ref.Name),
				&trace.SourceRef{Pattern: ref.Name})
		}
		seenPatterns[ref.Name] = true

		p, ok := r.byName[ref.Name]
		if !ok {
			return nil, mergeDiagnostic("PAT-001",
				fmt.Sprintf("entity %s: unknown pattern %q", entity.Name, ref.Name),
				&trace.SourceRef{Pattern: ref.Name})
		}
		frag, err := p.Expand(ExpandContext{Entity: entity, Params: ref.Params, Patterns: patterns})
		if err != nil {
			return nil, err
		}
		if err := merger.merge(ref.Name, frag); err != nil {
			return nil, err
		}
	}

	// Non-monotonic interaction phase: sparse, strong-typed rules declared by
	// InteractionProvider patterns, applied after the monotonic merge and before
	// validation. No last-writer-wins; guards are ANDed (see interaction.go).
	var interactionRules []PatternInteraction
	for _, ref := range patterns {
		if provider, ok := r.byName[ref.Name].(InteractionProvider); ok {
			rules, err := provider.Interactions(ExpandContext{Entity: entity, Params: ref.Params, Patterns: patterns})
			if err != nil {
				return nil, err
			}
			interactionRules = append(interactionRules, rules...)
		}
	}
	if len(interactionRules) > 0 {
		if err := ApplyInteractions(&merger.out, interactionRules); err != nil {
			return nil, err
		}
	}

	if err := validateMergedCapabilities(entity.Name, &merger.out); err != nil {
		return nil, err
	}
	// Apply freeze+FLS AND conjoin: restrict FLS writability for fields frozen by approval pattern.
	applyFreezeConjoin(&merger.out)
	return &merger.out, nil
}
// HostEntityFrom converts a host entity snapshot for Pattern expansion.
func HostEntityFrom(name, label string, fields []HostField, listCols, formFields []string) HostEntity {
	return HostEntity{
		Name:       name,
		Label:      label,
		Fields:     fields,
		ListCols:   listCols,
		FormFields: formFields,
	}
}
