# R45 — `r45-value-gate`：把「值层」从手工动作变成自动闸门（`§60.4-3`）

**批次**：`r45-value-gate`（实现） · **开工锚点**：`HEAD = 443c493`（`integrate/sc-mini`）
**唯一可改域**：`internal/conformance/**`（排除 `targetlayer.go`）、`scripts/**`、本报告**新增**
**产出**：`internal/conformance/value_gate_test.go`（新增 · 值层闸门 + 3 条常驻自证）+ 本报告

---

## §0 与任务书的出入（先行登记）

| # | 任务书原话 | 实测 | 性质 |
|---|---|---|---|
| 0-1 | 「`gen_results.py` **离线**产出后提交的 fixture……若它是**独立重实现**的算法，则『SQL 语义错』与『fixture 值』互不校验」 | `gen_results.py` **不是**独立重实现 —— 它**真的执行** `sql/<id>.sqlite.sql`（脚本 docstring 逐字「REALLY executing the produced sqlite SQL」）。缺口的**真实**形态是：**执行发生在离线**、且测试期不复跑，因此**提交的 fixture 值不被任何闸门复核**（`R26-agui-e2e.md:426` 逐字承认这一取舍）。⇒ 两种表述指向同一红色结论，但机理不同，按实测更正 | 任务书定性偏「独立重实现」；实测是「真执行但离线、测试期不复跑」 |
| 0-2 | 任务书派发前事实 4：值层 fixture 在 `internal/conformance/testdata/agui-e2e/{results.json,events_all.ndjson,gen_results.py}` | 实测同目录还有 `events_scalar_customer_stats.ndjson`（4 文件）；**无** `analytics.json`（那是 `conformance/extensions/analytics.x6/expected/analytics.json`） | 补正 |
| 0-3 | 任务书要求 E2「⛔ 你不得就地改 `conformance/extensions/**`」并建议 detached worktree | 实测发现 **并发批 `r45-tf7-compare` 正在同一个工作目录写入**（见 §6-1）。⇒ 更须严格走副本：E1/E2/E2b/E3 全在 `/tmp/r45-value-gate-wt`（detached worktree）与 env 覆盖中完成 | 与任务书一致，且**风险已实化为现实** |
| 0-4 | 任务书候选 (b)「纯 Go 驱动（如 `modernc.org/sqlite`）」 | 离线探针 **失败**（见 §2-候选 b）；且 `go.mod`/`go.sum` **不在唯一可改域**内 | 双理由否决 |

---

## §1 取证

### 1.1 现值层 fixture 的生成链（`file:行号`）

- **生成器**：`internal/conformance/testdata/agui-e2e/gen_results.py`。
  - **读什么**：`gen_results.py:106` 三个参数 `contract_path(sql 所属的 analytics.json) / sql_dir / out_path`；`gen_results.py:107-108` 读 manifest；`gen_results.py:116-118` 读 `f"{sql_dir}/{qid}.sqlite.sql"`。schema/seed **内联在脚本里**（`gen_results.py:15-78`）。
  - **算什么**：`gen_results.py:89-102` `bindings()` —— `from/to` 取固定窗口 `WINDOW={from:2026-01-01, to:2026-02-01}`（`:61`）；其余带 `value` 的取该值（`p0=done`／`k_true=true`／`k_false=false`）；无值的 `date` 回落窗口低边。`gen_results.py:110-123` 建内存库 → 逐条 **`conn.execute(sql, binds)` 真执行** → 取行。
  - **与 committed SQL 的关系**：**执行的就是 SQL 本身**。`R26-agui-e2e.md:444` 逐字命令 `python3 …/gen_results.py /tmp/out-r26/analytics.json /tmp/out-r26/sql /tmp/results-r26.json` —— 用的是**当次编译产出**目录；而 artifact runner（`analytics_artifacts.go:174-177`）逐字节钉住「编译产出 == `expected/sql/**` golden」⇒ 该次执行的字节与提交的 golden SQL **同构**。⇒ **fixture 值是产出 SQL 的函数，不是手搓**；缺口在于**测试期没有第二次执行**。
  - ⚠️ **实测到的机制陷阱（本批独有）**：sqlite3 CLI 的 `.parameter set NAME VALUE` 把 `VALUE` 当 **SQL 表达式求值**：`.parameter set :from '2026-01-01'` 绑定的是 `2026-1-1 = 2024`（实测 `SELECT :from` → `2024`），于是所有 `>= :from` 比较恒假、11 条查询**全部返回 0 行**且**不报错**。正确写法是本闸门用的 `.parameter set :from "'2026-01-01'"`。这条对任何想用 CLI 复现值层的人都是**静默失败**陷阱，登记备查。

