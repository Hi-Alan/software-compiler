# R26-fix-countdistinct — 度量列物理名解析根因修复

批次代号：`r26-fix-col`　分支：`integrate/sc-mini`
主题：`count_distinct` 作用在**引用字段**上时产出**逻辑字段名**而非**物理列名**，真实 schema 上必然 `no such column`。

---

## ① 停止条件

以下全部达成即停止：

1. 根因在 `internal/analytics` 的**已有解析点**上修好（不新造列名规则，不改禁改域）；
2. 真列集 sqlite schema 上**修前红、修后出数**（建表语句 + 命令 + 输出原文内嵌）；
3. `gen_results.py` 的权宜（同时声明 `customer` 与 `customer_id`）**删除**，且重跑 `go test ./internal/conformance/ -run Agui -count=1` 全绿；
4. 同类扫描**逐 agg** 给出结论与证据，未修项如实登记；
5. golden 变动仅 `analytics.x6/expected/sql/customer_stats.{sqlite,mysql}.sql`，其余**逐字节不变**（给取样全集）；
6. 新增断言**注入垃圾会变红**（附注入与报错原文）；
7. 报告写完（含口径三要素与 T0 / 裸跑数字）。

以上 7 条均已达成，本批**停止**。

---

## ② 根因：dimension 侧为何对、measure 侧为何漏

### 结论

`internal/analytics` **在编译期解析物理表名与 JOIN 的物理外键列，却从不解析度量自身的物理列**。

- 唯一的“引用字段 → `<target>_id`”解析点，在本轨内是 `naming.FKName(f.Target)`，被用在**两处 JOIN/EXISTS 合成**：
  - `internal/analytics/compile.go:454`（via 维度的 JOIN ON）
  - `internal/analytics/compile.go:489-490`（require 的 EXISTS 关联）
- 度量字段则**原样携带逻辑名**：`internal/analytics/compile.go:335` 之前的代码是 `Field: m.Field`，而渲染侧 `internal/analytics/sqlgen.go` 的度量分支直接把它当成列名去限定：
  - `sqlgen.go:571`（median 整查询式）`columnRef(q.Table, m.Field)`
  - `sqlgen.go:684`（无 filter 的度量）`columnRef(b.table, m.Field)`
  - `sqlgen.go:706`（带 filter 的度量守卫式）`columnRef(b.table, m.Field)`
  - `sqlgen.go:695` `if m.Field == ""` 判断“count 无列”

  ⇒ 度量走的是**逻辑名**，JOIN 走的是**物理名**。两者在“字段名 == 目标实体蛇形名”（如 `Visit.customer → Customer`）之外必然分叉。

### dimension 侧“对”的真实来源（**必须说清，避免误判**）

对照证据 `expected/sql/visits_by_customer_level.sqlite.sql:6` = `LEFT JOIN customers ON visits.customer_id = customers.id`，其正确性来自 **JOIN 条件走了 `naming.FKName`**（`compile.go:454`），**不是**来自维度列解析——维度列同样是逻辑名（`compile.go:662` 的 `columnRef(d.Owner, d.Field)`）。

本项目语料里维度落在 `level` / `status` / `is_priority` 这类**自名**字段上，所以维度侧“看起来对”。这一点在 ⑥ 的同类扫描里作为**未修缺陷**如实登记。

### 权威约定对齐（**不是新规则**）

本条的 `<name>_id` 约定在三处同源，我的修法调用的是**同一支函数**，没有新拼一次 `_id`：

| 位置 | 形态 |
|---|---|
| `internal/pass/relation.go:29` | `enr.FieldColumn[e.Name][f.Name] = FKName(f.Target)`（reference）／`= f.Name`（其它） |
| `internal/pass/normalize.go:9-10` | 注释明文：`Contact.customer → customer_id` |
| `internal/lower/lower.go:523-528` `columnFor` | `if f.Type == "reference" && f.Reference != nil { return naming.FKName(f.Reference.Target) }` |
| `internal/naming/naming.go:64-66` | `FKName(target) = ToSnake(target) + "_id"`（**唯一权威拼写**） |

⚠️ **对 lead 前提的一处更正（重要）**：`internal/analytics` 内**并不存在**等价于 `Enrichment.ColumnFor` 的现成函数——我逐文件读过 `internal/analytics/*.go`（Grep `Column|column|FKName|_id` 全量命中，见 ⑩-证据 E1），本轨内只有 JOIN 侧那两处 `naming.FKName` 调用。因此我的做法是：**在编译期新增一个只调用 `naming.FKName` 的解析方法**（`compile.go:545 columnFor`），使其与 JOIN 侧、与 reporting 轨的 `columnFor` 三方同源。它不是我造的规则，是既有规则的第三个调用点。

