package pattern

import (
	"fmt"
	"reflect"

	"github.com/Alan/SoftwareCompiler/internal/capir"
)

// capabilityMerger applies the field-level composition algebra from
// spec/03-pattern-composition.md and tracks claim origins for diagnostics.
type capabilityMerger struct {
	out capir.EntityCapabilities

	endpointIndex map[string]int
	endpointOwner map[string]string
	apiIndex      map[string]int
	apiOwner      map[string]string
	menuIndex     map[string]int
	menuOwner     map[string]string
	pageIndex     map[string]int
	pageOwner     map[string]string
	relationIndex map[string]int
	relationOwner map[string]string
	lookupOwner   string
}

func newCapabilityMerger(entity string) *capabilityMerger {
	return &capabilityMerger{
		out:           capir.EntityCapabilities{Entity: entity},
		endpointIndex: map[string]int{},
		endpointOwner: map[string]string{},
		apiIndex:      map[string]int{},
		apiOwner:      map[string]string{},
		menuIndex:     map[string]int{},
		menuOwner:     map[string]string{},
		pageIndex:     map[string]int{},
		pageOwner:     map[string]string{},
		relationIndex: map[string]int{},
		relationOwner: map[string]string{},
	}
}

func (m *capabilityMerger) merge(origin string, src capir.EntityCapabilities) error {
	if src.Entity == "" {
		return fmt.Errorf("entity %s: pattern %q produced an empty capability entity (PAT-INV-001)", m.out.Entity, origin)
	}
	if src.Entity != m.out.Entity {
		return fmt.Errorf(
			"entity %s: capability entity conflicts between host %q and pattern %q (%q) (PAT-CONFLICT-001)",
			m.out.Entity, m.out.Entity, origin, src.Entity,
		)
	}

	m.out.Patterns = appendUnique(m.out.Patterns, origin)
	m.out.EmitSchema = m.out.EmitSchema || src.EmitSchema

	for _, incoming := range src.Endpoints {
		key := incoming.Resource
		if idx, ok := m.endpointIndex[key]; ok {
			current := &m.out.Endpoints[idx]
			if current.Style != incoming.Style || current.Path != incoming.Path || current.Parameter != incoming.Parameter {
				return m.conflict(origin, "endpoints["+key+"]", *current, incoming, m.endpointOwner[key])
			}
			current.Actions = appendUnique(current.Actions, incoming.Actions...)
			continue
		}
		incoming.Actions = appendUnique(nil, incoming.Actions...)
		m.endpointIndex[key] = len(m.out.Endpoints)
		m.endpointOwner[key] = origin
		m.out.Endpoints = append(m.out.Endpoints, incoming)
	}

	for _, incoming := range src.APIs {
		key := incoming.Name
		if idx, ok := m.apiIndex[key]; ok {
			if current := m.out.APIs[idx]; current != incoming {
				return m.conflict(origin, "apis["+key+"]", current, incoming, m.apiOwner[key])
			}
			continue
		}
		m.apiIndex[key] = len(m.out.APIs)
		m.apiOwner[key] = origin
		m.out.APIs = append(m.out.APIs, incoming)
	}

	for _, incoming := range src.Menus {
		key := incoming.Path
		if idx, ok := m.menuIndex[key]; ok {
			if current := m.out.Menus[idx]; current != incoming {
				return m.conflict(origin, "menus["+key+"]", current, incoming, m.menuOwner[key])
			}
			continue
		}
		m.menuIndex[key] = len(m.out.Menus)
		m.menuOwner[key] = origin
		m.out.Menus = append(m.out.Menus, incoming)
	}

	for _, incoming := range src.Pages {
		key := incoming.Path
		if idx, ok := m.pageIndex[key]; ok {
			current := &m.out.Pages[idx]
			if !samePageShape(*current, incoming) {
				return m.conflict(origin, "pages["+key+"]", *current, incoming, m.pageOwner[key])
			}
			current.ListColumns = appendUnique(current.ListColumns, incoming.ListColumns...)
			current.FormFields = appendUnique(current.FormFields, incoming.FormFields...)
			continue
		}
		incoming.ListColumns = appendUnique(nil, incoming.ListColumns...)
		incoming.FormFields = appendUnique(nil, incoming.FormFields...)
		m.pageIndex[key] = len(m.out.Pages)
		m.pageOwner[key] = origin
		m.out.Pages = append(m.out.Pages, incoming)
	}

	for _, incoming := range src.Relations {
		key := incoming.Name + "|" + incoming.Kind
		if idx, ok := m.relationIndex[key]; ok {
			if current := m.out.Relations[idx]; current != incoming {
				return m.conflict(origin, "relations["+key+"]", current, incoming, m.relationOwner[key])
			}
			continue
		}
		m.relationIndex[key] = len(m.out.Relations)
		m.relationOwner[key] = origin
		m.out.Relations = append(m.out.Relations, incoming)
	}

	if hasLookupMetadata(src) {
		if m.lookupOwner != "" && !sameLookupMetadata(m.out, src) {
			return m.conflict(origin, "lookup_metadata", lookupMetadataOf(m.out), lookupMetadataOf(src), m.lookupOwner)
		}
		if m.lookupOwner == "" {
			m.out.CatalogRole = src.CatalogRole
			m.out.DisplayField = src.DisplayField
			m.out.SentinelField = src.SentinelField
			m.out.SortField = src.SortField
			m.out.AllowInactive = src.AllowInactive
			m.lookupOwner = origin
		}
	}

	if src.Lifecycle != nil {
		if m.out.Lifecycle != nil && !reflect.DeepEqual(m.out.Lifecycle, src.Lifecycle) {
			return m.conflict(origin, "lifecycle", m.out.Lifecycle, src.Lifecycle, "lifecycle")
		}
		if m.out.Lifecycle == nil {
			m.out.Lifecycle = src.Lifecycle
		}
	}

	if src.Permissions != nil {
		if m.out.Permissions == nil {
			m.out.Permissions = &capir.PermissionPolicy{}
		}
		dst := m.out.Permissions
		if src.Permissions.OwnershipField != "" {
			if dst.OwnershipField != "" && dst.OwnershipField != src.Permissions.OwnershipField {
				return m.conflict(origin, "permissions.ownership", dst.OwnershipField,
					src.Permissions.OwnershipField, "ownership")
			}
			dst.OwnershipField = src.Permissions.OwnershipField
			dst.OwnershipActions = appendUnique(dst.OwnershipActions, src.Permissions.OwnershipActions...)
		}
		for _, incoming := range src.Permissions.Roles {
			for _, current := range dst.Roles {
				if current.Role == incoming.Role {
					if !reflect.DeepEqual(current, incoming) {
						return m.conflict(origin, "permissions.roles["+incoming.Role+"]",
							current, incoming, "rbac")
					}
					goto nextRole
				}
			}
			dst.Roles = append(dst.Roles, incoming)
		nextRole:
		}
		if dst.Source == nil {
			dst.Source = src.Permissions.Source
		}
	}

	return nil
}

