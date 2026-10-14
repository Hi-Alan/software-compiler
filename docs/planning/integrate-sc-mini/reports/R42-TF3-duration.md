# R42-TF3-duration —— `duration` measure 的 lowering 与语料正例

**性质**：实现 + 验收报告（本批 `T-F3`，第 2 次派发）。自包含。
**开工 HEAD** = `40afa87`（`git rev-parse --short HEAD`）· **收工 HEAD** = `28bc511`。
> ⚠️ 中途 `HEAD` 前移（`40afa87 → 28bc511`），全部为 `docs/planning/**` 纯文档提交（`§56`–`§59`，含 `D-24`/`D-25`）——**无代码**，与本批工作区不冲突。本报告的行号取自**当前工作区**（`28bc511` 基础上的在途改动）。
> 🔴 `D-25`（`§59`）在我这批工作期间落盘并**收窄授权面**：见 §6「授权面：按 lead 指令冻结」。

---

## 1. `duration` 的逐字 SQL 语义（含 sc-mini 出处）

**仓库归属**：以下「sc-mini 侧」= `/Users/edo/Projects/sc-mini`（只读参照）；「本仓」= 本 worktree。

| 项 | 逐字形态 | 出处（sc-mini 侧） |
|---|---|---|
| 定义 | `projectMeasureDuration` 建 `tir.DurationPlan{JoinAlias:"dur0", SubqueryTable, CorrelateColumn, FromDateColumn, ToColumn, Pick}` | `internal/pass/analytics.go:527-560`（调用点 `:122-126`） |
| 内层 | `INNER JOIN (\n  SELECT <相关列>, MIN(<日期列>) AS first_on\n  FROM <相关表>\n  GROUP BY <相关列>\n) AS dur0 ON dur0.<相关列> = <主表>.<相关列>` | `internal/render/pipeline/analytics.go:258-262`（**Go 硬编码 `fmt.Sprintf`，非模板**） |
| 外层（avg） | `COALESCE(AVG(<日期差>), 0)`，日期差 = `target.DateDiffDaysExpr("dur0.first_on", "<主表>.<to列>")` | `:465-470` + `:254` |
| 外层（median） | `COALESCE(_median, 0)`，整条内联为 median 子查询（join 只在子查询内） | `:263-276`；模板 `templates/sql/overlays/query.sql.tmpl:15-22` |
| 日期差词汇 | `date_diff_days: "CAST((julianday({end}) - julianday({start})) AS INTEGER)"`（单 dialect，SQLite） | `internal/render/lang.go:85-94` + `templates/sql/target.yaml:42-43` |
| 窗口 | 非 median 分支把窗口谓词追加到**外层 WHERE**（`<date> >= :from AND <date> < :to`） | `:284-288` |

🔴 **语义核心（内层 `INNER JOIN`）**：主表中**无匹配相关行**的行被**整体丢弃**（不补 NULL）。
⚠️ **一处需如实登记的语义事实**（我按 `D-25`/`§59.6` 口径复核时发现，供 lead 校正任务书原话）：对 `duration` 唯一允许的两个 agg（`avg`/`median`）而言，**`INNER JOIN` 与 `LEFT JOIN` 的数值结果相同**——未匹配行的日期差为 `NULL`，而 `AVG`/median 都跳过 `NULL`。⇒ 「决定聚合分母」在**数值层不成立**；`INNER JOIN` 的**判别面是 SQL 文本**（`INNER` vs `LEFT`），这恰是 artifact golden 的逐字节比对所能捕获的（本报告实验 v 即验证：改 `INNER→LEFT` ⇒ 两个 duration golden 同时变红）。⇒ 判别性语料仍以**逐字节钉住 `INNER JOIN` 子查询形态**为实现；本报告不主张「数值可分辨」。

---

## 2. 触发计数与 `analytics.x6` 数值变化

| 指标 | 改前 | 改后 |
|---|---|---|
| 语料中 `duration:` 声明数（`analysis.yaml`） | **0** | **1**（`duration_decision_days`，`analysis.yaml:175`） |
| 仓内 `duration:` 声明总数（含单测 spec） | 0 | **4**（语料 1 + `sqlgen_test.go` 3 个测试 spec） |
| `analytics.x6`（`--level all`，T0 compiler） | **115** | **117**（+2 = 两个新 duration sql artifact） |
| `PRES-066` / `PRES-068` | 均 `StatusReserved`、**无 raiser** | 均 `StatusActive`、**有 raiser**（见 §5） |

