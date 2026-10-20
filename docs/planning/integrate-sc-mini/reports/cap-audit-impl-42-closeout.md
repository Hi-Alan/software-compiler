# 能力审计 · impl-42 closeout（CONF-REL-02 残余：注释与 schema 的 `delete_behavior` 闭集）

- **日期**：2026-10-20
- **批次**：波次 6 / impl-42（S 面）
- **依据**：`spec/02-kernel.md` §2.5.1（规范正文，四值 + `reparent` 仅自引用边）；
  `docs/planning/integrate-sc-mini/reports/cap-audit-index-reconciliation-2026-10-19.md`
  表 A `CONF-REL-02`；`reports/cap-audit-impl-41-closeout.md`
- **范围**：只改 `internal/bir/types.go` 注释、`schemas/business.ir.schema.yaml`
  两条 `on_delete` 描述、`internal/render/v2` 一条同族注释勘误，并加一条
  schema↔runtime 漂移守卫测试。
  未改 `internal/bir/validate.go`（impl-41 已做）、未改 `internal/lower/**`、
  未改任何规范正文、未 regen golden、未 commit、未写 memory

## 1. 残余事实（改动前）

| 位置 | 改动前 | 与 §2.5.1 的差 |
|------|--------|----------------|
| `internal/bir/types.go:153`（`Field.OnDelete`） | 注释 `restrict \| set_null \| cascade` | 缺 `reparent`，等于把三值词表当成闭集 |
| `internal/bir/types.go:307`（`Relation.OnDelete`） | 同上 | 同上 |
| `schemas/business.ir.schema.yaml:282`（field `on_delete`） | `enum` 四值，描述仅「RFC-0005 delete behavior; legal space depends on strength」 | enum 正确，但未说明 `reparent` 的自引用限定，读起来像对普通边合法 |
| `schemas/business.ir.schema.yaml:364`（relation `on_delete`） | 同上 | 同上 |

impl-41 已把运行时单点收在 `validate.go` 的 `allowedStrengths` /
`allowedOnDelete` + `validateEdgeVocabulary`（`KERN-REL-005/006`），
`reparent` 的位置由 `KERN-REL-001` 判（`validate.go:892`：`target != e.Name` 即拒）。
本批只把**另外两份表述**拉回同一条定义。

## 2. 交付

| 项 | 路径 | 说明 |
|----|------|------|
| 注释（Field 载体） | `internal/bir/types.go` | `OnDelete` 注释改为：闭集四值 → 合法空间按 `strength` 收窄（`lookup` → `restrict\|set_null`；`master_detail` → `restrict\|cascade`）→ `reparent` 仅自引用边 → 越空间 `KERN-REL-001`、越闭集 `KERN-REL-006` |
| 注释（Relation 载体） | 同上 | 同一条规则，主语改为 relation；两载体逐字同源（EdgeCarrier） |
| schema（field） | `schemas/business.ir.schema.yaml` | 描述改为「四值是**语法级**闭集；语义更窄且依 `strength`；`reparent` 仅自引用边；越空间由 `KERN-REL-001` 拒」+ 显式 informative 注：JSON Schema 无法表达「target 等于声明实体」，故 `reparent` 留在 enum 里 = **语法允许、语义拒绝** |
| schema（relation） | 同上 | 同上 |
| 漂移守卫 | `internal/bir/schema_consistency_test.go` | `TestSchemaContractMatchesRuntimeEnforcer` 新增四条断言：`fields[]/relations[] × strength/on_delete` 的 schema `enum` **等于** `validate.go` 的闭集（等值，不是子集） |
| 顺带勘误 | `internal/render/v2/context_fragments.go` | 原注释写「BIR schema restrict\|set_null\|cascade」，与 schema 实际四值不符（本批改完 schema 后更明显）。改为：`onDeleteValues` 是 **renderer 可投影**的三值集，窄于 BIR 闭集；`reparent` 边无 FK 子句可渲染。**只改注释，集合不动** |

### 2.1 为什么是「值等于」而不是「值 ⊆ runtime」

