package projection

import (
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
)

// D1 的三类分拣只在 RestrictedFields 一处实现。这组测试是它的决定性验收：
// 每条都写成「若分拣被写成别的样子就变红」，而不是「跑通即通过」。

func TestRestrictedFieldsSorting(t *testing.T) {
	tests := []struct {
		name   string
		grants []capir.FieldGrant
		want   []string
	}{
		{
			name:   "readable_by 非空即受限",
			grants: []capir.FieldGrant{{Field: "ssn", ReadableBy: []string{"finance"}}},
			want:   []string{"ssn"},
		},
		{
			name: "仅有 writable_by 不受限",
			grants: []capir.FieldGrant{
				{Field: "cost_price", WritableBy: []string{"finance"}},
			},
			want: nil,
		},
		{
			name: "readable_by 与 writable_by 并存时按 readable_by 判为受限",
			grants: []capir.FieldGrant{
				{Field: "ssn", ReadableBy: []string{"finance"}, WritableBy: []string{"finance"}},
			},
			want: []string{"ssn"},
		},
		{
			// A record-level grant is one with no Field. Today's org-scope /
			// sharing patterns leave ReadableBy empty too, so this case
			// deliberately declares readable_by: without the Field=="" rule it
			// would be classified as a restricted field named "", which is
			// indistinguishable from a real field in the emitted set.
			name: "记录级 grant 即使带 readable_by 也不混入字段集合",
			grants: []capir.FieldGrant{
				{Name: "org-scope:finance", Predicate: "user_has_role(finance)", ReadableBy: []string{"finance"}},
			},
			want: nil,
		},
		{
			name: "记录级与字段级混合时只取字段级",
			grants: []capir.FieldGrant{
				{Name: "org-scope", Predicate: "user_has_role(x)"},
				{Field: "ssn", ReadableBy: []string{"finance"}},
			},
			want: []string{"ssn"},
		},
		{
			name: "多字段按字典序返回",
			grants: []capir.FieldGrant{
				{Field: "ssn", ReadableBy: []string{"finance"}},
				{Field: "cost_price", ReadableBy: []string{"finance"}},
				{Field: "email", ReadableBy: []string{"sales"}},
			},
			want: []string{"cost_price", "email", "ssn"},
		},
		{
			name:   "无 grant 时受限集为空",
			grants: nil,
			want:   nil,
		},
		{
			name: "空 ReadableBy 切片等同未声明",
			grants: []capir.FieldGrant{
				{Field: "ssn", ReadableBy: []string{}},
			},
			want: nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := RestrictedFields(tc.grants)
			if len(got) != len(tc.want) {
				t.Fatalf("RestrictedFields = %v, want %v", got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Fatalf("RestrictedFields = %v, want %v", got, tc.want)
				}
			}
		})
	}
}

// RestrictedFields 必须返回新切片：调用方（Lower）持有它，若与 grant 内部
// 共享底层数组，裁剪逻辑就可能改到 CapIR 的输入。
func TestRestrictedFieldsDoesNotAliasInput(t *testing.T) {
	grants := []capir.FieldGrant{
		{Field: "ssn", ReadableBy: []string{"finance"}},
		{Field: "cost_price", ReadableBy: []string{"finance"}},
	}
	got := RestrictedFields(grants)
	if len(got) != 2 {
		t.Fatalf("expected 2 restricted fields, got %v", got)
	}
	got[0] = "MUTATED"
	if grants[0].Field == "MUTATED" {
		t.Fatalf("RestrictedFields aliases the grant input: %q", grants[0].Field)
	}
}

// EntityProjection 的 S1 阶段不变量：GetKeys ≡ ListKeys。这不是「碰巧相等」
// 的观察，而是一条被固定的契约——S3a 引入 detail 视图种类后才允许分开。
// 测试对多个实体断言两条切片逐元素相等，使任何一侧被单独填充都立刻变红。
func TestEntityProjectionGetKeysEquivListKeys(t *testing.T) {
	grants := Grants{
		"Customer": {"ssn": {ReadableBy: []string{"finance"}}},
		"Order":    {},
	}
	proj := NewProjection(Authorization{Grants: grants})
	if len(proj.Entities) != 2 {
		t.Fatalf("entities = %d, want 2 (Customer + Order)", len(proj.Entities))
	}
	for _, ep := range proj.Entities {
		if len(ep.ListKeys) != len(ep.GetKeys) {
			t.Fatalf("entity %s: GetKeys ≡ ListKeys violated: %d vs %d",
				ep.Entity, len(ep.ListKeys), len(ep.GetKeys))
		}
		for i := range ep.ListKeys {
			if ep.ListKeys[i] != ep.GetKeys[i] {
				t.Fatalf("entity %s: GetKeys ≡ ListKeys violated at %d: %q vs %q",
					ep.Entity, i, ep.GetKeys[i], ep.ListKeys[i])
			}
		}
	}
}

