# 02 — Kernel

> **Status:** Normative (skeleton)  
> **Version:** 0.1.0-skeleton  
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
  relations?: Relation*,
  patterns?: PatternInstance*, -- 见 03-patterns.md
  list_columns?: FieldName*,   -- presentation hint; not a UI target
  form_fields?: FieldName*,     -- presentation hint; not a UI target
  ...                          -- Unspecified in this version
}
```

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

FieldType ::= string | enum | reference | ...   -- see §2.4
```

**MVP 映射（informative）：** 当前 [schemas/business.ir.schema.yaml](../schemas/business.ir.schema.yaml) 仅允许 `string | enum | reference`。Level 2 `strength` / `on_delete` 见 §2.5.1（schema 属 implemented 波次）。

### 2.4 字段类型 `FieldType`

| 类型 | 参数 | 本版本状态 |
|------|------|-----------|
| `string` | — | **Specified** (Level 1) |
| `enum` | `values: String+` | **Specified** (Level 1) |
| `reference` | `target: EntityName`；可选 `strength` / `on_delete`（Level 2，§2.5.1） | **Specified** (Level 1；强度位 Level 2) |
| `money` | currency, precision | **Unspecified** — Evidence: strong (≥6 systems) |
| `address` | — | **Unspecified** |
| `date` / `datetime` | — | **Unspecified** |
| `percent` | — | **Unspecified** |
| `journal` | — | **Unspecified** — Evidence: SN-02 |
| `boolean` | — | **Unspecified** |
| `integer` / `decimal` | precision, scale | **Unspecified** |

### 2.5 关系 `Relation`

```
Relation ::= {
  name: RelationName,
  type: relation_kind,
  target: EntityName,
  strength?: ownership_strength,   -- omit → lookup；Level 2
  on_delete?: delete_behavior,     -- 合法空间依 strength；Level 2
  ...
}

relation_kind ::= reference | collection | many_many | ...

ownership_strength ::= lookup | master_detail

delete_behavior ::= restrict | set_null | cascade
```

| 概念 | 本版本状态 |
|------|-----------|
| `reference` (多对一) | **Specified** (Level 1) |
| `collection` (一对多) | **Specified** (Level 1) |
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
| `lookup` 合法 `on_delete`：`restrict` \| `set_null`；`master_detail`：`cascade` \| `restrict` | MUST |
| `lookup` + `on_delete: cascade`，或 `master_detail` + `on_delete: set_null` → `KERN-REL-001` | MUST |
| 显式 `master_detail` 而无配套强属主图像（可解析 `master-detail` Pattern 或等价完整约束）→ `PAT-003` | MUST |
| Pattern `master-detail` Expand MUST 将 master `collection` 与 detail 回指 **两端** 标为 `master_detail`，并投影 `on_delete` | MUST |
| 同边主张 `lookup` 与 `master_detail`，或两端强度不一致 → `PAT-CONFLICT-001` | MUST |
| Pattern `lookup`（字典）与边强度 `lookup` 正交；业务主数据被弱引用 MUST NOT 因此获得 Pattern `lookup` | MUST |
| Expression 受限聚合、L3-C `controlled_by_parent` 仅当边 `strength = master_detail` | MUST（门控谓词；细则见 04 / RFC-0002） |

命名：BIR / CapIR 使用 snake_case 值 `master_detail`（与 Pattern 名 `master-detail` 区分）。完整规范性文本见 RFC-0005 §6。

试金石：[examples/quote-to-cash/business.ir.normalized.yaml](../examples/quote-to-cash/business.ir.normalized.yaml)；golden：[conformance/level-2/quote-to-cash/manifest.yaml](../conformance/level-2/quote-to-cash/manifest.yaml) 条目 `kernel.relation.ownership_strength`。
### 2.6 约束 `Constraint`

```
Constraint ::= {
  kind: constraint_kind,
  target: FieldPath | EntityName,
  expression?: Expression,     -- 见 04-expressions.md
  message?: String,
  ...
}

constraint_kind ::= required | unique | validation | ...
```

**Unspecified in this version.** MVP 仅通过 Field.required 表达必填；复合唯一、校验规则待 Level 2。

---

## 3. Static Semantics

### 3.1 命名与唯一性