### 1.2 `agui_e2e_test.go` 如何消费 `results.json`

- 常量 `aguiE2EResultsFixture = "results.json"`（`agui_e2e_test.go:76`），目录 `aguiE2EFixtureDir = "testdata/agui-e2e"`（`:68`）。
- **逐字注释（`:70-76`，任务书引的 `:71-76`）**：
  > `resultsFixture is the result-row input, produced by really executing the compiled sql/<id>.sqlite.sql (see gen_results.py in the same directory and the report for the exact commands). It is committed rather than executed at test time so the gate is deterministic and free of a python3/sqlite3 dependency; TestAguiE2EResultsFixtureMatchesManifest pins it to the manifest so it cannot drift into unrelated fake data.`
- **消费点**：`TestAguiE2EFullStreamPassesConsumerAssertions`（`:537-553`）与 `TestAguiE2EScalarStreamPassesConsumerAssertions`（`:557-573`）读 fixture → 喂 `cmd/agui-emit` → 比对**事件流** golden。`TestAguiE2EGoldenReactsToResultMutation`（`:664-687`）改一个 cell（`customers=999`）证明事件 golden 对输入敏感 —— 但那只证明**事件序列**敏感，**不校验数值是否等于 SQL 真执行的结果**（它把 cell 改成 999 后并不与任何「正确值」比对）。
- **唯一钉 fixture 的测试**：`TestAguiE2EResultsFixtureMatchesManifest`（`:614-660`）—— 只钉 **id 集合 / 每 cell 是 declared 列 / 标量 query 恰 1 行**，**不钉任何数值**。⇒ 任务书「`duration` 的数值（`55/3`）不在任何闸门里」**复核成立**。

### 1.3 值层与哪些扩展 golden 关联

- 值层 fixture 的值属于 **`analytics.x6`** 语料：manifest 由 `conformance/extensions/analytics.x6/input/{analysis.yaml,business.ir.yaml}` 编译而来（`agui_e2e_test.go:156`、`analytics_artifacts.go:75-83`），SQL golden 在 `conformance/extensions/analytics.x6/expected/sql/**`。
- fixture 本体在 **r26-e2e harness**（`internal/conformance/testdata/agui-e2e/`），**故意不放在** `expected/`（`agui_e2e_test.go:63-67` 逐字：`expected/` 被 `RunAnalyticsArtifactCases` 走查，放进去会被判 orphan）。
- R44 新增的 duration 语料 = `expected/sql/{duration_by_stage,median_decision_days}.{sqlite,mysql}.sql`（+ 既有 `duration_decision_days`），其**数值**落在 `results.json:8-23`。

### 1.4 既有登记先行（先读后判）

- `PROGRESS.md:4474`（`§60.4-3`，逐字见任务书）—— 确认为**未闭合**。
- `PROGRESS.md:4623`（`§63.4`）逐字：「**`§60.4-3`『值层验证靠手工脚本』未被本批关闭**。本轮我在 lead 侧自建 sqlite3 复现了值层（见 63.5），但那是**手工**动作 ⇒ **值层仍不在自动闸门内**。」
- `PROGRESS.md:4633`（`§63.5`）lead 手工复现：「同一 seed 直跑两版：**INNER = 1 组** `won 18.3333…`；**LEFT = 2 组** `open 0` + `won 18.3333…`」——**手工**，非闸门。本批把它**自动化**为值层断言（`左＝2 行 vs fixture 1 行`）。
- `reports/R42-TF3-duration.md:24`：承认 `duration` 在**数值层**对 `avg`/`median` 不可分辨（同批 `R42 §8-1/:258`；`PROGRESS §60.3` 场景 C 校正为**形态**判别：分组数）。
- `reports/R44-analytics-corpus.md`：R44 的判别面落在**形态/SQL 文本**；`§63.4` 未闭合项点名本批。

