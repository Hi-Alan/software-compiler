# BM Spec Level 1 Profile

> **Status:** Normative
> **Spec version:** `0.3.0-rc.1`
> **BIR serialization version:** `0.1`

本 Profile 冻结当前 MVP 必须实现的最小、可执行语义。若本文件与
02、03、06、07 章的 Level 1 摘要冲突，以这些章节中的具体条款为准；
冲突必须作为规范缺陷修复，禁止由实现自行选择。

---

## 1. Scope

Level 1 包含：

1. `BusinessIRDocument`、`App`、`Entity`、`Field`、`Relation`；
2. `string`、`enum`、`reference` 三种 Field type；
3. `collection` Relation；
4. `crud` Pattern；
5. Normalize、Validate、Expand；
6. 结构化 Diagnostics 与确定性要求。

Level 1 不包含 Business DSL、Expression、Permission、Workflow、
Presentation Spec、Interaction Pattern、Pattern 参数、运行时扩展以及
任何 Target 方言。

---

## 2. Closed serialization

**L1-SER-001 — Closed serialization.** Level 1 的 YAML 表示 MUST 符合
[`schemas/business.ir.schema.yaml`](../schemas/business.ir.schema.yaml)。

- 根版本 MUST 为 `"0.1"`；其他版本报 `PROC-001`。
- 未声明字段、多个 YAML document、无法解码的类型 MUST 报 `PROC-004`。
- 实现 MUST NOT 静默忽略未知字段。
- Schema 只约束序列化形状；语义仍以 BM Spec 为权威。

---

## 3. Abstract syntax

```text
BusinessIRDocument {
  version: "0.1"
  app: App
  entities: Entity+
}

App {
  name: snake_case_identifier
  title: non_empty_string
}

Entity {
  name: PascalCase_identifier
  label: non_empty_string
  fields: Field+
  relations?: Relation*
  patterns: ["crud"]
  list_columns?: field_name*
  form_fields?: field_name*
}

Field {
  name: snake_case_identifier
  type: "string" | "enum" | "reference"
  required?: boolean = false
  label?: string
  values?: non_empty_unique_string+  // enum only
  target?: EntityName               // reference only
}

Relation {
  name: snake_case_identifier
  type: "collection"
  target: EntityName
}
```

`list_columns` 与 `form_fields` 是 Level 1 兼容所需的临时 presentation
hints，不是业务语义；Presentation Spec 接线后将进入弃用流程。

---

## 4. Static semantics

### 4.1 Names and members (`L1-KERN-001`)

- Entity name MUST 在 document 内唯一。
- Field name MUST 在 Entity 内唯一。
- Relation name MUST 在 Entity 内唯一，且 MUST NOT 与同 Entity 的 Field
  name 冲突。
- `patterns` MUST 非空，Level 1 唯一合法值是 `crud`。

### 4.2 Field types (`L1-KERN-002`)

- `enum` MUST 有至少一个非空 value，且 values MUST 唯一。
- `values` MUST NOT 出现在非 `enum` Field。
- `reference` MUST 有 target；非 `reference` Field MUST NOT 有 target。
- 所有 target MUST 指向同一 document 内已声明的 Entity。

### 4.3 Relations (`L1-REL-001`)

Level 1 使用 Field `reference` 表达多对一边，使用 Relation `collection`
表达反向一对多边。

- 每个 reference Field MUST 有且只有一个反向 collection。
- 每个 collection MUST 有且只有一个反向 reference Field。
- Level 1 同一源 Entity 到同一 target Entity 最多声明一个 reference
  Field；多角色关联属于后续 Level。
- 不满足配对规则时报 `KERN-011`。

### 4.4 Presentation hints (`L1-HINT-001`)

- hint 中的每个名称 SHOULD 指向同 Entity 的 Field。
- 未知或重复名称报 `KERN-005` warning；编译 MAY 继续，但 MUST 输出该诊断。
- hint MUST NOT 改变 Kernel 或 Pattern 的业务语义。

---

## 5. Normalize semantics

**L1-NORM-001 — Normalize.** Normalize MUST 保留所有显式业务语义。

- `required` 缺省为 `false`。
- `list_columns` 缺失或为空时，缺省为源顺序中的全部 Fields。
- `form_fields` 缺失或为空时，缺省为源顺序中的全部 Fields。
- 物理表名、列名和框架构造不属于规范化 BIR，MUST NOT 写回 BIR。

对已经规范化的输入再次 Normalize，结果 MUST 等价。

---

## 6. CRUD expansion

**L1-EXP-001 — CRUD expansion.** 对每个声明 `crud` 的 Entity，Expand MUST 产生一个
`EntityCapabilities`，并保持 Entity 源顺序。该能力至少包含：

- schema emission intent；
- `list`、`create`、`get`、`update`、`delete` actions；
- 一个资源访问端点；
- 一个导航入口；
- 一个 list page；
- 一个 create form page；
- 一个 edit form page。

page 的 field/column 逻辑名称 MUST 来自规范化后的 hints。Expand 输出
MUST 不含物理表名、物理列名和 Target 方言。

同一规范化输入、相同 Registry 快照的 Expand 输出 MUST 确定性等价。

---

## 7. Diagnostics

**L1-DIAG-001 — Structured diagnostics.** Level 1 实现 MUST 返回结构化诊断：

```yaml
code: KERN-003
severity: error
message: reference target "Missing" not found
location: entities[0].fields[1].target
```

必需字段为 `code`、`severity`、`message`；`location` SHOULD 存在。
severity 的符合性判定（error 失败、warning 不单独失败）见
[06 §5.3.4.1](06-processing-and-diagnostics.md#5341-severity--符合性)；warning MUST 出现在
编译结果及 `ir/diagnostics.json`。

Level 1 定义或保留的诊断码：

| Code | Severity | Condition |
|------|----------|-----------|
| `PROC-001` | error | BIR version 不受支持 |
| `PROC-004` | error | 序列化非法或含未知字段 |
| `KERN-001` | error | Entity name 重复 |
| `KERN-002` | error | Field name 重复 |
| `KERN-003` | error | reference/relation target 缺失或不存在 |
| `KERN-004` | error | enum values 非法 |
| `KERN-005` | warning | presentation hint 非法或重复 |
| `KERN-006` | error | 标识符格式非法 |
| `KERN-007` | error | 必填构造缺失 |
| `KERN-008` | error | Relation 非法或成员名冲突 |
| `KERN-009` | error | Field type 或 type-specific 参数非法 |
| `KERN-010` | error | 同一实体对存在多条 Level 1 reference |
| `KERN-011` | error | reference/collection 未双向配对 |
| `PAT-001` | error | Pattern 未知 |
| `PAT-002` | error | Pattern 重复或参数形状非法 |
| `PAT-003` | error | Pattern 前置条件不满足；`crud` 的 fields 前置条件已由 `KERN-007` 覆盖 |

---

## 8. Conformance gates

**L1-CONF-001 — Executable gates.** 声称 Level 1 conformant 的实现 MUST 通过：

1. 正例 well-formedness；
2. 反例及 diagnostics code/severity/location；
3. Normalize defaults 与幂等性；
4. Capability IR expansion golden；
5. Target projection golden；
6. 同一输入两次完整编译的确定性比较。

参考套件位于 [`conformance/level-1/`](../conformance/level-1/)；
CRM 回归资产位于 [`testdata/crm/`](../testdata/crm/)。参考实现 MUST 提供
`scc conformance`（或等价入口）一次执行上述门槛。
