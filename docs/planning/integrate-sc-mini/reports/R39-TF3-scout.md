# R39-TF3-scout —— `T-F3`（`duration`）派发前只读取证

**性质**：🔴 只读。本轮**只新增本文**；未改任何源码/语料/golden/既有文档，未 `git add`/`commit`，未跑测试、未重建二进制。
**用途**：为下一批 `T-F3`（`duration` measure 落地）写任务书提供**语义 + 落点 + 行号 + 判据**。

## 0. 版本锚点与纪律（阅读全文前必读）

| 项 | 值 |
|---|---|
| 本仓 HEAD | `01e37ebf402deecc1cbc3c7feef4b7e481ead9e6`（`git log -1 --format='%H'`） |
| 分支 | `integrate/sc-mini` |
| 只读参照 | `/Users/edo/Projects/sc-mini`（下称 **sc-mini 侧**） |

🔴 **另一 agent 正在同工作树改**（`git status --short` 实测）：
```
 M internal/analytics/compile.go
 M internal/analytics/sqlgen.go
 M internal/analytics/sqlgen_test.go
 M internal/render/v2/target.go
 M templates/laravel.v2/target.v2.yaml
 M conformance/extensions/analytics.x6/expected/analytics.json
 M conformance/extensions/analytics.x6/input/analysis.yaml
?? conformance/extensions/analytics.x6/expected/sql/per_avg_amount.{sqlite,mysql}.sql
```
⇒ **凡引用本仓 `internal/analytics/**` 与 `internal/render/v2/target.go`、`templates/laravel.v2/target.v2.yaml` 的行号，一律取自 `git show HEAD:<file>` / `git grep … HEAD`，并显式标 `HEAD=01e37eb`**。`internal/analytics/types.go`、`internal/analytics/validate.go`、`internal/diagnostic/codes.go`、`internal/diagnostic/analysis_codes_test.go` 当前**工作区无在途改动**（`git status --short -- <file>` 空），但仍按 HEAD 取证。

**纪律**：引用 sc-mini 侧路径/行号**均写「sc-mini 侧」**；引用本仓路径写「本仓」。

---

## 1. 问 A —— sc-mini 侧 `duration` 的权威 SQL 语义

**结论**：`duration` 的权威语义 = **「对每个查询行，取该行相关实体（`from.entity`）中 `pick=min` 的相关日期（内层 `GROUP BY 相关系数列` 求 `MIN(日期)` 的 INNER JOIN），再对 `to_field - 该 min 日期` 的**整天数差**做外层 `AVG`」**；`agg=median` 时**整条 SQL 内联为一次 median 子查询**。

### A.1 投影入口（定义）

内嵌命令与输出（sc-mini 侧，工作区）：
```
$ /usr/bin/grep -rn 'projectMeasureDuration' /Users/edo/Projects/sc-mini/internal/pass/analytics.go
123:            if !projectMeasureDuration(be, q, ent, m, &col, &qp, mpath, bag) {
527:func projectMeasureDuration(be *tir.Backend, q *analytics.Query, qEnt *tir.Entity, m *analytics.Measure, col *tir.SelectCol, qp *tir.QueryPlan, path string, bag *diagnostics.Bag) bool {
```
- **定义**：`sc-mini 侧 internal/pass/analytics.go:527-560`（`projectMeasureDuration`）。
- **调用点**：`sc-mini 侧 internal/pass/analytics.go:122-126`（measure 循环内，先于 `m.Per` 分支 `:127-137`）。

逐字形态（sc-mini 侧 `internal/pass/analytics.go:544-558`）：
```go
col.Duration = &tir.DurationPlan{
    JoinAlias:       "dur0",
    SubqueryTable:   fromEnt.Table,
    CorrelateColumn: innerF.Column,
    FromDateColumn:  dateF.Column,
    ToColumn:        toF.Column,
    Pick:            from.Pick,
}
if m.ShareAbove != nil { col.ShareAboveDays = *m.ShareAbove }   // ← 本批范围不含 share_above
qp.DurationScalar = true
if m.Agg == bir.AggMedian { qp.DurationInline = true }
```
- 载体结构：`sc-mini 侧 internal/tir/analytics.go:92`（`SelectCol.Duration *DurationPlan`）、`:93`（`ShareAboveDays int`）、`:97-104`（`DurationPlan{JoinAlias,SubqueryTable,CorrelateColumn,FromDateColumn,ToColumn,Pick}`）。
- 查询级旗标：`sc-mini 侧 internal/tir/analytics.go:48-51`（`DurationScalar`「MIN(visit) JOIN + avg day span」；`DurationInline`「median duration, join lives inside SELECT subquery only」）。

