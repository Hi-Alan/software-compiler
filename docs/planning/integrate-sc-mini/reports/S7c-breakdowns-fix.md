# S7c 追加批：breakdowns/by_customer_level 500 的根因修复与覆盖闭合

- **日期**：2026-10-10
- **性质**：缺陷修复，不是新能力。产物在 `GET /visits/breakdowns/by_customer_level` 返回 500；根因在编译器侧的查询组合，与 target 无关（laravel 与 gin 同样中招）。
- **原始记录**：[`reports/S7c.md`](S7c.md) §6.1（列了三条主张，其中第 3 条经核实**不成立**，见 §6）

---

## 1. S7c 的三条主张与本批的裁定

| # | 主张 | 裁定 | 依据 |
| --- | --- | --- | --- |
| 1 | 范围谓词的 `created_at` 未限定表别名，维度带 JOIN 时歧义 → 500 | **成立**（主因，已修） | SQLite 报 `ambiguous column name: created_at`；MySQL 8 报 `ERROR 1052`；两个 target 的端点修复前实跑均为 500，见 §3 |
| 2 | `CAST(... AS CHAR)` 是 MySQL 拼写，方言泄漏进编译器侧产物 | **成立**（约束违例，已修；不是 500 的成因） | 原 `internal/render/v2/context_reporting.go` 把 `COALESCE(CAST(分组表达式 AS CHAR), '')` 写死在 Go 里。SQLite 恰好接受 `CHAR`（TEXT affinity），所以它不产生运行时故障，但它正是 D-target 那条红线本身 |
| 3 | `status IN (?)` 只绑一个占位符，多值过滤被压成单值 | **不成立** | 见 §6：占位符数与绑定数都跟随 `len(Values)`；观测到的单个 `?` 来自样例的单值声明 `{ op: one_of, values: [done] }` |

---

## 2. 负例先行：修复前必须红

按 README §4.4，先写必然失败的用例并确认其为红，然后再动代码。

### 2.1 Go 层四个用例

新增 `internal/render/v2/context_reporting_join_test.go`：

| 用例 | 断言 |
| --- | --- |
| `TestBreakdownQueryOverJoinQualifiesItsColumns` | via 维度生成的 GROUP BY 查询中，`created_at`、`status`、`amount` 的每一处出现都必须带所属关系前缀 |
| `TestStatsQueryQualifiesItsColumns` | 同一不变量施加于 stats 单元（它与 breakdown 共用同一个谓词组装 helper） |
| `TestComposerSpellsNoSQLTypeName` | `context_reporting.go` 内不得出现 ` AS CHAR`、` AS TEXT`、`CAST(` |
| `TestEveryReportingTargetDeclaresTheKeyCast` | 声明了 `storage.aggregates` 的每个后端 target 都必须给出 `storage.key_cast` 的两个方言臂 |

修复前输出（节选）：

```
--- FAIL: TestBreakdownQueryOverJoinQualifiesItsColumns
    via breakdown names "created_at" without the relation that owns it:
      ['range' => 'this_month', 'sql' => 'SELECT COALESCE(CAST(customer.level AS CHAR), \'\') AS _k,
       COALESCE(SUM(amount), 0) AS _v FROM orders LEFT JOIN customers AS customer
       ON orders.customer_id = customer.id WHERE created_at >= ? AND created_at < ?
       AND status IN (?) GROUP BY _k']
--- FAIL: TestStatsQueryQualifiesItsColumns
--- FAIL: TestComposerSpellsNoSQLTypeName
    context_reporting.go still spells the SQL type name " AS CHAR"
    context_reporting.go still spells the SQL type name "CAST("
--- FAIL: TestEveryReportingTargetDeclaresTheKeyCast
    target laravel declares aggregates but not both arms of storage.key_cast (sqlite "", mysql "")
    target laravel-cap declares aggregates but not both arms of storage.key_cast (sqlite "", mysql "")
    target gin declares aggregates but not both arms of storage.key_cast (sqlite "", mysql "")
```

修复后四个全绿。

### 2.2 真实运行时（修复前）

**gin / SQLite**（`examples/crm` 编译产物，`go run . -addr 127.0.0.1:18081`）：

```
GET /api/visits/breakdowns/by_customer_level
  HTTP 500  {"code":"reporting_failed","message":"breakdown query this_week:
             SQL logic error: ambiguous column name: created_at (1)"}
GET /api/visits/breakdowns/by_status
  HTTP 200   ← 同一实体、不带 JOIN 的维度正常
```

**MySQL 8**（容器 `mysql:8.0`，`--pull=never`；按真实 crm 迁移建的两张表都含 `created_at`）：

