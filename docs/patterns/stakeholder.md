# Stakeholder Pattern Spec

> Status: `proposal-draft`；当前规范状态仍为 `Unspecified`  
> Registry entry: [`patterns/registry/stakeholder.yaml`](../../patterns/registry/stakeholder.yaml)  
> Scope: Business Pattern / access / proposed Level 2

## 应用场景

`stakeholder` 表达「宿主实例上声明**具名岗位字典**，并通过任命边把主体（人 / 组织）挂到岗位上」。典型说法是「任务要有策划、设计、执行、验收」「项目上有项目经理 / 财务 / 资料员」（对齐 [SRA](../../theory/SRA.md) L2-E；Salesforce Teams 一类实现）。

它适合以下场景：

- 同一业务对象上**多种异质职责**（每岗不同能力）；
- BIR 必须写出岗位码与基数，实现层再选用 SRA L2、中间表、Teams 等；
- 与 [`ownership`](ownership.md)（单槽退化）、[`assignment`](assignment.md)（同质派单动作）组合。

它不适合：

- 单槽属主 grant——那是 [`ownership`](ownership.md)；
- 同质多人受派（无岗位码）——那是 [`assignment`](assignment.md) 的 `multiplicity: multi`；
- 本部门整批可见——那是 [`org-scope`](org-scope.md)；
- 无岗位语义的逐条例外——那是 [`sharing`](sharing.md)；
- 全局角色 × 动作——那是 [`rbac`](rbac.md)。

**易混句：** BIR 用本 Pattern **声明需求**；[SRA](../../theory/SRA.md) L2 是**候选实现**，不是 BIR 本体。没有 Pattern 声明，就无法在实现层「选用 SRA」。

## BIR 包络 vs 运行时（§1.5）

| 进 BIR（不变） | 运行时 |
|----------------|--------|
| 岗位码列表、每岗基数、主体类型包络 | 任命边：谁在哪个 `role_code` 上（L2-E） |
| （可选）`derived` / `org_edge_matrix` 规则形状 | L2-D 不落用户边；换人改 L1 成员即可 |
| （可选）岗位 → 默认能力矩阵形状 | 矩阵在租户侧的具体成员（product overlay） |
| 任命动作词汇（若自带） | 具体 appoint/remove 历史 |

见 [BM-SPEC §1.5](../../theory/BM-SPEC.md)。L2-E 与 L2-D 同属本 Pattern 的**子形态**，不另立 Pattern 名（对齐 [SRA](../../theory/SRA.md)「不新增平行境」；纪律见 [RFC-0002](../rfcs/RFC-0002-permission-propagation-and-crosscuts.md)（`accepted`））。

## 业务需求

- 哪个 Entity 声明 stakeholder；
- 有哪些 `role_code`、每岗 `cardinality`（one / many）；
- 主体可否为 `user` / `org`；
- 岗位匹配时是否注入记录级 grant（及动作集）；
- 是否声明 **L2-D 推导规则**（L1 + 实体谓词 → 虚拟岗位）或 **org 边 × L1 矩阵**；
- 任命靠自带 `appoint`/`remove`，还是与 [`assignment`](assignment.md) 组合；
- 与 ownership / sharing / org-scope / [`permission-propagation`](permission-propagation.md) 如何 OR 组合（RFC-0001）。

## 解决方案

```yaml
- name: Task
  patterns:
    - stakeholder:
        roles:
          - { code: planner,  cardinality: one }
          - { code: designer, cardinality: one }
          - { code: executor, cardinality: one }
          - { code: acceptor, cardinality: one }
        subject_types: [user]
        actions: [appoint, remove]
```