### A.2 最终 SQL 拼法（渲染）

**内层「按相关实体取 min(日期)」的 JOIN**（sc-mini 侧 `internal/render/pipeline/analytics.go:258-262`，逐字）：
```
INNER JOIN (
  SELECT <CorrelateColumn>, MIN(<FromDateColumn>) AS first_on
  FROM <SubqueryTable>
  GROUP BY <CorrelateColumn>
) AS dur0 ON dur0.<CorrelateColumn> = <q.Table>.<CorrelateColumn>
```
> 注：`JOIN` 串是**Go 硬编码 `fmt.Sprintf`**，**非** target 模板；sc-mini 侧仅把 `date_diff` 表达式交由 target（见 A.3）。

**外层 `AVG(日期差)` 的对齐**（sc-mini 侧 `internal/render/pipeline/analytics.go:254`、`:279`、`:465-470`）：
- 差值体：`diff, _ := target.DateDiffDaysExpr(d.JoinAlias+".first_on", q.Table+"."+d.ToColumn)`（`:254`）⇒ `diff` 的两端 = **`dur0.first_on`**（内层 min 日期）与 **查询表 `to_column`**。
- `agg != median`：`AfterFrom = joinSQL`（join 紧贴主 FROM 之后，`:278`）；投影列 `Expr = durationMeasureExpr(...)`。
- `durationMeasureExpr`（sc-mini 侧 `:465-470`，逐字）：
  ```go
  func durationMeasureExpr(measure tir.SelectCol, diff, joinSQL string, q *tir.QueryPlan) string {
      if measure.ShareAboveDays > 0 {                       // ← 本批不含
          return fmt.Sprintf("COALESCE(AVG(CASE WHEN %s > %d THEN 1.0 ELSE 0.0 END), 0)", diff, measure.ShareAboveDays)
      }
      return "COALESCE(AVG(" + diff + "), 0)"
  }
  ```
- 窗口对齐：非 median 分支把窗口谓词追加到**外层 WHERE**（sc-mini 侧 `:284-288`）：`<q.DateColumn> >= :from AND <q.DateColumn> < :to`（无 Params 时不加）。

**`median` 是否内联**：**是**。`agg=median` 时进入 `ctx.DurationMedianInner`（sc-mini 侧 `:263-276`，逐字）：
```
  SELECT AVG(v) AS _median FROM (
    SELECT <diff> AS v FROM <q.Table> <joinSQL> WHERE <where>
    ORDER BY v LIMIT 2 - ((SELECT COUNT(*) FROM <q.Table> <joinSQL> WHERE <where>) % 2)
    OFFSET ((SELECT COUNT(*) FROM <q.Table> <joinSQL> WHERE <where>) - 1) / 2
  )
```
投影列 `Expr = "COALESCE(_median, 0)"`（`:275`）；模板把它包成 `SELECT COALESCE(_median,0) AS <m> FROM ( … ) AS _dur`（sc-mini 侧 `templates/sql/overlays/query.sql.tmpl:15-22`）。`DurationInline` 同时让 WIRE-013 的 `INNER JOIN` 计数检查**提前返回**（sc-mini 侧 `internal/render/pipeline/analytics_check.go:81-83`；`INNER JOIN` 期望数逻辑 `:92-101`）。

**target 侧日期差词汇**（sc-mini 侧 `internal/render/lang.go:85-94` + `templates/sql/target.yaml:42-43`，逐字）：
```
date_diff_days: "CAST((julianday({end}) - julianday({start})) AS INTEGER)"
```
`{start}`=`dur0.first_on`、`{end}`=`q.Table.to_column`（故差值为 `to − min(from)`，整天）。
> sc-mini 侧 `target.yaml` 是**单 dialect（SQLite）**，故该键**无 dialect 双臂**；本仓是双 dialect，见问 E。

### A.3 空集 / NULL 处置
- 外层：`COALESCE(AVG(diff), 0)` ⇒ 无行 ⇒ `AVG=NULL ⇒ 0`。
- median：`COALESCE(_median, 0)` ⇒ 空集 ⇒ `0`。
- 内层用 **`INNER JOIN`** ⇒ **在相关实体中没有任何行的查询行会被丢弃**（不参与平均）；`MIN()` 忽略 NULL。`DateDiffDays` 用 `julianday` 相减并 `CAST AS INTEGER`（SQLite 语义）。

