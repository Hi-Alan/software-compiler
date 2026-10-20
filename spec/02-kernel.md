# 02 — Kernel

> **Status:** Normative (Level 1/2 Core)
> **Version:** 0.3.0-rc.1
> **Layer:** Kernel — 实体 / 字段 / 关系 / 约束的元模型

---

## 1. Purpose

Kernel 是 Business Model 的极小内核：纯声明式、封闭、全可分析。Kernel 承载**无法论证为 Pattern 参数**的元模型概念。

**Normative requirement（扩展准入）：** 任何新概念欲进入 Kernel，MUST 先通过 RFC 证明其无法作为 Pattern 表达。Kernel 变更流程见 [08-versioning-and-evolution.md](08-versioning-and-evolution.md)。

设计动机：[theory/BM-SPEC.md §2.1](../theory/BM-SPEC.md)。语料依据：[corpus/inventory.md §1](../corpus/inventory.md)。

---

## 2. Abstract Syntax

### 2.1 应用元数据 `App`

```
BusinessIRDocument ::= {
  version: IRVersion,           -- 根级 BIR 格式版本，见 08（MAJOR.MINOR）
  app: App,
  entities: Entity+,
  ...                           -- Unspecified in this version
}

App ::= {
  name: Identifier,
  title: String,
  ...                          -- Unspecified in this version（不含 version）
}
```

### 2.2 实体 `Entity`

```
Entity ::= {
  name: EntityName,             -- PascalCase, globally unique
  label: String,
  fields: Field+,               -- min 1
  relations?: Relation*,        -- Level 1: collection only
  patterns: PatternInstance+,  -- Level 1 required；见 03-patterns.md
  list_columns?: FieldName*,   -- presentation hint; not a UI target
  form_fields?: FieldName*,     -- presentation hint; not a UI target
  ...                          -- Unspecified in this version
}

```
> **继承（G13）：** `Entity` 支持 `extends?`（单继承）与 `abstract?`，由 [RFC-0008](../docs/rfcs/RFC-0008-entity-inheritance.md) 定稿（提案，`draft`）。

### 2.3 字段 `Field`

```
Field ::= {
  name: FieldName,              -- snake_case, unique within entity
  type: FieldType,
  label?: String,
  required?: Boolean,            -- default: false
  strength?: ownership_strength, -- type=reference 时；Level 2，见 §2.5.1
  on_delete?: delete_behavior,   -- type=reference 时；Level 2
  ...                           -- type-specific & Unspecified extensions
}

FieldType ::= string | enum | reference | localized_string | ...   -- see §2.4
```

**MVP 映射（informative）：** 当前 [schemas/business.ir.schema.yaml](../schemas/business.ir.schema.yaml) 允许 `string | enum | reference | integer | boolean | principal | decimal | money | quantity | address`（BIR 0.3）。Level 2 `strength` / `on_delete` 见 §2.5.1（schema 属 implemented 波次）。

### 2.4 字段类型 `FieldType`