```
ERROR 1052 (23000) at line 1: Column 'created_at' in where clause is ambiguous
```

同一份 SQL 文本在两个引擎上都被拒绝执行，坐实了 §1 第 1 条。

---

## 3. 修复内容

### 3.1 根因：查询组合层写裸列名（不在模板里加别名绕过）

`context_reporting.go` 自己组装 FROM 子句（含 via 链贡献的 LEFT JOIN），却用裸列名写谓词：窗口列、聚合对象列、metric scope 的列全都属于宿主表，一旦 JOIN 出现，这些名字就同时属于两张表。这是同一个 composer 的行为，不是模板的疏漏，所以改在这一层：

```go
func reportingColumn(relation, column string) string { return relation + "." + column }
```

落点：

- `reportingWhereParts` 新增 `relation` 形参：窗口谓词与全部 scope 谓词都带宿主表前缀；
- `reportingFilterSQL` 同上；
- `reportingStatsSQL` 的 expr 形态与 query 形态（median）都改用 `reportingColumn(table, m.Column)` 替换 `{column}`；
- `reportingBreakdownView` 的聚合表达式与分组表达式同样处理。

分组列的归属有一条**已存在的 TIR 契约**为依据（`internal/tir2/reporting.go` 的 `Breakdown.GroupColumn` 注释，以及 `internal/lower/reporting.go` 的 `lowerViaChain`）：via 链落下时 lowering 已经给它打上最后一条 JOIN 的别名前缀，而它也是唯一会带着 `Joins` 到达此处的形状。据此：

```go
groupColumn := reportingColumn(rep.Table, bd.GroupColumn)
if len(bd.Joins) > 0 {
    groupColumn = bd.GroupColumn // lowering 已把它归属到最后一条 JOIN 的别名
}
```

依据是 IR 文档里写明的不变量，不是在 Go 里嗅探「字符串里有没有点」。

### 3.2 方言拼写归 target 词汇表

- `internal/render/v2/target.go`：`StorageDesc` 新增 `key_cast` 双方言条目与 `KeyCastExpr(dialect)` 访问器；抽出 `dialectSpelling` 辅助，`BucketExpr` 改为走它（既有错误消息逐字未变）。缺一个方言臂即 build failure，不静默退回另一支的拼写。
- 三个 target（`templates/laravel.v2`、`templates/laravel-cap.v2`、`templates/gin.v2`）的 `target.v2.yaml` 各自声明：

```yaml
storage:
  key_cast:
    sqlite: "COALESCE(CAST({expr} AS TEXT), '')"
    mysql:  "COALESCE(CAST({expr} AS CHAR), '')"
```

后果（不是副作用，而是这条约束应有的样子）：**每个引擎用自己的类型名**。laravel 产物因此对每个 breakdown 区域都发出 driver switch（`$driver === 'mysql' ? ... : ...`）；gin 只发 sqlite 臂，与 `storage.buckets` 的既有处理保持一致。**`internal/**` 里不再有任何一个 SQL 类型名。**

### 3.3 修复后的产物（laravel，sqlite 臂）

```sql
SELECT COALESCE(CAST(customer.level AS TEXT), '') AS _k, COALESCE(SUM(visits.amount), 0) AS _v
FROM visits LEFT JOIN customers AS customer ON visits.customer_id = customer.id
WHERE visits.created_at >= ? AND visits.created_at < ? AND visits.status IN (?)
GROUP BY _k
```

---

## 4. 双方言 + 双 target 实测（修复后）

| 层 | 结果 |
| --- | --- |
| gin / SQLite 端点 | `GET /api/visits/breakdowns/by_customer_level` → **HTTP 200**（原 500） |
| gin / SQLite 数值 | 造数 4 行（done: 10+5+7，lost: 99）：by_customer_level 得 `vip=15 / normal=7`，stats 得 `deal_total=22`，15+7=22 守恒 |
| laravel / SQLite 端点（容器 `scc-acceptance-php:8.4`） | **HTTP 200**，`[normal, vip]` 闭集补零；同一造数下同样得 `vip=15 / normal=7`，与 `deal_total=22` 守恒 |
| laravel 的 mysql 臂确实被选中 | 该镜像没有 `pdo_mysql`；首次按 mysql 连接执行时抛出的正是 mysql 臂的 SQL（`AS CHAR`），因此 driver switch 不是装饰 |
| MySQL 8 实跑 | 同一份 JOIN SQL 返回 `vip 15 / normal 7`，与 SQLite 逐值一致 |
| 双方言 SQL golden | `scripts/reporting-sql-acceptance.sh` 在 SQLite 与 MySQL 8 上全 PASS（含新增的 JOIN 断言，见 §7.2） |

