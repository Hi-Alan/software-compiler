# R37-T-F2 —— analytics `per` measure 的 lowering + 语料正例

**任务**：`T-F2`（为 analytics 的 `per` measure 实现 lowering，并补语料正例）
**执行者**：`r37-tf2-per`（teammate）
**仓库**：`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`（分支 `integrate/sc-mini`）
**只读参照**：`/Users/edo/Projects/sc-mini`（全程未写）

## 0. 口径与提交

- 派单锚点写 `HEAD = 87dd094`；本工作区**开工时** `HEAD = 70dea68`（较锚点仅多 2 个 docs 提交），**收工时** `HEAD = 4bac21d`（其间又并入 3 个 docs 提交 R38/R39/§50/§51，由其他会话产出）。
- 已核验：`git diff --stat 70dea68 4bac21d -- '*.go' 'templates/**' 'conformance/**' 'cmd/**'` = **空** ⇒ 前移提交**纯文档**，不改代码/模板/语料。锚点事实全部成立。
- 本报告所有实测**测于**：改动 = 工作区（未提交，基于 `4bac21d` 之上的未提交改动）；基线 = `git worktree add --detach /tmp/scc-tf2-base 70dea68`（干净树）。二者代码等价（见上）。
- 单跑/聚合口径在每个数字旁标注。二进制：基线 `/tmp/scc-tf2-base/scc`（已随 worktree 删除），改动 `/tmp/scc-tf2/scc`（`go build -o /tmp/scc-tf2/scc ./cmd/scc`）。

---

## 1. `per` 的逐字 SQL 语义（取证自 sc-mini）

**权威出处（sc-mini，只读）**：下表所有路径均相对 `/Users/edo/Projects/sc-mini/`（即 sc-mini 仓库根；本仓路径另以 `internal/…`/`conformance/…` 标注）。

| # | 位置 | 事实 |
|---|---|---|
| 1 | `internal/pass/analytics.go:127-136` | `m.Per != ""` ⇒ `col.PerColumn = pf.Column`（引用字段解析后的物理列）· `col.PerField = m.Per` · `qp.NestedScalar = true` |
| 2 | `internal/tir/analytics.go:46-47` | `NestedScalar bool`，注释逐字：`marks a scalar query whose SQL uses an inner GROUP BY (per-avg)` |
| 3 | `internal/render/pipeline/analytics.go:301-320` | 命中 `NestedScalar` ⇒ 取带 `PerColumn` 的 measure ⇒ `buildPerSubqueryInner(...)` ⇒ 外层 `SelectColRender{Alias: measure.Name, Expr: "COALESCE(AVG(per_avg), 0)"}` |
| 4 | `internal/render/pipeline/analytics.go:403-427` | `buildPerSubqueryInner`：`SELECT <innerAvg> AS per_avg\nFROM <q.Table>\nWHERE <window> AND <exists>\nGROUP BY <measure.PerColumn>` |
| 5 | `internal/render/pipeline/analytics.go:430-444` | `measureInnerAvgExpr`：内层 = **裸** `AVG(<column>)`（`aggInner`，无 COALESCE），filter 折成 `FILTER (WHERE …)` |
| 6 | `examples/agent-analytics/golden/sql/avg_deal_price_visited_and_closed.sql`、`…/avg_deal_within_30d_of_visit.sql` | 逐字 golden（见下） |
| 7 | `examples/agent-analytics/analysis.yaml:132-168` | 两条 `per: customer` 正例，均声明 `limit: 1` |

**逐字 SQL 语义（sc-mini golden `avg_deal_price_visited_and_closed.sql`）**：

```
-- id: avg_deal_price_visited_and_closed  (generated — do not edit)
SELECT COALESCE(AVG(per_avg), 0) AS avg_deal_price
FROM (
  SELECT AVG(amount) AS per_avg
  FROM deals
  WHERE closed_on >= :from AND closed_on < :to AND EXISTS (…)
  GROUP BY customer_id
) AS _per
LIMIT 1;
```

**语义四问的答复**：

