# R26-agui-e2e —— 端到端闸门：把「静默降级」变成会变红的门

> 批次：`r26-e2e`（依赖 `r26-shape` `55978a7`）
> 权威：`PROGRESS.md` §28.4（端到端判据）/ §27.3（目标形态）/ §29.5（本批派发）
> 状态：**已跑通，测试 7/7 绿，两条常驻自证会红，历史产出变红，依赖纯度仍 0**。⛔ 未 `git add`/`commit`（改动留工作区由 lead 代提）。

---

## 0. 停止条件（本批开跑前写下，达成即停）

> 端到端链路跑通 `本仓编译语料 → analytics.json → 结果行 → cmd/agui-emit → NDJSON`
> + 三条消费者断言在新产出上通过
> + 两条常驻自证注入后检查器会红
> + 历史证据（`a626d7e` 旧 manifest）喂同一套断言会红
> + `go list -deps ./cmd/agui-emit` 命中本仓 `internal/` 仍为 **0**、`main.go` 与 sc-mini 源逐字节相同
> + 报告写完。

**达成情况**：全部满足（见下各节）。未顺手扩做。

---

## 1. 交付物

| 类型 | 路径 | 说明 |
|---|---|---|
| 新增测试 | `internal/conformance/agui_e2e_test.go` | 端到端闸门（7 个常驻测试 + 1 个 opt-in 历史证据测试） |
| 结果行 fixture | `internal/conformance/testdata/agui-e2e/results.json` | **真执行**产出的 `sql/<id>.sqlite.sql` 得到 |
| 生成脚本 | `internal/conformance/testdata/agui-e2e/gen_results.py` | 可复现上述真执行 |
| 事件 golden（全量） | `internal/conformance/testdata/agui-e2e/events_all.ndjson` | 本仓编译器产出驱动，19 事件 |
| 事件 golden（标量） | `internal/conformance/testdata/agui-e2e/events_scalar_customer_stats.ndjson` | `-query customer_stats`，3 事件 |

⛔ 未改 `cmd/agui-emit/**`（`main.go`/`analytics.schema.json` 均未动），也未改 r25-agui 的 `cmd/agui-emit/testdata/**`。
`git status --short`（未提交）：

```
?? internal/conformance/agui_e2e_test.go
?? internal/conformance/testdata/
?? .workbuddy/skills/scc-lowcost-regress.zip   ← 开工前即在（技能安装残留），非本批产物
```

---

## 2. 关键结论（先说结论）

1. **闸门已接活**：新产出在消费者三方断言下全绿（§4.4）；两条常驻自证注入后检查器报错（§7）；改造前产出（`a626d7e`）喂同一断言**必红**（§8）。
2. **改造前确为 fail-open**：旧 manifest 经 emitter 仍 **rc=0**（emitter 只是纯映射，不校验），但消费者 stub 报 5 条 `params 无 from.bound` 且 **rc=1**（§8.2）。静默降级确实存在，且现在有门抓它。
3. ⚠️ **派发单对 `agui_stub.sh:110-117` 的转述与实际源码不符**（诚实登记，见 §6.3）：该段**只**在 `--scalar` 模式下断言「标量流不得含 `dim` 列」，**并没有**「有 dim 列的流必须含 `role==dim`」这句。我按**实际源码**实现 stub 规则，并把「dim 流必须用 `role=="dim"`」落到**消费者契约**（`cmd/agui-emit/analytics.schema.json:127` 的 `enum ["dim","measure"]`）上——它才是旧产出 `role="dimension"` 的红点所在。
4. ⚠️ **发现一处疑似缺陷（本批未修，属禁改域 `internal/analytics/sqlgen.go`）**：见 §11.1。

---

## 3. 链路总览

