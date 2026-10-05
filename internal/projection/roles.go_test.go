package projection

import (
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/diagnostic"
)

// D2 的角色交集判定。与 D1 的分拣一样，它只在 internal/projection 一处实现，
// 这组测试是它的决定性验收：每条都写成「若判定被写成别的样子就变红」。
//
// 判定输入两路：
//   - readable_by：CapIR field_grants 声明的角色维度（P1 已落产物）
//   - known roles：CapIR Permissions.Roles 声明的 rbac 角色表
//
// 无 rbac 角色表时**不做**静态角色存在性判定（任务书 S1-P2）——此时交集为
// 「未知」而非「空」，字段仍然受限、仍必须受运行时过滤，但不因此报错。

// KnownRoles 抽取 CapIR Permissions.Roles 里的角色名。它是「已知角色」的唯一
// 定义：无 Permissions、无 Roles、Roles 为空，三者都返回空集，调用方据此
// 跳过静态判定。
func TestKnownRoles(t *testing.T) {
	tests := []struct {
		name string
		perm *capir.PermissionPolicy
		want []string
	}{
		{
			name: "无 permissions → 无已知角色",
			perm: nil,
			want: nil,
		},
		{
			name: "有 permissions 但无 roles → 无已知角色（不做存在性判定）",
			perm: &capir.PermissionPolicy{OwnershipField: "owner"},
			want: nil,
		},
		{
			name: "roles 为空切片 → 无已知角色",
			perm: &capir.PermissionPolicy{Roles: []capir.RoleGrant{}},
			want: nil,
		},
		{
			name: "取全部角色名并去重排序",
			perm: &capir.PermissionPolicy{Roles: []capir.RoleGrant{
				{Role: "sales", Actions: []capir.ActionGrant{{Action: "read", Scope: "standard"}}},
				{Role: "finance", Actions: []capir.ActionGrant{{Action: "read", Scope: "standard"}}},
				{Role: "sales", Actions: []capir.ActionGrant{{Action: "update", Scope: "standard"}}},
			}},
			want: []string{"finance", "sales"},
		},
		{
			// A role name is the whole identity here. An empty one would
			// intersect with nothing and read as "that role does not exist",
			// which is a claim about a declaration the compiler cannot make.
			name: "空角色名被丢弃，不进入已知角色集",
			perm: &capir.PermissionPolicy{Roles: []capir.RoleGrant{
				{Role: "", Actions: []capir.ActionGrant{{Action: "read", Scope: "standard"}}},
				{Role: "sales"},
			}},
			want: []string{"sales"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := KnownRoles(tc.perm)
			if len(got) != len(tc.want) {
				t.Fatalf("KnownRoles = %v, want %v", got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Fatalf("KnownRoles = %v, want %v", got, tc.want)
				}
			}
		})
	}
}

// 有交集 → 保留字段（编译期不裁），由运行时按主体过滤。这是 G2 的核心翻转：
// 旧行为把 readable_by 一律裁掉，授权角色也拿不到。
func TestRoleIntersectionKeepsField(t *testing.T) {
	verdict := JudgeRoleIntersection(FieldAuthorization{
		Field:      "ssn",
		ReadableBy: []string{"finance", "ghost_role"},
	}, KnownRoles(&capir.PermissionPolicy{Roles: []capir.RoleGrant{
		{Role: "finance"},
		{Role: "sales"},
	}}))
	if !verdict.Reachable {
		t.Fatalf("field with a readable_by role inside the role table must be reachable, got %+v", verdict)
	}
	if verdict.Crop {
		t.Fatalf("a reachable field must not be cropped: %+v", verdict)
	}
	if len(verdict.Matching) != 1 || verdict.Matching[0] != "finance" {
		t.Fatalf("Matching = %v, want [finance] (ghost_role is not declared)", verdict.Matching)
	}
	// 交集非空 ⇒ 不是 unknown。unknown 会让调用方跳过判定，而这里我们确知
	// 有角色能读它。
	if verdict.Unknown {
		t.Fatalf("verdict must not be Unknown when a role table exists: %+v", verdict)
	}
}

// 无交集 → 无人能读。crop 为真表示编译期必须裁掉（否则数据进入默认响应），
// 并由调用方在「被 PS 消费」时报 PRES-PROJ-001。
func TestRoleIntersectionEmptyCropsField(t *testing.T) {
	verdict := JudgeRoleIntersection(FieldAuthorization{
		Field:      "ssn",
		ReadableBy: []string{"ghost_role"},
	}, KnownRoles(&capir.PermissionPolicy{Roles: []capir.RoleGrant{
		{Role: "finance"},
		{Role: "sales"},
	}}))
	if !verdict.Crop {
		t.Fatalf("field whose readable_by has no intersection with the role table must be cropped: %+v", verdict)
	}
	if verdict.Reachable {
		t.Fatalf("no matching role means not reachable: %+v", verdict)
	}
	if verdict.Unknown {
		t.Fatalf("a declared role table makes emptiness knowable, not unknown: %+v", verdict)
	}
}

// 无 rbac 角色表 → 不做静态角色存在性判定。此时不能报「角色不存在」——
// 角色可能由 SRA 运行时或别的实体声明，编译器看不到就是不知道，不是没有。
// 但字段仍受限：crop 仍为真，受限字段仍必须受运行时过滤。
func TestRoleIntersectionWithoutRoleTableIsUnknownButStillRestricted(t *testing.T) {
	for _, known := range [][]string{nil, {}} {
		verdict := JudgeRoleIntersection(FieldAuthorization{
			Field:      "ssn",
			ReadableBy: []string{"finance"},
		}, known)
		if !verdict.Unknown {
			t.Fatalf("no role table must yield Unknown, got %+v (known=%v)", verdict, known)
		}
		if verdict.Reachable {
			t.Fatalf("without a role table reachability is unknown, not true: %+v", verdict)
		}
		if !verdict.Crop {
			t.Fatalf("without a role table the field is still restricted and must still be cropped: %+v", verdict)
		}
		if len(verdict.Matching) != 0 {
			t.Fatalf("Matching = %v, want empty when no role table exists", verdict.Matching)
		}
	}
}

