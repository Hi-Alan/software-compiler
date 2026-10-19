---
audit: sc-mini-capability-audit-2026-10-19
domain: CAP-REPORT-ANALYTICS
title: Reporting（看板/度量）与分析轨（analytics）
scope_files: [internal/pattern/reporting.go, internal/pass/reporting.go, internal/lower/reporting.go, internal/projection/reporting.go, internal/render/v2/context_reporting.go, internal/analytics/, internal/analytics/cmd/scc-analytics-session/, packages/analytics-laravel/, patterns/registry/reporting.yaml, conformance/extensions/reporting.x6, conformance/extensions/analytics.x6, templates/laravel/target.yaml]
capabilities_enumerated: 21
verdict: conflicts-and-gaps
counts: {CONF: 3, GAP: 4, STALE: 3, OK: 11}
blocking: [CONF-RPT-01, CONF-RPT-02, GAP-RPT-01, GAP-ANL-01]
decisions_checked: [D-16, D-32, D-33, D-36, D-38, D-39, D-41, D-42, D-43, D-44]
spec_checked: [spec/03-patterns.md, spec/04-expressions.md, spec/07-conformance.md, spec/level-1-profile.md, spec/level-2-profile.md, spec/07 L3 家族表]
rfcs_checked: [RFC-0017, RFC-0018, RFC-0020(F22), RFC-0021(draft), RFC-0022, RFC-0023, ADR-0001 §5/§14, docs/rfcs/README.md 落点台账]
scmini_source_confirmed: high
evidence_confidence: high
---

# CAP-REPORT-ANALYTICS · 能力 ↔ 立法对照

## 1. 一句话结论

- **Q1（冲突）**：三条已核实的 code↔document 冲突——`EXPR-PROJ-001` 的 severity 在 `spec/04` 表（info）与代码/RFC-0018（error）两份真值并存（blocking）；`median` 空集语义被 `templates/laravel/target.yaml` 的拼写（COALESCE→0）直接违反 accepted RFC-0018 §4.2 的 MUST（blocking）；`PAT-RPT-028` 的阻断粒度在三处文本与代码间有三种说法（minor）。
- **Q2（空白）**：reporting 全部 MUST 无 spec 正文落点（`spec/03` 模式清单独缺 `reporting` 行、level-1/2 Profile 零提及、`spec/07` 把数据/分析族划入 Unspecified 的 L3），而**整个分析轨（analysis.yaml 词汇、五种产物、session 编译协议、PHP 运行时孔契约）没有任何 RFC/spec 条款立法**，唯一事实来源是 DECISION-JOURNAL D-36/D-41/D-42 + Go/PHP 源码注释（均 blocking）。
- 勘误半句：任务简报的前提「`run` 只接受 query id」**已过时**——`RunController.php:19-25,81` 现同时接受 query id 与请求时编译的 session spec（经 `scc-analytics-session`，即 D-36 #1 的「会话 spec→SQL 专用程序」已交付）。因此该项不是 STALE（文档承诺与代码相反），而是 **GAP**：能力已迁入且可被作者/宿主使用，却无一份 RFC 为其立法。

## 2. 能力清单与立法映射

来源列：迁入=按 sc-mini 机制重实现；重设计=迁移中改形态；原生=父项目原有。立法落点列只认 `spec/` 正文、被 Profile 纳入的 accepted RFC、accepted RFC 正文；planning 报告/registry 注释不算立法（BRIEF §3 GAP 判据）。

