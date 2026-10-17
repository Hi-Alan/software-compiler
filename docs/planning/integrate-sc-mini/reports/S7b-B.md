# S7b 阶段 B（PHP 第一片）：宿主运行时 `packages/analytics-laravel` —— 交付报告

- **日期**：2026-10-15
- **任务**：[S7b-php-slice1](../tasks/S7b-php-slice1.md) §2–§6 与 §8（**开工令 = D-41**）
- **基线（实测 `git rev-parse HEAD`）**：`a85db8457d63e23f509b5c430fed36adbeeaf0c9`（= 施工单行号锚点 `a85db84`，分支 `integrate/sc-mini`）
- **性质**：**实现批交付报告**。本片创建 `packages/analytics-laravel`（新包，47 文件不含 `vendor/`）。⛔ 本报告不改任何禁改域，⛔ **未提交**（见 §9）。
- **结论强度**：§2–§6 的每条闸门结论均**本轮实跑**（四个脚本 + `vendor/bin/phpunit`，见 §1.3 实跑清单）。凡"倾向 / 未核实 / 转述"已显式标注。**静态阅读得到的结论不写成实测。**

---

## 0. 术语与坐标系（承接 [S7b-A](S7b-A.md)）

S7b-A 的 §0 术语表继续有效（`WT/`=本工作树、`SC/`=参考仓 `sc-mini`、`scc`、`catalog.json`、`analytics.json`、闭集、补零、守恒、`x6`、T0/T1/T2）。本片新增/在用的三个词：

| 术语 | 一句话含义 |
|---|---|
| **`analytics.projection.json`** | 编译期产物（`internal/analytics/projection.go:38-61`）：物理表/列、方言词汇、字段授权、闭集词汇。宿主**只读**它，⛔ 不重跑业务 IR 与 pattern registry（D-36 #4）。 |
| **`analytics.slots.json`** | 编译期产物（`internal/analytics/slots.go:40-75`）：每条查询的行级槽位清单（`token`/`entity`/`alias`/`required`）。记号前缀 `scc_auth_`（`slots.go:30`）。 |
| **槽位填装 / 填 `1 = 1`** | 把语句里的 `:scc_auth_N` 记号替换成"无限制"谓词。committed golden 的 no-op 就是 `1 = 1`（`internal/conformance/value_gate_test.go:343-345` 的 `valueGateFillSlots`；`testdata/agui-e2e/gen_results.py:28` 的 `SLOT_TOKEN` 同形）。 |
| **越权字段** | 请求里出现 catalog 交集之外的字段。**必须拒绝**，⛔ 不得返回空列/null（施工单 §2.2）。 |

---

## 1. 交付物与实跑清单

### 1.1 新增包 `packages/analytics-laravel`（本次唯一新增目录）

```
packages/analytics-laravel/
  composer.json / composer.lock        # psr-4 + extra.laravel.providers；锁复现
  phpunit.xml                          # testsuite → tests
  routes.php                           # GET/POST <prefix>/session-analytics/{catalog,run}
  config/analytics.php                 # artifacts_path / connection / dialect / base_date / prefix / models / user_resolver
  bin/golden-emit.php                  # CLI：以运行时自身填装发射语句（MySQL 门用）
  src/AnalyticsServiceProvider.php     # register(绑 SraServiceProvider + QueryRunner) / boot(mergeConfigFrom→loadRoutesFrom)
  src/Http/Controllers/{Catalog,Run}Controller.php
  src/Exceptions/{Analytics,DialectNotSupported,UnauthorizedField,UncoveredShape,UnreplacedSlot}Exception.php
  src/Support/Artifacts.php            # 四份 JSON + sql/ 的只读装载
  src/Support/QueryRunner.php          # 请求时管线（非单例：每次解析重读投影）
  src/Support/{FieldValidator,WhereExtractor,SlotFiller,SlotMode,WindowBinder,ZeroFiller,SqlBindings,SqlScanner}.php
  tests/（11 个 Test 类 + TestCase + Support/）
  scripts/{mutation-verify.py, analytics-mysql-gate.sh, clean-install-acceptance.sh}
  README.md
```

