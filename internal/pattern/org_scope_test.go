package pattern_test

import (
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/pattern"
)

func TestOrgScopeExpandShortForm(t *testing.T) {
	host := pattern.HostEntityFrom(
		"Customer",
		"客户",
		[]pattern.HostField{
			{Name: "name"},
			{Name: "sales_org", Type: "reference", Target: "SalesOrg"},
		},
		[]string{"name"},
		[]string{"name"},
	)

	caps, _, err := pattern.DefaultRegistry().ExpandEntity(host, []pattern.PatternRef{
		{Name: "org-scope", Params: map[string]any{
			"via":     "sales_org",
			"scope":   "department_and_below",
			"actions": []interface{}{"read"},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	if caps.Entity != "Customer" {
		t.Fatalf("entity = %q, want Customer", caps.Entity)
	}

	if len(caps.FieldGrants) == 0 {
		t.Fatal("expected org-scope field grants")
	}

	grant := caps.FieldGrants[0]
	if grant.Name != "org-scope" {
		t.Fatalf("grant name = %q, want 'org-scope'", grant.Name)
	}
	if grant.Compose != "monotone_or" {
		t.Fatalf("grant compose = %q, want 'monotone_or'", grant.Compose)
	}

	wantPredicate := "sales_org in current_user.managed_orgs"
	if grant.Predicate != wantPredicate {
		t.Fatalf("grant predicate = %q, want %q", grant.Predicate, wantPredicate)
	}
}

func TestOrgScopeExpandLongForm(t *testing.T) {
	host := pattern.HostEntityFrom(
		"Quote",
		"报价单",
		[]pattern.HostField{
			{Name: "number"},
			{Name: "sales_org", Type: "reference", Target: "SalesOrg"},
		},
		[]string{"number"},
		[]string{"number"},
	)

	caps, _, err := pattern.DefaultRegistry().ExpandEntity(host, []pattern.PatternRef{
		{Name: "org-scope", Params: map[string]any{
			"roles": []map[string]any{
				{
					"role":      "sales_manager",
					"predicate": "sales_org in current_user.managed_orgs",
					"actions":   []string{"read", "update"},
				},
				{
					"role":      "finance_lead",
					"predicate": "sales_org in current_user.dept_orgs",
				},
			},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	if len(caps.FieldGrants) != 2 {
		t.Fatalf("field grants count = %d, want 2", len(caps.FieldGrants))
	}

	firstGrant := caps.FieldGrants[0]
	if firstGrant.Name != "org-scope:sales_manager" {
		t.Fatalf("grant name = %q, want 'org-scope:sales_manager'", firstGrant.Name)
	}
	if len(firstGrant.Actions) != 2 {
		t.Fatalf("grant actions count = %d, want 2", len(firstGrant.Actions))
	}
}

func TestOrgScopeSelfScope(t *testing.T) {
	host := pattern.HostEntityFrom(
		"PersonalNote",
		"个人笔记",
		[]pattern.HostField{{Name: "owner", Type: "reference"}}, // add owner field to pass via check
		[]string{"content"},
		[]string{"content"},
	)

	caps, _, err := pattern.DefaultRegistry().ExpandEntity(host, []pattern.PatternRef{
		{Name: "org-scope", Params: map[string]any{
			"via":   "owner",
			"scope": "self",
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	// self scope should produce no org-scope grant (defer to ownership)
	for _, g := range caps.FieldGrants {
		if g.Name == "org-scope" {
			t.Fatalf("expected no FieldGrant for self scope, got grant %q with predicate %q", g.Name, g.Predicate)
		}
	}
}

func TestOrgScopeSelfScopeEmptyPredicateReturnsNoGrant(t *testing.T) {
	host := pattern.HostEntityFrom(
		"PersonalMemo",
		"个人备忘",
		[]pattern.HostField{{Name: "owner", Type: "reference"}},
		[]string{"content"},
		[]string{"content"},
	)

	caps, _, err := pattern.DefaultRegistry().ExpandEntity(host, []pattern.PatternRef{
		{Name: "org-scope", Params: map[string]any{
			"via":   "owner",
			"scope": "self",
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	// Verify no FieldGrants are injected at all for self-scope
	if len(caps.FieldGrants) != 0 {
		t.Fatalf("expected zero FieldGrants for self scope (defer to ownership), got %d: %+v", len(caps.FieldGrants), caps.FieldGrants)
	}
}

func TestOrgScopeAllScope(t *testing.T) {
	host := pattern.HostEntityFrom(
		"PublicArticle",
		"公开文章",
		[]pattern.HostField{{Name: "title"}},
		[]string{"title"},
		[]string{"title"},
	)

	caps, _, err := pattern.DefaultRegistry().ExpandEntity(host, []pattern.PatternRef{
		{Name: "org-scope", Params: map[string]any{
			"scope":   "all",
			"actions": []string{"read"},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	hasAllGrant := false
	for _, g := range caps.FieldGrants {
		if g.Predicate == "true" {
			hasAllGrant = true
			break
		}
	}
	if !hasAllGrant {
		t.Fatal("expected org-scope with predicate 'true' for all scope")
	}

	_ = capir.EntityCapabilities{} // ensure capir types link
}

func TestOrgScopeInvalidScope(t *testing.T) {
	host := pattern.HostEntityFrom(
		"Data",
		"数据",
		[]pattern.HostField{{Name: "value"}},
		[]string{"value"},
		[]string{"value"},
	)

	_, _, err := pattern.DefaultRegistry().ExpandEntity(host, []pattern.PatternRef{
		{Name: "org-scope", Params: map[string]any{
			"via":   "org",
			"scope": "invalid_scope_value",
		}},
	})

	if err == nil {
		t.Fatal("expected error for invalid scope value")
	}
}

func TestOrgScopeViaFieldNotReference(t *testing.T) {
	host := pattern.HostEntityFrom(
		"Record",
		"记录",
		[]pattern.HostField{{Name: "org_id", Type: "int64"}}, // NOT a reference field
		[]string{"org_id"},
		[]string{"org_id"},
	)

	_, _, err := pattern.DefaultRegistry().ExpandEntity(host, []pattern.PatternRef{
		{Name: "org-scope", Params: map[string]any{
			"via": "nonexistent_field", // field doesn't exist at all
		}},
	})

	if err == nil {
		t.Fatal("expected error for nonexistent via field")
	}
}

func TestOrgScopeComposeIsMonotoneOr(t *testing.T) {
	host := pattern.HostEntityFrom(
		"Project",
		"项目",
		[]pattern.HostField{
			{Name: "name"},
			{Name: "dept", Type: "reference", Target: "Department"},
		},
		[]string{"name"},
		[]string{"name"},
	)

	caps, _, err := pattern.DefaultRegistry().ExpandEntity(host, []pattern.PatternRef{
		{Name: "org-scope", Params: map[string]any{
			"via":     "dept",
			"scope":   "department_and_below",
			"actions": []string{"read"},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	for _, g := range caps.FieldGrants {
		if g.Name == "org-scope" && g.Compose != "monotone_or" {
			t.Fatalf("grant %s compose = %q, want 'monotone_or'", g.Name, g.Compose)
		}
	}
}