```
conformance/extensions/analytics.x6/input/{business.ir.yaml,analysis.yaml}
  │  compile.Check → bir.ValidateUnitTables → NewSnapshotFromCompile → analytics.Compile
  ▼
analytics.json（SQLManifest，新形态：role=dim / 逐边 bound+layout）
  │  sql/<id>.sqlite.sql 真执行（sqlite3 via python）
  ▼
results.json（query id → [row]）
  │  cmd/agui-emit -contract … -results … [-query …]
  ▼
NDJSON 事件（analytics.columns → analytics.row* → analytics.params）×5
  │
  ▼  消费者断言：agui_stub.sh:42-127（移植进 Go）
绿 / 红
```

---

## 4. 每一步的实际命令与输出原文

> 环境：macOS，`go1.26.4`，`sqlite3 3.51.0`（`/usr/bin/sqlite3`），`python3 3.13.12`。
> 自建二进制：`go build -o /tmp/scc-r26 ./cmd/scc`、`go build -o /tmp/agui-emit-r26 ./cmd/agui-emit`。
> ⚠️ r26-shape 已把产出形态对齐，本批新增测试**不消费 golden 文件**，而是**自己从编译器产出** manifest（见 §6.1）。

### 4.1 编译语料 → analytics.json（并与 golden 比对）

```bash
$ go build -o /tmp/scc-r26 ./cmd/scc
$ /tmp/scc-r26 analytics conformance/extensions/analytics.x6/input --backend laravel --subject finance -o /tmp/out-r26
analytics conformance/extensions/analytics.x6/input → analytics_x6
  subject: finance
  queries: 5
    visits_by_status on Visit: 1 measure(s), 1 key(s)
    scoped_total on Visit: 1 measure(s), 0 key(s)
    visits_by_customer_level on Visit: 1 measure(s), 1 key(s)
    visits_by_priority on Visit: 1 measure(s), 1 key(s)
    customer_stats on Visit: 2 measure(s), 0 key(s)
  authorized fields per query are carried in the IR
  wrote: /tmp/out-r26/analytics.json
  ...

$ diff /tmp/out-r26/analytics.json conformance/extensions/analytics.x6/expected/analytics.json && echo IDENTICAL
IDENTICAL
```

（`--subject finance` 必须给：CLI 缺省 subject 为空，conformance 的 `analyticsSubject = "finance"`；本批测试走 in-package `compileAnalyticsArtifacts`，subject 即 `finance`。）

### 4.2 结果行：**真执行**产出的 sqlite SQL

```bash
$ python3 internal/conformance/testdata/agui-e2e/gen_results.py \
      /tmp/out-r26/analytics.json /tmp/out-r26/sql /tmp/results-r26.json
{"visits_by_status": 3, "scoped_total": 1, "visits_by_customer_level": 2, "visits_by_priority": 2, "customer_stats": 1}
```

`gen_results.py` 建一张临时 sqlite 库（schema/seed 内联在脚本里），对每条产出语句 `sql/<id>.sqlite.sql` 用 manifest 的 `params` 绑定（窗口边 `from='2026-01-01'`/`to='2026-02-01'`；值参数取 manifest 的 `value`，如 `p0='done'`、`k_true='true'`、`k_false='false'`），执行取行。产物即 `results.json`（已提交为 fixture）。**结果行是产出 SQL 的函数，非手搓**。

### 4.3 emitter → NDJSON

```bash
$ /tmp/agui-emit-r26 -contract /tmp/out-r26/analytics.json -results /tmp/results-r26.json > /tmp/events-r26.ndjson
$ echo rc=$?
rc=0
$ wc -l < /tmp/events-r26.ndjson
19
```

首 5 事件（节选）：

```json
{"type":"CUSTOM","name":"analytics.columns","value":{"columns":[{"label":"status","name":"status","role":"dim"},{"agg":"count","label":"visit_count","name":"visit_count","role":"measure"}],"label":"按状态分组","queryId":"visits_by_status"}}
{"type":"CUSTOM","name":"analytics.row","value":{"cells":{"status":"done","visit_count":3},"index":0,"queryId":"visits_by_status"}}
...
{"type":"CUSTOM","name":"analytics.params","value":{"params":[{"bound":{"anchor":"month"},"kind":"date","layout":"2006-01-02","name":"from"},{"bound":{"anchor":"month","months":1},"kind":"date","layout":"2006-01-02","name":"to"}],"queryId":"visits_by_status"}}
```