---

## ③ 改动 diff 摘要

工作区改动共 **6 个文件**（`git status --porcelain` 全量）：

```
 M conformance/extensions/analytics.x6/expected/sql/customer_stats.mysql.sql
 M conformance/extensions/analytics.x6/expected/sql/customer_stats.sqlite.sql
 M internal/analytics/compile.go
 M internal/analytics/sqlgen.go
 M internal/analytics/sqlgen_test.go
 M internal/conformance/testdata/agui-e2e/gen_results.py
```

`git --no-pager diff --stat`：

```
 conformance/.../expected/sql/customer_stats.mysql.sql  |   2 +-
 conformance/.../expected/sql/customer_stats.sqlite.sql |   2 +-
 internal/analytics/compile.go                          |  47 +++++++-
 internal/analytics/sqlgen.go                           |  11 +-
 internal/analytics/sqlgen_test.go                      | 122 +++++++++++++++++++++
 internal/conformance/testdata/agui-e2e/gen_results.py  |  17 ++-
 6 files changed, 184 insertions(+), 17 deletions(-)
```

**禁改域零改动**：`cmd/**`（含 `cmd/agui-emit/main.go` 与其 `analytics.schema.json`）、`internal/lower/**`、`templates/**`、`internal/pass/**`、`internal/bir/**`、`docs/planning/integrate-sc-mini/PROGRESS.md`、其它扩展——均未触碰。

### 3.1 `internal/analytics/compile.go`（根因修复）

新增 `MeasureIR.Column`，与 `Table` 同一个设计理由（`QueryIR.Table` 的 doc：约定由拥有它的包解析一次）：

```go
// MeasureIR（compile.go:118-134）
	// Field is the LOGICAL field name the spec declared, kept verbatim for the
	// manifest's audit trail.
	Field string `json:"field,omitempty" ...`
	// Column is Field resolved to the physical storage column ... Empty exactly
	// when Field is empty (a `count`, which reads rows).
	Column string `json:"column,omitempty" yaml:"column,omitempty"`
```

编译期解析（`compile.go:335`）：

```go
			Column: ent.columnFor(m.Field),
```

新增解析方法（`compile.go:545-557`，核心 3 行）：

```go
func (e *EntityView) columnFor(field string) string {
	if e == nil || field == "" {
		return field
	}
	f, ok := e.Field(field)
	if !ok {
		return field
	}
	if f.Type == "reference" && f.Target != "" {
		return naming.FKName(f.Target)   // ← 与 compile.go:454 / :489 同一支函数
	}
	return f.Name
}
```

### 3.2 `internal/analytics/sqlgen.go`（渲染侧改用物理列）

4 处 `m.Field` → `m.Column`（`sqlgen.go:571 / 684 / 695 / 706`）；`columnRef(...)` 函数与 `visits.` 限定词风格**未动**（保持本仓风格，非本批范围）。

> 说明：`if m.Column == ""`（原 `m.Field == ""`）语义等价——`Column` 为空当且仅当 `Field` 为空。

---

## ④ 真列集可执行证明

### 4.1 真列集来自编译器自身（**未手加任何列**）

用一次性探针调用**本仓自己的** `pass.RelationPass`（`internal/pass/relation.go:13`，即 `Enrichment.FieldColumn` 的构造者）导出列集；系统列 `id/created_at/updated_at` 取自 `internal/lower/fields.go:27-29,47-50`。

命令：

```bash
go run ./tmp_r26_probe conformance/extensions/analytics.x6/input
```

输出原文（探针已删除，见 ③ 的 6 文件清单）：

```
-- entity Customer
CREATE TABLE customers (
  id INTEGER PRIMARY KEY,
  name TEXT,
  level TEXT,
  source TEXT,
  created_at TEXT,
  updated_at TEXT
);
--   mapping: level->level, name->name, source->source
-- entity Visit
CREATE TABLE visits (
  id INTEGER PRIMARY KEY,
  customer_id TEXT,
  status TEXT,
  kind TEXT,
  amount TEXT,
  is_priority TEXT,
  remark TEXT,
  internal_token TEXT,
  created_at TEXT,
  updated_at TEXT
);
--   mapping: amount->amount, customer->customer_id, internal_token->internal_token, is_priority->is_priority, kind->kind, remark->remark, status->status
```

**关键点：真列集里 `visits` 只有 `customer_id`，没有 `customer`。**

