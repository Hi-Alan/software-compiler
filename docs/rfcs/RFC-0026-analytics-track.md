# RFC-0026: Analysis Track — `analysis.yaml` 编译期契约、产物与宿主运行时接缝

| Field | Value |
|-------|-------|
| **Status** | `accepted` |
| **Created** | 2026-10-19 |
| **Task** | 能力审计批次 4.6（`capability-audit-wb-prompt-4.6.txt`） |
| **Closes** | `GAP-ANL-01`（分析轨整体无立法）、`GAP-ANL-02`（PHP 运行时授权孔契约无立法） |
| **Related** | [RFC-0018](RFC-0018-reporting-metrics-breakdown.md)（reporting Pattern，边界见 §3）；[RFC-0023](RFC-0023-bir-temporal-types.md)（时态字段）；[RFC-0027](RFC-0027-data-projection.md)（DP 字段授权）；[ADR-0001](ADR-0001-integrate-sc-mini-foundation.md)；DECISION-JOURNAL `D-26` / `D-36` / `D-41` / `D-42` |
| **Normative landing** | [spec/12-analytics-track.md](../spec/12-analytics-track.md)（§5–§8 已吸收，本文对应节为 informative 指针）；分析族 `PRES-033…069` 的 Condition 归属 `spec/12 §7`；规范落点见 `spec/07 §4.4` |
| **Conformance** | 未定级。本 RFC 不增加 Level 1/2 的符合性要求；候选落点为 Level 3 数据/分析族（`spec/12 §8`） |
| **Source of truth** | 已实现：`internal/analytics/**`、`packages/analytics-laravel/**`、`conformance/extensions/analytics.x6`；D-36/D-41/D-42 是 planning 裁定，本 RFC 将其升格为可判定条款 |
| **Numbering note** | 审计建议的 `RFC-0024` 已被 [target 词汇](RFC-0024-target-manifest-vocabulary.md)占用；本 RFC 取 `0026`，不占用 `spec/10` |

> **本 RFC 的范围。** 只立法 **分析轨（analysis track）**：`analysis.yaml` 的作者面契约、
> `scc analytics` 的产物集与闸门、`scc-analytics-session` 协议、PHP 宿主的谓词孔契约。
> **不**重述 reporting Pattern 的 MUST（已由 4.2b 写入 `spec/03 §4.2`），**不**改
> `templates/*/target.yaml`，**不**改 Go / golden / 模板。

**吸收状态（2026-10-20，impl-49）：** §5–§8 的 normative 正文已提升为
[spec/12-analytics-track.md](../spec/12-analytics-track.md)（Status: **Normative**）；
本文对应节只保留 informative 指针，不再构成第二份 MUST。

---

## 1. Summary

分析轨已经可被作者与宿主使用：`scc analytics` 编译 `analysis.yaml`，产出一套 SQL 与
五个 JSON；`scc-analytics-session` 在请求时把一条 query 编译成同字节的 SQL；
`packages/analytics-laravel` 只替换 `:scc_auth_<n>` 孔并执行。以上能力的唯一事实来源
目前是 DECISION-JOURNAL 的 planning 裁定与源码注释。

本 RFC 把这些事实写成条款：

1. `analysis.yaml` 的编译期契约：文档标识、query 形状、分析轨独有闭集、共享词表的单一出口、
   授权拒绝、失败即拒绝（fail-closed）。
2. 五种 JSON 产物的文件名、受众与写入闸门；外加 `sql/` 与 `SKILL.md (once)`。
3. `scc-analytics-session` 协议：恰一 query、禁 `compare`、与 build 字节同构、版本与拒绝码。
4. PHP 运行时孔契约：只替换不重写、Noop/Sra 的语义、无授权来源 `0 = 1`、
   未替换即拒绝、`visits` 内层无行级孔的已知缺口。

## 2. Motivation

能力审计的 blocking 结论有两条：