| # | 能力 | 作者面键 / 产物 / 诊断 | 来源 | 立法落点 | 判定 |
|---|---|---|---|---|---|
| 1 | metrics 声明（agg/field/date_field/unit/filter） | `reporting.metrics` → `PAT-RPT-001..011` | 重设计 | RFC-0018 §4（非 spec 正文）| OK（语义相符）|
| 2 | agg 闭集 7 值 | `reportAggs`（`internal/pattern/reporting.go:92-95`） | 迁入（修 S3-0 缺陷） | RFC-0018 §4.2 | OK |
| 3 | `median` 空集语义（NULL，不得补 0） | `storage.aggregates.median` 消费于 `render/v2/context_reporting.go:369` | 重设计 | RFC-0018 §4.2:106 | **CONF-RPT-02** |
| 4 | `count_distinct`/`sum/avg/median` 类型门 | PAT-RPT-009/010（`reporting.go:359-364`） | 迁入（sc-mini `agg_rule.go`） | RFC-0018 §4.2 表 | OK |
| 5 | ranges（kind/period/window_days/offset）闭集与互斥 | PAT-RPT-018..026（`reporting.go:244-288`） | 重设计 | RFC-0018 §5.1 | OK |
| 6 | 跨宿主同名 range 一致性 | PAT-RPT-027（`internal/pass/reporting.go:22` `checkReportingRanges`，接线 `pass/expand.go:105`） | 原生新增（sc-mini 无对应，已核实） | RFC-0018 §5.2 | OK |
| 7 | metrics↔ranges 互存不变式 | PAT-RPT-022/023（`reporting.go:177-186`） | 重设计 | RFC-0018 §4.1/registry i1 | OK |
| 8 | dimensions 三模式互斥 + via ≤4 many-to-one + bucket 闭集 | PAT-RPT-002/013/017（`reporting.go:449-506`；`maxViaDepth:131`） | 重设计 | RFC-0018 §6 + RFC-0022 §F8 | OK（深度终检在 lowering，本域抽查至模式门）|
| 9 | breakdowns 同宿主引用 | PAT-RPT-014/015/016(reserved)（`reporting.go:513-544`） | 重设计（MET-025 由构造消解） | RFC-0018 §7.1 | OK |
| 10 | CEL expression metric + 投影闸门 | `EXPR-PROJ-001`（`reporting.go:337-340` 抛出） | 重设计（owner 2026-10-05 终裁） | RFC-0018 §8.1:279 **vs spec/04:156** | **CONF-RPT-01** |
| 11 | L1 授权裁剪阻断 | PAT-RPT-028（`internal/projection/reporting.go:24-99` `reportingL1Diags`/`rpt028`；active `codes.go:175`） | 原生新增 | RFC-0018 §10:314 | **CONF-RPT-03** |
| 12 | 补零（仅闭集维）/NULL 键 | wire StatsShape + `rpt.null_group_lands_on_the_empty_key`（`reporting.x6/manifest.yaml:443`） | 迁入 | RFC-0018 §7.2 | OK |
| 13 | PS 视图引用未声明 metric → error | `PRES-PROJ-005/006`（`codes.go:404-405` 仍 Reserved，全仓无抛出点） | — | RFC-0018 §9.1:291 承诺转 active | **STALE-RPT-02** |
| 14 | 请求面 `filters`/`sort_fields`/`max_page_size`（L3） | `reporting.filters` op 闭集（`reporting.go:136-143,219-236`），下游零消费 | 原生遗留 | 无（仅 `00-decisions.md` §4 planning） | **GAP-RPT-02** |
| 15 | metric `unit` 不透明标签（与 RFC-0017 单位表零耦合） | `MetricCap.Unit` 透传（RFC-0017 全文无 metric 命中） | 重设计 | RFC-0018 §4.1:87（非 spec 正文） | OK（判 OK：无冲突方）|
| 16 | analysis.yaml 分析轨作者面（`window/requires/link/duration/per/order/limit/compare`） | `internal/analytics/types.go:42-103` 各闭集 | 迁入+扩展 | **无**（sc-mini 应用级段被重设计，父层无 RFC） | **GAP-ANL-01** |
| 17 | `scc analytics` 产物闸门（`analytics.ir.json`/`analytics.json`/`catalog.json`/`analytics.slots.json`/`analytics.projection.json`/`sql/*`/SKILL.md once） | `cmd/scc/analytics.go:51-310` | 重设计 | **无**（D-36 #4/D-41 #2 为 planning 裁定） | **GAP-ANL-01**（并入）|
| 18 | session 编译协议（恰一 query、无 compare、与 build 字节同构、`session_multi_query`） | `internal/analytics/session.go:80-84,296`；`scc-analytics-session/main.go` | 原生新增（D-36 #1 路线） | **无** | **GAP-ANL-01**（并入）|
| 19 | PHP 运行时孔契约（`:scc_auth_<n>`、`1=1`/`0=1`、SlotMode Noop/Sra、visits 内层无行级孔） | `packages/analytics-laravel/src/Support/SlotFiller.php:86`、`SlotMode.php:10-16` | 原生新增（D-41 #4 声明缺口） | **无** | **GAP-ANL-02** |
| 20 | 双方言 SQL golden（dialect 闭集 sqlite/mysql） | `internal/analytics/sqlgen.go:48-52 Dialects` | 重设计 | D-36 #2（planning）；level-2-profile:160-176 只管时态 layout | OK（方言闸门与 D-36 相符）|
| 21 | `WRN-003`（metric 无 layout block 引用）映射行 | `code-mapping.md:420` 处置=映射 `PAT-RPT-WARN-002`；codes.go 无此号、无抛出点（sc-mini 有：`diagnostics.go:280,556`） | 迁入计划 | 无 | **STALE-RPT-01** |