### 4.2 同一份 schema 上执行修前 / 修后 SQL

执行器：`python3`（`sqlite3 3.50.4` 模块）。旧 SQL 取自 `git show HEAD:...customer_stats.sqlite.sql`。

命令：

```bash
git show HEAD:conformance/extensions/analytics.x6/expected/sql/customer_stats.sqlite.sql \
  > /tmp/r26-old-customer_stats.sqlite.sql
python3 /tmp/r26-exec-proof.py /tmp/r26-real-schema.txt \
  /tmp/r26-old-customer_stats.sqlite.sql \
  conformance/extensions/analytics.x6/expected/sql/customer_stats.sqlite.sql
```

输出原文：

```
=== schema columns (from the schema script) ===
  customers: ['id', 'name', 'level', 'source', 'created_at', 'updated_at']
  visits: ['id', 'customer_id', 'status', 'kind', 'amount', 'is_priority', 'remark', 'internal_token', 'created_at', 'updated_at']
--- PRE-FIX  sql/customer_stats.sqlite.sql (git HEAD)
-- id: customer_stats  (generated — do not edit)
SELECT
       COUNT(DISTINCT visits.customer) AS customers,
       COALESCE(AVG(visits.amount), 0) AS average
FROM visits
WHERE visits.created_at >= :from AND visits.created_at < :to;
  FAIL sqlite3.OperationalError: no such column: visits.customer
--- POST-FIX sql/customer_stats.sqlite.sql (working tree)
-- id: customer_stats  (generated — do not edit)
SELECT
       COUNT(DISTINCT visits.customer_id) AS customers,
       COALESCE(AVG(visits.amount), 0) AS average
FROM visits
WHERE visits.created_at >= :from AND visits.created_at < :to;
  OK   columns=['customers', 'average'] rows=[(3, 178.0)]
```

`(3, 178.0)` 与 `internal/conformance/testdata/agui-e2e/results.json` 的 `{"average":178.0,"customers":3}` **完全一致**（同一窗口 / 同一批种子数据）。

---

## ⑤ 权宜拆除（**不删权宜 = 没修**）

### 5.1 权宜是什么

上一批 `r26-e2e` 为让 5 条语句可执行，在 `internal/conformance/testdata/agui-e2e/gen_results.py` 的建表脚本里**同时**声明了 `customer INTEGER` 与 `customer_id INTEGER`。`docs/planning/integrate-sc-mini/reports/R26-agui-e2e.md:414` 自述“**这是 fixture 的权宜**，不代表真实 schema 长这样”。

### 5.2 拆除 diff（`git --no-pager diff -- .../gen_results.py` 原文）

```diff
 CREATE TABLE visits (
   id INTEGER PRIMARY KEY,
-  customer INTEGER,
   customer_id INTEGER,
   status TEXT,
   kind TEXT,
   amount INTEGER,
   is_priority BOOLEAN,
   created_at TEXT,
   remark TEXT,
   internal_token TEXT
 );
-# (id, customer, customer_id, status, kind, amount, is_priority, created_at)
+# (id, customer_id, status, kind, amount, is_priority, created_at)
 SEED_VISITS = [
-    (1, 1, 1, "planned", "onsite", 100, 1, "2026-01-05T09:00:00Z"),
-    (2, 1, 1, "done", "phone", 250, 1, "2026-01-06T10:00:00Z"),
-    (3, 2, 2, "done", "onsite", 40, 0, "2026-01-07T11:00:00Z"),
-    (4, 2, 2, "lost", "phone", 0, 0, "2026-01-08T12:00:00Z"),
-    (5, 3, 3, "done", "onsite", 500, 1, "2026-01-09T13:00:00Z"),
-    (6, 3, 3, "planned", "phone", 75, 0, "2025-12-31T23:00:00Z"),  # outside window
+    (1, 1, "planned", "onsite", 100, 1, "2026-01-05T09:00:00Z"),
+    (2, 1, "done", "phone", 250, 1, "2026-01-06T10:00:00Z"),
+    (3, 2, "done", "onsite", 40, 0, "2026-01-07T11:00:00Z"),
+    (4, 2, "lost", "phone", 0, 0, "2026-01-08T12:00:00Z"),
+    (5, 3, "done", "onsite", 500, 1, "2026-01-09T13:00:00Z"),
+    (6, 3, "planned", "phone", 75, 0, "2025-12-31T23:00:00Z"),  # outside window
 ]
@@
-    conn.executemany("INSERT INTO visits VALUES (?,?,?,?,?,?,?,?,NULL,NULL)", SEED_VISITS)
+    conn.executemany("INSERT INTO visits VALUES (?,?,?,?,?,?,?,NULL,NULL)", SEED_VISITS)
```