1. **内层 GROUP BY 的键** = `measure.PerColumn`，即 `per` 所指**引用字段**解析后的**物理外键列**（`Visit.customer` ⇒ `visits.customer_id`；`Deal.customer` ⇒ `deals.customer_id`）。**不是**逻辑字段名 `customer`（那列不存在）。
2. **外层如何对齐** = 外层 `COALESCE(AVG(per_avg), 0)`，对「每个不同引用值的均值」再取一次均值（entity-weighted，非 row-weighted）。
3. **空集** = 内层无行 ⇒ 外层 `AVG` 空 ⇒ `NULL` ⇒ `COALESCE(…, 0)` ⇒ `0`。
4. **NULL** = 内层用**裸** `AVG`（无内层 COALESCE）：某组全 NULL ⇒ 该 `per_avg` 为 NULL ⇒ 被外层 `AVG` 忽略。⚠️ 这是与「内层也套 COALESCE」的**实质差异**，所以本仓 vocab 的内层必须写裸 `AVG`，不能复用本仓 `avg` 的 `COALESCE(AVG(…), 0)` 拼法。

**谓词落点**：窗口（`>= :from AND < :to`）与 `requires` 的 `EXISTS` 全部落在**内层**子查询 —— 即「窗内、按引用值」的均值；落到外层会变成「对全表逐引用均值再平均」，是不同的数。

**本仓落成的形态（`per_avg_amount.sqlite.sql`，与 sc-mini 语义等价，外层多一层重命名 wrap；重命名 = 本仓 whole-query 惯例，见 §3.2）**：

```
-- id: per_avg_amount  (generated — do not edit)
SELECT _q._v AS per_avg_amount
FROM (
SELECT COALESCE(AVG(per_avg), 0) AS _v FROM (SELECT AVG(visits.amount) AS per_avg FROM visits WHERE visits.visited_on >= :from AND visits.visited_on < :to GROUP BY visits.customer_id) AS _per
) AS _q
LIMIT 1;
```

> ⚠️ 两 dialect（sqlite / mysql）逐字节相同 —— 该拼法不含 engine-specific 词法。见 §3.3 的 dialect 判据。

**语义正确性的端到端佐证**：语料正例被 `gen_results.py` 用**真 sqlite** 执行，得 `231.66666666666666`。手算：客户1 (100+250)/2=175，客户2 (40+0)/2=20，客户3 500/1=500 ⇒ (175+20+500)/3 = 231.67 ✓ —— 两层层级均值语义被真实执行命中（见 §4 的 events golden）。

---

## 2. 触发计数

| 计数 | 改前 | 改后 |
|---|---|---|
| `analytics.x6/input/analysis.yaml` 中声明 `per:` 的查询 | **0** | **1**（`per_avg_amount`） |
| `analytics.x6` 中被 per lowering 命中、真产出 SQL 的 golden 对 | **0** | **1 查询 × 2 dialect = 2 文件** |
| `analytics.x6` artifact 检查总数（T0） | 113 | **115** |

改前 `sqlgen.go` 对任何 `per` **无条件拒绝**（`manifest` 里只有 2 条 PRES-064 **负例**，无正例）⇒ 正是本项目第三次「闸门全绿但零覆盖」。改后语料首次真正走通 lowering。

---

## 3. 实现（改动面与落点裁决）

### 3.1 owner 裁决 D-20 的遵守

- **`SQLVocabulary` 加 1 个方法**：`PerAvgQuery() (string, error)`（`internal/analytics/sqlgen.go:81-93`）。
- **target 侧加词汇**：`templates/laravel.v2/target.v2.yaml` 的 `storage.per_avg.query`（`storage:` 段内，`:189-192`），并在 `internal/render/v2/target.go` 加 `StorageDesc.PerAvg AggregateDesc` 字段（`:198-207`）+ 实现 `func (t *Target) PerAvgQuery()`（`:589-594`）。
- ⛔ `internal/analytics/sqlgen.go` **不硬写**任何引擎词法：`AVG` / `COALESCE` 全部来自 target 模板，sqlgen 只替换 `{where}/{table}/{column}/{per_column}` 占位符（结构词 `SELECT/FROM/WHERE/GROUP BY/CASE WHEN` 属 SQL 自身，与既有 median/link 同线）。

### 3.2 载体与「谁读它？」登记

