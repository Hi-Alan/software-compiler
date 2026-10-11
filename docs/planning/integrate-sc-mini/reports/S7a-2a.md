# S7a-2a：分析轨产物层（SQL 双方言 + analytics.json）

> 范围：`internal/analytics/sqlgen.go`（新增）、`internal/analytics/compile.go`（IR 扩充）、
> `internal/conformance/analytics_artifacts.go`（新增产物闸门）、`cmd/scc/analytics.go`（接线）。
> **不含** `catalog.json` 投影、`cmd/agui-emit`、`.agents/skills/<app>-analytics/SKILL.md`、
> golden 的 T1/T2 行为层 —— 见 §6。

---

## 0. 一句话

从 `CompileResult` 到可执行 SQL 的这条链现在是通的：编译期从 `QueryIR.Keys`（只有结果名）
扩到完整的维度/require 记录，运行期按 target 声明的 `storage.*` 词汇表拼出 SQLite 与 MySQL
两份语句，产物逐字节落 golden 并被 conformance **逐文件**比较。

---

## 1. 判据逐条实测

### 判据 1：`regress.sh test ./internal/analytics ./cmd/scc` PASS ✅

```
$ ./.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh test \
      ./internal/analytics ./cmd/scc ./internal/conformance
  [test] running 3 package(s) with -count=1 ...
  PASS  ./internal/analytics
  PASS  ./cmd/scc
  PASS  ./internal/conformance
```

（`./internal/conformance` 不在判据文本里，但产物闸门住在该包，不跑它等于没验闸门，故一并跑。）

### 判据 2：`regress.sh conformance analytics.x6` PASS，T0 上升，既有 26 条一条不少 ✅

**口径说明**（这一段数字容易被误读，先钉死）：

| 口径 | 批前 | 批后 |
|---|---|---|
| `analytics.x6` **单跑**的 T0 合计（`scc conformance --level all --extension analytics.x6` 的 `T0 compiler:` 行） | **76** | **87** |
| 其中 `analytics.x6.negative_patch.*` | 26 | 26（一条不少，一条未改） |
| 其中 `analytics.x6.artifact.*` | 0（该前缀不存在） | **11** |
| 六扩展**聚合** T0 | 179（已过期，见 §1.1） | **194**（含本批 11 + 他人 4） |
| 六扩展**聚合** T1 / T2 | 3 / 13 | **3 / 13**（逐个相同） |

> ⚠️ 任务书给的基线是「`analytics.x6` 单跑 T0 51」。**实测是 76，不是 51。**
> 51 是 `analytics.x6` **自己贡献**的条数（25 条基础 conformance + 26 条 analytics 负例），
> 而 `T0 compiler:` 那一行统计的是**整条流水线**跑完后的 T0 总数，包含与 analytics 无关的
> level-1/level-2 基础闸门。两个口径都对，但不可混用：报告一律写「单跑 76 → 87」，
> analytics 自身贡献 26 → 37。

```
$ ./.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh conformance analytics.x6
  [build] scc -> /tmp/scc-regress/integrate-sc-mini-501/scc
  [conformance] analytics.x6 ...
  PASS  conformance analytics.x6

$ scc conformance --level all --extension analytics.x6
  T0 compiler: 87 passed, 0 skipped
  T1 target static: 0 passed, 0 skipped
  T2 behavior: 0 passed, 0 skipped
```

新增的 11 条（每条 = 一个被比较的文件）：

```
  ✓ analytics.x6.artifact.analytics.json
  ✓ analytics.x6.artifact.sql/customer_stats.mysql.sql
  ✓ analytics.x6.artifact.sql/customer_stats.sqlite.sql
  ✓ analytics.x6.artifact.sql/scoped_total.mysql.sql
  ✓ analytics.x6.artifact.sql/scoped_total.sqlite.sql
  ✓ analytics.x6.artifact.sql/visits_by_customer_level.mysql.sql
  ✓ analytics.x6.artifact.sql/visits_by_customer_level.sqlite.sql
  ✓ analytics.x6.artifact.sql/visits_by_priority.mysql.sql
  ✓ analytics.x6.artifact.sql/visits_by_priority.sqlite.sql
  ✓ analytics.x6.artifact.sql/visits_by_status.mysql.sql
  ✓ analytics.x6.artifact.sql/visits_by_status.sqlite.sql
```