- **非测试源码行数**（`wc -l src/*.php src/*/*.php`）：**1,314**。
- **⛔ 未复制语料**：PHPUnit 与三个脚本读的都是仓库 committed `conformance/extensions/analytics.x6/**` 与 `internal/conformance/testdata/agui-e2e/{gen_results.py,results.json}`（施工单 §4 末条）。干净目录验收把语料**按仓库相对布局复制为数据**，而非在 `packages/` 里留第二份（§6）。

### 1.2 本片对既有文件的改动（逐条）

| 文件 | 改动 | 为什么 |
|---|---|---|
| （无） | — | 除新增包外，本片**未改任何既有文件**。禁改域（§5）逐一未动。 |

> 说明：`internal/analytics/{compile,sqlgen}.go` 工作区存在**兄弟会话在途的注释改动**（施工单 §行号锚点已声明，D-39 #22）；本片**未触碰**它们，也不依赖其行号。

### 1.3 本轮实跑清单（证据来源）

| 命令 | 结果 | 日志 |
|---|---|---|
| `vendor/bin/phpunit --no-coverage`（容器 `scc-acceptance-php:8.4`，仓库按真实路径挂载） | **OK (56 tests, 490 assertions)** | 终端 |
| `python3 scripts/mutation-verify.py` | **ALL MUTATIONS CAUGHT**（12/12） | `/tmp/s7b-mutation-matrix.log` |
| `bash scripts/analytics-mysql-gate.sh` | **14/16 匹配；2/16 被引擎拒绝；0 不匹配**（退出码 1，BLOCKING） | 终端 |
| `bash scripts/clean-install-acceptance.sh` | **PASS**（干净目录 56 tests 绿 + 9 条路由级执行） | `/tmp/s7b-clean-install.log` |

---

## 2. 六项完成线逐项（D-36 #5）+ 两条宿主规则

D-36 第 5 条逐字（`DECISION-JOURNAL.md:1117`）：

> catalog 返回业务可查询字段与当前主体授权的交集、越权字段被拒绝、补零与守恒、行级槽位、MySQL、median 按真结果验证。
> Go 编译器已经会、但这片 golden 没有覆盖的形状，直接拒绝执行。

下表逐项给**承载该完成线的测试**与**变异/实跑证据**。"先红"证据见 §3。

### 2.1 ① catalog 返回业务可查询字段 ∩ 当前主体授权

- **实现**：`CatalogController` 直接序列化 `catalog.json`（`QueryRunner` 暴露只读 `->catalog`），**不重算**（施工单 §2.1）。
- **闸门**：
  - `CatalogEndpointTest::catalog_returns_the_committed_intersection_verbatim` — 端到端（真 HTTP kernel）响应与 committed `catalog.json` 语义等价。
  - `CatalogEndpointTest::catalog_response_carries_no_table_or_column_names` — **用「应命中」检索断言**响应不含表名/列名（施工单 §6.2 要求，⛔ 不用会被玩具盒 grep 假阴性的裸 `grep`）。
  - `RunEndpointTest::catalog_is_served_end_to_end`、`PrefixConfigurationTest::catalog_is_served_under_the_configured_prefix` — 路由级可达。
- **变异**：**M4**（把 `->catalog` 换成 `->projection`，即让响应携带物理投影）⇒ `catalog_returns_the_committed_intersection_verbatim` 变红（+1 连带）。
- **⛔ 未做**：响应里**没有** `table`/`column`（D-36 #4 违反判据 `:1124`）。

### 2.2 ② 越权字段被拒绝

- **实现**：`FieldValidator` 按 `catalog.json` 的字段交集判定；交集外（含 `write_only`、敏感、role-denied）⇒ 抛 `UnauthorizedFieldException`（**错误，非空列/null**）。
- **闸门**（`FieldAuthorizationTest`，5 条，**正负成对**）：
  - `a_field_outside_the_intersection_is_refused`（负例）
  - `a_write_only_field_outside_the_intersection_is_refused`（负例）
  - `a_field_inside_the_intersection_is_accepted`（正例）
  - `a_query_measure_is_not_a_business_field_and_is_accepted`（正例：度量名不是业务字段，不得误拒）
  - `the_runner_itself_throws_naming_the_field`（拒绝须**点名**该字段）
- **变异**：本项无专属变异；由 M1（涉及度量闭集）与 §3 的连带面共同覆盖。⚠️ **如实说明**：施工单 §2.2 指出此项目前**只有 Go 单测**（`internal/analytics/compile_test.go:118` 等），无 conformance 活闸门；本片在 **PHP 侧**补齐了正负对（这是本片对该缺口的贡献，⛔ 不宣称补齐了 Go 侧 conformance）。