- `GAP-ANL-01`：分析轨的**作者面词汇、产物契约、session 协议**没有任何 RFC/spec 条款。
  `grep -rn "analytics" spec/ docs/rfcs/` 只命中 ADR-0001 的任务分解与 RFC-0022/0023
  的相邻条款；`analysis.yaml` 的键没有一条被定义。
- `GAP-ANL-02`：PHP 运行时如何填孔、何时拒绝、缺省谓词是什么、哪条查询没有行级覆盖，
  只写在 `packages/analytics-laravel/README.md` 与 PHP 注释里。README 不是规范落点。

后果不是「实现缺失」，而是**无法声称符合性**：作者依源码写 spec，宿主依 README 组装授权，
两者一旦漂移，没有一份文本能判定谁对。本 RFC 的目标是把已裁定的事实写成可检查的 MUST，
不是重新设计分析轨。

## 3. 与 RFC-0018（reporting）的边界

**reporting Pattern 与 metrics 归 RFC-0018 及 `spec/03 §4.2`。本 RFC 只立法 analytics 轨。**
两者共享**值域**，不共享**载体**：

| 主题 | 唯一立法落点 | 本 RFC 的角色 |
|------|--------------|---------------|
| `reporting` Pattern 的 `metrics / ranges / dimensions / breakdowns` 声明与展开 | [spec/03 §4.2](../../spec/03-patterns.md)（4.2b 已写）+ [level-2-profile §5.2](../../spec/level-2-profile.md) + [RFC-0018](RFC-0018-reporting-metrics-breakdown.md) | 只引用，不复制 |
| `agg / period / kind / bucket / filter op / via 深度` 闭集 | `internal/pattern` 的共享访问器（由 reporting 立法） | 要求分析轨**只读**这套词表 |
| `median` 空集语义、聚合组合门 | [RFC-0018 §4.2](RFC-0018-reporting-metrics-breakdown.md) | 指针（见 §9） |
| 补零与守恒 | [RFC-0018 §7.2/§7.3](RFC-0018-reporting-metrics-breakdown.md) | 指针（见 §8.6） |
| 字段级授权 / DP 四层 | [spec/09-data-projection.md](../../spec/09-data-projection.md) + [RFC-0027](RFC-0027-data-projection.md) | 只引用 L1 `QueryableFields` 的结果 |
| `analysis.yaml` 作者面、产物、session、运行时孔 | **本 RFC** | 立法 |

边界判据有三条：

1. **换了载体就换法律。** 同一个 `sum` 在 reporting 里是 Pattern 参数，在 `analysis.yaml`
   里是 query measure；语义相同，声明位置不同。前者归 0018，后者归本文。
2. **分析轨不得定义第二份闭集。** 任何 agg/period/bucket/filter-op 的值检查必须经
   `internal/pattern` 的导出访问器（`internal/analytics/types.go:11-24` 的包注释）。
   在 `internal/analytics` 内再列一份字面量即为 drift，MUST NOT。
3. **`catalog.json` 里的 reporting metrics 是投影，不是第二份定义。** 它按宿主实体投影
   已声明的 metric（`internal/analytics/catalog.go:54-56`），不新增、不改写 reporting 语义。

## 4. Decision record absorbed

