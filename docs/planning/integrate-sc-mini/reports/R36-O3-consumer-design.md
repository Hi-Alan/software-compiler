# R36 — O3 消费端设计：`analytics.schema.json` 的 4 个列属性（`per`/`bucket`/`link_days`/`duration`）

- **类型**：只读设计（本报告是本次唯一写入的文件；未改任何源码 / 未 `git add` / 未 `commit`）
- **工作树**：`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`
- **行号锚点**：**`git show HEAD:`**，`HEAD = be5aa00`（`docs(planning): §47 T-F1 验收… O3 登记`）。⛔ 本文所有本仓行号均以此锚点为准，不采工作区行号。
- **参考源**：`/Users/edo/Projects/sc-mini`（只读，不在本工作树内）。其行号取自该仓库工作区读取。
- **证据等级**：`[直证]` = 亲读代码 / 亲跑命令；`[推断]` = 有依据但未直证，显式标注。

---

## 0. 一句话结论（供 owner 速览）

O3 的「补齐消费者」**不是一个可立即执行的动作，而是两个性质完全不同的子问题**：

1. **`bucket`：产出已存在，只缺读端。** 本仓编译器 **确实** 把 `bucket` 写进 `analytics.json`（`internal/analytics/sqlgen.go:165`+`:391`，实例 `conformance/extensions/analytics.x6/expected/analytics.json:331`）。但 `cmd/agui-emit` 的 `column` 结构体（`cmd/agui-emit/main.go:42-46`）**不读**它，`columnsPayload`（`:138-154`）也不投影它 ⇒ 事件流里没有。**可补，但会破坏 R25「逐字节移植」不变量。**
2. **`per`/`link_days`/`duration`：产出端也缺。** 三者都 **不** 出现在 `analytics.json`；`per` 甚至被编译器在 lowering 阶段 **显式拒绝**（`sqlgen.go:328-332`，S7a-2 pending），`duration` 在本仓 analysis 轨 **完全未建模**。⇒ 「先补消费者」读不到东西，**必须先补产出端**（且属 T-F2/T-F3 另批）。

**且本仓内这些 event 没有产品级下游**（唯一消费者是 `internal/conformance/agui_e2e_test.go` 的断言）⇒ 若真给它们加运行时读端，就是「造一个没有读者的读者」——与 owner 在 PROGRESS §47.5(b) 否决 `link_days` surface 的理由**同型**。**这一点必须由 owner 先拍板**（见 §6）。

---

## A. `cmd/agui-emit` 今天到底产出什么事件

### A1. 完整事件模型（Type / Name 取值 + 产生分支）`[直证]`

`event` 结构体：`cmd/agui-emit/main.go:49-53`

```go
type event struct {
	Type  string `json:"type"`
	Name  string `json:"name"`
	Value any    `json:"value"`
}
```

- **`Type` 只有一个取值 `"CUSTOM"`**：唯一赋值点在 `writeEvent`（`main.go:134-135`）`enc.Encode(event{Type: "CUSTOM", Name: name, Value: value})`。全仓无第二处写 `Type`。

- **`Name` 有三个取值，全部由 `writeEvent` 的调用点决定**：

| # | `Name` 取值 | 产生分支（`main.go`） | 发生次数 / 位置 |
|---|---|---|---|
| 1 | `analytics.columns` | `emit` 主循环 `:103-109` | 每 query 一次，在该 query 的 rows **之前** |
| 2 | `analytics.row` | `emit` 主循环 `:110-119` | 每结果行一次 |
| 3 | `analytics.params` | `emit` 主循环 `:120-129` | 每 query 一次，在 rows **之后** |

- **事件块顺序**固定为 `columns → row* → params`（`main.go:95-130` 的循环体）；多 query 时块序 = 契约 `queries` 数组序（`:95` 遍历 `c.Queries`），`-query` 过滤只**筛选**不改序（`:96-98`）。