关键点：列 `role="dim"`、params 含 `bound`。

### 4.4 用 **sc-mini 真实 stub** 验收（最强证据）

```bash
$ /Users/edo/Projects/sc-mini/examples/agent-analytics/agui_stub.sh /tmp/events-r26.ndjson
PASS	全部 type=CUSTOM
PASS	序列以 analytics.columns 开头
PASS	序列以 analytics.params 结尾
PASS	含事件 analytics.columns
PASS	含事件 analytics.row
PASS	含事件 analytics.params
PASS	块序合法（列头→行→入参）×5
PASS	columns 含 name/role
PASS	row 含 cells/index
PASS	params 含 from.bound
stub_rc=0
```

标量流（`--scalar`，过滤到本仓的标量查询 `customer_stats`）：

```bash
$ /tmp/agui-emit-r26 -contract /tmp/out-r26/analytics.json -results /tmp/results-r26.json -query customer_stats > /tmp/events-scalar-r26.ndjson
$ /Users/edo/Projects/sc-mini/examples/agent-analytics/agui_stub.sh /tmp/events-scalar-r26.ndjson --scalar
PASS	...
PASS	标量流：恰 1×columns + 1×row + 1×params
PASS	标量流无 dim 列
FAIL	标量流缺少 visits_total
stub_rc=1
```

⚠️ **`FAIL 标量流缺少 visits_total` 是语料差异、非形态缺陷**：stub 的 `--scalar` 分支硬编码 sc-mini 自有查询 id `visits_total`（`agui_stub.sh:121`），本仓语料（5 查询，`PROGRESS.md` §28.4）无此 id。除此之外该模式**全部通过**（含 `标量流无 dim 列`）。本批测试把**这一个 id** 参数化为本仓标量查询 `customer_stats`，其余规则逐条照搬。

---

## 5. 三条断言的内嵌源码原文（`/Users/edo/Projects/sc-mini/examples/agent-analytics/agui_stub.sh`）

派发单点名的三条：`:91`、`:110-117`、`:127`。为完整起见内嵌 `:84-127` 原文：

```bash
# agui_stub.sh:84-127
    if rows < 1:
        bad(f"{qid}: 无 row 事件")                      # :85
    if i >= n or events[i].get("name") != "analytics.params":
        bad(f"{qid}: 行后不是 params")
        break
    pv = events[i].get("value") or {}
    params = pv.get("params") or []
    if not any(p.get("name") == "from" and "bound" in p for p in params):   # :91 ★
        bad(f"{qid}: params 无 from.bound")            # :92
    i += 1
    blocks += 1

if blocks >= 1 and failed == 0:
    ok(f"块序合法（列头→行→入参）×{blocks}")
    ok("columns 含 name/role")
    ok("row 含 cells/index")
    ok("params 含 from.bound")

if mode == "--scalar":                                  # :102
    n_cols = sum(1 for e in events if e.get("name") == "analytics.columns")
    n_row = sum(1 for e in events if e.get("name") == "analytics.row")
    n_params = sum(1 for e in events if e.get("name") == "analytics.params")
    if n_cols == 1 and n_row == 1 and n_params == 1:    # :106
        ok("标量流：恰 1×columns + 1×row + 1×params")
    else:
        bad(f"标量流事件计数异常 columns={n_cols} row={n_row} params={n_params}")
    has_dim = any(                                       # :110 ★
        c.get("role") == "dim"
        for e in events
        if e.get("name") == "analytics.columns"
        for c in (e.get("value") or {}).get("columns") or []
    )
    if has_dim:                                          # :116
        bad("标量流不应含 dim 列")                       # :117 ★
    else:
        ok("标量流无 dim 列")
    if any(
        (e.get("value") or {}).get("queryId") == "visits_total" for e in events   # :121
    ):
        ok("标量流 queryId=visits_total")
    else:
        bad("标量流缺少 visits_total")

sys.exit(1 if failed else 0)                             # :127 ★
```