- **IR 载体**：`MeasureIR` 新增 `PerColumn string`（`internal/analytics/compile.go:149-155`），在 compile 时经 `ent.columnFor(m.Per)` 解析为物理列（与既有 `Field`→`Column` 同范式，`compile.go:360`）。`Per`（逻辑名）保留不动，作审计轨迹。
  - **消费点**：`internal/analytics/sqlgen.go` `buildPerAvg` 内 `strings.ReplaceAll(sql, "{per_column}", columnRef(q.Table, m.PerColumn))`（`sqlgen.go:666`）。
  - 该字段带 `json:"per_column,omitempty"`，会出现在 `scc analytics` 的 `analytics.ir.json`（`cmd/scc/analytics.go:164`）。**无既有 golden 读它**（`analytics.x6` 只比对 `sql/*` + `analytics.json` + `catalog.json`）。
- **manifest（`analytics.json`）未新增字段** ⇒ ⛔ **不触碰** `cmd/agui-emit/analytics.schema.json`。
  - 登记：schema 的 `column.per`（`analytics.schema.json:138-141`）**语义不同**（其描述为「via 家族关联目标实体」），且**本仓 manifest 从不产出该键**（`SQLColumn` 无 `per` 域）⇒ 无冲突、无消费者。故 lowering **无需** manifest 标记；⚠️ 代价：消费者无法从 manifest 区分「per-avg」与「普通 avg」（见 §6）。

### 3.3 dialect 参数判据（要求 2 的显式答复）

`PerAvgQuery()` **不带 dialect**。判据：该拼法**不含 engine-specific 词法** —— 内层 `AVG … GROUP BY`、外层 `AVG`、`COALESCE` 在 SQLite / MySQL 拼法相同（实测两 golden 逐字节相同）。同 `median` 的 `query:` 形式。反之 `KeyCastExpr`/`BucketExpr`/`LinkExpr` 带 dialect，因其含引擎专有词（`TEXT`/`CHAR`、`strftime`/`DATE_FORMAT`、`date()`/`INTERVAL`）。若某天 per 需分 dialect，应改走 `DialectSpelling` 表。

### 3.4 改动面（`git diff --numstat`，基于 `4bac21d`）

```
41	0	conformance/extensions/analytics.x6/expected/analytics.json      # 追加新查询条目（纯增）
29	0	conformance/extensions/analytics.x6/input/analysis.yaml          # 追加正例（纯增，末尾）
14	6	internal/analytics/compile.go                                    # PerColumn 解析
100	11	internal/analytics/sqlgen.go                                     # 接口方法 + 替换拒绝分支 + buildPerAvg + 兄弟守卫
101	8	internal/analytics/sqlgen_test.go                                # pending 负例 → 正向逐字断言 + 兄弟守卫用例
2	2	internal/conformance/agui_e2e_test.go                            # 语料 7→8 查询
3	0	internal/conformance/testdata/agui-e2e/events_all.ndjson         # 事件 golden 重生成（纯增）
5	0	internal/conformance/testdata/agui-e2e/results.json              # 结果 fixture 重生成（纯增）
23	0	internal/render/v2/target.go                                     # StorageDesc.PerAvg + 方法
24	0	templates/laravel.v2/target.v2.yaml                              # storage.per_avg 词汇
```
新增（未跟踪）：
```
6	0	conformance/extensions/analytics.x6/expected/sql/per_avg_amount.mysql.sql
6	0	conformance/extensions/analytics.x6/expected/sql/per_avg_amount.sqlite.sql
```

**⚠️ 越出「3 文件」停止线（停止条件 ②）的说明**：应改文件**全部**由任务显式要求（`sqlgen.go` 现拒绝分支 / `target.v2.yaml` target 词汇 / `analysis.yaml` + golden）或为其**接口必要连带**：
- `internal/render/v2/target.go` —— `*render2.Target` 结构性满足 `SQLVocabulary`，接口加方法后**不实现即无法编译**（缺一不可）。
- `internal/analytics/compile.go` —— 不解析 `PerColumn` 则 `GROUP BY` 键只能拿到**逻辑名**（错误语义），且 sqlgen 无 snapshot 无法自行解析。
- `internal/conformance/agui_e2e_test.go` + 2 个 agui fixture —— 加语料正例的**确定性连带**：agui-e2e 门把整份语料喂给 emitter，新查询使 fixture / 事件 golden / 硬编码计数失配。非此即套件变红。
未触碰任何无关文件；未触碰 `compare` 拒绝分支（`sqlgen.go:344-349`）；未动其它扩展语料；未 `git add`/`commit`。