- **各事件的 `value` 字段**：
  - `analytics.columns`：`{queryId, label, columns:[…]}`（`:103-106`）；`columns[i]` 由 `columnsPayload` 产出（见 A2）。
  - `analytics.row`：`{queryId, index, cells}`（`:112-115`）；`cells` 由 `normalizeCells`（`:215-237`）按列名投射。
  - `analytics.params`：`{queryId, params}`（`:124-126`）；`params` 由 `paramsPayload`（`:156-184`）只投影 `name/kind/layout/bound`。

### A2. 列级元数据（`name`/`role`/`agg`/`label`）如何进入事件流 `[直证]`

**唯一入口**是 `columnsPayload`（`cmd/agui-emit/main.go:138-154`）：

```go
func columnsPayload(cols []column) []map[string]any {
	out := make([]map[string]any, 0, len(cols))
	for _, c := range cols {
		m := map[string]any{"name": c.Name, "role": c.Role}
		if c.Agg != "" { m["agg"] = c.Agg }
		if c.Label != "" { m["label"] = c.Label }
		out = append(out, m)
	}
	return out
}
```

它读的 `column` 结构体（`main.go:42-46`）**只有 4 个字段**：

```go
type column struct {
	Name  string `json:"name"`
	Role  string `json:"role"`
	Agg   string `json:"agg,omitempty"`
	Label string `json:"label,omitempty"`
}
```

⇒ 进入 `analytics.columns` 事件的列元数据上限 = `{name, role, agg?, label?}`。**`bucket`/`per`/`link_days`/`duration` 连字段都不存在**，结构上无法进入事件流。

（对照组：`contract`/`query` 结构体 `main.go:31-40` 读 `Queries` / `ID,Label,Params,Columns`；解码在 `:79` `json.Unmarshal(cRaw, &c)`。）

### A3. 对未知 JSON 属性的行为 —— 实测给出确定答案 `[直证]`

**读码**：`main.go:79` 用 `json.Unmarshal` 解到**强类型** `contract`，Go `encoding/json` 默认**忽略**未映射字段（代码里**没有** `Decoder.DisallowUnknownFields`，全仓 grep 无该符号）⇒ 契约里多出的 `per` 等属性在**解码阶段**静默丢弃；即便留下，`columnsPayload` 也不投影。

**实测**（本次亲跑；构建到 `/tmp`，未改仓）：

输入契约（列对象带全部 4 键）：
```json
{"queries":[{"id":"q1","label":"Q1","columns":[
  {"name":"month","role":"dim","label":"month","bucket":"month","per":"customer","link_days":30,"duration":true},
  {"name":"c","role":"measure","label":"c","agg":"count"}]}]}
```

输出（`agui-emit -contract … -results …`，`REAL_EXIT=0`）：
```
{"type":"CUSTOM","name":"analytics.columns","value":{"columns":[{"label":"month","name":"month","role":"dim"},{"agg":"count","label":"c","name":"c","role":"measure"}],"label":"Q1","queryId":"q1"}}
{"type":"CUSTOM","name":"analytics.row","value":{"cells":{"c":5,"month":"2026-01"},"index":0,"queryId":"q1"}}
{"type":"CUSTOM","name":"analytics.params","value":{"params":[],"queryId":"q1"}}
```

**确定答案**：4 个属性**全部消失**；`dim` 列只剩 `{label,name,role}`（`bucket` 也丢），`measure` 列只剩 `{agg,label,name,role}`。**若编译器多 emit 一个 `per`，今天 agui-emit 仍 exit 0，事件流逐字节不变 —— 静默丢弃，不报错。** `[直证]`

---

## B. 这 4 个属性的语义意图

### B1. schema `description` 全文 + 「消费者该拿它做什么」`[直证]`

来源：`cmd/agui-emit/analytics.schema.json`，`column` 对象 `:119-150`，4 属性 `:134-149`。