| 类型 | 参数 | 本版本状态 |
|------|------|-----------|
| `string` | — | **Specified** (Level 1) |
| `enum` | `values: String+` | **Specified** (Level 1) |
| `reference` | `target: EntityName`；可选 `strength` / `on_delete`（Level 2，§2.5.1） | **Specified** (Level 1；强度位 Level 2) |
| `localized_string` | `locales: Locale+`, `fallback: Locale` | **Specified** (Level 2 — [RFC-0007](../docs/rfcs/RFC-0007-i18n-localization.md))；仅用于**内容 display**（如 lookup 目录 name），结构 label 不进 BIR |
| `decimal` | `scale: Int`（缺省 2，0–8） | **Specified**（0.3.0 + [RFC-0015](../docs/rfcs/RFC-0015-field-type-system.md)）— 数值基座；物理列由 target 声明，MUST 精确十进制、禁浮点；`decimal(19, scale)` 为参考缺省 |
| `integer` | — | **Specified** — 标量整数；物理列由 target 声明 |
| `boolean` | — | **Specified** — 标量布尔；物理列由 target 声明 |
| `principal` | — | **Specified** — 不透明外部认证主体标识（字符串）；MUST NOT 建模为指向 User 实体的 relation；endpoint 写入由 lower 拒绝 |
| `money` | `currency: String`（ISO 4217 3 位大写，必填），`scale`（0.3 缺省 2；**BIR 0.4 起缺省取 `currencies` 表中该币种的 `scale`，且 MUST NOT 大于表值**）；换算舍入由 target 声明，见 §2.4.2 | **Specified**（0.3.0 + [RFC-0015](../docs/rfcs/RFC-0015-field-type-system.md)；**BIR 0.4 起由 [RFC-0017](../docs/rfcs/RFC-0017-unit-conversion.md) 修订**）— 物理展开 `<name>` + `<name>_currency`（常量） |
| `quantity` | `unit: String`（`^[A-Za-z0-9]{1,16}$`，必填；**BIR 0.4 起 MUST 为 §2.4.1 `units` 表中某成员**），`scale`（0.3 缺省 2；**BIR 0.4 起缺省取该单位成员的 `scale`，且 MUST NOT 大于表值**）；换算舍入由 target 声明，见 §2.4.2 | **Specified**（0.3.0 + [RFC-0015](../docs/rfcs/RFC-0015-field-type-system.md)；**BIR 0.4 起由 [RFC-0017](../docs/rfcs/RFC-0017-unit-conversion.md) 修订**）— 物理展开 `<name>` + `<name>_unit`（常量） |
| `address` | 无参数 | **Specified**（0.3.0 + [RFC-0015](../docs/rfcs/RFC-0015-field-type-system.md)）— 物理展开 6 个标准子字段 |
| `date` / `datetime` | — | **Specified**（0.5.0 + [RFC-0023](../docs/rfcs/RFC-0023-bir-temporal-types.md)）— `date` 为纯日期（无时刻），`datetime` 为日期 + 时刻；无 `currency`/`unit`/`scale` 参数；物理列类型由 target 声明（SQLite = `TEXT`） |
| `percent` | — | **Unspecified**（0.4 候选） |
| `journal` | — | **Unspecified** — Evidence: SN-02（0.4 候选） |

#### 2.4.1 计量单位表与币种表（`units` / `currencies`）

> **Status:** Specified by [RFC-0017](../docs/rfcs/RFC-0017-unit-conversion.md) (`accepted`)；**BIR 0.4 起生效**。BIR 0.3 文档不含这两个段，`unit` / `currency` 是不透明常量。

`units` 与 `currencies` 是**应用级顶层声明**（与 `entities` 同级），**可选**——无 `quantity` 字段的文档 MUST 省略 `units`，MUST NOT 声明空表。

```
UnitsTable ::= {
  dimension_name: {
    standard: UnitCode,                -- 该量纲唯一的标准单位
    members: UnitMember+,
    ...
  },
  ...
}

UnitMember ::= {
  unit: UnitCode,                      -- ^[A-Za-z0-9]{1,16}$
  to_base: Int,                        -- ≥ 1，换算到标准刻度的整数因子
  scale: Int,                          -- 0–8
  ...
}

CurrenciesTable ::= [ { code: CurrencyCode, scale: Int }, ... ]   -- CurrencyCode = ^[A-Z]{3}$，scale 0–3
```

「标准刻度」= 标准单位的最小刻度；`to_base` MUST 是整数（否则整数化后无法落地）。

| 规则 | 级别 |
|------|------|
| 每个量纲 MUST 有且仅有一个 `standard`；`standard` MUST 是该量纲某成员的 `unit` | MUST |
| 成员 `unit` MUST 在所属量纲内唯一；跨量纲同名 MUST 报 `KERN-009` | MUST |
| 换算 MUST 经标准刻度中转：`u → v` 等价于 `u → base → v`。MUST NOT 由两个独立比例直接相乘 | MUST |
| `to_base` 为 1 的成员 MUST 恰好是 `standard`（否则该量纲的基准自相矛盾） | MUST |
| `field.unit` MUST 引用 `units` 中某成员；引用未定义的单位 MUST 报 `KERN-009` | MUST |
| `field.currency` MUST 引用 `currencies` 中某项；引用未定义的币种 MUST 报 `KERN-009` | MUST |
| `money` / `quantity` 的 `scale` override MUST NOT 大于表值，超过 MUST 报 `KERN-009`（`decimal` 无表，不受此约束） | MUST |
| `standard` 的选择是**业务决策**；编译器 MUST 只校验一致性，MUST NOT 代选 | MUST |
| 换算产生不可整除结果时，编译器 MUST NOT 静默丢弃余数，MUST 按 §2.4.2 的 `rounding` 处理 | MUST |