**证据强度**：`文件:行号` 为**直证**（逐字函数体）；「语义为该 track 所有」是 sc-mini 实现的**事实**，非本仓规范。

---

## 2. 问 B（🔴 最关键）—— 本仓 `duration` 是否复用 `per` 的「内层 GROUP BY + 外层聚合」子查询设施？

**结论（B1）**：**不共用同一套设施。** sc-mini 侧 `per` 与 `duration` 是**两条独立的 lowering 路径**，仅有「内层分组 + 外层聚合」的**拓扑相似**，机制不同：

| 维度 | `per`（sc-mini 侧） | `duration`（sc-mini 侧） |
|---|---|---|
| 查询级旗标 | `NestedScalar=true`（`pass/analytics.go:135`） | `DurationScalar=true`（`:555`）、`DurationInline`（`:557`） |
| 渲染分支 | `NestedScalar` 分支（`render/pipeline/analytics.go:301-`） | `DurationScalar` 分支（`:242-299`） |
| 内层 | **FROM 子查询** `… GROUP BY perColumn`（`buildPerSubqueryInner`） | **INNER JOIN 右侧子查询** `SELECT correlate, MIN(date) … GROUP BY correlate` |
| 外层取值 | `COALESCE(AVG(per_avg),0)`（读内层单列） | `COALESCE(AVG(<日期差表达式>),0)`（读 **join 别名的两列做算术**） |
| 需 target 词汇 | 复用 `AVG`；sc-mini 无新增键 | 需 `date_diff_days`（`lang.go:86`） |

两者**无共享 helper**：`per` 的 `buildPerSubqueryInner`（sc-mini 侧 `render/pipeline/analytics.go:400-427` 一带）与 `duration` 的内联 `joinSQL`（`:258-262`）各写各的；模板分支也各自独立（`query.sql.tmpl:7-14` vs `:15-22`）。

**结论（B2）—— `T-F3` 是否依赖 `T-F2` 的产出**：
- **逻辑上不依赖**。`duration` 需要的是**自己的一套**（日期差词汇 + MIN-join/whole-query 形态），不是 `T-F2` 为 `per` 新建的 `PerAvgQuery()`/`buildPerAvg`（见 §5 对在途 `per` 设施的描述）。⇒ 语义上二者可各自独立实现。
- **⚠️ 但工程上应串行**：`T-F2` 的在途改动实测落在 `internal/analytics/sqlgen.go`（+100 行）、`internal/render/v2/target.go`、`templates/laravel.v2/target.v2.yaml`——**正是 `T-F3` 也要改的三个文件**。两者会争 `SQLVocabulary` 接口、`measure`/`buildComposed` 分派、`target.v2.yaml` 的 `storage:` 段。⇒ **判定：`T-F3` 逻辑上可与 `T-F2` 并行，但为避免同文件冲突，应紧随 `T-F2` 之后串行**（与 team-lead「`T-F3` 紧随其后」一致）。
- **唯一可复用的共有面 = 机制，而不是设施**：`SQLVocabulary` 接口「加方法 + target 实现 + `target.v2.yaml` 词表 + 缺臂即失败」这条**惯例**（问 E 逐证），`duration` 照抄即可。

**依据**：§1 的 sc-mini 侧 `DurationScalar` 分支与 `per` 的 `NestedScalar` 分支**互不调用**（`render/pipeline/analytics.go:242` 与 `:301` 是两个并立 `if`），且 `pass/analytics.go` 对二者设**不同旗标**。

---

## 3. 问 C —— R34 §2.4「五层改动清单」逐条复验（本仓 HEAD=01e37eb）

R34 报告：`本仓 docs/planning/integrate-sc-mini/reports/R34-TF-gate-scout.md:111-123`。逐条 HEAD 复验：