---

## 5. 变更文件清单

| 文件 | 改动 |
| --- | --- |
| `internal/render/v2/context_reporting.go` | 新增 `reportingColumn`；`reportingWhereParts`/`reportingFilterSQL` 增加 `relation` 并全部加前缀；stats 与 breakdown 两处的聚合表达式、分组表达式同处理；key cast 改为查词汇表 |
| `internal/render/v2/target.go` | `StorageDesc.KeyCast` + `KeyCastExpr(dialect)` + `dialectSpelling` 抽出（`BucketExpr` 复用，消息不变） |
| `internal/render/v2/context_reporting_test.go` | 既有三条 SQL 断言更新为带前缀形态（归因：composer 不变量，非语义变更） |
| `internal/render/v2/context_reporting_join_test.go` | **新增**：4 个负例用例，见 §2.1 |
| `templates/laravel.v2/target.v2.yaml` | 新增 `storage.key_cast`（双方言臂 + 注释） |
| `templates/gin.v2/target.v2.yaml` | 同上 |
| `templates/laravel-cap.v2/target.v2.yaml` | 同上（该 target 当前无 reporting 宿主；缺条目会在未来变成 build failure，故按「缺失即失败」纪律补声明） |
| `scripts/reporting-sql-acceptance.sh` | 抽取支持 driver switch 形态；要求 `by_customer_level` 必须存在；新增 JOIN 区域断言 |
| `docs/planning/integrate-sc-mini/reports/S7c-breakdowns-fix.md` | 本报告 |

**未触碰**：`internal/projection/wire/**`、`internal/render/v2/context_frontend*.go`、`internal/conformance/**`、`conformance/extensions/actions.x6/**`、`templates/vue.v2/**`、`docs/rfcs/**`、`README.md`、`PROGRESS.md`。

---

## 6. S4-B 为什么没抓到这个缺陷（覆盖缺口的确切形状）

### 6.1 `reporting.x6` 77/0：结构上装不下这个缺陷

- `internal/conformance/runner.go` 的 `runReportingX6` 只调用 `RunNegativePatchCases`；27 个条目全是 `negative_patch`，语义是「**编译必须失败**并发出指定诊断码」。
- 本缺陷的形状是「**编译干净通过、产物 SQL 错**」，且它连一条 warning 都不发。一个纯负例套件按定义看不见它。
- 27 条覆盖的是 **pattern 层**的 PAT-RPT 闭集；出错处位于 **render 层**，两层之间隔着 lowering。**没有任何一条分析断言过「翻译出来的查询是否可执行」。**

### 6.2 双方言 SQL golden 26/26：只跑了不带 JOIN 的那个区域

`scripts/reporting-sql-acceptance.sh` 的抽取把每个 breakdown 方法的最后一条 GROUP BY 存进 `breakdowns[name]`，随后只断言 `by_status`：

```python
if "by_status" not in d["breakdowns"]:
    sys.exit("FAIL: extracted no by_status breakdown query")
```

`by_customer_level`（唯一带 JOIN 的区域）虽然同样进了字典，**却从未被任何断言读取**。所以这份 golden 并不是「跑了两个区域只过一个」，而是「按单关系区域取了一条执行，另一个形状一次都没有跑过」。

更关键的一层：脚本的 SCHEMA 虽然建了 `customers` 表，但从未在意它的存在——`visits` 才是唯一被写入和复位的表。也就是说，**「多张表同时在作用域里」这个前提从未被构造出来**。缺陷所在的特征维度（是否 JOIN）与被测形状根本不在同一条轴上。

### 6.3 T2 行为场景：只覆盖 stats 与 by_status

`examples/crm/scenarios/metrics.yaml` 断言的是窗口恒等式与 `by_status` 的闭集补零；gin target 的 `scenarios: false`（S7c §5.1 已登记），laravel 之外的 target 不在路径上。

### 6.4 Go 单测：fixture 里根本没有 via 维度

`internal/render/v2/context_reporting_test.go` 的 `reportingBackendFixture` 只有一个 Ticket 实体，两个 breakdown 分别是 enum 维度与 bucket 维度，**没有 via、没有 Joins**。这份 fixture 完全可以再做一个带 JOIN 的形状，但从来没有做。

### 6.5 缺口的确切形状（供 S3d 判据使用）

