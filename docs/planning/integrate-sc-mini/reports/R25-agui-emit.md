# R25-agui-emit：`cmd/agui-emit` 移植 + `analytics.json` JSON Schema + 事件序列 golden

- **日期**：2026-10-13
- **批次**：`r25-agui`（R25 三批之一）
- **任务**：[S7a-analytics-compile](../tasks/S7a-analytics-compile.md) 目标 3 + 目标 6 第三句
- **分支 / 工作树**：`integrate/sc-mini`，`/Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini`
- **参考源（只读）**：`/Users/edo/Projects/sc-mini`
- **性质**：代码（Go）+ JSON Schema + Go golden 回归测试
- **状态**：**已交付**（可编译、可测、golden 能变红），**未提交**（按要求留给 lead 代提）

---

## 0. 停止条件（达成即停，不顺手扩做）

1. `go list -deps ./cmd/agui-emit` 通过，且经**精确前缀过滤**确认**不含** `github.com/Alan/SoftwareCompiler/internal/`；
2. `regress.sh test ./cmd/agui-emit` **PASS**（含 3 条 golden 对照 + 2 条判别力自证）；
3. 用**真实注入**证明 gate 会变红（golden 侧 + 源侧各一次），并复原到绿；
4. 本报告写完，含内嵌探针源码与复现命令。

以上全部达成。**已停止**，未触碰 `internal/**`、`templates/**`、任何既有 golden、`conformance/**`、`PROGRESS.md`。

---

## 1. 一句话结论

`cmd/agui-emit/main.go` 已**逐字节**移植（5964 B，`diff` 零差异），它是**纯标准库**程序——`go list -deps` 里没有任何本项目 `internal/` 包（验收硬项，见 §3）；`analytics.json` 的消费契约写成了 JSON Schema（`cmd/agui-emit/analytics.schema.json`，Draft 2020-12，元校验通过，且能校验通过 sc-mini 权威 27 查询全量契约）；sc-mini 的 3 份事件序列 golden 已迁入 `cmd/agui-emit/testdata/golden/`，由 `emit_test.go` 逐字节回归，两次真实注入（golden 污染 / 源侧改事件名）均**精确变红并指名行号**。

> ⚠️ **须 owner/lead 裁决的一处前提冲突（见 §6）**：本仓 `scc analytics` 产出的 `analytics.json` 与 agui-emit 消费的 `analytics.json` **同名不同形**。本批**未自创决策**——agui-emit 保持逐字节移植，schema 描述的是它**实际消费**的契约；两者如何打通，属下一刀（S7a-2c / S7b）的决策项。

---

## 2. 交付物与改动清单

```
?? cmd/agui-emit/                              （整目录新增，未 add）
   ├── main.go                      5964 B   逐字节移植自 SC/cmd/agui-emit/main.go
   ├── analytics.schema.json        7615 B   新增：agui-emit 输入契约的 JSON Schema
   ├── emit_test.go                 6387 B   新增：事件序列 golden 回归 + 判别力自证
   └── testdata/
        ├── contract.json           3738 B   4 查询（逐字提取自 sc-mini 权威契约）
        ├── results.json             506 B   权威结果行（dump_results.py 实跑产出）
        └── golden/
             ├── visits_by_state.ndjson   1026 B  逐字节复制自 SC/golden/events/
             ├── visits_total.ndjson       561 B  同上
             └── dual_query_pair.ndjson   1282 B  同上
```

**未触碰**：`internal/**`、`templates/**`、既有 golden、`conformance/**`、`PROGRESS.md`（`git status` 见 §7）。

---

## 3. 验收硬项：`go list -deps ./cmd/agui-emit` 不含本项目 `internal/`

### 3.1 全文（68 行，实测原样）

```
internal/goarch
unsafe
internal/abi
internal/unsafeheader
internal/cpu
internal/bytealg
internal/byteorder
internal/chacha8rand
internal/coverage/rtcov
internal/godebugs
internal/goexperiment
internal/goos
internal/profilerecord
internal/runtime/atomic
internal/runtime/exithook
internal/runtime/gc
internal/runtime/sys
internal/runtime/gc/scan
internal/asan
internal/msan
internal/race
internal/runtime/math
internal/runtime/maps
internal/runtime/pprof/label
math/bits
internal/strconv
internal/stringslite
internal/trace/tracev2
runtime
internal/reflectlite
errors
sync/atomic
internal/sync
internal/synctest
sync
io
iter
unicode
unicode/utf8
bytes
cmp
encoding
slices
strconv
encoding/base64
math
reflect
internal/fmtsort
internal/oserror
path
internal/bisect
internal/godebug
syscall
time
io/fs
internal/filepathlite
internal/syscall/unix
internal/poll
internal/syscall/execenv
internal/testlog
os
fmt
strings
unicode/utf16
encoding/json
flag
sort
github.com/Alan/SoftwareCompiler/cmd/agui-emit
```

### 3.2 关键辨析：上面出现的 `internal/...` 全是 **Go 标准库内部包**

`internal/goarch`、`internal/abi`、`internal/runtime/*` 等是 **Go SDK 自带**的内部包，**不是**本项目的包树。验收项指的是前者**不出现**——即没有 `github.com/Alan/SoftwareCompiler/internal/...`。用精确前缀过滤：