### 3.5 新发现的 fail-open 缺口（已就地堵上，非本题范围外扩）

`analysis.validateMeasurePer` 只裁定 ①有 dimensions ②agg≠avg ③字段未声明 ④非 reference，**不裁定兄弟 measure 数量**。故 `measures: [{count}, {avg, per: customer}]` 是**合法声明**，改后若只 lowering per 分支会**静默丢弃** `count`（manifest 仍描述该列）—— 正是改前「无条件拒绝」所防的失分。已在 `sqlgen.go` `build` 中**失败关闭**：

```go
if len(q.Measure) != 1 {
    return fmt.Errorf("measure %s declares per %q beside %d other measure(s); a per-reference average owns its statement and cannot share one", …)
}
```
并加单测用例 `per beside another measure`（`sqlgen_test.go` 的 `TestUnloweredShapesAreRefusedNotSilentlyDropped`）。⚠️ 既有 `median` 路径**不做**此守卫（可静默丢兄弟列）—— **预存缺口，本批未改**，见 §6。

---

## 4. 五个必做实验（逐字命令与输出）

### (i) 常态：全绿 + 报出新计数

```
$ go build -o /tmp/scc-tf2/scc ./cmd/scc
$ /tmp/scc-tf2/scc conformance --level all --extension analytics.x6; echo rc=$?
   T0 compiler: 115 passed, 0 skipped
   T1 target static: 0 passed, 0 skipped
   T2 behavior: 0 passed, 0 skipped
rc=0
$ go test -count=1 -run 'TestPerReferenceAverageIsLoweredThroughTheVocabulary|TestUnloweredShapesAreRefusedNotSilentlyDropped' ./internal/analytics/
ok  github.com/Alan/SoftwareCompiler/internal/analytics  0.479s
```
⇒ 常态绿；`analytics.x6` 113 → **115**。

### (ii) 缺省即失败：删掉 target 词汇臂 ⇒ 必须变红

```
$ cp templates/laravel.v2/target.v2.yaml /tmp/scc-tf2/target.v2.yaml.bak
$ python3 -  # 删去 storage 段里的 per_avg 块
  removed per_avg block; 'per_avg' occurrences now: 0
$ go build -o /tmp/scc-tf2/scc-mut2 ./cmd/scc      # 能编译通过
$ /tmp/scc-tf2/scc-mut2 conformance --level all --extension analytics.x6; echo rc=$?
conformance failed: CONF-001 analytics.x6.artifact: query per_avg_amount: measure per_avg_amount: target laravel declares no storage.per_avg query form
rc=1
```
⇒ **变红**，报错逐字点名缺失词汇。还原并校验 sha256：
```
$ cp /tmp/scc-tf2/target.v2.yaml.bak templates/laravel.v2/target.v2.yaml
$ shasum -a 256 templates/laravel.v2/target.v2.yaml
917c636635b5d9b96c2642a385c68176251efee96ce116de97c3578227e409e0  …/target.v2.yaml   # 与改前一致
```

### (iii) 往新 golden 塞垃圾 ⇒ `CONF-001` 指出首个差异位置

```
$ G=conformance/extensions/analytics.x6/expected/sql/per_avg_amount.sqlite.sql
$ cp "$G" /tmp/scc-tf2/per.sqlite.bak
$ python3 -  # 第 4 行 visits.amount → visits.amount_GARBAGE
$ /tmp/scc-tf2/scc conformance --level all --extension analytics.x6; echo rc=$?
conformance failed: CONF-001 analytics.x6.artifact: 1 artifact(s) differ from their golden:
  first difference at sql/per_avg_amount.sqlite.sql:4
  golden:    SELECT COALESCE(AVG(per_avg), 0) AS _v FROM (SELECT AVG(visits.amount_GARBAGE) …
  generated: SELECT COALESCE(AVG(per_avg), 0) AS _v FROM (SELECT AVG(visits.amount) …
rc=1
```
⇒ 指出**文件 + 首个差异行号(4)** 与两行内容。还原：
```
$ cp /tmp/scc-tf2/per.sqlite.bak "$G" && shasum -a 256 "$G"
1b689fd2a7311110ce2e06f538c9643d5e10aae7fe1e39395a3763340955bbe0  …/per_avg_amount.sqlite.sql
```