规范侧交叉核对速览（本域相关 RFC 的台账状态，`docs/rfcs/README.md:52-72`）：

- 0018 = accepted / **非 spec 正文**（:68，落点 registry+实现）——本域全部 MUST 的天花板就在这张表下。
- 0020 = accepted / 未吸收；其 F22（:59）只**登记** EXPR-PROJ-001 severity 分歧并提出 002 承接 info 档，未裁 001 本身。
- 0021 = draft / RFC 决策——对 reporting/analytics 无规范力（累积效应与 metric 无语义交叠，代码亦无）。
- 0022 = accepted / 未吸收；F8–F12 为 via 深度与形状的最接近立法（`ViaChain ≤4`、`PRES-047` 超深）。
- 0023 = accepted / 双源待收口；level-2-profile:160-176 已吸收时态 layout 闭集并反向引用 `internal/analytics/window.go` 常量——这是**分析轨至今唯一进入 spec 侧的文字**。
- ADR-0001 §5 D-met-1..4/D-bd-1..3、§14 Q5 的方向（Pattern 承载、跨宿主同名 range 报诊断）均已被代码实现，无重开项。

## 3. 冲突逐条（Q1）

### CONF-RPT-01 · blocking · `EXPR-PROJ-001` 同码两份 severity 真值
- 代码事实：`internal/diagnostic/codes.go:86` 注册 `SeverityError, StatusActive`；唯一抛出点 `internal/pattern/reporting.go:340`（`p_metrics` 内 CEL 闸门，error 级）。
- 规范原句：`spec/04-expressions.md:156`：「`EXPR-PROJ-001` | **info** | 投影降级：规则无法全层投影」；对照 `docs/rfcs/RFC-0018:279`：「声明 expression metric 而当前无 SQL 投影能力 → **编译期显式 error，禁止静默、禁止 fallback**」。
- 为何不是已裁定：DECISION-JOURNAL 全文仅 D-44:1279 提及「不挪用 `EXPR-PROJ-002`」，未裁 001 分歧本身；RFC-0020 F22（`RFC-0020:59`）只是**登记**分歧并提出 info 档由 002 承接，spec/04 表至今未改。
- 收敛方向：改文档（少数派是 spec 侧）——`spec/04` §5 表把 001 改为「error：构造被整体拒绝」并注 002 为降级 info 档（RFC-0020 §6 已给出该拆分的码位安排，一处修订即收口）；该修订的归宿其实已在 `docs/rfcs/RFC-0020-action-contract.md:626` 立项（「投影降级家族补 `EXPR-PROJ-002`……**修订 spec 04/05**」），只是 spec/04:156 那行一直没动。同一条 MUST 两份且已漂移，符合 §3 blocking 定义。ref: rfc-audit GAP-0018-8 提过「三方口径」，本条为独立取证的代码侧立案。