```bash
go list -deps ./cmd/agui-emit | /usr/bin/grep -E '^github\.com/Alan/SoftwareCompiler/internal/'
# → 零命中（grep exit 1）
```

**本条为否定性结论，按纪律 5 用两种独立手段复验**：

- **手段 1（传递依赖闭包）**：上表 68 行中，本项目自有包只有 `github.com/Alan/SoftwareCompiler/cmd/agui-emit` 自身；精确前缀过滤零命中。
- **手段 2（直接 import）**：
  ```bash
  $ go list -f '{{range .Imports}}{{.}}{{"\n"}}{{end}}' ./cmd/agui-emit
  encoding/json
  flag
  fmt
  os
  sort
  strings
  ```
  六个**全为标准库**，无任何第三方、无任何本项目包。

⇒ 两手段一致：**agui-emit 对本项目 `internal/` 零依赖**（验收硬项达成）。

`go vet ./cmd/agui-emit` 干净；`go build ./...` 通过。

---

## 4. JSON Schema：放置位置与理由

**位置**：`cmd/agui-emit/analytics.schema.json`（与发射器同目录）。

**理由**（三条）：

1. **物理约束**：验收要求 agui-emit 不依赖 `internal/`，因此它的输入契约**不能**放进 `internal/`——放在 `cmd/agui-emit/` 是唯一能保证「契约与消费方同处一行、且不落在 internal 树内」的位置。
2. **语义自洽**：目标 3 要求 agui-emit「**只依赖** `analytics.json` 的 schema」。把 schema 与 `main.go` 同目录，使「唯一外部契约」字面成立、可被 `git diff` 一眼审完。
3. **域内**：属本批可改范围（`cmd/agui-emit/**`）。

**schema 描述的是哪份 `analytics.json`？** —— **agui-emit 实际消费的那份**（sc-mini phase-6 6-4 契约，形状 `{"queries":[...]}`）。依据：
- `main.go:31-47` 的 `contract`/`query`/`column` 结构体就是按此形状写的（`queries[].{id,label,params,columns}`，`params[].{name,kind,layout,bound}`）；
- sc-mini 归档文档 `docs/archive/plans/phase-6/6-4-result-contract.md:20/30-37` 与 `agui-events.md:36-43` 明确定义此形状即发射器输入。

**设计红线（避免制造第二份闭集）**：schema **刻意不枚举**业务闭集取值（`agg` / `bucket` / `anchor`）。它们只写成自由字符串，字段说明里仅列**已观测**取值供参考。理由：这些取值集合的唯一权威在编译器侧（本仓 `internal/pattern` 的 `ReportAggs/ReportBuckets/ReportPeriods`…），抄进 schema 即制造一份会漂移的第二拷贝——违反 S7a「分析闭集与 reporting 闭集是同一份定义」。唯一显式枚举的是 `role: ["dim","measure"]`，它是**结构常量**、与业务闭集无关。

### 4.1 schema 的实测校验（内嵌可复现）

无第三方 validator 可用时，用隔离安装（不改本仓、不动 go.mod）：

```bash
python3 -m pip install --quiet --target /tmp/r25-pylibs jsonschema
PYTHONPATH=/tmp/r25-pylibs python3 - <<'PY'
import json, pathlib
from jsonschema import Draft202012Validator as V
schema = json.loads(pathlib.Path("cmd/agui-emit/analytics.schema.json").read_text())
V.check_schema(schema)                      # 元校验
print("schema meta-valid: OK (Draft 2020-12)")
v = V(schema)
def check(label, path):
    inst = json.loads(pathlib.Path(path).read_text())
    errs = sorted(v.iter_errors(inst), key=lambda e: list(e.path))
    print(("VALID   " if not errs else "INVALID ")+label, "—", len(errs), "error(s)")
    if errs: print("   first:", list(errs[0].path), errs[0].message)
check("r25 fixture contract.json", "cmd/agui-emit/testdata/contract.json")
check("sc-mini golden/analytics.json (27q)",
      "/Users/edo/Projects/sc-mini/examples/agent-analytics/golden/analytics.json")
check("repo analytics.x6 expected/analytics.json",
      "conformance/extensions/analytics.x6/expected/analytics.json")
PY
```

**实测输出**：

```
schema meta-valid: OK (Draft 2020-12)
VALID   r25 fixture contract.json  — 0 error(s)
VALID   sc-mini golden/analytics.json (27q)  — 0 error(s)
INVALID repo analytics.x6 expected/analytics.json  — 73 error(s)
   first: [] Additional properties are not allowed ('app', 'dialects', 'spec_version', 'subject' were unexpected)
```

- 第 2 行证明 schema **不是**只够描述我裁剪的 4 查询样本——它完整覆盖 sc-mini 全量 27 查询契约（含 `generated`/`compare_of`/`bucket`/`per`/`link_days`/`duration` 等分支）。
- 第 3 行即 §6 分歧的**机器证据**。

---

## 5. 事件序列 golden：取样全集与判别力

### 5.1 取样全集（纪律 7）