---

## §2 设计与候选取舍

### 候选 (a) — `sqlite3` CLI 驱动的 Go 测试（**选定**）

- **做法**：新增 `internal/conformance/value_gate_test.go`。读**提交的** `expected/analytics.json` + `expected/sql/<id>.sqlite.sql` + `testdata/agui-e2e/results.json`；把 `gen_results.py` 的 schema/seed **逐字转写**为 Go 常量；用 `sqlite3` CLI（`.parameter set` 绑定 + `-json` 取行）建库、逐条执行、把行**集合**（含基数）与 fixture 逐值比对。`results.json` **保持 committed fixture**（不改测试期生成 ⇒ 无需论证确定性回归）。
- **代价**：① 多一份 seed 转录（第二真相源，drift 会**变红报警**，是特性非缺陷）；② 执行器依赖外部 CLI。③ **无新 Go 依赖**（`go.mod` 不动 ⇒ 不越域）。
- **风险（显式）**：缺 `sqlite3` 的环境里，闸门降级为 **skip（第三态）**；本实现让 Reason **出现在 `go test -v` 输出**并明说「values are unverified」（§4 E3 实测）。⇒ 这是本方案**唯一**的判别性衰减点，登记入 §6。

### 候选 (b) — 纯 Go 驱动 `modernc.org/sqlite`（**否决**）

- **离线探针（逐字，见 §4-P0）**：`mktemp -d` + 拷 `go.mod`/`go.sum` + 探针 `probe/main.go`（`import _ "modernc.org/sqlite"`）+ `GOFLAGS=-mod=mod GOPROXY=off go run ./probe` ⇒
  `cannot find module providing package modernc.org/sqlite: module lookup disabled by GOPROXY=off` ⇒ **模块缓存无该依赖，离线不可满足**。
- **第二否决理由**：即使可满足，落地要改 `go.mod`/`go.sum`，而它**不在唯一可改域**（`internal/conformance/**` / `scripts/**` / 本报告）内。⇒ **双理由否决**。

### 候选 (c) — 其它（未采纳，登记理由）

- (c1) 把值层做成 `scc conformance` 的一个 check（进 `analytics.x6` 计数）：**否决** —— 会让既有口径 `121` 漂移，且 CLI 侧无 python/sqlite 依赖契约；作为 `go test` 更贴「确定性 + 不增外部依赖」。
- (c2) 测试期调用 `python3 gen_results.py` 重生成再比对：**否决** —— 引入 python3 依赖，正是 `agui_e2e_test.go:71-76` 要避开的；且不比「执行 committed SQL」更强。
- (c3) 只做 `LEFT JOIN` 的**结构**比对：**否决** —— 那仍是文本/结构化 golden，回答不了「产物能否执行、值是否相等」。

### 选定方案的关键设计点

1. **输入是 committed 文件**（不是当次编译）：这才让「提交的 SQL 是否真被执行过、结果是否等于提交数值」可答，也正是 E2（改 golden SQL 文本）能变红的原因。
2. **按行集合 + 基数**比对 ⇒ `INNER`（1 行）vs `LEFT`（2 行）在**值层**被捕获（不止文本 golden）。
3. **常驻自证**（仿 `TestAguiE2EGateGoesRedOnRoleMutation` 范式）：E1/E2 各有一条**不碰文件**的 in-memory 突变测试，令闸门自证有牙。
4. **skip 是第三态**：Reason 可见、明说「未验证」。⛔ 绝不静默绿。

---

## §3 实现清单（逐文件）