---

## 3. 六个必做实验（逐字命令与输出）

二进制：`go build -o /tmp/scc-tf3/scc ./cmd/scc`（独立构建，每次实验前重建）。
口径：单扩展单跑，`--level all`（= level 2；⚠️ 与 `--level 1` 的 T0 计数**不可混用**）。

### (i) 常态
```
$ /tmp/scc-tf3/scc conformance --level all --extension analytics.x6 | grep 'T0 compiler'
  T0 compiler: 117 passed, 0 skipped
```
（其它扩展见 §5 的「改后」列，均不变。）

### (ii) 🔴 缺省即失败（sqlite 臂）
```
$ cp templates/laravel.v2/target.v2.yaml /tmp/scc-tf3/target.v2.yaml.bak   # sha256=b5dab172…
$ # 删除 storage.date_diff_days 下的 sqlite 行（保留 mysql）
$ /tmp/scc-tf3/scc conformance --level all --extension analytics.x6
conformance failed: CONF-001 analytics.x6.artifact: query duration_decision_days:
  measure decision_days: target laravel declares no sqlite spelling for storage.date_diff_days
$ # 还原
$ diff -q templates/laravel.v2/target.v2.yaml /tmp/scc-tf3/target.v2.yaml.bak && echo IDENTICAL
IDENTICAL            # 还原后 sha256 = b5dab1725afc1975e432c85fc1c398c7733167088f585976cfc097574ffd62ab
```
✅ 必须变红，且错误**指名 `storage.date_diff_days`**；还原后 sha256 逐字复原。

### (iii) 🔴 缺省即失败（mysql 臂）
```
$ # 删除 storage.date_diff_days 下的 mysql 行（保留 sqlite）
$ /tmp/scc-tf3/scc conformance --level all --extension analytics.x6 ; echo EXIT=$?
EXIT=1
conformance failed: CONF-001 analytics.x6.artifact: query duration_decision_days:
  measure decision_days: target laravel declares no mysql spelling for storage.date_diff_days
$ diff -q templates/laravel.v2/target.v2.yaml /tmp/scc-tf3/target.v2.yaml.bak && echo IDENTICAL
IDENTICAL
```
✅ **只删一臂即变红**（两臂独立必需）⇒ 证「双 dialect 真的是双臂」；还原后 sha256 复原。

### (iv) 往新 golden 里塞垃圾
```
$ cp …/expected/sql/duration_decision_days.sqlite.sql /tmp/scc-tf3/dur-sqlite.bak
$ printf 'GARBAGE-NOT-SQL\n' >> …/expected/sql/duration_decision_days.sqlite.sql
$ /tmp/scc-tf3/scc conformance --level all --extension analytics.x6 ; echo EXIT=$?
EXIT=1
  first difference at sql/duration_decision_days.sqlite.sql:12
  golden:    GARBAGE-NOT-SQL
  generated:
$ cp /tmp/scc-tf3/dur-sqlite.bak …/expected/sql/duration_decision_days.sqlite.sql   # 还原
```
✅ `CONF-001` 指出**首个差异位置**（文件名 + 行号 + 两侧内容）；还原。

### (v) 语义突变（`INNER JOIN` → `LEFT JOIN`，仍合法）
```
$ cp internal/analytics/sqlgen.go /tmp/scc-tf3/sqlgen.go.bak   # sha256=23c55f1c…
$ # durationJoin 的 "INNER JOIN (" 改为 "LEFT JOIN ("（合法 SQL，语义不同）
$ go build -o /tmp/scc-tf3/scc ./cmd/scc
$ /tmp/scc-tf3/scc conformance --level all --extension analytics.x6 ; echo EXIT=$?
EXIT=1
conformance failed: CONF-001 analytics.x6.artifact: 2 artifact(s) differ from their golden:
  first difference at sql/duration_decision_days.mysql.sql:5
  golden:    INNER JOIN (
  generated: LEFT JOIN (
  first difference at sql/duration_decision_days.sqlite.sql:5
  golden:    INNER JOIN (
  generated: LEFT JOIN (
$ cp /tmp/scc-tf3/sqlgen.go.bak internal/analytics/sqlgen.go   # 还原，sha256 复原
```
✅ 语义突变必须变红，且**只有两个 duration golden 变红** ⇒ 证明该语料是 `INNER JOIN` 语义的**判别器**；还原后 sha256 复原。

