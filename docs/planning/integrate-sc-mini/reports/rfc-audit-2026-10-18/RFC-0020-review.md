---
audit: rfc-audit-2026-10-18
rfc: RFC-0020
title: "RFC-0020: Canonical Action Contract（G2 声明半边：crud 子集 · 合并 · 统一端点 sync 半边）"
status_in_index: accepted
verdict: pass-with-gaps
scores: {D1: 4, D2: 3, D3: 4, D4: 2, D5: 4, D6: 4}
blocking_gaps: [GAP-0020-1, GAP-0020-2]
corpus_checked: [corpus/systems/salesforce.md, corpus/systems/odoo.md, corpus/systems/erpnext.md, corpus/systems/servicenow.md, corpus/systems/workday.md, corpus/systems/medusa.md, corpus/systems/saleor.md, corpus/systems/pipedrive.md, corpus/systems/dolibarr.md, corpus/systems/shopex-oms.md, corpus/systems/infor-epicor.md]
spec_checked: [spec/02-kernel.md#2.6, spec/05-actions-and-capabilities.md#2-5, spec/appendix-b-open-decisions.md#1-3, patterns/registry/crud.yaml, patterns/registry/crud-behaviors.yaml, patterns/registry/lifecycle.yaml]
cross_cutting_claims:
  - with: RFC-0020-revision-ownership-ring.md（伴随修订件；修订件第 3 行仍标「待 owner 裁决」，方案 A 已由 b18c741 落地实现侧）
    topic: ownership 在判定六环中的归属
    this_rfc_says: "§11 环表：ring1 authorization＝「rbac ∩ ownership ∩ field-security」→403（RFC-0020-action-contract.md:477）；ring5 action_guards＝「CEL 守卫＋结构化守卫（terminal/ownership）」→422（RFC-0020-action-contract.md:481）"
    other_says: "修订件 §1-§4：同表两处 ownership 未说明是同一事实两查还是两半；方案 A 身份半边上移 ring1/403，方案 B 明文归 ring5/422（修订件 RFC-0020-revision-ownership-ring.md:14-26、RFC-0020-revision-ownership-ring.md:51-74）"
    kind: duplicate-definition
  - with: RFC-0001
    topic: 授权组合代数
    this_rfc_says: "§4.1 authorization＝「rbac RoleGrant 按名匹配 ∩ ownership OwnershipActions ∩ field-security 写面」（RFC-0020-action-contract.md:102，合取）"
    other_says: "RFC-0001 §6.1：记录级 allowed_grants＝各 grant 源 **OR**、单调放开，ownership 是 OR 中的一个 grant（RFC-0001:144-148、RFC-0001:62-72、RFC-0001:114）"
    kind: boundary-overlap
  - with: RFC-0016
    topic: Endpoint 身份键与动作词汇真值源
    this_rfc_says: "§4.4：EndpointCap.Actions 降为派生兼容字段，「真值来源是 Contract」（RFC-0020-action-contract.md:160-163）"
    other_says: "RFC-0016：endpoint 身份键＝(resource, path)、同格 actions stable union（RFC-0016:259-266）；rbac actionVocabulary 仍从**全部 endpoint 的 actions** 汇入校验 PAT-003（RFC-0016:467）"
    kind: boundary-overlap
  - with: RFC-0013
    topic: 引用 lifecycle/action 符号的参数形状
    this_rfc_says: "§6/§7：Constraint `on: [approve]`——裸动作名列表，解析域＝宿主合约词汇（RFC-0020-action-contract.md:247、RFC-0020-action-contract.md:290）"
    other_says: "RFC-0013 §6.2：引用 lifecycle 符号 MUST 用钉子形状 `on: {kind: state|transition|action, name, entity?}`，「MUST NOT 私造参数语法」（RFC-0013:78、RFC-0013:171-190）"
    kind: terminology-drift
  - with: spec/02-kernel.md §2.6 · spec/05 §5 · spec/appendix-b §1/§3
    topic: precondition kind 与 ACT-001/002 语义、G2 状态
    this_rfc_says: "§6 新增 constraint kind `precondition`＋`on:`（RFC-0020-action-contract.md:246）；§10 重定义 ACT-001/002＝合并冲突码（RFC-0020-action-contract.md:417-426）；头表 Closes appendix-b G2 声明半边（RFC-0020-action-contract.md:8）"
    other_says: "spec 02:226「precondition 待 Level 3」；spec 05:158-159 ACT-001＝未知 EventName/ACT-002＝编排冲突；appendix-b:20 G2 仍 pending、spec/appendix-b-open-decisions.md:133「不属于当前规范」——RFC 获批 9 天，§14 修订均未派发"
    kind: duplicate-definition
  - with: RFC-0021
    topic: transition 上的 sync effect 执行
    this_rfc_says: "§13 案例 1：approve（派生 transition）经 enrichment 挂 sync effect，「与状态变更同事务」（RFC-0020-action-contract.md:559-565、RFC-0020-action-contract.md:589）"
    other_says: "RFC-0021 F9/§4：v2 transition 路径「全程不执行任何 effects」，并顺带登记案例 1 同类缺口——该声明样例当前是**死声明**（RFC-0021:50、RFC-0021:145-151）"
    kind: ordering-conflict
  - with: RFC-0007
    topic: 动作显示名的 i18n 落点
    this_rfc_says: "§4.2：label 是呈现词汇、不进 BIR，归 PS（RFC-0020-action-contract.md:139-140）；§9：PS view.actions 组织面留给 S6a（RFC-0020-action-contract.md:391-393）"
    other_says: "RFC-0007 §5 表行 10：`<viewID>.actions.<id>.label` 「**不产出**（D7：无稳定坐标则不造 key，不预留号位）」（RFC-0007:257）"
    kind: boundary-overlap
owner_escalations:
  - "ownership 环归属（修订件方案 A/B）：本审计不裁决、不重开；但须指出——在台账出现裁决条目前（方案 A 仅见 b18c741 提交与 S3D-PROGRESS.md:312 自述），§11 环表自身携着两处 ownership 真值，「越权 403 还是 422」是产品可观测语义，任何新负例都会把现状钉死，请尽快裁决（修订件 §7：RB-02 在裁决前无法闭合）。"
  - "returns/idempotency 推迟是 owner 已裁（§4.1:109-110、§15；RFC-0021 D-31 同款）。不推翻裁定，只提风险：批量动作（SX-27 批量审核/发货）与 command 重放（网络重试）的真实需求依赖这两件；下一份事件半边 RFC 若不同时给出 per-item 结果面与 command 重放键落点，这两个高频生产场景将再度顺延。"
  - "事件半边推迟（裁决 8）是已裁事实，不重开；但推迟清单里的四条真实需求（跨实体触发规则、异步后置副作用、时间触发、动作审计留痕）在本 RFC 语料中全部是定论级样本（8 系统触发-条件-动作收敛，appendix-b:20 P0），建议在派发事件半边 RFC 时把 GAP-0020-4 的悬空清单作为输入优先级，而非重新收集。"
evidence_confidence: high
verified: {by: verify-g12, at: "2026-10-18", baseline: 4fbfcf5, claims_checked: 24, corrected: 13, verdict_changed: false}
---
# RFC-0020 审查 · Canonical Action Contract

## 1. 一句话结论

声明半边的骨架——Contract 派生只读视图（§4.1）、六环固定求值顺序与稳定拒绝码（§11）、crud `actions` 子集参数（§5）、precondition/validation 与 `on:` 的分离（§6/§7）——已覆盖「规范声明业务动作」这一域的多数高频场景，声明面简洁、意图可读、失败可见性整体是本批 RFC 中最强的一档（每环一码＋负例先行＋求值顺序验收原文，RFC-0020-action-contract.md:487-488）。投产判断：可用于当前 M1 场景，但卡在三处：

1. **多源态同名 transition 根本无法声明**——「作废/强制关单/Rescind」这类从任意非终态进入终态的动作被 lifecycle 的 action 名唯一性规则封死（GAP-0020-1，blocking）；
2. **选择集批量动作的逐行判定与部分成功语义在 §11 中是空白**——声明可写、语义无真值，等价于「实现自己决定」（GAP-0020-2，blocking）；
3. **spec/registry/appendix-b 三份修订悬置**——accepted 9 天后规范文本仍是旧口径，域内当前存在两套已分叉的真值（GAP-0020-6）。

事件半边推迟是 owner 已裁（裁决 8 / RFC-0020-action-contract.md:655-659），本审查不重开，只把因此悬空的真实需求逐项点名（GAP-0020-4），供下一份 RFC 作输入。
verdict 定为 pass-with-gaps 的判据：域的主干表达（声明视图、合并、六环、子集）已达可投产水准，两个 blocking 均是**局部场景封死/语义空白**而非整体模型冲突，不构成 `conflicts` 或 `not-expressive`。

六维评分依据（BRIEF §4，证据已在正文逐条给出）：

| 维 | 分 | 一句话依据 |
|---|---|---|
| D1 | 4 | 高频动作（command/transition/export/crud 子集/前置校验）均有默认路径；批量逐行语义与多源 transition 封死拖底 |
| D2 | 3 | 典型声明 ≤9 行、crud 子集一参数收敛；但 command 强制绑 service（GAP-3）、bindings×service inputs 参数名双写、actions.x6 基线里 ownership 用例还将随修订件翻转 |
| D3 | 4 | 受控扩展点齐（Declared Service、effects 判别式位、enrichment、闭集谓词×CEL 两形态）；个性化重需求仍要等事件半边（GAP-4） |
| D4 | 2 | 同一域内当前四处分叉：spec 02/05/appendix-b vs RFC vs registry 先行；§11 ownership 环归属二义（修订件待裁） |
| D5 | 4 | method/path/label 不入 BIR、L4 约定不支持覆盖，泄漏面小；仅 `from: path/body` 携传输词法、`{ok:true}` 线缆形状写进裁决正文（RFC-0020-action-contract.md:110） |
| D6 | 4 | 六环每环稳定码＋顺序验收原文＋负例先行，是本批最强；扣分在 CEL 守卫/授权不投影零诊断（GAP-8）与 selection 语义静默（GAP-2） |

## 2. 常用需求走一遍

> 以下三个 YAML 均为**示意**声明（表达形状，非已落地 DSL 语法），场景取自语料定论级操作。

**场景 A：「作废/强制关单」——订单在 draft/pending/approved 任一非终态都要能一键作废到 cancelled（业务动作清单里的第一例）。**
理想写法（示意）：

```yaml
- name: lifecycle
  params:
    transitions:
      - { from: draft,   to: cancelled, action: void }
      - { from: pending, to: cancelled, action: void }
```

现状：**写不出来**。lifecycle.yaml:82 明文「same action name may appear on multiple edges only when 'from' is identical」；同名 action 跨不同 from 即违规，而 Contract 的 `transition.cases []{from,to,guard}` 列表形状（RFC-0020-action-contract.md:103）明明逐条容得下多 case——是 lifecycle 参数校验封死了派生面，而 RFC-0020 宣布 lifecycle transitions[] 为「唯拓扑事实源」（RFC-0020-action-contract.md:118-119）时原样继承了这条规则、未发任何修订。绕行只剩两条，都破坏模型：
- 每个源态起一个名（void_from_draft / void_from_pending…）——授权词汇表（rbac 按名匹配，RFC-0020-action-contract.md:102）与 UI 动作入口被拓扑细节复制污染，违反「一份定义」；
- 用 command＋手写 service 直写状态字段——正面撞 v1 等价硬要求「直接更新状态字段的拒绝」（F17，RFC-0020-action-contract.md:54）与 §11「CRUD update 直改 lifecycle 状态字段 → case_not_allowed」（RFC-0020-action-contract.md:492-493）。

语料反证（逐条回读，均为定论级操作）：Odoo sale.order 状态机把 cancel 与 done 并列为终态、变迁由按钮触发（odoo.md:31，OD-20）；ERPNext docstatus 三态与 Cancel 后 Amend（erpnext.md:26-28，EN-20/EN-22）；Workday BP 动作词汇单列 cancel/rescind（workday.md:34，WD-23）；SF-30 审批通过动作「改字段/发邮件/锁记录」（salesforce.md:44）。**复核更正**：原稿此处列「Salesforce Close Opportunity（salesforce.md:44）」——该行实为 SF-30 审批流程，语料全库 grep `Close|Closed Won|赢单` 零命中，该项已删；原稿「Workday Rescind 跨任意在途 BP（workday.md:14）」指到 WD-04 双时态 rescind（另义），已改指 WD-23。核心证据仍是 lifecycle.yaml:82 本身（同名 action 跨不同 from 即违规）。→ **GAP-0020-1（blocking）**。

**场景 B：「仅 VIP 且满千可申请折扣」——自定义 command＋跨 case 动作前置。**

```yaml
actions:
  - { name: apply_discount, entity: Order, kind: command,
      effects: [{ service: apply_discount, mode: sync }],
      bindings: [{ param: pct, from: body }] }
constraints:
  - { name: vip_gate, kind: precondition, on: [apply_discount],
      expression: "customer.level == 'vip' && total >= 1000" }
```

顺畅：声明 9 行、意图一望即知，正是 RFC §6 自带例形（RFC-0020-action-contract.md:252-256）；前置与校验分离也成立——「approve 时 remark 必填」走 validation＋on（RFC-0020-action-contract.md:292-296）、准入判定走 precondition，两半各一个落点，无重复声明。唯一别扭：command 必须携带 service effect（CAP-005，RFC-0020-action-contract.md:440），因此**纯声明式改字段/锁记录类动作**（SF-30 审批通过动作「改字段/发邮件/锁记录」、EN-23 变迁「可更新指定字段」）没有 assign 变体可落，只能为一次布尔赋值手写一个 Declared Service——样板与模型外扩展占比双双被人为推高。→ **GAP-0020-3（major）**。

**场景 C：「批量改派」——选中 50 条 Deal 改派给新 owner，其中 3 条已锁定不满足前置。**

```yaml
actions:
  - name: bulk_reassign
    entity: Deal
    kind: command
    effects: [{ service: reassign_owner, mode: sync }]
    bindings: [ { param: owner, from: body }, { param: deals, from: selection } ]
```

声明可写（bindings `from` 闭集含 selection，RFC-0020-action-contract.md:99；L4 集合级路由 RFC-0020-action-contract.md:151），但**执行语义空洞**：§11 六环的 case_allowed/preconditions 判定对象通篇是单条「当前状态/当前记录」（RFC-0020-action-contract.md:479-480），selection 含 N 行时——逐行判定吗？3 条失败是整单 422 还是 97 成功 3 失败？失败项在响应里如何回报？RFC 无一句规定；ring 6 只检查 selection 非空数组（RFC-0020-action-contract.md:482）。响应面被钉死为 `{ok:true}`（RFC-0020-action-contract.md:110，returns 推迟）。这不是「returns 推迟」一个数字能豁免的：**逐行判定语义本身**（六环公式在集合上的定义）从未被裁决，属规范空白而非已裁推迟。语料：SX-27 批量审核/批量发货/批量打印是 OMS 定论级操作（shopex-oms.md:42）；sc-mini 实测也只有 selection 非空 422 的负例（F11，RFC-0020-action-contract.md:48），没有部分成功用例。→ **GAP-0020-2（blocking）**。

## 3. 个性化需求走一遍

**机制 1：Epicor BPM Method/Data Directive 二分 ＋ Infor ION BOD 应答重投（补查样本，RFC 未引用系统——infor-epicor.md:43-44、infor-epicor.md:24）。**
现实需求：同一业务动作有「方法 pre/post 挂点、In-Transaction 事务内可改写数据、Standard 事务后异步不影响变迁、ConfirmBOD 失败回执重投」四形态，语料判为 sync/async 事务二分的定论级参照（appendix-b:129）。
按 RFC-0020 走：只有第一形态的一半能落——`mode` 闭集 {sync}（RFC-0020-action-contract.md:106）、effect 与主体变更同事务（RFC-0020-action-contract.md:610-613 明示本轮无自动重试）。事务后异步旁路、应答/重投**无处落**，唯一落点是裁决 8 推迟的事件半边（RFC-0020-action-contract.md:655-659：本轮 actions 产生零 Domain Event，ActionRule 无事件源可订阅）。受控扩展点方向本身正确（effects 是声明位、实现走 RFC-0019 service 三件套、不改内核），但本轮个性化的可表达性答案是「等下一版 RFC」——spec 05 §2.1 的 `on event when do` 词汇（spec05:24-41）在 v2 声明面为零。→ 计入 **GAP-0020-4（major）**，属已裁推迟的悬空，不重开裁定。

**机制 2：Medusa createExchange——换货＝退回单＋换出单＋差额三写一体的复合动作（补查样本——medusa.md:40-41）。**
按 RFC-0020 走：command × 多 effects、与主体变更同一 DB::transaction 同进退（RFC-0020-action-contract.md:105；RFC-0021 §4 同源纪律）可承载**执行**，是合格的受控扩展落点（Declared Service）。两个断点：其一，调用方必须拿到生成的 return id / difference_due 才能续作后续履约——`returns` 推迟（RFC-0020-action-contract.md:110）使跨记录复合动作的**结果投影**无落点，产物只能回 `{ok:true}`；其二，若该动作改为挂在售后 lifecycle 变迁上（更贴业务——SX-24 售后四型），§13 案例 1 同形的 enrichment sync effect 在 v2 **当前根本不执行**（transition 路径不跑 effects，RFC-0021:50、RFC-0021:145-151）——声明有效、产物为空。→ **GAP-0020-4** 连带；结果面风险登记入 owner_escalations。

**顺带核对（未成为落点问题的个性化项）：** Workday BP 动作词汇 initiate/approve/view/cancel/rescind 进权限矩阵（workday.md:34，WD-23）——Contract 名即 rbac 匹配名（RFC-0020-action-contract.md:102），可表达；ServiceNow SLA 挂计时器的暂停/升级（servicenow.md:44，SN-33）——属时间触发，与机制 1 同源于事件半边悬空清单。

## 4. 缺口清单

严重度口径照 BRIEF §6：blocking＝无法表达或语义二义真值；major＝可表达但样板/泄漏明显；minor＝打磨项。每条含：业务场景｜现状（行号）｜收敛方向（四条内核下改数据/词汇表优先）｜影响文件。已裁事项（catalog 默认、returns/idempotency 推迟、裁决 8、D-31）一律不重开，只登记裁定之后仍存在的缺口。
另核两处未成缺口的裁决点：§12 usable_in 维持单值并给出转正注册的三条件（RFC-0020-action-contract.md:510-514），本轮拒绝路径零 Service 引用与之自洽，不另立词表；§4.4 确定性派生位置与排序规则（RFC-0020-action-contract.md:156-158）满足「同语义逐字节一致」，无重开必要。

| GAP | 严重度 | 业务场景 | 现状为何不行 | 收敛方向 | 影响文件 |
|---|---|---|---|---|---|
| GAP-0020-1 | blocking | 作废/强制关单/Rescind：同一动作从多个非终态进入终态（§2 场景 A） | lifecycle.yaml:82 禁同名跨 from；RFC-0020 奉 lifecycle 为唯拓扑事实源（RFC-0020-action-contract.md:118-119）未修；绕行均违反「一份定义」或 v1 等价硬要求（F17，RFC-0020-action-contract.md:54） | 修订 lifecycle.yaml：`from` 放宽为非空状态列表（或 `from: any_non_terminal` 语法糖），Normalize 展开为 Contract `transition.cases[]` 多 case——合约形状（RFC-0020-action-contract.md:103）已支持，属**改 registry 数据**，不动编译器逻辑分支 | patterns/registry/lifecycle.yaml；RFC-0020 §4.1/§4.2 |
| GAP-0020-2 | blocking | 批量审核/发货/改派的部分成功（SX-27；§2 场景 C） | §11 公式与六环全文以单记录为判定对象（RFC-0020-action-contract.md:466-482）；selection>1 行时逐行判定、整单拒绝还是部分成功、失败项回报面——零规定＝实现自己决定（D6 静默退化） | spec 05/§11 补一段集合宿主判定语义，先定唯一真值（建议：环 3/4 逐行独立评估，拒绝集合非空则整单 422 或逐行事务，二选一写明）；per-item 结果面登记为事件/returns 批次**必裁项** | RFC-0020 §11；spec/05 |
| GAP-0020-3 | major | 审批通过时改字段/锁记录（SF-30）、变迁更新指定字段（EN-23）、锁价打标 | effects 词汇仅 {service,mode}（RFC-0020-action-contract.md:106）；command 无 service 即 CAP-005（RFC-0020-action-contract.md:440）；无声明式赋值变体，一次布尔翻转也要手写 Declared Service，推高模型外扩展占比（spec05 §3.3 的 20% 警戒线） | effects 扩判别式 union 加 `assign` 变体——与 RFC-0021 方案 A 同族同落点（其 §3.1:74-99 已开先例），不新增顶层段、不违薄 BIR | RFC-0020 §4.1；spec/05；patterns/registry |
| GAP-0020-4 | major | 事件半边悬空清单（推迟已裁，需求点名）：①审批通过后**异步**开票/发邮件、失败不影响变迁（EN-24/EP-11）；②实体事件触发跨实体规则——ActionRule `on: entity.state_changed`（OD-25/PD-24/SF-31/IN-11，八系统收敛）；③时间触发——过期报价自动关单/腐烂提醒（OD-26/PD-25/IN-14，G4）；④动作执行留痕（WD-25/SN-25/SX-31，§15 推迟）；⑤编排执行序（SN-30 魔数反面教训，spec05:39-40 Unspecified） | 裁决 8 整体推迟（RFC-0020-action-contract.md:655-659）本身不重开；但悬空清单 RFC 未逐项登记去向；且 §13 案例 1 承诺的 transition sync effect 在 v2 不执行（RFC-0021:50、RFC-0021:145-151）——**已裁"做"的 sync 半边也有死声明**，T2 存在假绿风险 | 不改裁定；在路线图执行记录逐项登记上述五需求为事件半边 RFC 输入；实现批补齐 transition 执行 effects（RFC-0021 §8 已列影响面）并以 RC-02 类 T2 正例钉住 | RFC-0020 §13/§15；templates/laravel/overlays/controller.php.jet；路线图执行记录 |
| GAP-0020-5 | major | 中文按钮文案「作废/审批」的显示名与本地化（动作命名空间与本地化维度） | label 禁入 BIR（RFC-0020-action-contract.md:139-140）→ 归 PS；但 PS view.actions 未交付（F20，RFC-0020-action-contract.md:391-393），S5b-B 默认动作入口无名称来源，渲染只能回退裸 snake_case；而 RFC-0007 i18n key 表行 10 明示 `<viewID>.actions.<id>.label`「不产出、不预留号位」（RFC-0007:257）——**三方各推给下一棒，链路无唯一落点**（entity 有 `label:` 而 action 无，还不对称） | PS 批次把「动作默认显示名」登记为生产坐标（Contract 提供派生 name，PS 提供 label，i18n key 表行 10 随之转正）；词汇表级改动，不加编译分支 | RFC-0020 §4.2/§9；RFC-0007 §5 表；PS（S6a） |
| GAP-0020-6 | minor | 规范使用者现在读 spec 会读到与 accepted RFC 相反的口径 | accepted 9 天（2026-10-09→10-18）：spec 02:222/226 仍写 kind 闭集无 precondition、「待 Level 3」；spec 05:158-159 仍是旧 ACT-001/002；appendix-b:20 G2 仍 pending、spec/appendix-b-open-decisions.md:133「不属于当前规范」；而 registry crud.yaml:22-37 已先行写入 RFC 语义——registry 跑在 spec 前，三份真值并存且 §14 修订批**无派发期限** | spec impact 批限期派发（RFC-0017 纪律只管"不顺手做"，不管"悬多久"）；appendix-b G2 行加「声明半边已由 RFC-0020 关闭、事件半边仍开放」注记 | spec/02、spec/05、spec/appendix-b；code-mapping.md |
| GAP-0020-7 | minor | 同一「引用 lifecycle/动作符号」两种参数形状并存 | Constraint `on: [approve]` 裸名列表（RFC-0020-action-contract.md:247、RFC-0020-action-contract.md:290）与 RFC-0013 钉子 `on: {kind: state\|transition\|action, name, entity?}`（RFC-0013:171-190，且「MUST NOT 私造参数语法」，RFC-0013:190）各一套；RFC-0013 仍 draft，`on:` 的解析域也不同（Contract 词汇 vs lifecycle 词汇） | spec impact 批一词一形：把 `on:` 声明为钉子的 name-only 简形并写入 spec 03 §3.1，或修订 RFC-0013 承认简形 | RFC-0020 §6/§7；RFC-0013 §6.2；spec/03 |
| GAP-0020-8 | minor | CEL 守卫下的按钮态漂移（前端可点、后端 422） | 「UI 可见＝可投影部分」明文：EXPR-PROJ-002 只覆盖 CEL **前置**的降级通告，CEL 守卫（ring 5）与 authorization 不投影且**零诊断**（RFC-0020-action-contract.md:484-486）——作者与前端无法预知该入口在服务端会拒 | 把 EXPR-PROJ-002 文案语义泛化为「不可投影拒绝项」降级通告（含 CEL 守卫），改诊断口径即可，不加编译器分支 | RFC-0020 §6/§11；spec/04 诊断表 |

收敛次序建议（不新增裁决，只排依赖）：GAP-1 与 GAP-3 属**声明面词汇表/registry 修订**，可并入 §14 的 spec impact 批一次派发；GAP-2 必须先于任何批量场景进 acceptance——否则负例会把错误语义钉死，重演 ownership 环修订件的翻转成本；GAP-4/5 分别归事件半边与 PS 批次；GAP-6 是其余各条的前置：spec 修订不落，后五条的落点文本无处可写。

## 5. 与相邻 RFC 的关系

仅陈述 front matter 已登记的交叠，**不裁决**：

- **伴随修订件（RFC-0020-revision-ownership-ring.md）**：§11 环表把 ownership 同时列进 ring 1（∩→403，RFC-0020-action-contract.md:477）与 ring 5（ownership_deny 结构化守卫→422，RFC-0020-action-contract.md:481），修订件判定为规范内部矛盾并给出 A（身份半边上移 ring1）/B（明文归 ring5）两案；修订件自身第 3 行仍标「提案（待 owner 裁决）」，而方案 A 已由 b18c741 落进实现（越权转 403，场景 500_ring5→500_ring1），台账无裁决条目。修订件 RFC-0020-revision-ownership-ring.md:81-92 记录的 95 项基线当时钉住 422；该场景已被 b18c741 改写为 403，95 checks／T2 13 的规模基线不变（b18c741 自测）。本审查不裁决归属，只登记：**裁决未回写前，「越权是 403 还是 422」在本 RFC 内仍是二义真值**（D4 主证据）。
- **RFC-0001**：ring 1 的三段合取（rbac ∩ ownership ∩ field-security，RFC-0020-action-contract.md:102）与 RFC-0001 §6.1「allowed_grants ⇔ ∨_i P_i」及其单调性 MUST（RFC-0001:144-148）、§4.A「ownership 是 OR 中的一个 grant 源」（RFC-0001:62-72）、§5（RFC-0001:114）共用 authorization/ownership 词面、互不引用；RFC-0001 §6.4（RFC-0001:171-173）明文「默认代数适用于声明的每个 op…update/delete MUST 仍服从单调 OR」⇒ 不是「两边都未言」，而是**两边明文不同**（合取 vs 单调 OR），即 CONFLICTS-actions.md:62 CONF-A-26 已裁方向。
- **RFC-0012**：授权谓词子集明文把「lifecycle 守卫」划给完整 Expression（RFC-0012:109），与 RFC-0020 §12 拒绝 precondition 引入 Service 的分层（RFC-0020-action-contract.md:502-505）方向一致，无冲突；登记为一致性核对。
- **RFC-0016**：Contract 身份（subject,name）与 endpoint 身份键 (resource, path) 分属两层真值；EndpointCap.Actions 虽降为派生兼容字段（RFC-0020-action-contract.md:160-163），rbac 的 actionVocabulary 目前仍从**全部 endpoint 的 actions** 汇入校验（RFC-0016:467）——词汇表真源与 §4.4 的主张暂存双线，未裁决。
- **RFC-0013**：`on:` 形状双标（GAP-0020-7）；其生命周期钉子五消费点清单未含 Constraint `on:`。
- **RFC-0021**：§13 案例 1 的 transition sync effect 与其 F9「v2 transition 路径全程不执行 effects」直接相抵（GAP-0020-4）；其 effects 判别式 union 形状（RFC-0021 §3.1）是 GAP-0020-3 建议收敛方向的同族先例。
- **RFC-0019**：前置依赖成立——service/export 三件套 accepted，本 RFC §4.4 关闭了 RFC-0019 §3 明文留给 S5b 的开放项（`EntityCapabilities.Services` 不加字段，RFC-0020-action-contract.md:162-163）；export 派生 `kind: export` 合约复用其 accepted 语义，无口径冲突，登记为一致性核对。
- **RFC-0007**：动作显示名落点互踢（GAP-0020-5；RFC-0007:257 行 10 不产出）。
- **RFC-0004**：边界自洽——workflow 不入库、副作用只从 actions/effects 进入（RFC-0004 §3.1/§3.2）与 RFC-0020 §12 的「副作用只从 Action effect 进入」同调；其 ActionRule 依赖与 G2 事件半边同批悬空，一并计入 GAP-0020-4 清单。

已裁未重开清单（供汇总轮核对）：Q1 catalog 默认 5 动词全开、Q2 BIR 维持 0.2、Q3 六码独立成族、Q4 ACT-001/002 重定义、Q5 切片落点、Q6 CAP 改判（00-decision-rfc0020-review-2026-10-09.md）；RFC-0021 D-31 command 宿主重放接受并推迟；裁决 8 事件半边整体推迟。

## 6. 第三方复核记录（2026-10-18 核实轮）

复核人：verify-g12 · 基线提交 4fbfcf5 · 复核条目 24（front matter a=10 / 缺口 b=8 / 抽样 c=6）

| # | 条目 | 原报告结论 | 复核判定 | 证据 | 处置 |
|---|---|---|---|---|---|
| 1 | claim#1 修订件 ownership 环归属 | 环表两处 ownership，A/B 待裁 | 成立（行号与原文相符；状态需补注） | action-contract:477 与 :481 原文；修订件:14-26、:51-74 | 论断不改；`with` 括注补「b18c741 已落地实现侧、修订件第 3 行仍待裁」 |
| 2 | claim#2 RFC-0001 组合代数 | 合取 vs 单调 OR | 成立 | RFC-0001:144-148（§6.1 `allowed_grants ⇔ ∨_i P_i`）、:62-72（§4.A）、:114（§5） | 已改行号：原（:64-72、:114）不指 §6.1 |
| 3 | claim#3 RFC-0016 身份键 | (resource,path)、actions stable union、PAT-003 汇入 | 成立 | RFC-0016:259-266、:467 | 已改写法（补文件名） |
| 4 | claim#4 RFC-0013 钉子形状 | `on:` 裸名 vs 钉子 MUST | 成立 | RFC-0013:78、:171-190、:190「MUST NOT 私造参数语法」 | 已改写法 |
| 5 | claim#5 spec 02/05/appendix-b 三真值 | spec02:226、spec05:158-159、appx:20/:133 | 成立 | spec/02:222/:226、spec/05:158-159、appendix-b:20/:133 逐行核对一致 | 已改写法 |
| 6 | claim#6 RFC-0021 transition 不执行 effects | 案例 1 是死声明 | 成立 | RFC-0021:50（F9）、:145-151（实现批硬约束） | 无改动 |
| 7 | claim#7 RFC-0007 i18n 行 10 | 不产出、不预留号位 | 成立 | RFC-0007:257（表行 10） | 无改动 |
| 8 | esc#1 环归属「待 owner 裁决」 | 请尽快裁决 | 部分成立 | b18c741 已把身份半边落成 403；`DECISION-JOURNAL.md` 对 403/方案 A 零命中；S3D-PROGRESS.md:291-295 仍「待你裁决」 | 已改述为「台账出现裁决条目前」并注明落地依据 |
| 9 | esc#2 returns/idempotency 推迟 | 不推翻只提风险 | 成立 | action-contract:109-110、:655-659 | 无改动 |
| 10 | esc#3 事件半边推迟（裁决 8） | 已裁、不重开 | 成立 | action-contract:655-659、appendix-b:20 | 无改动 |
| 11 | GAP-0020-1 blocking 多源态 transition | 无法声明 | 成立（严重度保留） | lifecycle.yaml:82 全文禁「同名跨不同 from」；语料 4 例中 1 例不成立、1 例指错 | 已改行号（:117-118→:118-119，正文 2 处）；删虚构语料、改指 WD-23；severity 不变 |
| 12 | GAP-0020-2 blocking selection 语义 | 六环无集合定义 | 成立 | action-contract:466-482 每环均以单记录/当前状态为对象；:482 ring 6 只查非空数组 | 无改动 |
| 13 | GAP-0020-3 major 无 assign 变体 | effects 仅 {service,mode} | 成立 | action-contract:106、:440；codes.go CAP-005 现含 accumulate，仍无 assign | 无改动 |
| 14 | GAP-0020-4 major 事件半边悬空 | 已裁推迟＋死声明 | 成立 | action-contract:655-659；RFC-0021:145-151 | 已改路径 templates/laravel.v2→templates/laravel |
| 15 | GAP-0020-5 major 动作显示名 | 三方互踢 | 成立 | action-contract:139-140、:391-393；RFC-0007:257 | 无改动 |
| 16 | GAP-0020-6 minor spec 未吸收 | 三份真值、无派发期限 | 成立 | spec/02:222/:226、spec/05:225-229、appendix-b:20/:133、crud.yaml:22-37 | 无改动 |
| 17 | GAP-0020-7 minor `on:` 双形状 | 一词两形 | 成立 | action-contract:247、:290；RFC-0013:171-190 | 已转义表内裸竖线（`state\|transition\|action`），否则该行被吞两列 |
| 18 | GAP-0020-8 minor 投影零诊断 | CEL 守卫/authorization 不投影 | 成立 | action-contract:484-486 | 无改动 |
| 19 | 抽样：唯拓扑事实源行号 | :117-118 | 部分成立 | action-contract:118 才是「transition…唯拓扑事实源」，:119 续行 | 已改行号（2 处） |
| 20 | 抽样：§5「读侧 OR 与写侧 ∩ 两边都未言」 | 都不言 | 不成立 | RFC-0001 §6.4:171-173 明文「默认代数适用于声明的每个 op…update/delete MUST 仍服从单调 OR」 | 已改论断为「两边明文不同」 |
| 21 | 抽样：§5「现行 95 项基线钉住 422」 | 现行 | 不成立（已过期） | 场景已改名 500_ring1_authorization_denied_ownership.yaml 并钉 403（:1-16）；b18c741 自测 checks 95／T2 13 未变 | 已改论断 |
| 22 | 抽样：场景 A 语料 4 例 | 4 条语料反证 | 部分成立 | 语料全库 grep Close/Closed Won/赢单 零命中（salesforce.md:44 实为 SF-30）；workday.md:14 为 WD-04 双时态 rescind（另义），BP 动作词在 :34 WD-23 | 已删 1 例、改指 1 例 |
| 23 | 抽样：D5「`{ok:true}` 写进裁决正文」 | 技术泄漏 | 成立 | action-contract:110 | 无改动 |
| 24 | 抽样：场景 C L4 集合级路由 | 集合级端点 | 成立 | action-contract:151 | 无改动 |

本节小结：成立 18 / 部分成立 4 / 不成立 2；verdict 保持 pass-with-gaps，理由：两处不成立只涉及行号与过期表述，blocking（GAP-0020-1/2）与缺口结构未被推翻。

<!-- reviewer-isolated: 本报告结论只对本 RFC 负责，跨份裁决交给汇总轮 -->