| 文件 | 变更 | 说明 |
|---|---|---|
| `internal/conformance/value_gate_test.go` | **新增**（≈520 行） | 值层闸门 + 3 条测试：`TestValueGateCommittedSQLExecutesToCommittedResults`（主闸门，11 条 query 全覆盖）、`TestValueGateGoesRedOnValueMutation`（E1 常驻）、`TestValueGateGoesRedOnSQLSemanticMutation`（E2 常驻：`MIN→MAX` 与 `INNER→LEFT`）。含 `valueGateSeedSQL`（`gen_results.py` schema/seed 逐字转写）、`valueGateBindings`（复刻 `bindings()`）、`valueGateScript`（`.parameter set` 正确引用）、`rowsDiffer`（行集合+基数比对）、`valueGateSQLite`（skip 第三态 + Reason）。 |
| `docs/planning/integrate-sc-mini/reports/R45-value-gate.md` | **新增** | 本报告。 |

- **未改任何既有文件**；**未加/删任何断言**；**未动 `go.mod`/`go.sum`**；**未动 `internal/conformance/targetlayer.go`**；**未动 `conformance/extensions/**`**。
- 值层闸门覆盖：`analytics.x6` 全部 11 条 query（含 R44 的 `duration_by_stage` / `duration_decision_days` / `median_decision_days`）；断言方式 = **提交 SQL 的执行结果 == 提交 fixture 的值**（含行数）。这正是 R44 语料在**值层**的判别性落地。

---

## §4 实验（逐字命令与输出）

> 所有突变实验在 **detached worktree 副本** `/tmp/r45-value-gate-wt`（`HEAD=443c493` + 拷入本批新文件）内做。
> 环境：macOS · `go1.26.3` · `/usr/bin/sqlite3 3.51.0 2025-06-12`。

### P0 — 候选 (b) 离线探针（否决证据）

```
$ P=$(mktemp -d); cd "$P"; cp <repo>/go.mod .; cp <repo>/go.sum .; mkdir -p probe
$ cat > probe/main.go <<'EOF'
package main
import ("fmt"; _ "modernc.org/sqlite")
func main(){ fmt.Println("ok") }
EOF
$ GOFLAGS=-mod=mod GOPROXY=off go run ./probe
go: finding module for package modernc.org/sqlite
probe/main.go:2:16: cannot find module providing package modernc.org/sqlite: module lookup disabled by GOPROXY=off
```

### E0 — 建副本

```
$ git worktree add --detach /tmp/r45-value-gate-wt HEAD
Preparing worktree (detached HEAD 443c493)
HEAD is now at 443c493 feat(analytics)+docs(planning): R44 三批 …
$ cp internal/conformance/value_gate_test.go /tmp/r45-value-gate-wt/internal/conformance/
```

### 闸门基线（副本，未突变）

```
$ cd /tmp/r45-value-gate-wt && go test -count=1 -v -run TestValueGate ./internal/conformance/
--- PASS: TestValueGateCommittedSQLExecutesToCommittedResults (0.05s)
    value gate: duration_by_stage executed 1 row(s), fixture 1
    value gate: duration_decision_days executed 1 row(s), fixture 1
    value gate: median_decision_days executed 1 row(s), fixture 1
--- PASS: TestValueGateGoesRedOnValueMutation (0.05s)
    value mutation caught: duration_by_stage: row 0 differs
            executed: decision_days=18.333333333333332;stage="won";
            fixture:  decision_days=18.3;stage="won";
--- PASS: TestValueGateGoesRedOnSQLSemanticMutation (0.09s)
    MIN->MAX mutation caught: duration_by_stage: row 0 differs
            executed: decision_days=14.666666666666666;stage="won";
            fixture:  decision_days=18.333333333333332;stage="won";
    INNER->LEFT mutation caught: duration_by_stage: 2 row(s), committed fixture has 1 …
PASS
ok  	github.com/Alan/SoftwareCompiler/internal/conformance	0.738s
```

### E1 — 值层突变（`results.json` 数值 `18.3333…` → `18.3`）⇒ **必须变红**