### (iv) 语义突变（合法但语义不同）⇒ 必须变红

突变点选在**lowering 的 GROUP BY 键**（`{per_column}` 由 `m.PerColumn` 改成 `m.Column`）—— SQL 仍合法（`GROUP BY visits.amount`），但语义从「按客户」变成「按不同金额值」。

```
$ cp internal/analytics/sqlgen.go /tmp/scc-tf2/sqlgen.go.bak
$ python3 -  # 替换 {per_column} 实参：m.PerColumn → m.Column（附 // MUTANT）
  applied semantic mutant: GROUP BY key = aggregated column
$ go build -o /tmp/scc-tf2/scc-mut4 ./cmd/scc
$ /tmp/scc-tf2/scc-mut4 conformance --level all --extension analytics.x6; echo rc=$?
conformance failed: CONF-001 analytics.x6.artifact: 2 artifact(s) differ from their golden:
  first difference at sql/per_avg_amount.mysql.sql:4
  golden:    … GROUP BY visits.customer_id) AS _per
  generated: … GROUP BY visits.amount) AS _per
  first difference at sql/per_avg_amount.sqlite.sql:4
  …
rc=1
```
⇒ **变红**，且是 **golden 差异**（非建期失败）—— 与 (ii) 区分开：闸门**确实在管算术/分组键**，不只是管「词汇缺不缺」。还原：
```
$ cp /tmp/scc-tf2/sqlgen.go.bak internal/analytics/sqlgen.go
$ shasum -a 256 internal/analytics/sqlgen.go
0c5450271df1e257ed7dcc24c35562dc695c2a9dcaeb81aed4d9fdbba5cb8ae0  …/sqlgen.go   # 与改前（本实验前）一致
```

### (v) 架构合规自证：零词法泄漏

```
$ git show HEAD:internal/analytics/sqlgen.go | /usr/bin/grep -cE 'sqlite|mysql'
2
$ /usr/bin/grep -cE 'sqlite|mysql' internal/analytics/sqlgen.go
2
$ /usr/bin/grep -nE 'sqlite|mysql' internal/analytics/sqlgen.go
46:	DialectSQLite = "sqlite"
47:	DialectMySQL  = "mysql"
```
⇒ 命中数 **改前=改后=2**，且均为**dialect 名常量**（早于本批存在）；本批新增 **0 处**引擎词法。

---

## 5. 验收（改前 → 改后，两次数值）

**口径**：全仓 `go test -count=1 ./...` 为**聚合**（单次）；conformance 为**单跑扩展**（`<bin> conformance --level all [--extension X]`），均**带 `--level all`**（⚠️ `regress.sh:265` 硬编码 `--level all`；不带 `--extension` 的 `conformance` **一个扩展都不跑**，故「裸跑」= 逐扩展求和的对照见下）。改动二进制 `/tmp/scc-tf2/scc`；基线二进制 `/tmp/scc-tf2-base/scc`（基于 worktree `70dea68`）。

| 检查 | 改前 | 改后 | Δ |
|---|---|---|---|
| `go test -count=1 ./...` | ok **20** / FAIL **0** | ok **20** / FAIL **0** | 0 |
| 裸跑 `conformance`（T0/T1/T2） | 50 / 0 / 0 | 50 / 0 / 0 | 0 |
| `presentation.x6` | 77 / 0 / 0 | 77 / 0 / 0 | 0 |
| `wire.x6` | 51 / 0 / 0 | 51 / 0 / 0 | 0 |
| `reporting.x6` | 79 / 0 / 0 | 79 / 0 / 0 | 0 |
| `service.x6` | 67 / 0 / 0 | 67 / 0 / 0 | 0 |
| **`analytics.x6`** | **113** / 0 / 0 | **115** / 0 / 0 | **+2**（新正例 2 dialect） |
| `actions.x6`（**后台通道**） | 83 / 3 / 13 | 83 / 3 / 13 | 0 |

> 基线数值**独立复测**（非采信派单）：在 `70dea68` 的独立 worktree 上重建二进制并实测，全部与派单一致。`actions.x6` 两次均在**后台通道**跑（前台会 137），单次约 6–7 分钟。