> 四道闸门分别覆盖：「编译期 pattern 层的闭集」「运行时**不带 JOIN** 的那个区域」「gin 未启用的 T2 行为层」「fixture 里不存在 via 维度的 render 单元测试」。
> **没有任何一道闸门执行过「维度带 JOIN 的 breakdown」这一形状的产物 SQL。** 四者的并集恰好是这个形状的补集。

对 S3d 判据的推论：**「已交付新增能力不回归」这一条，在本批之前只有两个轴上的证据——「编译失败与否」和「不带 JOIN 的那一条算得对」；多关系 FROM 这根轴上一直是空白。** 这也是本仓库反复出现的「闸门绿但产物坏」的具体机制：每层闸门都在自己那一层内聚，而缺陷落在两层的交叉处（render 层的查询组合 × lowering 层引入的多关系形状）。据此登记一条横切教训：**比起增加断言条数，更重要的是维护一份「形状清单」——哪一种组合（本项目里具体到：单关系/多关系 × 每 target × 每方言）真正被执行过。**

### 6.6 S7c §6.1 第 3 条的证伪

把 `examples/crm/business.ir.yaml` 里 deal_total 的过滤改成两值（`op: one_of, values: [done, lost]`）后重编译，gin 产物给出：

```go
WHERE visits.created_at >= ? AND visits.created_at < ? AND visits.status IN (?, ?)
scope := []string{"done", "lost" }
```

占位符数由 `reportingFilterSQL` 用 `len(f.Values)` 生成，绑定由 `reportingFilterBindings` 逐个 append，两者同源。**第 3 条不成立**：观测到的单个 `?` 来自单值声明。

---

## 7. 本批新增的覆盖，以及「塞垃圾」验证

### 7.1 Go 层（4 条）

见 §2.1，修复后 `go test -count=1 ./internal/render/v2/` 全绿。

### 7.2 双方言 SQL golden 扩到 JOIN 形状

`scripts/reporting-sql-acceptance.sh` 的改动：

- 抽取支持产物现在的两种形态（单字符串 / driver 三目），两个方言臂都抽出来，按当前引擎选用；
- 要求 `by_status` **与** `by_customer_level` 都必须存在，缺任一个即 FAIL；
- 新增 JOIN 区域断言：两表造数后执行该 SQL，期望 `{normal: 15, vip: 7, '': 4}`，其中空串键来自一条 `customer_id` 为 NULL 的拜访，正好落在 key cast 的职责范围内。

**第一次写出来时它是绿的 —— 而缺陷还在原地。** 这是本批最值得记录的一步：我先把断言加进去，在**未修复**的代码上跑，结果是 PASS。原因有两条，缺一条就不成立：

1. 我用的是 `all_time` 那条查询，而无界窗口**根本不产生窗口谓词**，`created_at` 一次都没出现在 SQL 里；
2. golden 的 `customers` 表只有 `id` 和 `level`，和 `visits` **没有同名列**，所以裸 `created_at` 也不歧义。

也就是说，光把「带 JOIN 的区域」拉进 golden 还不够——**必须同时把「两张表共享列名」这个前提构造出来，并且用有界范围**。把断言改成 `this_month`（带窗口绑定）并给 `customers` 补上 `created_at` / `updated_at`（这两列是编译器自己的迁移给每张表都加的，见 §6.2）之后，它才真正咬住缺陷。

修复后双引擎实跑一致：

```
  breakdown by_status    got {'done': 1.0, 'lost': 2.0} want {'done': 1.0, 'lost': 2.0} OK
  breakdown JOIN         got {'': 4.0, 'normal': 15.0, 'vip': 7.0} want {'normal': 15.0, 'vip': 7.0, '': 4.0} OK   [sqlite]
  breakdown JOIN         got {'normal': 15.0, 'vip': 7.0, '': 4.0} want {'normal': 15.0, 'vip': 7.0, '': 4.0} OK   [mysql]
PASS: reporting SQL dialect golden (SQLite + MySQL 8)
```

### 7.3 「塞垃圾」验证（改回缺陷 → 必须变红）

把 `reportingColumn` 改回「返回裸列名」（即 S7c §6.1 的缺陷行为）后重跑同一份 golden：

```
exit=1
  breakdown by_status    got {'done': 1.0, 'lost': 2.0} want {'done': 1.0, 'lost': 2.0} OK
sqlite3.OperationalError: ambiguous column name: created_at
```

恢复修复后 `exit=0`、双引擎 PASS（§7.2）。同一对证据对 Go 层四个用例同样成立：修复前四条全红（§2.1 输出），修复后全绿。