| 键 | 行号 | `description` 全文 | 翻译成「消费者应该拿它做什么」 |
|---|---|---|---|
| `bucket` | `:134-137` | 「时间分桶，仅 dim 列。已观测：month。」 | 该 dim 列的取值是**时间桶**（粒度=`month`），消费方应按日历桶渲染/补零（key 集是连续桶序列，而非枚举值集）。sc-mini 侧正是这么用的（见 B2）。 |
| `per` | `:138-141` | 「vial 关联目标实体（via 家族）。已观测：customer。」 | 该 measure 是**按某参考实体的 distinct 平均**（如「人均 X」），消费方据此标注/解释该度量的口径（分母是什么实体）。 |
| `link_days` | `:142-145` | 「via 关联的时间窗（天）。已观测：30。」 | 该列（measure）受一个**行相对的 N 天关联窗**约束，消费方据此解释口径 / 提示窗口。 |
| `duration` | `:146-149` | 「该 measure 为时长（天）语义。已观测：true。」 | 该 measure 的数值**单位是天（时长）**，消费方据此做单位/语义处理（而非当作计数）。 |

**「已观测」值的来源**（= 不是凭空写，来自 sc-mini 权威契约的真实出现）：`/Users/edo/Projects/sc-mini/examples/agent-analytics/golden/analytics.json` 中 `bucket` 出现 1 次（`:416`）、`per` 2 次（`:620`,`:636`）、`link_days` 1 次（`:637`）、`duration` 3 次（`:672`,`:1011`,`:1046`）。`[直证]`

### B2. sc-mini 侧是否有对应消费 `[直证]`

检索方法：在 `/Users/edo/Projects/sc-mini` 用 `/usr/bin/grep -rnE`（绝对路径 grep，避开 toybox shim）找**读取方**（不是写入方）。写/建侧已知：`analyticsexec/contract.go:39-41` 声明了 `Per/Duration/LinkDays`；`internal/render/pipeline/analytics.go:154-194` 的 `buildContractQuery` 把 `Bucket`(`:169`)/`Per`(`:170`)/`Duration`(`:172-173`)/`LinkDays`(`:175-176`) 写进契约。以下是**读端**：

| 键 | sc-mini 运行时读端 | 证据 |
|---|---|---|
| `bucket` | **有读端**。`analyticsexec/zerofill.go:88-95` 的 `bucketKind` 读 `Column.Bucket`（`:90-91`），驱动 `zeroFillBucket`（`:34-66`）按时间桶补零。 | `/Users/edo/Projects/sc-mini/analyticsexec/zerofill.go:90-91` |
| `per` | **无读端**。全仓 `.Per` 命中仅 `internal/pass/analytics.go:127-134`（建 IR：`col.PerField = m.Per`）与 `internal/analytics/validate.go:540/614/619/629/632/638`（校验**声明**）。契约层 `Column.Per`（`contract.go:39`）**零读者**。 | grep 输出仅上述两处（建/校），无读 |
| `link_days` | **无读端**。`.LinkDays` 命中仅 `internal/pass/analytics.go:503`（建 IR）与 `internal/render/pipeline/analytics.go:158-159/176/374/380`（建契约列 / 建 SQL 谓词）。契约层 `Column.LinkDays`（`contract.go:41`）**零读者**。 | grep 输出仅建/渲染侧 |
| `duration` | **无读端**。`.Duration` 命中均在 `internal/pass/analytics.go:122/528/544`（建 IR）、`internal/render/pipeline/analytics.go:172-173/245-253`（建契约/SQL）、`internal/analytics/validate.go` 多处（校验声明）。契约层 `Column.Duration`（`contract.go:40`）**零读者**。 | grep 输出仅建/校/渲染侧 |

**交叉印证**：sc-mini **自己的** `cmd/agui-emit/main.go:42-46` 的 `column` 结构体与我们逐字节相同（R25 §1 已证 `diff` 零差异），**同样不读**这 4 键。