**`currencies` 表不含任何换算字段，这是刻意设计。** 汇率不是固定值，MUST NOT 由编译器表达；业务模型 SHOULD 同时记录本币金额并按当时汇率计算（快照 / ledger 机制）。故 `currencies` 的成员 MUST NOT 声明任何换算或汇率键。

#### 2.4.2 数值舍入（`numeric.rounding`）

> **Status:** Specified by [RFC-0017](../docs/rfcs/RFC-0017-unit-conversion.md) (`accepted`)；**BIR 0.4 起生效**。

**舍入规则是 target 的约定，不是编译器机制。编译器 MUST NOT 内建默认舍入模式。**

每个 target MUST 在其 target 声明中给出 `numeric.rounding`（见 [target manifest schema](../schemas/target.manifest.schema.yaml)），合法取值空间：

| 取值 | 含义 |
|------|------|
| `half_up` | 四舍五入（0.5 → 1，含负数） |
| `half_even` | 银行家舍入（0.5 → 0，2.5 → 2） |
| `half_down` | 五成向零 |
| `toward_zero` | 截断 |
| `away_from_zero` | 进位 |
| `floor` / `ceiling` | 向下 / 向上取整 |

| 规则 | 级别 |
|------|------|
| target 缺省 `numeric.rounding` 时 MUST 报 target 配置错误；MUST NOT 静默选取任一模式 | MUST |
| 取值 MUST 限于上表；`rounding` 无缺省值 | MUST |
| 单位换算产生不可整除结果时 MUST 按 `numeric.rounding` 处理；MUST NOT 静默截断或取整到上表以外的语义 | MUST |
| 舍入的**执行侧由 target 的 cast 策略决定**：DB 与语言是两套独立实现，一致性未核实，故 MUST 由 target 显式声明 | MUST |
| `decimal` 的精度由字段 `scale` 与列定义固定，**MUST NOT** 受 `numeric.rounding` 影响 | MUST |

> ⚠️ **本节是 GAP-006 教训的直接应用**（`gap.md` GAP-006：`lifecycle.terminal` 声明了但对产物零影响）。若本节与 target manifest 的 `numeric` 段不同步，`rounding` 将成为无消费点的声明。批次 2 的验收因此包含**突变验证**：删除 `numeric.rounding` 后产物 MUST 逐字节变化。

#### 2.4.3 类型原则与收口注（Informative）

**Q2 A′ — 物理列归属原则。** Kernel / Profile 只定义类型的**语义、量纲与刻度**；**物理列类型由 target manifest 声明**（`date` / `datetime` 即按此原则落地：SQLite = `TEXT`，MySQL = `DATE` / `DATETIME`）。

**例外（不得回退）：** Level 2 Profile 已指定 BIR 0.4 的 `money` / `quantity` 为 `bigint`（分别以币种最小单位与标准刻度计），见 [level-2-profile.md §8](level-2-profile.md) `L2-FTS-001a`。该例外是 Profile 的既定 MUST；本原则不得被读成「`money` / `quantity` 的物理列改由 target 声明」。

**D-02 — 账本桶与 `decimal` / `quantity`。** 无单位量纲的桶字段（比率、系数、纯计数余额）可使用 `decimal`；带单位或可换算量纲的桶应使用 `quantity` + `units` 表，或在该声明处显式登记「与 `units` 表的交互 defer」。`decimal` 不查 `units` 表，精度只由 `scale` 与列定义固定（见 [RFC-0017 §4.4.4](../docs/rfcs/RFC-0017-unit-conversion.md)）。

#### 2.4.4 新类型准入与记账时区（Normative）

**D-23 — 新类型准入契约。** 任何新 `FieldType` 进入 Kernel 前 MUST 同时具备以下五项；缺任一项 MUST NOT 进入 Kernel：

| # | 准入项 | 要求 |
|---|--------|------|
| 1 | 单处词条 | 只在 §2.4 类型表登记一次；参数与状态不得在别处另立第二份定义 |
| 2 | 语料 / 出处 | 至少一条语料编号或行业出处（[08-versioning-and-evolution.md](08-versioning-and-evolution.md) §4.2） |
| 3 | 诊断 | 参数非法与版本门控均有诊断码（复用既有号位或按流程新开） |
| 4 | target 映射 | 每个受支持 target 的物理列类型、表达式类型与入参校验落点 |
| 5 | 批次排队 | 按「spec 正文 → schema → 实现 → golden」顺序排入批次；RFC 或实现产物不得代替 spec 正文 |