`storage.key_cast` 那一轴的「塞垃圾」证据就是 §2.1 里的第三条与第四条：词汇表不存在时 `TestEveryReportingTargetDeclaresTheKeyCast` 报「declares aggregates but not both arms of storage.key_cast」；三个 target 都补上后转绿。缺一个方言臂即 build failure，没有隐藏默认值。

### 7.4 reporting.x6 正例条目（选项 A，已落地）

缺陷是「编译通过但产物错」，负例机制装不下它（没有任何 diagnostic 会响），所以检查必须落在正例侧、且必须读产物。lead 已授权选项 A：增量改 `internal/conformance/negativepatch.go`，不动既有语义。改了三处：

1. **`pipeline` 现在真的传进 `compile.Run`**。`manifestTest.Pipeline` 字段早已存在，但正例 runner 一直没用它——`runPositivePatchCase` 里没有 `Pipeline:` 一行，于是每条声明 `pipeline: v2` 的正例都被静默当成 v1 编译。空值仍等于 v1，所以不带该字段的条目行为完全不变。
2. **新增一对产物断言** `expect_backend_artifact_contains` / `absent_backend_artifact_contains`。它们是既有的 `absent_frontend_mentions` 在后端侧的孪生：前者读 IR 形状（编译器**决定**了什么），这两个读产物文本（编译器**发出**了什么）。扫描范围限定 `.php/.go/.sql`，跳过 `vendor/`、`node_modules/`、`.git`。
3. **v2 正例走自己的断言面**。v2 管线填的是 `BackendV2/FrontendV2`，v1 形状断言读的那些载体它根本不填，所以对 `pipeline: v2` 的条目在断言完 `expect_codes`/`absent_codes` 之后短路到 `assertBackendArtifact`。注意顺序：`expect_codes`/`absent_codes` 在短路**之前**执行，v2 条目不会因为短路而丢掉诊断断言。

`internal/conformance/runner.go` 的 `runReportingX6` 现在在负例之后接着跑 `RunPositivePatchCases`（前缀 `reporting.x6.positive_patch`）。manifest 新增两条：

- **`rpt.join_breakdown_qualifies_its_columns`**：patch 给 deal_total 过滤器的 `one_of` 追加 `lost`，把 S7c 报告里存疑的另一半也钉住——多值 `one_of` 的占位符个数（单值过滤时「一个 `?`」与「绑定个数写错」在文本上不可分辨）。期望 `visits.created_at >= ?`、`SUM(visits.amount)`、`visits.status IN (?, ?)`、`LEFT JOIN customers AS customer`；禁止 `WHERE created_at`、`WHERE status IN`、` AND status IN`、`SUM(amount)`、`COUNT(amount)`。
- **`rpt.null_group_lands_on_the_empty_key`**：零填充契约要求 NULL 分组落 `''` 键，那是 key cast 的唯一职责，所以产物必须拼出那层 `COALESCE`。期望 `COALESCE(CAST(`。

`reporting.x6` 的 T0 计数从 **77 → 79**（77 条既有 + 2 条新增，0 skipped）。

### 7.5 新覆盖的「塞垃圾」验证：三条断言，各自独立证伪

「登记任何已保护之前先证伪它」。每条新断言都按「改回缺陷 → 必须变红 → 恢复 → 必须变绿」跑过，且是**各自独立**地变红：

**① 列限定（expect 臂）**——把 `reportingColumn` 改回「返回裸列名」：

```
conformance failed: CONF-001 reporting.x6.positive_patch.rpt.join_breakdown_qualifies_its_columns:
  expect_backend_artifact_contains: no generated backend file contains "visits.created_at >= ?"
```

**② 禁止臂不是摆设**——保留修复，把 `absent_backend_artifact_contains` 里的一条临时指成产物里**确实存在**的 `SUM(visits.amount)`：

```
conformance failed: CONF-001 reporting.x6.positive_patch.rpt.join_breakdown_qualifies_its_columns:
  absent_backend_artifact_contains: [app/Http/Controllers/Api/VisitController.php still contains "SUM(visits.amount)"]
```

这条顺带证明禁止臂真的在扫文件、并且报错时会指名文件——不是「没匹配上所以静默通过」。（①只能证明 expect 臂会响；禁止臂在 ①里被 expect 臂抢先短路，所以它必须单独证伪，否则它可能是死的。）

**③ NULL 分组落 `''` 键**——把 laravel `target.v2.yaml` 的 `storage.key_cast` 两条臂的 `COALESCE` 去掉（即并行批次里 gin 那份被去重前的形状）：

```
conformance failed: CONF-001 reporting.x6.positive_patch.rpt.null_group_lands_on_the_empty_key:
  expect_backend_artifact_contains: no generated backend file contains "COALESCE(CAST("
```