### 2.3 ③ 补零与守恒

- **补零的权威定义（本仓已有，⛔ 不新造）**：闭包载体 `internal/analytics/compile.go:98`（`Keys` = 声明闭集）；enum 值集即闭包 `catalog.go:61`；无界 bucket 无闭包 `validate.go:282`。
- **守恒的权威口径**（`docs/rfcs/RFC-0018-reporting-metrics-breakdown.md:241` §7.3）：
  - `:249` **守恒**：无 filter 的 count，分组各值之和 == summary 同区间值；
  - `:250` **via 守恒**：分组和 == `visit_count`，且分布随 live join 变化；
  - `:239` **只有闭集维度才补零**（全部补零/全部不补都被拒）。
- **🔴 适用前提（照写，⛔ 不放宽）**：守恒恒等式**只对加性聚合成立**（D-41 #3 / S0-3）。
- **闸门**（`ZeroFillAndConservationTest`，8 条）：
  - `closed_set_dimension_zero_fills_additive_measures`（闭集维度补零）
  - `boolean_dimension_zero_fills_both_declared_keys`（boolean 闭包补两枚键）
  - `non_additive_measures_are_never_zero_filled`（**负例**：avg/median 不补零）
  - `a_synthetic_count_distinct_measure_is_never_zero_filled`、`a_synthetic_filtered_measure_is_never_zero_filled`（**负例**：`count_distinct` 与带 filter 度量不补零 —— D-41 #3 原话）
  - `a_group_key_outside_the_declared_closure_is_discarded`（闭包外的分组键被丢弃）
  - `conservation_grouped_counts_equal_the_summary_count`（RFC-0018 §249）
  - `via_conservation_the_distribution_tracks_the_live_join`（RFC-0018 §250）
- **变异**：**M1**（让补零对任何度量都成立，即删掉 D-41 #3 的加性判定）⇒ 三条非加性负例**全红**（+2 连带）。**M1 首跑曾"部分变异"（只绕过 agg 检查、filter 检查仍在）⇒ 未捕获全部三条**；把变异改成绕过整个 `isAdditive` 后才承重（§3 说明）。

### 2.4 ④ 行级槽位

- **槽位产物**：`analytics.slots.json`（`slots.go:40-75`）；记号 `:<name>`，前缀 `scc_auth_`（`slots.go:30`）。
- **实现**：宿主用**编译器给定的别名**（`analytics.json` 的 `table`/`alias`）套一个 Eloquent 查询 → 走 SRA 的 `scopeVisible`/`scopeAbility` 变异 → 抽其 `WHERE` 谓词（施工单 §2.4）。契约 `packages/sra-laravel/src/Contracts/Authorizer.php:37`/`:45`；实现 `SraAuthorizer.php:160`/`:182`；谓词产生 `ScopeCompiler.php:34-56`。
- **无来源 ⇒ `0 = 1`**：复用 `ScopeCompiler.php:51` 的 `whereRaw('0 = 1')`（⛔ 不新造第二种表示）。
- **闸门**（`RowLevelSlotTest`，5 条 + `WindowBinderTest` 2 条）：
  - `every_declared_token_in_every_query_is_replaced`（`slots.json` 每个 token 都能被替换）
  - `a_token_the_manifest_does_not_declare_refuses_execution`（**负例**：未声明记号 ⇒ 拒绝，D-36 #3「记号没被换掉就拒绝执行」）
  - `with_no_authorization_source_the_predicate_is_0_equals_1`（**负例**：无来源 ⇒ `0 = 1`）
  - `a_real_grant_source_replaces_the_token_with_its_predicate`（正例：真来源换入其谓词）
  - `the_exists_subquery_slot_applies_in_the_inner_scope`（`EXISTS` 子查询内层作用域槽位生效）
  - `WindowBinderTest::the_runner_only_binds_tokens_the_statement_references` / `a_declared_param_the_statement_does_not_reference_is_not_bound`
- **变异**：**M2**（未声明 token 返回 `1 = 1` 而非拒绝）、**M3**（忽略授权器恒返回 `1 = 1`）、**M6**（把全部声明参数都绑定）、**M10**（no-op 填 `1 = 0`）、**M11**（`compileWheres` 前导 `where` 关键字不被剥）、**M12**（槽位名跨槽碰撞）——**六条全部被抓**。

