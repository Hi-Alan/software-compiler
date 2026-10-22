# Stakeholder Pattern Spec

> **Doc-status:** living-spec
> **As-of:** 2026-08-20
> **Authority:** yes（`stakeholder` Pattern 语义契约；实现进度见 [README.md](README.md)）

> Status: `proposal-draft`；当前规范状态仍为 `Unspecified`  
> Registry entry: [`patterns/registry/stakeholder.yaml`](../../patterns/registry/stakeholder.yaml)  
> Scope: Business Pattern / access / proposed Level 2

## 应用场景

`stakeholder` 表达「宿主实例上声明**具名岗位字典**，并通过任命边把主体（人 / 组织）挂到岗位上」。典型说法是「任务要有策划、设计、执行、验收」「项目上有项目经理 / 财务 / 资料员」（对齐 [SRA](../../theory/SRA.md) L2-E；Salesforce Teams 一类实现）。

它适合以下场景：

- 同一业务对象上**多种异质职责**（每岗不同能力）；
- BIR 必须写出岗位码与基数，实现层再选用 SRA L2、中间表、Teams 等；
- 横切功能组（「售前专家组」「值班二线」）作为受任命主体——`group` 不是组织树节点（SF queue / SN assignment_group / Dynamics access team 三证，RFC-0013 §6.3）；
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
- 主体可否为 `user` / `org` / `group`；
- 岗位匹配时是否注入记录级 grant（及动作集）；
- 是否声明 **L2-D 推导规则**（L1 + 实体谓词 → 虚拟岗位）或 **org 边 × L1 矩阵**；
- 任命靠自带 `appoint`/`remove`，还是与 [`assignment`](assignment.md) 组合；
- 任命边上可否按主体差异化收紧 grant（`edge_override`）；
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

group 主体例（值班二线专家组：横切功能组，非组织树节点；成员表属运行时）：