| 决策 | 内容 | 本 RFC 落点 |
|------|------|-------------|
| D-36 #1 | SQL 由现有 Go 编译器生成，经按版本发布的编译专用程序交给 PHP；程序只做「会话 spec → SQL + 列清单」 | §7 |
| D-36 #2 | 方言是参数；本阶段只接受 `mysql` 与测试用 `sqlite`，其余拒绝 | §5.4、§6.3、§8.7 |
| D-36 #3 | 编译器在每张被扫描表的谓词表里留孔；PHP 只替换记号；记号未替换即拒绝；无授权来源填 `0 = 1`；JOIN 孔在 `ON`、EXISTS 孔在子查询 `WHERE`；孔在整句模板的内层 | §8.1–§8.5 |
| D-36 #4 | 宿主只读投影，不重跑业务 IR/registry；投影不进 catalog；文件名 `analytics.projection.json` | §6.5 |
| D-36 #5 | 第一片完成线：catalog 交集、越权拒绝、补零与守恒、行级槽位、MySQL、median 按真结果 | §6、§8、§16 |
| D-41 #2 | 投影允许多文件；宿主可读五个 JSON 与 `sql/`；不许重跑编译器 | §6.1、§8.6 |
| D-41 #3 | 非加性不定义补零；闭集维度补零只对加性度量；缺行不合成 | §8.6（指针 RFC-0018 §7.2） |
| D-41 #4 | 三条派生表照跑并声明行级缺口；不得宣称行级全覆盖 | §8.5 |
| D-42 | 两条 MySQL 形状在编译器侧修；不放宽 `sql_mode`；不改 PHP | §5.4、§6.3 |
| D-26 | `compare` 只发孪生（`generated` + `compare_of`），主查询不回落点；平移落孪生 `WindowIR.Offset` | §5.2、§7.5 |

## 5. Informative 指针 — `analysis.yaml` 编译期契约

**Informative 指针。** 以下 normative 正文已吸收至
[spec/12 §3](../spec/12-analytics-track.md)：

- 文档标识与严格解码（`version: 0.1`、`PROC-001/004`、`PRES-001/041`）；
- query 键表（`id`/`entity`/`date_field`/`window`/`requires`/`dimensions`/`measures`/`order`/`limit`/`compare`）与形状门；
- 分析轨独有闭集（`order`、`compare.kind`、孪生后缀、`requires.window/link`、`duration.from`）与 `compare`/`requires`/`measures` 的组合规则；
- 共享词表只读、方言闭集、窗口绑定参数（`:from`/`:to`）；
- 输出面字段授权（`QueryableFields`、逐字段点名拒绝、`catalog.json` 不泄漏被拒字段名）；
- 失败即拒绝（error 或授权拒绝 ⇒ 无 SQL/manifest/catalog/slots/projection）。

本节不再构成第二份 MUST；诊断 Condition 归属 `spec/12 §7`。

### 5.1 文档标识与解码

已吸收：`spec/12 §3.1`。

### 5.2 Query 形状

已吸收：`spec/12 §3.2`（含键表与补充约束）。

### 5.3 分析轨独有闭集

已吸收：`spec/12 §3.3`（含 `compare`/`requires`/`measures` 规则）。

### 5.4 共享词表与方言

已吸收：`spec/12 §3.4`。

### 5.5 字段授权

已吸收：`spec/12 §3.5`。

### 5.6 失败方向

已吸收：`spec/12 §3.6`。

### 5.7 诊断

已吸收：`spec/12 §7`。

## 6. Informative 指针 — 产物集与闸门

**Informative 指针。** 以下 normative 正文已吸收至
[spec/12 §4](../spec/12-analytics-track.md)：

- 七个产物的文件名、受众、内容与禁止项；
- G0–G10 写入顺序（G1 失败无产物、`analytics.ir.json` 首写、SQL/manifest/slots 同一次生成、
  `PRES-069` 在落盘前、catalog 只从 snapshot 投影）；
- 五个 JSON 的确定性（UTF-8、缩进、末尾换行、两次编译逐字节相同）；
- `SKILL.md` 的 `WriteOnce` 语义；
- `analytics.ir.json` 是编译器侧追溯产物，不进符合性产物对比。

本节不再构成第二份 MUST；Condition 归属 `spec/12 §4`。

### 6.1 产物清单

已吸收：`spec/12 §4.1`。

### 6.2 写入顺序与闸门

已吸收：`spec/12 §4.2`。

### 6.3 各产物的额外约束

已吸收：`spec/12 §4.3`。

### 6.4 `analytics.ir.json` 的定位

