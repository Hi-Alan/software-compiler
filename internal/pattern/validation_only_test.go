package pattern_test

import (
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/pattern"
)

// --- shared fixtures -------------------------------------------------------

func lifecycleRef(states []any, transitions ...[2]string) pattern.PatternRef {
	trs := make([]any, 0, len(transitions))
	for _, t := range transitions {
		trs = append(trs, map[string]any{"from": t[0], "to": t[1], "action": "act_" + t[0] + "_" + t[1]})
	}
	return pattern.PatternRef{
		Name: "lifecycle",
		Params: map[string]any{
			"field":       "state",
			"states":      states,
			"initial":     states[0],
			"transitions": trs,
		},
	}
}

// --- sequence --------------------------------------------------------------

func TestSequenceValidation(t *testing.T) {
	host := pattern.HostEntityFrom("Quote", "报价", []pattern.HostField{
		{Name: "quote_number", Type: "string"},
	}, nil, nil)

	cases := []struct {
		name     string
		params   map[string]any
		patterns []pattern.PatternRef
		wantErr  string
	}{
		{
			name:   "ok minimal (never reset, create allocation)",
			params: map[string]any{"field": "quote_number", "mask": "QT-{SEQ:5}"},
		},
		{
			name: "ok yearly reset with year token",
			params: map[string]any{
				"field": "quote_number", "mask": "QT-{YYYY}-{SEQ:5}", "reset": "yearly",
			},
		},
		{
			name: "reset yearly without year token",
			params: map[string]any{
				"field": "quote_number", "mask": "QT-{SEQ:5}", "reset": "yearly",
			},
			wantErr: "PAT-002",
		},
		{
			name: "reset monthly without month token",
			params: map[string]any{
				"field": "quote_number", "mask": "QT-{YYYY}-{SEQ:5}", "reset": "monthly",
			},
			wantErr: "PAT-002",
		},
		{
			name: "reset daily ok",
			params: map[string]any{
				"field": "quote_number", "mask": "QT-{YYYY}{MM}{DD}-{SEQ:5}", "reset": "daily",
			},
		},
		{
			name:    "missing mask",
			params:  map[string]any{"field": "quote_number"},
			wantErr: "PAT-002",
		},
		{
			name:    "field not on host",
			params:  map[string]any{"field": "nope", "mask": "Q{SEQ}"},
			wantErr: "PAT-003",
		},
		{
			name:    "invalid reset",
			params:  map[string]any{"field": "quote_number", "mask": "{SEQ}", "reset": "weekly"},
			wantErr: "PAT-002",
		},
		{
			name:    "invalid gap_tolerance",
			params:  map[string]any{"field": "quote_number", "mask": "{SEQ}", "gap_tolerance": "no_gap"},
			wantErr: "PAT-002",
		},
		{
			name: "allocate_on non-create action without lifecycle",
			params: map[string]any{
				"field": "quote_number", "mask": "{SEQ}",
				"allocate_on": map[string]any{"kind": "action", "name": "act_draft_sent"},
			},
			wantErr: "PAT-003",
		},
		{
			name: "allocate_on resolves in sibling lifecycle",
			params: map[string]any{
				"field": "quote_number", "mask": "{SEQ}",
				"allocate_on": map[string]any{"kind": "action", "name": "act_draft_sent"},
			},
			patterns: []pattern.PatternRef{
				lifecycleRef([]any{"draft", "sent"}, [2]string{"draft", "sent"}),
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			refs := tc.patterns
			refs = append(refs, pattern.PatternRef{Name: "sequence", Params: tc.params})
			_, err := pattern.SequencePattern{}.Expand(pattern.ExpandContext{
				Entity: host, Params: tc.params, Patterns: refs,
			})
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error = %v, want containing %s", err, tc.wantErr)
			}
		})
	}
}

// --- audit-log -------------------------------------------------------------