**枚举方式与全集**：`ls /Users/edo/Projects/sc-mini/examples/agent-analytics/golden/events/*.ndjson` → **恰 3 个文件**：

```
dual_query_pair.ndjson  1282 B
visits_by_state.ndjson  1026 B
visits_total.ndjson      561 B
```

**这 3 个就是全集**——该目录下再无其它 `.ndjson`，**不含 v1 语料、不含 conformance 输入**（conformance 输入在 `conformance/extensions/analytics.x6/input/`，与本目录无交集）。3 份已**逐字节**复制进 `cmd/agui-emit/testdata/golden/`（`diff` 零差异）。

**三份覆盖的语义**：维度查询（`visits_by_state`，含闭集 3 行）、标量查询（`visits_total`，1 行）、逗号多查询（`dual_query_pair`，验证事件块序 = 契约查询序而非 `-query` 书写序）。

### 5.2 输入 fixture 的来源（**非**从输出反推）

- **`testdata/contract.json`**：`visits_by_state` / `visits_total` / `visit_customers_this_month` / `visit_deal_customers_this_month` 四个 query 对象**逐字提取**自 sc-mini 权威 `golden/analytics.json`（提取脚本见 §8）。检索手段：按 `id` 精确取自全量 27 查询。
- **`testdata/results.json`**：**实跑** sc-mini 自己的执行链路产出，**不是**从 golden 事件反推：
  ```bash
  cd /Users/edo/Projects/sc-mini
  GOLD=examples/agent-analytics/golden
  PYTHONPATH=examples/agent-analytics python3 examples/agent-analytics/dump_results.py \
      "$GOLD/analytics.json" "$GOLD/sql" /tmp/agui-all.db > /tmp/results_all.json
  # exit 0；再从 27 条结果中挑出上述 4 条写入 testdata/results.json
  ```
  `dump_results.py` → `sqlite3`（`/usr/bin/sqlite3 3.51.0`）执行 `golden/sql/*.sql` 并对闭集补零。**关键**：`envelope.py:seed_db` 的数据按 `date.today()` 相对锚定（窗口=相对本月的上一个月），但**行值（counts/state）与具体月份无关**——实测今天（2026-10-13）跑出的 3 条维度行与 2026-09-29 生成的 golden 完全吻合（`planned:2 / done:3 / cancelled:0`）。

### 5.3 回归命令与实测结果

```bash
# 编译并用三份 golden 对照
go build -o /tmp/r25-agui-emit ./cmd/agui-emit
T=cmd/agui-emit/testdata
/tmp/r25-agui-emit -contract $T/contract.json -results $T/results.json -query visits_by_state
/tmp/r25-agui-emit -contract $T/contract.json -results $T/results.json -query visits_total
/tmp/r25-agui-emit -contract $T/contract.json -results $T/results.json \
    -query visit_customers_this_month,visit_deal_customers_this_month
# → 三份 stdout 与 testdata/golden/*.ndjson diff 均为空（MATCH）
```

`emit_test.go` 把上述三例固化为 `TestEmitMatchesEventSequenceGolden`（子测试 `dimensional`/`scalar`/`dual_query`），另加 `TestEmitIsDeterministic`（两次发射逐字节相同）。全部 **PASS**：

```
$ bash .workbuddy/skills/scc-lowcost-regress/scripts/regress.sh test ./cmd/agui-emit
  [test] running 1 package(s) with -count=1 ...
  PASS  ./cmd/agui-emit
```

### 5.4 判别力证据（**闸门先塞垃圾验证会变红**）

按纪律 6，做了**两次真实注入**（非「只报已保护」），均实测变红后复原。

**注入 A — golden 侧**（污染 golden 文件，证明比较确实发生、不是「绿而空」）：

```bash
G=cmd/agui-emit/testdata/golden/visits_by_state.ndjson
# 把第 2 行的 "state":"planned" 改成 "state":"planned_GARBAGE"（完整命令见 §8.6）
bash .workbuddy/skills/scc-lowcost-regress/scripts/regress.sh test ./cmd/agui-emit
```

实测报错原文：

```
--- FAIL: TestEmitMatchesEventSequenceGolden/dimensional
    emit_test.go:132: stdout differs from golden visits_by_state.ndjson: first difference at line 2:
          golden: {"type":"CUSTOM","name":"analytics.row","value":{"cells":{"done_visits":0,"state":"planned_GARBAGE","visit_count":2},"index":0,"queryId":"visits_by_state"}}
          actual: {"type":"CUSTOM","name":"analytics.row","value":{"cells":{"done_visits":0,"state":"planned","visit_count":2},"index":0,"queryId":"visits_by_state"}}
```

**注入 B — 源侧**（改发射器行为，证明 gate 保护的是发射器本身，不只是 golden 文件）：把 `main.go` 里唯一一处 `"analytics.row"` 改成 `"analytics.rows"`：

```
--- FAIL: TestEmitMatchesEventSequenceGolden/dimensional  ... first difference at line 2:
      golden: {"type":"CUSTOM","name":"analytics.row",...
      actual: {"type":"CUSTOM","name":"analytics.rows",...
--- FAIL: TestEmitMatchesEventSequenceGolden/scalar       ... （同上）
--- FAIL: TestEmitMatchesEventSequenceGolden/dual_query    ... （同上）
```

