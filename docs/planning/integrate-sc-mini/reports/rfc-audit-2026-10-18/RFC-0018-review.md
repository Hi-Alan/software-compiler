---
audit: rfc-audit-2026-10-18
rfc: RFC-0018
title: "RFC-0018: Reporting Pattern 承载 Metrics、Ranges、Dimensions、Breakdowns（报表度量 · 窗口 · 分组）"
status_in_index: accepted（docs/rfcs/README.md:32；台账标「非 spec 正文」，落点 registry+实现，README:68）
verdict: pass-with-gaps
scores: {D1: 2, D2: 3, D3: 2, D4: 2, D5: 4, D6: 4}
blocking_gaps: [GAP-0018-1, GAP-0018-2, GAP-0018-3, GAP-0018-4]
corpus_checked: [corpus/systems/salesforce.md, corpus/systems/workday.md, corpus/systems/servicenow.md, corpus/systems/odoo.md, corpus/systems/erpnext.md, corpus/systems/pipedrive.md, corpus/systems/infor-epicor.md]
spec_checked: [spec/04-expressions.md, spec/07-conformance.md, spec/03-patterns.md, spec/level-2-profile.md, schemas/business.ir.schema.yaml, schemas/presentation.spec.schema.yaml]
cross_cutting_claims:
  - with: spec/04-expressions.md
    topic: EXPR-PROJ-001 的 severity 与语义（唯一号位、两种法律）
    this_rfc_says: "「声明 expression metric 而当前无 SQL 投影能力 → 编译期显式 error，禁止静默、禁止 fallback」（RFC-0018:279；registry:462-467 同为 error）"
    other_says: "`EXPR-PROJ-001` | info | 投影降级：规则无法全层投影（spec/04-expressions.md:156）；00-decisions.md:26 亦按「投影降级诊断」措辞；code-mapping.md:303 登记了「spec 04 的 info 档被 RFC 覆盖」但 spec 正文未改"
    kind: duplicate-definition
  - with: patterns/registry/reporting.yaml
    topic: metric/range/dimension/breakdown 形状与 PAT-RPT 语义的第二份全文
    this_rfc_says: "「Label 随行保留……L4 透传给 Cell.Label」（RFC-0018:62）；filter 为 {field, op, values} 条目（:79-81）；L1 被裁「阻断该视图的投影」（:314）"
    other_says: "registry 四个子 schema 均无 `label` 属性（reporting.yaml:110-249）；filter 仅散文无条目 schema（:149-155）；PAT-RPT-028 写「aborts the metric」（:280-284,455-460）；且 diagnostics 前言称本族码全部由 Expand 提出（:311-317），与 RFC §10 把 L1 检查归 DP 投影层不符"
    kind: duplicate-definition
  - with: RFC-0003 | patterns/registry/ledger.yaml
    topic: 「bucket」同词二义 + reporting↔ledger 交互缺失
    this_rfc_says: "bucket = 时间分桶闭集 day|week|month|quarter|year（RFC-0018:196,207；registry:224-230）"
    other_says: "ledger `buckets` = 余额桶（on_hand/reserved/…，ledger.yaml:24-31；「ledger supplies bucket deltas」:365）；ledger.yaml 的 composition/proposed_interactions 清单（:319-391）零 reporting，registry reporting.yaml related_patterns（:481-487）亦不含 ledger——余额/流水作为度量（如「本月入库净额」）的口径无处声明"
    kind: terminology-drift
  - with: RFC-0017 | schemas/business.ir.schema.yaml
    topic: 「unit」「dimension」词汇与量纲耦合
    this_rfc_says: "metric.unit 为「可选不透明标签，无换算语义」，与 RFC-0017 单位表无耦合，「不一致不校验（YAGNI，登记为后续议题）」（RFC-0018:78,87）"
    other_says: "RFC-0017 把 quantity.unit 从标签升级为「units 表中某 dimension 的成员键」（RFC-0017:194-195）；schema 中 units 表「Each key is a dimension name」（business.ir.schema.yaml:56-59）——dimension 一词同时是量纲组与分组轴，unit 同时是显示标签与量纲引用"
    kind: terminology-drift
  - with: patterns/registry/search.yaml | RFC-0020
    topic: 谓词/操作子词汇三套并存
    this_rfc_says: "metric.filter 用长名九 op，ref_is_sentinel 有意排除（RFC-0018:85）；「filters 与 metric.filter 同名异义，TIR 与文档中不得混写」（:315）"
    other_says: "请求侧 filter_def 用短名 [eq,neq,gt,lt,gte,lte,in]（registry:261），search 缺省含 contains 家族（search.yaml:61-69），而 RFC-0020 的闭集谓词全表含 ref_is_sentinel（schemas/business.ir.schema.yaml:397；RFC-0020:55）；PAT-RPT-011 一号覆盖两套词汇（registry:369-374；codes.go:155）。RFC-0013 的统一词表（:293-297）不覆盖谓词词汇族——无直接冲突，属未收口"
    kind: terminology-drift
  - with: spec/07-conformance.md
    topic: reporting（分析族）的 Conformance Level 归属
    this_rfc_says: "「Conformance | Level 2；新增 PAT-RPT 族负例（T0）与守恒/补零/窗口偏移 T2 场景」（RFC-0018:10）；registry:18 `normative_status: level-2-proposed`"
    other_says: "「Level 3：+数据/分析族……**Unspecified in this version**」（spec/07-conformance.md:41,50）；spec/03-patterns §3.3 的 Pattern inventory 无 reporting 行"
    kind: ordering-conflict
  - with: RFC-0019
    topic: 表达力出口的可用性
    this_rfc_says: "HAVING/个性化「属分析轨（S7a）或 Declared Service，需要时按 D-expr 路由」（RFC-0018:263）；CEL 出口 pending（:279-281）"
    other_says: "Declared Service `usable_in` 单元素闭集 {action_effect}，闭集外编译错误（00-decision-rfc0018-0019-review-2026-10-05.md:44）——S7a 交付前 Service **不能作为报表度量/视图的供数源**；export 的 scope.range 反向依赖本 RFC 的 ranges（同文件:46）"
    kind: boundary-overlap
  - with: RFC-0006 | patterns/registry/multi-company.yaml
    topic: 跨公司/跨分区合并报表的归属
    this_rfc_says: "RFC 与 registry 全文无 company/partition/cross_partition 字样；授权面只处理字段可见性（L1/PAT-RPT-028，RFC:314）"
    other_says: "「Consolidated reporting belongs to the report family (Odoo consolidation / SAP EC-CS) — demarcation registered here」（multi-company.yaml:219-220），cross_partition ∈ none|read_all|declared_pairs（:250）"
    kind: boundary-overlap
  - with: spec/04-expressions.md
    topic: 沿 collection 的聚合（表达式轨）与 reporting via 单向（父向）划界
    this_rfc_says: "「collection 方向 fan out……不可表达」（RFC-0018:203）；metric.expression 未定求值 scope（registry:159 称 over host fields，RFC:277 只给形态）"
    other_says: "「聚合（sum/count over collection）必须进 Expression 词汇，否则主从模式残废」（odoo.md:20 OD-09a）；spec/04:51,57,124 已定 master_detail 门控的 `c.map(...).sum()` 词汇，并声明 CEL↔OCL 聚合对应"
    kind: boundary-overlap
