# R26-analytics-capability — 纯取证报告（执行批次 `r26-cap`）

> 本文件是**纯取证**产出：只新增本报告，⛔ 未改任何代码 / 契约 / golden / `PROGRESS.md`。
> 全部结论均给 `文件:行号` + 复验命令；否定性结论用**两种独立手段**复验。

---

## ① 停止条件（达成即停）

本批在满足以下**全部**条件时立即停止，不再深挖：

1. 三问（问 1 `per`/`link_days`/`duration`、问 2 `generated`/`compare_of`、问 3 语料与查询数）**均给出结论**；
2. 每条结论标注 **`文件:行号`**，或标注「需 port sc-mini 的哪一段」；
3. 所有**否定性结论**（「本仓没有 X」）已用**两种独立检索手段**复验，并写出两条命令与输出；
4. 「本仓语料不出现」与「本仓语言表达不了」两类结论**分别**给证据；
5. 本报告写完。

**已达成。** 未执行任何 `git add` / `git commit`。

---

## ② 三问结论表

**判定口径**（本报告统一使用）：
- **形态缺口**＝本仓**已解析进 IR、只是没发射**到 `analytics.json`（补齐发射即可，不新增语义）。
- **能力缺口**＝本仓在**语言层 / IR 层 / lowering 层**至少缺一段语义，需 port sc-mini 的实现。
- **不适用**＝本仓语料里根本不出现该形态，且**无需**表达它。
- ⚠️「语料不出现」≠「语言表达不了」：前者是语料选择，后者是能力边界，**分别**取证（见 ②.4）。

### 2.1 问 1 —— column 的 `per` / `link_days` / `duration`

sc-mini 契约实测键频次（27 查询 / 43 column）：`per`×2 · `link_days`×1 · `duration`×3。
（`bucket`×1 属**形态层**，已由 `r26-shape` 认领，本报告不判其发射，仅在下表标注。）

| sc-mini 字段 | sc-mini 语义（定义行 / 填充行） | 本仓来源 `文件:行号` | 判定 |
|---|---|---|---|
| `per`（2 次） | 语义：measure 级「**按不同实体值等值平均**」（distinct-entity average）。源语言 `Measure.Per`＝`internal/analytics/types.go:180`；契约渲染 `contractCol.Per`＝`internal/render/pipeline/analytics.go:67`，由 `buildContractQuery` 从 `tir.SelectCol.PerField` 填 = `analytics.go:170`。生产者：`internal/pass/analytics.go:127-137`（`PerColumn`/`PerField` + `qp.NestedScalar=true`）；消费 `analyticsexec/contract.go:39`。 | 语言层：`internal/analytics/types.go:240` `Measure.Per`；校验：`internal/analytics/validate.go:471-494`（`PRES-064`＝**Active**）；IR：`internal/analytics/compile.go:125` `MeasureIR.Per`，填充 `compile.go:324`。**但 lowering 拒绝发射**：`internal/analytics/sqlgen.go:249-255` 对 `m.Per != ""` 直接 `return error`（"per-reference average needs its own subquery lowering … S7a-2 pending"）。 | **能力缺口（部分：语言+IR 已到，lowering 缺）** |
| `link_days`（1 次） | 语义：require 的**行相对时间跨度约束**（"成交日在到访日之后 within N 天"），kind=`within_days_before_close`。源语言 `Require.Link *RequireLink{Kind,Days}`＝`internal/analytics/types.go:115,120-123`；生产者 `internal/pass/analytics.go:501-504`（`er.LinkKind/er.LinkDays`）；契约列级 `link_days` 由 `internal/render/pipeline/analytics.go:156-162,175-177` 从 `QueryPlan.Requires` 反推挂到 measure 列；tir `ExistRequire.LinkDays`＝`internal/tir/analytics.go:62`。 | 语言层：`internal/analytics/types.go:107` `Require.Link`、`types.go:113-116` `RequireLink{Kind,Days}`、`types.go:68` `LinkWithinDaysBeforeClose`；校验：`internal/analytics/validate.go`（`PRES-065`＝**Active**）；IR：`internal/analytics/compile.go:107,112-116` `RequireIR.Link *LinkIR`，填充 `compile.go:501-503`。**lowering 拒绝**：`internal/analytics/sqlgen.go:261-267` 对 `r.Link != nil` 直接 `return error`（"day-span arithmetic has no storage.vocabulary entry"）。 | **能力缺口（部分：语言+IR 已到，lowering 缺；且缺 dialect 日期算术）** |
| `duration`（3 次） | 语义：measure 级「**相关实体选取 → 查询日期列**的天数跨度聚合」（如决策周期）。源语言 `Measure.Duration *MeasureDuration`＋`ShareAbove`＝`internal/analytics/types.go:181-182`，`MeasureDuration`/`DurationFrom`＝`types.go:186-199`；生产者 `internal/pass/analytics.go:122-126` → `projectMeasureDuration`（`pass/analytics.go:527-560`）；tir `SelectCol.Duration *DurationPlan`＝`internal/tir/analytics.go:92,96-104`；契约 `contractCol.Duration bool`＝`render/pipeline/analytics.go:68`（由 `Duration != nil` 置 `true`，`analytics.go:172-174`）。 | **语言层无此字段**：`internal/analytics/types.go:236-242` 的 `Measure` 只有 `Name/Agg/Field/Per/Filter`，**没有** `Duration`/`ShareAbove`；**IR 层无**（`MeasureIR`＝`compile.go:119-128` 同上）；**lowering 更无**。全仓仅存两枚**保留**诊断码：`internal/diagnostic/codes.go:288` `PRES-066`（Reserved「analysis measure duration is illegal」）、`codes.go:289` `PRES-068`（Reserved，duration 与 per/filter 冲突）。 | **能力缺口（全：语言表达不了；仅预留了诊断码）** |
| `bucket`（1 次） | 时间分桶维度（dim 列）。 | 本仓 `DimensionIR.Bucket`＝`internal/analytics/compile.go:61`（已解析进 IR）。 | **形态缺口**（**已由 `r26-shape` 认领**，本报告不判发射） |

