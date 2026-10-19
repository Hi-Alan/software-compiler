# 03A — Pattern Composition

> **Status:** Normative
> **Version:** 0.3.0-rc.1
> **Layer:** Pattern Expand — Capability IR 组合

---

## 1. Purpose

本章规定同一宿主上的多个 Pattern 如何把各自的 Capability IR fragment
组合为一个 `EntityCapabilities`。目标是使组合满足：

1. **确定性**：同一输入重复编译得到相同结果；
2. **无隐式覆盖**：后展开的 Pattern 不得静默替换先展开的主张；
3. **单调增加可合并**：集合型能力可以增加，不可隐式删除；
4. **冲突可诊断**：冲突必须指出宿主、语义键和双方 Pattern；
5. **不变量合取**：合并结果必须同时满足所有成员 Pattern 的不变量。

本章定义的是强类型 Capability IR 的组合语义，不定义 relation DSL、通用约束求解或双向转换。

> **Note — 声明式 `composition:` 块为 informative：** 部分 Pattern registry YAML
> （如 `patterns/registry/approval.yaml`）含有 `composition.rules` / `proposed_interactions`
> 等声明。这些块是供人阅读的**设计提案（proposal-draft）**，**当前 Go 编译器不读取、不执行**
> 其中声明的交互效果。使某条交互成为可执行语言能力的唯一途径是：经 RFC 裁决 +
> conformance 落地 + interaction phase 实现（见 §7 路线图）。任何把 `composition.rules`
> 当作已生效行为的理解都是错误的。

---

## 2. Terms

- **Fragment**：一个 PatternInstance 的 Expand 结果。
- **Identity key**：判断两个构造是否主张同一逻辑对象的稳定键。
- **Shape**：身份键以外、决定构造含义的标量字段。
- **Stable union**：保留已有顺序，按新值首次出现的顺序追加，并去重。
- **Atomic configuration**：必须作为整体比较和写入的一组字段，不能逐字段拼接。
- **Origin**：产生 fragment 的 Pattern 名。

普通合并只支持：

```text
相同主张       → 幂等去重
正交主张       → 并存
集合型新增     → stable union
同键不同 shape → PAT-CONFLICT-001
非法合并结果   → PAT-INV-001
```

删除、deny、冻结和条件收窄不属于普通合并。它们 MUST 由显式、强类型的 Pattern
交互规则定义；没有交互规则时 MUST 报 `PAT-CONFLICT-001`。

---

## 3. Normative Merge Semantics

### 3.1 Entity-level fields

| Capability | Identity / presence | Merge rule |
|---|---|---|
| `entity` | 宿主 Entity 名 | 每个 fragment MUST 等于宿主；不同值报 `PAT-CONFLICT-001`，空值报 `PAT-INV-001` |
| `patterns` | Pattern 名 | 按 BIR 声明顺序 stable union；重复 PatternInstance 报 `PAT-002` |
| `emit_schema` | boolean claim | OR；任一 Pattern 要求生成 schema 即为 `true`，其他 Pattern 不得关闭 |

### 3.2 Collection capabilities

| Capability | Identity key | Allowed merge | Conflict |
|---|---|---|---|
| Endpoint | `(resource, path)` | shape 相同时，`actions` stable union | `style` 或 `parameter` 不同 |
| API | `name` | 完全相同则去重 | `entity` 或 `base` 不同 |
| Menu | `path` | 完全相同则去重 | `title` 或 `icon` 不同 |
| Page | `path` | shape 相同时，`list_columns`、`form_fields` 分别 stable union | `kind`、`entity`、`label`、`api` 或 `search` 不同 |
| Relation | `(name, kind)` | 完全相同则去重 | `target`、`strength`、`parent_field`、`line_order_field` 或 `on_delete` 不同 |

Endpoint 的 action 并集是单调增加。例如一个流程 Pattern MAY 在已有 CRUD endpoint
上增加 `approve`，但不得通过省略 `update` 表示删除或冻结它。

Endpoint 的 identity key 是 `(resource, path)` 二元组。两个 endpoint 只有在
`resource` 与 `path` **同时**相等时才主张同一逻辑端点。`path` 从 shape 面移入
identity key：`path` 不同即为不同端点（各自成格），不再作为形状分歧面。

