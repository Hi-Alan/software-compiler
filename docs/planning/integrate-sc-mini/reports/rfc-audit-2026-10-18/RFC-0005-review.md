---
audit: rfc-audit-2026-10-18
rfc: RFC-0005
title: Relation Ownership Strength (Lookup vs Master-Detail)
status_in_index: accepted（docs/rfcs/README.md:19；台账 58 行标「双源，待收口」）
verdict: pass-with-gaps
scores: {D1: 4, D2: 4, D3: 3, D4: 2, D5: 4, D6: 4}
blocking_gaps: [GAP-0005-1]
corpus_checked: [corpus/systems/salesforce.md, corpus/systems/erpnext.md, corpus/systems/dolibarr.md, corpus/systems/odoo.md, corpus/systems/servicenow.md, corpus/systems/medusa.md, corpus/systems/saleor.md, corpus/systems/workday.md]
spec_checked: [spec/02-kernel.md#2.5.1, spec/appendix-b-open-decisions.md#6b]
cross_cutting_claims:
  - with: spec/02-kernel.md §2.5.1
    topic: Kernel delete_behavior 枚举取值
    this_rfc_says: §6.0 line 165 `delete_behavior ::= restrict | set_null | cascade`
    other_says: line 176 `delete_behavior ::= restrict | set_null | cascade | reparent`
    kind: duplicate-definition
  - with: spec/02-kernel.md §2.5.1
    topic: 删除行为合法空间按载体门控
    this_rfc_says: §6.2 line 189-191 只有 lookup / master_detail 两行
    other_says: line 200 增列「自引用边（tree 父边）：restrict | cascade | reparent」
    kind: duplicate-definition
  - with: RFC-0013 §6.0
    topic: delete_behavior / orphan / reparent 归一
    this_rfc_says: §6.0/6.2 未含 reparent，§6.0 line 165 三值
    other_says: RFC-0013 line 110 修订为四值、line 113 `orphan ≡ set_null`、line 122 reparent 仅自引用边（RFC-0013 状态 `draft`，README:27）
    kind: ordering-conflict
  - with: RFC-0010 §6.1
    topic: 引用字段 on_delete 取值空间
    this_rfc_says: §6.2 line 190 `lookup` 合法 `on_delete`：restrict | set_null
    other_says: RFC-0010 line 118 `on_delete ∈ { restrict, set_null, cascade, orphan }`，line 120 orphan=「FK 置 NULL」
    kind: terminology-drift
  - with: RFC-0002 §6.2
    topic: L3-C `controlled_by_parent` 门控谓词
    this_rfc_says: §6.5 line 222 L3-C 仅当 `strength = master_detail`
    other_says: RFC-0002 line 125 L3-C = master-detail 交互 `controlled_by_parent`（RFC-0002 未提强度枚举；「不要求改强度枚举」见 RFC-0005:223 自述）
    kind: boundary-overlap
owner_escalations:
  - spec §2.5.1（正文，现行法律）已吸收 `draft` 状态 RFC-0013 的 `reparent` 与自引用边门控行，而 `accepted` 的 RFC-0005 §6.0/6.2 仍是三值、无自引用行——同一 Kernel MUST 现下同时存在两份口径。按权威顺序（README:42、appendix-b:9「不得因仍列附录即当 Unspecified」）应以 spec §2.5.1 为现行真值；但 RFC-0013 未 accept 前，spec 的 `reparent`/`orphan≡set_null` 缺一份 accepted 源背书。请 owner 拍板收口节奏（不推翻 X2 裁决，只提双源风险）。
evidence_confidence: high
verified: {by: verify-g3, at: "2026-10-18", baseline: 4fbfcf5, claims_checked: 14, corrected: 5, verdict_changed: false}
---

# RFC-0005 表达力审计

## 1. 一句话结论

该域核心场景（头行强属主、字典弱引用、可空引用置空）表达充分、有 golden 覆盖，可投产；**卡点在「一份定义」**：`delete_behavior` 取值空间在 RFC-0005 §6.0、spec §2.5.1、RFC-0010 §6.1、RFC-0013 §6.0 四处各写一套，且 spec 正文已先行吸收未 accepted 的 RFC-0013（`reparent`），构成 Kernel MUST 的二义真值（GAP-0005-1，blocking）。多父强属主、变目标（polymorphic）引用两类个性化关系只能绕 Kernel、落编译逻辑或等下一版 RFC（GAP-0005-2/3，major）。X2 已 accepted（appendix-b:210-226），本报告不重开二分强度与「拒绝第三档强度」的裁决，仅在其外延标注表达力风险。

## 2. 常用需求走一遍

### 场景 A：订单头行强属主 + 级联删除（corpus SF-03 salesforce.md:13；EN-04 erpnext.md:14；DL-04）

```yaml
# 示意
- name: SalesOrder
  relations:
    - { name: lines, type: collection, target: OrderLine, strength: master_detail, on_delete: cascade }
- name: OrderLine
  fields:
    - { name: order, type: reference, target: SalesOrder, required: true, strength: master_detail, on_delete: cascade }
    - { name: seq, type: integer, required: true }        # 行序
  patterns: [master-detail]
```

顺畅。§6.3（line 199-206）规定 Expand 双端标记、缺一致性报 `PAT-CONFLICT-001`；golden 已锁 `Quote.lines.strength` / `OrderLine.order.strength`（§10.1 line 281-282；`conformance/level-2/quote-to-cash/manifest.yaml:9-12`）。Field 与 Relation 同型承载（§6.0 EdgeCarrier line 168）是本合同最扎实的设计，`OrderLine.order` 走 `fields[]` 也能取 strength。

### 场景 B：字典弱引用 + 被引用禁止删除（corpus OD-07 odoo.md:17；DL-06）

```yaml
# 示意
- name: Quote
  fields:
    - { name: payment_term, type: reference, target: PaymentTerm }   # 缺省即 lookup
- name: PaymentTerm
  patterns: [crud, lookup]   # lookup Pattern 挂目录宿主
```

顺畅。§6.1（line 182）省略 `strength` ≡ `lookup`；§6.4（line 210-215）双轴划界正确——引用 `Product`/`Contact` 的边为 lookup，目标 MUST NOT 因此获得 Pattern `lookup`（spec §2.5.1 line 205 同口径）。样板极少。

### 场景 C：可空引用，删除目标时置空（corpus SF-03 line 13「lookup 可空可跨」）

```yaml
# 示意
- name: Ticket
  fields:
    - { name: assignee, type: reference, target: User, required: false,
        strength: lookup, on_delete: set_null }
```

顺畅。§6.2（line 190）`lookup` 下 `set_null` 仅当引用可空合法——必填 + `set_null` 会落 `KERN-REL-001`（§6.6 line 232）。可空/必填 × 级联/置空的这一组正交覆盖到位。

小结：三条高频默认路径均可写、样板少、意图一望即知；D1/D2 给 4。

## 3. 个性化需求走一遍

### 机制 A：多父强属主（SF junction object：一条记录同时 master-detail 到两个父）

现实需求：Salesforce Relationship/junction 对象同时向 Account 与 Contact 各建一条 master-detail，两个父都级联删除、都可 roll-up、都可权限随父。corpus 佐证多父形态存在：medusa.md:14（MD-02 Product→Options→Variants，变体由多选项笛卡尔生成）、medusa.md:19（MD-07 一 Variant 映射多 Inventory Item，「master-detail 扩展或 BOM 近亲」）。

现状：Kernel 强度是**逐边**位（§6.0 line 143-161），理论上可把同一 detail 的两条 `reference` 都手写 `strength: master_detail`。但 `master-detail` Pattern 的 invariant「父引用唯一且必填」明确把双父从属排除在外（master-detail.md:171「需要 junction 语义时用两个 `strength: lookup` 的独立 reference，而不是两个 master-detail」）。于是双强属主**只能用 Kernel 位手工拼、不能借 Pattern 投影**，且要绕开 §6.1 line 184 的 `PAT-003`（须手补「等价完整强属主约束：双端强度、父引用必填、行序、合法 on_delete」）。能表达但样板重、脱离 Pattern 声明层——落 D3 扩展力不足，见 GAP-0005-2。

### 机制 B：变目标弱引用（polymorphic，corpus EN-06 erpnext.md:16「Dynamic Link：目标类型字段 + 目标 ID，可指向任意 DocType」）

现实需求：评论/附件挂任意实体（servicenow.md:17 SN-07 m2m 生成器、workday.md 对象图寻址 WD-01 亦属变目标遍历）。

现状：§6.0（line 146、156）`target: EntityName` 是固定单值，`strength` / `on_delete` 附着要求一个确定的目标实体。polymorphic 边无固定 target，EdgeCarrier 无法挂；且 `many_many` 在 spec §2.5 line 184 仍 **Unspecified**。此类边只能退化成一对手工 `reference` + 判别 enum，删除语义由实现自决。GAP-0005-3。

## 4. 缺口清单

### 双源收口对照（RFC-0005 §6 ↔ spec/02-kernel.md §2.5.1 重复 MUST 逐条）

台账 README:58 标「双源，待收口」。下列 MUST 在 RFC §6 与 spec 正文各写一遍（同一法律、两处并列）：

| RFC-0005 §6 条目 | spec 正文重复处 | 口径 |
|---|---|---|
| §6.0 EdgeCarrier（Field/Relation 同型承载，line 152-168） | §2.5.1 line 193 | 一致 |
| §6.0 路径解析（line 170-174） | line 195 | 一致 |
| §6.1 `strength` 省略 ≡ lookup（line 182-183） | line 199 | 一致 |
| §6.1 裸 `master_detail` → `PAT-003`（line 184） | line 202 | 一致 |
| §6.0 `delete_behavior` 枚举（line 165，三值） | line 176（四值含 reparent） | **分裂** |
| §6.2 删除空间表（line 189-191，两行） | line 200-201（三行含自引用边） | **分裂** |
| §6.3 Expand 双端配对（line 199-203） | line 203 | 一致 |
| §6.3/6.6 强度冲突 → `PAT-CONFLICT-001`（line 206/229） | line 204 | 一致 |
| §6.4 双轴、主数据不获 Pattern lookup（line 210-215） | line 205 | 一致 |
| §6.5 聚合 / L3-C 仅 `master_detail`（line 219-223） | line 206 | 一致 |
| §6.6 `KERN-REL-001` 条件（line 232，仅 lookup+cascade、MD+set_null） | line 201（另含非自引用边+reparent）；诊断码行 line 300 | **分裂** |

**RFC-0013 修订之后哪份是真值：** 按权威顺序（README:42「同一条 MUST 最终以 spec 为唯一现行法律」、appendix-b:9），现行真值 = **spec §2.5.1**（含 reparent、自引用边门控行）。但支撑这些新值的 RFC-0013 仍是 `draft`（README:27），故 RFC-0005 §6.0/6.2/6.6 这三处「分裂」条目属 spec 正文先行、accepted 源未背书。收口动作：RFC-0013 若 accepted，RFC-0005 §6 一致条改为指向 spec 的引用（README:42「RFC 在 `implemented` 后应改为指向 spec，不再并列完整 Normative Text」）；若 RFC-0013 未过，spec §2.5.1 的 `reparent`/自引用行应先撤回以免正文超前。此节奏问题已列 owner_escalations。

### GAP-0005-1 · blocking · delete_behavior 取值空间四处真值不一

业务场景：建模者写 `strength: lookup, on_delete: reparent`（自引用弱链删父改挂祖父，tree.md:82 `on_delete_children` 有此值）。四份文档给出四套合法空间——RFC-0005 §6.0 line 165 = `restrict|set_null|cascade`（无 reparent、无自引用行）；spec §2.5.1 line 176 = `restrict|set_null|cascade|reparent` 且 line 200 增自引用边门控行；RFC-0010 §6.1 line 118 = `{restrict,set_null,cascade,orphan}`（`orphan` 与 set_null 同义，line 120）；RFC-0013 §6.0 line 110/113 = 四值且 `orphan ≡ set_null`。`orphan`/`reparent` 是否合法、`set_null` 与 `orphan` 是否同义，编译器无法判定唯一答案，Validate 结论随读哪份而变——正是 BRIEF §6「语义有二义真值」。

收敛方向（改词汇表/数据优先，非编译逻辑）：以 spec §2.5.1 为唯一现行法律，`delete_behavior ::= restrict|set_null|cascade|reparent`，`orphan` 收编为历史别名（loader 归一 + deprecation warning，RFC-0013 §6.0 line 113）；RFC-0005 §6.0/6.2 收敛为指向 spec 的引用（README:42「同一条 MUST 最终以 spec 为唯一现行法律」、spec/08 §4.2）。RFC-0010 §6.1 的 `orphan` 改写为 `set_null`。注意：spec 已含 `reparent` 但 RFC-0013 仍是 `draft`（README:27），收口前属「正文超前于 accepted 源」——列入 owner_escalations。影响文件：docs/rfcs/RFC-0005 §6.0/6.2、spec/02-kernel.md §2.5.1、docs/rfcs/RFC-0010 §6.1、docs/rfcs/RFC-0013 §6.0。

### GAP-0005-2 · major · 多父强属主无法经 Pattern 表达

业务场景：junction / 变体笛卡尔 / BOM（medusa.md:14/19）。一个 detail 需两个级联删除 + 可 roll-up + 随父鉴权的主。

现状：Kernel 逐边强度可手标双 `master_detail`，但 §6.1 line 184 要求「配套强属主图像」否则 `PAT-003`，而 `master-detail` Pattern invariant「父引用唯一且必填」（master-detail.md:171）主动排除双父——两条合法强度被 Pattern 层拒之门外，只能完全脱离声明式 Pattern 手写全部图像约束，违反「常用能力走 Pattern、个性化走受控扩展」。四条内核下：这是 X2 二分裁决的外延空白（不推翻二分本身）。收敛方向：另立短 RFC 定义 junction 结构族（两条 master_detail + junction Entity 的行序/roll-up 门控），或在 master-detail.md 增受控参数放开「多父」而不引入第三档强度。影响文件：docs/patterns/master-detail.md:169-171、RFC-0005 §6.1。

### GAP-0005-3 · major · 变目标 / many-many 边无强度与删除载体

业务场景：EN-06 Dynamic Link、SN-07 m2m 生成器、跨聚合弱引用与孤儿治理。

现状：§6.0 line 155 `target: EntityName` 单值固定，polymorphic / many-many 边无处挂 `strength`/`on_delete`；spec §2.5 line 184 `many_many` 仍 Unspecified。孤儿治理（父删、子悬空）只有 `restrict`（拒删）/`set_null`（置空）两法，无「归档孤儿 / 软孤儿」策略（soft-delete × 级联在 §8 line 256、§11 line 311 明列 Unspecified）。缺口目前**静默**交由实现决定，触及 D6 边界但主维度归 D3（扩展力）。收敛方向：把 polymorphic/m2m 边定义为 EdgeCarrier 的合法子类（target 允许为类型集），删除行为枚举若需 `archive` 须先出 soft-delete 组合 RFC；MUST NOT 在编译器加 if 猜目标。影响文件：spec/02-kernel.md §2.5、RFC-0005 §6.0/§11。

## 5. 与相邻 RFC 的关系（不裁决）

- spec §2.5.1 与 RFC-0005 §6：同为 `delete_behavior` 与删除门控的规范性文本，取值口径不一致（见 front matter 前两条 claim），台账 README:58 已标「双源，待收口」。
- RFC-0013 §6.0（`draft`）声明修订 RFC-0005 §6.0/6.2（README:27、RFC-0013:8/107）；spec 正文似已按 RFC-0013 更新，RFC-0005 本体未同步 → ordering-conflict，交汇总轮裁定收口先后。
- RFC-0010 §6.1 line 118 另立 `on_delete` 四值含 `orphan`，与 RFC-0005 §6.2、RFC-0013 的 `orphan≡set_null` 归一构成 terminology-drift。
- RFC-0002 §6.2 line 125 的 L3-C `controlled_by_parent` 依赖本 RFC 的 `strength = master_detail` 门控谓词（§6.5 line 222）；二者为 boundary-overlap，无取值冲突，RFC-0002（accepted）为纪律源。
- RFC-0008 为实体类型单继承（line 166「每个实体至多一个直接父」），与本 RFC 记录级多父强属主（GAP-0005-2）是不同轴，未纳入本份 claim。

## 6. 第三方复核记录（2026-10-18 核实轮）

复核人：verify-g3 · 基线提交 4fbfcf5 · 复核条目 14（front matter 6 / 缺口 3 / 抽样 5）

| # | 条目 | 原报告结论 | 复核判定 | 证据 | 处置 |
|---|---|---|---|---|---|
| 1 | claim1 `delete_behavior` 取值空间 | RFC §6.0:165 三值 vs spec §2.5.1:176 四值 | 成立 | `docs/rfcs/RFC-0005…md:165`「restrict \| set_null \| cascade」；`spec/02-kernel.md:176`「…\| reparent」 | 无改动 |
| 2 | claim2 删除空间按载体门控 | RFC §6.2:189-191 两行 vs spec:200 三行 | 成立 | RFC:188-191 仅 lookup/master_detail 两行；spec:200 增「自引用边（tree 父边）：restrict \| cascade \| reparent」 | 无改动 |
| 3 | claim3 与 RFC-0013 归一 | :110 四值、:113 `orphan ≡ set_null`、:122 reparent 仅自引用 | 成立 | `RFC-0013…md:110/113/122` 逐字核；README:27 该 RFC `draft` | 无改动 |
| 4 | claim4 与 RFC-0010 漂移 | :118 四值含 orphan、:120 orphan=FK 置 NULL | 成立 | `RFC-0010…md:118`「{ restrict, set_null, cascade, orphan }」；:120「orphan = 允许悬空（FK 置 NULL）」 | 无改动 |
| 5 | claim5 与 RFC-0002 §6.2 交叠 | RFC-0002:125「L3-C …不要求改强度枚举」 | 部分成立 | `RFC-0002…md:125` 仅写「master-detail 交互 controlled_by_parent」，无「强度枚举」；该句实为 RFC-0005:223 自述 | 已改论断（quote 归位） |
| 6 | owner_escalation 双源收口节奏 | spec 正文先行吸收 draft RFC-0013；请 owner 定节奏 | 成立 | README:42 权威顺序；README:58 标「双源，待收口」；`appendix-b:9`「不得因仍列于本附录而当作 Unspecified」 | 无改动 |
| 7 | GAP-0005-1 · blocking | 四处各写一套合法空间 ⇒ 二义真值 | 成立 | RFC-0005:165 / spec:176+200 / RFC-0010:118 / RFC-0013:110,113 四处原文并存；BRIEF §6「语义有二义真值」 | 无改动（另见下行备注） |
| 8 | GAP-0005-2 · major | 双父强属主被 Pattern invariant 排除 | 成立 | `docs/patterns/master-detail.md:171`「需要 junction 语义时，使用两个独立 reference（均为 strength: lookup）…而不是两个 master-detail」 | 无改动 |
| 9 | GAP-0005-3 · major | polymorphic 边无承载，锚点 `§6.0 line 155、163` | 部分成立 | 结论成立（RFC:146/156 `target: EntityName` 单值；spec:184 `many_many` Unspecified）；原引 155=`type: reference`、163=`ownership_strength ::=`，非 target 行 | 已改行号（155、163 → 146、156） |
| 10 | §4 双源对照表 11 行 | 逐条「一致 / 分裂」 | 成立 | 抽样全 11 行回查 spec:193/195/199/202/200-201/203/204/205/206/201/300，仅末行 300 为诊断码指针 | 已改行号（300 表述） |
| 11 | 场景 A golden 锚点 | `§10.1:281-282；README:58` | 部分成立 | RFC:279-282 golden 表正确；README:58 是落点台账行，不含 golden 信息；golden 实在 `conformance/level-2/quote-to-cash/manifest.yaml:9-12` | 已改行号 |
| 12 | 收口动作引「不再并列 Normative Text」 | 记为 `RFC-0005:9` | 不成立（归属错） | RFC-0005:9 为 Spec impact 行；原文在 `docs/rfcs/README.md:42` | 已改行号（改指 README:42） |
| 13 | 语料抽样 7 条 | SF-03:13、EN-04:14、OD-07:17、MD-02:14、MD-07:19、SN-07:17、EN-06:16 | 成立 | 逐行回查 `corpus/systems/*.md`，7/7 命中且语义相符 | 无改动 |
| 14 | tree.md 与 §10.1 抽样 | `tree.md:82` on_delete_children 含 reparent；golden 断言 | 成立 | `docs/patterns/tree.md:82`「restrict \| cascade \| reparent … 子改挂到祖父」；RFC:281-282 | 无改动 |

本节小结：成立 10 / 部分成立 3 / 不成立 1（#12 引文归属错）；verdict 保持 pass-with-gaps，理由：唯一 blocking 缺口在四份原文中逐字可验，无证据可推翻。

**证据密度专项：** 本报告行号引用 28 处，同类篇幅的 RFC-0004-review 119 处、RFC-0006-review 110 处，密度确为同批最低。但逐条复核后，1 个 blocking（GAP-0005-1）与 2 个 major（GAP-0005-2/3）均有可直接打开的文件+行锚点，**不属「通读印象」**，故 `evidence_confidence` 维持 high；本次已补齐 1 处引文归属（#5）、2 处错锚（#11/#12）与 2 处行号偏移（#9/#10）。另注：`internal/bir/types.go:153` 的 `OnDelete` 注释仍写三值（`restrict | set_null | cascade`），可作 GAP-0005-1 的第五处旁证，本轮只记录、不扩写正文。

<!-- reviewer-isolated: 本报告结论只对本 RFC 负责，跨份裁决交给汇总轮 -->