两次注入后均复原；复原后 `regress.sh test ./cmd/agui-emit` → **PASS**；`diff` 复核 `main.go` 与 sc-mini 源**逐字节相同**。

**常驻判别力（可回归、非一次性）**——`emit_test.go` 内置两条「自证会红」的测试：

- `TestComparatorCatchesGoldenMutation`：把期望字节变异后断言 `firstDifference != ""`（防「比较器恒返回空」的空闸门）；
- `TestEmitGoesRedWhenResultsChange`：改一个结果单元格后断言发射流**不再**匹配 golden（防「gate 对输入不敏感」）。

二者均在 `go test` 中恒绿——它们把「能被证伪」固化为常驻证据。

### 5.5 比较器的报错形态

`firstDifference` 输出「first difference at line N + golden 行 + actual 行」，与 conformance 的 `first difference at <file>:<line>` 风格一致——失败时**指名行号**，而非泛指「出错」。

---

## 6. ⚠️ 前提冲突：两份「analytics.json」同名不同形（**须裁决，本批未自创决策**）

这是本批发现的**最重要的一条**，按纪律 10 如实登记，**不擅自弥合**。

| 维度 | agui-emit 消费的契约（sc-mini 6-4） | 本仓 `scc analytics` 产出（S7a-2a） |
|---|---|---|
| 顶层 | `{"queries":[...]}` | `{app, spec_version, subject, dialects, queries, rejected_fields}` |
| query 键 | `id,label,file,date_column,order(数组),limit,params,columns,rows` | `id,label,entity,table,subject,files(映射),columns,params,order(字符串),limit` |
| 列 role | `"dim"` / `"measure"` | `"dimension"` / `"measure"` |
| 参数 | `params[].{name,kind,layout,bound{anchor,years?,months?,days?}}` | `params[].{name,kind,window{...},value?}` |
| 闭集 | `rows[]`（`{key,label}`） | 列上的 `keys[]` |

**机器证据**：§4.1 中 `repo analytics.x6 expected/analytics.json` 对 schema **INVALID（73 error）**；首错即顶层多了 `app/dialects/spec_version/subject`。

**实测后果**（把本仓 analytics.json 直接喂给 agui-emit）：

```
$ /tmp/r25-agui-emit -contract conformance/extensions/analytics.x6/expected/analytics.json \
      -results /tmp/r25-repo-results.json -query visits_by_status
{"type":"CUSTOM","name":"analytics.columns","value":{"columns":[{"name":"status","role":"dimension"},
  {"agg":"count","name":"visit_count","role":"measure"}],"label":"按状态分组","queryId":"visits_by_status"}}
{"type":"CUSTOM","name":"analytics.row","value":{"cells":{"status":"planned","visit_count":2},"index":0,"queryId":"visits_by_status"}}
{"type":"CUSTOM","name":"analytics.params","value":{"params":[{"kind":"date","name":"from"},
  {"kind":"date","name":"to"}],"queryId":"visits_by_status"}}
```

即：命令 **exit 0**（不报错），但——
1. 列 role 成了 `"dimension"`（sc-mini 契约与 `agui_stub.sh:48/111` 的断言都按 `"dim"`）；
2. `analytics.params` 丢了 `layout` 与 `bound`（本仓用 `window`）——sc-mini 的 stub 会因「无 `from.bound`」**判 FAIL**（`agui_stub.sh:91`）。

⇒ **agui-emit 静默产出一份「订约失败但不报错」的事件流**。这是一个 fail-open 缝。

**为什么本批不改**：
- agui-emit 按目标是**逐字节移植**（改了就不是移植，且会改动 golden 的事件语义）；
- `internal/**`、`conformance/**` 都不在本批文件域内；
- schema 描述「发射器实际消费的契约」是本批能唯一自洽的选择。

**请裁决（三个选项，供 lead/owner）**：
- **(a)** 认 sc-mini 6-4 契约为准，下一刀给 `scc analytics` 增补 `layout`/`bound`/`rows`/`role:dim`（可能牵动 analytics.x6 既有 golden → 属 `r25-migidx`/S7a-2c 域）；
- **(b)** 认本仓 manifest 为准，改写 agui-emit + 重生成 events golden（**语义变更**，需 owner 明确批准）；
- **(c)** 保留两份、中间加一个适配器（在 agui-emit 前做形状转换）——同样是新决策。

**在裁决前**，本批交付是自洽的：发射器 + schema + golden 描述并锁定的是 sc-mini 6-4 契约这一条线。

---

## 7. 诚实声明

### 7.1 实测
- `main.go` 与 sc-mini 源 `diff` 零差异，**5964 B**。
- `go list -deps ./cmd/agui-emit` 全文（68 行）见 §3.1；精确前缀过滤零命中；直接 import 六项全 stdlib。
- `regress.sh test ./cmd/agui-emit` PASS；`go vet` 干净；`go build ./...` 通过。
- 三次 golden 对照逐字节 MATCH；两次注入变红（原文见 §5.4）；复原后复绿。
- schema 元校验通过；sc-mini 27 查询契约 VALID；本仓 manifest INVALID（73 error）。
- `dump_results.py` + `sqlite3` 实跑产出结果行，与 golden cells 吻合。