（5 个查询 × 2 双方言 + 1 份 manifest = 11。）

> **「26 条一条不少」不止是数量对上**：本提交**根本没碰**负例侧的任何输入或代码 ——
> `git show --stat db6f294 -- conformance/extensions/analytics.x6/manifest.yaml
> conformance/extensions/analytics.x6/input/ internal/conformance/analytics.go` 输出为空，
> 即 manifest、底样、负例 runner 三者逐字节未改。所以这 26 条不是「重跑后碰巧还绿」，
> 而是**不可能变**。

#### 1.1 六扩展聚合（补测，已取得）

首轮三次聚合尝试均被本机周期性 SIGTERM（exit 137）杀掉，当时如实登记为未取证。
机器空载后重跑，**两次都跑完了**（`/tmp/scc-regress/agg.log`、`agg6.log`）：

| 口径 | 任务书基线 | 本批实测 | 说明 |
|---|---|---|---|
| 六扩展聚合（不含 targets.x6） | 179 / 3 / 13 | **194 / 3 / 13** rc=0 | T1/T2 与基线**逐个相同** |
| 七扩展聚合（含 targets.x6） | — | **194 / 23 / 28** rc=0 | targets.x6 这次跑通了 |

> ⚠️ **194 ≠ 179 + 11，差 4 条，本批不认领这 4 条。**
> 本批对聚合 T0 的贡献经核实**恰为 11**：`grep -c '✓ analytics\.x6\.artifact'` = 11，
> 且 `git log 1d643bf..HEAD -- internal/conformance/ conformance/extensions/`
> 只有本批一个提交（`db6f294`）—— 没有任何其他提交碰过 conformance 代码。
> 余下 4 条来自**基线之后、别的 agent 的非 conformance 提交**：
> `92e22fc` 改了 `examples/led-erp-full/**`（含新增 `scenarios/terminal_deny.yaml`），
> 该样本参与 targets 层与示例相关的检查。
> 也就是说：基线 179 是在那笔提交**之前**测的；本批无法把 194 完整拆成「基线 179 +
> 本批 11 + 他人 4」，因为基线本身已过期。**可归因的部分是 11，与本批的其余部分无关。**
>
> T1/T2 之所以能逐个对上（3/13 与基线一致），正说明差异只在 T0 的示例类检查上。

#### 1.2 目标二进制的其他说明

`targets.x6` 单独跑（`--level all`）曾失败于
`t1.target_verify.crm.vue-tdesign.typecheck_and_build` 的 `npm run build`：
`Error: connect ECONNREFUSED /var/folders/.../T/xxxx/broker.sock`。
这是**环境**失败（临时 unix socket 代理不可达），非本批引入：

- 本批对 `internal/conformance/runner.go` 的唯一改动在 `if requestedExtensions["analytics.x6"]`
  分支内（`git show db6f294 -- internal/conformance/runner.go` 全文 13 行，见 §7）；
- `internal/conformance/targetlayer.go`、`targetruntime.go`、`internal/render/v2/**`
  均不 import `internal/analytics`（两种独立手段复验：逐文件 grep + runner.go diff 核对）；
- **同一二进制在聚合跑里 targets.x6 一次通过（T1 23 / T2 28，rc=0）**，
  进一步印证那次失败是环境抖动而非本批缺陷。

### 判据 3：golden 有牙 —— 塞垃圾验证它会变 ✅

**落了 golden，且证明了比较会红。** 这是本批最重要的一条证据，分四份：

#### (a) 改一个 measure → 3 个产物同时 diff

把 `visits_by_status` 的 `visit_count` 从 `agg: count` 改成
`agg: count_distinct, field: status`。这个声明**合法**：validator 接受，授权也无理由拒绝。
诊断层按构造看不见它 —— compile 成功了。能看见的只有产出的字节。