三条各自恢复后，`reporting.x6` 回到 **79 passed / 0 skipped**。

`expect_backend_artifact_contains` 里出现的字符串刻意不含任何方言类型名（`CHAR`/`TEXT` 一个都没有）——那两个词只存在于各 target 的 `storage.key_cast` 里。断言读的是 `COALESCE(CAST(` 这层与方言无关的 NULL 折叠契约，因此换 target、换方言拼写都不会把它变成恒真或恒假。

### 7.6 回归面：presentation.x6 与 service.x6 的计数必须不动

选项 A 动的是所有 `positive_patch` 共用的 runner，所以必须证明它没有顺手改掉别人的语义：

| 扩展 | 基线与本批后 | 结论 |
| --- | --- | --- |
| `presentation.x6` | **77 passed / 0 skipped**（前后一致，复跑两次） | 不变。其 positive 条目无一声明 `pipeline`，`Pipeline: ""` 与改动前等价 |
| `reporting.x6` | 77 → **79 passed / 0 skipped** | +2 条本批新增的正例 |
| `wire.x6` | **51 passed / 0 skipped** | manifest 里没有 `positive_patch` 条目（见 §7.8），无正例可跑 |

`presentation.x6` 计数不变是硬闸门：变了就停。

### 7.7 service.x6 的死正例：已接线，并证伪（lead 裁决）

**发现（调查阶段）**：`svc.000_base_compiles` 声明了 `type: positive_patch` + `pipeline: v2` + `absent_codes: [CAP-011..022]`，但**从未被执行**——`runServiceX6` 只调 `RunNegativePatchCases`。实测 66 条检查里没有一条叫 `svc.000`，也没有任何 `positive_patch` 前缀。第一次探活（临时加一个触发 CAP-011 的坏名字 patch）时它仍 66/0 不红，证明它不是「碰巧绿的断言」而是压根没跑。

**为什么接上去也可能还是死的**：`pipeline: v2` 此前被正例 runner 忽略，所以即便接上，它也是在 v1 管线上断言「CAP-015/016 不响」，而这两个码只有 v2 的导出投影 lowering 才会产生 → v1 编译永远不可能让它响。补上 `Pipeline` 传递之后，接线才第一次有可能变活。

**接线**：`runServiceX6` 在负例之后接 `RunPositivePatchCases`（前缀 `service.x6.positive_patch`，与 reporting.x6 写法一致）。计数 **66 → 67**，新增的那条就是 `✓ service.x6.positive_patch.svc.000_base_compiles`。

**证伪（绿之后必须证明它会红）**：临时给它追加一个会触发 CAP-011 的坏名字 patch，连跑两次：

```
conformance failed: CONF-001 service.x6.positive_patch.svc.000_base_compiles: positive case failed to compile: CAP-011
conformance failed: CONF-001 service.x6.positive_patch.svc.000_base_compiles: positive case failed to compile: CAP-011
```

移除 patch 后连跑两次回到 **67 passed / 0 skipped**。manifest 已还原（`git diff` 为空）。**它现在是一条会红的断言，不是又一条恒真保护。**

### 7.8 但 `absent_codes` 那一臂对这条是「结构上不可达」——不能算已保护

接线让它活了，但活的是**编译失败**那条路径，不是 `absent_codes` 那一臂。两个实测事实：

1. **它列的 11 个 CAP 码全是 `SeverityError`**（`internal/diagnostic/codes.go:316-334`，逐条核对）。任何一个真的响了，编译就失败，`compileErr != nil` 分支先返回 `positive case failed to compile: CAP-0xx`；`absent_codes` 的循环在它**后面**，永远轮不到。
2. **base 样本根本不发任何诊断**。把 `expect_codes` 临时改成 `[PAT-RPT-WARN-001]` 后报错原文是 `expected PAT-RPT-WARN-001, got no diagnostics` —— `summarizeCodes` 打印的是实际诊断列表，是空的。所以也找不到任何非致命码能去触发 `absent_codes` 那一臂。

**结论（请按此措辞登记，不要改写成「已保护」）**：

对 `svc.000_base_compiles` 这条，**真实守卫是「编译必须成功」，不是 `absent_codes`。**
`absent_codes` 是一份**装饰性清单**：声明了、机制也注册了、但它在这条上**结构上不可达**，
永远不可能成为让这条变红的原因。

- **绝不能写成「CAP-011..022 已被保护」**。那 11 个码在这条上是被「编译失败」隐式覆盖的，
  与 `absent_codes` 无关——把功劳记到 `absent_codes` 头上，就是在登记一条假保护。