### 7.2 推演 / 未在真实入口上测
- `TestEmitIsDeterministic` 只跑了 `visits_by_state` 一个用例的两次发射；其余两例的确定性**未单独实测**（但发射器无时钟、无随机源，只有 `sort` 一处稳定排序）。
- events golden 的**上游**（`dump_results.py`→`sqlite3`→`enum envelope`）未纳入本 Go 测试；测试是从「权威结果行 JSON」这一层起比的。若上游执行链路变，golden 不会感知——这是与 sc-mini `run.sh` 相比**覆盖面更窄**之处（run.sh 跑到执行层）。**登记为已知局限。**

### 7.3 未执行 / 未完成
- **未**跑全量 `go test ./...`（低本钱纪律，只跑相关包）。
- **未**跑全量 conformance / T1 / T2（不含 npm/typecheck）。
- **未把事件序列 golden 接进 `scc conformance`**：目标 6 原文是「迁入 T0」，本轮做成的是 **Go golden 测试**（属 T0 同层的、target 无关的离线回归），**未**接线到 `conformance/extensions/analytics.x6`——因为 `conformance/**` 与 `internal/conformance/**` 都在本批**禁改域**。当前所以，**接线到 conformance 是尚未完成的余项**，需由拥有该域的下一刀完成（或 lead 授权后另派）。这**不是**「已保护」，是**部分达成**——按纪律如实登记。
- **未提交**（按要求）。

### 7.4 并行环境提示
本工作树被 R25 三批**共享**。`git status` 中 `internal/lower/fields.go` 与 `internal/compile/testdata/v2ir/*/backend.ir.v2.yaml` 的改动**不是本批**（疑为 `r25-migidx` 在途）。实测 `analytics.x6` conformance 当前 **FAIL**，原因是 `positive.backend_projection: v2 golden drifted for backend.ir.v2.yaml`——落在上述**他人在途文件**上，与本批无关。证据：`go list -deps ./cmd/scc | grep -c agui-emit` = **0**（scc 不依赖 agui-emit，本批不可能影响 conformance）。**该 conformance 红不是本批引入的，但也在裁决前无法给出「conformance 全绿」的验收结论。**

---

## 8. 关键探针源码与复现命令（内嵌，不依赖 /tmp）

### 8.1 提取 4 查询契约（生成 `testdata/contract.json`）

```python
import json, pathlib
sc = pathlib.Path("/Users/edo/Projects/sc-mini/examples/agent-analytics")
full = json.loads((sc/"golden/analytics.json").read_text())
ids = ["visits_by_state","visits_total","visit_customers_this_month","visit_deal_customers_this_month"]
by_id = {q["id"]: q for q in full["queries"]}
assert all(i in by_id for i in ids)
(pathlib.Path("cmd/agui-emit/testdata")/"contract.json").write_text(
    json.dumps({"queries":[by_id[i] for i in ids]}, ensure_ascii=False, indent=2)+"\n")
```

### 8.2 产出权威结果（生成 `testdata/results.json`）

```bash
cd /Users/edo/Projects/sc-mini
GOLD=examples/agent-analytics/golden
PYTHONPATH=examples/agent-analytics python3 examples/agent-analytics/dump_results.py \
    "$GOLD/analytics.json" "$GOLD/sql" /tmp/agui-all.db > /tmp/results_all.json   # exit 0
# 再按 §8.1 的 ids 从 /tmp/results_all.json 抽出 4 条写入 testdata/results.json
```

### 8.3 复制 3 份 events golden（逐字节）

```bash
cd /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini
for f in visits_by_state visits_total dual_query_pair; do
  cp "/Users/edo/Projects/sc-mini/examples/agent-analytics/golden/events/$f.ndjson" \
     "cmd/agui-emit/testdata/golden/$f.ndjson"
done
```

### 8.4 依赖纯度复核

```bash
go list -deps ./cmd/agui-emit | /usr/bin/grep -E '^github\.com/Alan/SoftwareCompiler/internal/'   # 零命中
go list -f '{{range .Imports}}{{.}}{{"\n"}}{{end}}' ./cmd/agui-emit   # 六项，全 stdlib
```

### 8.5 golden 回归

```bash
bash .workbuddy/skills/scc-lowcost-regress/scripts/regress.sh test ./cmd/agui-emit   # PASS
```

### 8.6 判别力注入（golden 侧；跑完**务必复原**）

```bash
cd /Users/edo/Projects/software-compiler-worktrees/integrate-sc-mini
G=cmd/agui-emit/testdata/golden/visits_by_state.ndjson
cp "$G" /tmp/r25-golden-backup.ndjson
python3 -c "import pathlib;p=pathlib.Path('$G');p.write_text(p.read_text().replace('\"state\":\"planned\"','\"state\":\"planned_GARBAGE\"',1))"
bash .workbuddy/skills/scc-lowcost-regress/scripts/regress.sh test ./cmd/agui-emit   # 应 FAIL（first difference at line 2）
cp /tmp/r25-golden-backup.ndjson "$G"                                                  # 复原
```