```
$ shasum -a 256 internal/conformance/testdata/agui-e2e/results.json
29c0637c239b7c840df5b396b6ac1d8f995f0da60993ccdf48a20aed4ff9e279  …/results.json
$ /usr/bin/sed -i '' '10s/18\.333333333333332/18.3/' internal/conformance/testdata/agui-e2e/results.json
$ sed -n '8,13p' internal/conformance/testdata/agui-e2e/results.json
  "duration_by_stage": [
    {
      "decision_days": 18.3,
$ go test -count=1 -run TestValueGateCommittedSQLExecutesToCommittedResults ./internal/conformance/
--- FAIL: TestValueGateCommittedSQLExecutesToCommittedResults (0.04s)
    value gate: 1 committed value(s) do not match what the committed SQL returns:
          duration_by_stage: row 0 differs
            executed: decision_days=18.333333333333332;stage="won";
            fixture:  decision_days=18.3;stage="won";
FAIL  (E1_EXIT=1)
$ git checkout -- internal/conformance/testdata/agui-e2e/results.json
restored sha: 29c0637c239b7c840df5b396b6ac1d8f995f0da60993ccdf48a20aed4ff9e279
$ go test -count=1 -run TestValueGateCommittedSQLExecutesToCommittedResults ./internal/conformance/
ok  	…  (复绿)
```
✅ **E1 达成**：值层数值突变 ⇒ 红 ⇒ 还原 ⇒ 绿（sha256 复原一致）。

### E2 — SQL 语义突变 `MIN(visited_on)` → `MAX(visited_on)`（**本批最关键**）⇒ **必须变红**

```
$ F=conformance/extensions/analytics.x6/expected/sql/duration_by_stage.sqlite.sql
$ shasum -a 256 "$F"
aef1d8b52d5978a91c13f763b91a4c8695bc4d1d3983bbf44fe37e939b11a788  …/duration_by_stage.sqlite.sql
$ /usr/bin/sed -i '' 's/MIN(visited_on)/MAX(visited_on)/' "$F"
$ grep -n "MAX(visited_on)" "$F"
7:  SELECT customer_id, MAX(visited_on) AS first_on
$ go test -count=1 -run TestValueGateCommittedSQLExecutesToCommittedResults ./internal/conformance/
--- FAIL: TestValueGateCommittedSQLExecutesToCommittedResults (0.05s)
    value gate: 1 committed value(s) do not match what the committed SQL returns:
          duration_by_stage: row 0 differs
            executed: decision_days=14.666666666666666;stage="won";
            fixture:  decision_days=18.333333333333332;stage="won";
FAIL  (E2_EXIT=1)
$ git checkout -- "$F";  restored sha: aef1d8b5…  (复原一致)
```
✅ **E2 达成（第一次即变红）**：`MIN→MAX`（注释同时产出，数值 `55/3 → 44/3`）被闸门以**值**捕获。⚠️ 注意与 `§63.5` 的 lead 自设计变量（`MAX(visited_on)`）**同名但不同层**：lead 是**文本 golden** 变红，本批是**值层**变红。

### E2b — SQL 语义突变 `INNER JOIN` → `LEFT JOIN`（**R44 分组数判别**）⇒ **值层须捕获 1→2 行**

```
$ git checkout -- "$F"   # 先复原 E2
$ /usr/bin/sed -i '' 's/INNER JOIN/LEFT JOIN/' "$F"
$ grep -n "JOIN" "$F" | head -3
6:LEFT JOIN (
$ go test -count=1 -run TestValueGateCommittedSQLExecutesToCommittedResults ./internal/conformance/
--- FAIL: TestValueGateCommittedSQLExecutesToCommittedResults (0.05s)
    value gate: duration_by_stage executed 2 row(s), fixture 1
    value gate: 1 committed value(s) do not match what the committed SQL returns:
          duration_by_stage: 2 row(s), committed fixture has 1 — the statement answers a different question than results.json records
FAIL  (E2b_EXIT=1)
$ git checkout -- "$F";  restored sha: aef1d8b5…  (复原一致)
```
✅ **E2b 达成**：`INNER→LEFT` 在**值层**被捕获为 **执行 2 行 vs fixture 1 行**（`§63.5` 的「分组数 1 vs 2」判别面**首次进入自动闸门**，不再依赖手工）。⇒ 同一突变，**文本 golden 与值层两条独立轴同时变红**（`R42 §8-1` 所述「数值不可分辨」被**行基数**弥补）。