### CONF-RPT-02 · blocking · `median` 空集读回 0，违反自身 MUST
- 规范原句：`docs/rfcs/RFC-0018:106`：「**`median` 空集必须返回 NULL/空，不得 COALESCE 0**——『没有行的中位数是 0』是错答」；registry `patterns/registry/reporting.yaml:128-130` 同口径（"median of an empty set is NULL"）。
- 代码事实：`templates/laravel/target.yaml:106-109`（`aggregates.median.query`）外层为 `SELECT COALESCE(AVG(_m._v), 0) AS _v …`——空行集时外层 `AVG`→NULL→COALESCE→**0**；消费路径 `internal/render/v2/target.go:652 AggregateQuery` ← `internal/render/v2/context_reporting.go:369`（stats 渲染），可达。
- 波及面：`templates/gin/target.yaml:125-127` 携带**逐字相同**的 COALESCE 拼写（已实读核对），即两个 backend target 都固化了这个与 MUST 相反的空集答案——不是单模板笔误，而是实现批次把「median 与 sum/avg 同构补 0」当成了默认。
- 核裁定：DECISION-JOURNAL 的 median 命中（D-36 #5:1117、D-41 #3/#4:1218-1219）只裁「按真结果验证」「非加性不补零」「派生表照跑」，均未裁空集语义；`reporting.x6/manifest.yaml` 无空窗 median 用例（grep 无命中），conformance 拦不住。
- 收敛方向：改代码（模板拼写是 RFC 语义 MUST 的实现面；`{column}/{table}/{where}` 结构不变，仅外层去掉 `COALESCE(...,0)` 并在消费端把 NULL 映射为空/缺值）。立法落点在 RFC-0018 §4.2 属本域；`storage.aggregates` 词汇形状归 CAP-TARGET-INFRA（见 §末 pointers）。

### CONF-RPT-03 · minor · `PAT-RPT-028` 阻断粒度三处不一
- 规范原句：`RFC-0018:314`：「被字段授权裁掉 → error 诊断，**阻断该视图的投影**」；registry `reporting.yaml:280-284`（invariant i2）：「a field pruned … **aborts the metric**」。
- 代码事实：`internal/projection/reporting.go:24-99 reportingL1Diags` 按 metric/dimension 粒度抛 error（`rpt028:92`），诊断与「视图」无绑定（L1 阶段根本不感知 PS 视图），error 级使整个编译失败——既非「只阻断该视图」也非仅「该 metric 降级」，是第三种效果。
- 核裁定：journal 无涉及。注册状态本身无冲突：`codes.go:175` active + 有抛出点，与 S4-B 交付叙述一致（简报中「曾标 reserved」仅存于 `code-mapping.md:266` 前言「B3 接线前 reserved」，已过期，随 STALE-RPT-03 勘误）。
- 收敛方向：改文档——RFC/registry 措辞向代码收敛（「error 阻断编译，粒度为 metric/dimension」），一份定义优先；视图级细粒度若要做属新能力，非本条范围。

## 4. 规范空白与勘误逐条（Q2）