### 2.5 ⑤ MySQL

- **方言闭集**：`internal/analytics/sqlgen.go:47-53`（`DialectSQLite` / `DialectMySQL`；`Dialects` 输出序）。本片**只接受 `mysql`**（SQLite 仅测试），其余拒绝（D-36 #2）。
- **闸门**：**新建** `scripts/analytics-mysql-gate.sh`（施工单 §2.5 要求，模型照 `scripts/reporting-sql-acceptance.sh`）。分工：PHP 发射器（noop 填装 + `SqlBindings::toLiteralSql` 字面量化，**不连库**）+ `mysql:8.0` 容器 CLI 执行 committed `sql/<id>.mysql.sql` + 与 `results.json` 逐值比对（DECIMAL 容差 1e-3）。
- **铸造闸门**的发射路径自身有闸门：`GoldenEmitterTest`（4 条）+ `SqlBindingsTest`（6 条，引号/`::`/缺绑定语义）。
- **结论**：14/16 匹配；**2/16 被 MySQL 8 默认 `sql_mode` 拒绝**（**阻塞发现**，见 §4）。

### 2.6 ⑥ median 按真结果验证（+ 未覆盖形状拒绝）

- **判据**：median 必须是**执行**出来的值，不是文本 golden 比对通过的印象（施工单 §2.6）。
- **闸门**（`GoldenValueGateTest`，3 条）：
  - `every_committed_query_executes_to_the_committed_result`（16 条逐值）
  - `median_is_the_executed_value_not_a_text_golden_impression`（median 真执行值 = `15`）
  - `median_shift_detects_a_wrong_window`（**受控对照**：改基期会变红 ⇒ 证明比对承重）
- **槽位填装照抄**：`1 = 1`（`value_gate_test.go:343-345`、`gen_results.py:28`）；承重证明已存在（`value_gate_test.go:659`：未填/填 `1 = 0` 均不匹配）。**MySQL 侧同一份填装**（§4）。
- **未覆盖形状 ⇒ 拒绝**（D-36 #5 尾句，违反判据 `:1125`）：白名单 = `analytics.json` 的 `queries[].id`；不在白名单、SQL 文件缺失、方言非 `mysql` ⇒ 拒绝。
- **闸门**（`DialectAndShapeGateTest`，7 条）：`a_dialect_outside_the_stage_closure_is_refused`、`a_query_id_outside_the_manifest_is_refused`、`a_query_with_sql_but_no_manifest_entry_is_refused`、`a_shape_with_no_manifest_entry_and_no_tokens_is_refused`、`a_missing_sql_file_for_the_dialect_is_refused`、`a_manifest_without_the_configured_dialect_is_refused`、`the_documented_noop_fill_is_the_only_fill_the_golden_uses`。
- **变异**：**M7**（方言闭集放开）、**M8**（跳过 manifest 白名单闸门）——**均被抓**。**M8 首跑未捕获**：所有语料查询都带 token，下游 binding 闸门兜了底 ⇒ 补一条**无 token 的 doctored 语句**（写 `sql/undeclared_shape.sqlite.sql`）**单独隔离 manifest 闸门**后才承重。

---

## 3. 变异矩阵（12 条，全捕获）

`python3 scripts/mutation-verify.py` 对每条变异：打补丁 → 容器内跑套件 → 收集变红测试名 → 还原 → **sha256 校验字节还原**。判据：**预期的每条红测试都被观测到**，且还原成功，且套件非零退出。完整日志 `/tmp/s7b-mutation-matrix.log`。

