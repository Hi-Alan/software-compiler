# Approval Pattern Spec

> Status: `proposal-draft`；当前规范状态仍为 `Unspecified`  
> Registry entry: [`patterns/registry/approval.yaml`](../../patterns/registry/approval.yaml)  
> Scope: Business Pattern / behavioral / proposed Level 2（扩展候选供 Level 3）

## BIR 包络 vs 运行时（§1.5）

| 进 BIR | 运行时 |
|--------|--------|
| `when`、路由角色、冻结策略、（扩展）链/会签形状 | 候选人解析结果、步进度、票面 |

引擎与拓扑属 Target（见下节 RFC-0004）；伴随副作用走 `actions:`，不塞进本 Pattern params。

## 应用场景

`approval` 在已有 `lifecycle` 之上叠加**人审**：条件准入、审批角色路由、提交后是否冻结编辑。典型对象是超过金额阈值的报价/订单审批（OD-24、DL-25、EN-23、SF-30），以及 Workday BPF 中的 Approval / Approval Chain 形态（WD-20~25）。

它适合以下场景：

- 某些变迁需要人审通过才能继续；
- 是否进入审批由 Expression 谓词决定（金额、条件路由）；
- 审批人按角色（或扩展候选中的组织相对角色）解析，而不是写死用户 ID；
- 待批期间需要锁住普通 `update`（SF-30）。

它不适合：

- 自己维护状态枚举与变迁图——那是 [`lifecycle`](lifecycle.md)；
- 可含循环的自由编排工作流——图不进 BIR（POEA §3.2；[RFC-0004](../rfcs/RFC-0004-workflow-bir-boundary.md)）；线性多级链见下文扩展候选，任意图仍不入库；
- 记录级读/写权限矩阵本身——那是 `rbac` / `ownership` / `org-scope`（路由 ≠ 授权，见扩展候选 §4）。

## Target 实现与伴随副作用（RFC-0004）

`approval` 是**业务包络**（`when` / 路由 / `freeze_on_submit` / 与 lifecycle 的 `approve`·`reject` 绑定），不是引擎选型。

| 层 | 允许 | 禁止 |
|----|------|------|
| **BIR** | 本 Pattern 参数 + 宿主 `lifecycle` | 节点/边/循环；Camunda/Temporal 等产品名 |
| **Target** | 用 workflow runtime **实现**审批跑次（ApprovalRun / StepRun / Task）；可选 `realized_by: workflow_runtime` | 扩大包络：发明未声明变迁、旁路 freeze/rbac/SoD |
| **伴随副作用** | 同流程实例可混跑，但须在 BM 用 **`actions:`（ActionRule）+ capabilities** 单独声明 | 把发短信 / PDF / To-Do 塞进 `approval` params |

合入语义：引擎人审面 ⊆ 本包络；Escape 面 ⊆ 已声明 ActionRule/Capability；交叉不得旁路冻结与授权。详见 [RFC-0004](../rfcs/RFC-0004-workflow-bir-boundary.md)。

## 业务需求

一个可移植的审批模式至少需要确定：

- 宿主是否已有 `lifecycle`（硬前置）；
- 何时必须进入审批（`when`）；
- 谁是审批角色（`approver_role`）；
- 进入待批后是否冻结裸 `update`（`freeze_on_submit`）；
- 批准/驳回如何打回 lifecycle 已有动作；
- 与 `crud`、`rbac`、扩展多级链/会签的边界。

## 解决方案（Level 2 核心）

Pattern 声明挂在业务 Entity 上，且**同一宿主必须已声明 `lifecycle`**。Quote-to-Cash 是核心蓝本：

```yaml
patterns:
  - name: crud
  - name: lifecycle
    params:
      field: state
      states: [draft, pending_approval, sent, won, lost]
      initial: draft
      transitions:
        - { from: draft, to: pending_approval, action: submit }
        - { from: pending_approval, to: sent, action: approve }
        - { from: pending_approval, to: draft, action: reject }
        # ...
      field_rules:
        pending_approval: { editable: [] }
  - name: approval
    params:
      when: "grand_total > 50000"
      approver_role: sales_manager
      freeze_on_submit: true
```