**小结（问 1）**：三项**均非「形态缺口」**。
- `per`、`link_days`：**语言与 IR 已经存在并有 Active 校验码**，唯独 `sqlgen.go` 的 lowering 以显式 `return error` **拒绝**发射（占位未实现）。⇒ **能力缺口（lowering 半成品）**。
- `duration`：**语言都表达不了**，只留了两枚 Reserved 诊断码。⇒ **能力缺口（全缺）**。

#### 2.4 「语料不出现」vs「语言表达不了」的分证（问 1 附加要求）

- **「本仓语料不出现」**（语料选择，不构成能力结论）：本批语料 `conformance/extensions/analytics.x6/input/analysis.yaml` 仅 5 条查询，**无任何** `per:` / `link:` / `compare:` / `duration:` 声明。双手段复验见 ④.3。
- **「本仓语言表达不了」**（能力边界）：
  - `per` / `link`：**能表达**——`types.go:240`、`types.go:107`，且 `PRES-064`/`PRES-065` 为 **Active**（`codes.go:286,287`）。⇒ 只是 lowering 未实现。
  - `duration`：**不能表达**——`types.go` `Measure` 结构里没有该字段（`types.go:236-242`），全仓 `duration` 仅出现在两枚 **Reserved** 诊断码（见 ④.1）。⇒ 语言层缺口。

### 2.2 问 2 —— query 的 `generated` / `compare_of`

