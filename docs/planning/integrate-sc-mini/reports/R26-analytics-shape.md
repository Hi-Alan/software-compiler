# R26-analytics-shape：让本仓 `analytics.json` 产出符合 sc-mini 契约（形态层，§27.4 第 1–8 项）

> 批次：`r26-shape`（owner 裁决 §27 = 路线 (A)「产出迁就消费者」）。
> 文件域：`internal/analytics/**`、`conformance/extensions/analytics.x6/expected/**`。
> ⛔ 未改：`cmd/**`（含 schema）、`templates/**`、`internal/lower/**`、`manifest.yaml`、`PROGRESS.md`。
> 报告为**自包含**：新会话只读本文件即可复现全部结论。

---

## 0. 停止条件（本批的“做完”定义）

**满足全部即停，不顺手扩做**：

1. §27.4 第 1–8 项全部落地，且每项有**机器可验证**证据。
2. `analytics.x6` golden 重生成，仅 `analytics.json` 一个文件变动（`sql/*.sql`、`catalog.json` 逐字节不变）。
3. 单跑 `scc conformance --extension analytics.x6`（**不带 `--level`**）出数字。
4. schema error 数：**改造前 73 → 改造后给出数字并对每条残留逐条归因**。
5. 主判据：改造后产出喂 `cmd/agui-emit`，`role` 不再是 `dimension`、`params` 不再丢 `layout`/`bound`，给出前后对照实测。
6. 所有新增/修改断言**塞垃圾验证变红**并复原。
7. 报告写完。

**达成状态：全部达成（1–7 全绿）。** 未做项如实登记于 §8。

---

## 1. 结论速览

| 项 | 结果 |
|---|---|
| 形态 1–8 | ✅ **8/8 落地** |
| golden 变更面 | ✅ 仅 `expected/analytics.json`（`+102 −35`）；`sql/**`、`catalog.json` **零变更** |
| 单跑 `analytics.x6` | ✅ `scc conformance --extension analytics.x6`（无 `--level`）→ **T0 109 passed, 0 skipped** |
| schema error | ✅ **73 → 19**（残留 19 条**全部**归因 ① 本仓有意超集，见 §5） |
| 主判据（喂 emitter） | ✅ `role:"dimension"` 出现 **3 → 0**；`params` 由**丢** `layout`/`bound` → **带** `layout`+`bound`（见 §4） |
| 闸门活性 | ✅ 6 次垃圾注入全部变红并复原（含**修掉一处同义反复断言**，见 §6） |
| unit 回归 | ✅ `go test ./internal/analytics/... ./internal/conformance/... ./cmd/...` 全绿 |

---

## 2. 逐项落地（形态 / 证据）

改动集中在 `internal/analytics/sqlgen.go`（结构体 + 投影）+ **新增** `internal/analytics/window.go`（窗口求值）。

| # | 目标键 | 改法 | 机器证据（文件:行 / golden） |
|---|---|---|---|
| 1 | query `date_column` | `SQLQuery.DateColumn = q.DateField`（`QueryIR.DateField` 已有，之前只是没发射） | golden `analytics.json` 每 query 出现 `"date_column":"created_at"`；断言 `TestManifestMatchesTheConsumerContractShape`（`sqlgen_test.go:530`） |
| 2 | column `label` | `SQLColumn.Label = Name`（sc-mini 侧 label 恒等于 name，43/43） | golden 每列 `"label"`；同断言（`:536`） |
| 3 | column `bucket` | `SQLColumn.Bucket = DimensionIR.Bucket` | golden `by_month` 列 `"bucket":"month"`；`sqlgen_test.go` 的 bucket 断言（`:556`） |
| 4 | column `role` | `dimension` → **`dim`**（常量 `RoleDim`/`RoleMeasure`） | 见 §3 影响面；golden 3 处 `"role":"dim"` |
| 5 | query `file` | 新增单值 `SQLQuery.File = ManifestFileName(id) = "sql/<id>.sql"`；**保留** `Files`(map) | golden `"file":"sql/visits_by_status.sql"`；断言（`:527`，**字面量比较**，见 §6） |
| 6 | query `order` | `string` → **数组** `[]OrderEntry{{Name,Desc}}`（`orderEntriesOf`，照 sc-mini `projectOrder`） | golden `"order":[{"name":"status"}]` / `{"name":"total","desc":true}`；断言（`:540`） |
| 7 | query `rows` | 新增 query 级 `[]Row{{Key,Label}}`，取 `dims[0]` 的 enum/boolean 闭集、**`label := key`**（照 sc-mini `dimensionRowsForDim`/`closedSetRows`，`pass/analytics.go:405-436`）；**保留**列级 `keys` | golden 3 query 有 `rows`；断言 `TestZeroFillClosureTravelsWithTheManifest`（`sqlgen_test.go:436`） |
| 8 | param `layout` + 逐边 `bound` | `SQLParam.Window`(单边共享) → `Layout string` + `Bound *Bound`（**逐边**）；求值在 `window.go` **自持实现** | golden 每个窗口参数 `layout`+`bound`；断言 `TestWindowTravelsAsBoundParameters`（`sqlgen_test.go:487`） |