owner_escalations:
  - "边界归属：reporting Pattern 承担『报表』全域语义，还是『运营统计面 + 分析轨（S7a）承担其余』——RFC-0018 未着一字边界条款，导致交叉表/财年/层级汇总三项生产 BI 刚需（GAP-1/2/3）无处路由。不推翻八项裁决，只请 owner 定边界与批次。"
  - "EXPR-PROJ-001 severity 唯一落点：权威顺序是 spec 正文为现行法律（docs/rfcs/README.md:42），而 code-mapping.md:303 用「被 RFC 覆盖」登记了三方不一致——需 owner 排期修 spec/04 或勘误 RFC，不能长期两档并存。"
  - "RFC↔registry 收口方向与两处口径拍板：label 随行保留（RFC:62）与 registry 无该字段（GAP-4）二者必删其一；PAT-RPT-028 阻断对象（视图 vs metric）需唯一说法。台账『非 spec 正文』意味着 registry 为主落点，但 RFC §4-§7 仍全文并陈，收口动作谁做、何时做需 owner 决定。"
evidence_confidence: high
verified: {by: verify-g11, at: "2026-10-18", baseline: 4fbfcf5, claims_checked: 26, corrected: 11, verdict_changed: false}
---
# RFC-0018 生产表达力审计

## 1. 一句话结论