// 受限集落入 entities 段。per-view 的 Cropped 不作实体受限集来源：视图级的
// 裁剪记录只描述该视图的投影结果，实体级受限集来自授权集本身。
func TestNewProjectionEntitiesCarryAuthTrimmed(t *testing.T) {
	grants := Grants{
		"Customer": {
			"ssn":        {ReadableBy: []string{"finance"}},
			"cost_price": {ReadableBy: []string{"finance", "gm"}},
		},
		"Order": {},
	}
	proj := NewProjection(Authorization{Grants: grants})

	byEntity := map[string]EntityProjection{}
	for _, ep := range proj.Entities {
		byEntity[ep.Entity] = ep
	}
	cust, ok := byEntity["Customer"]
	if !ok {
		t.Fatalf("Customer missing from entities: %+v", proj.Entities)
	}
	if len(cust.AuthTrimmed) != 2 || cust.AuthTrimmed[0] != "cost_price" || cust.AuthTrimmed[1] != "ssn" {
		t.Fatalf("Customer AuthTrimmed = %v, want [cost_price ssn]", cust.AuthTrimmed)
	}
	// FieldAuthorizations 是运行时过滤所需的角色维度，必须逐字段保留。
	if len(cust.FieldAuthorizations) != 2 {
		t.Fatalf("Customer FieldAuthorizations = %d entries, want 2", len(cust.FieldAuthorizations))
	}
	authByField := map[string][]string{}
	for _, fa := range cust.FieldAuthorizations {
		authByField[fa.Field] = fa.ReadableBy
	}
	if got := authByField["ssn"]; len(got) != 1 || got[0] != "finance" {
		t.Fatalf("ssn readable_by = %v, want [finance]", got)
	}
	if got := authByField["cost_price"]; len(got) != 2 {
		t.Fatalf("cost_price readable_by = %v, want 2 roles", got)
	}

	// 无受限字段的实体仍会出现，但 AuthTrimmed 为空——「没有 grant」与
	// 「有 grant 但都 writable-only」在产物上不可区分，这是有意的：
	// 两者都不裁。
	order := byEntity["Order"]
	if len(order.AuthTrimmed) != 0 {
		t.Fatalf("Order AuthTrimmed = %v, want empty", order.AuthTrimmed)
	}
	if len(order.FieldAuthorizations) != 0 {
		t.Fatalf("Order FieldAuthorizations = %v, want empty", order.FieldAuthorizations)
	}
}

// AuthTrimmed 与 FieldAuthorizations 必须成对出现：只记其一意味着运行时
// 知道「这个字段被裁了」却不知道「谁能看到它」。
func TestEntityProjectionAuthTrimmedMatchesFieldAuthorizations(t *testing.T) {
	grants := Grants{
		"Customer": {
			"ssn":        {ReadableBy: []string{"finance"}},
			"cost_price": {ReadableBy: []string{"finance"}},
		},
		"Product": {
			"supplier_cost": {ReadableBy: []string{"finance"}},
		},
	}
	proj := NewProjection(Authorization{Grants: grants})
	for _, ep := range proj.Entities {
		if len(ep.AuthTrimmed) != len(ep.FieldAuthorizations) {
			t.Fatalf("entity %s: AuthTrimmed %d != FieldAuthorizations %d",
				ep.Entity, len(ep.AuthTrimmed), len(ep.FieldAuthorizations))
		}
		for i, field := range ep.AuthTrimmed {
			if ep.FieldAuthorizations[i].Field != field {
				t.Fatalf("entity %s: AuthTrimmed[%d]=%q but FieldAuthorizations[%d]=%q",
					ep.Entity, i, field, i, ep.FieldAuthorizations[i].Field)
			}
			if len(ep.FieldAuthorizations[i].ReadableBy) == 0 {
				t.Fatalf("entity %s: field %q recorded as trimmed with no readable_by — it would be trimmed for everyone",
					ep.Entity, field)
			}
		}
	}
}

// 实体段必须确定性排序：同一份受限集两次构造要产出逐字节相同的 entities，
// 否则 data.projection.yaml 的 golden 会被 map 迭代顺序撕碎。
func TestNewProjectionIsDeterministic(t *testing.T) {
	grants := Grants{
		"Zebra":  {"a": {ReadableBy: []string{"r1"}}},
		"Apple":  {"b": {ReadableBy: []string{"r1"}}},
		"Mango":  {"c": {ReadableBy: []string{"r1"}}},
		"Banana": {"d": {ReadableBy: []string{"r1"}}},
	}
	first := NewProjection(Authorization{Grants: grants})
	second := NewProjection(Authorization{Grants: grants})
	if len(first.Entities) != 4 {
		t.Fatalf("entities = %d, want 4", len(first.Entities))
	}
	for i := range first.Entities {
		if first.Entities[i].Entity != second.Entities[i].Entity {
			t.Fatalf("entity order differs at %d: %q vs %q",
				i, first.Entities[i].Entity, second.Entities[i].Entity)
		}
	}
	want := []string{"Apple", "Banana", "Mango", "Zebra"}
	for i, name := range want {
		if first.Entities[i].Entity != name {
			t.Fatalf("entities[%d] = %q, want %q (full order %v)", i, first.Entities[i].Entity, name, entityNames(first))
		}
	}
}

func entityNames(p *Projection) []string {
	out := make([]string, 0, len(p.Entities))
	for _, ep := range p.Entities {
		out = append(out, ep.Entity)
	}
	return out
}
