---
audit: rfc-audit-2026-10-18
rfc: RFC-0022
title: "RFC-0022: Remaining BIR Concepts（剩余三概念：Scopes · ViaChain · 序关系）"
status_in_index: accepted
verdict: pass-with-gaps
scores: {D1: 3, D2: 4, D3: 2, D4: 2, D5: 4, D6: 3}
blocking_gaps: [GAP-0022-1, GAP-0022-2, GAP-0022-3, GAP-0022-4]
corpus_checked:
  - corpus/systems/servicenow.md
  - corpus/systems/salesforce.md
  - corpus/systems/odoo.md
  - corpus/systems/erpnext.md
  - corpus/systems/workday.md
  - corpus/systems/infor-epicor.md
  - corpus/systems/shopex-oms.md
  - corpus/systems/medusa.md
  - corpus/systems/saleor.md
spec_checked:
  - spec/02-kernel.md#2.6
  - spec/02-kernel.md#2.5.1
  - spec/04-expressions.md
  - docs/patterns/lookup.md
  - docs/patterns/tree.md
  - docs/patterns/org-scope.md
  - docs/patterns/sharing.md
  - patterns/registry/search.yaml
  - patterns/registry/reporting.yaml
  - patterns/registry/tree.yaml
  - patterns/registry/sequence.yaml
  - docs/rfcs/README.md
cross_cutting_claims:
  - with: RFC-0020 §8
    topic: 命名切片与 saved_views 的关系
    this_rfc_says: 「§11.2 line 491-497：并存；只读 RFC-0020 的人仍会看到替换字面」
    other_says: 「RFC-0020 §8 line 327-328：saved_views 机制改编译期声明」
    kind: duplicate-definition
  - with: patterns/registry/reporting.yaml
    topic: dimension_def.via 编码形状
    this_rfc_says: 「§4.4 N4 line 224：标量与单元素序列同义、schema 应改为 string | string[]」
    other_says: "「reporting.yaml line 216-217：type: string（单值）」"
    kind: duplicate-definition
  - with: spec/02-kernel.md §2.6
    topic: Constraint 是否承载序关系
    this_rfc_says: 「§5.4 N7 序关系落 kind=validation 的 CEL expression」
    other_says: 「02-kernel.md line 211-229 未列 must_be_before/after；line 229 明写 Unspecified」
    kind: boundary-overlap
  - with: spec/04-expressions.md
    topic: 跨实体引用（多跳路径）求值面
    this_rfc_says: 「§4.5 line 243-245 ViaChain 只在分析维度的 cross-entity 分组 中被消费」
    other_says: 「04-expressions.md line 75-76 明写多跳可达性算法 Unspecified；line 121-124 已注入 subtree/reachable/all_descendants」
    kind: boundary-overlap
  - with: RFC-0012 permission_predicate
    topic: 权限谓词的可达面
    this_rfc_says: 「RFC-0022 未讨论权限谓词是否可用 ViaChain」
    other_says: 「RFC-0012 line 17/66/129 permission_predicate 禁跨实体引用（:17 定义、:66 禁则、:129 MUST NOT）；SF-22（salesforce.md line 35）criteria 不能用 lookup/公式字段」
    kind: boundary-overlap
  - with: docs/patterns/org-scope.md / sharing.md
    topic: 「via」词汇一词多义
    this_rfc_says: 「§2.2 F27 只登记 scope 过载，未登记 via 过载」
    other_says: 「org-scope.md line 96 via=维度字段（单跳）；sharing.md line 64 via=分享表实体名；本 RFC §4 via=链」
    kind: terminology-drift
  - with: RFC-0005 relation strength
    topic: ViaChain 能否与 collection 边组合
    this_rfc_says: 「§4.6 B5 line 255 via MUST NOT 表达 fan-out」
    other_says: 「02-kernel.md §2.5.1 line 206 collection 侧 sum/count 门控为 master_detail」
    kind: boundary-overlap
  - with: patterns/registry/tree.yaml
    topic: 「序」的另一族语义
    this_rfc_says: 「§5 序关系 = 两兄弟字段之间的严格时序」
    other_says: 「tree.yaml line 64 sibling_order_field=兄弟稳定排序 integer 字段；search.yaml sort_slots / lookup sort_field 各自表达显示序」
    kind: terminology-drift
  - with: patterns/registry/sequence.yaml
    topic: 「序」的第三族语义
    this_rfc_says: 无相关章节
    other_says: 「sequence.yaml 整族 = Naming Series 业务编号，与序关系正交」
    kind: terminology-drift
  - with: RFC-0023 §12 U2
    topic: date/datetime 在 CEL 里的比较语义
    this_rfc_says: 「§11.3 Q2=A 扩类型环境（政策），line 527 仍未实测」
    other_says: 「README.md line 73：RFC-0023 双源待收口；§12 U2 同域同未实测」
    kind: boundary-overlap