### 2.1 形态 8 的实现要点（owner 指示的两条硬约束）

1. **自持实现，不跨轨 import**：`window.go` 的 `windowBounds`/`shiftBound` 是 `internal/lower/reporting.go:115-166` 的**行为逐行移植**（而后者与 sc-mini `internal/pass/lower_backend.go:938-993` 同构）。文件头注明来源与「为何复制而非 import」（`tir2.Bound` 是 reporting 词汇，跨轨 import 违反本包 types.go 声明的两轨解耦）。**`go list -deps ./internal/analytics` 证实不依赖 `internal/lower`**（见 §9.2）。
2. **零值省略**：`Bound` 字段 `omitempty`；golden 实测 `from={"anchor":"month"}`（无 `months:0`）。本仓语料 `period:month, offset:0`，故 `from={month}` / `to={month,months:1}`（sc-mini 权威 golden 里 `from={month,months:-1}`/`to={month}` 是那条 query 的 offset=-1 所致，同一算法）。

> ⚠️ **本仓 `period: all` 的边界未覆盖**：本仓 `predicates` 对任何非 nil window 都发 `from/to`，`all` 会得到空 `Bound{}`（无 anchor）。sc-mini 对 `all` **不发** params。本仓语料无 `all` 查询，golden 不触发；登记于 §8.3。

---

## 3. `role` 改名影响面清单

**结论：改动仅落在 3 处，无模板/前端/其它消费者读该键。** 两种独立检索（纪律 6）：

- 手段1：`/usr/bin/grep -rn '"dimension"' --include='*.go' .` → 唯一命中 `internal/analytics/sqlgen.go:773`，那是 `orderBy` 的**错误文案**（"needs a dimension column"），**不是** role 取值。⇒ `role` 取值字符串（`"dimension"` 带引号）在 Go 里**已无**其它读者。
- 手段2：`rg -n '\bdimension\b' cmd internal templates conformance`（滤注释后）→ 全部为无关项（单位量纲 / reporting / tir / projection 的注释与错误文案），**无**第二个 manifest `role` 读者。

| 读者 | 处置 | 位置 |
|---|---|---|
| 构造器 | `Role: "dimension"` → `Role: RoleDim` | `internal/analytics/sqlgen.go` `columnsOf` |
| doc 注释 | `// Role is "dimension" or "measure".` → `RoleDim or RoleMeasure` | 同文件 |
| 单测断言 | `c.Role == "dimension"` → `analytics.RoleDim` | `internal/analytics/sqlgen_test.go:426`（现 `:431`） |
| golden | 3 处 `"dimension"` → `"dim"` | `conformance/extensions/analytics.x6/expected/analytics.json`（重生成） |

**未受影响（已核）**：`internal/analytics/catalog.go`（不引用 `SQLColumn`/role，投影自 snapshot）；`expected/catalog.json`（`grep role` 无命中）；`templates/**`（`grep dimension` 仅 reporting 无关文案）；`cmd/agui-emit/**`（其 schema 本就要求 `dim`）。