### E3 — 删臂 / 让 `sqlite3` 检测恒假 ⇒ **状态须可见（skip + Reason）**

```
$ GO=$(command -v go); env PATH=/nonexistent "$GO" test -count=1 -v \
      -run TestValueGateCommittedSQLExecutesToCommittedResults ./internal/conformance/
--- RUN   TestValueGateCommittedSQLExecutesToCommittedResults
    value_gate_test.go:388: value gate SKIPPED (third state — NOT a pass): no sqlite3 on PATH
      (exec: "sqlite3": executable file not found in $PATH). The committed golden SQL was NOT
      executed, so results.json's values are unverified by this gate. Remediation:
      `apt-get install -y sqlite3` or `brew install sqlite`, then re-run to make this check adjudicating.
--- SKIP: TestValueGateCommittedSQLExecutesToCommittedResults (0.00s)
PASS
```
✅ **E3 达成**：闸门不在管这件事时**不是静默绿** —— `--- SKIP` + **Reason 逐字出现在输出**（可见 + 绿 + 可裁决）。

---

## §5 计数「改前 → 改后」

**口径**：`scc conformance --level all`（单扩展）/ 裸跑；**测于干净 detached worktree**（`HEAD=443c493` + 仅新增 `value_gate_test.go`）——因本批**不含任何非 `_test.go` 的 Go 变更**，`scc` 二进制与 HEAD 同构，故「改前 == 改后」。

| 目标 | 改前 | 改后 | 判定 |
|---|---|---|---|
| `analytics.x6`（单跑 · `--level all`） | **121** | **121** | 逐数不变 |
| `presentation.x6` | 77 | 77 | 不变 |
| `reporting.x6` | 79 | 79 | 不变 |
| `service.x6` | 67 | 67 | 不变 |
| `wire.x6` | 51 | 51 | 不变 |
| 裸跑（不指定扩展） | **50** | **50** | 不变 |
| `actions.x6` | **未执行（环境问题）** | 同 | `--level all` 触发 **exit 137 / SIGKILL**（容器层已知故障）⇒ 记为环境问题，⛔ 不重试、⛔ 不记为通过 |
| `regress.sh test ./internal/conformance` | — | **FAIL**（见 §6-1，**非本批所致**） | 见下 |

> ⚠️ 上表「改后」在**干净 worktree**测得（`/tmp/r45-value-gate-wt`，约 `aef1d8b5…` 的 `scc` 来源即此）。**共享工作区**此刻被并发批 `r45-tf7-compare` 写入（见 §6-1），其 `analytics.x6` 实测 **133**（`121 + 6 query×2 dialect`）—— 该 +12 **全部来自并发批的在途语料**，与本批无关（本批零非测试 Go 变更）。

> `regress.sh` 用法：`.workbuddy/skills/scc-lowcost-regress/scripts/regress.sh build|conformance|test`；本批 `actions.x6` 的 137 与 `PROGRESS.md:4481`「`actions.x6` 仍未执行（本机 T1 容器层 137，已知问题）」一致。

---

## §6 未完成 / 不确定项（⛔ 不得写成已达成）

1. 🔴 **并发批污染共享工作区（本批交付的最大外部风险）**。实测 `HEAD=443c493` 的工作目录内，**并发批 `r45-tf7-compare` 正在途写入**：`git status --porcelain` 显示 `M conformance/extensions/analytics.x6/{expected/analytics.json,input/analysis.yaml}`、`M internal/analytics/{compile,sqlgen,sqlgen_test,types,validate}.go`、12 个新 `expected/sql/*_prev/*_year_ago*.{sqlite,mysql}.sql`（`:15` 时间戳，晚于我方开工）。⇒ 后果：
   - `regress.sh test ./internal/conformance` 在其**当前**工作区**红**：`committed manifest has 17 queries but the results fixture has 11 entries`（我闸门的 §1-1 结论直接命中）+ 既有 `TestAnalyticsArtifactRunnerPassesItsOwnGoldens` 的 `analytics.json:660 golden "months": -2 vs generated -1`。**两者均非本批所致**：把本批改动集（HEAD + `value_gate_test.go`）放进干净 worktree，`go test -count=1 ./internal/conformance/` = **ok（EXIT=0）**。
   - ⚠️ **对 tf7 批的连带要求（请 lead 转达）**：一旦其 6 条新 query 进 golden，**必须重跑 `gen_results.py` 重生成 `results.json`**（并入 seed），否则本值层闸门（及任何执行提交 SQL 的检查）会**正确地**报「fixture 与 manifest 不同步」。这正是闸门在干活，不是缺陷。