`resource` 的取值不受本条影响：它仍是宿主 Entity 名（见 §4.2 不变量），
在 identity key 中承担「对谁」的维度，与 `path` 承担的「在哪」维度正交。
形态为 `<resource>|<path>` 的诊断键按下例拼写：
`endpoints[Invoice|invoices]`。

**`path` 的形态（MUST）：** `path` 是**目标无关的逻辑路径**，即路径段的序列；
CapIR 中存储的形态 MUST **不带前导斜杠**（例：`invoices`、`invoices/search`）。
`/api/` 类前缀、前导 / 尾随 / 连续斜杠均为 target 实现约定，
MUST NOT 进入 CapIR 或参与 identity key 比较。**斜杠归一是生产者义务**：Pattern
与词汇层 MUST 在写 CapIR 前输出上述规范形态；Merge MUST 直接比较已存储的规范
`path`，MUST NOT 在合并阶段加入归一分支（normalization 属数据 / 词汇层，不是合并语义）。

嵌套子资源路径（父段锚定）与「多源态同名动作」的合并语义本代**不定义（defer）**，
登记见 [07-conformance.md §9](07-conformance.md)。

### 3.3 Lookup atomic configuration

以下字段构成一个原子配置：

```text
(catalog_role, display_field, sentinel_field, sort_field, allow_inactive)
```

其规则为：

1. 没有 lookup 元数据的 fragment 不参与该配置的合并；
2. 第一个 writer 写入完整配置；
3. 后续完全相同的配置幂等去重；
4. 任一字段不同均报 `PAT-CONFLICT-001`；
5. `allow_inactive: false` 的“已声明”状态由同组 `catalog_role` 等字段携带，
   不得把布尔零值解释成“无主张”。

### 3.4 Lifecycle / Ownership / RBAC

下列槽位由编译器实现处理，其合并语义在本规范中闭合（实现见
`internal/pattern/merge.go`）。它们不属于 §2 的“普通合并只支持”列表，因为语义更严格：

| Capability | Identity | Allowed merge | Conflict |
|---|---|---|---|
| `lifecycle` | 宿主 Entity（单一状态机） | 至多一个 Pattern 设置完整 lifecycle；多 Pattern 设置且定义 `DeepEqual` 不同 → `PAT-CONFLICT-001`；仅一个设置则采用该定义 | 两个不同 lifecycle 定义 |
| `permissions.ownership.ownership_field` | 宿主 Entity | **单值独占**：两个 Pattern 设置不同值 → `PAT-CONFLICT-001`（注意：**非 OR**） | 不同 `ownership_field` |
| `permissions.ownership.ownership_actions` | 宿主 Entity | stable union（授权 OR 的一部分） | — |
| `permissions.roles` | `role` | 不同 `role` 的 `Roles` 按 stable union（授权 OR）；同 `role` 不同 `actions` → `PAT-CONFLICT-001` | 同 `role` 异 `actions` |
| `permissions.source` | 宿主 Entity | 单值，第一个 writer；不同值 → `PAT-CONFLICT-001` | 不同 `source` |

要点：

- **`ownership_field` 是单值独占，不是授权 OR**。这与通用“grant 槽位 → or”表述相悖；
  此处以本规范为准：只有 `roles` 与 `ownership_actions` 取并集（OR），
  `ownership_field` 与 `source` 为单值冲突槽位。
- 状态机守卫 `field_rules` 与“写作用域边界（WSB）”的**合取（AND）**属于非单调交互，
  不在普通合并中实现；须经 RFC 裁决并在 interaction phase 中执行（见 §7）。
- `RBAC` 的动作词汇注入遵循 RFC-0001 的 `grant-OR` 与 RFC-0002 的 `boundary-AND`；
  单一 Pattern 不得越过 RFC 安全边界。