func TestAuditLogValidation(t *testing.T) {
	host := pattern.HostEntityFrom("Customer", "客户", []pattern.HostField{
		{Name: "name", Type: "string"},
	}, nil, nil)

	cases := []struct {
		name     string
		params   map[string]any
		patterns []pattern.PatternRef
		wantErr  string
	}{
		{name: "ok default", params: nil},
		{
			name:    "state_change without lifecycle",
			params:  map[string]any{"events": []any{"create", "state_change"}},
			wantErr: "PAT-003",
		},
		{
			name:    "illegal event",
			params:  map[string]any{"events": []any{"create", "explode"}},
			wantErr: "PAT-002",
		},
		{
			name:   "state_change with lifecycle",
			params: map[string]any{"events": []any{"state_change"}},
			patterns: []pattern.PatternRef{
				lifecycleRef([]any{"draft", "sent"}, [2]string{"draft", "sent"}),
			},
		},
		{
			name:    "fields filter unknown field",
			params:  map[string]any{"fields": []any{"nope"}},
			wantErr: "PAT-003",
		},
		{
			name:    "empty include_actions entry",
			params:  map[string]any{"include_actions": []any{""}},
			wantErr: "PAT-002",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			refs := tc.patterns
			refs = append(refs, pattern.PatternRef{Name: "audit-log", Params: tc.params})
			_, err := pattern.AuditLogPattern{}.Expand(pattern.ExpandContext{
				Entity: host, Params: tc.params, Patterns: refs,
			})
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error = %v, want containing %s", err, tc.wantErr)
			}
		})
	}
}

// --- snapshot --------------------------------------------------------------

func TestSnapshotValidation(t *testing.T) {
	host := pattern.HostEntityFrom("SalesOrder", "销售订单", []pattern.HostField{
		{Name: "state", Type: "enum"},
		{Name: "unit_price", Type: "string"},
	}, nil, nil)
	host.Relations = []pattern.HostRelation{
		{Name: "lines", Type: "collection", Target: "OrderLine", Strength: "master_detail"},
	}

	onState := map[string]any{"kind": "state", "name": "confirmed"}
	lifecycle := lifecycleRef([]any{"draft", "confirmed"}, [2]string{"draft", "confirmed"})

	if _, err := (pattern.SnapshotPattern{}).Expand(pattern.ExpandContext{
		Entity:   host,
		Params:   map[string]any{"on_state": onState, "fields": []any{"unit_price"}},
		Patterns: []pattern.PatternRef{lifecycle, {Name: "snapshot", Params: map[string]any{"on_state": onState, "fields": []any{"unit_price"}}}},
	}); err != nil {
		t.Fatalf("valid snapshot rejected: %v", err)
	}

	bad := []struct {
		name    string
		params  map[string]any
		wantErr string
	}{
		{"no on_state", map[string]any{"fields": []any{"unit_price"}}, "PAT-002"},
		{"empty payload", map[string]any{"on_state": onState}, "PAT-002"},
		{"state not in lifecycle", map[string]any{"on_state": map[string]any{"kind": "state", "name": "won"}, "fields": []any{"unit_price"}}, "PAT-003"},
		{"unknown field", map[string]any{"on_state": onState, "fields": []any{"nope"}}, "PAT-003"},
		{"scope not master-detail child", map[string]any{"on_state": onState, "fields": []any{"unit_price"}, "scope": "Customer"}, "PAT-003"},
		{"bad line_set", map[string]any{"on_state": onState, "fields": []any{"unit_price"}, "line_set": "sealed"}, "PAT-002"},
	}
	for _, tc := range bad {
		t.Run(tc.name, func(t *testing.T) {
			_, err := pattern.SnapshotPattern{}.Expand(pattern.ExpandContext{
				Entity: host, Params: tc.params,
				Patterns: []pattern.PatternRef{lifecycle, {Name: "snapshot", Params: tc.params}},
			})
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error = %v, want containing %s", err, tc.wantErr)
			}
		})
	}

	// scope set to the declared master-detail child is accepted (field
	// existence on the child is a cross-entity check outside this wave).
	if _, err := (pattern.SnapshotPattern{}).Expand(pattern.ExpandContext{
		Entity:   host,
		Params:   map[string]any{"on_state": onState, "fields": []any{"unit_price"}, "scope": "OrderLine"},
		Patterns: []pattern.PatternRef{lifecycle, {Name: "snapshot", Params: map[string]any{"on_state": onState, "fields": []any{"unit_price"}, "scope": "OrderLine"}}},
	}); err != nil {
		t.Fatalf("scoped snapshot rejected: %v", err)
	}
}