- 这不推翻 §7.7 的裁定：这条现在**确实会红，且已连跑两次证明**。红的原因是编译失败，不是清单。
- 若将来某个 CAP 码降级为 warning，`absent_codes` 这一臂才会第一次有机会执行。

lead 已按本节原文把它登记为**第 7 例「声明 + 注册 + 结构上不可达」的假保护**。

（对照：reporting.x6 两条新正例的 `absent_backend_artifact_contains` 是**单独证伪过**的——
见 §7.5 ②，把 absent 临时指成产物里确实存在的串，报错指名 `app/Http/Controllers/Api/VisitController.php`。
那一臂有证据表明它真的在扫文件，所以那边**可以**算已保护。service.x6 这边没有对应证据，**不作同等登记**。）

### 7.9 wire.x6：只调查，未接线（按 lead 指示）

`runWireX6`（`internal/conformance/runner.go:548`）确实只调 `RunNegativePatchCases`，与 service.x6 之前同形。**但 wire.x6 manifest 里 `positive_patch` 条目数为 0**（`negative_patch` 1 条），所以这里没有死条目——没有正例可跑，接线是空操作。不需要接线，也不存在缺口。S3c 已交付面不受影响。

---

## 8. 未完成 / 待决

### 8.1 （已解除）reporting.x6 的正例条目

lead 裁定选项 A，已落地并完成证伪，见 §7.4 / §7.5。S3d 判据里不再需要为此登记缺口。

### 8.2 （已解除）service.x6 的正例 runner 未接线

lead 裁决接线，已完成并证伪，见 §7.7——这条现在会红，且已连跑两次证明。

**但守卫是什么必须写准**：真实守卫是「编译必须成功」，不是 `absent_codes`。后者在这条上结构上不可达（11 个 CAP 码全是 `SeverityError`，且 base 零诊断），属**装饰性清单**，lead 已按此登记为第 7 例假保护。**不得写成「CAP-011..022 已被保护」**。详见 §7.8。

### 8.3 本批实测到的一次环境抖动（影响取证方法，不影响结论）

`service.x6` 曾出现过一次 `positive case failed to compile: no diagnostics`——零诊断的编译失败。两次隔离实验证明它与改动无关：同一份 manifest 连跑两次全绿（67/0）。判断是并行批次正在改写 `templates/vue.v2/**` 与 `internal/render/v2/context_frontend*.go`，中途状态被本批的编译读到。

**方法后果**：单点取证在多 agent 并行时不可信。本批此后所有关键结论（service.x6 绿、service.x6 红、presentation.x6 77/0、reporting.x6 79/0）都改为**连跑两次一致**才记录。§7.5 的 reporting.x6 三条证伪是在抖动之前单跑取得的，但其报错原文都指名了具体字符串/文件（不是「no diagnostics」这种空诊断形态），可以排除同一类污染。

### 8.4 一处我自己的误报（更正）

上一版报告写「`regress.sh` 原路径已失效（只剩 `/Users/edo/.Trash/regress/regress.sh`）」——**是错的**。脚本一直在 `.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh`（9824 字节，可执行）。我当时用 `find -maxdepth 5` 搜 `/Users/edo`，而实际路径深度为 6，漏掉了。`/Users/edo/.Trash/regress/` 是更早的旧副本，不使用。本批此后已改用工作区内那份脚本（`build` / `conformance`）。

### 8.5 laravel target 的 MySQL 臂没有端到端

`scc-acceptance-php:8.4` 镜像只带 `pdo_sqlite`（实测 `php -m | grep -i pdo` 只有 `PDO` 与 `pdo_sqlite`），本批不允许 build/pull 镜像，因此 laravel 产物在真实 MySQL 上的端点未能实跑。已取得的替代证据：mysql 臂被 driver switch 选中并执行（缺的是驱动而非 SQL），且该臂的 SQL 文本在 MySQL 8 上独立执行通过。

### 8.6 gin 的 T2 场景仍为 `scenarios: false`

沿用 S7c §5.1 的登记：场景 prepare 里嵌了 `php artisan tinker`，修法要给 `RuntimeStep` 加 `targets:` 过滤并动 `internal/conformance/targetruntime.go`，属共享机制，不在本批文件归属内。

---

## 9. 发现（超出本批范围）