已吸收：`spec/12 §4.4`。

## 7. Informative 指针 — `scc-analytics-session` 协议

**Informative 指针。** 以下 normative 正文已吸收至
[spec/12 §5](../spec/12-analytics-track.md)：

- 接缝：程序只把 session spec 变成 SQL + 列清单 + 孔清单，不执行、不填孔、不接触数据库；
- 请求成员（`version` 可缺省、`subject` 可为空串、`dialect` 闭集、`spec` 与 `analysis.yaml` 同形）；
- 成功响应（`statement.query` 的 `file`/`files` 为空、SQL 与 build 逐字节相同、`slots` 顺序、`scan_tables` 覆盖）；
- 十一个拒绝码与四个条款（恰一 query、禁 `compare`、空版本视为当前、退出码 2/0）；
- 与 build 的一致性（同 spec/subject/dialect 同字节；`compare` 只发孪生）。

本节不再构成第二份 MUST；Condition 归属 `spec/12 §5`。

### 7.1 接缝

已吸收：`spec/12 §5.1`。

### 7.2 请求

已吸收：`spec/12 §5.2`。

### 7.3 成功响应

已吸收：`spec/12 §5.3`。

### 7.4 拒绝

已吸收：`spec/12 §5.4`。

### 7.5 与 build 的一致性

已吸收：`spec/12 §5.5`。

## 8. Informative 指针 — PHP 运行时孔契约

**Informative 指针。** 以下 normative 正文已吸收至
[spec/12 §6](../spec/12-analytics-track.md)（**target 义务**）：

- 记号 `:scc_auth_<n>`、槽位四元组与 `alias` 语义；
- 只替换、不重写（禁改 SELECT/JOIN/GROUP BY/WHERE 结构，孔只在编译器放置的位置）；
- `Noop` / `Sra` 两种填法；`Sra` 谓词由 `Authorizer` 探查抽取并用同一语法引用；
- 无授权来源落 `0 = 1`、未配置 Authorizer 拒绝执行、未替换即拒绝（三种情况）；
- `visits` 内层无行级孔的已知缺口与「不得宣称全覆盖」；
- 请求时流水线（取语句 → 校验 → 填孔 → 绑参 → 执行 → 补零 → 投影）与补零指针；
- 方言闭集、`query`/`spec` 二选一与 `ambiguous_request`、会话路径的孔清单来源。

本节不再构成第二份 MUST；Condition 归属 `spec/12 §6`。

### 8.1 记号与槽位

已吸收：`spec/12 §6.1`。

### 8.2 只替换，不重写

已吸收：`spec/12 §6.2`。

### 8.3 两种填法

已吸收：`spec/12 §6.3`。

### 8.4 缺省与拒绝

已吸收：`spec/12 §6.4`。

### 8.5 已知缺口：`visits` 内层无行级孔

已吸收：`spec/12 §6.5`。

### 8.6 请求时流水线

已吸收：`spec/12 §6.6`。

### 8.7 方言与两个请求形状

已吸收：`spec/12 §6.7`。

## 9. 延后项：reporting 冲突与 median 模板

本节只登记**指针**。本 RFC 不改 `target.yaml`、不改 `spec/04`、不展开 reporting MUST。

