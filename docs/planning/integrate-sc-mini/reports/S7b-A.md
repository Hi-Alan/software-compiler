# S7b 阶段 A：分析运行时 PHP 包 `packages/analytics-laravel` —— 范围报告

- **日期**：2026-10-15
- **任务**：[S7b-analytics-laravel-runtime](../tasks/S7b-analytics-laravel-runtime.md) §阶段 A（5 点）
- **基线（实测 `git rev-parse HEAD`）**：`86dbe01c68e7e5cb3f36e13ef8b8691e2ec6f109`（= 派发基线 `86dbe01`，分支 `integrate/sc-mini`）
- **性质**：**只读范围报告**。本文件是本轮会话**唯一**新增文件；⛔ 未写任何 PHP / Go / 模板，⛔ 未 `git add` / `git commit`，⛔ 未触碰任何在途脏文件。
- **结论强度**：本报告全部依据**静态阅读**（committed 版本 + 参考仓实际文件）。凡"倾向 / 可能 / 未核实"均已显式标注；**未读**的包不猜。

---

## 0. 术语表（给不记得本项目历史的人）

本报告首次出现即在此展开，后文不再重复：

| 术语 | 一句话含义 |
|---|---|
| **`SC/`** | 参考仓 `/Users/edo/Projects/sc-mini`（Go，analyzer/session-analytics 的**行为参考**）。跨仓引用一律写清 `SC/` 或 `WT/`。 |
| **`WT/`** | 本工作树 `/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`（父项目 SoftwareCompiler 的集成分支）。 |
| **`scc`** | 本项目的编译器 CLI（`cmd/scc`）。`scc analytics <app> -o out` 是分析轨的编译命令。 |
| **`catalog.json`** | **编译期**产出的"授权后可查询字段表 + `analysis.yaml` 闭集词汇 + 本应用 reporting 指标投影"，交给 agent / 运行时读（WT，S7a-2b 交付）。 |
| **`analytics.json`** | **编译期**产出的查询 manifest（列集 / 参数 / 零填充闭集 / order / limit）。**WT 与 SC 的 `analytics.json` 是两个不同 schema**（见 §5.2）。 |
| **`analysis.yaml`** | 会话级分析 spec，每次请求才出现（LLM 或人工写）。 |
| **会话级 spec** | 指"每次请求独立写一份 `analysis.yaml`"，与"编译期固定声明"相对；这正是 S7b 的成本核心。 |
| **闭集 (closed set)** | 枚举式取值域，如 `agg ∈ {count,count_distinct,sum,avg,median,min,max}`、`bucket ∈ {day,week,month,quarter,year}`。 |
| **补零 / 零填充 (zero-fill)** | 结果里出现一个"空档"时补一行 0，使"这一行 0"与"这行不存在"可区分。 |
| **守恒** | 补零后的总计须等于未补零的结果（T2 场景验收项）。 |
| **`ps:*`** | presentation spec 的键族（父项目页面/列声明），S7b 的授权交集只与它**无关地被并列**（`catalog` 的字段面独立于 PS 消费集合）。 |
| **`x6`** | 本项目 conformance 扩展的命名后缀（如 `analytics.x6`）；扩展是一组"输入→期望"的闸门。 |
| **T0/T1/T2** | conformance 三档：T0=编译器产物文本、T1=目标静态检查、T2=行为运行。 |
| **S7a / S7a-2a / S7a-2b** | 已交付的前序批次：`scc analytics` + 词汇共用 + `analytics.x6`（S7a）；SQL 双方言 + `analytics.json`（S7a-2a）；`catalog.json` + 字段表（R22）+ `SKILL.md` once 策略（R64）。 |
| **`sra-laravel`** | 父项目既有 PHP 包 `WT/packages/sra-laravel`，是 S7b 的**形态参照**（纯 PHP、composer 库、ServiceProvider、PHPUnit）。 |
| **O3 / WIRE-014** | 授权侧诊断码线与消费者（见 `R64-o3-wire014-reverify.md`）；本报告仅在安全面提及。 |

---

## 1. 我读了什么（自证清单）

以下为**本轮实读**的文件（路径 + 行号区间）。未列出的文件我未读，其结论不进入本报告。

### 1.1 任务与兄弟报告（`WT/`）
- `docs/planning/integrate-sc-mini/tasks/S7b-analytics-laravel-runtime.md`（全文 76 行）
- `docs/planning/integrate-sc-mini/reports/S7a-1.md`（全文 236 行）
- `docs/planning/integrate-sc-mini/reports/S7a-2a.md`（全文 496 行）
- `docs/planning/integrate-sc-mini/reports/R22-s7a2b-catalog.md`（全文 135 行）
- `docs/planning/integrate-sc-mini/reports/R64-s7a2b-skill-once.md`（全文 265 行）

### 1.2 参考实现（`SC/`，Go）
- `sessionanalytics/catalog.go:1-53`、`extract.go:1-47`、`run.go:1-159`、`run_test.go:1-100`
- `analyticsexec/bound.go:1-63`、`bucket.go:1-66`、`contract.go:1-79`、`embed.go:1-23`、`run.go:1-254`、`zerofill.go:1-114`、`exec_test.go:1-72`
- `internal/analyticshost/catalog.go:1-63`、`vocabulary.go:1-32`、`metrics_projection.go:1-110`、`bundle.go:1-118`
- `internal/pass/analytics.go:1-598`、`analytics_session.go:1-133`、`analytics_run.go:1-84`、`analytics_publish.go:1-130`、`analytics_skill.go:1-75`
- `internal/render/pipeline/context_metrics.go:84-117`（`aggExpr` / `aggInner` —— **静默 fallback 位置**）、`analytics.go:255-290`（median duration 特判）
- `docs/agent-analytics.md`（全文 203 行，"远程部署"节 :132-149）
- `templates/gin/overlays/go.mod.tmpl:1-20`、`session_analytics.go.tmpl:1-80`、`session_analytics_host.go.tmpl:1-19`、`analyticspub.go.tmpl:1-72`、`analyticspub_test.go.tmpl:1-63`
- `templates/sql/target.yaml:1-60`、`templates/sql/overlays/query.sql.tmpl:1-47`、`templates/sql/overlays/registry.yaml:1-4`
- `templates/agent/analytics-skill.md.tmpl:1-50`
- `examples/agent-analytics/analysis.yaml:1-369`（26 authored query + 1 twin）、`examples/agent-analytics/golden/**`（清单见 §6.1）、`examples/agent-analytics/golden/sql/median_decision_days_this_month.sql:1-18`