| sc-mini 字段 | sc-mini 语义（定义行 / 填充行） | 本仓来源 `文件:行号` | 判定 |
|---|---|---|---|
| `generated` / `compare_of` | 编译器**派生孪生查询**（compare baseline twin）的标记：孪生 `generated:true` + `compare_of:<主查询id>`，孪生 id＝主 id＋`_prev`，窗口整体平移一个周期。生产者：`internal/pass/analytics.go:33-45`（`cloneQueryPlan`→id+`_prev`、`Generated=true`、`CompareOf=q.ID`、`applyCompareShift`、主查询挂 `CompareLink`）；平移算法 `pass/analytics.go:575-598`；契约渲染 `render/pipeline/analytics.go:56-57,190-191`；实例 `examples/agent-analytics/golden/analytics.json:485-543`（`visits_compare_state_prev`，`from.bound.months:-1`）。 | **a) `CompareIR` 承载什么**：`internal/analytics/compile.go:48` `QueryIR.Compare *CompareIR`；`CompareIR{Kind string}`＝`compile.go:139-142`，只装 **kind**（`previous`/`year_ago`）。填充分 `compile.go:294-296`（`if q.Compare != nil` → 原样拷 `Kind`）。校验分 `validate.go:537-589`（含 `year_ago` 只允许 `month`/`year`，`validate.go:572-579`）。**唯一消费点**：`internal/analytics/sqlgen.go:256-260` —— 对 `q.Compare != nil` **直接 `return error`**（"a baseline twin needs a second window binding … S7a-2 pending"）。<br>**b) 是否产出孪生**：**❌ 不产出**。`compile.go:208-228` 对每条声明查询**只 append 一个** `QueryIR`（`compile.go:227`），全套代码**没有任何** clone/`_prev`/`Generated`/`CompareOf` 逻辑；全仓 `_prev` 仅出现在 `validate.go:582`（一条**假设**会产生孪生、于是检查 id 冲突的 `PRES-033` 规则）。 | **能力缺口**（`CompareIR` 是「请求」而非「已产出的孪生」；发射层缺失） |

**小结（问 2）**：本仓**只做校验 + 记录请求**，**不产出**孪生查询。⇒ **能力缺口**，需 port sc-mini 的「孪生生成 + 窗口平移 + 契约发射」三段（见 ③.2）。

### 2.3 问 3 —— 语料与查询数差异（端到端判据前提）

| 比对项 | 本仓 `analytics.x6` | sc-mini `agent-analytics` | 同一应用？ |
|---|---|---|---|
| 应用名 | `analytics_x6`（`input/business.ir.yaml:3`） | `agent_analytics`（`business.ir.yaml:11`） | ❌ |
| BIR 版本 | `0.2`（`input/business.ir.yaml:1`） | `0.1`（`business.ir.yaml:8`） | ❌ |
| 实体集 | **2**：Customer, Visit（`business.ir.yaml:30,40`） | **4**：Customer, CustomerSource, Visit, Deal（`business.ir.yaml:16,43,67,135`） | ❌ |
| 时间字段 | **无**（BIR 不可声明 temporal，见 ⑤） | `Visit.visited_on:date`、`Deal.closed_on:date`（`business.ir.yaml:94,146`） | ❌ |
| 授权靶点 | Visit.remark(sensitive)、Visit.internal_token(write_only) | 同上 + `Customer.phone` 等 | 部分 |
| analysis 查询数 | **5**（`input/analysis.yaml`；见 ④.4） | **26 声明 → 27 产出**（含 1 条孪生 `visits_compare_state_prev`） | ❌ |

**a) 是否同一应用**：**否**。名称、BIR 版本、实体数、时间字段、查询数**全部不同**（上表逐字段比对）。
**b) 查询数差异**：本仓语料编译出 **5** 条查询（`input/analysis.yaml` 5 条 → `expected/analytics.json` 5 条）；sc-mini 为 **27**（26 声明 + 1 孪生）。缺的查询类型：**本质上是缺实体/字段而非缺查询写法**——sc-mini 27 条里绝大多数锚在 `Deal`/`Visit` 的 `date` 字段上（`closed_on`/`visited_on`），并在其上叠 `compare` / `per` / `link` / `duration` / `bucket` / 双周 requires 等形态；本仓因为 ①**没有 `Deal`**、②**BIR 不能声明任何 temporal 字段**，这些形态在**语料层就无从书写**。

**c) 端到端判据可达性**：**「本仓产出 与 sc-mini 权威 events 逐字节一致」在当前语料下不可达**——两侧是不同应用的不同查询集（5 vs 27），SQL 方言产物也不同，事件序列不可能逐字节相等。**可达的替代判据见 ⑤（含代价，⛔ 不由本 agent 替 owner 选）。**

---

## ③ 需 port 时：sc-mini 段落 + 作用 + 规模估计

> 规模为**静态阅读下的量级估计**（不构成承诺）；本仓 `sqlgen.go` 是**手写 Go SQL builder**（非模板），sc-mini 侧部分是模板驱动，故「port」在本仓多表现为**新写 builder 分支**而非搬文件。

### 3.1 问 1 相关