// --- permission-propagation --------------------------------------------------

func TestPropagationValidation(t *testing.T) {
	host := pattern.HostEntityFrom("Task", "任务", []pattern.HostField{
		{Name: "project", Type: "reference", Target: "Project"},
	}, nil, nil)

	okParams := map[string]any{
		"sources": []any{
			map[string]any{"from": "Project", "via": "project"},
		},
	}
	if _, err := (pattern.PermissionPropagationPattern{}).Expand(pattern.ExpandContext{
		Entity: host, Params: okParams,
		Patterns: []pattern.PatternRef{{Name: "permission-propagation", Params: okParams}},
	}); err != nil {
		t.Fatalf("valid propagation rejected: %v", err)
	}

	bad := []struct {
		name    string
		params  map[string]any
		wantErr string
	}{
		{
			"legacy top-level form",
			map[string]any{"from": "Project", "via": "project"},
			"legacy",
		},
		{
			"empty sources",
			map[string]any{"sources": []any{}},
			"PAT-002",
		},
		{
			"via not a reference to from",
			map[string]any{"sources": []any{map[string]any{"from": "Customer", "via": "project"}}},
			"PAT-003",
		},
		{
			"to_parent_readonly with write action",
			map[string]any{"sources": []any{map[string]any{
				"from": "Project", "via": "project", "direction": "to_parent_readonly",
				"rules": []any{map[string]any{"actions": []any{"read", "update"}}},
			}}},
			"PAT-002",
		},
	}
	for _, tc := range bad {
		t.Run(tc.name, func(t *testing.T) {
			_, err := pattern.PermissionPropagationPattern{}.Expand(pattern.ExpandContext{
				Entity: host, Params: tc.params,
				Patterns: []pattern.PatternRef{{Name: "permission-propagation", Params: tc.params}},
			})
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error = %v, want containing %s", err, tc.wantErr)
			}
		})
	}
}

// --- ledger ------------------------------------------------------------------