统计卡与单维分布这一层（sc-mini 实证迁移面）表达自洽、验收扎实，可投产；但按「Reporting Pattern = 报表表达力」的题面验收，多轴交叉表、财月/自定义期间、层级汇总三类 BI 刚需在当前闭集与全部出口（CEL pending、Service usable_in 闭集、S7a 无规范）下均无落点，且 RFC 与 registry 两处全文并写已经漂移——卡点不在实现质量，在**边界沉默 + 双源未收口**。

## 2. 常用需求走一遍

**场景 A｜运营看板：本月/上周拜访数 + VIP 口径（高频，顺畅）**
按 RFC §4.1/§5.1（示意）：

```yaml
reporting:
  ranges: [{name: this_month, period: month}]
  metrics:
    - {name: visit_count, label: 拜访次数, agg: count, date_field: visited_on}
    - {name: vip_visits, label: VIP 拜访, agg: count, date_field: visited_on,
       filter: [{field: level, op: equals, values: [vip]}]}
```

6 行内完成，range 跨宿主同名有 PAT-RPT-027 兜一致（RFC:160-164），口径与请求过滤严格区分（RFC:315）。**顺畅**；唯一别扭：registry 的 metric_def 没有 `label` 属性（reporting.yaml:110-163），上例第三行 `label` 在 registry schema 里未登记，而实现照收并透传（internal/pattern/reporting.go:43 → internal/capir/types.go:338），schema 与实现不同步（GAP-0018-4a）。

**场景 B｜单维分布表：拜访按状态分布、补零、占比（高频，基本顺畅）**

```yaml
reporting:
  dimensions: [{name: visit_state, field: state, label: 拜访状态}]
  breakdowns: [{name: visits_by_state, label: 状态分布, metric: visit_count, group_by: visit_state}]
```

闭集维度补零 + 守恒恒等式有 T2 场景锁定（RFC:236-251），show_share 有非加性门（RFC:232）。**顺畅**（同样受 label 漂移拖累）。

**场景 C｜交叉表：本月「各区域 × 各月金额」（高频，写不出）**
breakdown 结构是 `{metric, group_by}` 单轴（RFC:225；registry:233-249），group_by 是单值引用。要「区域×月份」需 N×M 张单轴表拼接，且仍得不到一张交叉透视——Odoo 的 pivot/graph 是视图类型清单级刚需（corpus/systems/odoo.md:57 OD-40），Salesforce Matrix 报表同理（行业通用）。S7a 分析轨的 `dimensions` 已是数组（examples/crm/analysis.yaml:25-28），但无 RFC、无 Profile 纳入，stat-bar/breakdown-table 在 PS 层「name NOTHING、测度只认 reporting Pattern」（schemas/presentation.spec.schema.yaml:608-610）——交叉需求**当前无处声明**（GAP-0018-1）。

## 3. 个性化需求走一遍（语料实证的偏门机制）