| 项 | 事实 | 归属 / 处置 |
|----|------|-------------|
| `CONF-RPT-01` | `EXPR-PROJ-001` 在 `spec/04:156` 为 **info**，在 RFC-0018 §8.1 与代码中为 **error** | 文档收敛：改 `spec/04 §5` 表；`EXPR-PROJ-002` 的降级档位由 RFC-0020 §6 安排。**本 RFC 不裁。** |
| `CONF-RPT-02` | `templates/laravel/target.yaml` 与 `templates/gin/target.yaml` 的 `aggregates.median.query` 用 `COALESCE(AVG(...), 0)`，把空集读成 0，违反 RFC-0018 §4.2 的「空集必须 NULL/空」 | 实现批（templates）修拼写，消费端把 NULL 映射为空/缺值。**本 RFC 不裁，也不得以本 RFC 为依据接受 median=0。** |
| `CONF-RPT-03` | `PAT-RPT-028` 的阻断粒度在 RFC-0018（阻断视图）、registry（中止 metric）、代码（metric/dimension 级 error）三处不一 | 文档向代码收敛：一份定义，粒度写 metric/dimension。**本 RFC 不裁。** |
| `R14` / median 模板 | median 空集≠0 的模板批 | 与 `CONF-RPT-02` 同一批；本 RFC 只保留指针。 |

分析轨与这些项的接触面只有一处：`catalog.json` 投影 reporting metrics
（`catalog.go:54-56`）。该投影 MUST NOT 被读作「分析轨为 metric 语义作保」；
metric 的语义权威仍是 RFC-0018。

## 10. Corpus evidence

| 证据 | 内容 | 强度 |
|------|------|------|
| `conformance/extensions/analytics.x6` | 48 条负例；基础样例 13 条 query（compare 孪生使两种方言共 32 条语句）；37 个 expected golden，含 `sql/*.sql`、`analytics.json`、`catalog.json`、`analytics.slots.json`、`analytics.projection.json`、`SKILL.md` | 强（独立 runner + 逐字节产物对比） |
| `internal/conformance/analytics.go` | `RunAnalyticsNegativeCases`：声明必须失败且命中钉死的码 | 强 |
| `internal/conformance/analytics_artifacts.go` | `RunAnalyticsArtifactCases`：全部产物逐字节对比；orphan golden 也失败 | 强 |
| `packages/analytics-laravel/tests` | 值闸门、session 端点、补零与两条守恒、方言/形状门、golden emitter | 强 |
| `packages/analytics-laravel/scripts/analytics-mysql-gate.sh` | 真 mysql:8.0 执行 16 条语句 | 中（需容器） |
| 本批 | 静态取证；未跑全量 conformance / PHP / MySQL | — |

语料**不完备**：`analytics.x6` 不覆盖 `PRES-040`（reserved）、部分 duration 正例形状、
以及 session 协议的全部拒绝码。本文不声称语料完备。

## 11. Alternatives

| 方案 | 做法 | trade-off | 结论 |
|------|------|-----------|------|
| A. 并入 RFC-0018 | 把分析轨写成 reporting 的一章 | 一份文档两种受众：作者面 Pattern 与宿主运行时接缝；0018 已 accepted，改动会重开已收口边界 | rejected |
| B. 单一宿主 manifest | 把 catalog/slots/projection 合成一个文件 | 受众分离消失：作者面会看见物理表列，直接违反泄漏规则；host-only 与 authoring 无法同文件 | rejected |
| C. PHP 重实现 spec→SQL | 宿主直接生成 SQL | 第二份编译器；第一次任一侧改动就答不同问题（D-36 重开条件 1） | rejected |
| D. session 接受多 query / compare | 端点返回多条语句 | 一条回答变成多条语句；运行端点与 golden 都不覆盖；调用方无法分辨主/基线 | rejected |
| E. 本 RFC（采纳） | 把已实现事实写成一份 track-level RFC；reporting 只引用 | 需要阶段 B 才进 `spec/`；在此期间符合性只能按 RFC 决策档读 | accepted |

## 12. Pattern vs Kernel

分析轨**不是 Pattern**，也**不进 Kernel**：

- 它是应用级声明文件，由 `scc analytics` 读取，不进入 BIR 序列化，不参与 Pattern 组合。
- 业务事实（实体、字段、类型、授权）仍由 BIR/CapIR 决定；分析 spec 只决定「在哪些事实上
  投影哪些查询形状」。
