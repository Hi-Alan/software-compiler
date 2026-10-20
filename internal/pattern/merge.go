package pattern

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
	"github.com/Alan/SoftwareCompiler/internal/trace"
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
	fieldGrantIdx map[string]int
	fieldGrantOwn map[string]string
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
		fieldGrantIdx: map[string]int{},
		fieldGrantOwn: map[string]string{},
	}
}

func (m *capabilityMerger) merge(origin string, src capir.EntityCapabilities) error {
	if src.Entity == "" {
		return mergeDiagnostic("PAT-INV-001",
			fmt.Sprintf("entity %s: pattern %q produced an empty capability entity", m.out.Entity, origin),
			&trace.SourceRef{Pattern: origin})
	}
	if src.Entity != m.out.Entity {
		return mergeDiagnostic("PAT-CONFLICT-001",
			fmt.Sprintf("entity %s: capability entity conflicts between host %q and pattern %q (%q)",
				m.out.Entity, m.out.Entity, origin, src.Entity),
			&trace.SourceRef{Pattern: origin})
	}

	m.out.Patterns = appendUnique(m.out.Patterns, origin)
	m.out.EmitSchema = m.out.EmitSchema || src.EmitSchema

	for _, incoming := range src.Endpoints {
		key := incoming.Resource + "|" + incoming.Path
		if idx, ok := m.endpointIndex[key]; ok {
			current := &m.out.Endpoints[idx]
			if current.Style != incoming.Style || current.Parameter != incoming.Parameter {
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

	// Merge crud-behaviors fields (delete_semantics, optimistic_lock, system_fields)
	if origin == "crud-behaviors" {
		if m.out.DeleteSemantics == "" && src.DeleteSemantics != "" {
			m.out.DeleteSemantics = src.DeleteSemantics
		} else if m.out.DeleteSemantics != "" && src.DeleteSemantics != "" && m.out.DeleteSemantics != src.DeleteSemantics {
			return m.conflict(origin, "crud_behaviors.delete_semantics", m.out.DeleteSemantics, src.DeleteSemantics, "crud-behaviors")
		}
		if !m.out.OptimisticLock && src.OptimisticLock {
			m.out.OptimisticLock = src.OptimisticLock
			m.out.OptimisticLockField = src.OptimisticLockField
		} else if m.out.OptimisticLock != src.OptimisticLock {
			return m.conflict(origin, "crud_behaviors.optimistic_lock",
				fmt.Sprintf("enabled=%v lock_field=%q", m.out.OptimisticLock, m.out.OptimisticLockField),
				fmt.Sprintf("enabled=%v lock_field=%q", src.OptimisticLock, src.OptimisticLockField),
				"crud-behaviors")
		}
	}
	if len(src.SystemFields) > 0 {
		// System fields accumulate across multiple passes (shouldn't happen in practice due to single-instance check)
		m.out.SystemFields = appendUnique(m.out.SystemFields, src.SystemFields...)
	}

	// Merge notification capabilities
	if origin == "notification" && src.Notification != nil {
		if m.out.Notification == nil {
			m.out.Notification = &capir.NotificationCapabilities{}
		}
		dst := m.out.Notification
		if dst.Watch == false && src.Notification.Watch {
			dst.Watch = src.Notification.Watch
		}
		if len(dst.Events) == 0 && len(src.Notification.Events) > 0 {
			dst.Events = appendUnique(dst.Events, src.Notification.Events...)
		}
		if len(dst.AutoSubscribe) == 0 && len(src.Notification.AutoSubscribe) > 0 {
			dst.AutoSubscribe = appendUnique(dst.AutoSubscribe, src.Notification.AutoSubscribe...)
		}
		if len(src.Notification.Rules) > 0 {
			dst.Rules = append(dst.Rules, src.Notification.Rules...)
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
			// The ownership decision (required_owner / ownership_target) rides
			// the same block as the field itself: only a pattern that declares
			// an ownership field declares a decision, so an rbac-only policy
			// never borrows a default target (internal/lower/endpoint.go
			// permissionPolicy keys its projection off a non-empty target for
			// exactly that reason).
			//
			// Fail-closed, not last-write-wins: two ownership patterns that
			// decide differently are a real authorial contradiction and must
			// surface as PAT-CONFLICT-001 rather than silently resolve. A
			// non-empty dst.OwnershipTarget is the "a decision already landed"
			// sentinel — the zero value of both fields is ambiguous (RequiredOwner
			// is a bool whose false is a legitimate author decision), so it
			// cannot stand in for "unset".
			if src.Permissions.OwnershipTarget != "" {
				if dst.OwnershipTarget != "" {
					if dst.OwnershipTarget != src.Permissions.OwnershipTarget {
						return m.conflict(origin, "permissions.ownership_target", dst.OwnershipTarget,
							src.Permissions.OwnershipTarget, "ownership")
					}
					if dst.RequiredOwner != src.Permissions.RequiredOwner {
						return m.conflict(origin, "permissions.required_owner", dst.RequiredOwner,
							src.Permissions.RequiredOwner, "ownership")
					}
				}
				dst.OwnershipTarget = src.Permissions.OwnershipTarget
				dst.RequiredOwner = src.Permissions.RequiredOwner
			}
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

	if src.AuditLog != nil {
		if m.out.AuditLog == nil {
			m.out.AuditLog = &capir.AuditLogCapabilities{}
		}
		dst := m.out.AuditLog
		dst.Events = appendUnique(dst.Events, src.AuditLog.Events...)
		if !dst.FieldLevel && src.AuditLog.FieldLevel {
			dst.FieldLevel = true
		}
		if dst.RetentionDays == 0 && src.AuditLog.RetentionDays > 0 {
			dst.RetentionDays = src.AuditLog.RetentionDays
		}
		if !dst.MergeApprovalEvents && src.AuditLog.MergeApprovalEvents {
			dst.MergeApprovalEvents = true
		}
		dst.IncludeActions = appendUnique(dst.IncludeActions, src.AuditLog.IncludeActions...)
	}

	if src.Approval != nil {
		if m.out.Approval == nil {
			m.out.Approval = &capir.ApprovalCapabilities{}
		}
		dst := m.out.Approval
		if !hasFreezeRules(dst) && hasFreezeRules(src.Approval) {
			dst.FreezeRules = src.Approval.FreezeRules
		}
		if src.Approval.BypassTo != nil && dst.BypassTo == nil {
			dst.BypassTo = src.Approval.BypassTo
		}
		if len(src.Approval.Steps) > 0 {
			dst.Steps = append(dst.Steps, src.Approval.Steps...)
		}
		if !dst.ExcludeInitiator && src.Approval.ExcludeInitiator {
			dst.ExcludeInitiator = true
		}
		if dst.When == "" && src.Approval.When != "" {
			dst.When = src.Approval.When
		}
		if len(dst.CandidateRoleNames) == 0 && len(src.Approval.CandidateRoleNames) > 0 {
			dst.CandidateRoleNames = src.Approval.CandidateRoleNames
		}
	}

	if src.Stakeholder != nil {
		if m.out.Stakeholder == nil {
			m.out.Stakeholder = &capir.StakeholderCapabilities{}
		}
		dst := m.out.Stakeholder
		// Roles accumulate (deduplicated by code at downstream consumer).
		dst.Roles = append(dst.Roles, src.Stakeholder.Roles...)
		// GrantActions union (monotone OR per registry L183-192).
		dst.GrantActions = appendUnique(dst.GrantActions, src.Stakeholder.GrantActions...)
		// ActionVocabulary union.
		dst.ActionVocabulary = appendUnique(dst.ActionVocabulary, src.Stakeholder.ActionVocabulary...)
		// SubjectTypes union.
		dst.SubjectTypes = appendUnique(dst.SubjectTypes, src.Stakeholder.SubjectTypes...)
	}

	if src.Assignment != nil {
		if m.out.Assignment == nil {
			m.out.Assignment = &capir.AssignmentCapabilities{}
		}
		dst := m.out.Assignment
		if dst.Mode == "" && src.Assignment.Mode != "" {
			dst.Mode = src.Assignment.Mode
		}
		if dst.Field == "" && src.Assignment.Field != "" {
			dst.Field = src.Assignment.Field
		}
		if dst.GroupField == "" && src.Assignment.GroupField != "" {
			dst.GroupField = src.Assignment.GroupField
		}
		if !dst.AllowGroup && src.Assignment.AllowGroup {
			dst.AllowGroup = true
		}
		if dst.Multiplicity == "" && src.Assignment.Multiplicity != "" {
			dst.Multiplicity = src.Assignment.Multiplicity
		}
		dst.Actions = appendUnique(dst.Actions, src.Assignment.Actions...)
		if dst.ClaimOwnCreated == "" && src.Assignment.ClaimOwnCreated != "" {
			dst.ClaimOwnCreated = src.Assignment.ClaimOwnCreated
		}
	}

	// Single-valued capability fields (L3 wave): first claimant wins, a
	// conflicting second claim is a PAT-CONFLICT-001. Same algebra as
	// Lifecycle/Approval above. This block also resolves the legacy
	// "merge whitelist debt" (R6): sequence, tree, pagination, webhook,
	// reporting, import-export, and validation fields are now handled with
	// the same first-claimant-wins + conflict-on-duplicate policy.
	if src.Ledger != nil {
		if m.out.Ledger != nil && !reflect.DeepEqual(m.out.Ledger, src.Ledger) {
			return m.conflict(origin, "ledger", m.out.Ledger, src.Ledger, "ledger")
		}
		if m.out.Ledger == nil {
			m.out.Ledger = src.Ledger
		}
	}
	if src.DocumentFlow != nil {
		if m.out.DocumentFlow != nil && !reflect.DeepEqual(m.out.DocumentFlow, src.DocumentFlow) {
			return m.conflict(origin, "document_flow", m.out.DocumentFlow, src.DocumentFlow, "document_flow")
		}
		if m.out.DocumentFlow == nil {
			m.out.DocumentFlow = src.DocumentFlow
		}
	}
	if src.Snapshot != nil {
		if m.out.Snapshot != nil && !reflect.DeepEqual(m.out.Snapshot, src.Snapshot) {
			return m.conflict(origin, "snapshot", m.out.Snapshot, src.Snapshot, "snapshot")
		}
		if m.out.Snapshot == nil {
			m.out.Snapshot = src.Snapshot
		}
	}
	if src.MultiCompany != nil {
		if m.out.MultiCompany != nil && !reflect.DeepEqual(m.out.MultiCompany, src.MultiCompany) {
			return m.conflict(origin, "multi_company", m.out.MultiCompany, src.MultiCompany, "multi_company")
		}
		if m.out.MultiCompany == nil {
			m.out.MultiCompany = src.MultiCompany
		}
	}

	// Attachment storage configuration — single-valued, first claimant wins.
	// Same algebra as the ledger/snapshot/multi-company sections above: the
	// pattern is single-instance per host (its params describe one file
	// behavior), so a conflicting second claim is a PAT-CONFLICT-001.
	if src.Attachment != nil {
		if m.out.Attachment != nil && !reflect.DeepEqual(m.out.Attachment, src.Attachment) {
			return m.conflict(origin, "attachment", m.out.Attachment, src.Attachment, "attachment")
		}
		if m.out.Attachment == nil {
			m.out.Attachment = src.Attachment
		}
	}

	for _, incoming := range src.FieldGrants {
		// Identity key by grant kind: org-scope grants key on Name,
		// field-security grants on Field. Prefixing keeps the two key
		// spaces disjoint so distinct fields never collide on an empty Name.
		key := "name:" + incoming.Name
		if incoming.Name == "" {
			key = "field:" + incoming.Field
		}
		if idx, ok := m.fieldGrantIdx[key]; ok {
			current := m.out.FieldGrants[idx]
			// org-scope grants are monotone OR — they don't conflict
			// Only error if incoming claims to tighten (not monotone)
			if incoming.Compose != "monotone_or" && current.Compose != "monotone_or" {
				return m.conflict(origin, "field_grants["+key+"]", current, incoming, m.fieldGrantOwn[key])
			}
			continue
		}
		m.fieldGrantIdx[key] = len(m.out.FieldGrants)
		m.fieldGrantOwn[key] = origin
		m.out.FieldGrants = append(m.out.FieldGrants, incoming)
	}

	// Sequence capabilities — single-valued, first claimant wins.
	if src.Sequence != nil {
		if m.out.Sequence != nil && !reflect.DeepEqual(m.out.Sequence, src.Sequence) {
			return m.conflict(origin, "sequence", m.out.Sequence, src.Sequence, "sequence")
		}
		if m.out.Sequence == nil {
			m.out.Sequence = src.Sequence
		}
	}

	// Tree capabilities — single-valued per entity, first claimant wins.
	// All tree fields accumulate/merge from the same claimant; a conflicting
	// second claimant is a PAT-CONFLICT-001.
	if src.HasTree || src.RootMode != "" || src.ChildrenRelation != "" ||
		src.OnDeleteChildren != "" || src.MaxDepth != nil || src.SiblingOrderField != "" ||
		len(src.QueryIntents) > 0 || len(src.ValidationKinds) > 0 {
		if m.out.HasTree && (m.out.RootMode != src.RootMode ||
			m.out.ChildrenRelation != src.ChildrenRelation ||
			m.out.OnDeleteChildren != src.OnDeleteChildren ||
			m.out.SiblingOrderField != src.SiblingOrderField ||
			(src.MaxDepth != nil && m.out.MaxDepth != nil && *m.out.MaxDepth != *src.MaxDepth)) {
			return m.conflict(origin, "tree", "root_mode="+m.out.RootMode+
				" children="+m.out.ChildrenRelation, "root_mode="+src.RootMode+
				" children="+src.ChildrenRelation, "tree")
		}
		if !m.out.HasTree {
			m.out.HasTree = src.HasTree
		}
		if m.out.RootMode == "" && src.RootMode != "" {
			m.out.RootMode = src.RootMode
		}
		if m.out.ChildrenRelation == "" && src.ChildrenRelation != "" {
			m.out.ChildrenRelation = src.ChildrenRelation
		}
		if m.out.OnDeleteChildren == "" && src.OnDeleteChildren != "" {
			m.out.OnDeleteChildren = src.OnDeleteChildren
		}
		if m.out.MaxDepth == nil {
			m.out.MaxDepth = src.MaxDepth
		}
		if m.out.SiblingOrderField == "" && src.SiblingOrderField != "" {
			m.out.SiblingOrderField = src.SiblingOrderField
		}
		m.out.QueryIntents = appendUnique(m.out.QueryIntents, src.QueryIntents...)
		m.out.ValidationKinds = appendUnique(m.out.ValidationKinds, src.ValidationKinds...)
	}

	// Pagination capabilities — single-valued (first claimant wins).
	if src.Paginated || src.CursorSupport || src.StableSortColumn != "" ||
		src.DefaultPageSize > 0 || src.MaxPageSize > 0 {
		if m.out.Paginated && (m.out.CursorSupport != src.CursorSupport ||
			m.out.StableSortColumn != src.StableSortColumn ||
			m.out.DefaultPageSize != src.DefaultPageSize ||
			m.out.MaxPageSize != src.MaxPageSize) {
			return m.conflict(origin, "pagination",
				fmt.Sprintf("cursor=%v sort=%q default=%d max=%d",
					m.out.CursorSupport, m.out.StableSortColumn,
					m.out.DefaultPageSize, m.out.MaxPageSize),
				fmt.Sprintf("cursor=%v sort=%q default=%d max=%d",
					src.CursorSupport, src.StableSortColumn,
					src.DefaultPageSize, src.MaxPageSize), "pagination")
		}
		if !m.out.Paginated {
			m.out.Paginated = src.Paginated
		}
		if !m.out.CursorSupport && src.CursorSupport {
			m.out.CursorSupport = src.CursorSupport
		}
		if m.out.StableSortColumn == "" && src.StableSortColumn != "" {
			m.out.StableSortColumn = src.StableSortColumn
		}
		if m.out.DefaultPageSize == 0 && src.DefaultPageSize > 0 {
			m.out.DefaultPageSize = src.DefaultPageSize
		}
		if m.out.MaxPageSize == 0 && src.MaxPageSize > 0 {
			m.out.MaxPageSize = src.MaxPageSize
		}
	}

	// Validation gate — single-valued, first claimant wins.
	if src.Validatable && !m.out.Validatable {
		m.out.Validatable = true
	} else if m.out.Validatable && src.Validatable && m.out.Validatable != src.Validatable {
		return m.conflict(origin, "validatable", m.out.Validatable, src.Validatable, "validation")
	}

	// Validation rules accumulate. The validation pattern's synthesized
	// constraints were silently dropped here before the S3a-5 closing batch
	// — a dead path no fixture had ever compiled (the probe sample surfaced
	// it). Structured predicates (CONF-REL-04) all share Kind=validation and
	// an empty Expression, so the key includes the closed Params vocabulary;
	// keying on (kind, field, expression) alone would collapse a unique rule
	// and a regex rule on the same field into one.
	seenRules := map[string]bool{}
	ruleKey := func(r capir.ExpressionRule) string {
		p := r.Params
		return strings.Join([]string{
			r.Kind, r.Field, r.Expression,
			p[paramPredicate], p[paramFields], p[paramCondition],
			p[paramMin], p[paramMax], p[paramValues], p[paramPattern],
		}, "\x00")
	}
	for _, r := range m.out.Constraints {
		seenRules[ruleKey(r)] = true
	}
	for _, r := range src.Constraints {
		if key := ruleKey(r); !seenRules[key] {
			seenRules[key] = true
			m.out.Constraints = append(m.out.Constraints, r)
		}
	}

	// Webhook capabilities — endpoints accumulate, events list accumulates.
	if len(src.WebhookEndpoints) > 0 {
		m.out.WebhookEndpoints = append(m.out.WebhookEndpoints, src.WebhookEndpoints...)
	}
	if len(src.AllowedWebhookEvents) > 0 {
		m.out.AllowedWebhookEvents = appendUnique(m.out.AllowedWebhookEvents, src.AllowedWebhookEvents...)
	}

	// Import/Export capabilities — single-valued, first claimant wins.
	if src.ImportExport != nil {
		if m.out.ImportExport != nil && !reflect.DeepEqual(m.out.ImportExport, src.ImportExport) {
			return m.conflict(origin, "import_export", m.out.ImportExport, src.ImportExport, "import-export")
		}
		if m.out.ImportExport == nil {
			m.out.ImportExport = src.ImportExport
		}
	}

	// Reporting capabilities — single-valued, first claimant wins.
	if src.Reporting != nil {
		if m.out.Reporting != nil && !reflect.DeepEqual(m.out.Reporting, src.Reporting) {
			return m.conflict(origin, "reporting", m.out.Reporting, src.Reporting, "reporting")
		}
		if m.out.Reporting == nil {
			m.out.Reporting = src.Reporting
		}
	}

	// SoD constraints — single-valued, first claimant wins (monotone union on conflicts_with).
	if src.SoDConstraints != nil {
		if m.out.SoDConstraints == nil {
			m.out.SoDConstraints = &capir.SoDConstraints{}
		}
		m.out.SoDConstraints.ConflictsWith = append(m.out.SoDConstraints.ConflictsWith, src.SoDConstraints.ConflictsWith...)
	}

	return nil
}

func (m *capabilityMerger) conflict(origin string, key string, current interface{}, incoming interface{}, currentOwner string) error {
	return mergeDiagnostic("PAT-CONFLICT-001",
		fmt.Sprintf("entity %s: capability %s conflicts between pattern %q (%v) and pattern %q (%v)",
			m.out.Entity, key, currentOwner, current, origin, incoming),
		&trace.SourceRef{Pattern: origin},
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
	src := &trace.SourceRef{Element: "Entity." + entity}
	actionVocabulary := map[string]bool{}
	for _, endpoint := range merged.Endpoints {
		if endpoint.Resource == "" || endpoint.Resource != entity {
			return mergeDiagnostic("PAT-INV-001",
				fmt.Sprintf("entity %s: endpoint resource %q must equal its host entity", entity, endpoint.Resource),
				src)
		}
		for _, action := range endpoint.Actions {
			switch action {
			case "list", "get":
				actionVocabulary["read"] = true
			default:
				actionVocabulary[action] = true
			}
		}
	}
	for _, api := range merged.APIs {
		if api.Name == "" || api.Entity != entity {
			return mergeDiagnostic("PAT-INV-001",
				fmt.Sprintf("entity %s: API %q references entity %q", entity, api.Name, api.Entity),
				src)
		}
	}
	for _, page := range merged.Pages {
		if page.Path == "" || page.Entity != entity {
			return mergeDiagnostic("PAT-INV-001",
				fmt.Sprintf("entity %s: page %q references entity %q", entity, page.Path, page.Entity),
				src)
		}
	}
	for _, menu := range merged.Menus {
		if menu.Path == "" {
			return mergeDiagnostic("PAT-INV-001",
				fmt.Sprintf("entity %s: menu path must not be empty", entity),
				src)
		}
	}
	for _, relation := range merged.Relations {
		if relation.Name == "" || relation.Kind == "" || relation.Target == "" {
			return mergeDiagnostic("PAT-INV-001",
				fmt.Sprintf("entity %s: relation name, kind, and target must not be empty", entity),
				src)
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
				return mergeDiagnostic("PAT-003",
					fmt.Sprintf("entity %s: ownership action %q is not declared", entity, action),
					src)
			}
		}
		for _, role := range merged.Permissions.Roles {
			for _, grant := range role.Actions {
				if !actionVocabulary[grant.Action] {
					return mergeDiagnostic("PAT-003",
						fmt.Sprintf("entity %s: rbac action %q is not declared", entity, grant.Action),
						src)
				}
			}
		}
	}
	return nil
}

// mergeDiagnostic builds a structured compiler error carrying a BM Spec
// Diagnostic with an optional trace.SourceRef (the producing pattern).
func mergeDiagnostic(code, message string, source *trace.SourceRef) *diagnostic.Error {
	return &diagnostic.Error{Diagnostics: []diagnostic.Diagnostic{{
		Code:     code,
		Severity: diagnostic.SeverityError,
		Message:  message,
		Source:   source,
	}}}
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

// hasFreezeRules reports whether src.FreezeRules records any frozen states.
func hasFreezeRules(src *capir.ApprovalCapabilities) bool {
	if src == nil || src.FreezeRules == nil {
		return false
	}
	return len(src.FreezeRules) > 0
}

// applyFreezeConjoin applies the freeze-on-submit constraint (from approval pattern)
// to field-level FLS grants. For each field listed in FreezeRules for any state,
// writable_by is restricted: all roles except "admin" and the owning principal's role
// are removed from writable_by when the record enters that frozen state.
//
// This implements the cross-pattern conjoin of freeze+FLS described in
// spec/03-pattern-composition.md §4.2 (freeze-FLS invariant): a field is
// mutable only if both conditions hold — FLS allows write AND the current state
// does not freeze it. FreezeRules are projected by approval.Expand; FieldGrants
// by field-security.Expand. They merge independently; conjoin happens here.
func applyFreezeConjoin(merged *capir.EntityCapabilities) {
	if merged.Approval == nil || !hasFreezeRules(merged.Approval) {
		return
	}

	// Collect all frozen fields (union across all frozen states).
	frozenFields := make(map[string]struct{})
	for _, fields := range merged.Approval.FreezeRules {
		for _, fname := range fields {
			if fname != "" {
				frozenFields[fname] = struct{}{}
			}
		}
	}
	if len(frozenFields) == 0 {
		return
	}

	// Restrict writable_by for frozen fields to non-exempt roles only.
	for i, fg := range merged.FieldGrants {
		if _, isFrozen := frozenFields[fg.Field]; !isFrozen {
			continue
		}
		// Filter out roles that are exempt from freeze (admin / owner-like).
		nonExempt := make([]string, 0, len(fg.WritableBy))
		for _, role := range fg.WritableBy {
			switch role {
			case "admin", "system", "root":
				// Exempt: these roles always retain write access.
				nonExempt = append(nonExempt, role)
			default:
				// Non-exempt: freeze restricts writability.
			}
		}
		if len(nonExempt) == 0 && len(fg.WritableBy) > 0 {
			// All writable_by roles were non-exempt — keep one fallback (readable) so the grant survives.
			merged.FieldGrants[i].WritableBy = nil
		} else {
			merged.FieldGrants[i].WritableBy = nonExempt
		}
	}
}