```yaml
- stakeholder:
    roles:
      - { code: oncall_l2, cardinality: one }
    subject_types: [user, group]
    grant_actions:
      oncall_l2: [read, update_progress]
    edge_override: true   # 任命边可按主体收紧到 [read]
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
- 可选注入记录级 grant：`L2-E 匹配 ∨ L2-D 推导` ∧ role → abilities（单调 OR）；**双通道并集**——同一 `role_code` 同时出现在 `grant_actions` 与 `org_edge_matrix[].actions` 时，动作集取**并集**（单调 OR，RFC-0001；无优先级），并集后仍 ⊆ 宿主动作词汇；
- 注入任命动作词汇（若给出；仅约束 L2-E 边）；
- 若 `edge_override: true`：投影「边上可携带 per-subject 动作集，MUST ⊆ 该岗并集动作集（只能收紧）」的边形状声明；
- **不**写死 Target 必须用 SRA；**不**把具体任命人写进 BIR；**不**把 L2-D 展开成海量 L2-E 边。

## 参数决议

| 参数 | 类型 | 必填 | 默认值 | 语义 |
|---|---|---|---|---|
| `roles` | role[] | **是** | — | 岗位列表；每项含 `code`（必填）、`cardinality`（默认 `one`） |
| `subject_types` | enum[] | 否 | `[user]` | 允许的主体：`user` \| `org` \| `group`。`group` = 运行时用户组成员表（BIR 只声明形状，不物化成员；与 assignment 受派组共用同一运行时组表——单一 group 词汇，[RFC-0013](../rfcs/RFC-0013-unified-cross-pattern-vocabulary.md) §6.3） |
| `actions` | action[] | 否 | `[appoint, remove]` | 任命动作词汇（L2-E） |
| `grant_actions` | action[] \| map | 否 | — | **岗位默认 grant**：省略=本版不强制注入 grant；给出则按岗或统一授予（与 ownership 同类）。岗位只提供默认动作集——per-subject 差异化经 `edge_override` 表达 |
| `edge_override` | boolean | 否 | `false` | `true` 时运行时任命边可携带 per-subject 动作集，MUST ⊆ 该岗 grant 动作集（**只能收紧**，不得放宽）；违者运行时拒绝（SF Account/Opportunity Team：每个成员自带 access level，岗位给默认值） |
| `derived` | derived_rule[] | 否 | — | L2-D 一般规则：L1 + 实体谓词 → 虚拟岗位 |
| `org_edge_matrix` | matrix_row[] | 否 | — | L2-D org 边矩阵：`rel × l1_role → actions` |

省略 `roles` 或空列表 → `PAT-002`。`code` 重复 → `PAT-003`。`derived[].role` / `org_edge_matrix[].rel` 不在 `roles` 中 → `PAT-003`。

**grant 双通道合并：** 同一 `role_code` 同时出现于 `grant_actions` 与 `org_edge_matrix[].actions` 时动作集取**并集**（单调 OR，RFC-0001；无优先级、无覆盖）。

### 任命边运行时语义

- **`cardinality: one` 的幂等替换：** 对单槽岗位重复 `appoint` → **替换**现任（幂等、原子，无「先 remove 再 appoint」的空窗）；`remove` 后无主直到下次 appoint。「新旧双在岗」交接期语义不进 BIR（二选一已钉死为替换）；
- **时间窗：** `valid_from` / `valid_to` 属运行时边属性（Workday effective dating 同类需求），列扩展候选，不进 BIR；
- **并发双 appoint：** `cardinality: one` 下并发任命以先到为准，后到者替换（claim 先到先得同款并发语义，Target MUST 契约）——本版钉死**替换**语义，「拒绝双任命（报错保留现任）」不采纳。

### `roles[].cardinality`

| 值 | 语义 |
|----|------|
| **`one`** | 该岗至多一个 subject |
| **`many`** | 该岗允许多 subject（同岗多人） |

### `derived[]`（L2-D 一般规则）

| 字段 | 必填 | 语义 |
|------|------|------|
| `role` | **是** | 推导出的虚拟岗位码；须 ∈ `roles[].code` |
| `l1_roles` | **是** | 触发推导的 L1 角色码列表（非空）；MUST 在模型级有效角色词表（顶层 `roles` ∪ rbac 声明，[RFC-0013](../rfcs/RFC-0013-unified-cross-pattern-vocabulary.md) §6.1）可解析，Validate 波次校验，违者 `PAT-003` |
| `predicate` | **是** | 实体谓词（相对宿主实例 + `current_user`）；MUST ⊆ `permission_predicate` 子集（[RFC-0012](../rfcs/RFC-0012-permission-predicate-subset.md)）；省略 → `PAT-002` |

> 迁移注记（RFC-0012 §9）：本页示例中 `type in ['special_type']`（字段 × 字面量）不在子集文法内——是否为宿主侧常量条件引入 `field == literal` 形状属 RFC-0012 实施波次裁决，示例届时改写。

**compileScope 契约（[RFC-0012](../rfcs/RFC-0012-permission-predicate-subset.md) §6.3）：** `derived[]` 作为记录级 grant 源（L2-D 推导），CapIR 上 MUST 携带 `compile_scope: query` 能力声明；Target MUST NOT 以「逐行 check 后内存过滤」实现授权 list。

### `org_edge_matrix[]`（L2-D org 边）

| 字段 | 必填 | 语义 |
|------|------|------|
| `rel` | **是** | 组织关系岗位码；须 ∈ `roles[].code`，且 `subject_types` 含 `org` |
| `l1_role` | **是** | 该组织内的 L1 角色；MUST 在有效角色词表可解析（同 `derived[].l1_roles`，RFC-0013 §6.1）。**单值**——「主管或副主管都可代表部门」复制为多行；同 `rel` 多行按 **OR 合并**（单调），无优先级 |
| `actions` | 否 | 默认 `[read]`；匹配时授予（与 `grant_actions` 并集，见上） |

## 与其它 Pattern

- **[`ownership`](ownership.md)：** L2 单槽退化；有完整多岗位时用本 Pattern，ownership 仍可并存（例如另有商业属主）。并存时属主**不自动占岗**——须显式 appoint（无 `seed_from_owner` 隐式注入，避免双通道 grant 静默叠加）。
- **[`assignment`](assignment.md)：** 同质槽 + 派/转/认领；异质岗不用 assignment。可组合：assignment 动作写入某 `role_code` 的 subject。受派组（`allow_group`）与 `subject_types: group` **共用同一运行时组表**（单一 group 词汇，RFC-0013 §6.3）。**委派/代理（delegation：请假期间代理人行使岗位 grant）不属本 Pattern**——临时 appoint 破坏审计与基数不变量；落点在 assignment（运行时委托）与 approval（审批代理），本版均未规范化（显式划界，非真空）。
- **[`org-scope`](org-scope.md) / [`sharing`](sharing.md)：** 粗可见或扁平例外；不能替代具名岗位，也不能用加宽 org-scope 冒充 L2-D。
- **[`permission-propagation`](permission-propagation.md)：** L3-P；消费本 Pattern 在源实体上的 **L2-E** 岗位码（L2-D 作传导源见其 Unspecified——V1 仅解析 L2-E 与约定码）。
- **[`rbac`](rbac.md)：** 谁可执行 appoint；对象级动作与岗位 grant 正交合取；`derived.l1_roles` 引用的是模型级有效角色词表（RFC-0013 §6.1）。
- **[`notification`](notification.md)：** `stakeholder:{code}` 收件人来源消费本 Pattern 岗位字典；watcher/订阅型干系人（无 grant 或只读 grant + 通知）属通知族正交，**不**在本 Pattern 塞只读岗位冒充。RACI 一类方法论角色词汇**不另立 Pattern**：R/A 仅可作本 Pattern 岗位码命名预设（如 `code: accountable, cardinality: one`，单槽对应「A 必须单点」）；C/I 归 notification 收件人来源。见 [notification 非示例 7](notification.md#7-照单全收-raci另立四角色责任-pattern)。
- **[SRA](../../theory/SRA.md)：** L2-E / L2-D 为实现蓝本；非唯一 Target。

## 实现方案对照

| 方案 | 证据 | 启示 |
|---|---|---|
| SRA L2-E 边表 | theory/SRA | `(entity, role_code, subject)`；推荐实现之一 |
| SRA L2-D / org 边矩阵 | theory/SRA §8.2；sra-laravel R4/R5 | 推导不落用户边；换人改 L1 |
| Salesforce Account/Opportunity Team | SF | 具名成员 + 角色（偏 L2-E）；**每成员自带 access level、岗位给默认值**（`edge_override` 证据） |
| SF criteria-based sharing | SF | 与 L2-D「规则推导可见」同构方向 |
| org-scope / sharing 硬凑多岗 | — | **非示例**；见划界 |

## 模式总结

### POEA 六元组

| 要素 | `stakeholder` 候选定义 |
|---|---|
| Name | `stakeholder` |
| Intent | 为宿主声明具名岗位字典、L2-E 任命边，及可选 L2-D 推导 / org 边矩阵（可选 grant，岗位默认 + 边级收紧包络） |
| Params | **必选** `roles`；可选 `subject_types`（user/org/group）/ `actions` / `grant_actions` / `edge_override` / `derived` / `org_edge_matrix` |
| Requires | 宿主 Entity；roles 合法；derived/matrix 引用的岗位码 ∈ roles；l1_roles ⊆ 有效角色词表（RFC-0013）；derived.predicate ⊆ permission_predicate（RFC-0012） |
| Expansion | 投影字典与边形状；投影推导/矩阵；可选 grant（双通道并集，单调 OR）；注入任命动作；不绑定唯一 Target |
| Invariants | 不替代 ownership 单槽语义；不把同质 multi 冒充岗位；不把任命人写进 BIR；L2-D 不展开为海量 L2-E；edge_override 只能收紧；cardinality:one 重复 appoint 为幂等替换 |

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

### 7. 用临时 appoint 冒充委派

```yaml
# 错误：主管请假，把代理人临时 appoint 到 manager 岗「顶几天」
# ——审计上代理期与正式任期不可区分，且挤占 cardinality: one 单槽
```

**正确方向：** 委派/代理走 assignment（运行时委托）或 approval（审批代理）的邻域参数（本版未规范化）；本 Pattern 只承载正式任命。

### 8. 把 group 成员写进 BIR

```yaml
# 错误
subject_types: [group]
roles:
  - { code: oncall_l2, members: [user_7, user_42] }