（种子元组与 `VALUES` 占位符数同步减 1：列数 10→9，参数 8→7。**只删冗余列，未加任何列。**）

### 5.3 重跑：`results.json` 逐字节不变

命令与输出：

```bash
python3 internal/conformance/testdata/agui-e2e/gen_results.py \
  conformance/extensions/analytics.x6/expected/analytics.json \
  conformance/extensions/analytics.x6/expected/sql /tmp/r26-results-regen.json
# {"visits_by_status": 3, "scoped_total": 1, "visits_by_customer_level": 2, "visits_by_priority": 2, "customer_stats": 1}

diff internal/conformance/testdata/agui-e2e/results.json /tmp/r26-results-regen.json
# (无输出；diff-exit=0)
```

⇒ 5 条语句全部在**只含物理列**的 schema 上执行成功，**`results.json` 无需更新**（事件 golden `events_all.ndjson` / `events_scalar_customer_stats.ndjson` 同理，二者只承载列别名 `customers`/`average`）。

### 5.4 重跑闸门

```bash
go test ./internal/conformance/ -run Agui -count=1
# ok  	github.com/Alan/SoftwareCompiler/internal/conformance	1.101s
```

逐用例（`-v`）：7 PASS，1 SKIP。

```
--- PASS: TestAguiE2ECompiledContractCarriesConsumerShape
--- PASS: TestAguiE2EFullStreamPassesConsumerAssertions
--- PASS: TestAguiE2EScalarStreamPassesConsumerAssertions
--- PASS: TestAguiE2EGateGoesRedOnRoleMutation
--- PASS: TestAguiE2EGateGoesRedOnMissingBound
--- PASS: TestAguiE2EResultsFixtureMatchesManifest
--- PASS: TestAguiE2EGoldenReactsToResultMutation
--- SKIP: TestAguiE2EGateGoesRedOnPreShapeManifest   ← 需 AGUI_E2E_PRE_SHAPE_MANIFEST，按设计跳过
```

整个包亦全绿：`go test ./internal/conformance/ -count=1` → `ok ... 4.858s`。

### 5.5 权宜拆掉后，generator 变成**活闸门**（前后对照）

**(a) 拆掉后**——把 golden 换回逻辑名，`gen_results.py` 立刻报错：

```bash
# /tmp/r26-inject/sql/customer_stats.sqlite.sql = HEAD 版（visits.customer）
python3 internal/conformance/testdata/agui-e2e/gen_results.py ...
```
```
Traceback (most recent call last):
  ...
  File ".../gen_results.py", line 87, in main
    cur = conn.execute(sql, binds)
sqlite3.OperationalError: no such column: visits.customer
结果=红(符合预期)
```

**(b) 用 HEAD 版 `gen_results.py`（含权宜列）跑同一份 SQL**——**绿**：

```bash
git show HEAD:internal/conformance/testdata/agui-e2e/gen_results.py > /tmp/r26-gen-results-HEAD.py
python3 /tmp/r26-gen-results-HEAD.py /tmp/r26-inject/analytics.json /tmp/r26-inject/sql /tmp/r26-inject/results-head.json
# {"visits_by_status": 3, "scoped_total": 1, ...}
# 结果=绿 —— 证明权宜确实把缺陷盖住了
```

前后对照直接证明：**权宜删除是让这处缺陷可被抓住的必要条件**。

---

## ⑥ 同类扫描（逐 agg）

### 6.1 可达性判据（两个独立来源）

- **验证器的类型闸门**：`internal/analytics/validate.go:437-461`（及其镜像 `internal/pattern/reporting.go:346-366`）。
- **权威闭集（机器产出）**：`conformance/extensions/analytics.x6/expected/catalog.json` →
  `spec_vocabulary.agg = ['avg','count','count_distinct','max','median','min','sum']`；
  `numeric_field_types = ['bigint','decimal','integer','money','quantity']`（**不含 `reference`**）。

### 6.2 逐 agg 结论