| 字段 | 需 port 的 sc-mini 段落 `文件:行号` | 该段做什么 | 规模估计 |
|---|---|---|---|
| `per` | `internal/pass/analytics.go:127-137`（源→tir：`PerColumn`/`PerField`、`NestedScalar`）；`internal/render/pipeline/analytics.go:301-329`（nested scalar 分支）、`403-428`（`buildPerSubqueryInner` 内层 `SELECT … GROUP BY per` 子查询）、`430-444`（`measureInnerAvgExpr`）；tir 载体 `internal/tir/analytics.go:90-91` | 把「按实体等值平均」落成 `COALESCE(AVG(per_avg),0)` 的外查 + 内层按 FK 分组子查询 | 中：新增 1 个 builder 分支 + 内层子查询拼装（约百行量级），并需为本仓 `sqlgen` 的两 dialect 各写一遍 |
| `link_days` | `internal/render/pipeline/analytics.go:366-401`（`existSQLClauses`），其中 link 分支 `374-381`：`… AND date(<inner>)<=date(<outer>) AND date(<outer>) < date(<inner>,'+N days')` | 把 require.link 落成带**日期算术**的 correlated EXISTS | 小-中：逻辑短，但**关键前置**是本仓 `SQLVocabulary` **没有日期算术条目**（`sqlgen.go:263-265` 自述 "the day-span arithmetic has no storage.vocabulary entry"）⇒ 需**先**为 sqlite/mysql 各补一条 date-add-N-days 词汇 |
| `duration` | 语言/类型：`internal/analytics/types.go:181-199`（`Measure.Duration`/`MeasureDuration`/`DurationFrom`）；tir：`internal/tir/analytics.go:92,96-104`（`DurationPlan`）；生产者：`internal/pass/analytics.go:122-126,527-560`（`projectMeasureDuration`，含 `ShareAbove`）；渲染：`internal/render/pipeline/analytics.go:242-299`（duration scalar 分支，含 median inline）、`465-470`（`durationMeasureExpr`）；另需 `target.DateDiffDaysExpr` 之类的**日期差**词汇 | 「相关实体 pick → 查询日期列」的 `MIN(...)` join + `AVG(日期差)`（median 走内联子查询；`share_above` 走 `AVG(CASE WHEN diff>N …)`） | 大：跨「语言结构 + IR + 校验（`PRES-066/068` 由 Reserved 转正）+ 两 dialect 的日期差/日期算术词汇 + median 内联」多段；是三项里最大的一块 |

### 3.2 问 2 相关（`generated`/`compare_of`）

| 需 port 的 sc-mini 段落 `文件:行号` | 该段做什么 | 规模估计 |
|---|---|---|
| `internal/pass/analytics.go:33-45` | 主循环里，对 `q.Compare != nil`：`cloneQueryPlan` → 孪生 id＝`q.ID+"_prev"`、`Generated=true`、`CompareOf=q.ID`、`Compare=nil`、`applyCompareShift`，主查询挂 `CompareLink` | 小-中 |
| `internal/pass/analytics.go:562-573` | `cloneQueryPlan`：深拷贝 `Select/GroupBy/Joins/Where/Requires/Order/Params/Rows` | 小 |
| `internal/pass/analytics.go:575-598` | `applyCompareShift`：按 kind（`previous`/`year_ago`）平移 from/to 的窗口 | 小-中（**但有本仓特有难点，见下**） |
| `internal/render/pipeline/analytics.go:56-57,190-191` | 契约输出 `generated`/`compare_of` 键 | 小 |

⚠️ **本仓特有难点（须 owner 注意）**：本仓窗口模型是**单个** `WindowIR{kind,period,window_days,offset}`（`compile.go:132-137`），发射时把**同一个** window 同时赋给 from/to（见 R25 报告 2.2）；sc-mini 是**逐边** `Bound{anchor,years?,months?,days?}`。`applyCompareShift` 在 sc-mini 是直接改 `Bound.Months/-Years`——本仓无此结构。且 §27.2 明令**不跨轨 import** reporting 的 `shiftBound`/`tir2.Bound`，要求 analytics 轨**自持**。⇒ 平移必须在本仓自有的 window 表达上重做（可复用本仓已有 `offset` 语义，或先完成 `r26-shape` 的「逐边 `bound`」改造再在其上平移）。

---

## ④ 否定性结论的双手段复验