```
passed=8
err=CONF-001 analytics.x6.artifact: 3 artifact(s) differ from their golden:
  first difference at analytics.json:33
  golden:              "agg": "count"
  generated:           "agg": "count_distinct"
  first difference at sql/visits_by_status.mysql.sql:4
  golden:           COUNT(*) AS visit_count
  generated:        COUNT(DISTINCT visits.status) AS visit_count
  first difference at sql/visits_by_status.sqlite.sql:4
  golden:           COUNT(*) AS visit_count
  generated:        COUNT(DISTINCT visits.status) AS visit_count
```

11 条里 8 条仍过、3 条红 —— runner **一次报全部差异**，不是撞到第一条就停，
所以一次回归就能看出影响面（顺带一提：早先的实现撞到第一条就 return，
那样 `sql/visits_by_status.*` 这两条差异就被 `analytics.json` 挡住了看不见）。

#### (b) 改一个 filter → 红

`values: [done]` → `values: [done, lost]`。测的是另外半边盲区：(a) 证明聚合拼写被比较，
(b) 证明折进聚合里的守卫被比较。一个把所有 filter 都丢掉的 lowering 能过 (a)、过不了 (b)。

#### (c) 删掉一个 query → 报「孤儿 golden」

删 `customer_stats`。删查询后两条 golden 就没有产物了 —— 而一个只遍历**产物**的 runner
永远不会去看它们，于是它们留在树里**看起来像覆盖**。这就是从未被比较的 golden 从反方向到达。
runner 因此先查孤儿再比字节（顺序是有意的：孤儿是结构性失败、可操作性更强，
若放在字节比较之后，实际运行时永远到不了 —— manifest 一变就排在所有 `sql/` 路径前面先红）。

#### (d) 四条证伪测试已入库

`internal/conformance/analytics_artifact_test.go`：

| 测试 | 证伪对象 |
|---|---|
| `TestAnalyticsArtifactRunnerPassesItsOwnGoldens` | 阳性对照（且断言比较条数 ≥ 11，防止 runner 悄悄不比较了） |
| `TestAnalyticsArtifactGoldenGoesRedOnAMutatedMeasure` | (a)，且断言错误里**带文件名与行号** |
| `TestAnalyticsArtifactGoldenGoesRedOnAMutatedFilter` | (b) |
| `TestAnalyticsArtifactGoldenGoesRedOnADeletedQuery` | (c)，且断言错误点名 `customer_stats` |
| `TestAnalyticsArtifactRunnerRefusesAMissingGolden` | 夹具全毁时不得「零比较通过」 |

```
$ go test ./internal/conformance -run TestAnalyticsArtifact -v
--- PASS: TestAnalyticsArtifactRunnerPassesItsOwnGoldens (0.01s)
--- PASS: TestAnalyticsArtifactGoldenGoesRedOnAMutatedMeasure (0.01s)
--- PASS: TestAnalyticsArtifactGoldenGoesRedOnAMutatedFilter (0.00s)
--- PASS: TestAnalyticsArtifactGoldenGoesRedOnADeletedQuery (0.01s)
--- PASS: TestAnalyticsArtifactRunnerRefusesAMissingGolden (0.00s)
ok
```

### 判据 4：确定性 —— 同一输入两次运行逐字节一致 ✅

两处独立取证：

**(a) 单元测试**（`TestArtifactsAreByteDeterministic`，沿用 `TestCompileIsByteDeterministic`
的做法：同输入跑两遍，逐文件比 SQL、逐参数比 manifest）—— PASS。

**(b) CLI 端到端**：

```
$ scc analytics conformance/extensions/analytics.x6/input -o /tmp/d1 --backend laravel
$ scc analytics conformance/extensions/analytics.x6/input -o /tmp/d2 --backend laravel
$ diff -r /tmp/d1 /tmp/d2 && echo "两次运行逐字节一致"
两次运行逐字节一致
```

sha256（节选）：
```
9bb42e02…  /tmp/d1/sql/customer_stats.sqlite.sql
afc010bc…  /tmp/d1/sql/scoped_total.sqlite.sql
76b1782a…  /tmp/d1/sql/visits_by_customer_level.sqlite.sql
```

确定性的来源是**没有 map 迭代进入输出**：实体/字段走 `EntityView.order`（声明序），
拒绝集走 `sortRejections`，`Dialects` 是切片字面量，参数序号由 `valueSeq` 单调递增。

### 判据 5：授权 fail-closed 未回归 ✅