owner_escalations:
  - 「accepted 未吸收」状态下投产方能否声称符合 RFC-0022：本仓 docs/rfcs/README.md line 72 登记 RFC-0022 为「accepted 未吸收，kernel §2.6、search/reporting registry 待阶段 B」；spec/02-kernel.md line 229 仍写「Unspecified in this version」；权威顺序 Level Profile → spec 正文 → accepted RFC（BRIEF §3 第 3 条），本 RFC 未被 Profile 纳入 ⇒ 仅按本 RFC 判定「序关系落 CEL」的实现对 spec 而言仍是 Unspecified，需要 owner 明确「接受但未吸收」是否可写入 conformance 与营销文案。
  - 「saved_views 并存 vs 替换」的真值来源：RFC-0020 §8 line 327-328 的字面与 RFC-0022 §11.2 line 491-497 的裁定相反；本 RFC 承认「只读 RFC-0020 的人仍会看到替换字面」但拒绝改 RFC-0020 正文。需要 owner 择一收敛（RFC-0020 加勘误节 / README 索引指向 §11.2 / 二者并存明示）。
  - ViaChain 的 fan-out 硬禁是否需要 escape hatch：B5 line 255 是「聚合不翻倍」的结构性护栏，但生产需求「列客户 X 下所有订单」在 reporting 侧无落点。需 owner 判定：显式声明 collection 走 master_detail 是唯一路径、还是允许 reporting 侧引入 fan-out 维度子集。
  - 「环检测靠深度上限」的性质是否作为法律级要求：F8 line 65 与 B4 line 254 说「回访实体的链必比不回访的长」⇒ 依赖深度上限被动检出环，没有独立的环检测码。若未来某个业务链合法深度 <4 且成环，会被静默放行；需 owner 决定是否引入独立诊断码。
evidence_confidence: high
verified: {by: verify-g14, at: "2026-10-18", baseline: 4fbfcf5, claims_checked: 28, corrected: 10, verdict_changed: false}
---
## 1. 一句话结论

**三节落点裁决内部自洽、证据扎实（D-bir / D-expr 判据使用一致），但表达力对外仍偏窄、`via` 词汇过载未收口、且「accepted 未吸收」使 spec 正文没有对应法律——投产方目前只能声称「符合本 RFC 文档」而非「符合 spec 的序关系/ViaChain/slices 语义」。** 建议在阶段 B 派发前把 §4 的四条 blocking gaps 落进 RFC 或相邻文档，不要留白到实现批。

## 2. 常用需求走一遍

三个该域高频场景，逐个按本 RFC 的最小声明写一遍（示意）：

**场景 A：报表「按客户所在区域的行业分布看订单量」——Order→Customer→Region→Industry 三跳维度分组**

按本 RFC §4.3 采纳 A（结构化引用）+ N4（scalar/sequence 同义）：
```yaml
reporting:
  dimensions:
    - name: region_industry
      via: [customer, region, industry]   # 三跳，many-to-one
      field: name
```
深度 3 ≤4（F8 line 65），每跳是 reference（F10 line 67）。落点顺畅，`PAT-RPT-002` 覆盖解析失败（F23 line 85）。**唯一别扭点**：`reporting.yaml` line 216-217 目前仍是 `type: string`，本 RFC N4 line 224 已提出改形状但归「reporting 实现批次」（B1 line 251），作者面与 schema 面暂时不一致。

