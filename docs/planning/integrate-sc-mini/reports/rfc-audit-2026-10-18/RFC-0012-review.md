---
audit: rfc-audit-2026-10-18
rfc: RFC-0012
title: Permission Predicate Subset（权限谓词子集）
status_in_index: draft
verdict: not-expressive
scores: {D1: 2, D2: 4, D3: 2, D4: 2, D5: 4, D6: 3}
blocking_gaps: [GAP-0012-1, GAP-0012-2]
corpus_checked: [corpus/systems/salesforce.md, corpus/systems/odoo.md, corpus/systems/servicenow.md, corpus/systems/workday.md, corpus/systems/erpnext.md, corpus/systems/dolibarr.md]
spec_checked: [spec/04-expressions.md#2, spec/04-expressions.md#3.4, spec/04-expressions.md#4.1, spec/04-expressions.md#4.2, spec/03-patterns.md#3.2.1, spec/03-patterns.md#3.2.2, spec/03-patterns.md#5, spec/level-2-profile.md#4, spec/appendix-b-open-decisions.md#G14]
cross_cutting_claims:
  - with: spec/04-expressions.md
    topic: 权限谓词允许的形状（注入函数/子树）
    this_rfc_says: "§6.0 L129「禁用任意函数调用、跨实体路径」；§5 L98 门控子集、L103 文法 ⊆ Expression"
    other_says: "L130-133 `customer.owner in subtree(current_user)` 作为「SRA L3-P 权限谓词」示例给出；L208 Level 3 注入函数「MAY（待 RFC 裁决）」"
    kind: duplicate-definition
  - with: spec/level-2-profile.md
    topic: Level 2 符合性口径
    this_rfc_says: "头部 L10「Conformance: Level 2（org-scope / sharing）」"
    other_says: "L2-EXPR-001（L63-71）Level 2 仅标量 CEL；L103 CurrentSubject 只提供 `{id, roles}`；L18-19 multi-hop 与注入函数明确 out of scope"
    kind: ordering-conflict
  - with: docs/patterns/field-security.md
    topic: field-security `when` 的地位与形状
    this_rfc_says: "§6.1 L140「候选 / 未定：若引入，MUST ⊆ permission_predicate」"
    other_says: "L120/L396 已落地为「`when` 条目 MUST 符合 permission_predicate 子集」；示例形状是 `state: [draft, revision]` / `[review]` 状态列表 + 角色列表（L110-114）——不是 §6.0 文法中的任何 conjunct"
    kind: boundary-overlap
  - with: docs/patterns/stakeholder.md, docs/patterns/org-scope.md
    topic: 域表达式示例与子集文法的一致性
    this_rfc_says: "§6.0 L129 禁「字面量与字段间的任意比较」"
    other_says: "stakeholder.md L101 `type in ['special_type']`、org-scope.md L110 `via ∈ <显式列表>`、L111 `predicate: true` 均为 field×literal / 布尔字面量形；两文档 L163/L119 同时又写 MUST ⊆ permission_predicate"
    kind: duplicate-definition
  - with: docs/patterns/org-scope.md
    topic: "`current_user` 封闭属性集的管辖权"
    this_rfc_says: "§6.2 L148-158 初始五属性，扩展属性 MUST 经规范版本演进；§11 L243 又把「完整清单」归属 Expression/时态 RFC"
    other_says: "org-scope.md L101 `managed_orgs_attr: path` 允许实例级任意上下文路径（Target 声明即可），L119 又内联复述封闭集"
    kind: boundary-overlap
  - with: docs/rfcs/RFC-0009-instance-sharing-permission.md
    topic: sharing `predicate` 的方言
    this_rfc_says: "§6.1 L137 sharing predicate MUST ⊆ 子集；§9 L208 `contains` 归一为 `current_user.id in shared_with`"
    other_says: "RFC-0009（accepted）L116 只写 `predicate: expr`，未登记被 RFC-0012 修订；RFC-0009 头部无 Amends 行，RFC-0012 头部 Amends 仅列 RFC-0001/0002"
    kind: boundary-overlap
  - with: spec/03-patterns.md, docs/patterns/notification.md
    topic: PAT-002/PAT-003 触发条件与 grant 源枚举
    this_rfc_says: "§6.4 L172-173 PAT-002=「谓词形状超出 permission_predicate」；§6.3 L164 grant 源枚举为 org-scope/sharing/stakeholder L2-D/ownership/propagation 五项"
    other_says: "spec/03 L297-298 PAT-002/003 为通用 params/requires 码；§3.2.2 L145 grant 源另含 rbac-wide 与 stakeholder L2-E；notification.md L126「when 不合谓词方言 → PAT-002」另立一处未定义的「谓词方言」（RFC-0012 §6.1 L141 明确通知条件不强制子集）"
    kind: terminology-drift
owner_escalations:
  - 四份 pattern 文档（sharing.md L101/L113、org-scope.md L119/L121、stakeholder.md L163/L167、field-security.md L120/L396）已把 draft 状态的 RFC-0012 条文以 MUST 口径吸收；现行效力（spec/08 权威顺序）如何处置需 owner 裁定，审查者不自决。
  - "`current_user` 封闭属性集的唯一落点（RFC-0012 §6.2 vs §11 让渡的 Expression/时态 RFC）归属未一，需 owner 指定单一真值文件。"
  - 是否为子集增设 `field == literal` / `field in literal_set` 常量类属本 RFC 选型裁决层（语料 SF-22 自身的 criteria 形在现子集外），超出审计 agent 权限，需 owner 拍板。
  - 时间窗口/到期授权（WD-02、G14）是否允许临时 declared escape，涉 G14 已裁边界（RFC-0023 accepted 部分），不推翻裁定，只提风险。
evidence_confidence: high
verified: {by: verify-g7, at: "2026-10-18", baseline: 4fbfcf5, claims_checked: 20, corrected: 11, verdict_changed: false}
---

# RFC-0012 审查报告

## 1. 一句话结论

子集对「归属/部门/角色/组织范围」主干收编干净、静态可判定（采纳 Alternative A 的论证成立），但**按 §6.0 现文法，本域最高频的「记录字段值条件」类规则（state/amount/company 等 field×literal 比较）整类写不出来**，且超出子集时的逃生口（§5 L109）只有一句话、无形状无诊断、与 §6.3 compileScope MUST 直接冲突；叠加与 spec/04、level-2-profile、四份 pattern 文档的七处双源/倒挂（见 front matter），现稿不能投产——verdict = not-expressive（draft 阶段补齐常量比较类 + 收编逃生口即可回到 pass-with-gaps）。

## 2. 常用需求走一遍

场景一「销售只看自己部门的单据」（OD-31/SF-21，Q2C 原型）——**顺畅**：

```yaml
- name: org-scope
  params:
    via: department_id
    scope: own_department        # 展开为 via in current_user.orgs
```

子集形状 `field in user_attr_set`（RFC-0012 L61）覆盖，迁移表 L207 确认零修改。

场景二「只看已结单 / 高额单再收窄」（Odoo ir.rule `[('state','=','done')]`，OD-31/OD-41；SF criteria-based sharing「Amount>10000 共享给华北组」，SF-22，salesforce.md L35；ERPNext 条件式规则，EN-23/EN-25，erpnext.md L29-31）——**写不出来**：

```yaml
# 示意：field-value 条件，§6.0 无对应 conjunct
predicate: "state == 'done'"          # field × 字面量 → L129 禁用
predicate: "amount > 10000"           # 任意比较 → L129 禁用
```

§9 L208 对 stakeholder 现例 `type in ['special_type']` 的迁移说明只处理了 `current_user.org` 一侧（该侧本来就合法，见 stakeholder.md L101），真正越界的 field×literal 一侧无任何目标形状给出。此即 GAP-0012-1（blocking）。

场景三「把我的单子共享给张三/某组」（SF-23、SN-32/SF-06 组属主）——**顺畅**：

```yaml
- name: sharing
  params:
    via: RecordShare
    predicate: "current_user.id in shared_with"    # user_attr in field，L62
```

`contains`→`in` 归一（L208）与 RFC-0009 L204 示例一致。附注：审计要点里的「聚合阈值（金额>10000 走更高层级）」属 approval `when`（approval.md L403 `when` type=expression），RFC-0012 §6.1 正确地不管辖非授权面，但消费点表（L135-142）未列 approval 行、未明说豁免，边界宜补一行声明（打磨项）。

## 3. 个性化需求走一遍

机制一：ServiceNow「ACL 内嵌脚本 + Access Analyzer 对含脚本 ACL 标警」（SN-23，servicenow.md L35；SN-20 顺序求值 L32）。对照本 RFC：脚本类超集需求应走 §5 L109 的 Declared Function / Target 扩展——**方向有、落点无**。RFC-0009 accepted 的 declared function/service（机制）可用，但「作为权限 grant 的声明形状、诊断码、§6.3 compile_scope 豁免口径」全部未写：按 §6.3 L164 字面，任何记录级 grant 源 MUST `compile_scope: query`，而 declared-function grant 是否可编译为 WHERE 析取无契约（spec/04 L140 只说含注入函数时 MAY 预展开）——要么违规、要么不受管，二义。SN-23 的产品先例（允许脚本 + 平台自己标警）恰说明逃生口必须**存在且可见**。见 GAP-0012-2（blocking）。

机制二：ERPNext「User Permissions 按引用值切片并沿 Link 传递——凡引用该 Territory 的单据一并过滤」（EN-32，erpnext.md L39）与 Workday「Segment-based 安全组（按数据切片成组）」（WD-31，workday.md L43）。子集内 `field == user_attr` 只覆盖「单据自身字段 × 用户属性」一跳直连；跨引用链的传递形态被 L129 跨实体禁令排除，spec/03 L209 也把 org-scope 整体标为 Unspecified。RFC-0012 未声明其替代落点（物化 sharing 行？propagation？），仅在 §11 L244 把 criteria 物化「另议」。另「客户本人只看自己的工单」（OD-35，odoo.md L50；DL-35，dolibarr.md L43）需 `current_user` 携外部身份链接属性（contact/partner），不在 §6.2 封闭集且入集判据未给。

## 4. 缺口清单

D4 重点——**重复定义条目盘点（RFC-0012 vs spec/04 及相关落点）**：
(a) 权限谓词形状：RFC-0012 §6.0（L120-129） vs spec/04 §2（L26-41）+ §6 示例（L183-193，含 `exists()` 宏与注入函数形）+ §3.4 L103「权限谓词挂点 Unspecified」；(b) 子集文法落点：RFC-0012 §7 L183 拟写入 spec/04，而 spec/04 L58 已自领「权限谓词的字段可达性子集」；(c) `current_user` 属性集：§6.2 五属性 vs level-2-profile L103 `{id, roles}` vs org-scope.md L119 内联复述 vs L101 `managed_orgs_attr` 任意路径；(d) 投影口径：RFC-0012 §6.3 MUST query 编译 vs spec/04 §4.2 L140「查询改写 MAY（含注入函数时 MAY 预展开）」；(e) 诊断码：§6.4 的 PAT-002/003/PAT-PERM-001/003 vs spec/03 §5（L294-301，PAT-PERM-002/003 未登记）与 RFC-0001 L183-185（PAT-PERM-001 条件句更宽、PAT-PERM-003 措辞不同）；且 PAT-PERM-002/003 在 `internal/diagnostic/codes.go` 亦无条目（码表只登记到 PAT-PERM-001，codes.go:134）；(f) compileScope：§6.3 vs sharing.md L113、org-scope.md L121、stakeholder.md L167 三处逐字复制；(g) 单一语言原则：spec/04 §1 L12「一种 Expression 复用全栈」含权限谓词 vs 本 RFC 权限面另立更窄门控子集（OD-41 复用面解释分叉）。

| GAP-ID | 严重度 | 业务场景 | 现状为何不行（证据行号） | 收敛方向（数据/模板/词汇表优先） | 影响文件 |
|---|---|---|---|---|---|
| GAP-0012-1 | blocking | 「只看已结单」「公司账套内」「金额>10000 的高额单共享」（OD-31/OD-41；SF-22；EN-23/EN-25） | §6.0 L129 禁 field×字面量任意比较；§9 L208 迁移对 `type in [...]` 无目标形；自家 pattern 例已超纲（stakeholder.md L101、org-scope.md L110-111） | 词汇表扩容：增设 `field == literal` / `field in literal_set` 合取类（保持正合取、无否定，单调性与 WHERE 编译性质不破坏，RFC-0001 §6.1(4) 检查不受影响）；同步 §6.0/§10.1/schema | spec/04-expressions.md、spec/03-patterns.md §3.2、docs/patterns/{stakeholder,org-scope,field-security}.md |
| GAP-0012-2 | blocking | 「我下属子树内全部客户」（SRA L3-P，spec/04 L131）、「我的客户的合同」（EN-32）、「临时开放 6 周」（见 RFC-0001 审查 S4，同源于本 RFC §11 L243 让渡项） | §5 L109 逃生口一句话无规范文本；§6.3 L164 对全部 grant 源 MUST `compile_scope: query`，escape grant 无豁免/无诊断；与 spec/04 §4.1/§4.2 的注入函数权限用例正面相撞（§4.1 L128-133、§4.2 L140、§7 L208） | 增设 §6.5：escape grant 的 BIR 形状（引用 RFC-0009 Declared Function，pure+bounded 签名复用 spec/04 §4.1 L126 约束）、`compile_scope: check`（非 query）显式声明 + warning 码（仿 SN-23 Access Analyzer 标警），list 口径降级可见 | spec/04-expressions.md §4.1/§4.2、RFC-0002（L3-P）、docs/patterns/permission-propagation.md、sharing.md |
| GAP-0012-3 | major | Level 2 目标产品按 Profile 验收 org-scope/sharing 谓词 | 头部 L10 声称 Level 2，但 level-2-profile L63-71 仅标量 CEL（无 `in`/成员访问）、L103 subject 只有 `{id, roles}`、L18-19 注入函数出界；spec/03 L131-132/L209/L212 亦声明 org-scope/sharing 未入 Profile | 符合性声明改为「随 Profile 版本演进纳入」，或推 level-2-profile 扩容——二者必须动一个，不能并存 | spec/level-2-profile.md、spec/03-patterns.md §3.2 |
| GAP-0012-4 | major | 「本部门及以下 / 全部」展开（org-scope 五档，org-scope.md L105-111） | §6.0 L126 `scope_enum` 合取的求值语义在本 RFC 未定义；org-scope.md 展开表却给出 `predicate: true` 与 `via ∈ <显式列表>`——两个都不在 §6.0 文法内 | §6.0 增加布尔常量 `true` 合取类并显式引用 org-scope 展开表为唯一落点（RFC-0012 §7 L185 已指向 org-scope 修订，应改为「本文只引表不引语义」） | spec/04-expressions.md、docs/patterns/org-scope.md |
| GAP-0012-5 | major | 门户外部身份（OD-35/DL-35）、跨公司用户（OD-34/DL-34）、`managed_orgs_attr` 自定义上下文 | 封闭集判据与唯一落点双源（§6.2 vs §11 L243 vs profile {id,roles} vs org-scope.md L101 任意路径通道），属性准入实际无规则 | 词汇表单源：属性集写入 spec/04（本 RFC 让渡），pattern 文档只引用；`managed_orgs_attr` 或收编进属性注册机制、或废除 | spec/04-expressions.md、spec/level-2-profile.md、docs/patterns/org-scope.md |
| GAP-0012-6 | minor | 时间窗口「本季度」、共享到期（WD-02/WD-03；SN-20） | §6.0 禁时间函数、§11 L243 仅让渡，无过渡声明：作者写出 `created_at >= quarter_start` 时得到什么诊断未定 | §6.4 加一条 info/warning（超期谓词按 escape 走 GAP-0012-2 通道），并在 §11 标注 interim | spec/appendix-b（G14 关联） |
| GAP-0012-7 | minor | 谓词写法口径 | §2 L26/L33 与 spec/04 L188 用裸 `current_user`、`contains`，§6.0 L121-125 只认 `current_user.<attr>` 与 `in`；§10.1 L225 注解把 `zones` 拼成 `zooes`（示例本身拼写正确） | 统一示意文本用 §6.0 正规形；别名归一表（contains→in）显式列出 | 本 RFC 文本层 |

## 5. 与相邻 RFC 的关系

仅陈述 front matter 登记的交叠，不裁决：与 **spec/04-expressions.md** 存在权限谓词形状、子集文法落点、投影口径、属性集四类双源（GAP 盘点 a-d）；与 **RFC-0001**（accepted）是 §6.1(4) deny 静态检查的接管关系，PAT-PERM-001/003 条件句两处不同（e 类），monotone-OR 纪律本身不重开；与 **RFC-0002**（accepted）共享 compileScope 与 grant 源枚举，但枚举成员两处不一致、L3-P subtree 谓词与本子集文法相撞（g 类 + GAP-0012-2）；与 **RFC-0009**（accepted）在 sharing `predicate` 方言上构成修订未登记（front matter 第 6 条）；与 **RFC-0006**（draft）的租户边界注入相邻：rbac.md L89 明确 `all_within_tenant` 展开为 `predicate: true` ∩ 租户边界过滤、边界由 multi-company/Kernel 注入；RFC-0006 L162-164 只声明 multi-company 约束数据归属、`cross_partition` 不构成访问 grant，未使用 `permission_predicate` 一词；本 RFC §6.1/§6.3 未列该注入通道与其谓词形态的关系；与 **docs/patterns/{org-scope,sharing,stakeholder,field-security,notification}.md** 存在 draft RFC 被按 MUST 吸收、示例反噬文法、PAT-002 方言语义漂移三类倒挂（front matter 第 3、4、7 条）。

## 6. 第三方复核记录（2026-10-18 核实轮）

复核人：verify-g7 · 基线提交 4fbfcf5 · 复核条目 20（front matter 7 / 缺口 7 / 抽样 6）

| # | 条目 | 原报告结论 | 复核判定 | 证据 | 处置 |
|---|---|---|---|---|---|
| 1 | claim1 权限谓词形状 vs spec/04 | §6.0 L129 禁函数/跨实体；§5 L98 文法 ⊆ Expression | 成立 | `RFC-0012:129`「禁用…任意函数调用…跨实体路径」；`spec/04-expressions.md:130-133` SRA L3-P 注入函数示例、`:208` 注入函数 MAY；文法 ⊆ Expression 实在 `RFC-0012:103` | 已改行号（L98 → L98/L103） |
| 2 | claim2 Level 2 符合性 | 头部 L10 称 Level 2，Profile 不纳入 org-scope/sharing | 成立 | `level-2-profile.md:18-21` org-scope/sharing out of scope；`:63-71` 仅标量 CEL；`:103` `{id, roles}`；`RFC-0012:10` | 无改动 |
| 3 | claim3 field-security `when` 形状 | L120/L396 已落地 MUST；形状为 `state: [draft, review]` + 角色列表 | 成立 | `docs/patterns/field-security.md:120`「MUST 符合 permission_predicate 子集」、`:396` 同；示例实际是 `:110-114` `state: [draft, revision]` / `[review]` | 已改引文（`[draft, review]` → `[draft, revision]` / `[review]`） |
| 4 | claim4 域示例越出子集 | stakeholder/org-scope 示例含 field×literal、布尔字面量 | 成立 | `stakeholder.md:101` `type in ['special_type']`；`org-scope.md:110` `via ∈ <显式列表>`、`:111` `predicate: true`；两文档 `:163`/`:119` 又写 MUST ⊆ | 无改动 |
| 5 | claim5 `current_user` 封闭集双源 | §6.2 五属性 vs §11 让渡 vs org-scope 任意路径/内联复述 | 成立 | `RFC-0012:148-158`、`:243`；`org-scope.md:101` `managed_orgs_attr`、`:119` 封闭集复述 | 无改动 |
| 6 | claim6 RFC-0009 修订未登记 | RFC-0009 L116 只写 `predicate: expr`，无 Amends | 成立 | `docs/rfcs/RFC-0009…md:116`「predicate: expr」；该文件头部 1-11 行无 Amends 行；`RFC-0012:8` Amends 仅 0001/0002 | 已改论断（补「RFC-0009 头部无 Amends 行」） |
| 7 | claim7 PAT-002/003 条件漂移 | notification L126 指「第三种方言」 | 部分成立 | `spec/03-patterns.md:297-298` 是通用 params/requires 码；`:145` grant 源含 rbac-wide/L2-E；`notification.md:126` 复用 PAT-002 但未定义「谓词方言」；`RFC-0012:141` 已豁免通知条件 | 已改论断（「第三种方言」→「未定义方言」，并注明 §6.1 L141 豁免） |
| 8 | GAP-0012-1 · blocking | field×literal 整类不可表达 | 成立 | `RFC-0012:129` 禁「字面量与字段间的任意比较」；`stakeholder.md:101`；`org-scope.md:110-111`；`salesforce.md:35` SF-22 criteria | 无改动 |
| 9 | GAP-0012-2 · blocking | escape 口无形状/无诊断，与 compileScope 冲突 | 部分成立 | `RFC-0012:109`（escape 一句话）、`:164`（MUST `compile_scope: query`）；`spec/04:140` 说含注入函数时查询改写 MAY 预展开 → 「恒不可编译」不成立，但「无契约」成立 | 已改论断（「恒不可编译」→「可编译性无契约」） |
| 10 | GAP-0012-3 · major | 头部 Level 2 与 Profile 排除相抵 | 成立 | `level-2-profile.md:18-21/63-71/103`；`spec/03-patterns.md:131-132`「org-scope、sharing…不属于本 Profile」、`:209` org-scope Unspecified、`:212` sharing 未纳入 | 已改行号（L108 → L131-132，补 L209） |
| 11 | GAP-0012-4 · major | `scope_enum` 展开语义未定义 | 成立 | `RFC-0012:126` `scope_enum`；`org-scope.md:105-111` 展开表含 `predicate: true`/`via ∈ <显式列表>` | 无改动 |
| 12 | GAP-0012-5 · major | 封闭集判据与唯一落点双源 | 成立 | `RFC-0012:148-158`、`:243`；`level-2-profile.md:103`；`org-scope.md:101/119` | 无改动 |
| 13 | GAP-0012-6 · minor | 时间窗口无过渡诊断 | 成立 | `RFC-0012:129` 禁时间函数、`:243` 仅让渡；§6.4 无对应码 | 无改动 |
| 14 | GAP-0012-7 · minor | §10.1 L225 示例拼写为 `zooes` | 部分成立 | `RFC-0012:225` 示例本身写 `zones`，拼错的是同行注解「zooes 非封闭属性」 | 已改论断（「例中」→「注解」） |
| 15 | 场景一 corpus 锚点 | OD-31/OD-31、SF-21 | 部分成立 | `odoo.md:45` OD-31（ir.rule）；`salesforce.md:34` SF-21（角色层级）；原引重复 OD-31 | 已改论断（OD-31/OD-31 → OD-31/SF-21） |
| 16 | 场景二语料 | SF-22、EN-23/EN-25 行号 | 成立 | `salesforce.md:35` SF-22；`erpnext.md:29` EN-23、`:31` EN-25；`odoo.md:45` OD-31 | 无改动 |
| 17 | 场景三与审批边界 | RFC-0009 L204 示例；approval.md L403 `when`=expression | 成立 | `RFC-0009…md:204`「current_user.id in shared_with」；`docs/patterns/approval.md:403`「`when` type = `expression`」 | 无改动 |
| 18 | §3 引 spec/03 L70 | 「org-scope 的 multi-dimension 仍 Unspecified」 | 不成立 | `spec/03-patterns.md:70` 是 `PatternRegistry ::= PatternDef+` 代码块；org-scope 的 Unspecified 实在 `:209` | 已改行号（L70 → L209，并删「multi-dimension」限定） |
| 19 | §4(e) 诊断码条件句 | RFC-0001 L183-185「同码不同条件句」 | 部分成立 | `RFC-0001:183-185`：PAT-PERM-001 条件更宽、PAT-PERM-003 仅措辞不同；`internal/diagnostic/codes.go:134` 只登记 PAT-PERM-001，002/003 无条目 | 已改论断（细化为 001/003 之差，并补码表反证） |
| 20 | §5 RFC-0006 租户边界引文 | RFC-0006 L164 支持「租户边界过滤由数据轴注入、非 permission_predicate」 | 部分成立 | `RFC-0006…md:162-164` 只讲 multi-company 约束数据归属、`cross_partition` 不构成访问 grant，无 `permission_predicate`/租户边界过滤句；该说实在 `docs/patterns/rbac.md:89` | 已改论断（改指 rbac.md:89，RFC-0006 降为相邻说明） |

本节小结：成立 13 / 部分成立 6 / 不成立 1；verdict 保持 **not-expressive**，理由：GAP-0012-1（field×literal 整类不可表达）与 GAP-0012-2（escape 口无规范形状）的核心证据均可逐行验证，本轮纠正只涉及行号、引文形状与两处过度概括。

<!-- reviewer-isolated: 本报告结论只对本 RFC 负责，跨份裁决交给汇总轮 -->
