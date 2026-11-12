package bir

import (
	"regexp"
	"testing"
)

func TestIdentifierRulesMatchValidator(t *testing.T) {
	rules := IdentifierRulesMeta()
	app := regexp.MustCompile(rules.AppName)
	entity := regexp.MustCompile(rules.EntityName)
	member := regexp.MustCompile(rules.MemberName)
	if !app.MatchString("bm_editor_ui") || app.MatchString("BMEditor") {
		t.Fatal("app name rule does not match validator")
	}
	if !entity.MatchString("BusinessEntity") || entity.MatchString("business_entity") {
		t.Fatal("entity name rule does not match validator")
	}
	if !member.MatchString("workspace_path") || member.MatchString("WorkspacePath") {
		t.Fatal("member name rule does not match validator")
	}
	if rules.ActionName != actionNamePattern.String() || rules.CapabilityName != capabilityNamePattern.String() {
		t.Fatal("action/capability rule drifted from the validator")
	}
}

func TestEdgeRulesMatchValidatorSets(t *testing.T) {
	rules := EdgeRulesMeta()
	if len(rules.Strengths) != len(allowedStrengths) || len(rules.OnDelete) != len(allowedOnDelete) {
		t.Fatalf("edge sets: %v / %v", rules.Strengths, rules.OnDelete)
	}
	for _, strength := range []string{"lookup", "master_detail"} {
		if len(rules.StrengthOnDelete[strength]) == 0 {
			t.Fatalf("missing on_delete space for %s", strength)
		}
	}
}