**场景 B：列表「只显示已完成的拜访」——命名切片落 search Pattern**

按 §3.2(1) 采纳 F28 落 `search.slices`（示意）：
```yaml
patterns:
  - name: search
    params:
      fields: [status, channel]
      slices:
        - name: done_visits
          filter: [{ field: status, op: equals, values: [done] }]
```
声明 ≤5 行、无样板；谓词面 = L3 filter 面（§3.3 N1 line 147）。**别扭点**：`patterns/registry/search.yaml` 尚无 `slices` 段（F26 line 88），schema 落地归「首个切片消费批次」（A1 line 175）；同文件 line 98-163 的 `saved_views`（含 `visibility: private|shared|public`）与本节并存——本 RFC §11.2 line 491-497 裁定并存，但 RFC-0020 §8 line 327-328 的字面是「改编译期声明」。生产作者只读 RFC-0020 时会得出相反结论（**GAP-0022-3**）。

**场景 C：合同生效日期必须严格早于终止日期**

按 §5.3 采纳 B：
```yaml
constraints:
  - kind: validation
    target: valid_from
    expression: "valid_from < valid_until"
```
声明 4 行，落 CEL（F19 line 81）。**别扭点有二**：
1. 有序类型门 N8 line 310/C2 line 343 归「号位待定」——`internal/pass/expand.go:149-158` 现把 `date` 折叠到 `TypeString`（§11.3 line 522），若实现批未把 `date/datetime/decimal` 纳入 CEL 类型环境（C5 line 346），本表达会**按字典序**比较——本 RFC 已明说「不采纳字典序」（§11.3 line 501），但 spec 与代码至今只有 F20 那条 bool|int|string。作者写下这段声明，编译器目前不接住。
2. Q3 line 336/§11.4 line 529-534：target 无 CEL runtime 时「扩展前必须报诊断」——号位仍待定（§11.4 line 534）。

三个场景的**共同**问题：本 RFC 只做文档级裁决，spec 正文（`02-kernel.md §2.6` line 229 Unspecified）、`reporting.yaml` 形状（N4）、`search.yaml` `slices` 段（N1）三处均未落。投产方按 BRIEF §3 第 3 条 权威顺序「Level Profile → spec 正文 → 被 Profile 纳入的 accepted RFC」检查——本 RFC 未进 Profile，spec 又 Unspecified ⇒ **规范层没有法律**（**GAP-0022-1**）。

## 3. 个性化需求走一遍

**偏门机制 A（语料）：ERPNext EN-32「User Permissions 沿 Link 字段传递」——限定某 Territory 后，凡引用该 Territory 的单据一并被过滤**（`corpus/systems/erpnext.md` line 39）

**本 RFC 无法表达**：EN-32 是「跨关系的谓词/授权裁剪」，落点是权限谓词与 org-scope Pattern（`docs/patterns/org-scope.md` line 96/108-110）。RFC-0022 §4.5 line 243-245 明确「ViaChain 只在分析维度的 cross-entity 分组 中被消费」，把 filter/谓词面排除在外；同时 RFC-0012 line 17/66/129 把 permission_predicate 定义为「禁跨实体引用」的封闭形状类——**两处一起把跨关系过滤关在门外**。生产场景「按上游关系裁剪下游可见行集」在本 RFC 词汇表里**没有落点**（**GAP-0022-2**）。

**偏门机制 B（语料）：ServiceNow SN-06 Reference Qualifier 三级形态——lookup 候选集的动态过滤 / encoded query / 脚本**（`corpus/systems/servicenow.md` line 16）

`docs/patterns/lookup.md` line 113-119 已把 SN-06 拆为三级谱：一级 = 声明式 `{field, op, value}`、二级 = 动态过滤器、三级 = 脚本级。**本 RFC 未讨论**：一级谓词若跨关系（如 `products.category.region == current_user.region`），需要 ViaChain 语义作为「引用可达证明」；但 §4.5 line 243-245 排除 filter 消费 ⇒ lookup 候选集跨关系过滤无法声明。RFC-0010 line 32 只说「不得声称语料完备。lookup 候选集过滤（SN-06）作为未来项」——两 RFC 各自划界但不握手（**GAP-0022-4**）。

