# Lifecycle Pattern Spec

> **Doc-status:** living-spec
> **As-of:** 2026-08-19
> **Authority:** yes（`lifecycle` Pattern 语义契约；实现进度见 [README.md](README.md)）

> Status: `specified-core`；Level 2 冻结 `field/states/initial/transitions`，`field_rules` 仍为后续提案
> Registry entry: [`patterns/registry/lifecycle.yaml`](../../patterns/registry/lifecycle.yaml)  
> Scope: Business Pattern / behavioral / proposed Level 2

## BIR 包络 vs 运行时（§1.5）

| 进 BIR | 运行时 |
|--------|--------|
| `field` / `states` / `initial` / `transitions` / `field_rules` / `terminal` | 记录当前状态值、谁触发了哪次变迁 |

状态词汇由建模者声明，规范不强制「三态公约数」。

## 应用场景

`lifecycle` 表达实体上的**单字段状态机**：封闭状态集、显式变迁、可选的按状态字段约束。典型对象是报价/订单/发票单据状态（OD-20、DL-20、EN-20），以及 CRM 中带推进动作的阶段流。

它适合以下场景：

- 记录随时间在有限状态间迁移，且非法迁移必须被拒绝；
- 变迁由命名动作触发（`submit`、`approve`、`cancel`…），动作进入可授权词汇；
- 某些状态下字段只读或必填性变化（G7；EN-21、OD-21、SN-10）；
- 与审批、编号器等 Pattern 组合时，需要稳定的状态与动作挂点。

它不适合：

- 谁批准、金额路由、会签或签——那是 `approval`；
- 自由编排且允许循环的工作流——危险区，走 Escape / Declared Service（POEA §3.2）；
- 粗粒度终态与细粒度 stage 双轨并存（PD-21）、或多 pipeline 并行实例（PD-22）——本版单字段单机，记入尚未确定；
- 变迁时自动写静态可求值字段赋值（如"确认时落 confirmation_date"）——那是 `actions:`（ActionRule，RFC-0004 方案 A），不在 lifecycle 参数面内。

语料中的「三态最小公约数」（draft → submitted/validated → cancelled，EN-20 / DL-20）是常见形态，**不是**规范强制的状态词汇；具体状态集由建模者声明。

## 业务需求

一个可移植的生命周期模式至少需要确定：

- 哪个 Entity 承载状态机；
- 哪个 enum 字段保存当前状态；
- 建模者选择：完整 `states`、`initial`、`transitions`（含触发 `action`）；
- 可选：各状态下的 `editable` / `required` 等字段规则；
- 非法变迁如何拒绝；变迁动作如何进入 Capability / rbac 词汇；
- 与 `crud`、`approval`、`sequence` 的交互边界（本 Pattern 不伪造审批人或编号时机语义）。

## 解决方案

Pattern 声明挂在业务 Entity 上。Quote-to-Cash 的 `Quote` / `SalesOrder` 是参数蓝本；本草案要求补齐必填的 `initial`：

```yaml
- name: Quote
  fields:
    - name: state
      type: enum
      values: [draft, pending_approval, sent, won, lost]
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
          - { from: sent, to: won, action: mark_won }
          - { from: sent, to: lost, action: mark_lost }
        field_rules:
          pending_approval: { editable: [] }
          sent: { editable: [] }
          won: { editable: [] }
          lost: { editable: [] }
```

状态集、变迁图与 per-state 字段规则由**建模者在实例上显式选择**；规范只提供封闭形状与可机械检查的不变量，不规定「正确」的业务状态名。

Expand 产生流程级 Capability IR 候选：

- 确保 `field` 存在且为 enum，`values` ⊇ `states`；
- 投影状态机：`initial` + `transitions`；拒绝不在边上的迁移；
- 将 `transitions[].action` 注入动作词汇（不替代 `crud` 的 list/create/get/update/delete）；
- 按 `field_rules` 投影 per-state 校验与表单意图；
- **双投影不变量（SN-10）**：同一 `field_rules` 必须同时落入服务端 validation 与客户端/表单意图（具体控件属 Presentation Spec）。机械判据：`validation_kinds` 与 `form_intents` 键集相等（同 key 出现在两侧即满足）；具体控件渲染属 Presentation Spec，不进本 Pattern。

- **自动留痕提议（与 approval 对等）**：Expand 可提议自动挂 [`audit-log`](audit-log.md) 事件（谁在何时触发哪个 action）；不强制用户重复声明。宿主若已显式挂 `audit-log`，与本提议**合并事件意图**，不生成两套互斥管道。

**展开时序**：流程族内 lifecycle 先于 approval。lifecycle Expand 注入变迁动作词汇 → approval Expand 消费该词汇 → rbac 展开消费全部动作词汇 → Validate 期检查合取不变量。两遍展开（lifecycle+approval 注入词表 → rbac 展开消费）保证动作词汇在消费侧可用。

