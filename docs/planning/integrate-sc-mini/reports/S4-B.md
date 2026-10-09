# S4 阶段 B 交付报告：RFC-0018 reporting Pattern 代码实现

- **日期**：2026-10-09
- **任务**：[S4-reporting-metrics-breakdown](../tasks/S4-reporting-metrics-breakdown.md) 阶段 B（代码实现，RFC-0018 已于 2026-10-05 获批）
- **分支**：`integrate/sc-mini`；SC 只读、PARENT 冻结，全程未触碰

## 0. 结论速览

- RFC-0018 全部落进代码：Pattern 闭集校验与 CapIR 投影 → v2 lowering（tir2 载体）→ DP L1 授权裁剪检查 + L4 StatsShape/BreakdownShape → laravel/vue v2 模板渲染 stats/breakdown 端点与前端读取。
- 词汇表裁决落地：`storage.aggregates`（双形态：`expr` 可分组表达式 + `query` 整查询，median 仅 query 形态）与 `storage.buckets`（day/week/month/quarter/year × sqlite/mysql 双方言拼写）进 target 词汇表；缺拼写即 build failure，无任何 fallback。
- 双方言 SQL golden 以**编译产物真实 SQL** 在 SQLite 与 MySQL 8（docker）双引擎实跑全绿（26 断言/方言）。
- conformance 新增 `reporting.x6`：27 个 negative_patch 覆盖全部活跃 PAT-RPT 错误码（001–005/007–015/017–028）+ EXPR-PROJ-001。
- T2 行为层新增 `metrics.yaml` 场景：窗口恒等式 `last_week=1 / this_week=2 / recent_14_days=all_time=3`、scope 过滤求和、闭集补零守恒，Docker 实跑全绿并完成证伪。
- 硬闸门：`go build ./...` ✓；`go test -count=1 ./...` 全绿；conformance T0 50/0；wire.x6 51/51；targets.x6 T0 50/0 + T1 4/0 + T2 7/0（含新场景）；reporting.x6 27/27。

## 1. 批次与提交

| 批次 | 内容 | commit |
|---|---|---|
| B1 | reporting registry YAML + Go Expand 重写（闭集校验、CEL 出口、CapIR 投影、EXPRESSION 删除） | `6eb0b77` |
| B2 | v2 lowering：tir2 Metrics/Ranges/Dimensions/Breakdowns 载体与解析 | `ab5b9e9` |
| B3 | DP L1 授权裁剪检查（PAT-RPT-028）+ L4 StatsShape/BreakdownShape（wire 契约） | `6fac8dc` |
| B4 | laravel/vue v2 模板：stats/breakdown 端点方法、路由注册、前端 fetch + stat-bar/breakdown-table | `ff8d58b` |
| B5 | crm 样例 Visit reporting 实体 + 三层 golden 归因重生成 + 双方言 SQL golden 脚本 + CHAR 便携 cast 修复 | `57e04f1`、`4e40f0a` |
| B6 | conformance/extensions/reporting.x6（26 负例 → 27） | `faa0edf`、`2590ac4` |
| B7 | T2 metrics 行为场景 + 场景级 prepare 机制 + 路由遮蔽修复 | `6d33084` |
| B8 | 本报告 + README 检查点（独立 docs commit） | — |

（`2c5b4bd` 为 gofmt 归属提交。）

## 2. agg 支持矩阵

| agg | CapIR→SQL 形态 | stats 端点 | breakdown 端点 | 拼写归属 |
|---|---|---|---|---|
| count | `COUNT(*)` | ✓ | ✓（可分组） | 编译器闭集（三方言同拼写） |
| count_distinct | `COUNT(DISTINCT {column})` | ✓ | ✓ | 编译器闭集 |
| sum / avg / min / max | `COALESCE(AGG({column}), 0)` | ✓ | ✓ | 编译器闭集 |
| median | `query` 整查询形态（窗口函数排序取中位区间） | ✓ | **✗ 显式 build failure** | target `storage.aggregates.median` |