（★ = 派发单点名处。`:91` 与 `:127` 与转述一致；`:110-117` 见 §6.3。）

**判定「标量流 vs dim 流」**：由**调用方传的第二个参数 `--scalar`** 决定（`agui_stub.sh:7` `MODE=${2:-}`），**不是** stub 自己从事件里推断。
**事件从哪来**：第一个参数，一个 NDJSON 文件路径（`:6` `EVENTS=${1:-}`），stub 逐行 `json.loads`（`:19-25`）。

---

## 6. 闸门实现

### 6.1 放在 `internal/conformance/` 的理由

- 该测试要**导入本仓 `internal/`**（`compile`/`analytics`/`pass`/`bir`）来跑编译器；`internal/conformance` 本就是分析轨 artifact runner 的宿主（`analytics_artifacts.go` 同包），可直接复用 `compileAnalyticsArtifacts` / `artifactTarget` / `marshalAnalyticsManifest`，不必另起一套前置（避免「断言用被测物自证」式重复）。
- ⛔ **不能放 `cmd/agui-emit/`**：那会让 emitter 目录出现 test-only 的 `internal/` 依赖，而「`go list -deps ./cmd/agui-emit` 不含本仓 `internal/`」是验收硬项。故测试在**别的包**，以 **subprocess**（测试内 `go build -o <tmp> ./cmd/agui-emit` 一次）调用 emitter 二进制，`main.go` 保持逐字节移植件不动。
- fixture 放 `internal/conformance/testdata/agui-e2e/`，**不**放 `conformance/extensions/analytics.x6/expected/`：后者的目录会被 `RunAnalyticsArtifactCases` 全量 walk，多余文件会被判 `stale golden`（`analytics_artifacts.go:148-158`）而破坏既有 conformance。

### 6.2 移植的断言清单（`agui_e2e_test.go`）

- `checkStubRules`：`agui_stub.sh:37-127` 的逐条移植（全 CUSTOM / 首列尾入参 / 三种事件齐备 / 块序 columns→row+→params / columns 有 name+role / row 有 cells+index / **from 含 bound（`:91`）** / `--scalar` 时 1×1×1 且**无 dim 列（`:110-119`）**）。唯一替换：`visits_total` → 本仓 `customer_stats`。
- `checkConsumerContractRules`：消费者契约 `cmd/agui-emit/analytics.schema.json` 的 `column.role ∈ {dim,measure}`（`:121-128`，其中 `:127` 是 `"enum": ["dim","measure"]`）；并要求**维度流至少含一个 `role=="dim"`**。

### 6.3 ⚠️ 与派发单措辞的偏差（诚实登记）

派发单写「`agui_stub.sh:110-117` —— 有 dim 列的流**必须**含 `role == "dim"`；标量流**不得**含 dim 列」。**实际源码**（§5 原文）中 `:110-119` 只做后半句：在 `--scalar` 模式下 `has_dim` 为真则 `bad`。`:110-117` 里**没有**「有 dim 列的流必须含 `role==dim`」这句。我据此：

1. **照实际源码**移植 stub 规则（不自创更弱、也不自创更强）；
2. 把「dim 流必须用 `role=="dim"`」落到**消费者自己的契约**上：`cmd/agui-emit/analytics.schema.json:127` 显式 `enum ["dim","measure"]`（该文件自注为「结构常量，因此显式枚举」）。这正是旧产出 `role="dimension"` 的红点。
3. 佐证：把**旧** dim 流用 `--scalar` 跑真实 stub，**不会**出现 `标量流不应含 dim 列`（因 `"dimension" != "dim"`）；把**新** dim 流同法跑，则出现该行 —— 即该 stub 规则是一个**倒向的 dim 存在性探针**。本批未把它做成主断言（属 abuse），改用契约枚举，更直接。