四条，覆盖三个角度：

1. **`TestGenerateRefusesAFailedCompile`** —— 生成器对失败编译整体拒绝，且返回 `nil, nil`
   （一个忽略 error 的调用方拿不到任何产物可写），错误文案点名「refused field」。
2. **`TestForbiddenFieldsNeverReachAnArtifact`** —— 不看「生成器拒绝了」，
   直接看**文本里没有** `remark` / `internal_token`。三种漏法各来一条：
   聚合读 sensitive、filter 读 sensitive、dimension 读 write_only。
   这条能扛住将来把拒绝挪到别处的重构。
3. **`TestEveryValueIsBoundNotInlined`** —— 所有声明值都是绑定参数，
   断言任何 `:p` 的 value 都不会以 `'value'` 形式出现在 SQL 文本里。
4. **`TestSQLGenSpellsNoSQLTypeName`** —— `sqlgen.go` 内不得出现 ` AS CHAR` / ` AS TEXT` /
   ` AS VARCHAR` / `CAST(`（见 §2）。

### 判据 6：提交 ✅

见 §8。逐路径 `git add`，带 pathspec 提交，无 `git add -A`、无 `--amend`。

---

## 2. 方言归 target 词汇表（硬约束一）

**没有新增任何 SQL 类型拼写。** 本批在 `sqlgen.go` 里拼的全是 SQL 的**结构词**
（`SELECT` / `FROM` / `LEFT JOIN` / `WHERE` / `GROUP BY` / `ORDER BY` / `LIMIT` /
`EXISTS` / `CASE WHEN` / `IN` / `AND`）—— 它们不是任何 target 对某物的拼写。
会因方言而异的部分**全部**经由 `SQLVocabulary` 接口取：

```go
// internal/analytics/sqlgen.go
type SQLVocabulary interface {
    AggregateExpr(agg string) (string, error)
    AggregateQuery(agg string) (string, error)
    KeyCastExpr(dialect string) (string, error)
    BucketExpr(bucket, dialect string) (string, error)
}
```

`*render/v2.Target` **原样满足**这个接口（方法签名逐个对齐），所以：

- 本包**不 import** `internal/render/v2`（消费者侧接口，依赖方向反转）；
- 复用 reporting 轨**同一份** `storage.aggregates` / `storage.key_cast` / `storage.buckets` 声明，
  没有第二张映射表 —— 正是 `a398a54` 立的那条线；
- 缺声明即 build failure：`KeyCastExpr` 内部本就走 `dialectSpelling`，
  缺一个方言臂就报错，**不静默借用另一支的拼写**。

三条证据：

- `TestSQLGenSpellsNoSQLTypeName`：镜像 reporting 的 `TestComposerSpellsNoSQLTypeName`，
  扫源码里有没有类型名。PASS。
- `TestBothDialectsComeFromTheTargetVocabulary`：断言两份语句恰好在 target 说的地方不同，
  且别处不不同 —— **两份文件一致**正是「硬编码了一个方言的拼写然后发两遍」的形状，
  而 golden 比较两个永远一致的文件会一直绿下去，同时每个 MySQL 部署都读错 key 类型。PASS。
- 实测双方言差异（`diff` rc=1）：

```diff
--- sql/visits_by_status.sqlite.sql
+++ sql/visits_by_status.mysql.sql
-       COALESCE(CAST(visits.status AS TEXT), '') AS status,
+       COALESCE(CAST(visits.status AS CHAR), '') AS status,
```

**没有触碰禁区**：`internal/diagnostic/codes.go` 未动（未发现需要新诊断码）、
`internal/pattern/reporting.go` 只读未动、`internal/render/**`、`internal/compile/**`、
`templates/**`、`examples/**`、`conformance/targets.yaml`、`internal/conformance/targetlayer.go`、
`code-mapping.md`、`PROGRESS.md`、`S3D-PROGRESS.md` 均未动。

---

## 3. SQL 产物样例（双方言各一）

### SQLite —— `sql/visits_by_status.sqlite.sql`

```sql
-- id: visits_by_status  (generated — do not edit)
SELECT
       COALESCE(CAST(visits.status AS TEXT), '') AS status,
       COUNT(*) AS visit_count
FROM visits
WHERE visits.created_at >= :from AND visits.created_at < :to
GROUP BY visits.status
ORDER BY status ASC;
```