**前端 / 模板**：对 `per`/`link_days`/`duration`（及 `bucket`）在 `*.ts`/`*.vue`/`*.tmpl`/`*.js` 中 **零命中**（`grep -vE 'duration_ms'` 后无输出）。

**map 式读取复核**（防漏 `m["per"]` 这类动态键访问）：`/usr/bin/grep -rnE '\["per"\]|\["duration"\]|\["link_days"\]|"link_days"' --include="*.go"` 在 sc-mini **零命中**（exit 1）。`[直证]`

### B3. 结论（读者矩阵）

| 属性 | sc-mini 运行时读端 | 本仓 agui-emit 读端 | 「已观测」含义 |
|---|---|---|---|
| `bucket` | ✅ `zerofill.go:90-91` | ❌ | 有真读端 |
| `per` | ❌ | ❌ | 仅「契约里出现过」 |
| `link_days` | ❌ | ❌ | 仅「契约里出现过」 |
| `duration` | ❌ | ❌ | 仅「契约里出现过」 |

⇒ **`per`/`link_days`/`duration` 是「两端都无读者」**。这不是「从 sc-mini 移植一个已有消费」的任务，而是「新设计」——且本仓连产出端都没有（§C）。这与 PROGRESS §47.5 的口径一致：`link_days` surface 被裁为 (a) 认可现状，正是因为「没有读者的写者」。

---

## C. 反向核对：产出端是否齐备

### C1. 承载列的 struct 与产出路径 `[直证]`

- **承载列的 struct**：`internal/analytics/sqlgen.go:152-177` `SQLColumn`；`analytics.json` 的整树是 `SQLManifest`（`sqlgen.go:220-228`，`Queries []SQLQuery`，`SQLQuery.Columns []SQLColumn` 见 `:204`）。产出链：`GenerateSQL`（`sqlgen.go:283`）→ `generateQuery`（`:316`）→ `columnsOf`（`:384-408`）→ 由 `cmd/scc/analytics.go:184/202` 写盘 `analytics.json`。
- IR 另写一份：`cmd/scc/analytics.go:164-173` 把整个 `QueryIR` 写成 `analytics.ir.json`（**≠** agui-emit 的契约 `analytics.json`）。

### C2. 逐属性核对 `[直证，双手段]`

| 属性 | 本仓 IR 是否建模 | 是否进 `analytics.json`（emitter 契约） | 判定 |
|---|---|---|---|
| `bucket` | ✅ `DimensionIR.Bucket`（`compile.go:69`） | ✅ `SQLColumn.Bucket`（`sqlgen.go:165`）← `columnsOf` 的 `Bucket: d.Bucket`（`:391`） | **产出已存在** |
| `per` | ⚠️ `MeasureIR.Per`（`compile.go:148`）→ 进 `analytics.ir.json` | ❌ `SQLColumn` **无** `Per` 字段，`columnsOf` 的 measure 分支（`:396-402`）**不投影** `Per`；且 `generateQuery` 对含 `per` 的 query **直接报错拒绝**（`sqlgen.go:328-332`「S7a-2 pending」） | **产出端缺失**（且特性未 lower） |
| `link_days` | ⚠️ 概念在 `LinkIR.Days`（`compile.go:126`），但**无 `link_days` 键** | ❌ link 只 lowered 成 SQL 谓词（`sqlgen.go:787` `linkPredicate`），**不加列属性** | **产出端缺失** |
| `duration` | ❌ 完全未建模（`internal/analytics`、`internal/pattern` 中 `Duration` 零命中） | ❌ | **产出端缺失** |

**双手段复验（否定性结论）**：