- metric 的承载点仍是 reporting Pattern（ADR-0001 §5 D-met-1），本 RFC 不改这一点。
- 因此本 RFC 不需要「无法作为 Pattern」的论证：它根本不是 Pattern 候选。

## 13. Spec impact

阶段 B 已由 impl-49 执行（2026-10-20）：

| 落点 | 内容 |
|------|------|
| `spec/12-analytics-track.md` | **已新建**（Status: **Normative**）：§5–§8 全量吸收为 §3–§6，另加 §1 边界、§2 载体、§7 诊断、§8 符合性、§9 追溯 |
| `spec/07-conformance.md §4.4` | 已加分析轨落点指针：规范正文 `spec/12`，定级仍为 L3 候选；不改变现行 Profile |
| `spec/06-processing-and-diagnostics.md §5.3.1` | `PRES` 行的分析族 `PRES-033…069` 已改指 `spec/12 §7`；码表计数未动 |
| `spec/README.md §2.1` | 已补 `spec/12` 行 |
| `spec/03` 的 `reporting` 小节 | 已由 4.2b 写入；本 RFC 不改，`spec/12 §1` 只引用 |

不改变：BIR 序列化、BIR 版本、Kernel 概念、`templates/*/target.yaml`、任何 Level 1/2 的
现行 MUST。

## 14. Conformance impact

- **不增加 Level 1/2 符合性要求。** 分析轨当前不在 Level 1/2 Profile 内。
- `analytics.x6` 走独立 runner；`reporting.x6` 走共享 runner。两者互不替代。
- 规范落点为 [spec/12](../spec/12-analytics-track.md)；其定级仍为 Level 3 数据/分析族候选。
  `spec/07 §4.4` 只登记落点，不升级 Profile。正式定级前，**不得**声称分析轨符合某个
  T0/T1/T2 等级。
- 产物逐字节 golden 是分析轨的符合性核心：声明正确但语句错误，只有字节对比能发现。

## 15. Migration

- 现有 `analysis.yaml` 无需迁移：版本仍为 `0.1`，键不变。
- 现有 `scc analytics` 调用不变：`-o` 仍写出同一组文件。
- 现有宿主无需改动：session 协议版本仍为 `1`，五个 JSON 的名称与 `schema_version` 不变。
- 未来的不兼容变更 MUST 递增分析 spec 版本（`SupportedVersions`）或 session 协议版本
  （`SessionProtocolVersion`），二者 MUST NOT 混用：前者是声明词汇，后者是请求/响应形状。

## 16. Test plan

| # | 用例 | 期望 |
|---|------|------|
| T1 | `analysis.yaml` 写入未知键 | `PROC-004`，编译失败 |
| T2 | `version: "9.9"` | `PROC-001` |
| T3 | `app` 与输入不符（build / session） | `PRES-001` / `app_mismatch` |
| T4 | 零 query | `PRES-041` |
| T5 | session spec 两条 query / 带 `compare` | `session_multi_query` / `session_compare_unsupported` |
| T6 | 方言 `postgres` | `dialect_not_supported`（生成/宿主均拒绝） |
| T7 | target 缺 `storage.aggregates` 或某 agg 拼写 | 编译失败，无 SQL/manifest；无 fallback |
| T8 | 孪生 manifest 指向不存在基线 / 两孪生共享基线 / 非孪生带 `compare_of` | `PRES-069`，不写 SQL/manifest |
| T9 | 同一 spec 的 session 语句与 build 语句 | 逐字节相等 |
| T10 | 孔的槽位未声明 / 谓词为空 / 替换后仍残留记号 | 拒绝执行（`unreplaced_slot`） |
| T11 | 无授权来源的 `Sra` 填充 | 谓词为 `0 = 1`，结果零行 |
| T12 | `catalog.json` 扫描物理表名/列名 | 零命中（字段名与逻辑实体名除外） |
| T13 | 重复编译，第二次前手改 `SKILL.md` | 文件原样保留，输出报「保留」 |
| T14 | `duration_*` / `median_*` 的槽位清单 | 只有外层孔；无 `visits` 内层记号 |
| T15 | 闭集维度 + 非加性度量 | 不补零；缺行不合成（指针 RFC-0018 §7.2） |
| T16 | 两次相同编译的全部 JSON | 逐字节相同 |