### MySQL —— `sql/visits_by_status.mysql.sql`

```sql
-- id: visits_by_status  (generated — do not edit)
SELECT
       COALESCE(CAST(visits.status AS CHAR), '') AS status,
       COUNT(*) AS visit_count
FROM visits
WHERE visits.created_at >= :from AND visits.created_at < :to
GROUP BY visits.status
ORDER BY status ASC;
```

### 带 scope filter 的 measure —— `sql/scoped_total.sqlite.sql`

```sql
-- id: scoped_total  (generated — do not edit)
SELECT
       COALESCE(SUM(CASE WHEN (visits.status IN (:p0)) THEN visits.amount END), 0) AS total
FROM visits
WHERE visits.created_at >= :from AND visits.created_at < :to
ORDER BY total DESC
LIMIT 10;
```

filter 折进**该列**的聚合，而不是搬进 `WHERE`：`WHERE` 会限制整条语句，
把 `status IN ('done')` 放进去会让旁边那个没过滤的 `visit_count` 也变成「已完成数」。

---

## 4. 三个设计决定及其理由

### 4.1 窗口是两个绑定参数，不是日期算术

语句里是 `WHERE <date col> >= :from AND <date col> < :to`；
period / offset / calendar-vs-rolling 的语义住在 manifest 的参数绑定里，由执行方解析。

这不是简化，是唯一正确的答案：把「上个月」写成 `date('now','start of month','-1 month')`
会让 SQL 依赖**数据库的**时钟与时区，而 SQLite 的 `'now'` 是 UTC、用户心里的日历是本地时。
这段算术需要一条自己的方言词汇条目，现在没有 target 声明 —— 所以它留在执行方一侧，
生成的 SQL 保持可移植。`TestWindowTravelsAsBoundParameters` 断言语句里不出现
`now` / `start of month` / `-1 month` / `INTERVAL`。

### 4.2 所有值都是绑定的，绝不内联

声明里的 enum 值一旦原样进 SQL 文本就是一个洞：spec 作者往 `values` 里写一个引号那一刻，
语句就不再是查询了。绑定让这件事**不可能发生**，代价是执行方必须真的绑定
（manifest 的 `params` 就是那张表）。`TestEveryValueIsBoundNotInlined` 守着这条。

boolean 键标签对（`false` / `true`）同理走绑定参数 `k_false` / `k_true`，
而不是在 Go 里写一对字面量 —— 顺带让这句话不需要在两个方言下各写一遍。

### 4.3 零填充闭集进 manifest

`columns[].keys` 带的是**声明的**键集：enum 的取值表、boolean 的标签对。
via 落到一个普通 string 上时闭集为空（键集由观测行决定），这一点也如实带空。
没有它，结果里的一个空档与「这一行从来不存在」无法区分 —— 而那正是「0」与「无数据」的区别。

---

## 5. 过程中发现并修掉的 4 个真 bug

写这批时冒烟测试暴露的，都已修 + 有测试守着：

| # | bug | 后果 | 守门测试 |
|---|---|---|---|
| 1 | 整体查询型聚合（median）产出 `SELECT SELECT …`；且 `AS _v` 全文替换会把内层同名列一起改掉 | 不可运行的语句；模板一旦也给内层列起名 `_v` 就静默产出错语句 | 改为**包裹**而非拼接（`sqlgen.go:buildWholeQuery`），不再对模板做字符串手术 |
| 2 | via 链的 JOIN 别名用实体名，但 ON 条件右端用表名 | `LEFT JOIN customers AS Customer ON … = customers.id` —— 别名与引用不一致，语句跑不起来 | 别名取表名（重复访问才编号），`Owner` 取**最后一个 hop 的别名**；`TestStatementCarriesTheGeneratedFileBanner` 同族 |
| 3 | require 的关联条件校验 `ref.Target != r.Entity`，但 correlate 两侧指向的是**同一个第三方**实体 | 所有 require 静默消失 —— `no_deal` 少了一条 `NOT EXISTS`，查询默默多算了行 | 改为校验 `snap.Entity(ref.Target)` 存在；`analytics.x6` 底样无 require，覆盖在单测里 |
| 4 | `SQLFileName` 直接拼 query id，带路径分隔符会写到输出根之外 | spec 可以往输出目录外写文件 | `safeQueryID` 在 `generateQuery` 入口拒绝；`TestArtifactFileNameIsASubpathOfTheOutputRoot` |