### (vi) 架构合规自证（零新增词法泄漏）
```
$ /usr/bin/grep -cE 'sqlite|mysql' internal/analytics/sqlgen.go
2          # 改前 = 2，改后 = 2（仅 DialectSQLite/DialectMySQL 两个常量，无新增）
$ /usr/bin/grep -rnE 'julianday|DATEDIFF|date_diff' internal/analytics/*.go | grep -v _test.go
（仅 sqlgen.go 的**注释**提及，无一处是拼写）  # 引擎词只出现在 templates/laravel.v2/target.v2.yaml
```
✅ `internal/analytics` 内**零新增引擎词法**；date-diff 的引擎拼写只落在 target 侧 `storage.date_diff_days.{sqlite,mysql}`（`target.v2.yaml:204-206`）。

---

## 4. 验收（改前 → 改后两次数值）

二进制度量均用 `/tmp/scc-tf3/scc`（独立构建），**单扩展单跑**，T0 compiler 口径。

| 口径 | 改前 | 改后 | 命令 |
|---|---|---|---|
| `go test -count=1 ./...` | ok **20** / FAIL **0** | ok **20** / FAIL **0** | 聚合 |
| `analytics.x6` | **115** | **117** | `conformance --level all --extension analytics.x6` |
| 裸跑（无参数，level 0） | **50** | **50** | `conformance` |
| `presentation.x6` | 77 | 77 | `--level all --extension presentation.x6` |
| `wire.x6` | 51 | 51 | 同上 |
| `reporting.x6` | 79 | 79 | 同上 |
| `service.x6` | 67 | 67 | 同上 |

- 🔴 **`actions.x6` 未执行**：本机该扩展 T1 容器层反复 **137**（`scc-acceptance-php:8.4` 在 composer 阶段被 SIGKILL），**已知环境问题**。如实登记「未执行 + 原因」，未为使其变绿改任何东西。
- ⚠️ **口径写全**：以上数值**测于工作区（`28bc511` + 本批在途改动）**，均为**单跑**（非 `go test ./...` 聚合）且**带 `--level all`**；`--level all` 被映射为 level 2，与 `--level 1`（T0=25）**不同源，不可混用**。
- 二进制：`/tmp/scc-tf3/scc`（`/tmp/scc-tf3/scc version` → `scc 0.3.0-rc.1`）。

### 改动面（`git diff --numstat`，含新增文件）

```
41	0	conformance/extensions/analytics.x6/expected/analytics.json
13	0	conformance/extensions/analytics.x6/expected/catalog.json
42	0	conformance/extensions/analytics.x6/input/analysis.yaml
18	0	conformance/extensions/analytics.x6/input/business.ir.yaml
117	0	internal/analytics/compile.go
139	0	internal/analytics/sqlgen.go
187	0	internal/analytics/sqlgen_test.go
51	5	internal/analytics/types.go
102	3	internal/analytics/validate.go
2	2	internal/conformance/agui_e2e_test.go
3	0	internal/conformance/testdata/agui-e2e/events_all.ndjson
19	0	internal/conformance/testdata/agui-e2e/gen_results.py
5	0	internal/conformance/testdata/agui-e2e/results.json
2	2	internal/diagnostic/codes.go
18	0	internal/render/v2/target.go
14	0	templates/laravel.v2/target.v2.yaml
?? conformance/extensions/analytics.x6/expected/sql/duration_decision_days.mysql.sql   (新)
?? conformance/extensions/analytics.x6/expected/sql/duration_decision_days.sqlite.sql  (新)
```

**16 个 tracked + 2 个新 golden = 18 files**（⚠️ **超过 §8-② 的 12**；按任务书要求**逐条说明连带关系**，未把改动拆碎）：