| agg | 能否作用在引用字段 | 是否产出逻辑名（修前） | 证据 | 本批处置 |
|---|---|---|---|---|
| `count` | ❌ 不可达 | — | `validate.go:438-443`：`count` 命名字段即 PRES-036；实跑注入日志中 `count` 不参与 | 无需修 |
| `count_distinct` | ✅ 可达 | **是（缺陷）** | `validate.go:444-451` 放行 `reference|enum`；④ 的 PRE-FIX 运行原文 `no such column: visits.customer` | **本批修** |
| `sum` | ❌ 不可达 | — | `validate.go:452-460` 要求 `IsNumeric()`，`numeric_field_types` 不含 `reference` | 无需修 |
| `avg` | ❌ 不可达 | — | 同上 | 无需修 |
| `median` | ❌ 不可达 | — | 同上；且整查询式路径 `sqlgen.go:571` 同受 `{column}` 解析支配 | 无需修 |
| `min` | ✅ 可达 | **是（同类缺陷）** | `validate.go:437-461` 的 switch **无 min/max 分支**；`pattern/reporting.go:308` 注释明文 “min/max carry no type gate”；注入实验实测渲染 `COALESCE(MIN(visits.customer), 0)` | **共享点一并修好**（见 6.3） |
| `max` | ✅ 可达 | **是（同类缺陷）** | 同 `min`；注入实验实测 `COALESCE(MAX(visits.customer), 0)` | **共享点一并修好** |
| `first` | ❌ **不在闭集内** | — | catalog 的 `spec_vocabulary.agg` 无 `first`；`templates/laravel.v2/target.v2.yaml:83-101` 无 `first`。lead 清单里的 `first` 在本仓**不可声明** | 不适用 |

### 6.3 ⚠️ 需要 lead 裁决的一点：`min` / `max` 被“连带修好”了

本批的修法是**在共享解析点修一次**（度量聚合列），因此 `min` / `max` 作用在引用字段上**同时**被修正——这不是“顺手全修”，而是“只修一条共享根因”的必然结果：

- 若**只**让 `count_distinct` 生效，就必须在解析点加 `agg == "count_distinct"` 特判。**那才是“新造一套列名规则”**（同一列在不同 agg 下拼法不同），且与本仓 JOIN 侧/reporting 侧的 `columnFor` 语义不一致。
- 连带修 `min`/`max` **不产生任何 golden 变动**（本语料无 min/max-on-reference，见 ⑦ 取样全集），也不改任何断言去凑绿。

我按“修根因、不特判”执行；如果 lead 要求严格只让 `count_distinct` 生效，请指示，我按特判版重做（并另行说明该特判违反“单一约定”原则）。

### 6.4 登记为待办的**同类缺陷**（本批未修，另批）

| # | 位置 | 现象 | 可达性 | 证据强度 |
|---|---|---|---|---|
| T1 | `sqlgen.go:714` `b.predicate(columnRef(b.table, f.Field), f)` | **度量 filter 字段**未解析：引用字段 filter 会渲染 `visits.customer = :p0`，应为 `visits.customer_id` | 可达：`validate.go:509-529` 只校验声明与 op/值，放过引用字段的 `equals/one_of` | 代码路径 + 验证器读证；**未实测**（本语料 filter 只有 `status`，自名字段） |
| T2 | `sqlgen.go:652/660/662` `columnRef(d.Owner/d.Host, d.Field)` | **via 维度**落在引用字段上时未解析 | `IsViaGroupable()` 含 `reference`（`snapshot.go:105-112`），原则上可达；**本语料不可达**（`Customer` 无引用字段） | 仅代码路径；**未实测**，结论强度即此 |
| T3 | `compile.go:442` / `:489` 之外 | `MeasureIR.Per`（per-reference 平均）已被 `sqlgen.go:322-328` 明确拒绝（S7a-2 pending），当前不可达 | — | 无需处理 |

> **未做的检索**：我没有为 T1/T2 构造可执行反例（那属于“另批”范围）。上面已按“结论强度不超过证据强度”标注。

---

## ⑦ 取样全集 / 口径三要素 / 数字

### 7.1 口径三要素

**扩展 `analytics.x6` · 单跑 · 不带 `--level`**：

```bash
go build -o /tmp/scc-r26fix ./cmd/scc
/tmp/scc-r26fix conformance --extension analytics.x6
```

（⛔ 未用仓库根 `./scc`（陈旧二进制⇒假红）；⛔ 未用 `--level 2`；⛔ 未用 `regress.sh conformance`（`regress.sh:265` 硬编码 `--level all`）。）

### 7.2 基线数字（lead 实测值 vs 本批实测值）

| 口径 | 命令 | lead 基线 | 本批 |
|---|---|---|---|
| 单跑 T0 | `scc conformance --extension analytics.x6` | **109** | **109**（`T0 compiler: 109 passed, 0 skipped`） |
| 裸跑 | `scc conformance`（不带任何 flag） | **50** | **50**（`T0 compiler: 50 passed, 0 skipped`） |