**D-15 — 记账时区。** 本代平台记账时区 MUST 为 **UTC only**：`datetime`、系统时间戳及所有跨行比较 / 窗口算术均按 UTC 求值。本地化显示归 target / Renderer；MUST NOT 以显示时区回写存储或比较口径。多法人本地时区本代无声明位。

### 2.5 关系 `Relation`

```
Relation ::= {
  name: RelationName,
  type: relation_kind,             -- Level 1: collection
  target: EntityName,
  strength?: ownership_strength,   -- omit → lookup；Level 2
  on_delete?: delete_behavior,     -- 合法空间依 strength；Level 2
  ...
}

relation_kind ::= collection | ...  -- multi-to-one is Field.type=reference in Level 1

ownership_strength ::= lookup | master_detail

delete_behavior ::= restrict | set_null | cascade | reparent
```

| 概念 | 本版本状态 |
|------|-----------|
| Field `reference` (多对一) | **Specified** (Level 1) |
| `collection` (一对多) | **Specified** (Level 1) |
| Relation `reference` | **Unspecified**；Level 1 使用 Field `reference`，避免同一边双重载体 |
| `many_many` | **Unspecified** — Evidence: convergent |
| 关系属主强度（Lookup vs Master-Detail） | **Specified** (Level 2) — [RFC-0005](../docs/rfcs/RFC-0005-relation-ownership-strength.md) |
| 实体 `display` 字段声明 | **Unspecified** — Evidence: OD-43 |

#### 2.5.1 Ownership strength（Specified — RFC-0005）

> **Status:** Specified by [RFC-0005](../docs/rfcs/RFC-0005-relation-ownership-strength.md) (`accepted`).  
> **Conformance:** Level 2 MUST.

**EdgeCarrier：** `Field.type = reference` 与 `Relation.type = reference` 同型承载 `strength` / `on_delete`。源文本中 detail 回指常写在 `fields[]`（如 `OrderLine.order`）；master `collection` 写在 `relations[]`（如 `SalesOrder.lines`）。

**路径解析：** `EntityName.edgeName.strength`（及 `.on_delete`）先查 `relations[edgeName]`，否则查 `fields[edgeName]` 且 `type = reference`。

| 规则 | 级别 |
|------|------|
| `strength` 省略时 MUST 视为 `lookup`；Level 1 可不出现 `strength` | MUST |
| `lookup` 合法 `on_delete`：`restrict` \| `set_null`；`master_detail`：`cascade` \| `restrict`；自引用边（tree 父边）：`restrict` \| `cascade` \| `reparent` | MUST |
| `lookup` + `on_delete: cascade`，或 `master_detail` + `on_delete: set_null`，或非自引用边 + `on_delete: reparent` → `KERN-REL-001` | MUST |
| 声明的 `strength` MUST 限于 `lookup` \| `master_detail`；越出闭集 → `KERN-REL-005` | MUST |
| 声明的 `on_delete` MUST 限于 `restrict` \| `set_null` \| `cascade` \| `reparent`；越出闭集 → `KERN-REL-006` | MUST |
| `reference` 字段声明 `on_delete: set_null` 时 MUST 可空（`required` 不为真）；违反 → `KERN-REL-009`（`Relation` 边无 `required` 位，故该条只在 `Field` 边可判定） | MUST |
| 显式 `master_detail` 而无配套强属主图像（可解析 `master-detail` Pattern 或等价完整约束）→ `PAT-003` | MUST |
| Pattern `master-detail` Expand MUST 将 master `collection` 与 detail 回指 **两端** 标为 `master_detail`，并投影 `on_delete` | MUST |
| 同边主张 `lookup` 与 `master_detail`，或两端强度不一致 → `PAT-CONFLICT-001` | MUST |
| Pattern `lookup`（字典）与边强度 `lookup` 正交；业务主数据被弱引用 MUST NOT 因此获得 Pattern `lookup` | MUST |
| Expression 受限聚合、L3-C `controlled_by_parent` 仅当边 `strength = master_detail` | MUST（门控谓词；细则见 04 / RFC-0002 `accepted`） |