---

## 4. 主判据：前后对照实测（喂 `cmd/agui-emit`）

命令（`/tmp/r26-agui-emit` = `go build -o /tmp/r26-agui-emit ./cmd/agui-emit`；结果 fixture 为 5 个 query id → `[]`）：

```
/tmp/r26-agui-emit \
  -contract conformance/extensions/analytics.x6/expected/analytics.json \
  -results /tmp/r26-results.json
```

### BEFORE（改造前 golden，`exit 0` — 静默降级）

```
{"type":"CUSTOM","name":"analytics.columns","value":{"columns":[{"name":"status","role":"dimension"},{"agg":"count","name":"visit_count","role":"measure"}],"label":"按状态分组","queryId":"visits_by_status"}}
{"type":"CUSTOM","name":"analytics.params","value":{"params":[{"kind":"date","name":"from"},{"kind":"date","name":"to"}],"queryId":"visits_by_status"}}
```
- `role:"dimension"` 出现 **3** 次（未被识别）；`"layout"` 出现 **0** 次；params 无 `bound`。

### AFTER（改造后 golden，`exit 0`）

```
{"type":"CUSTOM","name":"analytics.columns","value":{"columns":[{"label":"status","name":"status","role":"dim"},{"agg":"count","label":"visit_count","name":"visit_count","role":"measure"}],"label":"按状态分组","queryId":"visits_by_status"}}
{"type":"CUSTOM","name":"analytics.params","value":{"params":[{"bound":{"anchor":"month"},"kind":"date","layout":"2006-01-02","name":"from"},{"bound":{"anchor":"month","months":1},"kind":"date","layout":"2006-01-02","name":"to"}],"queryId":"visits_by_status"}}
```
- `role:"dimension"` **0** 次；`role:"dim"` **3** 次、`role:"measure"` 6 次；`"layout":"2006-01-02"` **5** 行（每条 params 事件）；`"bound"` **5** 行。
- 列事件新增 `label`。

**两条判据均满足**：① `role` 不再是 `dimension`（→`dim`）② `params` 不再丢 `layout`/`bound`。事件总数前后均 10（5 query × columns+params），说明**未多未少**，是形状修复而非行为扩增。

---

## 5. schema error 数与**逐条归因**

校验工具（隔离安装，不改本仓/不动 go.mod）：

```
python3 -m pip install --quiet --target /tmp/r26-pylibs jsonschema
PYTHONPATH=/tmp/r26-pylibs python3 /tmp/r26-check-schema.py \
  cmd/agui-emit/analytics.schema.json \
  conformance/extensions/analytics.x6/expected/analytics.json group
```
（`/tmp/r26-check-schema.py` = 按归一化路径分桶的枚举器；`Draft202012Validator` + `check_schema` 元校验。）

### 5.1 数字

| 时点 | error 数 |
|---|---|
| 改造前 | **73** |
| 改造后 | **19** |

### 5.2 73 → 19 的逐类映射

| error 类 | 前 | 后 | 说明 |
|---|---|---|---|
| 顶层 `additionalProperties`（`app/dialects/spec_version/subject`） | 1 | **1** | 保留（§27.5 有意超集） |
| query 缺 `file` | 5 | **0** | 形态5 修复 |
| query 缺 `date_column` | 5 | **0** | 形态1 修复 |
| query `additionalProperties`（`entity/files/subject/table`） | 5 | **5** | 保留 |
| dim 列 `additionalProperties`（`keys`） | 3 | **3** | 保留（列级闭集） |
| 列缺 `label` | 9 | **0** | 形态2 修复 |
| dim 列 `role` enum 不符 | 3 | **0** | 形态4 修复 |
| query `order` 类型（string≠array） | 2 | **0** | 形态6 修复 |
| param `additionalProperties`（`window`） | 10 | **0** | 形态8：`window` 键已移除 |
| param 缺 `layout` | 13 | **3** | 形态8：10 个窗口参数已带；剩 3 个**值参数** |
| param 缺 `bound` | 13 | **3** | 同上，剩 3 个值参数 |
| measure 列 `additionalProperties`（`filter`） | 1 | **1** | 保留 |
| param `additionalProperties`（`value`） | 3 | **3** | 保留（值参数） |
| **合计** | **73** | **19** | |