### GAP-ANL-01 · blocking · 分析轨整体无立法（#16–18）
- 缺什么：分析轨的**作者面词汇**（`analysis.yaml` 的 `window/kind/period/offset` 引用 reporting 闭集、`requires{entity,correlate,link.kind=within_days_before_close≤3650,not}`、`measures{per,duration{pick=min,window=all},filter}`、`order` 四值、`limit`、`compare{previous,year_ago}` 与孪生 id 后缀 `_prev`/PRES-033 预留）；**产物契约**（`analytics.json`/`analytics.ir.json`/`catalog.json` 禁含表名列名/`analytics.slots.json`/`analytics.projection.json`/SKILL.md once）；**session 协议**（恰一 query、无 compare、与 build 字节同构、协议版本）。`grep -rn "analytics" spec/ docs/rfcs/` 仅命中 ADR-0001 的任务分解、RFC-0022 F8–F11（via 形状）、RFC-0023 时态锚与 level-2-profile:169 layout 常量——没有一条定义上述任何键。唯一事实来源 = DECISION-JOURNAL D-36/D-41/D-42 + `internal/analytics/*.go`、`packages/analytics-laravel/**` 源码注释。
- 该写在哪：**新 RFC-0024《Analysis Track：analysis.yaml 编译期契约与 session 编译协议》**（阶段 B 已落地，直接按 implemented 写摘要并落 `spec/`——建议 `spec/03-patterns.md` 新增分析轨小节或在 `spec/07` 给分析族定级）；同时在 `spec/03` 模式清单补 `reporting` 行（见 GAP-RPT-01）。
- 最小 MUST 集合：① 分析 spec 必须只引用 BIR/CapIR 已声明的实体/字段，禁止发明业务事实；② agg/range/bucket/via 词汇必须与 reporting Pattern 闭集同源（单一词表，`internal/pattern/vocabulary.go` 为唯一出口）；③ `catalog.json` 禁止出现物理表名/列名（宿主面物理信息只走 `analytics.projection.json`）；④ session spec 必须恰含一个 query 且不得携带 compare；session 产物必须与 build 产物字节同构；⑤ 方言必须限于已声明拼写的 target，缺拼写即拒绝，禁止 fallback；⑥ 越权字段的查询必须在编译期拒绝并点名该字段。

### GAP-RPT-01 · blocking · reporting 能力在 spec 正文/Profile/清单三处零落点
- 缺什么：`spec/03-patterns.md:200-226` 模式清单一行 `reporting` 都没有（ledger/multi-company 等待补 patterns 均有行）；`spec/level-1-profile.md`、`spec/level-2-profile.md` 全文无 reporting/metrics/stat-bar（仅 :169 引 analytics 常量）；`spec/07-conformance.md:39-49` 把「数据/分析族」整体放在 **L3 Unspecified**，而 RFC-0018 头部自标「Conformance: Level 2」、registry 标 `level-2-proposed`（`reporting.yaml:18`）——同一能力的符合性级别有四个口径（ref: rfc-audit GAP-0018-8，本条差集=代码已按 L2 负例面交付产物：`reporting.x6` 29 case、`PAT-RPT-028` 负例 `manifest.yaml:390`）。`docs/patterns/` 亦无 `reporting.md`（三层纪律的人类契约层空缺，ref 同 GAP-0018-4）。
- 该写在哪：`spec/03-patterns.md` 清单补行 + 新设小节（§3.3 数据族）吸收 RFC-0018 §4–§7 八项裁决的 MUST 摘要；`spec/level-2-profile.md`（或明示 L3 并同步 RFC 头部）定级一句；台账把 0018 从「非 spec 正文」改「双源待收口」。**不推翻任何已裁方向**，只登记空白。
- 最小 MUST 集合：① agg 闭集与组合门（007/009/010）必须入 spec；② range 声明与 offset 语义必须入 spec；③ 跨宿主同名 range 字段恒等（PAT-RPT-027）必须入 spec；④ 补零仅限闭集维度必须入 spec；⑤ CEL metric 在投影器落地前必须编译期拒绝（即 CONF-RPT-01 的收敛归宿）。