| ID | 断言的语义 | 期望红 | 实测红 | 结果 |
|---|---|---|---|---|
| M1 | 只有加性度量可补零（D-41 #3） | 3 | 5（+2 连带） | PASS |
| M2 | 未声明 `:scc_auth_` 记号 ⇒ 拒绝 | 1 | 1 | PASS |
| M3 | 无来源 ⇒ `0 = 1`（非 `1 = 1`） | 1 | 6（+5 连带） | PASS |
| M4 | catalog 不得携带物理投影 | 1 | 2（+1 连带） | PASS |
| M5 | month 锚点归一化到月初 | 1 | 1 | PASS |
| M6 | 只绑定语句真正引用的记号 | 1 | 1 | PASS |
| M7 | 方言闭集 = {mysql, sqlite} | 1 | 1 | PASS |
| M8 | 未声明形状 ⇒ 拒绝执行 | 1 | 1 | PASS |
| M9 | 字符串字面量须引号化（MySQL 转义） | 1 | 4（+3 连带） | PASS |
| M10 | golden 的 no-op 填装 = `1 = 1` | 1 | 5（+4 连带） | PASS |
| M11 | `compileWheres` 前导 `where` 须剥离 | 1 | 12（+11 连带） | PASS |
| M12 | 槽位参数名跨语句唯一 | 1 | 2（+1 连带） | PASS |

**结论**：`ALL MUTATIONS CAUGHT`。

**"先红再修"的公开记录**（施工单 §6.1 要求"每项都在改动前先红过"）：

1. **测试先于实现**：本片测试（task #2）先于 `src/`（task #3）编写，故每条闸门起步即红。
2. **两条真实实现缺陷由闸门抓出并当场修**（非测试错）：
   - **`where` 关键字**：`compileWheres` 的契约含前导 `where` 关键字（`Grammar.php:267-269`），抽出谓词后直接拼进语句 ⇒ `... AND where (0 = 1)` 语法错误。修：`WhereExtractor` 剥 `where `（`substr(…, 6)`），**约定变更则抛错**（响亮失败）。M11 是其承重证明。
   - **槽位计数器/索引混淆**：`?`→`:scc_w_N` 的**名字**计数器与 binding 的**本地索引**被我用同一个变量 😅 ⇒ 第二槽第一占位符去找自己第一个 binding 之外的索引。修：分离 `$position`（本地索引）与 `$next`（跨槽唯一名）。M12 承重。
3. **三处 gates 由变异驱动补强**（首跑未捕获 ⇒ 先补闸门再捕获）：M1（变异不完整→补全变异）、M5（基期恰是月首不可分辨→加 `anchors_normalize_a_mid_period_base` 中周期基期测试）、M8（下游闸门兜底→加无 token 的隔离形状测试）。

---

## 4. MySQL 执行闸门结论 —— 一处**阻塞发现**（如实报告，⛔ 不放宽引擎模式）

`bash scripts/analytics-mysql-gate.sh` 在 **MySQL 8 默认 `sql_mode`**（`ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,…`，= 仓库自证的主机配置，`reports/R27c-temporal-runtime-evidence.md`）下执行 committed `sql/<id>.mysql.sql`：

```
  visits_by_status         OK (3 rows)
  scoped_total             OK (1 rows)
  customer_stats           OK (1 rows)
  visits_linked_prior      OK (1 rows)
  per_avg_amount           OK (1 rows)
  duration_decision_days   OK (1 rows)
  duration_by_stage        OK (1 rows)
  median_decision_days     OK (1 rows)
  visits_vs_prev           OK (1 rows)
  visits_vs_prev_prev      OK (1 rows)
  visits_year_ago          OK (1 rows)
  visits_year_ago_prev     OK (1 rows)
  deals_year_ago           OK (1 rows)
  deals_year_ago_prev      OK (1 rows)
  visits_by_priority       REJECTED BY ENGINE under the MySQL 8 default sql_mode
      ERROR 1055 (42000) at line 2: Expression #1 of SELECT list is not in GROUP BY
      clause and contains nonaggregated column 'analytics_gate.visits.is_priority'
      which is not functionally dependent on columns in GROUP BY clause;
      this is incompatible with sql_mode=only_full_group_by
      values under relaxed mode: MATCH
  visits_by_month          REJECTED BY ENGINE under the MySQL 8 default sql_mode
      ERROR 1055 (42000) at line 2: Expression #1 of SELECT list is not in GROUP BY
      clause and contains nonaggregated column 'analytics_gate.visits.visited_on'
      which is not functionally dependent on columns in GROUP BY clause;
      this is incompatible with sql_mode=only_full_group_by
      values under relaxed mode: MATCH

  14/16 executed and matched the committed golden; 2 rejected by the engine; 0 mismatched
  BLOCKING: ... (exit 1)
```

**结论强度与解读**：

