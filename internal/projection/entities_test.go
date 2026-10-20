package projection

import (
	"reflect"
	"sort"
	"testing"

	"github.com/Alan/SoftwareCompiler/internal/capir"
	"github.com/Alan/SoftwareCompiler/internal/presentation"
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
//
// ⚠️ **适用范围（2026-10-12 R12 起收窄）**：本断言只对 AggregateViews 与
// DeriveV2 两条派生路径成立，**不再是对 projection 包的全局断言**。
// 同包新增的 DeriveV2FromPS **故意违反**它——它按 sc-mini 的
// backendReadShapes 分开两个端点（list 视图的 RowFields 进 ListKeys，
// form 视图的 InputFields 进 GetKeys），由
// TestDeriveV2FromPSSplitsListAndGet 钉住。见
// reports/R12-l2-ps-driven-keys.md §3。下一个读这条注释的人必须知道：
// 本测试绿**不代表**两个端点处处同形。
//
// 断言在**有内容的**视图上做，这是它唯一有意义的形式。两侧都空时任何实现
// 都满足等式，包括「两侧都不填」这种把契约变成同义反复的实现；所以这里先
// 断言内容非空且等于视图授予集的并集，再断言两条切片逐元素相等。任何一侧被
// 单独填充、或两侧被填成不同的并集，都立刻变红。
func TestEntityProjectionGetKeysEquivListKeys(t *testing.T) {
	grants := Grants{
		"Customer": {"ssn": {ReadableBy: []string{"finance"}}},
		"Order":    {},
	}
	views := []ProjectedView{
		{ID: "customer.list.default", Entity: "Customer", Kind: "list", Mode: "list",
			Granted: []string{"name", "tier"}},
		{ID: "customer.form.default", Entity: "Customer", Kind: "form", Mode: "get",
			Granted: []string{"name", "tier", "phone"}},
		{ID: "order.list.default", Entity: "Order", Kind: "list", Mode: "list",
			Granted: []string{"id", "total"}},
	}
	proj := NewProjection(Authorization{Grants: grants})
	AggregateViews(proj, views)

	if len(proj.Entities) != 2 {
		t.Fatalf("entities = %d, want 2 (Customer + Order)", len(proj.Entities))
	}
	// Non-empty is the precondition, asserted before the equality so a failure
	// says "nothing was aggregated" rather than "two empty slices are equal".
	want := map[string][]string{
		"Customer": {"name", "phone", "tier"},
		"Order":    {"id", "total"},
	}
	for _, ep := range proj.Entities {
		expected, ok := want[ep.Entity]
		if !ok {
			t.Fatalf("unexpected entity %q", ep.Entity)
		}
		if len(ep.ListKeys) != len(expected) {
			t.Fatalf("entity %s: ListKeys = %v, want %v (an empty key set satisfies the invariant trivially)",
				ep.Entity, ep.ListKeys, expected)
		}
		for i := range expected {
			if ep.ListKeys[i] != expected[i] {
				t.Fatalf("entity %s: ListKeys = %v, want %v", ep.Entity, ep.ListKeys, expected)
			}
		}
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

// GetKeys ≡ ListKeys 必须是**结构上**相等，而不是两次独立推导碰巧一致。
// 变异：让 GetKeys 走一条自己的推导（只取 form 视图），等式立刻破。
// 这条测试与上面那条互为对照——上面固定值，这条固定「为什么相等」。
func TestGetKeysIsNotIndependentlyDerived(t *testing.T) {
	views := []ProjectedView{
		{Entity: "Customer", Granted: []string{"name"}},
	}
	proj := NewProjection(Authorization{})
	AggregateViews(proj, views)
	if len(proj.Entities) != 1 {
		t.Fatalf("entities = %d, want 1", len(proj.Entities))
	}
	// GetKeys 必须是 ListKeys 的副本而非同一底层数组：AggregateViews 交出的
	// 是新切片，调用方改一侧不会改另一侧，也不改视图的 Granted。
	ep := &proj.Entities[0]
	ep.GetKeys[0] = "MUTATED"
	if ep.ListKeys[0] != "name" {
		t.Fatalf("GetKeys aliases ListKeys: mutating one changed the other (%q)", ep.ListKeys[0])
	}
	if views[0].Granted[0] != "name" {
		t.Fatalf("GetKeys aliases the view's Granted: %q", views[0].Granted[0])
	}
}

// L2 只能从 L1 的授权后授予集派生。用 Fields（消费集）会得到一个包含被拒字段
// 的键集——那正是「声明了但不交付」的错觉，只是上移了一层。
func TestAggregateViewsUsesGrantedNotConsumption(t *testing.T) {
	views := []ProjectedView{
		{ID: "v", Entity: "Customer", Kind: "list", Mode: "list",
			Fields:  []string{"name", "ssn"},
			Granted: []string{"name"},
			Cropped: []CroppedField{{Field: "ssn", Reason: "authorization"}}},
	}
	proj := NewProjection(Authorization{
		Grants: Grants{"Customer": {"ssn": {ReadableBy: []string{"finance"}}}},
	})
	AggregateViews(proj, views)
	ep := proj.Entities[0]
	if len(ep.ListKeys) != 1 || ep.ListKeys[0] != "name" {
		t.Fatalf("ListKeys = %v, want [name]: a refused field must not appear in a key set that describes a response",
			ep.ListKeys)
	}
}

// 仅有视图、没有任何授权 grant 的实体也必须出现：它的读闭集是真实的，
// 只是其中没有受限字段。若被略去，「没有页面读它」与「这个实体不存在」
// 在产物上就成了一件事。
func TestAggregateViewsAddsViewOnlyEntity(t *testing.T) {
	views := []ProjectedView{
		{ID: "contact.list.default", Entity: "Contact", Kind: "list", Mode: "list",
			Granted: []string{"name", "email"}},
	}
	proj := NewProjection(Authorization{})
	AggregateViews(proj, views)
	if len(proj.Entities) != 1 {
		t.Fatalf("entities = %d, want 1 (Contact has views but no grants)", len(proj.Entities))
	}
	ep := proj.Entities[0]
	if ep.Entity != "Contact" {
		t.Fatalf("entity = %q, want Contact", ep.Entity)
	}
	if len(ep.ListKeys) != 2 || ep.ListKeys[0] != "email" || ep.ListKeys[1] != "name" {
		t.Fatalf("Contact ListKeys = %v, want [email name]", ep.ListKeys)
	}
	if len(ep.AuthTrimmed) != 0 || len(ep.FieldAuthorizations) != 0 {
		t.Fatalf("Contact carries authorization metadata without a grant: %+v", ep)
	}
}

// 全部视图都被授权拒绝的实体仍出现，但键集为空：这是「有页面但它读不到东西」
// 这一事实，与「实体不存在」不同。
func TestAggregateViewsKeepsFullyRefusedEntity(t *testing.T) {
	views := []ProjectedView{
		{ID: "v", Entity: "Customer", Kind: "list", Mode: "list",
			Fields:  []string{"ssn"},
			Cropped: []CroppedField{{Field: "ssn", Reason: "authorization"}}},
	}
	proj := NewProjection(Authorization{
		Grants: Grants{"Customer": {"ssn": {ReadableBy: []string{"ghost"}}}},
	})
	AggregateViews(proj, views)
	if len(proj.Entities) != 1 {
		t.Fatalf("entities = %d, want 1", len(proj.Entities))
	}
	if len(proj.Entities[0].ListKeys) != 0 {
		t.Fatalf("ListKeys = %v, want empty", proj.Entities[0].ListKeys)
	}
	// 空集必须是空切片而非 nil，否则 YAML 上 `list_keys: []` 会变成 `list_keys: null`。
	if proj.Entities[0].ListKeys == nil {
		t.Fatal("ListKeys is nil, want an empty slice so the artifact reads [] rather than null")
	}
}

// 视图引入的实体不在授权 map 里，因此不在 NewProjection 定的序里。聚合后
// 必须重排，否则 data.projection.yaml 的 golden 会被追加顺序撕碎。
func TestAggregateViewsKeepsEntitiesSorted(t *testing.T) {
	views := []ProjectedView{
		{Entity: "Zebra", Granted: []string{"a"}},
		{Entity: "Apple", Granted: []string{"b"}},
		{Entity: "Mango", Granted: []string{"c"}},
	}
	proj := NewProjection(Authorization{
		Grants: Grants{"Mango": {"x": {ReadableBy: []string{"r"}}}, "Zebra": {"y": {ReadableBy: []string{"r"}}}},
	})
	AggregateViews(proj, views)
	want := []string{"Apple", "Mango", "Zebra"}
	got := entityNames(proj)
	if len(got) != len(want) {
		t.Fatalf("entities = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("entities = %v, want %v", got, want)
		}
	}
}

// ProjectedView.Mode 必须与 Kind 一致，且**不得为空**：一个空 mode 的视图在
// S3a 拆分时会静默不进任何一侧的键集。
func TestDeriveRecordsViewMode(t *testing.T) {
	ps := &presentation.Spec{
		Views: []presentation.View{
			{ID: "l", Entity: "E", Kind: "list", Columns: []presentation.ColSpec{{Name: "a"}}},
			{ID: "f", Entity: "E", Kind: "form", Fields: []string{"a"}},
		},
	}
	proj, diags := Derive(ps, Authorization{}, KnownFields{"E": {"a": true}})
	if len(diags) != 0 {
		t.Fatalf("unexpected diagnostics: %+v", diags)
	}
	if len(proj.Views) != 2 {
		t.Fatalf("views = %d, want 2", len(proj.Views))
	}
	for _, v := range proj.Views {
		if v.Mode == "" {
			t.Errorf("view %q has no mode", v.ID)
		}
		if v.Mode != ReadMode(v.Kind) {
			t.Errorf("view %q mode = %q, want %q for kind %q", v.ID, v.Mode, ReadMode(v.Kind), v.Kind)
		}
	}
	if proj.Views[0].Mode != "list" {
		t.Errorf("list view mode = %q, want list", proj.Views[0].Mode)
	}
	if proj.Views[1].Mode != "get" {
		t.Errorf("form view mode = %q, want get", proj.Views[1].Mode)
	}
}

// 未知 kind 不得被排除出键集：映射到实体读侧。schema 是拒绝未知 kind 的闸门，
// 这里保证即使它漏过，视图仍进得了聚合。
func TestReadModeFallsBackToEntityRead(t *testing.T) {
	if got := ReadMode("list"); got != "list" {
		t.Errorf("ReadMode(list) = %q, want list", got)
	}
	if got := ReadMode("form"); got != "get" {
		t.Errorf("ReadMode(form) = %q, want get", got)
	}
	if got := ReadMode("something-new"); got != "get" {
		t.Errorf("ReadMode(something-new) = %q, want get (fallback, not exclusion)", got)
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

// 写路径的拒绝集必须与裁剪集同源，但作为独立的问题回答：前者答「客户端可否
// 设置」，后者答「该字段可否出现在响应里」。今天两者重合，是因为资源形状
// 派生自写入面；`write_only` 落地后才会分叉。
func TestWriteRejectedFieldsMatchesCroppedSet(t *testing.T) {
	tests := []struct {
		name      string
		grants    Grants
		roleTable RoleTables
		entity    string
		want      []string
	}{
		{
			// 「不可读者不可写」：无角色可读 ⇒ 无角色可写。
			name:      "无任何已知角色可读 ⇒ 拒绝写入",
			grants:    Grants{"Customer": {"ssn": {ReadableBy: []string{"ghost"}}}},
			roleTable: RoleTables{"Customer": {"sales"}},
			entity:    "Customer",
			want:      []string{"ssn"},
		},
		{
			// 反向：受限不等于不可写。授权角色可读 ⇒ 仍可写，否则修复就把
			// 授权层变成了全面拒绝。
			name:      "有声明角色可读 ⇒ 不拒绝写入",
			grants:    Grants{"Customer": {"ssn": {ReadableBy: []string{"finance"}}}},
			roleTable: RoleTables{"Customer": {"finance"}},
			entity:    "Customer",
			want:      nil,
		},
		{
			// 无角色表 =编译器看不见运行时角色词汇（D2 Unknown）。读侧照样裁，
			// 写侧必须同步：裁掉意味着该值无处可读，存下来只会消失。
			name:   "无角色表（Unknown）⇒ 与读侧一致仍拒绝写入",
			grants: Grants{"Customer": {"ssn": {ReadableBy: []string{"finance"}}}},
			entity: "Customer",
			want:   []string{"ssn"},
		},
		{
			name:      "未列入 field-security 的字段不受影响",
			grants:    Grants{"Customer": {"ssn": {ReadableBy: []string{"ghost"}}}},
			roleTable: RoleTables{"Customer": {"sales"}},
			entity:    "Vendor",
			want:      nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := NewProjection(Authorization{Grants: tt.grants, RoleTables: tt.roleTable})
			got := p.WriteRejectedFields(tt.entity)
			if len(got) != len(tt.want) {
				t.Fatalf("WriteRejectedFields(%q) = %v, want %v", tt.entity, keysOf(got), tt.want)
			}
			for _, f := range tt.want {
				if !got[f] {
					t.Fatalf("WriteRejectedFields(%q) missing %q, got %v", tt.entity, f, keysOf(got))
				}
			}
		})
	}
}

// DRY 约束的可执行形式：读侧与写侧的判断读同一份授权输入，两条路径不可能
// 各自漂移成不同答案。若有人把 WriteRejectedFields 改写成自己遍历 grants，
// 这个测试仍然绿—— 所以它守的是「今天必须一致」，不是「必须共用同一函数」。
func TestWriteRejectedFieldsEqualsCroppedSetAcrossVerdicts(t *testing.T) {
	cases := []Authorization{
		{Grants: Grants{"E": {"a": {ReadableBy: []string{"ghost"}}}}, RoleTables: RoleTables{"E": {"sales"}}},
		{Grants: Grants{"E": {"b": {ReadableBy: []string{"r1"}}}}, RoleTables: RoleTables{"E": {"r1"}}},
		{Grants: Grants{"E": {"c": {ReadableBy: []string{"r1"}}}}, RoleTables: nil},
		{Grants: Grants{"E": {"d": {ReadableBy: []string{"ghost1", "ghost2"}}}}, RoleTables: RoleTables{"E": {"ghost2"}}},
		{Grants: Grants{"E": {"e": {ReadableBy: nil}}}, RoleTables: RoleTables{"E": {"r1"}}},
		{Grants: nil, RoleTables: RoleTables{"E": {"r1"}}},
	}
	for _, auth := range cases {
		p := NewProjection(auth)
		cropped := p.CroppedSet("E")
		rejected := p.WriteRejectedFields("E")
		if len(cropped) != len(rejected) {
			t.Fatalf("cropped %v but write-rejected %v for %+v", keysOf(cropped), keysOf(rejected), auth.Grants)
		}
		for f := range cropped {
			if !rejected[f] {
				t.Fatalf("field %q cropped but writable for %+v", f, auth.Grants)
			}
		}
	}
}

func TestWriteRejectedFieldsNilProjection(t *testing.T) {
	var p *Projection
	if got := p.WriteRejectedFields("E"); got != nil {
		t.Fatalf("nil projection = %v, want nil", keysOf(got))
	}
}

// writable_by-only 必须既不被裁也不被拒绝写入。这条走AuthorizationFromCapIR
// 而不是手搓Grants：D1 的过滤（仅 WritableBy 的 grant 不算受限）发生在那个
// 桥接函数里，手搓的 Grants 跳过了它，测到的就不是编译器的真实路径。
func TestDeriveV2AuthTrimmedUnionReachable(t *testing.T) {
	cap := &capir.Document{
		InputContract: &capir.InputContract{Entities: []capir.EntityInput{{
			Entity:     "Customer",
			FormFields: []string{"name", "ssn"},
			Fields: []capir.InputField{
				{Name: "name", Type: "string"},
				{Name: "ssn", Type: "string"},
				{Name: "secret", Type: "string", Sensitive: true},
			},
		}}},
		Entities: []capir.EntityCapabilities{{
			Entity: "Customer", EmitSchema: true,
			FieldGrants: []capir.FieldGrant{{Field: "ssn", ReadableBy: []string{"finance"}}},
			Permissions: &capir.PermissionPolicy{Roles: []capir.RoleGrant{{
				Role: "finance", Actions: []capir.ActionGrant{{Action: "read"}},
			}}},
		}},
	}
	dp, diags := DeriveV2(cap)
	if len(diags) != 0 {
		t.Fatal(diags)
	}
	ep := dp.entity("Customer")
	if ep == nil {
		t.Fatal("missing Customer entity projection")
	}
	wantTrimmed := []string{"secret", "ssn"}
	if !reflect.DeepEqual(ep.AuthTrimmed, wantTrimmed) {
		t.Fatalf("AuthTrimmed = %v, want %v (reachable restricted must be listed)", ep.AuthTrimmed, wantTrimmed)
	}
	if len(ep.FieldAuthorizations) != 1 || ep.FieldAuthorizations[0].Field != "ssn" {
		t.Fatalf("FieldAuthorizations = %+v, want one ssn entry", ep.FieldAuthorizations)
	}
}

func TestWriteRejectedFieldsWritableOnlyIsWritable(t *testing.T) {
	auth := AuthorizationFromCapIR([]capir.EntityCapabilities{{
		Entity: "Customer",
		FieldGrants: []capir.FieldGrant{
			{Field: "cost_price", WritableBy: []string{"finance"}},
		},
		Permissions: &capir.PermissionPolicy{Roles: []capir.RoleGrant{{Role: "finance"}}},
	}})
	p := NewProjection(auth)
	if got := p.WriteRejectedFields("Customer"); len(got) != 0 {
		t.Fatalf("writable_by-only field must stay writable, got rejected %v", keysOf(got))
	}
	if got := p.CroppedSet("Customer"); len(got) != 0 {
		t.Fatalf("writable_by-only field must not be cropped, got %v", keysOf(got))
	}
}

func keysOf(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