**D｜组织层级汇总：「本部门含下属全体」的金额（Workday 骨架级需求）**
语料：WD-06「Supervisory Organization 树是安全路由、审批路由、**报表汇总**的公共骨架」（corpus/systems/workday.md:16）。走查：dimension 三模式（自有字段/bucket/via，RFC:191-198）里，via 只沿 parent-ward 外键多跳（≤4 跳、每跳 many-to-one，RFC:201-203），「沿树向下闭包分组」无词汇；tree Pattern 有 SelfTree 边与 closure 先例（org-scope 已用 closure-table subtree join，docs/patterns/README.md:70），但 reporting registry 的 related_patterns（:481-487）不含 tree/org-scope，RFC 全文无一字交互。扩展点核查：CEL 出口是行级字段表达式（registry:156-163）帮不上分组；Declared Service `usable_in={action_effect}` 闭集（裁决记录:44）不能供报表。**无法表达，且没有指定正道**——SF-14 的教训在此重演：「表达力边界划下后，真实需求会溢出并催生工装」（corpus/systems/salesforce.md:26）（GAP-0018-3）。

**E｜4-4-5 财月 / 自定义会计期间（零售/财务 BI 通用）**
语料锚：workday 样本自我定位「HCM/**财务**套件」（workday.md:3），财务汇报以 fiscal period 为基准属行业通用实践（Retail 4-4-5；Salesforce/NetSuite 均提供自定义财年）。走查：period 闭集 `day|week|month|year|all`（RFC:150）、offset 按整期平移公历边界（RFC:152）、bucket 闭集五值（RFC:196）、周界季界只是 target `storage.buckets` 的**方言拼写**位（RFC:208）——日历定义无处安放：target 词汇按「换个 target 会不会变」判据只管 SQL 拼写，而财月是「换不随 target 变」的业务轴，应落上游声明层（BIR 应用级词汇，precedent：RFC-0017 `units:` 顶层段，RFC-0017:168-195）。当前**无法表达**（GAP-0018-2）。

## 4. 缺口清单

| ID | 严重度 | 业务场景 | 现状为何不行（证据） | 收敛方向（改数据/模板/词汇表优先） | 影响文件 |
|----|--------|----------|----------------------|-----------------------------------|----------|
| GAP-0018-1 | blocking | 区域×月份交叉表 / pivot（C 场景） | breakdown 单轴 `{metric, group_by}`（RFC:225；registry:233-249）；PS 层禁止另立测度参数（presentation.spec.schema.yaml:608-610）；分析轨有 dimensions 数组但无规范落点（examples/crm/analysis.yaml:3,25-28） | registry 模板：`group_by` 收列表 + 补零/守恒按首轴定义；或把 S7a 轨正名并给出「视图引用分析工件」的契约 | patterns/registry/reporting.yaml、RFC-0018、S7a |
| GAP-0018-2 | blocking | 4-4-5 财月、自定义会计期间、自然周起点 | period/bucket 双闭集锁死公历粒度（RFC:150,152,196）；storage.buckets 只管方言拼写不能承载日历（RFC:208 判据自反） | 应用级日历词汇表（units 段先例 RFC-0017:168），ranges/bucket 以名字引用 | reporting.yaml range_def/dimension_def、新顶层段、RFC-0023 锚点 |
| GAP-0018-3 | blocking | 组织/分类树「含下属」汇总 + breakdown 下钻明细 | via 仅 parent-ward 多跳（≤4）、无层级维模式（RFC:197-203）；reporting↔tree 交互缺失（registry:481-487）；下钻在 spec/schemas/patterns 零词汇（schema:605-610 的 params 不承载 region 语义） | registry 词条：dimension 增加树引用模式（closure join 由 org-scope 先例背书）；下钻链接归 PS-BIR 契约单开 | reporting.yaml dimension_def、tree.yaml、presentation.spec.schema.yaml |
| GAP-0018-4 | blocking | 同一 MUST 在 RFC §4-§7 与 registry 各写一套（一份定义被破） | 已实测四处漂移：label（RFC:62,75 vs registry:110-249 全无该属性，而实现 internal/pattern/reporting.go:43 照收）；metric.filter 条目 schema 仅存 RFC（:79-81 vs registry:149-155 散文）；agg/field×expression 互斥的码位只落在 PAT-RPT-003（registry:331-337；code-mapping:280）而 RFC §8.1 未指派；PAT-RPT-028 对象「视图」vs「metric」且 Expand-raised 前言与 DP 归属矛盾（RFC:314 vs registry:280,311-317,455-460）。另 docs/patterns/reporting.md 缺失（三层纪律的人类契约层空缺，docs/patterns/README.md:6-11） | 按台账「非 spec 正文」定 registry 为唯一规范形状，RFC §4-§7 改指针+裁决依据；四处漂移逐项对账 | RFC-0018、patterns/registry/reporting.yaml、docs/patterns/（补 reporting.md 或明示豁免） |
| GAP-0018-5 | major | 同比/环比增长率、排名、累计、移动平均等表计算 | metric/单元格之间无算术词汇；CEL 出口 scope 未定文（行级标量？可否 `.map().sum()`？与 spec/04:51,57 的 master_detail 门控聚合如何接通——registry:159 只说 over host fields，RFC:277 未定求值 scope）且 pending 期声明即 error（RFC:279）；show_share 仅闭集维+加性度量（RFC:232）；Service 出口 usable_in 闭集外编译错误（裁决记录:44） | 先定 expression metric 的求值 scope（spec 文本一句话），表计算批次归属交给汇总轮排 S7a | RFC-0018 §8.1、spec/04、reporting.yaml metric_def.expression |
| GAP-0018-6 | major | 多公司合并口径 / 跨分区去重汇总（EP-13：All Companies 定义可见 vs Cross-Company 数据跨界，infor-epicor.md:46） | multi-company 明文把 consolidated reporting 推给「report family」（multi-company.yaml:219-220），而 RFC/registry 全文零 partition 概念——报表端点聚合的行域边界（用户可见分区？）语义有二义；i2 只解字段可见性（registry:277-284） | registry interactions 补 reporting×multi-company 条款（ledger×multi-company 先例 ledger.yaml:348-352），随 RFC-0006 accepted 定稿 | reporting.yaml cross_references、multi-company.yaml、RFC-0006 |
| GAP-0018-7 | major | 「金额合计 = Σ数量×单价」——删 DSL 后的头号牌 | 旧 DSL 招牌例即此式（RFC:40）；agg 形态限单字段（RFC:95-104）；绕行=行上 computed 再 sum，但 computed 对 money/decimal/quantity/address 四类一律禁止（RFC-0015:69,133,181「CEL 类型系统暂不支持 money 乘积」），只能退化为裸 float、丢币种/量纲卫星——unit 语义出现第二定义风险；CEL 出口同被该类型缺口卡住，RFC §8.1 未登记此依赖链 | RFC-0015 类型扩展与 S7a 声明互相依赖；短期至少允许 decimal 型 computed（数据/词汇表层动作） | RFC-0015、RFC-0018 §8.1、reporting.yaml metric_def |
| GAP-0018-8 | minor | 谓词操作子词汇三套并存 + Conformance 归属四口径 | 长名九 op（RFC:85）/ 短名七 op（registry:261）/ RFC-0020 全表含 ref_is_sentinel（business.ir.schema.yaml:397）/ search 含 contains 家族（search.yaml:66），PAT-RPT-011 一号两词汇（registry:369-374；codes.go:155）；RFC:10 称 L2、spec/07:41,50 把分析族放 L3、registry:18 level-2-proposed、README:68 非 spec 正文 | 并入 RFC-0013 型统一词表轮（其 :296「禁私造参数语法」的纪律延伸）；L 归属由汇总轮定一句 | reporting.yaml、search.yaml、spec/07、level-2-profile |

失败可见性面（正面认定）：median 禁 COALESCE/禁 fallback（RFC:106,118）、CEL pending 显式 error（RFC:279）、跨宿主 range 编译期阻断（RFC:160）、ref_is_sentinel 排除的「第二定义」论证（RFC:85）——本 RFC 对**已声明**的失效路径诊断纪律是全库最好的之一；扣分项仅 PAT-RPT-006 reserved 在 registry diagnostics 块无注缺席（registry:311-467 vs code-mapping:279）。

## 5. 与相邻 RFC 的关系

只陈述 front matter 登记的交叠，不裁决：与 **spec/04** 存在 EXPR-PROJ-001 severity 三方口径与「collection 聚合归 Expression、via 归 reporting」的划界未对接；与 **registry reporting.yaml** 同 MUST 双写且实测四处漂移（GAP-4）；与 **RFC-0003/ledger** 共享 `bucket` 词而互不相识（双向 interactions 均缺）；与 **RFC-0017** 共享 `unit`/`dimension` 词而语义相左（**RFC-0013** 的统一词表经全文核对不含谓词/度量词汇族——无直接冲突，属未收口）；与 **RFC-0019** 互为出口/依赖（usable_in 闭集暂封死 Service 供报表、export 依赖 ranges）；与 **RFC-0006/multi-company** 是「一边已划界、一边未接球」的合并报表归属；与 **RFC-0020** 共享闭集谓词全表但 reporting 有意缩表；与 **RFC-0010/PS schema** 的「measure 只在 reporting 声明」纪律一致（正向），下钻链接则落在双方都未定义的缝里；与 **spec/07** 是分析族 Level 归属差一格的口径问题。八项裁决与 owner 终裁（裁决记录:12-37、DECISION-JOURNAL D-00）本报告均未重开。

## 6. 第三方复核记录（2026-10-18 核实轮）

复核人：verify-g11 · 基线提交 4fbfcf5 · 复核条目 26（front matter 12 / 缺口 8 / 抽样 6；短式引用 RFC:NNN 30 处）

| # | 条目 | 原报告结论 | 复核判定 | 证据 | 处置 |
|---|---|---|---|---|---|
| 1 | FM#1 EXPR-PROJ-001 severity | info 档被 RFC 覆盖，三方不一致 | 成立 | spec/04-expressions.md:156 info；codes.go:86 error；code-mapping.md:303 登记「被 RFC 覆盖」 | 无改动 |
| 2 | FM#2 RFC 与 registry 同 MUST 双写 | 四处漂移，含 label 无处落脚 | 部分成立 | registry:110-249 确无 label；但实现照收并透传：internal/pattern/reporting.go:43、internal/capir/types.go:338 | 已改论断 |
| 3 | FM#3 bucket 同词二义 | ledger 与 reporting 互不相识 | 成立 | ledger.yaml:24-31 余额桶；全文 0 命中 reporting（:319-391，含 proposed_interactions） | 已改行号 |
| 4 | FM#4 unit/dimension 词汇 | 与 RFC-0017 语义相左 | 成立 | RFC-0017:195「units 中某个 member 的 unit 键」；business.ir.schema.yaml:56-59「Each key is a dimension name」 | 无改动 |
| 5 | FM#5 谓词三套 | 长名 9 / 短名 7 / 全表含 ref_is_sentinel | 成立 | registry:261；business.ir.schema.yaml:397；search.yaml:66 才是 contains 缺省 | 已改行号 |
| 6 | FM#6 Conformance 归属 | L2 声明 vs L3 Unspecified，inventory 无行 | 成立 | spec/07:41,50；spec/03-patterns.md:200-225 无 reporting；level-2-profile 零命中 | 无改动 |
| 7 | FM#7 RFC-0019 出口 | usable_in 闭集封死 Service 供数 | 成立 | 00-decision-rfc0018-0019-review-2026-10-05.md:44,46 | 无改动 |
| 8 | FM#8 合并报表归属 | multi-company 推给 report family | 部分成立 | 引文实为 multi-company.yaml:219-220（217 是 `- topic: consolidation` 行） | 已改行号 |
| 9 | FM#9 collection 聚合划界 | 「over host fields」出自 RFC:277 | 部分成立 | 该语出自 registry:159；RFC:277 只定 expression 形态，未定求值 scope | 已改论断 |
| 10 | ESC#1 边界沉默 | 交叉表/财年/层级汇总无路由 | 成立 | RFC-0018 无边界条款；三项缺口语料与闭集证据成立 | 无改动 |
| 11 | ESC#2 severity 唯一落点 | spec 正文为现行法律 | 成立 | docs/rfcs/README.md:42；spec/04:156 与 codes.go:86 两档并存 | 无改动 |
| 12 | ESC#3 收口 | label 与 PAT-RPT-028 对象二选一 | 成立 | RFC:314「阻断该视图的投影」vs codes.go:175「the metric cannot be projected」 | 已改行号 |
| 13 | GAP-0018-1 交叉表 | blocking，单轴 group_by | 成立 | registry:233-249 group_by 单值；presentation.spec.schema.yaml:608-610 | 无改动 |
| 14 | GAP-0018-2 财月 | blocking，双闭集锁死公历 | 成立 | RFC:150、152、196；storage.buckets 只管拼写在 RFC:208 | 已改行号 |
| 15 | GAP-0018-3 层级汇总 | blocking，via 单级父向键 | 部分成立 | via 实为 parent-ward 多跳 ≤4、每跳 many-to-one（RFC:201-203）；「下钻」证据 schema:605-622 未提下钻 | 已改论断 |
| 16 | GAP-0018-4 双源未收口 | blocking，四处漂移 | 部分成立 | label 漂移仅在 registry 侧（实现照收）；PAT-RPT-003 码位与 PAT-RPT-028 对象冲突属实 | 已改论断 |
| 17 | GAP-0018-5 表计算 | major，expression scope 未定 | 成立 | RFC:277 未定求值 scope；registry:159 只称 over host fields；RFC:279 pending 即 error | 已改论断 |
| 18 | GAP-0018-6 多公司 | major，分区语义二义 | 成立 | multi-company.yaml:219-220、:250 cross_partition 三值 | 已改行号 |
| 19 | GAP-0018-7 Σ数量×单价 | major，computed 四类禁止 | 成立 | RFC:40 旧 DSL 例；RFC-0015:69,133,181（四类含 address） | 已改论断 |
| 20 | GAP-0018-8 谓词/归属 | minor，四口径 | 成立 | search.yaml:66 含 contains 家族；registry:18、README:68 | 已改行号 |
| 21 | 抽样 §2-C 交叉表 | 当前无处声明 | 成立 | RFC:225；registry:233-249；examples/crm/analysis.yaml:25-28 为数组但无规范落点 | 无改动 |
| 22 | 抽样 §3-D WD-06 | 树汇总无词汇 | 成立 | corpus/systems/workday.md:16；registry:481-487 无 tree/org-scope | 无改动 |
| 23 | 抽样 §3-E 财月 | 日历定义无处安放 | 成立 | RFC:150,152,196,208；RFC-0017:168-195 顶层段先例 | 无改动 |
| 24 | 抽样 失败可见性 | 诊断纪律最好之一 | 成立 | RFC:106,118,279,160,85；registry 块缺 PAT-RPT-006 而 codes.go:147-150 有注 | 无改动 |
| 25 | 抽样 验收扎实/可投产 | 统计卡与单维分布可投产 | 部分成立 | reporting.x6 共 29 例（27 负例 + 2 正例，正例用 expect_backend_artifact_contains 子串断言）；字节级 artifact golden 在 analytics.x6（RunAnalyticsArtifactCases 由 runner.go:278 调用，含变异证伪测试），reporting 自身无字节 golden | 无改动（§6 补注） |
| 26 | 抽样 docs/patterns/reporting.md | 缺失 | 成立 | docs/patterns/ 目录无 reporting.md；README:6-11 三层纪律 | 无改动 |

本节小结：成立 20 / 部分成立 6 / 不成立 0；verdict 保持 pass-with-gaps，理由：纠正集中在行号与引文归属，四项 blocking 的闭集/双源证据未被证伪。

<!-- reviewer-isolated: 本报告结论只对本 RFC 负责，跨份裁决交给汇总轮 -->