不生成审批人、条件路由或编号分配；那些分别属于 `approval` 与 `sequence`。

## 参数决议

| 参数 | 类型 | 必填 | 默认值 | 语义 |
|---|---|---|---|---|
| `field` | Field name | **是** | — | 承载当前状态的 enum 字段 |
| `states` | string[]（非空） | **是** | — | 封闭状态集；建模者定义词汇 |
| `initial` | string | **是** | — | 初始状态；必须 ∈ `states` |
| `transitions` | `{from, to, action}[]` | **是** | — | 有向边；`from`/`to` ∈ `states`；`action` 为变迁动作名 |
| `field_rules` | map: state → `{ editable?, required? }` | 否 | `{}` | per-state 字段约束（G7）；键必须 ∈ `states` |
| `terminal` | string[] | 否 | `[]` | 终态状态集；每个状态 MUST ∈ `states`；终态无出边 |

`field`、`states`、`initial`、`transitions` 任一省略时必须报 `PAT-002`，不得由编译器静默填默认业务状态机。

`transitions` 允许为空数组仅当建模者显式写出 `transitions: []`（极端：仅标记初始态、无迁移）；省略键与空数组不等价——省略报错。

`field_rules` 中未出现的状态表示该状态无额外字段约束（仍受全局 Field 定义约束）。`editable: []` 表示该状态下无业务字段可写（状态字段本身仅能经合法 `action` 变迁，不能经普通 `update` 直接改写——见不变量）。

终态不变量：

- 终态状态（`terminal` 中列出的状态）不得出现在任何 transition 的 `from` 字段（PAT-002）；
- 终态上 `crud.update` / `crud.delete` 默认 denied（可被显式放宽）。

证据：Odoo `done` 订单整单锁死（OD-23）；SAP status profile 终态禁止后续业务事务。

## 模式总结

### POEA 六元组

| 要素 | `lifecycle` 候选定义 |
|---|---|
| Name | `lifecycle` |
| Intent | 在宿主实体上建立单字段、显式变迁的状态机，并可选投影 per-state 字段约束 |
| Params | **必选** field / states / initial / transitions；可选 field_rules / terminal |
| Requires | 宿主 Entity；field 为 enum 且覆盖 states；策略参数已显式给出 |
| Expansion | 投影状态机与变迁动作，注入非法变迁拒绝与 per-state 双投影规则 |
| Invariants | initial∈states；边端点合法；action 在每条边内非空，同名 action 可出现在多条边仅当 from 相同且守卫互补（守卫 RFC 落地后生效；未落地前按 PAT-CONFLICT）；状态字段不可经裸 update 改写；field_rules 键合法；终态无出边（`terminal` ⊆ states 且终态 ∉ any transition.from）；终态 crud.update/delete 默认 denied |

### 与 `crud` 的组合

`lifecycle` 本身不生成 CRUD 动作。推荐结构族先于流程族展开：

```yaml
patterns:
  - name: crud
  - name: lifecycle
    params:
      field: state
      states: [draft, pending_approval, confirmed, cancelled]
      initial: draft
      transitions:
        - { from: draft, to: pending_approval, action: submit }
        - { from: pending_approval, to: confirmed, action: approve }
        - { from: pending_approval, to: draft, action: reject }
        - { from: confirmed, to: cancelled, action: cancel }
      field_rules:
        pending_approval: { editable: [] }
        confirmed: { editable: [] }
        cancelled: { editable: [] }
```

某些状态下收窄 `update`/`delete`（例如 `field_rules` 全只读，或与 `approval` 交互冻结编辑）属于组合/交互规则；本 Pattern 通过 `field_rules` 表达字段可写性。与 `approval` 的冻结合取见 [`approval.md`](approval.md)「与 lifecycle 的结合」。

lifecycle 变迁动作注入 rbac 词表后，若该动作未授予任何角色（包括 admin overlay），编译期应 **warn**（非 error）——因 admin overlay 可能在运行时补授权。这是 compile 期可判的静态检查。

### 与 `approval` 的划界

| | `lifecycle` | `approval` |
|---|---|---|
| 管什么 | 状态集、变迁、动作名、per-state 字段规则 | 准入条件、审批人/角色、会签或签、提交后冻结 |
| 不管什么 | 谁可以点 approve | 状态机拓扑本身 |

Quote-to-Cash 中 `pending_approval` + `freeze_on_submit` 是二者组合的样本。完整绑定规则、扩展候选（多级链 / 会签或签 / 组织相对角色 / 路由≠rbac）见 [`docs/patterns/approval.md`](approval.md)。

### 与 `sequence`

本 Pattern **不**分配号码。取号时机由 [`sequence`](sequence.md) 的 `allocate_on` 声明（方案 C）：默认 `create`；可选 `{ action: X }` 绑本机某条 `transitions[].action`（DL-21）。完整参数与不变量见 [`docs/patterns/sequence.md`](sequence.md)。

