---
audit: rfc-audit-2026-10-18
rfc: RFC-0002
title: "RFC-0002: Permission Propagation, Controlled-by-Parent, and Write-Scope Binding"
status_in_index: accepted
verdict: pass-with-gaps
scores: {D1: 3, D2: 3, D3: 3, D4: 2, D5: 4, D6: 3}
blocking_gaps: [GAP-RFC-0002-1]
corpus_checked: [corpus/systems/salesforce.md, corpus/systems/odoo.md, corpus/systems/servicenow.md, corpus/systems/workday.md, corpus/systems/infor-epicor.md, corpus/systems/erpnext.md, corpus/systems/pipedrive.md]
spec_checked: [spec/03-patterns.md#3.2.1, spec/03-patterns.md#3.2.2, docs/patterns/permission-propagation.md, docs/patterns/ownership.md, docs/patterns/master-detail.md, docs/patterns/tree.md, docs/patterns/stakeholder.md, patterns/registry/permission-propagation.yaml, docs/rfcs/README.md#规范落点台账]
cross_cutting_claims:
  - with: spec/03-patterns.md#3.2.2
    topic: §6 全部 MUST 的规范文本承载处与现行符合性效力
    this_rfc_says: "以下条款对 Level 2 为规范性要求（RFC L108；表头 L10 标 Conformance = Level 2 MUST）"
    other_says: "Not included in BM Spec 0.3.0-rc.1 Level 2 Core，不能据此声明当前 Level 2 能力（spec L139-140；§3.2.1 L131-132 把本域全部 grant 源与 WSB 排除在 Profile 外）"
    kind: ordering-conflict
  - with: RFC-0005
    topic: L3-C 归约语义与 Expand/schema 的归属
    this_rfc_says: "check/list/subjects 归约到父的 Expand、schema 字段未落地，依赖 RFC-0005 schema 波次（RFC L240）"
    other_says: "L3-C 运行时语义细节 → RFC-0002（accepted；依赖本 RFC 强度位落地）（RFC-0005 L315；门控见其 L222）"
    kind: boundary-overlap
  - with: RFC-0012
    topic: WSB 写侧谓词的语法归属
    this_rfc_says: "write_scope.fields 仅为 informative 候选，拟写值须 ∈ current_user 授权组织集，完整参数语法不锁死（RFC L148-158）"
    other_says: "「谓词在写侧（WSB）的复用边界」列为 Open Question、归属 RFC-0002 家族（RFC-0012 L246；其子集文法 L120-129 禁否定/跨实体）"
    kind: boundary-overlap
  - with: docs/patterns/permission-propagation.md | patterns/registry/permission-propagation.yaml
    topic: 传导引用图无环断言（PAT-INV-001）与 L3-P↔L3-C 全局事后断言
    this_rfc_says: "§6.6 诊断表只有 PAT-CONFLICT-001 / PAT-PERM-001 / PAT-003 三码（RFC L166-170），无环项；§11 未登记环问题"
    other_says: "全库传导引用图无环，违者 PAT-INV-001，Validate 波次全局断言（pattern L121、L137；registry L151-154、L189-201）"
    kind: boundary-overlap
  - with: RFC-0013
    topic: 传导 rules[].role 的可解析形状
    this_rfc_says: "传导 role / 推导 role 在源或本字典不可解析 → PAT-003（RFC L170），未定义角色引用语法"
    other_says: "role_code 采用 [group.]model.name 限定名且 MUST 附 label；owner/assignee 为约定退化码不进词表（RFC-0013 L139-150、L202）"
    kind: terminology-drift
owner_escalations:
  - "GAP-RFC-0002-1（传导局部例外）落点：RFC-0001 §6.5 已裁定 deny/revoke 不在其范围、留待后续 RFC——不推翻裁定，只提风险：本 RFC 作为传播语义的直接定义者未在 §11 登记该需求，若 revoke RFC 迟迟不出，「保密豁免」类生产场景将长期无落点。请 owner 定归属（revoke RFC vs propagation 豁免参数）。"
  - "WSB 是横切约束却把唯一候选挂点放在 org-scope（Profile 外 Pattern）写侧（RFC L144、L148-156）：横切纪律依附于未纳入 Profile 的 Pattern 参数，其「implemented」判定口径（挂点独立于 org-scope 与否）需 owner 拍板。"
  - "表头 Conformance「Level 2 MUST」与台账「Profile 外」（README L48、L55）的措辞收口方式（改为『未来 Level 2 MUST；0.3.0-rc.1 Profile 外』）属勘误级，交汇总轮。"
evidence_confidence: high
verified: {by: verify-g1, at: "2026-10-18", baseline: 4fbfcf5, claims_checked: 20, corrected: 3, verdict_changed: false}
---

# RFC-0002 审查报告

## 1. 一句话结论

该 RFC 把「岗位传导（L3-P）/ 权限随父（L3-C）/ 写域绑定（WSB）」的落点纪律定得干净且与 RFC-0001 单调 OR 代数自洽，**条件性可投产**；卡在两处：per-record 局部例外无表达也无登记（blocking），以及 §6 与 spec §3.2.2 双源并存、RFC 表头「Level 2 MUST」与「Profile 外」的现行效力构成二义真值（major）。

## 2. 常用需求走一遍

**S1 「主单可见 ⇒ 明细可见」（订单行无独立授权面）**
按 §6.2 走 master-detail 交互 `controlled_by_parent`（RFC L120-127）：

```yaml
# 示意：master-detail.md L44-54 草案形状 + RFC-0005 强度位
- name: Order
  patterns:
    - name: master-detail
      params: { child: OrderLine, relation: lines, controlled_by_parent: true }
```

顺畅度：**部分**。纪律（与 L3-P 互斥、门控仅 `strength: master_detail`，RFC-0005 L222）清楚；但参数形状仍是 master-detail.md L177/L197 的「尚未确定」项，且 **A→B→C 链的归约传递性**（C 的 check 经 B 再归约到 A？）在 RFC §6.2、spec §3.2.2、master-detail.md L159-165 均未置一词——master-detail 允许级联链，L3-C 却只写「归约到父」（RFC L125）。间接链语义二义 → GAP-RFC-0002-3。

**S2 「项目文档管理员可读下属合同」（单跳、多源）**
按 §6.1 + pattern 文档 `sources[]`（RFC L112-118；permission-propagation.md L53-84）：

```yaml
# 示意（pattern L71-81 原形）
- name: Contract
  patterns:
    - permission-propagation:
        sources: [ { from: Project, via: project, rules: [ { role: doc_admin, actions: [read] } ] } ]
```

顺畅度：**顺**。多父（合同既属项目又关联客户）已由 `sources[]` 单调 OR 覆盖（pattern L15、L84），子→父只读有 `direction` 参数（L16）。共享父、1 父多子天然覆盖。via 多态 / 多字段关联列 proposed（RFC L241）可接受。

**S3 「保密合同豁免于传导，但其余照旧」（局部例外）**
按 RFC **写不出来**：传导与 sharing 同属 grant 侧（RFC L115），WSB 只约束 create/update 拟写属性（L133-135），State 收紧是对全体的（RFC L25；RFC-0001 §6.0 L134），§11.1-11.3 三张未决清单（L234-243、L264-268）都没有这一项。语料有直接对应物：SF-21「Grant Access Using Hierarchies 可关」（salesforce.md L34）、PD-32 条目级 visible-to 覆盖（pipedrive.md L38）→ GAP-RFC-0002-1（blocking）。

## 3. 个性化需求走一遍

**P1 「用户被限定到某维度值，且凡引用该值的单据一并受限」（ERPNext User Permissions，erpnext.md L39 EN-32，RFC 未引用）**
这是**限制沿关系传播**——与 L3-P 的 grant 沿关系传播方向相反。RFC-0002 全部构造只增不减（L118 单调性 MUST），WSB 又只在写侧（L135）；唯一可能的落点是 org-scope 变体参数（org-scope.md L269-L270 的 Link 传递 / 多维 scope 扩展候选、EN-32 已标注），但「沿引用传递的读收窄」在本域三张文档中无归属 → 与 GAP-RFC-0002-4/5 同族（横切边界的静默区）。

**P2 「岗位随组织位置自动获得，并作为传导源」（Workday WD-31 Role-based 安全组，workday.md L43，RFC 未引用）**
可用 L2-D `derived`/`org_edge_matrix` 表达源侧岗位（RFC §6.3，L129-131；stakeholder.md L137-142），但 L2-D 作**传导源** V1 明确标 Unspecified / Target escape（permission-propagation.md L143；registry L346-350）。扩展点存在、路径受控（不物化任命边的纪律 L131 正确），只是组合上限先到——个性化需求可走 escape 且有登记，判可接受，记入 D3 而非 gap。

## 4. 缺口清单

**GAP-RFC-0002-1 | blocking | 传导无法被局部例外中断**
场景：法务系统「项目经理可读下属合同，但带 `confidential` 标记的条例外不对任何传导源可见」（SF-21 per-object 开关同构；PD-32 实例级覆盖，salesforce.md L34 / pipedrive.md L38）。现状：RFC L115 把 propagation 列为纯 grant；§6.4 WSB 只管写属性（L133-135）；§11.1/§11.3（L234-243、L264-268）未登记该项——缺口静默退化为「实现自己决定」。收敛方向（四条内核）：不放宽单调代数（一份定义），在**词汇表/数据层**给 propagation `sources[].rules[]` 增加「豁免匹配」的显式挂点登记（形态可仿 ownership `required_owner` 参数先例），并把需求回链到 RFC-0001 §6.5 的 revoke 家族跟踪单处维护。影响：docs/rfcs/RFC-0002 §6/§11、docs/rfcs/RFC-0001 §6.5、docs/patterns/permission-propagation.md、spec/03-patterns.md §3.2.2。

**GAP-RFC-0002-2 | major | 符合性状态双真值（RFC vs Profile/spec）**
场景：Target 声称「实现 RFC-0002 即符合当前 Level 2」。现状：RFC 表头 L10 写「Conformance：Level 2 MUST」、§8 L195 同；而 spec §3.2.2 L139-140 明言 **Not included in 0.3.0-rc.1 Level 2 Core**，§3.2.1 L131-132 封闭当前 grant 源为 ownership+rbac-wide，台账 L48 规定「Profile 外不得增加现行符合性要求」。实际可符合性：Expand 未机器化、golden 仅 informative（RFC L236、L242），当前无从符合。同一 MUST 两处全文并存（RFC §6 ↔ spec §3.2.2 逐段重复）即台账自认的「双源，待收口」（README L46、L55），与 08 §4.2 收口方向一致。收敛方向：改数据/文本——RFC 表头与 §8 标注「未来 Level 2；0.3.0-rc.1 Profile 外」，implemented 后 RFC §6 收敛为指向 spec。影响：docs/rfcs/RFC-0002 表头/§8、spec/03-patterns.md §3.2.2、docs/rfcs/README.md 台账。

**GAP-RFC-0002-3 | major | L3-C 关系形态覆盖不全：多父与间接链**
场景：(a) Salesforce junction 对象同时 master-detail 到 Account 与 Contact，「双父都管权限」（master-detail.md L169 明确把双父从属排除在本 pattern 外）；(b) A→B→C 级联链上 `controlled_by_parent` 的 check 归约是否传递（master-detail.md L161-165 允许链）。现状：RFC §6.2 L125 只定义单父归约；(a) 若改用 L3-P `sources[]` 则子实体保留独立授权面，与「无独立授权面」语义（L125）不符且 delete/list 归约缺失。收敛方向：改词汇表/文档——在 master-detail 交互词汇中显式登记「多父归约（OR of parents）」形态与链式归约一行语义，或书面划出适用域并指向 junction 用两 lookup+L3-P 的替代配方（master-detail.md L171 已有半成品）。影响：docs/patterns/master-detail.md、docs/rfcs/RFC-0002 §6.2、spec/03-patterns.md §3.2.2。

**GAP-RFC-0002-4 | major | 传播跨公司/租户分区边界未定**
场景：Epicor 跨公司查询「数据跨界且仍受用户公司权限约束」（infor-epicor.md L46 EP-13）、Odoo 多公司规则（odoo.md L48 OD-34）——「父记录属于另一公司」时 L3-P/L3-C 是否传导。现状：RFC 与 spec §3.2.2 零提及，pattern 文档与 registry 也无一条；失败静默。与 RFC-0006（multi-company，draft）的交互无登记（§11.3 L264-268 三项均无）。收敛方向：登记为 §11.3 Open Question 并归属 RFC-0006 单处维护（一份定义：勿在两处各写公司边界规则）。影响：docs/rfcs/RFC-0002 §11.3、docs/patterns/permission-propagation.md、docs/rfcs/RFC-0006。

**GAP-RFC-0002-5 | major | WSB 挂点与 op 面过窄，写域绑定缺非 org 形态**
场景：「转交只能转给本部门在职人员」「拟写 owner 须 ∈ 我的团队」（ownership 维度，无 org-scope 也可成立）；删除也需写域（「只能删本部门单据」）。现状：§6.4 只「对 create / update」（RFC L135），候选语法 hard-code 拟写值 ∈ **授权组织集**（L153-155），挂点唯一依附 org-scope 写侧（L144）；org-scope 未纳入 Profile 时横切约束无所依附（见 owner_escalations）。RFC-0012 L246 又把 WSB 谓词文法踢回本 RFC 家族——两边均未接住。收敛方向：§11.2 P1 短 RFC（L254）把最小语法从「org 集成员」抽象为「绑定授权范围（与哪个 grant 源同源不锁死 org）」，并声明 WSB 谓词 ⊆ permission_predicate（收编 RFC-0012 OQ）。影响：docs/patterns/org-scope.md、docs/rfcs/RFC-0012 §11、spec/03-patterns.md §3.2.2。

**GAP-RFC-0002-6 | minor | 环/深度断言的纪律落点倒挂**
场景：建模者写出 `A.via→B` ∧ `B.via→A`。现状：唯一完整口径在 pattern 文档 L121 与 registry L151-154/L189-194（PAT-INV-001 全局 Validate 波次）；RFC §6.6（L166-170）与 spec §3.2.2 诊断表（L188-192）均无环项——「纪律 RFC」反而比被约束的 Pattern 文档少一条规范。收敛方向：随双源收口把断环一行写入 spec §3.2.2（PAT-INV-001 码已在 spec L301 存在，属引用而非新增）。影响：spec/03-patterns.md §3.2.2、docs/rfcs/RFC-0002 §6.6。

## 5. 与相邻 RFC 的关系

仅陈述 front matter 登记的交叠，不裁决：与 **spec/03-patterns.md §3.2.2** 是同一文本双源并存、现行效力口径两处不同（GAP-2）；与 **RFC-0005** 互为等待——L3-C 语义细节此处指向 RFC-0005、RFC-0005 L315 又指回本 RFC（boundary-overlap）；与 **RFC-0012** 在 WSB 谓词文法上互相指认归属；与 **RFC-0013** 存在角色引用语法（裸 code vs 限定名）的用词差，按 BRIEF §6 记录差异不自创第三套词；与 **permission-propagation pattern 文档/registry** 之间存在「Pattern 层先于纪律 RFC 定环与全局互斥断言」的落点倒挂。与 **RFC-0001** 无冲突：本 RFC 全部新 grant 源服从其单调性（RFC L118），局部例外缺口落在 RFC-0001 §6.5 已裁定的 revoke 空白区内（见 owner_escalations，不推翻裁定）。

## 6. 第三方复核记录（2026-10-18 核实轮）

复核人：verify-g1 · 基线提交 4fbfcf5 · 复核条目 20（front matter 8 / 缺口 6 / 抽样 6）

| # | 条目 | 原报告结论 | 复核判定 | 证据 | 处置 |
|---|---|---|---|---|---|
| 1 | cc#1 符合性双源 | RFC 称 L2 MUST，spec 称未纳入 | 成立 | RFC:10；spec/03-patterns.md:139-140、131-132 | 无改动 |
| 2 | cc#2 RFC-0005 互指 | L3-C 语义归属互相指向 | 成立 | RFC-0005:315 与 :222 | 无改动 |
| 3 | cc#3 RFC-0012 WSB OQ | 写侧谓词踢回本 RFC 家族 | 成立 | RFC-0012:246 原文 | 无改动 |
| 4 | cc#4 无环断言落点 | Pattern/registry 有 PAT-INV-001，RFC 无 | 成立 | permission-propagation.md:121；registry:151-154、189-201 | 无改动 |
| 5 | cc#5 RFC-0013 角色限定名 | 裸 code 与限定名有词差 | 成立 | RFC-0013:139-150、202 | 无改动 |
| 6 | escalation 1 revoke 归属 | 不推翻 RFC-0001 §6.5 裁定，只提风险 | 成立（无法自决） | RFC-0001:175-177 | 无改动 |
| 7 | escalation 2 WSB 挂点 | 横切纪律依附 Profile 外 Pattern | 成立（无法自决） | RFC:144、148-156 | 无改动 |
| 8 | escalation 3 表头措辞 | 「Level 2 MUST」与「Profile 外」收口 | 成立 | README:48、55 | 无改动 |
| 9 | GAP-RFC-0002-1 | blocking：传导无法局部例外 | 成立 | RFC:115、133-135、234-243、264-268 | 无改动 |
| 10 | GAP-RFC-0002-2 | major：符合性双真值 | 成立 | RFC:10；spec:139-140；README:48；§8 的实际行是 L195（L194 为 Level 1 行） | 已改行号 L195 |
| 11 | GAP-RFC-0002-3 | major：多父与间接链 | 成立 | master-detail.md:169-171（junction 划界）、:159-165（A→B→C） | 无改动 |
| 12 | GAP-RFC-0002-4 | major：跨公司边界零提及 | 成立 | 双查均 0 命中（Grep 与 /usr/bin/grep -E -n）覆盖 RFC 全文、permission-propagation.md、spec 136-194、registry | 无改动 |
| 13 | GAP-RFC-0002-5 | major：WSB 挂点/面过窄 | 成立 | RFC:135、144、153-155、254；RFC-0012:246 | 无改动 |
| 14 | GAP-RFC-0002-6 | minor：环断言落点倒挂 | 成立 | RFC:166-170；spec:188-192、301；pattern:121 | 无改动 |
| 15 | 抽样：S1 链式归约 | 多跳语义三处均未定义 | 成立 | master-detail.md:159-165 仅允许链、未定归约；RFC:125 只写单父 | 无改动 |
| 16 | 抽样：S3「State 收紧（§6.4）」 | 归到 §6.4 | 不成立 | RFC-0002 §6.4:133-158 是 WSB；State 只能收紧见 RFC:25 与 RFC-0001:134 | 已改论断 |
| 17 | 抽样：P1 org-scope L270 | EN-32 已标注 | 部分成立 | EN-32 在 org-scope.md:269，L270 是 EP-13 多维 scope | 已改行号 L269-L270 |
| 18 | 抽样：P2 L2-D 作传导源 | V1 标 Unspecified/Target escape | 成立 | permission-propagation.md:143；registry:345-350 | 无改动 |
| 19 | 抽样：S3 语料对应物 | SF-21 可关 / PD-32 记录级覆盖 | 成立 | salesforce.md:34；pipedrive.md:38 | 无改动 |
| 20 | 抽样：可符合性证据 | Expand 未机器化、golden 仅 informative | 成立 | RFC:236、242 | 无改动 |

本节小结：成立 18 / 部分成立 1 / 不成立 1；verdict 保持 pass-with-gaps，唯一 blocking 缺口（传导局部例外）经复核成立，无新增可撤销证据。

<!-- reviewer-isolated: 本报告结论只对本 RFC 负责，跨份裁决交给汇总轮 -->