### 5.3 残留 19 条的**逐条归因**（category 全部 = ① 本仓有意超集）

按 §5.1 的分组：

| # | 残留 error（归一化路径） | 条数 | 归因 | 理由 |
|---|---|---|---|---|
| 1 | 顶层 `additionalProperties` | 1 | **①** | `app/spec_version/subject/dialects` 是本仓独有寻址/身份键；`rejected_fields` 是**授权拒绝留痕**（既有语义）。§27.5 明令本批**不删**，登记为有意超集 |
| 2 | query `additionalProperties`（`entity/table/subject/files`） | 5 | **①** | `files`(map dialect→path) 是本仓**多方言寻址**所必需（§27.4-5 明令保留）；`entity/table/subject` 是该语句的语义身份（statement 只对 subject 正确） |
| 3 | dim 列 `additionalProperties`（`keys`） | 3 | **①** | 列级补零闭集：本仓**已有**语义。形态7 只是**新增** query 级 `rows`，⛔ 未按「删字段凑 schema」删除 `keys` |
| 4 | measure 列 `additionalProperties`（`filter`） | 1 | **①** | measure 作用域谓词，逐字保留语义（消费者可解释数字来源） |
| 5 | param `additionalProperties`（`value`） | 3 | **①** | 值参数（`p0`/`k_true`/`k_false`）：本仓把 enum/boolean **字面量**作为具名绑定参数发射，因为生成的 SQL 引用 `:p0`/`:k_true`/`:k_false`，执行器需要其值。sc-mini 契约**不建模**值参数（其 50 个参数全为窗口 date） |
| 6 | param 缺 `layout` | 3 | **①** | 同 #5：值参数**无窗口**，故无 `layout`。⛔ 未给文本参数硬塞日期 layout（那是「凑 schema」） |
| 7 | param 缺 `bound` | 3 | **①** | 同 #5：值参数无窗口，故无 `bound`（`bound` 要求 `anchor`，文本参数无锚点） |

> **残留全部为「本仓有意超集」（类别 ①），无 ② 能力缺口、无 ③ 真缺陷。**
> 关键：本批**没有**为了降 error 数而删除任何语义字段，**也没有**放宽 `analytics.schema.json`（该文件逐字节未改，`git status` 可证）。

---

## 6. 闸门活性证据（塞垃圾 → 变红 → 复原）

对**每一处**新增/修改的断言各注入一次垃圾，跑对应测试，确认变红后**逐字复原**（复原后全绿，见 §9）。命令形如 `go test ./internal/analytics/ -run <Test>`。

| 注入 | 注入点 | 目标断言 | 变红输出（原文节选） |
|---|---|---|---|
| **A** | `window.go`：删掉闭合边位移（`to = shiftBound(...)` → `_ = to`） | `TestWindowTravelsAsBoundParameters` | `parameter to bound = {Anchor:month ... Months:1 ...}, want {Anchor:month ... Months:0 ...}` |
| **B** | `sqlgen.go` `rowsOf`：函数开头 `return nil` | `TestZeroFillClosureTravelsWithTheManifest` | `by_status: rows skeleton = [], want [planned done lost]`（by_level/by_priority 同类） |
| **C1** | `sqlgen.go` `ManifestFileName` 返回 `sql/<id>.sqlite.sql` | `TestManifestMatchesTheConsumerContractShape` | `by_status: file = "sql/by_status.sqlite.sql", want "sql/by_status.sql"` |
| **C2** | `columnsOf`：`Bucket: d.Bucket` → `Bucket: ""` | 同上 | `by_month: dimension bucket = [... Bucket: ...], want a month bucket` |
| **D** | `columnsOf`：`Role: RoleDim` → `Role: "dimension"` | `TestManifestMatches...` **与** `TestZeroFill...` | `column status role = "dimension", want dim|measure` / `zero-fill closure = [], want [...]` |
| **E** | `rowsOf`：`Row{Key:k, Label:k}` → `Label:"GARBAGE"` | `TestZeroFillClosureTravelsWithTheManifest` | `row label "GARBAGE" != key "lost"` |