**Lifecycle 钉子（D-47 / D-13）：** 跨 Pattern 引用 lifecycle 变迁的统一参数名为
`on_transition`；变迁的寻址为 **`(from, action)`**（`(from, action)` 在宿主 lifecycle
内 MUST 唯一，见 [level-2-profile.md §5](level-2-profile.md) `L2-LIFE-001`），本规范
不新增第二套寻址。钉子是纯引用，消费 Pattern 的载荷（如 ledger 的 `events[]`）是该
Pattern 的参数，**不是** Kernel 钉子语法；本规范不为 `events[]` 定义 Kernel 级形状。

### 3.5 Output retention

只有 `entity` / `patterns` 溯源而没有实际能力的结果 MAY 被省略。

下列任一项存在时，Expand Pass MUST 保留该 `EntityCapabilities`：

- `emit_schema`；
- Endpoint、API、Menu、Page 或 Relation；
- lookup 原子配置中的任一字段。

因此 relation-only 与 lookup-only 展开都是有效 Capability IR，不得因没有 endpoint
或 page 而被丢弃。

---

## 4. Diagnostics and Invariants

### 4.1 Conflict

`PAT-CONFLICT-001` 的诊断 MUST 至少包含：

- 宿主 Entity；
- 冲突的 identity key；
- 两个 Origin Pattern；
- 双方发生差异的值。

`entity` 与宿主不一致是例外：诊断 MUST 包含宿主 Entity、Origin Pattern 和其错误的
Entity 值，不要求虚构第二个 Pattern Origin。

禁止采用“最后写入获胜”“优先级更高者覆盖”或依赖 BIR Pattern 顺序消解冲突。

### 4.2 Post-merge invariants

合并完成后实现 MUST 检查：

- Endpoint `resource` 等于宿主 Entity；
- API 和 Page 的 `entity` 等于宿主 Entity；
- API 名、Menu 路径、Page 路径非空；
- Relation 的 `name`、`kind`、`target` 非空；
- 每类 identity key 在合并结果中唯一；
- stable union 的集合中没有重复项。

失败 MUST 报 `PAT-INV-001`。

### 4.3 禁止的覆盖与合并纪律

普通合并 MUST NOT 采用下列任何覆盖手段；需要时 MUST 由显式、强类型的交互规则定义
（见 §7 路线图），不得借普通合并绕过：

1. 依赖 BIR Pattern 声明顺序“最后写入获胜”；
2. 引入全局整数 `priority` 让某 Pattern 覆盖其他；
3. 用“省略某 action”表示删除或冻结该能力（能力只能单调增加）；
4. 在普通合并中实现 deny / revoke / freeze；
5. 改写 identity key 以假装两个构造是同一对象从而蒙混覆盖；
6. 覆盖 Kernel 不变量、前置条件或 RFC 安全边界；
7. 业务 Pattern 直接修改展示细节 / 模板（属 Renderer 与 Presentation Spec 职责）；
8. 声明 `requires` 前置 Pattern 但同 BIR 未声明 → `PAT-004`（由 `registry.Requirer` 校验）。

违反任一项的合并 MUST 报 `PAT-CONFLICT-001` 或相应不变量错误；`PAT-004` 在合并前由
前置依赖校验报告。

---

## 5. Examples

### 5.1 正交组合：`crud × lookup`

输入：

```yaml
entities:
  - name: ComplaintCategory
    patterns:
      - crud
      - name: lookup
        params:
          display_field: name
          sentinel_field: is_sentinel
          sort_field: sort_order
          allow_inactive: false
```

`crud` 产生 schema、endpoint、API、menu 和 page；`lookup` 产生目录元数据。两者身份键
正交，合并结果 MUST 同时保留：

```yaml
entity: ComplaintCategory
patterns: [crud, lookup]
emit_schema: true
endpoints:
  - resource: ComplaintCategory
    actions: [list, create, get, update, delete]
catalog_role: lookup_catalog
display_field: name
sentinel_field: is_sentinel
sort_field: sort_order
```

`allow_inactive: false` 因 YAML `omitempty` MAY 不序列化，但仍属于 lookup 原子配置的值。

### 5.2 单调增加：Endpoint actions

已有主张：

```yaml
resource: Quote
style: rest_resource
path: quotes
parameter: quote
actions: [get, update]
```

另一个 Pattern 对相同 endpoint 增加：

```yaml
resource: Quote
style: rest_resource
path: quotes
parameter: quote
actions: [update, approve, reject]
```