| 规则 | 级别 |
|------|------|
| `Entity.name` MUST 在 BIR 内全局唯一 | MUST |
| `Field.name` MUST 在所属 Entity 内唯一 | MUST |
| `Relation.name` MUST 在所属 Entity 内唯一 | MUST |
| 标识符格式 MUST 符合 [00-conventions.md §4](00-conventions.md) | MUST |

### 3.2 引用完整性

| 规则 | 级别 |
|------|------|
| `reference.target` 与 `collection.target` MUST 指向已声明 Entity | MUST |
| `collection` ↔ `reference` 配对 SHOULD 在 Expand 阶段校验 | SHOULD |
| Level 2：`master_detail` 配对两端强度 MUST 一致（§2.5.1）；不一致 → `PAT-CONFLICT-001` | MUST |

### 3.3 Presentation hints（Deprecated-toward-PS）

`list_columns` / `form_fields` 是 MVP 寄居 BIR 的 **presentation hint**（convention），**不是** UI Target。呈现决策的正式归属是独立的 [Presentation Spec](../theory/PRESENTATION.md)。新模型 SHOULD 将字段子集与列组织写在 PS 中，而非继续扩张 BIR 呈现字段。

| 规则 | 级别 |
|------|------|
| `list_columns` / `form_fields` MUST NOT 引入 Target 词汇 | MUST |
| `list_columns` / `form_fields` 缺省时 Normalize MAY 默认为全部 fields | MAY |
| Presentation hints MUST NOT 改变业务语义 | MUST |
| 参考实现在 PS 接线前 MAY 继续消费 hints；接线后同实体若存在 PS 视图则 PS SHOULD 优先 | SHOULD（informative 于实现） |

### 3.4 Target 污染检查

BIR 中任何字符串值 MUST NOT 匹配 Target 禁止词表（[00-conventions.md §3.3](00-conventions.md)）。违反 MUST 报 `KERN-TARGET-001`。

---

## 4. Dynamic / Expansion Semantics

Kernel 构造本身无运行时求值语义。Normalize Pass 对 Kernel 的变换：

| 变换 | 级别 |
|------|------|
| 补全缺省 `label`（如取自 `name`） | MAY |
| 补全缺省 `list_columns` / `form_fields` | MAY |
| 推导物理表名、FK 列名等 Enrichment | MAY — 存入 Enrichment 层，**不写入**规范定义的 BIR 源文本 |

**Unspecified in this version：** Enrichment 在 BIR 中的标准表示位置（当前实现为 Pass 内存态）。

---

## 5. Diagnostics

| Code | Severity | Condition |
|------|----------|-----------|
| `KERN-001` | error | 重复 Entity 名 |
| `KERN-002` | error | 重复 Field 名（同 Entity） |
| `KERN-003` | error | reference/collection target 不存在 |
| `KERN-004` | error | enum 字段缺少 values |
| `KERN-005` | warning | list_columns/form_fields 引用不存在的 field |
| `KERN-REL-001` | error | `on_delete` 不在当前 `strength` 合法空间（§2.5.1） |
| `KERN-TARGET-001` | error | 检测到 Target 污染词汇 |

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
| reference / collection 关系 | MUST | MUST | MUST |
| presentation hints | MAY | MAY | MAY |
| money / 复合类型 | — | **Unspecified** | **Unspecified** |
| many_many | — | **Unspecified** | **Unspecified** |
| 关系属主强度 | — | **MUST**（§2.5.1 / RFC-0005） | **MUST** |
| Constraint 构造 | — | **Unspecified** | **Unspecified** |
| 实体继承 (G13) | — | — | **Unspecified** |

Level 定义见 [07-conformance.md](07-conformance.md)。

---

## 8. Traceability

| 概念 | 语料 | RFC | Schema | Test |
|------|------|-----|--------|------|
| Entity/Field/Relation | OD-01, SF-01, universal | — | business.ir.schema.yaml | testdata/crm/, conformance/level-1/quote-to-cash/ |
| 字段类型扩展 | inventory §1 | pending | — | — |
| 关系属主强度 | SF-03, EN-04 | [RFC-0005](../docs/rfcs/RFC-0005-relation-ownership-strength.md) accepted | pending（implemented 波次） | conformance/level-2/quote-to-cash/manifest.yaml |
| many_many | OD-03, EN-05, SN-07 | pending | — | — |
| display 字段 | OD-43 | pending | — | — |
| 实体继承 G13 | SN-03/04 | pending | — | — |

详见 [appendix-a-traceability.md](appendix-a-traceability.md)。