**辅助观察**：Salesforce SF-22（`corpus/systems/salesforce.md` line 35）criteria-based sharing 显式「不能用 lookup/公式字段」——这是 Salesforce 生产端的**主动收口**，与本 RFC 排除 ViaChain 出 filter 面**方向一致**，但本 RFC 未引用 SF-22 支撑其裁决，也未讨论「若允许 ViaChain 到 filter，SF 的增量重算代价如何规避」。

## 4. 缺口清单

**GAP-0022-1 · blocking · 「accepted 未吸收」= spec 正文没有法律**
- 业务场景：conformance 检查员按 BRIEF §3 第 3 条「Level Profile → spec 正文 → 被 Profile 纳入的 accepted RFC」验收投产方对「序关系严格前于/后于」的支持。
- 现状：`docs/rfcs/README.md` line 72 记「accepted 未吸收，kernel §2.6、search/reporting registry 待阶段 B」；`spec/02-kernel.md` line 229 仍写 Unspecified；`patterns/registry/search.yaml` 无 slices 段（F26 line 88）；`patterns/registry/reporting.yaml` line 216-217 `via: type: string`。
- 建议收敛（一份定义优先）：在本 RFC §8 表格上追加一行「投产方接受证据 = 本文 §11 + 台账登记待阶段 B」；或推动 README 索引把「accepted 未吸收」的语义写清（本 RFC 的裁决在阶段 B 之前**仅对文档读者有效**），避免 conformance 侧误读。
- 影响文件：`spec/02-kernel.md` §2.6、`patterns/registry/search.yaml`、`patterns/registry/reporting.yaml`、`docs/rfcs/README.md` line 72。

**GAP-0022-2 · blocking · ViaChain 只落 reporting.dimensions，跨关系过滤/谓词面全局无落点**
- 业务场景：EN-32「按 Territory 沿 Link 传递裁剪单据可见性」、SF-22「criteria-based sharing 沿关系过滤」、SN-06 二级「引用候选集按上下文过滤」。三者共同结构 = 「一个 many-to-one 链 + 一个谓词」。
- 现状：§4.5 line 243-245 明写「ViaChain 只在分析维度的 cross-entity 分组 中被消费」；RFC-0012 permission_predicate line 17/66/129 又禁跨实体；`spec/04-expressions.md` line 75-76 明写多跳可达性 Unspecified——**三条边界一起把跨关系谓词关在门外**。同时 `spec/04-expressions.md` line 121-124 已注入 `subtree/reachable/all_descendants` 三个集合函数，语义上与 ViaChain 部分重叠，但本 RFC §4 完全未引用。
- 建议收敛：显式声明 ViaChain 是否**只**用于 reporting；若用于其它消费点（filter / permission / lookup 候选集）需要在 §4.4 补 N10「可达性证明与谓词面的接口」。若确认排除，则 §4 应显式指向 `spec/04-expressions.md` 的 `reachable()` 作为「非 reporting 跨关系需求」的落点，避免同一意图两处真值。
- 影响文件：`docs/rfcs/RFC-0022-remaining-bir-concepts.md` §4.4/§4.5、`docs/rfcs/RFC-0012-permission-predicate-subset.md`、`docs/patterns/lookup.md`、`spec/04-expressions.md`。