### 8.7 源侧注入（跑完**必须**逐字节复原）

```bash
cp cmd/agui-emit/main.go /tmp/r25-main-backup.go
python3 -c "import pathlib;p=pathlib.Path('cmd/agui-emit/main.go');p.write_text(p.read_text().replace('\"analytics.row\"','\"analytics.rows\"'))"
bash .workbuddy/skills/scc-lowcost-regress/scripts/regress.sh test ./cmd/agui-emit   # 应 FAIL（三条子测试）
cp /tmp/r25-main-backup.go cmd/agui-emit/main.go
diff /Users/edo/Projects/sc-mini/cmd/agui-emit/main.go cmd/agui-emit/main.go            # 应为空
```

### 8.8 schema 校验

见 §4.1（隔离安装 `jsonschema` 到 `/tmp/r25-pylibs`，不触碰本仓 `go.mod`）。

---

## 9. 改动文件清单（供 lead 提交；**本 agent 未 add / 未 commit**）

```
?? cmd/agui-emit/main.go
?? cmd/agui-emit/analytics.schema.json
?? cmd/agui-emit/emit_test.go
?? cmd/agui-emit/testdata/contract.json
?? cmd/agui-emit/testdata/results.json
?? cmd/agui-emit/testdata/golden/visits_by_state.ndjson
?? cmd/agui-emit/testdata/golden/visits_total.ndjson
?? cmd/agui-emit/testdata/golden/dual_query_pair.ndjson
```

⛔ **本 agent 未执行任何 `git add` / `git commit`**。工作树中另存在**非本批**改动（`internal/lower/fields.go`、`internal/compile/testdata/v2ir/*`），系并行 agent 在途，**勿随本批一并提交**。

---

## 10. analytics.json 契约对齐取证（r25-agui 追加，**纯取证，未改任何代码**）

> 目的：把「同名不同形」拆成**纯拼写差异**与**信息缺失**，供 lead 裁决 (a)/(b)。
> 方法：先列三表（表 1/表 2 由 `本仓侧 JSON Pointer` 决定归属），**后**给结论。

### 10.0 两侧实例（内嵌，均实测原文）

**本仓侧**（`conformance/extensions/analytics.x6/expected/analytics.json`，`queries[0]` 全文）：

```json
{
  "id": "visits_by_status",
  "label": "按状态分组",
  "entity": "Visit",
  "table": "visits",
  "subject": "finance",
  "files": { "mysql": "sql/visits_by_status.mysql.sql", "sqlite": "sql/visits_by_status.sqlite.sql" },
  "columns": [
    { "name": "status", "role": "dimension", "keys": ["planned","done","lost"] },
    { "name": "visit_count", "role": "measure", "agg": "count" }
  ],
  "params": [
    { "name": "from", "kind": "date", "window": { "kind": "calendar", "period": "month" } },
    { "name": "to",   "kind": "date", "window": { "kind": "calendar", "period": "month" } }
  ],
  "order": "key_asc"
}
```

**emitter 消费侧**（sc-mini `golden/analytics.json` 的 `queries[0]`，全文节选）：

```json
{
  "id": "visits_by_state",
  "label": "拜访按状态",
  "file": "sql/visits_by_state.sql",
  "date_column": "visited_on",
  "order": [ { "name": "visit_count", "desc": true } ],
  "limit": 20,
  "params": [
    { "name": "from", "kind": "date", "layout": "2006-01-02", "bound": { "anchor": "month", "months": -1 } },
    { "name": "to",   "kind": "date", "layout": "2006-01-02", "bound": { "anchor": "month" } }
  ],
  "columns": [
    { "name": "state", "role": "dim", "label": "state" },
    { "name": "visit_count", "role": "measure", "agg": "count", "label": "visit_count" },
    { "name": "done_visits",  "role": "measure", "agg": "count", "label": "done_visits" }
  ],
  "rows": [ { "key": "planned", "label": "planned" }, { "key": "done", "label": "done" } ]
}
```

emitter 实际读取的字段（`cmd/agui-emit/main.go` 原文行号）：

- `main.go:31-40`：`contract{Queries []query}` / `query{ID,Label,Params,Columns}`；
- `main.go:42-47`：`column{Name,Role,Agg,Label}`；
- `main.go:138-154` `columnsPayload` 读 `columns[].{name,role,agg,label}`；
- `main.go:156-184` `paramsPayload` 读 `params[].{name,kind,layout,bound}`；
- `main.go:215-237` `normalizeCells` 用 `columns[].name` 作 cells 键集。

### 10.1 表 1 —— 纯拼写差异（信息等价，仅键名 / 取值词面不同）