> 判据：「**没采到 ≠ 不存在**」。故每条「本仓没有 X」都用**两种独立检索手段**，并记录命令与输出。
> 本机 `grep` 为 toybox shim，故第二手段统一用 `/usr/bin/grep -E`。

### 4.1 本仓 `internal/**` 无 `duration` 语义（仅有 2 枚 Reserved 诊断码）

```text
$ rg -ni 'duration' internal/          # 手段 A（Grep 工具/ripgrep）
internal/diagnostic/codes.go:288:  {Code:"PRES-066", … Meaning:"analysis measure duration is illegal", Status:StatusReserved}
internal/diagnostic/codes.go:289:  {Code:"PRES-068", … Meaning:"analysis measure duration conflicts with per or filter", Status:StatusReserved}

$ /usr/bin/grep -riE 'duration' internal/   # 手段 B
internal/diagnostic/codes.go:   {Code: "PRES-066", …}
internal/diagnostic/codes.go:   {Code: "PRES-068", …}
```
两手段一致：**只有**两枚 **Reserved** 码，**无**任何结构体字段 / IR 字段 / lowering。

### 4.2 本仓无 `share_above` / `ShareAbove`（duration 的伴生语义）

```text
$ rg -ni 'share_above|shareabove' internal/ cmd/ conformance/
（无输出，exit 1）                       # 手段 A
$ /usr/bin/grep -rniE 'share_above|shareabove' internal/ cmd/ conformance/
（无输出，exit 1）                       # 手段 B
```

### 4.3 本仓语料不含 `per`/`link`/`compare`/`duration` 声明

```text
$ rg -n 'per:|link:|compare:|duration:|share_above' conformance/extensions/analytics.x6/input/analysis.yaml
（无输出，exit 1）                       # 手段 A
$ /usr/bin/grep -nE 'per:|link:|compare:|duration:' conformance/extensions/analytics.x6/input/analysis.yaml
（无输出，exit 1）                       # 手段 B
```

### 4.4 本仓语料查询数 = 5

```text
$ rg -c '^  - id:' conformance/extensions/analytics.x6/input/analysis.yaml
5
$ rg -c '^      "id":' conformance/extensions/analytics.x6/expected/analytics.json
5
```
（输入 5 条 ↔ 已提交 golden 5 条，两独立 artifact 互证。）

### 4.5 本仓不产出 `generated`/`compare_of`、不产出孪生

```text
$ rg -n 'Generated|CompareOf|generated|compare_of' internal/analytics/
（仅 verify 命中无关词，analytics 包内无 Generated/CompareOf 字段；见 §2.2 逐点核对）

$ rg -n '_prev' internal/ cmd/ conformance/
internal/analytics/validate.go:582:  twin := q.ID + "_prev"   # 仅是「假设会产孪生」的 id 冲突检查
```
⇒ 全仓**唯一** `_prev` 出现在一条校验规则里，**无任何**实际克隆/平移/发射代码。

### 4.6 本仓 BIR 不可声明 temporal 字段（端到端判据的硬前提）

```text
$ rg -n 'allowedFieldTypes' internal/bir/validate.go
14:var allowedFieldTypes = map[string]bool{   # string/enum/reference/integer/boolean/principal/decimal/money/quantity/address
$ sed -n '14,27p' internal/bir/validate.go
（成员清单：无 date / datetime）
```
与语料自述一致：`input/business.ir.yaml:20-25` 明写「NO DECLARABLE TEMPORAL FIELD … A declared date_field or a bucket dimension cannot be expressed」。

---

## ⑤ 端到端判据可达性 + 替代方案（⛔ 不替 owner 选，列选项与代价）

**结论**：§27.7 主判据字面要求「本仓产出喂 `agui-emit`，其输出与**同一份数据**用 sc-mini 契约产出喂同一 emitter **语义一致**」。但本仓语料与 sc-mini 语料**不是同一应用、查询集不同（5 vs 27）**（§2.3），故**「与 sc-mini 权威 events 逐字节一致」在本仓现有语料下不可达**。

**可达的替代判据（选项 + 代价，供 owner 定夺）**：