**GAP-0022-3 · blocking · `via` 一词四义（另叠加 `scope` 过载）未收口**
- 业务场景：作者在同一份 business.ir.yaml 里同时写 `org-scope.params.via`（单字段引用）、`sharing.params.via`（分享表实体名）、`reporting.dimensions[].via`（本 RFC 的链）、`actions[].accumulate.via`（RFC-0021 的宿主 reference，寻址目标行，`internal/bir/types.go:242`）——四者同一个键名、类型不同、语义不同；export `scope.range/set`（F24/F25 line 86-87）是邻近的另一处 `scope` 同名异义，F27 已登记，不并入 `via` 计数。
- 现状：§2.2 F27 line 89 只登记了「scope」一词的过载（`org-scope` Pattern / export `scope.range` / PS `bind.set` / `ServiceScope`），**未登记「via」的同等过载**；`docs/patterns/org-scope.md` line 96 是单值 Field name，`docs/patterns/sharing.md` line 64 是 Entity name，本 RFC `via` 是 `string | string[]`。§4.4 N5 line 225 只统一了「两个 via 概念（metrics string 单跳 vs ViaChain 多跳）」，未越出 reporting 边界看其它 Pattern。
- 建议收敛（词汇表优先）：在本 RFC §4.4 补一条 N11「via 词汇表登记」，或在 `spec/00-conventions.md` §3.2 建 `via` 的同音异义条目——每个 Pattern 的 `via` 明确列出（本 RFC 的 chain / org-scope 的 field / sharing 的 entity / RFC-0021 accumulate 的 host reference），把「不同 Pattern 参数空间下的独立 `via`」写清。这不是重新裁决任何一处的语义，是把已存在的四份真值登记。
- 影响文件：`docs/rfcs/RFC-0022-remaining-bir-concepts.md` §2.2/§4.4、`spec/00-conventions.md` §3.2、`docs/patterns/org-scope.md`、`docs/patterns/sharing.md`。

**GAP-0022-4 · blocking · fan-out 硬禁 + 环检测靠深度上限 + 无 escape hatch**
- 业务场景（fan-out）：报表「客户 X 下所有订单的数量分布」、销售管理「按行业分组看订单数量」——前者需要 `via` 反向（parent→children）；后者本 RFC 支持（正向 many-to-one）。§4.6 B5 line 255 把 fan-out 判为「聚合不翻倍」的结构性护栏，但没给出「反向关系要显示行集怎么办」的落点。
- 业务场景（环）：F8 line 65 与 B4 line 254 说「环可在不做图遍历的情况下被检出（回访实体的链必比不回访的长）」——**依赖深度上限 4 被动检出**。若某业务的合法链短于 4 且成环（如 `A→B→C→A`），本检查**放行**。spec 侧也没有把 via 深度上限写成条款（`spec/04-expressions.md` line 75-76 仅称多跳可达性算法 Unspecified）。
- 建议收敛：①Fan-out 明确指向 `master_detail` + 受限聚合（`spec/02-kernel.md` line 206），本 RFC §4 加一句「反向关系请用 collection + master_detail 边，落 `spec/04-expressions.md` 的聚合门控」；②环检测的「深度即环」性质在 §4 明写为「依赖深度上限的被动性质，不承诺独立诊断」，或增加独立环检测诊断。当前文档读者会以为「环已经被拒」，实际只拒「长环」。
- 影响文件：`docs/rfcs/RFC-0022-remaining-bir-concepts.md` §4.4/§4.6、`spec/02-kernel.md` §2.5.1、`spec/04-expressions.md`。

**辅助 major/minor（不阻断，登记到 §5 关系与台账即可）**：
- **MAJOR**：序关系作者面与 search 显示序 / tree 兄弟序 / sequence Naming Series 三种「序」词汇同域漂移（`patterns/registry/tree.yaml` line 64 `sibling_order_field`、`docs/patterns/lookup.md` line 100 `sort_field`、`patterns/registry/sequence.yaml` 整族、`patterns/registry/search.yaml` line 81-86 cursor 稳定排序键、line 190+ sort_slots）。本 RFC §5 应加一行「本节『序』专指字段级严格前后关系，显示序/兄弟序/Naming Series 各归各 Pattern」。
- **MAJOR**：`code-mapping.md` §4.10 SCP-001..008「暂不迁移」（F34 line 101/§3.5 A3 line 177）与 §4.4 CST-013..015 → PAT-VAL-017..019 改判（N9 line 311/C3 line 344）都在「实现批次同步」；本 RFC 未指明映射表在阶段 B 之前是否视为**已生效**——文档读者目前读到 code-mapping.md 会与本 RFC §5 结论相互矛盾。
- **MINOR**：`spec/04-expressions.md` line 101 明写 Constraint.validation/invariant Unspecified，与本 RFC §5.3 采纳 CEL 冲突——归 GAP-0022-1 阶段 B 一并吸收即可。