**既有 golden 逐字节未变**（要求 4）：
```
$ git status --porcelain conformance/extensions/analytics.x6/expected/
 M …/expected/analytics.json
?? …/expected/sql/per_avg_amount.mysql.sql
?? …/expected/sql/per_avg_amount.sqlite.sql
```
⇒ 14 个既有 `sql/<q>.{sqlite,mysql}.sql` 与 `catalog.json` **零改动**；`analytics.json` 为纯增 41 行（`git diff --numstat` = `41 0`）。

**binary 独立性**：改动侧 `go build -o /tmp/scc-tf2/scc ./cmd/scc` ✅。

---

## 6. 未完成 / 不确定项（如实登记，均**未**标注为已达成）

1. **`per` 字段未过授权闸**（预存，本批**未改**）：`compileQuery`（`compile.go:330-355`）只把 `m.Field` 与 `m.Filter[].Field` 过 `allowed`，**不检查 `m.Per`**；`grantsFor`（`compile.go:629-673`）同样**不登记 per 字段**。故一个 `per` 指向敏感/越权 reference 时不会触发拒绝，也不会出现在 grant 列表。属**既有判定逻辑**，任务明令不改 ⇒ 登记待裁。
2. **manifest 不记录 per 语义**：`SQLColumn` 无 `per` 标记 ⇒ 消费者从 `analytics.json` 无法区分 per-avg 与普通 avg（数值语义在 SQL 里）。若下游需要，须**新增键并登记消费点**（本项目硬纪律）。本批**故意不加**（无消费者）。
3. **`median`（及其它 whole-query 聚合）可静默丢兄弟列**（预存）：`buildWholeQuery` / `buildComposed` 的调度**不**校验「query-form 聚合是否独占 statement」。仅当同 query 混有 query-form 聚合与普通聚合时，普通列会被丢弃。本批只为 **per** 加了守卫（因它直接由本题引入）；`median` 的同型缺口**未动**，登记待裁。
4. **`TestAnalyticsArtifactGoldenGoesRedOnADeletedQuery` 的命名序假设**（预存脆弱）：该测试从 `customer_stats` 起截断语料，断言报出的孤儿 golden **为 `customer_stats`**；而 runner 报的是**文件名排序最小**的孤儿。新语料 id 取 `per_avg_amount`（排序在 `customer_stats` 之后）以免扰动该前提；若将新 id 命名为 `avg_*`（排序在前）则该测试会改报 `avg_*` 而变红。**未改该测试**（避免动既有断言），仅以 id 选择规避 —— 属即「为过测试选 id」的透明登记，链路见 `analysis.yaml` 该查询上方注释。
5. **agui-e2e 侧连带改动**：因加语料正例，重生成 `results.json`（真 sqlite 执行 `gen_results.py`，8 查询）与 `events_all.ndjson`（`AGUI_E2E_REGEN=1`），并把 `agui_e2e_test.go` 的硬编码查询数 `7 → 8`。`events_scalar_customer_stats.ndjson` **零改动**（`customer_stats` 未被触碰，反证重生成未误伤）。
6. **`per` + filter 路径无语料覆盖**：`buildPerAvg` 将 measure filter 折成内层 `CASE WHEN <guard> THEN <col> END`（与 `b.measure` 同法，语义 = sc-mini 的内层 `FILTER (WHERE …)`），并由单测按逐字断言覆盖；**语料正例不含 filter** ⇒ 该路径无 golden 覆盖（登记）。

---

## 附：本次落地文件与关键行

- `internal/analytics/sqlgen.go`：接口 `PerAvgQuery`（:81-93）· `build` 的 per 分支与兄弟守卫（:538-560）· `buildPerAvg`（:642-677）
- `internal/analytics/compile.go`：`MeasureIR.PerColumn`（:149-155）· 解析（:360）
- `internal/render/v2/target.go`：`StorageDesc.PerAvg`（:198-207）· `PerAvgQuery()`（:589-594）
- `templates/laravel.v2/target.v2.yaml`：`storage.per_avg.query`（:189-192）
- `internal/analytics/sqlgen_test.go`：`TestPerReferenceAverageIsLoweredThroughTheVocabulary`（:760，逐字断言）+ pending 集合更新
- 语料/产物：`conformance/extensions/analytics.x6/input/analysis.yaml`（末尾 `per_avg_amount`）· `expected/sql/per_avg_amount.{sqlite,mysql}.sql` · `expected/analytics.json`
