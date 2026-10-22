# Audit-log Pattern Spec

> **Doc-status:** living-spec
> **As-of:** 2026-08-20
> **Authority:** yes（`audit-log` Pattern 语义契约；实现进度见 [README.md](README.md)）

> Status: `proposal-draft`；当前规范状态仍为 `Unspecified`  
> Registry entry: [`patterns/registry/audit-log.yaml`](../../patterns/registry/audit-log.yaml)  
> Scope: Business Pattern / collaboration / proposed Level 2

## 应用场景

`audit-log` 表达「宿主实体的操作 / 字段变更写入**审计轨迹**（transaction 轴）」。典型说法是「谁在何时改了报价金额」「审批步谁签了」（SN-41、WD-25、DL-24、SX-31；Quote-to-Cash 无参挂载）。

它适合以下场景：

- 需要可追溯的变更史（谁、何时、旧值→新值）；
- 审批 / 状态变迁需要合规留痕（可与 [`approval`](approval.md) 合挂）；
- 「需要留痕」进 BIR；审计行本身是运行时数据（[BM-SPEC §1.5](../../theory/BM-SPEC.md)）。

它不适合：

- 业务余额 / 分桶真相源——那是 [`ledger`](ledger.md)；
- 单据转换时冻结业务字段副本——那是 `snapshot`；
- 按业务生效日分段与重放——那是 **G14** 时态模型（见下文专节）；
- 评论 / 跟进活动流——那是 `activity` 候选，勿与审计混名；
- 授予业务读/写权限——本 Pattern **不授权**。

**易混句：** audit-log = **系统何时录入、谁改了什么**；不是账本，不是 effective dating。

## BIR 包络 vs 运行时（§1.5）

| 进 BIR（不变） | 运行时 |
|----------------|--------|
| 宿主启用留痕；可选 `events` / `field_level` / `fields` / `retention` 包络 / actor 类别词汇 | 审计行：谁、何时、字段差、动作名 |
| 与 approval / assignment 合并事件的确定性意图 | 具体审批步票面（仍属审批运行时表） |

## 业务需求

一个可移植的审计模式至少需要确定：

- 哪个 Entity 启用 audit-log；
- 捕获哪些事件（创建/更新/删除/状态变更/流程动作；`view` / `restore` 预留）；
- 是否记录字段级前后值，以及**按字段勾选**（审计是稀缺资源，SF 每对象限 20 个 tracked fields）；
- **保留期**包络（合规刚需：HIPAA 6 年 vs 平台默认更短，影响 Target 存储选型）；
- 执行主体归因词汇（user / integration / system / batch）；
- 与 approval / lifecycle / assignment / sequence 如何合并事件意图；
- 敏感字段差分（与 field-security 组合：old/new 值脱敏）；
- 与 G14 时态、ledger、snapshot 如何划界。

## 解决方案

Pattern 声明挂在业务 Entity 上。Quote-to-Cash 蓝本（**无参合法**）：

```yaml
- name: Quote
  patterns:
    - lifecycle: { … }
    - approval:
        when: "grand_total > 50000"
        approver_role: sales_manager
        freeze_on_submit: true
    - audit-log   # 无参 = 默认事件集 + 字段级
```

Expand 产生协作级 Capability IR 候选：

- 注入「宿主具备 audit trail」意图（存储形态由 Target 定）；
- 挂钩 `events`（默认 create/update/delete/state_change）；`fields` 非空时按字段过滤（空/省略 = 全量）；
- 若同挂 [`approval`](approval.md) 且 `merge_approval_events ≠ false`：**MUST** 合并 submit/approve/reject（及步进）事件意图（确定性规则，WD-25）；
- 若同挂 [`assignment`](assignment.md)：**MUST** 合并 assign/reassign/claim 动作事件；
- 投影 `retention` 包络与 actor 类别词汇（若有）；
- **不**注入记录级 grant；**不**实现 effective dating。