### 1.3 本仓分析轨（`WT/`，Go）—— S7b 的实现底座
- `internal/analytics/sqlgen.go:1-270`（`SQLVocabulary` 接口 :62-101、`SQLParam` :130-146、`SQLColumn` :173-197、`SQLQuery` :200-246、`SQLManifest` :249-257、`GenerateSQL` :306-340、`build` :555-600）
- `internal/analytics/catalog.go:1-230`（`Catalog` :47-57、`CatalogField` :63-74、`SpecVocabulary` :79-96、`BuildCatalog` :160-201、`specVocabulary` :204-220）
- `internal/analytics/validate.go:440-529`（agg 规则 :446-470、duration 规则 :490-529）
- `internal/pattern/vocabulary.go:1-111`（`ReportAggs` :35、`ReportBuckets` :52、`MaxViaDepth` :68 等 accessor）
- `templates/laravel/target.yaml:70-200`（**方言词汇表**：`storage.aggregates` :93-111、`key_cast` :122-124、`buckets` :134-149、`link` :164-167、`per_avg` :188-191）

### 1.4 形态参照与仓内事实（`WT/`）
- `packages/README.md:1-13`、`packages/sra-laravel/composer.json:1-38`、`src/SraServiceProvider.php:1-44`、`config/sra.php:1-8`、`tests/TestCase.php:1-30`、`README.md:1-60`
- 结构性清点（`ls` / `wc -l` / `find`，见 §8 来源表）：`WT/internal/analytics/*`、`WT/conformance/extensions/analytics.x6/expected/**`、`WT/packages/**`、`SC/sessionanalytics/*`、`SC/analyticsexec/*`、`SC/patterns/registry/**`、`SC/templates/sql/**`

---

## 2. 点 1：职责三分（编译期可预先算好 / 请求时必须执行 / 可删除）

划分依据：**该职责的输入是否依赖"每次请求才出现的东西"**。只依赖 `business.ir.yaml` + pattern registry + target 词汇表的，可预先算好；依赖会话 `analysis.yaml` 或运行时 DB 的，必须请求时执行。

### 2.1 ① 编译期可以预先算好（⇒ 进 `catalog.json` 或新增 bundle）

| 职责 | 现有物证 | 为什么归这一类 |
|---|---|---|
| **闭集词汇**（agg / period / bucket / filter op / order / compare_kind / require_link_kind / spec version） | `WT/internal/analytics/catalog.go:79-96`（`SpecVocabulary`）+ `:204-220`（读 `pattern` accessor） | 取值域是**编译器自己的常量**，与请求无关；`S7a-1` 已把它收敛到**单一来源**（`internal/pattern/vocabulary.go`）。 |
| **字段表（授权后）** | `catalog.go:47-74`（`Catalog.Fields` / `CatalogField{Entity,Field,Type,Target,Enum,Basis}`）+ `:174-197`（按 `FieldVisibilityOf` 过滤） | 是「BIR + registry Expand/LowerBackend + 主体授权」的函数，三者都在编译期已知；按 **subject** 分叉后可预先投影。 |
| **方言片段（存储词汇）** | `WT/templates/laravel/target.yaml:93-111`（`aggregates`，含 `median` 整查询式）、`:122-124`（`key_cast` sqlite/mysql）、`:134-149`（`buckets` 5×2）、`:164-167`（`link`）、`:188-191`（`per_avg`）；接口在 `internal/analytics/sqlgen.go:62-101` | 每种引擎**怎么拼**一个聚合/桶/键转换是 target 的静态声明，不随 spec 变。**注意**：它目前住在 `templates/*/target.yaml`（编译期读入），**尚未**进入 `catalog.json`。 |
| **物理 schema 投影**（entity→table、field→column、via 链 join 图） | `internal/analytics/snapshot.go`（`Snapshot`，被 `catalog.go:181` 用作授权判定）、`internal/analytics/compile.go` 的 `Table`/`Column` 解析 | ⚠️ **当前 `catalog.json` 故意不含**（`catalog.go:24-33` 的"泄漏规则"：只列可查询字段、连列名都不出）。但物理名是 SQL 组装的**必需输入**且与 spec 无关 ⇒ 应作为**独立服务端产物**预计算（见 §5.1、§5.3）。 |
| **`analytics.json` 的列/参/闭集/order/limit 形态** | `sqlgen.go:200-257`（`SQLQuery`） | 对**已声明**的查询是编译期产物；对**会话级任意 spec** 则不可预先算好 ⇒ 见下节。 |

> **归类理由（一句话）**：这些量的**输入集**（BIR、registry、target 词汇、主体）在编译结束时已完全确定，且**不随请求变化**；预先算好可让运行时只做"查表 + 组装"，把跨语言表面缩到最小。

### 2.2 ② 请求时必须执行