2. 🟠 **`sqlite3` 缺失 ⇒ skip（候选 (a) 的唯一判别性衰减点）**。Reason 可见、明说「未验证」（E3 实测），但**在无 `sqlite3` 的 CI 里本闸门不构成红**。缓解：Reason 已点名 remediation。是否要在「CI 必备」环境把 skip 升级为 fail（如 `SCC_VALUE_GATE_REQUIRE=1`）——**本批未做**，留给 lead 决策（属口径/策略，非本域）。
3. 🟠 **`mysql` 方言未覆盖**。闸门只执行 `*.sqlite.sql`；`*.mysql.sql` 需要 MySQL 服务（`mysql:8.0` 镜像在册但我方用 `--pull=never` 且不建服务）。⇒ 「双方言值层」**仅 sqlite 半边**，登记为未闭合。
4. 🟠 **seed 第二真相源**。Go 常量 `valueGateSeedSQL` 与 `gen_results.py` 的 seed **各存一份**（有意为之，互为独立执行器）。**若二者 drift，闸门会变红**（是设计上的报警），但**本批未加**「两份 seed 一致性」的自动比对 —— 依赖人读注释。列为已知局限。
5. 🟡 **值的浮点比较用「同一 Go 编码器 + 字符串等值」**（`canonicalRow`），非显式 ε。同一 sqlite 版本内确定；跨 sqlite 版本的 ULP 差异**未验证**（本机 3.51.0 单版本）。
6. 🟡 **`actions.x6` 未跑**（T1 容器 137/SIGKILL），属**环境**，非本批能力缺口。

---

## §7 锚点与越域自证

- **开工 HEAD**：`443c493108168a6b0b069d4d938d50e1f121a54f`（`integrate/sc-mini`）；本批**无 commit**（改动留在工作区，由 lead 代提）。
- **收工 HEAD**：`443c493…`（未变；本批未 `add`/`commit`/`amend`）。
- **越域自证（工作区 `git status --porcelain`）** —— ⚠️ 共享工作区含并发批 `r45-tf7-compare` 的在途改动，故此处**只列本批所产**并标注归属：

  ```
  ?? internal/conformance/value_gate_test.go      ← 本批（新增）
  ?? docs/planning/integrate-sc-mini/reports/R45-value-gate.md   ← 本批（新增）
  ```
  其余 `M/??`（`conformance/extensions/analytics.x6/**`、`internal/analytics/**`、`?? reports/R45-tir-scope.md`、`M targetlayer.go` 等）**均属并发批/兄弟会话**，本批**零触碰**。

- **`conformance/extensions/**` 零残留自证（最强形式：干净副本）** —— 在 `/tmp/r45-value-gate-wt`（`HEAD` + 仅拷入本批新文件）内：

  ```
  $ git -C /tmp/r45-value-gate-wt status --porcelain
  ?? internal/conformance/value_gate_test.go
  ```
  ⇒ 相对 `HEAD`，本批**唯一**改动即该新文件；`conformance/extensions/**`（及 `internal/analytics/**`、`targetlayer.go`）**逐文件零改动**。E1/E2/E2b 的突变全在**该副本**内做，且每次 `git checkout --` 复原后 **sha256 与突变前逐字一致**（E1 `29c0637c…`、E2/E2b `aef1d8b5…`）。

- **参考 sha256**：`expected/sql/duration_by_stage.sqlite.sql` = `aef1d8b52d5978a91c13f763b91a4c8695bc4d1d3983bbf44fe37e939b11a788`（与 `§63.5` 记录一致）；`testdata/agui-e2e/results.json` = `29c0637c239b7c840df5b396b6ac1d8f995f0da60993ccdf48a20aed4ff9e279`。
