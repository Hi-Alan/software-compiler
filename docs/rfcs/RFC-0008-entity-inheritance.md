# RFC-0008: Entity Inheritance（Kernel `extends`）

| Field | Value |
|-------|-------|
| **Status** | `draft` |
| **Created** | 2026-07-28 |
| **Closes** | G13 ([appendix-b](../../spec/appendix-b-open-decisions.md#4-g13--实体继承)) |
| **Spec impact** | [02-kernel.md](../../spec/02-kernel.md) §2.2（Entity 抽象语法）、§4（Enrichment 关联）、查询语义 |
| **Conformance** | Level 2 |
| **Reference case** | [corpus/systems/servicenow.md](../../corpus/systems/servicenow.md) SN-03（task 层级单表多态）、SN-04（sys_dictionary 字段级覆写） |

---

## 1. Summary

在 Kernel `Entity` 上引入**单继承** `extends`：`subtype extends supertype` 继承 `supertype` 的全部字段、关系与 Pattern 声明；子类型 MAY 在**受限属性集**上覆写父类型字段（满足 SN-04「字段级 override」），但 MUST NOT 改名 / 改类型 / 删除继承字段。物理存储采用 **单表多态（single-table polymorphism）**：同一继承层级共享一张物理表，并以 `type` 判别列区分行所属子类型；查询父类型 MUST 返回其全部子类型行（「查父得全体子」）。

本 RFC 为 `draft`——语料仅来自 ServiceNow（single，但生态规模大、证据完整），建议评审后升 `accepted`。

---

## 2. Motivation

Level 2 结构族需要表达「子类型有独立结构，且查父类能得全体子类」：

1. 无 Kernel 继承时，子类型只能靠**重复声明全部字段**或直接用 `reference` 组合，前者违反 DRY、后者丢失「是父类型一种」的 subtype 语义；
2. 「查父类返回所有子类」是 **Kernel 查询语义**，无法由某个 Pattern 私有参数表达（`lookup` / `master-detail` 均不承载 subtype 关系）；
3. SN-04 的 `sys_dictionary` 字段级 override——同一字段在不同表上可有不同 `label` / `required` / 枚举值——**无法用 Pattern 参数表达**（它是跨字段、跨实体的元模型级覆写），必须落在 Kernel 字段层；
4. 当前 `02-kernel.md §2.2` 显式标注 `extends?` 待 G13 裁决，形成「示例超前于 Kernel」的空洞（ServiceNow 蓝本已按单表多态建模）。

语料给出完整的单表多态（SN-03）与字段级 override（SN-04）叙事；规范 MUST 在 Kernel 择一并写入 Level 2。

---

## 3. Corpus Evidence

| 样本 | 语料 | 形态 | 简述 |
|------|------|------|------|
| **task 表层级（单表多态）** | **SN-03** | single（大规模生态） | `task` 为父，多子类（incident/problem/change…）共享同表，靠 `sys_class_name` 判别列区分；查询 `task` 返回所有子类行 |
| **dictionary override（字段级覆写）** | **SN-04** | single | `sys_dictionary` 允许同一字段在不同表上覆写 `label` / `mandatory` / 枚举值；覆写是表级、字段级事实 |

证据强度：**single（ServiceNow）**——但 ServiceNow 是该形态的**范式级实现**，生态规模与内部一致性极强，故作为 `draft` 而非直接 `accepted`；评审可补 Odoo `_inherit` / Dolibarr 对象模型等旁证以提升强度。

**不得声称语料完备。** 本 RFC 以「单表多态 + 字段级覆写」为第一适用域；多表（joined / table-per-class）存储、多重继承、mix-in、interface 另议。

参考案例断言（informative）：

```yaml
# conformance/level-2/servicenow-bridge/manifest.yaml（规划）
- id: kernel.inheritance
  expect:
    Task.extends: null            # 根抽象
    Incident.extends: Task
    Incident.field.caller_id.required: override(true)   # SN-04 覆写
    query(Task): returns Incident + Problem + Change rows
  corpus: [SN-03, SN-04]
```

---

## 4. Alternatives

### A. Kernel `extends`（单继承 + 字段级覆写 + 单表多态）（采纳）

```
Entity ::= {
  name, label?,
  extends?: SuperName,     # 单继承；省略 = 无父
  abstract?: Boolean,      # true → 不可直接实例化
  fields[], relations[], patterns[], primary_key?,
  storage?: { table?: Name, discriminator?: FieldName }
}

# 字段覆写（子类型内）：仅可改下列属性
FieldOverride ::= {
  name: FieldName,         # MUST 存在于继承链
  required?: Boolean,
  visible?: Boolean,
  label?: String,
  enum?: EnumValues,       # 仅可「收窄」父枚举值集
  rules?: Rule[]           # 追加约束
}
# MUST NOT：改名、改 type、删除继承字段
```

- **Kernel** 承载 `extends` / `abstract` / 字段覆写规则 / 单表多态存储与判别列；
- **查询语义**「查父得全体子」由 Kernel 提供，Target 透明继承；
- 字段覆写落在 Kernel 字段层（满足 SN-04），而非 Pattern 参数空间。

| 优点 | 缺点 |
|------|------|
| 与 SN-03 / SN-04 同构；子类型字段复用 + 字段级 override 一次表达 | 需扩展 BIR / CapIR schema（继承链解析） |
| 「查父得全体子」有单一机器可读谓词 | 单表多态存储对「多表物理隔离」需求需后续扩展 |
| 与现有 `crud` / `lookup` / 权限族正交，不污染其他层 | 单证据，需评审提升强度 |

### B. Pattern `subtype`（无 Kernel 位）（否决）

把继承做成 Pattern（`subtype: parent`）。

| 优点 | 缺点 |
|------|------|
| Kernel 概念数不增 | 字段级 override（SN-04）无法用 Pattern 参数表达（跨字段、跨实体元模型覆写） |
| — | 「查父类得全体子类」是查询语义，Pattern 无法承载；各 Target 口径漂移 |

**否决 B** 作为 Level 2 默认。

### C. 角色 / 组合（与 G3 混淆）（否决）

用 `composition` 或「多角色」表达子类型。

| 优点 | 缺点 |
|------|------|
| 复用既有构造 | 那是 G3（同一实体多角色），不是「子类型有独立结构」；丢失 subtype 类型关系 |

**否决 C**；G3 与 G13 划界见 appendix-b §4。

---

## 5. Pattern vs Kernel

继承是**类型 / 结构级**构造，不是新 Pattern：

| 问题 | 为何进 Kernel |
|------|----------------|
| 「B 是不是 A 的一种？」 | 跨查询 / 权限 / 投影的公共类型谓词；无法由单一 Pattern 私有参数表达而不泄漏到其他层 |
| 字段级 override | 元模型级、跨字段跨实体（SN-04），Pattern 参数空间无法承载 |
| 「查父得全体子」 | 查询语义，必须由 Kernel 提供确定性契约 |

**为什么不能只是 Pattern：** 若 subtype 仅存在于某 Pattern 参数空间，则未挂该 Pattern 的子类型、以及 Expression「能否沿继承链查询」均无统一 IR 形状；Target 只能启发式猜测，违反「不定死则口径漂移」。

**Escape 影响：** 本 RFC 不增加 Escape 面。多表存储、多重继承、接口 / mix-in 继续走后续 RFC 或 Target 扩展。

**与 G3 划界：** G3 是同一实体多角色（同一结构不同职责），G13 是子类型有独立结构（不同结构，类型包含）。本 RFC 不处理 G3。

---

## 6. Normative Text

> 以下文本写入 [spec/02-kernel.md](../../spec/02-kernel.md) §2.2 及静态语义。本 RFC 状态为 `draft`；下列条款对 Level 2 为**提案性**要求，待 `accepted` 后升规范性。

### 6.0 Abstract Syntax（PROPOSAL）

```
Entity ::= {
  name: EntityName,
  label?: String,
  extends?: SuperName,     # 单继承；省略 = 无父
  abstract?: Boolean,      # 缺省 false；true → 不可直接实例化
  fields: Field[],
  relations: Relation[],
  patterns: PatternRef[],
  primary_key?: FieldName,
  storage?: {
    table?: TableName,        # 省略 → 默认 name 单数化
    discriminator?: FieldName # 单表多态判别列；省略 → 约定 `type`
  }
}
```

**继承链解析（MUST，实现侧）：** 给定 `E.extends = S`，`E` 的有效字段集 = `S` 有效字段 ∪ `E.fields`（覆写按 §6.2 合并）；有效关系 / Pattern 集同理。

### 6.1 Single inheritance & acyclic（PROPOSAL）

| 规则 | 级别 |
|------|------|
| `extends` 链 MUST 为单继承（每个实体至多一个直接父）且无环 | MUST |
| `abstract: true` 的实体 MUST NOT 被直接实例化（无独立 `crud` 行 / 无独立物理行，除非与 `storage.table` 复用父表） | MUST |
| 子类型 `extends` 父类型时 MUST 继承父类型的全部 Pattern 声明（除非子类型显式覆写） | MUST |

### 6.2 Field override（PROPOSAL，满足 SN-04）

子类型在自身 `fields[]` 中可声明与继承字段**同名**的条目，仅作为**覆写**（override），覆写范围限定于：

| 可覆写属性 | 约束 |
|------------|------|
| `required` | 可由 false → true（收紧）；反向放开 MUST NOT 违反父不变量（实现侧可告警） |
| `visible` | 任意 |
| `label` | 任意 |
| `enum` | 仅可**收窄**父枚举值集（值集 ⊆ 父值集）；MUST NOT 增删父值 |
| `rules` | 可追加约束；MUST NOT 移除父约束 |

**禁止（MUST NOT）：** 改名、改 `type`、删除 / 隐藏继承字段（即子类型 `fields[]` 中不得出现「与继承字段同名但 type 不同」或「标记为 removed」的条目）。

### 6.3 Storage: single-table polymorphism（PROPOSAL）

| 规则 | 级别 |
|------|------|
| 同一继承层级（根抽象 + 全部子类型）MUST 共享一张物理表（`storage.table` 在根声明，子类型省略或同值） | MUST（v1 默认） |
| 物理表 MUST 含判别列（`storage.discriminator`，缺省 `type`），值为子类型 `name` | MUST |
| 子类型行写入时 MUST 填判别列；查询父类型 MUST 返回全部子类型行（「查父得全体子」） | MUST |

> v1 仅锁「单表多态」。多表（joined / table-per-class）存储为后续 RFC；本 RFC 预留 `storage` 钩子但不要求。

### 6.4 Query semantics（PROPOSAL）

- `query(Supertype)` MUST 返回该层级全部子类型的匹配行（判别列驱动）；
- `query(Subtype)` 仅返回该子类型行；
- 投影 / 权限沿继承链继承（子类型继承父类型 Pattern 与权限谓词）。

### 6.5 Diagnostics（PROPOSAL）

| Code | Severity | Condition |
|------|----------|-----------|
| `KERN-INH-001` | error | `extends` 形成环，或指向不存在的 `SuperName` |
| `KERN-INH-002` | error | 字段覆写改 `type` / 改名 / 删除继承字段 |
| `KERN-INH-003` | error | 字段覆写 `enum` 超出父值集（放宽而非收窄） |
| `KERN-INH-004` | error | 多继承（同一实体两个直接父） |
| `KERN-INH-005` | error | `abstract: true` 实体被直接实例化（独占 `crud` 且独立 `storage.table`） |

---

## 7. Spec Impact

| 文档 | 动作（本 RFC `accepted` 后） |
|------|------------------------------|
| [02-kernel.md](../../spec/02-kernel.md) §2.2 | 填入 §6.0–6.4；`extends` / `abstract` / 字段覆写 / 单表多态 → Specified（Level 2） |
| [02-kernel.md](../../spec/02-kernel.md) §4（Enrichment） | 继承层级的物理表 / 判别列作为 Enrichment 标准表示的一部分（见 RFC-0010） |
| [03-patterns.md](../../spec/03-patterns.md) | 引用本 RFC 说明 subtype 由 Kernel 承载，不与 `subtype` Pattern 混淆 |
| [appendix-a-traceability.md](../../spec/appendix-a-traceability.md) | `kernel.inheritance` → specified（本 RFC） |
| [appendix-b](../../spec/appendix-b-open-decisions.md) | G13 → RFC-0008 `draft` |
| `schemas/business.ir.schema.yaml` | `extends` / `abstract` / `storage` 字段 — implemented 波次 |

---

## 8. Conformance Impact

| Level | 影响 |
|-------|------|
| Level 1 | 无新 MUST；不出现 `extends` |
| Level 2 | MUST 实现 §6.0–6.5；golden：`kernel.inheritance`（SN-03 单表多态 + SN-04 字段覆写） |
| Level 3 | 继承 Level 2；多表存储、接口 / mix-in 仍 Unspecified |

测试计划见 §10。

---

## 9. Migration

| 来源 | 策略 |
|------|------|
| 现有无 `extends` 的 BIR | 零修改；单实体即根 |
| ServiceNow 蓝本（按单表多态建模） | 引入 `extends` / `abstract`；字段覆写从 `sys_dictionary` 形态归一为 §6.2 |
| 用 `reference` 组合模拟子类型的草案 BIR | 不自动改写；建议显式改为 `extends`（示例清理 PR） |

BIR `version`：引入本语义建议 MINOR bump（Level 2 结构族扩展）；旧骨架 BIR 无 `extends` 字段，无需破坏性迁移 Pass。

---

## 10. Test Plan

### 10.1 Golden（SN-03 / SN-04）

| 断言 | expect |
|------|--------|
| `Incident.extends` | `Task` |
| `Task.abstract` | `true`（根抽象，不独占物理行） |
| `Incident` 与 `Task` 共享物理表，判别列 `type` | 同表 |
| `Incident.field.caller_id` 覆写 `required` | override → true（SN-04） |
| `query(Task)` | 返回 `Incident` + `Problem` + `Change` 行 |

Manifest（规划）：`conformance/level-2/servicenow-bridge/manifest.yaml` 条目 `kernel.inheritance`。

### 10.2 Negative tests

| Case | expect diagnostic |
|------|-------------------|
| `A.extends: B; B.extends: A` | `KERN-INH-001` |
| 子类型覆写 `caller_id` 改 `type: integer`（父为 `reference`） | `KERN-INH-002` |
| 子类型 `enum` 超出父值集 | `KERN-INH-003` |
| 实体有两个 `extends` | `KERN-INH-004` |
| `abstract: true` 且独占 `crud` + 独立 `storage.table` | `KERN-INH-005` |

### 10.3 Artifacts

- Manifest：`kernel.inheritance`
- 可执行 runner：**Unspecified** 直至 Level 2 继承解析 Pass 与 schema 落地

---

## 11. Open Questions（out of scope）

| ID | 问题 | 归属 |
|----|------|------|
| — | 多表存储（joined / table-per-class） | 后续 RFC |
| — | 多重继承 / mix-in / interface | 后续 RFC（违背 YAGNI 暂不入 L2） |
| — | 继承链上的权限谓词合并细节 | 权限族 RFC |
| — | 字段覆写 `required` 由 false→true 与父不变量冲突的精确判定 | 静态语义细化 |
| G3 | 同一实体多角色（非 subtype） | appendix-b（不在本 RFC） |

---

## 12. Decision Record

**裁决（2026-07-28，draft）：**

1. **Accept Alternative A**（Kernel 单继承 `extends` + `abstract` + 受限字段覆写 + 单表多态 + 判别列；查询语义「查父得全体子」）；
2. **Reject B**（Pattern-only）与 **C**（角色 / 组合混淆 G3）；
3. 诊断锁定：`KERN-INH-001..005`；
4. 本 RFC `draft`；§6 为 [02-kernel.md](../../spec/02-kernel.md) §2.2 **提案性**文本，待评审（补 Odoo `_inherit` / Dolibarr 等旁证提升证据强度）后升 `accepted`。

**理由：** ServiceNow 是该形态范式级实现（SN-03 单表多态 + SN-04 字段级 override），与现有 `crud` / 权限族正交；字段级 override 必须落在 Kernel 字段层，无法纯作 Pattern 参数；单表多态提供确定性「查父得全体子」契约。