| 选项 | 判据形态 | 代价 / 前提 | 备注 |
|---|---|---|---|
| **A. 引入 sc-mini 语料作 fixture，`analytics.json` 逐字段比对** | 把 `examples/agent-analytics/{business.ir.yaml,analysis.yaml}` 复制进本仓作 fixture，编译后与 `/Users/edo/Projects/sc-mini/examples/agent-analytics/golden/analytics.json` **逐字段**比对 | **高**：sc-mini 语料用 `type: date`（`visited_on`/`closed_on`）与 `Deal` 实体，而本仓 `allowedFieldTypes`（`internal/bir/validate.go:14-27`）**无 date** ⇒ 语料在本仓**根本过不了 BIR 校验**。要先给 BIR 加 temporal 类型（跨命名/存储/投影/对话多轨的横切改动），**超出 analytics 轨** | 最贴近原判据，但被**BIR 能力**卡死；属「前置依赖」而非 analytics 内部工作量 |
| **B. 弱判据：「本仓语料 → emitter → 事件结构合法」** | 只验 `agui-emit` 能吃下本仓 `analytics.json` 并产出结构合法的 NDJSON（含 schema 通过） | **低**：仅需 `r26-shape` 完成形态 1–8 | 最省，但**不证明与 sc-mini 语义一致**；只能证「不静默降级」 |
| **C. 扩充本仓语料覆盖缺失查询类型，再结构比对** | 给本仓 fixture 加 `Deal` + temporal 字段，补齐 `compare`/`per`/`link`/`duration`/`bucket` 等查询，与**人工推导的期望**比对 | **中-高**：同样卡在 BIR temporal（选项 A 的前置）；且需先有 §3 的能力补齐 | 与「补能力」批次天然耦合 |
| **D. 语义层比对（映射查询类型，而非逐字节）** | 为 sc-mini 每个**查询类型**在本仓构造等价查询，断言两侧 emitter **事件形状**一致（列集/角色/参数绑定形态/行骨架），不要求 id/字节相同 | **中**：需先定义「等价查询」的映射表；不受 BIR temporal 完全阻塞（部分形态可近似） | 折中：能落「语义一致」，但放弃「逐字节」 |

**前提依赖（三个选项共有）**：`agui-emit` 消费的是**逐边 `bound` + 列级 `label`/`role:dim`/`file`/`order[]`/`rows`**（`cmd/agui-emit/analytics.schema.json`，`additionalProperties:false`），这些**属 `r26-shape` 的形态 1–8**；即任何端到端判据都**依赖 `r26-shape` 先落地**（与 `PROGRESS.md §27.6` 把 `r26-e2e` 排在 `r26-shape` 之后一致）。

---

## ⑥ 未完成 / 不确定项（如实登记）

1. **未实机运行编译**：本报告对「本仓编译出 5 条查询」的结论来自**已提交的 `expected/analytics.json`（5 条）+ `input/analysis.yaml`（5 条）两个 artifact 互证**，未在本批执行 `scc analytics`（避免向仓库写产物）。若 owner 需要，可由 `r26-shape`/`r26-e2e` 实机复跑补齐。
2. **规模估计为静态量级**：③ 的「小/中/大」基于阅读行数与分支数，未做实现，非承诺。
3. **`compare` 平移在本仓的具体落法未定**：取决于 `r26-shape` 是否落地「逐边 `bound`」（§3.2 的 ⚠️）。本报告只指出**必须在本仓自有窗口表达上自持实现**，未选路线。
4. **`per`/`link` 的 lowering 是否「半成品可救」未深查**：本报告确认 `sqlgen.go` 显式拒发（`sqlgen.go:249-267`），但未逐一评估本仓 dialect 词汇是否已足够支撑子查询/日期算术（`link` 明确缺日期算术条目；`per` 的内层 `GROUP BY FK` 可能可直接拼）。
5. **未核对 schema 闭集并集**：`per`/`bucket`/`anchor` 等取值闭集两侧是否一致，属 `r26-shape` 的 schema 归因工作，本报告不覆盖。

---

## ⑦ 关键命令与输出（内嵌，非仅留路径）