| 职责 | 现有物证（SC 侧 = 参考行为） | 为什么必须请求时执行 |
|---|---|---|
| **spec 校验**（字段/枚举/闭集/形状合法性） | `SC/internal/pass/analytics_run.go:44-84`（`RunAnalytics` 装配：load→validate→expand→lower→`analytics.Validate`）；WT 对应 `internal/analytics/validate.go`（703 行） | 会话 spec 每次不同，越界必须在**这次请求**拒绝（任务书 §背景：编译期不调模型、越界编译期报错）。 |
| **SQL 组装**（spec → 方言 SQL 文本） | `SC/sessionanalytics/run.go:88-124`（`RunAnalytics`：`pass.RunAnalytics`→`RenderAnalytics`→`NewRunner`）；`SC/internal/render/pipeline/analytics.go` + `templates/sql/overlays/query.sql.tmpl:1-47` | 语句的形状（SELECT/GROUP BY/JOIN/EXISTS 子查询）取决于 spec 的 query 组合。 |
| **bound 求值**（window.period/offset → `:from`/`:to` 日期） | `SC/analyticsexec/bound.go:9-63`（`EvalBound` / `BindParams`，本地日历算术） | 依赖**执行时刻的服务器本地时钟** `now`（任务书 §背景："窗口锚点为服务器本地时区"）。 |
| **执行**（跑 SQL、读回行） | `SC/analyticsexec/run.go:79-196`（`RunDB`/`runSQL`） | 依赖运行时 DB 句柄与数据。 |
| **补零 / 零填充**（enum 闭集 + bucket 键补全） | `SC/analyticsexec/zerofill.go:1-114`（`zeroFillEnum`/`zeroFillBucket`）+ `bucket.go:8-25`（`deriveBucketKeys`） | 依赖本次执行的**结果行**（观测到哪些键、缺哪些键）与窗口两端。 |
| **列集断言 + 数值归一化** | `SC/analyticsexec/run.go:211-254`（`assertColumns`/`mergeRows`/`normalizeRows`） | 依赖执行结果。 |
| **`compare` 孪生 / `duration` / `per` 的形状落定** | `internal/analytics/sqlgen.go:555-600`（`build`：per/duration 拥有整条语句；`:582-599` 的 fail-closed 拒绝） | 这些形状只在 spec 声明时才存在 ⇒ 请求时才知道要不要拼。 |

### 2.3 ③ 可以删除

| 可删除项 | 现有物证 | 为什么可删 |
|---|---|---|
| **请求时重新 load BIR + registry 并重跑 Expand/LowerBackend** | `SC/sessionanalytics/run.go:89-93`（每次请求 `pass.RunAnalytics` 重跑 `Expand`/`LowerBackend`）；`SC/sessionanalytics/extract.go:12-47`（每次请求把 BIR/registry/SQL target 物化到临时目录） | 这些是 spec-**无关**的编译期工作（§2.1）；预先物化成 schema/词汇 bundle 后，请求时无需重跑，也无需临时目录。 |
| **`MaterializeAssets` 的临时目录拷贝** | `SC/sessionanalytics/extract.go:12-47` + `run.go:74-86`（把 spec 写临时文件）、`:128-138`（`RunFromEmbed` 临时目录） | 是"把编译器当运行时要用的资产打包"这一实现的副产品；PHP 方案不含编译器进程内跑，故整块消失。 |
| **`go.mod.tmpl` 的本地源码 `replace`** | `SC/templates/gin/overlays/go.mod.tmpl:15-19`（`replace github.com/edo/sc-mini => {{ .SCMiniReplace }}`）+ `SC/internal/pass/analytics_session.go:54-91`（算相对路径 `rel`） | 任务书 §阶段 A 第 4 条**明令禁止**依赖开发机源码绝对路径或本地 replace ⇒ 该机制在新方案中**删除**（替代见 §5.3）。 |
| **AG-UI 事件发射** | 任务书 §不做第 1 条（保留在 `cmd/agui-emit`） | 任务书显式排除。 |
| **多数据库方言（本期）** | 任务书 §不做第 2 条（先 MySQL，SQLite 仅测试） | 任务书显式收窄；`SC/templates/sql/target.yaml` 只有 SQLite 一档（实测单方言）。 |
| **SC 的 `aggInner` 默认兜底** | `SC/internal/render/pipeline/context_metrics.go:100-117`（`default: return "COUNT(*)"`） | **不是简单删除，而是必须以 fail-closed 取代**（见 §2.4）。 |

### 2.4 一个必须点名的发现：SC 的静默 fallback 与 WT 的 fail-closed 是两种语义

- **SC 侧有静默兜底**：`SC/internal/render/pipeline/context_metrics.go:88-117` 的 `aggInner` 枚举了 `count/count_distinct/sum/avg/min/max`，**没有 `median`**，且 `default: return "COUNT(*)"`。而 `median` 只在 duration 分支被特判（`SC/internal/render/pipeline/analytics.go:263-276`）。⇒ 一个**非 duration 的 `median` measure（或任何未枚举 agg）会被静默拼成 `COUNT(*)`**，产出一个"回答了另一个问题、却看起来健康"的数字。这正是任务书 §验收「不继承参考实现的静默 fallback」所指。
- **WT 侧是 fail-closed**：`WT/internal/analytics/sqlgen.go:62-101` 的 `SQLVocabulary.AggregateExpr/AggregateQuery` 契约明写"A missing entry … is an error"，`:98-100` 明写"a build failure rather than a silent fallback"。
- **对 S7b 的直接要求**：PHP 侧**不得**移植 `default → COUNT(*)`；任何闭集外的 agg / 无法降级的 median 形状必须**报错拒绝**。§6.4 给出专门防漂移用例。
- **未核实**：SC 的 `internal/analytics/validate.go` 是否允许"非 duration 的 median"通过校验（我只读到 `SC/internal/analytics/validate.go:550` 一行提到 median，在 duration 语境）。若 SC 校验本就不放行，则 fallback 虽在代码里却不可达；若放行，则它是**可达的真实静默降级**。**两种情形下 PHP 都必须 fail-closed**，故此未核实项不改变结论。

---

## 3. 点 2：三方案比较（逐维 + 可量化）

⚠️ **口径声明（任务书逐字警告）**：**行数仅作规模输入，不能证明 PHP 重实现可行**。下表的行数一律标"实测计数"（`wc -l`）或"推断"，**不得**把行数当可行性结论。判定基于**六维**（依赖闭包 / 语义覆盖 / 跨语言漂移 / 部署复杂度 / 安全面 / 测试成本）。

### 3.1 六维对照表

