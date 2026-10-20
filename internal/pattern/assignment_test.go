package pattern_test

// assignment_test.go — M1-T5: Assignment Pattern 直接测试套件。
//
// 覆盖计划 phase1-production-readiness M1-T5 三组断言：
//   - Valid:    mode=assignee_field/reassign_owner + actions 全词汇 [assign, reassign, claim]
//   - Invalid:  unknown action / empty mode / unknown mode / empty field /
//               非法 claim_own_created / 非法 multiplicity / group_field 不存在
//   - CapIR projection 验证: AssignmentCapabilities 各字段投影正确

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/pattern"
)

func assignmentHost() pattern.HostEntity {
	return pattern.HostEntityFrom(
		"Ticket",
		"工单",
		[]pattern.HostField{
			{Name: "title", Type: "string", Required: true},
			{Name: "assignee", Type: "string"},
			{Name: "team", Type: "string"},
		},
		[]string{"title"},
		[]string{"title", "assignee"},
	)
}

func TestAssignmentExpandValidFullVocab(t *testing.T) {
	got, err := pattern.AssignmentPattern{}.Expand(pattern.ExpandContext{
		Entity: assignmentHost(),
		Params: map[string]any{
			"mode":              "assignee_field",
			"field":             "assignee",
			"group_field":       "team",
			"allow_group":       true,
			"multiplicity":      "multi",
			"actions":           []any{"assign", "reassign", "claim"},
			"claim_own_created": "allow",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Entity != "Ticket" {
		t.Fatalf("entity = %q", got.Entity)
	}
	want := &capir.AssignmentCapabilities{
		Mode:            "assignee_field",
		Field:           "assignee",
		GroupField:      "team",
		AllowGroup:      true,
		Multiplicity:    "multi",
		Actions:         []string{"assign", "reassign", "claim"},
		ClaimOwnCreated: "allow",
	}
	if !reflect.DeepEqual(got.Assignment, want) {
		t.Fatalf("assignment = %#v, want %#v", got.Assignment, want)
	}
}

func TestAssignmentExpandDefaultActions(t *testing.T) {
	// Actions omitted → default [assign, reassign]; multiplicity omitted → single.
	got, err := pattern.AssignmentPattern{}.Expand(pattern.ExpandContext{
		Entity: assignmentHost(),
		Params: map[string]any{
			"mode":  "reassign_owner",
			"field": "assignee",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.Assignment.Actions, []string{"assign", "reassign"}) {
		t.Fatalf("default actions = %v, want [assign reassign]", got.Assignment.Actions)
	}
	if got.Assignment.Multiplicity != "single" {
		t.Fatalf("default multiplicity = %q, want single", got.Assignment.Multiplicity)
	}
}

func TestAssignmentExpandInvalid(t *testing.T) {
	cases := []struct {
		name   string
		params map[string]any
		want   string // 错误信息子串；空 = 只要求报错
	}{
		{
			name:   "empty mode",
			params: map[string]any{"field": "assignee"},
			want:   "mode",
		},
		{
			name:   "unknown mode",
			params: map[string]any{"mode": "auto", "field": "assignee"}, // "auto" 非合法枚举
			want:   "PAT-002",
		},
		{
			name:   "empty field",
			params: map[string]any{"mode": "assignee_field"},
			want:   "field",
		},
		{
			name:   "field not on host",
			params: map[string]any{"mode": "assignee_field", "field": "nonexistent"},
			want:   "PAT-003",
		},
		{
			name:   "unknown action",
			params: map[string]any{"mode": "assignee_field", "field": "assignee", "actions": []any{"delegate"}},
			want:   "PAT-002",
		},
		{
			name:   "invalid claim_own_created",
			params: map[string]any{"mode": "assignee_field", "field": "assignee", "actions": []any{"claim"}, "claim_own_created": "sometimes"},
			want:   "claim_own_created",
		},
		{
			name:   "invalid multiplicity",
			params: map[string]any{"mode": "assignee_field", "field": "assignee", "multiplicity": "both"},
			want:   "multiplicity",
		},
		{
			name:   "group_field not on host",
			params: map[string]any{"mode": "assignee_field", "field": "assignee", "allow_group": true, "group_field": "org"},
			want:   "PAT-003",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := pattern.AssignmentPattern{}.Expand(pattern.ExpandContext{
				Entity: assignmentHost(),
				Params: tc.params,
			})
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if tc.want != "" && !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error %q does not contain %q", err.Error(), tc.want)
			}
		})
	}
}

// TestAssignmentRegistryIntegration — M1 验收：DefaultRegistry 包含 assignment，
// 且经 ExpandEntity 端到端投影 CapIR（非直接调用 Pattern.Expand）。
func TestAssignmentRegistryIntegration(t *testing.T) {
	registered := false
	for _, n := range pattern.DefaultRegistry().KnownNames() {
		if n == "assignment" {
			registered = true
			break
		}
	}
	if !registered {
		t.Fatal("DefaultRegistry 未注册 assignment pattern")
	}
	caps, _, err := pattern.DefaultRegistry().ExpandEntity(assignmentHost(), []pattern.PatternRef{
		{Name: "assignment", Params: map[string]any{"mode": "assignee_field", "field": "assignee"}},
	})
	if err != nil {
		t.Fatalf("ExpandEntity: %v", err)
	}
	if caps.Assignment == nil {
		t.Fatal("expected Assignment capabilities from registry expansion")
	}
	if caps.Assignment.Field != "assignee" {
		t.Fatalf("assignment.field = %q, want assignee", caps.Assignment.Field)
	}
}