命名：BIR / CapIR 使用 snake_case 值 `master_detail`（与 Pattern 名 `master-detail` 区分）。**本节即规范正文；[RFC-0005 §6](../docs/rfcs/RFC-0005-relation-ownership-strength.md) 为决策档案（informative）。**

试金石：[examples/quote-to-cash/business.ir.normalized.yaml](../examples/quote-to-cash/business.ir.normalized.yaml)；golden：[conformance/level-2/quote-to-cash/manifest.yaml](../conformance/level-2/quote-to-cash/manifest.yaml) 条目 `kernel.relation.ownership_strength`。
### 2.6 约束 `Constraint`

```
Constraint ::= {
  kind: constraint_kind,
  target: FieldPath | EntityName,
  expression?: Expression,     -- 见 04-expressions.md；承载 CEL 表达式
  message?: String,
  ...
}

constraint_kind ::= required | unique | validation | invariant | ...
```

- `expression` 字段承载 **CEL 表达式**（语法见 [04-expressions.md §2](04-expressions.md)）。
- `invariant` 对应 OCL 不变量（`context E inv: ...`），表达"始终成立"的性质。
- **Level 2：** `kind: precondition` MAY 声明，**仅作标注**；MUST NOT 参与投影与运行时判定（Level 3 起成为强制项）。`postcondition` 仍待 Level 3。
- `required` / `unique` 可由 `expression` 等价表达（`required` ⇔ `expression: "field != null"`），MVP 保留 `Field.required` 简写。

**Unspecified in this version.** MVP 仅通过 Field.required 表达必填；复合唯一、校验规则、invariant 待 Level 2。

---

## 3. Static Semantics

### 3.1 命名与唯一性

| 规则 | 级别 |
|------|------|
| `Entity.name` MUST 在 BIR 内全局唯一 | MUST |
| `Field.name` MUST 在所属 Entity 内唯一 | MUST |
| `Relation.name` MUST 在所属 Entity 内唯一；违反 MUST 报 `KERN-REL-002` | MUST |
| 标识符格式 MUST 符合 [00-conventions.md §4](00-conventions.md) | MUST |
| 标量 Field MAY 声明 `unique: true`；同一 Entity 内至多一个 Field 可声明 `unique: true`；违反 MUST 报 `KERN-009` | MUST |
| `unique: true` MUST 产生物理唯一约束（lower 与 input contract 一致） | MUST |
| 作者声明的 `Field.name` MUST NOT 与 Lower 无条件注入的系统列名冲突（至少 `id`、`created_at`、`updated_at`）；违反 MUST 报 `KERN-002` | MUST |

### 3.2 引用完整性

| 规则 | 级别 |
|------|------|
| `reference.target` 与 `collection.target` MUST 指向已声明 Entity | MUST |
| Level 1：每个 Field `reference` MUST 有且只有一个反向 `collection`，反之亦然 | MUST |
| Level 1：同一源 Entity 到同一 target Entity 最多一个 Field `reference` | MUST |
| Level 2：`master_detail` 配对两端强度 MUST 一致（§2.5.1）；不一致 → `PAT-CONFLICT-001` | MUST |

### 3.3 Presentation hints（Deprecated-toward-PS）

`list_columns` / `form_fields` 是 MVP 寄居 BIR 的 **presentation hint**（convention），**不是** UI Target。呈现决策的正式归属是独立的 Presentation Spec；作者面契约见 [spec/11](11-presentation-authoring.md)，设计正文见 [theory/PRESENTATION.md](../theory/PRESENTATION.md)。新模型 SHOULD 将字段子集与列组织写在 PS 中，而非继续扩张 BIR 呈现字段。

| 规则 | 级别 |
|------|------|
| `list_columns` / `form_fields` MUST NOT 引入 Target 词汇 | MUST |
| Level 1：`list_columns` / `form_fields` 缺失或为空时 Normalize MUST 默认为源顺序中的全部 fields | MUST |
| Presentation hints MUST NOT 改变业务语义 | MUST |
| 参考实现在 PS 接线前 MAY 继续消费 hints；接线后同实体若存在 PS 视图则 PS SHOULD 优先 | SHOULD（informative 于实现） |

### 3.4 Target 污染检查

BIR 的结构与构造 MUST 不包含 Target 配置。Level 1 通过封闭 schema 和未知字段
拒绝来保证这一点；实现 MUST NOT 对业务 label 或普通字符串内容使用关键字黑名单。

