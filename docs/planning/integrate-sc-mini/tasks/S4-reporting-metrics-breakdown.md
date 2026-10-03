# S4：升级 reporting Pattern，承载 Metrics、Ranges、Dimensions、Breakdowns

- **依赖**：RFC 部分只依赖 S0-adr，可以提前写；代码部分依赖 S3c、T12a（SQL golden 与 T2 机制）
- **性质**：先写 RFC（**写完停下等人审**），获批后再写代码
- **规模**：L

## 背景

按 §4、§5 决策：不在 BIR 里加 metrics 块，而是升级父项目 `reporting` Pattern。现状如下：

- 它是 `proposal-draft`；
- `MetricCap.Expression` 是一段自由 DSL；
- `Reporting` 在 CapIR 下游零消费。

sc-mini 有度量口径、窗口偏移、补零、守恒及 stat-bar/breakdown 的参考实现，但不能视为闭集全部正确：2026-10-03 实测合法 median metric 编译为 COUNT(*)。迁移须按语义独立验收。

## 必读

- `../00-decisions.md` §4、§5，以及 §8 中 blocks 的部分
- `WT/patterns/registry/reporting.yaml`、`WT/internal/pattern/reporting.go`（如果存在）、`WT/internal/capir/types.go` 中的 `ReportCapabilities / MetricCap / DimensionCap`
- `WT/docs/RFC-0XXX-data-projection-interface.md` 第 163–175 行：`PRES-PROJ-005` 的预留语义
- `SC/internal/bir/types.go`：`Metrics / Metric / Range / Dimension / Breakdown`
- `SC/internal/bir/validate_measure.go`、`agg_rule.go`、`via_chain.go`：dimension 的 via 链
- `SC/internal/pass/lower_kinetics.go`、`SC/internal/render/pipeline/context_metrics.go`、`stats_query_utc_test.go`、`window_bounds_test.go`
- `SC/templates/gin/overlays/metrics.go.tmpl`、`SC/templates/vue3/overlays/stats.ts.tmpl`
- `SC/examples/mini-crm/run.sh` 的 step 6、6.5、7.5：业务语义断言，T2 的迁移来源
- 阶段 B 必读 `reports/S2a.md` 及 `../code-mapping.md`；阶段 A 若 S2a 尚未完成，仅写映射确认议题，批准代码阶段前必须引用最终表

## 阶段 A：RFC（`WT/docs/rfcs/RFC-0016-reporting-metrics-breakdown.md`，编号以 README 中的下一个可用号为准）

必须裁决以下问题：

1. `metrics` 的结构 `{name, agg, field, date_field, unit, filter}`：
   - `agg` 闭集为 count、count_distinct、sum、avg、median、min、max；
   - median 在 MySQL、PostgreSQL、SQLite 三种方言上分别如何拼写。拼写放在 target 的 `storage` 词汇里，还是放在编译器的闭集函数里？给出判据。
2. `ranges`：calendar 与 rolling 两种，以及 `period / window_days / offset`。一个 stat-bar 跨多个实体时，同名 range 必须定义一致，否则报诊断（推荐方案）。拒绝"应用级 range 词汇"的理由也要写清。
3. `dimensions`：`via` 的深度上限（与 S6c 的 ViaChain 一致，暂定 4，只允许 many-to-one）、`bucket` 闭集，删除 `data_type`。
4. `breakdowns: [{name, metric, group_by}]`：只能引用同一宿主上的 metric 和 dimension。补零规则：只有闭集维度才补零。守恒恒等式（各分组之和等于总量）作为 T2 场景。
5. 删除自由 DSL `expression` 后的迁移：如果现有样例或文档用到它，逐一列出改写方案。
6. 诊断码：`PRES-PROJ-005` 按预留语义使用；其余码按 S2a 映射表。
7. 与 DP 的关系：
   - 聚合字段被字段授权裁掉时报诊断（L1）；
   - `filters / sort_fields / max_page_size` 归 L3；
   - stats 和 breakdown 的数据源路由归 L4，补全 S3c 留下的 `StatsShape`。

8. 诊断码命名空间：引用并确认 S2a 的 `MET-* → PAT-RPT-*` 映射；有调整时同步唯一映射表，禁止另建编号体系。

RFC 写完后**停下等人审**。

## 阶段 B：代码（RFC 获批后）

1. 修改 reporting 的 registry YAML、Go Expand、CapIR 类型，提供新结构；同时删除 `Expression`。
2. v2 lowering：从 reporting CapIR 产出 `tir.Metrics` 和 `tir.Breakdown`（`GroupColumn / Bucket / ViaJoin / RuntimeSet`）。
3. DP：
   - L1 做授权检查；
   - L4 产出 stats 和 breakdown 的 Source 与 StatsShape cells。
4. v2 模板：
   - laravel：生成 metrics 和 breakdown 的端点，SQL 方言走 S3b 的机制；
   - vue：stat-bar 和 breakdown-table 读 L4。
5. 在 `examples/crm`，或另建一个与 sc-mini mini-crm 语义等价的样例里，声明至少 3 个 metric、2 个 range、1 个 breakdown。
6. T0 负例：迁移 sc-mini 的 step 7.5，以及所有 `MET-*` 新码。
7. T2 场景：迁移 sc-mini 的 step 6（6 个区间 × 5 个度量的口径与窗口偏移）和 step 6.5（补零与守恒）。时区固定为 UTC，测试数据用固定时间注入，不依赖 `now()`。

## 不做

- 分析轨（S7a）。
- 跨实体的 metric 表达式。
- 自由 DSL 的兼容层。

## 验收

- 阶段 A：RFC 覆盖上面 8 个问题，每个问题都给出"决定 + 理由 + 拒绝的方案"。
- 阶段 B：
  - `rg -n "Expression" WT/internal/capir/types.go` 中不再出现 MetricCap 的 Expression。
  - 每个 agg 在内嵌 metrics、breakdown 和后续分析轨分别有支持矩阵及结果用例；未支持明确报错，不得 fallback。median 在 [1, 2, 100]、[1, 2, 3, 100] 上分别为 2、2.5，并覆盖 NULL/空集/重复值及 count_distinct。不能只以产物变化证明语义正确。
  - SQL 方言 golden（T1）至少覆盖 SQLite 和 MySQL。
  - T2 中度量与补零守恒场景在 laravel v2 产物上通过；故意改错一个期望值，对应场景必须失败。
  - conformance 全绿。

## 交付物

- RFC、代码、`reports/S4-A.md`、`reports/S4-B.md`
