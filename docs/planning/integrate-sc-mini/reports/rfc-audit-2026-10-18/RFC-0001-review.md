---
audit: rfc-audit-2026-10-18
rfc: RFC-0001
title: "RFC-0001: Permission Composition Algebra"
status_in_index: accepted（台账标「双源，待收口」，落点 spec/03-patterns.md §3.2.1 + RFC §6）
verdict: conflicts
scores: {D1: 2, D2: 3, D3: 2, D4: 1, D5: 4, D6: 2}
blocking_gaps: [GAP-0001-1, GAP-0001-2, GAP-0001-3]
corpus_checked: [corpus/systems/salesforce.md, corpus/systems/odoo.md, corpus/systems/erpnext.md, corpus/systems/servicenow.md, corpus/systems/workday.md, corpus/systems/dolibarr.md, corpus/systems/pipedrive.md, corpus/systems/saleor.md, corpus/systems/infor-epicor.md, corpus/systems/medusa.md, corpus/systems/shopex-oms.md]
spec_checked: [spec/03-patterns.md#3.2.1, spec/03-patterns.md#3.2.2, spec/03-patterns.md#3.3, spec/03-patterns.md#5, spec/level-2-profile.md#6, spec/appendix-b-open-decisions.md#6, spec/04-expressions.md#4.1]
cross_cutting_claims:
  - with: spec/level-2-profile.md#L99-L100
    topic: 实体未声明任何记录级 grant Pattern 时的默认可见性
    this_rfc_says: §6.2「记录级访问语义 Unspecified；Target MUST 在文档中声明默认」（L150-L159）
    other_says: "If no record-grant Pattern is declared, record permission is true."
    kind: duplicate-definition
  - with: spec/level-2-profile.md#L94-L96
    topic: effective 的分层合取式包含哪些层
    this_rfc_says: §6.0 `State ∧ WSB ∧ allowed_grants`，且「分层合取在本 RFC 锁死」（L122-L137）
    other_says: "effective = lifecycle_allows AND rbac_object_allows AND (ownership_grant OR rbac_wide_grant)（L94-L96，多出对象轴合取项）"
    kind: boundary-overlap
  - with: spec/03-patterns.md#L131-L133
    topic: Level 2 允许的 grant 源集合
    this_rfc_says: §6.1「包括但不限于 ownership、org-scope、sharing、rbac-wide、stakeholder、permission-propagation」（L148）
    other_says: 「Level 2 Core 的 grant 源封闭为 ownership 与 rbac-wide」
    kind: boundary-overlap
  - with: docs/rfcs/RFC-0012-permission-predicate-subset.md#L168-L176
    topic: 负向/deny 形收紧谓词的诊断码归属
    this_rfc_says: §6.1(4) 与 §6.6 —— 语法含 deny/except/revoke → `PAT-PERM-001`（L146, L183）
    other_says: "RFC-0012 §10.1 负向测试表把负向谓词判为 PAT-002（文法层排除），PAT-PERM-001 只保留给 WSB 类违反"
    kind: ordering-conflict
  - with: docs/rfcs/RFC-0009-instance-sharing-permission.md#L137-L149
    topic: sharing 是否已在 Level 2 参与 OR 且有 golden
    this_rfc_says: §10.1 golden 含 sales_assistant/RecordShare 与 sales_manager/managed_orgs 两行（L231-L238）
    other_says: RFC-0009 §6.2 把 `OR(ownership, org_scope, rbac, sharing)` 定为 Specified(L2)；而 conformance/level-2/quote-to-cash/permission-matrix.yaml L29-L34 与 manifest.yaml L44-L49 把 org-scope/sharing 列入 `excluded`
    kind: duplicate-definition
  - with: docs/patterns/rbac.md#L74
    topic: 主体侧多角色叠加（并集单调 / 禁「最后匹配角色覆盖」）
    this_rfc_says: §6.1(3) 单调性只作用于「新增 Pattern 实例或放宽其谓词」（L145）
    other_says: 「多角色 actions 取并集……此不变量是 RFC-0001 单调 OR 在角色轴的投射；Target MUST NOT 采用最后匹配角色覆盖」
    kind: boundary-overlap
  - with: docs/patterns/rbac.md#L88-L89 + spec/03-patterns.md#L224
    topic: 租户/公司边界过滤在权限分层中的层位
    this_rfc_says: 全文无 multi-company / 数据切分轴条款（§6.0 层清单只有三层）
    other_says: "rbac.md L88-L89 称 all_within_tenant 展开为 `predicate=true ∩ 租户边界过滤`，由 multi-company / Kernel 注入；spec L224 又把切分轴与访问轴的正交出处标为 RFC-0001"
    kind: boundary-overlap
owner_escalations:
  - 「读侧跨源合取」（两条独立声明须同时生效）应归 RFC-0001 §6.0 补层位，还是归 RFC-0006（multi-company）/RFC-0002（收紧横切）——涉及跨 RFC 的分层所有权，单份审计无法自决。不推翻 X1 裁决，只提层位缺位的风险。
  - deny / revoke / 临时授权到期（§6.5 Unspecified）是否排期成独立 RFC。当前唯一出路是「删除分享行」（RFC-0009 §4B），它覆盖人工回收、但不覆盖「到期自动失效」，也不覆盖「按记录例外」。
  - "`PAT-PERM-002` / `PAT-PERM-003` 未进入 spec/03-patterns.md §5 诊断总表（L292-L301 只有 PAT-PERM-001），且与 RFC-0012 的 PAT-002/003 分工未定；诊断码登记需 owner 收口。"
  - 双源收口时点：§6 何时改为指向 spec（docs/rfcs/README.md L42-L46 的 08 §4.2 规则）。
evidence_confidence: high
verified: {by: verify-g1, at: "2026-10-18", baseline: 4fbfcf5, claims_checked: 25, corrected: 7, verdict_changed: false}
---

## 1. 一句话结论

代数选型（单调放开 + grant 析取）本身可用，但**现在不能投产**：一是与 `spec/level-2-profile.md` §6 存在**二义真值**（默认基线、分层式两项口径不同，同一 BIR 在两个实现下可见集不同），二是本域三类高频现实需求——**读侧跨源合取**、**例外/收回**、**临时授权到期**——在 §6 里既写不出来也没有受控落点；此外同一条 MUST 散落在 RFC、spec 正文、Level Profile、appendix-b、4 份 registry 条目与 5 份 pattern 文档中，是台账「双源，待收口」里最严重的一处。

## 2. 常用需求走一遍

以下声明均为**示意**（非真实语法），行号指被审 RFC。

**S1「销售只看自己负责的报价」** —— 顺畅。

```yaml
# 示意
- name: Quote
  patterns:
    - crud
    - ownership: { field: owner }
```

§6.2 把 ownership 当作 OR 集合中的最小可见源（L152），golden 已覆盖（conformance/level-2/quote-to-cash/permission-matrix.yaml L17-L20）。无缺口。

**S2「部门经理看本部门，但不含下级」** —— 声明顺畅，**可判定性失败**。

```yaml
# 示意（docs/patterns/org-scope.md L66-L75 蓝本）
- name: org-scope
  params:
    roles: [{ role: sales_manager, predicate: "sales_org in current_user.managed_orgs" }]
```

RFC 层面无障碍（§6.1 L144 把它并进 OR）。但 §6.1(3) 把「不得收紧既有授权」定为 MUST，§6.1(4) 又明说「Validate **不**要求对任意 Expression 做全局语义单调性证明」（L146）。于是**把 `scope: department_and_below` 改成 `own_department`（org-scope.md L97-L111）这一最常见的日常编辑会静默剥夺他人已有可见集**，编译期无任何诊断。这是 S2 的真实卡点，落到 D6。

**S3「成本价只有财务可见」** —— 顺畅，但条款在别处。

```yaml
# 示意
- name: field-security
  params: { fields: [{ field: cost_price, readable_by: [finance] }] }
```

§6.3 的正交式（L161-L169）够用。但「报表/导出通道必须同源执行 FLS」这条 MUST 写在 docs/patterns/field-security.md L402，本 RFC 的分层式里没有取数通道的位置（见 GAP-0001-8）。

**S4「这一条客户临时开放给外部顾问 6 周」** —— **写不出来**。§6.5 直接宣布 deny/临时收回不在范围（L175-L177）；sharing 的 `expires_at` 只是扩展候选（docs/patterns/sharing.md L161）；RFC-0012 §6.0 的谓词子集禁用时间函数，到期谓词无处落地。见 GAP-0001-3。

## 3. 个性化需求走一遍

**P1 制造域两级切分 + 跨界查询仍受公司权限约束**（corpus/systems/infor-epicor.md L46 `EP-13`：「BAQ 显式区分 All Companies（定义可见性）与 Cross-Company（数据跨界，且**仍受用户公司权限约束**）」；同构：dolibarr.md L43 `DL-34`、servicenow.md L34 `SN-22`、odoo.md L50 `OD-34`）。

现实规则形态是 `切分过滤 ∧ (∨ grants)`。本 RFC §6.0 的层清单只有 `State / WSB / allowed_grants` 三项且声明「在本 RFC 锁死」（L137），切分过滤既不是 State 也不是 WSB；spec/03-patterns.md L224 却把「切分轴与访问轴正交」的出处记为 RFC-0001，而 RFC 全文无此内容。落点缺失 → 只能由 Target 私设（等于静默）。

**P2 持凭证即可访问**（corpus/systems/saleor.md L50 `SA-30`：「知 checkout ID 即可改公开字段……与传统 session-owner 不同，**记入权限组合讨论**」）。

语料自己把这条挂到了本 RFC 的讨论面上，但 §6.1 的 grant 谓词形状是 `P_i(op, r, u)`（L141），主体 `u` 是必需自变量；「持有某 secret」不是主体的可判定属性，因此**§6.1 列出的六类 grant 源里没有任何一类能承载能力型授权**，§6.5 又禁止实现提供旁路（L177）。permission-matrix.yaml L22 的 `unauthenticated` 结果值同样在本 RFC 的布尔真值表之外。

## 4. 缺口清单

| ID | 严重度 | 业务场景（谁/什么系统/要表达什么） | 现状为何不行（行号） | 四条内核下的收敛方向（改数据/模板/词汇表优先） | 影响的 spec/pattern/registry |
|---|---|---|---|---|---|
| **GAP-0001-1** | blocking | 集团 ERP：区域经理「能看本区域」，同时合规组声明「并购标的单据只有并购组可见」——两条独立声明必须**同时**生效（OD-32 全局 AND、EP-13、SN-22、SX-30） | §6.1(2) `allowed_grants ⇔ ∨_i P_i`（L144）使任一 grant 单独放开即通过；§4A 的补救「改写进 Expression 内 AND」（L91）要求把两条不同来源的声明**合并成一个谓词**，破坏多源独立声明并污染字段可达性（`current_user.zones` 类属性还得先扩 §RFC-0012 封闭集）；§6.0 分层已声明锁死（L137）无处再加收紧轴 | 词汇表优先：把「收紧轴」（切分/分类/合规过滤）作为 §6.0 分层式的**第三类构造**显式命名并规定其单调方向，由 RFC-0001 认领层位、RFC-0006 认领参数；不在编译器里加合取分支 | spec/03-patterns.md §3.2.1/§3.3（L224）；patterns/registry/multi-company.yaml；docs/patterns/rbac.md L89 |
| **GAP-0001-2** | blocking | 同一份 BIR 交付给两个 Target：内部字典表希望「认证用户全可读」，工单表希望「默认私有」 | §6.2 把无 Pattern 时的语义判 Unspecified 并**要求 Target 在文档里自选默认**（L150-L159）；而按权威顺序更高的 Level Profile（spec/README.md L30-L34）在 spec/level-2-profile.md L99-L100 写死 "record permission is true"。二者口径不同 ⇒ 恰好重新造出 §2 Motivation 第 1 条要消除的「Target 投影口径漂移」（RFC L25） | 一份定义：由 owner 选定唯一默认（建议 Profile 的 allow-by-default 升为 MUST），§6.2 改为指向 spec；Target 文档声明义务删除 | spec/level-2-profile.md L99-L100；spec/03-patterns.md §3.2.1 L128 |
| **GAP-0001-3** | blocking | 律所/CRM：这条客户开放给外部顾问 6 周后自动失效；HR：全员可见薪酬结构，但薪酬类记录除外（行业通用实践：SF restriction-based permission set、Odoo ir.rule 负向 domain） | §6.5 整段宣布不在范围（L175-L177）；§6.1(4) 只做语法形检测，合法收紧（改窄既有谓词）静默通过（L146）；RFC-0012 §6.0 禁否定与时间函数 ⇒ 到期/例外连谓词形状都不存在；RFC-0009 §4B 只给「删分享行」，覆盖人工回收、不覆盖到期与例外 | 承认这是**独立第三态**：建议在 §6 增设「收紧源」词表条目（deny/except/expiry 的形状、与 grant 的优先级、可判定检查），落 registry 参数而非编译逻辑；排期归 owner（见 owner_escalations） | spec/03-patterns.md §3.2.1；docs/patterns/sharing.md L161/L199；RFC-0012 §6.0/§6.4；appendix-b G14 |
| **GAP-0001-4** | major | 主体轴：一人持 3 个角色 / 多 Permission Set，「加角色不能反而看不到」；SAP GRC 互斥角色（WD-24） | §6.1 的单调性只说「新增 Pattern 实例或放宽谓词」（L145），主体侧的角色并集、禁「最后匹配覆盖」、SoD 全部落在 docs/patterns/rbac.md L74 / L203；同一语义第二处真值 | 上收为 §6.1 的一条 MUST（主体侧并集单调），rbac.md 改为引用；SoD 属「任命时校验」另案登记 | docs/patterns/rbac.md；patterns/registry/rbac.yaml L50 |
| **GAP-0001-5** | major | 跨租户可见性：`all_within_tenant` 是否自动包含跨公司？字典表 entity=0 全局共享（DL-34）、Cross-Company 查询（EP-13） | rbac.md L88-L89 说租户边界由 multi-company/Kernel 注入，等于在 pattern 文档里定义了本 RFC 分层式的第四个合取项；spec L224 又把这正交性挂在 RFC-0001 名下（悬空引用） | 把租户边界过滤显式写进 §6.0 层式（收紧、只作用一次），rbac.md 与 registry 改为引用 | docs/patterns/rbac.md L88-L89；spec/03-patterns.md §3.3 L224；patterns/registry/multi-company.yaml |
| **GAP-0001-6** | major | 继承与委派：子类型是否继承父实体声明的 grant 集合；明细随父（SF-25）；明细单行沿维度切片传递（EN-32）；上级看下级（SF-21） | §5 自称「跨 Pattern 的交互规则」（L108-L112），但 §6 只给了平铺 OR，没规定 grant 沿 `extends` / master-detail / Link 的**流入方向与收窄后果**；org-scope.md L281 承认 EN-32 归属在 org-scope 与 propagation 间未定 | 词汇表：在 §6.1 加一句「继承而来的 grant 源与自声明 grant 源同列 OR，收窄只允许发生在收紧轴」；谱系归属交给 RFC-0002/0008，本 RFC 只定合流规则 | docs/patterns/org-scope.md L281；RFC-0002 §6.1；RFC-0008（draft） |
| **GAP-0001-7** | major | 多属主与代建：客户可有多个负责销售（DL-33）、deal 被多用户 follow（PD-02）、助理替销售建单（SA-08） | §6.2 把 ownership 假定为「通常构成最小可见集」（L152）；多属主、`created_by ≠ owner`、代建在代数层无源（rbac.md L204 标 Unspecified）；§6.1 的 `P_i(op,r,u)` 未规定同一源产生多条 grant 时的合取/析取关系 | §6.1(2) 补「同源展开出的多谓词同样取 OR」；多属主槽形态归 ownership/RFC-0020-revision-ownership-ring | docs/patterns/ownership.md L85-L94；docs/rfcs/RFC-0020-revision-ownership-ring.md |
| **GAP-0001-8** | major | 分析通道：报表/聚合/搜索是否继承记录可见集——EP-04 记载「能建 BAQ ≈ 能读全库」的真实事故面；PD-35、SA-32 同精神 | §6.0/§6.3 的真值表只定义单条 `(op, r, u)` 与单字段可见性，聚合/集合化查询通道在本 RFC 无条款；同源 MUST 只写在 field-security.md L402（字段轴），记录轴那份没有 | 在 §6 增设一条 MUST：任何取数通道的可见集 ⊆ `{r | effective(read,r,u)}`；诊断码新增或复用 PAT-PERM-003 | docs/patterns/field-security.md L402；spec/03-patterns.md §3.2.1；RFC-0012 §6.3（compileScope） |
| **GAP-0001-9** | minor | 投产验证：审计者按 §10 找 golden 复现四源 OR | §3 L48-L52 宣称 manifest 条目 `expr.permission.composition_algebra`、`predicates: [ownership, sharing, org_scope, rbac]`；实际 manifest.yaml L38-L49 的 id 是 `permission.composition_algebra`、`record_grants: [ownership, rbac_wide]`，org-scope/sharing 在 `excluded`；matrix 用 `model: monotone_allow`（RFC 用 monotone_relaxation），且 §10.1 表中的 sales_assistant / manager-本部门两行不存在 | 改数据优先：把 RFC §3/§10 的引用对齐真实工件；`PAT-PERM-002/003` 补进 spec §5 总表 | conformance/level-2/quote-to-cash/{manifest.yaml,permission-matrix.yaml}；spec/03-patterns.md §5 L292-L301 |
| **GAP-0001-10** | minor | 术语一致性：同一宽 grant 有四种写法 | §3 L56 `rbac(tenant-all)`、§6.1 `rbac-wide`（L148）、Profile/spec/rbac 参数 `all_within_tenant`、manifest `rbac_wide` | 词汇表统一为 `all_within_tenant`，RFC 内其余写法作别名删除 | spec/level-2-profile.md §6；spec/00-conventions.md §3.2 |

**双源重复条目清单**（台账 L54「双源，待收口」的具体化）：同一条「单调 OR + State/WSB 只能收紧 + 字段正交」MUST 目前出现在 6 处且口径互异——RFC-0001 §6.0–6.6（L122-L186）、spec/03-patterns.md §3.2.1（L110-L134）、spec/level-2-profile.md §6（L58-L67）、spec/appendix-b-open-decisions.md §6（L190-L192）、patterns/registry/{rbac.yaml L68, ownership.yaml L60, org-scope.yaml L13/L133/L177/L300, sharing.yaml L12-L20/L153}、docs/patterns/{rbac L15/L74/L155, ownership L60/L132, org-scope L220, sharing L124, field-security L410}。按「一份定义」内核，默认判错，收口方向为 spec 单一真值 + 其余改引用。

## 5. 与相邻 RFC 的关系

只陈述 front matter 已登记的交叠，不作裁决：

- **RFC-0002**（`accepted`）：§6.0 的分层式与 RFC-0002 §6.4 的 WSB 合取式（RFC-0002 L133-L146、spec §3.2.2 L161-L168）逐字重复；`PAT-PERM-001` 的触发条件在 RFC-0001 §6.6（L183，「grant 参数含 deny 形」）、RFC-0002 §6.6（L169，「WSB 违反单调性」）与 spec 内部三处（L129 / L191 / L300）各写一套口径。
- **RFC-0009**（`accepted`）：本 RFC §6.1 L148 与 RFC-0009 §6.2 L137-L149 都主张 sharing 已在 L2 OR 集合内；spec §3.2.1 L131-L133 与 conformance `excluded` 主张相反。三层（RFC / Profile / 测试工件）互指。
- **RFC-0012**（`draft`）：本 RFC §6.1(4) 的「语法形 deny 检查」被 RFC-0012 §6.4 接管（改判 `PAT-002`，PAT-PERM-001 只留兜底）；其 §6.0 子集禁否定/禁函数同时收紧了本 RFC §6.1 声明的「纯 Expression」上界——这也使 spec/04-expressions.md §4.1 的 `subtree(current_user)` 注入函数（L119-L132）在 Profile 的 L2-EXPR-001（禁成员遍历与调用，spec/level-2-profile.md L63-L69）下不可用。
- **Kernel / X3**：§5 L114 已声明不越界，未发现冲突。

## 6. 第三方复核记录（2026-10-18 核实轮）

复核人：verify-g1 · 基线提交 4fbfcf5 · 复核条目 25（front matter 11 / 缺口 10 / 抽样 4）

| # | 条目 | 原报告结论 | 复核判定 | 证据 | 处置 |
|---|---|---|---|---|---|
| 1 | cc#1 默认可见性 | Profile 写死 true，RFC 判 Unspecified | 成立 | spec/level-2-profile.md:99-100 "If no record-grant Pattern is declared, record permission is true." | 无改动 |
| 2 | cc#2 effective 分层 | Profile 多出对象轴合取项 | 成立 | level-2-profile.md:94-96 "AND rbac_object_allows AND (ownership_grant OR rbac_wide_grant)" | 无改动 |
| 3 | cc#3 grant 源封闭 | L2 Core 仅 ownership + rbac-wide | 成立 | spec/03-patterns.md:131-132 原文 | 无改动 |
| 4 | cc#4 deny 诊断归属 | RFC-0012 判 PAT-002，PAT-PERM-001 留 WSB | 成立 | RFC-0012:171-173 诊断表；§10.1 负向表见 L220-226 | 无改动 |
| 5 | cc#5 sharing 是否在 L2 OR | RFC-0009 与 conformance 相反 | 成立 | RFC-0009:137-147；permission-matrix.yaml:29-34；manifest.yaml:44-49 | 无改动 |
| 6 | cc#6 多角色并集 | 角色轴投射 | 成立 | docs/patterns/rbac.md:74 "各角色授予的 actions 取并集" | 无改动 |
| 7 | cc#7 租户边界层位 | rbac.md 定义第 4 个合取项 | 部分成立 | rbac.md:88 才含展开式，L89 是续句；RFC-0001 全文仅 L237 出现「租户」 | 已改行号 L88-L89 |
| 8 | escalation 1 跨源合取归属 | 需 owner 定层位 | 成立（无法自决） | GAP-0001-1 已举证 RFC:144/91/137 | 无改动 |
| 9 | escalation 2 revoke/到期排期 | §6.5 Unspecified | 成立 | RFC-0001:175-177 | 无改动 |
| 10 | escalation 3 诊断码登记 | spec §5 总表只有 PAT-PERM-001 | 成立 | spec/03-patterns.md:292-301（Grep 与 awk 读表双查） | 无改动 |
| 11 | escalation 4 双源收口时点 | README 台账规则 | 成立 | docs/rfcs/README.md:42、54 | 无改动 |
| 12 | GAP-0001-1 | blocking：无法表达跨源合取 | 成立 | RFC:144 `allowed_grants ⇔ ∨_i P_i`；RFC:91；RFC:137 | 无改动 |
| 13 | GAP-0001-2 | blocking：默认基线二义真值 | 成立 | RFC:150-159 vs profile:99-100 | 无改动 |
| 14 | GAP-0001-3 | blocking：deny/到期无表达 | 成立 | RFC:175-177、146；RFC-0012:129 禁函数/否定 | 无改动 |
| 15 | GAP-0001-4 | major：角色轴并集第二真值 | 成立 | rbac.md:74、203 | 无改动 |
| 16 | GAP-0001-5 | major：租户边界第四合取项 | 成立 | rbac.md:88-89；spec/03-patterns.md:224 | 已改行号 L88-L89 |
| 17 | GAP-0001-6 | major：继承/委派未定 | 成立 | RFC:108-112；org-scope.md:281 "归属…未定" | 无改动 |
| 18 | GAP-0001-7 | major：多属主/代建 | 成立 | PD-02 见 pipedrive.md:12；DL-33 见 dolibarr.md:41；rbac.md:204 | 无改动 |
| 19 | GAP-0001-8 | major：分析通道无条款 | 成立 | 双查 RFC 全文 报表/聚合/导出/搜索 = 0 命中（Grep + /usr/bin/grep -E）；field-security.md:402 | 无改动 |
| 20 | GAP-0001-9 | minor：§10.1 两行不存在 | 成立 | manifest.yaml:38-42 vs RFC:47-52；permission-matrix.yaml 全表无 sales_assistant | 无改动 |
| 21 | GAP-0001-10 | minor：宽 grant 三种写法 | 部分成立 | RFC 全文 "tenant-all" 仅 L56 一处（Grep 与 /usr/bin/grep -E 同结果），§1 无此词 | 已改论断（删 §1，三种→四种） |
| 22 | 抽样：双源清单 field-security L13 | 该处承载同一条 MUST | 部分成立 | field-security.md:13 为「它适合以下场景：」；正交句在 L410 | 已改行号 L410 |
| 23 | 抽样：manifest 与 RFC §3 | RFC 引用的 id/predicates 与真工件不符 | 成立 | manifest.yaml:38-42 `permission.composition_algebra` / `record_grants: [ownership, rbac_wide]` | 无改动 |
| 24 | 抽样：rbac.md L74 | 多角色并集为 RFC-0001 投射 | 成立 | rbac.md:74 原文 | 无改动 |
| 25 | 抽样：grant 源数量 | 正文称「四类」 | 不成立 | RFC:148 列六类（ownership/org-scope/sharing/rbac-wide/stakeholder/permission-propagation） | 已改论断 四→六 |

本节小结：成立 21 / 部分成立 3 / 不成立 1；verdict 保持 conflicts，理由：默认基线与分层式两处二义真值经复核均成立，未见可撤销的冲突证据。

<!-- reviewer-isolated: 本报告结论只对本 RFC 负责，跨份裁决交给汇总轮 -->