### 6.1 ⚠️ 注入 C1 **首轮未变红** —— 发现并修掉一处「同义反复断言」

C1 首轮 `ok`（**绿**）。原因：原断言写的是
```go
if q.File != analytics.ManifestFileName(q.ID) { ... }   // 与“被测函数”比较 ⇒ 恒真
```
即断言拿**被测函数自己**算期望值，任何对该函数的改动都不改变比较结果 —— 是**没有牙**的闸门。已改为**字面量**期望：
```go
wantFile := "sql/" + q.ID + ".sql"
if q.File != wantFile { ... }
```
改后 C1 正常变红（见上表）。**这是本批闸门活性检查的直接产出：一条断言在被证明为绿之前先被证明能红。**

### 6.2 golden 闸门本身

重生成**前**跑 `scc conformance --extension analytics.x6` 直接报红，即 golden 有牙的实证：
```
conformance failed: CONF-001 analytics.x6.artifact: 1 artifact(s) differ from their golden:
  first difference at analytics.json:13
  golden:          "entity": "Visit",
  generated:       "file": "sql/visits_by_status.sql",
```

---

## 7. 取样全集 + conformance 三要素

### 7.1 golden 取样全集（纪律 4）

- **目录族**：`conformance/extensions/analytics.x6/expected/**`。
- **枚举方式**：`find conformance/extensions/analytics.x6/expected -type f | sort`。
- **全集 = 12 个文件**：`analytics.json`、`catalog.json`、`sql/{customer_stats,scoped_total,visits_by_customer_level,visits_by_priority,visits_by_status}.{mysql,sqlite}.sql`。
- **是否含 v1 语料**：**否**。该扩展目录仅 `expected/`+`input/`+`manifest.yaml`；v1 语料不在本扩展内。
- **本批变更面**：上述 12 个中，**仅 `analytics.json` 变动**（`git status --short` 证）；`catalog.json` 与 10 个 `.sql` **逐字节不变**（⇒ 确系「形态层」改动，未碰 SQL 与授权投影）。

### 7.2 conformance 口径三要素（纪律 5）

| 口径 | 值 |
|---|---|
| **取样扩展** | 主：`analytics.x6`。旁证：逐扩展单跑 `reporting.x6` / `service.x6` / `wire.x6` / `presentation.x6`（`actions.x6` 见 §8.2） |
| **单跑 / 聚合** | 主判据用**单跑**（一扩展一次，裸 `--extension`：⚠️ 该参数**一次只吃一个值**，故不并列） |
| **是否带 `--level`** | **不带**（直调 `regress.sh build` 产出的二进制：`/tmp/scc-regress/integrate-sc-mini-501/scc conformance --extension analytics.x6`）。⛔ 未用 `--level 2` |

**实测数字**：
```
scc conformance --extension analytics.x6        → T0 compiler: 109 passed, 0 skipped
scc conformance --extension reporting.x6        → T0 compiler:  79 passed, 0 skipped
scc conformance --extension service.x6          → T0 compiler:  67 passed, 0 skipped
scc conformance --extension wire.x6             → T0 compiler:  51 passed, 0 skipped
scc conformance --extension presentation.x6     → T0 compiler:  77 passed, 0 skipped
```

### 7.3 二进制新旧（纪律 2）

所有 conformance 均用 `regress.sh build` 产出：`/tmp/scc-regress/integrate-sc-mini-501/scc`（`03:10` 构建，晚于全部源码改动）。仓库根 `./scc` **未使用**。

---

## 8. 未完成 / 不确定项（如实登记）