- 手段 1（`git grep` @HEAD，代码/数据文件）：`link_days` 唯一命中 = `cmd/agui-emit/analytics.schema.json:142`；`duration` 命中 = schema:146 + `conformance/extensions/analytics.x6/manifest.yaml:23`（注释）+ 无关 `duration_ms`（报告 json）+ 单测列名 `window_paramlayout_test.go:36` + 保留码 `internal/diagnostic/codes.go:288-289`(PRES-066/068, `StatusReserved`)。
- 手段 2（直接读产出实例）：`git show HEAD:conformance/extensions/analytics.x6/expected/analytics.json | /usr/bin/grep -nE '"per"|"link_days"|"duration"'` ⇒ **零命中，exit 1**；对照 `'"bucket"'` ⇒ 命中 `:331`。
- 手段 3（本仓 analysis 轨 `Duration` 字段）：`git grep -nE "Duration" HEAD -- 'internal/analytics/*.go' 'internal/pattern/*.go' | grep -v _test` ⇒ **零命中，exit 1**（`duration` 连声明都没有）。

### C3. 结论：可补 / 需先补产出

- **`bucket`**：**「产出已存在，只缺读端」** ⇒ 唯一可立即接线的属性。
- **`per`/`link_days`/`duration`**：**「产出端也缺」** ⇒ 补消费者读不到任何东西；必须**先补产出端**。且：
  - `per`：先要 T-F2（把 `sqlgen.go:328-332` 的拒绝换成真实现）+ `SQLColumn.Per` + `columnsOf` 投影。
  - `link_days`：先要在 `SQLColumn` 加 `link_days` 并从 `RequireIR.Link.Days` 投影（PROGRESS §47.5 已把这一动作裁为「另批 / 需重开」）。
  - `duration`：本仓 analysis 轨没有该概念，属**新能力**（T-F3），不是「补一个字段」。

---

## D. 最小可执行方案（核心交付）

### D0. 方案总览：O3 必须拆成两刀

```
O3-a（可立即执行）：bucket 的读端接线 + 一致性闸门
O3-b（被阻塞）：    per / link_days / duration —— 先补产出端（T-F2/T-F3/link-surface），再接读端
```

### D1. 读端放哪 · 读出后喂给什么

**O3-a（`bucket`，唯一可落地）** —— 两类落点，owner 二选一：

- **落点 A（改 emitter，最直）**：`cmd/agui-emit/main.go`
  - `column` struct（`:42-46`）加 `Bucket string \`json:"bucket,omitempty"\``。
  - `columnsPayload`（`:138-154`）加 `if c.Bucket != "" { m["bucket"] = c.Bucket }`。
  - **喂给**：`analytics.columns` 事件的 `value.columns[i].bucket`。
  - ⚠️ **直接违反 R25「`main.go` 逐字节移植自 sc-mini」不变量**（R25 §1/§7.1：5964 B，`diff` 零差异）。改了就**不再是移植**，且与 sc-mini 源分叉。**需 owner 明确批准**（等价于 R25 §6 的选项 (b)）。

- **落点 B（不动 emitter，在 emitter 前加投影）**：新包（如 `cmd/agui-emit-consumer/` 或 `internal/aguiemitproject`）读 `analytics.json` 的 `columns[].bucket`，把契约**富化**成"带 bucket 的契约"再喂给**未改动的** emitter。
  - **喂给**：同上事件字段。
  - ⚠️ 这会**复制 emitter 的映射逻辑**（违反 R25 把 emitter 做成「唯一契约消费者」的设计），且新包若被 `scc` 依赖会破「编译器纯度」（R25 §3）。

- 对 `per`/`link_days`/`duration`：**读端无处可放**——产出端（C2）里根本没有这些键，读端读了也是空。**必须先做 O3-b。**

### D2. 🔴「谁读它」的闭环 —— 如实回答：**本仓无产品级下游**