两者**均未移动**。裸跑输出原文：

```
conformant: BM Spec 0.3.0-rc.1 Level 2
  checks: 50
  T0 compiler: 50 passed, 0 skipped
  T1 target static: 0 passed, 0 skipped
  T2 behavior: 0 passed, 0 skipped
```

### 7.3 “其余 golden 逐字节不变”——取样全集

**(a) `conformance/extensions/analytics.x6/expected/` 全 12 个文件**（sha256 全枚举，`find | sort | xargs shasum -a 256`，regen 前后各一次，`diff` 只有 2 行差异）：

| 文件 | regen 前 sha256 | regen 后 sha256 | 变化 |
|---|---|---|---|
| `analytics.json` | `1ce1882fb235e47dbe84a3372f616b7f1b13b7a84025dbe1d260a9ea85cb4271` | 同左 | 不变 |
| `catalog.json` | `8eaa77a756844cd0134628011cf9cc1590aaec3c38cd199a13c312175b1a4683` | 同左 | 不变 |
| `sql/customer_stats.mysql.sql` | `9bb42e0213ee13371050c80fcdeb9545a1886d3bb60e553dffeeb6d640787c8e` | `d50631d73b6554c445e0d85ee5fc9b84f64bae69bfed93c447ad8e082560443f` | **变（唯一允许项）** |
| `sql/customer_stats.sqlite.sql` | `9bb42e0213ee13371050c80fcdeb9545a1886d3bb60e553dffeeb6d640787c8e` | `d50631d73b6554c445e0d85ee5fc9b84f64bae69bfed93c447ad8e082560443f` | **变（唯一允许项）** |
| `sql/scoped_total.mysql.sql` | `afc010bc3d9b38eebd93a1b59d4eb9a0b16a31e22ac134780df657b5daf8eb39` | 同左 | 不变 |
| `sql/scoped_total.sqlite.sql` | `afc010bc3d9b38eebd93a1b59d4eb9a0b16a31e22ac134780df657b5daf8eb39` | 同左 | 不变 |
| `sql/visits_by_customer_level.mysql.sql` | `521e46a7484ec0eba87de67e14613714c971c147f8066bb8a41cef989a6152e8` | 同左 | 不变 |
| `sql/visits_by_customer_level.sqlite.sql` | `76b1782a101de647c6d3a6116cd6e9e55fd4f74e91a83fc5cbbb06da4f4c404b` | 同左 | 不变 |
| `sql/visits_by_priority.mysql.sql` | `987ca5faf1af534c72ef4015cc2c8b78aebe2b2c77074f961ed5ad934eec862d` | 同左 | 不变 |
| `sql/visits_by_priority.sqlite.sql` | `94e88b908cc92c34a0ced74124b31cc8332f69296b89f7ccff219155acff835d` | 同左 | 不变 |
| `sql/visits_by_status.mysql.sql` | `0751c46eee6a35d0cd5514d1719e71b595223dc3309d79966ebc1a99d7d02587` | 同左 | 不变 |
| `sql/visits_by_status.sqlite.sql` | `3e44ff611485d662036a313339fcf13102b5782293a0f983515c6bc42ac8187b` | 同左 | 不变 |

⇒ **12 中 10 个逐字节不变**（且这 10 个覆盖了 `sum/count` 度量、filter、via 维度、布尔维度、enum 维度全部其它形态）。

**(b) 其它扩展的 expected 树**——逐扩展单跑，全绿即其 golden 逐字节一致：

| 扩展 | 命令 | 结果 |
|---|---|---|
| `presentation.x6` | `scc conformance --extension presentation.x6` | PASS（checks: 77）|
| `wire.x6` | `scc conformance --extension wire.x6` | PASS（checks: 51）|
| `reporting.x6` | `scc conformance --extension reporting.x6` | PASS（checks: 79）|
| `service.x6` | `scc conformance --extension service.x6` | PASS（checks: 67）|
| `actions.x6` | ⛔ **未跑**（本机反复 SIGTERM，按纪律跳过） | — |

**(c) `internal/conformance/testdata/agui-e2e/`**：
- `results.json`、`events_all.ndjson`、`events_scalar_customer_stats.ndjson` **逐字节不变**（§5.3 的 `diff` 无输出 + §5.4 各 `assertGolden` 用例 PASS）；
- `gen_results.py` 按 §5.2 删除权宜列（本批**允许**的改动）。

**(d) 其它含 golden 的包**：`go test ./internal/compile/... -count=1` → `ok`（2.449s）。