### 8.1 残留 19 条 schema error
已**全部**归因 ① 有意超集（§5.3）。**无** ② ③。但请 owner 知悉：其中 **9 条**（`#5/#6/#7`）源于「本仓 `params` 混装窗口参数与值参数」这一**结构性**差异 —— 契约的 `params` 只建模窗口 param。本批**未**拆分（拆分=改 SQL 绑定契约，超出「形态层」且任务未要求）。若后续要清零该 9 条，需 owner 裁决是否把值参数迁到独立的超集键。

### 8.2 `actions.x6` 单跑未能完成（环境性）
`$BIN conformance --extension actions.x6` 反复 `exit 137 / SIGTERM`（**非** `analytics` 相关：`grep -rn internal/analytics internal/conformance` 证实只有 `analytics.go`/`analytics_artifacts.go` 引用 analytics，见 §3 手段2 同类检索）。后台重试一次：运行 **2m43s 无完成、日志 size 固定 249B**（仅重复 `no frontend target requested`），已 kill（TaskStop）。**判据三问已核**：① 进程存在性（`ps` 被沙箱禁止）② 日志在变（mtime 03:21，内容增长）③ 非 shell 工具核实（`grep` 源码确认无依赖）。⇒ 登记为**环境未能执行**，非本批回归。其余 5 个扩展全部单跑通过。

### 8.3 `period: all` 的窗口语义未覆盖
本仓对非 nil window 一律发射 `from/to`（含 `period: all` → 空 `Bound{}`）；sc-mini 对 `all` 不发射 any params。本仓语料**无** `all` 查询，golden 不触发。**未在批次内修**（改 SQL 语义超出形态层）。登记。

### 8.4 `column label` 的“诚实”前提
本仓分析 spec **无列级 label 字段**，故 `label := name`（与 sc-mini 的 43/43 恒等一致）。若将来 spec 引入列级 label，须改为读该字段，否则 label 会与 name 脱钩。

### 8.5 `file` 是**名义**路径
`file = "sql/<id>.sql"` 按任务要求做**形态对齐**，但本仓实际产出的是 `sql/<id>.sqlite.sql` 与 `sql/<id>.mysql.sql`（双方言并存）。⇒ 契约里的单值 `file` **不指向磁盘上真实存在的文件**；一个真实宿主须结合 `files`(map) 选方言。这是「形态对齐」与「本仓多方言」的固有张力，登记。

---

## 9. 关键命令与输出（内嵌，供复现）

### 9.1 改动文件
```
$ git status --short
 M conformance/extensions/analytics.x6/expected/analytics.json
 M internal/analytics/sqlgen.go
 M internal/analytics/sqlgen_test.go
?? internal/analytics/window.go        # 新增：窗口求值（自持）
```
（`.workbuddy/skills/...zip` 为既有未跟踪文件，**非**本批。）

### 9.2 编译与「无跨轨 import」核实
```
$ go build ./...            → exit 0
$ go build ./internal/analytics/...   → exit 0
# 依赖面核实（file 里出现 `internal/lower` 仅在“来源注明”注释中，无 import 语句）
$ go list -deps ./internal/analytics | /usr/bin/grep 'internal/lower'   → 无输出（exit 1 = 不依赖）
$ /usr/bin/grep -n '^import' internal/analytics/window.go               → 无输出（exit 1 = window.go 无 import）
```

### 9.3 测试
```
$ go test -count=1 ./internal/analytics/... ./internal/conformance/... ./cmd/...
ok  .../internal/analytics    0.301s
ok  .../internal/conformance  4.504s
ok  .../cmd/agui-emit         1.676s
ok  .../cmd/scc               1.057s
```

### 9.4 golden 重生成（仅 analytics.json 变动）
```
$ S7A2_REGEN_SQL=1 /tmp/scc-regress/integrate-sc-mini-501/scc conformance --extension analytics.x6
  [regen] S7A2_REGEN_SQL: wrote 12 artifact(s) under conformance/extensions/analytics.x6/expected
$ git --no-pager diff --stat conformance/extensions/analytics.x6/
 .../expected/analytics.json | 137 ++++++++++++++------ (1 file, +102 −35)
```