- 本仓内，`analytics.columns`/`analytics.row`/`analytics.params` 事件的**唯一消费者**是 **`internal/conformance/agui_e2e_test.go`**（断言在 `:336-420`、`:455-482`；事件名比对在 `:316-322`）。**本仓是编译器仓，没有前端**（`*.ts`/`*.vue` 对这些键零命中）。
- sc-mini 侧的产品级下游（AG-UI host / `agui_stub.sh`）**不在本仓**，无法在此 PR 内闭环。
- ⇒ **「改造后的产出的最终消费者」在本仓 = 只有测试。** 若只把字段透传进事件、由测试断言「字段在」——那是**弱闭环**（只证明"存活到事件"，不证明"被语义使用"）。
- ⛔ **风险（必须登记）**：给 `bucket` 加读端，**在有产出（编译器 emit bucket）的前提下**，其唯一真读者是本仓的 conformance 测试；**没有任何产品/前端消费点**。这与 owner 在 §47.5(b) 用来**否决** `link_days` surface 的理由（「造一个没有读者的写者」）**同型**。**是否接受「测试作为唯一消费者」，须 owner 拍板。**

### D3. 如何验证「真的接活了」（可证伪判据）

对 O3-a，**「`go test` 通过」不构成活性证明**。须构造**能变红**的判据：

1. **golden 侧**：`visits_by_month`（语料里带 bucket 的查询，`expected/analytics.json:315-336`）的 `analytics.columns` 事件**必须**出现 `"bucket":"month"`。
   - **塞垃圾变红**：把 emitter 里 `m["bucket"] = c.Bucket` 改成写死 `m["bucket"] = "GARBAGE"` ⇒ e2e golden（`internal/conformance/testdata/agui-e2e/events_all.ndjson`）**逐字节失配**，报 `first difference at line N`。
   - **反证（今天的假阴性）**：在**未改**的 emitter 上，把该查询的 bucket 去掉 / 改值，**事件流不变**——这正是「今天它没有读者」的机器证据。`[直证：§A3 实测]`
2. **输入侧**：喂一份 `columns[i].bucket=""` 的契约 ⇒ 事件里**不得**出现 `bucket` 键（`omitempty` 语义）；喂 `bucket="month"` ⇒ 必须出现。二者构成「读端确实读了输入」的双向判据。
3. **新增断言落点**：`internal/conformance/agui_e2e_test.go` 的 `checkConsumerContractRules`（`:455-482`）旁新增一条：`analytics.columns` 中 role==dim 且契约声明了 bucket 的列，事件必须带同值 bucket。

### D4. 工作量与文件清单

**O3-a（`bucket` 读端，落点 A：改 emitter）**：

| 文件 | 改动 | 量级 |
|---|---|---|
| `cmd/agui-emit/main.go` | `column` 加字段（`:42-46`）+ `columnsPayload` 投影（`:138-154`） | ~4 行 |
| `internal/conformance/testdata/agui-e2e/events_all.ndjson` | 重生成（`visits_by_month` 列新增 bucket 字段） | 1 行变化（`AGUI_E2E_REGEN=1` 生成，⛔ 不手写） |
| `internal/conformance/agui_e2e_test.go` | 新增 1 条断言（`:455-482` 附近） | ~10 行 |
| `cmd/agui-emit/testdata/golden/*.ndjson` | **不变**（fixture `contract.json` 的列无 bucket，实测 `[直证]`） | 0 |
| R25 不变量 | `diff sc-mini/main.go` 由空变非空 ⇒ **需 owner 豁免** | 决策项 |

**O3-b（`per`/`link_days`/`duration` 产出端）**：各是一个独立批次，工作量远大于「补消费者」：
- `per`：`sqlgen.go:328-332` 换成真 lowering + `SQLColumn.Per` + `columnsOf` 投影 + `generateQuery` 里 `Per` 传递（≈ T-F2 规模）。
- `link_days`：`SQLColumn` 加键 + 从 `RequireIR.Link.Days` 投影 + regen `analytics.json`/事件 golden（≈ 半天内，但须 owner 重开 §47.5）。
- `duration`：本仓 analysis 轨**从零**建模（`Measure.Duration` + 校验 + lowering + 契约键），≈ T-F3 整批。

