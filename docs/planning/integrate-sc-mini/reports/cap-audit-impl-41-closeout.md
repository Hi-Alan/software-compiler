# 能力审计 · impl-41 closeout（CONF-REL-01：`KERN-REL-002…009` 注册与接线）

- **日期**：2026-10-20
- **批次**：波次 6 / impl-41（M 面）
- **依据**：`docs/planning/integrate-sc-mini/code-mapping.md` §4.3；
  `spec/02-kernel.md` §2.5 / §2.5.1；`internal/bir/validate.go`；
  `reports/cap-audit-index-reconciliation-2026-10-19.md` P1 `CONF-REL-01`
- **范围**：只做 `KERN-REL` 段。未开任何新号族、未 regen golden、未跑全量 x6、
  未改 `internal/lower/**`、未 commit、未写 memory

## 1. 事实基线（改动前）

| 事实 | 证据 |
|------|------|
| 映射表承诺 8 个号，码表只有 1 个 | `code-mapping.md` §4.3 有 `KERN-REL-002…009`；`internal/diagnostic/codes.go` 只有 `KERN-REL-001` |
| 闭集无判定 | `internal/bir/validate.go` 的 relation/field 循环只查标识符格式、type、target；`strength`/`on_delete` 的词表成员资格**只在 lower 的防御性检查里**（`internal/lower/lower.go:327-361`，报 `KERN-008` 文本），BIR 面放行 |
| 重名无判定（relation–relation） | 同名判断合并为 `relationNames[r.Name] || fieldNames[r.Name]`，一律 `KERN-008`（`validate.go:319-322` 改动前） |
| `set_null` 与 `required` 无判定 | `validateRelationStrength` 只判 strength × on_delete 的组合合法性，不读 `Field.Required` |
| 同字段双锚无判定 | 无 `via` 作者面，见 §4 |

## 2. 交付

| 项 | 路径 | 说明 |
|----|------|------|
| 码表 | `internal/diagnostic/codes.go` | 新增 `KERN-REL-002…009` 八条，`KERN-REL-001` 移入新的 `KERN-REL-*` 段注释块。**002/005/006/009 = active；003/004/007/008 = reserved** |
| 闭集单点 | `internal/bir/validate.go` | `allowedStrengths` / `allowedOnDelete` 两个闭集 + `validateEdgeVocabulary`：Relation 边与 reference Field 边共用同一个判定函数，不复制逻辑 |
| 接线 002 | `validate.go` relation 循环 | `relationNames[r.Name]` → `KERN-REL-002`；`fieldNames[r.Name]` → 仍 `KERN-008` |
| 接线 005/006 | `validate.go` 两处循环 | field 循环与 relation 循环各调用一次 `validateEdgeVocabulary`；Location 分别落到 `.strength` / `.on_delete` |
| 接线 009 | `validate.go` field 循环 | `type=reference` ∧ `on_delete=set_null` ∧ `required` → `KERN-REL-009` @ `.on_delete` |
| 规范正文 | `spec/02-kernel.md` §2.5.1 | 新增三条 MUST：strength 闭集 → `KERN-REL-005`、on_delete 闭集 → `KERN-REL-006`、`set_null` 要求可空 → `KERN-REL-009`（并写明该条只在 Field 边可判定） |
| 规范正文 | `spec/02-kernel.md` §3.1 | `Relation.name` 唯一性行补「违反 MUST 报 `KERN-REL-002`」——002 的规范挂点 |
| 诊断表 | `spec/02-kernel.md` §5 | 补 `KERN-REL-002…009` 八行，reserved 三条逐行注明原因 |
| 负例 | `internal/bir/relation_diagnostics_test.go`（新） | 002/005×2 载体/006×2 载体/009 + 两个负向对照（见 §6） |
| 复用 | `internal/bir/field_visibility_test.go` | `validateInlineDoc` 拆出 `loadInlineDocDiagnostics`（返回完整诊断，供 Location 断言），行为不变 |

### 2.1 002 的选型：relation–field 同名留在 `KERN-008`

任务允许「`KERN-008` 或 `KERN-002`」，选 **`KERN-008`**：