---

## 4. Dynamic / Expansion Semantics

Kernel 构造本身无运行时求值语义。Normalize Pass 对 Kernel 的变换：

| 变换 | 级别 |
|------|------|
| Level 1：`label` 无缺省，缺失或空值为 `KERN-007` | MUST |
| Level 1：补全缺省 `list_columns` / `form_fields` 为全部 fields | MUST |
| 推导物理表名、FK 列名等 Enrichment | MAY — 存入 Enrichment 层，**不写入**规范定义的 BIR 源文本 |

Enrichment 标准表示（可序列化、可审计）由 [RFC-0010](../docs/rfcs/RFC-0010-lookup-expansion-enrichment-presentation.md)（X5，`draft`）定稿：`Enrichment ::= { tables, fk_columns, display_fields, sentinels? }`；当前实现仍多为 Pass 内存态，待迁移到该标准表示。

---

## 5. Diagnostics

| Code | Severity | Condition |
|------|----------|-----------|
| `KERN-001` | error | 重复 Entity 名 |
| `KERN-002` | error | 重复 Field 名（同 Entity），或与 Lower 无条件注入的系统列（`id`/`created_at`/`updated_at`）冲突 |
| `KERN-003` | error | reference/collection target 不存在 |
| `KERN-004` | error | enum 字段缺少 values |
| `KERN-005` | warning | list_columns/form_fields 引用不存在的 field |
| `KERN-006` | error | 标识符格式非法 |
| `KERN-007` | error | 必填构造缺失 |
| `KERN-008` | error | Relation 非法或成员名冲突 |
| `KERN-009` | error | Field type 或 type-specific 参数非法 |
| `KERN-010` | error | Level 1 同一实体对存在多条 reference |
| `KERN-011` | error | reference/collection 未双向配对 |
| `KERN-REL-001` | error | `on_delete` 不在当前 `strength` 合法空间（§2.5.1） |
| `KERN-REL-002` | error | 同一 Entity 内重复 `Relation.name`（relation–relation；relation 与 field 同名仍是 `KERN-008`） |
| `KERN-REL-003` | error | `relation.via` 未解析为 `<Entity>.<field>`（reserved：BIR 无 `via` 作者面） |
| `KERN-REL-004` | error | `relation.via` 指向非 `reference` 字段（reserved：同上） |
| `KERN-REL-005` | error | `strength` 不在闭集 `lookup`\|`master_detail`（relation 与 reference field 均判） |
| `KERN-REL-006` | error | `on_delete` 不在闭集 `restrict`\|`set_null`\|`cascade`\|`reparent` |
| `KERN-REL-007` | error | 两个 relation 锚定同一 reference 字段（reserved：可判定形态已由 `KERN-010` 抛出） |
| `KERN-REL-008` | error | `relation.inverse` 名与另一 relation 冲突（reserved：BIR 无 `inverse` 作者面） |
| `KERN-REL-009` | error | `on_delete: set_null` 要求 optional 字段，但该 reference 字段 `required` |

---

## 6. Examples

**Example（Informative）— Level 1 最小实体：**

```yaml
entities:
  - name: Customer
    label: 客户
    fields:
      - name: name
        type: string
        required: true
      - name: phone
        type: string
    patterns:
      - crud
```

完整样例见 [examples/crm/business.ir.yaml](../examples/crm/business.ir.yaml)（Level 1 最小）、[examples/quote-to-cash/business.model.yaml](../examples/quote-to-cash/business.model.yaml)（Model 语义参考）与 [examples/quote-to-cash/business.ir.normalized.yaml](../examples/quote-to-cash/business.ir.normalized.yaml)（L2 IR，含 money / display / relation strength）。L1 可编译 IR：[examples/quote-to-cash/business.ir.yaml](../examples/quote-to-cash/business.ir.yaml)、[conformance/level-1/quote-to-cash/](../conformance/level-1/quote-to-cash/)。

---

## 7. Conformance