| 维度 | ① PHP 重实现请求时部分 | ② 运行时调用 `scc` 二进制 | ③ 只支持预编译查询 |
|---|---|---|---|
| **完整依赖闭包** | `php ^8.2` + `illuminate/{contracts,database,support}` + YAML 解析器（如 `symfony/yaml`）+ `ext-pdo`（+ `ext-pdo_mysql`）；**无 Go、无二进制**。~4 composer 包 + 2 扩展。 | `scc` 二进制（实测 `SC/scc` = **6,843,618 B ≈ 6.84 MB**，单平台）+ 资产包（BIR 1 + `patterns/registry` **11 文件** + SQL target **3 文件**）；需按 OS/arch 分发；无 PHP 侧编译依赖。 | 静态资产三件套：`analytics.json` + `sql/<id>.<dialect>.sql` + `catalog.json`；PHP 只读。 |
| **语义覆盖** | **全**（若连同 §5.3 的 bundle 一并落地）；需覆盖 17 个已降级形状（见 §6.1 的 17 个 query 名）。 | **全**（二进制即参考实现本身）。 | **下降**：丢失"会话级任意 spec"这一任务书核心能力；`run` 退化为"按 query id + 参数"。 |
| **跨语言漂移风险** | **高**。第二份实现面 ≈（WT `internal/analytics` 非测试 **4,435 行**的请求时子集）+（SC `analyticsexec` 非测试 **599 行**）；**推断**约 2.5k–3.5k 行（因需剔除纯编译期部分：catalog/skill/snapshot 的授权投影）。漂移仅由 §6 的 golden 兜底。 | **低**（同一份代码）。新缝在 PHP↔CLI 的 **JSON 线格式**与**版本匹配**（非语义漂移）。 | **最低**（SQL 不在 PHP 生成）。但 bound 求值 + 补零仍需 PHP ⇒ **小面漂移**（`bound.go` 63 行 + `zerofill.go` 114 行 + `bucket.go` 66 行的等价）。 |
| **部署复杂度** | **最简**：`composer install`（库路径安装，见 §5.3）。 | **中**：跨平台二进制 + 资产包 + 进程沙箱；需发布流水线（多 arch 构建 + 校验和）。 | **最简**：静态资产随应用部署。 |
| **安全面** | **新表面最大**：PHP 必须自行保证 ①所有值走绑定、绝不内联（`SC/analyticsexec/run.go:163-169` 的 `sql.Named` 语义）②query id 安全（对照 WT `sqlgen.go:284-294` 的 `safeQueryID`）③禁止字段拒绝（对照 WT `validate.go:382-396` 的 `refuseAuthField`）④**无 `default` fallback**。任一处漏写 = fail-open。 | **中**：进程 spawn 注入面（spec 必须走 **stdin**，⛔ 不得经 argv）、超时 / 资源上限 / stderr 解析；二进制与资产完整性。 | **最小**：语句固定，PHP 不含 SQL 生成。 |
| **测试成本** | **最高**：需 PHPUnit 复刻 §6 的全部用例（≥53：27 SQL + 25 负例 + N 结果行 + 2 fail-closed）+ 逐条跨语言比对。 | **中**：集成测试"喂 spec → 断言 JSON"；PHP 侧无 SQL 逻辑测试；golden 仍用于 CLI 回归。 | **最低**：只需 bound/补零的单测 + 查询 id 的路由测试。 |

### 3.2 哪些数字是实测、哪些是推断

- **实测计数**（`wc -l` / `ls`，本机）：`SC/scc` 字节数、`SC/patterns/registry` 11 文件、`SC/templates/sql` 3 文件、SC runtime 858 行（非测试）、SC runtime 1,030 行（含测试，与任务书 §背景的 1030 一致）、WT `internal/analytics` 4,435 行（非测试）、`SC/analyticsexec` 599 行（非测试）、golden 用例计数（§6.1）。
- **推断**（非实测）：①"请求时子集 ≈ 2.5k–3.5k 行"、②/③的"PHP 侧行数"、部署复杂度评级、安全面评级——均为**基于静态阅读的规模估计**，**不构成可行性证明**。

### 3.3 逐方案的一句话理由

- **① 可行但有条件**：能把"编译器"整块从运行时移出（会话级 spec 只做"查表 + 组装"），代价是**第二份实现**的漂移面，必须由 fail-closed 移植 + golden 兜底。
- **② 漂移最小但引入新缝**：语义零漂移，代价是**跨平台二进制分发**与**进程边界**；任务书 §阶段 A 第 4 条已预告"若推荐调用二进制 ⇒ 明确发行、进程错误处理、版本兼容策略"。
- **③ 与任务书冲突**：任务书 §阶段 B 明确要求 `POST <prefix>/session-analytics/run` 接受会话级 spec 且 T2 场景验证补零/守恒/越权拒绝 ⇒ ③ **降低能力**，不满足任务目标的字面要求。

---

## 4. 点 3：推荐方案 + PHP 包公开接口

### 4.1 推荐：**方案 ①（PHP 重实现请求时部分）**，附两个硬条件

**主要理由（≤2 条）**：
1. **与 owner 的既定决定一致且不引入二进制分发**：任务书 §背景"分析运行时做成一个 PHP 包，形态参照 `packages/sra-laravel`"；`sra-laravel` 是**纯 PHP composer 库**（`composer.json:6-11`，`require` 只有 `php` + 3 个 `illuminate/*`），无二进制。方案 ① 保持同一形态；方案 ② 需新增"按平台分发二进制"的运维面。
2. **请求时语义面被 §2.1 的预计算压缩**：一旦把**闭集词汇**（已在 `catalog.json`）与**物理 schema 投影**（§5.3 新增 bundle）预计算，PHP 请求时只剩"spec 校验 + SQL 组装 + bound + 执行 + 补零"，**且该面有 golden 兜底**（§6）。

**两个硬条件（不满足则降级为方案 ②）**：
- **H1｜fail-closed 移植**：PHP 的聚合解析**不得**有 `default` 分支；未知 agg / 无法降级的 median 形状必须报错（对标 `WT/internal/analytics/sqlgen.go:62-101`，⛔ 不得对标 `SC/internal/render/pipeline/context_metrics.go:114-116`）。
- **H2｜新增编译期 schema bundle**：`catalog.json` **不足以**支撑 SQL 组装（它按设计**不含**表名/列名，`WT/internal/analytics/catalog.go:24-33,63-74`）。必须新增一个**服务端专用**产物（暂名 `analytics.schema.json` / "resolved projection bundle"），承载 entity→table、field→column、via/join 图、target 方言词汇（`templates/laravel/target.yaml:93-191` 的等价物），并带版本戳（§5.2）。

> **决策点（给 owner）**：若你更看重"零语义漂移"而接受"跨平台二进制 + 进程边界"，则选 **②**；此时需补 `scc` 的"会话编译"子命令（参考 `SC/cmd/analytics-host/*`，实测 311 行）与发行/版本策略。**这是本任务最大的一个范围决策**，本报告倾向 ①，但强度限于静态阅读。