bug 4 是**安全**问题（写入逃逸），不是洁癖。

---

## 6. Pending 清单（明确不做，留给后续批次）

### 6.1 本批范围外（任务书指定）

| 项 | 说明 |
|---|---|
| `catalog.json` 投影 | 本批的 `analytics.json` 已含列集 / 参数 / 键集，catalog 只需在其上投影 |
| `cmd/agui-emit` 复制 | 未动 |
| `.agents/skills/<app>-analytics/SKILL.md` | 未动 |
| golden 的 T1 / T2 行为层 | 本批全部落在 T0 |

### 6.2 已合法但**未降级**，生成器显式拒绝（fail-closed，非静默丢弃）

这三项 validator 都接受，所以生成器**必须**拒绝而不是悄悄省略 ——
省略会产出一条回答了另一个问题的语句，且看上去完全健康。

| 形状 | 为什么现在不做 | 拒绝点 |
|---|---|---|
| `measure.per`（按引用去重的均值） | 需要自己的子查询降级 | `generateQuery` |
| `compare`（基线孪生查询） | 需要第二套窗口绑定 | `generateQuery` |
| `requires[].link`（`within_days_before_close`） | **日跨度算术没有 storage 词汇条目**。SQLite 要 `date(x,'+30 days')`，MySQL 要 `DATE_ADD(x, INTERVAL 30 DAY)`，两个方言没有共同拼法。要做就得先加 target 声明，而 `templates/**` 是本批禁区 | `generateQuery` |

`TestUnloweredShapesAreRefusedNotSilentlyDropped` 三条子测试都绿，且断言错误文案点名该形状。

### 6.3 顺带发现，未动手（不在本批范围）

见 §9。

---

## 7. 改动清单

| 文件 | 性质 | 说明 |
|---|---|---|
| `internal/analytics/sqlgen.go` | 新增 | SQL 生成器（双方言）、`SQLManifest`/`SQLQuery`/`SQLColumn`/`SQLParam`、`SQLVocabulary` |
| `internal/analytics/sqlgen_test.go` | 新增 | 12 条单测（判据 1/4/5 + 硬约束一） |
| `internal/analytics/compile.go` | 改 | `QueryIR` 扩充：`Dims` / `Table` / `DateField` / `Requires`；新增 `DimensionIR` / `JoinIR` / `RequireIR` / `LinkIR`；`compileDimension` / `viaJumps` / `compileRequire` / `safeQueryID` 配套 |
| `internal/analytics/snapshot.go` | 改 | `Rejection` 加 JSON/YAML tag；`FieldVisibility` 加 `MarshalJSON`/`MarshalYAML`（否则 manifest 里 reason 是个裸整数） |
| `internal/conformance/analytics_artifacts.go` | 新增 | 产物闸门：逐文件字节比较 + 孤儿检查 + regen |
| `internal/conformance/analytics_artifact_test.go` | 新增 | 4 条证伪 + 1 条阳性对照 |
| `internal/conformance/runner.go` | 改 | `analytics.x6` 分支内加 13 行产物闸门接线 |
| `conformance/extensions/analytics.x6/expected/**` | 新增 | 11 个 golden（10 个 `.sql` + `analytics.json`） |
| `cmd/scc/analytics.go` | 改 | `-o` 落 `sql/<id>.<dialect>.sql` + `analytics.json`；新增 `-templates` / `--backend` |
| `cmd/scc/main.go` | 改 | usage 文案 |

**为什么 IR 必须先扩**：`Keys []string` 只有结果名。渲染一条查询还需要字段、via 链、
链蕴含的 join、bucket 粒度、零填充闭集 —— 这些若留给消费者各自推导，
就等于给了三方各写一遍解析规则的空间。全部在 `compileQuery` 里**解析一次**，
SQL 层不再回头读 spec document，也因此 `GenerateSQL` 只需要 `(CompileResult, SQLVocabulary)`
两个参数：IR 已经带着全部授权后的决定，再给它 snapshot 只会诱使这一层重新推导。