| # | 文件 | 必要性 |
|---|---|---|
| 1 | `internal/analytics/types.go` | 语言层：`Measure.Duration *MeasureDuration` + `DurationFrom` + `DurationPicks/DurationWindows` 闭集（sc-mini `types.go:186-199`/`:86-91`）。 |
| 2 | `internal/analytics/compile.go` | IR 层：`MeasureIR.Duration *DurationIR` + `DurationIR` 载体 + 填充 `compileDurationIR` + `grantsFor` 登记（照 `Per`/`PerColumn` 范式）。 |
| 3 | `internal/analytics/validate.go` | 校验层：`validateMeasureDuration`（raise `PRES-066`/`PRES-068`，复用 `PRES-061/062/034`）+ `validateMeasures` 增 `snap` 形参。 |
| 4 | `internal/analytics/sqlgen.go` | 渲染层：`buildDuration`/`durationJoin`/`durationDiff`/`durationMeasureExpr` + `SQLVocabulary.DateDiffDaysExpr` + `afterFrom` 槽。 |
| 5 | `internal/render/v2/target.go` | `SQLVocabulary` 的 target 实现：`DateDiffDaysExpr` + `StorageDesc.DateDiffDays`。 |
| 6 | `templates/laravel.v2/target.v2.yaml` | **target 侧**词汇（守 `D-20`）：`storage.date_diff_days.{sqlite,mysql}` 双臂。 |
| 7 | `internal/diagnostic/codes.go` | `PRES-066`/`PRES-068` `Reserved→Active`（有 raiser 必须同批翻，受 `analysis_codes_test.go` 强制）。 |
| 8 | `conformance/…/input/analysis.yaml` | 语料正例 `duration_decision_days`（判别性，见 §4.1）。 |
| 9 | `conformance/…/input/business.ir.yaml` | **连带**：判别性语料需**跨实体**（见 §4.1）⇒ 新增 `Deal` 实体 + `Customer.deals` 互反（KERN-011）。 |
| 10 | `conformance/…/expected/analytics.json` | **连带**：新增 query 的 manifest（`S7A2_REGEN_SQL` 重生成，纯追加 +41 行）。 |
| 11 | `conformance/…/expected/catalog.json` | **连带**：`Deal` 两字段进 catalog（纯追加 +13 行）。 |
| 12–13 | `conformance/…/expected/sql/duration_decision_days.{sqlite,mysql}.sql` | **连带**：新 golden（重生成，⛔ 非手写）。 |
| 14 | `internal/conformance/agui_e2e_test.go` | **连带**：既有断言语料 query 数为 `8` ⇒ 新语料使其为 `9`（**等值更新**，非放宽）。 |
| 15 | `internal/conformance/testdata/agui-e2e/results.json` | **连带**：e2e 结果 fixture 必须覆盖 manifest 全部 query ⇒ 用 `gen_results.py` **真执行 SQL** 生成 `duration_decision_days`（值 `18.333…` = 55/3，纯追加 +5 行）。 |
| 16 | `internal/conformance/testdata/agui-e2e/gen_results.py` | **连带**：`gen_results.py` 的种子无 `deals` 表 ⇒ 加 schema + 种子（否则无法真执行新 query）。 |
| 17 | `internal/conformance/testdata/agui-e2e/events_all.ndjson` | **连带**：`AGUI_E2E_REGEN=1` 重生成事件 golden（纯追加 3 行）。 |
| 18 | `internal/analytics/sqlgen_test.go` | 回归守卫：`INNER JOIN` 逐字 lowering（双 dialect）+ median 全查询形态 + fail-closed + 未知 dialect。 |

> 连带链：**新增一条语料 query** ⇒ 必然改 `analytics.json` + 2 个 sql golden + `agui-e2e` 的 `results.json`/`events_all.ndjson`/`agui_e2e_test.go` 计数；**判别性要求跨实体** ⇒ 再连带 `business.ir.yaml`/`catalog.json`/`gen_results.py`。无可拆碎项。

### 4.1 判别性语料的设计与「跨实体」的必要性