**(e) 旧 SQL 片段的全仓检索（两种独立手段，均无 golden 残留）**：
- Grep 工具 `DISTINCT visits\.customer\)|visits\.customer\b` → 命中仅：`PROGRESS.md`、`reports/R26-agui-e2e.md`（历史记录，禁改）、`.workbuddy/memory/*`、以及**我新增测试里的反向断言**（`sqlgen_test.go:760/762/814`）。
- `~/.local/bin/rg -n --hidden --glob '!.git'` 同一模式 → 同一集合。
  （⛔ 未用 shell 裸 `grep`——本机是 toybox shim。）

---

## ⑧ 闸门活性（注入垃圾必须变红）

新增断言：`internal/analytics/sqlgen_test.go:768`
`TestReferenceMeasureAggregatesThePhysicalForeignKeyColumn`（规格 fixture 在同文件 `:734` 的 `referenceMeasureSpec`）。

它分三层断言：渲染 SQL 含物理列片段（`count_distinct` / `min` / `max` / 守卫式 + 自名字段对照 `sum_amount`）、**逐字断言旧文本 `COUNT(DISTINCT visits.customer)` 不出现**、IR 里 `Field`（逻辑）与 `Column`（物理）**各自正确**。

### 注入

在 `internal/analytics/compile.go` 的 `columnFor` 内**关掉解析**（等价于修前行为）：

```go
	// INJECTED-GARBAGE: resolution disabled
	return f.Name
```

### 报错原文（`go test ./internal/analytics/ -run TestReferenceMeasureAggregatesThePhysicalForeignKeyColumn -count=1`）

```
--- FAIL: TestReferenceMeasureAggregatesThePhysicalForeignKeyColumn (0.00s)
    sqlgen_test.go:805: distinct_customers.sqlite does not aggregate the physical column:
          want fragment: COUNT(DISTINCT visits.customer_id)
          got:
        -- id: distinct_customers  (generated — do not edit)
        SELECT
               COUNT(DISTINCT visits.customer) AS customers
        FROM visits;
    sqlgen_test.go:805: min_customer.sqlite does not aggregate the physical column:
          want fragment: COALESCE(MIN(visits.customer_id), 0)
          got:
               COALESCE(MIN(visits.customer), 0) AS lo
    sqlgen_test.go:805: max_customer.mysql does not aggregate the physical column:
          ... COALESCE(MAX(visits.customer), 0) AS hi
    sqlgen_test.go:815: distinct_customers still aggregates the LOGICAL field name (no such column on the real schema):
        ... COUNT(DISTINCT visits.customer) AS customers
    sqlgen_test.go:839: max_customer: MeasureIR.Column = "customer", want "customer_id"
    sqlgen_test.go:839: distinct_customers: MeasureIR.Column = "customer", want "customer_id"
    sqlgen_test.go:839: min_customer: MeasureIR.Column = "customer", want "customer_id"
FAIL
FAIL	github.com/Alan/SoftwareCompiler/internal/analytics	0.234s
```

`grep -c 'sqlgen_test.go:8'` = **12** 条断言失败（三层全部命中）。还原注入后同命令 `ok`。

> 这段日志同时是 ⑥ 中 `min`/`max` 同类的**实测证据**：在修复前的解析行为下，`min`/`max` 恰好渲染逻辑名。

### 权宜维度的活性

见 §5.5：删除权宜后，把 SQL 换回逻辑名 ⇒ `gen_results.py` 报 `no such column: visits.customer`；用 HEAD 版权宜 ⇒ 绿。这是 fixture 侧的“注入必红”。

---

## ⑨ 未完成 / 不确定项

1. **`min`/`max` 连带修好，需 lead 裁决**（§6.3）——我按“修共享根因、不加 agg 特判”执行。
2. **同类缺陷 T1（度量 filter 字段）、T2（via 维度落在引用字段）未修、未实测**（§6.4），本批按“其余另批”登记。
3. **`actions.x6` 未跑**（本机已知 SIGTERM）；故“全扩展 golden 不变”的取样全集**不含** `actions.x6`。
4. `internal/analytics/catalog.go` 非 gofmt 干净——**既有**（`git show HEAD:internal/analytics/catalog.go` 同样被 `gofmt -l` 列出），非本批引入，未处理。
5. 本批**未跑**全量 `go test ./...`（纪律要求）。已跑的定向包：`internal/analytics`、`internal/conformance`（全包）、`internal/compile/...`，均 `ok`。
6. `docs/**` 未改（含 `PROGRESS.md`、`R26-agui-e2e.md` 里对旧 SQL/权宜的历史记载）——按纪律留给 lead 处置。