1. **driver switch 会让基于文本的 golden 抽取静默失效**：把 laravel 的 breakdown 变成双方言形态后，`scripts/reporting-sql-acceptance.sh` 里那条 `\['range' => ..., 'sql' => '...'\]` 正则匹配不到三目形态。下游抽取器抽不到东西时报的是「没有产物」（`extracted no by_status breakdown query`），而不是「形状变了」——误导方向的一类报错，值得单独立一条登记。
2. **`storage.key_cast` 三个 target 都补了**：`laravel-cap.v2` 当前没有 reporting 宿主，但一旦有，缺条目就是 build failure；按「缺失即失败、不留隐藏默认值」的纪律补声明，而不是等它炸。
3. **更彻底的闭合方向**：参数化 SQL 组合这件事没有 diagnostics 回传通道，「编译成功」与「查询可执行」之间没有编译器侧的保证。本批把这个形状的覆盖先从单元测试与两点 golden 两侧补上；真正闭合的做法是让 conformance 直接执行产物 SQL 断言其可执行性——这正是 §8.1 选项 A 想要的那个机制的形状。

---

## 10. 验收命令与输出摘要

```
# 1) 构建
./.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh build
  [build] scc -> /tmp/scc-regress/scc

# 2) 全量单测
go test -count=1 ./...
  exit 0（18 个包 ok，无 FAIL）

# 3) 一致性（必须显式列出扩展 id；不带参数时一个扩展都不跑）
./.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh conformance reporting.x6
  PASS   → /tmp/scc-regress/scc conformance --extension reporting.x6
           T0 compiler: 79 passed, 0 skipped（77 条既有 + 本批 2 条 positive_patch）
./.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh conformance presentation.x6
  PASS   T0 compiler: 77 passed, 0 skipped（与基线一致，计数不动是硬闸门）
./.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh conformance wire.x6
  PASS   T0 compiler: 51 passed, 0 skipped（manifest 无 positive_patch 条目，见 §7.9）
./.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh conformance service.x6
  PASS   T0 compiler: 67 passed, 0 skipped（接线后 66 → 67，新增 service.x6.positive_patch.svc.000_base_compiles）
  # 证伪：给 svc.000 临时追加触发 CAP-011 的坏名字 patch，连跑两次
  FAIL   CONF-001 service.x6.positive_patch.svc.000_base_compiles: positive case failed to compile: CAP-011（×2）
./.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh conformance actions.x6
  FAIL   t2.action_behavior.actions.command_effect_invoked: POST .../commands/archive_orders
         returned 422 "field rows is not in the input contract of command archive_orders"
         —— 与本批无关：actions.x6 走 internal/conformance/actions.go，其注释明确声明不复用
         RunPositivePatchCases（actions.go:74），本批改的代码路径在 actions.x6 上不可达；
         该场景属 T12b 在修的四个 actions.x6 场景之一。
./.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh conformance targets.x6
  PASS（32 分钟；第一次跑在容器内的 composer install 步骤上失败，属资源竞争导致的环境故障，
       清理本批容器后重跑通过）

# 4) 双方言 SQL golden（产物真实 SQL 在 SQLite 与 MySQL 8 实跑）
bash scripts/reporting-sql-acceptance.sh
  == SQLite  25 agg + 1 boundary + by_status + JOIN  全 OK
  == MySQL 8 25 agg + 1 boundary + by_status + JOIN  全 OK
  PASS: reporting SQL dialect golden (SQLite + MySQL 8)

# 5) 端点实测
gin     GET /api/visits/breakdowns/by_customer_level   500 → 200
laravel GET /api/visits/breakdowns/by_customer_level   500 → 200
（两个 target 的 by_status 修复前后都是 200 —— 触发条件就是 JOIN）

# 6) 格式
gofmt -l <本批改动的 4 个 .go 文件>   （空）
```

**提交**：`a398a54` `fix(reporting): breakdowns 范围谓词加关系前缀，SQL 类型名归 target 词汇表`（8 个文件，未使用 `git add -A`，提交前逐项 `git status --short` 确认）。

`templates/gin.v2/target.v2.yaml` 的 `key_cast` 由另一个 agent 并行补过一份不带 `COALESCE` 的版本，经 `eda4699` 去重后保留了本批带 `COALESCE` 的那一份；本批提交因此不含该文件。

选项 A（§7.4–§7.7）另提交为 `e2ca2ce` `fix(reporting): conformance 正例补产物断言，reporting.x6 登记 JOIN 形状缺陷`（4 个文件：正例 runner 一对产物断言 + `pipeline` 传递、reporting.x6 两条 positive_patch、本报告 §7.4–§7.7 与 §10）。两次提交均未使用 `git add -A`，提交前逐文件 `git diff` 核对，未夹带 T12b 正在改的 `actions.x6` 文件。