func (m *capabilityMerger) conflict(origin, key string, current, incoming any, currentOwner string) error {
	return fmt.Errorf(
		"entity %s: capability %s conflicts between pattern %q (%v) and pattern %q (%v) (PAT-CONFLICT-001)",
		m.out.Entity, key, currentOwner, current, origin, incoming,
	)
}

func samePageShape(a, b capir.PageCap) bool {
	a.ListColumns, a.FormFields = nil, nil
	b.ListColumns, b.FormFields = nil, nil
	return reflect.DeepEqual(a, b)
}

type lookupMetadata struct {
	CatalogRole   string
	DisplayField  string
	SentinelField string
	SortField     string
	AllowInactive bool
}

func hasLookupMetadata(c capir.EntityCapabilities) bool {
	return c.CatalogRole != "" ||
		c.DisplayField != "" ||
		c.SentinelField != "" ||
		c.SortField != "" ||
		c.AllowInactive
}

func lookupMetadataOf(c capir.EntityCapabilities) lookupMetadata {
	return lookupMetadata{
		CatalogRole:   c.CatalogRole,
		DisplayField:  c.DisplayField,
		SentinelField: c.SentinelField,
		SortField:     c.SortField,
		AllowInactive: c.AllowInactive,
	}
}

func sameLookupMetadata(a, b capir.EntityCapabilities) bool {
	return lookupMetadataOf(a) == lookupMetadataOf(b)
}

func validateMergedCapabilities(entity string, merged *capir.EntityCapabilities) error {
	actionVocabulary := map[string]bool{}
	for _, endpoint := range merged.Endpoints {
		if endpoint.Resource == "" || endpoint.Resource != entity {
			return fmt.Errorf(
				"entity %s: endpoint resource %q must equal its host entity (PAT-INV-001)",
				entity, endpoint.Resource,
			)
		}
		for _, action := range endpoint.Actions {
			switch action {
			case "list":
				actionVocabulary["read"] = true
			case "get":
				actionVocabulary["read"] = true
			default:
				actionVocabulary[action] = true
			}
		}
	}
	for _, api := range merged.APIs {
		if api.Name == "" || api.Entity != entity {
			return fmt.Errorf(
				"entity %s: API %q references entity %q (PAT-INV-001)",
				entity, api.Name, api.Entity,
			)
		}
	}
	for _, page := range merged.Pages {
		if page.Path == "" || page.Entity != entity {
			return fmt.Errorf(
				"entity %s: page %q references entity %q (PAT-INV-001)",
				entity, page.Path, page.Entity,
			)
		}
	}
	for _, menu := range merged.Menus {
		if menu.Path == "" {
			return fmt.Errorf("entity %s: menu path must not be empty (PAT-INV-001)", entity)
		}
	}
	for _, relation := range merged.Relations {
		if relation.Name == "" || relation.Kind == "" || relation.Target == "" {
			return fmt.Errorf(
				"entity %s: relation name, kind, and target must not be empty (PAT-INV-001)",
				entity,
			)
		}
	}
	if merged.Lifecycle != nil {
		for _, tr := range merged.Lifecycle.Transitions {
			actionVocabulary[tr.Action] = true
		}
	}
	if merged.Permissions != nil {
		for _, action := range merged.Permissions.OwnershipActions {
			if !actionVocabulary[action] {
				return fmt.Errorf("entity %s: ownership action %q is not declared (PAT-003)", entity, action)
			}
		}
		for _, role := range merged.Permissions.Roles {
			for _, grant := range role.Actions {
				if !actionVocabulary[grant.Action] {
					return fmt.Errorf("entity %s: rbac action %q is not declared (PAT-003)", entity, grant.Action)
				}
			}
		}
	}
	return nil
}

func appendUnique(dst []string, items ...string) []string {
	seen := map[string]bool{}
	for _, s := range dst {
		seen[s] = true
	}
	for _, s := range items {
		if !seen[s] {
			dst = append(dst, s)
			seen[s] = true
		}
	}
	return dst
}