### GAP-RPT-02 · major · reporting 请求面（L3）无人消费亦无条款
- 缺什么：`filters`（op 闭集 `eq..in`，`reporting.go:136-143`）、`sort_fields`、`max_page_size` 三个键被 Expand 收进 CapIR 后**下游零消费者**（registry 自述 "Carried verbatim until DP L3 grows a reporting consumer"，`reporting.yaml:92-108`），既不是「已实现能力」也不是「已拒绝能力」；其立法仅存 `00-decisions.md` §4（planning）。
- 该写在哪：GAP-RPT-01 新建的 spec 小节内以「请求面预留」段立法，或在收口的 RFC-0018 修订节声明。
- 最小 MUST：① 请求侧 op 闭集与 metric.filter 口径闭集必须分居两表、禁止混写（RFC-0018 §10 已给判据，落 spec）；② 在 DP L3 长出消费者之前，模板/运行时**禁止**私自解释这三个键；③ `max_page_size` 生效时必须由 target 侧执行，不得静默忽略。

### GAP-ANL-02 · major · PHP 运行时授权孔契约无立法
- 缺什么：`:scc_auth_<n>` 记号未被替换即拒绝执行、无授权来源时填 `0 = 1`、Noop 模式填 `1 = 1`（`SlotFiller.php:86`、`SlotMode.php:10-16`）、以及 D-41 #4 白纸黑字的**已知缺口**——三条派生表内层 `visits` 扫描没有行级孔且「不得宣称行级全覆盖」——全部只活在代码注释与 DECISION-JOURNAL。宿主作者按 README（`packages/analytics-laravel/README.md`）组装授权，而 README 不是规范落点。
- 该写在哪：并入 RFC-0024 的「运行时」章（或单开 RFC-0025《分析运行时：谓词孔与宿主授权契约》）。
- 最小 MUST：① 孔必须只由宿主按槽位清单替换，禁止改写 SELECT/JOIN/GROUP BY（D-36 #3 语义立法化）；② 记号未替换必须拒绝执行；③ 编译器必须逐查询声明「该扫描是否携带行级孔」，宿主面禁止把 Noop/`1 = 1` 产物宣称为行级授权全覆盖；④ 无授权来源的缺省谓词必须是 `0 = 1`。

### STALE-RPT-01 · minor · `PAT-RPT-WARN-002` 映射行落空
- 事实：`code-mapping.md:420` 把 sc-mini `WRN-003`（sc-mini 实有：`diagnostics.go:280,556`，已回查）处置为「映射 → `PAT-RPT-WARN-002`」；本仓 `internal/diagnostic/codes.go` 只注册 `PAT-RPT-WARN-001`（:176），**无 002 号位、全仓 Go 无抛出点**（grep 零命中），registry diagnostics 块（`reporting.yaml:469-474`）亦只列 WARN-001。该检查（metric 声明而无 layout block 引用）在本仓不可执行的一端是 PS layout 消费面。
- 勘误建议：该行应改「暂不迁移」并写明前提缺失（对齐同表 WRN-001/002/004..007 的「code-drift 归零」写法），或落地时注册号位+抛出点。落点：`code-mapping.md` §4.14 单行修订。

### STALE-RPT-02 · major · RFC-0018 §9.1 承诺的 PRES-PROJ-005/006 转 active 从未发生
- 事实：`RFC-0018:291-293`（accepted）裁定「`PRES-PROJ-005` 维持预留语义并**在本能力落地时转 active**：PS/DP 视图引用不存在的 metric 名 → error、阻断投影」；`codes.go:404-405` 至今 `StatusReserved`，全仓无抛出点（projection 只抛 PRES-PROJ-001/002/004），而 registry `cross_references:487` 却写着 "PRES-PROJ-005 semantics unchanged for undeclared metrics"——文档在立法一个不存在的闸门。视图引用未声明 metric 时的现行为静默无格子（`wire.go attachReporting:684-690` 只按已声明 breakdowns 生成），与「error、阻断投影」相反——但因代码从未声称实现该条款，按 BRIEF §2 归实现缺口而非 CONF。
- 勘误/补写落点：GAP-RPT-01 的 spec 小节里给该闸门定级；或在 RFC-0018 状态行标注「§9.1 未随阶段 B 落地」。⛔ 本报告不改文。

