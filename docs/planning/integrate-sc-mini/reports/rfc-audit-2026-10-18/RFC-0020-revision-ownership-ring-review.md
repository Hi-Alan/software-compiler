---
audit: rfc-audit-2026-10-18
rfc: RFC-0020-revision-ownership-ring
title: "RFC-0020 修订提案：ownership 的环归属"
status_in_index: "未单列（docs/rfcs/README.md:86-96 定为伴随文档，docs/rfcs/README.md:93；文件自身 RFC-0020-revision-ownership-ring.md:3 写「提案（待 owner 裁决）」）"
verdict: conflicts
scores: {D1: 2, D2: 4, D3: 2, D4: 1, D5: 3, D6: 3}
blocking_gaps: [GAP-0020R-1, GAP-0020R-2]
corpus_checked: [corpus/systems/salesforce.md, corpus/systems/servicenow.md, corpus/systems/workday.md, corpus/systems/odoo.md, corpus/systems/erpnext.md, corpus/systems/dolibarr.md, corpus/systems/pipedrive.md]
spec_checked: [spec/03-patterns.md#3.2.1, spec/level-2-profile.md#authorization-formula, spec/05-actions-and-capabilities.md#225-229, spec/02-kernel.md#2.6, patterns/registry/ownership.yaml, patterns/registry/crud.yaml, patterns/registry/assignment.yaml, patterns/registry/rbac.yaml, patterns/registry/audit-log.yaml]
cross_cutting_claims:
  - with: RFC-0020-action-contract.md
    topic: ownership 在判定六环中的归属（本体是否已按修订件同步）
    this_rfc_says: "§4 方案 A：「ownership 的存在性与身份**都在 ring 1**」，ring 5 的 `ownership_deny` 移除或降为空操作（RFC-0020-revision-ownership-ring.md:53-58）；RFC-0020-revision-ownership-ring.md:7-8 承诺「裁决通过后再落 `RFC-0020` 的勘误节」"
    other_says: "本体 §11:477 仍写 ring1「rbac ∩ ownership ∩ field-security」→403、RFC-0020-action-contract.md:481 仍写 ring5「结构化守卫（terminal/**ownership**）」→422；§4.1:104 `guards` 行仍列「terminal_state_deny / ownership_deny」两族；F2:39 同口径；全文 grep「勘误」零命中"
    kind: duplicate-definition
  - with: spec/03-patterns.md §3.2.1 · spec/level-2-profile.md:94-101
    topic: ring 1 三段合取的算子（∩ vs 单调 OR）
    this_rfc_says: "沿本体口径把 ownership 完整放进 ring 1 的**合取**（RFC-0020-revision-ownership-ring.md:18 表格、RFC-0020-revision-ownership-ring-review.md:53-58），未定义析取槽"
    other_says: "spec/03:113 `allowed_grants(op,r,u) ⇔ ∨_i P_i`、spec/03-patterns.md:125 MUST「新增 grant MUST NOT 使 allowed_grants 从 true→false」；level-2-profile:94-96 `effective = lifecycle_allows AND rbac_object_allows AND (ownership_grant OR rbac_wide_grant)`、spec/level-2-profile.md:100-101「Grant composition is monotone OR」"
    kind: duplicate-definition
  - with: RFC-0001
    topic: ownership 作为 grant 源的组合位置
    this_rfc_says: "越权＝ring 1 的 authorization conjunct，失败即 403（RFC-0020-revision-ownership-ring.md:40-47、RFC-0020-revision-ownership-ring-review.md:57-58）"
    other_says: "§4:69「ownership 若声明，则作为 OR 中的一个 grant 源」；§4B:79-90「Global AND of rule groups（Odoo 风格）」明确**不作为 Level 2 默认**"
    kind: boundary-overlap
  - with: RFC-0002 · RFC-0009
    topic: 归属与传播/实例级共享的叠加挂点
    this_rfc_says: "修订件通篇只处理「ownership 在哪一环」，无共享/传导槽位（RFC-0020-revision-ownership-ring.md:14-19、RFC-0020-revision-ownership-ring-review.md:51-58）"
    other_says: "RFC-0002:115 的 OR 集含 `org-scope ∨ sharing ∨ permission-propagation ∨ rbac-wide`；RFC-0009:19「解析谓词沿 RFC-0001 单调 OR 与其他权限源合并」"
    kind: boundary-overlap
  - with: RFC-0013
    topic: 属主谓词形状（User / Group / 集合）
    this_rfc_says: "身份半边＝「owner 是否等于当前主体」单点等值（RFC-0020-revision-ownership-ring.md:28-34、RFC-0020-revision-ownership-ring-review.md:54）"
    other_says: "§主体与退化码 RFC-0013:201「ownership `target` 与 sharing `subject` 支持组主体（授权谓词形状 `field == current_user ∨ current_user ∈ field`）」"
    kind: terminology-drift
  - with: RFC-0005
    topic: 「ownership / 属主」一词的两处所指
    this_rfc_says: "全文指记录属主槽（owner 字段）的判定归属（RFC-0020-revision-ownership-ring.md:1、RFC-0020-revision-ownership-ring-review.md:12-22）"
    other_says: "§6:132「X3（ownership 是否 Kernel 内建）不在范围。记录 Owner 公理与**关系属主强度**正交」——同词在 RFC-0005 指 relation 的 `ownership_strength` 位"
    kind: terminology-drift
  - with: patterns/registry/ownership.yaml · patterns/registry/crud.yaml
    topic: ring 1「动作名匹配」与属主谓词的词汇空间
    this_rfc_says: "ring 1 判「存在性半边 + 身份半边」，未声明 target 形状与动作名空间（RFC-0020-revision-ownership-ring.md:28-34、RFC-0020-revision-ownership-ring-review.md:53-58）"
    other_says: "ownership.yaml:41-44 `target: User|Group`（Group 谓词＝`CurrentSubject in group_members(owner_field)`）、ownership.yaml:24 默认动作 `[read, update, delete]`；本体 §4.1:98 kind 闭集是 8 值含 `list`/`get`（权限侧把 list/get 折叠为 read，internal/pattern/merge.go:621-623）"
    kind: duplicate-definition
  - with: spec/05-actions-and-capabilities.md · spec/appendix-b-open-decisions.md
    topic: 修订件所改的那条 MUST 在权威链与开放决策台账里有无承接位
    this_rfc_says: "§6 影响面清单把落点全部列在 RFC 文本、Go 渲染器注释、生成模板与 conformance 四处（RFC-0020-revision-ownership-ring.md:117-126），未列任何 `spec/` 文件与开放决策台账"
    other_says: "spec/05:225-229 的五行 Action 相关能力仍 **Unspecified**（spec/05:230-231 为 MUST）、全文 grep `authorization_denied`/`guard_failed`/`ownership` 零命中，spec/05-actions-and-capabilities.md:158-159 的 `ACT-001`（未知 EventName）/`ACT-002`（编排冲突 待定义）仍是 RFC-0020 §10 要重定义前的旧语义；appendix-b:20 G2 仍标 pending（P0）、§3 结尾 spec/appendix-b-open-decisions.md:133「不属于当前规范」⇒ 修订件动的这条 MUST 在权威链第 2 层与开放决策台账里都没有承接位"
    kind: ordering-conflict
  - with: docs/rfcs/README.md · RFC-0020-action-contract.md §14
    topic: 改写环表文字的「派发位」由谁承载
    this_rfc_says: "以 §11 环表为「唯一依据」直接改写该行文字，并把同步范围限于「`SixRingSpec` 与生成模板的 `GATE` 常量**注释**」（RFC-0020-revision-ownership-ring.md:61、RFC-0020-revision-ownership-ring-review.md:94-107）"
    other_says: "README:91-92 规定伴随文档只声明用途/性质、不声明生命周期状态，docs/rfcs/README.md:96 要求「裁决通过后以**勘误节**形式落回正文」；本体 §14 修订派发表 RFC-0020-action-contract.md:622-630 的七行（spec/02 §2.6、spec/05 §5、spec/04、crud.yaml、search.yaml、code-mapping.md、RFC-0019 §8）里没有 §11 环表这一行 ⇒ 这一行改动既无勘误节落点、也不在获批后统一派发的清单内"
    kind: ordering-conflict
  - with: 同轮审查报告（RFC-0020-review.md · CONFLICTS-actions.md · OWNER-DECISIONS.md）
    topic: 本修订件是「待裁决」还是「已裁决并已实施」
    this_rfc_says: "仓库现状：方案 A 已由 `b18c741` 落地（commit message 自述「owner 裁决采纳方案 A」；无台账条目；conformance 场景已改名为 `500_ring1_authorization_denied_ownership.yaml`，其 conformance/extensions/actions.x6/scenarios/500_ring1_authorization_denied_ownership.yaml:2 注「ownership-ring decision A」；闸门注释 templates/laravel/overlays/action_controller.php.jet:267-281、ring 5 空操作 templates/laravel/overlays/action_controller.php.jet:383-406；S3D-PROGRESS.md:312、§6.1 S3D-PROGRESS.md:318-326「M1 10/10，RB-02 转绿 403」）"
    other_says: "RFC-0020-review.md:12「（伴随修订件，待 owner 裁决）」、RFC-0020-review.md:48「在 owner 拍板前…请尽快裁决」；CONFLICTS-actions.md:61 CONF-A-25「实现已选一支…实测 422」「需 owner」、CONFLICTS-actions.md:121 第 9 条同判；OWNER-DECISIONS.md:202 D-28 原文仍列 A/B，OWNER-DECISIONS.md:235 已加「状态过期」采信注记"
    kind: ordering-conflict
owner_escalations:
  - "方案 A/B 的选择**不重开**（方案 A 已由 `b18c741` 落地；裁决仅见 commit message 与实施报告自述，DECISION-JOURNAL 无条目）。需 owner 拍的是落点：裁决只存在于 commit message 与 S3D-PROGRESS，规范文本零回写（本体 §11/§4.1 未改、修订件 RFC-0020-revision-ownership-ring.md:3 状态未改、README:70 台账无注记）。自决不了的原因：勘误节与 spec/05 阶段 B 吸收属批次派发权（RFC-0017 纪律、README:42 权威顺序），审查者无权代派。"
  - "ring 1 是合取式（本体 RFC-0020-action-contract.md:477、修订件 RFC-0020-revision-ownership-ring.md:53-58）还是「析取槽 + 合取槽」（spec/03:113-125、level-2-profile:94-96、level-2-profile:100-101）触及 CONF-A-26（已裁方向：本体 RFC-0020-action-contract.md:102 丢了 OR 逃生支）与 CONF-P-2（是否新增第四槽，权限簇已 escalate）。不重裁，只提风险：修订件是**唯一直接改写 ring 1 文本**的载体，它改写了位置却没改写算子，sharing/org-scope 一旦排期，ring 1 就是断裂点。"
  - "归属变更留痕依赖的「审计」被裁决 8 整体推迟（本体 RFC-0020-action-contract.md:655-656），audit-log registry 仍 proposal-draft/unspecified（audit-log.yaml:6-7）。不推翻裁定，只提风险：ownership 的 handover 语义（ownership.yaml:62-65）与转办授权都明文把审计当承接方，承接方缺位 ⇒ 本修订件落完后，「谁把归属从 A 改成 B」在生产里仍不可回答。"
evidence_confidence: high
verified: {by: verify-g12, at: "2026-10-18", baseline: 4fbfcf5, claims_checked: 22, corrected: 20, verdict_changed: false}
---
# RFC-0020 修订件审查 · ownership 的环归属

## 1. 一句话结论

这份修订件对**它自己那一个问题**（越权访问该回 403 还是 422）论证干净、代价摊开、锚点实跑，质量在本批文档里属上乘；但它承诺的收口从未发生：方案 A 已由 `b18c741` 落进实现（commit message 自述 owner 裁决，无台账条目）与 conformance，而本体 §11:477/481、§4.1:104、F2:39 一字未改，修订件自身 RFC-0020-revision-ownership-ring.md:3 还写着「提案（待 owner 裁决）」，spec 层对六环零覆盖（spec/05:225-229、README:70「accepted 未吸收」）⇒ **同一条 ownership 判定当前有三份文本真值互斥**（本体 / 修订件 / 实现+conformance），投产判断为 `conflicts`。第二个卡点与「归属」这一域的真实业务需求有关：修订件把 ownership 的「存在性＋身份」两句都并进 ring 1 的合取（RFC-0020-revision-ownership-ring.md:53-58），于是组属主（SF-06、SN-32）、多属主（DL-33）、非属主的合法转办（SN-32 自动派单）这三类高频场景在判定层无处安放，而它的影响面清单（RFC-0020-revision-ownership-ring.md:117-126）既已过期又漏掉 gin 这一整个 target。

三个卡点（结论级，细节在 §4）：

1. **二义真值未收口**——本体与修订件对「ownership 属哪一环」互斥并存，且裁定只活在 commit message 里（GAP-0020R-1，blocking）；
2. **归属域的真实需求没被这份修订件接住**——组属主声明得出跑不通且零诊断（GAP-0020R-2，blocking）、非属主转办无最短写法（GAP-0020R-3）；
3. **修订件自己的落点已过期**——文件路径、conformance 场景名、95-check 基线全部指向方案 A 之前的世界，下一位实施者按 RFC-0020-revision-ownership-ring.md:117-126 施工会走空（GAP-0020R-4）。

六维评分依据（BRIEF §4，逐条行号）：
| 维 | 分 | 证据 |
|---|---|---|
| D1 | 2 | 只覆盖「越权码」一条高频场景（RFC-0020-revision-ownership-ring.md:40-47）；转办/交接、组属主、归属审计在本文件内**零提及**（全文 RFC-0020-revision-ownership-ring.md:1-133） |
| D2 | 4 | 133 行讲完一件事：重叠事实表（RFC-0020-revision-ownership-ring.md:16-19）→ 实现如何切（RFC-0020-revision-ownership-ring.md:26-36）→ 为何是缺陷（RFC-0020-revision-ownership-ring.md:40-47）→ A/B 各带代价（RFC-0020-revision-ownership-ring.md:51-74）→ 基线锚点（RFC-0020-revision-ownership-ring.md:94-107）；无重复样板 |
| D3 | 2 | 未开任何扩展点：A/B 都是把同一判定在既有两行间搬家（RFC-0020-revision-ownership-ring.md:53-58、RFC-0020-revision-ownership-ring-review.md:68-72），既没有为「非属主的合法写」也没有为「集合属主谓词」留声明位 |
| D4 | 1 | ≥3 处真值且口径不同：本体 §11:477/481＋§4.1:104 vs 修订件 RFC-0020-revision-ownership-ring.md:53-58 vs 实现/闸门注释 templates/laravel/overlays/action_controller.php.jet:267-281＋conformance 场景文件；修订件 RFC-0020-revision-ownership-ring.md:7-8 承诺的勘误节未落地 |
| D5 | 3 | 判定环归属本身是业务语义（RFC-0020-revision-ownership-ring.md:76-77 的论证成立）；但正文把模板文件名/行号、`git mv` 场景改名等实现细节写进 RFC 层（RFC-0020-revision-ownership-ring.md:61-66、RFC-0020-revision-ownership-ring-review.md:85-92、RFC-0020-revision-ownership-ring-review.md:117-126），一份定义的技术泄漏面随之扩大 |
| D6 | 3 | 强处：越权码可被客户端区分（RFC-0020-revision-ownership-ring.md:42-43）、基线 95 checks 作差分起点（RFC-0020-revision-ownership-ring.md:94-107）、要求同批改 conformance 不许「永久红」（RFC-0020-revision-ownership-ring.md:61-66、RFC-0020-revision-ownership-ring-review.md:90-92）。弱处：`ownership_deny` 降为空操作后无任何诊断区分「已声明但由别处执行」与「已声明且被跳过」（RFC-0020-revision-ownership-ring.md:55-56），组属主谓词不执行且零诊断 |

## 2. 常用需求走一遍

本域高频场景 = 「记录有属主，非属主不能动」及其三个日常变体。以下声明为**示意**形状（语法以本体 §4.2 与 registry 词条为准）。

**S1 销售只能改自己的报价，改他人的被拒**（修订件的正题，`shared/acceptance/led-erp-m1.yaml:54-64` RB-02 断言 403）

```yaml
- name: Quotation
  fields: [ { name: owner, type: principal }, { name: quote_no, type: string } ]
  patterns:
    - { name: crud }
    - { name: ownership, params: { field: owner } }
```

声明 4 行即得，顺畅。不顺畅的是**读它的结果**：作者要回答「越权回什么码」，必须同时读本体 §11（ownership 两处并存，RFC-0020-action-contract.md:477/RFC-0020-action-contract.md:481）、修订件 §4（A/B 文内未选，RFC-0020-revision-ownership-ring.md:51-74）、闸门注释与 conformance 场景（已按 A＝403）。⇒ **GAP-0020R-1**。

**S2 主管把销售 A 的报价转办给销售 B**

按修订件落地后的 ring 1，非属主的任何写入都在合取的第二段被拒（RFC-0020-revision-ownership-ring.md:54-55「存在性与身份都在 ring 1」；实现 templates/laravel/overlays/action_controller.php.jet:293-305），唯一逃生是 `all_within_tenant` 宽授予（templates/laravel/overlays/action_controller.php.jet:274-276、templates/laravel/overlays/action_controller.php.jet:300；rbac.yaml:55），代价是该动作在整租户放开。若改用专用 `reassign` 动作：command 必须绑 service（本体 RFC-0020-action-contract.md:440 CAP-005、RFC-0020-action-contract.md:129-131），即「只改属主槽」这一个语义也要写一份服务实现；`assignment` Pattern 的 `mode: reassign_owner`（assignment.yaml:24、assignment.yaml:206）才是正确形状，但它 status 为 proposal-draft/unspecified（assignment.yaml:6-7）且 `generates_crud_actions: false`（assignment.yaml:222），无现行力。⇒ 无最短写法。GAP-0020R-3。

**S3 工单归属支持组，组成员都能处理**（SF-06 队列属主 salesforce.md:16；SN-32 组受派 servicenow.md:43）

```yaml
- { name: ownership, params: { field: team, target: Group, actions: [read, update] } }
```

registry 有声明位（ownership.yaml:41-44 给出谓词 `CurrentSubject in group_members(owner_field)`；docs/patterns/ownership.md:64、docs/patterns/ownership.md:77 参数决议表同形），编译也携带（internal/tir/endpoint.go:259-263、internal/capir/types.go:521），但闸门只填 `Roles/WideRoles/OwnershipField`（internal/render/v2/context_actions.go:353-375），谓词是标量等值 `(string)$owner !== subjectId`（templates/laravel/overlays/action_controller.php.jet:301），gin 同样标量比较（templates/gin/overlays/handler.go.jet:85）⇒ 组属主记录一律 403，且 declared-but-unexecuted 探针不覆盖它（internal/lower/lower.go:512-540 清单里只有 approval freeze / storage encryption / attachment limits）。修订件 RFC-0020-revision-ownership-ring.md:54 的「完整」断言因此不成立。⇒ **GAP-0020R-2（blocking）**。

## 3. 个性化需求走一遍

**P1 多属主：一个客户可有多个负责销售**（corpus/systems/dolibarr.md:41 DL-33「`llx_societe_commerciaux` 多对多，客户可有多个负责销售」，该条自己写明「Pattern 参数需覆盖」）与 **可见范围按属主所在组、组可嵌套**（corpus/systems/pipedrive.md:37 PD-31）。

修订件给出的判定形状是「单槽标量 == 主体」（RFC-0020-revision-ownership-ring.md:28-34、RFC-0020-revision-ownership-ring-review.md:54），集合属主需要的是「主体 ∈ 属主集合」。可扩充点确实存在且唯一：ownership `target` 参数＋docs/patterns/ownership.md 的谓词二分支；但修订件作为**改写 ring 1 判定内容的文档**没有为它留一句，RFC-0013:201 已经给出统一形状（`field == current_user ∨ current_user ∈ field`）却无人引用。落点：registry 词条（ownership.yaml 的谓词形状）＋把未执行的 target 形状纳入既有 KERN-017 探针清单（改数据，不加编译器分支，内核第四条）。

**P2 实例级例外授权叠加在归属之上**：SF-23 手工共享 / Apex-managed sharing（salesforce.md:36，该条正是 corpus 里的 Gap 行）与 SF-22 共享规则两型（corpus/systems/salesforce.md:35）；对应已 accepted 的 RFC-0009:19「沿 RFC-0001 单调 OR 与其他权限源合并」。

修订件落地后的 ring 1 结构是 rbac ∧ ownership ∧（宽授予覆盖）（模板 templates/laravel/overlays/action_controller.php.jet:282-307），**没有析取槽**：共享给我、但不是属主的记录，其 update 仍在 ring 1 得 403。规范层的算子真值在 spec/03:113-125 与 level-2-profile:94-96（`AND (ownership_grant OR rbac_wide_grant)`）、level-2-profile:100-101（monotone OR），二者与修订件沿用的合取式并不同构。这属于 CONF-A-26/CONF-P-2 已登记的算子问题，本审查不裁决，只登记：**修订件是这条 MUST 最直接的改写载体，却只搬家、没换算子**。落点：勘误节改写 §11 ring 1 行时按 Profile 形状给出析取槽（文本级，零编译改动）。

## 4. 缺口清单

| ID | 严重度 | 业务场景 | 现状为何不行（行号） | 四条内核下的收敛方向（优先改数据/模板/词汇表） | 影响的 spec/pattern/registry 文件 |
|---|---|---|---|---|---|
| GAP-0020R-1 | **blocking** | 任何新会话/第三方读 RFC 判断「越权改他人记录回什么码」，并据此写负例与客户端分支 | 修订件 RFC-0020-revision-ownership-ring.md:7-8 承诺「裁决通过后再落 `RFC-0020` 的勘误节」，`b18c741` 已裁已实施，本体 §11:477/481、§4.1:104、F2:39 未改（grep「勘误」零命中），修订件自身 RFC-0020-revision-ownership-ring.md:3 仍是「待 owner 裁决」；spec 层未吸收（README:70、spec/05:225-229）⇒ 三份真值，权威链第 2 层空缺（内核第二条，默认判错） | 单点收口：本体只留一份环表——按已裁方案 A 一次性改写 §11 ring1/ring5 两行＋§4.1 guards 行＋F2，同批把修订件状态行改为「已裁决 A／已落地 `b18c741`／正文以本体 §11 为准」，README:70 台账加一行注记（⛔ 不是新增 Index 行——伴随文档不单列索引是 owner 已裁，DECISION-JOURNAL.md:476-479，本审查不重开）；修订件此后只作裁决记录，不再承载规范文字 | docs/rfcs/RFC-0020-action-contract.md（§11、§4.1、§2 F2）、docs/rfcs/RFC-0020-revision-ownership-ring.md:3、docs/rfcs/README.md:70、spec/05-actions-and-capabilities.md §4.2（阶段 B 吸收批） |
| GAP-0020R-2 | **blocking** | 工单/报价归属支持组或队列，组成员处理之（SF-06、SN-32）；一个客户多负责销售（DL-33） | 修订件 RFC-0020-revision-ownership-ring.md:54 断言 ring 1 承载 ownership 全部两半，实际身份半边只有 User 标量等值：谓词在模板 templates/laravel/overlays/action_controller.php.jet:293-305（`(string)$owner !== subjectId`，templates/laravel/overlays/action_controller.php.jet:301）与 gin handler.go:85；`target: Group`（ownership.yaml:41-44、docs/patterns/ownership.md:64、docs/patterns/ownership.md:77）编译携带（tir/endpoint.go:259-263）却无消费者，KERN-017 探针清单不含（internal/lower/lower.go:512-540）；conformance 13 个场景无一含组属主（实测 scenarios/ 目录）⇒ 该形状**声明得出、跑不通、且不报错** | 先改数据：把未执行的 `target: Group` 纳入既有 declared-but-unexecuted 探针（同 approval freeze 形态，一条清单条目）；谓词形状一词归 RFC-0013:201 的统一形状并进 ownership registry；闸门侧不做新增 if，而是消费已携带的 `Endpoint.OwnershipTarget`；补一条组属主 T2 负例钉住语义 | patterns/registry/ownership.yaml、docs/patterns/ownership.md、docs/rfcs/RFC-0013（§主体词汇）、internal/lower/lower.go、internal/render/v2/context_actions.go、conformance/extensions/actions.x6/scenarios |
| GAP-0020R-3 | major | 主管转办、离职交接、SN-32 规则自动派单——由**非属主**改属主槽 | 已裁方案 A 把身份半边并入 ring 1 合取（RFC-0020-revision-ownership-ring.md:53-58），非属主写任何字段皆 403；逃生只有 `all_within_tenant`（templates/laravel/overlays/action_controller.php.jet:274-276、rbac.yaml:55，语义过宽）或必须绑 service 的 command（本体 RFC-0020-action-contract.md:440 CAP-005、RFC-0020-action-contract.md:129-131）；assignment.yaml:24、assignment.yaml:206 给了正解但 assignment.yaml:6-7 仍 unspecified、assignment.yaml:222 不产动作；修订件通篇未提「对属主槽本身的写入」 | 在勘误节为 ring 1 补一句：ownership 身份半边不适用于对属主槽自身的写入，该写入由 field-security 的 owner 列写面（field-security.yaml:73 `writable_by`）＋rbac 动作名决定；把 assignment `reassign_owner` 的词条升格与动作注入排进有主批次；零编译器分支 | patterns/registry/assignment.yaml、patterns/registry/field-security.yaml、本体 §11/§4.2、docs/rfcs/RFC-0013 |
| GAP-0020R-4 | major | 下一位实施者照本修订件 §6 影响面清单施工 | RFC-0020-revision-ownership-ring.md:26/RFC-0020-revision-ownership-ring-review.md:123 指向 `templates/laravel.v2/**`，该目录已由 commit `37c2d2b` 更名（实测 `templates/laravel/`、`templates/laravel-cap/`）；RFC-0020-revision-ownership-ring.md:124「laravel-cap.v2 同构文件（若有）」现已确定为「有」（cap 版 504 行闸门，reports/cap-gate-report.md:16、S3D-PROGRESS.md:501）；清单未列 gin，而 gin 独立写了一份同一判定并同样 403（handler.go.jet:42-95）；RFC-0020-revision-ownership-ring.md:85 引用的 `500_ring5_guard_failed_ownership.yaml` 与 RFC-0020-revision-ownership-ring.md:94-107 的 95-check 基线：场景名与 422 期望码已被 A 落地改写（规模基线仍为 95 checks／T2 13，b18c741 自测）（文件现名 `500_ring1_...`）⇒ 影响面清单越精确，过期时越误导 | 把「逐文件行号」改为「单一派生源」：环语义只从 ActionGateView／§11 一处派生，模板/conformance 为其投影（已有载体 internal/render/v2/context_actions.go:353）；影响面清单降级为「当时快照＋日期」，并把 gin 列入同一真值的消费方 | templates/laravel、templates/laravel-cap、templates/gin/overlays/handler.go.jet、internal/render/v2/actiongate.go、conformance/extensions/actions.x6 |
| GAP-0020R-5 | minor | 作者声明 `actions: [read]`，闸门按什么名字匹配 | 修订件与本体都沿用「rbac RoleGrant（**动作名匹配**）」措辞（RFC-0020-revision-ownership-ring.md:18；本体 RFC-0020-action-contract.md:477、§4.1:102），但权限侧把 list/get 折叠为单一 `read`（internal/pattern/merge.go:621-623；ownership.yaml:24 默认 `[read, update, delete]`），Contract kind 闭集却是 8 值含 list/get（本体 RFC-0020-action-contract.md:98）；修订件未一词 | 勘误节加一行映射声明（`read ≡ {list, get}`，属词汇表收口），同步 code-mapping 的动作名表；不改判定逻辑 | 本体 §4.1/§11、patterns/registry/crud.yaml:101、code-mapping.md |
| GAP-0020R-6 | minor | 归属相关越权尝试的服务端留痕（销售三次改他人报价被拒） | 修订件 §3 只为**客户端可区分**论证（RFC-0020-revision-ownership-ring.md:40-43），未给拒绝事件形状；审计被裁决 8 整体推迟（本体 RFC-0020-action-contract.md:655-656），audit-log registry 仍 proposal-draft/unspecified（audit-log.yaml:6-7）；而 ownership.yaml:62-65 的 handover 语义明文把审计当承接方 | 在 §11 每环「一稳定拒绝码」的基础上补一列「拒绝事件形状」声明（文本＋registry 词条级，不产实现批），使 handover/越权留痕有名字 | 本体 §11、patterns/registry/audit-log.yaml、patterns/registry/ownership.yaml:62-65 |

## 5. 与相邻 RFC / 相邻件的关系

只陈述 front matter 已登记的交叠，**不裁决**：

- **本体 `RFC-0020-action-contract.md`**：§11:477/481、§4.1:104、F2:39 三处仍携 ownership 的两属文本，修订件 RFC-0020-revision-ownership-ring.md:53-58 与 RFC-0020-revision-ownership-ring.md:7-8 的勘误承诺未回写；README:42 规定「同一条 MUST 最终以 spec/ 为唯一现行法律」，而 spec/05:225-229 仍 Unspecified ⇒ 本体与修订件互为第二真值（GAP-0020R-1）。
- **spec/03 §3.2.1 · spec/level-2-profile.md**：OR 析取式（spec/03-patterns.md:113spec/03-patterns.md:125 MUST；profile:94-96、level-2-profile:100-101）与修订件沿用的合取式不同构；此问题 CONF-A-26 已给方向、CONF-P-2 已 escalate，本审查不重裁。
- **RFC-0001 / RFC-0002 / RFC-0009**：ownership 是「OR 中的一个 grant 源」（RFC-0001:69）、Odoo 风格全局 AND 明列不作 Level 2 默认（RFC-0001:79-90）；传导/共享的 OR 集见 RFC-0002:115、RFC-0009:19。修订件未与任一表述对表。
- **RFC-0013 / RFC-0005**：`target` 组主体谓词形状（RFC-0013:201）与「ownership 一词的两处所指」（RFC-0005:132）均为术语/形状交叠，登记不裁决。
- **patterns/registry/ownership.yaml · crud.yaml · assignment.yaml · audit-log.yaml**：谓词形状、动作名空间、转办动作注入、留痕承接四项分别落在这四份词条；修订件的收口文本若不改写 registry 词条，只改环表行，仍会留下词条与环表两套说法。
- **审查者口径漂移（不修改他人报告，仅陈述）**：本轮同目录报告曾把本件读作**未裁决**状态——`RFC-0020-review.md:12`（「伴随修订件，待 owner 裁决」）与 RFC-0020-review.md:48（「在台账出现裁决条目前…请尽快裁决」）仍如此；`CONFLICTS-actions.md:61` CONF-A-25（「实现已选一支…实测 422」「需 owner」，引 `templates/laravel.v2/overlays/action_controller.php.jet:196-201`）状态列未改，但CONFLICTS-actions.md:149-152 与 CONFLICTS-actions.md:204-206 已加「状态过期」注记；`OWNER-DECISIONS.md:202` D-28 原文仍列 A/B，OWNER-DECISIONS.md:235 已采信「已裁未回写」并归 CONF-A-37。一手事实：commit `b18c741`（2026-10-11，message 明写「owner 裁决采纳方案 A」）、`conformance/extensions/actions.x6/scenarios/500_ring1_authorization_denied_ownership.yaml:2`（「ownership-ring decision A」，且 `500_ring5_guard_failed_ownership.yaml` 已不存在，实测 scenarios/ 13 项）、闸门注释 templates/laravel/overlays/action_controller.php.jet:267-281 与 ring 5 空操作 templates/laravel/overlays/action_controller.php.jet:383-406、`S3D-PROGRESS.md:312` 与 §6.1 S3D-PROGRESS.md:318-326（M1 10/10、RB-02 转绿 403）；但 DECISION-JOURNAL.md 全文对「方案 A／403／身份半边」零命中、S3D-PROGRESS.md:291-295 仍写「待你裁决」、修订件第 3 行仍「提案（待 owner 裁决）」⇒ 差异属**状态过期**而非判读分歧，交汇总轮对齐；本审查据此不重开 A/B，只把「裁决未回写规范」列为 GAP-0020R-1。

**本审查明确不重开的已裁事项**（BRIEF §3.5）：方案 A 的选择本身（owner 已裁、`b18c741` 已落地）；伴随文档不单列 Index 行（DECISION-JOURNAL D-12:476）；ring 1 合取/析取算子的归一（CONFLICTS-actions.md:58 CONF-A-26 已裁方向、CONF-P-2 已 escalate）；审计/事件半边的整体推迟（本体裁决 8，RFC-0020-action-contract.md:655-659）；`usable_in` 单值闭集（本体 §12:499）。上述任何一条若仍有表达力风险，只以 owner_escalations 形式提风险，不改判。

## 6. 第三方复核记录（2026-10-18 核实轮）

复核人：verify-g12 · 基线提交 4fbfcf5 · 复核条目 22（front matter a=10 / 缺口 b=6 / 抽样 c=6）

| # | 条目 | 原报告结论 | 复核判定 | 证据 | 处置 |
|---|---|---|---|---|---|
| 1 | claim#1 本体未按方案 A 同步 | 477/481/104/F2:39 未改、勘误零命中 | 成立 | action-contract:477、:481、:104、:39；RFC 全文 grep 勘误 = 0 | 已改写法（裸行号→文件名连写） |
| 2 | claim#2 算子 ∩ vs 单调 OR | 合取式无析取槽 | 成立 | spec/03:113、:125；level-2-profile:94-96、:100-101 | 已改写法 |
| 3 | claim#3 RFC-0001 grant 位置 | ownership 是 OR 中的 grant | 成立 | RFC-0001:69、:79-90（Global AND 明列不作 Level 2 默认） | 已改写法 |
| 4 | claim#4 RFC-0002/0009 共享槽位 | OR 集含 sharing 等 | 成立 | RFC-0002:115、RFC-0009:19 | 已改写法 |
| 5 | claim#5 RFC-0013 组主体谓词 | User/Group 二分支 | 成立 | RFC-0013:201 | 已改写法 |
| 6 | claim#6 RFC-0005 同词两指 | ownership 另指属主强度 | 成立 | RFC-0005:132 | 已改写法 |
| 7 | claim#7 registry 词汇空间 | target/默认动作、kind 8 值 | 成立 | ownership.yaml:41-44、:24；action-contract:98；merge.go:621-623 把 list/get 折成 read | 已改写法 |
| 8 | claim#8 spec/05 与 appendix-b 无承接位 | 六行 Unspecified、零命中 | 成立（行数订正） | spec/05:225-229 为 5 行 Unspecified（:230-231 是 MUST）；grep authorization_denied/guard_failed/ownership = 0；appendix-b:20、:133 | 已改「六行」→「五行」 |
| 9 | claim#9 §14 派发表无环表行 | 七行无 §11 环表 | 成立 | action-contract:622-630 七行（spec02、spec05、spec05§4.2+spec04、crud、search、code-mapping、RFC-0019 §8） | 已改写法 |
| 10 | claim#10 状态：待裁 vs 已落地 | 三份同目录报告都读作未裁 | 部分成立 | RFC-0020-review.md:12/:48 仍如此；CONF-A-25 实为 CONFLICTS-actions.md:61（非 :57），且 :149-152、:204-206 已加「状态过期」注记；OWNER-DECISIONS.md D-28 在 :202、:235 已采信「已裁未回写」（:187-190 实为 D-25/D-26） | 已改行号与表述 |
| 11 | esc#1 方案 A 已裁已落地 | owner 已裁、已落地 | 部分成立 | b18c741 message 明写「owner 裁决采纳方案 A」、S3D-PROGRESS.md:312 自述完成、conformance 场景已改名并钉 403；但 DECISION-JOURNAL 零命中、S3D-PROGRESS.md:291-295 仍「待你裁决」、修订件:3 仍「提案」 | 已改述为「落地提交＋实施报告自述、无台账条目」，落地事实保留 |
| 12 | esc#2 ring 1 合取/析取 | 不重裁只提风险 | 成立 | action-contract:477；修订件:53-58；spec/03:113；level-2-profile:94-96 | 无改动 |
| 13 | esc#3 归属留痕依赖审计 | 承接方缺位 | 成立 | action-contract:655-656；audit-log.yaml:6-7；ownership.yaml:62-65 | 无改动 |
| 14 | GAP-0020R-1 blocking 三真值 | 三份文本互斥 | 成立 | README:70、spec/05:225-229、修订件:7-8、b18c741 实现侧 | 已改写法 |
| 15 | GAP-0020R-2 blocking 组属主 | 声明得出、跑不通、不报错 | 成立 | ownership.yaml:41-44；jet:301 标量等值；tir/endpoint.go:259-263、capir/types.go:521 携带；lower.go:512-540 未列该条；13 场景无组属主 | 已改写法；gin 路径补 `.jet` |
| 16 | GAP-0020R-3 major 非属主转办 | 无最短写法 | 成立 | action-contract:440、:129-131；assignment.yaml:6-7、:222；jet:274-276、:300 | 已改写法 |
| 17 | GAP-0020R-4 major 影响面过期 | 路径/场景/95 基线均作废 | 部分成立 | 路径改名（37c2d2b）✓、cap 有 504 行闸门（cap-gate-report.md:16、S3D-PROGRESS.md:501）✓、gin 漏列 ✓；但「95-check 基线作废」不成立：规模仍 95 checks／T2 13（b18c741 自测） | 已改论断；severity 保留（含 gin 第二实现，属 D4） |
| 18 | GAP-0020R-5 minor read 折叠 | 动作名匹配空间 | 成立 | merge.go:621-623；ownership.yaml:24；action-contract:98 | 已改写法 |
| 19 | GAP-0020R-6 minor 留痕形状 | 拒绝事件无形状 | 成立 | 修订件:40-43；action-contract:655-656；audit-log.yaml:6-7 | 已改写法 |
| 20 | 抽样：D5 正文列实现细节 | 含 `abort(403)` 例 | 部分成立 | 修订件:61-66、:85-92、:117-126 确是模板名与场景名；但全篇 grep abort = 0 | 已删该例 |
| 21 | 抽样：S2 宽授予逃生位 | 模板:274-276、:300 | 成立 | jet:274-276 注释、:300 `wide_roles` 判定、:301 身份比较 | 已补文件名 |
| 22 | 抽样：OWNER-DECISIONS:187-190 | 仍向 owner 提 A/B 二选一 | 不成立 | :187-190 为 D-25/D-26（ADR field-security）；D-28 在 :202，:235 已注状态过期并归 CONF-A-37 | 已改指行号与表述 |

本节小结：成立 17 / 部分成立 4 / 不成立 1；verdict 保持 conflicts，理由：唯一的「不成立」是他人报告行号错指，本件「本体未回写、三份真值并存」的核心事实全部复核成立。

<!-- reviewer-isolated: 本报告结论只对本 RFC 负责，跨份裁决交给汇总轮 -->