| 本仓侧 JSON Pointer | emitter 侧字段 | 纯改名 / 映射可等价？ |
|---|---|---|
| `/queries[*]/id` | `query.ID`（`json:"id"`） | **是**（同名） |
| `/queries[*]/label` | `query.Label` | **是**（同名；emitter 把它放进 `analytics.columns` 的 `label`） |
| `/queries[*]/params[*]/name` | `paramsPayload` 的 `p["name"]` | **是**（同名） |
| `/queries[*]/params[*]/kind` | `p["kind"]` | **是**（同名） |
| `/queries[*]/params[*]/window/period` | `bound.anchor`（emitter 只透传，不改写） | **是**（改名 `period`→`anchor`）；⚠️ 但两侧闭集**并集未核对**（见 10.2 注） |
| `/queries[*]/params[*]/window/kind` | `bound`（无对应键，emitter 不读 kind） | **是**（emitter 未消费，丢弃即可） |
| `/queries[*]/columns[*]/name` | `column.Name` | **是**（同名） |
| `/queries[*]/columns[*]/agg` | `column.Agg` | **是**（同名，`omitempty`） |
| `/queries[*]/columns[*]/role` = `"dimension"` | `column.Role`（emitter **原样透传**） | **是**（取值改名 `dimension`→`dim`）；下游 `agui_stub.sh:48/111` 与 sc-mini golden 均按 `"dim"` |

⇒ 表 1 内**全部**可由「改名 + 取值映射」等价转换；无信息损失。

### 10.2 表 2 —— 信息缺失 / 表示缺口（本仓 `analytics.json` 里没有该语义，或无法由它无损重建）

| # | emitter 需要 | 在 AG-UI 事件中的用途 | 本仓是否有可推导等价来源 | 缺什么语义 |
|---|---|---|---|---|
| 2.1 | `params[].layout` | `analytics.params` 事件的「绑定 schema」里，声明日期该按何格式求值（sc-mini 恒为 `"2006-01-02"`，50/50） | **无** | 本仓**刻意不记**日期文本形态：`sqlgen.go:356-359` 注释原文「A date's text form is **deliberately not recorded here** … the executor already owns it」。**纯缺失**，无字段可映射。 |
| 2.2 | `params[].bound` 的**逐边**取值（`from.bound != to.bound`） | `analytics.params` 事件按参数发射各自绑定；sc-mini 侧 `from` 与 `to` 的 bound **必然不同**（实测：25/25 个含 from/to 的查询 `from.bound != to.bound`） | **部分**：本仓有 `/queries[*]/params[*]/window`（`WindowIR{kind,period,window_days,offset}`），但 `sqlgen.go:361-362` 把**同一个** `win` 同时赋给 from 与 to ⇒ manifest 里 from/to 的 window **逐字节相同**（实测 5/5 查询 `from.window == to.window`）。 | 本仓以「**一个窗口 + 两个边名**」表达 from/to；sc-mini 以「**两个独立 bound 表达式**」表达。要还原逐边取值，必须引入一条**未在 analytics.json 里声明**的约定「from = 窗口下沿、to = 窗口下沿 + 一周期」——该约定只存在于 SQL 谓词 `>= :from AND < :to`（`sqlgen.go:363`）与执行器侧，**manifest 不自描述**。 |
| 2.3 | `params[].bound.{years,months,days}` 三轴 | 同上（绑定求值的偏移轴） | **部分**：本仓 `window.offset`（`int`，单位 = **period 单位**，见 `validate.go:111-117`；实例 `examples/crm/business.ir.yaml:60` `{period: week, offset: -1}`）+ `window.window_days`（rolling）。 | 本仓是**单标量 offset（周期单位）+ 窗口宽度**；sc-mini 是**三轴（年/月/日）**。当周期单位恰为上轴的粒度时可对应（`{anchor:month,months:-1}`↔`{period:month,offset:-1}`；`{anchor:week,days:7}`↔`{period:week,offset:1}`；`{anchor:day,days:N}`↔`{period:day,offset:N}`），但**单位归一与三轴合流是一层需要约定的映射，不是同形**。 |
| 2.4 | `columns[].label` | `analytics.columns` 事件的列标签 | **[可推导，非硬缺失]** 本仓无列级 label；但 sc-mini 侧列 `label` **恒等于 `name`**（实测 43/43，0 例外）⇒ 可由 `name` 无损重建 | 无（可推导）。列级 label 在 sc-mini 里是冗余字段。 |

**关于 2.1 / 2.2 的否定性结论，按纪律 5 用两种独立手段复验**（命令与输出见 §10.6）。

### 10.3 表 3 —— 本仓有、emitter 不用的字段（本仓产出是**超集**）

| 本仓侧 Pointer | 说明 | emitter 是否读 |
|---|---|---|
| `/app`、`/spec_version`、`/subject`、`/dialects`、`/rejected_fields` | manifest 头 + 授权拒绝留痕 | **不读** |
| `/queries[*]/entity`、`/table`、`/subject`、`/files`（方言→SQL 路径映射） | 执行期寻址用 | **不读** |
| `/queries[*]/order`（字符串，如 `"key_asc"`）、`/limit` | 排序 / 截断 | **不读**（sc-mini 侧 `order` 是**数组** `[{name,desc}]`，emitter 亦不读——两仓都不读） |
| `/queries[*]/columns[*]/keys`、`/filter` | 补零闭集 / 度量作用域谓词 | **不读** |
| `/queries[*]/params[*]/value`、`/params[*]/window` | 字面绑定值 / 窗口 | **不读**（`value` 是 filter/boolean 标签的字面值；`window` 见 2.2） |