| 能力 | Level 1 | Level 2 | Level 3 |
|------|---------|---------|---------|
| Entity / Field 基本声明 | MUST | MUST | MUST |
| string / enum / reference | MUST | MUST | MUST |
| localized_string（内容 i18n） | — | **Specified**（[RFC-0007](../docs/rfcs/RFC-0007-i18n-localization.md)） | **MUST** |
| Field reference / collection 关系 | MUST | MUST | MUST |
| presentation hints | MAY | MAY | MAY |
| money / 复合类型 | — | **Specified**（[RFC-0015](../docs/rfcs/RFC-0015-field-type-system.md)） | **Specified** |
| many_many | — | **Unspecified** | **Unspecified** |
| decimal | — | **Specified**（[RFC-0015](../docs/rfcs/RFC-0015-field-type-system.md)） | **Specified** |
| 关系属主强度 | — | **MUST**（§2.5.1 / RFC-0005） | **MUST** |
| Constraint 构造 | — | **Unspecified** | **Unspecified** |
| 实体继承 (G13) | — | **Unspecified in this version**（提案见 [RFC-0008](../docs/rfcs/RFC-0008-entity-inheritance.md) `draft`） | **Unspecified in this version** |
| 计量单位表 / 币种表（`units` / `currencies`） | — | **Specified**（[RFC-0017](../docs/rfcs/RFC-0017-unit-conversion.md)，BIR 0.4 起） | **Specified** |
| 数值舍入声明位（`numeric.rounding`） | — | **Specified**（[RFC-0017](../docs/rfcs/RFC-0017-unit-conversion.md) §2.4.2） | **Specified** |

Level 定义见 [07-conformance.md](07-conformance.md)。

---

## 8. Traceability

| 概念 | 语料 | RFC | Schema | Test |
|------|------|-----|--------|------|
| Entity/Field/Relation | OD-01, SF-01, universal | — | business.ir.schema.yaml | testdata/crm/, conformance/level-1/quote-to-cash/ |
| 字段类型扩展 | inventory §1 | [RFC-0015](../docs/rfcs/RFC-0015-field-type-system.md) accepted | business.ir.schema.yaml | `conformance/level-2/procurement`（`level2.procurement` 检查）—— `address` 六卫星展开的唯一覆盖 |
| 计量单位表 / 币种表 / 数值舍入 | SN-02, OD-02, `corpus/erp-crm-patterns.md` §4 | [RFC-0017](../docs/rfcs/RFC-0017-unit-conversion.md) accepted | business.ir.schema.yaml · target.manifest.schema.yaml | `conformance/level-2/unit-conversion` · `conformance/level-2/negative/unknown-unit` · `conformance/level-2/negative/scale-exceeds-unit` · `conformance/level-2/negative/unknown-currency` · `conformance/level-2/negative/cross-dimension` |
| 关系属主强度 | SF-03, EN-04 | [RFC-0005](../docs/rfcs/RFC-0005-relation-ownership-strength.md) accepted | pending（implemented 波次） | conformance/level-2/quote-to-cash/manifest.yaml |
| many_many | OD-03, EN-05, SN-07 | pending | — | — |
| display 字段 | OD-43 | pending | — | — |
| 实体继承 G13 | SN-03/04 | [RFC-0008](../docs/rfcs/RFC-0008-entity-inheritance.md) draft | business.ir.schema.yaml | conformance/level-2/servicenow-bridge/manifest.yaml（规划） |
| Enrichment (X5) | MVP 实践 | [RFC-0010](../docs/rfcs/RFC-0010-lookup-expansion-enrichment-presentation.md) draft | — | — |

详见 [appendix-a-traceability.md](appendix-a-traceability.md)。

> **「字段类型扩展」行的接线史（勿再误判）**：该行曾长期指向一个**从未被比较**的目录。
> `conformance/level-2/procurement/` 自字段类型系统落地即存在，但 `runLevel2` 从未读取它，
> 因此 `scc conformance` 全绿也与它无关。其 golden 停在 2026-09-02（`fd31109`），
> 而 `search_fields` 于 2026-09-10（`775b4db`）才进入编译器——**未接线 ⇒ 不会变红 ⇒
> golden 永远停在旧世界**。
>
> 已在 `84660b7` 接线为 `level2.procurement` 检查（补齐 golden 缺失的 27 行 `search_fields`，
> 0 删除 0 修改）。记录此节的原因：本文档此行曾经是**假声明**，
> 而它现在是否成立**只能由 runner 代码证明**，不能由本表断言。
> 若日后有人删除该检查或改动 golden，`address` 的六卫星展开会立即失去唯一的回归保护
> （`address_*` 键在全仓库仅存在于本目录的两个 golden 中）。