- median 的 `query` 形态携带 `{column}/{table}/{where}` 插槽；`expr` 形态缺席即错，不得 fallback（S3-0 实测 median→`COUNT(*)` 静默错答的反向保证）。
- breakdown 需要**可分组表达式**形态（`GROUP BY _k` 要求 kexpr 可内联）；median 只有整查询形态，故 median breakdown 是能力边界——声明即编译失败，不是运行时空表。
- 分组键拼写 `COALESCE(CAST(gexpr AS CHAR), '')`：`CHAR` 是双方言唯一同名可移植 CAST 目标（SQLite → TEXT affinity；MySQL → 文本 CAST）。`CAST(... AS TEXT)` 在 MySQL 非法（实测验证后修复）。
- boolean 维度 kexpr：`CASE WHEN col THEN 'true' ELSE 'false' END`；NULL 组落在确定性 `''` 键（sc-mini 补零契约）。
- bucket 词汇：`storage.buckets` 持有 day/week/month/quarter/year × sqlite/mysql 十个标签键；quarter 分歧：SQLite `strftime` 算术拼接 `'-Q'`、MySQL `CONCAT(DATE_FORMAT(...,'%Y'),'-Q',QUARTER(...))`。

## 3. 证伪记录（落盘前先证伪）

| # | 主张 | 证伪/实证方式 | 结果 |
|---|---|---|---|
| F1 | `CAST(x AS TEXT)` MySQL 非法、`CHAR` 双方言等价 | sqlite3 CLI + docker mysql:8.0 探针 | MySQL `CAST(5 AS TEXT)` 报错；`CHAR` 双方言返回一致（NULL→`''` 经 COALESCE） |
| F2 | median 窗口拼写双方言语义一致 | docker mysql:8.0 实跑 `[1,2,100,NULL]→2.0`、`[1,2,3,100]→2.5` | 与 SQLite 一致 |
| F3 | 双方言 golden 执行的是产物 SQL 而非词汇复述 | `scripts/reporting-sql-acceptance.sh` 从编译产物 `VisitController.php` 提取 cell SQL 执行 | SQLite 26/26、MySQL 26/26，`PASS` |
| F4 | T2 恒等式断言真的会失败 | 断言故意改 `this_week.visit_count: 999` 重跑 | exit 1，真实值 2；失败响应同时展示窗口/filter 分布与声明一致（this_week deal_total=10 仅含 done 的周一 10 元行、last_week=40 仅含上周日行）——若窗口边界或 scope filter 有错该分布不会出现 |
| F5 | `offset: 1` 方向 | sc-mini `window_bounds_test` 为准 | sc-mini 约定**负值后移**；样例误用 `offset: 1` 生成未来窗口 `[week+7, week+14)`，已改 `offset: -1` 并验证 `[week-7, week)` |

## 4. conformance reporting.x6（B6）

- 双宿主夹具（Customer/Visit 各带完整 reporting 声明；同名 range 逐字段一致供 027 漂移用例反向使用）。27 个 negative_patch，每例只偏离一个声明、钉住一个码。
- 覆盖：PAT-RPT-001–005、007–015、017–028（含 028 的 write_only 聚合字段 L1 裁剪）+ EXPR-PROJ-001。
- **不可为负例者**：
  - `PAT-RPT-WARN-001`（warning 不使编译失败，must-fail 语义的 runner 无法承载；由 pattern 层单测覆盖）；
  - `PAT-RPT-006`（RFC-0018 删除 metric.entity 参数，构造不可达）、`PAT-RPT-016`（host/metric/dimension 单声明点，构造保证）——两码保持 Reserved。

### 发现（B6 执行中）：PAT-RPT-028 状态 drift

codes.go 将 028 标为 `StatusReserved`，但 B3 已交付其实现（`internal/projection/reporting.go` 构造诊断、单测断言 write_only 字段触发）。Reserved 标记是 B1 期占位、B3 落实现时未翻转；`codes_lockstep_test` 只校验「码表 ↔ 代码字面量」的存在性，**不校验 Status 与消费者的一致性**，drift 静默存活。已修复：028 → StatusActive + reporting.x6 补 `rpt.028_l1_pruned_metric_field` 负例（`2590ac4`）。**lockstep 的 Status 盲区登记为工具改进候选**（移交，见 §7）。

## 5. T2 行为场景（B7）

- 机制扩展：`scenarioFile.Prepare`（场景级造数声明）——runner 在 target reset 重跑 prepare 之后、首请求之前执行。特意不做 entry 级 prepare：种子只影响声明它的场景，crud_flow/派生冒烟的计数断言不受污染；runner 仍零工具链字面量。
- `examples/crm/scenarios/metrics.yaml` 断言：
  - 窗口恒等式：`last_week.visit_count=1`、`this_week.visit_count=2`、`recent_14_days.visit_count=3`、`all_time.visit_count=3`；
  - scope 过滤求和：`all_time.deal_total=50`（done 过滤：10+40）；
  - 闭集补零守恒：breakdown-by-status 按 `[planned, done, lost]` 序输出 `1/2/0`，总和 = all_time 行数。
