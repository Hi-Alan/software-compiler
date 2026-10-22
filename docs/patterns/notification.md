# Notification Pattern Spec

> **Doc-status:** living-spec
> **As-of:** 2026-10-19
> **Authority:** yes（`notification` Pattern 语义契约；实现进度见 [README.md](README.md)）

> Status: `proposal-draft`；当前规范状态仍为 `Unspecified`  
> Registry entry: [`patterns/registry/notification.yaml`](../../patterns/registry/notification.yaml)  
> Scope: Business Pattern / collaboration / proposed Level 2

## 应用场景

`notification` 表达「宿主实例上的**订阅（watch）槽**与**事件→收件人**通知规则」。典型说法是「工单可以被关注，变更通知关注者」「高额订单提交时通知属主和客户经理」（SN-35、EN-25、OD-13、PD-02；飞书「关注记录」、Jira/GitHub watch）。

它适合以下场景：

- 用户主动关注 / 取关单条记录（watch 槽 + 动作）；
- 按事件 + 条件 + 收件人来源声明通知规则（SN-35 / EN-25 同构形态）；
- 创建者 / 属主 / 受派人自动订阅（Jira autowatch、Odoo `_auto_subscribe`、GitHub 会话订阅）；
- 「谁会收到什么」的规则**形状**进 [Business IR](../abbreviations.md#bir)（BIR）；订阅边、投递记录、渠道模板是运行时 / Target（[BM-SPEC §1.5](../../theory/BM-SPEC.md)）。

它不适合：

- 操作留痕与合规审计——那是 [`audit-log`](audit-log.md)（词汇共享、管道分立，见下文）；
- 把人写到槽上干活——那是 [`assignment`](assignment.md)（notification 只读地「抄送」受派人）；
- 授予读 / 写权限——**订阅与被通知都不产生任何可见性**（权限是通知的**前置**，不是结果；飞书 / Salesforce / GitHub 三证）；
- 阈值 / 定时告警（库存上下限、到期提醒）——那是 G4 时间触发邻域（IN-14、SX-13、OD-26），见扩展候选；
- 投递渠道（邮件 / IM bot / 站内信）与消息模板——属 Target / Declared 工件（MD-31 渠道插件、SN message 模板、EN Jinja）。

**易混句：** audit-log = **记录**（谁改了什么，事后可查）；notification = **送达**（谁被通知了什么，事中推送）。事件词汇一套，管道两条。

## BIR 包络 vs 运行时（§1.5）

| 进 BIR（不变） | 运行时 |
|----------------|--------|
| 是否提供 watch 槽；`events` 封闭集 | 订阅边：谁 watch 了哪条实例 |
| `auto_subscribe` 来源形状（creator / owner / assignee） | 自动订阅的落边历史；用户的逐事件类型（subtype）偏好 |
| 通知规则形状：event + `when` 谓词 + `recipients` 来源 | 投递记录、失败重试、已读回执 |
| 收件人来源枚举（含 `stakeholder:{code}` 引用） | 具体收件人解析结果；渠道选择、模板渲染 |
| （无）渠道 / 模板 / mute / digest | 用户级渠道偏好（Jira Preferences、SF 邮件偏好） |

## 业务需求

一个可移植的通知模式至少需要确定：

- 哪个 Entity 声明 notification；
- 是否提供 watch 槽（`watch: false` = 仅规则驱动）；
- 宿主的事件封闭集（与 audit-log **同源**，不另造词表）；
- 自动订阅来源（创建者 / 属主 / 受派人），及其对宿主 Pattern 的依赖；
- 通知规则：事件 + 可选条件谓词 + 收件人来源；
- 收件人来源的封闭集（watchers / creator / owner / assignee / stakeholder 岗位码 / 引用字段）；
- 与 audit-log / assignment / stakeholder / rbac 如何划界与组合。

## 解决方案

### 形态 A：可关注工单（watch 槽）

```yaml
- name: Incident
  patterns:
    - notification:
        watch: true            # 注入 watch / unwatch 动作与订阅槽
        events: [create, update, delete, state_change]
```

### 形态 B：规则驱动（SN-35 / EN-25 形态）

```yaml
- name: SalesOrder
  patterns:
    - lifecycle: { ... }
    - ownership: { field: owner }
    - notification:
        watch: false           # 无订阅槽，仅规则
        rules:
          - event: state_change
            when: "grand_total > 50000"   # 受限谓词，与 approval.when 同方言
            recipients: [owner, field:sales_rep]
```

### 形态 C：自动订阅（Jira autowatch / Odoo `_auto_subscribe`）

```yaml
- name: Incident
  patterns:
    - ownership: { field: owner }
    - assignment: { mode: assignee_field, field: assignee }
    - notification:
        auto_subscribe: [creator, owner, assignee]   # 各来源有 Requires（见下）
```

Expand 产生协作级 Capability IR 候选：

- 校验 `events` ⊆ 封闭集；`state_change` 要求宿主已挂 [`lifecycle`](lifecycle.md)（否则 `PAT-003`）；
- `watch: true` 时投影订阅槽形状 `(entity, subject)`、注入 `watch` / `unwatch` 动作词汇（交 rbac 矩阵）；
- 投影 `auto_subscribe` 来源形状；`owner` / `assignee` 来源要求宿主已挂对应 Pattern（`PAT-003`）；
- 投影通知规则形状（event、谓词、收件人来源）；`stakeholder:{code}` 校验岗位码 ∈ 宿主 stakeholder 字典，`field:{name}` 校验字段为 User/Group reference；
- **不**注入记录级 grant；**不**生成渠道 / 模板；**不**把订阅边或投递记录写进 BIR。

## 参数决议

| 参数 | 类型 | 必填 | 默认值 | 语义 |
|---|---|---|---|---|
| `watch` | boolean | 否 | `true` | 提供订阅槽并注入 watch / unwatch 动作；`false` = 仅规则驱动 |
| `events` | enum[] | 否 | `[create, update, delete, state_change]` | 宿主事件封闭集；**与 audit-log 同一词汇源** |
| `auto_subscribe` | enum[] | 否 | `[]` | 自动订阅来源：`creator` \| `owner` \| `assignee` |
| `rules` | rule[] | 否 | — | 通知规则；每项含 `event`（必填）、`when`（可选受限谓词）、`recipients`（必填非空） |

### `auto_subscribe[]`

| 值 | 语义 | Requires |
|----|------|----------|
| **`creator`** | 创建者自动订阅 | 无（创建者恒可解析） |
| **`owner`** | 属主自动订阅 | 宿主已挂 [`ownership`](ownership.md) |
| **`assignee`** | 受派人自动订阅 | 宿主已挂 [`assignment`](assignment.md) |

### 收件人来源（`recipients[]`，封闭候选）

| 形式 | 语义 | Requires |
|------|------|----------|
| `watchers` | 当前订阅者全体 | `watch: true` |
| `creator` | 创建者 | 无 |
| `owner` | 属主 | 宿主已挂 ownership |
| `assignee` | 受派人 | 宿主已挂 assignment |
| `stakeholder:{code}` | 该岗位码的任命主体 | 宿主已挂 [`stakeholder`](stakeholder.md) 且 `code` ∈ 字典 |
| `field:{name}` | 宿主上 User/Group reference 字段解析出的主体 | 字段存在且类型合法 |

`role:{l1_role}` 全员广播为 **proposed**（见「尚未确定的语义」）。

非法 `events` / `auto_subscribe` 值、`rules[].recipients` 为空、`when` 不合谓词方言 → `PAT-002`。依赖 Pattern 缺失、`stakeholder:{code}` 岗位码不在字典、`field:{name}` 非 User/Group reference、`state_change` 无 lifecycle → `PAT-003`。重复的 `(event, when, recipients)` 元组 → `PAT-005`（按声明逐字比较，收件人顺序参与元组）。

## 权限是通知的前置（核心不变量）

跨平台三证收敛（飞书「关注记录」最完整、Salesforce Follow、GitHub watch）：

- **订阅不授权。** 关注一条记录不会获得任何读 / 写可见性；想被通知必须先有权限。**方向单向：权限 → 可通知，通知 ↛ 权限。**
- **投递时按当前权限过滤。** 失去记录读权限即停推（飞书），恢复权限后恢复；无字段读权限则该字段变更不通知。
- **操作者本人不收**（飞书）：变更执行者默认不因自己操作被通知。

因此本 Pattern **不注入任何 grant**，且投递语义必须与权限层合取（Target 契约）：收件人解析结果 ∩ 当前可见性，交集为空则静默跳过（不报错、不补偿授权）。

## 与 audit-log 的协作（词汇一套，管道两条）

| Pattern | 管什么 | 不管什么 |
|---------|--------|----------|
| [`audit-log`](audit-log.md) | **记录**：transaction 轴留痕，事后可查、合规可审 | 不管送达 |
| `notification` | **送达**：按规则把事件推给收件人 | 不管持久合规真相 |

- **事件词汇同源**：`events ⊆ {create, update, delete, state_change}` 与 audit-log `events` 是**同一封闭词表**，禁止 fork 出第二套通知专用事件分类。扩张必须两边同步（如未来 `assign` / `approve`）。
- 两 Pattern 可同挂；audit 记「发生了」，notification 管「谁被通知」——同一事件流，两种消费，不生成两套互斥管道。

## 与其它 Pattern

- **[`assignment`](assignment.md)：** `assign` / `reassign` / `claim` 作为通知事件为扩展候选（静态校验宿主已挂 assignment）；`assignee` 收件人来源与 `auto_subscribe: assignee` 依赖其受派槽。notification 只读「抄送」受派人，不写槽。
- **[`approval`](approval.md)：** `submit` / `approve` / `reject` 事件为扩展候选（对称 audit-log 的合并提议）；审批**通知谁**走本 Pattern 收件人来源，审批**批给谁**走 approval 路由，勿混。
- **[`ownership`](ownership.md)：** `owner` 来源的解析器；notification 不改 grant。
- **[`stakeholder`](stakeholder.md)：** `stakeholder:{code}` 收件人来源消费其岗位字典。
- **[`rbac`](rbac.md)：** 谁可执行 watch / unwatch 走 rbac 动作矩阵；本 Pattern 只注入动作词汇。
- **[`audit-log`](audit-log.md)：** 见协作专节。
- **G4（时间触发）：** 阈值 / 定时告警（IN-14、SX-13、EN Days Before/After Date）**不**入本版——「事件发生时通知」与「时间到了检查」是两种触发形态。

## 实现方案对照

| 方案 | 证据 | 启示 |
|---|---|---|
| ServiceNow 通知规则 / Watch List | SN-35 | event + 条件 + 收件人 + 模板；watch_list 作收件人来源 |
| ERPNext Email Alert / Notification | EN-25 | 条件（同一受限谓词语言）+ 动态收件人 + Jinja 模板 |
| Odoo mail.thread followers | OD-13 | subtype 级订阅粒度（用户级运行时偏好）；`_auto_subscribe` 自动订阅蓝本 |
| Salesforce Chatter Follow | SF 语料 | follow 需已有读权限；关注不授权 |
| 飞书「关注记录」 | 外部语料 | 权限前置最完整形态：失权停推、字段级过滤、操作者不收 |
| Jira / GitHub watchers | 外部语料 | autowatch 默认开启；会话参与即订阅；watch ≠ assign |
| Pipedrive deal follow | PD-02 | 订阅槽 + ownership 组合样本 |
| Medusa Notification Module | MD-31 | 渠道可插拔（SendGrid 等）→ 渠道属 Escape / Target |

## 模式总结

### POEA 六元组

| 要素 | `notification` 候选定义 |
|---|---|
| Name | `notification` |
| Intent | 为宿主提供订阅槽与事件→收件人通知规则；权限是前置不是结果 |
| Params | 全部可选：`watch` / `events` / `auto_subscribe` / `rules` |
| Requires | 宿主 Entity；事件 ⊆ 封闭集；来源引用的 Pattern / 字段 / 岗位码可静态解析 |
| Expansion | 投影订阅槽与 watch 动作；投影自动订阅形状；投影规则形状；不注入 grant、不生成渠道 |
| Invariants | 不授权；事件词汇与 audit-log 同源不 fork；订阅边与投递 ∈ 运行时；渠道模板不进 BIR；投递按当前权限过滤 |

## 扩展候选

| 题 | 证据 | 候选 |
|---|---|---|
| 协作事件词汇 | assignment / approval 动作面 | `events` 扩 `assign` / `submit` / `approve`…；静态校验来源 Pattern；与 audit-log 同步扩张 |
| subtype 级订阅 | OD-13 | 用户级逐事件类型偏好——运行时 / Target；BIR 只需事件词汇封闭 |
| 规则租户可配 | SN-35 / EN-25 | `config_posture: product` 下 admin overlay 规则（双姿态度量） |
| 时间触发规则 | IN-14、SX-13、EN 日期触发 | 待 G4；`time_triggered` 规则形态邻接 |

## 非示例

### 1. 用订阅冒充读权限

```yaml
# 错误：期望 watch 后能看到记录
notification:
  watch: true
# 未挂任何记录级 grant → 读权限无来源
```

**正确方向：** 可见性声明 [`ownership`](ownership.md) / [`org-scope`](org-scope.md) / [`sharing`](sharing.md)；notification 永不授权。

### 2. 把渠道 / 模板写进 BIR

```yaml
# 错误
notification:
  rules:
    - event: create
      recipients: [owner]
      channel: email
      template_id: tpl_42
```

**正确方向：** 渠道与模板属 Target / Declared 工件（MD-31 渠道插件、SN message、EN Jinja）。

### 3. 把订阅人写进 BIR

```yaml
# 错误
notification:
  watchers: [user_42]
```

**正确方向：** 订阅边是运行时数据；BIR 只声明槽与规则形状。

### 4. 用投递记录冒充审计

指望「通知都发过」当合规留痕 → 送达记录可丢、可重试、可静默过滤，不是 transaction 真相。**正确方向：** [`audit-log`](audit-log.md)。

### 5. fork 第二套事件词表

给通知另造 `notify_events: [新增, 变更]` 与 audit-log 词表平行 → 词汇分裂（审查报告 S4 同病）。**正确方向：** `events` 与 audit-log 同源扩张。

### 6. 无依赖硬用来源

宿主未挂 ownership 却写 `recipients: [owner]` → `PAT-003`；未挂 lifecycle 却声明 `state_change` → `PAT-003`。

### 7. 照单全收 RACI，另立「四角色责任」Pattern

```yaml
# 错误：把管理方法论词汇当平台机制
- name: Task
  patterns:
    - raci:
        responsible: { field: assignee }
        accountable: { field: owner }
        consulted: [...]
        informed: [...]
```

RACI 是**方法论词汇**，不是任何真实平台的机制蓝本（SF / SN / Odoo / D365 均无「RACI 对象」一等公民特性），没有 Expand 可投影的语义；且它跨能力轴（R/A）与通信轴（C/I）两族，立 Pattern 会把已拆开的 ownership / assignment / stakeholder / notification 重新糊在一起。逐字母拆解后各有归宿：

| RACI | 归宿 |
|------|------|
| R 执行者 | [`assignment`](assignment.md)（同质派单）或 [`stakeholder`](stakeholder.md)（异质岗位） |
| A 问责者 | [`ownership`](ownership.md)（单槽恰好对应「A 必须单点」的纪律）或 [`approval`](approval.md) 的某级 step |
| C 咨询者 | 本 Pattern（`stakeholder:{code}` 收件人来源；comment 候选补齐后归 comment） |
| I 知情者 | 本 Pattern（`watchers` / 规则收件人） |

四眼原则 → `approval` 多级 `steps` + `exclude_initiator`（执行者 ≠ 批准者的完整表达）；DARE 同理是其换皮。

**正确方向：** 用户「按 RACI 配职责」的需求由 Pattern 组合承接（上表映射）；要保留 RACI 惯例时，用 [`stakeholder`](stakeholder.md) 岗位码命名预设（如 `roles: [{code: accountable, cardinality: one}]`），**不得**另立 Pattern，也**不得**引入第二套角色词表（词汇分裂，同审查 S4 病）。

## 尚未确定的语义

- `role:{l1_role}` 全员广播的收件人解析与投递时权限过滤的正式语义（隐私面风险，单独裁决）；
- 协作事件词汇（`assign` / `submit` / `approve`…）的正式封闭与「来源 Pattern 存在」静态校验的机器化；
- 租户可配规则（product 姿态 overlay）与 BM-SPEC §1.5 双姿态的合流；
- digest / mute / 渠道偏好属运行时还是 Target 表面（倾向后者）；
- 时间触发规则（G4）与本 Pattern 的正式划界 RFC。

## Schema 前资料（核对）

跨切未决见 [`schema-prep-open-questions.md`](schema-prep-open-questions.md)。

| 检查项 | 本版 |
|--------|------|
| BIR 包络 | `watch` / `events` / `auto_subscribe` / `rules` 形状；订阅边与投递 ∈ 运行时 |
| 核心 params | 均可选；`watch` 默认 true |
| proposed / unspecified | 协作事件词汇；role 广播；租户可配规则；时间触发 |
| Requires | 事件 ⊆ 封闭集；来源引用静态可解析（`PAT-003`） |
| Expansion | 投影槽 / 动作 / 规则；不授权、不出渠道 |
| Invariants | 不授权；词汇同源；运行时边界；投递权限过滤 |
| Composition | 与 audit-log 词汇同源；与 assignment / approval 事件扩展候选 |
| render_touches | `actions: [watch, unwatch]`；`fields: [notification_rules, subscription_slot]` |

**写 schema 候选枚举：** `events ⊆ {create, update, delete, state_change}`（与 audit-log 同源）；`auto_subscribe ⊆ {creator, owner, assignee}`；收件人来源封闭集见参数决议。

## 追溯与实现状态

| 内容 | 当前来源 |
|---|---|
| Pattern inventory | [`spec/03-patterns.md`](../../spec/03-patterns.md) |
| POEA | [`theory/POEA.md`](../../theory/POEA.md) §3.4 协作族 |
| 蓝本 | SN-35、EN-25、OD-13、PD-02、MD-31；外部：飞书关注记录、Jira/GitHub watch、SF Chatter Follow |
| 词汇同源 | [`audit-log`](audit-log.md) events |
| 权限前置 | 飞书 / SF / GitHub 三证（外部语料，见实现方案对照） |

实现进度（是否接入、已执行子集、已知缺口）统一维护在 Pattern 库索引 [`docs/patterns/README.md`](README.md)，可执行集由 `internal/pattern/status_index_test.go` 机器断言。Quote-to-Cash 无本 Pattern 实例。