### 与 `document-flow`

lifecycle 的 `cancel` 动作与 document-flow 的版本链组合：cancel 终态后通过 amend 派生新版本草稿（EN-21 单据标配）。本 Pattern 不定义 amend 语义，由 [`document-flow`](document-flow.md) 负责版本溯源；lifecycle 仅提供 cancel 挂点。

## 尚未确定的语义

- 守卫谓词挂在 transition 上（EN-23 条件表达式）——属 Expression 挂点，参数形状待 RFC；守卫 MUST 为纯 Expression（无跨记录查询、无副作用），复用全局 Expression 语言，禁止新增流程专用谓词方言；
- 双轨状态（PD-21）与多 pipeline（PD-22）——SAP 系统状态/用户状态双层（status profile × 业务事务矩阵）与 PD-21 同构，证据已升级，维持"不做"但备注 SAP 证据；
- 状态携带业务属性（PD-20 probability）——状态仍是 enum 值，属性另字段或另模型。

`lifecycle × approval` 的核心冻结合取已写入 [`approval.md`](approval.md)；多级链等扩展见该文「扩展候选」。

`lifecycle × sequence` 的取号挂点已由 [`sequence.md`](sequence.md) 的 `allocate_on` 决议（默认 create；可选 lifecycle action）。

`field` / `states` / `initial` / `transitions` / `field_rules` / `terminal`——均已收进参数空间，由建模者选型，不再作为「该不该有状态机」的规范层未决项。

## Schema 前资料（核对）

跨切未决见 [`schema-prep-open-questions.md`](schema-prep-open-questions.md)。

| 检查项 | 本版 |
|--------|------|
| BIR 包络 | `field` / `states` / `initial` / `transitions` / `field_rules` / `terminal`；当前状态值 ∈ 运行时 |
| 核心 params | 上表均为核心；`initial` 本版必填；`terminal` 可选 |
| proposed / unspecified | transition 守卫 expression（纯 Expression，禁止方言）；双轨/多 pipeline（SAP 证据已备注） |
| Requires | 宿主 Entity；状态字段可解析为 enum |
| Expansion | 注入状态机、变迁动作词汇、per-state 字段约束意图、终态锁死 |
| Invariants | 合法变迁封闭；非法迁移拒绝；action 边内非空，同名 action 多条边需 from 相同且守卫互补（RFC 前 PAT-CONFLICT）；终态无出边；终态 crud.update/delete 默认 denied |
| Composition | 与 approval / sequence / document-flow 正交挂接；不实现审批人或取号 |
| render_touches | `actions: from_transitions`；`state_machines`；`validation_kinds`；`form_intents`；`terminal_states` |

**写 schema 候选枚举：** transition `action` 为 `action_name`（进入宿主动作表）；`field_rules` 键 ⊆ `states`。守卫 expression 类型跟全局 Expression RFC。

## 追溯与实现状态

| 内容 | 当前来源 |
|---|---|
| Pattern inventory | [`spec/03-patterns.md`](../../spec/03-patterns.md) |
| POEA 流程族定义 | [`theory/POEA.md`](../../theory/POEA.md) §3.2 |
| 单据状态机 | [`corpus/systems/odoo.md`](../../corpus/systems/odoo.md) OD-20；[`corpus/systems/dolibarr.md`](../../corpus/systems/dolibarr.md) DL-20 |
| 三态最小公约数 / 提交后只读 | [`corpus/systems/erpnext.md`](../../corpus/systems/erpnext.md) EN-20、EN-21 |
| per-state 字段约束 | inventory G7；OD-21、SN-10 |
| 参数蓝本 | [`examples/quote-to-cash/business.model.yaml`](../../examples/quote-to-cash/business.model.yaml) Quote / SalesOrder |
| Conformance 挂点 | [`conformance/level-2/quote-to-cash/manifest.yaml`](../../conformance/level-2/quote-to-cash/manifest.yaml) `pattern.lifecycle` |
| 早期组合示例 | [`docs/extension-mechanism.md`](../extension-mechanism.md) §9.2 |
| 与 approval 绑定 | [`docs/patterns/approval.md`](approval.md) |
| 与 sequence 取号时机 | [`docs/patterns/sequence.md`](sequence.md) |

[`examples/quote-to-cash/business.model.yaml`](../../examples/quote-to-cash/business.model.yaml) 中 lifecycle 实例常缺 `initial`；按本草案须显式补齐（与 `tree` 要求写齐策略参数同理）。实现进度（是否接入、已执行子集、已知缺口）统一维护在 Pattern 库索引 [`docs/patterns/README.md`](README.md)，可执行集由 `internal/pattern/status_index_test.go` 机器断言。