| 层 | R34 声明落点 | HEAD=01e37eb 真值 | 判定 |
|---|---|---|---|
| 语言 | `types.go` `Measure` `:236-242` | `internal/analytics/types.go:236-242`（`type Measure struct{`…`}`；**无 `Duration` 字段**，已有 `Per` `:240`） | ✅ 正确 |
| 语言 | 闭集常数范式 `:39-71` | `types.go:42-75`（Order `:42-50`、Compare `:53-59`、Link `:68-71`、`MaxRequireLinkDays` `:75`） | ⚠️ 区间近似（真实尾界 `:75`） |
| 语言 | 先例 `:97-98` `Compare` | `:98` 是 `Query` 结构体的 **`Compare *Compare` 字段**，非 Compare 结构/闭集；`Compare` 结构在 `:201-203`、闭集在 `:53-59` | ❌ 过期/指代错误 |
| 语言 | 先例 `:101-125` `Require/Link` | `Require` `:102`、`RequireLink` `:113`、`RequireWindow` `:122`（`:101-125` 近似覆盖） | ⚠️ 起点差 1 |
| IR | `compile.go` `MeasureIR` `:130-151` | `internal/analytics/compile.go:131-151`（`type MeasureIR struct{` `:131`；**无 `Duration`**，已有 `Per` `:147`） | ⚠️ 起点差 1 |
| IR | 填充 `:347-354` | `compile.go:347-354`（`out.Measure = append(out.Measure, MeasureIR{ … })`，8 行） | ✅ 正确 |
| 校验 | `validate.go` `validateMeasures` `:404` | `internal/analytics/validate.go:404` | ✅ 正确 |
| 校验 | agg 分支 `:437-461` | `validate.go:437`（`switch m.Agg {`）… `:461`（`}`） | ✅ 正确 |
| 校验 | `validateMeasurePer` 范式 `:471` | `validate.go:471`（且 `:463` 是 `validateMeasures` 内调用点） | ✅ 正确 |
| 词法 | `sqlgen.go` `SQLVocabulary` HEAD `:61-76` | `internal/analytics/sqlgen.go:61-81`（含 `LinkExpr(kind,dialect)` `:80`，闭 `}` `:81`） | ⚠️ 末端过期（差 5；疑 `LinkExpr` 加入后漂移） |
| 渲染 | `sqlgen.go` measure HEAD `:686` | `sqlgen.go:691`（`func (b *sqlBuilder) measure(m MeasureIR) (string, error)`） | ❌ 过期（差 5） |
| 渲染 | `sqlgen.go` buildWholeQuery `:565` | `sqlgen.go:563` | ❌ 过期（差 2） |
| 渲染 | `columnsOf` HEAD `:384-407` | `sqlgen.go:384-408`（`:384` 起；`}` `:408`） | ⚠️ 末端差 1 |
| 渲染 | `SQLColumn` HEAD `:153-179` | `sqlgen.go:153-177`（`}` `:177`） | ⚠️ 末端差 2 |
| D-20 | `target.v2.yaml` `storage.link` `:152-166` | `templates/laravel.v2/target.v2.yaml:165-168`（`link:` `:165`，`within_days_before_close` `:166`，sqlite `:167`、mysql `:168`） | ❌ 过期（差 13） |

**复验方法**（内嵌）：
```
$ git show HEAD:internal/analytics/types.go | /usr/bin/grep -nE 'type Measure|CompareNow'
$ git show HEAD:internal/analytics/compile.go | /usr/bin/grep -nE 'type MeasureIR|out.Measure = append'
$ git show HEAD:internal/analytics/validate.go | /usr/bin/grep -nE 'func validateMeasures|func validateMeasurePer'
$ git show HEAD:internal/analytics/sqlgen.go | /usr/bin/grep -nE 'type SQLVocabulary|type SQLColumn|func columnsOf|func .*buildWholeQuery|func .*measure'
$ git show HEAD:templates/laravel.v2/target.v2.yaml | /usr/bin/grep -nE 'link:|within_days_before_close'
```

**复验结论**：R34 §2.4 的**五层结构判断全部成立**（语言/IR/校验/词法/渲染五层确实都要改），但**多处行号已过期**（`measure` `:686→:691`、`buildWholeQuery` `:565→:563`、`SQLVocabulary` `:76→:81`、`storage.link` `:152-166→:165-168`）。⚠️ 派发任务书时**不得直接抄 R34 行号**，以上表 HEAD 列为准。另：另有一 agent 的在途改动会**再次整体后移** `sqlgen.go`（+~100 行）/`target.go`/`target.v2.yaml`，故 `T-F3` 开工前必须重新取锚点。

---

## 4. 问 D —— `PRES-066` / `PRES-068` 应在哪 raise

### D.1 接线点（照 `validateMeasurePer` 范式）
- 范式：`internal/analytics/validate.go:463`（`validateMeasures` 内逐 measure 调用 `out = append(out, validateMeasurePer(q, ent, m, mpath)...)`）+ `:469-494`（`validateMeasurePer` 定义）。
- ⇒ `duration` 落点 = 在 `validateMeasures`（`:404`，agg 分支收于 `:461`）内、`:463` 旁**并排**新增一个 `validateMeasureDuration(q, ent, m, mpath)` 调用，并新增其定义（照 `:471` 的形态）。所有 raise 用既有 helper `pres("<CODE>", <path>, <msg>)`（同文件既有用法，如 `:412`、`:419`）。