```

**正确方向：** BIR 只声明「主体可为 group」；成员表属运行时（与 assignment 受派组同一组表）。

## 尚未确定的语义

- 岗位 → abilities 完整矩阵 DSL 与 tenant overlay；
- `grant_actions` 按岗 map 的正式语法；
- 与 assignment 组合时动作名归一（assign vs appoint）；
- `predicate` 谓词方言文法细节（**子集纪律已 Specified**：⊆ `permission_predicate`，RFC-0012；文法/静态检查的机器化属 implemented 波次；宿主侧常量条件形状见上文迁移注记）；
- 任命边时间窗（`valid_from` / `valid_to`）与交接期双在岗（运行时边属性，扩展候选）；
- 委派/代理（delegation）的参数化（划界给 assignment / approval，见「与其它 Pattern」）；
- 若语料证明推导规则常独立于显式任命且 Requires 冲突难合，再评估拆 `derived-stakeholder`（本版不拆）。

## Schema 前资料（核对）

跨切未决见 [`schema-prep-open-questions.md`](schema-prep-open-questions.md)。

| 检查项 | 本版 |
|--------|------|
| BIR 包络 | 岗位字典、`derived` / `org_edge_matrix`、可选 grant（岗位默认 + `edge_override` 包络）；任命边 ∈ 运行时 |
| 核心 params | `roles[]`（含 cardinality）；可选 L2-D 块；`edge_override` |
| proposed / unspecified | 岗→abilities DSL；任命边时间窗；拆 derived-stakeholder（本版不拆） |
| Requires | roles 合法；derived/matrix 引用 ∈ roles；`l1_roles` / `l1_role` ⊆ 有效角色词表（RFC-0013 §6.1）；predicate ⊆ permission_predicate（RFC-0012） |
| Expansion | 投影字典/边/推导；任命动作；grant 双通道并集（OR）；不绑唯一 Target |
| Invariants | ≠ ownership 单槽；≠ assignment 同质 multi；不写具体用户；L2-D 不展开为海量 L2-E；edge_override 只能收紧 |
| Composition | 被 permission-propagation 消费（V1 仅 L2-E 岗位码）；与 rbac 合取；与 ownership 并存不自动占岗 |
| render_touches | `fields: [stakeholder_roles]`；可选 grants |

**写 schema 候选枚举：** `cardinality ∈ {single, multi}`（以文档/YAML 为准）；`subject_types` 候选含 `user`/`org`/`group`（RFC-0013 §6.3）；`edge_override ∈ {true, false}`（默认 false）。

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