- **14/16 在主机配置上执行并逐值匹配 `results.json`**（含 median=15、duration 18.3333 容差内、全部 compare 孪生窗口）。**验收项 7（median 上 MySQL 真结果验证）已绿**。
- **2/16 是真实的形状缺陷，不是本片可修的**：`visits_by_priority`（GROUP BY 裸 `CASE`，SELECT 外包 `COALESCE(CAST(…))`）与 `visits_by_month`（`DATE_FORMAT` 同形）触发 `ERROR 1055`。**在 relaxed `sql_mode` 下两条的值都是 MATCH** ⇒ 是**纯形状**（`ONLY_FULL_GROUP_BY` 可见性问题），**不是算术错**。
- **修复落点均在本片禁改域**：`internal/analytics/sqlgen.go`（SQL 骨架）与 committed `conformance/extensions/analytics.x6/expected/sql/*.mysql.sql`（施工单 §5 ⛔）。⇒ 本片**按纪律报红**，⛔ **未**放宽引擎模式掩盖（脚本明确把"默认模式拒绝"记作 FAILURE，仅**额外**用 relaxed 模式给出精确诊断）。
- **闸门自身纪律**：容器 `sql_mode` 被**读回并校验**（"an unstated mode is session state that can silently differ"）；seed 从 committed `gen_results.py` **import**（⛔ 不复制），表元数从 DDL 现算（⛔ 不硬编码）。
- **待裁决项（给 owner / 后续切片）**：这两条形状缺陷是**编译器产物**问题，须在编译器侧切片修（改 GROUP BY 使其包含 SELECT 的派生表达式，或改写 SELECT），随后重生成 committed golden 与 `results.json`。**本报告不自行决定修法**。

---

## 5. 行级孔声明（D-41 §8 第 4 项 / S0-4 硬要求）

**逐字照写**（施工单 §2.4 末段 + §8 第 4 项）：

> `duration_by_stage`、`duration_decision_days` 与 `median_decision_days` **各声明恰好一个槽位**，位于**外层 `Deal` 关系**上。它们的**内层 `visits` 聚合不携带槽位记号** ⇒ **内层 visits 扫描没有行级孔**。

**取证（committed `analytics.slots.json`，本轮实读）**：

```
duration_by_stage       -> [(':scc_auth_0', 'Deal', 'deals', required=True)]
duration_decision_days  -> [(':scc_auth_0', 'Deal', 'deals', required=True)]
median_decision_days    -> [(':scc_auth_0', 'Deal', 'deals', required=True)]
```

即三条查询各只有**一个** token（`entity=Deal, alias=deals`），**内层 `visits` 聚合无 token**。

**本片据此的处置（D-41 #4 原话）**：这三条**照跑**，槽位填 `1 = 1`（no-op）。

### 5.1 三条硬边界（⛔ 不得越界陈述）

1. **⛔ 不得宣称行级全覆盖**。本片对这三条查询的行级可见性**只覆盖外层 `Deal`**，**内层 `visits` 扫描不受行级谓词约束**。
2. **⛔ 不得在本片加编译器孔**（施工单 §5 禁改域），也**不得整条拒绝**这三条（它们已被 `results.json` 覆盖）。
3. 这是一处**"覆盖不完整"**，⛔ **不是**"未覆盖形状"（施工单 §2.7）⇒ **不适用**白名单拒绝。

此缺口在编译器侧已登记：`tasks/S7b-compiler-slice1.md` §10 缺口 (a)。本片在 `README.md` 的"行级范围"节与本节**同口径**声明。

---

## 6. 干净目录安装验收

`bash scripts/clean-install-acceptance.sh`（施工单 §6.9 / `tasks/S7b-analytics-laravel-runtime.md:68`）：

- **staging**：`mktemp -d` 只装**两个包的源码**（`analytics-laravel` + `sra-laravel`，⛔ 排除 `vendor/` 与缓存，**含** `composer.lock`）+ committed 语料按**仓库相对布局**复制为数据（`conformance/extensions/analytics.x6/**`、`internal/conformance/testdata/agui-e2e/{gen_results.py,results.json}`）⇒ `ANALYTICS_ARTIFACTS_DIR` 覆盖与 `SeedFixture` 的 `dirname×4` 推导**都在干净目录内闭合**。
- **实测**：`staged: 173 files; vendor/ present before install: no`；`composer install`（**从 committed lock**，`sra-laravel` 走 path 软链）成功；**全量套件 OK (56 tests, 490 assertions)**；`--testdox` 列出 **9 条路由级执行**（catalog/run 各端点经真 HTTP kernel 走完路由）：
  ```
  Catalog Endpoint:  ✔ returns the committed intersection verbatim / ✔ carries no table or column names
  Prefix Config:     ✔ Catalog is served under the configured prefix / ✔ Run is served under the configured prefix
  Run Endpoint:      ✔ executes a committed query end to end / ✔ without any grant source denies all rows
                     ✔ refuses an unknown query id / ✔ refuses a request without a query id / ✔ Catalog served end to end
  ```