- `KERN-008` 的既有 meaning 是「relation is malformed (bad name, unsupported
  type, or **conflicting member**)」，relation 与 field 同名正是「与另一成员冲突」。
- 该归属**已被 golden 钉死**：`conformance/level-1/negative/duplicate-members/expected/diagnostics.json`
  断言 `{"code":"KERN-008", "message":"relation name \"name\" conflicts with another entity member", "location":"entities[0].relations[0].name"}`。
  改指 `KERN-002` 需 regen golden，本批禁止。
- `KERN-002` 的语义是「field 名重复 / 与注入系统列冲突」，主语是 Field；
  把 Relation 名冲突塞进去会扩大其语义面。

因此拆分后：relation–relation 走 `KERN-REL-002`（新），relation–field 保持
`KERN-008`（不动）。`TestRelationNameCollisionWithFieldStaysKERN008` 钉住两侧。

## 3. 009 为何只在 Field 边接线

`Relation`（`collection`）自身没有 `required` 位：它的「可空性」体现在 detail
侧的参考字段上（`spec/02` §2.5.1 EdgeCarrier）。因此「`set_null` + required」
在 Relation 边**不可判定**；detail 回指字段是 `Field`，已由同一循环覆盖，不会漏。
规范正文也写明了这一限定，避免读成「Relation 边豁免」。

## 4. 003/004/007/008 为何 Reserved

### 4.1 003 / 004 / 008：作者面不存在

| 码 | 条件 | 不可表达的原因 |
|----|------|----------------|
| `KERN-REL-003` | `relation.via` 不解析为 `<Entity>.<field>` | BIR 无 `via` 键 |
| `KERN-REL-004` | `relation.via` 指向非 reference 字段 | 同上 |
| `KERN-REL-008` | `relation.inverse.name` 与另一 relation 冲突 | BIR 无 `inverse` 键 |

证据：

```bash
grep -nE '\bvia\b|\binverse\b' schemas/business.ir.schema.yaml   # 0 命中
sed -n '300,308p' internal/bir/types.go                          # Relation{Name,Type,Target,Strength,OnDelete}
```

schema 的 `additionalProperties: false` 路径会把 `via` / `inverse` 直接判为未知键，
即条件**不可构造**。故零抛出点，**不伪造**：三条均为 `StatusReserved`，
`TestReservedKernelCodesHaveNoRaisingSite` 现由 skip 转为实跑并守住「Reserved 不得被抛出」。

### 4.2 007：可判定，但已被 `KERN-010` 占用

`via` 缺失时的可判定替身是「同一 detail 回指字段被两个 collection 声明」。
该条件在 BIR 里等价于「同一 Entity 两条 collection 指向同一 target」（同一
`(E,D)` 对下，D 的回指字段由 `KERN-010` 保证至多一个），而**这一形态已经由
`KERN-010` 抛出**，且被 golden 逐字钉住：

```
conformance/level-1/negative/duplicate-edges/expected/diagnostics.json
  {"code": "KERN-010", ..., "location": "entities[0].relations[1].target"}
```

若改由 `KERN-REL-007` 抛出，必须 regen 该 golden（本批禁止），且会对同一根因
产生双码报告（违背 impl-39 确立的「同一根因只出一条码」）。故 007 取
**Reserved + 本 closeout**：条件**没有静默**，只是归属号是 `KERN-010`。
后续若要正名（把 relation 侧 `KERN-010` 改归 `KERN-REL-007`），需一次显式的
golden 变更批次，不属本批。

## 5. 保留码的状态门（任务第 4 项）

`internal/diagnostic/status_consumer_test.go`：

- `TestActiveKernelCodesHaveARaisingSite` — 002/005/006/009 由 `validate.go` 抛出，PASS。
- `TestReservedKernelCodesHaveNoRaisingSite` — 此前因「KERN 全 active」**skip**；
  本次首次真正生效（reserved 集合非空），PASS，且验证 003/004/007/008 在
  非白名单 Go 文件里零字面量。

## 6. 测试

