---
audit: rfc-audit-2026-10-18
rfc: RFC-0014
title: "RFC-0014: UserFinder Registry（审批人解析策略词表：契约式注册 · 词表解析 · 运行时执行）"
status_in_index: draft
verdict: pass-with-gaps
scores: {D1: 3, D2: 4, D3: 4, D4: 3, D5: 4, D6: 3}
blocking_gaps: [GAP-0014-01]
corpus_checked: [corpus/systems/workday.md, corpus/systems/servicenow.md, corpus/systems/odoo.md, corpus/systems/erpnext.md, corpus/systems/dolibarr.md, corpus/systems/salesforce.md, corpus/systems/infor-epicor.md, corpus/systems/pipedrive.md]
spec_checked: [spec/03-patterns.md#3.1, spec/03-patterns.md#6, spec/00-conventions.md#3.2, spec/00-conventions.md#3.4, docs/patterns/approval.md, patterns/registry/approval.yaml, docs/patterns/assignment.md, docs/patterns/stakeholder.md, docs/patterns/org-scope.md, docs/patterns/notification.md, docs/extension-mechanism.md#3.2, internal/pattern/approval.go]
cross_cutting_claims:
  - with: patterns/registry/approval.yaml
    topic: 多候选人（会签）消费点合法性
    this_rfc_says: 'RFC-0014:138「cardinality: many 的消费点 MUST 支持多候选人聚合（会签/或签 quorum，见 approval.md 扩展候选 §2）」'
    other_says: approval.yaml:361-363「Each step has exactly ONE approver… No quorum/count modes, no OR routing」＋ invariant steps_no_parallel_approver_per_step（approval.yaml:291-294）
    kind: boundary-overlap
  - with: docs/patterns/approval.md
    topic: org_relative 的表达通道
    this_rfc_says: 'RFC-0014:96「org_relative…由内置 finder 词条 org.relative 承接——同一语义只留一个表达通道」（不再加判别分支）'
    other_says: 'approval.md:320「候选：approver 判别联合的第三分支（kind: org_relative）」；approval.md:403 亦写 {role, user_field} 且 L3 追加 org_relative'
    kind: boundary-overlap
  - with: spec/03-patterns.md
    topic: approver 现行形状
    this_rfc_says: '§6.2 RFC-0014:158-161 联合 = role | user_field | finder'
    other_says: 'spec/03-patterns.md:342 仍写扁平 legacy 键 `approver_role: sales_manager`；RFC-0014:200-206（§7 Spec Impact 表）未列该示例的收口动作'
    kind: terminology-drift
  - with: docs/patterns/notification.md
    topic: 「解析到人」的词汇表归属
    this_rfc_says: 'RFC-0014:166 assignment / notification 受派与收件人解析「proposed，共用词表」'
    other_says: notification.md:113-126 已有**封闭**收件人来源集 {watchers, creator, owner, assignee, stakeholder:{code}, field:{name}}，与开放 finder 词表并存
    kind: duplicate-definition
  - with: RFC-0013
    topic: finder 词表解析规则的落点与依赖
    this_rfc_says: 'RFC-0014:109 落点 spec 03 §3.1「实例引用规则」；RFC-0014:163 复用 RFC-0013 的 PAT-003'
    other_says: RFC-0013:221 也声明在同一 §3.1 新建「实例引用规则」；现 spec 03 §3.1 标题实为「实例良构性」（spec/03-patterns.md:82），两稿各自承诺创建同一节且均为 draft
    kind: ordering-conflict
owner_escalations:
  - 委派/代理（休假顶替、允许转交）的声明面归属——approval.md:385 把「代理/委托」列入「尚未确定的语义（细枝）」，stakeholder.md:180 明写「本版均未规范化」，RFC-0014 未登记任何扩展点位；是否属 finder 词表（候选集后处理契约）还是独立委派 RFC，需 owner 定线
  - registry approval.yaml「禁止步内会签」是否为定论级设计裁决（approval.md §2 却给出 quorum 候选）；不推翻任何已裁定事项（DECISION-JOURNAL 无 approval/finder 条目），只提跨文档口径需一并裁定
  - domain 锚点在零语料证据下进入 anchor_kind 封闭枚举并计入 L3 conformance 面（RFC-0014:63/148 自标 informative/proposed）——「封闭枚举含 proposed 值」的可测性口径需 owner 拍板
evidence_confidence: high
verified: {by: verify-g8, at: "2026-10-18", baseline: 4fbfcf5, claims_checked: 24, corrected: 7, verdict_changed: false}
---

# RFC-0014 审查报告

## 1. 一句话结论

finder 词表的「契约式注册 + 开放有契约 + 执行属运行时」骨架成立、静态校验与诊断面完整，多数真实审批人策略可经注册词条表达；但投产被一处硬冲突卡住——`cardinality: many` 词条声明的会签消费点在 registry 中被明令禁止，且「按职级/岗位/组」三类高频解析缺默认路径，判定 **pass-with-gaps**。

对「注册新策略是否要改编译逻辑」（内核第四条）的回答：现状 `internal/pattern/approval.go:226-238` 硬编码 `role | user_field` 两分支，采纳 `{kind: finder}` 需**一次性**改分支封口 + 实现通用词表/参数 schema 校验机制；此后企业新增策略只登记词条（数据），不再触碰编译器——演进方向符合内核第四条，RFC 的选型优于「每策略加分支」。

六维评分依据（定位用，结论以缺口清单为准）：
- D1=3：直属上级/记录字段/角色/组织相对/条件分级有默认路径（§2 场景 A/C），但岗位（stakeholder）、职级升级、组候选人三类高频解析无内置词条（GAP-0014-02/03/04）。
- D2=4：role/user_field 快路径零样板（RFC L94-96），finder 引用 2-4 行；私有策略需整段词条登记但字段皆为必要契约面（L126-133）。
- D3=4：契约式开放词表 + 分层库（extension-mechanism §3.2 L125-131）是真扩展点；params 类型空间闭死在 string/ref/anchor（L129）与 anchor 四值枚举限制了一部分个性化（GAP-0014-02）。
- D4=3：org_relative 单通道承接（L96）是正面收敛；但 approver 形状现存 spec03 示例（L342）/approval.md（L104）/registry（L26-42）三处口径、finder 与 notification 封闭收件人词表并存（notification.md L113-126），RFC 收口清单不全（GAP-0014-08、claim 3/4）。
- D5=4：BIR 只引用码名 + 类型化参数、执行归运行时（L21、L112），无引擎产品名；扣分在 §10 L238 具名 `sra-laravel UserFinderInterface`（见 §5 末 D5 备注）。
- D6=3：静态诊断 PAT-003（已登记 `internal/diagnostic/codes.go:93`）+ PAT-FND-001..004（RFC §6.5 定义，尚未登记码表）齐备且 §11 负例逐条对表；但运行时「实现类缺失/解析失败」无编译期 preflight 与规格化诊断（GAP-0014-05/07）。

## 2. 常用需求走一遍

**场景 A：金额分级、逐级升到不同层级（采购单 >10 万部门经理批、>50 万再加总监）**
按 RFC 怎么写（示意）：

```yaml
- approval:
    when: "total_amount > 100000"
    steps:
      - { id: dept_head, approver: { kind: finder, code: org.manager,
            params: { dept: { kind: field_path, path: department_id } } } }
      - { id: gm, when: "total_amount > 500000",
            approver: { kind: role, role: general_manager } }
```

顺畅。语料锚点 OD-24（odoo.md L35）、DL-25（dolibarr.md L32）、EN-23（erpnext.md L29）、SF-30（salesforce.md L44）全部支撑「条件路由 × 解析策略正交」，与 RFC §3 L60 一致。注意：`steps[]` 的准入形状仍锁在 registry `proposed_params.steps`（approval.yaml:348-394；该 registry 整体 `normative_status: unspecified`，见 approval.yaml:6），RFC 依赖它却未在 §7 Spec Impact 推动其升核——链式审批与 finder 的组合两头都是草案（并入 GAP-0014-01 的消费面问题）。

**场景 B：会签「合同签约人 + 其直属上级，两人都必须批」（人数动态：按候选集定）**
按 RFC 怎么写：`{ kind: finder, code: finance.panel }`，词条 `cardinality: many`（RFC L138 声称消费点 MUST 支持 quorum 聚合）。
**不顺畅**：registry 明文「每步恰一个 approver，no quorum/count modes」（approval.yaml L361-363、L291-294），approval.md §2（L296-313）却给出 quorum 候选——同一消费点三份口径，`cardinality: many` 的词条当前**无任何合法消费落点**。会签是生产 OA/ERP 必查项（BRIEF 审计要点之一）→  Blocking（GAP-0014-01）。

**场景 C：发起人自选审批人 / 外部客户侧审批人**
自选 ≈ 表单上放一个用户引用字段、approver 走 `user_field: selected_approver`（RFC L39-40 承认已可表达）——可写但缺「提交前必填」守卫声明（先例在 assignment `requires_assigned_before`，assignment.md L124；approval 侧无对位物，只能落到 lifecycle 字段约束惯例之外，别扭）；该守卫与 GAP-0014-06 同属「运行时输入约束建模」欠账，不单列。外部干系人：OD-35/DL-35（odoo.md L50、dolibarr.md L43）证明门户用户即 User，`user_field`/finder 均可指向，**可表达**，无缺口。

**兜底、去重与自动通过（横查项小结）**：「找不到人 → 回退另一策略」有词表内 `fallback` 链（RFC L132/182，PAT-FND-003 防环）；「转交 / 跳过 / 阻塞」分别落在运行时转交（未规范化，GAP-0014-06）、步级 `skip_when`（approval.yaml L386-394）、`empty_candidates: error`（仍是 approval.md 扩展候选 §6，L365-374）。「发起人即审批人自动通过 / 连续两级相同合并」为 `auto_pass` 候选（approval.md L371，proposed 态）；RFC §3 L62 明言 SoD/去重后处理不归 finder（「finder 只产出候选集」），分工成立；风险仅在 auto_pass / empty_candidates / quorum 三处草案都未升核而 finder 声称依赖它们——计入 GAP-0014-01/07 总账。

## 3. 个性化需求走一遍

**偏门一：Workday「While Running 链内每级路由 + 沿链升级到某职级」**（workday.md L32 WD-21、L33 WD-22——真实清点条目）
「沿上级链走到职级 ≥ M3 的第一人」：可用私有 finder（host 锚点 + 运行时实现类，RFC L177 企业私有库路径）表达，**不改编译逻辑**，符合受控扩展设计。但两处别扭：① 词条 `params` 类型空间仅 `string|ref|anchor`（RFC L129），职级门槛只能塞成无类型 string；② 内置 `org.relative` 只有 `walk: self|ancestors|subtree` 方向轴、无深度/停止条件参数（RFC L172），「连续多级各批一道」写不出（GAP-0014-02）。

**偏门二：ServiceNow「按组受派 / 组内任一人审批」候选主体**（servicenow.md L43 SN-32；salesforce.md L16 SF-06 队列属主——真实清点条目）
finder 契约只谈候选集基数（single|many），**没谈候选元素的主体类型**；RFC-0013 L195 已定 `principal_kind ::= user | org | group`，RFC-0014 未复用——「组作为候选人」需企业自建 finder 把组展开为用户，丢失组成员动态语义（GAP-0014-04）。

**未引用系统补查**：infor-epicor.md（IN-13 L25 循环回退属 RFC-0004 红线区）、pipedrive.md（无审批机制，仅 PD-24 自动化）——未发现 finder 词表无法覆盖的**新审批人解析形态**；Epicor/Infor 的流程面是副作用挂点（G2 域）。语料引用核对：RFC 所引 WD-22/WD-06/OD-24/DL-25/EN-23/SF-30/SN-34/WD-24 全部与原文件逐条对上，无虚构。

## 4. 缺口清单

| ID | 严重度 | 业务场景 | 现状为何不行（行号） | 收敛方向（改数据/词汇表优先） | 影响文件 |
|----|--------|----------|----------------------|-------------------------------|----------|
| GAP-0014-01 | **blocking** | 会签/动态人数多候选人消费（场景 B） | RFC L138 声称 MUST 支持 quorum 聚合；registry L361-363/L291-294 禁止步内多 approver；approval.md L296-313 又是候选态——三份口径、无合法落点 | 优先改 registry 数据：approval.yaml steps 项开放 quorum 形状并与 approval.md §2 对齐；RFC §6.2 把消费点参数面写死为单一来源 | patterns/registry/approval.yaml、docs/patterns/approval.md、spec/03-patterns.md |
| GAP-0014-02 | major | 「连续 N 级上级各批一道」「升到职级 ≥ X 者批」（WD-21/22；国内 OA 通例） | `org.relative` 仅方向轴无深度/停止条件（L172）；params 类型仅 string/ref/anchor（L129），门槛参数无法类型化 | 扩词汇表条目参数形状（walk_depth/stop_predicate 槽、params 增 integer/boolean），不新增 kind 分支、不动编译器 | RFC §6.1/6.3、spec 03 §3.1 |
| GAP-0014-03 | major | 「该记录的具名岗位任职者审批」（SRA L2-E；项目验收岗签字） | anchor 封闭枚举 {host, field_path, org_node, domain}（L144-149）无 stakeholder 形状；stakeholder 任命边是运行时边、非宿主字段，field_path 到不了 | 内置词条 `stakeholder.role_holder`（host 锚点即可）或 anchor 增 `stakeholder_role`——notification.md L121 已有 `stakeholder:{code}` 先例可循 | RFC §6.1/6.3、docs/patterns/stakeholder.md、docs/patterns/notification.md |
| GAP-0014-04 | major | 「派到组：组内任一人/整组会签」（SN-32/SF-06，ITSM 通例） | 词条契约只有 cardinality/nullable（L130-131），候选元素主体类型未规定，未复用 RFC-0013 principal_kind（RFC-0013 L195） | 词条形状补 `result_principal ⊆ {user, group}`（数据层扩展，同角色词表论证不进 Kernel） | RFC §6.1、spec 03 §3.1、RFC-0013 §6.3 |
| GAP-0014-05 | major | 企业词条编译通过、部署后运行时炸「no finder impl」 | 实现类注册属运行时注册表（L114、L177），无任何编译期 preflight；同仓库已有先例：org-scope `managed_orgs_attr`「Target MUST 声明，否则编译报 PAT-003」（org-scope.md L101） | 词条登记形状增加 Target 能力声明消费（manifest 声明支持的 finder code 集，缺 → PAT-FND-005），纯诊断/数据层 | RFC §6.5、target.manifest.schema.yaml、conformance level-3 |
| GAP-0014-06 | major | 「本节点禁止转交/委派；休假期自动顶替」（钉钉/飞书节点级转交开关；WD 委派惯例） | approval.md L385、stakeholder.md L180 均划界「本版未规范化」，RFC-0014 连扩展点位都未登记——是否允许委派这一**业务合规主张**在模型层不可见 | 登记为词表级候选槽（消费点布尔/枚举形状，执行属运行时），或明确指给「委派 RFC」并在 §10 挂单 | RFC §10、docs/patterns/approval.md、docs/patterns/stakeholder.md |
| GAP-0014-07 | minor | 「找不到人时：先回退词条、仍空则阻塞」三层机制的裁决顺序 | nullable（L131）、fallback（L132/182）、empty_candidates（L183，且仍是 approval.md 扩展候选态）三者交互未定序 | RFC §6.4 补一段判定顺序 MUST（规格里写死即可，零代码） | RFC §6.4、docs/patterns/approval.md §6 |
| GAP-0014-08 | minor | 阅读者以 spec 为准写 BIR 时 | spec/03 §6 示例 L342 仍用扁平 `approver_role`；RFC §7 Spec Impact（L200-206）未列示例改写与 assignment/notification 收件人词表合并的收口行 | Spec Impact 表补两行收口（文档动作，非代码） | spec/03-patterns.md §6、RFC §7 |

## 5. 与相邻 RFC 的关系

只陈述，不裁决：

- **RFC-0013**（draft）：两稿把「实例引用规则」落在同一 spec 03 §3.1，且现 §3.1 标题为「实例良构性」（spec/03-patterns.md L82）；RFC-0014 的 PAT-003 复用、anchor 依赖 tree（WD-06）、principal_kind 均压在 RFC-0013 先行成立上——accept 顺序与合并写法需一并定（front matter claim 5）。
- **RFC-0004**（draft）：执行属运行时、BIR 只引用码名的边界完全对齐（RFC L21/L112；RFC-0004 §3.1 L44-60）；未发现冲突。
- **registry/approval.yaml 与 docs/patterns/approval.md**：org_relative 承接（一对一通道 vs 第三分支候选）与会签消费点两处口径分歧，见 claim 1/2 与 GAP-0014-01。
- **stakeholder.md / assignment.md / notification.md / org-scope.md**：「解析到人」的词汇目前三处并存——finder 开放词表、notification 封闭收件人来源集、RFC-0013 约定退化码 {owner, assignee}；stakeholder 岗位字典是第四源（GAP-0014-03）。路由≠授权边界三文档口径一致（approval.md L31/L339-341、org-scope.md L32、assignment.md L24/L230）。

D5 备注：§6 规范文本无框架专名泄漏；但 §10 L238 以 `sra-laravel UserFinderInterface` 具名 Target 实现——若该措辞随 accept 进入 spec 未决清单将触 spec/00-conventions.md §3.4，收口时应抽象为「Target 契约 RFC」。

## 6. 第三方复核记录（2026-10-18 核实轮）

复核人：verify-g8 · 基线提交 4fbfcf5 · 复核条目 24（front matter 8 / 缺口 8 / 抽样 8）

| # | 条目 | 原报告结论 | 复核判定 | 证据 | 处置 |
|---|---|---|---|---|---|
| 1 | claim 1 · 会签消费点 | 成立 | 成立 | RFC-0014:138 原文；approval.yaml:361-363「no quorum/count modes」、:291-294 invariant | 已改行号为 file:line |
| 2 | claim 2 · org_relative 通道 | 成立 | 部分成立 | approval.md:320 写「第三分支」；approval.md:403 亦写 `{role, user_field}` 且 L3 追加 org_relative；无「第四 kind」原文 | 已改论断（删「第四 kind」，补 :403） |
| 3 | claim 3 · approver 现行形状 | 成立 | 成立 | RFC-0014:158-160 三分支；spec/03-patterns.md:342 `approver_role`；RFC-0014 §7 表 :200-206 无该示例收口行 | 已改行号为 RFC-0014:200-206（原「L200-206」易误读为 spec/03） |
| 4 | claim 4 · 通知收件人词表 | 成立 | 成立 | RFC-0014:166；notification.md:113-126 封闭来源集 | 无改动 |
| 5 | claim 5 · 与 RFC-0013 同节 | 成立 | 成立 | RFC-0014:109/163；RFC-0013:221；spec/03-patterns.md:82「实例良构性」 | 无改动 |
| 6 | escalation 1 · 委派归属 | 成立 | 部分成立 | approval.md:385 仅在「尚未确定的语义」列「代理/委托」；「本版均未规范化」原句在 stakeholder.md:180 | 已改论断（引文归位） |
| 7 | escalation 2 · 会签是否定论 | 成立 | 成立 | `grep -nE "finder\|approval\|审批" DECISION-JOURNAL.md` → 0 条；approval.yaml:6 `normative_status: unspecified` | 无改动 |
| 8 | escalation 3 · domain 锚点 | 成立 | 成立 | RFC-0014:63「设计裁决（informative）」、:148「# 设计裁决，informative」 | 改行号为 RFC-0014:63/148 |
| 9 | GAP-0014-01 · blocking | 成立 | 成立 | `approver` 为单值 union（approval.yaml:26-42、approval.md:104）；steps 明禁 quorum（approval.yaml:361-363）；quorum 仅 candidate（approval.md:290-314） | 无改动 |
| 10 | GAP-0014-02 · major | 成立 | 成立 | RFC-0014:172 walk 仅 self/ancestors/subtree；:129 params 仅 string/ref/anchor | 无改动 |
| 11 | GAP-0014-03 · major | 成立 | 成立 | RFC-0014:144-149 anchor 四值；notification.md:121 `stakeholder:{code}` 先例 | 无改动 |
| 12 | GAP-0014-04 · major | 成立 | 成立 | RFC-0014:130-131 仅 cardinality/nullable；RFC-0013:195 principal_kind | 无改动 |
| 13 | GAP-0014-05 · major | 成立 | 成立 | RFC-0014:114/177 运行时注册；org-scope.md:101 先例；`grep -rn finder internal/` → 1 条无关注释 | 无改动 |
| 14 | GAP-0014-06 · major | 成立 | 部分成立 | 同 #6；委派在 approval.md:385 与 stakeholder.md:180 均未规范化 | 已改论断（引文归位），严重度不变 |
| 15 | GAP-0014-07 · minor | 成立 | 成立 | RFC-0014:131-132/182-183；approval.md:372 `empty_candidates` 候选 | 无改动 |
| 16 | GAP-0014-08 · minor | 成立 | 成立 | spec/03-patterns.md:342；RFC-0014:198-207 §7 表 | 无改动 |
| 17 | 抽样 · 硬编码两分支 | 成立 | 成立 | internal/pattern/approval.go:226-238 仅 role/user_field，default 报 PAT-002 | 无改动 |
| 18 | 抽样 · finder 落点 | 未声称已实现 | 成立（补充实证） | patterns/registry/ 28 个 yaml 无 finder 词条；`grep -rlnE "finder\|user_finders" patterns/ docs/patterns/ spec/` → 0；internal/ → 1 条无关 | 无改动 |
| 19 | 抽样 · 语料引用 | 成立 | 成立 | WD-22/WD-06/WD-24 workday.md:33/16/35；OD-24 odoo.md:35；DL-25 dolibarr.md:32；EN-23 erpnext.md:29；SF-30 salesforce.md:44；SN-34 servicenow.md:45 | 无改动 |
| 20 | 抽样 · OD-35/DL-35 | 成立 | 成立 | odoo.md:50、dolibarr.md:43 门户用户与内部同表 | 无改动 |
| 21 | 抽样 · WD-21/22、SN-32、SF-06 | 成立 | 成立 | workday.md:32-33；servicenow.md:43；salesforce.md:16 | 无改动 |
| 22 | 抽样 · D5 具名 | 成立 | 成立 | RFC-0014:238 `sra-laravel UserFinderInterface`；spec/00-conventions.md §3.4 禁 Target 专名 | 无改动 |
| 23 | 抽样 · steps 草案依据 | 成立 | 部分成立 | approval.yaml:296-299 的 INFORMATIVE ONLY 注释只覆盖其下 `rules`，不覆盖 `proposed_params.steps`；steps 的草案身份由 :348 段名与 :6 `normative_status: unspecified` 支撑 | 已改论断（换引用依据） |
| 24 | 抽样 · 诊断码登记 | PAT-FND-001..004 齐备 | 部分成立 | RFC-0014:190-194 定义齐全；`grep PAT-FND internal/diagnostic/codes.go` → 0（未登记）；PAT-002/003 已登记于 codes.go:92/:93 | 已改论断（标注「未登记码表」） |

本节小结：成立 20 / 部分成立 4 / 不成立 0；verdict 保持 **pass-with-gaps**，理由：唯一 blocking 的 registry 禁令与 quorum 候选并存可复现，未被证伪。

<!-- reviewer-isolated: 本报告结论只对本 RFC 负责，跨份裁决交给汇总轮 -->
