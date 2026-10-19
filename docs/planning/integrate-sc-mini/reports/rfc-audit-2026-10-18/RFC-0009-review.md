---
audit: rfc-audit-2026-10-18
rfc: RFC-0009
title: "RFC-0009: Instance-Level Sharing Permission（升格 `sharing` Pattern 为 Level 2 MUST）"
status_in_index: accepted（台账标「Profile 外」，落点 spec/03-patterns.md 未纳入 0.3.0-rc.1 Profile）
verdict: not-expressive
scores: {D1: 2, D2: 3, D3: 3, D4: 2, D5: 3, D6: 2}
blocking_gaps: [GAP-0009-1, GAP-0009-2, GAP-0009-3]
corpus_checked: [corpus/systems/salesforce.md, corpus/systems/pipedrive.md, corpus/systems/odoo.md, corpus/systems/workday.md, corpus/systems/servicenow.md, corpus/systems/erpnext.md, corpus/systems/dolibarr.md, corpus/systems/medusa.md]
spec_checked: [spec/03-patterns.md#3.2.1, spec/03-patterns.md#3.3, spec/03-patterns.md#2.2, spec/level-2-profile.md#1, spec/level-1-profile.md#1, spec/appendix-a-traceability.md#3, spec/appendix-b-open-decisions.md#1, docs/patterns/sharing.md, docs/patterns/rbac.md, docs/patterns/org-scope.md, docs/patterns/ownership.md, docs/patterns/field-security.md, patterns/registry/sharing.yaml]
cross_cutting_claims:
  - with: spec/03-patterns.md#L131-L132
    topic: sharing 是否为当前 Level 2 现行符合性要求
    this_rfc_says: "表头 Conformance = Level 2（L9）；§6.2 把 OR(…,sharing) 定为 Specified(L2)（L137-L147）；§8「Level 2 MUST 实现 §6.0–6.3」（L178）"
    other_says: "Level 2 Core 的 grant 源封闭为 ownership 与 rbac-wide，sharing 不属于本 Profile（§3.2.1 L131-132；§3.3 L212「未被 0.3.0-rc.1 Profile 纳入」）"
    kind: ordering-conflict
  - with: spec/level-2-profile.md#L18-L21
    topic: 可序列化的 Pattern 参数封闭集
    this_rfc_says: "§6.0 shared(entity,{via,predicate,…}) 为 Specified(L2) 抽象语法（L111-L122）"
    other_says: "L2-SCOPE-001 明列 sharing out of scope（profile L18-21）；spec §2.2 参数封闭表（L56-64）不含 sharing → 现 Level 2 BIR 挂 sharing 即 L2-PAT-001 未知参数"
    kind: duplicate-definition
  - with: docs/rfcs/RFC-0012-permission-predicate-subset.md#L129
    topic: sharing predicate 的可达形状（能否含时效/组归属/跨实体）
    this_rfc_says: "§6.0 predicate: expr（L116）；sharing.md L90 把 `subject`（User | Group，Group 时谓词含组成员归属检查）升为 proposed 核心参数，L161 把「失效/时效 expires_at 进入谓词」列为扩展候选"
    other_says: "permission_predicate 禁否定、禁函数、禁跨实体、禁字段×字面量任意比较（RFC-0012 §6.0 L119-131）→ expires_at>now()、current_user∈group_members() 两形均越界"
    kind: boundary-overlap
  - with: patterns/registry/sharing.yaml#L77-L93
    topic: sharing 核心参数面（subject / access_level_field 是否已入 core）
    this_rfc_says: "§6.0 抽象语法只列 via/predicate/record_types/actions/record_id_field/record_type_field 六参（L113-L121），无 subject、无 access_level_field"
    other_says: "registry 把 subject、access_level_field 列在 params（非 proposed_params，L77-93）；pattern 文档 L106-107 标为 proposed 核心；internal/pattern/sharing.go L23-24 已含二参但 Expand L66-77 未消费"
    kind: terminology-drift
  - with: docs/rfcs/RFC-0009-instance-sharing-permission.md#L207（本 RFC 内部）
    topic: criteria-based 两型由何表达
    this_rfc_says: "§10.1 golden「kinds: owner_based / criteria_based 由 predicate 形状表达」（L207）"
    other_says: "§1 L20 与 §6.1 L133 及 sharing.md L88 已更正：两型区分「分享行如何被产生」、criteria-based 为规则物化引擎扩展子形态，核心参数面只覆盖 owner-based 半边"
    kind: duplicate-definition
  - with: docs/rfcs/README.md#L62 / patterns/registry/sharing.yaml#L4
    topic: Profile 版本号口径
    this_rfc_says: "sharing.md L3「未纳入 0.2.0-rc.1」；registry spec_version: 0.2"
    other_says: "README 台账 L62 与 appendix-a L62 作「0.3.0-rc.1」"
    kind: terminology-drift
owner_escalations:
  - "「accepted 但 Profile 外」对投产的真实后果（不推翻裁定，只提风险）：RFC-0009 已关闭 appendix-b G10 的语义裁决、pattern 文档已 vet、internal/pattern/sharing.go 已能展开，但 Level 2 Core Profile（profile L18-21、spec §3.2.1 L131-132、§2.2 参数封闭表 L56-64）把 sharing 排除，conformance manifest（level-2/quote-to-cash/manifest.yaml L44-49）与 permission-matrix 也把 sharing 列 excluded，appendix-a L62 test 栏「future（不计入 conformance）」。后果：按现行 Profile 建模的模型挂 sharing 直接违反 L2-PAT-001（未知 Pattern 参数），无法宣称任何现行符合性；而参考实现却已可编译 sharing——「accepted RFC 有语义、Profile 无落点、实现超范围」三者并存，投产团队据「accepted」误以为可用会撞上无 golden、无 conformance、序列化被拒的真空。请 owner 明确：sharing 进入哪个 BIR 版本波次的 Profile、以及在此之前 sharing.go 的编译能力是否应被 Profile 门禁遮蔽（避免非符合实现被当作符合）。"
  - "参考案例证据完整性：表头 Reference case（L10）把 PD-32 标注为「Platform Dynamics」并链接 corpus/arch/relationship-based-sharing.md——该文件不存在（corpus/ 无 arch 目录）；同标注另见 L29、L59，L23/L32/L199 复用 PD-32 编号但不带链接。docs/abbreviations.md L36 明确 PD-* = Pipedrive 语料条目、convergent 判定实由 pipedrive.md L38「条目级 visible-to 覆盖」承载。第二收敛样本 SF-23 成立，但「关系驱动 + 记录级例外」的第三锚点（Platform Dynamics）无法回查原文。此为收敛证据可追溯性缺陷，需 owner 决定是补 arch 文件还是把收敛依据改记为 Pipedrive 本体。"
  - "§2 L34 称「可编译蓝本」链接 packages/softrepo/rbac/（sra-laravel-authz）——该目录不存在，实际为 packages/sra-laravel/；证据指向的宿主路径失效，需勘误。"
evidence_confidence: high
verified: {by: verify-g5, at: "2026-10-18", baseline: 4fbfcf5, claims_checked: 20, corrected: 9, verdict_changed: false}
---

# RFC-0009 审查报告

## 1. 一句话结论

该 RFC 干净地把「单条记录、按人、扁平只读例外」这一条最窄路径接进 RFC-0001 单调 OR，骨架自洽；但**面向生产协作表达力不足**：按团队/角色共享、临时共享与到期、可再共享（delegation）治理三类高频场景在当前核心参数面 + RFC-0012 谓词子集下**写不出来**，且「accepted 却 Profile 外」使其无现行符合性落点。判 **not-expressive**。

## 2. 常用需求走一遍

**S1 「把这条报价临时开放给销售助理（个人，只读）」**
按 §6.0 写（示意，行号引 RFC L113-122 + sharing.md L62-67）：

```yaml
- name: Quote
  patterns:
    - name: sharing
      params: { via: RecordShare, predicate: "current_user.id in shared_with" }  # actions 默认 [read]
```

顺畅度：**顺**。四行、无样板，pointer table 与运行时数据切分（§6.0 L124）清晰，Q2C 蓝本在 Quote 上即如此声明（business.model.yaml L190-193，`via: RecordShare` + 单 User 谓词），Expand 见 sharing.go L66-77。这是本 RFC 唯一走通的高频路径。

**S2 「把这条记录共享给「华东销售组」全体（按团队共享）」**
**写不出来**：SF manual share 的主目标本就是 public group / queue、Dynamics 365 是 Team（sharing.md L90 自陈「`subject` 多态升为 proposed 核心参数」），但 §6.0 参数面只有 `predicate`，`shared_with → User` 单目标（Q2C business.model.yaml L366）。要走组，谓词须写成 `current_user ∈ group_members(shared_with)`——该形撞 RFC-0012 §6.0 L129 的「禁任意函数调用」（`group_members(...)` 正是此列；RFC-0012 为 `draft`，同一形态亦被现行 level-2-profile L18-19「injected functions … are out of scope」排除），且 `subject: User|Group` 只在 registry/pattern 里是 proposed、**不在 accepted RFC §6.0**（见 cross_cutting_claims）。→ GAP-0009-1（blocking）。

**S3 「共享给外部客户门户 / 临时访客，三个月后自动失效」**
**写不出来**：① 外部主体——ownership.md L147 已把 `identity: internal|external` 列为扩展候选，sharing §6.0 全无外部主体落点；② 时效——sharing.md L161 把「失效/时效：expires_at 进入谓词」列为扩展候选，但 permission_predicate 子集（RFC-0012 L129）禁时间函数与字段×字面量比较，`expires_at > now()` 形状不合法。二者叠加后，临时共享与到期在核心与「受控扩展」两条路上**都无合法落点**，且 §11（L225-233）未登记此项（只登记 revoke/G3/G14/G9/X5）。→ GAP-0009-2（blocking）。

**S4 「把这条记录同时开放给某人可编辑（而非只读）」**
**勉强能写但走样**：默认 `actions:[read]`（§6.1 L132），要 read+edit 只能整实例挂 `actions:[read,update]`；一旦「同一张分享表里有的行只读、有的行可编辑」（SF manual share Read/Edit 两档，sharing.md L92），实例级常量表达不了，只能靠「挂两个 sharing 实例硬凑」。`access_level_field`（registry L85-93、pattern L107）能解，但**不在 accepted §6.0**，且 Go 实现收到参数却不消费（sharing.go L24 vs L66-77）。可表达但样板/落点漂移 → 计入 D2 扣分与 GAP-0009-5，不另立 blocking。

## 3. 个性化需求走一遍

**P1 「被分享者可把这条记录再分享给他人 / 禁止再共享，并可审计失控传播」**
RFC §6.1 L135 只显式「**不**生成分享 UI」，「谁能创建分享行」全文未规定（同行的「不注入对象级 rbac」说的是本 Pattern 不授予对象级权限，而非把创建授权交给 rbac）；sharing.md L199 承认「谁能创建分享行」是**跨实体记录级约束**（`RecordShare.record_id → 宿主.owner`），当前四 pattern 表达不了。registry 已挂 `proposed_params.allow_share_creation_by_role`（L96-107），但 accepted RFC §6.0/§6.1 无任何再共享传递性、delegation 治理、失控回收条款。扩展点「存在但未纳入 accepted 语义」——个性化需求落点悬空。→ GAP-0009-3（blocking，属共享域刚需而非偏门）。

**P2 「凡 region=EMEA 的报价自动共享给 EMEA 组」（criteria-based 规则批量物化）**
SF-22 型规则引擎产 share 行。RFC §1 L20 / §6.1 L133 明确把它划为**扩展子形态**（规则物化引擎，异步重算、上限 100 条、criteria 禁 lookup/公式字段），核心参数面只覆盖 owner-based 半边——收窄有语料代价论证，纪律正确。但落点仍未归口（registry L258-263 挂 `criteria_based_sharing_rules` 为 unspecified，「独立 sharing-rule pattern 或扩展」未定），§11 也未登记此归属。判可接受（扩展点存在、路径受控、有 SF-22 论证），记入 D3 而非 gap。

**P3 「分享给某角色后，报表/全局搜索里这条记录如何出现」**
语料有直接对应物：PD-35 Insights 可见性继承数据可见性「看不见的 deal 不进报表」（pipedrive.md L41）。RFC 与 sharing.md 均**未触及**共享记录在 search/report 取数面的出现规则；仅靠 compile_scope:query（sharing.md L113 / RFC-0012 §6.3）间接假设「报表复用 allowed_grants」，但无条款、无 golden、无诊断——缺口静默退化为「实现自己决定」。可经 reporting/search pattern 承接（扩展点存在），记入 D6 而非 blocking。

## 4. 缺口清单

**GAP-0009-1 | blocking | 按团队/组/角色共享无法在核心参数面表达**
场景：区域经理把某大单一次性开放给「华东组」，SF queue / Dynamics Team / sra-laravel 组受派（SN-32）均为此形态。现状：§6.0（L113-121）无 `subject` 参数、`shared_with` 锁单 User；组谓词形违反 RFC-0012 子集（`draft`；现行 level-2-profile L18-19 亦排除 injected functions）。四条内核下收敛方向（改数据/词汇表优先）：把 `subject: User | Group` 从 registry proposed **升格写入 §6.0 参数决议**，并规定 Expand 生成组成员归属的**受控形状**（不进自由 predicate，避免与 RFC-0012 冲突），与 ownership 的 `target` 多态对称（ownership.md L77）。影响：docs/rfcs/RFC-0009 §6.0/§6.3、patterns/registry/sharing.yaml、docs/patterns/sharing.md、spec/03-patterns.md §3.3。

**GAP-0009-2 | blocking | 临时共享 / 到期与外部协作者无合法落点**
场景：外包顾问临时访问、客户门户只读自家工单（OD-35 portal、MD-30、DL-35 外部用户同表限权），共享带有效期。现状：§6.0 无时效字段、无外部主体；`expires_at>now()`、external subject 均被 RFC-0012 子集（L129）挡在「核心」与「扩展」两侧，且 §11 未登记。收敛方向：G14 时态已部分由 RFC-0023 收口（date/datetime 升 Specified），应在 §11 显式登记「expires_at 作为 sharing 一等参数（由 Expand 生成谓词，非用户自由 predicate）」与「subject 允许 external principal」，落点交给时态 RFC + sharing 参数升格，勿在 pattern 文档另起第二口径。影响：docs/rfcs/RFC-0009 §6.0/§11、docs/rfcs/RFC-0012 §6.0、docs/patterns/sharing.md。

**GAP-0009-3 | blocking | 可再共享（delegation）与共享传递性治理缺规范**
场景：被分享者能否二次分享、如何阻断失控扩散、谁能删他人建的共享行。现状：§6.1 L135 只把 UI 推给 Target（「不生成分享 UI」），创建授权本身未规定（原稿「推给 rbac」系对同行「不注入对象级 rbac」的误读）；「谁能创建分享行」跨实体检查自承表达不了（sharing.md L199 / registry L247-252）；revoke/回收延后（§4 B、§11）。结果是共享域最常见的「治理」语义完全空白。收敛方向（一份定义）：把「share 行的创建/删除授权形状」作为**单一登记项**归口（候选 ownership `may_share` 联动参数或独立 cross-entity 控制），勿在 sharing.md、registry proposed、RFC-0001 §6.5 revoke 家族三处各写一半。影响：docs/rfcs/RFC-0009 §6.1/§11、docs/patterns/ownership.md、docs/rfcs/RFC-0001 §6.5。

**GAP-0009-4 | major | 「accepted 但 Profile 外」= 无现行可符合落点**
现状：RFC 表头 Conformance（L9）、§6.0/§6.2 标题「Specified, L2」（L111、L137）、§8「Level 2 MUST 实现 §6.0–6.3」（L178）都按现行 Level 2 表述，而 profile L18-21、spec §3.2.1 L131-132、§2.2 参数封闭表 L56-64、conformance manifest excluded（L44-49）、permission-matrix excluded（L31）、appendix-a「future（不计入 conformance）」（L62）一致排除。同一「符合性真值」两处并存即台账自认的「Profile 外不得增加现行符合性要求」（README L48）。后果实测：一个按 Level 2 Profile 做符合性校验、在 Quote 上挂 `sharing` 的 BIR，其 `params` 不在 §2.2「Level 2 Core 参数签名」封闭表（`spec/03-patterns.md` L56-64）内 → `PAT-002` 未知参数（profile L33-35 的「拒绝 Pattern 参数」管的是 `0.1` 文档，不适用于此），profile L18-21 亦已把 sharing 列为 out of scope，且 golden 缺失即「MUST fail」（profile L38）——RFC §8 L178 自己承认「golden 待登记 / Expand 为 follow-up」。收敛方向：表头 Conformance 改为「未来 Level 2；0.3.0-rc.1 Profile 外」，与 README 台账 L62 对齐；implemented 后 §6 收敛为指向 spec。详见 owner_escalations（含 sharing.go 超 Profile 编译的门禁问题）。影响：docs/rfcs/RFC-0009 表头/§8、docs/rfcs/README.md 台账、spec/level-2-profile.md。

**GAP-0009-5 | major | 参数面与两型口径的多源不一致（一份定义违例）**
现状：§6.0 六参 vs registry 八参（含 subject/access_level_field 入 params）vs pattern 文档 proposed，三套参数面；§10.1 golden L207「criteria 由 predicate 形状表达」与 §1 L20 / §6.1 L133 已更正的「criteria = 规则物化引擎扩展子形态」自相矛盾（sharing.md L88 亦指此漂移）；sharing.md/registry 作 0.2.0-rc.1、README/appendix-a 作 0.3.0-rc.1；Go 实现 sharing.go L23-24 收了 subject/access_level_field 却在 Expand（L66-77）完全忽略——声明面与实现面第三次分叉。收敛方向：以 accepted RFC §6.0 为唯一参数字典，registry/pattern 回指；删改 §10.1 旧句；版本号统一；未消费的参数在实现里 MUST NOT 静默收下。影响：docs/rfcs/RFC-0009 §6.0/§10.1、patterns/registry/sharing.yaml、docs/patterns/sharing.md、internal/pattern/sharing.go。

**GAP-0009-6 | minor | 上游语法残留物理列名/表名（技术泄漏）**
现状：§6.0/§6.1 反复以 `record_id`/`record_type`/`shared_with`/`shared_by` 物理列名与 `${entity}_${label}` 表名规范为 MUST（L18、L124、L134），把 Target/Enrichment 面（RFC-0010 X5）的命名锁进 BIR 抽象语法；Expand 输出谓词串（sharing.go L71-73）把 `exists %s where … IN (...)` 的 SQL 形状当语义。收敛方向：把物理列名降为 informative 约定，规范只锁「存在指向宿主 id 的字段 + 可选类型字段」的语义位（record_id_field 已是参数，可作唯一真值），命名交 Enrichment。影响：docs/rfcs/RFC-0009 §6.0/§6.1、spec/03-patterns.md §3.3、docs/rfcs/RFC-0010 X5。

**GAP-0009-7 | minor | 收敛证据可追溯性缺陷（非表达力，但影响 accepted 判定可信度）**
现状：表头 L10 把 PD-32 标注为「Platform Dynamics」并链接 `corpus/arch/relationship-based-sharing.md`（该链接仅此一处）；「Platform Dynamics」标注另见 L29、L59，L23/L32/L199 只复用 PD-32 编号。该文件不存在（corpus/ 无 arch 目录），PD-* 在本仓库为 Pipedrive（abbreviations.md L36）。真正支撑「记录级例外」收敛的第二样本是 pipedrive.md L38「条目级 visible-to 覆盖」，被错误归属为架构样本。§2 L34 的蓝本链接 `packages/softrepo/rbac/` 亦失效（实际 `packages/sra-laravel/`）。不推翻 convergent 结论，但两处引用须勘误。影响：docs/rfcs/RFC-0009 表头/§2/§3。

## 5. 与相邻 RFC 的关系

仅陈述 front matter 登记的交叠，不裁决：

- **spec/03-patterns.md §3.2.1 / §2.2 / level-2-profile §1**：同一符合性真值两处并存（RFC 称 L2 MUST、Profile 封闭集排除），GAP-0009-4。
- **RFC-0012**：sharing 的 `predicate` 已被 sharing.md L101 绑定 permission_predicate 子集，而组共享、时效两形恰被该子集排除——GAP-0009-1/2 的直接根因，谓词可达面与共享需求面互相未接住。
- **RFC-0001 §6.5**：revoke/deny 空白区在「共享回收 / 再共享 / 局部排除」处与 RFC-0002 审查同一落点相遇；单调 OR 使 sharing 只增不减，故「共享给全部门但排除某敏感记录」类需求（SF restrictive/private rule 同族）在本域无落点——此风险随 GAP-0009-3 一并进 owner_escalations，不推翻 §4-B 裁定。
- **registry sharing.yaml / docs/patterns/sharing.md / internal/pattern/sharing.go**：参数面、两型口径、版本号三源漂移（GAP-0009-5）。
- **RFC-0002 / RFC-0006**：无冲突。本 RFC 全部 grant 源服从单调 OR，partition 与 sharing 正交（multi-company.md L170）；子行继承 / 岗位传导的归属已由 permission-propagation.md L258 单处归口 sharing.md，勿另立第二口径。

## 6. 第三方复核记录（2026-10-18 核实轮）

复核人：verify-g5 · 基线提交 4fbfcf5 · 复核条目 20（front matter 9 / 缺口 7 / 抽样 4）

| # | 条目 | 原报告结论 | 复核判定 | 证据 | 处置 |
|---|---|---|---|---|---|
| 1 | cc#1 sharing 是否现行 L2 要求 | ordering-conflict | 成立 | `spec/03-patterns.md:131-132`「Level 2 Core 的 grant 源封闭为 ownership 与 rbac-wide」；`:212`「Unspecified in this version — RFC-0009 已 accepted，但未被 0.3.0-rc.1 Profile 纳入」；RFC `:9`/`:137`/`:178` | 无改动 |
| 2 | cc#2 可序列化参数封闭集 | duplicate-definition | 成立 | `level-2-profile.md:18-21` 明列 sharing out of scope；`spec/03-patterns.md:56-64` 签名表仅 crud / master-detail / lifecycle / ownership / rbac | 无改动 |
| 3 | cc#3 predicate 可达形状 | 引 `sharing.md L101/L161` 为扩展候选 | 部分成立（挂错行） | `sharing.md:90` 是 `subject` 多态升 proposed，`:161` 才是 expires_at；`:101` 是「predicate MUST ⊆ permission_predicate」的绑定而非扩展候选。另 `RFC-0012:129` 原文为「禁任意函数调用」，无「禁集合成员展开」字样 | 已改引文位置与措辞 |
| 4 | cc#4 subject / access_level_field 入 core | terminology-drift | 成立 | `registry/sharing.yaml:77-93` 两参在 `params:` 下（`proposed_params` 自 `:96` 起）；`sharing.md:106-107` 标「否（proposed）」；`grep cfg.Subject\|cfg.AccessLevelField internal/pattern/sharing.go` **0 命中**（文件 87 行） | 无改动 |
| 5 | cc#5 criteria 两型表达 | duplicate-definition | 成立 | RFC `:207`「由 `predicate` 形状表达」vs `:20`/`:133`「区分分享行如何被产生」；`sharing.md:88` 摘录并要求澄清 | 无改动 |
| 6 | cc#6 Profile 版本号口径 | terminology-drift | 成立 | `sharing.md:3`「未纳入 0.2.0-rc.1」；`registry/sharing.yaml:4` `spec_version: "0.2"`；`README:62` 与 `appendix-a:62` 作 0.3.0-rc.1 | 无改动 |
| 7 | esc#1「accepted 但 Profile 外」后果 | 需 owner | 成立 | `level-2-profile.md:33-38`；manifest `:44-49` `excluded: [org-scope, sharing, …]`；`permission-matrix.yaml:31`；`appendix-a:62`「future（不计入 conformance）」；`internal/pattern/registry.go:100` 已 `Register(SharingPattern{})`——「实现可编、Profile 拒收」并存属实 | 无改动 |
| 8 | esc#2 参考案例可追溯性 | 「§1/§2/§3 多处标注并链接」 | 部分成立（分布夸大） | `corpus/` 实为 README/erp-crm-patterns/ecommerce-patterns/inventory/systems，**无 arch 目录**；`abbreviations.md:36` PD-* = Pipedrive；`pipedrive.md:38` 即 PD-32。RFC 内 arch 链接仅 `:10`，Platform Dynamics 标注另见 `:29`/`:59`，`:23`/`:32`/`:199` 只复用编号 | 已改论断 |
| 9 | esc#3 可编译蓝本路径 | 失效链接 | 成立 | RFC `:34` 链接 `packages/softrepo/rbac/`；`packages/` 下实为 `sra-laravel`（其 README 首行「Laravel authorization library implementing SRA」） | 无改动 |
| 10 | GAP-0009-1 按组共享写不出 | blocking | 成立（需补现行依据） | RFC `:114-121` 六参无 subject；`registry:77-84` subject「Supports User \| Group」；`RFC-0012:129`；现行 `level-2-profile.md:18-19` 亦排除 injected functions | 已补 draft/Profile 依据 |
| 11 | GAP-0009-2 临时共享/外部主体 | blocking | 成立 | `sharing.md:161`；`RFC-0012:129`；`RFC-0023` 台账 `accepted`（`README:37`）、`02-kernel:85` date/datetime `Specified`；RFC `:225-233` 五条确无此项 | 无改动 |
| 12 | GAP-0009-3 再共享治理 | blocking | 成立（表述修正） | `RFC:135` 原文只有「**不**生成分享 UI」与「**不**注入对象级 rbac」，「谁能创建分享」并未推给 rbac | 已改论断 |
| 13 | GAP-0009-4 无现行可符合落点 | major | 成立（引条修正） | `level-2-profile.md:33-35` 的「拒绝 Pattern 参数」针对 `0.1` 文档；`0.2` 文档的封闭约束在 `spec/03-patterns.md:52-64`（未知参数 → `PAT-002`）；`:38` golden 缺失 MUST fail | 已改判据出处 |
| 14 | GAP-0009-5 三源参数面漂移 | major | 成立 | 六参 vs 八参；`RFC:207` vs `:20`/`:133`；`sharing.go:23-24` 收参、`:66-77` 不消费 | 无改动 |
| 15 | GAP-0009-6 物理列名进上游 | minor | 成立 | `RFC:18`/`:124`/`:134`；`sharing.go:71-73` `exists %s where %s = host.id AND %s IN (%s)` | 无改动 |
| 16 | GAP-0009-7 收敛证据可追溯 | minor | 部分成立（分布夸大） | 同 #8 | 已改论断 |
| 17 | verdict / scores | not-expressive；2·3·3·2·3·2 | 成立 | 3 个 blocking 均有原文支撑：组共享、时效/外部主体、再共享治理；且全域无现行符合性落点（#7） | 无改动 |
| 18 | 抽样 S1 高频路径「可直接编译」 | 顺 | 成立 | `examples/quote-to-cash/business.model.yaml:190-193` 实际声明 `sharing: {via: RecordShare, record_types: [Quote], predicate: …}`；`internal/pattern/registry.go:100` 注册；`sharing.go:66-77` 产出 grant | 已改出处（原引 L366-367 是分享表字段行） |
| 19 | 抽样 §11 未登记时效/外部主体 | 成立 | 成立 | `RFC:225-233` 仅 revoke / G3 / G14 / G9 / X5 五行 | 无改动 |
| 20 | 抽样 外部主体语料 | 成立 | 成立 | `ownership.md:147`「外部身份 / portal \| OD-35、MD-30 \| `identity: internal \| external`」；`odoo.md:50`、`medusa.md:50` | 无改动 |

本节小结：成立 17 / 部分成立 3 / 不成立 0；verdict 保持 `not-expressive`——三项 blocking 的**表达能力**结论未被削弱（组共享无 subject、时效/外部主体无落点、再共享治理空白），本轮只修正配图式引用（L101→L90、profile L35 的适用对象、PD-32 分布、L135 误读）。

<!-- reviewer-isolated: 本报告结论只对本 RFC 负责，跨份裁决交给汇总轮 -->