- 锚定设计：上周锚 = 上周日 0 点（`monday-1d`）——任何 weekday 恒落 `(monday-7, monday)` 且距 now < 8 天，滚动 14 天窗口必含三行；固定 `subDays(6)` 会随当天星期漂过周边界（实跑踩中）。
- 时区：锚定与窗口边界读同一只钟（`APP_TIMEZONE`，`.env.example` 默认 UTC），恒等式时区稳定。
- 实跑（docker `scc-acceptance-php:8.4`）：targets.x6 T0 50/0 + T1 4/0 + T2 7/0 全绿。

### 实跑抓到的两个真 bug（已修复）

1. **路由遮蔽**（`6d33084`）：`scc_api.php.jet` 把 reporting 路由注册在 `apiResource` 之后，`GET visits/stats`（2 段）被 `visits/{visit}` 先匹配，进入 `show('stats')` → 404。修复：reporting 路由注册于 apiResource 之前。wire.x6 重跑 51/51 无涟漪。
2. **fillable 丢列**（`6d33084`）：产物模型 `$fillable` 只含声明字段，`Visit::create(['created_at' => ...])` 被静默丢弃、三行全部落到插入时刻（实跑诊断：list 响应三行 created_at 全为 now）。修复：场景 prepare 改 `DB::table()->insert()` 直插。

## 6. 其他发现

1. **EXPR-PROJ-001 severity**：本仓库为 `SeverityError`（`codes.go`），声明即编译失败、永不静默降级（`internal/pattern/reporting.go:340`；lower 层 `KERN-012` 护栏断言 pattern 必须已拦截）。sc-mini 侧无同名码（MET 体系未定义 expression 诊断），无 severity 对照物；「差异」实为 sc-mini 无此码，映射表按新增处理，无需改判。
2. **wire 单一来源下的路由一致性**：reporting 端点路径（`visits/stats`、`visits/breakdowns/{name}`）由 lower（`internal/lower/reporting.go`）派生，同时进入 tir2 端点面（供 wire 检查）与 `ReportingRoutes`（供模板注册路由）。wire 的 route-face 交叉检查（WIRE-001 族）与 stats/breakdown 路由同源——前端 fetch 函数的路径读 wire sources（`StatsFetch.Path`/`BreakdownFetches[].Path`），与后端注册路径出自同一 tir2 载体，两侧无第二声明点；一旦未来 lowering 改路径拼写，wire 检查与前端 client 同步变化，无需人工锁步。
3. **MySQL AVG 整数列的 DECIMAL 文本精度**：CLI 默认 4 位小数（2.6667）。是展示精度 artifact 而非语义分歧；双方言 runner 以 1e-3 容差覆盖并注明。
4. **BIR 无可声明时间字段 → bucket 维度当前不可达**：`allowedFieldTypes` 无 date/datetime/timestamp（系统列 created_at/updated_at 之外），样例的 `visited_at` 字段与 `by_visit_month` bucket 维度被迫撤下（KERN-009）。bucket 词汇（模板 + `BucketExpr`）已就绪并有方言 golden，待 BIR 0.3 增补时间字段类型后可达（§7 移交）。
5. **`date`/`datetime` 词汇条目去留**：样例撤 `visited_at` 后按「无死值」纪律删除（含两个列片段），不预留无消费者的词汇。

## 7. 未完成项 / 移交

| 项 | 去向 |
|---|---|
| CEL→SQL 投影器（expression metric 现显式报错） | S7a |
| median breakdown（需要 query 形态可分组化，或聚合结果二次换算） | 登记能力边界，暂无计划批 |
| BIR 增补可声明时间字段类型（date/datetime），打通 bucket 维度 | BIR 0.3 / S6c |
| `codes_lockstep_test` 增补 Status-vs-消费者一致性校验 | 工具改进候选 |
| reporting 请求面（filters/sort_fields/max_page_size）接 L3 消费 | L3 reporting consumer（00-decisions §4，登记） |
| metrics/breakdown 场景对 quote-to-cash/procurement 的覆盖 | T12b（依赖 S4-B，已满足） |
| cap 对（laravel-cap/vue-cap）reporting 支持 | cap 模板后续批（同 T12a cap 移交惯例） |

## 8. 停止条件核查

- 必读 WT 文档与实跑无矛盾；发现均按「任务外发现」登记，未擅改任务边界外的行为。
- 未触碰「不做」清单（未做HAVING、未做 expression fallback、未改 v1）。
- 无同一失败连续两次未解（路由 404、fillable 丢列均一次定位修复）。