---

## 8. 提交

```
git add internal/analytics/sqlgen.go \
        internal/analytics/sqlgen_test.go \
        internal/analytics/compile.go \
        internal/analytics/snapshot.go \
        internal/conformance/analytics_artifacts.go \
        internal/conformance/analytics_artifact_test.go \
        internal/conformance/runner.go \
        conformance/extensions/analytics.x6/expected \
        cmd/scc/analytics.go cmd/scc/main.go \
        docs/planning/integrate-sc-mini/reports/S7a-2a.md
git commit -m "feat(analytics): SQL 双方言产物层" -- <上述路径>
```

⚠️ 提交时工作区有**他人并行改动**（`.workbuddy/memory/**`、
`docs/planning/integrate-sc-mini/code-mapping.md`、
`docs/planning/integrate-sc-mini/reports/code-drift-resolution.md`、
`examples/led-erp-full/scenarios/terminal_deny.yaml`），
且期间 HEAD 被他人推进（`1d643bf` → `8afc11e`）。本批**逐路径 add**、
**带 pathspec 提交**，未使用 `git add -A`、未 `--amend`，上述文件不在本次提交内。

---

## 9. 附带发现（登记，未动手）

1. **`analytics.x6` 底样无法覆盖 bucket / require 的 conformance 用例。**
   `internal/bir/validate.go:14` 的 `allowedFieldTypes` 没有 `date` / `datetime`
   （S4-B §6.4 记过同一个洞），所以声明式时间字段不可达，bucket 维度无从表达。
   本批的 bucket / require 降级只在 `internal/analytics/sqlgen_test.go` 的手搭快照上覆盖。
   要进 conformance 得先给 BIR 开时间类型 —— 那是 BIR 的一批，不是本批。

2. **`internal/pattern/reporting.go` 里 boolean 分组键标签对目前是内联的。**
   reporting 在 `context_reporting.go` 直接写 `CASE WHEN c THEN 'true' ELSE 'false' END`；
   本批把这一对放在 `analytics.BooleanKeyLabels`（并走绑定参数）。
   两处现在是**两个定义**。理想形态是提到 target 的 storage 词汇里，
   但那要改 `templates/**` 与 `internal/render/**`（本批禁区）。
   本批已把标签**值**收敛到绑定参数，Go 里不再有字面量对，drift 面比原先小。

3. **`scoped_total` 的 `sum` 折进 CASE 后，`total` 在全 NULL 组上仍走目标自带的
   `COALESCE(…, 0)`。** 这是 target 聚合表达式的既有语义（reporting 也是这样），
   与「补零闭集」是同一件事的两面。记录在此，不是缺陷。

4. **`scc conformance` 裸跑不带 `--extension` 只跑 T0 基础层**（实测 T0 50）。
   已在 §1 记录；本批的产物闸门挂在 `analytics.x6` 分支内，
   所以**必须显式 `--extension analytics.x6` 才会跑**。

---

## 10. 复现命令

```bash
cd /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini
R=./.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh

$R build
$R test ./internal/analytics ./cmd/scc ./internal/conformance   # 判据 1
$R conformance analytics.x6                                      # 判据 2
#   务必看 T0 那一行，不要只看 PASS/FAIL

go test ./internal/conformance -run TestAnalyticsArtifact -v     # 判据 3（证伪）
go test ./internal/analytics -run 'TestArtifactsAreByteDeterministic' -v   # 判据 4

# 判据 4(b) 端到端
rm -rf /tmp/d1 /tmp/d2
scc analytics conformance/extensions/analytics.x6/input -o /tmp/d1 --backend laravel
scc analytics conformance/extensions/analytics.x6/input -o /tmp/d2 --backend laravel
diff -r /tmp/d1 /tmp/d2 && echo "逐字节一致"

# 重新生成 golden（改动 lowering 后）
S7A2_REGEN_SQL=1 go test ./internal/conformance -run TestAnalyticsArtifact -v
git diff --stat -- conformance/extensions/analytics.x6/expected   # 人工审阅
```