组织主体例（设计 / 执行 / 检验部门，见 [org-scope 非示例](org-scope.md#非示例一任务多部门职责设计--执行--检验)）：

```yaml
- stakeholder:
    roles:
      - { code: designing,  cardinality: one }
      - { code: executing,  cardinality: one }
      - { code: inspecting, cardinality: one }
    subject_types: [org]
```

组织主体 + L2-D 推导例（部门助理自动成为某类项目的 `doc_admin`；SRA R4）：

```yaml
- name: Project
  patterns:
    - stakeholder:
        roles:
          - { code: manager, cardinality: one }
          - { code: doc_admin, cardinality: many }
        subject_types: [user, org]
        derived:
          - role: doc_admin
            l1_roles: [dept_assistant]
            predicate: "department_id == current_user.org AND type in ['special_type']"
```

org 边矩阵例（监督/执行部门 × 部门内 L1 角色 → abilities；SRA R5）：

```yaml
- stakeholder:
    roles:
      - { code: supervising, cardinality: one }
      - { code: executing, cardinality: one }
    subject_types: [org]
    org_edge_matrix:
      - { rel: supervising, l1_role: manager, actions: [read, update] }
      - { rel: executing, l1_role: worker, actions: [read, update_progress] }
```

Expand 产生权限/协作级 Capability IR 候选：

- 校验 `roles` 非空、`code` 唯一；
- 投影岗位字典与边形状 `(entity, role_code, subject)`（L2-E）；
- 若有 `derived`：投影推导规则；校验 `role` ∈ `roles[].code`；**不**为每人每实例落用户边；
- 若有 `org_edge_matrix`：投影 `M(rel, l1_role) → actions`；`rel` 须为允许 org 主体的岗位码；
- 可选注入记录级 grant：`L2-E 匹配 ∨ L2-D 推导` ∧ role → abilities（单调 OR）；
- 注入任命动作词汇（若给出；仅约束 L2-E 边）；
- **不**写死 Target 必须用 SRA；**不**把具体任命人写进 BIR；**不**把 L2-D 展开成海量 L2-E 边。

## 参数决议

| 参数 | 类型 | 必填 | 默认值 | 语义 |
|---|---|---|---|---|
| `roles` | role[] | **是** | — | 岗位列表；每项含 `code`（必填）、`cardinality`（默认 `one`） |
| `subject_types` | enum[] | 否 | `[user]` | 允许的主体：`user` \| `org` |
| `actions` | action[] | 否 | `[appoint, remove]` | 任命动作词汇（L2-E） |
| `grant_actions` | action[] \| map | 否 | — | 省略=本版不强制注入 grant；给出则按岗或统一授予（与 ownership 同类） |
| `derived` | derived_rule[] | 否 | — | L2-D 一般规则：L1 + 实体谓词 → 虚拟岗位 |
| `org_edge_matrix` | matrix_row[] | 否 | — | L2-D org 边矩阵：`rel × l1_role → actions` |

省略 `roles` 或空列表 → `PAT-002`。`code` 重复 → `PAT-003`。`derived[].role` / `org_edge_matrix[].rel` 不在 `roles` 中 → `PAT-003`。

### `roles[].cardinality`

| 值 | 语义 |
|----|------|
| **`one`** | 该岗至多一个 subject |
| **`many`** | 该岗允许多 subject（同岗多人） |

### `derived[]`（L2-D 一般规则）

| 字段 | 必填 | 语义 |
|------|------|------|
| `role` | **是** | 推导出的虚拟岗位码；须 ∈ `roles[].code` |
| `l1_roles` | **是** | 触发推导的 L1 角色码列表（非空） |
| `predicate` | **是** | 实体谓词（相对宿主实例 + `current_user`）；MUST ⊆ `permission_predicate` 子集（[RFC-0012](../rfcs/RFC-0012-permission-predicate-subset.md)）；省略 → `PAT-002` |

**compileScope 契约（[RFC-0012](../rfcs/RFC-0012-permission-predicate-subset.md) §6.3）：** `derived[]` 作为记录级 grant 源（L2-D 推导），CapIR 上 MUST 携带 `compile_scope: query` 能力声明；Target MUST NOT 以「逐行 check 后内存过滤」实现授权 list。

### `org_edge_matrix[]`（L2-D org 边）

| 字段 | 必填 | 语义 |
|------|------|------|
| `rel` | **是** | 组织关系岗位码；须 ∈ `roles[].code`，且 `subject_types` 含 `org` |
| `l1_role` | **是** | 该组织内的 L1 角色 |
| `actions` | 否 | 默认 `[read]`；匹配时授予 |

## 与其它 Pattern

- **[`ownership`](ownership.md)：** L2 单槽退化；有完整多岗位时用本 Pattern，ownership 仍可并存（例如另有商业属主）。
- **[`assignment`](assignment.md)：** 同质槽 + 派/转/认领；异质岗不用 assignment。可组合：assignment 动作写入某 `role_code` 的 subject。
- **[`org-scope`](org-scope.md) / [`sharing`](sharing.md)：** 粗可见或扁平例外；不能替代具名岗位，也不能用加宽 org-scope 冒充 L2-D。
- **[`permission-propagation`](permission-propagation.md)：** L3-P；消费本 Pattern（含 L2-D）在源实体上的岗位码。
- **[`rbac`](rbac.md)：** 谁可执行 appoint；对象级动作与岗位 grant 正交合取；`derived.l1_roles` 引用的是 L1 词汇。
- **[`notification`](notification.md)：** `stakeholder:{code}` 收件人来源消费本 Pattern 岗位字典。RACI 一类方法论角色词汇**不另立 Pattern**：R/A 仅可作本 Pattern 岗位码命名预设（如 `code: accountable, cardinality: one`，单槽对应「A 必须单点」）；C/I 归 notification 收件人来源。见 [notification 非示例 7](notification.md#7-照单全收-raci另立四角色责任-pattern)。
- **[SRA](../../theory/SRA.md)：** L2-E / L2-D 为实现蓝本；非唯一 Target。

## 实现方案对照

| 方案 | 证据 | 启示 |
|---|---|---|
| SRA L2-E 边表 | theory/SRA | `(entity, role_code, subject)`；推荐实现之一 |
| SRA L2-D / org 边矩阵 | theory/SRA §8.2；sra-laravel R4/R5 | 推导不落用户边；换人改 L1 |
| Salesforce Account/Opportunity Team | SF | 具名成员 + 角色（偏 L2-E） |
| SF criteria-based sharing | SF | 与 L2-D「规则推导可见」同构方向 |
| org-scope / sharing 硬凑多岗 | — | **非示例**；见划界 |

## 模式总结

### POEA 六元组

| 要素 | `stakeholder` 候选定义 |
|---|---|
| Name | `stakeholder` |
| Intent | 为宿主声明具名岗位字典、L2-E 任命边，及可选 L2-D 推导 / org 边矩阵（可选 grant） |
| Params | **必选** `roles`；可选 `subject_types` / `actions` / `grant_actions` / `derived` / `org_edge_matrix` |
| Requires | 宿主 Entity；roles 合法；derived/matrix 引用的岗位码 ∈ roles |
| Expansion | 投影字典与边形状；投影推导/矩阵；可选 grant；注入任命动作；不绑定唯一 Target |
| Invariants | 不替代 ownership 单槽语义；不把同质 multi 冒充岗位；不把任命人写进 BIR；L2-D 不展开为海量 L2-E |

## 非示例

### 1. 只用 theory「上 SRA」而不写 Pattern

产品说「实现用 SRA」，BIR 无 `stakeholder` → 需求未表达，无法选型与校验。

**正确方向：** BIR 挂本 Pattern；Target 再选 SRA 或其他。

### 2. 用 assignment 表达四岗

见 [`assignment` 非示例 6](assignment.md)。

### 3. 用多行 sharing 假装岗位

见 [`sharing`](sharing.md) / [org-scope 非示例](org-scope.md#非示例一任务多部门职责设计--执行--检验)。

### 4. 把具体用户写进 BIR

```yaml
# 错误
stakeholder:
  roles:
    - { code: planner, user: user_42 }
```

**正确方向：** BIR 只定 `code` / `cardinality`；任命是运行时边。

### 5. 用批写 L2-E 边冒充 L2-D

```yaml
# 错误：助理换人时批改每个项目的 doc_admin 任命边
```

**正确方向：** `derived` 规则；换人只改 L1 成员。

### 6. 用加宽 org-scope 冒充推导岗位

无岗位码、泄密面过大。见 [org-scope 非示例](org-scope.md#非示例一任务多部门职责设计--执行--检验)。

## 尚未确定的语义

- 岗位 → abilities 完整矩阵 DSL 与 tenant overlay；
- `grant_actions` 按岗 map 的正式语法；
- 与 assignment 组合时动作名归一（assign vs appoint）；
- `predicate` 表达式方言与静态检查；`l1_roles` 与 rbac 角色词汇的正式绑定；
- 若语料证明推导规则常独立于显式任命且 Requires 冲突难合，再评估拆 `derived-stakeholder`（本版不拆）。

## Schema 前资料（核对）

跨切未决见 [`schema-prep-open-questions.md`](schema-prep-open-questions.md)。

| 检查项 | 本版 |
|--------|------|
| BIR 包络 | 岗位字典、`derived` / `org_edge_matrix`、可选 grant；任命边 ∈ 运行时 |
| 核心 params | `roles[]`（含 cardinality）；可选 L2-D 块 |
| proposed / unspecified | 岗→abilities DSL；拆 derived-stakeholder（本版不拆） |
| Requires | roles 合法；derived/matrix 引用 ∈ roles |
| Expansion | 投影字典/边/推导；任命动作；不绑唯一 Target |
| Invariants | ≠ ownership 单槽；≠ assignment 同质 multi；不写具体用户 |
| Composition | 被 permission-propagation 消费；与 rbac 合取 |
| render_touches | `fields: [stakeholder_roles]`；可选 grants |

**写 schema 候选枚举：** `cardinality ∈ {single, multi}`（以文档/YAML 为准）；`subject_types` 候选含 `user`/`org`。

## 追溯与实现状态

| 内容 | 当前来源 |
|---|---|
| Pattern inventory | [`spec/03-patterns.md`](../../spec/03-patterns.md) |
| POEA | [`theory/POEA.md`](../../theory/POEA.md) |
| 蓝本 | [SRA](../../theory/SRA.md) L2-E / L2-D；SF Teams / criteria sharing |
| L3-P 消费方 | [`permission-propagation`](permission-propagation.md) |
| 纪律 | [RFC-0002](../rfcs/RFC-0002-permission-propagation-and-crosscuts.md)（`accepted`） |
| 退化特例 | [`ownership`](ownership.md) |
| 同质对照 | [`assignment`](assignment.md) `multiplicity` |

实现进度（是否接入、已执行子集、已知缺口）统一维护在 Pattern 库索引 [`docs/patterns/README.md`](README.md)，可执行集由 `internal/pattern/status_index_test.go` 机器断言。Quote-to-Cash 无本 Pattern 实例。
