---
audit: rfc-audit-2026-10-18
rfc: RFC-0013
title: Unified Cross-Pattern Vocabulary（统一横切词汇：删除行为 · 角色词表 · 生命周期钉子 · 主体与退化码）
status_in_index: draft
verdict: conflicts
scores: {D1: 4, D2: 2, D3: 2, D4: 1, D5: 4, D6: 3}
blocking_gaps: [GAP-RFC-0013-2]
corpus_checked: [corpus/systems/shopex-oms.md, corpus/systems/infor-epicor.md, corpus/systems/odoo.md, corpus/systems/servicenow.md, corpus/systems/workday.md, corpus/systems/salesforce.md, corpus/systems/saleor.md]
spec_checked: [spec/02-kernel.md#2.5, spec/02-kernel.md#2.5.1, spec/03-patterns.md#3.1, spec/00-conventions.md#4]
cross_cutting_claims:
  - with: RFC-0005
    topic: delete_behavior 封闭集取值
    this_rfc_says: §6.0 L110 `delete_behavior ::= restrict | cascade | set_null | reparent`（L113 orphan≡set_null 别名）
    other_says: accepted RFC-0005 §6.0 L165 `restrict | set_null | cascade`（3 值，无 reparent）；§6.2 L188-191 门控表无自引用行
    kind: duplicate-definition
  - with: spec/02-kernel.md
    topic: 删除枚举的现行法律归属
    this_rfc_says: Summary L19 与 §6.0 L110 自称「统一」引入 reparent 四值
    other_says: spec L176 已是 `restrict | set_null | cascade | reparent`，§2.5.1 L200 已含自引用 reparent 门控行，而 RFC-0013 在 README L64 仅登记为 draft /「RFC 决策」（落点定义见 L49「spec/ 仅登记 / 摘要」）
    kind: ordering-conflict
  - with: RFC-0010
    topic: orphan 语义
    this_rfc_says: §6.0 L113 loader MUST 把 orphan 归一为 set_null，新 BIR MUST NOT 写 orphan（PAT-002）
    other_says: RFC-0010 §6.1 L118 仍把 orphan 列为 `on_delete` 合法成员（L120「允许悬空 / FK 置 NULL」）
    kind: duplicate-definition
  - with: patterns/registry/rbac.yaml
    topic: 角色码语法与 label 必填性
    this_rfc_says: §6.1 L142-149 限定名 `[group.]model.name`（L147 两段为主）、L152 每个角色 MUST 附带 label
    other_says: "rbac.yaml L27「snake_case recommended」、L28-31 label `required: false`；stakeholder.yaml/org-scope/Q2C 全部用扁平码（planner、sales_manager）"
    kind: terminology-drift
  - with: patterns/registry/ledger.yaml
    topic: lifecycle 钉子形状（纯引用 vs 带载荷）
    this_rfc_says: "§6.2 L171-179 钉子 MUST 是纯引用 `{kind,name,entity?}`，不携带副作用"
    other_says: "ledger.yaml L81-90 声明 `lifecycle_pin_with_events` 并在 pin 外套 `events[]` 载荷（L137-141 只校验事件词表）；approval.yaml L52-63 `bypass_to` 是 `{state,action}` 双字段对象"
    kind: boundary-overlap
  - with: patterns/registry/lifecycle.yaml
    topic: "kind:transition 的符号源命名（name vs action）"
    this_rfc_says: "§6.2 L178 `name` 可在 `states` / `transitions[].name` / `transitions[].action` 解析"
    other_says: "lifecycle.yaml L29-57 transition item 仅 `[from,to,action,guard]`，无 `name` 字段；可解析源是 `action`（L41）"
    kind: terminology-drift
  - with: RFC-0014
    topic: 角色/主体词表的扩展权
    this_rfc_says: §6.1/§6.3 采纳封闭词汇纪律（L86 拒绝开放 principal 类型注册）
    other_says: RFC-0014（draft）Amends §6.1，引入契约式开放 `user_finder` 词表，且同样写入 spec/03 §3.1、复用 PAT-003
    kind: boundary-overlap
owner_escalations:
  - "spec/02-kernel.md §2.5.1（L176 四值 + L200 自引用 reparent 门控）实为按 draft RFC-0013 落地，而该节 L190/L208 自称 Specified-by accepted RFC-0005（§6.0 L165 仅三值）。此双源已在 RFC-0005-review 登记并交 owner；本报告不重开裁决、只重申：收口节奏（谁收敛谁）须 owner 拍板。"
  - "RFC-0013 §6.0 的四值与 spec L176 取值集合相同（顺序不同）：若以 spec 为准，则 §6.0 为冗余复述；若以 RFC-0013 为准，则需回退 spec 并等待本 RFC accepted——两者都需 owner 先定权威归属，非本 RFC 可自决。"
evidence_confidence: high
verified: {by: verify-g7, at: "2026-10-18", baseline: 4fbfcf5, claims_checked: 21, corrected: 13, verdict_changed: false}
---

## 1. 一句话结论

本 RFC 意图正确（收编词汇分裂），但删除枚举部分把「统一」写成了「再立一套」：该枚举在 `spec/` 已成形、本 RFC 又复述一遍（D4 崩）；§6.1 的限定名 + label-MUST 与 `spec/00-conventions.md:96/100` 的既有约定一致，但语料/registry 全是扁平码，而本 RFC 迁移表 L247 又称 `sales_manager` 零修改——约定、现状、迁移三者打架；§6.2 的钉子文本把 lifecycle 未定义的 `transitions[].name` 列为符号源（实际可解析源是 `transitions[].action`，见 `internal/pattern/ledger.go:117-121`），属文本精确度问题而非表达力缺口。投产结论：语义大体可表达，但「一份定义」目标未达成，判 conflicts。

删除轴现存四套并存口径（这是 D4=1 的直接依据）：accepted RFC-0005 §6.0 L165 三值、draft RFC-0010 §6.1 L118 含 orphan、`spec/02-kernel.md` L176 四值含 reparent、本 RFC §6.0 L110 与 spec 取值集合相同（顺序不同）。按 README L42「同一条 MUST 最终以 spec/ 为唯一现行法律」，本 RFC §6.0 对 spec 已是冗余复述；而 spec L190/L208 又自称 Specified-by RFC-0005（三值），于是权威链断裂——此点与 RFC-0005-review 登记的双源同一，本报告不裁决，仅入 owner_escalations。

六维定位（分数是定位工具，非结论；结论以 §4 缺口清单为准）：D1=4（边删/角色引用/三类钉子消费可用，软删-归档轴缺）、D2=2（label-MUST + 限定名把有意义字段淹没）、D3=2（仅角色码可扩展，删除/钉子 kind/主体皆封闭集，扩值须改内核或另开 RFC，见 L62/L86/L284）、D4=1（删除四真值并存 + 钉子形状/词表分歧）、D5=4（§6.2 纯引用 L179 与 §6.3 组成员下沉运行时 L200 保持上游洁净，仅 label/命名空间轻微耦合）、D6=3（删除/解析/降级有码，但 L152 label-MUST 与 L139-144 限定名文法无诊断码会静默）。

## 2. 常用需求走一遍

场景 A —— 订单头行删除策略（子随父删 / 引用不可空则拦删）。
按 §6.0 门控表（L118-119）可写：

```
# 示意
relations:
  - { name: lines, target: OrderLine, strength: master_detail, on_delete: cascade }
  - { name: customer, target: Partner, strength: lookup, on_delete: restrict }
```

顺畅。这是 §6.0 唯一真正解决的轴（引用边删除），取值与 spec L176 一致；门控表 L116-120 含 lookup（L118 restrict|set_null）、master_detail（L119 restrict|cascade）、自引用父边（L120 restrict|cascade|reparent，MUST 显式）三行，与 spec §2.5.1 L200 逐条同形；L201 的 lookup+cascade / master_detail+set_null 两条非法组合仍由 RFC-0005/spec 承载，§6.0 未复述（不构成新增缺口）。此轴无缺口——但它也说明 §6.0 未新增任何 spec L176 之外的取值，只是把已生效的现行法律再抄一遍。

补：tree 轴收编是 §6.0 的正面成果。§6.0 L123 要求 `on_delete_children` 值域 MUST ⊆ Kernel `delete_behavior`，tree.yaml L46-50 现值 `[restrict, cascade, reparent]` 确实落在 spec L176 四值内，`on_delete_children` 保留为 Pattern 显式必选入口、由 Expand 投影为父边 `on_delete` 位——这一条与既有实现无冲突，可放心投产。问题只在 RFC-0010 L118 的 `orphan` 与 spec 无 orphan 之间的口径差，已由 §6.0 L113 的 loader 归一化 + PAT-002 给出可见降级，属可接受收编（但 RFC-0010 正文 L118 未同步，仍是 stale 第二真值，入 cross_cutting_claims）。

场景 B —— 客户/商品「归档不物理删」（Odoo active/archive、Saleor 过期清理）。
需求出自身语料：odoo.md L24（OD-12「archive 而非删除」）、saleor.md L32（SA-16 TTL）。但 §6.0 封闭集 L110 里既无 `archive` 也无 `soft-delete`；真正的落点是另一套轴：crud-behaviors.yaml L23-27 `delete_semantics ∈ {hard-delete, soft-delete}` 与 lookup.yaml L37-45 `allow_inactive`、L96-106 `archive`（proposed）。RFC-0013 标题自称「统一…删除行为」，却既不收编记录寿命轴，也不声明与 crud-behaviors 的边界 → 不顺（GAP-RFC-0013-3）。

场景 C —— 「单据提交后过账」，把 ledger 过账钉在「提交」这一 lifecycle 变迁上（§6.2 消费表 L185 ledger `on_transition` kind=transition）。
可写意图：

```
# 示意
ledger: { on_transition: { kind: transition, name: submit } }
```

顺（文本有瑕疵）：`name: submit` 按 §6.2 L178 可在 `transitions[].action` 解析（lifecycle.yaml L41 的 `action`，其变迁项 L29-57 只有 `from/to/action/guard`）；实现同样按 action 解析（`internal/pattern/ledger.go:117-121` 用 `view.actions[name]`）。L178 把 lifecycle 不存在的 `transitions[].name` 也列为符号源，且未写 kind→词表映射，需改为 `transitions[].action`；但这不构成表达力缺口。其余消费点：document-flow `source_state_gate` 用 `kind:state`（document-flow.yaml L71/L74，states 有源），sequence `allocate_on` 用 `{kind:action,name}`（sequence.yaml L88/L91，命中 L253 `member_of_lifecycle_transition_actions`），import-export 状态门控 `kind:state`（RFC-0013 L188）。ledger（ledger.yaml L134）与 approval（RFC-0013 L186）的 transition 引用因此可用；GAP-RFC-0013-1 降为 minor 文本修订。

## 3. 个性化需求走一遍

机制一 —— 同一人跨流程多身份（Servicenow 派单组、Workday「HR Partner」组织相对角色）。
语料：servicenow.md L43（SN-32 assignment_group）、workday.md L33（WD-22 角色×组织上下文）。§6.3 只给 `{user,org,group}` 主体（L195）与 `{owner,assignee}` 约定码（L197）；`approver / submitter / audience` 这类流程角色无约定码槽位——只能各自声明为 stakeholder 岗位码（stakeholder.md L184 明确把 RACI/受众交给 stakeholder `code` + notification），或落在 approval.yaml 私有 `approver`（L514）。可表达，但落点分散在三个 Pattern，「统一横切角色词表」未覆盖流程角色 → 半顺（GAP-RFC-0013-4）。

机制二 —— 制造业/ERP 的角色命名现实（Epicor 菜单·进程安全码、Odoo ir.rule 组）。
语料：infor-epicor.md L47（EP-14 security code 挂菜单项）。这类码是扁平单段（sales_manager、base.group_user）。§6.1 L142-144 文法只给 `[group.]model.name` 两条产生式（L147 称两段为主）、L152 强制 label——这并非新口径：`spec/00-conventions.md:96/100` 已规定角色码限定名与 label MUST。但 registry 现状（rbac.yaml L28-31 label 可省、stakeholder.yaml planner/manager 单段）全线未遵循，而 RFC-0013 §9 迁移表 L247 又白纸黑字写「`sales_manager` 已在有效词表，零修改」——`sales_manager` 是单段，违反 L142-144 文法。约定与现状的落差被迁移表一句「零修改」掩盖，同份 RFC 自相矛盾 → 不顺（GAP-RFC-0013-2）。field-security.yaml 的 `readable_by`/`writable_by` 角色列表同样是裸单段串，无一采用限定名——这佐证 registry 落后于 spec/00，而非限定名凭空引入。

## 4. 缺口清单

| GAP | 严重度 | 业务场景 | 现状为何不行（行号） | 四条内核下收敛方向（改词汇表/registry 优先） | 影响文件 |
|-----|--------|----------|----------------------|-----------------------------------------------|----------|
| GAP-RFC-0013-1 | minor | 过账/审批钉在「提交」变迁上 | §6.2 L178 把 `transitions[].name` 列为符号源，但 lifecycle.yaml L29-57 只有 `action`；实现与 sequence 契约均按 `transitions[].action` 解析（internal/pattern/ledger.go:117-121；sequence.yaml L94-95）。文本与实际词表不一致，表达力不受影响 | 把 L178 的 `transitions[].name` 改为 `transitions[].action`（或补 kind→词表映射）；保留 action 解析 | RFC-0013 §6.2、spec/03 §3.1、ledger.yaml L134、lifecycle.yaml |
| GAP-RFC-0013-2 | blocking | 用角色码做对象授权 | §6.1 L142-144 只给限定名产生式（L147 称两段为主）、L152 强制 label——与 `spec/00-conventions.md:96/100` 一致，却与 rbac.yaml L28-31 label 可省、全部扁平示例冲突；且迁移表 L247「sales_manager 零修改」直接违反该文法 | 不要删限定名/label（spec/00 已定）；在 §9 补迁移策略：现有扁平码按别名归一或重命名并给 PAT-003 过渡期，或显式声明 grandfather 范围；同步改 registry 示例 | RFC-0013 §6.1/§9、spec/00-conventions.md、rbac.yaml、stakeholder.yaml、org-scope/field-security |
| GAP-RFC-0013-3 | major | 归档/软删/硬删的「删除」谱系 | §6.0 L110 只覆盖引用边 on_delete；记录 delete_semantics（crud-behaviors.yaml L23-27）与 archive/allow_inactive（lookup.yaml L37/L96）是另一轴，且 lookup.yaml L273-275 已把软删标为待 RFC 横切 | 本 RFC 显式声明边界或收编硬删/软删/归档三态；否则改名不覆盖记录寿命 | crud-behaviors.yaml、lookup.yaml、spec/02 §2.5 |
| GAP-RFC-0013-4 | major | 跨流程同人多角色（提交/审批/受众） | §6.3 L197 约定码仅 owner/assignee；approver/reviewer/submitter/audience 无槽位，散落 approval/stakeholder/notification | 或扩 conventional_role 集，或在 §6.1 明确「流程角色 = stakeholder code，非退化码」的落点声明 | RFC-0013 §6.3、approval.yaml、stakeholder.md L184 |
| GAP-RFC-0013-5 | minor | label-MUST / 限定名-MUST 的失败可见性 | §6.4 L207-212 未给 L152 label 缺失、L142-144 非限定名分配任何诊断码 → 违反 MUST 却静默 | 补诊断码（label 缺失 / 非限定名 → PAT-002/003 或新码）；命名规则本身来自 spec/00，不宜在 RFC 内降级 | RFC-0013 §6.4、spec/00-conventions.md |
| GAP-RFC-0013-6 | minor | 角色引用文档一致性 | stakeholder.yaml L12 指向不存在文件 `RFC-0013-stakeholder-role-dictionary.md`（正确为 …-unified-cross-pattern-vocabulary.md）；§6.1 L135 称 stakeholder `role_code`，实际字典字段是 `code`（stakeholder.yaml L32、stakeholder.md L119） | 修断链 + 对齐 `code` 与 `role_code`（边字段）术语 | stakeholder.yaml、RFC-0013 §6.1 |

收敛优先级：GAP-2 是 blocking，属「二义真值」——文法与迁移表必须选一处真值，不可留并存（一份定义内核）。GAP-3/GAP-4 是范围声明问题，可用「显式划界 + 落点指引」低成本关闭，无需改内核。GAP-1 是文本精确度、GAP-5/GAP-6 是打磨项。全部建议落在「词汇表 / registry 草案 / RFC 正文」层，无一条需要「在编译器加 if」：D-内核「代码是产物」在此满足。

## 5. 与相邻 RFC 的关系

仅陈述 front matter 已登记的交叠，不裁决：
- 删除枚举：本 RFC §6.0 与 accepted RFC-0005（3 值）、draft RFC-0010（含 orphan）、`spec/` L176（4 值+reparent）并存四套口径；其中 spec 与 RFC-0005 的双源已由 RFC-0005-review 交 owner，本报告只重申并列入 owner_escalations，不重开。
- 角色词表：本 RFC §6.1 限定名/label 与 rbac.yaml/stakeholder.yaml 扁平口径为 terminology-drift（限定名/label 本身由 `spec/00-conventions.md:96/100` 规定，非本 RFC 新立）；与 draft RFC-0014 的开放 `user_finder` 同写 spec/03 §3.1、复用 PAT-003，属边界交叠。
- 生命周期钉子：本 RFC §6.2 与 ledger.yaml（lifecycle_pin_with_events）、approval.yaml（bypass_to 双字段）、lifecycle.yaml（无 transitions[].name，只有 action）三处形状/词表交叠。另 approval.yaml 的 `entry_action`/`on_approve`/`on_reject`/`on_recall`（L43/L79/L89/L99）是裸 `action_name` 标量，非 `{kind,name}` 钉子对象，与 §6.2 L190 对「新 Pattern」的强制形状不同（既有 pattern 是否豁免未写明）。
- 流程角色/退化码：本 RFC §6.3 与 approval / stakeholder / notification / RFC-0012 谓词子集边界交叠。

语料回查（BRIEF §3.2 要求补查 ≥2 个未引用系统）：本轮新读 shopex-oms.md 与 infor-epicor.md。shopex-oms.md L39（SX-24 售后四型封闭词汇）、L24（SX-10 五桶库存）表明新域仍能落既有 Pattern，但**未见任何「删除行为」新取值**——支持 §6.0 封闭集的 YAGNI 立场（L62）；infor-epicor.md L47（EP-14 security code 挂菜单）、L36（EP-03 BAQ 查询作一等工件）说明角色/主体是扁平命名 + 存在本 RFC 未覆盖的声明面。二者均未推翻 §6.0，但共同佐证 spec/00 的限定名约定与语料现实相悖。

## 6. 第三方复核记录（2026-10-18 核实轮）

复核人：verify-g7 · 基线提交 4fbfcf5 · 复核条目 21（front matter 9 = claims 7 + escalations 2 / 缺口 6 / 抽样 6）

| # | 条目 | 原报告结论 | 复核判定 | 证据 | 处置 |
|---|---|---|---|---|---|
| 1 | claim1 delete_behavior 取值 | RFC-0013 四值 vs accepted RFC-0005 三值 | 成立 | `docs/rfcs/RFC-0005…md:165`「restrict \| set_null \| cascade」；`:188-191` 门控仅 lookup/master_detail；`RFC-0013:110` 四值、`:113` orphan 别名 | 无改动 |
| 2 | claim2 删除枚举权威归属 | spec L176 已四值、§2.5.1 自称 Specified-by RFC-0005；README 只登记 draft | 成立 | `spec/02-kernel.md:176` 四值；`:190`「Specified by RFC-0005」；`:200` 自引用 reparent 行；`docs/rfcs/README.md:64`「0011–0014 \| draft \| RFC 决策」、`:49`「spec/ 仅登记 / 摘要」、`:42` 以 spec 为现行法律 | 已改引文（补 L49 落点定义） |
| 3 | claim3 orphan 与 RFC-0010 冲突 | RFC-0010 L118 仍列 orphan，L120 定义同 set_null | 成立 | `RFC-0010…md:118`「{ restrict, set_null, cascade, orphan }」、`:120`「orphan = 允许悬空（FK 置 NULL）」 | 无改动 |
| 4 | claim4 角色码语法 vs registry | 限定名 + label-MUST 与 rbac 扁平码/label 可省冲突 | 成立 | `RFC-0013:142-149` 文法、`:152` label MUST；`spec/00-conventions.md:96` 已规定 `[group.]model.name`、`:100` label MUST；`rbac.yaml:27` snake_case、`:28-31` label `required: false`；`stakeholder.yaml:359` `planner`；`org-scope.yaml:74` `sales_manager`；`field-security.yaml:1010` `readable_by: [sales_manager]` | 已改论断（补 spec/00 权威源：冲突方是 registry/迁移表，不是 RFC 新立规则） |
| 5 | claim5 钉子纯引用 vs 带载荷 | ledger L137-141 携带 events[] 载荷；approval bypass_to 双字段 | 部分成立 | `ledger.yaml:81-90` 才是 `lifecycle_pin_with_events` + events 载荷声明，`:137-141` 是事件词表校验；`approval.yaml:52-63` `{state,action}`；`RFC-0013:179` 纯引用 | 已改行号（L137-141 → L81-90，L137-141 降为校验证据） |
| 6 | claim6 kind:transition 符号源 | L178 只认 `transitions[].name`，lifecycle 无此字段 | 不成立 | `RFC-0013:178` 同句列出 `transitions[].action`；`lifecycle.yaml:29-57` 有 `action`（`:41`）；`internal/pattern/ledger.go:117-121` 按 `view.actions[name]` 解析 | 已改论断（`duplicate-definition` → `terminology-drift`，符号源补 action） |
| 7 | claim7 与 RFC-0014 交叠 | RFC-0014 开放 user_finder、同写 spec/03 §3.1、复用 PAT-003 | 成立 | `RFC-0014…md:8` Amends RFC-0013 §6.1；`:9` spec/03 §3.1；`:19-20` user_finder 与 PAT-003 | 无改动 |
| 8 | owner_escalation 1 | spec 正文先行吸收 draft RFC-0013，双源已由 RFC-0005-review 登记 | 成立 | `spec/02-kernel.md:190/208` 自称 RFC-0005；`RFC-0005-review.md:38/128/151` 已登记同一双源 | 无改动 |
| 9 | owner_escalation 2 | RFC-0013 四值与 spec L176「逐字重合」 | 部分成立 | `RFC-0013:110`「restrict \| cascade \| set_null \| reparent」 vs `spec/02-kernel.md:176`「restrict \| set_null \| cascade \| reparent」：集合同、顺序不同；权威归属问题成立 | 已改论断（「逐字重合」→「取值集合相同（顺序不同）」） |
| 10 | GAP-1 · blocking | `kind:transition` 永远不可解析、PAT-003 必失败 | 不成立 | 见 #6；`sequence.yaml:94-95` 明写解析到 `transitions[].action`；实现 `ledger.go:117-121` 已按 action 校验 | 已改严重度（blocking → minor）并改论断 |
| 11 | GAP-2 · blocking | 角色文法与迁移表 L247 自相矛盾 | 成立 | `RFC-0013:142-144` 只给限定名产生式、`:152` label MUST、`:247`「sales_manager…零修改」；`spec/00-conventions.md:96/100` 是命名规则的上位源；`rbac.yaml:28-31` label 可省 | 已改行号与建议方向（命名规则来自 spec/00，缺口在迁移表与 registry，不在命名规则） |
| 12 | GAP-3 · major | RFC 只覆盖引用边 on_delete，记录寿命轴未收编 | 成立 | `crud-behaviors.yaml:23-27` `{hard-delete, soft-delete}`；`lookup.yaml:37-45` allow_inactive、`:96-106` archive（proposed）、`:273-275` 软删待横切 | 无改动 |
| 13 | GAP-4 · major | 流程角色 approver/submitter/audience 无约定码槽位 | 成立 | `RFC-0013:195/197` 主体集与 `{owner, assignee}`；`approval.yaml:514` 私有 approver；`stakeholder.md:184` RACI 归 stakeholder/notification | 无改动 |
| 14 | GAP-5 · minor | label/限定名新 MUST 无诊断码 | 成立 | `RFC-0013:207-212` 四码中没有 label 缺失或非限定名的条件；`internal/diagnostic/codes.go:91-134` 亦无对应码 | 无改动 |
| 15 | GAP-6 · minor | 断链 + `role_code`/`code` 不一致 | 部分成立 | `stakeholder.yaml:12` 指向不存在的 `RFC-0013-stakeholder-role-dictionary.md`；`:32` 字段为 `code`；`stakeholder.md:119` 校验 `code`；原引 `stakeholder.md:161` 是 derived `role` 字段，不证明字典字段名 | 已改行号（删 L161） |
| 16 | 场景 A 门控表/tree | RFC:116-120 与 spec:200-201 同形；tree 值域落四值内 | 成立 | `RFC-0013:116-120` 三行；`spec/02-kernel.md:200-201`；`tree.yaml:46-50` `[restrict, cascade, reparent]` | 无改动 |
| 17 | 场景 B 归档/软删 | §6.0 无 archive/soft-delete，边界未声明 | 成立 | `corpus/systems/odoo.md:24` OD-12；`corpus/systems/saleor.md:32` SA-16；`crud-behaviors.yaml:23-27`；`lookup.yaml:37-45/96-106` | 无改动 |
| 18 | 场景 C transition 钉子 | `name: submit` 不可解析、场景不顺 | 不成立 | `RFC-0013:178` 含 `transitions[].action`；`lifecycle.yaml:41` 有 `submit` 类 action；`ledger.go:117-121` 按 action 解析；`ledger.md:168-173` 示例亦按变迁 action 校验 | 已改论断（不顺 → 顺，文本瑕疵保留） |
| 19 | D1 评分依据 | D1=3，理由含「transition 钉子缺」 | 不成立 | 同上 #18：transition 钉子可解析；D1 剩余缺口只有软删-归档轴（GAP-3） | 已改评分（D1 3 → 4） |
| 20 | §5 approval 与「新 Pattern」 | approval 裸 action_name 与 §6.2 L190「相抵」 | 部分成立 | `approval.yaml:43/79/89/99` 确为裸 `action_name`；`RFC-0013:190` 只约束「新 Pattern」，既有 Pattern 是否豁免未写明 | 已改论断（「相抵」→「形状不同且豁免未写明」） |
| 21 | 场景 A「与 spec:200-201 逐条同形」 | 三行门控与 spec §2.5.1 逐条同形 | 部分成立 | `RFC-0013:116-120` 三行对应 `spec/02-kernel.md:200`；`:201` 的 lookup+cascade / master_detail+set_null 非法组合未在 §6.0 复述，仍由 RFC-0005/spec 承载 | 已改论断（收窄为 L200 三行同形） |

本节小结：成立 12 / 部分成立 5 / 不成立 4；verdict 保持 **conflicts**，理由：删除枚举四源并存（D4=1）与 GAP-2 的角色文法/迁移表自相矛盾均逐行可验；GAP-1 的「transition 无源」被实现与 registry 证伪，已降为 minor，D1 相应由 3 调为 4。

<!-- reviewer-isolated: 本报告结论只对本 RFC 负责，跨份裁决交给汇总轮 -->