### 4.2 PHP 包公开接口（推荐方案形态）

包名建议 `software-compiler/analytics-laravel`，命名空间 `SoftwareCompiler\AnalyticsLaravel\`（对齐 `sra-laravel` 的 `SoftwareCompiler\SraLaravel\`，`composer.json:20-22`）。

#### （a）catalog 端点

```
GET {prefix}/session-analytics/catalog?include=fields,spec_vocabulary,metrics
```
- **形态**：响应对齐 WT 的 `catalog.json` 投影（`internal/analytics/catalog.go:47-96`）：`{app, subject, fields[], spec_vocabulary{...}, metrics[]}`；`include` 逗号分隔、缺省全开（对照 SC `analyticshost/bundle.go:44-62` 的 `ParseInclude` / `DefaultInclude`）。
- **方法**：`CatalogController::__invoke(Request): JsonResponse`；内部调 `AnalyticsCatalog::forSubject(string $subject): array`。
- **授权交集**：字段表须按**当前主体**过滤（独立于 `ps:*` 消费集合；对照 `catalog.go:174-197` 的 `FieldVisibilityOf`）。
- **可选项**：沿用 SC 的分段 `*_hash`（`SC/internal/analyticshost/bundle.go:68-75` 的 `HashSection` / `ApplyInclude`）便于 agent 控制 token——**WT `catalog.json` 当前无 hash 字段**（`catalog.go:47-57`），若需要须在编译期一并投影。

#### （b）run 端点

```
POST {prefix}/session-analytics/run
Content-Type: text/yaml | application/yaml
body = 完整 analysis.yaml
```
- **形态**：成功 `{ "<queryId>": [ {列: 值}, ... ] }`（对照 SC `analyticsexec/run.go:124-161` 的 `RunQueries` 返回形状）；编译失败 `{ "error": "compile", "diagnostics": [...] }`（对照 SC `templates/gin/overlays/session_analytics.go.tmpl:55-66`，HTTP 422）。
- **方法**：`RunController::__invoke(Request): JsonResponse`；内部 `AnalyticsRunner::run(string $specYaml, CarbonImmutable $now): array`。
- **body 上限**：沿用 `AnalyticsSession.MaxBodyBytes` 的守卫语义（对照 SC `session_analytics.go.tmpl:35-47`：`LimitReader` + 413）。
- **越权拒绝**：字段级/行级授权拒绝须是**错误**而非静默裁剪（对照 `analytics-api` 的 `refuseAuthField` 语义，`WT/internal/analytics/validate.go:382-396`）。

#### （c）配置项（逐项给方法与形态）

配置文件 `config/analytics.php`（对齐 `sra-laravel/config/sra.php:1-8` 的极简风格）：

| 配置键 | 形态 | 语义 / 默认 | 出处 |
|---|---|---|---|
| `prefix` | `string` | 路由前缀，默认 `api`（⇒ `/api/session-analytics/...`）。 | 对照 BIR `api_prefix`（`SC/docs/agent-analytics.md:139`；`internal/pass/analytics_session.go:70` 的 `TrimSuffix(be.App.APIPrefix, "/")`） |
| `schema_path` | `string` | §4.1-H2 的 schema bundle 路径。 | **新增**（WT 无对应物） |
| `catalog_path` | `string` | `catalog.json` 路径。 | 对照 `internal/analytics/catalog.go:44` 产物 |
| `dialect` | `string` | `mysql`（默认）或 `sqlite`（测试）。 | 任务书 §不做第 2 条；`sqlgen.go:46-52` 的 `Dialects` |
| `max_body_bytes` | `int` | 请求体上限，默认取 bundle 里的 `MaxBodyBytes`。 | `internal/pass/analytics_session.go:88` |
| `timezone` | `string` | 窗口锚点时区；缺省用应用时区（服务器本地）。 | `SC/analyticsexec/bound.go:15-31`（`now.Location()`） |
| `authorization.gate` | `callable\|class-string` | 注入主体解析/字段授权钩子；缺省 = 拒绝所有（fail-closed）。 | 对照 `sra-laravel` 的 `Authorizer` 契约（`src/Contracts/Authorizer.php`）+ `SraServiceProvider.php:16-31` |
| `register_gate_before` | `bool` | 是否挂 Gate（对齐 sra 的同名键，`config/sra.php:6`）。 | `packages/sra-laravel/config/sra.php:6` |

**ServiceProvider**：`AnalyticsServiceProvider extends Illuminate\Support\ServiceProvider`，`register()` 绑定单例 `AnalyticsCatalog` / `AnalyticsRunner`（对照 `SraServiceProvider.php:14-32`），`boot()` 合并 config + 注册路由（对照 `SraServiceProvider.php:34-44`）。

---

## 5. 点 4：依赖图 / 版本协议 / 部署清单

### 5.1 请求时 `spec → SQL` 依赖图

```
POST run(analysis.yaml)
  │
  ├─(1) YAML 解析 → spec { version, app, queries[] }
  │
  ├─(2) 校验 spec  [依赖：闭集词汇 ← catalog.json/bundle；字段表 ← bundle]
  │        · 版本 ∈ SupportedVersions        · agg ∈ SpecVocabulary.agg
  │        · 实体/字段 ∈ bundle 的可查询字段表 · 越权字段 ⇒ 拒绝（fail-closed）
  │        · 形状规则（dimension 0/1、window.all 不带 offset、duration 仅 avg|median …）
  │        失败 ⇒ HTTP 422 + diagnostics（不产 SQL）
  │
  ├─(3) IR 投影  [依赖：物理 schema ← bundle]  ← §4.1-H2 的关键
  │        entity→table；date_field→date_column；dimension→column(+via 链 join/bucket)
  │        measure→column(+filter/duration/per)；requires→EXISTS 子查询；compare→孪生
  │
  ├─(4) window → Bound  [依赖：请求时刻 now + 时区]
  │        from = anchor(now) + offset；to = anchor(now) + offset+period   （SC bound.go:9-63）
  │
  ├─(5) SQL 组装  [依赖：方言词汇 ← bundle/target vocabulary]
  │        SELECT/FROM/JOIN/WHERE/GROUP BY/ORDER BY/LIMIT（结构词）+ 方言片段（聚合/桶/键转换）
  │        所有值 ⇒ 绑定参数，绝不内联
  │
  ├─(6) 执行  [依赖：DB 句柄]   PDO prepare/execute（绑定 from/to/p0…）
  │
  ├─(7) 列集断言（结果列 == manifest columns）
  │
  ├─(8) 补零  [依赖：结果行 + 声明闭集]
  │        enum 闭集（catalog 的 field.enum）+ bucket 键派生（SC bucket.go:8-25）
  │
  └─(9) 归一化（float→int 等）→ { queryId: rows }
