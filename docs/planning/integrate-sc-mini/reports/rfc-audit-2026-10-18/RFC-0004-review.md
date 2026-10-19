---
audit: rfc-audit-2026-10-18
rfc: RFC-0004
title: "RFC-0004: Workflow–BIR Boundary"
status_in_index: draft
verdict: conflicts
scores: {D1: 2, D2: 3, D3: 2, D4: 1, D5: 4, D6: 1}
blocking_gaps: [GAP-0004-1, GAP-0004-2, GAP-0004-3]
corpus_checked: [corpus/systems/servicenow.md, corpus/systems/workday.md, corpus/systems/infor-epicor.md, corpus/systems/salesforce.md, corpus/systems/odoo.md, corpus/systems/erpnext.md, corpus/systems/pipedrive.md, corpus/systems/dolibarr.md]
spec_checked: [spec/03-patterns.md#流程族候选与conformance表, spec/05-actions-and-capabilities.md#2.1-事件与动作, spec/05-actions-and-capabilities.md#5-diagnostics, spec/06-processing-and-diagnostics.md#5.3-诊断码命名空间, spec/07-conformance.md#3-level-structure, spec/07-conformance.md#4.1-原则, spec/level-2-profile.md#5-lifecycle]
cross_cutting_claims:
  - with: patterns/registry/approval.yaml
    topic: 会签/并行汇聚的唯一落点
    this_rfc_says: 第 23 行「不入库 bpf」、第 98 行「自由 workflow Pattern 不入库；图不进 BIR」
    other_says: 第 441-442 行 `parallel_sign_off_concurrent_approval` reason「Explicitly excluded from this pattern; belongs to future workflow orchestration layer」
    kind: boundary-overlap
  - with: theory/POEA.md
    topic: 会签/代理是否在 approval 安全入库区内
    this_rfc_says: 第 18 行「图（节点/边/循环）不进 BIR」、第 47 行包络仅列 when/路由/freeze/on_approve|reject
    other_says: 第 63 行「approval — 审批：多级、会签/或签、金额路由、代理（**安全入库区**）」、第 64 行 bpf =「封闭步骤词汇 + 线性/有界分支 + 条件路由」
    kind: terminology-drift
  - with: RFC-0014
    topic: 多候选人聚合（会签）消费点是否已成立
    this_rfc_says: 第 47-49 行 BIR 侧只有 approval 包络 + actions，未承认 quorum/并行形状
    other_says: "第 138 行「cardinality: many 的消费点 MUST 支持多候选人聚合（会签/或签 quorum，见 approval.md 扩展候选 §2）」"
    kind: boundary-overlap
  - with: RFC-0020
    topic: 「额外步骤」的落点 ActionRule 是否可用
    this_rfc_says: 第 20 行「复用 ActionRule（`actions:`）+ Capability Registry（选 A）」
    other_says: 第 657 行「本轮 actions 产生零 Domain Event，ActionRule 无事件源可订阅」（裁决 8）
    kind: ordering-conflict
  - with: spec/05-actions-and-capabilities.md
    topic: 合入校验「旁路 = 错误」的诊断码
    this_rfc_says: 第 68 行「Escape 不得旁路 freeze_on_submit、rbac、SoD；旁路 = 错误」；第 106-114 行 Spec impact 未列 spec/05
    other_says: 第 159 行 `ACT-002` | error | Action 编排冲突（待定义）；第 36 行「完整 EventName 词汇表 Unspecified」
    kind: boundary-overlap
  - with: spec/07-conformance.md
    topic: BPF 中间层的规范状态
    this_rfc_says: 第 23 行「不入库 bpf」、第 101 行「bpf（观察）… 未入库」
    other_says: 第 66 行 Level 3 候选「approval（BPF 中间层参数）」
    kind: terminology-drift
owner_escalations:
  - 会签/有界并行汇聚究竟算 approval 包络内参数（POEA.md:63、approval.md:264-314、RFC-0014:138）还是被 RFC-0004 拒绝的 workflow 层（registry/approval.yaml:441-442）？涉及已在 registry 落笔的不变量 `steps_no_parallel_approver_per_step`（registry/approval.yaml:291-294），删改口径不归审查者。
  - 合入校验的诊断码族与 Pass 归属（RFC-0004 第 129 行未决）：ACT-001/002 已被 accepted 的 RFC-0020 §10 重定义为合约合并冲突码，且 D-code-3 规定「ACT-* 只留给 Action Contract 的合并冲突」，新号位分配是 owner 权限。不推翻裁定，只提风险。
  - 超时升级的归属：sla-escalation 在 spec/03-patterns.md:222 仍 Unspecified 且已从 registry 移除（docs/patterns/pattern-review-2026-08-25.md:148），approval registry 又把它记为「reserved for future integration with timing pattern」（registry/approval.yaml:435-438）；跨两个 Pattern 的归属需 owner 定。
  - BPF 中间层的升格门槛以哪份文档为真值：RFC-0004 第 90 行「仅当 ActionRule 无法表达…再评估」与 spec/07:66 的 L3 候选清单口径不同。
evidence_confidence: high
verified: {by: verify-g2, at: "2026-10-18", baseline: 4fbfcf5, claims_checked: 26, corrected: 10, verdict_changed: false}
---

# RFC-0004 生产表达力审计

## 1. 一句话结论

划界方向本身成立（循环自由图不进 BIR 有 SN-31 / SF-32 / IN-13 三条商业级反证，`spec/03-patterns.md:372` 与 `corpus/inventory.md:139` 已对齐），但**划界之后本域现实需求大面积没有落点**：

- 会签与有界并行汇聚在四份文档里有四种互斥口径（GAP-0004-1）；
- 超时升级与加签转签被推到「实现自己决定」（GAP-0004-2）；
- 跨记录编排既不在本 RFC 的划界表也不在 document-flow 的已决面（GAP-0004-3）；
- 本 RFC 指定的 ActionRule 落点已被 accepted 的 RFC-0020 裁决 8 抽走事件半边（GAP-0004-4/6）。

**当前状态不可投产**，卡点是「一份定义」与「失败可见性」，不是技术实现。

口径分裂一览（同一件事，四处各说一套；本 RFC 是唯一声称有约束力的那份，却最含糊）：

| 文档 | 对「会签 / 有界并行 / 代理」的说法 | 位置 |
|---|---|---|
| `theory/POEA.md` | approval 意图含「多级、会签/或签、金额路由、代理」，明写**安全入库区** | :63 |
| `docs/patterns/approval.md` | 会签/或签为步内 `quorum` **扩展候选**（proposed），并给出落库形状 | :216-232、:264-314 |
| `patterns/registry/approval.yaml` | **禁止**：每步恰好一个 approver，会签「belongs to future workflow orchestration layer」 | :291-294、:441-442 |
| `docs/rfcs/RFC-0004-...md`（本 RFC） | 该 future 层「不入库」（:23）、图不进 BIR（:18、:98）；但全篇未说 quorum 是否算图 | — |
| `docs/rfcs/RFC-0014-...md` | `{kind: finder, cardinality: many}` 的消费点 **MUST** 支持会签/或签聚合 | :138 |

## 2. 常用需求走一遍

场景 A（顺畅）：**金额阈值单级审批 + 通过后发短信**。按本 RFC 第 20、47-48 行的路线：approval 挂包络，副作用挂 actions。示意：

```yaml
# 示意，非语法
patterns: [{name: lifecycle, params: {...}},
  {name: approval, params: {when: "grand_total > 50000",
   approver: {kind: role, role: sales_manager}, freeze_on_submit: true}}]
actions: [{name: approve, entity: Quote, effects: [{service: notify_sms, mode: sync}]}]
```

语料四系统全收敛（`corpus/systems/odoo.md:35` OD-24、`corpus/systems/erpnext.md:29` EN-23、`corpus/systems/dolibarr.md:32` DL-25、`corpus/systems/salesforce.md:44` SF-30）。**唯一不顺畅处**：`actions:` 的 enrichment 形状来自 RFC-0020（第 126-135 行 kind 闭集本轮 `{command}`、mode 闭集 `{sync}`），本 RFC 第 20 行把它当作既有同构物引用（第 87 行），没有承认 RFC-0020 已把 ActionRule 半边推迟（GAP-0004-4）。

场景 B（别扭）：**三级金额路由（经理→总监→GM），且金额 ≤ 5 万直接发出**。本 RFC 第 47 行把它交给 approval「包络」，按 pattern 文档写是这样（示意）：

```yaml
# 示意，非语法
- name: approval
  params:
    when: "grand_total > 50000"
    bypass_to: { state: sent, action: fast_track }   # 还需在 lifecycle 里另写这条旁路边
    freeze_on_submit: true
    steps:
      - { id: manager, when: "grand_total > 50000",  approver: {kind: role, role: sales_manager} }  # approval.md:276-283 形状
      - { id: gm,      when: "grand_total > 200000", approver: {kind: role, role: general_manager} }
```

别扭在两处：(a) 同一 `steps[]` 意图有两份互斥形状——`docs/patterns/approval.md:276-283` 用 `{id, when, approver}`，`patterns/registry/approval.yaml:370-394` 要求 `step_number` 必填并用 `skip_when`，本 RFC 第 106-114 行 Spec impact 未安排收敛（GAP-0004-5）；(b) 条件为假的分叉要**两处声明**——lifecycle 里写旁路边（`approval.md:71-73`）+ `bypass_to` 再写一次去向（`approval.md:116`），同一意图重复（GAP-0004-7）。

场景 C（写不出来）：**驳回后重提，哪些已批步骤要重批**。按本 RFC 能给的最大声明只有包络，重批策略无处可写（示意，最后一行是缺口）：

```yaml
# 示意，非语法；reject_policy / reapprove_on_resubmit 在当前词汇表里不存在
- name: approval
  params:
    steps: [...]
    freeze_on_submit: true
    reject_to: previous_step        # approval.md:357-363 仅列为「候选」
    # 回退后第 1 步已批是否要重批？→ 无参数可写
```

本 RFC 第 66 行只规定「引擎对宿主的 approve/reject/待批冻结 ⊆ 包络，不可发明 lifecycle 没有的变迁」，而该问题被 pattern 文档直接推给实现：「Salesforce 三个选项的语义差异正在此处，Target 实现 MUST 显式定义」（`docs/patterns/approval.md:363`）。这与本 RFC 第 60 行「Target 不负责扩大 BIR 未声明的业务语义」正面冲突：同一条规则把未声明语义交给了 Target（GAP-0004-2 的同类现象，主维度记 D6）。

## 3. 个性化需求走一遍

机制 D（真实清点，`corpus/systems/workday.md:31` WD-20）：**BPF 的 To-Do / Condition 步骤 —— 流程中段的人工待办，不是审批表决**。本 RFC 第 90 行给的判据是「仅当 ActionRule 无法表达流程中段人工 To-Do…再评估 bpf」。逐条回查确认该通道当前为空：ActionRule 的 `EventName` 词汇表「Unspecified in this version」（`spec/05-actions-and-capabilities.md:33-39`），RFC-0020 裁决 8 明写「本轮 actions 产生零 Domain Event，ActionRule 无事件源可订阅」（`docs/rfcs/RFC-0020-action-contract.md:657`），而 approval 步骤不产生 lifecycle 动作、无事件可订阅（`patterns/registry/approval.yaml:275-277` 只登记 step 激活依赖）。即使有事件，Service 也无处登记：`usable_in` 合法值现被收为单值 `{action_effect}`（`docs/rfcs/RFC-0020-action-contract.md:497-499`），且「Workflow / Agent 载体本轮不存在，全是死枚举」（`docs/rfcs/RFC-0019-declared-service-export.md:154`）。结论：**只能等下一版 RFC**，本 RFC 没有给出可用的受控扩展点（GAP-0004-6）。

机制 E（真实清点，`corpus/systems/servicenow.md:44` SN-33 + `corpus/systems/infor-epicor.md:26` IN-14）：**「适用条件 + 时限 + 启动/暂停/停止 + 分级升级」的超时升级**。本 RFC 的三条面（人审面 / Escape 面 / 交叉，第 64-68 行）都不覆盖它：它不发明变迁（不触人审面），不是「同实例多调的 Service」（不触 Escape 面），也不旁路冻结（不触交叉）。registry 把它记为 unspecified 且推给 assignment 扩展（`patterns/registry/approval.yaml:435-438`），而 `docs/patterns/assignment.md:114-124` 的参数面（`mode/field/group_field/allow_group/multiplicity/actions/claim_own_created`）既无 delegate 也无 timeout/escalation，落点是空的；`sla-escalation` 在规范侧仍是 Unspecified 候选（`spec/03-patterns.md:222`）（GAP-0004-2）。

## 4. 缺口清单

补查（本 RFC 未引用的四个系统清点，逐条回查原文）：

| 系统 | 与本边界相关的清点条目 | 划界后是否有落点 |
|---|---|---|
| Odoo | `corpus/systems/odoo.md:36` OD-25 自动化规则「触发器（创建/更新/**定时**）+ 条件 + 动作」、`:37` OD-26 ir.cron 定时任务 | 定时触发无事件词汇（`spec/05:33-39` Unspecified）→ 无落点 |
| ERPNext | `corpus/systems/erpnext.md:29` EN-23 Workflow 为**纯声明式数据**（状态集 + 允许角色 + 条件）、`:30` EN-24 变迁挂任务（sync 失败回滚变迁） | EN-23 形状可落 lifecycle + approval（顺畅）；EN-24 的 sync 回滚语义本 RFC 第 67 行只说「⊆ 已声明 actions」，事务语义仍待 RFC（`spec/05:127-134`） |
| Pipedrive | `corpus/systems/pipedrive.md:27` PD-22 多 pipeline 并行实例、`:30` PD-25 stage 停留超 N 天提醒 | 二者本 RFC 均未处置；PD-25 与 SN-33 同属时间触发族（GAP-0004-2） |
| Dolibarr | `corpus/systems/dolibarr.md:30` DL-23 自动化跨单据联动（订单验证**改变源报价单状态**）、`:32` DL-25 两级审批 | DL-25 有落点（steps 链）；DL-23 无落点（GAP-0004-3） |

四条补查里两条属行业收敛形态：**时间触发**在 4 个系统各自出现（OD-26、PD-25、SN-33、IN-14），**跨记录联动**在 2 个系统出现（OD-25、DL-23），而本 RFC 的划界表（第 94-102 行）没有为它们留行。

| GAP | 严重度 | 业务场景（谁、什么系统、什么规则） | 现状为何不行（行号） | 四条内核下的收敛方向（改数据/词汇表优先） | 影响的 spec/pattern/registry |
|---|---|---|---|---|---|
| GAP-0004-1 | blocking | 财务三部门**会签**同一付款单 / 采购需法务与技术**并行**审批后汇聚（ServiceNow、SAP 通例；`corpus/systems/infor-epicor.md:25` IN-13 明列「并行」且与「循环回退」分属两件事） | 本 RFC 判据是「图（节点/边/循环）不进 BIR」（第 18、98 行），无法区分**有界并行汇聚**与**自由循环**；`theory/POEA.md:63` 把会签/或签划为安全入库区、`:64` 把「有界分支」划为 bpf 中间层；`patterns/registry/approval.yaml:291-294` 反向禁止、`:441-442` 推给「future workflow orchestration layer」，而本 RFC 第 23 行拒绝该层；`docs/rfcs/RFC-0014-user-finder-registry.md:138` 又 MUST 要求 quorum 消费点。四处口径互斥 → 同一模型合规与否取决于谁校验，语义二义 | 在本 RFC §5 划界表新增一行，把判据从「有无图」改写为「**结构是否有界且可静态枚举**（步内聚合 / fan-out 上限固定 = 包络内；循环回退 / 子流程 = 危险区）」，并指定 quorum 的唯一落点（approval params 或 bpf），同步删掉 registry 指向不存在层的死指针 | `patterns/registry/approval.yaml`（invariant + unspecified 两处）、`docs/patterns/approval.md` §2、`theory/POEA.md` §3.2、`spec/03-patterns.md` 流程族表 |
| GAP-0004-2 | blocking | 工单 3 天未批自动**升级**给上级经理；审批人休假时**转签/加签**（ServiceNow SN-33、钉钉/飞书通例） | 本 RFC 三条面均不覆盖（第 64-68 行），registry 推给 assignment 扩展而该扩展不存在（`patterns/registry/approval.yaml:435-438` vs `docs/patterns/assignment.md:114-124`），`sla-escalation` 未注册（`docs/patterns/pattern-review-2026-08-25.md:148`）。**具体失败场景**：Target 用 Camunda 实现「超时 → 自动 approve」，该变迁在 BIR 不存在，按第 66 行应是 error；但合入校验「在本 RFC accepted 前 Unspecified」（第 64 行）且无任何诊断码，模型照常编译通过、产物静默多做模型没说的话——即「实现自己决定」 | 本 RFC 必须把这三条面写成**带诊断码的可判定谓词**（谁声明了什么、缺声明时报什么），并为「运行中人审变更（时限/转签/加签）」给出唯一落点：新登记 `sla-escalation` 词条 + Pattern 文档，或扩 approval `proposed_params`；优先改 registry/词汇表，不在编译器加 if | `spec/03-patterns.md:222`、`patterns/registry/`（新词条）、`docs/patterns/approval.md` 尚未确定 §、`docs/patterns/assignment.md` |
| GAP-0004-3 | blocking | 跨记录编排：incident 派生 change_request 并**推进源工单状态**（ServiceNow 通例）；`corpus/systems/dolibarr.md:30` DL-23「订单验证改变源报价单状态、发票验证自动建供应商发票」 | 本 RFC 第 94-102 行划界表**没有 document-flow 这一行**，只把副作用框成「通知、发短信、PDF」（第 32 行）。跨记录状态联动不是副作用而是**他实体的一次 lifecycle 变迁**：ActionSpec 只有 CapabilityCall/AssignField/EmitEvent（`spec/05-actions-and-capabilities.md:29-31`），无「调用他实体的 transition」形状，且直接赋值 lifecycle 状态字段被 RFC-0020 判为 `ACT-002`（`docs/rfcs/RFC-0020-action-contract.md:425-426`）；document-flow 侧「源单转换后状态自动推进」仍在尚未确定（`docs/patterns/document-flow.md:314`）→ 该场景当前无处可写 | 划界表补 `document-flow` 行（跨记录**派生**归它，人审**包络**归 approval，循环编排归 Target），并把「源单状态联动」的落点在本 RFC §6 Spec impact 里点名交给 document-flow 修订，不留空 | `docs/patterns/document-flow.md` §尚未确定、`spec/03-patterns.md`、`spec/05` §2.1 ActionSpec |
| GAP-0004-4 | major | 任何用 workflow runtime 实现审批的 Target 适配器（Camunda/Temporal，第 32 行自己举的例子）要声称符合 Level 3 | §3.2 三条语义要求无诊断码、无 Pass 归属（第 64 行 Unspecified、第 129 行未决），第 120 行 Non-goals 又明写不实现校验；`spec/06-processing-and-diagnostics.md:96-102` 命名空间无对应族，唯一候选 `ACT-002`「Action 编排冲突（待定义）」（`spec/05:159`）已被 RFC-0020 §10 重定义占用；`spec/07-conformance.md:30-31、78` 要求「不得声称符合未定义能力」「判定 MUST 依赖可执行测试」→ 本 RFC 的核心纪律当前不可测、不可写负例 | 本 RFC accept 前先给出码位与所在阶段（建议 Expand/Validate 之后的独立 Validate 断言），并在 §6 Spec impact 补 `spec/05` §5 + `spec/06` §5.3 两行；校验对象声明化（把 `realized_by` 需要的证据放进 BIR 侧可断言字段），不新增编译分支 | `spec/05` §5、`spec/06` §5.3、`spec/07` §4 |
| GAP-0004-5 | major | 建模者读三份文档要写同一条「多级链 + 合入规则」 | 同一语义三处各写一遍且枚举不同：包络（本 RFC 第 47 行漏 `bypass_to`/`recall`，`docs/patterns/approval.md:35` 含）、合入面（第 64-68 行 vs `approval.md:43`；`theory/POEA.md:65` 只是回链指针，不构成第三份枚举）、steps 形状（`approval.md:276-283` 的 `id/when` vs `registry:370-394` 的 `step_number/skip_when`）→ 违反「一份定义」内核，默认判错 | 本 RFC 只保留边界纪律（谁负责什么），包络与参数一律以 registry 词条为唯一真值并在文中改为链接；steps 形状二选一，另一处删除 | `patterns/registry/approval.yaml`、`docs/patterns/approval.md` |
| GAP-0004-6 | major | 要在审批链中段挂一个受控能力（WD-20 To-Do/Integration 步骤、SF-30「每步通过后改字段/发邮件」） | 第 66 行要求 Escape 面「满足 `usable_in`」，但 `usable_in` 现闭集单值 `{action_effect}`（`docs/rfcs/RFC-0020-action-contract.md:497-499`），`workflow_step` 被判死枚举（`docs/rfcs/RFC-0019-declared-service-export.md:154`）→ 该交叉校验无词汇可执行，扩展通道名义存在、实际空转 | 本 RFC §8 未决项须与 RFC-0020 §12 的「转正注册要求」绑定成一条门禁：任一环节词表（`workflow_step`）引入必须与消费方、闭集覆盖检查、`spec/05` §2.2 同步，否则不得写入划界表 | `spec/05` §2.2/§2.3、`docs/rfcs/RFC-0020-action-contract.md` §12 |
| GAP-0004-7 | minor | 写「金额 > 5 万走审批，否则直接发出」的旁路 | 需要在 lifecycle 里显式写旁路边 **且** 在 approval 里再声明 `bypass_to{state, action}`（`docs/patterns/approval.md:71-73、116`）——同一意图两处声明，必要字段淹没语义；本 RFC 第 131 行还把「第一次语料门槛」挂在 bpf 上，未顺手收此样板 | 词汇表层面收敛：`bypass_to` 由 Expand 从 lifecycle 边派生（省略即推断），或反向由 `bypass_to` 生成边，二者只留一个作者面 | `patterns/registry/approval.yaml` `bypass_to`、`docs/patterns/approval.md` |

六维评分依据（每维一行证据；分数只是定位工具，结论以上表缺口为准）：

| 维 | 分 | 证据 |
|---|---|---|
| D1 | 2 | 有默认路径：`docs/rfcs/RFC-0004-workflow-bir-boundary.md:47-48`（包络 + actions）+ `patterns/registry/approval.yaml:18-116`（when/approver/entry_action/bypass_to/freeze/on_approve·reject·recall/pending_state）；steps 在 `proposed_params`（`:348-398`）；无落点：会签（approval.yaml:441-442 死指针）、跨记录联动（`docs/patterns/document-flow.md:314`）、超时升级（`spec/03-patterns.md:222`） |
| D2 | 3 | 旁路意图两处声明（`docs/patterns/approval.md:71-73` 与 `:116`）；steps 两套形状（`approval.md:276-283` vs `registry:370-394`） |
| D3 | 2 | 通道名义存在（`RFC-0004:20`、`:88`「缺口是纪律与校验，不是缺一种声明语法」），实际空转：`spec/05:33-39` 事件词汇 Unspecified、`RFC-0020:657` 无事件源、`RFC-0020:499` usable_in 单值 |
| D4 | 1 | 同一语义 ≥3 处真值且口径不同：`theory/POEA.md:63-64` / `docs/patterns/approval.md:30、216-232` / `patterns/registry/approval.yaml:291-294、441-442` / 本 RFC `:18、:23、:98`；另 `spec/07:66` vs 本 RFC `:23`（BPF） |
| D5 | 4 | 方向干净：`:53`「`realized_by` 只在 Target，不进 BIR」、`:102` 引擎产品名禁入 BIR；残留未处置：`spec/05:75` UseSite 仍含 `workflow_step`、`spec/05:198` 示例 `usable_in: [workflow_step, entity_action]` |
| D6 | 1 | 边界校验不可见：`:64`「合入校验机制…Unspecified」、`:68`「旁路 = 错误」无码、`:120` 不实现校验、`:129` Pass 归属未决；`docs/patterns/approval.md:363` 把重批语义交给 Target |

## 5. 与相邻 RFC 的关系

仅陈述 front matter 登记的交叠点，不裁决：

- `patterns/registry/approval.yaml` 把会签/并行推给「future workflow orchestration layer」（:441-442），本 RFC 第 23、98 行拒绝该层入库 —— 指向不存在之处的死指针。
- `theory/POEA.md:63-64` 把会签/或签/代理划为 approval 安全入库区、把「线性/有界分支」划为 bpf 中间层，与本 RFC 第 18 行「图（节点/边/循环）不进 BIR」用词不重叠；本 RFC 第 110 行的 Spec impact 只写 POEA 的 workflow 条目，未回写这个差异。
- `docs/rfcs/RFC-0014-user-finder-registry.md:138` MUST 要求 quorum 消费点存在（会签/或签），与本 RFC 未承认 quorum 形状交叠。
- `docs/rfcs/RFC-0020-action-contract.md:657` 与 :497-499 推迟事件半边、收窄 `usable_in`，与本 RFC 第 20 行「复用 ActionRule（选 A）」是时间顺序造成的口径落差。
- `spec/05-actions-and-capabilities.md:159` 的 `ACT-002` 语义已被 RFC-0020 §10 改判，本 RFC §3.2「旁路 = 错误」失去唯一码位；`spec/07-conformance.md:66` 又把「approval（BPF 中间层参数）」列为 Level 3 候选，与本 RFC 第 23 行「不入库 bpf」并列存在。
- `spec/level-2-profile.md:75-79`（L2-LIFE-001：lifecycle 的 `transitions` 有向边是 Level 2 规范要求）与本 RFC 第 49 行「（不写）节点、边、循环」字面冲突——本条为措辞问题（应写「自由图/循环」），不列为缺口，交汇总轮判断是否记 D4。
- `corpus/inventory.md:139` 第 6 条与 `spec/03-patterns.md:372` 的 conformance 行与本 RFC 第 18、20 行一致（已回写完成，非交叠点）。
- `docs/rfcs/RFC-0014-user-finder-registry.md:21`「执行属运行时（对齐 RFC-0004）」与本 RFC 第 21 行「引擎产品与拓扑属 Target」的运行时边界一致，无冲突。

## 6. 第三方复核记录（2026-10-18 核实轮）

复核人：verify-g2 · 基线提交 4fbfcf5 · 复核条目 26（front matter 10 / 缺口 7 / 抽样 9）

| # | 条目 | 原报告结论 | 复核判定 | 证据 | 处置 |
|---|---|---|---|---|---|
| 1 | front matter #1 会签/并行唯一落点 | 成立 | 成立 | `patterns/registry/approval.yaml:441-442`「Explicitly excluded from this pattern; belongs to future workflow orchestration layer」；`:291-294` `steps_no_parallel_approver_per_step`；`RFC-0004.md:23,98` 拒绝该层 | 无改动 |
| 2 | front matter #2 POEA 安全入库区 | 成立 | 成立 | `theory/POEA.md:63`「多级、会签/或签、金额路由、代理（**安全入库区**）」、`:64` bpf「封闭步骤词汇 + 线性/有界分支」；`RFC-0004.md:18,48` 未含并行形状 | 无改动 |
| 3 | front matter #3 RFC-0014 quorum 消费点 | 成立 | 成立 | `RFC-0014-user-finder-registry.md:138`「`cardinality: many` 的消费点 MUST 支持多候选人聚合（会签/或签 `quorum`…）」 | 无改动 |
| 4 | front matter #4 ActionRule 事件半边被抽走 | 成立 | 成立 | `RFC-0020-action-contract.md:637` §15 裁决 8、`:655-658`「本轮 actions 产生零 Domain Event，ActionRule 无事件源可订阅」；`docs/rfcs/README.md:34` 状态 `accepted`（经查确为 accepted，非 draft） | 无改动 |
| 5 | front matter #5 合入校验诊断码 | 成立 | 成立 | `spec/05-actions-and-capabilities.md:159`「`ACT-002`｜error｜Action 编排冲突（待定义）」、`:36` EventName 词汇表 Unspecified；`RFC-0020.md:410` §10 裁决 7 重定义、`:426` ACT-002 条件 | 无改动 |
| 6 | front matter #6 BPF 中间层规范状态 | 成立 | 成立 | `spec/07-conformance.md:66`「approval（BPF 中间层参数）」在 Level 3 候选 note 内；`RFC-0004.md:23,101` 不入库 | 无改动 |
| 7 | escalation 1 会签归属（四文档互斥） | 需 owner | 成立 | 同 #1/#2/#3；`approval.yaml:291-294` invariant 原文为「no list or quorum mode that would imply concurrent sign-off (会签)」 | 无改动（保留 owner 拍板） |
| 8 | escalation 2 ACT 码号位 | 需 owner | 成立 | `RFC-0020.md:414`「`ACT-*` 只留给 Action Contract 的合并冲突」；`docs/planning/integrate-sc-mini/code-mapping.md:25` D-code-3 同文 | 无改动 |
| 9 | escalation 3 超时升级归属 | 需 owner | 成立 | `spec/03-patterns.md:222` sla-escalation 仍 Unspecified 候选；`docs/patterns/pattern-review-2026-08-25.md:148` 已从 registry 移除；`ls patterns/registry` 28 个文件中无 sla/escalation 词条 | 无改动 |
| 10 | escalation 4 BPF 升格门槛真值 | 需 owner | 成立 | `RFC-0004.md:90` 与 `spec/07:66` 口径不同，两处原文均如述 | 无改动 |
| 11 | GAP-0004-1 blocking 会签/有界并行无判据 | blocking | 成立 | RFC-0004 全文检索关键字 `quorum / 会签 / 并行 / 有界` = **0 命中**（Grep 工具与 `/usr/bin/grep` 双查一致）；四处口径见 #1-#3 | 无改动 |
| 12 | GAP-0004-2 blocking 超时/转签零落点 | blocking | 成立 | `approval.yaml:435-438` 两 topic 均推给别处；`docs/patterns/assignment.md` 检索 `delegate / escalat / timeout / sla` = **0 命中**（双查一致）；`assignment.md:114-124` 参数表确无此项 | 无改动 |
| 13 | GAP-0004-3 blocking 跨记录编排无落点 | blocking | 部分成立 | 结论成立（`spec/05:29-31` ActionSpec 无 transition 形状；`RFC-0020.md:426` ACT-002 含「直接赋值 lifecycle 状态字段」；`document-flow.md:314` 源单状态联动仍在未定）；但 `RFC-0004.md:31` 是 Camunda 例，「通知、发短信、PDF」在 **:32** | 已改行号（第 31 行→第 32 行） |
| 14 | GAP-0004-4 major 合入校验不可测 | major | 成立 | `spec/06-processing-and-diagnostics.md:96-102` 命名空间只有 KERN/PAT/EXPR/CAP/ACT/PROC，无合入校验族；`spec/07:30`、`:78` 原文如述；`RFC-0004.md:64,120,129` | 无改动 |
| 15 | GAP-0004-5 major 一处语义多份定义 | major | 部分成立 | 包络差（`RFC-0004.md:48` vs `approval.md:35`）与 steps 双形状（`approval.md:276-283` vs `approval.yaml:370-394`）均成立；但 `theory/POEA.md:65` 只写「合入校验与纪律见 RFC-0004」，是回链指针，不构成第三份合入枚举 | 已改论断（POEA:65 标注为指针，保留 major） |
| 16 | GAP-0004-6 major 中段能力扩展空转 | major | 成立 | `RFC-0020.md:497-499`「保持单值 `{action_effect}`，不新增合法值」；`RFC-0019-declared-service-export.md:154`「Workflow / Agent 载体本轮不存在，全是死枚举」；`spec/05:33-39` | 无改动 |
| 17 | GAP-0004-7 minor 旁路两处声明 | minor | 成立（行号越界） | RFC-0004 全长 131 行，bpf「第一次语料门槛」句在 **:131**；原引「第 135 行」越出文件末尾 | 已改行号（第 135 行→第 131 行） |
| 18 | 抽样 D1 行裸引用 `:441-442` | 死指针 | 部分成立 | 内容确指 `patterns/registry/approval.yaml:441-442`；裸行号落在 131 行的 RFC-0004 语境里，机械引用检查会误判越界 | 已补文件名（`approval.yaml:441-442`） |
| 19 | 抽样 D4 证据 `approval.md:11` | 会签口径真值处 | 不成立 | `approval.md:11` 是「引擎与拓扑属 Target（见下节 RFC-0004）；伴随副作用走 `actions:`」，与 quorum 无关；对应口径在 `approval.md:30`「可含循环的自由编排工作流——图不进 BIR…线性多级链见下文扩展候选」 | 已改行号（:11→:30） |
| 20 | 抽样 §5「本 RFC 第 11 行运行时边界」 | 一致 | 不成立 | `RFC-0004.md:11` 为空行；运行时/Target 边界在 `:21`「引擎产品与拓扑属 Target — 可选 `realized_by: workflow_runtime`」 | 已改行号（:11→:21） |
| 21 | 抽样语料行号（OD-24/25/26、EN-23/24、PD-22/25、DL-23/25、WD-20、SN-33、IN-13/14、SF-30） | 逐条 | 成立 | `odoo.md:35,36,37`、`erpnext.md:29,30`、`pipedrive.md:27,30`、`dolibarr.md:30,32`、`workday.md:31`、`servicenow.md:44`、`infor-epicor.md:25,26`、`salesforce.md:44` 逐行直读一致 | 无改动 |
| 22 | 抽样「§6 Spec impact 未列 spec/05」 | 未列 | 成立 | `RFC-0004.md:108-114` 五行分别是 POEA / approval.md / inventory / BM-SPEC / spec-03，确无 spec/05 | 无改动 |
| 23 | 抽样「实测该通道当前为空」 | 实测 | 部分成立 | 结论有新证据（同 #16 与 `approval.yaml:275-277`「Register step activation dependency」），但报告未记录任何执行实测，仅有文档回查 | 已改论断（「实测」→「逐条回查确认」） |
| 24 | 抽样「第 48 行 = approval 包络」 | 包络在 :48 | 不成立 | `RFC-0004.md:47`「├── approval（+ lifecycle）← 人审业务包络：when / 路由 / freeze / …」；:48 是「├── actions + capabilities」（原报告 4 处均指包络） | 已改行号（48→47；场景 A 改 47-48） |
| 25 | 抽样 D1「registry:18-116（…steps）」 | steps 在 18-116 | 部分成立 | `approval.yaml:18-116` 止于 pending_state（:118 起 requires）；`steps` 在 `proposed_params`（`:348-349`） | 已改行号（补 `:348-398`，并列出真实参数名） |
| 26 | 抽样「两条在四个独立系统各自出现」 | 四个独立系统 | 不成立 | 时间触发 = OD-26 / PD-25 / SN-33 / IN-14（4 系统）；跨记录联动 = OD-25 / DL-23（2 系统） | 已改论断（逐条计数，拆开两种形态） |

越界行号归属澄清：`:441-442`/`:370-394` = `patterns/registry/approval.yaml`（575 行）；`:216-232`/`:264-314` = `docs/patterns/approval.md`（418 行）；`:497-499`/`:657` = `docs/rfcs/RFC-0020-action-contract.md`（693 行）——以上均在各自文件范围内，唯一真实越界是 RFC-0004 的 `:135`。系统性风险：本报告对 RFC-0004 用「第 N 行」、对邻件用裸 `:N`，两种记法混排导致 4 处被误读为 RFC-0004 行号，已就其中 2 处补文件名。

本节小结：成立 17 / 部分成立 5 / 不成立 4；verdict 保持 `conflicts`，三个 blocking（会签无判据、超时/转签零落点、跨记录编排无落点）经复核均有原文支撑，未降级、未删除。

<!-- reviewer-isolated: 本报告结论只对本 RFC 负责，跨份裁决交给汇总轮 -->