路由条件、审批角色、是否冻结由**建模者显式声明**；规范不规定业务阈值数字。

Expand 产生流程级 Capability IR 候选：

- 校验宿主已展开 `lifecycle`；
- 投影 `when` 准入谓词；
- 投影 `approver_role` 路由挂点（候选人集）；
- 将 `approve` / `reject`（或 `on_approve` / `on_reject` 所指动作）纳入动作面；
- 若 `freeze_on_submit: true`，在待批态投影「禁止裸 update、允许 approve/reject」。

不自造状态集；不替代 `rbac` 授权检查。

## 参数决议（Level 2 核心）

| 参数 | 类型 | 必填 | 默认值 | 语义 |
|---|---|---|---|---|
| `when` | Expression（string） | **是** | — | 为真才进入审批路径 |
| `approver_role` | string（role id） | **是** | — | 全局角色路由（扁平单级） |
| `freeze_on_submit` | boolean | **是** | — | 待批时是否冻结裸 `update` |
| `exclude_initiator` | boolean | 否 | 省略=不启用 | 发起人 ∉ 审批人（SoD，WD-24）；assignment 侧对称物见 [`claim_own_created`](assignment.md#认领-claim-与职责分离-sod) |
| `on_approve` | action name | 否 | 识别 lifecycle 中 `action: approve` | 批准后触发的 lifecycle 动作 |
| `on_reject` | action name | 否 | 识别 lifecycle 中 `action: reject` | 驳回后触发的 lifecycle 动作 |
| `pending_state` | state name | 否 | `pending_approval`（若存在于 lifecycle.states） | 待批状态名 |

`when`、`approver_role`、`freeze_on_submit` 省略时必须报 `PAT-002`。`on_approve` / `on_reject` 若显式给出，必须对应宿主 lifecycle 已有 transition `action`。

## 与 `lifecycle` 的结合

二者**正交叠加**：lifecycle 提供状态机，approval 挂在机上做人审，不另造状态。

| 层 | 负责 | 不负责 |
|---|---|---|
| `lifecycle` | `states` / `transitions` / `action` / `field_rules` | 谁可以批、金额门槛 |
| `approval` | `when`、路由、`freeze_on_submit`、与 approve/reject 绑定 | 自建状态枚举 |

**绑定规则（对齐 Quote-to-Cash + L3 `pattern.lifecycle_approval.freeze_on_submit`）：**

1. **Requires**：宿主 MUST 已有 `lifecycle`，否则 `PAT-003`（POEA）。
2. **待批态**：lifecycle 中须有可作待批的状态（约定名 `pending_approval`，或由 `pending_state` 指定）；approval **不**重复声明 from/to 图。
3. **提交分叉**：进入审批的 lifecycle 动作（如 `submit`）触发时求值 `when`——为真则进入待批并启动人审；为假则走建模者在 lifecycle 中**显式写出**的非审批路径（本版不自动发明旁路边）。
4. **冻结合取**：`freeze_on_submit: true` 且处于待批态 → `crud.update` denied，`approval.approve` / `reject` allowed；并与 lifecycle `field_rules[pending].editable: []` **合取**（SF-30）。`freeze_on_submit: false` 时 approval 不额外主张冻结，仅依赖 `field_rules`。
5. **展开顺序**：结构族 → 流程族内 `lifecycle` 先于 `approval`。

完整组合说明亦见 [`lifecycle.md`](lifecycle.md)。

## 运行时数据与主数据关联（候选）

Pattern 参数是**编译期定义**（挂在 Quote / SalesOrder 等宿主 Entity 上）；多级链进度、会签票面是**运行时实例数据**，不得塞进宿主宽表列或用额外 lifecycle 状态枚举冒充。

### 两层分离

| 层 | 存什么 | 存哪 | 谁写 |
|---|---|---|---|
| **定义** | `when`、`steps`、`quorum`、`approver*` | 模型 / Pattern 元数据（BIR） | 建模者 |
| **宿主主数据** | 业务字段 + lifecycle `state` | `quotes` / `sales_orders` 等 | 业务 CRUD / 变迁 |
| **审批运行时** | 本次审批跑次、步进度、每人表决 | Expand 注入的附属实体（下表） | 审批引擎 |

宿主上**只保留** lifecycle 的 `state`（如 `pending_approval`）作为业务可见粗状态；链走到第几步、谁已签，一律在运行时表。

### 与主数据的关联（SN-34）

```text
Quote (主数据)
  id, grand_total, state, ...
       │
       │  1 : 0..1 进行中的跑次（历史可 1 : N）
       ▼
ApprovalRun          一次「进入审批」的实例
  host_type = Quote  （单宿主可收窄为 quote_id；跨实体用多态，SN-34）
  host_id
  status = running | approved | rejected
  initiator_id, started_at
  current_step_seq
       │
       │  1 : N（线性 steps）
       ▼
ApprovalStepRun      链上的一步实例
  run_id
  step_def_id        （对应定义里 steps[].id，如 manager / gm）
  seq
  status = pending | completed | skipped | rejected
  quorum_mode        （启动时从定义快照，防事后改模型篡改进行中的单）
       │
       │  1 : N（本步候选人 / 会签票）
       ▼
ApprovalTask         单人待办与表决（对齐 SN-34 sysapproval_approver）
  step_run_id
  assignee_user_id
  decision = pending | approved | rejected
  decided_at, comment
```

- **关联键**：运行时行通过 `host_type + host_id`（或强类型 `quote_id`）指向主数据主键；主数据**不**反向存 `approval_run_id` 列亦可，用查询「该 host 上 status=running 的 Run」解析。
- **多态**：同一套 Approval\* 表挂 Quote / SalesOrder / 任意单据时用 polymorphic reference（SN-34）；仅单一宿主时可降级为普通 FK。
- **生命周期耦合**：`submit` 且 `when` 为真 → 创建 `ApprovalRun` + 首个未 skip 的 `StepRun` + 解析出的 `ApprovalTask` 行，同时宿主 `state → pending_approval`；整链通过 → 触发 `on_approve`；任一步按策略驳回 → `on_reject` 并关闭 Run。

### 多级链如何落库

定义：

```yaml
steps:
  - { id: manager, when: "grand_total > 50000", approver: { kind: role, role: sales_manager } }
  - { id: gm, when: "grand_total > 200000", approver: { kind: role, role: general_manager } }
```

运行时（假设金额 8 万，两步都准入）：

| ApprovalStepRun | seq | step_def_id | status |
|---|---|---|---|
| … | 0 | manager | completed |
| … | 1 | gm | pending |

- 同时最多一步 `pending`（线性）。
- 某步 `when` 为假 → 该步 `skipped`，不建 Task，直接进入下一步。
- **不要**为经理批、总批各加一个宿主状态（`pending_manager` / `pending_gm`），除非建模者显式选用「多 pending 态映射」（细枝 unspecified）；默认宿主一直 `pending_approval`，细节在 `current_step_seq`。

### 会签 / 或签如何落库

定义在**步**上：`quorum.mode = all | any | count`。

运行时：一步对应多行 `ApprovalTask`（启动时按路由解析候选人并**快照** assignee 列表）：

| assignee | decision | 说明 |
|---|---|---|
| U1 | approved | |
| U2 | pending | |
| U3 | approved | |

- **或签 `any`**：任一 `approved` → `StepRun` completed，其余 Task 可标 cancelled。
- **会签 `all`**：全部 `approved` → completed；一人 `rejected` 且 `reject_policy: any_reject` → 整步/整 Run 失败。
- **`count`**：`approved` 数 ≥ N → completed。

会签数据**不是**主数据上的多值字段，也不是多条 Quote 行；是 StepRun 下的 Task 集合。

### Expand 注入义务（候选）

Expand 应声明附属实体（名称可 Target 化）及其与宿主的关系强度（对 Run 而言宿主是弱引用 / lookup，删宿主时 Run 取 `cascade` 或 `restrict` 由建模者选，默认倾向 cascade 历史或归档）：

- `ApprovalRun`、`ApprovalStepRun`、`ApprovalTask`（或等价三表）
- 动作：`approve` / `reject` 作用在 Task（或当前步），聚合后再驱动 lifecycle 动作
- 查询意图：我的待办（`assignee = current_user ∧ decision = pending`）、某主数据的审批时间线

表物理名、是否合并 Step+Task，属 Target；BIR/Capability 只固定**三层实例 + 指向宿主**的形状。

## 模式总结

### POEA 六元组

| 要素 | `approval` 候选定义 |
|---|---|
| Name | `approval` |
| Intent | 在 lifecycle 之上声明条件人审、角色路由与提交冻结 |
| Params | **必选** when / approver_role / freeze_on_submit；可选 SoD 与 on_approve/on_reject |
| Requires | 宿主已有 lifecycle；谓词与动作可解析 |
| Expansion | 投影准入、路由挂点、approve/reject 动作面、待批冻结 |
| Invariants | 不自造状态；冻结与 field_rules 合取；路由结果须再过 rbac（见扩展候选） |

### 与 `crud`

`approval` 不生成 CRUD。`freeze_on_submit: true` 时在待批态收窄 `update`，不删除 `list/create/get`。

## 扩展候选（语料方案）

以下**不是**本版必选 Expand 语义，但据语料给出可声明形状，供 Level 3 / RFC 收敛。Registry 对应 `proposed_params` / `proposed_interactions`。

### 1. 多级链（Approval Chain）

**证据：** WD-20 Approval Chain；SF-30 多步；OD-24 / DL-25 金额二级。

**候选：** 线性 `steps[]`（禁止任意图/循环；溢出走 Escape 或未来 bpf 候选）。

```yaml
approval:
  when: "grand_total > 0"
  freeze_on_submit: true
  steps:
    - id: manager
      when: "grand_total > 50000"
      approver: { kind: role, role: sales_manager }
    - id: gm
      when: "grand_total > 200000"
      approver: { kind: role, role: general_manager }
```

- 无 `steps` ≡ Level 2 扁平单级（`approver_role`）。
- 步级 `when` 对齐 WD-21 Entry；总 `when` 管是否进入整条链。
- 链进行中默认停在同一待批态；多 pending 态映射仍为细枝 unspecified。
- **落库：** 见上文「运行时数据」——每步 → `ApprovalStepRun`，顺序推进；不把步进度写成宿主宽表列。

### 2. 会签 / 或签

**证据：** POEA intent；同级多人审批惯例；与 Chain 序贯正交。

**候选：** 步内 `quorum`（链=步序，会签=步内聚合）。

```yaml
steps:
  - id: finance_panel
    approver: { kind: role, role: finance }
    quorum:
      mode: all    # all=会签；any=或签；count=达 n 人
      count: null
```

| mode | 语义 |
|---|---|
| `any` | 或签：一人通过即本步完成 |
| `all` | 会签：候选人集全部通过 |
| `count` | 至少 `count` 人通过 |

驳回策略候选：`reject_policy: any_reject | all_reject`（倾向默认 `any_reject`）。不把会签升格为独立 Pattern。

**落库：** 一步多行 `ApprovalTask`；`quorum` 只解释如何把 Task 集合聚合成 Step 完成，见上文「会签 / 或签如何落库」。

### 3. 组织相对角色

**证据：** WD-22；较弱形态 OD-24 / EN-23；依赖 [`tree`](tree.md)（WD-06）。

**候选：** `approver` 判别联合：

```yaml
approver:
  kind: org_relative
  role: sales_manager
  via: sales_org
  walk: ancestors          # self | ancestors | subtree
  tree_entity: SalesOrg
```

| kind | 语义 | 证据 |
|---|---|---|
| `role` | 全局角色（Level 2 `approver_role`） | EN-23 |
| `user_field` | 记录字段指向的用户 | 常见 |
| `org_relative` | 沿组织树解析「该组织上的 role」 | WD-22 |

`org_relative` Requires 组织实体已声明 `tree`。解析结果仅为**候选人集**。Expression 内建函数候选：`org_role(record.sales_org, "sales_manager")`。

### 4. 路由 ≠ 授权，与 rbac 合取

**证据：** WD-23；EN-30；POEA §4 交互显式化。

**候选：两轴正交 + 合取**

1. **路由轴（approval）**：算出 `candidates`。
2. **授权轴（rbac）**：`check(actor, approve|reject|submit|…, record)`；流程动作由 Expand **注入** rbac 动作词汇。
3. **不变量：** `may_approve ⇔ actor ∈ candidates ∧ rbac.allows(approve) ∧ SoD(exclude_initiator)`。
4. 路由命中不得跳过 rbac；仅有 approve 权限也不得绕过路由（本版不提供 `any_with_capability` 缺省逃生）。
5. 记录级读/写仍走 ownership/org-scope/sharing（RFC-0001）；流程动作是另一动作维。

**自动留痕（附带，WD-25）：** Expand 可提议自动挂 [`audit-log`](audit-log.md) 事件（谁在何步 approve/reject）；不强制用户重复声明。宿主若已显式挂 `audit-log`，与本提议**合并事件意图**，不生成两套互斥管道。审批运行时表（步进度）≠ 实体 audit 轨迹；详见 [audit-log 协作专节](audit-log.md#与-approval-的协作)。

## 尚未确定的语义（细枝）

- 链进行中多 `pending_*` 状态映射；
- 会签超时、代理/委托、升级（可观察 `sla-escalation`）；
- `when` 为假时缺省旁路边的自动合成；
- WD-20 全量 BPF 步骤类型（To-Do / Integration…）——观察候选，不与 approval 同级入库。

## Schema 前资料（核对）

跨切未决见 [`schema-prep-open-questions.md`](schema-prep-open-questions.md)。

| 检查项 | 本版 |
|--------|------|
| BIR 包络 | when / 角色路由 / freeze 等**规则形状**；候选人解析与票面 ∈ 运行时（RFC-0004：引擎属 Target） |
| 核心 params | Level 2：`when`、`approver_role`、`freeze_on_submit` 等（见参数决议） |
| proposed / unspecified | 多级链、会签或签、组织相对角色 → `proposed_params` |
| Requires | 宿主已有 [`lifecycle`](lifecycle.md) → `PAT-003` |
| Expansion | 注入 submit/approve/reject、冻结编辑面、审批记录意图（声明式） |
| Invariants | 非审批人不可变迁；冻结合取 lifecycle |
| Composition | ⊂ lifecycle 之上；路由 ≠ rbac（合取）；副作用走 `actions:` 非本 params |
| render_touches | `actions: [approve, reject, submit]`；`predicates`；`freeze_behaviors`；`routing` |

**写 schema 候选枚举：** 核心动作 `{submit, approve, reject}`；扩展会签模式枚举待 L3。`when` type = `expression`。

## 追溯

| 内容 | 当前来源 |
|---|---|
| Pattern inventory | [`spec/03-patterns.md`](../../spec/03-patterns.md) |
| POEA 审批定义 | [`theory/POEA.md`](../../theory/POEA.md) §2–§3.2 |
| 金额阈值 / 多级 | OD-24、DL-25、EN-23、SF-30 |
| BPF 参数蓝本 | [`corpus/systems/workday.md`](../../corpus/systems/workday.md) WD-20~25 |
| 核心参数蓝本 | [`examples/quote-to-cash/business.model.yaml`](../../examples/quote-to-cash/business.model.yaml) |
| 冻结交互 conformance | [`conformance/level-3/quote-to-cash/manifest.yaml`](../../conformance/level-3/quote-to-cash/manifest.yaml) |
| lifecycle 划界 | [`docs/patterns/lifecycle.md`](lifecycle.md) |
| Workflow–BIR 边界 | [`RFC-0004`](../rfcs/RFC-0004-workflow-bir-boundary.md) |

实现进度（是否接入、已执行子集、已知缺口）统一维护在 Pattern 库索引 [`docs/patterns/README.md`](README.md)，可执行集由 `internal/pattern/status_index_test.go` 机器断言。