⇒ 结论：派发单的**意图**（旧 `role="dimension"` 必须变红）**成立**；只是其归因到 `:110` 不确。**未自裁放宽**，也未改 stub 或 schema。

---

## 7. 常驻自证（闸门活性，不依赖 git 历史）

两条都**在测试内变异产出**，断言检查器**必红**：

### 7.1 注入细节

- **注入 A（role）**：`mutateFirstDimRole` 把产出 manifest 里**首个 `role:"dim"`** 改成 `"dimension"`（JSON 层改后重编码），再跑 emitter → 事件 → `checkConsumerContractRules`。
- **注入 B（bound）**：`mutateDropFirstParamBound` 删除产出 manifest **首个 `from` 参数**的 `bound` 键，再跑 emitter → 事件 → `checkStubRules`。

### 7.2 命令与报错原文

```bash
$ go test ./internal/conformance/ -run 'TestAguiE2EGateGoesRed' -v
=== RUN   TestAguiE2EGateGoesRedOnRoleMutation
    agui_e2e_test.go:589: mutation caught: visits_by_status: 列 "status" 的 role="dimension" 不在消费者契约枚举 {dim,measure}（analytics.schema.json:127）
--- PASS: TestAguiE2EGateGoesRedOnRoleMutation (0.26s)
=== RUN   TestAguiE2EGateGoesRedOnMissingBound
    agui_e2e_test.go:607: mutation caught: visits_by_status: params 无 from.bound
--- PASS: TestAguiE2EGateGoesRedOnMissingBound (0.01s)
```

两条测试的逻辑是 **「检查器若返回空 ⇒ 立即 `t.Fatalf("gate would be vacuous")`」**，故 PASS 即证明：注入垃圾后检查器**非空（报错）**。

---

## 8. 历史证据（改造前产出 ⇒ 变红）

### 8.1 命令

```bash
$ cd /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini
$ git show a626d7e:conformance/extensions/analytics.x6/expected/analytics.json > /tmp/old-analytics.json
$ AGUI_E2E_PRE_SHAPE_MANIFEST=/tmp/old-analytics.json \
  go test ./internal/conformance/ -run 'TestAguiE2EGateGoesRedOnPreShapeManifest' -v
```

### 8.2 输出原文（旧产出撞同一套断言）

```
=== RUN   TestAguiE2EGateGoesRedOnPreShapeManifest
    agui_e2e_test.go:712: stub checker red: visits_by_status: params 无 from.bound
    agui_e2e_test.go:712: stub checker red: scoped_total: params 无 from.bound
    agui_e2e_test.go:712: stub checker red: visits_by_customer_level: params 无 from.bound
    agui_e2e_test.go:712: stub checker red: visits_by_priority: params 无 from.bound
    agui_e2e_test.go:712: stub checker red: customer_stats: params 无 from.bound
    agui_e2e_test.go:715: contract checker red: visits_by_status: 列 "status" 的 role="dimension" 不在消费者契约枚举 {dim,measure}（analytics.schema.json:127）
    agui_e2e_test.go:715: contract checker red: visits_by_customer_level: 列 "level" 的 role="dimension" 不在消费者契约枚举 {dim,measure}（analytics.schema.json:127）
    agui_e2e_test.go:715: contract checker red: visits_by_priority: 列 "is_priority" 的 role="dimension" 不在消费者契约枚举 {dim,measure}（analytics.schema.json:127）
    agui_e2e_test.go:715: contract checker red: 维度流未含任何 role=="dim" 的列
--- PASS: TestAguiE2EGateGoesRedOnPreShapeManifest (0.27s)
```