- **结论**：**PASS**。包可**独立安装、以真实 HTTP 内核启动并执行** catalog/run；⛔ 不挂载 `SC`/`PARENT` 源码，⛔ 无开发机绝对路径 replace。

---

## 7. 已知限制（⛔ 不得在后续文档中当作"已解决"）

1. **MySQL 闸门的分工**：白名单镜像 `scc-acceptance-php:8.4` **无 `pdo_mysql`**（PHP 侧连不了 MySQL）⇒ 闸门用"PHP 发射器（noop 填装 + 字面量化）+ `mysql:8.0` 容器 CLI 执行"的分工。优点：**执行的就是 committed 的 MySQL 语句**；局限：PHP 侧**不经 PDO 连接**验证绑定往返。⇒ 引用本闸门时须连带声明该分工。
2. **§4 的 2/16 形状缺陷未修**（禁改域）⇒ 本片交付**不是**"MySQL 全覆盖"；是"14/16 覆盖 + 2 条精确诊断的阻塞项"。
3. **§5 的三条派生表内层扫描无行级孔**（编译器侧缺口 (a)）⇒ 本片**不宣称行级全覆盖**。
4. **字段授权在 Go conformance 侧仍无活闸门**（施工单 §2.2；本片只在 **PHP 侧**补了正负对）。
5. **本片不含 D-36 #1 的"会话 spec → SQL 专用程序"**（D-41 已裁不进本片）；`run` 端点接受的是**已编译查询 id**（白名单），不是任意会话 spec。⇒ ⛔ 不得把本片 README 的 `run` 读成"会话级任意 spec"。

---

## 8. 未派事项（承接 D-41 §8 五项裁定，⛔ 不进本片）

| # | 未派事项 | 权威 |
|---|---|---|
| 1 | 会话 spec → SQL 程序 | D-41 #1 |
| 2 | 改 `internal/analytics/projection.go`（本片允许多文件读，⛔ 不改投影产物） | D-41 #2 |
| 3 | 为 avg/median/count_distinct/带 filter 的度量定义补零 | D-41 #3 |
| 4 | 在编译器侧补 `visits` 内层行级孔 | D-41 #4（仅声明缺口） |
| 5 | S6a / S6b / T2 批次 | D-41 #5 |

**另见**：target 侧"检测到 `analytics.session.yaml` 时引入本包"（`tasks/S7b-analytics-laravel-runtime.md:54` 第 2 条）**不在本片**（会触碰 `templates/**`，D-39 未放行）⇒ 本片交付**可独立安装、以 testbench 自测**的包；target 接线另立切片。

---

## 9. 交付边界声明

- **新增**：`packages/analytics-laravel/**`（47 文件不含 `vendor/`）+ 本报告 `docs/planning/integrate-sc-mini/reports/S7b-B.md`。
- **改动**：**无既有文件改动**（见 §1.2）。禁改域（施工单 §5：`internal/analytics/**`、`internal/conformance/**`、`templates/**`、`cmd/agui-emit/**`、`targetlayer.go`、`AGENTS*.md`、`sra-laravel` 公开接口）**逐一未动**；⛔ 未删 `viaJumps`、⛔ 未删 `sqlgen.go` 的 `LEFT JOIN` 循环、⛔ 未注册 `KERN-023/024/025`。
- **⛔ 未提交**：本片**未获明确要求提交**（S0-5 纪律）。若后续要提交，须**路径限定**（⛔ 不用 `git add -A`），且**只含** `packages/analytics-laravel/**` 与本报告（+ 进度落盘），⛔ 不夹带工作区里兄弟会话的在途改动。
- **待 owner 裁**：§4 的 2/16 形状缺陷（修复落点在编译器侧）。