### 9.5 schema 校验前后（分组，原文）
**前（73）**：
```
 x1  [additionalProperties] / :: ... ('app', 'dialects', 'spec_version', 'subject' were unexpected)
 x5  [required] /queries/<i> :: 'file' is a required property
 x5  [required] /queries/<i> :: 'date_column' is a required property
 x5  [additionalProperties] /queries/<i> :: ... ('entity', 'files', 'subject', 'table' were unexpected)
 x3  [additionalProperties] /queries/<i>/columns/<i> :: ... ('keys' was unexpected)
 x9  [required] /queries/<i>/columns/<i> :: 'label' is a required property
 x3  [enum] /queries/<i>/columns/<i>/role :: 'dimension' is not one of ['dim', 'measure']
 x1  [type] /queries/<i>/order :: 'key_asc' is not of type 'array'
 x10 [additionalProperties] /queries/<i>/params/<i> :: ... ('window' was unexpected)
 x13 [required] /queries/<i>/params/<i> :: 'layout' is a required property
 x13 [required] /queries/<i>/params/<i> :: 'bound' is a required property
 x1  [additionalProperties] /queries/<i>/columns/<i> :: ... ('filter' was unexpected)
 x1  [type] /queries/<i>/order :: 'value_desc' is not of type 'array'
 x3  [additionalProperties] /queries/<i>/params/<i> :: ... ('value' was unexpected)
total errors: 73
```
**后（19）**：
```
 x1  [additionalProperties] / :: ... ('app', 'dialects', 'spec_version', 'subject' were unexpected)
 x5  [additionalProperties] /queries/<i> :: ... ('entity', 'files', 'subject', 'table' were unexpected)
 x3  [additionalProperties] /queries/<i>/columns/<i> :: ... ('keys' was unexpected)
 x1  [additionalProperties] /queries/<i>/columns/<i> :: ... ('filter' was unexpected)
 x3  [additionalProperties] /queries/<i>/params/<i> :: ... ('value' was unexpected)
 x3  [required] /queries/<i>/params/<i> :: 'layout' is a required property
 x3  [required] /queries/<i>/params/<i> :: 'bound' is a required property
total errors: 19
```

### 9.6 改造后 golden 关键片段（`visits_by_status`，节选）
```json
{
  "id": "visits_by_status",
  "label": "按状态分组",
  "file": "sql/visits_by_status.sql",
  "entity": "Visit", "table": "visits", "subject": "finance",
  "files": { "mysql": "sql/visits_by_status.mysql.sql", "sqlite": "sql/visits_by_status.sqlite.sql" },
  "date_column": "created_at",
  "columns": [
    { "name": "status", "role": "dim", "label": "status", "keys": ["planned","done","lost"] },
    { "name": "visit_count", "role": "measure", "label": "visit_count", "agg": "count" }
  ],
  "params": [
    { "name": "from", "kind": "date", "layout": "2006-01-02", "bound": { "anchor": "month" } },
    { "name": "to",   "kind": "date", "layout": "2006-01-02", "bound": { "anchor": "month", "months": 1 } }
  ],
  "order": [ { "name": "status" } ],
  "rows": [ { "key": "planned", "label": "planned" }, { "key": "done", "label": "done" }, { "key": "lost", "label": "lost" } ]
}
```

---

## 10. 结论强度声明

- 「8/8 落地」「73→19」「role 3→0」均为**机器实测**（命令与输出内嵌 §9）。
- 「无其它 role 读者」「无跨轨 import」用**两种独立检索**核实（§3、§9.2），判据「没采到 ≠ 不存在」已遵守。
- `actions.x6` 未能执行、`period:all` 语义、值参数结构差异均已**如实登记**（§8），未以「已覆盖」代替。
- 本批**未**修改 `cmd/**`、`templates/**`、`internal/lower/**`、`manifest.yaml`、`PROGRESS.md`、schema（`git status` 为证）；⛔ 未 `git add`/`commit`，改动留工作区由 lead 代提。