### 8.3 **消费者真实 stub** 对旧产出的直接证据（不改任何本仓文件）

```bash
$ /tmp/agui-emit-r26 -contract /tmp/old-analytics.json -results /tmp/results-r26.json > /tmp/events-old.ndjson
$ echo rc=$?
rc=0                                   # ← emitter 不校验，静默接受旧形态（fail-open 缝的实证）
$ /Users/edo/Projects/sc-mini/examples/agent-analytics/agui_stub.sh /tmp/events-old.ndjson
PASS 全部 type=CUSTOM
PASS 序列以 analytics.columns 开头
PASS 序列以 analytics.params 结尾
PASS 含事件 analytics.columns / analytics.row / analytics.params
FAIL visits_by_status: params 无 from.bound
FAIL scoped_total: params 无 from.bound
FAIL visits_by_customer_level: params 无 from.bound
FAIL visits_by_priority: params 无 from.bound
FAIL customer_stats: params 无 from.bound
stub_rc=1                              # ← 消费者自己的断言红了
```

旧 `analytics.columns` 事件的列与旧 `params` 事件（`role="dimension"`、无 bound）：

```
[('status', 'dimension'), ('visit_count', 'measure')]
visits_by_status [{'kind': 'date', 'name': 'from'}, {'kind': 'date', 'name': 'to'}]
```

⇒ **改造前 = emitter rc=0 但消费者 rc=1**：这就是本批要关掉的 fail-open 缝。

> 该测试 `TestAguiE2EGateGoesRedOnPreShapeManifest` 默认 `t.Skip`（需 `AGUI_E2E_PRE_SHAPE_MANIFEST` 才跑），故**常驻门不依赖 git 历史**；历史证明按派发单要求记于此。

---

## 9. 依赖纯度复核 + `main.go` 逐字节

```bash
$ go list -deps ./cmd/agui-emit | /usr/bin/grep -cE '^github\.com/Alan/SoftwareCompiler/internal/'
0
$ go list -deps ./cmd/agui-emit | wc -l
      68

$ diff cmd/agui-emit/main.go /Users/edo/Projects/sc-mini/cmd/agui-emit/main.go && echo DIFF_EMPTY
DIFF_EMPTY
$ wc -c cmd/agui-emit/main.go /Users/edo/Projects/sc-mini/cmd/agui-emit/main.go
   5964 cmd/agui-emit/main.go
   5964 /Users/edo/Projects/sc-mini/cmd/agui-emit/main.go
```

**取样全集**：`go list -deps ./cmd/agui-emit` 的全部依赖（68 行）；`grep -cE` 统计其中匹配 `^github\.com/Alan/SoftwareCompiler/internal/` 的行数 = **0**。`main.go` 对比对象为 `命令逐字节 diff` 的两个文件（本仓 + sc-mini 源），字节数各 5964。

---

## 10. conformance 口径三要素 + 取样全集 + 数字

要素：**取样扩展 = `analytics.x6`（单跑，一个值）** · **单跑而非聚合**（直调二进制 `--extension analytics.x6`，**不带 `--level`**；`regress.sh conformance` 无参不进任何扩展、且其 `:265` 硬编码 `--level all`，故不用它） · **是否带 `--level` = 否**。

```bash
$ BIN=/tmp/scc-regress/integrate-sc-mini-501/scc      # regress.sh build 产出，复用同一二进制
$ .workbuddy/skills/scc-lowcost-regress/scripts/regress.sh build
  [build] scc -> /tmp/scc-regress/integrate-sc-mini-501/scc (reused if sources unchanged)
$ "$BIN" conformance --extension analytics.x6        # 不带 --level
...
  extension: analytics.x6
  T0 compiler: 109 passed, 0 skipped
  T1 target static: 0 passed, 0 skipped
  T2 behavior: 0 passed, 0 skipped
$ echo rc=$?
rc=0
```