## 5. 与相邻 RFC 的关系

只登记交叠，不裁决（详见 front matter）：

- **RFC-0020 §8 line 327-328**：字面「saved_views 机制改编译期声明」与本 RFC §11.2「并存」两处真值（duplicate-definition）。本 RFC 已把裁决记在 §11.2 line 491-497 并承认「只读 RFC-0020 的人仍会看到替换字面」——不裁决由 owner 择一收敛。
- **patterns/registry/reporting.yaml line 216-217**：`type: string` 与本 RFC §4.4 N4「应改为 string | string[]」形状不一致（duplicate-definition）。归 reporting 实现批次（B1 line 251）。
- **spec/02-kernel.md §2.6 line 229**：Constraint 未列 `must_be_before/after` / Unspecified——本 RFC §5.3 采纳 CEL 但 spec 未吸收（boundary-overlap）。归阶段 B（GAP-0022-1）。
- **spec/04-expressions.md line 75-76/92/121-124**：多跳可达性 Unspecified；已注入 `subtree/reachable/all_descendants`——与 ViaChain 语义部分重叠但本 RFC §4 未引用（boundary-overlap）。
- **RFC-0012 permission_predicate line 17/66/129**：禁跨实体引用——与本 RFC §4.5 ViaChain 排除 filter 面**方向一致**，但两处各自划界不握手（boundary-overlap，GAP-0022-2）。
- **docs/patterns/org-scope.md line 96 / sharing.md line 64**：`via` 词汇一词多义（terminology-drift，GAP-0022-3）。
- **RFC-0005 line 221 / spec/02-kernel §2.5.1 line 206**：collection 侧受限聚合门控 `master_detail`——与本 RFC §4.6 B5 fan-out 硬禁是同一份语义的两种表达（boundary-overlap，GAP-0022-4）。
- **patterns/registry/tree.yaml line 64 / search.yaml line 81-86/190+ / lookup.md line 100 / sequence.yaml**：显示序 / 兄弟序 / 稳定排序键 / Naming Series——与本 RFC §5「字段级严格前后」同字不同义（terminology-drift）。
- **RFC-0023 §12 U2 / README.md line 73**：date/datetime 的 CEL 比较语义同域同未实测；本 RFC §11.3 line 527 已承认（boundary-overlap）。
- **README.md line 75-78**：0023 编号争用的消歧条款——本审计不混淆；被审对象是 `docs/rfcs/RFC-0022`，不涉及归档的 `spec/03-rfc/0023-pipeline-arch-review.md`。
- **code-mapping.md §4.4 line 177-196（CST-013/014/015 在 :193-195） / §4.10 line 305-316**：CST→PAT-VAL 预设闭集 consequent、SCP 暂不迁移——与本 RFC §3.5 A3 / §5.4 N9 的改判请求尚未同步（boundary-overlap）。

## 6. 第三方复核记录（2026-10-18 核实轮）

复核人：verify-g14 · 基线提交 4fbfcf5 · 复核条目 28（front matter 14 / 缺口 7 / 抽样 7）