func TestLedgerValidation(t *testing.T) {
	host := pattern.HostEntityFrom("StockBalance", "库存余额", []pattern.HostField{
		{Name: "item", Type: "reference", Target: "Product"},
		{Name: "location", Type: "reference", Target: "Location"},
	}, nil, nil)

	base := map[string]any{"balance_key": []any{"item", "location"}}
	lifecycle := lifecycleRef([]any{"draft", "done"}, [2]string{"draft", "done"})

	if _, err := (pattern.LedgerPattern{}).Expand(pattern.ExpandContext{
		Entity: host, Params: base,
		Patterns: []pattern.PatternRef{{Name: "ledger", Params: base}},
	}); err != nil {
		t.Fatalf("valid ledger rejected: %v", err)
	}

	// Matrix shape checks.
	softMutatesOnHand := map[string]any{
		"balance_key": []any{"item"},
		"event_matrix": map[string]any{
			"reserve": map[string]any{"on_hand": "+q", "reserved": "+q"},
		},
	}
	transferSingleSided := map[string]any{
		"balance_key": []any{"item"},
		"event_matrix": map[string]any{
			"transfer": map[string]any{"on_hand_src": "-q"},
		},
	}
	deadBucket := map[string]any{
		"balance_key": []any{"item"},
		"buckets":     []any{"on_hand", "reserved", "inbound", "available", "defective"},
		"event_matrix": map[string]any{
			"receive": map[string]any{"on_hand": "+q", "reserved": "0", "inbound": "0", "available": "="},
		},
	}
	onTransitionOK := map[string]any{
		"balance_key": []any{"item"},
		"on_transition": map[string]any{
			"kind": "transition", "name": "act_draft_done", "events": []any{"issue"},
		},
	}
	onTransitionBadEvent := map[string]any{
		"balance_key": []any{"item"},
		"on_transition": map[string]any{
			"kind": "transition", "name": "act_draft_done", "events": []any{"explode"},
		},
	}
	onTransitionUnknownAction := map[string]any{
		"balance_key": []any{"item"},
		"on_transition": map[string]any{
			"kind": "transition", "name": "nope", "events": []any{"issue"},
		},
	}

	bad := []struct {
		name    string
		params  map[string]any
		wantErr string
	}{
		{"empty balance_key", map[string]any{}, "PAT-002"},
		{"balance_key field missing", map[string]any{"balance_key": []any{"item", "nope"}}, "PAT-003"},
		{"buckets omit minimal", map[string]any{"balance_key": []any{"item"}, "buckets": []any{"on_hand"}}, "PAT-002"},
		{"bad adjust_semantics", map[string]any{"balance_key": []any{"item"}, "adjust_semantics": "relative"}, "PAT-002"},
		{"soft event mutates on_hand", softMutatesOnHand, "PAT-002"},
		{"transfer single-sided", transferSingleSided, "PAT-002"},
		{"declared bucket with no non-zero vector", deadBucket, "PAT-002"},
		{"on_transition event outside vocabulary", onTransitionBadEvent, "PAT-002"},
		{"on_transition action unresolvable", onTransitionUnknownAction, "PAT-003"},
	}
	for _, tc := range bad {
		t.Run(tc.name, func(t *testing.T) {
			refs := []pattern.PatternRef{lifecycle}
			refs = append(refs, pattern.PatternRef{Name: "ledger", Params: tc.params})
			_, err := pattern.LedgerPattern{}.Expand(pattern.ExpandContext{
				Entity: host, Params: tc.params, Patterns: refs,
			})
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error = %v, want containing %s", err, tc.wantErr)
			}
		})
	}

	refs := []pattern.PatternRef{lifecycle, {Name: "ledger", Params: onTransitionOK}}
	if _, err := (pattern.LedgerPattern{}).Expand(pattern.ExpandContext{
		Entity: host, Params: onTransitionOK, Patterns: refs,
	}); err != nil {
		t.Fatalf("valid on_transition rejected: %v", err)
	}
}

// --- multi-company -------------------------------------------------------------

func TestMultiCompanyValidation(t *testing.T) {
	host := pattern.HostEntityFrom("SalesOrder", "销售订单", []pattern.HostField{
		{Name: "company", Type: "reference", Target: "Company", Required: true},
		{Name: "site", Type: "reference", Target: "Site", Required: true},
	}, nil, nil)

	if _, err := (pattern.MultiCompanyPattern{}).Expand(pattern.ExpandContext{
		Entity:   host,
		Params:   map[string]any{"dimensions": []any{"company", "site"}},
		Patterns: []pattern.PatternRef{{Name: "multi-company", Params: map[string]any{"dimensions": []any{"company", "site"}}}},
	}); err != nil {
		t.Fatalf("valid multi-company rejected: %v", err)
	}

	nullable := pattern.HostEntityFrom("X", "X", []pattern.HostField{
		{Name: "company", Type: "reference", Target: "Company"},
	}, nil, nil)
	if _, err := (pattern.MultiCompanyPattern{}).Expand(pattern.ExpandContext{
		Entity:   nullable,
		Params:   map[string]any{"dimensions": []any{"company"}},
		Patterns: []pattern.PatternRef{{Name: "multi-company", Params: map[string]any{"dimensions": []any{"company"}}}},
	}); err == nil || !strings.Contains(err.Error(), "PAT-002") {
		t.Fatalf("nullable dimension accepted: %v", err)
	}

	if _, err := (pattern.MultiCompanyPattern{}).Expand(pattern.ExpandContext{
		Entity:   host,
		Params:   map[string]any{"dimensions": []any{"company"}, "cross_partition": "wide_open"},
		Patterns: []pattern.PatternRef{{Name: "multi-company", Params: map[string]any{"dimensions": []any{"company"}, "cross_partition": "wide_open"}}},
	}); err == nil || !strings.Contains(err.Error(), "PAT-002") {
		t.Fatalf("invalid cross_partition accepted: %v", err)
	}
}