| 用例 | 断言 |
|------|------|
| `TestRelationDeclarationDiagnostics/duplicate-relation-name` | `KERN-REL-002` @ `entities[0].relations[1].name` |
| `.../relation-strength-outside-closed-set` | `KERN-REL-005` @ `entities[0].relations[0].strength` |
| `.../reference-strength-outside-closed-set` | `KERN-REL-005` @ `entities[1].fields[0].strength`（同一码，另一载体） |
| `.../relation-on-delete-outside-closed-set` | `KERN-REL-006` @ `entities[0].relations[0].on_delete` |
| `.../reference-on-delete-outside-closed-set` | `KERN-REL-006` @ `entities[1].fields[0].on_delete` |
| `.../set-null-on-required-reference` | `KERN-REL-009` @ `entities[1].fields[0].on_delete` |
| `TestRelationNameCollisionWithFieldStaysKERN008` | relation–field 同名 → `KERN-008`，且**不**出 `KERN-REL-002` |
| `TestRelationVocabularyCleanDoc`（3 例） | 省略属性 / `lookup`+`set_null`（optional）/ `master_detail`+`cascade` 均不出任何已接线的关系码（防误报） |

常量 `reparent` 在闭集内，故只由 `KERN-REL-001` 判其**位置**（仅自引用边），
不进 006。

## 7. 验收

```bash
GOMODCACHE=/Users/edo/go/pkg/mod GOPROXY=off \
  go test ./internal/bir/... ./internal/diagnostic/... -count=1
# ok  internal/bir
# ok  internal/diagnostic

GOMODCACHE=/Users/edo/go/pkg/mod GOPROXY=off \
  go test ./internal/compile/... -count=1 -run MasterDetail
# ok  (KERN-REL-001 先例未回归)
```

附加核查（非本批验收项）：`go test ./internal/conformance/... -count=1` 有
**1 例失败** `TestAnalyticsArtifactRunnerPassesItsOwnGoldens`（`median` 少
`COALESCE(...,0)`）。**与本次改动无关**——在 HEAD `66abbd4` 的独立 worktree 上
同一用例同样失败（已实测），属既有基线漂移（`CONF-RPT-02` 记的「golden 未 regen」
记账）。本批未触碰、未 regen。

## 8. 残余

1. **`internal/lower/lower.go:329` 的 `onDeleteClosedSet` 缺 `reparent`**：
   自引用边 `on_delete: reparent` 现在能过 BIR（`KERN-REL-001` 与
   `KERN-REL-006` 都允许），但会在 lower 以 `KERN-008` 文本失败。这是
   spec 四值词表与 lower 三值词表的历史差，非本批引入；改它属 lower 行为变更，
   超出「只碰非改不可」范围，留给后续批次（与 `CONF-REL-02` 同源）。
2. **lower 的防御性闭集检查**（`validateRelationFacts`）现在与 BIR 面重叠。
   BIR 是声明面权威，lower 是后半防御（输入也可能是 CapIR），暂不删除；
   若要收口，应改为「BIR 已判两值，lower 只判 `reparent` 的投影能力」。
3. **`code-mapping.md` §4.3 未逐行标 reserved**：该表头部已声明「状态真值以
   `internal/diagnostic/codes.go` 为准」，本批不复制状态，避免第三份真值。
4. `schemas/business.ir.schema.yaml` 的 `strength` / `on_delete` 已用 `enum`
   表达闭集，与 `KERN-REL-005/006` 一致；但 schema 只服务编辑期，运行期权威
   仍是 `validate.go`（`CONF-REL-02` 的 enum 全四值处置见 impl-42）。

## 9. 边界遵守

- 未开 `KERN-REL` 以外新号；`KERN-REL-002…009` 全部取自 `code-mapping.md` §4.3。
- 未伪造 003/004/007/008 抛出点；未 regen golden；未跑全量 x6；未 commit；未写 memory。
- 改动仅：`internal/diagnostic/codes.go`、`internal/bir/validate.go`、
  `internal/bir/relation_diagnostics_test.go`（新）、
  `internal/bir/field_visibility_test.go`（仅拆出 loader 取诊断列表）、
  `spec/02-kernel.md`（§3.1 / §2.5.1 / §5）、本 closeout、对账报告 §1/§4/附录 8、
  `tasks/capability-audit-wave6.md`（41 行勾选）、`PROGRESS.md`（§0 下一步 → impl-42）。