### D5. 我**不建议**的做法（被否方案）

1. **❌ 只往 schema 里补 `"$comment": "documentation only"` 而不动任何代码。** 理由：这等于承认 §47.6 的「补消费端」被降级为「降级 schema」，但 `additionalProperties:false` 会让 schema **继续对 `per`/`link_days`/`duration` 宣称为合法输入**——而编译器**永远产不出**它们 ⇒ 契约与产出继续漂移，**可证伪性为零**（没有任何测试会因这句话变红）。这与本项目「凡声明必须能回答『谁读它』」的纪律相悖。
2. **❌ 直接给 `cmd/agui-emit` 的 `column` struct 加 4 个字段并投影，不做产出端。** 理由：C2 已证 `per`/`link_days`/`duration` **在 `analytics.json` 里根本不存在** ⇒ 读端读了恒为空，是「死代码」；且破坏 R25 逐字节移植不变量却**换不来任何真实消费**。
3. **❌ 把 `analytics.ir.json`（含 `MeasureIR.Per`）当作 agui-emit 的输入来「补消费者」。** 理由：`analytics.ir.json` **不是** agui-emit 的契约（契约是 `analytics.json`，R25 §6「同名不同形」，现已对齐 query/column/param 形）；改喂 IR 是一次**契约变更**，会推翻 R25/R26 的整条对齐链。

---

## 5. 未验证 / 边界（如实登记）

- `[推断]` O3-a 落点 B（emitter 前加投影）是否会被 `scc` 依赖而破「编译器纯度」：**未实测**，仅据 R25 §3 的纯度不变量推断。落地前须跑 `go list -deps ./cmd/scc | grep agui-emit`。
- **未在本仓跑全量 `go test ./...`**（低本钱纪律，只做定点取证）；§D3 的「塞垃圾变红」判据是**设计**，未实际注入验证（因为改动 emitter 已在本次只读范围外）。
- sc-mini 的 **AG-UI host / 前端**是否在某处消费这 4 键：本次只覆盖 `sc-mini` 仓库内（go/ts/vue/tmpl/js 全查），**未查 sc-mini 仓库外的部署物**。若 owner 知道下游有读端，请指出，B3 可能翻转。
- PROGRESS §47.5 记的 `sqlgen.go` 行号（`per` `:322-328` / `compare` `:329-333`）与本次实测 HEAD 的 `:328-332`（per）/`:334-338`（compare）**差 6 行**——符合 memory「行号须验版本」的提醒；**以本报告 `git show HEAD` 行号为准**。

---

## 6. owner 需要二次拍板的点（按优先级）

1. **「谁读它」是否接受「测试为唯一消费者」？** 本仓无产品级下游（§D2）。若要求真实产品闭环，O3-a 的 `bucket` 只能**记为「无法在本仓闭环」**；若接受测试闭环，可执行 D1 落点 A/B。
2. **是否批准改动 `cmd/agui-emit/main.go`（破 R25 逐字节移植不变量）？** 这等价于 R25 §6 的选项 (b)。不批准则只能走落点 B（加投影包，但引入纯度/复制风险）。
3. **O3 的「补消费者」是否重新定义为「补产出端 + 读端」？** 因 3/4 属性产出端缺失（§C3），若仍要「补消费者」，实际是 T-F2(`per`)/T-F3(`duration`)/link-surface(`link_days`) 的合并批次，**远大于**「补消费者」的字面范围。
4. **schema 的 `additionalProperties:false` 与「产不出的声明」这对矛盾如何处置？** 是要「声明必须可产出」（则须删/标注 3 条死声明，并加产出-声明一致性闸门），还是维持现状（则 O3 无法诚实关闭）？
5. **是否重开 PROGRESS §47.5 对 `link_days` 的 (a) 裁定？** §47.5 已写明重开条件正是「给 `column` 结构体加读端」。若走 O3-a，即触发该重开条件。