### D.2 两码各覆盖什么语义（sc-mini 侧权威对照）
sc-mini 侧 `internal/analytics/validate.go:531-611`（`validateMeasureDuration`）逐条映射：

| 语义 | sc-mini 码 | 本仓码 |
|---|---|---|
| `duration` 与 `field` 互斥（`:537`） | `PRES066` | `PRES-066` |
| `agg` 必须 `avg`/`median`（`:549`） | `PRES066` | `PRES-066` |
| `share_above` 规则（`:554`/`:558`） | `PRES066` | （本批不含，见 §8） |
| `to_field` 空 / 未声明 / 非时序（`:563`/`:568`/`:573`） | `PRES066` | `PRES-066` |
| `from.entity` 空（`:580`） | `PRES066` | `PRES-066` |
| `pick` / `window` 超出闭集（`:603`/`:607`） | `PRES066` | `PRES-066` |
| **`duration` + `per`（`:541`）** | **`PRES068`** | **`PRES-068`** |
| **`duration` + `filter`（`:545`）** | **`PRES068`** | **`PRES-068`** |
| `from.correlate` 空（`:590`） | `PRES061` | 复用 `PRES-061` |
| `from.date_field` 空/非时序（`:594`/`:599`） | `PRES062` | 复用 `PRES-062` |
| `from.entity` 未声明（`:585`） | `PRES034` | 复用 `PRES-034` |

本仓码的定义（HEAD=01e37eb）：
```
$ git show HEAD:internal/diagnostic/codes.go | /usr/bin/grep -nE 'PRES-06[0-9]'
286: ... "PRES-064", ... "analysis measure per is illegal for this query shape", StatusActive
288: ... "PRES-066", ... "analysis measure duration is illegal", StatusReserved
289: ... "PRES-068", ... "analysis measure duration conflicts with per or filter", StatusReserved
290: ... "PRES-069", ... "analysis publish query is missing, duplicate, generated, or not in contract", StatusReserved
```

### D.3 「必然给两者都加 raiser 吗？」
- **`PRES-066`：是，必然**。其含义（`codes.go:288`「duration is illegal」）就是 duration 值合法性校验；`duration` 一旦带校验落地即 raise。
- **`PRES-068`：取决于实现选择的语义，但照 sc-mini 权威是 raise**。`codes.go:289` 明示「conflicts with per or filter」，而 sc-mini 侧 `:540-547` **确实**把 `duration+per` / `duration+filter` 判为错误。⇒ 忠实移植 ⇒ **两码都 raise**。
- **若只加一个**：`PRES-068` 可留 `Reserved` 的唯一合法路径 = **实现语义允许** `duration` 与 `per`/`filter` 共存（如 sc-mini 渲染层对 `duration` 优先、静默忽略 `per` 那样「不禁止」）。此时无 raiser ⇒ 保持 `Reserved` 合规（见 D.4）。**`PRES-066` 无此退路**——除非完全不做 duration 值校验（那样 `duration` 未真正落地）。
- **同批机械动作**（🔴 强制）：若 raise 了 `PRES-066`/`PRES-068`，**必须同提交**把 `codes.go:288`/`:289` 的 `Status` 由 `StatusReserved` 改 `StatusActive`。依据 `internal/diagnostic/analysis_codes_test.go:154-203`（**HEAD 工作区无改动**）：`scanCodeLiterals` 扫全仓非测试 Go 源，Reserved 码出现在 `codes.go`/本测试文件以外即 `t.Errorf("… is Reserved but is raised at %s — flip it to Active or remove the raiser")`（`:200`）。

### D.4 双手段复验（PRES-066/068 当前无 raiser）
```
手段1（Grep 工具, pattern=PRES-066|PRES-068, 全仓）：
  → 代码命中仅 internal/diagnostic/codes.go:288, :289；其余全在 docs/。
手段2（/usr/bin/grep -rnE 'PRES-066|PRES-068' --include='*.go' .）：
  → ./internal/diagnostic/codes.go:288 、./internal/diagnostic/codes.go:289（exit=0，仅 2 命中）。
```
⇒ **两码当前均无 raiser**，均 `Reserved`。
> `PRES-069`（含义含 `generated`）**不涉 `duration`**：其含义是「analytics publish query … generated …」（`codes.go:290`），与 `compare` 同族，不受本批影响——与 team-lead 背景一致。

