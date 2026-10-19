---
audit: rfc-audit-2026-10-18
rfc: RFC-0003
title: "RFC-0003: Ledger — Multi-Bucket Balance from Immutable Events"
status_in_index: draft
verdict: pass-with-gaps
scores: {D1: 3, D2: 3, D3: 3, D4: 2, D5: 4, D6: 3}
blocking_gaps: [GAP-0003-1, GAP-0003-2]
corpus_checked: [corpus/systems/ledger-odoo-erpnext.md, corpus/systems/shopex-oms.md, corpus/systems/odoo.md, corpus/systems/erpnext.md, corpus/systems/medusa.md, corpus/systems/saleor.md, corpus/systems/infor-epicor.md, corpus/systems/dolibarr.md, corpus/systems/salesforce.md, corpus/erp-crm-patterns.md]
spec_checked: [spec/appendix-b-open-decisions.md#5b-G15, spec/03-patterns.md#L223, spec/02-kernel.md#L131, docs/patterns/ledger.md, docs/patterns/snapshot.md, docs/patterns/audit-log.md, docs/patterns/document-flow.md, docs/patterns/multi-company.md, docs/patterns/schema-prep-open-questions.md#D11-D15, patterns/registry/ledger.yaml, docs/rfcs/README.md#L17,L56]
cross_cutting_claims:
  - with: patterns/registry/ledger.yaml
    topic: ledger 参数集与不变量集（谁是规范正文）
    this_rfc_says: §6.3 仅 5 参数（RFC-0003.md:113-119）、§6.5 仅 I1–I5（:131-137）、§6.8 诊断表无 PAT-001（:157-161）
    other_says: registry 有 8 参数（ledger.yaml:61-93 adjust_semantics/event_matrix/on_transition）、I6 冲销回链与跨 partition 禁令（ledger.yaml:299-312）、PAT-001（ledger.yaml:433）
    kind: duplicate-definition
  - with: docs/patterns/ledger.md
    topic: "`projected` 桶是否存在"
    this_rfc_says: 「`projected` … 可选派生；公式见语料」（RFC-0003.md:109）
    other_says: 桶表不列 projected（ledger.md:69-76），仅在未定项提「是否升 MUST」（ledger.md:287）；registry 扩展桶枚举只含 requested/planned/defective（ledger.yaml:28-31），projected 仅作 unspecified topic（ledger.yaml:420-423）
    kind: terminology-drift
  - with: RFC-0021（draft）
    topic: 跨记录累计的落点（quantity 数量账 vs effects.accumulate）
    this_rfc_says: Related 未列 RFC-0021（RFC-0003.md:8）；「部分派生量跟踪归 ledger 数量账」（ledger.md:191）
    other_says: §9 方案 E 明确否决用 ledger `on_transition` 承载标量累计，落点为 `effects.accumulate`（RFC-0021-accumulating-effect.md:240；ledger 零消费见同文:55 F14）
    kind: boundary-overlap
  - with: spec/02-kernel.md（accepted，RFC-0015/0017）
    topic: 汇率时点 / 金额桶的归属
    this_rfc_says: 「Money / 估值 / 批次……另开 ledger-valuation……不并入本 RFC」（RFC-0003.md:87）；§7 估值 defer（:173）
    other_says: 02-kernel.md:131 SHOULD「业务模型同时记录本币金额并按当时汇率计算（快照 / ledger 机制）」；corpus/erp-crm-patterns.md:80 同口径「按哪天汇率可进 snapshot / ledger 参数」
    kind: ordering-conflict
  - with: RFC-0015 / RFC-0017
    topic: 余额桶字段的类型口径
    this_rfc_says: "蓝本桶字段 `type: decimal`（ledger.md:87-90；registry ledger.yaml:487-490）"
    other_says: RFC-0015 §7 迁移指南第 4 步「库存/数量字段改 `quantity`」（RFC-0015:141），RFC-0017 保持其适用并整数化（RFC-0017:484,523）
    kind: terminology-drift
owner_escalations:
  - "G15 划界已由 RFC §6.6 关闭（不推翻）；但与之相邻的「锁账/结账截止」既未进 §7 Closed/Deferred 表（RFC-0003.md:167-176），也无参数/Escape 落点，仅 pattern 一处带过「锁粒度→Target」（ledger.md:37）。是否补登 defer 或新增声明位，需 owner 拍板——本 RFC 单方无权扩参。"
  - "in_transit 用 location 切片已裁定（RFC-0003.md:108,170；不推翻）。风险登记：SX-10（shopex-oms.md:24）的国内 OMS 形态把「在途」做成桶而非仓，切片方案要求先把中转建模为一等 Location，且跨公司切片被 D15 禁止（ledger.md:193）；平台侧无该词汇时表达成本高。"
  - "02-kernel.md:131（accepted）把汇率时点指向 ledger 机制，而本 RFC 全部金额面 defer——两份文件都「对」，但责任交接（ledger-valuation 是否承接该 SHOULD）需跨 RFC 仲裁，超本域审查权限。"
evidence_confidence: high
verified: {by: verify-g2, at: "2026-10-18", baseline: 4fbfcf5, claims_checked: 25, corrected: 11, verdict_changed: false}
---

## 1. 一句话结论

库存切片账的默认路径（流水→多桶→软硬分离→调拨/盘点/冲销）在语料同构上立得住、可投产评审；但「桶」的真值已分裂在三份文件且口径不一（参数 5 vs 8、不变量 I1–I5 vs +I6、projected 有无），锁账/结账截止零落点、非库存账被最小桶集硬绑死——两个 blocking 缺口收口前，本 RFC 还不能作为唯一规范正文 accept。

## 2. 常用需求走一遍

**场景 ① 销售预占→出库扣减（域内第一高频；EN-ST-03/04 ledger-odoo-erpnext.md:178-179、MD-11 medusa.md:28）**

按 RFC 写（示意，RFC-0003.md:152 以 `on_state` 名义声明「交互，非本 RFC 锁死语法」，pattern 侧改称 `on_transition`）：

```yaml
# 示意
- name: StockBalance            # ledger.md:83-99 蓝本
  patterns:
    - { name: ledger, params: { balance_key: [item, location] } }   # 默认即够用
# SO 确认→reserve[软]；DN done→issue+unreserve[硬+软]（RFC:123-125）
```

顺畅度：**默认路径成立**——`soft_events_in_journal: false` 默认贴近 EN 心智（RFC:117），I2/I3 有派生代数与诊断（RFC:134-135）。但「单据提交→过账」的可声明钉子（`on_transition`）**只存在于 pattern/registry**（ledger.md:150,164-173；ledger.yaml:81-93，由 schema-prep D12 落定，:194），RFC §6.3 参数表（:113-119）没有它——按 RFC 正文写只能手写软事件动作。→ 计入 GAP-0003-3。

**场景 ② 跨仓调拨 + 在途可见（SX-02/SX-10 shopex-oms.md:14,24；EN §4.3 ledger-odoo-erpnext.md:151-155）**

```yaml
# 示意：transfer 双分录（RFC:123,136 I4）；在途=中转 Location 上的 on_hand 切片（RFC:108）
balance_key: [item, location]
# 在途量 := on_hand @ TransitWH —— 需额外建模一等中转库位
```

顺畅度：同公司内**成立**（双分录守恒、诊断 PAT-INV-001，RFC:160）。别扭处有二：(a) OMS 心智的「在途桶」（SX-10 五桶之一）必须换成 location 切片 + 虚拟库位建模——已裁定不重开，风险入 owner_escalations；(b) 跨仓若跨公司，transfer 被 D15 禁止（ledger.md:193），落点甩给 multi-company Unspecified/Declared Service——链路两端都无现行语法。→ 计入 GAP-0003-6 相关交叠。

补充 (b)：Odoo/ERPNext 自身的公司间调拨都以 transit location 各记各账（ledger-odoo-erpnext.md:26,49），说明该形态真实存在且高频；禁令把已验证的同构机制推出了 Pattern 边界。

**场景 ③ 期末盘点校正 + 错账红冲（EN-ST-01/§3.1 ledger-odoo-erpnext.md:82,85,176）**

```yaml
# 示意：adjust_semantics: absolute（ledger.md:148）；reverse_hard + reversal_link（ledger.md:177）
adjust_semantics: absolute
```

顺畅度：**按 pattern/registry 能写，按 RFC 正文写不出来**——`adjust_semantics`、冲销回链（I6）均不在 RFC §6.3/§6.5（:113-137）；且「盘的是上月期末、账已关」**无法表达**：journal 只有一个 `posting_datetime`（ledger.md:36），`posting_order` 闭集单值（ledger.yaml:53-57），无任何截止/锁账声明位。→ GAP-0003-1 / GAP-0003-3。

- 高频清单核对：软硬分离 journal（✓ RFC:117）、负库存拒绝默认（✓ RFC:118）、未知事件禁写（✓ RFC:137 I5）、盘点校正（△ registry/pattern 有、RFC 无）、冲销（△ 同上）、锁账/期间截止（✗）、多币种/汇率桶（✗ 整体 defer）、序列号工作流（△ 已登记 defer，ledger.md:288）。

## 3. 个性化需求走一遍

**机制 A：预算账复用 ledger Intent（ledger-odoo-erpnext.md:62-69 预算同构映射表；RFC:174「Intent 可复用」）**
要表达：部门预算「已拨付 / 冻结 / 可用」三桶账（语料 §2 映射表明确给出去向）。现状：`buckets` requires **必须覆盖** `[on_hand, reserved, inbound, available]`（RFC:115,151；ledger.yaml:103-107）——预算账被迫携带四个库存语义假桶才能合法声明，或根本不能用本 Pattern。「Intent 可复用」与「最小集硬绑库存」互斥（GAP-0003-2）。扩展点检查：`event_matrix` 可加向量（ledger.yaml:70-80）但过不了 requires；唯一绕行是等 `budget` 行业特化——RFC 自己说待第三证（:174），即当前无落点。

**机制 B：倒签修复 + 期间封账（EN-ST-07 ledger-odoo-erpnext.md:182；行业通用：ERPNext Period Closing / Odoo 锁定日）**
要表达：「T 日前的流水不可新增/重算，倒签须走审批例外」。现状：G15 划界只回答「序进参数、重算算法进 Target」（RFC:141-145），漂移「MUST 可检测」但未指定诊断码（RFC:143 vs §6.8 表 :157-161 无对应码）；「允不允许倒签/何时封账」三处文件（RFC/pattern/registry）均无声明位——静默退化为「实现自己决定」。双日期（业务发生日≠记账日）同样无处表达：事件词汇与包络只有单一时点（ledger.md:36）。→ GAP-0003-1、GAP-0003-4。

## 4. 缺口清单

| ID | 严重度 | 业务场景 | 现状为何不行（证据） | 收敛方向（内核判据） | 影响文件 |
|---|---|---|---|---|---|
| **GAP-0003-1** | **blocking** | 期末结账后锁账；倒签审批例外（制造/零售月结刚需） | RFC §7 Closed/Deferred 表（:167-176）无此议题；`posting_order` 单值闭集（ledger.yaml:53-57）；pattern 仅一句「锁粒度→Target」（:37），BIR 侧无「是否锁账」能力声明位 | 优先改声明层：§7 补登 defer 或在 Pattern 增「cutoff/lock 由 Target 钩子承担且 MUST 显式声明」的词汇位；禁止留白 | RFC-0003.md、ledger.md、registry/ledger.yaml、appendix-b G15 节 |
| **GAP-0003-2** | **blocking** | 预算/费用账、积分账复用同一 Pattern（语料 :62-69 同构映射） | buckets requires 硬绑库存四最小桶（RFC:115,151；ledger.yaml:103-107），与 RFC:174「Intent 可复用」自相矛盾→语义二义 | 改词汇表：canonical 最小集抽象为「主量桶+占用桶+承诺桶+派生可用」角色名，库存四名降为模板默认 | RFC-0003.md §6.2/§6.3、ledger.yaml params/requires、ledger.md 桶表 |
| **GAP-0003-3** | major | 任何人以 RFC 为规范正文写作/评审 | 参数 5 vs 8、I1–I5 vs +I6+跨partition禁令、PAT-001 只在 registry（对照 RFC:113-119/:131-137/:157-161 与 ledger.yaml:61-93/:299-312/:433；增项来自 schema-prep D11–D15 :193-197 未回填 RFC） | 一份定义：schema-prep 增量回填 RFC §6，或 RFC 收口为指向 registry 的指针 + 变更日志 | RFC-0003.md、registry/ledger.yaml、ledger.md |
| **GAP-0003-4** | major | 倒签修复、按业务日/记账日两口径报表 | 时点单一：包络运行时列只有 `posting_datetime`（ledger.md:36）；无「事件日期角色」词汇；EN-ST-07 只处理漂移不处理日期语义 | 词汇表增「过账日 vs 生效日」双时态角色的显式 defer 或参数（与 G14 时态模型划界联动） | RFC-0003.md §6.3/§6.6、ledger.md、appendix-b |
| **GAP-0003-5** | major | 领域专属账（如医药质检分流、寄售）自定义 event_matrix | 向量值语法三处互指均未定义：RFC:127「以语料 §4 与 Pattern Spec 为准」→ledger.md:128 指 registry 矩阵→ledger.yaml:206-274 用 `+q_if_releasing_commit`/`negate_original` 等伪码（:206 自称 informative）；作者照什么语法写合法向量？ | 把 vector 值文法（符号闭集）写进 registry 为规范性，其余两份降为镜像 | registry/ledger.yaml、ledger.md、corpus §4 |
| **GAP-0003-6** | major | 多币种仓的账本（DL-07 dolibarr.md:17 五字段组；MD-08 medusa.md:20） | 02-kernel.md:131（accepted）把汇率时点 SHOULD 指向「快照/ledger 机制」，本 RFC 无任何金额面参数且整体 defer（:87,:173）→现行 spec 引用了草案 RFC 未提供也不声称提供的能力 | 交汇总轮裁定交接责任；本 RFC 至少在 §7 对 erp-crm-patterns.md:80 的「ledger 参数」落点显式回应 | RFC-0003.md §7、spec/02-kernel.md、ledger-valuation（未来） |
| GAP-0003-7 | minor | 库存量桶的可换算单位 | 蓝本桶字段 `decimal`（ledger.md:87-90）与 RFC-0015:141「库存字段改 quantity」、RFC-0017:484,523 整数化口径相左；UoM 折在 pattern:284 挂 Unspecified | 蓝本改 `quantity` 或在 §6.2 登记与 RFC-0017 units 表的交互 defer | ledger.md、registry examples |
| GAP-0003-8 | minor | 预占竞态与部分满足（SA-11 saleor.md:27、MD-11 allow_backorder） | 已诚实登记 unspecified（ledger.md:283；ledger.yaml:406-409），但允许负库存 `true` 分支整体 Unspecified（RFC:118）却无诊断码 | §6.8 补「降级到 Target 时 MUST 发 X 码」的登记 | RFC-0003.md §6.8、ledger.yaml diagnostics |

六维证据：D1=3（场景②③卡锁账与钉子语法）；D2=3（蓝本可用但桶集/字段/键三处重复声明，ledger.md:83-99）；D3=3（event_matrix/on_transition 是真扩展点 ledger.yaml:70-93，但受 GAP-0003-2/5 制约）；D4=2（GAP-0003-3/4/6）；D5=4（上游词汇基本业务化，伪码向量属 D4/D6 侧）；D6=3（PAT 族与静态校验成形 ledger.md:152-162，但漂移检测、I6、负库存降级无码）。

## 5. 与相邻 RFC 的关系

仅陈述 front matter 登记的交叠，不裁决：
- **registry/pattern 三份真值**：参数、不变量、projected 桶、诊断码四处口径差（GAP-0003-3）；pattern 自称 proposal-draft 并回链 RFC（ledger.md:3-5），registry 自称「Design locked by RFC-0003」（ledger.yaml:3），但后两者内容已超 RFC。
- **RFC-0021（draft）**：跨记录累计载体之争——RFC-0021-accumulating-effect.md:240 否决 ledger 承载标量累计；ledger.md:191 又把「部分派生量跟踪」揽进数量账。边界词「数量账 vs accumulate effect」未在任何一侧定义。
- **spec/02-kernel.md（RFC-0015/0017 accepted）**：:131 汇率时点指向 ledger；RFC-0003 整体 defer 金额面。
- **RFC-0015/0017**：桶字段类型 decimal vs quantity（GAP-0003-7）。
- **RFC-0006 / multi-company**：跨 partition transfer 禁令双侧条文一致（ledger.md:193 ↔ multi-company.md:157），未发现口径漂移，仅链路无现行落点（场景 ②b）。
- **划界相邻件（snapshot / audit-log / lifecycle / document-flow）**：本次逐一回查——snapshot.md:22、audit-log.md:19,178、document-flow.md:27,149,210 与 ledger.md:195-205 的划界表互指对称，未发现第二真值；lifecycle 交互已收敛到 `on_transition`（schema-prep D12 :194），但同 GAP-0003-3 原因未回填 RFC §6。
- **对账/快照差异专项**（审计重点 7）：账实核对的「校正」侧有 `adjust`（delta/absolute）承接，「外部账核对」侧归 SX-14 式 Declared Service（shopex-oms.md:28）与 erp-crm-patterns.md:79「收付核销/对账→候选或 Service」——本 RFC 未言明但对语料属既有划界，不单列缺口。

## 6. 第三方复核记录（2026-10-18 核实轮）

复核人：verify-g2 · 基线提交 4fbfcf5 · 复核条目 25（front matter 8 / 缺口 8 / 抽样 8 / 可解析性 1）

| # | 条目 | 原报告结论 | 复核判定 | 证据 | 处置 |
|---|---|---|---|---|---|
| 1 | front matter #1 registry 参数 5 vs 8、I1–I5 vs I6、PAT-001 | 成立 | 成立（归因错） | `ledger.yaml:23-93` 八个参数键（buckets/balance_key/soft_events_in_journal/allow_negative_on_hand/posting_order/adjust_semantics/event_matrix/on_transition）；`:299-300` `- id: I6`；`:305` `cross_partition_transfer_forbidden_this_draft`；`:433` `- code: PAT-001` | 已改行号（`:299-310`→`ledger.yaml:299-312`、`:433`→`ledger.yaml:433`） |
| 2 | front matter #2 projected 桶有无 | 成立 | 成立（归因错） | `ledger.md:69-76` 桶表仅 6 行无 projected；`ledger.md:287`「projected 派生公式是否升 MUST」；`ledger.yaml:28-31` 扩展桶枚举；`ledger.yaml:420-423` `projected_formula_lock` | 已改行号（`:287`→`ledger.md:287`、`:420-423`→`ledger.yaml:420-423`） |
| 3 | front matter #3 RFC-0021 否决 ledger 承载标量累计 | 成立 | 成立（归因错） | `RFC-0021-accumulating-effect.md:240`「E：复用 ledger pattern 的 `on_transition` 承载」；`:55` F14「ledger 当前零消费」 | 已改引文归属（`RFC-0021:240`→全名，`:55` 同） |
| 4 | front matter #4 汇率时点归属（02-kernel:131 / erp-crm-patterns:80） | 成立 | 成立 | `spec/02-kernel.md:131` SHOULD「同时记录本币金额并按当时汇率计算（快照 / ledger 机制）」；`corpus/erp-crm-patterns.md:80` 同口径 | 无改动 |
| 5 | front matter #5 桶字段 decimal vs quantity | 成立 | 成立 | `ledger.md:87-90` 四个 `type: decimal`；`RFC-0015:141`、`RFC-0017:484,523`；`ledger.yaml:487-490` | 无改动 |
| 6 | escalation 1 锁账/结账截止无落点 | 成立 | 成立 | `RFC-0003.md` 全文 grep 关键字 `锁 / cutoff / period / 期间 / 结账` 仅 3 处「锁定/锁死」语义，§7（:167-176）8 行 = 4 关闭 + 4 defer，无锁账；`ledger.md:37` 唯一「锁粒度→Target（G15）」 | 无改动 |
| 7 | escalation 2 in_transit=location 切片 + D15 跨公司禁令 | 成立 | 成立 | `RFC-0003.md:108,170`；`shopex-oms.md:24` SX-10 五桶；`ledger.md:193` 跨 partition 禁止；`multi-company.md:157` 同条文 | 无改动 |
| 8 | escalation 3 ledger-valuation 是否承接 02-kernel:131 的 SHOULD | 成立 | 成立 | `RFC-0003.md:87`「另开 ledger-valuation…不并入本 RFC」、`:173` 估值 defer；`spec/02-kernel.md:131` 为 SHOULD 指向 | 无改动（保留 owner 拍板） |
| 9 | GAP-0003-1 blocking 锁账零落点 | blocking | 成立 | 同 #6；`ledger.yaml:53-57` `values: [by_posting_datetime]` 单值闭集 | 无改动 |
| 10 | GAP-0003-2 blocking 最小桶硬绑库存 | blocking | 成立 | `RFC-0003.md:115` 默认四桶、`:151`「buckets 含最小集（或显式超集）」、`:174`「Intent 可复用」；`ledger.yaml:103-107` `covers_canonical_minimal` | 无改动 |
| 11 | GAP-0003-3 major 三份真值 | major | 成立（证据行号错） | 同 #1；`schema-prep-open-questions.md:193-197` = D11–D15 五行（原 `:187-192` 实为 D5–D10） | 已改行号（`:187-192`→`:193-197`） |
| 12 | GAP-0003-4 major 双日期无词汇 | major | 成立 | `ledger.md:36` 运行时列仅 `posting_datetime` 单一列；`RFC-0003.md:141-145` 只规定序进 Pattern、算法进 Target | 无改动 |
| 13 | GAP-0003-5 major event_matrix 向量文法无定义 | major | 成立（引证范围偏移） | `RFC-0003.md:127`→`ledger.md:128`→`ledger.yaml:206-274`，`:206` 原文「# Default event → bucket delta matrix (informative mirror of corpus §4)」，`:213` `-q_if_releasing_commit`、`:240` `negate_original` | 已改行号（`:209-274`→`:206-274`，informative 归到 :206） |
| 14 | GAP-0003-6 major 多币种无金额面 | major | 成立 | `dolibarr.md:17` DL-07 五字段组、`medusa.md:20` MD-08；`RFC-0003.md:87,173` 整体 defer | 无改动 |
| 15 | GAP-0003-7 minor decimal vs quantity | minor | 成立 | 同 #5；`ledger.md:284` UoM 折算 Unspecified | 无改动 |
| 16 | GAP-0003-8 minor 负库存 true 分支无诊断码 | minor | 成立 | `RFC-0003.md:118`「true → 行为 Unspecified / Target」；§6.8（:157-161）无对应码；`ledger.yaml:406-409` `soft_event_partial_satisfaction` | 无改动 |
| 17 | 抽样 §6.3/§6.5/§6.8 参数与不变量条数 | 5 参数、I1–I5、无 PAT-001 | 成立 | `RFC-0003.md:113-119`（5 行）、`:131-137`（I1–I5）、`:157-161`（PAT-002/003/INV-001/CONFLICT-001） | 无改动 |
| 18 | 抽样 ledger.md 桶表与未定项 | 无 projected、:287 未定 | 成立 | 同 #2 | 无改动 |
| 19 | 抽样 `on_state` / `on_transition` 用词 | RFC:152 声明 on_transition | 部分成立 | `RFC-0003.md:152` 原文为「可选与 lifecycle `on_state` 钉过账（交互，非本 RFC 锁死语法）」；`ledger.md:150,164-173`、`ledger.yaml:81-93` 才叫 `on_transition` | 已改论断（补 `on_state` 原名并注明 pattern 侧改称） |
| 20 | 抽样 schema-prep D12 落定位置 | :189 | 不成立 | `schema-prep-open-questions.md:194` = D12「过账钉子锁形状」（:189 实为 D6 行） | 已改行号（两处 :189→:194） |
| 21 | 抽样语料行号（EN-ST-01:176 / EN-ST-07:182 / adjust:82 / reverse_hard:85 / SX-10:24 / DL-07:17 / MD-08:20） | 逐条 | 成立 | 逐行直读，原文与报告描述一致 | 无改动 |
| 22 | 抽样划界对称（snapshot:22、audit-log:19,178、document-flow:27,149,210、multi-company:157、ledger.md:195-205） | 无第二真值 | 成立 | 五处互指条目原文对称；`ledger.md:193` ↔ `multi-company.md:157` 口径一致 | 无改动 |
| 23 | front matter 可被程序解析（BRIEF §5 要求） | 假定合法 | 不成立 | `Psych.parse` 报错两处：`topic: \`projected\` 桶是否存在`（行首反引号）与 `this_rfc_says: 蓝本桶字段 \`type: decimal\`…`（裸值内含 `: `） | 已改语法（两处加引号，语义未变；现 `Psych.parse` 通过） |
| 24 | 抽样「§7 defer 表」的概括 | 整表称 defer 表 | 不成立 | `RFC-0003.md:165` 表题「Open Decisions — **Closed vs Deferred**」；:169-172 四行为「关闭」、:173-176 四行为「defer」 | 已改论断（改称 Closed/Deferred 表并补 4 关闭 / 4 defer，两处） |
| 25 | 抽样 D6 证据「PAT 族与静态校验」 | ledger.md:154-162 | 部分成立 | `ledger.md:152` 才是 PAT-002/003/INV-001 三码句；:154-162 只覆盖三条静态校验，缺 PAT 族那行 | 已改行号（:154-162→:152-162） |

本节小结：成立 20 / 部分成立 2 / 不成立 3；verdict 保持 `pass-with-gaps`，两个 blocking 缺口（锁账零落点、最小桶硬绑库存）经复核均有原文支撑，未降级、未删除。

<!-- reviewer-isolated: 本报告结论只对本 RFC 负责，跨份裁决交给汇总轮 -->