// --- import-export --------------------------------------------------------------

func TestImportExportValidation(t *testing.T) {
	host := pattern.HostEntityFrom("Customer", "客户", []pattern.HostField{
		{Name: "code", Type: "string", Required: true},
		{Name: "name", Type: "string", Required: true},
	}, nil, nil)

	if _, err := (pattern.ImportExportPattern{}).Expand(pattern.ExpandContext{
		Entity:   host,
		Params:   map[string]any{"directions": []any{"import", "export"}, "match_on": []any{"code"}},
		Patterns: []pattern.PatternRef{{Name: "import-export", Params: map[string]any{"directions": []any{"import", "export"}, "match_on": []any{"code"}}}},
	}); err != nil {
		t.Fatalf("valid import-export rejected: %v", err)
	}

	bad := []struct {
		name    string
		params  map[string]any
		wantErr string
	}{
		{
			"import without match_on",
			map[string]any{"directions": []any{"import"}},
			"PAT-002",
		},
		{
			"invalid direction",
			map[string]any{"directions": []any{"sync"}},
			"PAT-002",
		},
		{
			"match_on field missing",
			map[string]any{"directions": []any{"import"}, "match_on": []any{"nope"}},
			"PAT-002",
		},
		{
			"unknown write mode",
			map[string]any{"directions": []any{"import"}, "match_on": []any{"code"}, "write_modes_ceiling": []any{"create", "merge"}},
			"PAT-002",
		},
		{
			"unknown format family",
			map[string]any{"directions": []any{"export"}, "formats_ceiling": []any{"yaml"}},
			"PAT-002",
		},
	}
	for _, tc := range bad {
		t.Run(tc.name, func(t *testing.T) {
			_, err := pattern.ImportExportPattern{}.Expand(pattern.ExpandContext{
				Entity: host, Params: tc.params,
				Patterns: []pattern.PatternRef{{Name: "import-export", Params: tc.params}},
			})
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error = %v, want containing %s", err, tc.wantErr)
			}
		})
	}
}

// --- document-flow (host side) ----------------------------------------------------