⇒ 本仓 manifest 相对 emitter 需求是**超集**，但超出的部分是**执行期元数据**；emitter 需要的那一小部分里，**表 2 有缺口**。

### 10.4 结论（二选一）

**判定：(a) 属契约变更，需 owner 裁。**

**依据**：表 2 **非空**——至少 §10.2 的 **2.1（`layout`）** 在本仓 `analytics.json` 里**无任何字段可映射**（且是本仓**刻意**不记，`sqlgen.go:357-359`），**2.2（逐边 bound）** 需要一条 manifest 未声明的锚定约定才能重建。这**不是**「改名即可」的纯适配，故按本轮判据不满足 (b)。

**反证条件（什么情况下会翻成 (b)）**：若 owner 认可——① `layout` 可由消费方**硬编码** `"2006-01-02"`（等价于承认该字段冗余），且 ② 承认「from=窗口下沿、to=下沿+一周期」为**已生效的既有约定**（可从 SQL `>= :from AND < :to` 读出）——那么表 2 退化为「可推导」，结论可翻为 (b)：只改 emitter（把 `window{period,offset}` 展成逐边 `bound{anchor,...}`、并合成 `layout`），**不动本仓产出契约**。**这一判断需要 owner 对 ①/② 的显式认可**，不能在实现层默认。

**注意**：无论 (a)/(b)，2.3 的**单位归一与三轴合流**都需要一份书面映射，否则「月偏移」与「日偏移」会在两仓之间悄悄错位。**建议任何路线都先落一份两仓 bound/window 的映射表。**

### 10.5 ⚠️ 更正一处 lead 提供的前提：`bound` 不是 emitter 自算

lead 提及「`bound` 由 `main.go:179` 的 `compactBound(v)` **自算**（不是从 JSON 读）」——**此处不成立**，实测源码：

```go
// main.go:167-181（paramsPayload）
for _, p := range params {
    item := map[string]any{}
    if v, ok := p["name"]; ok { item["name"] = v }
    if v, ok := p["kind"]; ok { item["kind"] = v }
    if v, ok := p["layout"]; ok { item["layout"] = v }
    if v, ok := p["bound"]; ok { item["bound"] = compactBound(v) }   // ← 从 JSON 读 p["bound"]
    out = append(out, item)
}
```

`compactBound`（`main.go:186-213`）只做**规范化**：丢弃为零的 `years/months/days`、把数值收成整数；它**不发明** anchor 或偏移。因此 **emitter 需要 `params[].bound` 作为输入**，而本仓 manifest 无此键——这正是 §10.2 的 2.2。

### 10.6 两条否定性结论的复验（纪律 5）

**结论 A：「本仓 `analytics.json` 无 `layout`」**

- 手段 1 —— 直接搜产出实例：
  ```bash
  $ /usr/bin/grep -nF '"layout"' conformance/extensions/analytics.x6/expected/analytics.json
  # 零命中，exit 1
  ```
- 手段 2 —— 搜类型定义的 json tag：
  ```bash
  $ ~/.local/bin/rg -n 'json:"layout' internal/analytics/
  # 零命中，exit 1
  ```
  （对照：搜 `json:"label"` 有命中，但全部是 **query 级**/spec 级 label——`sqlgen.go:130` `SQLQuery.Label`、`compile.go:24` `QueryIR.Label`、`types.go:87`；**没有一个**挂在列结构体 `SQLColumn`（`sqlgen.go:112-125`，其字段仅 Name/Role/Agg/Keys/Filter）上。）

⇒ 两手段一致：本仓产出**无** `layout`，且列级 label 无来源。

**结论 B：「本仓 manifest 里 from/to 的 window 逐字节相同」**

- 手段 1 —— 实例核对（python 逐查询比对）：
  ```
  visits_by_status        from.window == to.window ? True  {'kind': 'calendar', 'period': 'month'}
  scoped_total            from.window == to.window ? True  {'kind': 'calendar', 'period': 'month'}
  visits_by_customer_level from.window == to.window ? True {'kind': 'calendar', 'period': 'month'}
  visits_by_priority      from.window == to.window ? True  {'kind': 'calendar', 'period': 'month'}
  customer_stats          from.window == to.window ? True  {'kind': 'calendar', 'period': 'month'}
  ```
- 手段 2 —— 读构造点源码：`internal/analytics/sqlgen.go:360-363`
  ```go
  func (b *sqlBuilder) windowPredicates(col string, win *WindowIR) []string {
      from := b.param(SQLParam{Name: "from", Kind: "date", Window: win})
      to   := b.param(SQLParam{Name: "to",   Kind: "date", Window: win})  // ← 同一个 win
      return []string{col + " >= " + from, col + " < " + to}
  }
  ```

⇒ 两手段一致：from/to 共享同一 window，manifest 不区分逐边 bound。

**对照（sc-mini 侧是逐边不同的，实测）**：`from.bound != to.bound` 在**25/25** 个含 from/to 的查询成立；`windows` 与 `bound` 的这一差别是 2.2 的直接证据。