```text
# sc-mini 三字段的来源（定义 + 填充）
$ rg -n 'json:"per,omitempty"|json:"link_days|json:"duration,omitempty"' --glob '*.go'   # in /Users/edo/Projects/sc-mini
analyticsexec/contract.go:39:  Per      string `json:"per,omitempty"`
analyticsexec/contract.go:40:  Duration bool   `json:"duration,omitempty"`
analyticsexec/contract.go:41:  LinkDays int    `json:"link_days,omitempty"`
internal/analytics/types.go:180:  Per      string           `yaml:"per" json:"per,omitempty"`
internal/analytics/types.go:181:  Duration   *MeasureDuration `yaml:"duration" json:"duration,omitempty"`
internal/render/pipeline/analytics.go:67:  Per      string `json:"per,omitempty"`
internal/render/pipeline/analytics.go:68:  Duration bool   `json:"duration,omitempty"`
internal/render/pipeline/analytics.go:69:  LinkDays int    `json:"link_days,omitempty"`
internal/tir/analytics.go:62:  LinkDays             int    `json:"link_days,omitempty"`
internal/tir/analytics.go:92:  Duration       *DurationPlan `json:"duration,omitempty"`

# sc-mini golden 键频次（实测）
$ rg -n '"per"'    golden/analytics.json   → 620, 636      （2 次）
$ rg -n 'link_days' golden/analytics.json   → 637           （1 次）
$ rg -n '"duration"' golden/analytics.json  → 672,1011,1046 （3 次）

# sc-mini 查询数：26 声明 → 27 产出（含孪生）
$ rg -n '^  - id:' analysis.yaml | wc -l           → 26
$ rg -n '^      "id":' golden/analytics.json | wc -l → 27
（孪生 golden/analytics.json:485-543  id=visits_compare_state_prev, generated:true, compare_of:visits_compare_state）

# 本仓 lowering 显式拒绝三形态
$ sed -n '249,267p' internal/analytics/sqlgen.go
  for _, m := range q.Measure {
      if m.Per != "" {
          return SQLQuery{}, nil, fmt.Errorf(
              "measure %s declares per %q; a per-reference average needs its own subquery lowering, "+
                  "which this batch does not emit (S7a-2 pending)", m.Name, m.Per)
      }
  }
  if q.Compare != nil {
      return SQLQuery{}, nil, fmt.Errorf(
          "query declares compare %q; a baseline twin needs a second window binding, "+
              "which this batch does not emit (S7a-2 pending)", q.Compare.Kind)
  }
  for _, r := range q.Requires {
      if r.Link != nil {
          return SQLQuery{}, nil, fmt.Errorf(
              "require on %s declares link %s; the day-span arithmetic has no storage.vocabulary entry, "+
                  "so this batch refuses to spell it (S7a-2 pending)", r.Entity, r.Link.Kind)
      }
  }

# 本仓 IR 已承载 per / link（但 lowering 拒发）；compare 只承载「请求」
$ rg -n 'Per:|Link = |Compare = ' internal/analytics/compile.go
compile.go:324:  Per:    m.Per,
compile.go:502:  out.Link = &LinkIR{Kind: r.Link.Kind, Days: r.Link.Days, Field: out.DateField}
compile.go:295:  out.Compare = &CompareIR{Kind: q.Compare.Kind}

# 本仓诊断码状态（per/link Active；duration Reserved）
$ rg -n 'PRES-06[4-9]' internal/diagnostic/codes.go
commands output quoted in §4.1 / ②.1
```

---

### 附：一句话总结（供 owner 速览）

- **问 1**：`per`、`link_days` **不是形态缺口**——语言与 IR 都在、校验码 Active，唯 `sqlgen.go:249-267` 以 `return error` 显式**拒发**（lowering 半成品）；`duration` 是**全能力缺口**（语言都表达不了，只剩两枚 Reserved 码）。
- **问 2**：本仓 `CompareIR` 只是**请求**，**不产孪生**；`generated`/`compare_of` 需 port sc-mini `pass/analytics.go:33-45 + 562-598` 三段（且受本仓单窗口模型 + §27.2「不跨轨 import」约束）。
- **问 3**：两侧语料**不是同一应用**（2 实体/无 temporal vs 4 实体/有 date），本仓 5 条 vs sc-mini 27 条 ⇒ **「逐字节一致」不可达**；最贴近原判据的选项 A 被**本仓 BIR 无 temporal 类型**卡死（`internal/bir/validate.go:14-27`）。替代判据见 ⑤，⛔ 请 owner 裁决。