---

## 5. 问 E —— 「缺省即失败」实验的设计

### E.1 事实：本仓当前**无**任何 date-diff / duration 词汇
双手段复验（🔴 否定性结论）：
```
手段1（Grep 工具, pattern=date_diff|julianday|DATEDIFF|DateDiff, 全仓）：
  → 代码零命中；仅 docs/（RFC-0023、R26/R27 等报告）提及「缺 date_diff 词汇」。
手段2（/usr/bin/grep -rnE 'date_diff|julianday|DATEDIFF' templates/ internal/）：
  → 无输出（exit=0，即 0 命中）。
```
⇒ 本仓 `templates/`、`internal/` **均无** date-diff 词汇，`duration` 需要**新增**。

### E.2 现成词表的两条先例（HEAD=01e37eb，`templates/laravel.v2/target.v2.yaml`）
```
$ git show HEAD:templates/laravel.v2/target.v2.yaml | /usr/bin/grep -nE 'storage:|aggregates|key_cast|buckets|link:|within_days'
60:storage:
94:  aggregates:                      # 每个 agg: {expr:} 或 {query:}
107:    median:                        #   :107
108:      query: >-                    #   query-form，无 dialect 臂（:108-112）
123:  key_cast:                        # dialect 双臂
124:    sqlite: "…"
125:    mysql: "…"
135:  buckets:                         # 每个 bucket: {sqlite,mysql}
165:  link:                            # 每个 kind: {sqlite,mysql}
166:    within_days_before_close:
167:      sqlite: "…"
168:      mysql: "…"
```
- **无 dialect 臂**的先例：`storage.aggregates.<agg>.query`（`median` `:107-112`）；**在途** `per_avg` 亦照此（见 E.4）。
- **有 dialect 双臂**的先例：`storage.key_cast.{sqlite,mysql}`（`:123-125`）、`storage.buckets.<g>.{sqlite,mysql}`（`:135-150`）、`storage.link.<kind>.{sqlite,mysql}`（`:165-168`）。

### E.3 缺哪一臂会构建失败（机制实证）
- **dialect 双臂键**：`internal/render/v2/target.go:609-623`（`dialectSpelling`）——缺 `sqlite`/`mysql` 任一行 ⇒ `:619-620` 报 `"declares no %s spelling for %s"`；未知 dialect ⇒ `:616-617`。调用示例：`BucketExpr` `:576-582`、`KeyCastExpr` `:590-592`、`LinkExpr` `:599-605`。
- **kind 缺**：如 `LinkExpr` `:600-603` ⇒ `"declares no storage.link entry for %q"`。
- **whole-query 键缺**：`AggregateQuery` `:565-571`（`:567-568` 报错）。
- 生成期**两个 dialect 都会渲染**：`internal/analytics/sqlgen.go:51` `var Dialects = []string{DialectSQLite, DialectMySQL}`；`:353` 逐 dialect 建 builder ⇒ **缺任一臂，该 dialect 一渲染即失败**。

**先例测试（可直接照抄形态）**：
- 接口级 fail-on-absence：`internal/analytics/sqlgen_test.go:768-781`（`TestLinkVocabularyFailsOnAnUndeclaredKindOrArm`）——`tg.LinkExpr("no_such_kind","sqlite")` 必错且错误须含 `"storage.link"`；`tg.LinkExpr(<kind>,"postgres")` 必错。
- 词表篡改级：`internal/render/v2/action_vocab_test.go:290-330`（`stripActionSection` + `writeManifestOnly`）——把 yaml 某段整段剥掉再加载，断言失败（「negative 不得退化成第二个 positive」）。

### E.4 在途对照：`T-F2` 为 `per` 新增的词表键（标「在途/未提交」，非稳定锚点）
```
$ git diff -U6 -- templates/laravel.v2/target.v2.yaml   （尾部新增，2 空格缩进，位于 storage.link 之后）
+  per_avg:
+    query: >-
+      SELECT COALESCE(AVG(per_avg), 0) AS _v FROM (SELECT AVG({column}) AS per_avg
+      FROM {table} WHERE {where} GROUP BY {per_column}) AS _per
```
⇒ 在途 `per` 选了 **whole-query、无 dialect 臂**路径（`storage.per_avg.query`），对应接口新方法 `PerAvgQuery()`、新函数 `buildPerAvg`（`git diff -- internal/analytics/sqlgen.go` 实测）。**这与 `duration` 的形态不同**（见 §2）。