- 语料 query：`duration_decision_days`（`entity: Deal`，`duration.from.entity: Visit`，`correlate: customer`，`to_field: closed_on`），**逐字镜像 sc-mini 权威 exemplar** `avg_decision_days_this_month`（sc-mini `examples/agent-analytics/analysis.yaml:171-187`）。
- **为何必须跨实体**：若 `from.entity == 查询实体`，内层子查询 `GROUP BY <相关列>` 必然覆盖每一行的相关列值 ⇒ **任何行都不会被丢弃**，`INNER JOIN` 退化。**只有当查询实体可缺相关行**（Deal 的客户无 Visit）时，`INNER JOIN` 的丢行语义才有作用面。⇒ 判别性语料要求 `from.entity ≠ 查询实体`，本仓 `analytics.x6` fixture 原只有 `Customer`/`Visit` 两实体 ⇒ 必须新增 `Deal`（连带 #9）。
- ⚠️ 如 §1 所述：对 `avg`/`median`，丢行与留 NULL 的**数值结果相同**，故判别只在**字节层**（实验 v 已验证）。本报告如实登记这一 nuance，供 lead 校正 `§57` 任务书的「决定聚合分母」表述。

---

## 5. `PRES-066` / `PRES-068` 的 raise 点与 Status 翻转

**raise 点**：`internal/analytics/validate.go:490` `validateMeasureDuration`（由 `validateMeasures` 于 `:404` 逐 measure 调用，`m.Duration != nil` 时进入并在其后 `continue`）。

| 码 | 覆盖（本仓 `validate.go`） | 参照 sc-mini |
|---|---|---|
| `PRES-066` | `duration`+`field` 互斥；agg ≠ avg/median；`to_field` 空/未声明/非时序；`from.entity` 空；`pick`/`window` 越界 | sc-mini `validate.go:531-611` 的 `PRES066` 诸项 |
| `PRES-068` | `duration`+`per`；`duration`+`filter` | sc-mini `:541`/`:545` |
| （复用） | `from.correlate` 非共享引用对 → `PRES-061`；`from.date_field` 非时序 → `PRES-062`；`from.entity` 未声明 → `PRES-034` | sc-mini `:590/:594-599/:585` |

**Status 翻转**：`internal/diagnostic/codes.go` 的 `PRES-066`/`PRES-068` 由 `StatusReserved` → `StatusActive`（同批）。
**强制依据**：`internal/diagnostic/analysis_codes_test.go:154-203`（`TestActiveAnalysisCodesHaveARaisingSite` 扫全仓非测试 Go 源，Reserved 码有 raiser ⇒ 变红）。
> 任务书原文的 `codes.go:288/289` 为 `R39` 行号（`01e37eb`）；本工作区实际为 `codes.go:288/289`（未漂移）。

---

## 6. 授权面：按 lead 指令冻结（`D-25` / `§59.5` 收窄）

⚠️ 开工后 `HEAD` 前移，落盘了 `D-24`（`§58`）与 `D-25`（`§59`），**收窄授权口径**（Model O：仅**输出**才需授权）：
- `§59.2` 列出 `T-F4`/`T-F5` 的 5 处检查将回退，`§59.6` 的操作化明确 **`duration` 三处 = 2 保留 / 1 移除**（`to_field`、`from.date_field` 保留；`from.correlate` 待 `T-F6` 移除）。
- `§59.5` 明确指示本 agent：**保留已加的 3 处、不改不删**（`T-F6` 需「改前」参照），⛔ **不为它们新增断言会拒绝的测试**。

**我实际落的授权面**（与 `§59.5` 实测描述**逐条一致**：3 处 `rejectField` + 3 处 `consumed`）。均为**我在本批加码**，行号取自当前工作区（`git diff --numstat -- internal/analytics/compile.go` = `117 0`）：