| # | 条目 | 原报告结论 | 复核判定 | 证据 | 处置 |
|---|---|---|---|---|---|
| 1 | ccc#1 saved_views 并存 vs 替换 | RFC-0020:327-328 与本 RFC §11.2 相反 | 成立 | `docs/rfcs/RFC-0020-action-contract.md:327-328`「命名切片的唯一声明落点 = search pattern 的编译期命名切片（`saved_views` 机制改编译期声明）」；`RFC-0022…md:490-497` 裁并存 | 无改动 |
| 2 | ccc#2 `dimension_def.via` 形状 | reporting.yaml:216-217 仍 `type: string` | 成立 | `patterns/registry/reporting.yaml:216-217` 逐字 `via:` / `type: string`；N4 见 RFC:224 | 无改动 |
| 3 | ccc#3 Constraint 不承序关系 | kernel:211-229 未列；:229 Unspecified | 成立 | `spec/02-kernel.md:214-222` 只有 kind/target/expression；`:229`「Unspecified in this version」；`grep -rn must_be_ spec/` 零命中 | 无改动 |
| 4 | ccc#4 多跳求值面 | 04:75-76 Unspecified；121-124 已注入函数 | 成立 | `spec/04-expressions.md:75-76`「多跳可达性算法 Unspecified」；`:121-123` subtree/reachable/all_descendants | 无改动 |
| 5 | ccc#5 RFC-0012 禁跨实体 | 「RFC-0012 line 17/61/137」 | 部分成立 | `RFC-0012-permission-predicate-subset.md:17` 有「禁跨实体引用」；`:61` 是文法项 `field in user_attr_set`、`:137` 是适用面 MUST ⊆，均非禁则；禁则在 `:66`「禁…跨实体路径」与 `:129`「跨实体路径（field_ref 不得越出宿主实体）」 | 已改行号（→17/66/129，4 处） |
| 6 | ccc#6 `via` 多义与 F27 | 「§2.7 F27」 | 部分成立 | RFC-0022 只有 §2.1–§2.3，无 §2.7；F27 在 `:89`（§2.2 表末行），内容「scope 被 org-scope / export scope.range / PS bind.set / ServiceScope 占用」逐字符 | 已改行号（§2.7→§2.2，3 处） |
| 7 | ccc#7 fan-out 与 collection 门控 | kernel §2.5.1:206 门控 | 成立 | `spec/02-kernel.md:206`「Expression 受限聚合、L3-C controlled_by_parent 仅当边 strength = master_detail」 | 无改动 |
| 8 | ccc#8 四族「序」 | tree.yaml:84 `sibling_order_field` | 部分成立 | `patterns/registry/tree.yaml:64` 才是 `sibling_order_field`（:69-71 描述 integer 稳定兄弟序）；`:84` 是 `omitted_field_policy: default_name_parent`；search.yaml:190 sort_slots、lookup.md:100 sort_field 均实 | 已改行号（84→64，3 处） |
| 9 | ccc#9 sequence 第三族「序」 | 本 RFC 无相关章节 | 成立 | RFC-0022 全文无 sequence/Naming Series 章节；`sequence.yaml` 整族为业务编号 | 无改动 |
| 10 | ccc#10 与 RFC-0023 U2 同域 | RFC:527 未实测；README:73 双源 | 成立 | `docs/rfcs/README.md:73`「双源，待收口」；`RFC-0023…md:573` U2「未做端到端验证」；RFC-0022:527「仍未实测」 | 无改动 |
| 11 | esc1 能否声称符合 RFC | README:72 + kernel:229 + BRIEF 权威顺序 | 部分成立 | README:72/kernel:229 原文属实；但 BRIEF 无「§3.3」小节，权威顺序在 `BRIEF.md:37`（§3 第 3 条） | 已改行号（BRIEF §3.3→§3 第 3 条，3 处；结论未动） |
| 12 | esc2 saved_views 真值来源 | 两处字面相反，需 owner 择一 | 成立 | 同 #1 两处原文并存；RFC:497 自认「只读 RFC-0020 的人仍会看到替换字面」 | 无改动 |
| 13 | esc3 fan-out escape hatch | B5:255 结构性护栏 | 成立 | `RFC-0022…md:255`「via MUST NOT 表达 fan-out」 | 无改动 |
| 14 | esc4 深度即环 | F8:65 + B4:254 | 成立 | `:65` MaxViaChainDepth=4 注释；`:254` 负例依赖超深被拒 | 无改动 |
| 15 | GAP-0022-1 · blocking | accepted 未吸收 ⇒ spec 无法律 | 成立 | README:72 台账；`spec/02-kernel.md:229`；`grep -n slices patterns/registry/search.yaml` 零命中；reporting.yaml:217 | 无改动 |
| 16 | GAP-0022-2 · blocking | 跨关系谓词无落点 | 成立 | RFC:243-245 限 reporting；`spec/04-expressions.md:75-76` 多跳 Unspecified；RFC-0012:66/129 禁则（引文已改） | 已改行号 |
| 17 | GAP-0022-3 · blocking | 「`via` 一词四义」，第 4 项举 export `scope.range/set` | 部分成立 | 枚举错但计数成立：真实第四义是 `actions[].accumulate.via`（`RFC-0021…md:98`「宿主上的 `reference` 字段…从宿主行寻址目标行」；`internal/bir/types.go:242`）；export `scope.*`（`internal/capir/types.go:707-721`）是 `scope` 而非 `via`，F27 已登记 | 已改论断（第 4 项换成 accumulate.via，保留四义） |
| 18 | GAP-0022-4 · blocking | 环检测靠深度上限，短环放行 | 成立 | RFC:65/254 逐字；`A→B→C→A` 3 跳 ≤4 故校验通过；原文引 04:92「嵌套深度上限」是 Expression 嵌套，与 via 无关 | 已改行号（04:92→75-76 并改述） |
| 19 | MAJOR 三种「序」漂移 | tree:84 / search:79-86 | 部分成立 | tree 应为 :64；cursor 稳定排序键在 `search.yaml:81-86`（:79-80 是 saved_views 互斥说明），sort_slots:190、lookup:100 实 | 已改行号 |
| 20 | MAJOR code-mapping 同步 | §4.10 SCP 暂不迁移、§4.4 CST→PAT-VAL | 成立 | `code-mapping.md:305-316` SCP-001..008 全「暂不迁移」；`:193-195` CST-013/014/015→PAT-VAL-017/018/019 | 无改动 |
| 21 | MINOR 04:101 冲突 | Constraint.validation/invariant Unspecified | 成立 | `spec/04-expressions.md:101` 逐字 Unspecified | 无改动 |
| 22 | 场景 A 三跳维度 | F8:65 / F10:67 / PAT-RPT-002 | 成立 | RFC:65、:67；`reporting.yaml:323-329` PAT-RPT-002 含「via depth exceeds 4」 | 无改动 |
| 23 | 场景 B slices | search 无 slices、F26:88、A1:175 | 成立 | `search.yaml:98-163` 仅 saved_views（`grep slices` 零命中）；RFC:88、:175 | 无改动 |
| 24 | 场景 C 合同日期 | N8:310/C2:343/expand.go:149-158 | 成立 | `internal/pass/expand.go:149-158` 默认 `TypeString`；RFC:310、:343 | 无改动 |
| 25 | 偏门 A EN-32 | erpnext:39；org-scope:96/108-110 | 成立 | `corpus/systems/erpnext.md:39`「沿 Link 字段传递」；`org-scope.md:96`、`:108-110` | 无改动 |
| 26 | 偏门 B SN-06 三级谱 | servicenow:16；lookup:113-119；RFC-0010:32 | 成立 | 三处原文逐条相符（`lookup.md:113-119` 一/二/三级） | 无改动 |
| 27 | §5 邻接表 10 条 | code-mapping:160-162/272-283；RFC-0005:206/221 | 部分成立 | `code-mapping.md:160-162` 实为 §4.3 REL 表、`:272-283` 实为 §4.4 MET 表；CST 在 :193-195、SCP 在 :305-316。`RFC-0005…md:221` 才是聚合门控，`:206` 是 PAT-CONFLICT-001 | 已改行号（2 处） |
| 28 | front matter YAML 可解析 | —（原文件解析失败） | 不成立 | `ruby -ryaml` 报 `mapping values are not allowed`：`title` 含裸 `: `；ccc#2 `other_says` 含未引号 `type: string` | 已修（两处加引号，复验返回 `"RFC-0022"`） |

本节小结：成立 20 / 部分成立 7 / 不成立 1；verdict 保持 pass-with-gaps，理由：四条 blocking 的实体锚点（README:72、reporting.yaml:216-217、RFC:243-245、B5:255）逐条可打开验证，本轮纠正的是引文归属、计数与 section 标号，不触及缺口成立性。GAP-0022-1 的严重度属「规范未吸收」而非「无法表达」，按 BRIEF §6 可辩，但 spec:229 Unspecified 与 RFC 裁决并存构成求值口径的二义，故不降级，留汇总轮统一口径。

<!-- reviewer-isolated: 本报告结论只对本 RFC 负责，跨份裁决交给汇总轮 -->