**取样全集**：仅 `analytics.x6` 扩展；T0 = **109**（与 lead 实测基线一致，本批未污染该口径）。本批的 `internal/conformance` 新测试是 `go test` 门，不改变 conformance 扩展计数。

---

## 11. 测试运行结果

```bash
$ go test ./internal/conformance/ -run 'TestAguiE2E' -v
--- PASS: TestAguiE2ECompiledContractCarriesConsumerShape (0.00s)
--- PASS: TestAguiE2EFullStreamPassesConsumerAssertions (0.29s)
--- PASS: TestAguiE2EScalarStreamPassesConsumerAssertions (0.01s)
--- PASS: TestAguiE2EGateGoesRedOnRoleMutation (0.01s)
--- PASS: TestAguiE2EGateGoesRedOnMissingBound (0.01s)
--- PASS: TestAguiE2EResultsFixtureMatchesManifest (0.00s)
--- PASS: TestAguiE2EGoldenReactsToResultMutation (0.01s)
ok  	github.com/Alan/SoftwareCompiler/internal/conformance	0.893s
```

（`TestAguiE2EGateGoesRedOnPreShapeManifest` 默认 SKIP；加 `AGUI_E2E_PRE_SHAPE_MANIFEST` 即跑，见 §8。）

三个相关包全绿（含 r25-agui 既有的 `cmd/agui-emit` 测试与 `internal/analytics`）：

```bash
$ go test ./internal/conformance/ ./internal/analytics/ ./cmd/agui-emit/
ok  	github.com/Alan/SoftwareCompiler/internal/conformance	4.536s
ok  	github.com/Alan/SoftwareCompiler/internal/analytics	1.154s
ok  	github.com/Alan/SoftwareCompiler/cmd/agui-emit	1.361s
$ go build ./...
BUILD_ALL_OK
```

补充：`TestAguiE2EGoldenReactsToResultMutation` 证明 golden 对**输入**（结果单元）敏感；`full/scalar` 两个 golden 与**手工 CLI 管线**产出 `diff` 为空（golden 确由本仓编译器驱动，非手抄）。

---

## 11.1 ⚠️ 本批新发现的疑似缺陷（**未修，仅报告**）

**现象**：当 `count_distinct`（或其它带 `field` 的 measure）作用在**引用字段**上时，产出 SQL 用的是**字段名**而非**规范化物理列名**：

- `conformance/extensions/analytics.x6/expected/sql/customer_stats.sqlite.sql`：`COUNT(DISTINCT visits.customer)`；
- 同扩展 `visits_by_customer_level.sqlite.sql` 的 via join：`LEFT JOIN customers ON visits.customer_id = customers.id`；
- IR：`customer_stats.measures[].field == "customer"`，而 `visits_by_customer_level.dimensions[0].joins[0].on == "visits.customer_id = customers.id"`。
- 背景事实（**独立第二手证据**）：`internal/pass/normalize.go:10` 自注「（例如 `Contact.customer → customer_id`；string 字段映射到自身）」；`internal/render/v2/context_reporting_join_test.go:35` 对 reference 字段写 `Column: "customer_id"`。

**含义（措辞刻意保守）**：本仓约定引用字段落库为 `<name>_id`。measure 侧走 `field` 名、join 侧走规范化列名，**在真实 schema 上二者可能不一致** ⇒ `COUNT(DISTINCT visits.customer)` 可能报 `no such column: customer`。本批 fixture 为让 5 条语句都能执行，建表时同时声明了 `customer` 与 `customer_id` 两列（**这是 fixture 的权宜**，不代表真实 schema 长这样）。

**处置**：`internal/analytics/sqlgen.go` 属本批**禁改域**（形态已定），故**只报告不修**。是否确为缺陷、以及 measure 应读规范化列还是 IR 应保证 `field` 即物理列 —— 属 owner/lead 判定。⛔ 未据此放宽或改动任何断言。

---

## 12. 未完成 / 不确定项（如实登记）