## 参数决议

| 参数 | 类型 | 必填 | 默认值 | 语义 |
|---|---|---|---|---|
| （无） | — | — | — | 启用默认留痕；Quote-to-Cash（[Q2C](../abbreviations.md#q2c)）形状 |
| `events` | enum[] | 否 | `[create, update, delete, state_change]` | 捕获哪些事件（proposal）；封闭集另预留 `view` / `restore`（见下） |
| `fields` | Field name[] | 否 | `[]`（=全量） | 字段级选择：仅审计所列字段的变更；空/省略 = 全量（SF Field History 每对象限 20 tracked fields 一类上限属 Target overlay，见 Unspecified） |
| `field_level` | boolean | 否 | `true` | 是否记录字段前后值（SN-41） |
| `retention` | object | 否 | — | **proposal**：保留期包络（如 `{ period: 6y, archive: external }`）；product 姿态下可 overlay；影响 Target 存储选型（HIPAA 6 年 vs SF 默认 18 个月） |
| `merge_approval_events` | boolean | 否 | `true` | 同挂 approval 时是否合并 submit/approve/reject 事件（默认 MUST 合并；显式 `false` 关闭） |
| `include_actions` | action[] | 否 | — | 额外业务动作 |

非法 `events` 值 → `PAT-002`。`state_change ∈ events` 但宿主无 [`lifecycle`](lifecycle.md) → `PAT-003`（静态可查）。

### `events` 预留值（proposal）

| 值 | 语义 | 备注 |
|----|------|------|
| `view` | 读/访问审计（HIPAA access log 类合规） | 多数 Target 可不实现；声明即契约，conformance 按声明断言 |
| `restore` | 恢复审计（与软删配对） | 删除语义三分见下 |

**删除语义三分：** `delete` 事件词默认指逻辑删除意图；软删 / 硬删（purge）/ 恢复（restore）的审计区分（SN 专设 `sys_audit_delete` 表同构）——事件词汇本版只钉 `delete` + 预留 `restore`，软删存储形态属 Target / 软删扩展（主报告 S8）。

### actor 类别封闭词汇

审计行的执行主体 MUST 归入封闭类别词汇：`user`（交互用户）| `integration`（集成用户/API）| `system`（定时任务/内部流程）| `batch`（批量导入/批更新）。词汇进 BIR（本 Pattern 声明），具体 actor 身份 ∈ 运行时。证据：SF field history 批量更新显示专门 actor；SN 集成用户审计惯例。

## 与时态模型（G14）的划界

Workday（WD-03）把时间拆成两根轴；本 Pattern **只覆盖其中一根**。

| 轴 | 问的是 | 例子 |
|----|--------|------|
| **Transaction（事务/录入）** | 系统里何时、由谁改过 | 「张三 2 月 10 日把月薪从 1 万改成 1.2 万」 |
| **Effective（业务生效）** | 业务上从哪天起算这个值 | 「这笔调薪从 3 月 1 日生效」 |

- **`audit-log` = transaction 轴**：谁、在系统的哪个时刻、对哪些字段/动作做了什么（旧值→新值）。
- **effective 轴不在本 Pattern**：字段按生效日分段、按业务日查「当时有效编制」、Correction / Rescind / 前瞻段（WD-02/04）→ 开放问题 [G14](../../spec/appendix-b-open-decisions.md)，不是协作族 audit-log。
- **语料对照：**「以 2024-01-01 视角看当时认为 3 月 1 日会生效的数据」——仅有 audit-log **答不了**；需要 effective 分段 +（可选）双时态存储。
- **人事例子：** 2 月 10 日录入「3 月 1 日起薪」→ audit 能记这次录入；「站在 2 月 15 日看 3 月 1 日生效薪是多少」→ G14。

证据：[`corpus/systems/workday.md`](../../corpus/systems/workday.md) WD-03；appendix-b G14。

## 与 approval 的协作

### 职责正交

| Pattern | 管什么 | 不管什么 |
|---------|--------|----------|
| [`approval`](approval.md) | 要不要批、批给谁（路由）、与 lifecycle 冻结 | 不独自定义完整「永久审计真相」形态 |
| `audit-log` | transaction 留痕 | 不管路由、不管 effective dating |

审批**运行时表**（步进度、会签票面）≠ **audit 轨迹**；可并存，语义勿混成一张表。

### 推荐挂法（Quote-to-Cash / Q2C）

宿主同时声明即可（见上文解决方案示例）。

### Expand 交互（WD-25）

- 有 `approval` 时，Expand **MUST** 把 `submit` / `approve` / `reject`（及步进）并入 audit 事件集——确定性规则，同一 BIR 两次编译产出同一事件集（消除旧版「可提议」MAY 措辞）。
- 显式 `merge_approval_events: false` 可关闭（建模者明确不要审批留痕时）。
- 已显式挂 `audit-log`：与 approval **合并事件意图**，不生成两套互斥管道。

### 建议记什么

| 事件源 | 记什么 |
|--------|--------|
| lifecycle / crud | 字段新旧值、状态变迁（若 `field_level`） |
| approval | 谁在何步 approve/reject；可选链 / step id |
| 合取 | 如「待批拒回 draft」既是状态审计，也可带流程动作上下文 |

### 与授权轴

能否批准 = 路由候选 ∩ rbac（见 approval 两轴合取）。audit-log **不授权**，只记录已发生动作。

## 实现方案对照

| 方案 | 证据 | 启示 |
|---|---|---|
| SN sys_audit | SN-41 | 字段级开箱 |
| WD BP 留痕 | WD-25 | 与 approval 自动注入 |
| DL actioncomm | DL-24 | 单据事件写日志 |
| SX 操作日志 | SX-31 | 定论级 |
| WD 双时态 | WD-03 | 勿把 effective dating 塞进 audit-log |

## 模式总结

### POEA 六元组

| 要素 | `audit-log` 候选定义 |
|---|---|
| Name | `audit-log` |
| Intent | 为宿主启用 transaction 轴审计轨迹 |
| Params | 全部可选；无参 = 默认事件集 + 字段级；可选 `fields`（字段过滤）/ `retention`（保留期包络）/ `merge_approval_events` |
| Requires | 宿主 Entity；`state_change ∈ events ⇒` 宿主有 lifecycle（PAT-003） |
| Expansion | 注入 trail 意图；与 approval/assignment 按确定性规则合并动作事件；投影 retention 与 actor 词汇 |
| Invariants | 不授权；不实现 G14 effective 轴；不把审计行写进 BIR；审计行 ≠ 审批运行时表；append-only 为 Target MUST 义务（不可篡改性是存储语义，Pattern 只投影义务键） |

### 与其它 Pattern

- **approval：** 见上文协作专节（MUST 合并事件，`merge_approval_events` 可关）。
- **lifecycle：** `state_change` 事件源；`state_change ∈ events` 要求宿主有 lifecycle。
- **[assignment](assignment.md)：** 同挂时 MUST 合并 assign/reassign/claim 动作事件（两侧文档对称）。
- **[sequence](sequence.md)：** 「何时取号」可经 `include_actions` 并入 trail；sequence 侧同向提及。
- **[field-security](field-security.md)：** 敏感字段的 old/new 差分 MUST 与 FLS 协同——受 mask/加密约束的字段，审计行记**脱敏值或「已变更」标记**而非明文（SF 加密字段不可被 Field History 跟踪同构）；具体脱敏策略属 Target 契约。
- **snapshot：** 业务字段冻结副本 ≠ 审计谁改了。
- **ledger：** 余额/分桶真相 ≠ 审计轨迹；见 [`ledger`](ledger.md)。
- **G14：** 见时态划界专节。

## 非示例

### 1. 把审计当账本

用 audit-log 行当库存 / 应收余额源 → 应使用 [`ledger`](ledger.md)。

### 2. 用审计回答生效日视角

```text
# 错误：指望 audit-log 回答
「以 2024-01-01 视角看当时认为 3 月 1 日会生效的编制」
```

**正确方向：** G14 时态模型（effective 轴）。

### 3. 把审计行写进 BIR

具体用户 / 时间戳不是产品模型参数 → 运行时写入。

### 4. 协作侧

- 为审批另造第二个「审批专用日志 Pattern」名；
- 只用审批运行时表当唯一合规审计、却不挂实体 `audit-log`（通常仍要字段/状态变更史）；
- 指望 approval×audit-log 回答业务生效日视角（→ G14）。

## 尚未确定的语义

- 审计存储物理形态（旁路表 vs 事件流）的 Target 契约细节；
- 失败尝试是否必记；
- 审计行本身的读权限（常另走 rbac / 敏感域）；
- `events` 枚举的正式封闭集（`view` / `restore` 已预留 proposal）；
- `fields` 的字段数上限（SF 每对象 20 个 tracked fields 一类）——属 floor/ceiling 或 Target overlay，本版不定；
- 子实体作用域（master-detail 子实体变更是否随宿主审计；SN-41 每表开箱隐含 per-entity 粒度）——本版按宿主粒度，子实体另挂自己的 audit-log；
- 敏感字段脱敏的具体策略（脱敏记录 vs 只记「已变更」）——与 field-security 的 Target 契约细节；
- 软删 / 硬删 / 恢复的存储形态与 `restore` 事件落地（与软删扩展联动，主报告 S8）。

## Schema 前资料（核对）

跨切未决见 [`schema-prep-open-questions.md`](schema-prep-open-questions.md)。

| 检查项 | 本版 |
|--------|------|
| BIR 包络 | 启用留痕；`events` / `field_level` / `fields` / `retention` / actor 词汇；审计行 ∈ 运行时 |
| 核心 params | 均可选；无参合法 |
| proposed / unspecified | `events` 正式封闭集（view/restore 已预留）；retention 正式 schema；字段上限；失败尝试是否必记 |
| Requires | 宿主 Entity；`state_change ∈ events ⇒` 有 lifecycle |
| Expansion | 投影 audit_trail 意图；与 approval/assignment 确定性合并事件；投影 retention/actor |
| Invariants | 不授权；≠ ledger / snapshot / G14；append-only 为 Target 义务 |
| Composition | 协作族；approval/assignment MUST 合并；field-security 差分脱敏 |
| render_touches | `fields: [audit_trail]`；`freeze_behaviors: [audit_append_only]`（Target MUST：不可篡改/仅追加，防篡改差异对上层可见可测） |

**写 schema 候选枚举：** `events ⊆ {create, update, delete, state_change, view, restore}`（后两者 proposal）；`field_level: boolean`；`actor_kind ∈ {user, integration, system, batch}`。

## 追溯与实现状态

| 内容 | 当前来源 |
|---|---|
| Pattern inventory | [`spec/03-patterns.md`](../../spec/03-patterns.md) |
| 双时态 / G14 | [`corpus/systems/workday.md`](../../corpus/systems/workday.md) WD-03；[appendix-b G14](../../spec/appendix-b-open-decisions.md) |
| 审批留痕 | WD-25；[`approval.md`](approval.md) |
| 字段级审计 | SN-41 |
| 参数蓝本 | [`examples/quote-to-cash/business.model.yaml`](../../examples/quote-to-cash/business.model.yaml)（无参） |

实现进度（是否接入、已执行子集、已知缺口）统一维护在 Pattern 库索引 [`docs/patterns/README.md`](README.md)，可执行集由 `internal/pattern/status_index_test.go` 机器断言。