// 授权元数据不得含框架词法：判定只认角色名，不认任何 target / 运行时概念。
// 这里的守卫是结构性的——verdict 里没有可以塞框架词的位置。
func TestVerdictHasNoFrameworkVocabulary(t *testing.T) {
	verdict := JudgeRoleIntersection(FieldAuthorization{
		Field:      "ssn",
		ReadableBy: []string{"finance"},
	}, KnownRoles(&capir.PermissionPolicy{Roles: []capir.RoleGrant{{Role: "finance"}}}))
	// 若将来给 Verdict 加字段（如 filter_by_framework、laravel_gate 等），
	// 这条测试不会自动变红——它守的是「判定结果只由角色名决定」这一条：
	// 同样的输入在任何 target 下必须给出同样的结论，因为这里不读 target。
	if verdict.Crop || !verdict.Reachable {
		t.Fatalf("verdict must be target-independent: %+v", verdict)
	}
}

// 角色交集的 warning 走 PRES-PROJ-008，且只在「有交集、字段被保留」时发。
// 逐条反证：改成「任何 restricted 字段都发」或「从不发」都会变红。
func TestRuntimeFilteringWarnings(t *testing.T) {
	grants := Grants{
		"Customer": {
			"ssn":        {ReadableBy: []string{"finance"}},
			"cost_price": {ReadableBy: []string{"ghost_role"}},
			"vendor_ref": {ReadableBy: []string{"finance", "ghost_role"}},
		},
	}
	known := map[string][]string{
		"Customer": {"finance", "sales"},
	}
	diags := RuntimeFilteringDiagnostics(grants, known)
	codes := map[string]int{}
	for _, d := range diags {
		if d.Code != "PRES-PROJ-008" {
			t.Fatalf("unexpected code %s (%s); only PRES-PROJ-008 is allocated to this stage", d.Code, d.Message)
		}
		if d.Severity != diagnostic.SeverityWarning {
			t.Fatalf("PRES-PROJ-008 must be a warning, got %s", d.Severity)
		}
		codes[d.Location]++
	}
	// ssn 与 vendor_ref 交集非空 → 各一条；cost_price 无交集 → 不发。
	if len(diags) != 2 {
		t.Fatalf("got %d warnings %v, want 2 (ssn, vendor_ref)", len(diags), codes)
	}
	if codes["Customer.ssn"] != 1 || codes["Customer.vendor_ref"] != 1 {
		t.Fatalf("warning locations = %v, want one each at Customer.ssn and Customer.vendor_ref", codes)
	}
	if codes["Customer.cost_price"] != 0 {
		t.Fatalf("cost_price has no role intersection and is cropped, so it must not warn: %v", codes)
	}
}

// 无 rbac 角色表时不得发 warning：任务书明写「无 rbac 角色表时不做静态角色
// 存在性判定」。这条断言在「无条件发 warning」的错误实现下变红。
func TestRuntimeFilteringWarningsSkipWhenNoRoleTable(t *testing.T) {
	grants := Grants{
		"Customer": {"ssn": {ReadableBy: []string{"finance"}}},
		"Order":    {"total": {ReadableBy: []string{"finance"}}},
	}
	diags := RuntimeFilteringDiagnostics(grants, map[string][]string{})
	if len(diags) != 0 {
		t.Fatalf("no role table ⇒ no static role judgment ⇒ no warning; got %d: %+v", len(diags), diags)
	}
}

// warning 必须确定性：map 迭代顺序不得撕碎诊断序列。
func TestRuntimeFilteringDiagnosticsDeterministic(t *testing.T) {
	grants := Grants{
		"Zebra":  {"a": {ReadableBy: []string{"r1"}}},
		"Apple":  {"b": {ReadableBy: []string{"r1"}}},
		"Mango":  {"c": {ReadableBy: []string{"r1"}}},
		"Banana": {"d": {ReadableBy: []string{"r1"}}},
	}
	known := map[string][]string{
		"Zebra": {"r1"}, "Apple": {"r1"}, "Mango": {"r1"}, "Banana": {"r1"},
	}
	first := RuntimeFilteringDiagnostics(grants, known)
	for i := 0; i < 20; i++ {
		again := RuntimeFilteringDiagnostics(grants, known)
		if len(again) != len(first) {
			t.Fatalf("run %d: %d diagnostics, first run had %d", i, len(again), len(first))
		}
		for j := range first {
			if again[j].Location != first[j].Location || again[j].Message != first[j].Message {
				t.Fatalf("run %d diag %d differs: %q vs %q", i, j, again[j].Location, first[j].Location)
			}
		}
	}
	want := []string{"Apple.b", "Banana.d", "Mango.c", "Zebra.a"}
	if len(first) != len(want) {
		t.Fatalf("got %d diagnostics, want %d", len(first), len(want))
	}
	for i, loc := range want {
		if first[i].Location != loc {
			t.Fatalf("diagnostics[%d].Location = %q, want %q (full order %v)", i, first[i].Location, loc, diagLocations(first))
		}
	}
}

func diagLocations(diags []diagnostic.Diagnostic) []string {
	out := make([]string, 0, len(diags))
	for _, d := range diags {
		out = append(out, d.Location)
	}
	return out
}