### STALE-RPT-03 · minor · `code-mapping` 前言的状态注记过期
- 事实：`code-mapping.md:266` 前言仍写「L1 授权裁剪 `PAT-RPT-028`（**B3 接线前 reserved**）」；现状 = `codes.go:175` active + `projection/reporting.go:24 reportingL1Diags` 接线 + `reporting.x6:390` 负例。同理，简报「PAT-RPT-028 曾标 reserved」的疑虑在代码与 S4-B 报告层面无残留（S4-B 未记 reserved/drift 字样），滞后的只是映射表这一行注释。
- 落点：`code-mapping.md` §4.9 前言单句修订。

## 5. 未取证与残余不确定性

1. **未实跑任何检查**（静态取证）：未跑 `scc analytics`/`reporting.x6`/`analytics.x6`/PHP phpunit；CON-RPT-02 的空集读 0 由 SQL 语义推导（空行集 `AVG`→NULL→COALESCE→0），未在 sqlite/mysql 实跑复核——建议确认轮跑一次窄探针（单条 median 空窗 stats）。
2. via 深度 ≤4 的终检只核到常量与 registry/RFC-0022 文字，未逐行核 lowering 内的链解析（`lower/reporting.go` 只抽查 breakdown/via 面）；跨会话深链正例是否进 reporting.x6 未数。
3. RFC-0021（accumulating effect）为 **draft**，对本域无规范力；已确认代码无 accumulation 语义混入 metrics（`grep accumul internal/analytics` 零命中），不单列。
4. D-32（O3/WIRE-014 维持现状）、D-33（SKILL.md once 不加版本戳）按裁定不重开；`max_page_size` 未生效即属 D-32 的 O3 现状，本域只登记 GAP-RPT-02 的立法缺位，不判冲突。
5. **conformance 闸门接线未逐行核**：`analytics.x6` 负例走的是独立 runner（`RunAnalyticsNegativeCases`，DECISION-JOURNAL D-13 段的 T-G 受控对照已证「`analytics.go` 才是生效点」），reporting.x6 走共享 runner——两支语料的 Level 归属（RFC-0018 头部 L2 vs `spec/07:39-49` 数据/分析族 L3-Unspecified）谁收口，本域只登记进 GAP-RPT-01 的最小 MUST，未单独裁。
6. `scc analytics` 的产物字节级 golden 对齐（sc-mini `examples/agent-analytics/golden/analytics.json` 契约，D-16 段）只核到 CLI 写文件顺序与 PRES-069 前置闸门（`cmd/scc/analytics.go:210-213`），未做全量产物 diff。
7. `DECISION-JOURNAL` 全文按关键词（median/EXPR-PROJ/PAT-RPT/analytics/session）检索后通读了 D-32..D-44 段；D-1..D-31 中与本域相关的仅 D-16（系统锚点 layout）一段，判定依据见其条目自身，未再展开。
6. 与 `rfc-audit-2026-10-18/RFC-0018-review.md` 的差集声明：其 GAP-0018-1/2/3 是「表达力能否覆盖 BI 刚需」（交叉表/财年/树上卷），本域一律未立案；引用的 GAP-0018-4/5/8 处均已按 §4 步独立取证后以 ref 标注。

跨域 pointers（不立案）：L1 裁剪的一般授权立法 → CAP-PERM；PS stat-bar/breakdown-table 块与前端读取 → CAP-PRESENT；`storage.aggregates/buckets` 词汇形状与 target.yaml 治理 → CAP-TARGET-INFRA（CONF-RPT-02 的修复落点在其路径内，语义判据在本域）。

<!-- reviewer-isolated: 本报告只对本域负责，跨域与汇总交给汇总轮 -->
