package pattern_test

import (
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/pattern"
)

func TestStakeholderPatternName(t *testing.T) {
	sp := pattern.StakeholderPattern{}
	got := sp.Name()
	if got != "stakeholder" {
		t.Fatalf("Name() = %q, want \"stakeholder\"", got)
	}
}

func TestStakeholderValidateOk(t *testing.T) {
	ctx := pattern.ExpandContext{
		Entity: pattern.HostEntityFrom("Task", "任务", nil, nil, nil),
		Params: map[string]any{
			"roles": []map[string]any{
				{"code": "manager", "cardinality": "one"},
				{"code": "worker", "cardinality": "many"},
			},
		},
	}
	got, err := pattern.StakeholderPattern{}.Expand(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got.Entity != "Task" {
		t.Fatalf("entity = %q, want Task", got.Entity)
	}
}

func TestStakeholderValidateEmptyRolesCode(t *testing.T) {
	ctx := pattern.ExpandContext{
		Entity: pattern.HostEntityFrom("Project", "项目", nil, nil, nil),
		Params: map[string]any{
			"roles": []map[string]any{
				{"code": "", "cardinality": "one"},
			},
		},
	}
	_, err := pattern.StakeholderPattern{}.Expand(ctx)
	if err == nil {
		t.Fatal("expected PAT-002 error for empty role code")
	}
}

func TestStakeholderValidateInvalidCardinality(t *testing.T) {
	ctx := pattern.ExpandContext{
		Entity: pattern.HostEntityFrom("Project", "项目", nil, nil, nil),
		Params: map[string]any{
			"roles": []map[string]any{
				{"code": "lead", "cardinality": "full"},
			},
		},
	}
	_, err := pattern.StakeholderPattern{}.Expand(ctx)
	if err == nil {
		t.Fatal("expected PAT-002 error for invalid cardinality")
	}
}

func TestStakeholderValidateInvalidSubjectTypes(t *testing.T) {
	ctx := pattern.ExpandContext{
		Entity: pattern.HostEntityFrom("Project", "项目", nil, nil, nil),
		Params: map[string]any{
			"roles":          []map[string]any{{"code": "lead"}},
			"subject_types":  []any{"user", "system"},
		},
	}
	_, err := pattern.StakeholderPattern{}.Expand(ctx)
	if err == nil {
		t.Fatal("expected PAT-002 error for invalid subject_type")
	}
}

func TestStakeholderValidateNoRoles(t *testing.T) {
	ctx := pattern.ExpandContext{
		Entity: pattern.HostEntityFrom("Project", "项目", nil, nil, nil),
		Params: map[string]any{},
	}
	_, err := pattern.StakeholderPattern{}.Expand(ctx)
	if err == nil {
		t.Fatal("expected PAT-002 error for empty roles list")
	}
}

func TestStakeholderExpandOutputRoles(t *testing.T) {
	ctx := pattern.ExpandContext{
		Entity: pattern.HostEntityFrom("Task", "任务", nil, nil, nil),
		Params: map[string]any{
			"roles": []map[string]any{
				{"code": "planner", "cardinality": "one", "label": "规划员"},
				{"code": "designer", "cardinality": "many", "label": "设计师"},
				{"code": "executor"},
			},
			"subject_types": []any{"user", "org"},
			"grant_actions": []any{"read", "update"},
		},
	}
	got, err := pattern.StakeholderPattern{}.Expand(ctx)
	if err != nil {
		t.Fatal(err)
	}
	sc := got.Stakeholder
	if sc == nil {
		t.Fatal("expected Stakeholder capabilities, got nil")
	}
	if len(sc.Roles) != 3 {
		t.Fatalf("Roles count = %d, want 3", len(sc.Roles))
	}
	wantCodes := []string{"planner", "designer", "executor"}
	for i, code := range wantCodes {
		if sc.Roles[i].Code != code {
			t.Errorf("Roles[%d].Code = %q, want %q", i, sc.Roles[i].Code, code)
		}
	}
	if sc.Roles[0].Cardinality != "one" {
		t.Errorf("Roles[0].Cardinality = %q, want \"one\"", sc.Roles[0].Cardinality)
	}
	if sc.Roles[2].Cardinality != "" {
		t.Errorf("Roles[2].Cardinality = %q, want \"\"", sc.Roles[2].Cardinality)
	}
	if len(sc.SubjectTypes) != 2 || sc.SubjectTypes[0] != "user" || sc.SubjectTypes[1] != "org" {
		t.Errorf("SubjectTypes = %v, want [user org]", sc.SubjectTypes)
	}
	if len(sc.ActionVocabulary) != 2 { // default [appoint, remove]
		t.Errorf("ActionVocabulary = %v, want [appoint remove]", sc.ActionVocabulary)
	}
	if len(sc.GrantActions) != 2 { // passed through from params
		t.Errorf("GrantActions = %v, want [read update]", sc.GrantActions)
	}
}

func TestStakeholderExpandDefaults(t *testing.T) {
	ctx := pattern.ExpandContext{
		Entity: pattern.HostEntityFrom("Task", "任务", nil, nil, nil),
		Params: map[string]any{
			"roles": []map[string]any{{"code": "lead"}},
		},
	}
	got, err := pattern.StakeholderPattern{}.Expand(ctx)
	if err != nil {
		t.Fatal(err)
	}
	sc := got.Stakeholder
	if sc == nil {
		t.Fatal("expected Stakeholder capabilities, got nil")
	}
	subjectTypes := sc.SubjectTypes
	if len(subjectTypes) != 1 || subjectTypes[0] != "user" {
		t.Errorf("default SubjectTypes = %v, want [user]", subjectTypes)
	}
	actions := sc.ActionVocabulary
	if len(actions) != 2 || actions[0] != "appoint" || actions[1] != "remove" {
		t.Errorf("default ActionVocabulary = %v, want [appoint remove]", actions)
	}
}