## 17. Open items / residuals

1. **分析轨已有 spec 正文（impl-49）。** 现行法律为
   [spec/12-analytics-track.md](../spec/12-analytics-track.md)；本文 §5–§8 只作决策档案，
   MUST NOT 被引用为与 `spec/12` 并列的第二份法律。定级仍未落定：**不得**宣称
   Level 1/2/3 符合性。
2. **`PRES-040` 仍为 Reserved。** `order` 越界在 SQL 生成期失败（session 报
   `sql_generation_failed`），`limit < 1` 没有 active 门（`types.go:122-123` 的注释是
   声明意图，不是现行实现）。本 RFC 不新增号位，也不声称该门已存在。
3. **`analytics.ir.json` 不进入产物对比。** `RunAnalyticsArtifactCases` 的 `produced`
   map 不含它（D-13 段）。它只作追溯，不参与符合性。
4. **via 的 `ON` 孔缺失。** 当前所有可解析 via 链都被 `PRES-047` 拒绝。若未来给
   `JOIN … ON` 加孔，§5.2 的「必须拒绝」条款须重开，不能静默放宽。
5. **`visits` 内层无行级孔。** 这是 D-41 #4 明确接受的缺口；关闭它需要编译器侧改动。
   本 RFC 只把它写成「不得宣称全覆盖」。
6. **session 程序的快照成本。** 每次调用都重建 BIR→snapshot；D-41 记录的理由是
   「一次性程序没有可继承的世界」。常驻进程是后续部署选项，不改变协议。
7. **`cmd/scc/analytics.go:208-209` 的注释与顺序不完全一致。** 注释说 `PRES-069` 前
   「no artifact written」，但 `analytics.ir.json` 已先写。§6.2 采用准确口径
   （不写 SQL/manifest），未改代码与注释。
8. **reporting 三处冲突**见 §9，均不在本单修。

## 18. Traceability

| 条款 | 主要证据 |
|------|----------|
| §5–§8（已吸收） | [spec/12](../spec/12-analytics-track.md) §3–§6；本表以下各行为其原始证据索引 |
| §5.1 | `internal/analytics/types.go:33-37`；`load.go:38-62`；`validate.go:37-45` |
| §5.2 | `types.go:104-307`；`validate.go:84-308, 439-723` |
| §5.3 | `types.go:39-102, 219-307`；`validate.go:313-437, 671-723` |
| §5.4 | `internal/analytics/sqlgen.go:12-102`；`cmd/scc/analytics.go:334-371`；`internal/pattern` 访问器 |
| §5.5 | `internal/analytics/snapshot.go:288-313`；`compile.go:414-455`；`catalog.go:13-33` |
| §6.1–6.4 | `cmd/scc/analytics.go:162-309`；`sqlgen.go:105-240, 325`；`slots.go:30-75`；`projection.go:1-60`；`skill.go:1-63` |
| §7 | `internal/analytics/session.go:10-435`；`internal/analytics/cmd/scc-analytics-session/main.go:1-60` |
| §8 | `packages/analytics-laravel/src/Support/SlotFiller.php:13-282`；`SlotMode.php:7-23`；`QueryRunner.php:13-243`；`ZeroFiller.php:7-20`；`README.md:149-158` |
| §9 | `CAP-REPORT-ANALYTICS-review.md` §3/§4；`RFC-0018:106, 279, 314`；`spec/04:156`；`templates/{laravel,gin}/target.yaml` 的 median 条目 |
| §4 | `DECISION-JOURNAL.md:1117-1121, 1220-1224, 1245-1248`；D-26 `:933-951` |