| # | 落点 | 检查（`rejectField`，`文件:行号`） | 读到什么 | 登记（`grantsFor.consumed`，`文件:行号`） | 性质（`§59.6`） |
|---|---|---|---|---|---|
| ① | `m.Duration.ToField` | `compile.go:670` | 查询实体 `ent` 的 allowed（`isAllowed(allowed, …)`，`allowed` = `snap.QueryableFields(ent.Name, subject)`） | `compile.go:815`（登记在 `ent`） | 参与 `AVG(to − min(from.date))` ⇒ **输出** ✅ 保留 |
| ② | `from.Correlate` | `compile.go:675` | 查询实体 `ent` 的 allowed（照 `T-F5` 对 `r.Correlate` 的口径） | `compile.go:818`（登记在 `ent`） | **仅作连接键**（门控，值不进输出）⇒ `§59.6` 定为**待移除**（🔴 **留待 `T-F6`，本批不处置**） |
| ③ | `from.DateField` | `compile.go:688` | **宿主实体 `fromEnt`** 的 allowed（`snap.QueryableFields(fromEnt.Name, subject)`，host-correct） | `compile.go:822`（仅当 `from.Entity == ent.Name`；跨实体时不登记，见下） | 经 `MIN()` 参与同一算术 ⇒ **输出** ✅ 保留 |

**② 的去留待 `T-F6` 判定**（按 `D-25`「仅输出才需授权」）：`from.Correlate` 的值**不进入输出**，按 `D-25` 属**不需授权**；但按 lead 指令本批**保留不动**，仅作 `T-F6` 的「改前」参照。⛔ 本批**未**自行判定去留、**未**写「已按 Model O 收窄」。

**未为这 3 处写任何「断言它们会拒绝」的测试**（守 `§59.5`）：
```
$ git diff --numstat -- internal/analytics/compile_test.go
（空输出）           # 本批对 compile_test.go 零改动
```
⇒ `compile_test.go` 保持 0 改动，`T-F6` 收窄 `②` 时无需重写任何断言。

⚠️ **跨实体登记的客观结构限制（如实登记，⛔ 未处置）**：`FieldGrant`（`compile.go:178-183`）**无 entity 字段**，`grantsFor`（`:793`）只枚举**查询实体**的字段名 ⇒ **跨实体的 `from.date_field` 无法进 grant 清单**。此限制 `§58.2`（`D-24`）已判定「不再是缺口」（机械列无需登记），但 `§59.6` 认为 `from.date_field` **需**授权 ⇒ 该字段的**登记**面仍是空白。⇒ 登记给 `T-F6`，本批不处置。

**跨实体读取点登记（§2.1-3，一行一个 `文件:行号`，⛔ 不处置）**：
- `internal/analytics/compile.go:696` —— `CorrelateColumn: fromEnt.columnFor(from.Correlate)`（与 `:571` `compileRequire` 的 `On` 同法：两侧均由 `ref.Target` 经 `naming.FKName` 机械推导，**非用户声明字段** ⇒ 按 `D-24` 不检查、不登记）。
- `internal/analytics/sqlgen.go:771` `durationJoin` —— 内层 `SELECT <fromEntity.correlate列>, MIN(<fromEntity.date列>) FROM <fromTable> GROUP BY <fromEntity.correlate列>`：读 **from 实体的物理列**（`correlate` 为机械 FK；`date` 为用户声明字段，其授权在 `compile.go:686` host-correct 检查）。
- `internal/analytics/sqlgen.go:825`（`buildComposed` 的 `afterFrom` 注入）—— 外层的 `ON dur0.<col> = <q.Table>.<col>` 读**查询实体**的机械 FK 列（`D-24` 排除）。

> 未新增任何针对「ON 条件机械 FK 列」的 `rejectField`/`grantsFor`（守 `§2.1-1`/`D-24`）。

---

## 7. 实现要点（五层）