func TestDocumentFlowValidation(t *testing.T) {
	host := pattern.HostEntityFrom("SalesOrder", "销售订单", []pattern.HostField{
		{Name: "customer", Type: "reference", Target: "Customer"},
		{Name: "source_quote", Type: "reference", Target: "Quote"},
	}, nil, nil)

	ok := map[string]any{"from": "Quote", "action": "convert", "preserve": []any{"customer"}}
	if _, err := (pattern.DocumentFlowPattern{}).Expand(pattern.ExpandContext{
		Entity: host, Params: ok,
		Patterns: []pattern.PatternRef{{Name: "document-flow", Params: ok}},
	}); err != nil {
		t.Fatalf("valid document-flow rejected: %v", err)
	}

	bad := []struct {
		name    string
		params  map[string]any
		wantErr string
	}{
		{"missing action", map[string]any{"from": "Quote", "preserve": []any{"customer"}}, "PAT-002"},
		{"empty preserve", map[string]any{"from": "Quote", "action": "convert"}, "PAT-002"},
		{
			"trace_field not a reference to from",
			map[string]any{"from": "Quote", "action": "convert", "preserve": []any{"customer"}, "trace_field": "customer"},
			"PAT-002",
		},
		{
			"bad allow_rederive",
			map[string]any{"from": "Quote", "action": "convert", "preserve": []any{"customer"}, "allow_rederive": "sometimes"},
			"PAT-002",
		},
	}
	for _, tc := range bad {
		t.Run(tc.name, func(t *testing.T) {
			_, err := pattern.DocumentFlowPattern{}.Expand(pattern.ExpandContext{
				Entity: host, Params: tc.params,
				Patterns: []pattern.PatternRef{{Name: "document-flow", Params: tc.params}},
			})
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error = %v, want containing %s", err, tc.wantErr)
			}
		})
	}

	// No reference field to from and no trace_field → ambiguous inference.
	bare := pattern.HostEntityFrom("SalesOrder", "销售订单", []pattern.HostField{
		{Name: "customer", Type: "reference", Target: "Customer"},
	}, nil, nil)
	if _, err := (pattern.DocumentFlowPattern{}).Expand(pattern.ExpandContext{
		Entity: bare, Params: ok,
		Patterns: []pattern.PatternRef{{Name: "document-flow", Params: ok}},
	}); err == nil || !strings.Contains(err.Error(), "PAT-002") {
		t.Fatalf("ambiguous trace inference accepted: %v", err)
	}
}

// --- field-security computed ban ---------------------------------------------------

func TestFieldSecurityComputedBan(t *testing.T) {
	host := pattern.HostEntityFrom("Product", "产品", []pattern.HostField{
		{Name: "name", Type: "string"},
		{Name: "cost_price", Type: "integer"},
		{Name: "margin_label", Type: "string", Computed: `"成本: ` + "`" + `cost_price` + "`" + `"`},
	}, nil, nil)

	constrained := map[string]any{
		"fields": []any{
			map[string]any{"field": "cost_price", "readable_by": []any{"finance"}},
		},
	}
	_, err := pattern.FieldSecurityPattern{}.Expand(pattern.ExpandContext{
		Entity: host, Params: constrained,
		Patterns: []pattern.PatternRef{{Name: "field-security", Params: constrained}},
	})
	if err == nil || !strings.Contains(err.Error(), "PAT-003") {
		t.Fatalf("computed bypass not caught: %v", err)
	}

	// Explicit inheritance: computed field declared with readable_by ⊆ the
	// referenced constrained field's readable_by passes.
	inheriting := map[string]any{
		"fields": []any{
			map[string]any{"field": "cost_price", "readable_by": []any{"finance", "manager"}},
			map[string]any{"field": "margin_label", "readable_by": []any{"finance"}},
		},
	}
	if _, err := (pattern.FieldSecurityPattern{}).Expand(pattern.ExpandContext{
		Entity: host, Params: inheriting,
		Patterns: []pattern.PatternRef{{Name: "field-security", Params: inheriting}},
	}); err != nil {
		t.Fatalf("inheriting computed field rejected: %v", err)
	}

	// Declared but wider than the referenced constraint (subset violated).
	widening := map[string]any{
		"fields": []any{
			map[string]any{"field": "cost_price", "readable_by": []any{"finance"}},
			map[string]any{"field": "margin_label", "readable_by": []any{"finance", "everyone"}},
		},
	}
	_, err = (pattern.FieldSecurityPattern{}).Expand(pattern.ExpandContext{
		Entity: host, Params: widening,
		Patterns: []pattern.PatternRef{{Name: "field-security", Params: widening}},
	})
	if err == nil || !strings.Contains(err.Error(), "PAT-003") {
		t.Fatalf("widening computed field accepted: %v", err)
	}
}