```

**关键结论**：步骤 (3)/(5) 需要**物理 schema 与方言词汇**，而 `catalog.json` **按设计不含**（`WT/internal/analytics/catalog.go:24-33`：只列可查询字段、连列名都不出，以防泄漏禁止字段）。⇒ **H2 的 bundle 是方案 ① 的必需前置**；否则 PHP 无法组装 SQL，只能退回"重跑编译器"（即方案 ②）。

### 5.2 catalog / schema 版本协议

现状（实测）：
- `catalog.json`（WT）：`Catalog{app, subject, fields[], spec_vocabulary{version[], ...}, metrics[]}`（`catalog.go:47-96`）——**无** schema 版本戳、**无**内容 hash。
- `analytics.json`（WT）：`SQLManifest{app, spec_version, subject, dialects[], queries[], rejected_fields[]}`（`sqlgen.go:249-257`）——有 `spec_version`，**无** schema/bundle 版本。
- SC 侧 catalog：`FilteredCatalog` 带 `catalog_hash` / `*_hash`（`SC/internal/analyticshost/bundle.go:77-118`）；SC `analytics.json`（=运行时 `Contract`）**无**版本字段（`SC/analyticsexec/contract.go:12-15`）。

**协议建议（新增，非现状）**：
1. **`spec_version`**：沿用现有 `SupportedVersions`（`catalog.go:81` 的 `SpecVocabulary.Version`）。PHP 在 (2) 校验请求 `version` 属该集合。
2. **`schema_version`（新增，整数单调或 semver）**：写进 H2 的 bundle 与 `catalog.json`。PHP 包声明它**支持**的 `schema_version` 集合；不匹配 ⇒ **拒绝**（fail-closed，而非"尽力而为"）。
3. **`target_vocabulary_hash`（新增）**：对 `templates/laravel/target.yaml:93-191` 的方言词汇取 hash，随 bundle 走；PHP 对 bundle 内词汇做完整性校验。
4. **`catalog_hash`（建议补齐）**：WT 的 `catalog.json` 目前无 hash；若要 agent 侧 token 控制（SC 已有），需在编译期一并投影（`SC/internal/analyticshost/bundle.go:68-118` 可作形态参照）。
5. **downgrade 规则**：`schema_version` 不匹配时，`run` 与 `catalog` 都必须**拒绝**并给出可操作诊断；⛔ 不得回退到"读旧字段"。

### 5.3 部署资产与可复现安装清单（⛔ 禁止开发机绝对路径 / 本地 replace）

**明确删除的现状机制**（任务书 §阶段 A 第 4 条）：`SC/templates/gin/overlays/go.mod.tmpl:15-19` 的 `replace github.com/edo/sc-mini => {{ .SCMiniReplace }}`，其相对路径由 `SC/internal/pass/analytics_session.go:54-91` 现算（依赖开发机目录布局）。**方案 ① 全程无 Go / 无 replace，该机制自然消失。**

**方案 ① 安装清单（可复现）**：

```jsonc
// composer.json（包自身）
{
  "name": "software-compiler/analytics-laravel",
  "require": {
    "php": "^8.2",
    "illuminate/contracts": "^11.0|^12.0",
    "illuminate/database":  "^11.0|^12.0",
    "illuminate/support":   "^11.0|^12.0",
    "symfony/yaml":         "^7.0"          // YAML 解析（对应 SC 的 gopkg.in/yaml.v3）
  },
  "require-dev": {
    "orchestra/testbench": "^9.0|^10.0",
    "phpunit/phpunit":     "^11.0"
  },
  "ext-*": ["pdo", "pdo_mysql"],             // 运行 MySQL；SQLite 仅测试
  "autoload": { "psr-4": { "SoftwareCompiler\\AnalyticsLaravel\\": "src/" } }
}
```
> 依赖形态逐项对齐 `packages/sra-laravel/composer.json:6-15`（`php ^8.2` + 3 个 `illuminate/*` + dev 的 `orchestra/testbench` / `phpunit`）；`symfony/yaml` 与 `ext-*` 为**新增**（sra-laravel 不需要）。

**运行时资产（由 `scc analytics` 编译期产出，随应用部署）**：
1. `catalog.json`（已存在，`internal/analytics/catalog.go`）
2. `analytics.schema.json`（**新增**，§4.1-H2：物理 schema + 方言词汇 + `schema_version`）
3. 可选：`analytics.json` 若 run 也支持按 id 跑预编译查询

**安装步骤（干净目录可重建，实测口径见 §8）**：
```bash
# 1) 安装包（库路径或私有索引；⛔ 不用 ../.. 绝对路径 replace）
composer require software-compiler/analytics-laravel
# 2) 发布配置
php artisan vendor:publish --tag=analytics-config
# 3) 生成/拷贝资产（开发者机器上跑 scc，产物进版本库或制品库）
#    ⛔ 交付物不含 sc-mini 源码路径；bundle 是自包含 JSON
```
> 与现状的对照：`packages/README.md:12` 明确"包尚未发布到 Packagist；请用 monorepo path 安装"。**交付时**该 path 方式仅限**本仓开发**；任务书 §阶段 B 验收要求"在不挂载 SC/PARENT 源码的干净目录中安装、启动并执行" ⇒ 交付清单必须**不含** `../../packages/sra-laravel` 式的相对路径依赖（或仅将其明确标注为"开发用 path"，与交付物分离）。

### 5.4 若最终选方案 ②（调用二进制）——发行 / 进程错误 / 版本兼容策略

（任务书 §阶段 A 第 4 条要求"若推荐调用二进制 ⇒ 明确 …"；本报告**倾向 ①**，但为完整性给出 ② 的策略骨架。）

- **发行**：`scc` 单二进制按 `{darwin,linux}×{amd64,arm64}` 构建，附 SHA-256；随包发布到制品库（非 Packagist）。资产（BIR + registry 11 文件 + SQL target 3 文件，或等价 bundle）与二进制**同版本号**打包。
- **进程错误处理**：spec 经 **stdin** 传入（⛔ 不走 argv）；设硬超时与内存上限；区分"编译失败（422 + 诊断）"与"进程崩溃/超时（500）"；stderr 仅作日志、JSON 走 stdout。
- **版本兼容**：二进制版本与 `schema_version` / `catalog_hash` 绑定；PHP 侧校验握手版本，不匹配即拒绝。
- **参考起点**：`SC/cmd/analytics-host/*`（实测 311 行）已有 `catalog` / `compile` / `exec` 三个子命令，可作为"会话编译"子命令的形态参照（`SC/docs/agent-analytics.md:180-191`）。

---

## 6. 点 5：跨语言 golden 抽取方案

### 6.1 语料来源与计数（**实测**，路径均已确认真实存在）

| 源 | 路径（真伪已核实） | 内容 | 计数（实测） |
|---|---|---|---|
| **A** | `SC/examples/agent-analytics/golden/sql/` | 每 query 一条 SQL（**仅 SQLite 一档**） | **27** 个 `.sql` |
| **B** | `SC/examples/agent-analytics/golden/analytics.json` | 运行时 `Contract`：27 query 的 columns/params/rows 骨架 | **27** query（文件 1,179 行） |
| **C** | `SC/examples/agent-analytics/golden/analytics.ir.json` | 编译 IR（含 table/column 解析结果） | 1 文件（31,370 B） |
| **D** | `SC/examples/agent-analytics/golden/events/` | **仅 3 个 query** 的结果行（NDJSON） | **3** 文件（`visits_by_state` / `visits_total` / `dual_query_pair`） |
| **E** | `SC/examples/agent-analytics/acceptance/` | 负例 spec（期望诊断码） | **25** 个 `.yaml` |
| **F** | `WT/conformance/extensions/analytics.x6/expected/` | **17 query × 2 方言** SQL + `analytics.json` + `catalog.json` + `SKILL.md` | **37** 文件（34 sql + 3） |
| **G** | `SC/sessionanalytics/run_test.go` / `SC/analyticsexec/exec_test.go` | Go 行为测试：`TestRunAnalysis_visitsTotal`（1）、`TestVisitsByStateGolden`（3 行闭集）、`TestBindParamsLastMonth`（bounds） | 3 个 test 函数 |

> **⚠️ 如实报告一处与任务书措辞的差异**：任务书 §阶段 A 第 5 条说从 `SC/examples/agent-analytics/golden` 抽"输入 spec + 数据 → SQL + 结果行"。该路径**确实存在**，但其中**结果行只覆盖 3 个 query**（源 D 的 `events/*.ndjson`），多数 golden **只有 SQL、没有结果行**（结果行来自 `run.sh` 运行时的 mini-crm 夹具，非 golden 目录）。⇒ 结果行用例需**另行补齐**（见 §6.3）。这一点**不改变**抽取可行性，但改变了结果行金标的来源。

### 6.2 建议的共享用例格式

单一 NDJSON / JSON 目录，两侧（Go conformance 与 PHPUnit）读同一份：

```jsonc
{
  "id": "visits_by_state",
  "spec": "<analysis.yaml 正文>",
  "seed": "<建表 + 插入行的 SQL>",          // 结果行用例才需要
  "now": "2026-03-15T12:00:00+08:00",     // 固定锚点（回归用）
  "expect": {
    "sql": { "sqlite": "<规范化后 SQL>", "mysql": "<规范化后 SQL>" },
    "rows": [ { "state": "planned", "visit_count": 2 }, ... ],
    "diagnostic": "PRES-036"               // 负例才需要；与 rows 互斥
  }
}
```

### 6.3 用例计数（目标 ⩾ 53）

| 组 | 来源 | 数量 | 断言对象 |
|---|---|---|---|
| SQL 阳性（SC 单方言） | A | 27 | 规范化 SQL |
| SQL 阳性（WT 双方言） | F | 17 × 2 = 34 | 规范化 SQL（两方言） |
| 负例（期望诊断码） | E（+ WT `analytics.x6` 的 97 条 negative_patch 可作补充） | 25 | 诊断码集合 |
| 结果行 | D（3）+ G（2）+ **新补**（median / 补零 / 守恒各若干） | ≥ 8 | rows |
| **fail-closed 防漂移** | §6.4 | 2 | 必须报错（非降级） |

### 6.4 规范化规则（两侧必须逐字一致）

1. **空白折叠**：连续空白/换行 → 单空格；去首尾空白。
2. **大小写折叠**（关键字与函数名）：`SELECT`/`select` 视为相同；**但**列别名与字符串字面量**保留原大小写**。
3. **去终止分号**（`SC/analyticsexec/run.go:164` 既已 `TrimSuffix(";")`，规范化沿用）。
4. **参数占位符保留**：`:from` / `:to` / `:p0` / `:k_true` / `:k_false` 原样保留（不替换为值 —— 值是绑定的，规范化后**本就不该出现**）。
5. **不内联值**：规范化后若文本里出现 `'...'` 形式的声明值 ⇒ 视为**失败**（对照 WT `TestEveryValueIsBoundNotInlined`，`S7a-2a.md:341-345`）。
6. **双方言分别比较**：`sqlite` 与 `mysql` 两份都入 golden；**不做**"两方言应逐字节相同"的假设（对照 `S7a-2a.md:259-271`：`CAST(… AS TEXT)` vs `CAST(… AS CHAR)`）。
7. **结果行比较**：列序无关、数值按整型比较（对照 `SC/analyticsexec/run.go:238-254` 的 `normalizeRows` 把 `float64(整值)` 折回 `int64`）。

### 6.5 专门防 `median` 类静默 fallback 的用例（任务书 §验收硬要求）

| 用例 | 输入 | 期望 | 防的是什么 |
|---|---|---|---|
| **M1** | `measures: [{name: m, agg: median, field: amount}]`（**无 `duration`**） | **报错**（诊断码，非静默） | SC `aggInner` 的 `default → COUNT(*)`（`SC/internal/render/pipeline/context_metrics.go:114-116`）。SC 会静默产出 `COUNT(*)`；PHP 必须拒绝。 |
| **M2** | `agg: median` + `duration`（合法形状） | 结果行 == 真中位数（偶数行取两中值平均） | 验证 median 真被降级（对照 `templates/laravel/target.yaml:106-111` 的整查询式；golden `median_decision_days_this_month.sql:1-18` 目前是**旧 OFFSET 式**） |
| **M3** | 闭集外 agg 字面量（如 `agg: median_garbage`） | **报错** | 断言无 `default` 分支吞掉未知值 |
| **M4** | `agg: median` 出现在**多 measure** 的 query 里 | **报错**（`PRES-066` 类，`sqlgen.go:588-599`） | 防"只降级 per/median 而静默丢弃兄弟列" |

> 说明：M1/M3/M4 的期望是**拒绝**，与 §2.4 的 fail-closed 结论一致；M2 是唯一"正例"，用于证明 median **真的实现了**（而非"全部拒绝"也算通过）。

---

## 7. 「未核实 / 无法核实」

1. **SC `internal/analytics/validate.go` 是否放行"非 duration 的 median"** —— 我只读到 `SC/internal/analytics/validate.go:550`（duration 语境）一行含 median；**未通读该文件**。⇒ `aggInner` 的 `default → COUNT(*)` 是否**可达**（真实触发）**未核实**。**两种情形下 PHP 都须 fail-closed**，故不影响结论。
2. **WT `internal/analytics/sqlgen.go` 第 270 行之后的 `AggregateExpr/AggregateQuery` 具体实现**（median 整查询式的实际拼写、`buildDuration` 细节）**未逐行读**；本报告只用其**接口契约**（:62-101）与 `build` 的分派结构（:555-600）。
3. **`SC/internal/pattern/*` 的闭集定义值**（哪些 agg/bucket 枚举）**未读全**；全量取值以 WT `internal/pattern/vocabulary.go` accessor 为准（已读 :35-68）。
4. **`SC/templates/sql/target.yaml:1-60` 之后的方言细节**（link / per / date_diff 拼写）**未读完**；WT 侧的对应物（`templates/laravel/target.yaml:93-191`）已读。
5. **`R64-o3-wire014-reverify.md` 未读**（任务书标注"若涉及 O3 消费者"才读；本报告的安全面只引用其存在，不引用其结论）。
6. **`WT` 侧 `analytics.x6` 的 T0 计数 134** 系**转述**自 `R64-s7a2b-skill-once.md:149-161`，我**未实跑** conformance。
7. **方案 ①/②/③ 的 PHP 侧行数与部署/安全评级** 为**推断**，非实测。
8. **SC `scc` 二进制能否"会话编译"**（是否存在现成子命令）—— `SC/cmd/` 实测有 `scc`/`agui-emit`/`analytics-host` 三者；`scc` 是否含 session 子命令**未核实**（`analytics-host` 是独立 CLI，非 `scc` 子命令）。

---

## 8. 「可量化的估计」的来源表（实测 vs 推断）

| 数字 | 值 | 来源 | 类型 |
|---|---|---|---|
| 基线 SHA | `86dbe01c…` | `git rev-parse HEAD` | 实测 |
| SC runtime 非测试 | 858 行 | `wc -l`（sessionanalytics 259 + analyticsexec 599） | 实测 |
| SC runtime 含测试 | **1,030** 行 | `wc -l`（+ run_test 100 + exec_test 72） | 实测（与任务书 §背景一致） |
| SC `analyticsexec` 非测试 | 599 行 | `wc -l` | 实测 |
| WT `internal/analytics` 非测试 | **4,435** 行 | `wc -l` | 实测 |
| WT `internal/pattern/vocabulary.go` | 111 行 | `wc -l` | 实测 |
| WT `cmd/scc/analytics.go` | 333 行 | `wc -l` | 实测 |
| SC 二进制 `scc` | 6,843,618 B | `ls -la` | 实测 |
| SC `patterns/registry` | 11 文件 | `find … \| wc -l` | 实测 |
| SC `templates/sql` | 3 文件 | `find … \| wc -l` | 实测 |
| SC golden SQL | 27 | `ls \| wc -l` | 实测 |
| SC golden 结果行覆盖 | 3 query | `ls events/` | 实测 |
| SC acceptance 负例 | 25 | `ls \| wc -l` | 实测 |
| WT `analytics.x6` golden | 37 文件（17 query×2 方言 + 3） | `find … \| wc -l` | 实测 |
| 闭集 agg / bucket / dialect | 7 / 5 / 2 | `internal/bir/types.go:395`（转述 SC）+ `target.yaml:93-149` + `sqlgen.go:46-52` | 实测（SC 常量转述） |
| ① 请求时子集行数 | ≈2.5k–3.5k | 由 858 + 4,435 裁剪推算 | **推断** |
| ② 多平台二进制数 | 4（{darwin,linux}×{amd64,arm64}） | 平台组合 | **推断** |
| golden 目标用例数 | ≥53 | §6.3 求和 | 设计目标（非实测） |
| WT `analytics.x6` T0 = 134 | 134 | `R64-s7a2b-skill-once.md:149-161` | **转述** |

---

## 9. 交付边界声明

- 本文件是本轮会话**唯一**新增/修改的文件（`docs/planning/integrate-sc-mini/reports/S7b-A.md`）。
- ⛔ 未写 PHP / Go / 模板 / 配置；⛔ 未 `git add` / `git commit`；⛔ 未新建 `packages/**`。
- ⛔ 未读、未碰：`internal/conformance/targetlayer.go`、`AGENTS.md`、`AGENTS-03-engineering-discipline.md`、`.workbuddy/**`、`docs/rfcs/RFC-0021*.md`、`DECISION-JOURNAL.md`、`gap.md`、`PROGRESS.md`、`reports/DECISION-R63-owner-packet.md`。
- **本报告写完即停下等人审**（任务书 §阶段 A 末句）。