| # | 项 | 性质 |
|---|---|---|
| 1 | `agui_stub.sh:110-117` 的转述与源码不符（§6.3）；「dim 流必须 `role==dim`」我改为挂消费者契约 `analytics.schema.json:127` | 需 lead 追认口径（未自裁放宽） |
| 2 | stub `--scalar` 模式的 `visits_total`（`:121`）是 sc-mini 语料专有 id，本仓不适用；本批参数化为 `customer_stats` | 已说明；非形态缺陷 |
| 3 | 结果行 fixture 为**真执行**产物（非退化路径），但**测试期不复跑** sqlite（避免 python3/sqlite3 环境依赖，保证确定性）；改为提交 `gen_results.py` + `results.json`，并用 `TestAguiE2EResultsFixtureMatchesManifest` 钉住 fixture↔manifest 一致 | 设计取舍，附理由 |
| 4 | 疑似 sqlgen 引用列命名不一致（§11.1） | 禁改域，只报告 |
| 5 | 历史证据测试默认 SKIP（需 env） | 按派发单「历史证据不必常驻」 |
| 6 | r25-agui 的 `cmd/agui-emit/testdata/**`（手工 fixture）**未动、也未被本门使用** | 本批的事件 golden 是编译器驱动的独立一份 |

---

## 13. 新会话如何复现（自包含）

```bash
cd /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini

# 1) 编译语料 → analytics.json（与 golden 比对）
go build -o /tmp/scc-r26 ./cmd/scc
/tmp/scc-r26 analytics conformance/extensions/analytics.x6/input --backend laravel --subject finance -o /tmp/out-r26
diff /tmp/out-r26/analytics.json conformance/extensions/analytics.x6/expected/analytics.json   # 无输出即一致

# 2) 结果行（真执行）
python3 internal/conformance/testdata/agui-e2e/gen_results.py /tmp/out-r26/analytics.json /tmp/out-r26/sql /tmp/results-r26.json

# 3) emitter → NDJSON，消费者真实 stub 验收
go build -o /tmp/agui-emit-r26 ./cmd/agui-emit
/tmp/agui-emit-r26 -contract /tmp/out-r26/analytics.json -results /tmp/results-r26.json > /tmp/events-r26.ndjson
/Users/edo/Projects/sc-mini/examples/agent-analytics/agui_stub.sh /tmp/events-r26.ndjson        # rc=0

# 4) 常驻闸门（含两条自证）+ 历史证据
go test ./internal/conformance/ -run 'TestAguiE2E' -v
git show a626d7e:conformance/extensions/analytics.x6/expected/analytics.json > /tmp/old-analytics.json
AGUI_E2E_PRE_SHAPE_MANIFEST=/tmp/old-analytics.json go test ./internal/conformance/ -run TestAguiE2EGateGoesRedOnPreShapeManifest -v
# 重新生成事件 golden（仅在形态有意变更时）：
AGUI_E2E_REGEN=1 go test ./internal/conformance/ -run 'TestAguiE2E'

# 5) 硬项复核
go list -deps ./cmd/agui-emit | /usr/bin/grep -cE '^github\.com/Alan/SoftwareCompiler/internal/'   # 0
diff cmd/agui-emit/main.go /Users/edo/Projects/sc-mini/cmd/agui-emit/main.go                        # 无输出
```

---

## 14. 结论强度自检

- 「闸门已接活」= **有注入变红 + 历史变红 + 真实 stub 双向跑**（强）。
- 「静默降级确实存在」= **旧 manifest emitter rc=0 且消费者 stub rc=1**（强，实测）。
- 「派发单 `:110-117` 措辞不确」= **内嵌源码逐行对照 + 真实 stub 行为实测**（强）。
- 「sqlgen 引用列命名可能不一致」= **两份产出 SQL + IR + normalize 自注**（中，记「可能」，未定性为缺陷）。
- 未发现任何需要「放宽断言凑绿」的情形；未触发逃生门。