1. **语言**：`types.go` `Measure.Duration *MeasureDuration`；`MeasureDuration{From,ToField}`；`DurationFrom{Entity,Correlate,DateField,Pick,Window}`；闭集 `DurationPicks=[min]`、`DurationWindows=[all]`。
2. **IR**：`compile.go` `MeasureIR.Duration *DurationIR`（`:131` 区段）+ `DurationIR`（承载已解析的物理列）+ 填充 `compileDurationIR`（`:664`）。**`DurationIR` 只在 `analytics.ir.json`（IR）出现，不进 `analytics.json`（manifest）** ⇒ 无 schema/契约面变化（见下）。
3. **校验**：见 §5。
4. **词法**：`SQLVocabulary.DateDiffDaysExpr(dialect)`（`sqlgen.go:61` 接口）+ `target.go:644` 实现 + `target.v2.yaml:204-206` 双臂。**带 `dialect` 参数**（date-diff 含 engine-specific 词法，同 `KeyCastExpr`/`BucketExpr`/`LinkExpr` 先例）。
5. **渲染**：`sqlgen.go` `buildDuration`（`:733`）—— `avg` 走表达式形态（`buildComposed` 经 `afterFrom` 注入 `INNER JOIN`，`:825`），`median` 走整查询形态（复用既有 `AggregateQuery("median")`，`{table}=<主表>\n<INNER JOIN>`）。两形态的**共用**部件：`durationJoin`（`:771`，逐字镜像 sc-mini `joinSQL`）、`durationDiff`（`:782`）。agg 形态**靠库询问词汇**判定（`AggregateExpr` 是否命中），**不比对 Go 侧 agg 名单**。
   - 🔴 **fail-closed**（照 `T-F2` `per` 先例）：`len(q.Measure) != 1` 且有 duration ⇒ `buildDuration` **返回 error**（`sqlgen.go:558-567`），不静默丢兄弟 measure。

### 7.1 `cmd/agui-emit/analytics.schema.json` 键登记（§3-3 纪律）
- 我新增的 `MeasureIR.Duration` 是 **IR 内部键**（`json:"duration,omitempty"` 仅出现在 `analytics.ir.json`），**不在**消费者契约的 `analytics.json`（`SQLManifest`）里 ⇒ **不影响** schema。
- schema 确有 `column.duration: boolean`（`analytics.schema.json:146-149`）与 `column.per`/`column.link_days`。**本仓 `SQLColumn` 不产出**这三个键——与 `T-F2` 完全同形（`per` 亦未产出）。**仓内消费点：无**（`agui_e2e_test.go:427-476` 只校验 `role`）。⇒ **登记：无新增未声明键，无需扩 schema**。

---

## 8. 未完成 / 不确定项（如实登记，⛔ 不得写成已达成）

1. 🔴 **`INNER JOIN` 丢行对 `avg`/`median` 数值不可分辨**（§1）：任务书 `§57` 的「决定聚合分母」在数值层不成立；判别面是 **SQL 文本**（实验 v 已证）。请 lead 校正 `§57` 表述。
2. ⚠️ **跨实体 `from.date_field` 的 grant 登记面空白**（§6）：`grantsFor`/`FieldGrant` 无法表达跨实体 ⇒ 归 `T-F6`。
3. ⚠️ **`from.correlate` 的授权检查按 `§59.5` 冻结保留**，但 `§59.6` 将其定为**待移除**（1/3）⇒ 本批**保留**（供 `T-F6` 作「改前」参照），未加断言它的测试。
4. ⚠️ **`actions.x6` 未执行**（本机容器层 137）。
5. ⚠️ **文件数 18 > 12**：见 §4 的逐条连带说明（无拆碎空间）。
6. ⚠️ `duration` 的 **`median` 形态**复用本仓既有 `storage.aggregates.median.query`（窗口函数式），**非** sc-mini 的 `LIMIT/OFFSET` 内联式——本仓 median 早已是窗口函数拼写（`target.v2.yaml:107-112`），沿用可保持**单一 median 拼写**。⇒ 与 sc-mini **结构等价、拼写不同**，如实登记。
7. ⚠️ **未在本仓端到端执行 duration SQL**（T1/T2 未跑）：语义为**直证 sc-mini 源码** + 本仓 artifact 逐字节 golden；`duration_decision_days` 的**数值**仅经 `gen_results.py` 对 SQLite 真执行得 `18.333…`（`results.json`）。

---

## 9. 锚点

| 项 | 值 |
|---|---|
| 开工 `HEAD` | `40afa87` |
| 收工 `HEAD` | `28bc511`（中途 `40afa87→28bc511` 均为 `docs/planning/**` 纯文档） |
| 分支 | `integrate/sc-mini` |
| 二进制 | `/tmp/scc-tf3/scc`（`scc 0.3.0-rc.1`） |
| `target.v2.yaml` 改后 sha256 | `b5dab1725afc1975e432c85fc1c398c7733167088f585976cfc097574ffd62ab` |
| `sqlgen.go` 改后 sha256 | `23c55f1c4755a048669965e370324db4bb18a98749039cf10945afc8a1968f99` |