---

## ⑩ 关键命令与输出（内嵌）

### E1 找解析点（证明 `internal/analytics` 无现成 resolver）

```bash
# Grep 工具，path=internal/analytics，pattern=Column|column|FKName|_id
# 命中 91 行，全部为：SQLColumn/columnRef/DateColumn/... 说明文字，
# 以及 compile.go:454 / :489 两处 naming.FKName（皆在 JOIN/EXISTS 合成内）。
# → 本轨内没有逻辑字段→物理列的通用解析函数。
```

### E2 构建 / 单跑 / 裸跑

```bash
go build -o /tmp/scc-r26fix ./cmd/scc           # BUILD_OK
/tmp/scc-r26fix conformance --extension analytics.x6
#   checks: 109
#   T0 compiler: 109 passed, 0 skipped
#   T1 target static: 0 passed, 0 skipped
#   T2 behavior: 0 passed, 0 skipped
/tmp/scc-r26fix conformance
#   checks: 50
#   T0 compiler: 50 passed, 0 skipped
```

### E3 golden 重生成（regen 前后 sha256 + 逐字节）

```bash
S7A2_REGEN_SQL=1 /tmp/scc-r26fix conformance --extension analytics.x6
#   [regen] S7A2_REGEN_SQL: wrote 12 artifact(s) under .../analytics.x6/expected
#   checks: 109
#   T0 compiler: 109 passed, 0 skipped

git --no-pager diff -- conformance/extensions/analytics.x6/
# -       COUNT(DISTINCT visits.customer) AS customers,
# +       COUNT(DISTINCT visits.customer_id) AS customers,
# （sqlite / mysql 两个文件各 1 行，其余无差异）
```

### E4 真列集可执行证明

见 §4.1 / §4.2（建表语句 + PRE-FIX `no such column: visits.customer` + POST-FIX `rows=[(3, 178.0)]`）。

### E5 权宜拆除 + 闸门

```bash
python3 internal/conformance/testdata/agui-e2e/gen_results.py <analytics.json> <sql_dir> /tmp/r26-results-regen.json
# {"visits_by_status": 3, "scoped_total": 1, "visits_by_customer_level": 2, "visits_by_priority": 2, "customer_stats": 1}
diff internal/conformance/testdata/agui-e2e/results.json /tmp/r26-results-regen.json   # 无输出

go test ./internal/conformance/ -run Agui -count=1
# ok  	github.com/Alan/SoftwareCompiler/internal/conformance	1.101s
go test ./internal/conformance/ -count=1
# ok  	github.com/Alan/SoftwareCompiler/internal/conformance	4.858s
```

### E6 注入活性

见 §8（12 条断言失败原文）。

### E7 全仓改动清单

```bash
git status --porcelain
#  M conformance/extensions/analytics.x6/expected/sql/customer_stats.mysql.sql
#  M conformance/extensions/analytics.x6/expected/sql/customer_stats.sqlite.sql
#  M internal/analytics/compile.go
#  M internal/analytics/sqlgen.go
#  M internal/analytics/sqlgen_test.go
#  M internal/conformance/testdata/agui-e2e/gen_results.py
```

（`?? .workbuddy/skills/scc-lowcost-regress.zip` 为进入工作区前既有的未跟踪文件，非本批产生。）

> ⛔ 本批未执行 `git add` / `git commit` / `git commit --amend`；改动留在工作区由 lead 代提。

---

## 附：新增/修改断言清单（供 lead 复核）

| 文件:行 | 内容 |
|---|---|
| `internal/analytics/compile.go:118-133` | `MeasureIR.Column` 字段（物理列，编译期解析） |
| `internal/analytics/compile.go:335` | `Column: ent.columnFor(m.Field)` |
| `internal/analytics/compile.go:545-557` | `(*EntityView).columnFor` — 唯一新增解析点，调用 `naming.FKName`（:554） |
| `internal/analytics/sqlgen.go:571 / 684 / 695 / 706` | 渲染改用 `m.Column` |
| `internal/analytics/sqlgen_test.go:734-756` | `referenceMeasureSpec` fixture |
| `internal/analytics/sqlgen_test.go:768-845` | `TestReferenceMeasureAggregatesThePhysicalForeignKeyColumn` |
| `internal/conformance/testdata/agui-e2e/gen_results.py:15-53` | 删权宜列（schema/seed/占位符同步） |
| `conformance/extensions/analytics.x6/expected/sql/customer_stats.{sqlite,mysql}.sql:3` | `visits.customer` → `visits.customer_id` |