### E.5 本仓 `duration` 需要的键路径（判据，不写实现）
- **必要条件 1（date-diff）**：日期差表达式**因 dialect 而异**（sc-mini 侧 SQLite 用 `julianday`；本仓 `storage.link` 的先例注释 `target.v2.yaml:152-164` 明言「两引擎在日期算术本身不一致」）。⇒ 该键**必须带 `sqlite` + `mysql` 双臂**。
  **建议键路径（照 `key_cast`/`link` 先例）**：`storage.date_diff_days.{sqlite,mysql}`（新增顶层 `storage:` 子键，含 `{start}`/`{end}` 占位符，对应 sc-mini 侧 `templates/sql/target.yaml:42-43` 的单臂形态）。**缺任一臂 ⇒ 构建失败**（`dialectSpelling:619-620`）。
- **必要条件 2（duration 整体形态）—— 设计分叉，须在任务书里定**：
  - (a) **Go 拼装 join + 单个 date-diff 词汇方法**（≈ sc-mini 侧形态：`DateDiffDays(dialect)` 方法，join 串在 `sqlgen.go` 内）：只需 E.5 必要 1 的键。
  - (b) **whole-query 模板**（≈ 在途 `per_avg` 形态）：需新增一个**整条 duration 语句**的模板键（占位符至少含 `{table}`/`{where}`/相关列/`to_column`/`{pick}`），且因内含日期算术，**该模板自身带 dialect 双臂**（或内嵌 E.5 必要 1 的键）。
  ⇒ **判定：键路径的精确名由 `T-F3` 设计选定**；但**「date-diff 带 dialect 双臂、缺臂即失败」是硬要求**，实验须覆盖「删 `sqlite` 臂」「删 `mysql` 臂」两侧。

**「缺省即失败」实验（可预指定）**：① 接口级：新增 target 方法，缺 kind/缺 `sqlite` 臂/缺 `mysql` 臂各断言报错且错误文案含键名（照 `sqlgen_test.go:768-781`）。② 词表级：从 `target.v2.yaml` 剥掉 date-diff 键的一段/一臂，加载或生成必失败（照 `action_vocab_test.go:290-330`）。

---

## 6. 否定性结论的双手段复验汇总

| 结论 | 手段 1 | 手段 2 |
|---|---|---|
| 本仓语言层无 `duration`（`Measure` 无 `Duration`、无 `MeasureDuration/DurationFrom/ShareAbove`） | `git show HEAD:internal/analytics/types.go \| /usr/bin/grep -nE 'Duration'` → 0 命中（exit=1） | `git grep -nE 'MeasureDuration\|DurationFrom\|DurationIR\|ShareAbove' HEAD -- '*.go'` → 0 命中（exit=1） |
| 本仓无 date-diff 词汇 | Grep 工具 `date_diff\|julianday\|DATEDIFF\|DateDiff` 全仓 → 仅 docs | `/usr/bin/grep -rnE 'date_diff\|julianday\|DATEDIFF' templates/ internal/` → 0 命中 |
| `PRES-066`/`PRES-068` 无 raiser | Grep 工具 → 仅 `codes.go:288,289` | `/usr/bin/grep -rnE 'PRES-066\|PRES-068' --include='*.go' .` → 仅 `codes.go:288,289` |

---

## 7. 给 `T-F3` 任务书的一段式结论（可直接抄进 prompt 的落点清单）