结果为 stable union：

```yaml
actions: [get, update, approve, reject]
```

重复的 `update` 只保留一次。

### 5.3 同页字段扩展

两个 Pattern 对 `/quotes/:id/edit` 的 Page shape 完全一致，分别贡献：

```yaml
form_fields: [number, customer]
```

和：

```yaml
form_fields: [customer, note]
```

结果为：

```yaml
form_fields: [number, customer, note]
```

若第二个 Pattern 把同一路径的 `kind` 改为 `list`，则不是字段扩展，而是 shape 冲突，
MUST 报 `PAT-CONFLICT-001`。

### 5.4 Relation 冲突

Pattern A：

```yaml
name: lines
kind: collection
target: QuoteLine
strength: master_detail
```

Pattern B 对相同 `(lines, collection)` 主张 `target: DraftLine`。两个构造身份相同但
shape 不同，MUST 报：

```text
PAT-CONFLICT-001
entity=Quote
key=relations[lines|collection]
origins=(PatternA, PatternB)
```

不得保留先到者或后到者。

### 5.5 禁止把省略解释成收窄

`crud` 产生 `actions: [get, update]`，approval fragment 只产生 `actions: [approve]`。
普通合并结果是 `[get, update, approve]`；省略 `update` 不表示冻结。

如果 approval 要求“审批中禁止 update”，必须使用未来经 RFC 裁决的显式交互规则。
在该规则存在前，任何试图覆盖或删除 `update` 的实现 MUST 报 `PAT-CONFLICT-001`。

### 5.6 Endpoint 冲突诊断格式

Endpoint 的 identity key 是复合键，故其冲突诊断键按 §5.4 Relation 的同一拼写惯例
以 `|` 分隔两个分量。同一 `(Invoice, invoices)` 上两个 Pattern 主张不同 `style` 时：

```text
PAT-CONFLICT-001
entity=Invoice
key=endpoints[Invoice|invoices]
origins=(crud, approval)
diff=style: "rest_resource" != "rpc"
```

`path` 不同不产生该诊断——此时两者是不同端点，各自成格（§3.2）。

---

## 6. Conformance

参考实现至少 MUST 覆盖：

1. `crud × lookup` 双顺序组合不丢能力；
2. Endpoint actions 和 Page fields 的 stable union；
3. API、Menu、Page、Relation、lookup 配置的相同主张去重；
4. 上述每类同键不同 shape 的冲突诊断；
5. Registry 被直接调用时的重复 Pattern 检查；
6. relation-only、lookup-only 结果保留；
7. 合并后宿主引用不一致的 `PAT-INV-001`；
8. 正交 Pattern 重组（如 `crud × lookup` 两种 BIR 声明顺序） yielding 语义等价
   CapIR（`comp.permutation.semantic_equivalence`）。

---

## 7. 交互阶段路线图（非当前能力）

§2–§3 的普通合并只处理单调、强类型槽位。下列能力**当前不在编译器中**，仅在经 RFC 裁决 +
conformance 落地 + interaction phase 实现后才成为语言能力；在此之前相关 YAML 声明一律为
informative（见 §1 Note）：

- **P1 — 首个非单调交互**：以 `approval × crud` 为纵切，定义独立的 `ActionGuard` CapIR facet，
  在 Merge 之后、Validate 之前插入稀疏 interaction phase，实现 `add_guard` / `conjoin`
  （状态机守卫与写作用域边界的 AND 合取）。`update` 仍保留于动作词汇表，运行时由守卫表达式
  合取放行。记录多 contributor 与命中的 interaction rule。
- **P2 — 条件替换**：在出现**至少两个经验证真实用例**前不开放通用 override；届时先做受信内部
  `replace_if`（compare-and-set，带 `expect` 与 `origin`）；跨实体组合（如
  `master-detail × permission-propagation` 互斥）由 document-level validator 检查。
  声明式 override DSL 延后至第三方 Pattern authoring 成为明确需求。
- 与 accepted RFC 或规范正文冲突时的裁决顺序见 [README.md §1.1](README.md)（Level Profile → 规范正文 → 被 Profile 纳入的 accepted RFC）。