该测试原有三段（version / pattern / field type）都是 schema ⊆ runtime 的单向检查，
因为 schema 允许超集只是「承诺过多」，而那些枚举的 runtime 侧还会再判。
边属性不同：`on_delete` 只有四值，schema 与 runtime 各有**恰好一套**，
两边任何一侧多一个值都是同一条 MUST 的第二份真值——正是 `CONF-REL-02` 本来的形态。
故这里断言等值，并把理由写进用例注释（新增值必须同时改两处 + §2.5.1）。

反证（实跑，改完即恢复）：

```
--- FAIL: TestSchemaContractMatchesRuntimeEnforcer
    schema fields[].on_delete enum [restrict set_null cascade] != validate.go closed set
    [cascade reparent restrict set_null] (spec/02-kernel.md §2.5.1)
```

### 2.2 schema 层为什么不把 `reparent` 直接删掉

需求问的是「若 schema 对非自引用边允许 `reparent`，改文档说明或保持四值 + informative 注」。
保持四值的原因是**自引用边同样走这个 enum**：Business IR 里 tree 父边就是
`Field{type: reference, target: <自身实体>}`（`spec/02` §2.5.1 EdgeCarrier），
删掉 `reparent` 会让合法的自引用声明在设计契约里不可表达。
要精确表达「仅当 `target == 声明实体名`」需要跨层引用（JSON Schema 在
`entities[].fields[]` 的 subschema 内拿不到所属 entity 的 `name`），
标准 draft 无法表达，故按任务给的第二个选项处理：**enum 全四值 + informative 注**。

## 3. 未做（明确排除）

1. **`internal/lower/lower.go:329` 的 `onDeleteClosedSet` 仍三值**
   （`restrict|set_null|cascade`，无 `reparent`）。这仍是 impl-41 closeout §8.1
   记的同一条残余：自引用 `reparent` 过 BIR 后在 lower 以 `KERN-008` 文本失败。
   本批任务只覆盖注释与 schema，且改 lower 属行为变更（要同步判「投影能力」），
   不属本批。
2. **`schemas/backend.ir.schema.yaml` / `capability.ir.schema.yaml`** 的
   `on_delete: [restrict, set_null, cascade, reparent]`：下游 IR 无 `strength`
   门控语义（由 BIR 面判完再投影），不改。
3. **`lookup` Pattern 参数的 `on_delete: [restrict, set_null]`**
   （`business.ir.schema.yaml:240`）：那是 Pattern 参数域，本来就是 `lookup`
   合法空间的子集，不是第二份 Kernel 闭集。
4. 规范正文、`code-mapping.md`、golden、`validate.go`：不动。

## 4. 验收

```bash
GOMODCACHE=/Users/edo/go/pkg/mod GOPROXY=off \
  go test ./internal/bir/... -count=1
# ok  github.com/Alan/SoftwareCompiler/internal/bir

GOMODCACHE=/Users/edo/go/pkg/mod GOPROXY=off \
  go test ./internal/bir/ -run TestSchemaContractMatchesRuntimeEnforcer -count=1 -v
# --- PASS: TestSchemaContractMatchesRuntimeEnforcer
```

漂移反证见 §2.1（临时删一个 enum 值 → FAIL；恢复 → PASS）。

## 5. 边界遵守

- 未改 `validate.go`（impl-41 的判定臂保持原样）；未改 `lower`；未开新诊断号；
  未 regen golden；未 commit；未写 memory。
- 改动仅：`internal/bir/types.go`（两处注释）、
  `schemas/business.ir.schema.yaml`（两条描述）、
  `internal/bir/schema_consistency_test.go`（新增四条等值断言）、
  `internal/render/v2/context_fragments.go`（一条注释勘误，集合不变）、
  本 closeout、对账报告 `CONF-REL-02` 行 + §1/§3/§4 计数 + 附录 9、
  `tasks/capability-audit-wave6.md`（42 行勾选）、`PROGRESS.md`（§0 下一步 → impl-43）。