> **`T-F3`（`duration` measure 落地）落点**：① **语言层**（本仓 `internal/analytics/types.go` HEAD=01e37eb）：`Measure`（`:236-242`，现无 `Duration`、已有 `Per` `:240`）新增 `Duration *MeasureDuration`；参照 sc-mini 侧 `internal/analytics/types.go:186-199` 新增 `MeasureDuration{From DurationFrom; ToField string}` 与 `DurationFrom{Entity,Correlate,DateField,Pick,Window}`；闭集照 `types.go:42-75` 范式新增 `Pick`/`Window`（sc-mini 侧闭集 `:86-91`：`DurationPickMin="min"`、`DurationWindowAll="all"`）。（**不含 `share_above`**，owner 已裁延后。）② **IR 层**：`internal/analytics/compile.go` `MeasureIR`（`:131-151`，现无 `Duration`、已有 `Per` `:147`）新增 `DurationIR`；填充点 `:347-354`。③ **校验层**：在 `internal/analytics/validate.go` `validateMeasures`（`:404`；agg 分支 `:437-461`）内 `:463` 旁并排新增 `validateMeasureDuration(...)`（照 `validateMeasurePer` `:469-494` 范式），语义照 sc-mini 侧 `internal/analytics/validate.go:531-611`——`PRES-066` 覆盖 duration 值合法性（`:537/:549/:563/:568/:573/:580/:603/:607`），`PRES-068` 覆盖 `duration+per`/`duration+filter`（`:541/:545`），`correlate`/`date_field`/`entity` 分别复用 `PRES-061`/`PRES-062`/`PRES-034`；**raise 即同批**把 `internal/diagnostic/codes.go:288`/`:289` 由 `StatusReserved` 改 `StatusActive`（受 `internal/diagnostic/analysis_codes_test.go:154-203` 强制）。④ **词法层**：新增 date-diff 词汇于 `templates/laravel.v2/target.v2.yaml` 的 `storage:` 段（先例：`key_cast` `:123-125`、`link` `:165-168`），**带 `sqlite`+`mysql` 双臂**（键名照 sc-mini 侧 `templates/sql/target.yaml:42-43` 的 `date_diff_days`），接口在 `internal/analytics/sqlgen.go:61-81`（`SQLVocabulary`）加方法、在 `internal/render/v2/target.go:599-605` 范式（配合 `dialectSpelling:609-623`）实现，**缺任一臂 ⇒ 构建失败**（`:619-620`；`Dialects` 双渲染 `sqlgen.go:51/353`）。⑤ **渲染层**：`internal/analytics/sqlgen.go`（HEAD `measure` `:691`、`buildWholeQuery` `:563`、`columnsOf` `:384-408`、`SQLColumn` `:153-177`）实现「内层 `GROUP BY` 相关系数列求 `MIN(日期)` 的 INNER JOIN + 外层 `COALESCE(AVG(日期差),0)`；`agg=median` 内联为 median 子查询 + `COALESCE(_median,0)`」——**逐字语义照 sc-mini 侧 `internal/render/pipeline/analytics.go:242-299`、`:465-470`、`templates/sql/overlays/query.sql.tmpl:15-22`**。⑥ **编排**：`T-F3` 与 `T-F2`（`per`）**逻辑独立**（sc-mini 侧 `NestedScalar` 与 `DurationScalar` 是两套），但二者改同一批文件（`sqlgen.go`/`target.go`/`target.v2.yaml`）⇒ **紧随 `T-F2` 串行**，开工前重取 HEAD 锚点。⑦ **语料**：照 `conformance/extensions/analytics.x6/expected/sql/visits_linked_prior.*` 先例补 duration 正例 SQL（HEAD 目录见 §3 叙述）；「缺省即失败」实验照 `internal/analytics/sqlgen_test.go:768-781`（接口级）+ `internal/render/v2/action_vocab_test.go:290-330`（词表篡改级）。

---

## 8. 未完成 / 不确定项

1. **`duration` 整体形态的设计分叉未定**（§5 E.5 必要 2 的 (a)/(b)）：Go 拼装 join vs whole-query 模板——**这是 `T-F3` 的实现决策**，本报告只给两条先例与硬要求（date-diff 双 dialect 臂），不代裁。
2. **`share_above` 完全排除**（owner 已裁延后）：本报告 §1/§4/§7 中涉及 `share_above` 的分支仅作 sc-mini 语义完整性记录，**不入本批范围**。
3. **`PRES-068` 是否必然 raise**：取决于 §D.3 的语义选择（是否允许 `duration` 与 `per`/`filter` 共存）。照 sc-mini 权威应为 raise ⇒ 同批翻 `Active`；若实现选择不禁止，则 `PRES-068` 可留 `Reserved`。
4. **R34 §2.4 的 `MeasureIR` 起点 `:130` 与 `SQLColumn`/`columnsOf`/`SQLVocabulary` 末端**均为**近似/过期**（§3 表）；派发须以本报告 HEAD 列为准，且**在途改动会再次后移**这些行号。
5. 本报告对 sc-mini 侧的**行号取证取自 sc-mini 工作区**（`/Users/edo/Projects/sc-mini`，非 git 快照），若 sc-mini 侧有未提交改动可能漂移；已用 `grep -n` 直接佐证。
6. **未跑任何编译/测试**（遵守只读约束）：`duration` 渲染的 median 对齐规则与空集行为为**直证 sc-mini 源码**，未在本仓端到端复现。
